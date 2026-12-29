package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func (c *gearChest) navigate(a *armory) {
	if !rl.IsWindowFocused() {
		c.pending = nil
	}
	if !rl.IsWindowFocused() || c.pending != nil {
		c.repeat.held(0, 0, rl.GetTime())
		return
	}
	walk := gamepadMotion().walk
	dx, dy := wardrobeAxis(walk.X, rl.KeyLeft, rl.KeyRight), wardrobeAxis(walk.Z, rl.KeyUp, rl.KeyDown)
	if c.repeat.held(dx, dy, rl.GetTime()) {
		if dx != 0 {
			c.list(a, cycleIndex(c.filter, dx, len(chestFilters)))
		} else if dy != 0 {
			c.selectRow(c.index + dy)
		}
	}
	switch wheel := rl.GetMouseWheelMove(); {
	case menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1):
		c.page(-1)
	case menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1):
		c.page(1)
	case wheel > 0:
		c.selectRow(c.index - 1)
	case wheel < 0:
		c.selectRow(c.index + 1)
	}
}

func (g *gallery) chestRows(c *gearChest) {
	a := g.market.armory
	horizontalPrompt.draw(14, 85, 26, bronze)
	for i, title := range chestFilters {
		if g.button(rl.NewRectangle(float32(48+i*126), 81, 120, 34), title, i == c.filter) && c.pending == nil {
			c.list(a, i)
		}
	}
	start := c.index / gearPageSize * gearPageSize
	for i := start; i < min(len(c.rows), start+gearPageSize); i++ {
		v := c.rows[i]
		item := c.catalog[v.ID]
		y := int32(126 + (i-start)*64)
		tint, click := supplyRow(g.mouse, 9, y, 539, 61, i == c.index)
		if click {
			c.selectRow(i)
		}
		if !g.numberedIcon(item.Icon, rl.NewRectangle(18, float32(y+5), 51, 51)) {
			hudSeal(43, y+30, 19, bronze)
		}
		name := itemTitle(item.Name, a.bag.refined[v].Level)
		lettering(g.body, fittedLabel(g.body, name, 318, 17), 82, float32(y+7), 17, .2, tint)
		label := slotTitle(item.Slot)
		if item.Slot == rkassets.Ring {
			label = fmt.Sprintf("Anillo   ·   Copia %d", v.Serial)
		}
		lettering(g.body, fmt.Sprintf("%s   ·   Nivel %d", label, item.Level), 82, float32(y+34), 14, .1, hudMetal)
		status, mark := "Libre", healMint
		if len(c.used[v]) > 0 {
			status, mark = "En uso", gold
		}
		rightText(g.body, status, 534, float32(y+8), 15, .1, mark)
		rightText(g.body, fmt.Sprintf("%d de oro", a.bag.purchases[v].resale()), 534, float32(y+33), 14, .1, bronze)
	}
	if len(c.rows) == 0 {
		line, hint := "Sin piezas en este filtro", "Usa las flechas para cambiar de grupo."
		if len(a.bag.purchases) == 0 {
			line, hint = "Tu caja está vacía", "Aquí verás el equipo que compres con oro."
		}
		hudSeal(278, 248, 36, bronze)
		centered(g.display, line, 278, 310, 28, .2, gold)
		centered(g.body, hint, 278, 353, 16, .1, hudMetal)
	}
}

