package main

import (
	"bytes"
	"encoding/csv"
	"strconv"
	"strings"
	"testing"

	"rakion/internal/rkassets"
)

func TestCPUFixtures(t *testing.T) {
	maps := map[string]rkassets.BattleMap{
		"cage":     {Modes: []string{teamBattle, soloBattle, leaderBattle}},
		"icefield": {Modes: []string{golemBattle}},
	}
	arena, err := cpuFixtures(maps, "todas", "")
	if err != nil || len(arena) != 4 {
		t.Fatal(len(arena), err)
	}
	for _, f := range arena {
		if f.seats != 10 || f.reverse || f.line[0].classNumber != f.arena+1 {
			t.Fatal("wrong first seat or side", f)
		}
		for _, s := range f.line {
			if s.guest || s.difficulty != veteranBot {
				t.Fatal("wrong roster", f)
			}
		}
	}
	teams, err := cpuFixtures(maps, "CAGE", "equipos")
	if err != nil || len(teams) != 20 {
		t.Fatal(len(teams), err)
	}
	for i, f := range teams {
		size := 10
		if i < 12 {
			size = min(i%6+1, 5) * 2
		}
		if f.seats != size || battleChoices[f.mode].key == soloBattle {
			t.Fatal(i, f)
		}
		if size < 10 {
			for _, s := range f.line[:size] {
				if s.difficulty != regularBot || s.cell != 0 {
					t.Fatal("wrong default team", i, f)
				}
			}
			continue
		}
		// The first twelve IDs retain their original sizes and matchups.
		levels := [2]int{veteranBot, trainingBot}
		if i >= 16 {
			levels[1] = regularBot
		} else if i >= 12 {
			levels[0] = regularBot
		}
		for j, s := range f.line {
			if s.classNumber != f.line[j^1].classNumber || s.classNumber == 0 || s.cell != -1 || s.difficulty != levels[(j+i)%2] {
				t.Fatal("unmatched experiment", i, j, f)
			}
			if i >= 12 {
				original := teams[4+(i%4)/2*6]
				if f.mode != original.mode || s.classNumber != original.line[j].classNumber {
					t.Fatal("lineup changed with level", i, j, f)
				}
			}
		}
	}
	for _, preset := range []struct {
		name, mode string
		size       int
	}{{"duelos", leaderBattle, 2}, {"quintetos", teamBattle, 10}} {
		pairs, err := cpuFixtures(maps, "todas", preset.name)
		if err != nil || len(pairs) != 2*len(classes)*len(classes) {
			t.Fatal(preset.name, len(pairs), err)
		}
		seen := map[[3]int]bool{}
		for i, f := range pairs {
			if f.arena != 0 || battleChoices[f.mode].key != preset.mode || f.seats != preset.size || f.reverse != (i%2 == 1) {
				t.Fatal(preset.name, f)
			}
			for i, s := range f.line[:f.seats] {
				if s.guest || s.classNumber < 1 || s.classNumber > len(classes) || s.classNumber != f.line[i%2].classNumber || s.cell != -1 || s.difficulty != veteranBot {
					t.Fatal(preset.name, i, f)
				}
			}
			seen[[3]int{f.line[0].classNumber, f.line[1].classNumber, i % 2}] = true
		}
		if len(seen) != len(pairs) {
			t.Fatal(preset.name, "missing matchup or starting side")
		}
	}
	for _, bad := range [][2]string{{"nada", "arena"}, {"Cage", "otra"}, {"Icefield", "duelos"}, {"Icefield", "quintetos"}} {
		if _, err := cpuFixtures(maps, bad[0], bad[1]); err == nil {
			t.Fatal(bad)
		}
	}
}

