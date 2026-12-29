package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func checkDuelWorld(t *testing.T, r *pcRound) {
	t.Helper()
	const dt = 1. / 60
	g := r.bodies[0].level
	if g.name == "Tomb" && len(g.crystals) != 2 {
		t.Fatalf("server has %d crystals", len(g.crystals))
	}
	for j, v := range g.items.placements {
		for i := range r.bodies {
			r.reset()
			b := &r.bodies[i]
			d := &b.level.duel
			b.pos = v.triggerBox().center
			r.arenaEffects(dt)
			if r.state.Taken != 0 {
				t.Fatal("full HP consumed vial", j)
			}
			d.playerHP -= 38
			r.arenaEffects(dt)
			bit := uint64(1) << j
			if r.state.Taken != bit || d.playerHP != 137 {
				t.Fatalf("J%d vial %d taken %#x HP %d", i+1, j, r.state.Taken, d.playerHP)
			}
			fx := b.duelEffects()
			if fx.Heal != 25 || fx.HealLeft != healFlashLife {
				t.Fatal("missing effect", fx.Heal, fx.HealLeft)
			}
			r.arenaEffects(dt)
			if d.playerHP != 137 {
				t.Fatal("vial used twice")
			}
			view := g.items.fresh()
			view.showDuelItems(r.state.Taken)
			if !view.placements[j].collected || view.collected != 1 {
				t.Fatal("unsynced vial", j)
			}
			r.reset()
			view.showDuelItems(r.state.Taken)
			if view.placements[j].collected || view.collected != 0 {
				t.Fatal("vial missing on reset", j)
			}
		}
	}
	for j, gate := range g.teleports {
		for i := range r.bodies {
			r.reset()
			b := &r.bodies[i]
			b.pos = worldPoint(gate.Origin)
			r.arenaEffects(dt)
			f := r.state.Fighters[i]
			if f.Pos != worldPoint(gate.Destination) || f.Pos != b.pos || f.Facing != gate.Heading || f.Portals != 1 || !b.jumping {
				t.Fatalf("J%d portal %d sent to %v expected %v", i+1, j, f.Pos, gate.Destination)
			}
			b.pos = worldPoint(gate.Origin)
			r.arenaEffects(dt)
			if r.state.Fighters[i].Portals != 1 {
				t.Fatal("no transit cooldown")
			}
		}
	}
	if g.name == "Cage" {
		for i := range r.bodies {
			r.reset()
			for j := range r.bodies {
				b := &r.bodies[j]
				b.level.duel.playerHP = 101
				b.pos = g.items.placements[0].triggerBox().center
				b.pos.X += float32(2*j-1) * .4
			}
			r.arenaEffects(dt)
			if r.state.Taken != 0 {
				t.Fatal("tie used vial", i)
			}
			b := &r.bodies[i]
			b.pos.X -= float32(2*i-1) * .1
			r.arenaEffects(dt)
			if b.level.duel.playerHP != 126 || r.bodies[1-i].level.duel.playerHP != 101 {
				t.Fatal("vial had seat priority", i)
			}
		}
	}
	if g.name == "Lava" || g.name == "Lava2" {
		surface := testLavaSpot(t, g, 4.3)
		for i := range r.bodies {
			r.reset()
			b := &r.bodies[i]
			b.pos = rl.Vector3Add(surface, up)
			b.jumping, b.verticalSpeed = true, -1
			for range 45 {
				r.step([2]duelControls{}, dt)
				if !b.jumping {
					break
				}
			}
			f := &r.state.Fighters[i]
			if b.jumping || !g.inLava(f.Pos) || f.BurnLeft == 0 || f.HP+f.Armor != 265 {
				t.Fatal("first burn", f.HP, f.Armor, f.Pos)
			}
			for range 29 {
				r.step([2]duelControls{}, dt)
			}
			if f.HP+f.Armor != 265 {
				t.Fatal("burned too soon")
			}
			r.step([2]duelControls{}, dt)
			if f.HP+f.Armor != 230 {
				t.Fatal("missing delayed burn", f.HP, f.Armor)
			}
			var in [2]duelControls
			in[i].Jump = true
			r.step(in, dt)
			for range 30 {
				r.step([2]duelControls{}, dt)
			}
			if !b.jumping || f.HP+f.Armor != 230 {
				t.Fatal("jump did not prevent burn", f.HP, f.Pos)
			}
			if g.name == "Lava2" {
				// The first exposed cell is under a deck at y=2.5 m.
				// The head must hit the underside and the character must
				// land again before the next half-second damage tick.
				r.reset()
				b.pos = testLavaSpot(t, g, 0)
				r.step([2]duelControls{}, dt)
				r.step(in, dt)
				peak := b.pos.Y
				for range 30 {
					r.step([2]duelControls{}, dt)
					peak = max(peak, b.pos.Y)
				}
				if b.jumping || peak < .6 || peak > .71 || f.HP+f.Armor != 230 {
					t.Fatal("jump under the bridge", peak, f.HP, f.Armor)
				}
			}
		}
	}
}
