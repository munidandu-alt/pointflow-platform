package las

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"math"
	"testing"
)

func samplePoints() []Point {
	return []Point{
		{X: 321000.123, Y: 5823000.456, Z: 12.5, Intensity: 100, Classification: ClassGround},
		{X: 321010.5, Y: 5823005.25, Z: 18.75, Intensity: 200, Classification: ClassWireConductor},
		{X: 321011.0, Y: 5823006.0, Z: 16.0, Intensity: 50, Classification: ClassHighVegetation},
	}
}

func TestWriteThenReadRoundTrip(t *testing.T) {
	var buf bytes.Buffer
	in := samplePoints()
	if err := Write(&buf, in, 0.001); err != nil {
		t.Fatal(err)
	}
	r, err := NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	h := r.Header()
	if h.PointCount != 3 || h.PointFormat != 0 || h.PointRecordLength != 20 {
		t.Fatalf("header = %+v", h)
	}
	if h.Min[0] != 321000.123 || h.Max[2] != 18.75 {
		t.Fatalf("bounds = %v %v", h.Min, h.Max)
	}
	out, err := r.ReadAll(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != len(in) {
		t.Fatalf("got %d points", len(out))
	}
	for i := range in {
		if math.Abs(out[i].X-in[i].X) > 1e-6 || math.Abs(out[i].Y-in[i].Y) > 1e-6 || math.Abs(out[i].Z-in[i].Z) > 1e-6 {
			t.Errorf("point %d = %+v, want %+v", i, out[i], in[i])
		}
		if out[i].Classification != in[i].Classification || out[i].Intensity != in[i].Intensity {
			t.Errorf("point %d attrs = %+v, want %+v", i, out[i], in[i])
		}
	}
	if _, err := r.Next(); !errors.Is(err, io.EOF) {
		t.Fatalf("expected EOF, got %v", err)
	}
}

func TestSkipsVLRBytesBeforePointData(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, samplePoints(), 0.01); err != nil {
		t.Fatal(err)
	}
	raw := buf.Bytes()
	// Splice 54 bytes of fake VLR between header and points and bump the offset.
	const vlr = 54
	patched := append(append(append([]byte{}, raw[:legacyHeaderSize]...), make([]byte, vlr)...), raw[legacyHeaderSize:]...)
	binary.LittleEndian.PutUint32(patched[96:100], legacyHeaderSize+vlr)
	binary.LittleEndian.PutUint32(patched[100:104], 1)

	r, err := NewReader(bytes.NewReader(patched))
	if err != nil {
		t.Fatal(err)
	}
	pts, err := r.ReadAll(context.Background())
	if err != nil || len(pts) != 3 || pts[1].Classification != ClassWireConductor {
		t.Fatalf("pts=%+v err=%v", pts, err)
	}
}

func TestRejectsNonLAS(t *testing.T) {
	_, err := NewReader(bytes.NewReader(make([]byte, 400)))
	if !errors.Is(err, ErrNotLAS) {
		t.Fatalf("err = %v", err)
	}
}

func TestTruncatedPointDataIsUnexpectedEOF(t *testing.T) {
	var buf bytes.Buffer
	if err := Write(&buf, samplePoints(), 0.001); err != nil {
		t.Fatal(err)
	}
	r, err := NewReader(bytes.NewReader(buf.Bytes()[:buf.Len()-5]))
	if err != nil {
		t.Fatal(err)
	}
	_, err = r.ReadAll(context.Background())
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("err = %v", err)
	}
}

func TestIsVegetation(t *testing.T) {
	for c, want := range map[uint8]bool{2: false, 3: true, 4: true, 5: true, 14: false} {
		if IsVegetation(c) != want {
			t.Errorf("IsVegetation(%d) != %v", c, want)
		}
	}
}
