package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"rakion/internal/rkassets"
)

func TestCampaignReportRetrySave(t *testing.T) {
	for _, id := range []int{1, 4} {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			s := scene{progressDir: t.TempDir(), actor: &geometry{}, level: &geometry{}, onFloor: true, mouseLook: true}
			s.level.duel.playerHP = 80
			path := s.stageDirectory(fmt.Sprintf("%03d", id))
			if err := os.WriteFile(path, []byte("occupied"), 0600); err != nil {
				t.Fatal(err)
			}
			ranks := []rkassets.StageRank{{Class: "A", Value: 70, Gold: 45, Exp: 35}}
			if id == 4 {
				m := &towerRun{data: &rkassets.Tower{Ranks: ranks}, room: 4, phase: towerWon, elapsed: 61}
				s.level.tower = m
				m.recordClear(&s)
			} else {
				m := &waveRun{data: &rkassets.WaveStage{ID: id, Mode: "butchery", Ranks: ranks}, kills: 75, elapsed: 61}
				s.level.waves = m
				m.finish(&s, false)
			}
			r := s.stageReport()
			if r == nil || r.saved || r.next != 0 || r.complete || r.reward.Class != "A" || !s.shoulderCamera() || s.canAttack() {
				t.Fatal(r)
			}
			if action, _ := r.primary(); action != reportSave {
				t.Fatal(action)
			}
			if err := r.retrySave(&s); err == nil {
				t.Fatal("write obstruction silently ignored")
			}
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			for range 3 {
				if err := r.retrySave(&s); err != nil {
					t.Fatal(err)
				}
				if report := s.stageReport(); !report.saved || report.next == id || report.next == 0 || !strings.Contains(report.note, "Primera") {
					t.Fatal(report)
				}
			}
			if p, err := readProgress(path); err != nil || p.Clears != 1 || p.Exp != 35 || p.Gold != 45 || p.Best != 61 || p.BestRank != "A" {
				t.Fatal(p, err)
			}
			if id == 4 && s.level.tower.progress.Clears != 1 {
				t.Fatal(s.level.tower.progress)
			}
		})
	}
}

func TestCampaignDefeatReport(t *testing.T) {
	m := &waveRun{data: &rkassets.WaveStage{ID: 29, Mode: "guard", Limit: 420, Protected: []string{"ally"}}, elapsed: 35, finished: true}
	s := scene{progressDir: t.TempDir(), actor: &geometry{}, level: &geometry{waves: m}, onFloor: true, mouseLook: true}
	for _, c := range []struct {
		hp   int
		text string
	}{{0, "vida"}, {15, "aliados"}} {
		s.level.duel.playerHP = c.hp
		r := s.stageReport()
		if r.saved || r.complete || r.next != 0 || !strings.Contains(r.note, c.text) || !s.shoulderCamera() || s.canAttack() {
			t.Fatal(r)
		}
		if id, _ := r.primary(); id != 29 {
			t.Fatal(id)
		}
		if err := r.retrySave(&s); err != nil {
			t.Fatal(err)
		}
	}
	if p, err := readProgress(s.stageDirectory("029")); p.Clears != 0 || err != nil {
		t.Fatal(p, err)
	}
	s.level = &geometry{tower: &towerRun{phase: towerLost, data: &rkassets.Tower{Limit: 240}, elapsed: 240.01}}
	s.level.duel.playerHP = 1
	if r := s.stageReport(); r.id != 4 || r.saved || !strings.Contains(r.note, "tiempo") {
		t.Fatal(r)
	}
	if got := reportTime(59.98); got != "01:00.0" {
		t.Error(got)
	}
}
