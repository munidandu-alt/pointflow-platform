package clearance

import (
	"errors"
	"math"
	"testing"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/events"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/las"
	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/tiling"
)

// Test skeletons for TODO(human) (b). They skip until CheckTile stops returning ErrNotImplemented.

func skipIfTODO(t *testing.T, err error) {
	t.Helper()
	if errors.Is(err, ErrNotImplemented) {
		t.Skip("TODO(human): CheckTile not implemented yet")
	}
}

func p(x, y, z float64, class uint8) las.Point {
	return las.Point{X: x, Y: y, Z: z, Classification: class}
}

func tile(points ...las.Point) tiling.Tile {
	return tiling.Tile{Index: 0, Bounds: tiling.Bounds{MinX: 0, MinY: 0, MaxX: 50, MaxY: 50}, Points: points}
}

const wire, tree, ground = las.ClassWireConductor, las.ClassHighVegetation, las.ClassGround

func TestCheckTile_NoVegetationNoEncroachment(t *testing.T) {
	r, err := CheckTile(tile(p(1, 1, 20, wire), p(2, 2, 0, ground)), 3)
	skipIfTODO(t, err)
	if err != nil {
		t.Fatal(err)
	}
	if r.PointCount != 2 || r.EncroachmentCount != 0 || r.MaxRiskSeverity != events.SeverityNone {
		t.Fatalf("result = %+v", r)
	}
	if r.RiskZones == nil || len(r.RiskZones) != 0 {
		t.Fatalf("riskZones must be empty and non-nil, got %#v", r.RiskZones)
	}
}

func TestCheckTile_NoConductorsNoEncroachment(t *testing.T) {
	r, err := CheckTile(tile(p(1, 1, 18, tree), p(2, 2, 19, tree)), 3)
	skipIfTODO(t, err)
	if err != nil {
		t.Fatal(err)
	}
	if r.EncroachmentCount != 0 || r.MaxRiskSeverity != events.SeverityNone {
		t.Fatalf("result = %+v", r)
	}
}

func TestCheckTile_UsesNearest3DConductorDistance(t *testing.T) {
	// Wire at z=20 above (10,10). Tree point 1.0 m below it -> clearance 1.0 with T=3 -> HIGH.
	// A farther wire point must not win.
	r, err := CheckTile(tile(
		p(10, 10, 20, wire),
		p(40, 40, 20, wire),
		p(10, 10, 19, tree),
	), 3)
	skipIfTODO(t, err)
	if err != nil {
		t.Fatal(err)
	}
	if r.EncroachmentCount != 1 || len(r.RiskZones) != 1 {
		t.Fatalf("result = %+v", r)
	}
	z := r.RiskZones[0]
	if math.Abs(z.MinClearanceMeters-1.0) > 1e-9 || z.Classification != events.SeverityHigh {
		t.Fatalf("zone = %+v", z)
	}
	if r.MaxRiskSeverity != events.SeverityHigh {
		t.Fatalf("max = %s", r.MaxRiskSeverity)
	}
}

func TestCheckTile_ThresholdIsExclusive(t *testing.T) {
	r, err := CheckTile(tile(p(0, 0, 20, wire), p(0, 0, 17, tree)), 3) // exactly 3.0 m
	skipIfTODO(t, err)
	if err != nil {
		t.Fatal(err)
	}
	if r.EncroachmentCount != 0 {
		t.Fatalf("clearance == threshold must not encroach: %+v", r)
	}
}

func TestCheckTile_GroupsZonesAndSortsByClearance(t *testing.T) {
	r, err := CheckTile(tile(
		p(1, 1, 20, wire), p(31, 31, 20, wire),
		p(1, 1, 19.5, tree), p(2, 2, 19, tree), // zone A (bin 0,0): min ~0.5 -> CRITICAL
		p(31, 31, 18, tree), // zone B (bin 6,6): 2.0 -> MEDIUM
	), 3)
	skipIfTODO(t, err)
	if err != nil {
		t.Fatal(err)
	}
	if r.EncroachmentCount != 3 || len(r.RiskZones) != 2 {
		t.Fatalf("result = %+v", r)
	}
	if r.RiskZones[0].Classification != events.SeverityCritical || r.RiskZones[1].Classification != events.SeverityMedium {
		t.Fatalf("zones not sorted by clearance: %+v", r.RiskZones)
	}
	if a := r.RiskZones[0]; a.MinX != 1 || a.MinY != 1 || a.MaxX != 2 || a.MaxY != 2 {
		t.Fatalf("zone A bbox should hug its points: %+v", a)
	}
	if r.MaxRiskSeverity != events.SeverityCritical {
		t.Fatalf("max = %s", r.MaxRiskSeverity)
	}
}

func TestCheckTile_RejectsNonPositiveThreshold(t *testing.T) {
	_, err := CheckTile(tile(), 0)
	skipIfTODO(t, err)
	if err == nil {
		t.Fatal("expected error")
	}
}

// TODO(human): add a test with only class 3/4 vegetation, and a benchmark with ~200k points/tile.
