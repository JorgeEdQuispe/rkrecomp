package rkassets

import (
	"fmt"
	"path"
	"slices"
	"strconv"
	"strings"
)

type StageSpawn struct {
	CreatureAttributes
	Name               string
	Friendly           bool
	Marked             bool
	Class              string
	Level              int
	Position           [3]float32
	Heading            float32
	Chaos              int
	Stationary         bool
	Dummy, NoDamage    bool
	AttackTarget, Room string
}

type StageCharger struct {
	ID, CP, HP int
	Position   [3]float32
}

// A switch waits for its condition. A trigger executes after its delay.
// Either can arm more switches and triggers; not every spawn waits for a kill.
type StageEvent struct {
	Action, Target string
	Delay          float32
	Next           []string
	Spawns         []StageSpawn
	Chargers       []StageCharger
	Doors          []string
	Message        string
	Duration       float32
	Position       [3]float32
	Radius         float32
	Warp           WorldTeleport
	Subjects       []string
	Required       int
	Value          string
	Controls       map[string]float32
}

type WaveStage struct {
	ID               int
	TimeAttack       bool
	Name, Map, First string
	Limit, Goal      int
	Start            [3]float32
	Heading          float32
	Starts           []BattlePoint
	Ranks            []StageRank
	Events           map[string]StageEvent
	Mode             string
	Protected        []string
	Cells            [3]StageSpawn
	Tutorial         string
}

