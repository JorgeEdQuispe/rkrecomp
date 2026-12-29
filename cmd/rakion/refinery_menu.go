package main

import (
	"fmt"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type refinery struct {
	piece    gearCopy
	gems     [2]rkassets.RefiningGem
	selected int
	confirm  bool
	message  string
	repeat   menuRepeat
}

func (m *gearMarket) offerCopy(id int) gearCopy {
	if id == m.worn[m.slot] {
		return m.wornCopy(m.worn, m.slot)
	}
	used := m.bag.owned[id] - m.spare(id)
	return m.bag.rankedCopy(id, used+1)
}

func (m *gearMarket) openRefinery(s *scene) error {
	id := m.offers()[m.row].ID
	if m.bag.owned[id] == 0 {
		m.notice = "Primero compra esta pieza."
		return nil
	}
	gems, err := s.refiningGems()
	if err != nil {
		return err
	}
	r := &refinery{piece: m.offerCopy(id), gems: gems}
	if r.piece.ID == 0 {
		r.piece = m.bag.rankedCopy(id, 1)
	}
	r.chooseGem(r.firstGem(m))
	m.smith = r
	m.notice = ""
	return nil
}

func (r *refinery) firstGem(m *gearMarket) int {
	if m.bag.refined[r.piece].Level >= r.gems[0].Limit {
		return 1
	}
	return 0
}

func (r *refinery) chooseGem(index int) {
	r.selected = index
	r.confirm, r.message = false, ""
}

func (r *refinery) cycleCopy(m *gearMarket, delta int) {
	n := m.bag.owned[r.piece.ID]
	if n <= 1 {
		return
	}
	r.piece.Serial = (r.piece.Serial-1+delta+n)%n + 1
	r.chooseGem(r.firstGem(m))
}

func (r *refinery) navigate(m *gearMarket) {
	if !rl.IsWindowFocused() {
		r.confirm = false
		r.repeat.held(0, 0, rl.GetTime())
		return
	}
	walk := gamepadMotion().walk
	dx, dy := wardrobeAxis(walk.X, rl.KeyLeft, rl.KeyRight), wardrobeAxis(walk.Z, rl.KeyUp, rl.KeyDown)
	if dx != 0 {
		dy = 0
	}
	if r.repeat.held(dx, dy, rl.GetTime()) {
		if dx != 0 {
			r.cycleCopy(m, dx)
		} else {
			r.chooseGem(1 - r.selected)
		}
	}
	if rl.GetMouseWheelMove() != 0 {
		r.chooseGem(1 - r.selected)
	}
}

func (r *refinery) action(m *gearMarket) (string, bool) {
	state, gem := m.bag.refined[r.piece], r.gems[r.selected]
	switch {
	case state.Level >= rkassets.GoldUpgradeLimit:
		return "Nivel máximo", false
	case state.Level >= gem.Limit:
		return "Usa Ereutel", false
	case gem.Gold > m.bag.gold:
		return fmt.Sprintf("Faltan %d de oro", gem.Gold-m.bag.gold), false
	case r.confirm:
		return fmt.Sprintf("Pagar %d de oro", gem.Gold), true
	}
	return fmt.Sprintf("Refinar a +%d", state.Level+1), true
}

func (r *refinery) activate(m *gearMarket, root string) {
	if _, enabled := r.action(m); !enabled {
		return
	}
	if !r.confirm {
		r.confirm, r.message = true, ""
		return
	}
	r.confirm = false
	gem := r.gems[r.selected]
	receipt, err := m.bag.refine(root, r.piece, gem.ID, 1+rand.IntN(100))
	if err != nil {
		r.message = err.Error()
		return
	}
	state := receipt.result()
	if state.Level > receipt.Before.Level {
		r.message = fmt.Sprintf("¡Mejora lograda!  +%d    ·    Tirada %d con %d %%", state.Level, receipt.Roll, receipt.Chance)
		if state.Level >= gem.Limit {
			r.selected = r.firstGem(m)
		}
	} else {
		r.message = fmt.Sprintf("Falló la tirada %d con %d %%. Mantienes +%d.", receipt.Roll, receipt.Chance, state.Level)
	}
}

func itemTitle(name string, tier int) string {
	if tier == 0 {
		return name
	}
	return fmt.Sprintf("+%d  %s", tier, name)
}
func tierColor(tier int) rl.Color {
	if tier == 0 {
		return hudMetal
	}
	if tier <= 4 {
		return gold
	}
	return healMint
}

func (g *gallery) drawForgePiece() {
	m := &g.market
	r := m.smith
	item := m.byID[r.piece.ID]
	count := m.bag.owned[item.ID]
	if count > 1 {
		horizontalPrompt.draw(13, 88, 25, bronze)
		if g.button(rl.NewRectangle(277, 84, 38, 32), "<", false) {
			r.cycleCopy(m, -1)
		}
		if g.button(rl.NewRectangle(402, 84, 38, 32), ">", false) {
			r.cycleCopy(m, 1)
		}
		centered(g.body, fmt.Sprintf("%d / %d", r.piece.Serial, count), 358, 91, 15, .2, ink)
		lettering(g.body, "COPIA", 48, 91, 14, 1.2, bronze)
	} else {
		lettering(g.body, "PIEZA", 17, 91, 14, 1.2, bronze)
	}
	state := m.bag.refined[r.piece]
	status := "En inventario"
	for i, id := range m.worn {
		if id == item.ID && m.wornCopy(m.worn, i) == r.piece {
			status = slotTitle(i) + " en uso"
			break
		}
	}
	g.numberedIcon(item.Icon, rl.NewRectangle(16, 123, 78, 78))
	lettering(g.body, fittedLabel(g.body, item.Name, 313, 21), 106, 128, 21, .1, ink)
	lettering(g.body, status, 106, 163, 16, .1, hudMetal)
	rightText(g.body, fmt.Sprintf("+%d", state.Level), 432, 154, 29, .4, tierColor(state.Level))
	for i := range rkassets.GoldUpgradeLimit {
		x := int32(18 + i*42)
		if state.Level > i {
			rl.DrawRectangle(x, 211, 37, 8, tierColor(i+1))
		} else {
			rl.DrawRectangleLines(x, 211, 37, 8, rl.Fade(tierColor(i+1), .56))
		}
	}
}

func (g *gallery) drawForgeGems() {
	m := &g.market
	r := m.smith
	state := m.bag.refined[r.piece]
	verticalPrompt.draw(12, 253, 25, bronze)
	lettering(g.body, "JOYA", 45, 256, 14, 1.2, bronze)
	rightText(g.body, "PRECIO POR INTENTO", 435, 257, 12, .7, bronze)
	for i, gem := range r.gems {
		y := int32(288 + 74*i)
		tint, click := supplyRow(g.mouse, 11, y, 430, 68, i == r.selected)
		if click {
			r.chooseGem(i)
		}
		g.numberedIcon(gem.Icon, rl.NewRectangle(18, float32(y)+5, 58, 58))
		lettering(g.body, gem.Name, 87, float32(y)+8, 18, .3, tint)
		lettering(g.body, fmt.Sprintf("Hasta +%d", gem.Limit), 87, float32(y)+37, 15, .1, hudMetal)
		rightText(g.body, fmt.Sprintf("%d de oro", gem.Gold), 430, float32(y)+9, 17, .1, gold)
		odds, color := "Fuera de rango", hudMetal
		if rate := state.chance(gem.ID); rate > 0 {
			odds, color = fmt.Sprintf("%d %% de éxito", rate), healMint
		}
		rightText(g.body, odds, 430, float32(y)+37, 15, .1, color)
	}
	lettering(g.body, "Cada intento consume una joya.", 17, 449, 15, .1, ink)
	lettering(g.body, "Si falla, mantienes la pieza y su nivel.", 17, 476, 15, .1, ink)
}

func (g *gallery) drawRefinedStats() {
	m := &g.market
	r := m.smith
	state := m.bag.refined[r.piece]
	item := m.byID[r.piece.ID]
	level := state.Level
	nextLevel := min(rkassets.GoldUpgradeLimit, level+1)
	current, next := refinedGear(item, level), refinedGear(item, nextLevel)
	heading := "BONOS DE LA PIEZA"
	if level == nextLevel {
		heading = "NIVEL MÁXIMO"
	}
	lettering(g.body, heading, 485, 91, 14, 1, bronze)
	rightText(g.body, fmt.Sprintf("Actual  +%d", level), 810, 90, 15, .1, ink)
	if nextLevel > level {
		rightText(g.body, fmt.Sprintf("A  +%d", nextLevel), 912, 90, 15, .1, tierColor(nextLevel))
	}
	y := int32(125)
	for i, val := range current.Bonus {
		if val == 0 {
			continue
		}
		if (y-125)%58 == 0 {
			rl.DrawRectangle(477, y, 445, 29, rl.Fade(rl.Black, .28))
		}
		tint := hudMetal
		if next.Bonus[i] > val {
			tint = healMint
			rl.DrawRectangle(477, y, 2, 29, tint)
		}
		lettering(g.body, attributeLabels[i].name, 486, float32(y)+5, 15, .1, ink)
		rightText(g.body, statValue(i, val), 810, float32(y)+5, 15, .1, ink)
		if level < nextLevel {
			rightText(g.body, statValue(i, next.Bonus[i]), 912, float32(y)+5, 16, .1, tint)
		}
		y += 29
	}
	gem := r.gems[r.selected]
	rate := state.chance(gem.ID)
	if y <= 312 {
		rl.DrawRectangle(478, 326, 443, 82, rl.Fade(iron, .68))
		if item.Slot < rkassets.ArmorSlots {
			lettering(g.body, "Aura amarilla   +1 a +4", 488, 337, 15, .1, gold)
			rightText(g.body, "Aura verde   +5 a +10", 911, 337, 15, .1, healMint)
		} else {
			lettering(g.body, "Los anillos y collares no tienen aura.", 488, 337, 15, .1, hudMetal)
		}
		label := fmt.Sprintf("%d de oro", m.bag.gold)
		caption := "Saldo actual"
		if rate > 0 && m.bag.gold >= gem.Gold {
			caption = "Saldo tras el intento"
			label = fmt.Sprintf("%d de oro", m.bag.gold-gem.Gold)
		}
		lettering(g.body, caption, 488, 375, 16, .1, ink)
		rightText(g.body, label, 911, 374, 17, .1, gold)
	}
	if rate == 0 {
		label := "Para el siguiente nivel usa Ereutel."
		if level == nextLevel {
			label = "Has alcanzado el máximo con oro."
		}
		lettering(g.body, label, 485, 448, 17, .2, gold)
		return
	}
	lettering(g.body, "Probabilidad de éxito", 485, 429, 17, .1, ink)
	rightText(g.body, fmt.Sprintf("%d %%", rate), 912, 424, 23, .1, healMint)
	rl.DrawRectangle(486, 459, 425, 6, hudWell)
	rl.DrawRectangle(486, 459, int32(425*rate/100), 6, healMint)
	base := polish{Level: level}.chance(gem.ID)
	line := "Cada fallo suma 10 puntos hasta el 100 %."
	if rate > base {
		line = fmt.Sprintf("Base %d %%    ·    Bonificación por fallos  +%d", base, rate-base)
	}
	lettering(g.body, line, 485, 477, 15, .1, hudMetal)
}

func (g *gallery) drawRefinery(s *scene) {
	m := &g.market
	r := m.smith
	r.navigate(m)
	var back, activate, fit bool
	g.sizedFrame(960, 610, nil, func() {
		rl.DrawRectangle(0, 0, int32(g.width)+1, int32(g.height)+1, rl.Fade(iron, .47))
		g.panel((g.width-932)/2, (g.height-584)/2, func() {
			fieldPlate(0, 0, 932, 62)
			lettering(g.display, "Refinería", 15, 6, 36, .1, ink)
			lettering(g.body, "CAMPAÑA", 214, 23, 14, 1.6, bronze)
			if !r.confirm {
				fit = g.button(rl.NewRectangle(560, 10, 161, 42), "Probar en 3D", false, fitGearPrompt)
			}
			rightText(g.body, fmt.Sprintf("%d de oro", m.bag.gold), 914, 18, 22, .2, gold)
			fieldPlate(0, 72, 452, 163)
			fieldPlate(0, 245, 452, 266)
			fieldPlate(464, 72, 468, 439)
			g.drawForgePiece()
			g.drawForgeGems()
			g.drawRefinedStats()
			fieldPlate(0, 521, 932, 63)
			msg, label := r.message, "Volver"
			if r.confirm {
				gem := r.gems[r.selected]
				msg = fmt.Sprintf("¿Usar %s?    ·    Saldo final  %d de oro", gem.Name, m.bag.gold-gem.Gold)
				label = "Cancelar"
			} else if msg == "" {
				msg = "Con oro puedes alcanzar el nivel +10."
				if m.bag.owned[r.piece.ID] > 1 {
					msg = "Se equipan primero las copias de mayor nivel."
				}
			}
			back = g.button(rl.NewRectangle(11, 531, 152, 43), label, false, backPrompt)
			centered(g.body, fittedLabel(g.body, msg, 486, 16), 424, 543, 16, .1, gold)
			action, enabled := r.action(m)
			activate = g.button(rl.NewRectangle(686, 531, 235, 43), action, enabled, confirmPrompt)
		})
	})
	switch {
	case back || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight):
		if r.confirm {
			r.confirm = false
			return
		}
		m.smith = nil
	case !r.confirm && (fit || menuPress(rl.KeyT, rl.GamepadButtonLeftThumb)):
		if err := m.openFitting(s); err != nil {
			r.message = err.Error()
		}
	case activate || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown):
		r.activate(m, s.progressDir)
	}
}
