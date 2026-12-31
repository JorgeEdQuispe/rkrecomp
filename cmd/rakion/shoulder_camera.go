package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const restingPitch = .23
const restingShoulderOffset = .27
const cameraAimHold = .22 // seconds of uninterrupted charge before moving the camera

// Height is measured in world units above the feet.
type shoulderFraming struct {
	distance, height, side, aim float32
	stridePullback              float32
	inset                       float32 // fraction of the shoulder offset lost at a corner
	offset                      rl.Vector3
}

func (s *scene) scrollCamera(wheel float32) {
	if wheel == 0 {
		return
	}
	if s.shoulderCamera() {
		s.shoulderZoomSteps = max(-8, min(8, s.shoulderZoomSteps+wheel))
	} else {
		s.radius = max(.5, min(9000, s.radius*float32(math.Exp(-.12*float64(wheel)))))
	}
}

// Try the free space along the first obstructing surface before retracting
// the boom. Recheck the blended direction as another wall can close a corner.
func (s *scene) cameraWallClearance(origin, ray rl.Vector3, desired, dt float32, shoulder bool) (rl.Vector3, float32) {
	length := rl.Vector3Length(ray)
	if length == 0 {
		return ray, desired
	}
	dir := rl.Vector3Scale(ray, 1/length)
	hit := s.level.hitWithin(origin, dir, length+.2)
	deflection := rl.Vector3{}
	if shoulder && s.framing.aim < .01 && hit.Hit && hit.Distance < min(3, length*.65) {
		tangent := rl.Vector3Subtract(dir, rl.Vector3Scale(hit.Normal, rl.Vector3DotProduct(dir, hit.Normal)))
		if abs32(hit.Normal.Y) < .55 {
			tangent.Y = 0 // a vertical wall is not a reason to climb
		}
		along := rl.Vector3Scale(tangent, min(3, length-hit.Distance))
		if rl.Vector3Length(along) > .5 {
			stopped := rl.Vector3Scale(dir, max(.15, hit.Distance-.25))
			candidate := rl.Vector3Normalize(rl.Vector3Add(stopped, along))
			deflection = rl.Vector3Subtract(candidate, dir)
		}
	}
	if !s.cameraFollowing || !shoulder {
		s.cameraDeflection = deflection
	} else {
		s.cameraDeflection = rl.Vector3Lerp(s.cameraDeflection, deflection, float32(-math.Expm1(-12*float64(dt))))
	}
	if rl.Vector3LengthSqr(s.cameraDeflection) > .000001 {
		dir = rl.Vector3Normalize(rl.Vector3Add(dir, s.cameraDeflection))
		ray = rl.Vector3Scale(dir, length)
		hit = s.level.hitWithin(origin, dir, length+.2)
	}
	if !hit.Hit {
		return ray, desired
	}
	padding := float32(.2)
	if shoulder {
		// At grazing angles a fixed setback along the ray leaves the
		// eye almost flush with the wall.
		padding = max(padding, .1/max(.05, abs32(rl.Vector3DotProduct(dir, hit.Normal))))
	}
	return ray, min(desired, max(.15, desired*(hit.Distance-padding)/length))
}

