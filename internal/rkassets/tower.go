package rkassets

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Cozy Tower (stage 004) uses a linear chain of locate -> spawn -> eliminate
// switches. Other stages use different conditions; don't infer their rules.
type TowerRoom struct {
	Doors              []string
	Gate, Enemy        [3]float32
	Radius, SpawnDelay float32
	Level              int
}
type StageRank struct {
	Class            string
	Value, Gold, Exp int
}
type Tower struct {
	Name, Map string
	Start     [3]float32
	Heading   float32
	Limit     int
	Rooms     []TowerRoom
	Ranks     []StageRank
}

type stageBlock map[string]string

func (b stageBlock) number(key string) (float32, error) {
	n, err := strconv.ParseFloat(b[key], 32)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, fmt.Errorf("valor de etapa inválido: %s", key)
	}
	return float32(n), nil
}
func (b stageBlock) vector(key string) (v [3]float32, err error) {
	parts := strings.Split(b[key], ",")
	if len(parts) != 3 {
		return v, fmt.Errorf("marcador sin %s", key)
	}
	for i, part := range parts {
		f, e := strconv.ParseFloat(strings.TrimSpace(part), 32)
		if e != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return v, fmt.Errorf("coordenada inválida: %s", part)
		}
		v[i] = float32(f)
	}
	return v, nil
}

func parseRank(line string) (StageRank, error) {
	values := map[string]string{}
	for _, field := range strings.Split(line, "|") {
		key, value, _ := strings.Cut(field, "=")
		values[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	r := StageRank{Class: values["class"]}
	for key, dest := range map[string]*int{"value": &r.Value, "gold": &r.Gold, "exp": &r.Exp} {
		n, err := strconv.Atoi(values[key])
		if err != nil || n < 0 {
			return r, fmt.Errorf("rango inválido: %s", line)
		}
		*dest = n
	}
	return r, nil
}

func (p *XFS2) ReadCozyTower() (*Tower, error) {
	data, err := p.ReadFile("datasetup/leveldata/stage_004.txt")
	if err != nil {
		return nil, err
	}
	return parseTower(string(data))
}

func stageBlocks(text string) (map[string]stageBlock, stageBlock, []StageRank, error) {
	blocks := map[string]stageBlock{}
	var header stageBlock
	var ranks []StageRank
	var block stageBlock
	var kind string
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		line, _, _ := strings.Cut(lines[i], "//")
		line = strings.TrimSpace(line)
		switch line {
		case "{":
			block = stageBlock{}
			kind = ""
			continue
		case "}":
			key := kind + ":" + strings.ToLower(block["name"])
			// The first room1_m8 in stage 007 belongs to the referenced
			// room. In 008 only the first Msg_1 links the opening wave.
			if blocks[key] == nil {
				blocks[key] = block
			}
			if kind == "stage" {
				header = block
			}
			block = nil
			continue
		}
		if block == nil || line == "" {
			continue
		}
		if kind == "" {
			var header string
			header, line, _ = strings.Cut(line, ":")
			kind = strings.ToLower(strings.TrimSpace(header))
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		value = strings.TrimSpace(value)
		value, ok = strings.CutPrefix(value, "[")
		if !ok {
			continue
		}
		for !strings.Contains(value, "]") {
			i++
			if i == len(lines) {
				return nil, nil, nil, fmt.Errorf("campo %s sin cierre", key)
			}
			next, _, _ := strings.Cut(lines[i], "//")
			next = strings.TrimSpace(next)
			if next == "}" || next == "{" {
				return nil, nil, nil, fmt.Errorf("campo %s sin cierre", key)
			}
			value += " " + next
		}
		value, _, _ = strings.Cut(value, "]")
		value = strings.TrimSpace(value)
		block[key] = value
		if kind == "stage" && key == "rankvar" {
			r, err := parseRank(value)
			if err != nil {
				return nil, nil, nil, err
			}
			ranks = append(ranks, r)
		}
	}
	return blocks, header, ranks, nil
}

func parseTower(text string) (*Tower, error) {
	blocks, header, ranks, err := stageBlocks(text)
	if err != nil {
		return nil, err
	}
	limit, _ := strconv.Atoi(header["time_limit"])
	stage := &Tower{Name: header["name"], Map: assetName(header["map"]), Limit: limit, Ranks: ranks}
	if stage.Map != "levelssv/staged/staged.wld" || stage.Limit <= 0 || len(stage.Ranks) == 0 {
		return nil, errors.New("cabecera de Cozy Tower inválida")
	}
	marker := func(name string) stageBlock { return blocks["marker:"+strings.ToLower(name)] }
	start := marker(blocks["playerlocation:player_1"]["destination"])
	stage.Start, err = start.vector("position")
	if err != nil {
		return nil, err
	}
	angle, err := start.vector("angle")
	if err != nil {
		return nil, err
	}
	stage.Heading = angle[0]
	var gateName string
	for key, b := range blocks {
		if strings.HasPrefix(key, "switch:") && b["condition"] == "start" {
			gateName = b["linkswitch"]
			break
		}
	}
	for gateName != "" {
		gate := blocks["switch:"+strings.ToLower(gateName)]
		if gate["condition"] != "locate" || len(stage.Rooms) >= 32 {
			return nil, errors.New("cadena de salas no admitida")
		}
		location := marker(gate["target"])
		var room TowerRoom
		room.Gate, err = location.vector("position")
		if err != nil {
			return nil, err
		}
		room.Radius, err = location.number("range")
		if err != nil || room.Radius <= 0 {
			return nil, errors.New("radio de puerta inválido")
		}
		var spawn stageBlock
		for _, link := range strings.Split(gate["linktrigger"], ",") {
			b := blocks["trigger:"+strings.ToLower(strings.TrimSpace(link))]
			if b["execution"] == "spawn npc" {
				spawn = b
			}
			if b["execution"] == "open door" {
				for _, door := range strings.Split(b["target"], ",") {
					room.Doors = append(room.Doors, strings.ToLower(strings.TrimSpace(door)))
				}
			}
		}
		room.SpawnDelay, err = spawn.number("delaytime")
		if err != nil {
			return nil, err
		}
		npc := blocks["npcspawn:"+strings.ToLower(spawn["target"])]
		if !strings.EqualFold(npc["class"], "blazer") {
			return nil, errors.New("rival de torre no admitido")
		}
		room.Level, err = strconv.Atoi(npc["level"])
		if err != nil {
			return nil, err
		}
		room.Enemy, err = marker(npc["destination"]).vector("position")
		if err != nil {
			return nil, err
		}
		eliminate := blocks["switch:"+strings.ToLower(spawn["linkswitch"])]
		if eliminate["condition"] != "eliminate" {
			return nil, errors.New("falta condición de victoria de sala")
		}
		stage.Rooms = append(stage.Rooms, room)
		gateName = eliminate["linkswitch"]
		if gateName == "" && eliminate["linktrigger"] != "win" {
			return nil, errors.New("falta final de etapa")
		}
	}
	if len(stage.Rooms) == 0 {
		return nil, errors.New("Cozy Tower sin salas")
	}
	return stage, nil
}
