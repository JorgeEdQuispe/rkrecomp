package main

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	hammerLife      = 20 * .08
	chaosHammerLife = 28 * .06
)

func (s *scene) drawHammerBurst(pos rl.Vector3, reach, age float32, chaos bool) {
	kind := hammerBurst
	if chaos {
		kind = chaosHammerBurst
	}
	core, ring := s.actor.effect(kind), s.actor.effect(hammerRing)
	drawLuminous(func() {
		if core != nil && age < core.skin.Duration() {
			alpha := min(1, (core.skin.Duration()-age)*6)
			tint := rl.NewColor(255, 133, 76, 128)
			if chaos {
				tint = rl.NewColor(255, 224, 163, 204)
			}
			tint.A = uint8(float32(tint.A) * alpha)
			core.draw(effectTransform(pos, 0, reach/3.5), 0, age, tint)
		}
		if ring != nil && age < ring.skin.Duration() {
			alpha := min(1, (ring.skin.Duration()-age)*6)
			ring.draw(effectTransform(pos, 0, reach/2.67), 0, age, rl.Fade(rl.White, .78*alpha))
		}
	})
}

type gripIce struct {
	Base   rl.Vector3
	Height float32
}

func (g gripIce) size() float32 { return max(.37, min(.96, g.Height/2.5)) }

// Bodies are released when the hold ends or is interrupted. Tie the ice
// to the actual grip clip so it also vanishes on a fall or a cancellation.
func (s *scene) drawGripIce() {
	a := s.actor
	d := &s.level.duel
	if a.class.id != "mage" || s.activeActor() != a || a.motion == nil || d.playerWait <= 0 {
		return
	}
	move := a.motion.state
	if move != frontGrip && move != backGrip {
		return
	}
	kind := mageFreeze
	if move == backGrip {
		kind = mageStab
	}
	g := s.level.combatFX.grip
	e := a.effect(kind)
	if e == nil || g.Height <= 0 {
		return
	}
	clip := a.motion.play.Name()
	duration := a.motion.play.ClipTime(clip)
	if duration <= 0 {
		return
	}
	t := float32(a.motion.time) / duration
	if t <= .06 || t >= .97 {
		return
	}
	age := (t - .06) / .91 * e.model.Duration()
	alpha := min(1, (t-.06)*14, (.97-t)*6)
	size := g.size()
	p := g.Base
	p.Y -= .48 * size * (1 - alpha)
	drawLuminous(func() {
		e.draw(effectTransform(p, s.poseFacing(), size), age, age, rl.Fade(rl.NewColor(122, 210, 255, 255), .34*alpha))
	})
}
