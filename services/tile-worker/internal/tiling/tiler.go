package tiling

import (
	"context"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/las"
)

// SplitIntoTiles partitions points into the non-empty cells of grid using a bounded pool of at most
// `workers` goroutines.
//
// TODO(human): implement (a) the errgroup bounded worker pool.
//
// Required behaviour (pinned by tiler_test.go):
//   - workers < 1 -> return a non-nil error (no panic).
//   - Use golang.org/x/sync/errgroup: g, gctx := errgroup.WithContext(ctx); g.SetLimit(workers).
//     Split `points` into contiguous chunks (e.g. len(points)/workers, or a fixed chunk size) and bin
//     each chunk in its own goroutine via grid.CellOf(p.X, p.Y) into a chunk-local map/slice.
//     No shared mutable state between goroutines without synchronisation (`go test -race` must pass).
//   - Check gctx.Err() inside the loop so cancellation stops work; return ctx's error if cancelled.
//   - Merge the per-chunk results IN CHUNK ORDER so the points inside each tile keep their input order.
//     The output must be identical for any `workers` value (determinism test).
//   - Return only non-empty cells, sorted by CellID ascending, with Index = 0..N-1 (dense) and
//     Bounds = grid.CellBounds(cell). Empty input -> empty (non-nil or nil) slice, nil error.
//
// Hints: chunk results can live in a []map[CellID][]las.Point indexed by chunk number — each
// goroutine writes only its own slot, so no mutex is needed. Remember to capture loop variables
// correctly (Go 1.22+ per-iteration semantics make this easy).
func SplitIntoTiles(ctx context.Context, points []las.Point, grid Grid, workers int) ([]Tile, error) {
	_ = ctx
	_ = points
	_ = grid
	_ = workers
	return nil, ErrNotImplemented
}
