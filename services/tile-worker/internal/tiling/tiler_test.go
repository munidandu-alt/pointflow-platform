package tiling

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/las"
)

// Test skeletons for TODO(human) (a). They skip until SplitIntoTiles stops returning ErrNotImplemented.

func skipIfTODO(t *testing.T, err error) {
	t.Helper()
	if errors.Is(err, ErrNotImplemented) {
		t.Skip("TODO(human): SplitIntoTiles not implemented yet")
	}
}

func pt(x, y float64) las.Point { return las.Point{X: x, Y: y} }

// 2x2 grid of 10 m cells over [0,20]x[0,20].
func grid2x2(t *testing.T) Grid {
	t.Helper()
	g, err := NewGrid(0, 0, 20, 20, 10)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestSplitIntoTiles_AssignsPointsToCells(t *testing.T) {
	points := []las.Point{pt(1, 1), pt(15, 1), pt(2, 2), pt(1, 15), pt(15, 15)}
	tiles, err := SplitIntoTiles(context.Background(), points, grid2x2(t), 2)
	skipIfTODO(t, err)
	if err != nil {
		t.Fatal(err)
	}
	if len(tiles) != 4 {
		t.Fatalf("got %d tiles, want 4", len(tiles))
	}
	wantCounts := []int{2, 1, 1, 1} // cells 0,1,2,3
	for i, tl := range tiles {
		if tl.Index != i || tl.Cell != CellID(i) || len(tl.Points) != wantCounts[i] {
			t.Errorf("tile %d = {Index:%d Cell:%d n:%d}", i, tl.Index, tl.Cell, len(tl.Points))
		}
	}
	if tiles[0].Bounds != (Bounds{0, 0, 10, 10}) {
		t.Errorf("tile 0 bounds = %+v", tiles[0].Bounds)
	}
	// TODO(human): assert tiles[0].Points keeps input order: pt(1,1) then pt(2,2).
}

func TestSplitIntoTiles_DropsEmptyCellsAndIndexesDensely(t *testing.T) {
	points := []las.Point{pt(15, 15), pt(1, 1)} // cells 3 and 0; cells 1,2 empty
	tiles, err := SplitIntoTiles(context.Background(), points, grid2x2(t), 4)
	skipIfTODO(t, err)
	if err != nil {
		t.Fatal(err)
	}
	if len(tiles) != 2 || tiles[0].Cell != 0 || tiles[1].Cell != 3 || tiles[1].Index != 1 {
		t.Fatalf("tiles = %+v", tiles)
	}
}

func TestSplitIntoTiles_DeterministicAcrossWorkerCounts(t *testing.T) {
	g, _ := NewGrid(0, 0, 100, 100, 7)
	points := make([]las.Point, 0, 10_000)
	for i := range 10_000 {
		points = append(points, pt(float64(i*37%100), float64(i*91%100)))
	}
	want, err := SplitIntoTiles(context.Background(), points, g, 1)
	skipIfTODO(t, err)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range []int{2, 3, 8, 64} {
		got, err := SplitIntoTiles(context.Background(), points, g, w)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("workers=%d produced a different result than workers=1", w)
		}
	}
}

func TestSplitIntoTiles_RespectsCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	points := make([]las.Point, 100_000)
	_, err := SplitIntoTiles(ctx, points, grid2x2(t), 4)
	skipIfTODO(t, err)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestSplitIntoTiles_RejectsInvalidWorkers(t *testing.T) {
	_, err := SplitIntoTiles(context.Background(), []las.Point{pt(1, 1)}, grid2x2(t), 0)
	skipIfTODO(t, err)
	if err == nil {
		t.Fatal("expected error for workers=0")
	}
}

func TestSplitIntoTiles_EmptyInput(t *testing.T) {
	tiles, err := SplitIntoTiles(context.Background(), nil, grid2x2(t), 4)
	skipIfTODO(t, err)
	if err != nil || len(tiles) != 0 {
		t.Fatalf("tiles=%v err=%v", tiles, err)
	}
}

// TODO(human): add a benchmark, e.g. BenchmarkSplitIntoTiles with 5M points and workers=1..NumCPU.
