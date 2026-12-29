package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"rakion/internal/rkassets"
)

// Each clear is an independent receipt. A second client cannot overwrite
// it, and interrupted writes are never counted as completed stages.
type stageClear struct {
	Kills   int                `json:"kills,omitempty"`
	Class   string             `json:"class"`
	Rank    string             `json:"rank"`
	Seconds float32            `json:"seconds"`
	Gold    int                `json:"gold"`
	Exp     int                `json:"exp"`
	Cells   *rkassets.CellTeam `json:"cells,omitempty"`
}

func cellReward(exp int) int {
	return min(100, max(0, exp/3))
}

func (s *scene) victory(rank rkassets.StageRank, elapsed float32, kills int) stageClear {
	class := "custom"
	if s.actor != nil && s.actor.class != nil {
		class = s.actor.class.id
	}
	r := stageClear{Class: class, Rank: rank.Class, Seconds: elapsed, Gold: rank.Gold, Exp: rank.Exp, Kills: kills}
	// Credit the team that won the stage. Equipping a different team
	// later cannot transfer experience from an earlier victory.
	team := s.cellTeam
	if s.level != nil && s.level.waves != nil && s.level.waves.data != nil && s.level.waves.seat == 0 {
		for i, c := range s.level.waves.data.Cells {
			team[i] = c.Class
		}
	} else if team == (rkassets.CellTeam{}) {
		team = rkassets.DefaultCellTeam()
	}
	if team.Valid() {
		r.Cells = &team
	}
	return r
}

func (m *waveRun) saveVictory(s *scene) {
	if s.guide != nil {
		return
	}
	stage := fmt.Sprintf("%03d", m.data.ID)
	if m.party == nil {
		m.saveError = saveClear(s.stageDirectory(stage), s.victory(m.reward, m.elapsed, m.kills))
		return
	}
	p := m.party
	m.saveError = nil
	for i, seat := range p.seats {
		if p.receipts[i] || i > 0 && p.lineup.profiles[i] == 0 {
			continue
		}
		b := seat.body
		kills := seat.kills
		if i == 0 && !p.lineup.hasProfiles() {
			kills = m.kills
		}
		if err := saveClear(b.stageDirectory(stage), b.victory(m.reward, m.elapsed, kills)); err != nil {
			m.saveError = errors.Join(m.saveError, fmt.Errorf("J%d · %w", i+1, err))
			continue
		}
		p.receipts[i] = true
	}
}

func (m *towerRun) saveVictory(s *scene) {
	if s.guide != nil {
		return
	}
	result := s.victory(m.reward, m.elapsed, m.room)
	m.saveError = saveClear(s.stageDirectory("004"), result)
	if m.saveError == nil {
		m.progress.add(result)
	}
}

func (s *scene) stageDirectory(id string) string {
	if s.progressDir == "" {
		return ""
	}
	return filepath.Join(s.progressDir, id)
}

type stageProgress struct {
	Clears, Gold, Exp int
	Best              float32
	BestRank          string
}

func (p *stageProgress) add(r stageClear) {
	if p.Clears == 0 || strings.Index("SABCD", r.Rank) < strings.Index("SABCD", p.BestRank) {
		p.BestRank = r.Rank
	}
	p.Clears++
	p.Gold += r.Gold
	p.Exp += r.Exp
	if p.Clears == 1 || r.Seconds < p.Best {
		p.Best = r.Seconds
	}
}

func readProgress(dir string) (stageProgress, error) {
	return readReceipts(dir, nil)
}

func readReceipts(dir string, record func(stageClear)) (stageProgress, error) {
	var p stageProgress
	if dir == "" {
		return p, nil
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.HasPrefix(entry.Name(), "clear-") || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return p, err
		}
		var clear stageClear
		if err := json.Unmarshal(data, &clear); err != nil {
			return p, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		if len(clear.Rank) != 1 || !strings.Contains("SABCD", clear.Rank) {
			return p, fmt.Errorf("%s: rango inválido %q", entry.Name(), clear.Rank)
		}
		if clear.Seconds < 0 || clear.Exp < 0 || clear.Gold < 0 || clear.Kills < 0 {
			return p, fmt.Errorf("%s: resultado negativo", entry.Name())
		}
		p.add(clear)
		if record != nil {
			record(clear)
		}
	}
	return p, nil
}

func saveClear(dir string, r stageClear) error {
	return saveReceipt(dir, "clear", r)
}

func saveReceipt(dir, prefix string, r any) error {
	if dir == "" {
		return errors.New("carpeta de progreso no disponible")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, prefix+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	err = json.NewEncoder(tmp).Encode(r)
	if err == nil {
		err = tmp.Sync()
	}
	if err = errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), strings.TrimSuffix(tmp.Name(), ".tmp")+".json")
}
