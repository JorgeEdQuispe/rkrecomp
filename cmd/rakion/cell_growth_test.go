package main

import (
	"os"
	"path/filepath"
	"testing"

	"rakion/internal/rkassets"
)

func TestCellExperienceFollowsTeam(t *testing.T) {
	s := &scene{progressDir: t.TempDir(), level: &geometry{}, cellTeam: rkassets.DefaultCellTeam()}
	save := func(clear stageClear) {
		t.Helper()
		if err := saveClear(s.stageDirectory("004"), clear); err != nil {
			t.Fatal(err)
		}
	}
	save(stageClear{Rank: "S", Exp: 900}) // pre-training receipt
	save(s.victory(rkassets.StageRank{Class: "S", Exp: 310}, 123, 4))
	if err := s.equipCellLevel(0, "panzer", 2); err != nil {
		t.Fatal(err)
	}
	if err := s.equipCellLevel(1, "dragon", 1); err != nil {
		t.Fatal(err)
	}
	if err := s.equipCellLevel(2, "panzer", 2); err != nil {
		t.Fatal(err)
	}
	save(s.victory(rkassets.StageRank{Class: "B", Exp: 107}, 124, 4))
	team, levels, err := loadCellLoadout(s.progressDir)
	if err != nil || team != (rkassets.CellTeam{"crossbow", "dragon", "panzer"}) || levels != [3]int{1, 1, 2} {
		t.Fatal(team, levels, err)
	}
	for range 2 {
		b := s.readCampaignHistory(totalsOnly)
		if b.incomplete || b.earnedExp != 1317 || len(b.cellExp) != 4 || b.cellExp["nak"] != 100 || b.cellExp["dragon"] != 35 ||
			b.cellExp["crossbow"] != 135 || b.cellExp["panzer"] != 135 {
			t.Fatal("team credit changed", b.earnedExp, b.cellExp)
		}
	}
	for _, invalid := range []string{"nak@0 panzer crossbow", "nak@100 panzer crossbow", "nak@5 nak crossbow"} {
		if err := os.WriteFile(filepath.Join(s.progressDir, "criaturas.txt"), []byte(invalid), 0600); err != nil {
			t.Fatal(err)
		}
		if team, levels, err := loadCellLoadout(s.progressDir); err == nil || team != rkassets.DefaultCellTeam() || levels != [3]int{1, 1, 1} {
			t.Fatal("accepted invalid team", invalid)
		}
	}
}

func TestV292TrainedSummon(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	s.cellTeam = rkassets.DefaultCellTeam()
	for range 12 {
		if err := saveClear(s.stageDirectory("001"), s.victory(rkassets.StageRank{Class: "S", Exp: 341}, 88, 100)); err != nil {
			t.Fatal(err)
		}
	}
	cells, err := s.cellCatalog()
	if err != nil {
		t.Fatal(err)
	}
	nak := &cells[0]
	if have, need := nak.progress(); nak.unlocked != 8 || nak.level != 1 || have != 220 || need != 280 {
		t.Fatalf("unlocked %d, active %d, progress %d/%d", nak.unlocked, nak.level, have, need)
	}
	nak.level = 7
	s.setTrainedCell(0, nak)
	// An edited preference or a weaker hero cannot grant an unearned
	// level or allow the creature to cost more than the hero can carry.
	s.cellLevels[1] = 99
	if got := s.trainingFor(cells[1].CellGrowth, cells[1].exp, 637); got.level != 2 || got.unlocked != 8 {
		t.Fatal("bad CP limit", got.level, got.unlocked)
	}
	if err := s.enterStage(9); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	if got := m.data.Cells; got[0].Level != 7 || got[1].Level != 8 || got[2].Level != 1 || got[0].SummonCP != 544 || got[0].Energy != 62 {
		t.Fatal("wrong campaign team", got)
	}
	m.cp = 543
	if _, err := m.summon(&s, 1); err != nil || m.cp != 543 || m.activeCell(1) != nil {
		t.Fatal("summoned an upgraded cell without CP")
	}
	m.cp++
	if _, err := m.summon(&s, 1); err != nil {
		t.Fatal(err)
	}
	c := m.activeCell(1)
	if c == nil || c.enemyHP != 62 || c.foe().damage != 28 || c.level != 7 || m.cp != 0 {
		t.Fatal("summon did not use trained attributes")
	}
}

func (s *scene) cellRoster() ([]rkassets.StageSpawn, error) {
	f, pack, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return pack.ReadCellRoster()
}

func TestV292SummonCombat(t *testing.T) {
	withPracticeHeroes(t, []int{0}, func(t *testing.T, s *scene) {
		roster, err := s.cellRoster()
		if err != nil {
			t.Fatal(err)
		}
		m := &waveRun{data: &rkassets.WaveStage{ID: 9}, skins: map[string]*creatureSkin{}}
		s.level.waves = m
		if err := m.loadSkin(s.level, s.shader, "golem"); err != nil {
			t.Fatal(err)
		}
		for _, cell := range roster {
			m.enemies = nil
			m.spawn(s.level, []rkassets.StageSpawn{{Class: "golem", Name: "target", Position: [3]float32{0, 0, -4}}})
			m.cp = cell.SummonCP - 1
			m.data.Cells[0] = cell
			if _, err := m.summon(s, 1); err != nil || len(m.enemies) != 1 || m.cp != cell.SummonCP-1 {
				t.Fatal("accepted underfunded summon", cell.Class, err)
			}
			m.cp++
			if _, err := m.summon(s, 1); err != nil {
				t.Fatal(err)
			}
			c := m.activeCell(1)
			if c == nil || c.enemyHP != cell.Energy || c.tint != cell.Tint || c.class != cell.Class || m.cp != 0 {
				t.Fatal("wrong summon", cell.Class)
			}
			if body := c.movementBody(); body.overlaps(s.heroBody()) || body.overlaps(m.enemies[0].movementBody()) {
				t.Error("summoned into an occupied spot", cell.Class, c.pos)
			}
			for _, clip := range []string{"Idle00", "Recall", c.foe().move, c.foe().attack} {
				if c.motion.play.ClipTime(clip) <= 0 {
					t.Errorf("%s missing animation %s", cell.Class, clip)
				}
			}
			target := &m.enemies[0]
			hp := target.enemyHP
			for frame := 0; frame < 300 && hp == target.enemyHP; frame++ {
				m.stepFaction(s, 1, 1./30, true)
			}
			if loss := hp - target.enemyHP; loss != alliedDamage(cell) {
				t.Errorf("%s: dealt %d, wanted %d, from %+v to %+v", cell.Class, loss, alliedDamage(cell), c.pos, target.pos)
			}
		}
	})
}
