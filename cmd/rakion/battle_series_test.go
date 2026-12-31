package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestBattleCPAndFinalSword(t *testing.T) {
	a := testBattle(golemBattle)
	m := a.field
	p := &a.players[0]
	m.cp = 800
	a.hitCreature(0, a.gold, 1)
	if m.cp != 800 || p.halfCP != 1 {
		t.Fatalf("odd damage %d/%d", m.cp, p.halfCP)
	}
	a.hitCreature(0, a.gold, 3)
	if m.cp != 802 || p.halfCP != 0 {
		t.Fatal("lost damage between hits", m.cp)
	}
	foe := a.players[1].body
	foe.level.waves.cp = 710
	a.onKill(0, 1)
	if m.cp != 802+foe.actor.class.maxHealth()/2 || foe.level.waves.cp != 639 {
		t.Fatal("kill / death CP", m.cp, foe.level.waves.cp)
	}
	p.creditHalf(1<<20 + 1)
	if m.cp != p.body.actor.class.stats.cellCapacity || p.halfCP != 0 {
		t.Fatal("capacity", m.cp)
	}
	m.elapsed = 569.99
	a.checkClock()
	if a.openMasters || a.hitCreature(0, a.masters[1], 25) != 0 {
		t.Fatal("early final sword")
	}
	a.hitCreature(2, a.gold, 250)
	if a.carrier != 2 {
		t.Fatal("no carrier")
	}
	m.elapsed = 570
	a.checkClock()
	if !a.openMasters || a.carrier >= 0 || a.hitCreature(1, a.gold, 50) != 0 {
		t.Fatal("sword did not spread", a.carrier, a.openMasters)
	}
	for i, p := range a.players {
		a.refreshView(i)
		w := p.body.level.waves
		if w.enemies[a.gold].enemyHP != 0 || w.enemies[a.masters[1-p.team]].immortal || a.hitCreature(i, a.masters[p.team], 1) != 0 || a.hitCreature(i, a.masters[1-p.team], 2) != 2 {
			t.Error("master access", i)
		}
	}
	a.hitCreature(1, a.masters[0], 1000)
	if !a.masterKill || !m.finished || a.winner != 1 {
		t.Fatal("master eliminated", a.reason, a.winner)
	}
}

func TestBattleSoloTie(t *testing.T) {
	for _, first := range []int{0, 4} {
		a := testBattle(soloBattle)
		a.onKill(first, 1)
		a.onKill(4-first, 2)
		a.timeout()
		if a.winner != first {
			t.Fatal("kill order", first, a.winner)
		}
		a = testBattle(soloBattle)
		a.onKill(first, 1)
		a.onKill(4-first, 2)
		a.onKill(4-first, 3)
		a.onKill(first, 5)
		a.timeout()
		if a.winner != 4-first {
			t.Fatal("lead change", first, a.winner)
		}
	}
}

func TestBattleResultViews(t *testing.T) {
	// Blue wins the first three rounds. Red takes the final round.
	a := testBattle(leaderBattle)
	a.series = battleSeries{total: 4, cpu: true}
	for i, winner := range []int{0, 0, 0, 1} {
		a.field.elapsed = float32(10 * (i + 1))
		a.finish(winner, "Cayó el líder")
		if a.totalsView != (i == 3) {
			t.Fatalf("round %d opened the wrong scoreboard", i+1)
		}
		total := a.standings()
		a.totalsView = true
		summary := a.resultText(total)
		if i < 3 && summary.title != "Serie en curso" {
			t.Fatal("declared a series winner early", summary)
		}
		a.totalsView = false
		round := a.resultText(total)
		if total != a.standings() || total.played != i+1 {
			t.Fatal("switching views changed the result")
		}
		if i == 3 {
			if summary.title != "Gana la serie el equipo azul" || summary.score != "Azul   3    /    1   Rojo" ||
				!strings.Contains(summary.footer, "Gana el equipo rojo") || !strings.HasSuffix(summary.clock, "01:40.0") {
				t.Fatal("series", summary)
			}
			if round.title != "Gana el equipo rojo" || round.detail != "Cayó el líder" ||
				!strings.Contains(round.footer, summary.title) || !strings.HasSuffix(round.clock, "00:40.0") {
				t.Fatal("round", round)
			}
			break
		}
		a = testBattle(leaderBattle)
		a.series = total
	}

	for _, mode := range []string{teamBattle, soloBattle} {
		a = testBattle(mode)
		a.series = battleSeries{total: 2, played: 1, cpu: true}
		a.series.scores[0].wins = 1
		a.players[1].name = "Ninja 02"
		a.finish(1, "Meta de bajas alcanzada")
		if summary := a.resultText(a.standings()); summary.title != "Serie empatada" {
			t.Fatal("last win broke a tie", mode, summary)
		}
	}
	if got := a.resultText(a.standings()); got.score != "Máximo   1 victoria" ||
		!strings.Contains(got.footer, "Ninja 02") {
		t.Fatal("solo results", got)
	}

	a = testBattle(teamBattle)
	a.finish(1, "Meta de bajas alcanzada")
	if a.totalsView || a.resultText(a.standings()).title != "Derrota" {
		t.Fatal("single local battle should show the round")
	}
}

