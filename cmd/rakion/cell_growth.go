package main

import (
	"fmt"
	"log"
	"path/filepath"
	"slices"

	"rakion/internal/rkassets"
)

type cellTraining struct {
	*rkassets.CellGrowth
	exp, unlocked, capacity, level int
}

func (c *cellTraining) available() int {
	level := c.unlocked
	for level > 1 && c.Stats[level-1].SummonCP > c.capacity {
		level--
	}
	return level
}

func (c *cellTraining) spawn() rkassets.StageSpawn {
	return rkassets.StageSpawn{
		Class: c.Class, Friendly: true, Level: c.level, CreatureAttributes: c.Stats[c.level-1],
	}
}

func (c *cellTraining) progress() (int, int) {
	if c.unlocked >= rkassets.CellLevelCap {
		return 1, 1
	}
	base := 0
	if c.unlocked > 1 {
		base = c.Thresholds[c.unlocked-2]
	}
	return c.exp - base, c.Thresholds[c.unlocked-1] - base
}

func (s *scene) trainingFor(g *rkassets.CellGrowth, exp, capacity int) cellTraining {
	c := cellTraining{CellGrowth: g, exp: exp, unlocked: g.Level(exp), capacity: capacity}
	c.level = c.available()
	if i := slices.Index(s.cellTeam[:], c.Class); i >= 0 {
		c.level = max(1, min(c.level, s.cellLevels[i]))
	}
	return c
}

func (s *scene) cellCatalog() ([]cellTraining, error) {
	f, pack, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	growth, err := pack.ReadCellGrowth()
	if err != nil {
		return nil, err
	}
	r := profileRead{scene: s}
	b := r.book()
	capacity := 0
	hero, bonus := r.build()
	if hero != nil {
		capacity = hero.stats.cellCapacity
	}
	roster := make([]cellTraining, len(growth))
	for i := range growth {
		g := &growth[i]
		bonus.reduce(g)
		roster[i] = s.trainingFor(g, b.cellExp[g.Class], capacity)
	}
	return roster, nil
}

func (s *scene) waveBuild(pack *rkassets.XFS2, stage *rkassets.WaveStage) (*playerClass, gearEffects) {
	r := profileRead{scene: s}
	hero, bonus := r.build()
	r.applyCellLevels(pack, stage, hero, bonus)
	return hero, bonus
}

// A preference is not proof of a level. Resolve the requested level against
// the team's receipts and the current hero at the beginning of each mission.
// Free play, arena opponents, loans and scripted NPCs keep their own stats.
func (s *profileRead) applyCellLevels(pack *rkassets.XFS2, stage *rkassets.WaveStage, hero *playerClass, bonus gearEffects) {
	for i := range stage.Cells {
		cell := &stage.Cells[i]
		cell.SummonCP = bonus.cost(cell.SummonCP)
	}
	if slices.Max(s.cellLevels[:]) <= 1 || hero == nil {
		return
	}
	growth, err := pack.ReadCellGrowth()
	if err != nil {
		log.Printf("Niveles de criaturas: %v. Se usará el nivel 1.", err)
		return
	}
	b := s.book()
	capacity := hero.stats.cellCapacity
	for i := range growth {
		bonus.reduce(&growth[i])
	}
	for i, cell := range stage.Cells {
		for j := range growth {
			if growth[j].Class == cell.Class {
				c := s.trainingFor(&growth[j], b.cellExp[cell.Class], capacity)
				stage.Cells[i] = c.spawn()
				break
			}
		}
	}
}

func (s *scene) setTrainedCell(slot int, c *cellTraining) string {
	if c.level < 1 || c.level > c.unlocked {
		return "Nivel sin desbloquear"
	}
	if err := s.equipCellLevel(slot, c.Class, c.level); err != nil {
		return err.Error()
	}
	return fmt.Sprintf("Ranura %d    ·    %s, nivel %d guardado", slot+1, cellLabel(c.Class), c.level)
}
