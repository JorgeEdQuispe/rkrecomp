package main

import (
	"fmt"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type gearMarket struct {
	chest   *gearChest
	fitting *gearFitting
	smith   *refinery
	*armory
	slot, row int
	repeat    menuRepeat
	confirm   int
	notice    string
	origin    string
}

const gearPageSize = 6

func slotTitle(slot int) string {
	switch {
	case slot < rkassets.ArmorSlots:
		return armorLabels[slot]
	case slot == rkassets.Necklace:
		return "Collar"
	default:
		return fmt.Sprintf("Anillo %d", slot-rkassets.Ring+1)
	}
}

func (m *gearMarket) offers() []rkassets.GearItem {
	return m.rows[min(m.slot, rkassets.Ring)]
}

func (m *gearMarket) focusSlot(slot int) {
	m.slot = (slot + len(m.worn)) % len(m.worn)
	i := slices.IndexFunc(m.offers(), func(v rkassets.GearItem) bool { return v.ID == m.worn[m.slot] })
	m.selectOffer(max(0, i))
}

func (m *gearMarket) selectOffer(i int) {
	n := len(m.offers())
	m.row = (i + n) % n
	m.confirm, m.notice = 0, ""
}

func (m *gearMarket) page(delta int) {
	pages := (len(m.offers()) + gearPageSize - 1) / gearPageSize
	next := (m.row/gearPageSize + delta + pages) % pages
	if next != m.row/gearPageSize {
		m.selectOffer(next * gearPageSize)
	}
}

func (m *gearMarket) spare(id int) int {
	n := m.bag.owned[id]
	for _, v := range m.worn {
		if v == id {
			n--
		}
	}
	return n
}

func (m *gearMarket) action(v rkassets.GearItem) (string, bool) {
	switch {
	case v.ID == m.worn[m.slot]:
		return "Quitar", true
	case v.Level > m.profile.level():
		return fmt.Sprintf("Requiere nivel %d", v.Level), false
	case m.spare(v.ID) > 0:
		return "Equipar", true
	case v.Gold > m.bag.gold:
		return fmt.Sprintf("Faltan %d de oro", v.Gold-m.bag.gold), false
	case m.confirm == v.ID:
		return fmt.Sprintf("Pagar %d de oro", v.Gold), true
	case m.bag.owned[v.ID] != 0:
		return "Comprar otra copia", true
	default:
		return "Comprar", true
	}
}

// Navigation and cancellation invalidate a pending confirmation. Purchasing
// adds one receipt. Only a separate equip action changes the saved build.
func (m *gearMarket) activate(s *scene) error {
	v := m.offers()[m.row]
	label, enabled := m.action(v)
	switch {
	case !enabled:
		m.notice = label
	case m.worn[m.slot] == v.ID:
		return m.remove(s)
	case m.spare(v.ID) > 0:
		if err := m.equip(s, m.slot, v.ID); err != nil {
			return err
		}
		m.notice = "Equipado · " + v.Name
	case m.confirm != v.ID:
		m.confirm, m.notice = v.ID, ""
	default:
		m.confirm = 0
		if err := m.buy(s, v.ID); err != nil {
			return err
		}
		m.notice = "Compra guardada. Elige Equipar para usarla."
	}
	return nil
}
func (m *gearMarket) remove(s *scene) error {
	m.confirm = 0
	if m.worn[m.slot] == 0 {
		m.notice = "La ranura está vacía."
		return nil
	}
	if err := m.equip(s, m.slot, 0); err != nil {
		return err
	}
	m.notice = "Pieza guardada en el inventario."
	return nil
}

func (m *gearMarket) navigation() {
	if !rl.IsWindowFocused() {
		m.repeat.held(0, 0, rl.GetTime())
		return
	}
	walk := gamepadMotion().walk
	dx, dy := wardrobeAxis(walk.X, rl.KeyLeft, rl.KeyRight), wardrobeAxis(walk.Z, rl.KeyUp, rl.KeyDown)
	if dx != 0 {
		dy = 0
	}
	if m.repeat.held(dx, dy, rl.GetTime()) {
		if dx != 0 {
			m.focusSlot(m.slot + dx)
		} else {
			m.selectOffer(m.row + dy)
		}
	}
	switch wheel := rl.GetMouseWheelMove(); {
	case menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1):
		m.page(-1)
	case menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1):
		m.page(1)
	case wheel > 0:
		m.selectOffer(m.row - 1)
	case wheel < 0:
		m.selectOffer(m.row + 1)
	}
}

