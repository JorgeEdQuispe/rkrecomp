package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func testBattle(mode string) *arenaBattle {
	m := &waveRun{data: &rkassets.WaveStage{ID: 201, Limit: 600}, elapsed: 4}
	a := &arenaBattle{mode: mode, field: m, gold: -1, carrier: -1, winner: -1, target: 3, players: make([]battlePlayer, 6)}
	m.battle = a
	m.enemies = make([]stageCreature, len(a.players)-1)
	for i := range a.players {
		p := &a.players[i]
		p.team = i % 2
		if mode == soloBattle {
			p.team = i
		}
		w := &waveRun{battle: a, seat: i, data: m.data}
		if i == 0 {
			w = m
		}
		p.body = &scene{actor: &geometry{class: &classes[1]}, level: &geometry{waves: w}, pos: rl.Vector3{X: float32(i * 2)}, onFloor: true}
		p.body.level.duel.startVitals(p.body.actor.class)
	}
	if mode == golemBattle {
		a.gold, a.masters = 5, [2]int{6, 7}
		for _, hp := range []int{220, 260, 260} {
			c := stageCreature{encounter: encounter{stageFoe: &opponent{name: "Golem", hp: hp}, enemyHP: hp}}
			m.enemies = append(m.enemies, c)
		}
		a.restoreGold()
	}
	return a
}

func TestBattleGoldAndMaster(t *testing.T) {
	a := testBattle(golemBattle)
	m := a.field
	if got := a.hitCreature(0, a.masters[1], 50); got != 0 {
		t.Fatal("unprotected master")
	}
	a.hitCreature(0, a.gold, 70)
	a.hitCreature(3, a.gold, 160)
	a.refreshView(0)
	a.refreshView(1)
	if a.goldHP != [2]int{150, 60} || m.enemies[a.gold].enemyHP != 150 || a.players[1].body.level.waves.enemies[a.gold].enemyHP != 60 {
		t.Fatal("the two teams must see different health", a.goldHP)
	}
	if got := a.hitCreature(1, a.gold, 125); got != 60 || a.carrier != 1 || a.expires != 94 {
		t.Fatal(got, a.carrier, a.expires)
	}
	if a.hitCreature(3, a.masters[0], 20) != 0 || a.hitCreature(1, a.masters[1], 20) != 0 || a.hitCreature(0, a.gold, 180) != 0 {
		t.Fatal("invalid carrier or target")
	}
	a.hitCreature(1, a.masters[0], 90)
	m.elapsed = 93.99
	a.checkClock()
	if a.carrier != 1 {
		t.Fatal("early expiration")
	}
	m.elapsed = 94
	a.checkClock()
	if a.carrier != -1 || a.goldHP != [2]int{220, 220} || m.enemies[a.masters[0]].enemyHP != 170 {
		t.Fatal("the master must keep the damage after expiry")
	}
	a.hitCreature(2, a.gold, 220)
	a.players[2].body.level.duel.playerHP = 0
	a.onKill(1, 2)
	if a.carrier != -1 || a.players[2].revive != 0 || m.finished || a.goldHP != [2]int{220, 220} {
		t.Fatal("carrier death")
	}
	a.hitCreature(1, a.gold, 220)
	a.hitCreature(1, a.masters[0], 300)
	if a.winner != 1 || !m.finished || a.reason != "Gólem maestro destruido" {
		t.Fatal(a.winner, a.reason)
	}
	a.timeout()
	if a.winner != 1 || a.reason != "Gólem maestro destruido" {
		t.Fatal("result overwritten")
	}
}
func TestBattleScoring(t *testing.T) {
	for _, mode := range []string{teamBattle, soloBattle, leaderBattle, golemBattle} {
		a := testBattle(mode)
		if mode != soloBattle && a.hitPlayer(0, 2, 400, false, rl.Vector3{}) != 0 {
			t.Fatal("friendly fire", mode)
		}
		if mode == leaderBattle {
			a.onKill(0, 3)
			if a.field.finished {
				t.Fatal("a regular death ended the round")
			}
			a.onKill(0, 1)
		} else {
			for _, seat := range []int{1, 3, 5} {
				a.players[seat].body.level.duel.playerHP = 0
				a.onKill(0, seat)
			}
		}
		if !a.field.finished || a.winner != 0 || a.players[0].kills != a.field.kills {
			t.Error(mode, a.winner, a.score)
		}
		if id, _ := a.players[0].body.level.campaignTitle(); id != 0 {
			t.Error("arena counted as a campaign stage")
		}
		if end, save := a.players[0].body.level.campaignResult(); !end || save {
			t.Error(mode, end, save)
		}
	}
	a := testBattle(teamBattle)
	a.onKill(lavaSource, 1)
	if a.score != [2]int{1, 0} || a.players[0].kills != 0 || a.players[1].revive != 7 {
		t.Fatal("lava reward", a.score)
	}
	a.field.elapsed = 610
	a.checkClock()
	if a.winner != 0 || a.field.elapsed != 600 {
		t.Fatal("time limit", a.winner)
	}
	for _, mode := range []string{teamBattle, soloBattle, leaderBattle, golemBattle} {
		a := testBattle(mode)
		a.timeout()
		if a.winner != -1 || !a.field.finished {
			t.Error("tie", mode)
		}
	}
}
func TestBattleSpectator(t *testing.T) {
	a := testBattle(golemBattle)
	s := a.players[0].body
	s.level.duel.playerHP = 0
	s.level.waves.chaosPoints = 5
	if s.level.waves.chaosReady() {
		t.Fatal("eliminated player can activate Chaos")
	}
	origin := s.pos
	for _, want := range []int{2, 4, 2} {
		a.watchTeammate(true)
		if s.cameraSubject() != a.players[want].body || s.pos != origin {
			t.Fatal(want, a.watching, s.pos)
		}
	}
	a.players[2].body.level.duel.playerHP = 0
	a.watchTeammate(false)
	if a.watching != 4 {
		t.Fatal("watching a fallen player")
	}
}

