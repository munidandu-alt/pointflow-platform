package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
)

const consumerName = "tile-worker"

// maxErrorBytes caps the dlq.error header (contracts/events.md: truncated to 1 KiB).
const maxErrorBytes = 1024

// decodeSurveyUploaded parses and validates a pointflow.survey.uploaded record.
func decodeSurveyUploaded(msg kafka.Message) (events.SurveyUploaded, error) {
	var e events.SurveyUploaded
	if err := json.Unmarshal(msg.Value, &e); err != nil {
		return e, fmt.Errorf("decode %s: %w", events.TopicSurveyUploaded, err)
	}
	if err := e.Validate(); err != nil {
		return e, fmt.Errorf("invalid %s: %w", events.TopicSurveyUploaded, err)
	}
	return e, nil
}

// encodeResults turns tile results into Kafka messages keyed by surveyId.
func encodeResults(results []events.TileProcessed) ([]kafka.Message, error) {
	msgs := make([]kafka.Message, 0, len(results))
	for _, r := range results {
		if r.RiskZones == nil {
			r.RiskZones = []events.RiskZone{}
		}
		b, err := json.Marshal(r)
		if err != nil {
			return nil, fmt.Errorf("encode tile %d: %w", r.TileIndex, err)
		}
		msgs = append(msgs, kafka.Message{Key: []byte(r.SurveyID), Value: b})
	}
	return msgs, nil
}

// buildDLQMessage copies the original key/value and adds the dlq.* headers from the contract.
func buildDLQMessage(orig kafka.Message, cause error, attempts int, failedAt time.Time) kafka.Message {
	errText := "unknown error"
	if cause != nil {
		errText = cause.Error()
	}
	if len(errText) > maxErrorBytes {
		errText = errText[:maxErrorBytes]
	}
	h := func(k, v string) kafka.Header { return kafka.Header{Key: k, Value: []byte(v)} }
	return kafka.Message{
		Key:   orig.Key,
		Value: orig.Value,
		Headers: []kafka.Header{
			h(events.HeaderDLQOriginalTopic, orig.Topic),
			h(events.HeaderDLQOriginalPartition, strconv.Itoa(orig.Partition)),
			h(events.HeaderDLQOriginalOffset, strconv.FormatInt(orig.Offset, 10)),
			h(events.HeaderDLQConsumer, consumerName),
			h(events.HeaderDLQError, errText),
			h(events.HeaderDLQAttempts, strconv.Itoa(attempts)),
			h(events.HeaderDLQFailedAt, failedAt.UTC().Format(time.RFC3339Nano)),
		},
	}
}

// backoff returns the wait after the given 1-based failed attempt: Initial * Multiplier^(attempt-1),
// capped at MaxBackoff.
func (p RetryPolicy) backoff(attempt int) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	d := float64(p.InitialBackoff) * math.Pow(p.Multiplier, float64(attempt-1))
	if p.MaxBackoff > 0 && d > float64(p.MaxBackoff) {
		return p.MaxBackoff
	}
	return time.Duration(d)
}

// sleepCtx waits for d or until ctx is done (returning ctx.Err()).
func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}
