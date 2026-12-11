package las

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
)

// Write encodes pts as a minimal LAS 1.2, point format 0 file (no VLRs). It is used for test
// fixtures and the synthetic survey generator; production input comes from real scanners.
func Write(w io.Writer, pts []Point, scale float64) error {
	if scale <= 0 {
		scale = 0.001
	}
	minV := [3]float64{math.Inf(1), math.Inf(1), math.Inf(1)}
	maxV := [3]float64{math.Inf(-1), math.Inf(-1), math.Inf(-1)}
	for _, p := range pts {
		for i, v := range [3]float64{p.X, p.Y, p.Z} {
			minV[i] = math.Min(minV[i], v)
			maxV[i] = math.Max(maxV[i], v)
		}
	}
	if len(pts) == 0 {
		minV, maxV = [3]float64{}, [3]float64{}
	}
	offset := [3]float64{math.Floor(minV[0]), math.Floor(minV[1]), math.Floor(minV[2])}

	le := binary.LittleEndian
	h := make([]byte, legacyHeaderSize)
	copy(h[0:4], "LASF")
	h[24], h[25] = 1, 2
	copy(h[26:58], "pointflow")
	copy(h[58:90], "pointflow las.Write")
	le.PutUint16(h[94:96], legacyHeaderSize)
	le.PutUint32(h[96:100], legacyHeaderSize)
	h[104] = 0
	le.PutUint16(h[105:107], 20)
	le.PutUint32(h[107:111], uint32(len(pts)))
	le.PutUint32(h[111:115], uint32(len(pts)))
	put := func(off int, v float64) { le.PutUint64(h[off:off+8], math.Float64bits(v)) }
	for i := range 3 {
		put(131+8*i, scale)
		put(155+8*i, offset[i])
	}
	put(179, maxV[0])
	put(187, minV[0])
	put(195, maxV[1])
	put(203, minV[1])
	put(211, maxV[2])
	put(219, minV[2])
	if _, err := w.Write(h); err != nil {
		return err
	}

	rec := make([]byte, 20)
	for i, p := range pts {
		clear(rec)
		for j, v := range [3]float64{p.X, p.Y, p.Z} {
			q := math.Round((v - offset[j]) / scale)
			if q > math.MaxInt32 || q < math.MinInt32 {
				return fmt.Errorf("las: point %d coordinate %d out of range for scale %v", i, j, scale)
			}
			le.PutUint32(rec[4*j:4*j+4], uint32(int32(q)))
		}
		le.PutUint16(rec[12:14], p.Intensity)
		rec[14] = 0x09 // return 1 of 1
		rec[15] = p.Classification & 0x1F
		if _, err := w.Write(rec); err != nil {
			return err
		}
	}
	return nil
}