func TestBattleRosters(t *testing.T) {
	for i := range arenas {
		for c := range classes {
			for n := 4; n <= 10; n += 2 {
				a := arenaBattle{arena: i, mode: teamBattle, players: make([]battlePlayer, n)}
				balance := [len(classes)]int{}
				for j := range a.players {
					balance[a.rosterClass(c, j)] += 1 - 2*(j%2)
				}
				if balance != [len(classes)]int{} || a.rosterClass(c, 0) != c || a.rosterClass(c, 1) == c {
					t.Fatal(i, c, n, balance)
				}
			}
		}
	}
}

// Drive the local player through the normal input path. Leave the first
// three ticks neutral, as in the frame rate test.
func stepBattleHost(s *scene, tick int, dt float32) {
	var keys rl.Vector3
	var pad padMotion
	var jump bool
	if tick > 2 && s.level.duel.playerHP > 0 {
		var speed float32
		pad, speed, jump = s.level.waves.battle.botInput(0, dt)
		keys = rl.Vector3Scale(pad.walk, speed/s.classSpeed(runSpeed))
		pad.walk = rl.Vector3{}
	}
	s.stepPlayer(dt, keys, pad, nil, jump, false)
}

// Exercise real input, simulation, scoring and cleanup for all the combinations
// of the mode selector. Never write scores, health or positions during play.
func TestV292BattleMatches(t *testing.T) {
	if testing.Short() {
		t.Skip("full rounds")
	}
	var s scene
	dir := initCageScene(t, &s)
	f, p, err := openPack(filepath.Join(dir, "DataSetup.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	maps, err := p.ReadBattles()
	if err != nil {
		t.Fatal(err)
	}
	const dt = float32(.05)
	count := 0
	for i, name := range arenas {
		s.smc = classes[i%len(classes)].body()
		if err := s.load(s.actor.actorPack, false); err != nil {
			t.Fatal(err)
		}
		for _, mode := range maps[strings.ToLower(name)].Modes {
			if err := s.startConfiguredBattle(i, mode, 6, botLineup{}); err != nil {
				t.Fatal(name, mode, err)
			}
			s.controls, s.mouseLook = classic, true
			m := s.level.waves
			a := m.battle
			if s.actor.weaponSlot != 0 || m.cp != 800 || m.kills != 0 || m.elapsed != 0 {
				t.Fatal("stale round", name, mode)
			}
			limit := int(float32(m.data.Limit+2) / dt)
			for tick := 0; tick < limit && !m.finished; tick++ {
				stepBattleHost(&s, tick, dt)
				for j := range a.players {
					b := a.players[j].body
					if math.IsNaN(float64(rl.Vector3LengthSqr(b.pos))) || b.pos.Y < s.level.bounds.Min.Y-10 {
						t.Fatalf("%s %s actor %d left the map at %v", name, mode, j, b.pos)
					}
				}
			}
			if !m.finished || a.winner < 0 || a.winner >= len(a.players) || a.reason == "" || a.reason == "Tiempo agotado" {
				t.Errorf("%s %s after %.1fs: %v, %s (winner %d)", name, mode, m.elapsed, a.score, a.reason, a.winner)
			}
			t.Logf("%s %s with %s, %.1fs, %s", name, mode, s.actor.class.label, m.elapsed, a.reason)
			count++
		}
	}
	if count != 41 {
		t.Fatalf("%d playable combinations", count)
	}
	if files, err := os.ReadDir(s.progressDir); err != nil || len(files) > 0 {
		t.Fatalf("arena changed campaign files: %v %v", files, err)
	}
}

func TestV292BattleHazards(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	for i, name := range arenas {
		if name != "Lava" && name != "Lava2" {
			continue
		}
		if err := s.startConfiguredBattle(i, teamBattle, 2, botLineup{}); err != nil {
			t.Fatal(err)
		}
		g := s.level
		a := g.waves.battle
		if g.lavaPool == nil {
			t.Fatal("missing lava", name)
		}
		surface := testLavaSpot(t, g, 0)
		s.pos = rl.Vector3Add(surface, up)
		s.jumping, s.verticalSpeed = true, -1
		for range 40 {
			if !s.jumping {
				break
			}
			s.jumpStep(.02, false)
		}
		if s.jumping || !g.inLava(s.pos) || abs32(surface.Y-s.pos.Y) > .001 {
			t.Fatal(name, surface, s.pos)
		}
		g.waves.elapsed = 2
		before := g.duel.playerHP
		if !a.checkLava(0) || a.checkLava(0) || g.duel.playerHP >= before {
			t.Fatal("burn timing", name)
		}
		s.jumpStep(.025, true)
		g.waves.elapsed += .55
		if !s.jumping || a.checkLava(0) {
			t.Fatal("jump did not escape lava", name)
		}
	}
}

func testLavaSpot(t *testing.T, g *geometry, clearance float32) rl.Vector3 {
	t.Helper()
	var surface rl.Vector3
	found := false
	for x := -28; x < 28 && !found; x++ {
		for z := -28; z < 28; z++ {
			p := rl.NewVector3(float32(x)+.43, 1, float32(z)+.21)
			h := g.lavaBelow(p)
			if !h.Hit {
				continue
			}
			floor := g.hit(rl.Vector3Add(p, up), down)
			if floor.Hit && floor.Point.Y >= h.Point.Y-.1 {
				continue
			}
			if clearance > 0 && g.hitWithin(rl.Vector3Add(h.Point, rl.Vector3{Y: .1}), up, clearance).Hit {
				continue
			}
			surface, found = h.Point, true
			break
		}
	}
	if !found {
		t.Fatal(g.name, "no exposed surface")
	}

	return surface
}
