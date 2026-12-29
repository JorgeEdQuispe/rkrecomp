package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"testing"
)

func TestV292BattleCells(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	var lineup botLineup
	for i := 1; i < 6; i++ {
		lineup[i] = botSlot{classNumber: 1, cell: -1}
	}
	if err := s.startConfiguredBattle(0, teamBattle, 6, lineup); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	a := m.battle
	if len(a.cells) != 18 {
		t.Fatal("incomplete roster", len(a.cells))
	}
	for i := range a.players {
		a.syncPlayer(i)
	}
	m.elapsed = 5
	for seat := 1; seat <= 2; seat++ {
		p := &a.players[seat]
		w := p.body.level.waves
		a.summonBot(seat)
		if w.activeCell(1) != nil {
			t.Fatal("disabled slot still summoned")
		}
		for k, cell := range a.cells {
			m.elapsed += 15
			p.kills++
			a.lineup[seat].cell = k + 1
			w.cp = cell.SummonCP - 1
			a.summonBot(seat)
			if w.activeCell(1) != nil || w.cp != cell.SummonCP-1 {
				t.Fatal("insufficient CP", k)
			}
			w.cp++
			a.summonBot(seat)
			c := w.activeCell(1)
			if c == nil || c.class != cell.Class || c.tint != cell.Tint || c.enemyHP != cell.Energy || c.cellOwner != seat || w.cp != 0 || m.activeCell(1) != nil || c.friendly != (seat%2 == 0) {
				t.Fatalf("wrong summon or owner, seat %d class %s CP %d", seat, cell.Class, w.cp)
			}
			for _, q := range a.players {
				if q.body.heroBody().overlaps(c.movementBody()) {
					t.Fatal("overlap", cell.Class, q.name)
				}
			}
			j := len(m.enemies) - 1
			for other := range a.players {
				a.refreshView(other)
				if a.players[other].body.level.waves.enemies[j].friendly != (a.players[other].team == p.team) {
					t.Fatal("wrong team", seat, other)
				}
			}
			w.cp = cell.SummonCP
			a.summonBot(seat)
			if w.cp != cell.SummonCP || len(m.enemies) != j+1 {
				t.Fatal("double charge")
			}
			if a.hitCreature(seat+2, j, 50) != 0 || a.hitCreature(seat+1, j, cell.Energy) != cell.Energy || w.activeCell(1) != nil {
				t.Fatal("friendly fire or wrong HP", seat, cell.Class)
			}
		}
	}
	// Two Naks in slot 1 have distinct life, portal transit and credit.
	for i := 1; i <= 2; i++ {
		p := &a.players[i]
		a.lineup[i].cell = 1
		w := p.body.level.waves
		w.cp = 800
		m.elapsed += 15
		a.summonBot(i)
		if w.activeCell(1) == nil || w.cp != 400 {
			t.Fatal("missing summon", i, w.cp)
		}
	}
	first := a.players[1].body.level.waves.activeCell(1)
	second := a.players[2].body.level.waves.activeCell(1)
	before := second.pos
	first.pos = rl.Vector3Add(first.pos, rl.Vector3{X: 60})
	a.transportCells(1)
	if second.pos != before || floorDistance(first.pos, a.players[1].body.pos) > 6 {
		t.Fatal("wrong cell used portal")
	}
	if _, err := m.summon(&s, 1); err != nil || m.activeCell(1) == nil || m.cp != 400 {
		t.Fatal("AI blocked hero summoning", err, m.cp)
	}
	if _, err := m.summon(&s, 1); err != nil || m.cp != 400 {
		t.Fatal("human charged twice", err, m.cp)
	}
}

