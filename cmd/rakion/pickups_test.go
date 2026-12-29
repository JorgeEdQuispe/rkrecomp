package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestCollectOnlyTouchedPickup(t *testing.T) {
	items := pickupProgress{placements: []pickup{
		{id: 127, transform: rl.MatrixTranslate(-34.5, 2, 34.5)},
		{id: 129, transform: rl.MatrixTranslate(-34.5, 2, -13.5)},
	}}
	items.collect(rl.NewVector3(-34.5, 0, 34.5))
	if items.collected != 0 {
		t.Fatal("collected an item through the platform")
	}
	feet := rl.NewVector3(-34, 2, 34.5)
	items.collect(feet)
	items.collect(feet)
	if items.collected != 1 || !items.placements[0].collected || items.placements[1].collected {
		t.Fatalf("unexpected pickup state: %+v", items.placements)
	}
}

func TestChallengeSupplies(t *testing.T) {
	g := geometry{}
	g.items.placements = []pickup{{transform: rl.MatrixIdentity(), collected: true}}
	g.items.collected = 1
	d := &g.duel
	d.challenge, d.enemyHP, d.playerHP = true, 100, 100
	d.supplies = g.items.fresh()
	feet := rl.Vector3{}
	effects := &effectBank{}
	g.collectItems(feet, effects)
	if d.supplies.collected != 0 || len(effects.pending) != 0 {
		t.Fatal("consumed healing at full health")
	}
	d.playerHP = 90
	g.collectItems(feet, effects)
	if d.playerHP != 100 || d.supplies.collected != 1 {
		t.Fatal("missing capped heal")
	}
	d.playerHP = 50
	g.collectItems(feet, effects)
	if d.playerHP != 50 {
		t.Fatal("healed twice from one pickup")
	}
	d.supplies = g.items.fresh()
	d.playerHP = 0
	g.collectItems(feet, effects)
	if d.playerHP != 0 || d.supplies.collected != 0 || g.items.collected != 1 {
		t.Fatal("invalid restart or defeat state")
	}
	if len(effects.pending) != 1 || effects.pending[0].cue != "effects/itemget" || effects.pending[0].source.anchor != playerBody {
		t.Fatalf("expected one audible pickup: %+v", effects.pending)
	}
}
