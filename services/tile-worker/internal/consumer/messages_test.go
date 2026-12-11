package consumer

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
)

func header(m kafka.Message, k string) string {
	for _, h := range m.Headers {
		if h.Key == k {
			return string(h.Value)
		}
	}
	return ""
}

func TestBuildDLQMessageFollowsContract(t *testing.T) {
	orig := kafka.Message{Topic: events.TopicSurveyUploaded, Partition: 2, Offset: 41, Key: []byte("sid"), Value: []byte("{}")}
	at := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	m := buildDLQMessage(orig, errors.New(strings.Repeat("x", 3000)), 3, at)

	if string(m.Key) != "sid" || string(m.Value) != "{}" {
		t.Fatal("key/value must be copied verbatim")
	}
	want := map[string]string{
		events.HeaderDLQOriginalTopic:     events.TopicSurveyUploaded,
		events.HeaderDLQOriginalPartition: "2",
		events.HeaderDLQOriginalOffset:    "41",
		events.HeaderDLQConsumer:          "tile-worker",
		events.HeaderDLQAttempts:          "3",
		events.HeaderDLQFailedAt:          "2026-12-11T08:00:00Z",
	}
	for k, v := range want {
		if got := header(m, k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
	if len(header(m, events.HeaderDLQError)) != maxErrorBytes {
		t.Errorf("dlq.error must be truncated to %d bytes", maxErrorBytes)
	}
}

func TestBackoffIsExponentialAndCapped(t *testing.T) {
	p := RetryPolicy{MaxAttempts: 3, InitialBackoff: 500 * time.Millisecond, MaxBackoff: 1500 * time.Millisecond, Multiplier: 2}
	for attempt, want := range map[int]time.Duration{1: 500 * time.Millisecond, 2: time.Second, 3: 1500 * time.Millisecond} {
		if got := p.backoff(attempt); got != want {
			t.Errorf("backoff(%d) = %v, want %v", attempt, got, want)
		}
	}
}

func TestDecodeRejectsPoison(t *testing.T) {
	if _, err := decodeSurveyUploaded(kafka.Message{Value: []byte("{nope")}); err == nil {
		t.Fatal("expected decode error")
	}
	if _, err := decodeSurveyUploaded(kafka.Message{Value: []byte(`{"eventId":"e"}`)}); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestEncodeResultsKeysBySurveyAndNeverEmitsNullZones(t *testing.T) {
	msgs, err := encodeResults([]events.TileProcessed{{SurveyID: "s1", TileIndex: 0, TotalTiles: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if string(msgs[0].Key) != "s1" || !strings.Contains(string(msgs[0].Value), `"riskZones":[]`) {
		t.Fatalf("msg = %s / %s", msgs[0].Key, msgs[0].Value)
	}
}
