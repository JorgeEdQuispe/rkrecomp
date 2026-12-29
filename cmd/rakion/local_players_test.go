package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"rakion/internal/rkassets"
)

func TestLocalPlayers(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "etapas")
	if err := saveClear(filepath.Join(first, "001"), stageClear{Class: "mage", Rank: "B", Gold: 145, Exp: 18, Seconds: 60}); err != nil {
		t.Fatal(err)
	}
	p, err := readLocalPlayers(root)
	if err != nil || p.active != 0 || p.directory(0) != first || p.directory(-1) != "" || p.directory(len(p.names)) != "" {
		t.Fatal(p, err)
	}
	for _, name := range []string{"", "_ - ", "../../etc", "Pepe/7", "你好", strings.Repeat("ñ", 17), "JUGADOR 1"} {
		if p.rename(1, name) == nil {
			t.Fatalf("accepted invalid or duplicate name %q", name)
		}
	}
	for i := range p.names {
		if i == 0 {
			continue
		}
		if err := p.rename(i, "  Río  Ñandú "+string(rune('A'+i))); err != nil {
			t.Fatal(err)
		}
		if err := saveClear(filepath.Join(p.directory(i), "002"), stageClear{Class: "mage", Rank: "A", Gold: 10 * i, Exp: 20 * i, Seconds: 61}); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.rename(0, "Mi   perfil"); err != nil {
		t.Fatal(err)
	}
	if err := savePreference(root, activePlayerFile, "6"); err != nil {
		t.Fatal(err)
	}
	got, err := readLocalPlayers(root)
	if err != nil || got.active != 5 || got.names != p.names || got.names[0] != "Mi perfil" || got.names[5] != "Río Ñandú F" {
		t.Fatal(got, err)
	}
	menu := got.menu(&scene{})
	for i, row := range menu.records {
		want := 10 * i
		if i == 0 {
			want = 145
		}
		if row.partial || row.cleared != 1 || row.gold != want {
			t.Fatal(i, row)
		}
	}
	if err := savePreference(root, activePlayerFile, "../../otro"); err != nil {
		t.Fatal(err)
	}
	fallback, err := readLocalPlayers(root)
	if err == nil || fallback.active != 0 || fallback.names != p.names {
		t.Fatal("bad active slot", fallback, err)
	}
}

func TestV292LocalPlayers(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	p, err := readLocalPlayers(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(s.loadPlayerSlots(p.directory(0)))
	must(s.selectClass(1))
	original := s.actor.style
	a := testArmory(t, &s)
	must(saveClear(s.stageDirectory("001"), stageClear{Class: "swordman", Rank: "A", Kills: 140, Gold: 15000, Exp: a.profile.growth.Thresholds[45], Seconds: 40}))
	a = testArmory(t, &s)
	must(a.buy(&s, 1001))
	must(a.equip(&s, 0, 1001))
	must(a.applyLook(&s))
	trained := a.profile
	trained.points[0] = 6
	must(s.saveProfile(trained))
	must(s.equipCellLevel(0, "taurus", 12))
	must(s.assignPotion(0, rkassets.Armor))
	style := s.actor.style
	if style == original {
		t.Fatal("no appearance change")
	}
	must(p.rename(1, "Salón"))
	for i := 1; i < localPlayerCount; i++ {
		must(p.selectPlayer(&s, i))
		fresh := testArmory(t, &s)
		if s.smc != classes[1].body() || s.actor.style != original || s.potionSlots != defaultPotions() || s.cellTeam != rkassets.DefaultCellTeam() || s.cellLevels != [3]int{1, 1, 1} || fresh.profile.level() != 1 || fresh.worn != (equipment{}) || fresh.bag.gold != 0 || fresh.profile.points.total() != 0 {
			t.Fatal("leaked progress to", i, s.smc, s.cellTeam, fresh.profile)
		}
		must(saveClear(s.stageDirectory("002"), stageClear{Class: "swordman", Rank: "A", Gold: i, Seconds: 42}))
		restart, err := readLocalPlayers(p.root)
		if err != nil || restart.active != i || restart.directory(i) != s.progressDir || restart.names[1] != "Salón" {
			t.Fatal(restart, err)
		}
	}
	must(p.selectPlayer(&s, 0))
	restored := testArmory(t, &s)
	if s.actor.style != style || s.potionSlots[0] != rkassets.Armor || s.cellTeam[0] != "taurus" || s.cellLevels[0] != 12 || restored.worn[0] != 1001 || restored.bag.gold != a.bag.gold || restored.profile.points != trained.points {
		t.Fatal("failed to restore player", s.cellTeam, s.potionSlots, restored.worn, restored.bag)
	}
	actor := s.actor
	unchanged := func(i int) {
		t.Helper()
		if p.selectPlayer(&s, i) == nil || p.active != 0 || s.actor != actor || s.progressDir != p.directory(0) || s.cellTeam[0] != "taurus" || s.potionSlots[0] != rkassets.Armor {
			t.Fatal("failed switch changed current player", i)
		}
	}
	must(savePreference(p.directory(1), "pociones.json", "[]"))
	must(savePreference(p.directory(2), "armadura-swordman.json", "{"))
	must(savePreference(p.directory(3), "criaturas.txt", "????"))
	for i := 1; i <= 3; i++ {
		unchanged(i)
	}
	s.level.duel.active, s.level.duel.playerHP, s.level.duel.enemyHP = true, 100, 100
	unchanged(4)
	s.level.duel.active = false
	// Simulate an unwritable destination for the active profile marker.
	must(os.Rename(filepath.Join(p.root, activePlayerFile), filepath.Join(p.root, "old")))
	must(os.Mkdir(filepath.Join(p.root, activePlayerFile), 0700))
	unchanged(5)
	must(s.selectClass(2))
}
