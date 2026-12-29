package main

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestCampaignRecall(t *testing.T) {
	m := &waveRun{data: &rkassets.WaveStage{ID: 36}, elapsed: 125, cp: 40}
	m.data.Cells[0].Class, m.data.Cells[0].SummonCP = "nak", 400
	foe := opponent{name: "Nak", height: .6, radius: .38, hp: 47}
	m.enemies = []stageCreature{{
		class: "nak", name: "player_cell_1", friendly: true, cellSlot: 1, clip: "Walk",
		encounter: encounter{stageFoe: &foe, pos: rl.Vector3{Y: 26}, enemyHP: 22, bodyClip: "Walk"},
	}}
	g := &geometry{duel: encounter{playerHP: 70}, collisionMeshes: []collisionMesh{}, waves: m}
	s := &scene{level: g, facing: 40}
	c := &m.enemies[0]
	call := func(want string) {
		t.Helper()
		message, err := m.summon(s, 1)
		if err != nil || !strings.Contains(message, want) || len(m.enemies) != 1 || m.cp != 40 || c.enemyHP != 22 || m.activeCell(1) != c {
			t.Fatalf("regroup %q: %v, got %q, %d CP, %d HP", want, err, message, m.cp, c.enemyHP)
		}
	}
	s.jumping = true
	call("Aterriza")
	s.jumping = false
	c.stunLeft = .2
	call("termine")
	c.stunLeft = 0
	call("espacio")
	if c.pos.Y != 26 || c.clip != "Walk" || len(m.cellLights) != 0 {
		t.Fatal("moved the cell without a free spot")
	}
	floor := appendFace(nil, rl.Vector3{X: -90, Z: -90}, rl.Vector3{Z: 90}, rl.Vector3{X: 90, Z: -90})
	g.staticCollision = buildCollisionTree(floor)
	call("ha vuelto")
	if len(m.cellLights) != 2 || !m.cellLights[0].departing || m.cellLights[1].center != c.pos || c.clip != "Recall" || c.bodyClip != c.clip || c.facing != s.facing || c.pos.Y != 0 ||
		rl.Vector3Distance(s.pos, c.pos) > 2 || s.heroBody().overlaps(c.movementBody()) {
		t.Fatalf("cell landed at %v, facing %v, playing %q", c.pos, c.facing, c.clip)
	}
	call("ya está")
	s.pos.X = -20
	call("Podrás")
	m.battle = &arenaBattle{}
	call("ya está")
	m.battle = nil
	m.elapsed += 5
	call("ha vuelto")
	if rl.Vector3Distance(s.pos, c.pos) > 2 {
		t.Fatal("failed to regroup after moving across the floor")
	}
}

func TestSummoningSpace(t *testing.T) {
	m := &waveRun{cp: 400, skins: map[string]*creatureSkin{"nak": {foe: opponent{name: "Nak", height: .6, radius: .38, hp: 47}}}}
	g := &geometry{duel: encounter{playerHP: 80}, collisionMeshes: []collisionMesh{}, waves: m}
	s := &scene{level: g}
	cell := rkassets.StageSpawn{Class: "nak"}
	cell.Energy, cell.SummonCP = 47, 400
	msg, err := m.deployCell(s, 1, cell)
	if err != nil || !strings.Contains(msg, "espacio") || m.cp != 400 || len(m.enemies) != 0 || len(m.cellLights) != 0 || m.factions {
		t.Fatal("charged or deployed without a floor", msg, err, m.cp)
	}
	g.staticCollision = buildCollisionTree(appendFace(nil, rl.Vector3{X: -12, Z: -12}, rl.Vector3{Z: 12}, rl.Vector3{X: 12, Z: -12}))
	friend := &scene{level: g, pos: rl.Vector3{X: 1.35}}
	m.party = &stageParty{field: m, seats: []stageSeat{{body: s}, {body: friend}}}
	// The right-hand spot is occupied. The left-hand one is still free.
	c := stageCreature{encounter: encounter{stageFoe: &m.skins["nak"].foe, enemyHP: 47}, cellSlot: 1}
	caller := s.heroBody()
	if !m.tryPlaceCreature(g, &c, &caller) || c.pos.X > -1 || abs32(c.pos.Z) > .01 || c.movementBody().overlaps(friend.heroBody()) {
		t.Fatal("failed to choose the open flank", c.pos)
	}
	g.staticCollision = nil
	c.attackWindup, c.dropRemaining, c.facing = .8, 1.3, 40
	old := c.pos
	if m.bringAlly(s, &c) || c.pos != old || c.attackWindup != .8 || c.dropRemaining != 1.3 || c.facing != 40 || len(m.cellLights) != 0 {
		t.Fatal("blocked exit changed the ally")
	}
}
