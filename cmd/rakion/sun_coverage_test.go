package main

import (
	"image"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestSunCoverageOnSlope(t *testing.T) {
	ground := func(x, z float32) rl.Vector3 { return rl.NewVector3(x, 10+.2*x+.3*z, z) }
	a, b := ground(.5, .5), ground(31.5, .5)
	c, d := ground(31.5, 31.5), ground(.5, 31.5)
	// This strip covers one of four columns of subsamples. A centre-only
	// depth test misses it entirely. The terrain behind it is sloped.
	e, f := rl.NewVector3(10, 30, 2), rl.NewVector3(10.25, 30, 2)
	g, h := rl.NewVector3(10.25, 30, 30), rl.NewVector3(10, 30, 30)
	tris := [][3]rl.Vector3{{a, b, c}, {a, c, d}, {e, f, g}, {e, g, h}}
	atlas := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	r, step := bakeDirectSunTile(atlas, tris, 0, 0, 32, 0, 0)
	for _, z := range []int{15, 16} { // either side of a bake band boundary
		p := atlas.NRGBAAt(10, z)
		lower := float32(int(p.R)<<8|int(p.G))*step + r.W
		upper := float32(int(p.B)<<4|int(p.A&15))*(16*step) + r.W
		if p.A>>4 != 4 || abs32(upper-30) > 16*step || abs32(lower-ground(10.5, float32(z)+.5).Y) > step {
			t.Fatalf("z=%d: coverage %d/16, caster %.4f, ground %.4f", z, p.A>>4, upper, lower)
		}
	}
}
