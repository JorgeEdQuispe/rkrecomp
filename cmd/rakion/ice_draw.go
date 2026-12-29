package main

import rl "github.com/gen2brain/raylib-go/raylib"

func (s *scene) drawIce() {
	f := &s.level.combatFX
	v := &f.ice
	crystal := s.actor.effect(iceSpine)
	elapsed := v.duration() - f.groundLeft
	rl.DrawRenderBatchActive()
	rl.DisableBackfaceCulling()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	for i := range int(v.Lines) {
		for j, p := range v.Point[i] {
			age := elapsed - float32(j)*v.Interval
			if age < 0 || age >= iceDuration {
				continue
			}
			alpha := min(1, (iceDuration-age)*5)
			if crystal == nil {
				rl.DrawCylinderEx(p, rl.Vector3Add(p, rl.Vector3{Y: 1.6 * min(1, .25+age*3)}), .24, 0, 5, rl.Fade(rl.SkyBlue, alpha))
				continue
			}
			yaw := v.angle(i) + float32(132*j+73*i)
			p.Y -= .4 * (1 - alpha)
			mat := effectTransform(p, yaw, .64)
			crystal.draw(mat, age, age, rl.Fade(rl.White, .78*alpha))
		}
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableDepthMask()
	rl.EnableBackfaceCulling()
}