func TestBattlePrizes(t *testing.T) {
	for _, tc := range []struct {
		mode         string
		n, winner    int
		master       bool
		gold, xp, cp int
	}{
		{teamBattle, 4, 0, false, 10, 4, 100}, {teamBattle, 6, 1, false, 10, 3, 900}, {teamBattle, 10, -1, false, 25, 3, 0},
		{soloBattle, 3, 1, false, 7, 3, 100}, {soloBattle, 5, 0, false, 40, 15, 300}, {soloBattle, 9, -1, false, 6, 3, 100},
		{leaderBattle, 2, 0, false, 10, 2, 300}, {leaderBattle, 8, -1, false, 12, 1, 0}, {leaderBattle, 10, 1, false, 22, 3, 900},
		{golemBattle, 4, 0, true, 20, 5, 200}, {golemBattle, 6, 0, false, 30, 6, 100}, {golemBattle, 10, 0, true, 65, 13, 200},
	} {
		a := testBattle(tc.mode)
		for len(a.players) < tc.n {
			a.players = append(a.players, a.players[1])
		}
		a.players = a.players[:tc.n]
		a.masterKill = tc.master
		a.players[0].kills = 1
		a.finish(tc.winner, "test")
		score := a.standings().scores[0]
		if score.pay != (arenaPay{tc.gold, tc.xp + 1}) || score.cp != tc.cp || (score.wins > 0) != (tc.winner == 0) {
			t.Errorf("%+v got %+v", tc, score)
		}
	}
	a := testBattle(golemBattle)
	a.series.total = 2
	p := &a.players[0]
	p.kills, p.cellKills, p.objectiveDamage = 20, 30, 300
	a.finish(1, "test")
	first := a.standings()
	if first.scores[0].pay != (arenaPay{10, 22}) {
		t.Fatal("award before final round", first)
	}
	a.series = first
	p.kills, p.cellKills, p.objectiveDamage = 0, 0, 0
	end := a.standings()
	if end != a.standings() || end.scores[0].pay != (arenaPay{120, 39}) || end.played != 2 {
		t.Fatal("final awards", end)
	}
	a.players[1].kills = 20
	a.players[1].cellKills = 30
	a.players[1].objectiveDamage = 300
	if tie := a.standings(); tie.scores[0].pay != (arenaPay{20, 24}) {
		t.Fatal("ambiguous awards", tie)
	}
	var full battleSeries
	full.scores[7].objective = 501
	full.scores[4].objective = 500
	full.awardLeaders(10, golemBattle)
	if full.scores[7].pay != (arenaPay{50, 5}) || full.scores[4].pay != (arenaPay{40, 3}) {
		t.Fatal("two golem awards", full)
	}
}