func TestCPUReference(t *testing.T) {
	o := modeOptions{battles: map[string]rkassets.BattleMap{
		"cage":     {Modes: []string{teamBattle, soloBattle, leaderBattle}},
		"icefield": {Modes: []string{golemBattle}},
	}}
	o.lineups[0][1] = botSlot{guest: true, profile: 2}
	o.exhibitions[0].rounds = 5
	lineups, exhibitions := o.lineups, o.exhibitions
	for _, preset := range []string{"arena", "equipos", "duelos", "quintetos"} {
		list, err := cpuFixtures(o.battles, "todas", preset)
		if err != nil {
			t.Fatal(err)
		}
		for i, f := range list {
			code := preset + "-" + strconv.Itoa(i+1)
			if err := o.loadCPUReference(code); err != nil {
				t.Fatal(code, err)
			}
			e := o.editor
			if e == nil || !e.cpu || e.rounds != 1 || e.mode != f.mode || e.draft != f.line || e.reverse != f.reverse ||
				o.seats != f.seats || o.arena != f.arena || o.activity != len(arenaGames)+f.mode {
				t.Fatal("wrong matchup", code, o.editor)
			}
		}
	}
	if err := o.loadCPUReference("  #quintetos-008\r\n"); err != nil || !o.editor.reverse ||
		o.editor.draft[0].classNumber != 1 || o.editor.draft[9].classNumber != 4 {
		t.Fatal("expected swapped mage versus archer teams", o.editor, err)
	}
	ref := o.editor
	for _, bad := range []string{"", "-1", "arena", "arena-0", "arena-5", "duelos--2", "equipos-+1", "equipos-31", "quintetos-51", "otra-3", "arena-1\nfoo"} {
		if err := o.loadCPUReference(bad); err == nil || o.editor != ref || o.seats != 10 || o.arena != 0 || o.activity != len(arenaGames) {
			t.Fatal("invalid code changed the menu", bad)
		}
	}
	if o.lineups != lineups || o.exhibitions != exhibitions {
		t.Fatal("preview changed an existing formation")
	}
}

func TestCPUFormationCode(t *testing.T) {
	o := modeOptions{seats: 6, botCells: make([]rkassets.StageSpawn, 18),
		battles: map[string]rkassets.BattleMap{
			"cage":  {Modes: []string{teamBattle, soloBattle, leaderBattle}},
			"altar": {Modes: []string{golemBattle}},
		}}
	// Copied formations must not depend on the receiving lobby's hero
	// or carry any saved player or controller assignment.
	o.editExhibition(battleModeIndex(leaderBattle))
	e := o.editor
	e.rounds, e.reverse = maxArenaRounds, true
	e.draft[0].difficulty = veteranBot
	e.draft[1] = botSlot{guest: true, profile: 3, order: 2, classNumber: 2, difficulty: trainingBot, cell: -1}
	e.draft[4] = botSlot{lead: true, classNumber: 5, cell: 18}
	e.draft[5].lead = true
	code := o.cpuCode(3)
	if code != "cpu1-Cage-boss-21r-4v0-2ax-0n0-0n0-5n18L-0n0L" {
		t.Fatal(code)
	}
	want := e.draft.automated()
	want[0].classNumber = 4
	if err := o.loadCPUReference(code); err != nil || o.cpuCode(0) != code || o.editor.draft != want || !o.editor.cpu ||
		!o.editor.reverse || o.editor.rounds != maxArenaRounds || o.seats != 6 {
		t.Fatal("formation changed after pasting", err, o.editor)
	}
	for _, code := range []string{
		"cpu1-Cage-deathmatch-1-1v0-0n1-2ax",
		"cpu1-Altar-golem-2-1v1-2n18",
		"cpu1-Cage-teamdeath-2r-2n0-1a0",
	} {
		if err := o.loadCPUReference(code); err != nil || o.cpuCode(2) != code {
			t.Fatal("valid formation rejected", code, err)
		}
	}
	previous := o.editor
	for _, bad := range []string{
		"cpu1-", "cpu1-Unknown-boss-1-1n0-0n0", "cpu1-Cage-golem-1-1n0-0n0",
		"cpu1-Cage-teamdeath-1-1n0-0n0-0n0", "cpu1-Altar-golem-1r-1n0-0n0",
		"cpu1-Cage-deathmatch-1r-1n0-0n0", "cpu1-Cage-deathmatch-1-1n0",
		"cpu1-Cage-boss-1-1v0-1v0-1v0L-1v0-1v0L-1v0",
		"cpu1-Cage-boss-1-1v0-1v0L", "cpu1-Cage-teamdeath-1-1v0-1v0-1v0L-1v0",
		"cpu1-Cage-boss-22-1v0-1v0", "cpu1-Cage-boss-0-1v0-1v0",
		"cpu1-Cage-boss-1-0v0-1v0", "cpu1-Cage-boss-1-1v0-6v0",
		"cpu1-Cage-boss-1-1v0-1z0", "cpu1-Cage-boss-1-1v19-1v0",
		"cpu1-Cage-boss-1-1v0-1v0;ls", "cpu1-Cage-boss-1---", "cpu1-Cage-boss-1-1v0-L",
		"cpu1-Cage-boss-1-1v0-1v0-1v0-1v0-1v0-1v0-1v0-1v0-1v0-1v0-1v0-1v0",
	} {
		if err := o.loadCPUReference(bad); err == nil || o.editor != previous || o.seats != 2 || o.arena != 0 {
			t.Fatal("invalid formation changed editor", bad)
		}
	}
}

