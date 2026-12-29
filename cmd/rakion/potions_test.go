package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"rakion/internal/rkassets"
)

func TestV292PotionShop(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original items.dat")
	}
	s := scene{level: &geometry{levelPack: filepath.Join(dir, "LevelsSV.xfs")}, progressDir: t.TempDir()}
	packs, bag, err := s.potionShop()
	if err != nil || len(packs) != 24 || bag.gold != 0 {
		t.Fatal(packs, bag, err)
	}
	for i, price := range []int{800, 2000, 5600, 1200, 3200, 8800, 800, 2000, 5600, 1200, 3200, 8800, 1000, 2600, 7200, 200, 1800, 17000, 1200, 6400, 20400, 600, 1600, 4000} {
		pack := packs[i]
		qty := [3]int{10, 30, 100}
		if pack.Kind == rkassets.SteamPack {
			qty = [3]int{1, 10, 100}
		}
		if pack.Kind == rkassets.Fear {
			qty = [3]int{5, 30, 100}
		}
		if pack.Gold != price || pack.Count != qty[i%3] || pack.Kind != rkassets.Potions()[i/3] {
			t.Fatal(pack)
		}
	}
}

func TestPotionInventory(t *testing.T) {
	dir := t.TempDir()
	s := scene{progressDir: dir, level: &geometry{duel: encounter{active: true, playerHP: 100, enemyHP: 100}}}
	s.level.duel.startVitals(&classes[4]) // 180 HP; a 20% potion restores 36.
	if err := saveClear(s.stageDirectory("004"), stageClear{Class: "mage", Rank: "S", Gold: 800}); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := tradeInventory(dir, inventoryTrade{Gold: 800, Heal: 20, Qty: 10})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	success := 0
	for err := range errs {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("got %d purchases with gold for one pack", success)
	}
	s.usePotion(rkassets.Life) // Full health must not spend an item.
	s.level.duel.playerHP = 70
	s.usePotion(rkassets.Life) // The campaign bag cannot be spent outside Stages.
	if s.level.duel.playerHP != 70 {
		t.Fatal("campaign potion healed outside Stages")
	}
	s.level.waves = &waveRun{}
	s.usePotion(rkassets.LifePlus) // No HP+1 in the bag.
	s.usePotion(rkassets.Life)
	if s.level.duel.playerHP != 106 || s.level.duel.playerArmor != 180 {
		t.Fatal("incorrect HP recovery", s.level.duel.playerHP)
	}
	s.usePotion(rkassets.Life)
	s.level.duel.playerHP = 0
	s.usePotion(rkassets.Life) // Does not revive a defeated player.
	bag, err := readInventory(dir)
	if err != nil || s.level.duel.playerHP != 0 || bag.gold != 0 || bag.stock[rkassets.Life] != 8 || bag.trades != 3 {
		t.Fatal(bag, err)
	}
	clear, err := readProgress(s.stageDirectory("004"))
	if err != nil || clear.Clears != 1 || clear.Gold != 800 {
		t.Fatal("spending changed an earned reward", clear, err)
	}
}

