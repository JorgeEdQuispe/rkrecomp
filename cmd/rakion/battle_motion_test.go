package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292BattlePush(t *testing.T) {
	r := setupDuelRound(t)
	start, end := r.starts[0].Pos, r.starts[1].Pos
	dir := rl.Vector3Subtract(end, start)
	dir.Y = 0
	dir = rl.Vector3Normalize(dir)
	for _, hz := range []int{30, 60, 120} {
		dt := 1 / float32(hz)
		for _, seats := range [][2]int{{0, 1}, {1, 0}, {1, 2}, {2, 1}} {
			for _, obstacle := range []bool{false, true} {
				attacker, victim := seats[0], seats[1]
				a := battleWithRigs(r)
				for i := range a.players {
					b := a.players[i].body
					switch i {
					case attacker:
						b.pos = start
					case victim:
						b.pos = end
					case 5:
						if obstacle {
							b.pos = rl.Vector3Add(end, rl.Vector3Scale(dir, 1.55))
						} else {
							b.level.duel.playerHP = 0
						}
					default:
						b.level.duel.playerHP = 0
					}
					a.syncPlayer(i)
				}
				s, b := a.players[attacker].body, a.players[victim].body
				a.refreshView(attacker)
				m := s.level.waves
				slot := victim - 1
				if victim == 0 {
					slot = attacker - 1
				}
				e := &m.enemies[slot].encounter
				before := e.enemyHP
				s.pushChaosTargets(map[*encounter]chaosImpact{e: {damage: 3, knock: true}}, 2, dt)
				e.enemyHP -= 3
				e.knockedDown = true
				a.resolveHit(m, slot, before, 0, chargedStrike, dt)
				if a.players[attacker].damage != 3 || abs32(floorDistance(end, b.pos)-9*dt) > .002 {
					t.Fatalf("lost first step %d Hz %v: %.4f m", hz, seats, floorDistance(end, b.pos))
				}
				for frame := 1; frame <= hz/2; frame++ {
					a.advancePushes(dt)
					for j := range a.players {
						a.refreshView(j)
						if j == victim {
							continue
						}
						other := victim - 1
						if victim == 0 {
							other = j - 1
						}
						if a.players[j].body.level.waves.enemies[other].pos != b.pos {
							t.Fatal("position diverged", seats, j)
						}
					}
					distance := floorDistance(end, b.pos)
					if !obstacle && abs32(distance-min(2, 9*dt*float32(frame+1))) > .003 {
						t.Fatalf("%d Hz %v frame %d position %.4f", hz, seats, frame, distance)
					}
				}
				distance := floorDistance(end, b.pos)
				if obstacle && (distance < .70 || distance > .93 || b.heroBody().overlaps(a.players[5].body.heroBody())) {
					t.Fatalf("crossed obstacle %d Hz %v: %.4f", hz, seats, distance)
				}
				if a.avatar(victim).pushLeft > 0 {
					t.Fatal("push did not stop")
				}
			}
		}
	}
}

func TestV292BattleWind(t *testing.T) {
	r := setupDuelRound(t)
	start, end := r.starts[0].Pos, r.starts[1].Pos
	dir := rl.Vector3Subtract(end, start)
	dir.Y = 0
	dir = rl.Vector3Normalize(dir)
	for _, caster := range []int{0, 1, 2, 3} {
		a := battleWithRigs(r)
		victim := (caster + 1) % len(a.players)
		ally := (caster + 2) % len(a.players)
		mage, foe := a.players[caster].body, a.players[victim].body
		mage.actor = r.roster[caster%2][0]
		if mage.actor.class.id != "mage" {
			t.Fatal(mage.actor.class.id)
		}
		mage.actor.equip(0)
		for i := range a.players {
			b := a.players[i].body
			if i == victim {
				b.pos = end
			} else if i != caster {
				b.level.duel.playerHP = 0
			}
			a.syncPlayer(i)
		}
		a.refreshView(caster)
		m := mage.level.waves
		slot := victim - 1
		if victim == 0 {
			slot = caster - 1
		}
		e := &m.enemies[slot].encounter
		before := e.enemyHP
		wind := combatSample{origin: start, reach: 2.5, window: &bladeWindow{}}
		mage.repelFromTornado(e, wind)
		a.resolveHit(m, slot, before, 0, guardSpecial, 1./60)
		if dist := floorDistance(start, foe.pos); dist < 2.80 || dist > 2.84 || a.avatar(victim).enemyHP != before || !foe.level.duel.recovering() {
			t.Fatalf("caster %d push %.3f hp %d/%d fall %v", caster, dist, before, a.avatar(victim).enemyHP, foe.level.duel.recovering())
		}
		fx := &mage.level.combatFX
		fx.tornadoPos, fx.tornadoLeft = start, tornadoWallTime
		// Use the same unobstructed strip for the rim irrespective of the
		// clearance behind the mage's actual spawn point.
		fx.tornadoPos = rl.Vector3Subtract(end, rl.Vector3Scale(dir, tornadoRadius+.4))
		foe.pos = end
		a.refreshView(victim)
		inward := rl.Vector3Negate(dir)
		for t := 0; t < 179; t++ {
			fx.tornadoLeft -= 1. / 60
			foe.moveOnMap(inward, .09)
		}
		if dist := floorDistance(end, foe.pos); dist < .073 || dist > .083 {
			t.Fatalf("perimeter %d: %.4f", caster, dist)
		}
		body := foe.heroBody()
		if t1, _ := a.windLimit(a.players[ally].team, body, inward); t1 < 1 {
			t.Fatal("ally blocked")
		}
		foe.moveOnMap(dir, .2)
		if floorDistance(end, foe.pos) < .11 {
			t.Fatal("cannot leave")
		}
		fx.tornadoLeft = 0
		foe.moveOnMap(inward, .5)
		if floorDistance(end, foe.pos) < .35 {
			t.Fatal("barrier outlived cast")
		}
	}
}
