package las

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

const (
	legacyHeaderSize = 227 // LAS 1.0–1.2
	las14HeaderSize  = 375
)

// Reader streams points from a LAS file.
type Reader struct {
	r      *bufio.Reader
	header Header
	read   uint64
	buf    []byte
}

// NewReader parses the header, skips VLRs and positions the stream at the first point record.
func NewReader(r io.Reader) (*Reader, error) {
	br := bufio.NewReaderSize(r, 1<<20)
	h, consumed, err := readHeader(br)
	if err != nil {
		return nil, err
	}
	if int64(h.OffsetToPointData) < consumed {
		return nil, fmt.Errorf("las: offset to point data %d inside header (%d bytes)", h.OffsetToPointData, consumed)
	}
	if _, err := br.Discard(int(int64(h.OffsetToPointData) - consumed)); err != nil {
		return nil, fmt.Errorf("las: skipping VLRs: %w", err)
	}
	return &Reader{r: br, header: h, buf: make([]byte, h.PointRecordLength)}, nil
}

// Header returns the parsed public header block.
func (r *Reader) Header() Header { return r.header }

// Next returns the next point, or io.EOF once PointCount points have been read.
func (r *Reader) Next() (Point, error) {
	if r.read >= r.header.PointCount {
		return Point{}, io.EOF
	}
	if _, err := io.ReadFull(r.r, r.buf); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return Point{}, fmt.Errorf("las: point %d: %w", r.read, err)
	}
	r.read++
	return r.decode(r.buf), nil
}

// ReadAll reads every remaining point, checking ctx periodically.
func (r *Reader) ReadAll(ctx context.Context) ([]Point, error) {
	remaining := r.header.PointCount - r.read
	pts := make([]Point, 0, min(remaining, 1<<24))
	for i := 0; ; i++ {
		if i&0xFFFF == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		p, err := r.Next()
		if err == io.EOF {
			return pts, nil
		}
		if err != nil {
			return nil, err
		}
		pts = append(pts, p)
	}
}

func (r *Reader) decode(b []byte) Point {
	le := binary.LittleEndian
	h := &r.header
	p := Point{
		X:         float64(int32(le.Uint32(b[0:4])))*h.Scale[0] + h.Offset[0],
		Y:         float64(int32(le.Uint32(b[4:8])))*h.Scale[1] + h.Offset[1],
		Z:         float64(int32(le.Uint32(b[8:12])))*h.Scale[2] + h.Offset[2],
		Intensity: le.Uint16(b[12:14]),
	}
	if h.PointFormat <= 5 {
		p.Classification = b[15] & 0x1F
	} else {
		p.Classification = b[16]
	}
	return p
}

func readHeader(r io.Reader) (Header, int64, error) {
	var h Header
	b := make([]byte, legacyHeaderSize)
	if _, err := io.ReadFull(r, b); err != nil {
		return h, 0, fmt.Errorf("las: reading header: %w", err)
	}
	if string(b[0:4]) != "LASF" {
		return h, 0, ErrNotLAS
	}
	le := binary.LittleEndian
	f64 := func(off int) float64 { return math.Float64frombits(le.Uint64(b[off : off+8])) }

	h.VersionMajor, h.VersionMinor = b[24], b[25]
	h.HeaderSize = le.Uint16(b[94:96])
	h.OffsetToPointData = le.Uint32(b[96:100])
	h.NumberOfVLRs = le.Uint32(b[100:104])
	h.PointFormat = b[104] & 0x3F // top bits flag LAZ compression
	h.PointRecordLength = le.Uint16(b[105:107])
	h.PointCount = uint64(le.Uint32(b[107:111]))
	h.Scale = [3]float64{f64(131), f64(139), f64(147)}
	h.Offset = [3]float64{f64(155), f64(163), f64(171)}
	h.Max = [3]float64{f64(179), f64(195), f64(211)}
	h.Min = [3]float64{f64(187), f64(203), f64(219)}
	consumed := int64(legacyHeaderSize)

	if b[104]&0xC0 != 0 {
		return h, 0, fmt.Errorf("%w: compressed (LAZ) data is not supported", ErrUnsupportedFormat)
	}
	if int(h.PointFormat) >= len(minRecordLength) {
		return h, 0, fmt.Errorf("%w: %d", ErrUnsupportedFormat, h.PointFormat)
	}
	if h.PointRecordLength < minRecordLength[h.PointFormat] {
		return h, 0, fmt.Errorf("las: record length %d too short for format %d", h.PointRecordLength, h.PointFormat)
	}

	// LAS 1.4: 64-bit point count lives at offset 247 of the extended header.
	if h.VersionMajor == 1 && h.VersionMinor >= 4 && h.HeaderSize >= las14HeaderSize {
		ext := make([]byte, las14HeaderSize-legacyHeaderSize)
		if _, err := io.ReadFull(r, ext); err != nil {
			return h, 0, fmt.Errorf("las: reading 1.4 header: %w", err)
		}
		consumed = las14HeaderSize
		if n := le.Uint64(ext[247-legacyHeaderSize : 255-legacyHeaderSize]); n != 0 {
			h.PointCount = n
		}
	}
	return h, consumed, nil
}
