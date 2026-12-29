package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type supplyMenu struct {
	owner                   bagRequest
	player                  string
	local, opening          bool
	packs                   []rkassets.PotionPack
	bag                     playerInventory
	item, lot, action, slot int
	right                   bool
	notice                  string
}

func (m *supplyMenu) open(s *scene, shop bool) error {
	*m = supplyMenu{}
	var err error
	if shop {
		m.packs, m.bag, err = s.potionShop()
	} else if s.anonymousSeat() {
		m.right = true
	} else {
		m.bag, err = readInventory(s.progressDir)
		if err != nil {
			m.notice = "No se pudo leer el inventario. Las invocaciones siguen disponibles."
		}
	}
	return err
}

// All coordinates are local to the panel. Even a 120% interface must
// leave all actions accessible in the minimum 760 × 520 window.
func startPanel(g *gallery, p displaySettings, width, height int32) (rl.Vector2, bool) {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(p.scale(w, h, float32(width+32), float32(height+32)), w/float32(width+20), h/float32(height+20))
	if scale <= 0 {
		return rl.Vector2{}, false
	}
	offset := rl.NewVector2((w-float32(width)*scale)/2, (h-float32(height)*scale)/2)
	rl.BeginDrawing()
	menuBackdrop(g)
	rl.BeginMode2D(rl.Camera2D{Offset: offset, Zoom: scale})
	fieldPlate(0, 0, width, height)
	return rl.Vector2Scale(rl.Vector2Subtract(rl.GetMousePosition(), offset), 1/scale), true
}

func endPanel() { rl.EndMode2D(); rl.EndDrawing() }

