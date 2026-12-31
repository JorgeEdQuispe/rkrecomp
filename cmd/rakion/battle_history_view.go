package main

import (
	"fmt"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	historyHeroes = iota
	historyModes
	historyMaps
	historyRounds
	historyRows = 5
)

var historyTabs = [...]string{"Clases", "Modalidades", "Mapas", "Rondas"}

type arenaHistoryView struct {
	tab, page int
}

func (v *arenaHistoryView) selectTab(tab int) {
	if tab != v.tab {
		v.tab, v.page = tab, 0
	}
}

func (v arenaHistoryView) count(h *battleHistory) int {
	switch v.tab {
	case historyHeroes:
		return len(h.classes)
	case historyModes:
		return len(h.modes)
	case historyMaps:
		return len(h.maps)
	}
	return len(h.recent)
}

func (v arenaHistoryView) row(h *battleHistory, i int) (label, note string, t battleTotals) {
	switch v.tab {
	case historyHeroes:
		label, t = classes[i].label, h.classes[i]
	case historyModes:
		label, t = battleChoices[i].label, h.modes[i]
	case historyMaps:
		label, t = arenas[i], h.maps[i]
	case historyRounds:
		r := h.recent[i]
		t.add(r)
		label = r.Arena
		for j, c := range classes {
			if r.Class == c.id {
				label += "    ·    " + classes[j].label
				break
			}
		}
		note = fmt.Sprintf("%s   ·   %s   %d/%d", r.At.Local().Format("02/01 15:04"), battleLabel(r.Mode), r.Round, r.Total)
	}
	return
}

func historyTime(seconds float64) string {
	s := int(seconds + .5)
	return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
}

func (t battleTotals) assistText() string {
	if t.assistRounds == 0 {
		return "-"
	}
	value := strconv.Itoa(t.assists)
	if t.assistRounds < t.rounds {
		return value + "*"
	}
	return value
}

