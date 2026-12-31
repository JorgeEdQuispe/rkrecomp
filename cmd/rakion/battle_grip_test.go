package main

import (
	"math"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func startBattleGrip(t *testing.T, r *pcRound, by, victim, class, other int, face movementState, dt float32) *arenaBattle {
	t.Helper()
	a := battleWithRigs(r)
	e := &a.players[by]
	q := &a.players[victim]
	s, b := e.body, q.body
	s.actor, b.actor = r.roster[0][class], r.roster[1][other]
	e.reset(e.base)
	q.reset(q.base)
	s.pos = r.starts[0].Pos
	dir := rl.Vector3Normalize(rl.Vector3Subtract(r.starts[1].Pos, s.pos))
	b.pos = rl.Vector3Add(s.pos, rl.Vector3Scale(dir, .92))
	s.facing = facingDirection(dir)
	b.facing = s.facing
	if face == frontGrip {
		b.facing += 180
	}
	s.yaw = float64(s.facing) * math.Pi / 180
	for i := range a.players {
		body := a.players[i].body
		if i != by && i != victim {
			body.level.duel.playerHP = 0
		} else {
			body.updatePlayerPose(body.actor, standing, rl.Vector3{}, dt, 1)
		}
		a.syncPlayer(i)
	}
	q.brain.nextCounter = a.field.elapsed + 5
	b.level.duel.chargeTime = .5
	b.level.duel.bowDrawn = true
	b.guarding = true
	a.refreshView(by)
	both := attackButton{pressed: true, held: true}
	first, second := s.readCombat(dt, padMotion{primary: both, secondary: both}, false)
	state := standing
	s.level.waves.resolveCombat(s, dt, &state, first, second)
	a.updateHolds(dt)
	if v := a.avatar(victim); v.hold == nil || v.hold.attacker != by || state != face || !b.level.waves.heldInBattle() || b.canAttack() || b.guarding || b.level.duel.chargeTime != 0 || b.level.duel.bowDrawn || b.actor.motion.play.Name() != v.heldClip || v.canBeGripped() {
		t.Fatalf("bad start %d -> %d %s / %s expected %d, got %d hold=%v pose=%s/%s", by, victim, s.actor.class.id, b.actor.class.id, face, state, v.hold, b.actor.motion.play.Name(), v.heldClip)
	}
	if q.brain.nextCounter != a.field.elapsed+5 {
		t.Fatal("grab erased a recent counter")
	}
	clip := strings.ToLower(b.actor.motion.play.Name())
	want := "struck_holdfront_" + s.actor.class.id
	if face == backGrip {
		want = "struck_holdback_" + s.actor.class.id
	}
	if face == frontGrip && s.actor.class.id == "mage" {
		want = "struck_frontdown"
	}
	if !strings.HasSuffix(clip, want) {
		t.Fatalf("reaction selected %s instead of %s", clip, want)
	}
	b.switchWeapon()
	if b.actor.weaponSlot != 0 || b.actor.changingWeapon() {
		t.Fatal("switched while held")
	}
	return a
}

func TestV292BattleGrip(t *testing.T) {
	r := setupDuelRound(t)
	count := 0
	for _, hz := range []int{30, 60, 120} {
		dt := 1 / float32(hz)
		for _, pair := range [][2]int{{0, 1}, {1, 0}, {2, 1}} {
			by, victim := pair[0], pair[1]
			for class := range classes {
				for other := range classes {
					for _, face := range []movementState{frontGrip, backGrip} {
						a := startBattleGrip(t, r, by, victim, class, other, face, dt)
						s, b := a.players[by].body, a.players[victim].body
						was := b.pos
						hits := 0
						for tick := 0; tick < hz*6 && b.level.waves.heldInBattle(); tick++ {
							a.refreshView(by)
							d := &s.level.duel
							prev := a.players[by].damage
							primary, secondary := s.readCombat(dt, padMotion{}, false)
							state := standing
							s.level.waves.resolveCombat(s, dt, &state, primary, secondary)
							a.updateHolds(dt)
							if a.players[by].damage != prev {
								hits++
							}
							if b.pos != was || (d.playerWait > 0) != b.level.waves.heldInBattle() {
								t.Fatalf("sync %d -> %d at %d Hz, frame %d: %f", by, victim, hz, tick, d.playerWait)
							}
							s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, s.actor.class.meleeRate())
						}
						if hits != 1 || !b.canAttack() || !b.level.duel.recovering() || a.avatar(victim).gripped || a.avatar(victim).heldLeft > 0 {
							t.Fatalf("release %d -> %d %s / %s %d at %d Hz: %d hits recovery=%v", by, victim, s.actor.class.id, b.actor.class.id, face, hz, hits, b.level.duel.recovering())
						}
						count++
					}
				}
			}
		}
	}
	t.Logf("%d front and back holds released with one contact each", count)
}

