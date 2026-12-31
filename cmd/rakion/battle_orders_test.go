package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestBattleOrders(t *testing.T) {
	var chat fieldChat
	if chat.choices() != len(quickChat) {
		t.Fatal("orders leaked into normal chat")
	}
	chat.squad = true
	for i, cmd := range battleCommands {
		chat.choice = i
		if chat.phrase() != cmd.call {
			t.Fatal("wrong choice", i)
		}
	}
	for i, phrase := range quickChat {
		chat.choice = i + len(battleCommands)
		if chat.phrase() != phrase {
			t.Fatal("ordinary chat phrase inaccessible", i)
		}
	}
	a := testBattle(soloBattle)
	if a.canOrder() || a.issueOrder("/juntos") != "" {
		t.Fatal("individual lobby must not take orders")
	}
	a = testBattle(teamBattle)
	a.players = a.players[:2]
	if a.canOrder() {
		t.Fatal("no teammates in 1v1")
	}
	for _, mode := range []string{teamBattle, leaderBattle, golemBattle} {
		a = testBattle(mode)
		for i, p := range a.players {
			c := a.avatar(i)
			c.pos, c.enemyHP, c.friendly = p.body.pos, 150, p.team == 0
		}
		if !a.canOrder() || a.issueOrder("hola") != "" || a.order != orderFree {
			t.Fatal("invalid message issued order", mode)
		}
		// Beyond interception range a defender must first close on the ally.
		a.players[4].body.pos.X = 24
		a.refreshView(4)
		a.refreshView(3)
		view := a.players[4].body.level.waves.enemies
		if a.issueOrder("/Juntos") == "" || a.orderedGoal(4, nil, 8) != &view[3] || a.orderedGoal(3, nil, 8) != nil || a.orderedGoal(0, nil, 8) != nil {
			t.Fatal("follow", mode)
		}
		if a.orderedGoal(4, &view[0], .85) != &view[0] {
			t.Fatal("failed to defend at close range", mode)
		}
		a.lineup.toggleLeader(2)
		a.lineup.toggleLeader(5)
		a.players[2].body.level.duel.playerHP = 20
		index := 1
		if mode == golemBattle {
			index = a.masters[0]
		}
		if a.issueOrder(battleCommands[1].call) == "" || a.orderedGoal(4, nil, 8) != &view[index] {
			t.Fatal("defense", mode, index, a.orderLabel())
		}
		a.field.target = 2
		index = 2
		switch mode {
		case leaderBattle:
			index = 4
		case golemBattle:
			index = a.gold
		}
		if a.issueOrder("/ataque") == "" || a.orderedGoal(4, nil, 8) != &view[index] {
			t.Fatal("attack", mode, index, a.orderLabel())
		}
		if mode == teamBattle {
			a.field.chooseTarget(a.players[0].body.pos, true)
			if a.orderedGoal(4, nil, 8) != &view[4] {
				t.Fatal("cycle")
			}
		}
		if mode == golemBattle {
			a.carrier = 2
			if a.orderedGoal(4, nil, 8) != &view[1] || a.orderedGoal(2, nil, 8) != nil {
				t.Fatal("sword escort")
			}
			a.carrier = 1
			if a.orderedGoal(4, nil, 8) != &view[0] {
				t.Fatal("stop the sword")
			}
			a.openMasters = true
			if a.orderedGoal(4, nil, 8) != nil {
				t.Fatal("orders diverted the final push")
			}
		}
		if a.issueOrder("/libre") == "" || a.orderedGoal(4, nil, 8) != nil || a.order != orderFree {
			t.Fatal("dismiss", mode)
		}
		a.finish(0, "test")
		if a.issueOrder("/ataque") != "" {
			t.Fatal("postgame")
		}
	}
}

