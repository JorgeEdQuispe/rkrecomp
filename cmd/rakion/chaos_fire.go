package main

import rl "github.com/gen2brain/raylib-go/raylib"

// The second fireball is faster than the ordinary pair. Its steering is
// limited, so a dash, another body or a corner can still intercept it.
const chaosBoltSpeed = 42
const chaosBoltFlash = .23

type flameView struct {
	Pos, Tail rl.Vector3
	Flash     float32
	Flying    bool
}

type firePair struct {
	Bolts [2]flameView
	Age   float32
}

func (v *firePair) flying() bool {
	return v.Bolts[0].Flying || v.Bolts[1].Flying
}

func (v *firePair) visible() bool {
	return v.flying() || v.Bolts[0].Flash > 0 || v.Bolts[1].Flash > 0
}

type guidedFire struct {
	view                firePair
	start, aim, side    rl.Vector3
	slot                int // target index, stable across reallocations of the wave
	duration, remainder float32
}

func (s *scene) fireVictim(slot int) *encounter {
	if slot < 0 {
		return nil
	}
	if m := s.level.waves; m != nil {
		if slot < len(m.enemies) {
			e := &m.enemies[slot]
			if !e.friendly && e.enemyHP > 0 {
				return &e.encounter
			}
		}
	} else if d := &s.level.duel; slot == 0 && d.active && d.enemyHP > 0 {
		return d
	}
	return nil
}

// A direct ray takes priority over soft lock. Only a visible body in
// front of the caster may acquire the reticle, including in a PC duel.
func (s *scene) guidedAim() (rl.Vector3, int) {
	from, dir := s.shotRay()
	direct, dist := s.firstShotContact(from, dir, bowRange)
	point := rl.Vector3Add(from, rl.Vector3Scale(dir, dist))
	slot := -1
	n := 1
	if m := s.level.waves; m != nil {
		n = len(m.enemies)
	}
	best := float32(1)
	for i := 0; i < n; i++ {
		e := s.fireVictim(i)
		if e == nil || direct != nil && e != direct {
			continue
		}
		if direct == nil {
			// Cheap cone rejection before posing an unselected creature.
			d := rl.Vector3Subtract(e.pos, s.pos)
			if rl.Vector3LengthSqr(d) > (bowRange+3)*(bowRange+3) || rl.Vector3DotProduct(d, dir) < -.02 {
				continue
			}
		}
		center := e.bodyAim()
		delta := rl.Vector3Subtract(center, from)
		along := rl.Vector3DotProduct(delta, dir)
		if along <= 0 || rl.Vector3LengthSqr(delta) > bowRange*bowRange {
			continue
		}
		lateral := rl.Vector3Subtract(delta, rl.Vector3Scale(dir, along))
		tolerance := .34 + .07*along
		score := rl.Vector3LengthSqr(lateral) / (tolerance * tolerance)
		if direct == nil && score >= best {
			continue
		}
		length := rl.Vector3Length(delta)
		if hit := s.level.hitWithin(from, rl.Vector3Scale(delta, 1/length), length); hit.Hit && hit.Distance < length {
			continue
		}
		best, point, slot = score, center, i
		if direct != nil {
			break
		}
	}
	return point, slot
}

func (s *scene) launchChaosFire() {
	point, slot := s.guidedAim()
	start, dir := s.shotRay()
	// Draw the charge in the palm. Begin travel on the near side of cover,
	// even when the hand animation extends through a thin wall.
	if a := s.activeActor(); a.motion != nil && a.motion.play != nil {
		if palm, ok := a.motion.play.BonePose("Weapon01_ON"); ok {
			hand := a.posePoint(palm, s.playerDrawPos(), s.poseFacing())
			path := rl.Vector3Subtract(hand, start)
			if _, end := s.firstShotContact(start, rl.Vector3Normalize(path), rl.Vector3Length(path)); end > .001 {
				start = rl.Vector3Add(start, rl.Vector3Scale(rl.Vector3Normalize(path), max(0, end-.03)))
			}
		}
	}
	length := rl.Vector3Distance(start, point)
	v := guidedFire{start: start, aim: point, slot: slot, side: rl.Vector3Normalize(rl.Vector3CrossProduct(dir, up)), duration: max(.04, length/chaosBoltSpeed)}
	for i := range v.view.Bolts {
		v.view.Bolts[i] = flameView{Pos: start, Tail: start, Flying: true}
	}
	s.level.combatFX.fire = v
	s.playerCue("fireballshoot")
}

func (q *guidedFire) at(i int, t float32) rl.Vector3 {
	spread := min(.85, q.duration*chaosBoltSpeed*.09) * 4 * t * (1 - t)
	if i == 0 {
		spread = -spread
	}
	p := rl.Vector3Lerp(q.start, q.aim, t)
	p.Y += .17 * 4 * t * (1 - t)
	return rl.Vector3Add(p, rl.Vector3Scale(q.side, spread))
}

func (s *scene) advanceChaosFire(dt float32) map[*encounter]chaosImpact {
	q := &s.level.combatFX.fire
	if !q.view.visible() {
		return nil
	}
	for i := range q.view.Bolts {
		b := &q.view.Bolts[i]
		b.Flash = max(0, b.Flash-dt)
	}
	const step = float32(1. / 120)
	var impacts map[*encounter]chaosImpact
	q.remainder += dt
	for q.view.flying() && q.remainder+1e-6 >= step {
		q.remainder -= step
		q.view.Age += step
		if e := s.fireVictim(q.slot); e != nil {
			center := e.bodyAim()
			delta := rl.Vector3Subtract(center, q.aim)
			// Do not follow a respawn or a warp across the map.
			if rl.Vector3LengthSqr(delta) > 9 {
				q.slot = -1
			} else {
				q.aim = rl.Vector3Add(q.aim, rl.Vector3Scale(delta, min(1, 9*step/max(.0001, rl.Vector3Length(delta)))))
			}
		}
		t := min(1, q.view.Age/q.duration)
		for i := range q.view.Bolts {
			b := &q.view.Bolts[i]
			if !b.Flying {
				continue
			}
			path := rl.Vector3Subtract(q.at(i, t), b.Pos)
			length := rl.Vector3Length(path)
			dir := rl.Vector3Normalize(path)
			e, d, _ := s.shotSurface(b.Pos, dir, length)
			next := rl.Vector3Add(b.Pos, rl.Vector3Scale(dir, d))
			if s.showHitboxes {
				s.traceContact(b.Pos, next, 0)
			}
			b.Tail = rl.Vector3Lerp(b.Tail, b.Pos, .22)
			b.Pos = next
			if e == nil && d >= length && t < 1 {
				continue
			}
			b.Flying, b.Flash = false, chaosBoltFlash
			if e != nil {
				if impacts == nil {
					impacts = make(map[*encounter]chaosImpact)
				}
				impacts[e] = chaosImpact{damage: impacts[e].damage + s.combatClass().hitDamage(21, castingFireBall, e.foe()), knock: true}
			}
		}
	}
	return impacts
}