func stageList(s string) []string {
	var names []string
	for _, item := range strings.Split(s, ",") {
		if name := strings.ToLower(strings.TrimSpace(item)); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func (p *XFS2) ReadZadro() (*WaveStage, error) { return p.ReadWaveStage(1) }

func (p *XFS2) ReadWaveStage(id int) (*WaveStage, error) {
	return p.ReadWaveStageWithTeam(id, DefaultCellTeam())
}

func (p *XFS2) ReadWaveStageWithTeam(id int, team CellTeam) (*WaveStage, error) {
	if !team.Valid() {
		return nil, fmt.Errorf("elige tres criaturas distintas del catálogo")
	}
	if id < 1 || id > 48 || id == 4 {
		return nil, fmt.Errorf("etapa no admitida: %d", id)
	}
	data, err := p.ReadFile(fmt.Sprintf("datasetup/leveldata/stage_%03d.txt", id))
	if err != nil {
		return nil, err
	}
	return p.readWaveScript(data, id, team, "")
}

func (p *XFS2) readWaveScript(data []byte, id int, team CellTeam, tutorial string) (*WaveStage, error) {
	blocks, h, ranks, err := stageBlocks(string(data))
	if err != nil {
		return nil, err
	}
	mode := strings.ReplaceAll(strings.ToLower(h["goal"]), " ", "")
	m := &WaveStage{ID: id, Mode: mode, TimeAttack: mode == "timeattack", Name: h["name"], Map: assetName(h["map"]), Ranks: ranks, Events: map[string]StageEvent{}}
	mapKey := path.Base(path.Dir(m.Map))
	m.Limit, _ = strconv.Atoi(h["time_limit"])
	m.Goal, _ = strconv.Atoi(h["goalvar"])
	if tutorial != "" {
		if err := m.setupTutorial(tutorial, h, blocks); err != nil {
			return nil, err
		}
	} else if m.Map != "levelssv/"+mapKey+"/"+mapKey+".wld" || !slices.Contains([]string{"timeattack", "survival", "guard", "butchery"}, mode) || m.Limit <= 0 || len(ranks) == 0 {
		return nil, fmt.Errorf("cabecera de etapa %d inválida", id)
	}
	if mode == "guard" {
		m.Protected = stageList(h["goalvar"])
	}
	if mode == "butchery" && m.Goal == 0 {
		m.Goal = ranks[0].Value
	}
	repairWaveBlocks(id, blocks)
	if tutorial == "" || tutorial == "stage" {
		// Several maps define unused markers for a full team even when
		// the stage header requests a solo mission.
		n := 1
		if v := h["player_max_number"]; tutorial == "" && v != "" {
			if n, err = strconv.Atoi(v); err != nil || n < 1 || n > 4 {
				return nil, fmt.Errorf("cantidad de jugadores inválida en la etapa %02d", id)
			}
		}
		for i := 1; i <= n; i++ {
			location := blocks[fmt.Sprintf("playerlocation:player_%d", i)]
			start := blocks["marker:"+strings.ToLower(location["destination"])]
			position, err := start.vector("position")
			if err != nil {
				return nil, fmt.Errorf("etapa %02d, J%d: %w", id, i, err)
			}
			angle, err := start.vector("angle")
			if err != nil {
				return nil, fmt.Errorf("etapa %02d, J%d: %w", id, i, err)
			}
			m.Starts = append(m.Starts, BattlePoint{Position: position, Heading: angle[0]})
		}
		m.Start, m.Heading = m.Starts[0].Position, m.Starts[0].Heading
	}
	creatures, err := p.creatureTable()
	if err != nil {
		return nil, err
	}
	for slot, class := range team {
		if tutorial != "" {
			break
		}
		cell, err := creatures.playerCell(class)
		if err != nil {
			return nil, err
		}
		m.Cells[slot] = cell
	}
	var starts []string
	for key, b := range blocks {
		if strings.HasPrefix(key, "switch:") && strings.EqualFold(b["condition"], "start") {
			starts = append(starts, key)
		}
	}
	slices.Sort(starts)
	if len(starts) == 0 {
		return nil, fmt.Errorf("etapa %d sin inicio", id)
	}
	m.First = starts[0]
	visiting := map[string]bool{}
	var visit func(string) error
	visit = func(key string) error {
		if visiting[key] {
			return nil // Repeating puzzles arm this event again after a delay.
		}
		if _, ok := m.Events[key]; ok {
			return nil
		}
		b := blocks[key]
		if b == nil {
			return fmt.Errorf("evento de etapa inexistente: %s", key)
		}
		visiting[key] = true
		e := StageEvent{Action: strings.ToLower(b["execution"]), Target: strings.ToLower(b["target"])}
		if strings.HasPrefix(key, "switch:") {
			e.Action = strings.ToLower(b["condition"])
		}
		if (e.Action == "entered" || e.Action == "locate") && b["number"] != "" {
			e.Required, err = strconv.Atoi(b["number"])
			if err != nil || e.Required < 1 || e.Required > 4 {
				return fmt.Errorf("cantidad de jugadores inválida en %s", key)
			}
		}
		if b["delaytime"] != "" {
			v, err := b.number("delaytime")
			if err != nil || v < 0 {
				return fmt.Errorf("demora inválida en %s", key)
			}
			e.Delay = v
		}
		switch e.Action {
		case "start", "win", "lose", "pass", "destroy", "magic on", "magic off":
		case "control check", "player check", "player npccheck", "set cell", "show indicator", "hide indicator":
			if err := m.readExercise(&e, blocks, creatures); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
		case "entered", "eliminate":
			e.Subjects = stageList(e.Target)
		case "death", "alive", "kill":
			e.Subjects = stageList(e.Target)
			e.Required = len(e.Subjects)
			if b["number"] != "" {
				e.Required, err = strconv.Atoi(b["number"])
				if err != nil || e.Required < 1 {
					return fmt.Errorf("cantidad inválida en %s", key)
				}
			}
		case "liveplayer", "timecheck":
			e.Required, err = strconv.Atoi(e.Target)
			if err != nil {
				return err
			}
		case "set npcstate", "damage check":
			subject, value, ok := strings.Cut(e.Target, "=")
			if !ok {
				return fmt.Errorf("falta asignación en %s", key)
			}
			e.Subjects = stageList(subject)
			e.Value = strings.TrimSpace(value)
		case "open door", "close door":
			e.Doors = stageList(e.Target)
			if len(e.Doors) == 0 {
				return fmt.Errorf("evento sin puertas: %s", key)
			}
		case "spawn item":
			for _, name := range stageList(e.Target) {
				item := blocks["boxitem:"+name]
				prop, value, ok := strings.Cut(item["property"], "=")
				amount, amountErr := strconv.Atoi(strings.TrimSpace(value))
				id, idErr := strconv.Atoi(item["id"])
				prop = strings.TrimSpace(prop)
				if (prop != "hp" && prop != "cp") || item["type"] != prop+" charger" || !ok || amountErr != nil || amount <= 0 || idErr != nil {
					return fmt.Errorf("objeto de etapa inválido: %s", name)
				}
				pos, err := blocks["marker:"+strings.ToLower(item["destination"])].vector("position")
				if err != nil {
					return err
				}
				charger := StageCharger{ID: id, Position: pos}
				if prop == "hp" {
					charger.HP = amount
				} else {
					charger.CP = amount
				}
				e.Chargers = append(e.Chargers, charger)
			}
		case "warp", "remove warp":
			w := blocks["warpspawn:"+e.Target]
			dest := blocks["marker:"+strings.ToLower(w["destination"])]
			e.Warp.Origin, err = blocks["marker:"+strings.ToLower(w["source"])].vector("position")
			if err != nil {
				return err
			}
			e.Warp.Destination, err = dest.vector("position")
			if err != nil {
				return err
			}
			angle, err := dest.vector("angle")
			if err != nil {
				return err
			}
			e.Warp.Width, e.Warp.Height, e.Warp.Heading = 2, 3, angle[0]
		case "locate":
			marker := blocks["marker:"+e.Target]
			e.Position, err = marker.vector("position")
			if err != nil {
				return err
			}
			e.Radius, err = marker.number("range")
			if err != nil || e.Radius <= 0 {
				return fmt.Errorf("radio inválido en %s", key)
			}
		case "show popupmsg":
			msg := blocks["popupmessage:"+e.Target]
			e.Message = strings.ReplaceAll(msg["message"], "|", "\n")
			e.Duration, err = msg.number("duration")
			if err != nil {
				return fmt.Errorf("%s (%s): %w", key, e.Target, err)
			}
		case "spawn npc":
			for _, id := range stageList(e.Target) {
				group := blocks["npcspawn:"+id]
				level, err := strconv.Atoi(group["level"])
				if err != nil || level < 1 {
					return fmt.Errorf("grupo inválido: %s", id)
				}
				names, locations := stageList(group["npcname"]), stageList(group["destination"])
				if m.ID == 38 && len(locations) == 1 && len(names) == 2 {
					locations = append(locations, locations[0])
				}
				if len(names) != len(locations) {
					return fmt.Errorf("destinos y nombres distintos: %s", id)
				}
				for i, dest := range locations {
					marker := blocks["marker:"+dest]
					// v292 splits the heading 270 in this marker only.
					if mapKey == "stagea" && dest == "room2_m4" && marker["angle"] == "27 0,0.0,0.0" {
						marker["angle"] = "270,0,0"
					}
					// The same temple marker table uses a dot between Y and Z.
					if mapKey == "stagea" && dest == "room3_m19" && marker["position"] == "67.18,-0.56.49.62" {
						marker["position"] = "67.18,-0.56,49.62"
					}
					pos, err := marker.vector("position")
					if err != nil {
						return fmt.Errorf("marcador %s: %w", dest, err)
					}
					angle, err := marker.vector("angle")
					if err != nil {
						return err
					}
					chaos, _ := strconv.Atoi(group["chaos"])
					room, _, _ := strings.Cut(dest, "_")
					flags := strings.ToLower(group["varset"])
					class := strings.ToLower(group["class"])
					attributes, err := creatures.attributes(class, level)
					if err != nil {
						return err
					}
					e.Spawns = append(e.Spawns, StageSpawn{
						Name: names[i], Class: class, Level: level, CreatureAttributes: attributes,
						Position: pos, Heading: angle[0], Room: room, Chaos: chaos,
						Friendly: strings.Contains(flags, "friendly"), Marked: strings.Contains(flags, "marked"),
						Stationary: strings.Contains(flags, "no move"), AttackTarget: strings.ToLower(group["target"]),
						Dummy:    tutorial != "" && strings.Contains(flags, "dummy"),
						NoDamage: tutorial != "" && strings.Contains(flags, "no damage"),
					})
				}
			}
			if len(e.Spawns) == 0 {
				return fmt.Errorf("oleada vacía: %s", key)
			}
		default:
			return fmt.Errorf("evento no admitido: %s", e.Action)
		}
		for _, kind := range []string{"switch", "trigger"} {
			for _, id := range stageList(b["link"+kind]) {
				next := kind + ":" + id
				// Stage 008's start references a missing switch alongside
				// Msg_1. The latter contains the complete playable branch.
				if blocks[next] == nil && danglingWaveLink(m.ID, next) {
					continue
				}
				if err := visit(next); err != nil {
					return err
				}
				e.Next = append(e.Next, next)
			}
		}
		delete(visiting, key)
		m.Events[key] = e
		return nil
	}
	for _, key := range starts {
		if err := visit(key); err != nil {
			return nil, err
		}
	}
	if len(starts) > 1 {
		m.First = "trigger:stage-start"
		m.Events[m.First] = StageEvent{Action: "pass", Next: starts}
	}
	return m, nil
}

// These links have no definition in the shipped v292 scripts. Other
// missing links remain errors; their sibling branches still execute.
func danglingWaveLink(id int, key string) bool {
	switch id {
	case 8, 17, 20:
		return key == "switch:room1_s15"
	case 15:
		return key == "switch:sroom2_enter"
	case 23, 42:
		return key == "trigger:room1_t1"
	case 26:
		return key == "switch:room6-enter"
	case 46:
		return key == "trigger:room2_kt5"
	}
	return false
}

func repairWaveBlocks(id int, b map[string]stageBlock) {
	switch id {
	case 18:
		// The entry switch starts the empty-room check before the first
		// of four delayed pairs of mages exists. Arm the same check when
		// the eighth mage spawns, as the opening mission notice requires.
		entry, last := b["switch:room1_s1"], b["trigger:tower4"]
		if entry != nil && last != nil && strings.EqualFold(entry["linkswitch"], "room1_check") && last["linkswitch"] == "" {
			last["linkswitch"] = entry["linkswitch"]
			delete(entry, "linkswitch")
		}
	case 20:
		for _, stair := range []string{"stair01", "stair02", "stair03"} {
			b["trigger:"+stair+"_off"] = stageBlock{"execution": "close door", "target": stair}
		}
	case 25:
		b["trigger:room3_mson1"] = stageBlock{"execution": "magic on", "target": "magic square"}
	case 27:
		// The win trigger references an absent optional popup.
		delete(b["trigger:win"], "linktrigger")
	case 28:
		// The original tests the deaths of the *next* wave, which can
		// only spawn after this check. Wait for the two current groups.
		if gate := b["switch:room3_s3"]; gate != nil {
			gate["target"] = b["npcspawn:room3_ns3"]["npcname"] + "," + b["npcspawn:room3_ns4"]["npcname"]
		}
	case 29:
		// The closing bracket precedes the third destination.
		for _, room := range []string{"room2", "room3"} {
			if g := b["npcspawn:"+room+"_ns5"]; g != nil {
				g["destination"] += ", " + room + "_enemy10"
			}
		}
	case 33:
		for _, name := range []string{"msg_16", "msg_17"} {
			if b["popupmessage:"+name] != nil {
				b["trigger:"+name] = stageBlock{"execution": "show popupmsg", "target": name}
			}
		}
	case 35, 40:
		// v292 omits the leading bracket before these two markers.
		if g := b["npcspawn:room1_ns5"]; g != nil {
			g["destination"] = "room1_m15,room1_m16"
		}
		// Fill gaps in the otherwise sequential gatekeeper/minion pairs.
		for _, i := range []int{3, 7, 11} {
			b[fmt.Sprintf("trigger:room5_kt%d", i)] = stageBlock{"execution": "kill", "delaytime": "1", "target": fmt.Sprintf("room5_npc%d", i+4), "linkswitch": "room5_s2", "linktrigger": "Msg_2"}
		}
		b["trigger:room6_kt3"] = stageBlock{"execution": "kill", "delaytime": "1", "target": "room6_npc15", "linkswitch": "room6_s2", "linktrigger": "Msg_2"}
	}
}