func TestBattleOrderSummons(t *testing.T) {
	a := testBattle(teamBattle)
	a.players[1].name, a.players[3].name = "Arquera 1", "Herrero 3"
	hero := a.avatar(1)
	hero.name, hero.enemyHP = a.players[1].name, 80
	m := a.field
	m.enemies = append(m.enemies,
		stageCreature{name: "bot_1_cell_1", cellOwner: 1, cellSlot: 1, class: "nak"},
		stageCreature{name: "bot_3_cell_1", cellOwner: 3, cellSlot: 1, class: "nak"})
	m.target = len(m.enemies) - 2
	m.enemies[m.target].enemyHP, m.enemies[m.target+1].enemyHP = 50, 40
	if got := a.issueOrder("/ataque"); got != "Ataque   ·   Nak de Arquera 1" {
		t.Fatal("chat", got)
	}
	for _, want := range []string{"Nak de Arquera 1", "Nak de Herrero 3", "Arquera 1"} {
		goal := a.mapGoal(2)
		if goal != &m.enemies[m.target] || a.mapGoal(1) != nil || a.targetName(goal) != want {
			t.Fatal("split view goal", want, goal)
		}
		if got := a.orderLabel(); got != "Ataque   ·   "+want+"    /    T   Cambiar" {
			t.Fatal("team order", got)
		}
		m.chooseTarget(rl.Vector3{}, true)
	}
	if m.enemies[m.target].name != "bot_1_cell_1" {
		t.Fatal("changing the display name changed the summon ID")
	}
}

func TestBattleOrderRespawn(t *testing.T) {
	a := testBattle(teamBattle)
	for i := 0; i < len(a.players); i += 2 {
		a.players[i].body.level.duel.playerHP = 0
	}
	if got := a.issueOrder("/defensa"); got != "Defensa al reaparecer" {
		t.Fatal("no ally is alive yet", got)
	}
	// The order remains active when a teammate returns before the host.
	a.players[4].name = "Ninja 05"
	a.players[4].body.level.duel.playerHP = 80
	if a.defenseSeat() != 4 || a.orderLabel() != "Defensa   ·   Ninja 05" {
		t.Fatal("first teammate back", a.orderLabel())
	}
	a.players[0].body.level.duel.playerHP = 45
	if a.defenseSeat() != 0 || a.orderLabel() != "Defensa   ·   Tu héroe" {
		t.Fatal("protect the wounded host", a.orderLabel())
	}
	a.guests = []*splitArena{{seat: 2}}
	a.players[0].name = "J1"
	if got := a.issueOrder("/juntos"); got != "Reunión   ·   J1" {
		t.Fatal("teammates need to know who to follow", got)
	}
}

func TestBattleOrderFinalPush(t *testing.T) {
	a := testBattle(golemBattle)
	if got := a.issueOrder("/defensa"); got != "Defensa   ·   Maestro azul" {
		t.Fatal("defend the master while the sword is free", got)
	}
	a.openMasters = true
	a.players[2].brain.runner.cursor = 3
	const attack = "Ataque final   ·   Maestro rojo"
	if a.orderLabel() != attack || a.issueOrder("/juntos") != attack || a.players[2].brain.runner.cursor != 3 {
		t.Fatal("an order interrupted or mislabeled the final push", a.orderLabel())
	}
	if got := a.issueOrder("/libre"); got != "Formación libre" || a.players[2].brain.runner.cursor != 3 {
		t.Fatal("dismissing the order must also keep the current route", got)
	}
}

func TestBattleOrderMasterGuard(t *testing.T) {
	a := testBattle(golemBattle)
	a.carrier = 1
	a.issueOrder("/defensa")
	a.avatar(1).enemyHP = 150
	a.refreshView(2)
	b := a.players[2].body
	b.pos = rl.Vector3{X: 2}
	b.level.collisionMeshes = []collisionMesh{}
	view := b.level.waves.enemies
	master, carrier := &view[a.masters[0]], &view[0]
	// The swordsman in Icefield can keep throwing daggers without
	// ever entering the normal eight metre interception radius.
	carrier.pos.Z = -11.9
	if a.orderedGoal(2, carrier, 12) != carrier {
		t.Fatal("ignored a swordsman in range of the master")
	}
	a.players[1].body.actor.class = &classes[3]
	a.lineup[1].difficulty = veteranBot
	carrier.pos.Z = -29
	if a.orderedGoal(2, carrier, 29) != carrier {
		t.Fatal("ignored an archer in range of the master")
	}
	b.level.staticCollision = motionLane(-5).staticCollision
	if a.orderedGoal(2, carrier, 29) != master {
		t.Fatal("left the master to chase through a wall")
	}
	b.level.staticCollision = nil
	carrier.pos.Z = -40
	if a.orderedGoal(2, carrier, 40) != master {
		t.Fatal("abandoned the base for a distant carrier")
	}
}

