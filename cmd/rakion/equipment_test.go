package main

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"rakion/internal/rkassets"
)

func (s *scene) campaignHero() *playerClass {
	hero, _ := s.campaignBuild()
	return hero
}

// A single visit shares the history used for attributes and equipment.
// Reopening the menu must see another client's receipts and reject damage
// to either part of the history without modifying the inventory.
func TestV292ArmoryProfileRefresh(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original DataSetup.xfs")
	}
	s := scene{actor: &geometry{class: &classes[1]}, level: &geometry{levelPack: filepath.Join(dir, "LevelsSV.xfs")}, progressDir: t.TempDir()}
	clear := stageClear{Class: "swordman", Rank: "A", Exp: 100, Gold: 700}
	if err := saveClear(s.stageDirectory("001"), clear); err != nil {
		t.Fatal(err)
	}
	round := battleReceipt{arenaPay: arenaPay{Gold: 150, Exp: 10}, Class: clear.Class, Arena: arenas[0], Mode: soloBattle,
		Seats: 2, Round: 1, Total: 1, Result: "victoria", Team: rkassets.DefaultCellTeam()}
	if err := saveReceipt(s.stageDirectory("arena"), "round", round); err != nil {
		t.Fatal(err)
	}
	before := testArmory(t, &s)
	if before.bag.gold != 850 || before.profile.credit.exp != 110 {
		t.Fatal(before.bag.gold, before.profile.credit)
	}
	buy := inventoryTrade{Item: rkassets.Life, Gold: 800, Qty: 10}
	if _, err := tradeInventory(s.progressDir, buy); err != nil {
		t.Fatal(err)
	}
	if err := saveClear(s.stageDirectory("048"), clear); err != nil {
		t.Fatal(err)
	}
	after := testArmory(t, &s)
	if after.bag.gold != 750 || after.bag.stock[rkassets.Life] != 10 || after.profile.credit.exp != 210 || before.bag.gold != 850 {
		t.Fatal(after.bag, after.profile.credit, before.bag)
	}
	if _, err := tradeInventory(s.progressDir, buy); err == nil {
		t.Fatal("spent rewards twice")
	}
	for _, file := range []string{"001/clear-bad.json", "arena/round-bad.json"} {
		path := filepath.Join(s.progressDir, file)
		if err := os.WriteFile(path, []byte("{"), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := s.openArmory(); err == nil {
			t.Fatalf("used a partial history after %s was damaged", file)
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	if got := testArmory(t, &s).bag; got.gold != 750 || got.trades != 1 || got.stock[rkassets.Life] != 10 {
		t.Fatal(got)
	}
}

func TestArmoryLedger(t *testing.T) {
	dir := t.TempDir()
	if err := saveClear(dir+"/001", stageClear{Class: "mage", Rank: "A", Seconds: 31, Kills: 2, Gold: 10000}); err != nil {
		t.Fatal(err)
	}
	for _, trade := range []inventoryTrade{
		{Gear: 999, Gold: 1, Qty: 1}, {Gear: 8000, Gold: 1, Qty: 1},
		{Gear: 1001, Gold: 1, Qty: 2}, {Gear: 1001, Gold: 0, Qty: 1},
		{Gear: 1001, Gold: 1, Qty: 1, Item: rkassets.Life}, {Gear: 7000, Gold: 1, Qty: 1, Heal: 20},
		{Gear: 1001, Gold: 10001, Qty: 1},
	} {
		if _, err := tradeInventory(dir, trade); err == nil {
			t.Fatal("accepted mixed or invalid trade", trade)
		}
	}
	done := make(chan bool, 12)
	for i := range 12 {
		id := 1001
		if i%2 == 1 {
			id = 7028
		}
		go func() {
			_, err := tradeInventory(dir, inventoryTrade{Gear: id, Gold: 2000, Qty: 1})
			done <- err == nil
		}()
	}
	bought := 0
	for range 12 {
		if <-done {
			bought++
		}
	}
	if bought != 4 {
		t.Fatalf("concurrent trades sold %d items", bought)
	}
	bag, err := tradeInventory(dir, inventoryTrade{Gold: 2000, Qty: 3, Heal: 20})
	if err != nil || bag.trades != 5 || bag.owned[1001] != 1 || bag.owned[7028] != 3 || bag.stock[rkassets.Life] != 3 || bag.gold != 0 {
		t.Fatal(bag, err)
	}
	if _, err := tradeInventory(dir, inventoryTrade{Gear: 7029, Gold: 1, Qty: 1}); err == nil {
		t.Fatal("shared ledger overspent")
	}
}

func testArmory(t *testing.T, s *scene) *armory {
	t.Helper()
	a, err := s.openArmory()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestV292Armory(t *testing.T) {
	withPracticeHeroes(t, []int{1}, func(t *testing.T, s *scene) {
		original := classes
		a := testArmory(t, s)
		if a.buy(s, 1001) == nil || a.buy(s, 2001) == nil || a.equip(s, 0, 1001) == nil {
			t.Fatal("unearned item accepted")
		}
		s.cellTeam = rkassets.DefaultCellTeam()
		roster, err := s.cellCatalog()
		if err != nil {
			t.Fatal(err)
		}
		const gold = 300000
		if err := saveClear(s.stageDirectory("001"), stageClear{Class: "swordman", Rank: "S", Exp: a.profile.growth.Thresholds[45], Seconds: 125, Kills: 150, Gold: gold}); err != nil {
			t.Fatal(err)
		}
		a = testArmory(t, s)
		stale := testArmory(t, s)
		oldstyle := s.actor.style
		kit := equipment{1001, 1101, 1201, 1301, 1401, 1501, 6036, 7028, 7028, 7028}
		for slot, id := range kit {
			if a.equip(s, slot, id) == nil {
				t.Fatalf("equipped %d without another copy", id)
			}
			if err := a.buy(s, id); err != nil {
				t.Fatalf("buy %d: %v", id, err)
			}
			if err := a.equip(s, slot, id); err != nil {
				t.Fatalf("slot %d: %v", slot, err)
			}
		}
		if a.buy(s, 7028) == nil || a.buy(s, 1001) == nil || a.buy(s, 2001) == nil || a.equip(s, 0, 7028) == nil || a.equip(s, 10, 7028) == nil || stale.equip(s, 1, 0) == nil {
			t.Fatal("accepted excess, wrong slot or stale build")
		}
		a = testArmory(t, s)
		if a.bag.gold != gold-69700 || a.worn != kit || s.actor.style != oldstyle {
			t.Fatal(a.bag, a.worn)
		}
		if err := a.applyLook(s); err != nil {
			t.Fatal(err)
		}
		for slot, v := range s.actor.style {
			item := a.byID[kit[slot]]
			if v.Model != item.Model || v.Tint != item.Tint {
				t.Fatalf("appearance mismatch in slot %d", slot)
			}
		}
		hero, bonus := s.campaignBuild()
		p := hero.stats
		if p.health != 162 || p.armor != 161 || p.basic != 95 || p.ranged != 102 || p.special != 111 || p.grip != 101 || p.cellDestruction != 19 || p.cellCapacity != 3200 || math.Abs(float64(p.attackSpeed)-98.54) > 0.0001 || p.moveSpeed != 7.5 || bonus.discount != 24 || bonus.chaos != 5 {
			t.Fatal(p, bonus)
		}
		if hero.hitDamage(100, meleeStrike, &opponent{}) != 113 || hero.hitDamage(100, meleeStrike, &opponent{character: true}) != 95 {
			t.Fatal("wrong damage")
		}
		got, err := s.cellCatalog()
		if err != nil {
			t.Fatal(err)
		}
		for i, c := range got {
			if c.capacity != 3200 {
				t.Fatal("CP capacity", c.capacity)
			}
			for j, stats := range c.Stats {
				if stats.SummonCP != (roster[i].Stats[j].SummonCP*76+50)/100 {
					t.Fatal("discount", i, j, stats.SummonCP)
				}
			}
		}
		for _, stage := range []int{1, 4} {
			if err := s.enterStage(stage); err != nil {
				t.Fatal(err)
			}
			if s.combatClass().stats != p || s.level.duel.playerHP != 162 || s.level.duel.playerArmor != 161 {
				t.Fatal("wrong stats in stage", stage, s.combatClass().stats)
			}
			if stage == 1 {
				m := s.level.waves
				m.chaosPoints = chaosPointCost
				m.activateChaos()
				if m.chaosUntil-m.elapsed != chaosDuration+5 {
					t.Fatal("chaos timer", m.chaosUntil)
				}
				if len(m.data.Cells) == 0 {
					t.Fatal("no cells")
				}
				for _, cell := range m.data.Cells {
					i := slices.IndexFunc(got, func(c cellTraining) bool { return c.Class == cell.Class })
					if i < 0 || cell.SummonCP != got[i].spawn().SummonCP {
						t.Fatal("actual CP", cell.Class, cell.SummonCP)
					}
				}
			}
		}
		if err := s.enterTutorial(false); err != nil {
			t.Fatal(err)
		}
		if s.combatClass() != &classes[1] || s.level.waves.chaosBonus != 0 {
			t.Fatal("gear in tutorial")
		}
		if err := s.startConfiguredBattle(0, leaderBattle, 4, botLineup{}); err != nil {
			t.Fatal(err)
		}
		if s.combatClass() != &classes[1] || s.level.duel.playerHP != 150 || classes != original {
			t.Fatal("gear in arena")
		}
		if err := a.equip(s, 9, 0); err != nil {
			t.Fatal(err)
		}
		if testArmory(t, s).worn[9] != 0 || s.campaignHero().stats.cellCapacity != 3000 {
			t.Fatal("unequip")
		}
		for _, raw := range []string{"null", "[1001]", "[2001,0,0,0,0,0,0,0,0,0]", "[1002,0,0,0,0,0,0,0,0,0]"} {
			if err := savePreference(s.progressDir, gearFile("swordman"), raw); err != nil {
				t.Fatal(err)
			}
			if _, err := s.openArmory(); err == nil || s.campaignHero() != &classes[1] {
				t.Fatal("invalid gear", raw)
			}
		}
	})
}

func TestV292GearLooks(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		a := testArmory(t, s)
		if err := s.loadWardrobe(); err != nil {
			t.Fatal(err)
		}
		if len(a.byID) != 82 {
			t.Fatalf("%s has %d offers", s.actor.class.id, len(a.byID))
		}
		for _, v := range a.byID {
			for lv := 1; lv <= rkassets.GoldUpgradeLimit; lv++ {
				up := refinedGear(v, lv)
				previous := refinedGear(v, lv-1)
				if up.Bonus == previous.Bonus || up.CPDiscount != v.CPDiscount || up.ChaosSeconds != v.ChaosSeconds {
					t.Fatal(v, lv)
				}
				for k, b := range v.Bonus {
					if b <= 0 && up.Bonus[k] != b || b > 0 && up.Bonus[k] <= previous.Bonus[k] {
						t.Fatal(v, lv, up)
					}
				}
			}
			if v.Slot >= rkassets.ArmorSlots {
				continue
			}
			if !slices.ContainsFunc(s.wardrobe[s.actor.class.id][v.Slot], func(w rkassets.ArmorItem) bool { return v.Model == w.Model && v.Tint == w.Tint }) {
				t.Errorf("look missing for %s %d", v.Name, v.ID)
			}
		}
	})
}

func TestV292Market(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1}, func(t *testing.T, s *scene) {
		a := testArmory(t, s)
		if a.profile.index == 0 {
			m := gearMarket{armory: a}
			if err := m.activate(s); err != nil || m.confirm != 0 || a.bag.trades != 0 {
				t.Fatal("locked offer", err)
			}
		}
		if err := saveClear(s.stageDirectory("001"), stageClear{Class: s.actor.class.id, Rank: "S", Exp: 13840, Seconds: 120, Kills: 60, Gold: 12000}); err != nil {
			t.Fatal(err)
		}
		m := gearMarket{armory: testArmory(t, s)}
		m.focusSlot(-1)
		const ring = 7000
		if m.offers()[m.row].ID != ring || m.slot != 9 {
			t.Fatal("unexpected ring selection")
		}
		click := func() {
			t.Helper()
			if err := m.activate(s); err != nil {
				t.Fatal(err)
			}
		}
		if m.profile.index == 0 {
			click()
			if m.confirm != ring || m.bag.trades != 0 {
				t.Fatal("spent on first click")
			}
			m.page(1)
			if m.row != gearPageSize || m.confirm != 0 {
				t.Fatal("page retained pending purchase")
			}
			m.page(-1)
			click()
			m.focusSlot(8)
			if m.confirm != 0 || m.bag.gold != 12000 {
				t.Fatal("slot retained pending purchase")
			}
			click()
			click()
			if m.bag.trades != 1 || m.spare(ring) != 1 || m.worn[8] != 0 {
				t.Fatal(m.bag, m.worn)
			}
			click()
			m.focusSlot(9)
			if label, ok := m.action(m.offers()[0]); !ok || label != "Comprar otra copia" {
				t.Fatal(label)
			}
			click()
			m.selectOffer(1)
			if m.confirm != 0 || m.spare(ring) != 0 {
				t.Fatal("item retained pending purchase")
			}
			m.focusSlot(8)
			click()
			if m.worn[8] != 0 || m.spare(ring) != 1 {
				t.Fatal("unequip")
			}
			m.focusSlot(9)
		} else if m.worn != (equipment{}) || m.bag.owned[ring] != 1 || m.bag.gold != 21300 {
			t.Fatal("slot leaked between classes or lost shared bag", m.worn, m.bag)
		} else {
			m.focusSlot(7)
		}
		click()
		if m.worn[m.slot] != ring || m.bag.trades != 1 || m.spare(ring) != 0 {
			t.Fatal("bought twice", m.worn, m.bag)
		}
		shown := m.compare(m.worn)
		p := s.campaignHero().stats
		if shown[rkassets.MoveSpeed] != p.moveSpeed || shown[rkassets.AttackSpeed] != p.attackSpeed {
			t.Fatal("misleading preview", shown, p)
		}
	})
}
