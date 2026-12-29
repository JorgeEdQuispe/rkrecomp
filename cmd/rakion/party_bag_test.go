package main

import (
	"testing"

	"rakion/internal/rkassets"
)

func TestPartyBags(t *testing.T) {
	for i := 0; i < 4; i++ {
		p := testParty(4)
		p.lineup.profiles = [4]int{0, 2, 3, 4}
		p.field.elapsed = 7
		p.field.data.Cells[0].Class = "nak"
		host := p.seats[0].body
		for j, seat := range p.seats {
			b := seat.body
			b.progressDir = stockedHero(t).progressDir
			b.potionSlots = defaultPotions()
			b.actor = &geometry{class: &classes[j]}
			b.level.duel.playerHP = 55
			b.level.duel.playerArmor = 5
			p.seats[j].cell.Class = "panzer"
		}
		b := p.seats[i].body
		p.field.enemies = []stageCreature{{encounter: encounter{enemyHP: 100, attackWindup: 1}}}
		b.pos.Z = 2
		p.syncViews()
		var m supplyMenu
		if err := m.openBag(host, bagRequest{i, int32(i)}); err != nil || !m.padOnly() || !m.opening || m.owner.seat != i {
			t.Fatal(i, err)
		}
		if got := m.cell(b.level.waves, 0); (i == 0) != (got.Class == "nak") {
			t.Fatal("wrong roster", got)
		}
		for j, k := range rkassets.Potions() {
			m.item = j
			if k == rkassets.Fear {
				p.field.enemies[0].pos.Z = 3
			}
			result := m.drink(host)
			stash, err := readInventory(b.progressDir)
			if err != nil || stash.stock[k] != 1 {
				t.Fatal(i, k, err, stash, result)
			}
		}
		p.syncViews()
		if p.field.enemies[0].stunLeft == 0 {
			t.Fatal("Fear did not affect shared field")
		}
		for j, seat := range p.seats {
			v := seat.body
			stash, err := readInventory(v.progressDir)
			if err != nil {
				t.Fatal(err)
			}
			for _, k := range rkassets.Potions() {
				if (j == i) != (stash.stock[k] == 1) {
					t.Fatal("wrong inventory", i, j, k, stash)
				}
			}
			d := v.level.duel
			a := v.level.supplies
			if j == i {
				if d.playerArmor <= 5 || v.level.waves.cp == 0 || a.steamUntil != 37 || a.scoutUntil != 67 {
					t.Fatal("lost effect", i)
				}
			} else if d.playerHP != 55 || d.playerArmor != 5 || v.level.waves.cp != 0 || a.active(7) {
				t.Fatal("leaked effect", i, j)
			}
		}
	}
}

func TestAnonymousBag(t *testing.T) {
	p := testParty(2)
	host, g := p.seats[0].body, p.seats[1].body
	host.progressDir = stockedHero(t).progressDir
	g.progressDir = host.progressDir // Even a stale path is not a seat assignment.
	g.level.duel.playerHP = 50
	var m supplyMenu
	if err := m.openBag(host, bagRequest{1, -1}); err != nil || len(m.bag.stock) != 0 {
		t.Fatal(err, m.bag)
	}
	m.drink(host)
	if g.level.duel.playerHP != 50 || g.assignPotion(1, rkassets.Scouter) == nil {
		t.Fatal("anonymous write")
	}
	g.level.duel.playerHP = 0
	if msg, err := m.summon(host); err != nil || msg != "Espera a volver al combate para invocar" {
		t.Fatal(msg, err)
	}
	bag, err := readInventory(host.progressDir)
	if err != nil || bag.stock[rkassets.Life] != 2 {
		t.Fatal(err, bag)
	}
}