func TestBattleOrderEscort(t *testing.T) {
	a := testBattle(teamBattle)
	a.players[0].body.level.duel.playerHP = 30
	a.avatar(0).enemyHP = 30
	a.avatar(1).enemyHP = 150
	a.refreshView(2)
	b := a.players[2].body
	b.pos = rl.Vector3{X: 1}
	b.level.collisionMeshes = []collisionMesh{}
	view := b.level.waves.enemies
	ally, shooter := &view[1], &view[0]
	shooter.pos.Z = -11
	for _, cmd := range []string{"/juntos", "/defensa"} {
		a.issueOrder(cmd)
		a.players[0].assistUntil[1] = 0
		if a.orderedGoal(2, shooter, 11) != ally {
			t.Fatal(cmd, "chased a bystander")
		}
		a.players[0].assistUntil[1] = a.field.elapsed + assistSeconds
		if a.orderedGoal(2, shooter, 11) != shooter {
			t.Fatal(cmd, "ignored a visible attacker")
		}
		second := &view[2]
		second.pos, second.enemyHP = b.pos, 80
		if a.orderedGoal(2, second, 1) != second {
			t.Fatal(cmd, "ignored a close attacker")
		}
		second.enemyHP = 0
		b.pos.X = 6
		a.players[2].brain.focus = 1
		if a.orderedGoal(2, shooter, 13) != shooter {
			t.Fatal(cmd, "broke off a shot at the edge of the formation")
		}
		b.pos.X = 8
		if a.orderedGoal(2, shooter, 14) != ally {
			t.Fatal(cmd, "left the ally behind")
		}
		b.pos.X = 6
		a.players[2].brain.focus = 2
		if a.orderedGoal(2, shooter, 13) != ally {
			t.Fatal(cmd, "turned back before rejoining the formation")
		}
		b.pos.X = 1
		a.players[2].brain.focus = 0
		b.level.staticCollision = motionLane(-5).staticCollision
		if a.orderedGoal(2, shooter, 11) != ally {
			t.Fatal(cmd, "chased a hidden attacker")
		}
		b.level.staticCollision = nil
		a.field.elapsed += assistSeconds
		if a.orderedGoal(2, shooter, 11) != ally {
			t.Fatal(cmd, "did not return after the threat passed")
		}
	}
}

func TestV292BattleRally(t *testing.T) {
	r := setupDuelRound(t)
	a := battleWithRigs(r)
	for i := range a.players {
		if i%2 != 0 {
			a.players[i].body.level.duel.playerHP = 0
		}
		a.syncPlayer(i)
	}
	a.players[2].body.pos = r.starts[1].Pos
	a.syncPlayer(2)
	a.refreshView(2)
	m := a.players[2].body.level.waves
	a.issueOrder("/juntos")
	if a.botGoal(2) != &m.enemies[1] {
		t.Fatal("did not choose rally point")
	}
	pad, _, _ := a.botInput(2, 1./60)
	if pad.walk != (rl.Vector3{}) || pad.primary.held || pad.secondary.held {
		t.Fatal("attacked the rally point")
	}
	a.players[3].body.level.duel.playerHP = 70
	a.players[3].body.pos = rl.Vector3Add(r.starts[1].Pos, rl.Vector3{Z: .9})
	a.syncPlayer(3)
	a.refreshView(2)
	if a.botGoal(2) != &m.enemies[2] {
		t.Fatal("did not intercept")
	}
}