func TestBattleCellTargets(t *testing.T) {
	a := testBattle(golemBattle)
	m := a.field
	for i := range a.players {
		a.players[i].body.pos = rl.Vector3{X: 50}
	}
	m.enemies[a.gold].pos = rl.Vector3{X: 30}
	m.enemies[a.masters[0]].pos = rl.Vector3{X: 27}
	m.enemies[a.masters[1]].pos = rl.Vector3{X: 25}
	add := func(owner int, x float32) int {
		foe := &opponent{name: "Golem", windup: .1, recovery: .2, reach: 2, impactRadius: 1, damage: 12, radius: .35, height: 1.6, hp: 90}
		c := stageCreature{encounter: encounter{enemyHP: 90, stageFoe: foe, pos: rl.Vector3{X: x}}, cellSlot: 1, cellOwner: owner}
		m.enemies = append(m.enemies, c)
		return len(m.enemies) - 1
	}
	cell, ally, enemy := add(0, 0), add(2, .5), add(1, 1.2)
	if goal, ok := a.npcGoal(cell); !ok || !goal.creature || goal.index != enemy {
		t.Fatal("cell ignored hostile", goal)
	}
	a.npcStep(cell, .05)
	if m.enemies[cell].attackWindup <= 0 {
		t.Fatal("attack was not committed")
	}
	m.enemies[enemy].enemyHP = 0
	other := add(3, 1.2)
	if _, ok := a.npcGoal(cell); ok {
		t.Fatal("attack transferred to another body")
	}
	a.npcStep(cell, .11)
	if m.enemies[other].enemyHP != 90 || m.enemies[cell].attackWindup != 0 {
		t.Fatal("replacement hit")
	}
	for range 8 {
		a.npcStep(cell, .05)
	}
	if m.enemies[other].enemyHP != 78 || m.enemies[ally].enemyHP != 90 || a.players[0].damage != 12 {
		t.Fatal("wrong contact", m.enemies[other].enemyHP, m.enemies[ally].enemyHP, a.players[0].damage)
	}
	if a.npcStrike(cell, ally, 500) != 0 || a.npcStrike(a.masters[0], ally, 500) != 0 || a.npcStrike(a.masters[1], ally, 500) != 90 || a.npcStrike(a.gold, other, 500) != 78 || a.players[1].cellKills != 0 || a.players[0].cellKills != 0 {
		t.Fatal("sentry allegiance or credit")
	}
	m.enemies[a.masters[1]].pos = rl.Vector3{X: 1}
	if _, ok := a.npcGoal(cell); ok || a.npcStrike(cell, a.masters[1], 400) != 0 {
		t.Fatal("master not protected")
	}
	m.enemies[a.gold].pos = rl.Vector3{X: 2}
	if goal, ok := a.npcGoal(cell); !ok || goal.index != a.gold {
		t.Fatal("neutral", goal)
	}
	if a.npcStrike(cell, a.gold, 1000) != 220 || a.carrier != 0 || a.players[0].goalXP != 1 || a.players[0].cellKills != 1 {
		t.Fatal("sword owner", a.carrier)
	}
	if goal, ok := a.npcGoal(cell); !ok || goal.index != a.masters[1] {
		t.Fatal("lost sword", goal)
	}
	if a.npcStrike(cell, a.masters[1], 1000) != 260 || !a.masterKill || a.winner != 0 || a.players[0].goalXP != 3 || a.players[0].cellKills != 2 || m.arenaBeads() != 2 || a.players[0].objectiveDamage != 480 {
		t.Fatal("master kill reward", a.reason, a.players[0].goalXP, a.players[0].objectiveDamage)
	}
}

func TestV292BattleCellAssault(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	for _, seat := range []int{0, 1} {
		if err := s.startConfiguredBattle(1, golemBattle, 6, botLineup{}); err != nil {
			t.Fatal(err)
		}
		m := s.level.waves
		a := m.battle
		p := &a.players[seat]
		w := p.body.level.waves
		if _, err := w.deployCell(p.body, 1, a.cells[0]); err != nil || w.activeCell(1) == nil {
			t.Fatal("failed to deploy", seat, err)
		}
		idx := len(m.enemies) - 1
		c := &m.enemies[idx]
		for _, target := range []int{a.gold, a.masters[1-seat]} {
			other := &m.enemies[target]
			for i := range a.players {
				a.players[i].body.pos = rl.Vector3Add(other.pos, rl.Vector3{Z: 30})
			}
			c.pos = rl.Vector3Add(other.pos, rl.Vector3{Z: .9})
			if target == a.gold {
				a.hitCreature(seat, target, 219)
			} else {
				a.hitCreature(seat, target, 259)
			}
			for frame := 0; frame < 600 && other.enemyHP > 0; frame++ {
				m.elapsed += 1. / 60
				a.npcStep(idx, 1./60)
			}
			if other.enemyHP != 0 {
				t.Fatalf("seat %d could not finish %s: %v %s at %.2fm", seat, other.name, c.lockedTarget, c.clip, rl.Vector3Distance(other.pos, c.pos))
			}
		}
		if !m.finished || a.winner != seat || p.goalXP != 3 || p.cellKills != 2 || p.objectiveDamage != 480 {
			t.Fatal("master outcome", seat, a.winner, p.goalXP, p.cellKills, p.objectiveDamage)
		}
	}
}
