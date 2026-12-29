package main

import rl "github.com/gen2brain/raylib-go/raylib"

// These events have their own texture timelines. An afterglow never
// re-opens an attack window. The archer plants the ray at the hit point.
const archerRayTime = 30 * .05
const transformSpinTime = 18 * .08
const transformRaysTime = 17 * .06

func (s *scene) drawChaosEffects() {
	id, f := s.actor.class.id, &s.level.combatFX
	if f.ringLeft > 0 {
		switch {
		case id == "mage" && f.ringRadius == prayerRadius:
			s.drawPrayer(f.ringCenter, prayerSeconds-f.ringLeft, &f.prayerFloor)
		case id == "blacksmith":
			s.drawHammerBurst(f.ringCenter, f.ringRadius, chaosHammerLife-f.ringLeft, true)
		case id == "battlebow" && f.ringRadius == chaosMeleeReach:
			if ray := s.actor.effect(archerRay); ray != nil {
				age := float32(archerRayTime) - f.ringLeft
				drawLuminous(func() {
					scale := f.ringRadius / 1.57
					ray.draw(placedModel(rl.MatrixScale(scale, 1, scale), f.ringCenter, 0), 0, age, rl.Fade(rl.White, .54*min(1, f.ringLeft*8)))
				})
			} else {
				f.drawChaosRing(archerRayTime)
			}
		default:
			f.drawChaosRing(.4)
		}
	}
	a := s.activeActor()
	if a == s.actor || a.motion == nil {
		return
	}
	// The local level and both duel views share the same remaining time.
	// Longer scripted previews start already in Chaos and skip the burst.
	age := float32(chaosDuration) - s.level.chaosTime()
	if m := s.level.waves; m != nil {
		age += m.chaosBonus
	}
	if age >= 0 && age < transformSpinTime {
		spin, rays := s.actor.effect(changeSpin), s.actor.effect(changeRays)
		if spin != nil || rays != nil {
			pos := rl.Vector3Add(s.playerDrawPos(), up)
			drawLuminous(func() {
				if age < transformRaysTime {
					rays.draw(effectTransform(pos, 0, 1), 0, age, rl.Fade(rl.White, .56*min(1, (transformRaysTime-age)*8)))
				}
				spin.draw(effectTransform(pos, 0, 1), age, age, rl.Fade(rl.White, .25*min(1, (transformSpinTime-age)*6)))
			})
		}
	}
	state := a.motion.state
	if id == "mage" && (state == defending || state >= firstGuardStep && state < firstGuardStep+8) {
		shield := s.actor.effect(chaosShield)
		if palm, ok := a.motion.play.BonePose("Weapon01_ON"); ok && shield != nil {
			yaw := s.poseFacing()
			pos := a.posePoint(palm, s.playerDrawPos(), yaw)
			pos = rl.Vector3Subtract(pos, rl.Vector3Scale(cameraDirection(float64(yaw)*rl.Deg2rad, 0), .12))
			// Two concentric ripples keep the source at the palm even while
			// the outer edge of the barrier is fading.
			t := float32(a.motion.time)
			drawLuminous(func() {
				shield.draw(effectTransform(pos, yaw, 2.65), 0, t, rl.White)
				shield.draw(effectTransform(pos, yaw, 1.35), 0, t+.45*shield.skin.Duration(), rl.NewColor(145, 238, 255, 212))
			})
		}
	}
}

func (f *combatEffects) drawChaosRing(duration float32) {
	t := 1 - f.ringLeft/duration
	rl.DrawCircle3D(rl.Vector3Add(f.ringCenter, rl.Vector3Scale(up, .08)), max(.05, t*f.ringRadius), rl.NewVector3(1, 0, 0), 90, rl.Fade(f.ringTint, 1-t))
}
