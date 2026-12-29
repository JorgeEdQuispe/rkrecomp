package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"

	"rakion/internal/rkassets"
)

// Stage receipts remain the only source of campaign EXP. Saving a build
// changes the distribution of points, never the level or the history.
type heroCredit struct {
	exp, kills, wins, stages int
}

func (h *heroCredit) add(r stageClear) {
	h.exp += r.Exp
	h.kills += r.Kills
	h.wins++
}

func (h *heroCredit) merge(stage heroCredit) {
	if stage.wins > 0 {
		h.stages++
		h.wins += stage.wins
		h.kills += stage.kills
		h.exp += stage.exp
	}
}

type statPoints [rkassets.AttributeCount]int

func (p statPoints) total() int {
	n := 0
	for _, value := range p {
		n += value
	}
	return n
}

type heroProfile struct {
	index  int
	credit heroCredit
	growth *rkassets.PlayerGrowth
	points statPoints
}

func (p *heroProfile) level() int     { return p.growth.Level(p.credit.exp) }
func (p *heroProfile) available() int { return (p.level()-1)*3 - p.points.total() }

func (p *heroProfile) valid() bool {
	if p.growth == nil || p.index < 0 || p.index >= len(classes) {
		return false
	}
	for j, value := range p.points {
		if value < 0 || value > p.growth.Stats[j].Limit {
			return false
		}
	}
	return p.available() >= 0
}

func (p *heroProfile) assign(j, delta int) bool {
	if j < 0 || j >= len(p.points) {
		return false
	}
	n := p.points[j]
	p.points[j] = max(0, min(n+min(delta, p.available()), p.growth.Stats[j].Limit))
	return p.points[j] != n
}

func (p *heroProfile) trained() *playerClass {
	base := &classes[p.index]
	if p.points.total() == 0 || !p.valid() {
		return base
	}
	v := func(i int) float32 { return p.growth.Stats[i].Value(p.points[i]) }
	integer := func(i int) int { return int(math.Round(float64(v(i)))) }
	c := *base
	c.stats = classStats{
		basic: v(rkassets.BasicPower), ranged: v(rkassets.RangedPower),
		special: v(rkassets.SpecialPower), grip: v(rkassets.GripPower),
		cellDestruction: v(rkassets.CellDestruction), health: integer(rkassets.EnergyPoints),
		armor: integer(rkassets.ArmorPoints), cellCapacity: integer(rkassets.CellCapacity),
		attackSpeed: v(rkassets.AttackSpeed), moveSpeed: v(rkassets.MoveSpeed),
	}
	return &c
}

func (s *scene) growthFor(index int) (*rkassets.PlayerGrowth, error) {
	if index < 0 || index >= len(classes) || s.level == nil || s.level.levelPack == "" {
		return nil, errors.New("selecciona un héroe de la v292")
	}
	if s.growth == nil {
		f, pack, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
		if err != nil {
			return nil, err
		}
		defer f.Close()
		s.growth, err = pack.ReadPlayerGrowth()
		if err != nil {
			return nil, err
		}
	}
	g := s.growth[classes[index].id]
	if g == nil {
		return nil, fmt.Errorf("faltan atributos de %s", classes[index].label)
	}
	return g, nil
}

func buildName(index int) string {
	return "atributos-" + classes[index].id + ".json"
}

func (s *scene) profile(index int, b *campaignBook) (heroProfile, error) {
	p := heroProfile{index: index}
	g, err := s.growthFor(index)
	if err != nil {
		return p, err
	}
	if b.incomplete {
		return p, errors.New("historial incompleto, revisa los archivos de las etapas")
	}
	if b.arenaError != nil {
		return p, b.arenaError
	}
	p.growth, p.credit = g, b.credits[index]
	data, err := os.ReadFile(filepath.Join(s.progressDir, buildName(index)))
	if errors.Is(err, os.ErrNotExist) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	var points []int
	if json.Unmarshal(data, &points) != nil || len(points) != len(p.points) {
		return p, fmt.Errorf("no se pudo leer %s", buildName(index))
	}
	copy(p.points[:], points)
	if !p.valid() {
		return p, errors.New("los puntos guardados no corresponden al historial de la clase")
	}
	return p, nil
}

func (s *scene) saveProfile(p heroProfile) error {
	if !p.valid() {
		return errors.New("distribución de puntos inválida")
	}
	// Recheck the receipts at confirmation. An incomplete or replaced
	// history must never cause a valid build to be silently reset.
	b := s.readCampaignHistory(totalsOnly)
	if b.arenaError != nil {
		return b.arenaError
	}
	if b.incomplete {
		return errors.New("no se pudo comprobar la experiencia de campaña")
	}
	p.credit = b.credits[p.index]
	if !p.valid() {
		return errors.New("no hay suficientes puntos para esta distribución")
	}
	data, err := json.Marshal(p.points)
	if err != nil {
		return err
	}
	return savePreference(s.progressDir, buildName(p.index), string(data))
}

func (s *profileRead) trainedHero() *playerClass {
	base := s.actor.class
	if base == nil || s.progressDir == "" {
		return base
	}
	index := s.classIndex()
	if index < 0 {
		return base
	}
	if _, err := os.Stat(filepath.Join(s.progressDir, buildName(index))); errors.Is(err, os.ErrNotExist) {
		return base
	}
	p, err := s.profile(index, s.book())
	if err != nil {
		log.Printf("Atributos de %s: %v. Se usan los valores base.", base.label, err)
		return base
	}
	return p.trained()
}

// Keep the actor's class pointer stable. Appearance, animation, tutorials,
// competitive play and the other player's scene share the unmodified class.
// Only a campaign encounter can own a copy with trained attributes.
func (s *scene) combatClass() *playerClass {
	if s.actor == nil {
		return nil
	}
	base := s.actor.class
	if s.level.inStage() && base != nil {
		if c := s.level.duel.hero; c != nil && c.id == base.id {
			if a := &s.level.supplies; a.steamUntil > s.level.missionTime() && a.boosted.id == c.id {
				return &a.boosted
			}
			return c
		}
	}
	return base
}
