package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
)

const rainCharge = .7

// The second throw is a square of nine stars seen head-on. Build its
// rows and columns in a plane perpendicular to the central ray. Even
// the top row points down at the shallowest allowed aim.
func starGrid(yaw, pitch float64) (rays [9]rl.Vector3) {
	const dip = 18 * math.Pi / 180
	angle := max(dip, min(1.45, pitch))
	spacing := float32(math.Tan(14 * math.Pi / 180))
	forward := rl.Vector3Negate(cameraDirection(yaw, angle))
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(forward, up))
	rise := rl.Vector3CrossProduct(right, forward)
	for i := range rays {
		offset := rl.Vector3Add(rl.Vector3Scale(right, spacing*float32(i%3-1)), rl.Vector3Scale(rise, spacing*float32(i/3-1)))
		rays[i] = rl.Vector3Normalize(rl.Vector3Add(forward, offset))
	}
	return rays
}

func rainOrigin(pos rl.Vector3) rl.Vector3 {
	return rl.Vector3Add(pos, rl.Vector3{Y: 1.65})
}

// Predict the backwards step from the same clip and walkable floor as the
// actual release. The scene copy keeps the player's position and state
// untouched. Opponents can still move before the stars leave the hand.
func (s *scene) rainSight() aimMarker {
	probe := *s
	if m := s.actor.motion; m != nil && m.play != nil {
		clip := strikeClip(fallingStars)
		if at, ok := m.play.ClipFlagTime(clip, "HIT_Flag", true); ok {
			probe.moveWithClip(clip, 0, at, float32(s.yaw)*rl.Rad2deg)
		}
	}
	from := rainOrigin(probe.pos)
	out := aimMarker{rain: true}
	for i, dir := range starGrid(s.yaw, s.pitch) {
		_, dist := s.firstShotContact(from, dir, s.shotRange())
		out.grid[i] = rl.Vector3Add(from, rl.Vector3Scale(dir, dist))
	}
	out.point = out.grid[4]
	return out
}

// Deliberate taps retain the five-shot burst. Holding the button after
// the first throw repeats once a second. Never start from a stale held
// button after changing weapons, pausing, guarding or getting hit.
func (d *encounter) starPress(dt float32, button attackButton, cancel bool) bool {
	if cancel {
		d.repeatStars = 0
		return false
	}
	if button.pressed {
		d.repeatStars = 0
		if button.held && !button.released && d.playerWait <= 0 && d.shurikenUsed < shurikenCapacity {
			d.repeatStars = 1
		}
		return true
	}
	if button.released || !button.held {
		d.repeatStars = 0
		return false
	}
	if d.repeatStars <= 0 {
		return false
	}
	d.repeatStars -= min(.05, dt)
	if d.repeatStars > 1e-5 {
		return false
	}
	d.repeatStars += 1
	return true
}
