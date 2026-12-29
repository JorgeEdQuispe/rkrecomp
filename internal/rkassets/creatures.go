package rkassets

import (
	"encoding/binary"
	"fmt"
	"image/color"
	"slices"
	"strings"
)

// The January 2008 table has one record per ECL in CreatureList, in file
// order. Each field is an array indexed by level (1..99), not an array of
// level records. The file also contains data after the listed creatures.
const CellLevelCap = 99
const creatureLevels = CellLevelCap
const creatureRecordSize = 82 * creatureLevels

type creatureTable map[string][]byte

// CellType links a campaign class to its creature table row, local model
// and portrait. The portable item number is 8000 + Portrait. Some aliases
// share one model with a tint, while the black variants have their own mesh.
type CellType struct {
	Class, Name   string
	Portrait      int
	record, model string
}

func (c CellType) Model() string {
	return "modelssv/npc/" + c.model + ".smc"
}

// Keep the original seven choices in their previous navigation order.
var cellTypes = [...]CellType{
	{"nak", "Nak", 0, "nak", "nak/nak"},
	{"panzer", "Panzer", 1, "panzer", "panzer/panzer"},
	{"crossbow", "Crossbow", 2, "crossbow", "crossbow/crossbow"},
	{"blazer", "Blazer", 3, "blazer", "blazer/blazer"},
	{"golem", "Golem", 4, "golem", "golem/golem"},
	{"taurus", "Taurus", 7, "taurus", "taurus/taurus"},
	{"dragon", "Dragon", 9, "dragon", "dragon/dragon"},
	{"soulcannon", "SoulCannon", 5, "soulcannon", "soulcannon/soulcannon"},
	{"longbow", "Longbow", 6, "longbow", "longbow/longbow"},
	{"icewind", "IceWind", 8, "icewind", "icewind/icewind"},
	{"bloodnak", "BloodNak", 13, "nak3", "nak/nak"},
	{"assultpanzer", "AssaultPanzer", 16, "panzer3", "panzer/panzer"},
	{"skyblazer", "SkyBlazer", 22, "blazer3", "blazer/blazer"},
	{"irongolem", "IronGolem", 25, "golem3", "golem/golem"},
	{"blackpanzer", "BlackPanzer", 15, "panzer2", "blackpanzer/panzer"},
	{"blackcrossbow", "BlackCrossbow", 18, "crossbow2", "blackcrossbow/crossbow"},
	{"blackblazer", "BlackBlazer", 21, "blazer2", "blackblazer/blazer"},
	{"blacktaurus", "BlackTaurus", 33, "taurus2", "blacktaurus/taurus"},
}

func CellTypes() []CellType { return slices.Clone(cellTypes[:]) }

func LookupCell(class string) (CellType, bool) {
	for _, kind := range cellTypes {
		if kind.Class == class {
			return kind, true
		}
	}
	return CellType{}, false
}

type CellTeam [3]string

func DefaultCellTeam() CellTeam { return CellTeam{"nak", "panzer", "crossbow"} }

func (team CellTeam) Valid() bool {
	for i, class := range team {
		if _, ok := LookupCell(class); !ok || slices.Contains(team[:i], class) {
			return false
		}
	}
	return true
}

func (table creatureTable) playerCell(class string) (StageSpawn, error) {
	stats, err := table.attributes(class, 1)
	return StageSpawn{Class: class, Level: 1, Friendly: true, CreatureAttributes: stats}, err
}

func (p *XFS2) ReadCellRoster() ([]StageSpawn, error) {
	table, err := p.creatureTable()
	if err != nil {
		return nil, err
	}
	var roster []StageSpawn
	for _, kind := range cellTypes {
		cell, err := table.playerCell(kind.Class)
		if err != nil {
			return nil, err
		}
		roster = append(roster, cell)
	}
	return roster, nil
}

// The second column of creatures.dat stores cumulative cell experience.
// Entry 1 unlocks level 2. There is no level 100 to unlock at the last row.
type CellGrowth struct {
	Class      string
	Thresholds [CellLevelCap - 1]int
	Stats      [CellLevelCap]CreatureAttributes
}

func (g *CellGrowth) Level(exp int) int {
	for i, threshold := range g.Thresholds {
		if exp < threshold {
			return i + 1
		}
	}
	return CellLevelCap
}

func (p *XFS2) ReadCellGrowth() ([]CellGrowth, error) {
	table, err := p.creatureTable()
	if err != nil {
		return nil, err
	}
	all := make([]CellGrowth, len(cellTypes))
	for i, kind := range cellTypes {
		class := kind.Class
		g := &all[i]
		g.Class = class
		for level := 1; level <= CellLevelCap; level++ {
			stats, err := table.attributes(class, level)
			if err != nil {
				return nil, err
			}
			if stats.Attack <= 0 || stats.Energy <= 0 || stats.SummonCP <= 0 {
				return nil, fmt.Errorf("atributos inválidos de %s en el nivel %d", class, level)
			}
			g.Stats[level-1] = stats
			if level < CellLevelCap {
				at := 4 * (CellLevelCap + level - 1)
				xp := int(binary.LittleEndian.Uint32(table[kind.record][at:]))
				if xp <= 0 || level > 1 && xp <= g.Thresholds[level-2] {
					return nil, fmt.Errorf("experiencia inválida de %s en el nivel %d", class, level)
				}
				g.Thresholds[level-1] = xp
			}
		}
	}
	return all, nil
}

func (p *XFS2) creatureTable() (creatureTable, error) {
	list, err := p.ReadFile("datasetup/creaturelist.txt")
	if err != nil {
		return nil, err
	}
	data, err := p.ReadFile("datasetup/creatures.dat")
	if err != nil {
		return nil, err
	}
	table := creatureTable{}
	for _, line := range strings.Split(string(list), "\n") {
		line, _, _ = strings.Cut(line, "//")
		line = assetName(strings.TrimSpace(line))
		if line == "" {
			continue
		}
		name, ok := strings.CutPrefix(line, "classes/npc")
		name, ext := strings.CutSuffix(name, ".ecl")
		if !ok || !ext || name == "" || table[name] != nil || len(data) < creatureRecordSize {
			return nil, fmt.Errorf("registro de criatura v292 inválido: %q", line)
		}
		table[name], data = data[:creatureRecordSize], data[creatureRecordSize:]
	}
	return table, nil
}

type CreatureAttributes struct {
	Energy   int
	Attack   int
	DefeatCP int // v292 column directly before summon cost, 1/20 at each level
	SummonCP int
	Tint     color.RGBA
}

func (table creatureTable) attributes(class string, level int) (CreatureAttributes, error) {
	record := class
	if kind, ok := LookupCell(class); ok {
		record = kind.record
	}
	row := table[record]
	if len(row) != creatureRecordSize || level < 1 || level > creatureLevels {
		return CreatureAttributes{}, fmt.Errorf("criatura v292 desconocida: %s, nivel %d", class, level)
	}
	i := level - 1
	c := row[4*i : 4*i+4] // little-endian packed 0xRRGGBBAA
	energy := binary.LittleEndian.Uint16(row[12*creatureLevels+2*i:])
	power := row[8*creatureLevels:]
	return CreatureAttributes{
		Energy: int(energy), Attack: int(binary.LittleEndian.Uint16(power[2*i:])),
		DefeatCP: int(binary.LittleEndian.Uint16(row[58*creatureLevels+2*i:])),
		SummonCP: int(binary.LittleEndian.Uint16(row[60*creatureLevels+2*i:])),
		Tint:     color.RGBA{R: c[3], G: c[2], B: c[1], A: c[0]},
	}, nil
}
