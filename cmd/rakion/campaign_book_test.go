package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"rakion/internal/rkassets"
)

func TestCampaignBook(t *testing.T) {
	s := scene{progressDir: t.TempDir()}
	save := func(id int, rank string, seconds float32) {
		t.Helper()
		if err := saveClear(s.stageDirectory(fmt.Sprintf("%03d", id)), stageClear{Class: "mage", Rank: rank, Seconds: seconds, Gold: 10, Exp: 20}); err != nil {
			t.Fatal(err)
		}
	}
	if b := s.readCampaignBook(); b.next != 1 || b.cleared != 0 || b.incomplete {
		t.Fatal(b.title(), b.next)
	}
	save(48, "D", 85)
	save(1, "B", 70)
	save(1, "S", 90)
	save(1, "A", 80)
	b := s.readCampaignBook()
	if b.cleared != 2 || b.next != 2 || b.stages[0] != (stageProgress{Clears: 3, Best: 70, BestRank: "S", Gold: 30, Exp: 60}) {
		t.Fatal(b.title(), b.next, b.stages[0])
	}
	for id := 2; id < 48; id++ {
		save(id, "D", 80)
	}
	b = s.readCampaignBook()
	if b.cleared != 48 || b.next != 0 || !strings.Contains(b.title(), "Campaña completa") {
		t.Fatal(b.title(), b.next)
	}
}

func TestCampaignBookUnavailableHistory(t *testing.T) {
	s := scene{progressDir: t.TempDir()}
	dir := s.stageDirectory("004")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "clear-crashed.tmp"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if b := s.readCampaignBook(); b.next != 1 || b.incomplete {
		t.Fatal(b.title())
	}
	for _, data := range []string{"{", `{}`} {
		if err := os.WriteFile(filepath.Join(dir, "clear-invalid.json"), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		b := s.readCampaignBook()
		if !b.incomplete || b.next != 0 || !b.unreadable[3] || b.unreadable[0] || b.cleared != 0 || campaignNames[3] != "Cozy Tower" || b.stages[3] != (stageProgress{}) {
			t.Fatal(b.next, b.unreadable, b.stages[3])
		}
	}
	s.progressDir = ""
	if b := s.readCampaignBook(); b.next != 0 || !b.incomplete {
		t.Fatal(b.title())
	}
}

func TestCampaignResult(t *testing.T) {
	won := rkassets.StageRank{Class: "S"}
	disk := errors.New("disk full")
	for _, tc := range []struct {
		name         string
		g            *geometry
		ended, saved bool
	}{
		{"free arena", &geometry{}, false, false},
		{"practice", &geometry{waves: &waveRun{formation: &practiceFormation{}, finished: true}}, false, false},
		{"wave running", &geometry{waves: &waveRun{}}, false, false},
		{"wave lost", &geometry{waves: &waveRun{finished: true}}, true, false},
		{"wave saved", &geometry{waves: &waveRun{finished: true, reward: won}}, true, true},
		{"wave unsaved", &geometry{waves: &waveRun{finished: true, reward: won, saveError: disk}}, true, false},
		{"tower running", &geometry{tower: &towerRun{phase: towerFight}}, false, false},
		{"tower lost", &geometry{tower: &towerRun{phase: towerLost}}, true, false},
		{"tower saved", &geometry{tower: &towerRun{phase: towerWon, reward: won}}, true, true},
		{"tower unsaved", &geometry{tower: &towerRun{phase: towerWon, reward: won, saveError: disk}}, true, false},
	} {
		if ended, saved := tc.g.campaignResult(); ended != tc.ended || saved != tc.saved {
			t.Errorf("%s: got %t/%t", tc.name, ended, saved)
		}
	}
}

func TestV292CampaignBriefs(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 packs")
	}
	s := scene{progressDir: t.TempDir(), level: &geometry{levelPack: filepath.Join(dir, "LevelsSV.xfs")}}
	b := s.readCampaignBook()
	for i, m := range b.briefs {
		title, hint := m.mission(i + 1)
		load := missionBrief(i+1, m.players, m)
		if load.title != campaignNames[i] || !strings.Contains(load.category, title) || load.goal != hint || !strings.Contains(load.detail, stageClock(m.limit)) {
			t.Errorf("loading stage %d: %+v", i+1, load)
		}
		t.Log(i+1, m.mode, m.limit, m.protected, m.ranks)
		if title == "Misión" || hint == "" || m.limit <= 0 || len(m.ranks) != 5 || m.ranks[0].Class != "S" || m.ranks[4].Class != "D" {
			t.Errorf("missing objective or ranks for stage %d", i+1)
		}
	}
}

func TestV292CampaignMessages(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 packs")
	}
	f, pack, err := openPack(filepath.Join(dir, "DataSetup.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 0
	for id := 1; id <= len(campaignNames); id++ {
		if id == 4 {
			continue
		}
		stage, err := pack.ReadWaveStage(id)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for key, event := range stage.Events {
			if event.Message == "" {
				continue
			}
			got := stageMessage(id, key, event.Message)
			if got == "" || got == event.Message || strings.ContainsAny(got, "\\|") {
				t.Errorf("missing instruction %d/%s", id, key)
			}
			n++
		}
		if len(campaignMessages[id]) != n {
			t.Errorf("stage %d: %d hints, %d events", id, len(campaignMessages[id]), n)
		}
		count += n
	}
	if count != 330 || stageMessage(1, "custom", "Extra") != "Extra" {
		t.Errorf("message coverage %d", count)
	}
}

func TestCampaignSelection(t *testing.T) {
	for _, c := range [][3]int{{0, -1, 40}, {47, 1, 7}, {23, 1, 31}, {18, -1, 10}} {
		if got := campaignPage(c[0], c[1]); got != c[2] {
			t.Fatalf("campaign page %v: %d", c, got)
		}
	}
	for _, c := range []struct {
		mode  string
		value int
		want  string
	}{
		{"timeattack", 78, "01:18"}, {"butchery", 110, "110"}, {"guard", 0, "Todos vivos"}, {"survival", 80, "80 %"},
	} {
		m := stageBrief{mode: c.mode, protected: 3}
		if got := m.threshold(c.value); got != c.want {
			t.Errorf("%s %d: %s", c.mode, c.value, got)
		}
	}
}
