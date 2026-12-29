package rkassets

import (
	"bytes"
	"fmt"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
)

// The list is authoritative. A DEATH marker can exist even in a world
// whose definition does not enable individual deathmatch.
type BattleMap struct {
	ID, Limit, Minimum, Maximum int
	Name, World                 string
	Modes                       []string
}

func (p *XFS2) ReadBattles() (map[string]BattleMap, error) {
	list, err := p.ReadFile("datasetup/leveldata/levellist.txt")
	if err != nil {
		return nil, err
	}
	battles := map[string]BattleMap{}
	seen := map[int]bool{}
	for _, line := range strings.Split(string(list), "\n") {
		name := assetName(strings.TrimSpace(line))
		if !strings.HasPrefix(name, "datasetup/leveldata/battle_") {
			continue
		}
		text, err := p.ReadFile(name)
		if err != nil {
			return nil, err
		}
		b, err := parseBattleMap(string(text))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		key := path.Base(path.Dir(b.World))
		if seen[b.ID] || battles[key].ID != 0 {
			return nil, fmt.Errorf("arena repetida: %s", name)
		}
		seen[b.ID] = true
		battles[key] = b
	}
	return battles, nil
}

func parseBattleMap(text string) (BattleMap, error) {
	_, h, _, err := stageBlocks(text)
	if err != nil {
		return BattleMap{}, err
	}
	b := BattleMap{Name: h["name"], World: assetName(h["map"])}
	b.ID, _ = strconv.Atoi(h["mapid"])
	b.Limit, _ = strconv.Atoi(h["time_limit"])
	b.Minimum, _ = strconv.Atoi(h["player_min_number"])
	b.Maximum, _ = strconv.Atoi(h["player_max_number"])
	world := path.Base(path.Dir(b.World))
	if !strings.EqualFold(h["type"], "battle") || b.Name == "" || b.ID < 200 || b.ID > 255 || b.Minimum < 2 || b.Maximum < b.Minimum || b.Maximum > 20 || b.Limit < 1 || b.Limit > 86400 || b.World != "levelssv/"+world+"/"+world+".wld" {
		return BattleMap{}, fmt.Errorf("definición de batalla inválida")
	}
	for _, mode := range stageList(h["usablemode"]) {
		switch mode {
		case "golem", "teamdeath", "deathmatch", "boss":
			if !slices.Contains(b.Modes, mode) {
				b.Modes = append(b.Modes, mode)
			}
		}
	}
	if len(b.Modes) == 0 {
		return BattleMap{}, fmt.Errorf("arena sin modalidades reconocidas")
	}
	return b, nil
}

type BattlePoint struct {
	Position [3]float32
	Heading  float32
}

// PlayerMarker's signed heading is independent of the team's colour.
// MapNPC 11 places the gold golem. The masters are PlayerMarkers.
type BattleSites struct {
	Gravity                     *GravityField
	Blue, Red, Solo             []BattlePoint
	BlueMaster, RedMaster, Gold *BattlePoint
}

func (b *BattleSites) add(name string, record []byte, point BattlePoint) {
	i := bytes.LastIndex(record, []byte("PRPS"))
	if i < 0 {
		return
	}
	props := record[i+4:]
	if name == "classes/mapnpc.ecl" {
		if kind, ok := markerProperty(props, [4]byte{1, 1, 116, 4}); ok && kind == 11 {
			b.Gold = &point
		}
		return
	}
	c := cursor{data: props}
	c.count(256)
	if !bytes.Equal(c.take(4), []byte{5, 1, 148, 1}) {
		return
	}
	label := strings.ToUpper(strings.TrimSpace(c.text()))
	if c.err != nil {
		return
	}
	switch label {
	case "BLUE":
		b.Blue = append(b.Blue, point)
	case "RED":
		b.Red = append(b.Red, point)
	case "DEATH":
		b.Solo = append(b.Solo, point)
	case "BLUE MASTER_GOLEM":
		b.BlueMaster = &point
	case "RED MASTER_GOLEM":
		b.RedMaster = &point
	}
}

// Gravity has a single axis-aligned GravityMarker below the central bridge.
type GravityField struct {
	Center, Size [3]float32
	Scale        float32
}

func readGravityField(record []byte, pos [3]float32) *GravityField {
	i := bytes.LastIndex(record, []byte("PRPS"))
	if i < 0 {
		return nil
	}
	props := record[i+4:]
	raw, ok := markerProperty(props, [4]byte{3, 2, 212, 0})
	g := &GravityField{Center: pos, Scale: math.Float32frombits(raw)}
	if !ok || !(g.Scale > 0 && g.Scale < 1) {
		return nil
	}
	for k := range g.Size {
		raw, ok := markerProperty(props, [4]byte{6, 3 + byte(k), 212, 0})
		d := math.Float32frombits(raw)
		if !ok || !(d > 0 && d <= 1024) {
			return nil
		}
		g.Size[k] = d
	}
	return g
}
