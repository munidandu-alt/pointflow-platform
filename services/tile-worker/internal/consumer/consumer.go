// Package consumer runs the pointflow.survey.uploaded consumer loop.
package consumer

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
)

// ErrNotImplemented marks the human-owned TODO stub in this package.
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

// Run consumes pointflow.survey.uploaded until ctx is cancelled.
//
// TODO(human): implement (c) the Kafka consumer loop.
//
// Required behaviour (pinned by consumer_test.go):
//  1. Loop: msg, err := c.reader.FetchMessage(ctx). If ctx is done (errors.Is(err, context.Canceled)
//     or ctx.Err() != nil) return nil — a clean shutdown. Any other fetch error: return it.
//  2. Decode with decodeSurveyUploaded(msg). On error the message is poison: send
//     buildDLQMessage(msg, err, 1, c.now()) to c.dlq, then commit. No retries.
//  3. Otherwise try up to c.retry.MaxAttempts (3) times:
//     results, err := c.proc.Process(ctx, survey); if ok, c.results.WriteMessages(ctx, encodeResults(results)...).
//     Between failed attempts wait c.sleep(ctx, c.retry.backoff(attempt)) — attempt is 1-based, so the
//     waits are backoff(1)=500ms then backoff(2)=1s. Return promptly if ctx is cancelled while waiting
//     (do NOT commit and do NOT dead-letter in that case: the message will be redelivered).
//  4. If every attempt failed: c.dlq.WriteMessages(ctx, buildDLQMessage(msg, lastErr, attempts, c.now())).
//  5. Manual offset commit: c.reader.CommitMessages(ctx, msg) ONLY after the results or the DLQ record
//     were written successfully (at-least-once). If the DLQ write itself fails, return that error
//     without committing so the message is redelivered after restart.
//  6. Log each failure with c.log (surveyId, attempt, error).
func (c *Consumer) Run(ctx context.Context) error {
	_ = ctx
	return ErrNotImplemented
}
