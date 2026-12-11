//go:build integration

package storage_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/las"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/storage"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/testharness"
)

func TestStreamLASFromMinio(t *testing.T) {
	ctx := context.Background()
	endpoint := testharness.StartMinio(ctx, t)

	client, err := storage.New(ctx, storage.Config{
		Region: "ap-southeast-2", Endpoint: endpoint,
		AccessKey: testharness.MinioUser, SecretKey: testharness.MinioPassword,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.EnsureBucket(ctx, "pointflow-raw"); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	pts := []las.Point{{X: 1, Y: 2, Z: 3, Classification: las.ClassWireConductor}, {X: 4, Y: 5, Z: 6, Classification: las.ClassHighVegetation}}
	if err := las.Write(&buf, pts, 0.001); err != nil {
		t.Fatal(err)
	}
	key := "surveys/it/s1/raw.las"
	if err := client.Put(ctx, "pointflow-raw", key, bytes.NewReader(buf.Bytes()), int64(buf.Len())); err != nil {
		t.Fatal(err)
	}

	body, size, err := client.Open(ctx, "pointflow-raw", key)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()
	if size != int64(buf.Len()) {
		t.Fatalf("size = %d, want %d", size, buf.Len())
	}
	r, err := las.NewReader(body) // streamed straight from the HTTP body
	if err != nil {
		t.Fatal(err)
	}
	got, err := r.ReadAll(ctx)
	if err != nil || len(got) != 2 || got[0].Classification != las.ClassWireConductor {
		t.Fatalf("points=%+v err=%v", got, err)
	}

	_, _, err = client.Open(ctx, "pointflow-raw", "missing.las")
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("missing key err = %v", err)
	}
	_ = io.EOF
}