func (g *gallery) drawWornGear() {
	m := &g.market
	horizontalPrompt.draw(10, 80, 25, bronze)
	lettering(g.body, "EQUIPO", 43, 84, 14, 1.2, bronze)
	count := 0
	for slot, id := range m.worn {
		y := int32(112 + slot*40)
		tint, click := supplyRow(g.mouse, 8, y, 237, 38, m.slot == slot)
		if click {
			m.focusSlot(slot)
		}
		if id != 0 {
			count++
			v := m.byID[id]
			g.numberedIcon(v.Icon, rl.NewRectangle(13, float32(y)+2, 34, 34))
			lettering(g.body, slotTitle(slot), 55, float32(y)+1, 13, .1, tint)
			lettering(g.body, fittedLabel(g.body, itemTitle(v.Name, m.bag.refined[m.wornCopy(m.worn, slot)].Level), 179, 15), 55, float32(y)+16, 15, .1, ink)
		} else {
			rl.DrawRectangleLines(17, y+6, 26, 26, rl.Fade(bronze, .62))
			rl.DrawPoly(rl.NewVector2(30, float32(y)+19), 4, 4, 0, rl.Fade(bronze, .6))
			lettering(g.body, slotTitle(slot), 55, float32(y)+10, 15, .1, tint)
		}
	}
	rightText(g.body, fmt.Sprintf("%d / %d", count, len(m.worn)), 236, 84, 14, .2, hudMetal)
}

func (g *gallery) drawGearOffers() {
	m := &g.market
	rows := m.offers()
	pages := (len(rows) + gearPageSize - 1) / gearPageSize
	verticalPrompt.draw(275, 80, 25, bronze)
	lettering(g.body, slotTitle(m.slot), 309, 82, 17, .1, bronze)
	if pages > 1 {
		if g.button(rl.NewRectangle(494, 77, 40, 30), "<", false) {
			m.page(-1)
		}
		if g.button(rl.NewRectangle(598, 77, 40, 30), ">", false) {
			m.page(1)
		}
	}
	start := m.row / gearPageSize * gearPageSize
	centered(g.body, fmt.Sprintf("%d / %d", start/gearPageSize+1, pages), 566, 84, 14, .3, hudMetal)
	for i := start; i < min(start+gearPageSize, len(rows)); i++ {
		v := rows[i]
		y := int32(112 + (i-start)*67)
		tint, click := supplyRow(g.mouse, 273, y, 366, 64, m.row == i)
		if click {
			m.selectOffer(i)
		}
		if !g.numberedIcon(v.Icon, rl.NewRectangle(282, float32(y)+5, 54, 54)) {
			hudSeal(309, y+32, 21, bronze)
		}
		label := fittedLabel(g.body, itemTitle(v.Name, m.bag.refined[m.offerCopy(v.ID)].Level), 277, 17)
		lettering(g.body, label, 345, float32(y)+9, 17, .1, tint)
		price, costColor := fmt.Sprintf("%d de oro", v.Gold), bronze
		if qty := m.bag.owned[v.ID]; qty > 0 {
			price, costColor = "Disponible", healMint
			if v.ID == m.worn[m.slot] {
				price = "En esta ranura"
			} else if m.spare(v.ID) < 1 {
				price = "En uso"
			}
			if maxCopies(v.ID) > 1 {
				if m.spare(v.ID) > 0 && v.ID != m.worn[m.slot] {
					price = fmt.Sprintf("Libres  %d / %d", m.spare(v.ID), qty)
				} else if qty > 1 {
					price += fmt.Sprintf("  x%d", qty)
				}
			}
		}
		levelColor := hudMetal
		if v.Level > m.profile.level() {
			levelColor = rl.NewColor(248, 137, 108, 255)
		}
		lettering(g.body, fmt.Sprintf("Nivel %d", v.Level), 345, float32(y)+37, 14, .1, levelColor)
		rightText(g.body, price, 627, float32(y)+36, 15, .1, costColor)
	}
}

