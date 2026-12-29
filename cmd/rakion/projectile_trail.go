package main

import rl "github.com/gen2brain/raylib-go/raylib"

const trailAfterImpact float32 = .14

// Position and velocity at the head of the trail. Once the projectile
// hits, the head stays there and the tail catches up and fades away.
type projectileTrail struct {
	weapon        string
	pos, velocity rl.Vector3
	age, after    float32
}

func (p projectileTrail) past(lag float32) rl.Vector3 {
	point := rl.Vector3Subtract(p.pos, rl.Vector3Scale(p.velocity, lag))
	if p.weapon == "Axe" || p.weapon == "Bow" {
		point.Y -= .5 * flightGravity * lag * lag
	}
	return point
}

type ribbonPoint struct {
	center, edge rl.Vector3
	intensity    float32
}

func (p projectileTrail) draw(camera rl.Camera3D, lights *sceneLights, tint rl.Color) {
	speed := rl.Vector3Length(p.velocity)
	fade := 1 - p.after/trailAfterImpact
	if speed < .01 || fade <= 0 || p.age <= 0 {
		return
	}
	// Keep a few metres visible at game-camera distance. Don't extend
	// behind the player's hand during the first frames of the throw.
	reach := min(p.age, .17, 4/speed) * fade
	var points [9]ribbonPoint
	for i := range points {
		t := float32(i) / float32(len(points)-1)
		lag := reach * (1 - t)
		pos := p.past(lag)
		tangent := p.velocity
		if p.weapon == "Axe" || p.weapon == "Bow" {
			tangent.Y += flightGravity * lag
		}
		side := rl.Vector3CrossProduct(tangent, rl.Vector3Subtract(camera.Position, pos))
		if rl.Vector3LengthSqr(side) < .00001 {
			side = rl.Vector3CrossProduct(rl.Vector3Subtract(camera.Target, camera.Position), camera.Up)
		}
		side = rl.Vector3Normalize(side)
		if i > 0 && rl.Vector3DotProduct(side, points[i-1].edge) < 0 {
			side = rl.Vector3Negate(side)
		}
		// Close the ribbon at the nose instead of leaving a flat cut
		// across the arrowhead or the spinning star.
		width := (.014 + .09*t) * min(1, (1-t)*9) * fade
		points[i] = ribbonPoint{pos, rl.Vector3Scale(side, width), t * fade}
	}

	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	// Soft coloured edges stay visible against snow; the thin bright
	// centre reads against dark scenery. Both follow the same curve.
	drawTrailRibbon(points[:], 1, tint)
	rl.BeginBlendMode(rl.BlendAdditive)
	drawTrailRibbon(points[:], .30, rl.NewColor(252, 246, 223, 255))
	if lights != nil {
		// Seen end-on from the aiming camera, the ribbon can project to
		// a single point. Leave a glint there rather than losing the shot.
		rl.DrawBillboard(camera, lights.glowTexture(), p.pos, .32*fade, rl.Fade(tint, .74*fade))
	}
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

func drawTrailRibbon(points []ribbonPoint, width float32, tint rl.Color) {
	vertex := func(pos rl.Vector3, intensity float32) {
		rl.Color4ub(tint.R, tint.G, tint.B, uint8(225*intensity))
		rl.Vertex3f(pos.X, pos.Y, pos.Z)
	}
	rl.Begin(rl.Triangles)
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		for _, sign := range [...]float32{-1, 1} {
			vertex(a.center, a.intensity)
			vertex(rl.Vector3Add(a.center, rl.Vector3Scale(a.edge, width*sign)), 0)
			vertex(rl.Vector3Add(b.center, rl.Vector3Scale(b.edge, width*sign)), 0)
			vertex(a.center, a.intensity)
			vertex(rl.Vector3Add(b.center, rl.Vector3Scale(b.edge, width*sign)), 0)
			vertex(b.center, b.intensity)
		}
	}
	rl.End()
}
