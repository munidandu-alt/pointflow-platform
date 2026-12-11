package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/segmentio/kafka-go"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
)

// Test skeletons for TODO(human) (c). They skip until Run stops returning ErrNotImplemented.

// ---------- fakes ----------

type fakeReader struct {
	mu        sync.Mutex
	queue     []kafka.Message
	committed []kafka.Message
	cancel    context.CancelFunc // called when the queue is drained so Run returns
}

func (r *fakeReader) FetchMessage(ctx context.Context) (kafka.Message, error) {
	r.mu.Lock()
	if len(r.queue) > 0 {
		m := r.queue[0]
		r.queue = r.queue[1:]
		r.mu.Unlock()
		return m, nil
	}
	r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
	<-ctx.Done()
	return kafka.Message{}, ctx.Err()
}

func (r *fakeReader) CommitMessages(_ context.Context, msgs ...kafka.Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.committed = append(r.committed, msgs...)
	return nil
}

type fakeWriter struct {
	mu   sync.Mutex
	msgs []kafka.Message
	err  error
}

func (w *fakeWriter) WriteMessages(_ context.Context, msgs ...kafka.Message) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.err != nil {
		return w.err
	}
	w.msgs = append(w.msgs, msgs...)
	return nil
}

type fakeProcessor struct {
	failures int // fail this many calls before succeeding
	calls    int
}

func (p *fakeProcessor) Process(_ context.Context, s events.SurveyUploaded) ([]events.TileProcessed, error) {
	p.calls++
	if p.calls <= p.failures {
		return nil, errors.New("transient: s3 timeout")
	}
	return []events.TileProcessed{{EventID: "t0", SurveyID: s.SurveyID, TileIndex: 0, TotalTiles: 1, MaxRiskSeverity: events.SeverityNone}}, nil
}

// ---------- harness ----------

type rig struct {
	c       *Consumer
	reader  *fakeReader
	results *fakeWriter
	dlq     *fakeWriter
	proc    *fakeProcessor
	sleeps  []time.Duration
	ctx     context.Context
}

func newRig(t *testing.T, msgs ...kafka.Message) *rig {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	r := &rig{reader: &fakeReader{queue: msgs, cancel: cancel}, results: &fakeWriter{}, dlq: &fakeWriter{}, proc: &fakeProcessor{}, ctx: ctx}
	r.c = New(r.reader, r.results, r.dlq, r.proc, slog.New(slog.NewTextHandler(io.Discard, nil)))
	r.c.now = func() time.Time { return time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC) }
	r.c.sleep = func(_ context.Context, d time.Duration) error { r.sleeps = append(r.sleeps, d); return nil }
	return r
}

func (r *rig) run(t *testing.T) error {
	t.Helper()
	err := r.c.Run(r.ctx)
	if errors.Is(err, ErrNotImplemented) {
		t.Skip("TODO(human): Consumer.Run not implemented yet")
	}
	return err
}

func surveyMsg(t *testing.T, offset int64) kafka.Message {
	t.Helper()
	b, _ := json.Marshal(events.SurveyUploaded{
		EventID: "e1", SurveyID: "s1", UtilityID: "u", CorridorName: "c", S3Bucket: "b", S3Key: "k",
		TileGridSizeMeters: 50, ClearanceThresholdMeters: 3, UploadedAt: time.Now().UTC(),
	})
	return kafka.Message{Topic: events.TopicSurveyUploaded, Partition: 0, Offset: offset, Key: []byte("s1"), Value: b}
}

// ---------- cases ----------

func TestRun_HappyPathPublishesThenCommits(t *testing.T) {
	r := newRig(t, surveyMsg(t, 7))
	if err := r.run(t); err != nil {
		t.Fatalf("Run() = %v, want nil on shutdown", err)
	}
	if len(r.results.msgs) != 1 || len(r.dlq.msgs) != 0 {
		t.Fatalf("results=%d dlq=%d", len(r.results.msgs), len(r.dlq.msgs))
	}
	if len(r.reader.committed) != 1 || r.reader.committed[0].Offset != 7 {
		t.Fatalf("committed = %+v", r.reader.committed)
	}
}

func TestRun_RetriesWithBackoffThenSucceeds(t *testing.T) {
	r := newRig(t, surveyMsg(t, 1))
	r.proc.failures = 2
	if err := r.run(t); err != nil {
		t.Fatal(err)
	}
	if r.proc.calls != 3 {
		t.Fatalf("calls = %d, want 3", r.proc.calls)
	}
	if want := []time.Duration{500 * time.Millisecond, time.Second}; len(r.sleeps) != 2 || r.sleeps[0] != want[0] || r.sleeps[1] != want[1] {
		t.Fatalf("sleeps = %v, want %v", r.sleeps, want)
	}
	if len(r.results.msgs) != 1 || len(r.dlq.msgs) != 0 || len(r.reader.committed) != 1 {
		t.Fatalf("results=%d dlq=%d commits=%d", len(r.results.msgs), len(r.dlq.msgs), len(r.reader.committed))
	}
}

func TestRun_ExhaustedRetriesGoToDLQThenCommit(t *testing.T) {
	r := newRig(t, surveyMsg(t, 3))
	r.proc.failures = 99
	if err := r.run(t); err != nil {
		t.Fatal(err)
	}
	if r.proc.calls != 3 || len(r.dlq.msgs) != 1 || len(r.results.msgs) != 0 {
		t.Fatalf("calls=%d dlq=%d results=%d", r.proc.calls, len(r.dlq.msgs), len(r.results.msgs))
	}
	if got := header(r.dlq.msgs[0], events.HeaderDLQAttempts); got != "3" {
		t.Fatalf("dlq.attempts = %q", got)
	}
	if len(r.reader.committed) != 1 {
		t.Fatal("offset must be committed after dead-lettering")
	}
}

func TestRun_PoisonMessageGoesStraightToDLQ(t *testing.T) {
	r := newRig(t, kafka.Message{Topic: events.TopicSurveyUploaded, Key: []byte("s1"), Value: []byte("{garbage")})
	if err := r.run(t); err != nil {
		t.Fatal(err)
	}
	if r.proc.calls != 0 || len(r.dlq.msgs) != 1 || header(r.dlq.msgs[0], events.HeaderDLQAttempts) != "1" {
		t.Fatalf("calls=%d dlq=%+v", r.proc.calls, r.dlq.msgs)
	}
	if len(r.reader.committed) != 1 {
		t.Fatal("poison message must be committed after dead-lettering")
	}
}

func TestRun_DLQWriteFailureDoesNotCommit(t *testing.T) {
	r := newRig(t, surveyMsg(t, 5))
	r.proc.failures = 99
	r.dlq.err = errors.New("broker down")
	err := r.run(t)
	if err == nil {
		t.Fatal("expected Run to return the DLQ write error")
	}
	if len(r.reader.committed) != 0 {
		t.Fatal("must not commit when the DLQ write failed")
	}
}

// TODO(human): TestRun_CancelDuringBackoffDoesNotCommitOrDeadLetter — make r.c.sleep return
// context.Canceled and assert Run returns nil with no commit and no DLQ record.
