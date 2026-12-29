package main

import (
	"testing"

	"rakion/internal/rkassets"
)

func TestArenaRivalCatalog(t *testing.T) {
	targets := practiceTargets()
	rivals := arenaOpponents(targets, nil)
	ids := make(map[string]bool)
	if len(rivals) != 19 || rivals[0].target.id != "nak" {
		t.Fatal("missing duel targets", len(rivals))
	}
	for _, r := range rivals {
		f := r.target.foe
		if f.character || f.attack == "" || f.warning == "" || f.hp <= 0 || f.damage <= 0 || ids[r.target.id] {
			t.Fatal("invalid opponent", r)
		}
		ids[r.target.id] = true
	}
	for _, k := range rkassets.CellTypes() {
		if !ids[k.Class] {
			t.Errorf("no duel for %s", k.Class)
		}
	}
	for i := range 18 {
		if cellPage(cellPage(i, 1, 18), -1, 18) != i || cellPage(i, 1, 18)/6 != (i/6+1)%3 {
			t.Fatalf("page navigation from %d", i)
		}
	}
}

func TestV292ArenaRivals(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	g := gallery{mode: modeOptions{activity: 1, targets: practiceTargets()}}
	g.mode.loadBattles(s.level.levelPack)
	if len(g.mode.rivals) != 19 {
		t.Fatal(len(g.mode.rivals))
	}
	for i, r := range g.mode.rivals {
		if r.target.id == "blackcrossbow" {
			g.mode.rival = i
			break
		}
	}
	if err := g.enterArena(&s); err != nil {
		t.Fatal(err)
	}
	for _, challenge := range []bool{false, true, false} {
		if err := s.startEncounter(challenge); err != nil {
			t.Fatal(err)
		}
		d := &s.level.duel
		if d.challenge != challenge || challenge && d.foe().name != "Nak" || !challenge && d.foe().name != "BlackCrossbow" {
			t.Fatal("restart changed rival or challenge", d.foe().name, challenge)
		}
	}
	for i, name := range arenas {
		if err := s.selectArena(i); err != nil {
			t.Fatal(err)
		}
		pos, yaw := s.pos, s.yaw
		for j := range g.mode.rivals {
			r := &g.mode.rivals[j]
			id := r.target.id
			s.level.singleRival = r
			s.land(pos)
			s.yaw, s.guarding, s.jumping = yaw, false, false
			if err := s.startEncounter(false); err != nil {
				t.Errorf("%s/%s: %v", name, id, err)
				continue
			}
			d := &s.level.duel
			if d.practice != nil || d.foe() != &r.target.foe || !d.active || d.enemyHP != r.target.foe.hp || d.bodyTint != r.tint {
				t.Fatal(name, id, "rival setup")
			}
			hp := d.playerHP
			warned := false
			for f := 0; f < 180 && hp == d.playerHP; f++ {
				pose := standing
				s.fight(1./30, &pose, false, false)
				if d.attackWindup > 0 && d.cellStrike != nil {
					warned = true
				}
			}
			if hp == d.playerHP || !warned {
				t.Errorf("%s/%s: windup=%v, hp %d -> %d, player %+v, rival %+v, clip %s", name, id, warned, hp, d.playerHP, pos, d.pos, d.motion.play.Name())
			}
		}
		t.Logf("Arena %s, %d rivales", name, len(g.mode.rivals))
	}
}
