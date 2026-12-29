package main

import rl "github.com/gen2brain/raylib-go/raylib"

func (s *scene) playerDrawPos() rl.Vector3 {
	pos := s.pos
	if s.onFloor {
		pos.Y += s.stepOffset
	}
	return pos
}

// Ground collision uses the centre of the player. For the model, blend the
// two tread heights while its footprint straddles a riser. This gives the
// same pose going up, coming down or stopping halfway across the edge.
func (g *geometry) stairOffset(pos rl.Vector3) float32 {
	const radius = .30 // half the depth of an Icefield stair tread
	var offset float32
	for _, axis := range [...]rl.Vector3{{X: 1}, {Z: 1}} {
		var adjustment float32
		for _, sign := range [...]float32{-1, 1} {
			dir := rl.Vector3Scale(axis, sign)
			probe := rl.Vector3Add(pos, rl.Vector3Scale(dir, radius))
			const probeHeight = maxStepUp + .01
			probe.Y += probeHeight
			tread := g.hitWithin(probe, down, 2*probeHeight)
			rise := tread.Point.Y - pos.Y
			if !tread.Hit || abs32(tread.Normal.Y) < .98 || abs32(rise) < .025 || abs32(rise) > maxStepUp {
				continue
			}
			// Cast from the low side into the vertical face. A ledge with
			// no reachable neighbour (or a slope with no riser) stays exact.
			from := pos
			if rise < 0 {
				from = probe
				dir = rl.Vector3Negate(dir)
			}
			from.Y = pos.Y + rise*.5
			edge := g.hitWithin(from, dir, radius+.0001)
			if !edge.Hit || abs32(edge.Normal.Y) > .25 {
				continue
			}
			overlap := radius - edge.Distance
			if rise < 0 {
				overlap = edge.Distance
			}
			adjustment += rise * .5 * max(0, min(1, overlap/radius))
		}
		// Both axes can see the same diagonal edge; do not count it twice.
		if abs32(adjustment) > abs32(offset) {
			offset = adjustment
		}
	}
	return offset
}