func supplyRow(mouse rl.Vector2, x, y, w, h int32, chosen bool) (rl.Color, bool) {
	rect := rl.NewRectangle(float32(x), float32(y), float32(w), float32(h))
	hover := rl.CheckCollisionPointRec(mouse, rect)
	color := ink
	if chosen {
		rl.DrawRectangleGradientH(x, y, w, h, rl.Fade(bronze, .55), rl.Fade(bronze, .15))
		rl.DrawRectangle(x, y, 3, h, gold)
		color = gold
	} else if hover {
		rl.DrawRectangleRec(rect, rl.Fade(iron, .95))
		color = gold
	} else {
		rl.DrawRectangleRec(rect, rl.Fade(hudWell, .55))
	}
	return color, hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

func (g *gallery) potionIcon(k rkassets.Potion, x, y, size int32) {
	if !g.numberedIcon(int(k), rl.NewRectangle(float32(x), float32(y), float32(size), float32(size))) {
		hudSeal(x+size/2, y+size/2, size/2, bronze)
		label := potionName(k)[:1]
		uiText(label, x+(size-textWidth(label, 16))/2, y+size/2-10, 16, gold)
	}
}

const (
	supplyIdle = iota
	supplyBack
	supplyDrink
	supplySummon
	supplyStages
	supplyArena
)

func (m *supplyMenu) draw(s *scene, g *gallery, p displaySettings) int {
	mouse, ready := startPanel(g, p, 976, 644)
	if !ready {
		return supplyIdle
	}
	defer endPanel()
	defer func() { m.opening = false }()
	if m.opening || m.padOnly() {
		mouse = rl.NewVector2(-1, -1)
	}
	if m.press(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
		return supplyBack
	}
	shop := len(m.packs) > 0
	wave := s.level.waves
	n := 0
	if !shop && wave != nil && wave.data != nil && wave.data.Cells[0].Class != "" {
		n = len(wave.data.Cells)
		if m.owner.seat > 0 {
			n = 1
		}
	}
	old, oldLot, oldAct := m.item, m.lot, m.action
	if m.press(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		if shop {
			m.lot = cycleIndex(m.lot, -1, rkassets.PotionLots)
		} else {
			m.right = !m.right
		}
	}
	if m.press(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		if shop {
			m.lot = cycleIndex(m.lot, 1, rkassets.PotionLots)
		} else {
			m.right = !m.right
		}
	}
	if !shop && !m.padOnly() && !m.opening && rl.IsKeyPressed(rl.KeyTab) {
		m.right = !m.right
	}
	wheel := rl.GetMouseWheelMove()
	if m.padOnly() || m.opening {
		wheel = 0
	}
	if wheel != 0 && !shop {
		m.right = mouse.X >= 388
	}
	delta := 0
	switch {
	case m.press(rl.KeyUp, rl.GamepadButtonLeftFaceUp) || wheel > 0:
		delta = -1
	case m.press(rl.KeyDown, rl.GamepadButtonLeftFaceDown) || wheel < 0:
		delta = 1
	}
	if m.right {
		actions := n + 2
		if m.owner.seat > 0 {
			actions = n
		}
		m.action = cycleIndex(m.action, delta, max(1, actions))
	} else {
		m.item = cycleIndex(m.item, delta, rkassets.PotionCount)
	}
	confirm := m.press(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
	title, category := "Pociones", "CAMPAÑA    /    TIENDA"
	if !shop {
		id, _ := s.level.campaignTitle()
		title, category = "Mochila", fmt.Sprintf("CAMPAÑA    /    ETAPA %02d", id)
	}
	if m.local {
		title = "Mochila   /   " + m.player
	}
	uiText(category, 28, 17, 14, gold)
	if m.local {
		moveText(title, 26, 36, 28, 350, partyColor(m.owner.seat))
	} else {
		uiText(title, 26, 35, 35, ink)
	}
	if shop {
		balance := fmt.Sprintf("%d oro", m.bag.gold)
		uiText("Saldo disponible", 946-textWidth("Saldo disponible", 14), 16, 14, hudMetal)
		uiText(balance, 946-textWidth(balance, 28), 39, 28, gold)
	} else {
		d := &s.level.duel
		if c := d.hero; c != nil {
			gauge := func(x int32, label string, value, limit int, tint rl.Color) {
				uiText(fmt.Sprintf("%s  %d / %d", label, value, limit), x, 29, 15, ink)
				hudMeter(x, 57, 167, 6, value, limit, rl.ColorBrightness(tint, -.38), tint)
			}
			gauge(398, "Vida", d.playerHP, c.maxHealth(), healGreen)
			gauge(586, "Armadura", d.playerArmor, c.stats.armor, hudAmber)
			if n > 0 {
				gauge(774, "CP", wave.cp, c.stats.cellCapacity, rl.SkyBlue)
			}
		}
	}
	rl.DrawRectangle(28, 80, 920, 1, rl.Fade(bronze, .72))
	kinds := rkassets.Potions()
	for i, k := range kinds {
		y := int32(91 + 44*i)
		color, click := supplyRow(mouse, 28, y, 340, 42, m.item == i && !m.right)
		if click {
			m.item, m.right = i, false
		}
		g.potionIcon(k, 38, y+2, 38)
		uiText(potionName(k), 85, y+10, 17, color)
		if slot := s.potionSlots.index(k); slot >= 0 {
			uiText(fmt.Sprintf("[%d]", slot+1), 251, y+12, 14, hudMetal)
		}
		count := fmt.Sprintf("×%d", m.bag.stock[k])
		tint := hudMetal
		if m.bag.stock[k] > 0 {
			tint = ink
		}
		uiText(count, 354-textWidth(count, 16), y+11, 16, tint)
	}
	k := kinds[m.item]
	g.potionIcon(k, 392, 89, 59)
	uiText(potionName(k), 462, 94, 23, ink)
	uiText(fmt.Sprintf("En la mochila   ×%d", m.bag.stock[k]), 463, 124, 14, hudMetal)
	uiText(potionDetail(k), 394, 153, 16, ink)
	if m.item != old || m.lot != oldLot || m.action != oldAct {
		m.notice = ""
	}
	if shop {
		m.drawShop(s, mouse, k, confirm)
	} else if action := m.drawBag(s, mouse, k, n, confirm); action != supplyIdle {
		return action
	}
	if s.anonymousSeat() {
		uiText("INVITADO", 28, 460, 15, gold)
		uiText("Tu criatura está disponible. Para traer pociones, elige un perfil al preparar la etapa.", 28, 492, 17, ink)
	} else {
		m.drawSlots(s, g, mouse, k)
	}
	rl.DrawRectangle(28, 548, 920, 1, rl.Fade(bronze, .72))
	notice := m.notice
	tint := gold
	if notice == "" {
		notice = "Elige una poción y pulsa 1-6 o haz clic en un acceso para asignarla."
		if prompts.row != 0 || m.padOnly() {
			notice = "Elige una poción. Usa L1 y R1 para elegir el acceso y X para asignarla."
		}
		if s.anonymousSeat() {
			notice = "La mochila de los otros jugadores no se usa."
		}
		tint = hudMetal
	}
	uiText(fittedLabel(uiFont, notice, 871, 16), 28, 557, 16, tint)
	if campaignControl(mouse, 28, 590, 155, 36, "Volver", false) {
		return supplyBack
	}
	backPrompt.draw(39, 595, 26, ink)
	verticalPrompt.draw(228, 595, 26, ink)
	uiText("Elegir", 264, 598, 15, ink)
	horizontalPrompt.draw(388, 595, 26, ink)
	label := "Cambiar lote"
	if !shop {
		label = "Cambiar panel"
	}
	uiText(label, 426, 598, 15, ink)
	confirmPrompt.draw(662, 595, 26, ink)
	uiText("Confirmar selección", 700, 598, 15, ink)
	return supplyIdle
}

func (m *supplyMenu) drawShop(s *scene, mouse rl.Vector2, k rkassets.Potion, confirm bool) {
	for i := range rkassets.PotionLots {
		pack := m.packs[m.item*rkassets.PotionLots+i]
		y := int32(190 + i*51)
		color, clicked := supplyRow(mouse, 394, y, 554, 47, i == m.lot)
		if clicked {
			m.lot, m.notice = i, ""
		}
		quantity := fmt.Sprintf("%d unidades", pack.Count)
		if pack.Count == 1 {
			quantity = "1 unidad"
		}
		uiText(quantity, 413, y+13, 17, color)
		uiText(fmt.Sprintf("%.1f oro / ud.", float64(pack.Gold)/float64(pack.Count)), 595, y+15, 14, hudMetal)
		total := fmt.Sprintf("%d oro", pack.Gold)
		uiText(total, 927-textWidth(total, 18), y+12, 18, color)
	}
	pack := m.packs[m.item*rkassets.PotionLots+m.lot]
	rest := m.bag.gold - pack.Gold
	if rest < 0 {
		uiText(fmt.Sprintf("Te faltan %d de oro.", -rest), 394, 355, 16, hudAmber)
		rl.DrawRectangle(394, 393, 554, 47, hudWell)
		text := "Oro insuficiente"
		uiText(text, 671-textWidth(text, 17)/2, 405, 17, hudMetal)
		return
	}
	uiText(fmt.Sprintf("Tras la compra    %d oro    ·    %s ×%d", rest, potionName(k), m.bag.stock[k]+pack.Count), 394, 355, 16, ink)
	if campaignControl(mouse, 394, 393, 554, 47, fmt.Sprintf("Comprar ×%d     ·     %d oro", pack.Count, pack.Gold), true) || confirm {
		bag, err := tradeInventory(s.progressDir, inventoryTrade{Gold: pack.Gold, Qty: pack.Count, Item: k})
		if err != nil {
			m.notice = err.Error()
			return
		}
		m.bag = bag
		m.notice = fmt.Sprintf("Compraste %s ×%d. Te quedan %d de oro.", potionName(k), pack.Count, bag.gold)
	}
}

func (m *supplyMenu) drawBag(s *scene, mouse rl.Vector2, k rkassets.Potion, n int, confirm bool) int {
	wave := s.level.waves
	use := confirm && !m.right
	if m.bag.stock[k] > 0 {
		if campaignControl(mouse, 772, 99, 176, 41, "Usar poción", !m.right) {
			use = true
		}
	} else {
		uiText("Sin existencias", 795, 110, 16, hudMetal)
	}
	if use {
		if m.bag.stock[k] <= 0 {
			m.notice = "No te queda " + potionName(k) + "."
		} else if action, reason := s.potionAction(k); action == nil {
			m.notice = reason
		} else {
			return supplyDrink
		}
	}
	rl.DrawRectangle(394, 184, 554, 1, rl.Fade(bronze, .72))
	if n == 0 {
		uiText("Sin invocaciones en esta etapa", 395, 264, 19, hudMetal)
	}
	for i := 0; i < n; i++ {
		c := m.cell(wave, i)
		y := int32(195 + 61*i)
		color, click := supplyRow(mouse, 394, y, 554, 58, m.right && m.action == i)
		active := wave.activeCell(i + 1)
		s.hudArt.drawCell(c.Class, rl.NewRectangle(402, float32(y+4), 50, 50), active != nil || wave.cp >= c.SummonCP)
		uiText(fmt.Sprintf("%s    Nv. %d", strings.ToUpper(c.Class), c.Level), 461, y+7, 16, color)
		hint := fmt.Sprintf("Ctrl+%d    ·    %d CP", i+1, c.SummonCP)
		if m.owner.seat > 0 {
			hint = fmt.Sprintf("%d CP", c.SummonCP)
		}
		command := "Invocar"
		if active != nil {
			hint = fmt.Sprintf("%d / %d de vida", active.enemyHP, active.foe().hp)
			command = "En combate"
			if wave.distantAlly(active, s.pos) {
				command = "Llamar gratis"
			}
		} else if wave.cp < c.SummonCP {
			command = fmt.Sprintf("Faltan %d CP", c.SummonCP-wave.cp)
		}
		uiText(hint, 461, y+32, 14, hudMetal)
		uiText(command, 929-textWidth(command, 16), y+18, 16, color)
		if click || confirm && m.right && m.action == i {
			m.action = i
			return supplySummon
		}
	}
	if m.owner.seat > 0 {
		uiText("COOPERATIVO", 394, 296, 15, gold)
		uiText("Cada jugador lleva su propia criatura.", 394, 326, 17, ink)
		uiText("Vuelve a la partida para seguir con el equipo.", 394, 354, 16, hudMetal)
		if campaignControl(mouse, 394, 394, 554, 46, "Volver a la partida", false) {
			return supplyBack
		}
		return supplyIdle
	}
	if campaignControl(mouse, 394, 394, 271, 46, "Elegir otra etapa", m.right && m.action == n) || confirm && m.right && m.action == n {
		return supplyStages
	}
	if campaignControl(mouse, 677, 394, 271, 46, "Volver a la arena", m.right && m.action == n+1) || confirm && m.right && m.action == n+1 {
		return supplyArena
	}
	return supplyIdle
}

func (m *supplyMenu) drawSlots(s *scene, g *gallery, mouse rl.Vector2, k rkassets.Potion) {
	uiText("ACCESOS RÁPIDOS", 28, 454, 14, gold)
	bind := -1
	if !m.opening && !m.padOnly() {
		bind = pressedPotionSlot()
	}
	if m.press(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1) {
		m.slot = cycleIndex(m.slot, -1, len(potionKeys))
	}
	if m.press(rl.KeyPageDown, rl.GamepadButtonRightTrigger1) {
		m.slot = cycleIndex(m.slot, 1, len(potionKeys))
	}
	if m.press(rl.KeyX, rl.GamepadButtonRightFaceLeft) {
		bind = m.slot
	}
	for i, kind := range s.potionSlots {
		x := int32(28 + 154*i)
		tint, click := supplyRow(mouse, x, 480, 149, 56, i == m.slot)
		uiText(fmt.Sprint(i+1), x+12, 497, 17, tint)
		g.potionIcon(kind, x+33, 486, 44)
		uiText(fmt.Sprintf("×%d", m.bag.stock[kind]), x+86, 499, 15, ink)
		if click {
			bind = i
		}
	}
	if bind >= 0 {
		if err := s.assignPotion(bind, k); err != nil {
			m.notice = err.Error()
			return
		}
		m.slot, m.right = bind, false
		m.notice = fmt.Sprintf("Acceso %d   ·   %s", bind+1, potionName(k))
	}
}

func selectArenaMenu(g *gallery, p displaySettings, selected *int) (confirm, back bool) {
	mouse, ok := startPanel(g, p, 950, 524)
	if !ok {
		return false, false
	}
	defer endPanel()
	const rows = 5
	wheel := rl.GetMouseWheelMove()
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) || wheel < 0 {
		*selected = cycleIndex(*selected, 1, len(arenas))
	}
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) || wheel > 0 {
		*selected = cycleIndex(*selected, -1, len(arenas))
	}
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) || menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1) {
		*selected = cycleIndex(*selected, rows, len(arenas))
	}
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) || menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1) {
		*selected = cycleIndex(*selected, -rows, len(arenas))
	}
	uiText("EXPLORACIÓN    /    V292", 28, 20, 14, gold)
	uiText("Arenas de batalla", 26, 40, 35, ink)
	uiText("15 mapas", 826, 53, 18, hudMetal)
	for i, name := range arenas {
		x, y := int32(28+i/rows*300), int32(104+i%rows*66)
		tint, click := supplyRow(mouse, x, y, 292, 61, i == *selected)
		uiText(fmt.Sprintf("%02d", i+1), x+15, y+21, 15, hudMetal)
		uiText(name, x+59, y+18, 20, tint)
		if click {
			*selected, confirm = i, true
		}
	}
	back = campaignControl(mouse, 28, 459, 153, 41, "Volver", false) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight)
	backPrompt.draw(40, 466, 27, ink)
	confirm = campaignControl(mouse, 655, 459, 265, 41, "Entrar en la arena", true) || confirm || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
	confirmPrompt.draw(672, 466, 27, iron)
	return confirm, back
}
