// Command tile-worker consumes pointflow.survey.uploaded and emits pointflow.tile.processed.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/segmentio/kafka-go"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/config"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/consumer"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/pipeline"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/storage"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("tile-worker stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	store, err := storage.New(ctx, storage.Config{Region: cfg.AWSRegion, Endpoint: cfg.S3Endpoint})
	if err != nil {
		return err
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        cfg.KafkaBrokers,
		GroupID:        cfg.GroupID,
		Topic:          events.TopicSurveyUploaded,
		CommitInterval: 0, // synchronous, manual commits via CommitMessages
		StartOffset:    kafka.FirstOffset,
		MaxBytes:       10 << 20,
	})
	defer reader.Close()

	newWriter := func(topic string) *kafka.Writer {
		return &kafka.Writer{
			Addr:         kafka.TCP(cfg.KafkaBrokers...),
			Topic:        topic,
			Balancer:     &kafka.Murmur2Balancer{}, // same key->partition mapping as the Java producer
			RequiredAcks: kafka.RequireAll,
		}
	}
	results, dlq := newWriter(events.TopicTileProcessed), newWriter(events.TopicTileDLQ)
	defer results.Close()
	defer dlq.Close()

	proc := &pipeline.Processor{Store: store, Workers: cfg.Workers}
	log.Info("tile-worker starting", "brokers", cfg.KafkaBrokers, "group", cfg.GroupID, "workers", cfg.Workers,
		"engine", pipeline.EngineVersion)
	return consumer.New(reader, results, dlq, proc, log).Run(ctx)
}
