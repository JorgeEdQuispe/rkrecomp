package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"os"
	"testing"
)

func TestPCDuelPadPriority(t *testing.T) {
	for mask := range 16 {
		var ids [4]bool
		count := 0
		for i := range ids {
			if mask&(1<<i) != 0 {
				ids[i] = true
				count++
			}
		}
		for preference := range 5 {
			p, q := duelPadID(ids, preference, 0), duelPadID(ids, preference, 1)
			if (count == 0) != (p < 0) || (count < 2) != (q < 0) || p >= 0 && !ids[p] || q >= 0 && (!ids[q] || p == q) || preference > 0 && ids[preference-1] && int(p) != preference-1 {
				t.Fatal(ids, preference, p, q)
			}
		}
	}
	both := (duelControls{}).withEdges(duelControls{FullStart: true, Chaos: true, Map: true, Radar: true})
	if !both.Chaos || !both.FullStart || !both.Map || !both.Radar {
		t.Fatal("lost between updates")
	}
	both.clearEdges()
	if both != (duelControls{}) {
		t.Fatal("replayed a button")
	}
	mixed := (duelControls{Hold: true}).applyPad(padMotion{secondary: attackButton{held: true}})
	if !mixed.MixedButtons {
		t.Fatal("cross device grip")
	}
}

