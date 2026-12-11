package clearance

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/las"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/tiling"
)

// ZoneCellSizeMeters is the XY bin size used to group encroaching points into risk zones.
const ZoneCellSizeMeters = 5.0

// ErrNotImplemented is kept for API compatibility; CheckTile no longer returns it.
var ErrNotImplemented = errors.New("not implemented")

// Result is the per-tile outcome that becomes a pointflow.tile.processed event.
type Result struct {
	PointCount        int64
	EncroachmentCount int64
	MaxRiskSeverity   events.Severity
	RiskZones         []events.RiskZone
}

// CheckTile computes vegetation clearance for one tile.
//
// Clearance is the 3D distance from each vegetation point (class 3, 4, 5) to the nearest conductor
// point (class 14) in the same tile. A point encroaches when that distance is below thresholdMeters.
// Encroaching points are grouped by XY into ZoneCellSizeMeters bins anchored at the tile's min
// corner; each non-empty bin becomes one RiskZone whose bbox hugs its points. Zones are sorted by
// MinClearanceMeters ascending.
//
// Conductors are indexed in a 3D spatial hash with cell size thresholdMeters, so each vegetation
// point checks only the 27 neighbouring cells: any conductor outside them is at least the threshold
// away and cannot cause an encroachment.
func CheckTile(tile tiling.Tile, thresholdMeters float64) (Result, error) {
	if !(thresholdMeters > 0) || math.IsInf(thresholdMeters, 1) {
		return Result{}, fmt.Errorf("clearance: threshold must be a finite value > 0, got %v", thresholdMeters)
	}

	res := Result{
		PointCount:      int64(len(tile.Points)),
		MaxRiskSeverity: events.SeverityNone,
		RiskZones:       []events.RiskZone{},
	}

	conductors := newSpatialHash(thresholdMeters)
	for _, p := range tile.Points {
		if p.Classification == las.ClassWireConductor {
			conductors.add(p)
		}
	}
	if conductors.empty() {
		return res, nil
	}

	zones := make(map[zoneKey]*events.RiskZone)
	for _, p := range tile.Points {
		if !las.IsVegetation(p.Classification) {
			continue
		}
		c, ok := conductors.nearestWithin(p, thresholdMeters)
		if !ok {
			continue
		}
		res.EncroachmentCount++

		key := zoneKey{
			x: int(math.Floor((p.X - tile.Bounds.MinX) / ZoneCellSizeMeters)),
			y: int(math.Floor((p.Y - tile.Bounds.MinY) / ZoneCellSizeMeters)),
		}
		z, seen := zones[key]
		if !seen {
			zones[key] = &events.RiskZone{MinX: p.X, MinY: p.Y, MaxX: p.X, MaxY: p.Y, MinClearanceMeters: c}
			continue
		}
		z.MinX, z.MaxX = min(z.MinX, p.X), max(z.MaxX, p.X)
		z.MinY, z.MaxY = min(z.MinY, p.Y), max(z.MaxY, p.Y)
		z.MinClearanceMeters = min(z.MinClearanceMeters, c)
	}

	for _, z := range zones {
		z.Classification = Classify(z.MinClearanceMeters, thresholdMeters)
		res.MaxRiskSeverity = events.MaxSeverity(res.MaxRiskSeverity, z.Classification)
		res.RiskZones = append(res.RiskZones, *z)
	}
	slices.SortFunc(res.RiskZones, func(a, b events.RiskZone) int {
		// Tie-break on position so the order does not depend on map iteration.
		return cmp.Or(
			cmp.Compare(a.MinClearanceMeters, b.MinClearanceMeters),
			cmp.Compare(a.MinY, b.MinY),
			cmp.Compare(a.MinX, b.MinX),
		)
	})
	return res, nil
}

// zoneKey is an XY risk-zone bin relative to the tile's min corner.
type zoneKey struct{ x, y int }

// cellKey is a 3D spatial-hash cell.
type cellKey struct{ x, y, z int }

// spatialHash buckets points into uniform 3D cells of edge `size`.
type spatialHash struct {
	size  float64
	cells map[cellKey][]las.Point
}

func newSpatialHash(size float64) *spatialHash {
	return &spatialHash{size: size, cells: make(map[cellKey][]las.Point)}
}

func (h *spatialHash) key(p las.Point) cellKey {
	return cellKey{
		x: int(math.Floor(p.X / h.size)),
		y: int(math.Floor(p.Y / h.size)),
		z: int(math.Floor(p.Z / h.size)),
	}
}

func (h *spatialHash) add(p las.Point) {
	k := h.key(p)
	h.cells[k] = append(h.cells[k], p)
}

func (h *spatialHash) empty() bool { return len(h.cells) == 0 }

// nearestWithin returns the exact distance from p to its nearest indexed point when that distance
// is below limit (limit must not exceed the cell size). ok is false when no point is that close.
func (h *spatialHash) nearestWithin(p las.Point, limit float64) (dist float64, ok bool) {
	k := h.key(p)
	best := math.Inf(1)
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			for dz := -1; dz <= 1; dz++ {
				for _, q := range h.cells[cellKey{k.x + dx, k.y + dy, k.z + dz}] {
					best = min(best, distance3D(p, q))
				}
			}
		}
	}
	if best < limit {
		return best, true
	}
	return 0, false
}

func distance3D(a, b las.Point) float64 {
	return math.Sqrt((a.X-b.X)*(a.X-b.X) + (a.Y-b.Y)*(a.Y-b.Y) + (a.Z-b.Z)*(a.Z-b.Z))
}
