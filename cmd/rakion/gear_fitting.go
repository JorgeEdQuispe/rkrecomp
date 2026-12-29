package main

import (
	"errors"
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// The mannequin owns its meshes, playback and weapons. It never replaces
// the live actor or writes to the wardrobe, equipment or inventory.
type gearFitting struct {
	actor               *geometry
	effects             gearEffects
	item                rkassets.GearItem
	actual, level, slot int
	repeat              menuRepeat
	detail              bool
}

func (m *gearMarket) closeFitting() {
	if m.fitting != nil {
		m.fitting.actor.unload()
		m.fitting = nil
	}
}

func (m *gearMarket) openFitting(s *scene) error {
	if m.confirm != 0 || m.smith != nil && m.smith.confirm {
		return errors.New("cancela la compra para usar el probador")
	}
	if s.actor == nil || s.actor.class == nil || s.classIndex() != m.profile.index {
		return errors.New("elige el personaje de la armería")
	}
	v := m.offers()[m.row]
	piece := m.offerCopy(v.ID)
	slot := m.slot
	if m.smith != nil {
		piece = m.smith.piece
		for i, id := range m.worn {
			if id == piece.ID && m.wornCopy(m.worn, i) == piece {
				slot = i
				break
			}
		}
	}
	kit := m.worn
	kit[slot] = v.ID
	style := s.actor.style
	body := s.smc
	for i, id := range kit[:rkassets.ArmorSlots] {
		if id == 0 {
			continue
		}
		style[i] = m.byID[id].ArmorItem
		if i == rkassets.BodyArmor {
			body = style[i].Model
		}
	}
	actor, err := loadGeometry(s.actor.actorPack, body, false, "", style)
	if err != nil {
		return err
	}
	if actor.class != s.actor.class || actor.motion == nil || actor.weapons[0].MeshCount == 0 || actor.weapons[1].MeshCount == 0 {
		actor.unload()
		return errors.New("no se pudo montar la pieza en el probador")
	}
	weapon := s.actor.weaponSlot
	if v.Slot >= rkassets.PrimarySkin && v.Slot < rkassets.ArmorSlots {
		weapon = v.Slot - rkassets.PrimarySkin
	}
	actor.equip(weapon)
	actor.applyShader(s.shader)
	actor.setTextureFilter(s.filter)
	m.closeFitting()
	actual := m.bag.refined[piece].Level
	m.fitting = &gearFitting{actor: actor, item: v, actual: actual, slot: slot}
	m.tryTier(actual)
	return nil
}

func (m *gearMarket) tryTier(level int) {
	f := m.fitting
	level = max(0, min(rkassets.GoldUpgradeLimit, level))
	kit := m.worn
	kit[f.slot] = f.item.ID
	effects := m.effects(kit)
	old := refinedGear(f.item, m.bag.refined[m.wornCopy(kit, f.slot)].Level)
	next := refinedGear(f.item, level)
	for i, v := range old.Bonus {
		effects.stats[i] += next.Bonus[i] - v
	}
	if f.slot < len(effects.tiers) {
		effects.tiers[f.slot] = level
	}
	f.level, f.effects = level, effects
}

func (g *gallery) tryOn(s *scene) {
	m := &g.market
	f := m.fitting
	if rl.IsWindowFocused() {
		dx := wardrobeAxis(gamepadMotion().walk.X, rl.KeyLeft, rl.KeyRight)
		if f.repeat.held(dx, 0, rl.GetTime()) {
			m.tryTier(f.level + dx)
		}
		if wheel := rl.GetMouseWheelMove(); wheel > 0 {
			m.tryTier(f.level + 1)
		} else if wheel < 0 {
			m.tryTier(f.level - 1)
		}
	}
	var close, change, detail bool
	g.sizedFrame(1030, 665, func(scale float32) {
		layout := outfitView
		if f.detail {
			layout = pieceView
		}
		previous := g.armorSlot
		g.armorSlot = f.item.Slot
		g.preview(s, layout, scale)
		g.armorSlot = previous
	}, func() {
		left := g.width * .45
		rl.DrawRectangleGradientH(int32(left)-61, 0, 62, int32(g.height)+1, rl.Blank, rl.Fade(iron, .94))
		rl.DrawRectangle(int32(left), 0, int32(g.width-left)+1, int32(g.height)+1, rl.Fade(iron, .94))
		g.chrome("Probador", f.actor.class.label+"    /    Vista previa sin compras")
		g.panel(left+(g.width-left-442)/2, (g.height-534)/2, func() {
			v := f.item
			fieldPlate(0, 0, 442, 148)
			g.numberedIcon(v.Icon, rl.NewRectangle(14, 9, 64, 64))
			lettering(g.body, fittedLabel(g.body, v.Name, 334, 21), 90, 14, 21, .2, ink)
			line := fmt.Sprintf("%s   ·   Nivel %d   ·   %d de oro", slotTitle(f.slot), v.Level, v.Gold)
			lettering(g.body, line, 90, 46, 15, .1, hudMetal)
			horizontalPrompt.draw(14, 75, 23, bronze)
			lettering(g.body, "REFINAMIENTO", 46, 79, 13, 1.3, bronze)
			rightText(g.body, fmt.Sprintf("Nivel de la pieza  +%d", f.actual), 427, 78, 14, .2, hudMetal)
			for lv := 0; lv <= rkassets.GoldUpgradeLimit; lv++ {
				x := float32(13 + lv*38)
				if g.button(rl.NewRectangle(x, 104, 35, 32), fmt.Sprint(lv), lv == f.level) {
					m.tryTier(lv)
				}
				if lv > 0 {
					rl.DrawRectangle(int32(x)+3, 136, 29, 2, tierColor(lv))
				}
			}
			fieldPlate(0, 158, 442, 376)
			g.panel(34, 167, func() {
				g.gearTable(fmt.Sprintf("A  +%d", f.level), m.compare(m.worn), m.statsWith(f.effects))
			})
		})
		zoom := "Detalle"
		if f.detail {
			zoom = "Cuerpo entero"
		}
		rotatePrompt.draw(18, g.height-46, 25, ink)
		lettering(g.body, "Girar", 50, g.height-41, 14, .2, ink)
		if f.item.Slot < rkassets.ArmorSlots {
			detail = g.button(rl.NewRectangle(107, g.height-53, 166, 40), zoom, false, detailPrompt)
		}
		change = g.button(rl.NewRectangle(282, g.height-53, 164, 40), "Cambiar arma", false, unequipPrompt)
		close = g.button(rl.NewRectangle(g.width-168, g.height-53, 144, 40), "Volver", false, backPrompt)
	})
	switch {
	case close || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || menuPress(rl.KeyT, rl.GamepadButtonLeftThumb) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown):
		m.closeFitting()
	case change || menuPress(rl.KeyQ, rl.GamepadButtonRightFaceLeft):
		if !f.actor.changingWeapon() {
			f.actor.beginWeaponChange(1 - f.actor.weaponSlot)
		}
	case f.item.Slot < rkassets.ArmorSlots && (detail || menuPress(rl.KeyZ, rl.GamepadButtonRightFaceUp)):
		f.detail = !f.detail
	}
}
