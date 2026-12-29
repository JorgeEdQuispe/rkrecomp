package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Collected and destroyed lights still count towards the four casts per round.
type blessingRound struct {
	casts  int
	lights []blessingLight
}

type blessingLight struct {
	pos        rl.Vector3
	heal       int
	age, phase float64
}

func (s *scene) placeBlessing() {
	b := &s.level.blessings
	if b.casts >= 4 {
		return
	}
	feet := s.pos
	probe := rl.Vector3Add(feet, up)
	forward := rl.Vector3Negate(cameraDirection(float64(s.facing)*rl.Deg2rad, 0))
	if !s.level.hitWithin(probe, forward, 1).Hit {
		ahead := rl.Vector3Add(probe, forward)
		if floor := s.level.hitWithin(ahead, down, 1+maxStepUp); floor.Hit {
			feet = floor.Point
		}
	}
	// Local heal strength at 100 Special; v292 has no verified HP formula.
	light := blessingLight{
		pos:   rl.Vector3Add(feet, rl.Vector3{Y: .55}),
		heal:  max(1, int((25*s.combatClass().stats.special+50)/100)),
		phase: float64(b.casts) * 2.4,
	}
	b.lights = append(b.lights, light)
	b.casts++
	s.effects.playAt("effects/healing", light.pos)
}

func (light blessingLight) collect(feet rl.Vector3, hp *int, limit int, fx *combatEffects, target int) bool {
	if rl.Vector3DistanceSqr(light.pos, rl.Vector3Add(feet, rl.Vector3{Y: .55})) > .65*.65 {
		return false
	}
	return fx.restoreHealth(target, hp, limit, light.heal) > 0
}

func (s *scene) collectBlessings() {
	if m := s.level.waves; m != nil && m.battle != nil {
		m.battle.collectBlessings(m.seat)
		return
	}
	if m := s.level.waves; m != nil && m.party != nil {
		for i := range m.party.seats {
			s.pickBlessings(&m.party.seats[i].body.level.blessings)
		}
		return
	}
	s.pickBlessings(&s.level.blessings)
}
func (s *scene) pickBlessings(b *blessingRound) {
	d := &s.level.duel
	remaining := b.lights[:0]
	for _, light := range b.lights {
		if light.collect(s.pos, &d.playerHP, d.hero.maxHealth(), &s.level.combatFX, healingPlayer) {
			continue
		}
		collected := false
		if m := s.level.waves; m != nil {
			for i := range m.enemies {
				c := &m.enemies[i]
				if !c.friendly || !c.foe().character {
					continue
				}
				if light.collect(c.pos, &c.enemyHP, c.foe().hp, &s.level.combatFX, i) {
					collected = true
					break
				}
			}
		}
		if !collected {
			remaining = append(remaining, light)
		}
	}
	b.lights = remaining
}

func (s *scene) strikeBlessings(source rl.Vector3, strike combatSample) {
	if m := s.level.waves; m != nil && m.party != nil {
		for i := range m.party.seats {
			m.party.seats[i].body.strikeLights(source, strike)
		}
		return
	}
	s.strikeLights(source, strike)
}
func (s *scene) strikeLights(source rl.Vector3, strike combatSample) {
	b := &s.level.blessings
	remaining := b.lights[:0]
	for _, light := range b.lights {
		box := alignedBox(light.pos, rl.Vector3{X: .25, Y: .25, Z: .25})
		delta := rl.Vector3Subtract(light.pos, source)
		if strike.touches([]contactBox{box}) && !s.level.hitWithin(source, rl.Vector3Normalize(delta), rl.Vector3Length(delta)).Hit {
			continue
		}
		remaining = append(remaining, light)
	}
	b.lights = remaining
}