func (g *gallery) chestCard(c *gearChest) {
	v := c.selected()
	if v.ID == 0 {
		centered(g.display, "Equipo del perfil", 242, 116, 31, .3, ink)
		centered(g.body, "La caja reúne las compras de las cinco clases.", 242, 183, 16, .1, hudMetal)
		centered(g.body, "Las piezas en uso quedan protegidas.", 242, 218, 16, .1, hudMetal)
		centered(g.body, "Al vender recuperas el 40% del precio pagado.", 242, 280, 16, .1, gold)
		centered(g.body, "El oro de la refinería se gasta al intentar la mejora.", 242, 315, 15, .1, hudMetal)
		return
	}
	bag := &g.market.bag
	tier := bag.refined[v]
	p := bag.purchases[v]
	item := refinedGear(c.catalog[v.ID], tier.Level)
	if !g.numberedIcon(item.Icon, rl.NewRectangle(19, 12, 83, 83)) {
		hudSeal(60, 55, 34, bronze)
	}
	name := itemTitle(item.Name, tier.Level)
	lettering(g.body, fittedLabel(g.body, name, 348, 21), 117, 23, 21, .1, gold)
	label := "Todas las clases"
	for _, class := range classes {
		if class.id == item.Class {
			label = class.label
			break
		}
	}
	lettering(g.body, fmt.Sprintf("%s   ·   Nivel %d", label, item.Level), 117, 60, 16, .2, ink)
	lettering(g.body, "ATRIBUTOS DE LA PIEZA", 19, 108, 13, 1.2, bronze)
	for i := 0; i < int(rkassets.AttributeCount)+2; i++ {
		x, y := int32(15+230*(i/6)), int32(135+27*(i%6))
		title, amount, unit := "", float32(0), ""
		switch i {
		case rkassets.AttackSpeed:
			title, amount = "Vel. de ataque", item.Bonus[i]
		case rkassets.AttributeCount:
			title, amount, unit = "Ahorro CP", float32(item.CPDiscount), "%"
		case rkassets.AttributeCount + 1:
			title, amount, unit = "Caos", float32(item.ChaosSeconds), " s"
		default:
			title, amount = attributeLabels[i].name, item.Bonus[i]
		}
		if i%2 == 0 {
			rl.DrawRectangle(x, y, 223, 27, rl.Fade(rl.Black, .28))
		}
		mark, value := hudMetal, "—"
		if amount != 0 {
			mark, value = hudAmber, statValue(i, amount)+unit
			if amount > 0 {
				mark, value = healMint, "+"+value
			}
		}
		lettering(g.body, fittedLabel(g.body, title, 141, 14), float32(x+6), float32(y+5), 14, .1, ink)
		rightText(g.body, value, float32(x+216), float32(y+5), 14, .1, mark)
	}
	owners := "Sin equipar"
	if used := c.equippedBy(v); used != "" {
		owners = used
	}
	lettering(g.body, "EN USO POR", 19, 311, 12, 1, bronze)
	lettering(g.body, fittedLabel(g.body, owners, 451, 16), 19, 333, 16, .1, ink)
	rl.DrawLine(18, 373, 462, 373, rl.Fade(bronze, .45))
	lettering(g.body, "Precio pagado", 19, 385, 15, .1, hudMetal)
	rightText(g.body, fmt.Sprintf("%d de oro", p.price), 461, 385, 16, .1, ink)
	lettering(g.body, "Reventa   ·   40%", 19, 414, 17, .1, gold)
	rightText(g.body, fmt.Sprintf("%d de oro", p.resale()), 461, 414, 18, .1, gold)
}

