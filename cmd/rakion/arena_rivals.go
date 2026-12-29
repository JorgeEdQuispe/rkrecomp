package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// The arena rules are independent of the hero's purchases and campaign
// level. Keep the three challenge presets and scale the related variants
// by their v292 level-one health and strength ratios.
type arenaRival struct {
	target practiceTarget
	tint   rl.Color
}

func arenaOpponents(targets []practiceTarget, roster []rkassets.StageSpawn) []arenaRival {
	stats := make(map[string]rkassets.CreatureAttributes, len(roster))
	for _, cell := range roster {
		stats[cell.Class] = cell.CreatureAttributes
	}
	var rivals []arenaRival
	for _, t := range targets {
		if t.foe.character {
			continue
		}
		f := &t.foe
		family := creatureFamily(f.name)
		move := "prepara un golpe"
		switch family {
		case "nak":
			f.hp, f.damage = opponents[0].hp, opponents[0].damage
			move = "prepara veneno"
		case "panzer":
			f.hp, f.damage = opponents[1].hp, opponents[1].damage
			move = "prepara una estocada"
		case "golem":
			f.hp, f.damage = opponents[2].hp, opponents[2].damage
		case "taurus":
			move = "baja los cuernos"
		case "crossbow":
			move, f.damage = "prepara dos disparos", 12
		case "longbow":
			move, f.damage = "tensa el arco", 14
		case "soulcannon":
			move, f.damage = "carga el cañón", 16
		case "icewind":
			move = "prepara hielo"
		case "dragon":
			move = "va a escupir fuego"
		case "blazer":
			move = "prepara una bola de fuego"
		}
		f.warning = cellLabel(t.id) + " " + move
		tint := rl.White
		if cell, base := stats[t.id], stats[family]; cell.Energy > 0 && base.Energy > 0 && base.Attack > 0 {
			f.hp = max(1, (f.hp*cell.Energy+base.Energy/2)/base.Energy)
			f.damage = max(1, (f.damage*cell.Attack+base.Attack/2)/base.Attack)
			tint = cell.Tint
		}
		rivals = append(rivals, arenaRival{t, tint})
	}
	return rivals
}

func (g *geometry) duelName() string {
	if r := g.singleRival; r != nil {
		return cellLabel(r.target.id)
	}
	return opponents[0].name
}

func portraitClass(class string) string {
	if class == "golem-event" {
		return "golem"
	}
	return class
}

func (g *gallery) selectRival(x, y float32) {
	o := &g.mode
	if len(o.rivals) == 0 {
		return
	}
	delta := g.arenaStepper(x+680, y+43, 282)
	o.rival = cycleIndex(o.rival, delta, len(o.rivals))
	r := o.rivals[o.rival].target
	help := "- / +"
	if prompts.row != 0 {
		help = "L3 / R3"
	}
	g.art.drawCell(portraitClass(r.id), rl.NewRectangle(x+680, y-3, 39, 39), true)
	lettering(g.body, fmt.Sprintf("Rival %02d/%02d  ·  %d HP", o.rival+1, len(o.rivals), r.foe.hp), x+729, y+9, 14, 0, bronze)
	lettering(g.body, help, x+912, y+9, 13, 0, dim)
	centered(g.body, cellLabel(r.id), x+821, y+49, 17, 0, ink)
}

// The same keys work for the rival and the size of a bot match.
func (g *gallery) arenaStepper(x, y, width float32) int {
	n := 0
	if g.button(rl.NewRectangle(x, y, 45, 33), "-", false) || menuPress(rl.KeyMinus, rl.GamepadButtonLeftThumb) || rl.IsKeyPressed(rl.KeyKpSubtract) {
		n--
	}
	if g.button(rl.NewRectangle(x+width-45, y, 45, 33), "+", false) || menuPress(rl.KeyEqual, rl.GamepadButtonRightThumb) || rl.IsKeyPressed(rl.KeyKpAdd) {
		n++
	}
	return n
}

func (d *encounter) duelLabel() string {
	return cellLabel(strings.ToLower(d.foe().name))
}