func TestBattleReceipts(t *testing.T) {
	a := testBattle(teamBattle)
	s := a.players[0].body
	s.progressDir = t.TempDir()
	for i, k := range rkassets.DefaultCellTeam() {
		a.field.data.Cells[i].Class = k
	}
	if err := a.saveRound(s); err != nil || a.saved {
		t.Fatal("unfinished", err)
	}
	a.players[0].kills = 1
	a.players[0].assists = 2
	a.players[0].damage = 211
	a.finish(0, "test")
	file := filepath.Join(s.progressDir, "arena")
	if err := os.WriteFile(file, []byte("busy"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := a.saveRound(s); err == nil || a.saved {
		t.Fatal("save should fail")
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if err := s.stageReport().retrySave(s); err != nil {
			t.Fatal(err)
		}
		if err := a.saveRound(s); err != nil || !a.saved || a.saveError != nil {
			t.Fatal("retry", err)
		}
	}
	h := s.readCampaignHistory(totalsOnly)
	if h.cleared != 0 || h.earnedGold != 0 || h.earnedExp != 0 || h.next != 1 || h.arenaError != nil || h.credits[1].exp != 8 || h.credits[0].exp != 0 {
		t.Fatal("stage / hero progress", h.credits, h.cleared, h.arenaError)
	}
	total := h.arena.total
	full := s.readCampaignHistory(withRounds)
	if len(h.arena.recent) != 0 || len(full.arena.recent) != 1 || full.arena.total != total || full.arena.recent[0].Damage != 211 {
		t.Fatal("round detail changed the payout or lost the saved result", h.arena.recent, full.arena.recent)
	}
	if total.rounds != 1 || total.wins != 1 || total.kills != 1 || total.assistText() != "2" || total.damage != 211 || total != h.arena.modes[0] || total != h.arena.classes[1] || total != h.arena.maps[0] {
		t.Fatal(total)
	}
	for _, cell := range rkassets.DefaultCellTeam() {
		if h.cellExp[cell] != 2 {
			t.Fatal("cell XP", cell, h.cellExp)
		}
	}
	if bag, err := readInventory(s.progressDir); err != nil || bag.gold != 30 {
		t.Fatal("purse", bag.gold, err)
	}
	if err := os.WriteFile(filepath.Join(file, "round-bad.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readInventory(s.progressDir); err == nil {
		t.Fatal("invalid receipt ignored")
	}
	for _, detail := range []historyDetail{totalsOnly, withRounds} {
		if h := s.readCampaignHistory(detail); h.arenaError == nil || h.credits[1].exp != 0 {
			t.Fatal("invalid history applied", detail)
		}
	}
}

func TestBattleHistoryAssists(t *testing.T) {
	a := testBattle(teamBattle)
	for i, k := range rkassets.DefaultCellTeam() {
		a.field.data.Cells[i].Class = k
	}
	a.finish(0, "test")
	root := t.TempDir()
	legacy := a.receipt(0)
	legacy.Assists = nil
	write := func(r battleReceipt) {
		t.Helper()
		if err := saveReceipt(filepath.Join(root, "arena"), "round", r); err != nil {
			t.Fatal(err)
		}
	}
	write(legacy)
	first, err := readBattleHistory(root, withRounds)
	if err != nil || first.total.rounds != 1 || first.total.assistText() != "-" {
		t.Fatal("missing assists must not become zero", first.total, err)
	}
	zero := a.receipt(0)
	a.players[0].assists = 3
	write(zero)
	write(a.receipt(0))
	h, err := readBattleHistory(root, withRounds)
	if err != nil || h.total.rounds != 3 || h.total.assistText() != "3*" || h.total.assistRounds != 2 ||
		h.total != h.classes[1] || h.total != h.maps[0] || h.total != h.modes[0] {
		t.Fatal("mixed history", h.total, err)
	}
	seen := map[string]int{}
	for i := range h.recent {
		_, _, round := (arenaHistoryView{tab: historyRounds}).row(&h, i)
		seen[round.assistText()]++
	}
	if seen["-"] != 1 || seen["0"] != 1 || seen["3"] != 1 {
		t.Fatalf("rounds lost their individual counts: %v", seen)
	}
	a.players[0].assists = -1
	if err := h.record(a.receipt(0)); err == nil || h.total.rounds != 3 {
		t.Fatal("accepted a negative assist count")
	}
}

func TestV292BattleSeries(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	var lineup botLineup
	lineup[3].classNumber = 4
	const rounds = maxArenaRounds
	if err := s.startBattleRound(0, leaderBattle, 6, lineup, battleSeries{total: rounds + 1}); err == nil {
		t.Fatal("accepted 22 rounds")
	}
	if err := s.startBattleRound(0, leaderBattle, 6, lineup, battleSeries{total: rounds}); err != nil {
		t.Fatal(err)
	}
	start := battleSeries{total: rounds}
	const dt = float32(.05)
	for n := 1; n <= rounds; n++ {
		m := s.level.waves
		a := m.battle
		if a.lineup != lineup || a.series != start || a.roundNumber() != n || a.saved || m.elapsed != 0 || m.finished {
			t.Fatal("stale round", n, a.series, start)
		}
		for i, p := range a.players {
			w := p.body.level.waves
			cp := start.scores[i].cp
			if n == 1 {
				cp = 800
			}
			if p.kills != 0 || w.cp != cp || w.arenaBeads() != start.scores[i].chaos {
				t.Fatalf("round %d seat %d cp %d/%d chaos %d/%d", n, i, w.cp, cp, w.arenaBeads(), start.scores[i].chaos)
			}
		}
		s.controls, s.mouseLook = classic, true
		if n == 2 {
			for range 30 {
				s.stepPlayer(dt, rl.Vector3{}, padMotion{}, nil, false, false)
			}
			if err := s.restartRun(); err != nil {
				t.Fatal(err)
			}
			m = s.level.waves
			a = m.battle
			if a.series != start || m.elapsed != 0 || m.cp != start.scores[0].cp {
				t.Fatal("restart advanced the match", a.series)
			}
		}
		for tick := 0; !m.finished && tick < int(float32(m.data.Limit+2)/dt); tick++ {
			stepBattleHost(&s, tick, dt)
		}
		if !m.finished || a.winner < 0 || a.reason == "Tiempo agotado" {
			t.Fatalf("round %d failed at %.2fs: %s", n, m.elapsed, a.reason)
		}
		start = a.standings()
		if err := a.saveRound(&s); err != nil || !a.saved {
			t.Fatal("round save", n, err)
		}
		if err := a.saveRound(&s); err != nil {
			t.Fatal(err)
		}
		h := s.readCampaignHistory(totalsOnly)
		if h.cleared != 0 || h.arenaError != nil || h.arena.total.rounds != n || h.arena.total.arenaPay != start.scores[0].pay || h.arena.total.wins != start.scores[0].wins || h.arena.total.kills != start.scores[0].kills || h.arena.total.assists != start.scores[0].assists || h.arena.total.damage != start.scores[0].damage {
			t.Fatal("saved and displayed results differ", n, h.arenaError, h.arena.total, start.scores[0])
		}
		t.Logf("%d/%d %.1fs %s %d gold %d xp", n, rounds, m.elapsed, a.seriesText(start), start.scores[0].pay.Gold, start.scores[0].pay.Exp)
		if err := s.restartRun(); err != nil {
			t.Fatal(err)
		}
	}
	m := s.level.waves
	if m.cp != 800 || m.chaosPoints != 0 || m.battle.series != (battleSeries{total: rounds}) {
		t.Fatal("rematch", m.battle.series)
	}
}

func TestBattleChaosEarnings(t *testing.T) {
	a := testBattle(teamBattle)
	a.target = 20
	w := a.field
	a.onKill(1, 0)
	w.elapsed++
	if w.beadFill(0) != .5 || w.beadFill(1) != 0 || w.chaosReady() {
		t.Fatal("half", w.arenaBeads())
	}
	for range 4 {
		a.onKill(0, 1)
	}
	w.elapsed++
	if w.chaosReady() || w.arenaBeads() != 9 || w.beadFill(4) != .5 {
		t.Fatal("4.5", w.arenaBeads())
	}
	a.onKill(1, 0)
	w.elapsed++
	a.onKill(0, 1)
	if w.arenaBeads() != 10 || w.beadFill(4) != 1 || !w.chaosReady() {
		t.Fatal("cap", w.arenaBeads())
	}
	w.activateChaos()
	if w.arenaBeads() != 0 || w.chaosReady() || w.chaosUntil <= w.elapsed {
		t.Fatal("cost")
	}
}
