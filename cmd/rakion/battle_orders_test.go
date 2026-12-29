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