// Display the totals actually used in combat, including the rounded
// armour, health and CP from training and the other nine equipped items.
type gearTotals [rkassets.AttributeCount + 2]float32

func (m *gearMarket) compare(worn equipment) gearTotals { return m.statsWith(m.effects(worn)) }

func (m *gearMarket) statsWith(e gearEffects) gearTotals {
	p := e.apply(m.profile.trained()).stats
	return gearTotals{
		rkassets.BasicPower: p.basic, rkassets.RangedPower: p.ranged,
		rkassets.SpecialPower: p.special, rkassets.GripPower: p.grip,
		rkassets.CellDestruction: p.cellDestruction, rkassets.ArmorPoints: float32(p.armor),
		rkassets.EnergyPoints: float32(p.health), rkassets.MoveSpeed: p.moveSpeed,
		rkassets.CellCapacity: float32(p.cellCapacity), rkassets.AttackSpeed: p.attackSpeed,
		rkassets.AttributeCount: float32(e.discount), rkassets.AttributeCount + 1: float32(e.chaos),
	}
}

func (g *gallery) compareGear(v rkassets.GearItem) {
	m := &g.market
	next := m.worn
	label := "AL USAR"
	if v.ID == next[m.slot] {
		next[m.slot] = 0
		label = "AL QUITAR"
	} else {
		next[m.slot] = v.ID
	}
	before, after := m.compare(m.worn), m.compare(next)
	lettering(g.body, fittedLabel(g.body, itemTitle(v.Name, m.bag.refined[m.offerCopy(v.ID)].Level), 356, 21), 680, 82, 21, .2, gold)
	subtitle := fmt.Sprintf("Nivel %d  ·  %d de oro", v.Level, v.Gold)
	if n := m.bag.owned[v.ID]; n > 0 {
		subtitle = fmt.Sprintf("%d en uso  ·  %d libres  ·  %d de oro", n-m.spare(v.ID), m.spare(v.ID), v.Gold)
	}
	lettering(g.body, subtitle, 680, 111, 15, .1, hudMetal)
	g.panel(672, 145, func() { g.gearTable(label, before, after) })
}

func (g *gallery) gearTable(label string, before, after gearTotals) {
	lettering(g.body, "ATRIBUTO", 8, 0, 12, .9, bronze)
	rightText(g.body, "ACTUAL", 266, 0, 12, .45, bronze)
	rightText(g.body, label, 366, 0, 12, .45, bronze)
	for i, val := range after {
		y := int32(23 + i*28)
		name, unit := "", ""
		switch i {
		case rkassets.AttributeCount:
			name, unit = "Descuento de CP", " %"
		case rkassets.AttributeCount + 1:
			name, unit = "Caos adicional", " s"
		default:
			name = attributeLabels[i].name
		}
		if i%2 == 0 {
			rl.DrawRectangle(0, y, 374, 28, rl.Fade(rl.Black, .22))
		}
		tint := hudMetal
		if val > before[i] {
			tint = healMint
		} else if val < before[i] {
			tint = rl.NewColor(248, 137, 108, 255)
		}
		if before[i] != val {
			rl.DrawRectangle(1, y, 2, 28, tint)
		}
		lettering(g.body, name, 9, float32(y)+5, 15, .1, ink)
		rightText(g.body, statValue(i, before[i])+unit, 266, float32(y)+5, 15, .1, hudMetal)
		rightText(g.body, statValue(i, val)+unit, 366, float32(y)+4, 16, .1, tint)
	}
}

