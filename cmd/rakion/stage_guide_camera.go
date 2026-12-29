package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The recording supplies precise aim at 20 Hz, including abrupt changes of
// target. Only the spectator's eye interpolates. Walking, shots, the reticle
// and the frame handed to a player all use the unmodified recording.
type guideLook struct {
	active               bool
	victory              rl.Camera3D
	pos, deflection      rl.Vector3
	yaw, pitch           float64
	distance, hold, fade float32
}

func (r *stageGuide) playbackCamera(dt float32) rl.Camera3D {
	s, look := r.world, &r.look
	if r.manual || r.lesson != nil || len(r.tracks) != 1 || r.fail != "" || !s.shoulderCamera() {
		look.active = false
		return s.viewCamera()
	}
	// A victory freezes the last attack, which can aim into a wall or
	// straight up. Reframe only this still. Rewinds clear the saved shot.
	if r.finished() {
		if look.victory.Fovy == 0 {
			*look = guideLook{active: true, victory: s.guideVictoryCamera()}
		}
		return look.victory
	}
	if r.paused || r.seek > r.next || !s.cameraFollowing {
		look.active = false
		return s.viewCamera()
	}
	if !look.active || rl.Vector3DistanceSqr(s.pos, look.pos) > 9 {
		// Start, seek or portal. Never pan through a different room.
		*look = guideLook{active: true, pos: s.pos, yaw: s.yaw, pitch: s.pitch,
			distance: s.cameraDistance, hold: s.cameraObstructionHold, fade: s.cameraActorFade,
			deflection: s.cameraDeflection}
		return s.viewCamera()
	}
	look.pos = s.pos
	dt = min(.05, max(0, dt))
	elapsed := float64(dt) * min(2, math.Sqrt(guideRates[r.rate]))
	// Exponential easing reduces jitter on small corrections. Limit larger
	// turns and take the shortest arc across the +/- pi seam.
	blend := -math.Expm1(-18 * elapsed)
	limit := elapsed * (480 * math.Pi / 180)
	turn := math.Remainder(s.yaw-look.yaw, 2*math.Pi)
	look.yaw += max(-limit, min(limit, blend*turn))
	look.pitch += max(-limit/2, min(limit/2, blend*(s.pitch-look.pitch)))

	// An interpolated eye can hit a wall even if both endpoints are clear.
	// Reuse the player's framing, but resolve collisions at the rendered angle
	// and keep the boom's recovery independent of the recorded camera.
	eye := *s
	eye.yaw, eye.pitch = look.yaw, look.pitch
	eye.cameraDistance, eye.cameraObstructionHold = look.distance, look.hold
	eye.cameraDeflection, eye.cameraActorFade = look.deflection, look.fade
	eye.placeCamera(s, s.framing.distance, dt, true)
	look.distance, look.hold = eye.cameraDistance, eye.cameraObstructionHold
	look.deflection, look.fade = eye.cameraDeflection, eye.cameraActorFade
	return eye.viewCamera()
}