func (g *gallery) arenaHistory() (back bool) {
	v, h := &g.mode.history, &g.overview.arena
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		v.selectTab(cycleIndex(v.tab, -1, len(historyTabs)))
	}
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		v.selectTab(cycleIndex(v.tab, 1, len(historyTabs)))
	}
	g.sizedFrame(994, 640, nil, func() {
		rl.DrawRectangle(0, 0, int32(g.width)+1, int32(g.height)+1, rl.Fade(iron, .9))
		g.chrome("ARENA LIBRE", "RESULTADOS LOCALES   /   V.292")
		const width = 936
		x, y := g.width/2-width/2, g.height/2-254
		lettering(g.display, "Historial de arena", x-1, y-5, 36, 0, ink)
		if g.overview.arenaError != nil {
			lettering(g.body, "No se pudo leer el historial completo.", x, y+76, 19, 0, gold)
			lettering(g.body, fittedLabel(g.body, g.overview.arenaError.Error(), width, 16), x, y+114, 16, 0, ink)
		} else {
			t := h.total
			rightText(g.body, fmt.Sprintf("%d oro    /    %d EXP    /    %s", t.Gold, t.Exp, historyTime(t.seconds)), x+width, y+8, 18, .3, gold)
			summary := fmt.Sprintf("Rondas  %d   ·   Victorias  %d   ·   Derrotas  %d   ·   Empates  %d   ·   Bajas  %d   ·   Asist.  %s   ·   Criaturas derrotadas  %d",
				t.rounds, t.wins, t.rounds-t.wins-t.ties, t.ties, t.kills, t.assistText(), t.defeats)
			if t.rounds == 0 {
				summary = "Termina una batalla contra la IA para registrar tu primera ronda."
			} else if t.assistRounds < t.rounds {
				lettering(g.body, "Asistencias     -  Sin registro     *  Total parcial", x+182, g.height-42, 15, 0, ink)
			}
			lettering(g.body, fittedLabel(g.body, summary, width, 17), x, y+52, 17, 0, ink)
			for i, title := range historyTabs {
				if g.button(rl.NewRectangle(x+float32(i)*185, y+99, 172, 37), title, i == v.tab) {
					v.selectTab(i)
				}
			}
			horizontalPrompt.draw(x+786, y+103, 28, ink)
			lettering(g.body, "Categoría", x+824, y+109, 15, 0, ink)
			n := v.count(h)
			pages := max(1, (n+historyRows-1)/historyRows)
			wheel := rl.GetMouseWheelMove()
			if pages > 1 {
				left, right := "Re Pág", "Av Pág"
				if prompts.row != 0 {
					left, right = "L1", "R1"
				}
				if g.button(rl.NewRectangle(x+647, g.height-52, 95, 36), left, false) || menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1) || wheel > 0 {
					v.page = cycleIndex(v.page, -1, pages)
				}
				if g.button(rl.NewRectangle(x+841, g.height-52, 95, 36), right, false) || menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1) || wheel < 0 {
					v.page = cycleIndex(v.page, 1, pages)
				}
				centered(g.body, fmt.Sprintf("%d / %d", v.page+1, pages), x+792, g.height-43, 16, 0, ink)
			}
			columns := [...]float32{364, 442, 510, 591, 660, 742, 828, 910}
			titles := [...]string{"RONDAS", "VICT.", "BAJAS", "MUERTES", "ASIST.", "DAÑO", "ORO", "EXP"}
			if v.tab == historyRounds {
				titles[0] = "RESULTADO"
				titles[1] = "TIEMPO"
			}
			lettering(g.body, strings.ToUpper(historyTabs[v.tab]), x+14, y+166, 13, .65, bronze)
			for i, title := range titles {
				rightText(g.body, title, x+columns[i], y+166, 13, .4, bronze)
			}
			rl.DrawRectangle(int32(x), int32(y+189), width, 1, rl.Fade(bronze, .68))
			for row := 0; row < historyRows; row++ {
				i := v.page*historyRows + row
				if i >= n {
					break
				}
				name, note, t := v.row(h, i)
				yy := y + 193 + float32(row*55)
				if row%2 == 0 {
					rl.DrawRectangle(int32(x), int32(yy), width, 53, rl.Fade(bronze, .061))
				}
				labelX, labelY := x+14, yy+16
				if v.tab == historyHeroes {
					galleryArt(&g.portraits[i], rl.NewRectangle(0, 0, 64, 64), rl.NewRectangle(labelX, yy+6, 41, 41), rl.White)
					labelX += 55
				}
				if note != "" {
					labelY = yy + 5
					lettering(g.body, fittedLabel(g.body, note, 296, 12), labelX, yy+30, 12, 0, hudMetal)
				}
				tint := ink
				if t.rounds == 0 {
					tint = hudMetal
				}
				lettering(g.body, name, labelX, labelY, 17, 0, tint)
				values := [...]string{strconv.Itoa(t.rounds), strconv.Itoa(t.wins), strconv.Itoa(t.kills), strconv.Itoa(t.deaths), t.assistText(), strconv.Itoa(t.damage), strconv.Itoa(t.Gold), strconv.Itoa(t.Exp)}
				for j, val := range values {
					color := tint
					if t.rounds == 0 {
						val = "-"
					} else if j >= len(values)-2 {
						color = gold
					}
					if v.tab == historyRounds {
						if j == 0 {
							val, color = "Derrota", rl.NewColor(248, 150, 122, 255)
							if t.wins > 0 {
								val, color = "Victoria", healMint
							} else if t.ties > 0 {
								val, color = "Empate", ink
							}
						}
						if j == 1 {
							val = stageClock(int(t.seconds + .5))
						}
					}
					rightText(g.body, val, x+columns[j], yy+17, 16, 0, color)
				}
			}
		}
		back = g.button(rl.NewRectangle(x, g.height-52, 160, 36), "Volver", false, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || menuPress(rl.KeyG, rl.GamepadButtonRightFaceUp)
	})
	return
}
