package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"rakion/internal/rkassets"
)

func TestRefineryLedger(t *testing.T) {
	dir := t.TempDir()
	if err := saveClear(filepath.Join(dir, "001"), stageClear{Class: "mage", Rank: "S", Seconds: 45, Kills: 32, Gold: 100000}); err != nil {
		t.Fatal(err)
	}
	bag, err := tradeInventory(dir, inventoryTrade{Gear: 7000, Gold: 2700, Qty: 1})
	if err != nil {
		t.Fatal(err)
	}
	key := gearCopy{7000, 1}
	for _, bad := range []struct {
		piece    gearCopy
		id, roll int
	}{
		{key, 13002, 1}, {key, 13005, 1}, {key, 13006, 1}, {key, 13004, 101}, {key, 13001, 0},
		{gearCopy{7000, 0}, 13004, 1}, {gearCopy{7000, 2}, 13004, 1}, {gearCopy{7001, 1}, 13004, 1},
	} {
		if _, err := bag.refine(dir, bad.piece, bad.id, bad.roll); err == nil {
			t.Fatal(bad)
		}
	}
	r := &refinement{Piece: key, Material: 13001, Chance: 65, Roll: 65}
	for _, bad := range []inventoryTrade{{Gold: 1, Upgrade: r}, {Gold: 1000, Upgrade: r, Qty: 1}, {Gold: 1000, Upgrade: r, Gear: 7000}, {Gold: 1000, Upgrade: r, Heal: 20}, {Gold: 1000, Upgrade: r, Item: rkassets.Life}} {
		if err := bag.check(bad); err == nil {
			t.Fatal(bad)
		}
	}
	r.Chance++
	if err := bag.check(inventoryTrade{Gold: 1000, Upgrade: r}); err == nil {
		t.Fatal("wrong probability accepted")
	}
	done := make(chan bool, 12)
	for range cap(done) {
		go func(b playerInventory) {
			_, e := b.refine(dir, key, 13001, 66)
			done <- e == nil
		}(bag)
	}
	n := 0
	for range cap(done) {
		if <-done {
			n++
		}
	}
	if n != 1 {
		t.Fatal(n, "charges for one preview")
	}
	bag, err = readInventory(dir)
	if err != nil || bag.gold != 96300 || bag.trades != 2 || bag.refined[key] != (polish{Misses: 1}) {
		t.Fatal(bag, err)
	}
	receipt, err := bag.refine(dir, key, 13001, 75)
	if err != nil || receipt.Chance != 75 || bag.refined[key] != (polish{Level: 1}) {
		t.Fatal(receipt, err)
	}
	for level := 1; level < 10; level++ {
		id := 13001
		if level >= 4 {
			if _, err = bag.refine(dir, key, id, 1); err == nil {
				t.Fatal("Mithril above +4")
			}
			id = 13004
		}
		if _, err = bag.refine(dir, key, id, 1); err != nil || bag.refined[key] != (polish{Level: level + 1}) {
			t.Fatal(level, err)
		}
	}
	if _, err := bag.refine(dir, key, 13004, 1); err == nil {
		t.Fatal("Ereutel above +10")
	}
	if bag.gold != 74300 || bag.trades != 12 {
		t.Fatal(bag)
	}
	file := filepath.Join(dir, "inventario", fmt.Sprintf("op-%012d.json", bag.trades+1))
	if err := os.WriteFile(file, []byte(`{"spent":1000,"refine":{"piece":{"id":7000,"copy":1},"before":{"level":0},"material":13001,"chance":65,"roll":12}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readInventory(dir); err == nil {
		t.Fatal("receipt replay accepted a stale result")
	}
}

func TestRefineryOddsAndCopies(t *testing.T) {
	for _, id := range []int{13001, 13004} {
		gem, _ := rkassets.GoldGem(id)
		prev := 101
		for lv := 0; lv < gem.Limit; lv++ {
			base := polish{Level: lv}.chance(id)
			if base <= 0 || base >= prev {
				t.Fatal(id, lv, base)
			}
			prev = base
			for misses := 0; misses < 10; misses++ {
				old := polish{Level: lv, Misses: misses}
				odds := old.chance(id)
				if odds != min(100, base+misses*10) {
					t.Fatal(old, odds)
				}
				success := 0
				for n := 1; n <= 100; n++ {
					changed := refinement{Before: old, Chance: odds, Roll: n}.result()
					if changed.Level != lv {
						if changed.Level != lv+1 || changed.Misses != 0 {
							t.Fatal(changed)
						}
						success++
					} else if changed.Misses != misses+1 {
						t.Fatal(changed)
					}
				}
				if success != odds {
					t.Fatal(id, lv, odds, success)
				}
				if odds == 100 {
					break
				}
			}
		}
	}
	bag := playerInventory{owned: map[int]int{7000: 3}, refined: map[gearCopy]polish{{7000, 3}: {Level: 4}, {7000, 2}: {Level: 1}, {7000, 1}: {Level: 1}}}
	for rank, serial := range []int{3, 1, 2, 0} {
		if got := bag.rankedCopy(7000, rank+1); got.Serial != serial {
			t.Fatal(rank, got)
		}
	}
	if err := bag.check(inventoryTrade{Upgrade: &refinement{Piece: gearCopy{7000, 3}, Before: polish{Level: 4}, Chance: 62, Roll: 1, Material: 13004}, Gold: 3000}); err == nil {
		t.Fatal("spent unavailable gold")
	}
}

func TestV292RefinedGear(t *testing.T) {
	withPracticeHeroes(t, []int{1}, func(t *testing.T, s *scene) {
		a := testArmory(t, s)
		if err := saveClear(s.stageDirectory("001"), stageClear{Class: s.actor.class.id, Rank: "S", Exp: a.profile.growth.Thresholds[50], Gold: 160000, Kills: 135, Seconds: 203}); err != nil {
			t.Fatal(err)
		}
		a = testArmory(t, s)
		kit := equipment{1001, 0, 0, 0, 1401, 0, 6036, 7000, 7000, 7000}
		for slot, id := range kit {
			if id == 0 {
				continue
			}
			if err := a.buy(s, id); err != nil {
				t.Fatal(err)
			}
			if err := a.equip(s, slot, id); err != nil {
				t.Fatal(err)
			}
		}
		before, e := s.campaignBuild()
		for _, op := range []struct {
			piece  gearCopy
			levels int
		}{{gearCopy{1001, 1}, 10}, {gearCopy{1401, 1}, 3}, {gearCopy{7000, 3}, 2}} {
			for n := 0; n < op.levels; n++ {
				if _, err := a.bag.refine(s.progressDir, op.piece, 13004, 1); err != nil {
					t.Fatal(err)
				}
			}
		}
		after, updated := s.campaignBuild()
		delta := after.stats.moveSpeed - before.stats.moveSpeed
		if math.Abs(float64(delta-.01)) > .00001 || updated.tiers != [6]int{10, 0, 0, 0, 3, 0} || after.stats.health != before.stats.health+10 || updated.discount != e.discount || updated.chaos != e.chaos {
			t.Fatal("refined stats", delta, updated, after.stats)
		}
		a = testArmory(t, s)
		m := gearMarket{armory: a}
		m.focusSlot(7)
		if err := m.openRefinery(s); err != nil {
			t.Fatal(err)
		}
		if m.smith.piece != (gearCopy{7000, 3}) {
			t.Fatal("wrong ring", m.smith.piece)
		}
		m.smith.confirm = true
		m.smith.cycleCopy(&m, 1)
		if m.smith.confirm || m.smith.piece.Serial != 1 {
			t.Fatal("confirmation persisted across copies")
		}
		if err := a.equip(s, 7, 0); err != nil {
			t.Fatal(err)
		}
		if a.wornCopy(a.worn, 8) != (gearCopy{7000, 3}) || a.wornCopy(a.worn, 9) != (gearCopy{7000, 1}) {
			t.Fatal("unequip lost best copy")
		}
		if math.Abs(float64(after.stats.moveSpeed-s.campaignHero().stats.moveSpeed-.026)) > .00001 {
			t.Fatal("wrong ring removed")
		}
		if err := s.enterStage(1); err != nil {
			t.Fatal(err)
		}
		if s.level.gearTiers != updated.tiers || s.combatClass().stats.health != after.stats.health {
			t.Fatal("missing upgrade in combat")
		}
		if err := s.enterStage(4); err != nil {
			t.Fatal(err)
		}
		if s.level.gearTiers != updated.tiers || s.combatClass().stats.health != after.stats.health {
			t.Fatal("tower did not use upgrades")
		}
		if err := s.enterTutorial(false); err != nil {
			t.Fatal(err)
		}
		if s.level.gearTiers != [6]int{} || s.combatClass() != s.actor.class {
			t.Fatal("upgrade leaked into tutorial")
		}
	})
}
