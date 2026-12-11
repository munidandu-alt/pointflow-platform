// Command lasgen writes a synthetic powerline-corridor .las file for local seeding:
// ground, three conductors sagging between towers, and trees — some close enough to encroach.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"

	"github.com/munidandu-alt/pointflow-platform/services/tile-worker/internal/las"
)

func main() {
	out := flag.String("out", "sample.las", "output path")
	length := flag.Float64("length", 300, "corridor length in metres")
	seed := flag.Uint64("seed", 42, "random seed")
	flag.Parse()

	const ox, oy = 321000.0, 5823000.0 // realistic-looking projected (MGA55) origin
	rng := rand.New(rand.NewPCG(*seed, *seed))
	var pts []las.Point

	for x := 0.0; x <= *length; x += 1 { // ground
		for y := 0.0; y <= 60; y += 1 {
			pts = append(pts, las.Point{X: ox + x, Y: oy + y, Z: rng.Float64() * 0.3, Classification: las.ClassGround})
		}
	}
	span := 100.0
	for _, wy := range []float64{28, 30, 32} { // conductors with catenary-ish sag between towers
		for x := 0.0; x <= *length; x += 0.5 {
			t := math.Mod(x, span) / span
			z := 20 - 4*t*(1-t)*2 // 2 m sag mid-span
			pts = append(pts, las.Point{X: ox + x, Y: oy + wy, Z: z, Classification: las.ClassWireConductor})
		}
	}
	for i := range 40 { // trees: crowns of high vegetation; every 5th tree grows into the wires
		cx, cy := rng.Float64()**length, 15+rng.Float64()*30
		top := 8 + rng.Float64()*6
		if i%5 == 0 {
			top = 17.5
		}
		for range 400 {
			r := rng.Float64() * 3
			a := rng.Float64() * 2 * math.Pi
			pts = append(pts, las.Point{X: ox + cx + r*math.Cos(a), Y: oy + cy + r*math.Sin(a),
				Z: top - rng.Float64()*4, Classification: las.ClassHighVegetation})
		}
	}

	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	w := bufio.NewWriter(f)
	if err := las.Write(w, pts, 0.001); err != nil {
		log.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %d points to %s\n", len(pts), *out)
}