// Keep the full pose between the status bar and the timeline. Favor a
// three-quarter view with room behind the hero, including in a corner.
func (s *scene) guideVictoryCamera() rl.Camera3D {
	actor, feet, facing := s.activeActor(), s.playerDrawPos(), s.poseFacing()
	if actor.motion == nil || actor.motion.play == nil {
		return s.viewCamera()
	}
	height := actor.motion.standingHeight
	fov := float32(s.cameraFOV())
	slope := float32(math.Tan(float64(fov) * math.Pi / 360))
	side, above, below := slope*.78, slope*.68, slope*.42
	yaw := float64(facing)*math.Pi/180 + math.Pi
	// During the release she faces across her stance. Shooting from
	// behind her left shoulder would put a wing between eye and face.
	if actor == s.actor.chaosForm && actor.class.id == "battlebow" {
		switch actor.motion.play.Name() {
		case "Range_Shoot", "Range_Shoot_R":
			yaw -= math.Pi / 2
		}
	}
	sign := 1.0
	if s.leftShoulder {
		sign = -1
	}
	best, score := s.viewCamera(), math.Inf(-1)
	center := rl.Vector3Add(feet, rl.Vector3{Y: height * .5})
	bodies := s.victoryObstacles()
	head := rl.Vector3Add(feet, rl.Vector3{Y: height * .90})
	if bone, ok := actor.motion.play.BonePose("Head"); ok {
		head = actor.posePoint(bone, feet, facing)
	}
	ankles := rl.Vector3Add(feet, rl.Vector3{Y: height * .12})
	// Try low angles first. Elevated views clear railings and short walls.
	for _, pitch := range [...]float64{.16, .5, .85} {
		for _, offset := range [...]float64{30, -30, 0, 60, -60, 90, -90, 120, -120, 150, -150, 180} {
			angle := yaw + sign*offset*math.Pi/180
			dir := cameraDirection(angle, pitch)
			b, x, y := actor.projectPose(facing, -1, dir, side, side, above, below)
			d := max(b.depth+1.15, (b.right-b.left)/(2*side), (b.top-b.bottom)/(above+below))
			u, v := (b.left+b.right)/2, (b.bottom+b.top+(below-above)*d)/2
			target := rl.Vector3Add(feet, rl.Vector3Add(rl.Vector3Scale(x, u), rl.Vector3Scale(y, v)))
			eye := rl.Vector3Add(target, rl.Vector3Scale(dir, d))
			// Leave room behind the eye for the near plane. A view
			// along a wall can clear the center yet hide an entire arm.
			blocked := func(at rl.Vector3) bool {
				ray := rl.Vector3Subtract(eye, at)
				return s.level.hitWithin(at, rl.Vector3Normalize(ray), rl.Vector3Length(ray)+.22).Hit
			}
			if blocked(center) || blocked(head) || blocked(ankles) {
				continue
			}
			room := 1.0
			if hit := s.level.hitWithin(center, cameraDirection(angle+math.Pi, 0), 7); hit.Hit {
				room = float64(hit.Distance) / 7
			}
			value := room - pitch - math.Abs(math.Abs(offset)-30)/90
			arm := rl.Vector3Scale(x, .60)
			left, right := rl.Vector3Add(center, arm), rl.Vector3Subtract(center, arm)
			if blocked(left) || blocked(right) {
				value -= 2
			}
			for _, part := range [...]rl.Vector3{head, center, ankles, left, right} {
				// Scenic props can hide the pose without blocking movement.
				// Stop each sight line just in front of the hero.
				line := rl.Vector3Subtract(part, eye)
				if s.level.decorHit(rl.NewRay(eye, rl.Vector3Normalize(line)), rl.Vector3Length(line)*.96).Hit {
					value -= 2
					continue
				}
				for _, b := range bodies {
					if _, hit := b.ray(eye, line, .96); hit {
						value -= 2
						break
					}
				}
			}
			if value > score {
				score, best = value, rl.NewCamera3D(eye, target, up, fov, rl.CameraPerspective)
			}
		}
	}
	return best
}

// Combat can retain the pose at the instant an enemy died. The picture
// needs the current frame of its fall, including a golem's hands and knees.
// Sample that frame separately without touching the encounter's hit boxes.
func (s *scene) victoryObstacles() []contactBox {
	m := s.level.waves
	if m == nil {
		return nil
	}
	var bodies []contactBox
	for i := range m.enemies {
		c := &m.enemies[i]
		if c.motion == nil || c.motion.play == nil {
			continue
		}
		play := c.motion.play
		if c.enemyHP == 0 && c.time >= float64(play.ClipTime(c.clip)) {
			continue
		}
		placement := placedModel(c.model.Transform, c.pos, c.facing)
		bodies = posedBoxes(bodies, play, play.PoseAt(c.clip, c.time), placement)
	}
	return bodies
}

func (s *scene) showingGuideVictory() bool { return s.guide != nil && s.guide.look.victory.Fovy > 0 }
