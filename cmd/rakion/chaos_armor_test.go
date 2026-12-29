package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"testing"
)

func TestV292NinjaArmorInDuel(t *testing.T) {
	r := setupDuelRound(t)
	r.state.FullStart = true
	n := 0
	for _, hz := range []int{30, 60, 120, 240} {
		for k := range 2 {
			for _, move := range []movementState{phoenix, chargedStrike, meleeStrike} {
				for _, guard := range []bool{false, true} {
					r.state.Next[k], r.state.Next[1-k] = 2, 1
					r.reset()
					for f := range hz * 3 {
						var inputs [2]duelControls
						c := &inputs[k]
						c.Chaos = f == 0
						inputs[1-k].Guard = guard
						switch move {
						case phoenix:
							c.Grip = f == 2
						case chargedStrike:
							c.Heavy = f >= 2 && f < 2+hz*3/4
						case meleeStrike:
							c.Attack = f == 2
						}
						r.step(inputs, 1/float32(hz))
					}
					v := r.state.Fighters[1-k]
					blocked := guard && move != phoenix
					if (v.HP == 150) != blocked || (v.Armor < 150) != (move == meleeStrike && !guard) {
						t.Errorf("%dHz J%d move %d guard=%v HP=%d AP=%d", hz, k+1, move, guard, v.HP, v.Armor)
					}
					n++
				}
			}
		}
	}
	t.Log("guard and armour cases", n)
}

// Exercise the complete arena path, including the second seat's private
// target list. Each standing cut must leave the next cut able to connect.
func TestV292BattleStrikeEffects(t *testing.T) {
	r := setupDuelRound(t)
	for _, test := range []struct {
		id             int
		chaos, special bool
		hits, fall     int
		direct         bool
	}{
		{1, false, false, 3, 3, false}, {2, false, false, 3, 3, false}, {3, false, false, 3, 3, false}, {4, false, false, 1, 0, false},
		{1, true, false, 4, 0, false}, {2, true, true, 4, 1, true}, {2, true, false, 2, 1, true}, {3, true, true, 1, 0, false}, {4, true, true, 2, 2, false},
	} {
		for seat := range 2 {
			a := battleWithRigs(r)
			for i := range a.players {
				p := &a.players[i]
				b := p.body
				if i >= 2 {
					b.level.duel.playerHP = 0
				} else {
					idx := 1
					if i == seat {
						idx = test.id
					}
					b.actor = r.roster[i][idx]
					p.reset(p.base)
					b.pos, b.facing = r.starts[i].Pos, r.starts[i].Facing
					b.yaw, b.pitch = float64(b.facing)*rl.Deg2rad, 0
					b.level.duel.playerHP, b.level.duel.playerArmor = 500, 500
					p.shield = 0
					b.updatePlayerPose(b.actor, standing, rl.Vector3{}, .2, 1)
				}
				a.syncPlayer(i)
			}
			b := a.players[seat].body
			m, d := b.level.waves, &a.players[1-seat].body.level.duel
			const dt = 1. / 60
			if test.chaos {
				b.level.setChaosTime(20)
				b.activeActor().equip(0)
			}
			hold := 46
			if !test.chaos {
				hold = 5 + int((chargeHoldDelay+b.actor.motion.play.ClipTime("Swing_Draw"))*60)
			}
			hits, first := 0, 0
			for f := range hold + 190 {
				a.refreshView(seat)
				hp := d.playerHP
				pad := padMotion{secondary: attackButton{pressed: f == 1, held: f >= 1 && f <= hold, released: f == hold+1}}
				if test.special {
					both := attackButton{pressed: f == 1, held: f == 1}
					pad.primary, pad.secondary = both, both
				}
				left, right := b.attackInputFrame(dt, pad, desktopAttacks{})
				state := standing
				m.resolveCombat(b, dt, &state, left, right)
				b.updatePlayerPose(b.activeActor(), b.combatPose(state), rl.Vector3{}, dt, 1)
				if d.playerHP < hp {
					hits++
				}
				if d.recovering() && first == 0 {
					first = hits
				}
				a.field.elapsed += dt
			}
			if hits != test.hits || first != test.fall || (d.playerArmor == 500) != test.direct {
				t.Errorf("seat=%d test=%+v hits=%d fall=%d HP=%d AP=%d", seat, test, hits, first, d.playerHP, d.playerArmor)
			}
		}
	}
}
