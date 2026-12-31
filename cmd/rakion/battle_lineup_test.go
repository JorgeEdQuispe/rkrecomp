package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"strings"
	"testing"
)

func TestLeaderNomination(t *testing.T) {
	a := testBattle(leaderBattle)
	a.lineup.toggleLeader(3)
	a.lineup.toggleLeader(4)
	a.lineup.toggleLeader(5)
	if !a.isLeader(5) || !a.isLeader(4) || a.isLeader(1) || a.isLeader(3) || a.lineup.leader(0, 4) != 0 || a.lineup.leader(1, 4) != 1 {
		t.Fatal("lost or duplicated leader")
	}
	a.players[4].body.level.duel.playerHP = 51
	a.players[5].body.level.duel.playerHP = 52
	a.players[4].name = "Ninja 4"
	if text, goal := a.objective(); goal != a.avatar(5) || !strings.Contains(text, "Ninja 4") || !strings.Contains(a.scoreText(), "51 HP") {
		t.Fatal(text, a.scoreText())
	}
	a.onKill(1, 0)
	if a.field.finished || a.players[0].revive <= a.field.elapsed {
		t.Fatal("normal casualty ended the round")
	}
	a.timeout()
	if !a.field.finished || a.winner != 1 {
		t.Fatal("timeout did not use nominated leaders")
	}
	b := testBattle(leaderBattle)
	b.lineup = a.lineup
	b.onKill(4, 5)
	if !b.field.finished || b.winner != 0 {
		t.Fatal("KO did not end the round")
	}
	b.lineup.toggleLeader(4)
	if !b.isLeader(0) || !b.isLeader(5) {
		t.Fatal("team reset must preserve other side")
	}
}

func TestV292Lineup(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	var lineup botLineup
	for i := 1; i < len(lineup); i++ {
		lineup[i] = botSlot{classNumber: 1 + (i+1)%len(classes), difficulty: i%3 - 1}
	}
	lineup.toggleLeader(4)
	lineup.toggleLeader(9)
	if err := s.startConfiguredBattle(0, leaderBattle, 10, lineup); err != nil {
		t.Fatal(err)
	}
	for pass := range 2 {
		a := s.level.waves.battle
		if a.lineup != lineup || len(a.players) != 10 {
			t.Fatal("wrong lineup")
		}
		for seat, p := range a.players {
			if seat > 0 && p.body.actor.class != &classes[lineup[seat].classNumber-1] {
				t.Fatal("class", seat, p.body.actor.class.label)
			}
			a.syncPlayer(seat)
			if a.avatar(seat).marked != a.isLeader(seat) {
				t.Fatal("wrong map symbol", seat)
			}
		}
		if pass == 0 {
			if err := s.restartRun(); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := s.startConfiguredBattle(0, teamBattle, 2, lineup); err != nil {
		t.Fatal(err)
	}
	a := s.level.waves.battle
	bot := &a.players[1]
	s.pos = rl.Vector3Add(bot.body.pos, rl.Vector3{Z: -.9})
	s.facing = 180
	a.syncPlayer(0)
	a.refreshView(1)
	// Veterans should wait through spawn protection. Measure their
	// opening cadence against the same unshielded foe as the other bots.
	a.lineup[1].difficulty = veteranBot
	if pad, _, _ := a.botInput(1, 1./60); !a.human.immortal || pad.primary.pressed || pad.secondary.pressed {
		t.Fatal("wasted an attack during spawn protection", pad)
	}
	a.field.elapsed = a.players[0].shield
	a.syncPlayer(0)
	a.refreshView(1)
	if a.human.immortal {
		t.Fatal("spawn protection did not expire")
	}
	delays := map[int]float32{}
	for _, skill := range []int{trainingBot, regularBot, veteranBot} {
		a.lineup[1].difficulty = skill
		bot.brain = battleBrain{turn: 1}
		pad, _, _ := a.botInput(1, 1./60)
		if !pad.primary.pressed {
			t.Fatalf("level %d failed to open in range: %+v", skill, pad)
		}
		delays[skill] = bot.brain.wait
	}
	if !(delays[trainingBot] > delays[regularBot] && delays[regularBot] > delays[veteranBot]) {
		t.Fatal("no change in cadence", delays)
	}
	bot.body.level.waves.enemies[0].clip = "Wand_Swing_1"
	bot.brain = battleBrain{turn: 1}
	if pad, _, _ := a.botInput(1, 1./60); !pad.guardHeld || pad.primary.pressed {
		t.Fatalf("no veteran guard: %+v", pad)
	}
	d := &bot.body.level.duel
	d.playerWait, d.playerAttack = .6, fallFront
	pad, _, _ := a.botInput(1, 1./60)
	bot.body.readCombat(1./60, pad, false)
	if d.wakeChoice != riseAttack {
		t.Fatal("veteran did not choose rising attack", d.wakeChoice)
	}
}
