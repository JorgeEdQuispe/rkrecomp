package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestPrayerAreaEntry(t *testing.T) {
	for _, hz := range []int{30, 60, 120, 240} {
		for seat := range 4 {
			p := testParty(4)
			m := p.field
			caster := p.seats[seat].body
			near := p.seats[(seat+1)%4].body
			landing := p.seats[(seat+2)%4].body
			late := p.seats[(seat+3)%4].body
			ally := opponent{hp: 177}
			m.enemies = []stageCreature{
				{encounter: encounter{enemyHP: 11, stageFoe: &ally, pos: rl.Vector3{Y: 2.5}}, friendly: true, cellSlot: 1, cellOwner: seat},
				{encounter: encounter{enemyHP: 12, stageFoe: &ally, dropRemaining: .3}, friendly: true},
				{encounter: encounter{enemyHP: 13, stageFoe: &ally}, cellSlot: 1},
				{encounter: encounter{enemyHP: 0, stageFoe: &ally}, friendly: true},
			}
			p.syncViews()
			caster.level.duel.playerHP = 12
			near.level.duel.playerHP = 8
			landing.level.duel.playerHP = 7
			late.level.duel.playerHP = 3
			near.pos.X = 10.01
			landing.jumping = true
			late.pos.Y = -3
			caster.castPrayer()
			if len(m.prayers) != 1 || m.prayers[0].caster != seat || len(m.prayers[0].healed) != 0 {
				t.Fatal("wrong team or floor", seat, m.prayers)
			}
			caster.pos = rl.NewVector3(31, 0, 0)
			caster.level.duel.playerHP = 0
			for i := 1; i <= hz*4; i++ {
				m.elapsed = float32(i) / float32(hz)
				if i == hz {
					near.pos.X = 10
					m.enemies[0].pos.Y = 0
				}
				if i == hz+2 {
					near.pos.X = 11
				}
				if i == hz*2 {
					near.pos.X = 9
					m.enemies[1].dropRemaining = 0
				}
				if i == hz*3-1 {
					landing.jumping = false
				}
				if i == hz*3 {
					late.pos.Y = 0
				}
				m.advancePrayers(caster.level)
				if i < hz && near.level.duel.playerHP != 8 || i < hz*3-1 && landing.level.duel.playerHP != 7 {
					t.Fatal("early heal", i)
				}
			}
			for b, hp := range map[*scene]int{near: 8, landing: 7} {
				d := &b.level.duel
				if d.playerHP != hp+(d.hero.maxHealth()*30+50)/100 || d.playerArmor != d.hero.stats.armor || len(b.level.combatFX.heals) != 1 {
					t.Fatal("missed or duplicated", seat, hz, d.playerHP)
				}
			}
			if len(m.prayers) != 0 || late.level.duel.playerHP != 3 || caster.level.duel.playerHP != 0 {
				t.Fatal("expired or caster", seat, hz)
			}
			for i, want := range []int{64, 65, 13, 0} {
				if m.enemies[i].enemyHP != want {
					t.Fatal("late creature", i, m.enemies[i].enemyHP)
				}
			}
		}
	}
}

func TestPrayerTeamCreatures(t *testing.T) {
	for _, mode := range []string{golemBattle, teamBattle, soloBattle, leaderBattle} {
		for caster := range 6 {
			a := testBattle(mode)
			m := a.field
			for i := len(a.players) - 1; i < len(m.enemies); i++ {
				m.enemies[i].enemyHP = 20
			}
			start := len(m.enemies)
			for owner := range a.players {
				m.enemies = append(m.enemies, stageCreature{encounter: encounter{enemyHP: 15, stageFoe: &opponent{hp: 190}}, cellSlot: 2, cellOwner: owner})
			}
			b := a.players[caster].body
			b.castPrayer()
			m.elapsed += .5
			m.advancePrayers(b.level)
			for i := len(a.players) - 1; i < start; i++ {
				if m.enemies[i].enemyHP != 20 {
					t.Fatal("healed objective", i)
				}
			}
			for i, c := range m.enemies[start:] {
				want := 15
				if a.players[caster].team == a.players[i].team {
					want += 57
				}
				if c.enemyHP != want {
					t.Fatal(mode, caster, i, c.enemyHP, want)
				}
			}
		}
	}
}
