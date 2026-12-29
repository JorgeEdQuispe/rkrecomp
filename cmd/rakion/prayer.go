package main

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	prayerSeconds = 3
	prayerRadius  = 10
)

// A circle belongs to the shared field, not the caster's current pose,
// attack recovery, camera or HUD. It can outlive a hit or the end of Chaos.
// Negative keys denote seats. Non-negative keys denote field creatures.
type prayerArea struct {
	floor  *runeFloor
	center rl.Vector3
	caster int
	start  float32
	healed map[int]bool
}

func prayerContact(center, foot rl.Vector3) bool {
	// A separate floor on the other side of a ceiling must not receive
	// the effect. Allow the small height differences on steps and bridges.
	return abs32(foot.Y-center.Y) <= 1.1 && rl.Vector3DistanceSqr(foot, center) <= prayerRadius*prayerRadius
}

func (r *prayerArea) player(i int, b *scene) bool {
	if i == r.caster || r.healed[-1-i] || b.jumping || !prayerContact(r.center, b.pos) {
		return false
	}
	d := &b.level.duel
	limit := d.hero.maxHealth()
	if b.level.combatFX.restoreHealth(healingPlayer, &d.playerHP, limit, (limit*30+50)/100) == 0 {
		return false
	}
	r.healed[-1-i] = true
	return true
}

func (r *prayerArea) apply(m *waveRun, g *geometry) {
	first := 0
	if a := m.battle; a != nil {
		team := a.players[r.caster].team
		for i := range a.players {
			if a.players[i].team == team && r.player(i, a.players[i].body) {
				a.syncPlayer(i)
			}
		}
		first = len(a.players) - 1 // skip mirrored health + armour
		g = a.players[r.caster].body.level
	} else if p := m.party; p != nil {
		for i := range p.seats {
			r.player(i, p.seats[i].body)
		}
		g = p.seats[r.caster].body.level
	}
	for i := first; i < len(m.enemies); i++ {
		c := &m.enemies[i]
		if c.enemyHP <= 0 || r.healed[i] || c.dropRemaining > 0 || !prayerContact(r.center, c.pos) {
			continue
		}
		if a := m.battle; a != nil {
			// The neutral and master golems are objectives, never summons.
			if c.cellSlot == 0 || a.players[c.cellOwner].team != a.players[r.caster].team {
				continue
			}
		} else if !c.friendly {
			continue
		}
		limit := c.foe().hp
		if g.combatFX.restoreHealth(i, &c.enemyHP, limit, (limit*30+50)/100) > 0 {
			r.healed[i] = true
		}
	}
}

func (s *scene) castPrayer() {
	m := s.level.waves
	if m == nil {
		return
	}
	caster := m.seat
	m = m.sharedField()
	r := prayerArea{center: s.pos, caster: caster, start: m.elapsed, healed: make(map[int]bool)}
	r.apply(m, s.level)
	m.prayers = append(m.prayers, r)
}

func (m *waveRun) advancePrayers(level *geometry) {
	live := m.prayers[:0]
	for i := range m.prayers {
		r := &m.prayers[i]
		if m.elapsed-r.start >= prayerSeconds {
			continue
		}
		r.apply(m, level)
		live = append(live, *r)
	}
	clear(m.prayers[len(live):])
	m.prayers = live
}

func (g *geometry) prayerLeft() float32 {
	if m := g.waves.sharedField(); m != nil {
		areas := m.prayers
		if len(areas) > 0 {
			return max(0, prayerSeconds-(m.elapsed-areas[len(areas)-1].start))
		}
	} else if g.combatFX.ringRadius == prayerRadius {
		return g.combatFX.ringLeft
	}
	return 0
}