func TestV292BattleGripInterrupt(t *testing.T) {
	r := setupDuelRound(t)
	for _, by := range []int{0, 1} {
		victim := 1 - by
		for _, fallen := range []int{by, victim} {
			a := startBattleGrip(t, r, by, victim, 2, 1, frontGrip, 1./60)
			a.players[fallen].body.level.duel.playerHP = 0
			a.onKill(1-fallen, fallen)
			a.updateHolds(1. / 60)
			c := a.avatar(victim)
			if c.gripped || c.heldLeft > 0 || c.hold != nil || a.players[by].damage > 0 {
				t.Fatal("stale hold", by, fallen)
			}
		}
	}
}

func TestV292DuelHoldTracks(t *testing.T) {
	r := setupDuelRound(t)
	for i, c := range classes {
		for j, q := range classes {
			g := r.roster[0][j]
			for _, face := range []movementState{frontGrip, backGrip} {
				for slot := range 2 {
					g.equip(slot)
					f := duelFighter{Held: int32(face), HeldTime: .35, Weapon: duelWeapon{Slot: uint8(slot)}}
					poseDuelActor(g, f, duelFighter{Class: uint8(i)}, r.starts[1].Pos, 1./60)
					name := strings.ToLower(g.motion.play.Name())
					want := "struck_holdfront_" + c.id
					if face == backGrip {
						want = "struck_holdback_" + c.id
					} else if c.id == "mage" {
						want = "struck_frontdown"
					}
					if !strings.HasSuffix(name, want) || g.motion.time != float64(f.HeldTime) {
						t.Fatalf("%s -> %s %d slot %d: expected %s, got %s at %.3f", c.id, q.id, face, slot, want, name, g.motion.time)
					}
				}
			}
		}
	}
}

func TestV292BattleVeteranTechniques(t *testing.T) {
	r := setupDuelRound(t)
	for role := range classes {
		for _, want := range []movementState{frontGrip, backGrip, guardSpecial} {
			a := battleWithRigs(r)
			a.lineup[1].difficulty = veteranBot
			p := &a.players[1]
			p.body.actor = r.roster[1][role]
			p.reset(p.base)
			dir := rl.Vector3Normalize(rl.Vector3Subtract(r.starts[1].Pos, r.starts[0].Pos))
			v := a.players[0].body
			v.actor = r.roster[0][1]
			v.actor.equip(0)
			p.body.pos = r.starts[0].Pos
			v.pos = rl.Vector3Add(p.body.pos, rl.Vector3Scale(dir, .95))
			v.facing = facingDirection(dir)
			if want != backGrip {
				v.facing += 180
			}
			v.guarding = want == frontGrip
			pose := standing
			if v.guarding {
				pose = defending
			}
			v.updatePlayerPose(v.actor, pose, rl.Vector3{}, 1./60, 1)
			for i := range a.players {
				if i == 2 && want == guardSpecial {
					q := a.players[2].body
					q.actor = r.roster[0][3]
					q.pos = rl.Vector3Subtract(p.body.pos, rl.Vector3Scale(dir, 1.6))
				} else if i > 1 {
					a.players[i].body.level.duel.playerHP = 0
				}
				a.syncPlayer(i)
			}
			a.refreshView(1)
			a.botStep(1, 1./60)
			a.updateHolds(1. / 60)
			if p.body.level.duel.playerAttack != want || (want != guardSpecial) != v.level.waves.heldInBattle() {
				t.Fatalf("%s expected %d got %d, target pose %s", p.body.actor.class.id, want, p.body.level.duel.playerAttack, a.human.clip)
			}
		}
	}
}
