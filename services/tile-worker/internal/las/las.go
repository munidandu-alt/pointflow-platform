// Package las reads (and, for fixtures, writes) ASPRS LAS 1.0–1.4 point clouds as a stream.
//
// Only what PointFlow needs is decoded: scaled X/Y/Z, intensity and classification. The reader works on
// any io.Reader (e.g. an S3 GetObject body) and never seeks.
package las

import "errors"

// ASPRS classification codes used by PointFlow.
const (
	ClassGround           uint8 = 2
	ClassLowVegetation    uint8 = 3
	ClassMediumVegetation uint8 = 4
	ClassHighVegetation   uint8 = 5
	ClassWireConductor    uint8 = 14
)

// IsVegetation reports whether c is class 3, 4 or 5.
func IsVegetation(c uint8) bool {
	return c == ClassLowVegetation || c == ClassMediumVegetation || c == ClassHighVegetation
}

// Point is one decoded LAS point in real-world coordinates.
type Point struct {
	X, Y, Z        float64
	Intensity      uint16
	Classification uint8
}

// Header holds the public header block fields PointFlow uses.
type Header struct {
	VersionMajor      uint8
	VersionMinor      uint8
	HeaderSize        uint16
	OffsetToPointData uint32
	NumberOfVLRs      uint32
	PointFormat       uint8
	PointRecordLength uint16
	PointCount        uint64
	Scale             [3]float64
	Offset            [3]float64
	Min               [3]float64
	Max               [3]float64
}

var (
	ErrNotLAS            = errors.New("las: missing LASF signature")
	ErrUnsupportedFormat = errors.New("las: unsupported point data format")
)

// minRecordLength is the spec size of each point data record format 0..10.
var minRecordLength = [...]uint16{20, 28, 26, 34, 57, 63, 30, 36, 38, 59, 67}