func stockedHero(t *testing.T) *scene {
	t.Helper()
	s := &scene{progressDir: t.TempDir(), actor: &geometry{class: &classes[4]}, level: motionLane(-4)}
	s.level.duel.startVitals(s.actor.class)
	s.level.waves = &waveRun{data: &rkassets.WaveStage{ID: 1}, elapsed: 7}
	s.level.waves.data.Cells[0].Class = "nak"
	if err := saveClear(s.stageDirectory("001"), stageClear{Class: "blacksmith", Rank: "S", Gold: 8000}); err != nil {
		t.Fatal(err)
	}
	for _, k := range rkassets.Potions() {
		if _, err := tradeInventory(s.progressDir, inventoryTrade{Gold: 800, Item: k, Qty: 2}); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func TestPotionResources(t *testing.T) {
	s := stockedHero(t)
	d, m := &s.level.duel, s.level.waves
	for _, k := range []rkassets.Potion{rkassets.Life, rkassets.Armor, rkassets.ArmorPlus} {
		s.usePotion(k)
	}
	d.playerArmor = 100
	s.usePotion(rkassets.Armor)
	if d.playerArmor != 136 {
		t.Fatal(d.playerArmor)
	}
	s.usePotion(rkassets.ArmorPlus)
	if d.playerArmor != 180 || d.playerHP != 180 {
		t.Fatal(d.playerArmor, d.playerHP)
	}
	s.usePotion(rkassets.CellPower)
	if m.cp != 900 {
		t.Fatal(m.cp)
	}
	m.cp = 2900
	s.usePotion(rkassets.CellPower)
	if m.cp != 3000 {
		t.Fatal(m.cp)
	}
	s.level.tower = &towerRun{phase: towerFight, elapsed: 4}
	s.level.waves = nil
	s.usePotion(rkassets.CellPower)
	d.playerHP = 150
	s.usePotion(rkassets.LifePlus)
	if d.playerHP != 180 {
		t.Fatal(d.playerHP)
	}
	s.usePotion(rkassets.Scouter)
	if s.level.supplies.scoutUntil != 64 {
		t.Fatal("tower timer")
	}
	s.level.tower.phase = towerWon
	s.usePotion(rkassets.SteamPack)
	bag, err := readInventory(s.progressDir)
	if err != nil || bag.trades != 14 || bag.stock[rkassets.Life] != 2 || bag.stock[rkassets.Armor] != 1 || bag.stock[rkassets.ArmorPlus] != 1 || bag.stock[rkassets.CellPower] != 0 || bag.stock[rkassets.SteamPack] != 2 {
		t.Fatal(bag, err)
	}
}

func TestPotionBuffs(t *testing.T) {
	s := stockedHero(t)
	d, m := &s.level.duel, s.level.waves
	trained := *d.hero
	trained.stats.basic = 100
	d.hero = &trained
	d.playerHP = 54
	s.usePotion(rkassets.SteamPack)
	if d.playerHP != 54 || s.combatClass() != d.hero {
		t.Fatal("lethal activation")
	}
	d.playerHP = 180
	s.usePotion(rkassets.SteamPack)
	s.usePotion(rkassets.SteamPack)
	s.usePotion(rkassets.Scouter)
	s.usePotion(rkassets.Scouter)
	c := s.combatClass()
	if c.hitDamage(100, standing, &opponent{character: true}) != 130 || c.stats.ranged != 156 || c.stats.grip != 156 || c.stats.special != 162.5 || c.stats.cellDestruction != trained.stats.cellDestruction {
		t.Fatal("attack bonus did not apply to trained stats", c)
	}
	a := &s.level.supplies
	if d.playerHP != 126 || d.playerArmor != 180 || a.steamUntil != 37 || a.scoutUntil != 67 || d.hero.stats.basic != 100 || s.actor.class.stats.basic != 80 {
		t.Fatal("altered base class or stacked effect", d.playerHP, d.playerArmor, *a)
	}
	m.elapsed = 36.99
	if s.combatClass() != c {
		t.Fatal("premature expiry")
	}
	m.elapsed = 37
	if s.combatClass() != d.hero || !a.active(m.elapsed) {
		t.Fatal("attack should expire before scouter")
	}
	m.elapsed = 67
	if a.active(m.elapsed) {
		t.Fatal("late expiry")
	}
	m.battle = &arenaBattle{}
	s.usePotion(rkassets.SteamPack)
	m.battle, m.tutorial = nil, &tutorialRun{}
	s.usePotion(rkassets.SteamPack)
	m.tutorial, m.finished = nil, true
	s.usePotion(rkassets.Scouter)
	bag, err := readInventory(s.progressDir)
	if err != nil || bag.trades != 10 {
		t.Fatal(bag, err)
	}
}

func TestPotionFear(t *testing.T) {
	s := stockedHero(t)
	m := s.level.waves
	for i := range 10 {
		m.enemies = append(m.enemies, stageCreature{encounter: encounter{enemyHP: 100, attackWindup: 1}})
		m.enemies[i].pos.Z = -2
	}
	m.enemies[0].friendly = true
	m.enemies[1].dummy = true
	m.enemies[2].immortal = true
	m.enemies[3].enemyHP = 0
	m.enemies[4].pos.Z = -5 // four-metre wall between us
	m.enemies[5].pos.Z = 6.1
	m.enemies[6].gripped = true
	m.enemies[7].dropRemaining = 1
	m.enemies[8].knockedDown = true
	m.enemies[9].heldLeft = .5
	s.usePotion(rkassets.Fear)
	for i := range m.enemies {
		if m.enemies[i].stunLeft != 0 {
			t.Fatal("invalid Fear target", i)
		}
	}
	m.enemies[9].heldLeft = 0
	m.enemies[5].pos.Z = 6
	s.usePotion(rkassets.Fear)
	for i := range m.enemies {
		c := &m.enemies[i]
		if (c.stunLeft > 0 && c.attackWindup == 0) != (i == 5 || i == 9) {
			t.Fatal("wrong target", i)
		}
	}
	bag, err := readInventory(s.progressDir)
	if err != nil || bag.stock[rkassets.Fear] != 1 {
		t.Fatal(bag, err)
	}
}

func TestPotionReceipts(t *testing.T) {
	s := stockedHero(t)
	for _, trade := range []inventoryTrade{{Gold: 1, Qty: 1}, {Item: 59002, Gold: 1, Qty: 1}, {Item: rkassets.Life, Heal: 20, Qty: -1}, {Heal: 20, Qty: -2}, {Heal: 40, Qty: -1, Gold: 1}, {Item: rkassets.Fear, Qty: 0}, {Heal: 20, Gold: 1, Qty: int(^uint(0) >> 1)}} {
		if _, err := tradeInventory(s.progressDir, trade); err == nil {
			t.Fatal("accepted malformed purchase", trade)
		}
	}
	file := filepath.Join(s.progressDir, "inventario", "op-000000000009.json")
	for _, bad := range []string{`{"spent":999999,"heal":40,"quantity":100}`, `{"spent":0,"item":12000,"heal":20,"quantity":-1}`, `{"spent":-1,"quantity":1}`, `{"quantity":-1,"item":7000}`} {
		if err := os.WriteFile(file, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readInventory(s.progressDir); err == nil {
			t.Fatal("accepted corrupt receipt", bad)
		}
		s.usePotion(rkassets.SteamPack)
		if s.level.duel.playerHP != 180 || s.level.supplies.steamUntil > 0 {
			t.Fatal("credited despite a failed trade")
		}
	}
}

func TestPotionSlots(t *testing.T) {
	dir := t.TempDir()
	slots, err := loadPotions(dir)
	if err != nil || slots != defaultPotions() || slots.index(rkassets.SteamPack) >= 0 {
		t.Fatal(slots, err)
	}
	s := scene{progressDir: dir, potionSlots: slots}
	if err := s.assignPotion(2, rkassets.Life); err != nil {
		t.Fatal(err)
	}
	if err := s.assignPotion(5, rkassets.Scouter); err != nil {
		t.Fatal(err)
	}
	got, err := loadPotions(dir)
	if err != nil || got[0] != rkassets.Armor || got[2] != rkassets.Life || got[5] != rkassets.Scouter || got != s.potionSlots {
		t.Fatal(got, err)
	}
	for _, json := range []string{"[12000,12001]", "[12000,12000,12010,12011,12070,12030]", "[0,12000,12010,12011,12070,12030]", "[12000,12001,12010,12011,12070,12030,12050]"} {
		if err := savePreference(dir, "pociones.json", json); err != nil {
			t.Fatal(err)
		}
		if got, err := loadPotions(dir); got != defaultPotions() || err == nil {
			t.Fatal(json, got, err)
		}
	}
}