func (g *gallery) shopEquipment(s *scene) bool {
	m := &g.market
	if m.chest != nil {
		g.drawGearChest(s)
		return false
	}
	if m.fitting != nil {
		g.tryOn(s)
		return false
	}
	if m.smith != nil {
		g.drawRefinery(s)
		return false
	}
	m.navigation()
	var back, activate, remove, copyLook, refine, fit, chest bool
	g.sizedFrame(1080, 626, nil, func() {
		rl.DrawRectangle(0, 0, int32(g.width)+1, int32(g.height)+1, rl.Fade(iron, .47))
		g.panel((g.width-1056)/2, (g.height-600)/2, func() {
			fieldPlate(0, 0, 1056, 62)
			lettering(g.display, "Armería", 14, 6, 36, .1, ink)
			if m.confirm == 0 {
				chest = g.button(rl.NewRectangle(175, 10, 128, 42), "Caja", false, mapPrompt)
			}
			galleryArt(&g.portraits[m.profile.index], rl.NewRectangle(0, 0, 64, 64), rl.NewRectangle(317, 6, 50, 50), rl.White)
			lettering(g.body, fmt.Sprintf("%s   ·   Nivel %d", classes[m.profile.index].label, m.profile.level()), 376, 20, 18, .1, ink)
			if m.confirm == 0 {
				fit = g.button(rl.NewRectangle(580, 10, 124, 42), "Probar", false, fitGearPrompt)
				refine = g.button(rl.NewRectangle(711, 10, 152, 42), "Refinería", false, refineryPrompt)
			}
			rightText(g.body, fmt.Sprintf("%d de oro", m.bag.gold), 1038, 18, 22, .2, gold)
			fieldPlate(0, 72, 253, 454)
			fieldPlate(264, 72, 384, 454)
			fieldPlate(659, 72, 397, 454)
			g.drawWornGear()
			g.drawGearOffers()
			v := m.offers()[m.row]
			g.compareGear(v)
			fieldPlate(0, 535, 1056, 65)
			if m.confirm != 0 {
				back = g.button(rl.NewRectangle(10, 546, 161, 43), "Cancelar", false, backPrompt)
				lettering(g.body, fmt.Sprintf("¿Comprar %s?   ·   Saldo final  %d", v.Name, m.bag.gold-v.Gold), 191, 558, 16, .1, gold)
			} else {
				back = g.button(rl.NewRectangle(10, 546, 137, 43), "Volver", false, backPrompt)
				remove = g.button(rl.NewRectangle(157, 546, 129, 43), "Quitar", false, unequipPrompt)
				copyLook = g.button(rl.NewRectangle(296, 546, 234, 43), "Copiar al vestuario", false, copyLookPrompt)
				if m.notice == "" {
					hint := "Páginas    RePág / AvPág"
					if prompts.row != 0 {
						hint = "Páginas    L1 / R1"
					}
					centered(g.body, hint, 662, 559, 14, .2, hudMetal)
				} else {
					lines := consoleReplyLines(m.notice, func(s string) bool {
						return rl.MeasureTextEx(g.body, s, 14*1.16, .1).X <= 242
					})
					n := min(len(lines), 3)
					for i, line := range lines[:n] {
						centered(g.body, fittedLabel(g.body, line, 242, 14), 662, 559+float32(2*i-n+1)*9, 14, .1, gold)
					}
				}
			}
			label, enabled := m.action(v)
			activate = g.button(rl.NewRectangle(793, 546, 253, 43), label, enabled, confirmPrompt)
		})
	})
	var err error
	switch {
	case back || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight):
		if m.confirm == 0 {
			return true
		}
		m.confirm = 0
	case activate || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown):
		err = m.activate(s)
	case m.confirm != 0:
		return false
	case chest || menuPress(rl.KeyTab, rl.GamepadButtonRightThumb):
		err = m.openChest(s)
	case fit || menuPress(rl.KeyT, rl.GamepadButtonLeftThumb):
		err = m.openFitting(s)
	case refine || menuPress(rl.KeyF, rl.GamepadButtonMiddleLeft):
		err = m.openRefinery(s)
	case remove || menuPress(rl.KeyQ, rl.GamepadButtonRightFaceLeft):
		err = m.remove(s)
	case copyLook || menuPress(rl.KeyR, rl.GamepadButtonRightFaceUp):
		if slices.Max(m.worn[:rkassets.ArmorSlots]) != 0 {
			err = m.applyLook(s)
			m.notice = "Apariencia guardada en el vestuario."
		} else {
			m.notice = "Equipa un arma o una pieza de armadura para copiar su aspecto."
		}
	}
	if err != nil {
		m.notice = err.Error()
	}
	return false
}
