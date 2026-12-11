package tiling

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"golang.org/x/sync/errgroup"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/las"
)

// cancelCheckInterval is how many points a worker bins between cancellation checks.
const cancelCheckInterval = 4096

// SplitIntoTiles partitions points into the non-empty cells of grid using a bounded pool of at most
// `workers` goroutines.
//
// Points are split into contiguous chunks; each goroutine bins one chunk into its own map, so no
// locking is needed. Chunk results are merged in chunk order, which keeps every tile's points in
// input order and makes the output identical for any worker count. The result holds only non-empty
// cells, sorted by CellID, with dense Index values 0..N-1.
func SplitIntoTiles(ctx context.Context, points []las.Point, grid Grid, workers int) ([]Tile, error) {
	if workers < 1 {
		return nil, fmt.Errorf("tiling: workers must be >= 1, got %d", workers)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(points) == 0 {
		return []Tile{}, nil
	}

	chunkSize := (len(points) + workers - 1) / workers // ceil: at most `workers` chunks
	chunks := slices.Collect(slices.Chunk(points, chunkSize))
	binned := make([]map[CellID][]las.Point, len(chunks)) // binned[i] is written only by goroutine i

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(workers)
	for i, chunk := range chunks {
		g.Go(func() error {
			bins := make(map[CellID][]las.Point)
			for j, p := range chunk {
				if j%cancelCheckInterval == 0 {
					if err := gctx.Err(); err != nil {
						return err
					}
				}
				cell := grid.CellOf(p.X, p.Y)
				bins[cell] = append(bins[cell], p)
			}
			binned[i] = bins
			return nil
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	// Merge in chunk order so points within each tile keep their input order.
	merged := make(map[CellID][]las.Point)
	for _, bins := range binned {
		for cell, pts := range bins {
			merged[cell] = append(merged[cell], pts...)
		}
	}

	cells := slices.Sorted(maps.Keys(merged))
	tiles := make([]Tile, len(cells))
	for i, cell := range cells {
		tiles[i] = Tile{Index: i, Cell: cell, Bounds: grid.CellBounds(cell), Points: merged[cell]}
	}
	return tiles, nil
}
