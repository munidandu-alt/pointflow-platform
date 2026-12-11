package tiling

import "testing"

func TestNewGridDimensions(t *testing.T) {
	g, err := NewGrid(0, 0, 100, 40, 25)
	if err != nil {
		t.Fatal(err)
	}
	if g.Cols != 4 || g.Rows != 2 {
		t.Fatalf("cols/rows = %d/%d", g.Cols, g.Rows)
	}
	if _, err := NewGrid(0, 0, 1, 1, 0); err == nil {
		t.Fatal("expected error for zero cell size")
	}
}

func TestCellOfAndBounds(t *testing.T) {
	g, _ := NewGrid(1000, 2000, 1100, 2050, 50) // 2 cols x 1 row
	cases := []struct {
		x, y float64
		want CellID
	}{
		{1000, 2000, 0},
		{1049.99, 2049.9, 0},
		{1050, 2000, 1},
		{1100, 2050, 1}, // max edge clamps into last cell
		{999, 1999, 0},  // slightly outside clamps into first cell
	}
	for _, c := range cases {
		if got := g.CellOf(c.x, c.y); got != c.want {
			t.Errorf("CellOf(%v,%v) = %d, want %d", c.x, c.y, got, c.want)
		}
	}
	if b := g.CellBounds(1); b != (Bounds{1050, 2000, 1100, 2050}) {
		t.Fatalf("bounds = %+v", b)
	}
}
