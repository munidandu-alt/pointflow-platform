// Package tiling splits a survey's points into square XY tiles.
package tiling

import (
	"errors"
	"fmt"
	"math"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/las"
)

// ErrNotImplemented marks the human-owned TODO stubs in this service.
var ErrNotImplemented = errors.New("not implemented")

// CellID identifies a grid cell: row*Cols + col. Cells are numbered row-major from (MinX, MinY).
type CellID int

// Bounds is an axis-aligned XY rectangle [MinX, MaxX) x [MinY, MaxY).
type Bounds struct {
	MinX, MinY, MaxX, MaxY float64
}

// Grid is a fixed square grid covering the survey extent.
type Grid struct {
	OriginX, OriginY float64 // survey MinX, MinY
	CellSize         float64 // tileGridSizeMeters
	Cols, Rows       int
}

// NewGrid covers [minX,maxX] x [minY,maxY] with square cells of cellSize metres.
func NewGrid(minX, minY, maxX, maxY, cellSize float64) (Grid, error) {
	if cellSize <= 0 || math.IsNaN(cellSize) {
		return Grid{}, fmt.Errorf("tiling: cell size must be > 0, got %v", cellSize)
	}
	if maxX < minX || maxY < minY {
		return Grid{}, fmt.Errorf("tiling: invalid extent [%v,%v]x[%v,%v]", minX, maxX, minY, maxY)
	}
	cols := max(1, int(math.Ceil((maxX-minX)/cellSize)))
	rows := max(1, int(math.Ceil((maxY-minY)/cellSize)))
	return Grid{OriginX: minX, OriginY: minY, CellSize: cellSize, Cols: cols, Rows: rows}, nil
}

// CellOf returns the cell containing (x, y). Points on or beyond the max edge are clamped into the
// last row/column so every point inside the survey extent maps to exactly one cell.
func (g Grid) CellOf(x, y float64) CellID {
	col := clamp(int(math.Floor((x-g.OriginX)/g.CellSize)), 0, g.Cols-1)
	row := clamp(int(math.Floor((y-g.OriginY)/g.CellSize)), 0, g.Rows-1)
	return CellID(row*g.Cols + col)
}

// CellBounds returns the XY rectangle of cell id.
func (g Grid) CellBounds(id CellID) Bounds {
	row, col := int(id)/g.Cols, int(id)%g.Cols
	minX := g.OriginX + float64(col)*g.CellSize
	minY := g.OriginY + float64(row)*g.CellSize
	return Bounds{MinX: minX, MinY: minY, MaxX: minX + g.CellSize, MaxY: minY + g.CellSize}
}

// Tile is a non-empty grid cell and the points that fall in it.
type Tile struct {
	Index  int    // dense 0-based index across the survey's NON-EMPTY tiles (contract: tileIndex)
	Cell   CellID // position in the grid
	Bounds Bounds
	Points []las.Point
}

func clamp(v, lo, hi int) int { return min(max(v, lo), hi) }
