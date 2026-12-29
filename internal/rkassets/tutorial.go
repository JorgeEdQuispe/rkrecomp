package rkassets

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

var tutorialKeys = [...]string{"swordman", "archer", "blacksmith", "mage", "ninja", "stage"}

// ReadTutorial shares the campaign event reader, including the WLD doors,
// markers, spawns and creature tables. Each class script has a distinct
// exercise sequence. The sixth tutorial uses the Temple's timed rules.
func (p *XFS2) ReadTutorial(class string) (*WaveStage, error) {
	if class == "battlebow" {
		class = "archer"
	}
	for index, key := range tutorialKeys {
		if class != key {
			continue
		}
		data, err := p.ReadFile("datasetup/leveldata/tutorial_" + key + ".txt")
		if err != nil {
			return nil, err
		}
		return p.readWaveScript(data, 250+index, CellTeam{}, key)
	}
	return nil, fmt.Errorf("tutorial desconocido: %s", class)
}

func (m *WaveStage) setupTutorial(key string, h stageBlock, blocks map[string]stageBlock) error {
	world, goal := "stagee", "tutorial"
	if key == "stage" {
		world, goal = "stagea", "timeattack"
	}
	if m.Mode != goal || m.Map != "levelssv/"+world+"/"+world+".wld" ||
		strings.ToLower(h["type"]) != "tutorial" || h["mapid"] != strconv.Itoa(m.ID) || m.Limit < 1 || m.Limit > 3600 {
		return fmt.Errorf("cabecera de tutorial inválida: %s", key)
	}
	m.Tutorial = key
	// The practice scripts contain placeholder rank rows. Neither tutorial
	// completion nor a failed attempt should write a campaign reward.
	m.Ranks = nil
	if key == "stage" {
		return nil
	}
	// There is a single PlayerMarker in StageE and no PlayerLocation in
	// the text. The loader will use that marker, facing the first beacon.
	m.Heading = -90
	// All five scripts name an absent optional message beside the three
	// door triggers. Keep the working branches and use the HUD guidance.
	if blocks["trigger:tut_msg_640"] == nil {
		blocks["trigger:tut_msg_640"] = stageBlock{"execution": "pass"}
	}
	// The last hint for the reinforcement wave has a trigger but no
	// matching popup. Its actual goal comes from the elimination switch.
	if b := blocks["trigger:tut_msg_t80"]; b != nil && strings.EqualFold(b["target"], "tut_msg_t90") && blocks["popupmessage:tut_msg_t90"] == nil {
		b["execution"] = "pass"
	}
	// The English build starts the second wave on a message timer and
	// leaves the actual Taurus check disconnected. Attach that check to
	// the loan so the player can learn the summon before the wave starts.
	if b := blocks["trigger:tut_msg_t30"]; b != nil && blocks["switch:cell1_use_check"] != nil && blocks["trigger:cell1_taurus"] != nil {
		b["linktrigger"] = "tut_msg_t50,cell1_taurus"
		blocks["trigger:cell1_taurus"]["linkswitch"] = "cell1_use_check"
	}
	return nil
}

func (m *WaveStage) readExercise(e *StageEvent, blocks map[string]stageBlock, creatures creatureTable) error {
	if m.Tutorial == "" {
		if e.Action == "control check" {
			return nil
		}
		return fmt.Errorf("acción fuera del tutorial: %s", e.Action)
	}
	switch e.Action {
	case "control check":
		e.Controls = make(map[string]float32)
		for _, part := range stageList(e.Target) {
			key, text, ok := strings.Cut(part, "=")
			key = strings.TrimSpace(key)
			v, err := strconv.ParseFloat(strings.TrimSpace(text), 32)
			if !ok || err != nil || math.IsNaN(v) || v <= 0 || v > 360 {
				return fmt.Errorf("valor de control inválido: %s", part)
			}
			switch key {
			case "turn left", "turn right", "turn up", "turn down", "zoom in", "zoom out", "move left", "move right", "move forward", "move backward", "jump":
				e.Controls[key] = float32(v)
			default:
				return fmt.Errorf("control desconocido: %s", key)
			}
		}
		if len(e.Controls) == 0 {
			return fmt.Errorf("faltan controles")
		}
	case "show indicator", "hide indicator":
		indicator := blocks["indicator:"+e.Target]
		v, err := blocks["marker:"+strings.ToLower(indicator["destination"])].vector("position")
		if err != nil {
			return err
		}
		e.Position = v
	case "player check":
		switch e.Target {
		case "struck_guard", "guard_moveforward", "changeto_weapon02":
		default:
			return fmt.Errorf("acción de jugador desconocida: %s", e.Target)
		}
	case "player npccheck":
		compact := strings.Join(strings.Fields(e.Target), "")
		if compact != "create=<slot=0,class=npctaurus>" {
			return fmt.Errorf("invocación desconocida: %s", e.Target)
		}
	case "set cell":
		values := stageBlock{}
		for _, field := range stageList(e.Target) {
			k, v, _ := strings.Cut(field, "=")
			values[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
		slot, err := strconv.Atoi(values["slot"])
		level, levelErr := strconv.Atoi(values["level"])
		if err != nil || levelErr != nil || slot < 0 || slot >= len(m.Cells) || level < 1 || level > creatureLevels {
			return fmt.Errorf("criatura de tutorial inválida: %s", e.Target)
		}
		e.Required = slot + 1
		e.Value = values["class"]
		if e.Value == "none" {
			return nil
		}
		if e.Value != "taurus" {
			return fmt.Errorf("criatura de tutorial desconocida: %s", e.Value)
		}
		stats, err := creatures.attributes(e.Value, level)
		if err != nil {
			return err
		}
		m.Cells[slot] = StageSpawn{Class: e.Value, Level: level, Friendly: true, CreatureAttributes: stats}
	}
	return nil
}
