// Package consumer runs the pointflow.survey.uploaded consumer loop.
package consumer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
)

// ErrNotImplemented is kept for API compatibility; Run no longer returns it.
var ErrNotImplemented = errors.New("not implemented")

// Reader is the subset of *kafka.Reader the loop needs (fakeable in tests). Configure the real reader
// with a GroupID and CommitInterval: 0 so CommitMessages commits synchronously (manual commit).
type Reader interface {
	FetchMessage(ctx context.Context) (kafka.Message, error)
	CommitMessages(ctx context.Context, msgs ...kafka.Message) error
}

// Writer is the subset of *kafka.Writer the loop needs. Each Writer is bound to one topic.
type Writer interface {
	WriteMessages(ctx context.Context, msgs ...kafka.Message) error
}

// Processor turns one survey into its tile results (see internal/pipeline).
type Processor interface {
	Process(ctx context.Context, survey events.SurveyUploaded) ([]events.TileProcessed, error)
}

// RetryPolicy: MaxAttempts total tries with exponential backoff between them.
type RetryPolicy struct {
	MaxAttempts    int           // contract: 3
	InitialBackoff time.Duration // delay before attempt 2
	MaxBackoff     time.Duration
	Multiplier     float64
}

// DefaultRetryPolicy is 3 attempts: try, wait 500ms, try, wait 1s, try.
var DefaultRetryPolicy = RetryPolicy{MaxAttempts: 3, InitialBackoff: 500 * time.Millisecond, MaxBackoff: 5 * time.Second, Multiplier: 2}

// Consumer wires the dependencies of the loop. Construct with New.
type Consumer struct {
	reader  Reader
	results Writer // bound to events.TopicTileProcessed
	dlq     Writer // bound to events.TopicTileDLQ
	proc    Processor
	retry   RetryPolicy
	log     *slog.Logger

	// Injectable for tests.
	now   func() time.Time
	sleep func(ctx context.Context, d time.Duration) error
}

// New returns a Consumer with DefaultRetryPolicy and real time.
func New(reader Reader, results, dlq Writer, proc Processor, log *slog.Logger) *Consumer {
	if log == nil {
		log = slog.Default()
	}
	return &Consumer{
		reader: reader, results: results, dlq: dlq, proc: proc,
		retry: DefaultRetryPolicy, log: log,
		now: time.Now, sleep: sleepCtx,
	}
}

// Run consumes pointflow.survey.uploaded until ctx is cancelled, then returns nil.
//
// Each message is processed with up to c.retry.MaxAttempts tries and exponential backoff between
// them. Its tile results go to pointflow.tile.processed; a message that keeps failing, or cannot be
// decoded, goes to pointflow.tile.dlq. The offset is committed manually, and only once the results
// or the DLQ record were written (at-least-once delivery). If the DLQ write or the commit fails, Run
// returns the error without committing, so the message is redelivered after a restart.
func (c *Consumer) Run(ctx context.Context) error {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, context.Canceled) {
				return nil
			}
			return fmt.Errorf("fetch %s: %w", events.TopicSurveyUploaded, err)
		}

		if err := c.handle(ctx, msg); err != nil {
			if ctx.Err() != nil {
				return nil // shutting down: the uncommitted message will be redelivered
			}
			return err
		}

		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("commit %s/%d@%d: %w", msg.Topic, msg.Partition, msg.Offset, err)
		}
	}
}

// handle processes one message and writes either its results or a DLQ record. A nil return means
// the message is done and its offset may be committed.
func (c *Consumer) handle(ctx context.Context, msg kafka.Message) error {
	survey, err := decodeSurveyUploaded(msg)
	if err != nil {
		c.log.Error("poison message, dead-lettering",
			"key", string(msg.Key), "partition", msg.Partition, "offset", msg.Offset, "error", err)
		return c.deadLetter(ctx, msg, err, 1)
	}

	attempts := max(1, c.retry.MaxAttempts)
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		if lastErr = c.processOnce(ctx, survey); lastErr == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err() // cancelled mid-attempt: neither commit nor dead-letter
		}
		c.log.Warn("processing survey failed",
			"surveyId", survey.SurveyID, "attempt", attempt, "maxAttempts", attempts, "error", lastErr)
		if attempt < attempts {
			if err := c.sleep(ctx, c.retry.backoff(attempt)); err != nil {
				return err
			}
		}
	}

	c.log.Error("retries exhausted, dead-lettering",
		"surveyId", survey.SurveyID, "attempts", attempts, "error", lastErr)
	return c.deadLetter(ctx, msg, lastErr, attempts)
}

// processOnce runs the processor and publishes its tile results.
func (c *Consumer) processOnce(ctx context.Context, survey events.SurveyUploaded) error {
	results, err := c.proc.Process(ctx, survey)
	if err != nil {
		return err
	}
	msgs, err := encodeResults(results)
	if err != nil {
		return err
	}
	if len(msgs) == 0 {
		return nil
	}
	if err := c.results.WriteMessages(ctx, msgs...); err != nil {
		return fmt.Errorf("write %s: %w", events.TopicTileProcessed, err)
	}
	return nil
}

// deadLetter writes msg to pointflow.tile.dlq with the contract's dlq.* headers.
func (c *Consumer) deadLetter(ctx context.Context, msg kafka.Message, cause error, attempts int) error {
	if err := c.dlq.WriteMessages(ctx, buildDLQMessage(msg, cause, attempts, c.now())); err != nil {
		c.log.Error("dead-letter write failed",
			"key", string(msg.Key), "partition", msg.Partition, "offset", msg.Offset, "error", err)
		return fmt.Errorf("write %s: %w", events.TopicTileDLQ, err)
	}
	return nil
}
