package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The subject can be a surviving teammate. Use the eye for this viewport,
// never a fade stored on a shared creature, a mesh or a spectator's body.
type actorSight struct {
	volume          viewVolume
	subject         *scene
	eye             rl.Vector3
	along, aim      rl.Vector3
	reach, selfFade float32
}

func (s *scene) actorView(camera rl.Camera3D) actorSight {
	subject := s.cameraSubject()
	a := actorSight{subject: subject, selfFade: s.cameraActorFade}
	if r := s.guide; r != nil && r.look.active {
		a.selfFade = r.look.fade
	}
	// J1 releases mouse capture when the menu opens. The same scene can
	// still be visible both there and in a second player's viewport.
	if !s.onFloor || s.level == nil || s.actor == nil || s.noclip != nil || s.showSector || s.lab || s.level.practiceFloor || s.level.waves != nil && s.level.waves.crowd != nil {
		return a
	}
	height := float32(1)
	if g := subject.activeActor(); g != nil && g.motion != nil && g.motion.standingHeight > 0 {
		height = max(.64, min(1.55, .57*g.motion.standingHeight))
	}
	a.eye = camera.Position
	focus := rl.Vector3Add(subject.playerDrawPos(), rl.Vector3{Y: height})
	axis := rl.Vector3Subtract(focus, a.eye)
	a.reach = floorDistance(focus, a.eye)
	if a.reach < .1 || a.reach > 24 {
		a.reach = 0
		return a
	}
	a.along = rl.Vector3Scale(axis, 1/a.reach)
	// With the shoulder camera, the reticle is to one side of the hero.
	// Measure both rays in horizontal metres, keeping their vertical slope.
	if n := floorDistance(camera.Target, a.eye); n > .1 {
		a.aim = rl.Vector3Scale(rl.Vector3Subtract(camera.Target, a.eye), 1/n)
	}
	return a
}

// Intersect the eye-to-chest line with the moving footprint. Feather at
// the sides and top of the body, including when it passes by the camera.
// A low Nak below the line, or a target beyond the hero, stays opaque.
func (a actorSight) cover(b movementBody) float32 {
	if a.reach == 0 {
		return 0
	}
	dx, dz := b.foot.X-a.eye.X, b.foot.Z-a.eye.Z
	d := dx*a.along.X + dz*a.along.Z
	if d >= a.reach || d <= -b.radius {
		return 0
	}
	weight := func(axis rl.Vector3, dist float32) float32 {
		sideways := abs32(dx*axis.Z - dz*axis.X)
		y := a.eye.Y + axis.Y*max(0, dist)
		penetration := min(b.radius+.34-sideways, b.foot.Y+b.height+.18-y, y+.18-b.foot.Y, a.reach-d, dist+b.radius)
		f := max(0, min(1, penetration/.44))
		return f * f * (3 - 2*f)
	}
	fade := .875 * weight(a.along, d)
	if fade < .75 && a.aim != (rl.Vector3{}) {
		fade = max(fade, .75*weight(a.aim, dx*a.aim.X+dz*a.aim.Z))
	}
	return fade
}

func (a actorSight) heroFade(b *scene) float32 {
	if b == a.subject {
		return a.selfFade
	}
	if a.reach == 0 {
		return 0
	}
	body := b.heroBody()
	body.foot = b.playerDrawPos()
	if g := b.activeActor(); g != nil && g.motion != nil && g.motion.standingHeight > 0 {
		body.height = g.motion.standingHeight
		body.radius = max(.4, .24*body.height)
	}
	return a.cover(body)
}

// The shader discards a subset of opaque samples. Quantize the uniform
// to the same 4x4 coverage and restore it before drawing the next body.
func (a actorSight) begin(l *sceneLights, b movementBody) bool {
	if l == nil || a.reach == 0 {
		return false
	}
	f := float32(math.Round(float64(a.cover(b)*16))) / 16
	if f == 0 {
		return false
	}
	l.scalar(l.cameraFade, f)
	return true
}