func (g *gallery) drawGearChest(s *scene) {
	m := &g.market
	c := m.chest
	c.navigate(m.armory)
	var cancel, confirm, sale bool
	g.sizedFrame(1080, 626, nil, func() {
		rl.DrawRectangle(0, 0, int32(g.width)+1, int32(g.height)+1, rl.Fade(iron, .52))
		g.panel((g.width-1056)/2, (g.height-600)/2, func() {
			fieldPlate(0, 0, 1056, 62)
			lettering(g.display, "Caja de equipo", 16, 7, 34, .2, ink)
			pieces := fmt.Sprintf("%d piezas", len(m.bag.purchases))
			if len(m.bag.purchases) == 1 {
				pieces = "1 pieza"
			}
			lettering(g.body, pieces+"   ·   "+classes[m.profile.index].label, 312, 21, 17, .1, bronze)
			rightText(g.body, fmt.Sprintf("%d de oro", m.bag.gold), 1037, 18, 22, .1, gold)
			fieldPlate(0, 72, 558, 454)
			fieldPlate(570, 72, 486, 454)
			if c.pending != nil {
				// The confirmation owns every click, even over the list.
				mouse := g.mouse
				g.mouse = rl.NewVector2(-100, -100)
				g.chestRows(c)
				g.mouse = mouse
			} else {
				g.chestRows(c)
			}
			g.panel(570, 72, func() { g.chestCard(c) })
			fieldPlate(0, 535, 1056, 65)
			if tx := c.pending; tx != nil {
				rl.DrawRectangle(0, 0, 1056, 600, rl.Fade(rl.Black, .68))
				g.panel(212, 166, func() {
					fieldPlate(0, 0, 632, 268)
					v := tx.Sale.Piece
					title := itemTitle(c.catalog[v.ID].Name, tx.Sale.Before.Level)
					if maxCopies(v.ID) > 1 {
						title += fmt.Sprintf("   ·   Copia %d", v.Serial)
					}
					centered(g.display, "¿Vender esta pieza?", 316, 16, 33, .3, ink)
					centered(g.body, fittedLabel(g.body, title, 584, 22), 316, 68, 22, .1, gold)
					centered(g.body, fmt.Sprintf("Recibes %d de oro   ·   Saldo final  %d", -tx.Gold, m.bag.gold-tx.Gold), 316, 112, 18, .1, healMint)
					explain := "La pieza saldrá de la caja. Esta venta es definitiva."
					if tx.Sale.Before != (polish{}) {
						explain = "Perderás el refinamiento y el oro invertido en mejorarlo."
					}
					centered(g.body, explain, 316, 153, 16, .1, hudAmber)
					cancel = g.button(rl.NewRectangle(22, 201, 214, 45), "Cancelar", false, backPrompt)
					confirm = g.button(rl.NewRectangle(321, 201, 289, 45), "Confirmar venta", true, confirmPrompt)
				})
				return
			}
			cancel = g.button(rl.NewRectangle(10, 546, 133, 43), "Volver", false, backPrompt)
			if c.notice != "" {
				lettering(g.body, fittedLabel(g.body, c.notice, 432, 15), 160, 559, 15, .1, gold)
			} else {
				verticalPrompt.draw(159, 552, 29, bronze)
				lettering(g.body, "Elegir", 195, 559, 16, .1, hudMetal)
				pages := max(1, (len(c.rows)+gearPageSize-1)/gearPageSize)
				centered(g.body, fmt.Sprintf("Página  %d / %d", c.index/gearPageSize+1, pages), 416, 558, 16, .1, ink)
				if pages > 1 {
					if g.button(rl.NewRectangle(285, 548, 48, 38), "<", false) {
						c.page(-1)
					}
					if g.button(rl.NewRectangle(501, 548, 48, 38), ">", false) {
						c.page(1)
					}
				}
			}
			if v := c.selected(); v.ID != 0 {
				if len(c.used[v]) == 0 {
					sale = g.button(rl.NewRectangle(606, 546, 168, 43), "Vender", false, refundPrompt)
				} else {
					centered(g.body, "En uso", 690, 557, 16, .3, hudMetal)
				}
				if m.byID[v.ID].ID > 0 {
					confirm = g.button(rl.NewRectangle(786, 546, 259, 43), "Ver en armería", true, confirmPrompt)
				} else {
					centered(g.body, "De otra clase", 915, 557, 16, .2, hudMetal)
				}
			}
		})
	})
	cancel = cancel || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight)
	confirm = confirm || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
	switch {
	case c.pending != nil:
		if cancel {
			c.pending = nil
		} else if confirm {
			m.confirmSale(s)
		}
	case cancel || menuPress(rl.KeyTab, rl.GamepadButtonRightThumb):
		m.chest = nil
	case confirm:
		m.showChestItem()
	case sale || menuPress(rl.KeyR, rl.GamepadButtonRightFaceLeft):
		c.requestSale(&m.bag)
	}
}
