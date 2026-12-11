package clearance

import (
	"errors"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/tiling"
)

// ZoneCellSizeMeters is the XY bin size used to group encroaching points into risk zones.
const ZoneCellSizeMeters = 5.0

// ErrNotImplemented marks the human-owned TODO stub in this package.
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
// TODO(human): implement (b) the vegetation clearance check.
//
// Required behaviour (contracts/events.md + clearance_test.go):
//   - thresholdMeters <= 0 -> non-nil error.
//   - PointCount = len(tile.Points) (all classes).
//   - Conductors are las.ClassWireConductor (14); vegetation is las.IsVegetation (3, 4, 5).
//   - For every vegetation point, clearance = 3D Euclidean distance to the NEAREST conductor point in
//     the same tile. A tile with no conductors has no encroachments.
//   - A vegetation point encroaches when clearance < thresholdMeters; count them in EncroachmentCount.
//   - Risk zones: bin encroaching points by XY into ZoneCellSizeMeters squares (anchored at
//     tile.Bounds.MinX/MinY). One RiskZone per non-empty bin with the bbox of ITS POINTS (not the bin),
//     MinClearanceMeters = smallest clearance in the bin, Classification = Classify(min, threshold).
//     Sort zones by MinClearanceMeters ascending. Return an empty, non-nil slice when there are none.
//   - MaxRiskSeverity = most severe zone classification, or events.SeverityNone.
//
// Performance hint: the naive O(vegetation x conductors) scan is fine to start; then try a uniform
// 3D spatial hash of conductor points with cell = thresholdMeters, searching only the 27 neighbouring
// cells (any conductor farther than the threshold cannot change the encroachment decision, but keep
// the exact nearest distance for points that do encroach).
func CheckTile(tile tiling.Tile, thresholdMeters float64) (Result, error) {
	_ = tile
	_ = thresholdMeters
	return Result{}, ErrNotImplemented
}
