package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"rakion/internal/rkassets"
)

func inventoryWithRings(t *testing.T, count int) (string, playerInventory) {
	t.Helper()
	dir := t.TempDir()
	if err := saveClear(dir+"/001", stageClear{Class: "mage", Rank: "S", Gold: 100000, Seconds: 40}); err != nil {
		t.Fatal(err)
	}
	var b playerInventory
	for i := 0; i < count; i++ {
		var err error
		b, err = tradeInventory(dir, inventoryTrade{Gear: 7000, Gold: 2704, Qty: 1})
		if err != nil {
			t.Fatal(err)
		}
	}
	return dir, b
}

func TestGearSaleReceipt(t *testing.T) {
	dir, bag := inventoryWithRings(t, 3)
	first, second, third := gearCopy{7000, 1}, gearCopy{7000, 2}, gearCopy{7000, 3}
	stale := bag.sale(third)
	if _, err := bag.refine(dir, third, 13001, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := tradeInventory(dir, stale); err == nil {
		t.Fatal("accepted changed level")
	}
	// Two classes wear the same ring. They use the strongest copy, then
	// the oldest remaining copy of equal level.
	for i, c := range classes {
		worn := equipment{rkassets.Ring: 7000}
		if i == 0 {
			worn[rkassets.Ring+1] = 7000
		}
		data, _ := json.Marshal(worn)
		if err := savePreference(dir, gearFile(c.id), string(data)); err != nil {
			t.Fatal(err)
		}
	}
	used, err := bag.wearers(dir)
	if err != nil || len(used[third]) != 5 || len(used[first]) != 1 || len(used[second]) != 0 {
		t.Fatal(used, err)
	}
	for _, p := range []gearCopy{first, third} {
		if _, err := tradeInventory(dir, bag.sale(p)); err == nil || !strings.Contains(err.Error(), classes[0].label) {
			t.Fatal("sold a used ring", p, err)
		}
	}
	tx := bag.sale(second)
	if tx.Gold != -1081 {
		t.Fatalf("refund %d", tx.Gold)
	}
	for _, mutate := range []func(*inventoryTrade){
		func(q *inventoryTrade) { q.Gold-- }, func(q *inventoryTrade) { q.Gear++ }, func(q *inventoryTrade) { q.Heal = 20 }, func(q *inventoryTrade) { q.Item = rkassets.Life }, func(q *inventoryTrade) { q.Upgrade = &refinement{} }, func(q *inventoryTrade) { q.Qty = 1 }, func(q *inventoryTrade) { q.Sale.Receipt++ }, func(q *inventoryTrade) { q.Sale.Piece.Serial = 0 },
	} {
		bad := bag.sale(second)
		mutate(&bad)
		if _, err := tradeInventory(dir, bad); err == nil {
			t.Fatal("accepted invalid sale", bad)
		}
	}
	after, err := tradeInventory(dir, tx)
	if err != nil || after.gold != bag.gold+1081 || after.owned[7000] != 2 || after.rankedCopy(7000, 1) != second || after.refined[second].Level != 1 || after.purchases[second].number != 3 || after.refined[third].Level != 0 {
		t.Fatal(after, err)
	}
	reloaded, err := readInventory(dir)
	if err != nil || !reflect.DeepEqual(after, reloaded) {
		t.Fatal(reloaded, err)
	}
	used, err = after.wearers(dir)
	if err != nil || len(used[second]) != 5 || len(used[first]) != 1 {
		t.Fatal(used, err)
	}
	if _, err = tradeInventory(dir, tx); err == nil {
		t.Fatal("duplicate sale")
	}
}

func TestGearSaleConcurrency(t *testing.T) {
	dir, bag := inventoryWithRings(t, 1)
	key := gearCopy{7000, 1}
	tx := bag.sale(key)
	done := make(chan bool, 12)
	for range cap(done) {
		go func() { _, err := tradeInventory(dir, tx); done <- err == nil }()
	}
	wins := 0
	for range cap(done) {
		if <-done {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("one sale gave %d refunds", wins)
	}
	next, err := tradeInventory(dir, inventoryTrade{Gear: 7000, Gold: 2704, Qty: 1})
	if err != nil || next.gold != 100000-2*2704+1081 || next.owned[7000] != 1 {
		t.Fatal(next, err)
	}
	if _, err = tradeInventory(dir, tx); err == nil {
		t.Fatal("sold a new purchase using an old confirmation")
	}
	if _, err = bag.refine(dir, key, 13001, 1); err == nil {
		t.Fatal("applied an old refinement to the replacement")
	}
	if err := savePreference(dir, gearFile(classes[2].id), "[]"); err != nil {
		t.Fatal(err)
	}
	if _, err = tradeInventory(dir, next.sale(key)); err == nil {
		t.Fatal("sold with unknown equipment")
	}
}

func TestGearSalePreservesHistory(t *testing.T) {
	dir, b := inventoryWithRings(t, 1)
	key := gearCopy{7000, 1}
	// Legacy receipts did not need a purchase identifier.
	r := refinement{Piece: key, Material: 13001, Chance: 65, Roll: 100}
	data, _ := json.Marshal(inventoryTrade{Upgrade: &r, Gold: 1000})
	if err := savePreference(dir+"/inventario", "op-000000000002.json", string(data)); err != nil {
		t.Fatal(err)
	}
	b, err := readInventory(dir)
	if err != nil || b.refined[key].Misses != 1 {
		t.Fatal(b, err)
	}
	b, err = tradeInventory(dir, b.sale(key))
	if err != nil || b.trades != 3 || b.gold != 100000-2704-1000+1081 || len(b.owned)+len(b.purchases)+len(b.refined) != 0 {
		t.Fatal(b, err)
	}
}

func TestV292GearChest(t *testing.T) {
	withPracticeHeroes(t, []int{1}, func(t *testing.T, s *scene) {
		a := testArmory(t, s)
		clear := stageClear{Class: s.actor.class.id, Rank: "S", Gold: 300000, Seconds: 45, Exp: a.profile.growth.Thresholds[45]}
		if err := saveClear(s.stageDirectory("001"), clear); err != nil {
			t.Fatal(err)
		}
		m := gearMarket{armory: testArmory(t, s)}
		if err := m.openChest(s); err != nil {
			t.Fatal(err)
		}
		if m.chest.selected().ID != 0 {
			t.Fatal("empty chest had equipment")
		}
		m.chest.requestSale(&m.bag)
		if m.chest.pending != nil {
			t.Fatal("sale without selection")
		}
		for _, id := range []int{1001, 1101, 1201, 1301, 1401, 1501, 6036, 7028, 7028, 7028} {
			if err := m.buy(s, id); err != nil {
				t.Fatal(err)
			}
		}
		if err := m.equip(s, 7, 7028); err != nil {
			t.Fatal(err)
		}
		if err := m.openChest(s); err != nil {
			t.Fatal(err)
		}
		c := m.chest
		if len(c.rows) != 10 || c.selected() != (gearCopy{7028, 3}) {
			t.Fatal(c.rows)
		}
		c.page(-1)
		if c.index != gearPageSize {
			t.Fatal("page backward", c.index)
		}
		c.page(1)
		if c.index != 0 {
			t.Fatal("page forward", c.index)
		}
		c.list(m.armory, 2)
		if len(c.rows) != 1 || c.selected() != (gearCopy{7028, 1}) {
			t.Fatal(c.rows)
		}
		c.requestSale(&m.bag)
		if c.pending != nil || c.notice == "" {
			t.Fatal("sold a used item")
		}
		m.showChestItem()
		if m.chest != nil || m.slot != 7 || m.offers()[m.row].ID != 7028 {
			t.Fatal(m.slot, m.row)
		}
		if err := m.openChest(s); err != nil {
			t.Fatal(err)
		}
		m.chest.list(m.armory, 1)
		m.showChestItem()
		if m.slot != 8 || m.offers()[m.row].ID != 7028 {
			t.Fatal("spare", m.slot, m.row)
		}
		if err := m.openChest(s); err != nil {
			t.Fatal(err)
		}
		c = m.chest
		c.list(m.armory, 1)
		if len(c.rows) != 9 {
			t.Fatal("free pieces", c.rows)
		}
		c.requestSale(&m.bag)
		c.selectRow(4)
		c.page(1)
		if c.index != 0 || c.pending == nil {
			t.Fatal("changed piece during confirmation")
		}
		before := m.bag.gold
		price := m.byID[7028].Gold
		m.confirmSale(s)
		m.confirmSale(s)
		if m.bag.gold != before+2*price/5 || m.bag.owned[7028] != 2 || len(m.chest.rows) != 8 {
			t.Fatal(m.bag)
		}
		// The live trade checks every class again after the confirmation opens.
		m.chest.requestSale(&m.bag)
		if err := savePreference(s.progressDir, gearFile("mage"), "[0,0,0,0,0,0,0,7028,7028,0]"); err != nil {
			t.Fatal(err)
		}
		m.confirmSale(s)
		if m.bag.owned[7028] != 2 || m.chest.pending != nil || len(m.chest.rows) != 7 || !strings.Contains(m.chest.notice, "Mago") {
			t.Fatal(m.chest.notice, m.chest.rows)
		}
		// A newer purchase with the same ID cannot be equipped by a stale window.
		stale := testArmory(t, s)
		if _, err := tradeInventory(s.progressDir, m.bag.sale(gearCopy{1001, 1})); err != nil {
			t.Fatal(err)
		}
		if err := m.buy(s, 1001); err != nil {
			t.Fatal(err)
		}
		if err := stale.equip(s, 0, 1001); err == nil {
			t.Fatal("equipped a different copy from a stale window")
		}
	})
}