func setupDuelRound(t *testing.T) *pcRound {
	t.Helper()
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292")
	}
	r, err := loadDuelRound(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestV292DuelMeter(t *testing.T) {
	r := setupDuelRound(t)
	tick := func(a, b duelControls) { r.step([2]duelControls{a, b}, 1./60) }
	none, activate := duelControls{}, duelControls{Chaos: true}
	tick(none, duelControls{Map: true})
	if r.state.Started || r.state.Fighters[0].Map != radarMap || r.state.Fighters[1].Map != tacticalMap {
		t.Fatal("guest map also changed host view or began the fight")
	}
	tick(none, duelControls{Radar: true, Map: true})
	if r.state.Fighters[1].Map != radarMap {
		t.Fatal("escape did not return to radar")
	}
	for n := range 5 {
		tick(activate, none)
		if r.state.Fighters[0].Chaos != 0 || r.state.Started {
			t.Fatal("premature form")
		}
		for j := 0; j < 1200 && r.state.Fighters[1].HP > 0; j++ {
			tick(duelControls{Attack: j%17 == 0}, none)
		}
		earned := [2]uint8{2 * uint8(n+1), uint8(n + 1)}
		if r.state.Beads != earned || r.state.Wins[0] != uint32(n+1) {
			t.Fatalf("KO %d: wins %v, beads %v, enemy HP %d", n, r.state.Wins, r.state.Beads, r.state.Fighters[1].HP)
		}
		tick(none, none)
		tick(none, duelControls{Rematch: true})
		if r.state.Beads != earned || r.state.Started {
			t.Fatal("rematch lost meter", r.state.Beads)
		}
	}
	beads, wins := r.state.Beads, r.state.Wins
	tick(duelControls{FullStart: true}, none)
	if r.state.Wins != [2]uint32{} {
		t.Fatal("training inherited wins")
	}
	r.state.Wins[1]++
	tick(duelControls{FullStart: true}, none)
	if r.state.Beads != beads || r.state.Wins != wins {
		t.Fatal("training altered actual score", r.state.Beads, r.state.Wins)
	}
	tick(activate, activate)
	if r.state.Beads != [2]uint8{0, 5} || r.state.Fighters[0].Chaos != chaosDuration || r.state.Fighters[1].Chaos != 0 {
		t.Fatal("wrong transformation costs", r.state.Beads)
	}
	tick(duelControls{FullStart: true, Swap: true}, duelControls{Grip: true})
	if r.state.Fighters[0].Held != 0 || r.bodies[0].actor.weaponSlot != 0 || r.state.FullStart {
		t.Fatal("grabbed, changed weapon or changed rules during transformation")
	}
	for range 60*chaosDuration - 2 {
		tick(none, none)
	}
	if r.bodies[0].activeActor() == r.bodies[0].actor {
		t.Fatal("short form", r.state.Fighters[0].Chaos)
	}
	tick(none, none)
	if r.bodies[0].activeActor() != r.bodies[0].actor || r.state.Fighters[0].Chaos != 0 || r.bodies[0].level.duel.chaos.form != nil {
		t.Fatal("stuck in Caos", r.state.Fighters[0].Chaos)
	}
	tick(none, duelControls{Grip: true})
	if r.state.Fighters[0].Held == 0 {
		t.Fatal("normal fighter still immune")
	}
	room := duelRoom{round: r}
	room.changeSeat(1, false)
	if r.state.Beads != [2]uint8{} || r.state.FullStart {
		t.Fatal("new seat inherited meter")
	}
	tick(none, duelControls{FullStart: true})
	if r.state.FullStart {
		t.Fatal("guest switched rules")
	}
	tick(duelControls{FullStart: true}, none)
	if !r.state.FullStart || r.state.Beads != [2]uint8{10, 10} {
		t.Fatal("full start for both players")
	}
	tick(duelControls{FullStart: true}, none)
	if r.state.FullStart || r.state.Beads != [2]uint8{} {
		t.Fatal("exited training with free points")
	}
}

func TestV292DuelChaos(t *testing.T) {
	r := setupDuelRound(t)
	const dt = 1. / 60
	r.state.FullStart = true
	for i, c := range classes {
		for _, action := range []string{"basic", "power", "special"} {
			t.Run(c.id+"/"+action, func(t *testing.T) {
				var losses [2]int
				for k := range 2 {
					r.state.Next[k], r.state.Next[1-k] = uint8(i), 1
					r.reset()
					seen, protected := false, false
					for frame := range 225 {
						var in [2]duelControls
						p := &in[k]
						p.Chaos = frame == 0
						switch action {
						case "basic":
							p.Attack, p.Hold = frame == 2, frame == 2
						case "power":
							p.Heavy = frame >= 2 && frame < 48
						case "special":
							p.Grip = frame == 2
						}
						r.step(in, dt)
						if r.state.Fighters[k].Chaos <= 0 {
							t.Fatal("inactive form")
						}
						v := &r.state.Fighters[k]
						seen = seen || v.Pose != int32(standing) && v.Clip[0] != 0
						protected = protected || r.bodies[k].level.duel.specialProtected()
						if k == 0 && frame == 6 {
							t.Logf("pose %d", v.Pose)
						}
					}
					f := r.state.Fighters[1-k]
					losses[k] = 300 - int(f.HP+f.Armor)
					if !seen {
						t.Error("no snapshot animation", k)
					}
					if action == "special" && c.id == "swordman" && !protected {
						t.Error("protection not active")
					}
				}
				heal := action == "special" && c.id == "mage"
				if (losses[0] == 0) != heal || losses[0] != losses[1] {
					t.Error("incorrect or asymmetric damage", losses)
				}
				t.Log("loss", losses)
			})
		}
	}
}

func TestV292DuelChords(t *testing.T) {
	r := setupDuelRound(t)
	for delay := range 8 {
		for _, reverse := range []bool{false, true} {
			r.reset()
			for j := 0; j <= delay; j++ {
				a, b := 0, delay
				if reverse {
					a, b = b, a
				}
				r.step([2]duelControls{{Attack: j == a, Hold: j >= a, HeavyPress: j == b, Heavy: j >= b}, {}}, 1./60)
			}
			if (r.state.Fighters[1].Held != 0) != (delay <= 3) {
				t.Error("grip", delay, reverse)
			}
		}
	}
	r.reset()
	r.step([2]duelControls{{Attack: true, Hold: true, Heavy: true, MixedButtons: true}, {}}, 1./60)
	if r.state.Fighters[1].Held != 0 {
		t.Fatal("mixed device chord")
	}
}

func TestV292DuelChaosContacts(t *testing.T) {
	r := setupDuelRound(t)
	r.state.FullStart = true
	tick := func(a, b duelControls) [2]bool { return r.step([2]duelControls{a, b}, 1./60) }
	var none duelControls
	activate := duelControls{Chaos: true}
	click := duelControls{Attack: true, Hold: true}
	for i, c := range classes {
		// A level ray may miss the idle pose, particularly on the mage.
		// A centre-mass shot must find the same vulnerable part from both seats.
		for _, aimed := range []bool{false, true} {
			r.state.Next = [2]uint8{uint8(i), uint8(i)}
			r.reset()
			tick(activate, activate)
			for k := range r.bodies {
				b := &r.bodies[k]
				d := &b.level.duel
				d.playerHP, d.playerArmor = 1, 0
				if aimed && (c.id == "mage" || c.id == "battlebow") {
					r.targetBody(k)
					delta := rl.Vector3Subtract(d.bodyAim(), rl.Vector3Add(b.pos, up))
					f := &r.state.Fighters[k]
					f.Facing = facingDirection(delta)
					f.Weapon.Pitch = float32(-math.Atan2(float64(delta.Y), math.Hypot(float64(delta.X), float64(delta.Z))))
				}
			}
			tick(click, click)
			for range 110 {
				tick(none, none)
			}
			p, q := r.state.Fighters[0], r.state.Fighters[1]
			if p.HP != q.HP || aimed && p.HP != 0 || r.state.Wins != [2]uint32{} {
				t.Errorf("simultaneous attack for %s, aimed %v has HP %d %d, wins %v", c.id, aimed, p.HP, q.HP, r.state.Wins)
			}
			r.state.Wins = [2]uint32{}
		}
	}
	r.state.Next = [2]uint8{4, 1}
	r.reset()
	tick(activate, none)
	old := r.bodies[1].pos
	for frame := range 170 {
		tick(duelControls{Heavy: frame < 52}, none)
	}
	if push := floorDistance(old, r.bodies[1].pos); push < 2.3 || push > 2.55 || r.state.Fighters[1].Pos != r.bodies[1].pos {
		t.Error("charged hammer push", push)
	}
	r.state.Next = [2]uint8{3, 1}
	r.reset()
	tick(activate, none)
	for frame := range 85 {
		tick(duelControls{Heavy: frame < 52}, none)
	}
	tick(click, none)
	if fx := r.state.Fighters[0].Effects; fx.TraceCount != 1 || fx.TraceLeft == 0 {
		t.Error("arrow effect missing", fx.TraceCount, fx.TraceLeft)
	}
}