func TestCPUScore(t *testing.T) {
	for _, mode := range []string{teamBattle, soloBattle, leaderBattle, golemBattle} {
		a := testBattle(mode)
		a.field.elapsed = 12.125
		a.series.cpu = true
		a.score = [2]int{2, 3}
		a.players[3].kills = 2
		a.players[3].assists = 1
		a.players[3].damage = 117
		a.finish(a.players[3].team, "Victoria")
		var out bytes.Buffer
		if err := a.writeCPUScore(&out, 1); err != nil {
			t.Fatal(err)
		}
		r := csv.NewReader(&out)
		r.Comma = ';'
		rows, err := r.ReadAll()
		if err != nil || len(rows) != 7 {
			t.Fatal(err)
		}
		row := rows[4]
		winner, score := "Rojo", "3"
		if mode == soloBattle {
			winner, score = "Puesto 04", "2"
		}
		if row[0] != "1" || row[5] != "12,12" || row[7] != winner || row[8] != "4" || row[9] != winner || row[12] != "2" || row[14] != "1" || row[15] != "117" || row[22] != score || row[23] != "1" || !strings.HasPrefix(row[24], formationPrefix) {
			t.Fatal(row)
		}
	}
}

func TestCPUPasteResult(t *testing.T) {
	o := modeOptions{battles: map[string]rkassets.BattleMap{"cage": {Modes: []string{leaderBattle}}}, botCells: make([]rkassets.StageSpawn, 18)}
	a := testBattle(leaderBattle)
	a.series = battleSeries{cpu: true, total: maxArenaRounds, reverse: true}
	a.lineup[1] = botSlot{classNumber: 5, cell: 7, difficulty: veteranBot}
	a.lineup[2] = botSlot{cell: -1, lead: true, difficulty: trainingBot}
	a.lineup[5].lead = true
	const code = "cpu1-Cage-boss-21r-2n0-5v7-0axL-0n0-0n0-0n0L"
	var out bytes.Buffer
	for n := 1; n <= maxArenaRounds; n++ {
		a.series.played = n - 1
		if err := a.writeCPUScore(&out, n); err != nil {
			t.Fatal(err)
		}
	}
	raw := out.String()
	if strings.Count(raw, ";"+code+"\n") != maxArenaRounds*len(a.players) || !strings.Contains(raw, ";21;"+code) {
		t.Fatal("missing round or formation")
	}
	for _, text := range []string{code, raw, "\ufeff" + strings.ReplaceAll(raw, "\n", "\r\n")} {
		if err := o.pasteCPU(text); err != nil || o.cpuCode(0) != code {
			t.Fatal("cannot replay exported result", err)
		}
	}
	prev := o.editor
	header, _, _ := strings.Cut(raw, "\n")
	for _, bad := range []string{
		header, header + "\n1;" + code, strings.Repeat(raw, 20),
		strings.Replace(raw, "5v7", "5v8", 1), strings.ReplaceAll(raw, "5v7", "5v88"),
		strings.ReplaceAll(raw, code, "arena-1"), strings.ReplaceAll(raw, "Formación", "Equipo"),
	} {
		if err := o.pasteCPU(bad); err == nil || o.editor != prev {
			t.Fatal("invalid results changed the lineup")
		}
	}
}