func (s *scene) updateShoulderFraming(dt float32) {
	actor := s.activeActor()
	height := float32(1.8)
	if actor.motion != nil && actor.motion.standingHeight > 0 {
		height = actor.motion.standingHeight
	}
	lens := float32(math.Tan(float64(s.cameraFOV())*math.Pi/360) / math.Tan(defaultFieldOfView*math.Pi/360))
	// Fit the jump arc and the deck in the exploration shot before takeoff.
	distance := max(7.1, 3.65*height) / min(1, lens)
	frame := shoulderFraming{distance: distance, height: max(1, .67*height) + .15, side: restingShoulderOffset}
	if s.jumping && s.cameraFollowing {
		frame.stridePullback = s.framing.stridePullback
	} else if m := actor.motion; m != nil {
		// A throw can replace the stride animation while the player is still running.
		if m.state == striding || m.aiming && (m.aimTravel.X != 0 || m.aimTravel.Z != 0) {
			frame.stridePullback = .05 + .05*m.sprintBlend
		}
	}
	duel := &s.level.duel
	cast := &s.level.cast
	aim := s.usingSight() && (duel.bowDrawn && duel.bowHeld >= cameraAimHold ||
		cast.charging != noSpell && cast.held >= cameraAimHold)
	if aim {
		frame.distance = .90 * max(1.38, .93*height)
		frame.height, frame.side, frame.aim = .85*height, .40, 1
		// A drawn bow puts the archer's head well to one side of the
		// root. Track that pose so neither shoulder crops out her face.
		if actor.motion != nil {
			if bone, ok := actor.motion.play.BonePose("Head"); ok {
				p := actor.posePoint(bone, rl.Vector3{}, s.poseFacing())
				frame.offset = rl.NewVector3(p.X, 0, p.Z)
				frame.height = p.Y
			}
		}
	} else {
		frame.distance *= 1 + frame.stridePullback
	}
	// Keep the over-shoulder crop when a wider lens is selected. Split
	// the adjustment between distance and height so the eye stays behind
	// the character even at the widest setting.
	frame.distance /= float32(math.Sqrt(float64(lens)))
	if s.shoulderZoomSteps != 0 {
		frame.distance = max(.9, frame.distance*float32(math.Exp(-.12*float64(s.shoulderZoomSteps))))
	}
	frame.height += max(0, lens-1) * .28 * height
	if g := s.splitRound(); g != nil && g.aspect > 0 {
		// Keep the shoulder inside a narrow viewport even when the boom
		// is pushed up to the player's back. Do not bend their shot ray.
		frame.side *= min(1, g.aspect*lens/1.50)
	}
	if s.leftShoulder {
		frame.side = -frame.side
	}
	f := &s.framing
	if !s.cameraFollowing || f.distance == 0 {
		*f = frame
		return
	}
	t := float32(-math.Expm1(-12 * float64(dt)))
	f.distance += (frame.distance - f.distance) * t
	f.height += (frame.height - f.height) * t
	f.side += (frame.side - f.side) * t
	f.aim += (frame.aim - f.aim) * t
	f.inset *= 1 - t
	f.stridePullback = frame.stridePullback
	f.offset = rl.Vector3Lerp(f.offset, frame.offset, t)
}

// Probe both sides at knee height. A clear view of the head alone can
// still leave the rest of the body behind a railing.
func (g *geometry) lowerClearance(low, pivot, rayToEye rl.Vector3, desired, clearance float32) float32 {
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(up, rayToEye))
	for _, side := range [...]float32{-.24, .24} {
		from := rl.Vector3Add(low, rl.Vector3Scale(right, side))
		eye := rl.Vector3Add(pivot, rl.Vector3Scale(rayToEye, clearance/desired))
		ray := rl.Vector3Subtract(eye, from)
		length := rl.Vector3Length(ray)
		if hit := g.hitWithin(from, rl.Vector3Normalize(ray), length); hit.Hit {
			clearance = max(.15, clearance*hit.Distance/length-.2)
		}
	}
	return clearance
}

// A knee probe can catch the corner of a wall when the view straight
// behind the player is clear. Keep the camera on the chosen side and
// find the widest offset with room for the full boom.
func (s *scene) fitShoulder(low, pivot rl.Vector3, desired float32, blocked bool) (rl.Vector3, bool) {
	fits := func(fraction float32) (rl.Vector3, bool) {
		dir := s.shoulderBoom(s.framing.side * fraction)
		ray := rl.Vector3Scale(dir, desired)
		return ray, !s.level.hitWithin(pivot, dir, desired+.2).Hit &&
			s.level.lowerClearance(low, pivot, ray, desired, desired) == desired
	}
	if !blocked {
		// Check the path back out too. A column can lie between two
		// clear positions.
		return fits(1 - s.framing.inset)
	}
	best, ok := fits(0)
	if !ok {
		return rl.Vector3{}, false
	}
	clear, wall := float32(0), float32(1)
	for range 7 {
		mid := (clear + wall) / 2
		if ray, ok := fits(mid); ok {
			clear, best = mid, ray
		} else {
			wall = mid
		}
	}
	s.framing.inset = 1 - clear
	return best, true
}

func (s *scene) shoulderBoom(side float32) rl.Vector3 {
	pitch := s.pitch
	back := cameraDirection(s.yaw, pitch)
	// Offset along screen-right even when looking almost straight down.
	right := cameraDirection(s.yaw+math.Pi/2, 0)
	boom := rl.Vector3Add(back, rl.Vector3Scale(right, side))
	// Looking down over a ledge leaves the player lower in frame, so
	// their head doesn't cover the patch of ground being inspected.
	downLook := float32(max(0, math.Sin(pitch)))
	screenUp := rl.Vector3CrossProduct(back, right)
	return rl.Vector3Normalize(rl.Vector3Add(boom, rl.Vector3Scale(screenUp, .18*downLook*downLook)))
}
