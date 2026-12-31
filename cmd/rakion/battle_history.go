package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"rakion/internal/rkassets"
)

// A local round pays into the same purse as stages, but a victory here
// never clears a campaign mission or changes its rank or completion time.
type battleReceipt struct {
	arenaPay
	At      time.Time         `json:"fecha"`
	Arena   string            `json:"mapa"`
	Mode    string            `json:"modo"`
	Class   string            `json:"clase"`
	Team    rkassets.CellTeam `json:"criaturas"`
	Seats   int               `json:"jugadores"`
	Round   int               `json:"ronda"`
	Total   int               `json:"serie"`
	Result  string            `json:"resultado"`
	Kills   int               `json:"bajas"`
	Deaths  int               `json:"muertes"`
	Assists *int              `json:"asistencias,omitempty"` // Older rounds didn't record assists, even when earned.
	Defeats int               `json:"criaturas_derrotadas"`
	Damage  int               `json:"dano"`
	Seconds float32           `json:"segundos"`
}

func (a *arenaBattle) receipt(seat int) battleReceipt {
	p := &a.players[seat]
	earned := a.standings().scores[seat].pay
	earned.Gold -= a.series.scores[seat].pay.Gold
	earned.Exp -= a.series.scores[seat].pay.Exp
	assists := p.assists
	outcome := [...]string{"victoria", "derrota", "empate", "victoria"}[a.outcome(seat)]
	r := battleReceipt{arenaPay: earned, Arena: arenas[a.arena], Mode: a.mode, Class: p.body.actor.class.id,
		Seats: len(a.players), Round: a.roundNumber(), Total: a.rounds(), Result: outcome, Seconds: a.field.elapsed,
		Kills: p.kills, Deaths: p.deaths, Assists: &assists, Defeats: p.cellKills, Damage: p.damage}
	if seat > 0 {
		r.Team = p.body.cellTeam
	} else {
		for i, cell := range a.field.data.Cells {
			r.Team[i] = cell.Class
		}
	}
	return r
}

func (a *arenaBattle) saveRound(s *scene) error {
	if a.series.cpu || a.saved || !a.field.finished || s.level == nil || s.level.waves != a.field || s.guide != nil {
		return nil
	}
	a.saveError = nil
	now := time.Now()
	save := func(index, seat int, b *scene) {
		if a.receipts[index] {
			return
		}
		r := a.receipt(seat)
		r.At = now
		var check battleHistory
		err := check.record(r)
		if err == nil {
			err = saveReceipt(b.stageDirectory("arena"), "round", r)
		}
		if err != nil {
			a.saveError = errors.Join(a.saveError, fmt.Errorf("J%d · %w", index+1, err))
			return
		}
		a.receipts[index] = true
	}
	save(0, 0, s)
	for i, g := range a.guests {
		if a.lineup[g.seat].profile != 0 {
			save(i+1, g.seat, a.players[g.seat].body)
		}
	}
	a.saved = a.saveError == nil
	return a.saveError
}

type battleTotals struct {
	arenaPay
	rounds, wins, ties, kills, deaths, defeats, damage int
	assists, assistRounds                              int
	seconds                                            float64
}

func (t *battleTotals) add(r battleReceipt) {
	t.rounds++
	if r.Result == "victoria" {
		t.wins++
	} else if r.Result == "empate" {
		t.ties++
	}
	t.Gold += r.Gold
	t.Exp += r.Exp
	t.kills += r.Kills
	t.deaths += r.Deaths
	if r.Assists != nil {
		t.assists += *r.Assists
		t.assistRounds++
	}
	t.defeats += r.Defeats
	t.damage += r.Damage
	t.seconds += float64(r.Seconds)
}

type battleHistory struct {
	total   battleTotals
	classes [len(classes)]battleTotals
	modes   [len(battleChoices)]battleTotals
	maps    [len(arenas)]battleTotals
	recent  []battleReceipt
	cells   map[string]int
}

func (h *battleHistory) record(r battleReceipt) error {
	arena, err := arenaIndex(r.Arena)
	mode, hero := battleModeIndex(r.Mode), -1
	for i, c := range classes {
		if c.id == r.Class {
			hero = i
		}
	}
	if err != nil || mode < 0 || hero < 0 || r.Seats < 2 || r.Seats > 10 || r.Mode != soloBattle && r.Seats%2 != 0 ||
		r.Round < 1 || r.Round > r.Total || r.Total > maxArenaRounds || !r.Team.Valid() ||
		r.Result != "victoria" && r.Result != "derrota" && r.Result != "empate" ||
		r.Seconds < 0 || r.Assists != nil && *r.Assists < 0 ||
		min(r.Kills, r.Deaths, r.Defeats, r.Damage, r.Gold, r.Exp) < 0 {
		return errors.New("resultado de arena inválido")
	}
	h.total.add(r)
	h.classes[hero].add(r)
	h.modes[mode].add(r)
	h.maps[arena].add(r)
	if h.cells == nil {
		h.cells = make(map[string]int)
	}
	for _, class := range r.Team {
		h.cells[class] += cellReward(r.Exp)
	}
	return nil
}

// Every read validates all receipts. Only the History screen needs
// individual rounds, their fallback dates and a chronological sort.
type historyDetail bool

const (
	totalsOnly historyDetail = false
	withRounds historyDetail = true
)

func readBattleHistory(root string, detail historyDetail) (battleHistory, error) {
	var h battleHistory
	if root == "" {
		return h, nil
	}
	dir := filepath.Join(root, "arena")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return h, nil
	}
	if err != nil {
		return h, err
	}
	if detail == withRounds {
		h.recent = make([]battleReceipt, 0, len(entries))
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasPrefix(entry.Name(), "round-") || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return h, err
		}
		var r battleReceipt
		if err = json.Unmarshal(data, &r); err == nil {
			err = h.record(r)
		}
		if err != nil {
			return h, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		if detail == totalsOnly {
			continue
		}
		if r.At.IsZero() {
			if info, err := entry.Info(); err == nil {
				r.At = info.ModTime()
			}
		}
		h.recent = append(h.recent, r)
	}
	slices.SortStableFunc(h.recent, func(a, b battleReceipt) int { return b.At.Compare(a.At) })
	return h, nil
}
