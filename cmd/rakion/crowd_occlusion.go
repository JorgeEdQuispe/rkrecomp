package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A billboard is parallel to the image plane, so its depth is constant.
// Only discard a card when its entire projected crop lies behind opaque
// interiors in strictly nearer bins. Partial tiles and holes stay visible.
func (b *arenaCrowd) collectUncovered(eye, forward, right, up rl.Vector3, projection rl.Matrix) {
	const cols, rows = 64, 36
	var covered [rows]uint64
	for _, bin := range b.depthBins {
		if len(bin) == 0 {
			continue
		}
		next := covered
		for _, card := range bin {
			delta := rl.Vector3Subtract(card.center, eye)
			z := rl.Vector3DotProduct(delta, forward)
			if z <= 0.1 {
				b.instances = append(b.instances, card)
				continue
			}
			scaleX, scaleY := projection.M0*(cols*.5)/z, projection.M5*(rows*.5)/z
			left := (cols * .5) + (rl.Vector3DotProduct(delta, right)-card.span*.5)*scaleX
			bottom := (rows * .5) + (rl.Vector3DotProduct(delta, up)-card.span*.5)*scaleY
			sx, sy := card.span*scaleX, card.span*scaleY
			mask, y0, y1 := cardTiles(card.crop, left, bottom, sx, sy, false)
			hidden := true
			for y := y0; y < y1; y++ {
				if covered[y]&mask != mask {
					hidden = false
					break
				}
			}
			if hidden {
				b.hiddenCards++
				continue
			}
			b.instances = append(b.instances, card)
			mask, y0, y1 = cardTiles(b.solid[int(card.tile)], left, bottom, sx, sy, true)
			for y := y0; y < y1; y++ {
				next[y] |= mask
			}
		}
		covered = next
	}
}

// Round outwards for a potentially visible crop, inwards for an occluder.
// The guard band also absorbs CPU/GPU rounding at a shared screen edge.
func cardTiles(rect rl.Vector4, left, bottom, sx, sy float32, inside bool) (uint64, int, int) {
	x0, y0 := float64(left+sx*rect.X), float64(bottom+sy*rect.Y)
	x1, y1 := float64(left+sx*rect.Z), float64(bottom+sy*rect.W)
	if inside {
		x0, y0 = math.Ceil(x0+.01), math.Ceil(y0+.01)
		x1, y1 = math.Floor(x1-.01), math.Floor(y1-.01)
	} else {
		x0, y0 = math.Floor(x0-.01), math.Floor(y0-.01)
		x1, y1 = math.Ceil(x1+.01), math.Ceil(y1+.01)
	}
	l, r := max(0, int(x0)), min(64, int(x1))
	if l >= r {
		return 0, 0, 0
	}
	return ((uint64(1) << (r - l)) - 1) << l, max(0, int(y0)), min(36, int(y1))
}
