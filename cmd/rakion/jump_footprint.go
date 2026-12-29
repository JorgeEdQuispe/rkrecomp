package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Project straight below the soles. Air control lets the player stop or
// reverse at any time, so this marks current alignment rather than guessing
// where the player will steer next.
func (s *scene) drawJumpFootprint() {
	floor := s.level.hitWithin(rl.Vector3Add(s.pos, rl.NewVector3(0, .05, 0)), down, 12)
	if !floor.Hit || abs32(floor.Normal.Y) < .55 {
		return
	}
	n := floor.Normal
	if n.Y < 0 {
		n = rl.Vector3Negate(n)
	}
	center := rl.Vector3Add(floor.Point, rl.Vector3Scale(n, .015))
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(n, rl.Vector3{Z: 1}))
	forward := rl.Vector3CrossProduct(n, right)
	const segments = 32
	var strip [2 * (segments + 1)]rl.Vector3
	for i := 0; i <= segments; i++ {
		sine, cosine := math.Sincos(2 * math.Pi * float64(i) / segments)
		radial := rl.Vector3Add(rl.Vector3Scale(right, float32(cosine)), rl.Vector3Scale(forward, float32(sine)))
		strip[2*i] = rl.Vector3Add(center, rl.Vector3Scale(radial, .22))
		strip[2*i+1] = rl.Vector3Add(center, rl.Vector3Scale(radial, .26))
	}
	rl.DrawTriangleStrip3D(strip[:], rl.NewColor(255, 231, 167, 220))
}
