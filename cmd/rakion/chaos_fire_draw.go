package main

import rl "github.com/gen2brain/raylib-go/raylib"

func (s *scene) drawChaosFire(camera rl.Camera3D) {
	v := &s.level.combatFX.fire.view
	held := s.level.duel.chaos.charge
	charging := held > 0 && s.actor.class.id == "mage" && s.activeActor() != s.actor
	if !v.visible() && !charging {
		return
	}
	e := s.actor.effect(chaosFireball)
	s.actor.loadSpellTextures()
	glow := s.actor.spellTextures[1]
	drawLuminous(func() {
		orb := func(p rl.Vector3, age, size float32) {
			if e != nil {
				e.draw(effectTransform(p, age*210, size), age, age, rl.White)
			} else {
				rl.DrawSphere(p, .13*size, rl.Orange)
			}
			if glow.ID != 0 {
				rl.DrawBillboard(camera, glow, p, .56*size, rl.NewColor(255, 188, 125, 215))
			}
		}
		if charging {
			a := s.activeActor()
			if palm, ok := a.motion.play.BonePose("Weapon01_ON"); ok {
				pos := a.posePoint(palm, s.playerDrawPos(), s.poseFacing())
				orb(pos, held, .34+.65*min(1, held/chaosChargeTime))
			}
		}
		for _, b := range v.Bolts {
			if !b.Flying && b.Flash == 0 {
				continue
			}
			life := float32(1)
			if !b.Flying {
				life = b.Flash / chaosBoltFlash
			}
			tail := rl.Vector3Lerp(b.Pos, b.Tail, life)
			if rl.Vector3DistanceSqr(tail, b.Pos) > .0001 {
				rl.DrawCylinderEx(tail, b.Pos, .008, .088, 6, rl.Fade(rl.Orange, .36*life))
				rl.DrawCylinderEx(tail, b.Pos, .008, .04, 6, rl.Fade(rl.White, .53*life))
			}
			if b.Flying {
				orb(b.Pos, v.Age, 1.2)
			} else if glow.ID != 0 {
				rl.DrawBillboard(camera, glow, b.Pos, 1.2+1.25*(1-life), rl.Fade(rl.Orange, life))
				rl.DrawBillboard(camera, glow, b.Pos, .8, rl.Fade(rl.White, life))
			}
		}
	})
}
