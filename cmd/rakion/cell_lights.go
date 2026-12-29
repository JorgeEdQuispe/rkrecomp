package main

import rl "github.com/gen2brain/raylib-go/raylib"

// The circle stays at the arrival point while the creature is free to
// move. A recall leaves a separate disappearing image at the old position.
type cellLight struct {
	center              rl.Vector3
	start, scale        float32
	departing, friendly bool
}

const summonLife = 22 * .10
const departLife = 30 * .06

func (m *waveRun) cellLight(c *stageCreature, pos rl.Vector3, leaving bool) {
	if c.cellSlot == 0 {
		return
	}
	m = m.sharedField()
	scale := min(1.42, max(.48, c.foe().radius+.24))
	m.cellLights = append(m.cellLights, cellLight{center: pos, start: m.elapsed, scale: scale, departing: leaving, friendly: c.friendly})
}

func (m *waveRun) moveCellLight(c *stageCreature, old rl.Vector3) {
	m.cellLight(c, old, true)
	m.cellLight(c, c.pos, false)
}

func (m *waveRun) expireCellLights() {
	live := m.cellLights[:0]
	for _, v := range m.cellLights {
		limit := float32(summonLife)
		if v.departing {
			limit = departLife
		}
		if m.elapsed-v.start < limit {
			live = append(live, v)
		}
	}
	m.cellLights = live
}

func (s *scene) drawCellLights() {
	m := s.level.waves.sharedField()
	if m == nil || len(m.cellLights) == 0 {
		return
	}
	drawLuminous(func() {
		for _, v := range m.cellLights {
			age := m.elapsed - v.start
			tint := rl.NewColor(165, 228, 255, 255)
			if !v.friendly {
				tint = rl.NewColor(255, 154, 101, 255)
			}
			v.draw(s.actor, age, tint)
		}
	})
}

func (v cellLight) draw(actor *geometry, age float32, tint rl.Color) {
	draw := func(k effectKind, pos rl.Vector3, angle, size, intensity float32) {
		if art := actor.effect(k); art != nil && age >= 0 && age < art.skin.Duration() {
			alpha := intensity * min(1, (art.skin.Duration()-age)*6)
			art.draw(effectTransform(pos, angle, v.scale*size), 0, age, rl.Fade(tint, alpha))
		}
	}
	if v.departing {
		draw(departBeam, v.center, 0, 1, .9)
		return
	}
	p := rl.Vector3Add(v.center, rl.Vector3{Y: .05})
	draw(summonAura, p, age*65, .58, .72)
	draw(summonBase, p, 0, 1, .66)
	draw(summonBeam, p, 0, 1, .42)
}
