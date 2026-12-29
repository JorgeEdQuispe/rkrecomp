package main

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestBaseStatsMatchV292(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 player records")
	}
	f, pack, err := openPack(filepath.Join(dir, "DataSetup.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	data, err := pack.ReadFile("datasetup/players.dat")
	if err != nil || len(data) < 5*176 {
		t.Fatal("missing v292 player records", err)
	}
	records := map[string]int{"swordman": 0, "battlebow": 1, "blacksmith": 2, "mage": 3, "ninja": 4}
	for _, c := range classes {
		p := c.stats
		record := data[176*records[c.id]:]
		f32 := func(offset int) float32 { return math.Float32frombits(binary.LittleEndian.Uint32(record[offset:])) }
		for j, want := range []float32{p.basic, p.ranged, p.special, p.grip, p.cellDestruction, float32(p.armor), float32(p.health)} {
			if f32(j*18) != want {
				t.Errorf("%s attribute %d: pack %v, game %v", c.id, j, f32(j*18), want)
			}
		}
		if p.moveSpeed != f32(126) || p.attackSpeed != f32(154) || p.cellCapacity != int(binary.LittleEndian.Uint16(record[144:])) {
			t.Errorf("%s: movement, attack speed or CP differs from v292", c.id)
		}
	}
}

func TestClassCombatResources(t *testing.T) {
	for i := range classes {
		c := &classes[i]
		var d encounter
		d.startVitals(c)
		d.takeHit(11)
		if d.playerHP != c.stats.health-6 || d.playerArmor != c.stats.armor-5 {
			t.Fatal(c.id, "armor did not share incoming damage")
		}
		d.playerArmor = 1
		d.takeHit(10)
		if d.playerHP != c.stats.health-15 || d.playerArmor != 0 {
			t.Fatal(c.id, "depleted armor still absorbed damage")
		}
		m := waveRun{cp: c.stats.cellCapacity - 1}
		m.addCP(killCP, c)
		if m.cp != c.stats.cellCapacity {
			t.Fatal(c.id, "CP overflow", m.cp)
		}
	}
}

func TestMeleeSpeedAndDamageAtContact(t *testing.T) {
	ninja := classes[2]
	ninja.stats.attackSpeed *= 2
	s := scene{actor: &geometry{class: &ninja}, level: &geometry{}}
	s.actor.integratedWeapon = true
	player, foe := encounter{}, encounter{enemyHP: 100}
	state := standing
	s.swing(&player)
	if player.playerWait != .5 || player.impactAt != .35 {
		t.Fatal("melee recovery and contact did not follow attack speed", player.playerWait, player.impactAt)
	}
	s.attackTarget(&player, &foe, .14, &state, false, false, true)
	if foe.enemyHP != 100 {
		t.Fatal("hit landed too soon")
	}
	s.attackTarget(&player, &foe, .02, &state, false, false, true)
	if foe.enemyHP != 75 {
		t.Fatal("expected one hit from 70 basic attack with no cell bonus", foe.enemyHP)
	}
}
