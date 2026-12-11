//go:build integration

package consumer_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/consumer"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/testharness"
)

type failingProcessor struct{}

func (failingProcessor) Process(context.Context, events.SurveyUploaded) ([]events.TileProcessed, error) {
	return nil, errors.New("boom")
}

// End-to-end against a real broker: a survey that always fails must land on pointflow.tile.dlq and its
// offset must be committed. Skips until TODO(human) (c) Consumer.Run is implemented.
func TestRunAgainstRealKafkaDeadLettersFailures(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	brokers := testharness.StartKafka(ctx, t)

	w := &kafka.Writer{Addr: kafka.TCP(brokers...), Topic: events.TopicSurveyUploaded, Balancer: &kafka.Murmur2Balancer{}}
	defer w.Close()
	body, _ := json.Marshal(events.SurveyUploaded{EventID: "e1", SurveyID: "s-it", UtilityID: "u", CorridorName: "c",
		S3Bucket: "b", S3Key: "k", TileGridSizeMeters: 50, ClearanceThresholdMeters: 3, UploadedAt: time.Now().UTC()})
	if err := w.WriteMessages(ctx, kafka.Message{Key: []byte("s-it"), Value: body}); err != nil {
		t.Fatal(err)
	}

	reader := kafka.NewReader(kafka.ReaderConfig{Brokers: brokers, GroupID: "tile-worker-it",
		Topic: events.TopicSurveyUploaded, StartOffset: kafka.FirstOffset, CommitInterval: 0})
	defer reader.Close()
	results := &kafka.Writer{Addr: kafka.TCP(brokers...), Topic: events.TopicTileProcessed}
	dlq := &kafka.Writer{Addr: kafka.TCP(brokers...), Topic: events.TopicTileDLQ}
	defer results.Close()
	defer dlq.Close()

	runCtx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- consumer.New(reader, results, dlq, failingProcessor{}, slog.Default()).Run(runCtx) }()

	select {
	case err := <-done:
		if errors.Is(err, consumer.ErrNotImplemented) {
			t.Skip("TODO(human): Consumer.Run not implemented yet")
		}
		t.Fatalf("Run exited early: %v", err)
	case <-time.After(500 * time.Millisecond):
	}

	dlqReader := kafka.NewReader(kafka.ReaderConfig{Brokers: brokers, Topic: events.TopicTileDLQ, Partition: 0})
	defer dlqReader.Close()
	msg, err := dlqReader.ReadMessage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if string(msg.Key) != "s-it" {
		t.Fatalf("dlq key = %s", msg.Key)
	}
	stop()
	if err := <-done; err != nil {
		t.Fatalf("Run() on shutdown = %v", err)
	}
	// TODO(human): assert the committed offset for group tile-worker-it is 1 (e.g. via kafka.Client.OffsetFetch).
}
