package main

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

var armorLabels = [rkassets.ArmorSlots]string{"Casco", "Coraza", "Hombreras", "Brazales", "Arma principal", "Arma secundaria"}

func (g *gallery) itemIcon(item rkassets.ArmorItem, r rl.Rectangle) bool {
	return g.numberedIcon(item.Icon, r)
}

func (g *gallery) numberedIcon(icon int, r rl.Rectangle) bool {
	if g == nil || icon == 0 || g.texturePack == nil {
		return false
	}
	tex, ok := g.icons[icon]
	if !ok {
		ref := fmt.Sprintf("texturessv/item/%d.tex", icon)
		img, err := g.texturePack.TextureImage(ref)
		tex = new(rl.Texture2D)
		if err == nil {
			*tex = menuTexture(img)
			localTextures.bind(tex, ref, false)
		}
		g.icons[icon] = tex
	}
	galleryImage(*tex, rl.NewRectangle(0, 0, float32(tex.Width), float32(tex.Height)), r, rl.White)
	return tex.ID != 0
}

func armorChoices(s *scene, slot int) []rkassets.ArmorItem {
	base := "Sin pieza"
	if slot == rkassets.BodyArmor || slot >= rkassets.PrimarySkin {
		base = "Inicial"
	}
	return append([]rkassets.ArmorItem{{Name: base}}, s.wardrobe[s.actor.class.id][slot]...)
}

// Old profiles store just the body's SMC. Match it to the same visual item
// until the player explicitly equips a named catalog entry.
func currentArmor(s *scene, slot int, choices []rkassets.ArmorItem) int {
	item := s.actor.style[slot]
	if slot == rkassets.BodyArmor && item.ID == 0 && s.smc != s.actor.class.body() {
		if i := slices.IndexFunc(choices, func(a rkassets.ArmorItem) bool { return a.Model == s.smc }); i >= 0 {
			return i
		}
	}
	return max(0, slices.IndexFunc(choices, func(a rkassets.ArmorItem) bool { return a.ID == item.ID }))
}

type wardrobeOption struct {
	name string
	icon rkassets.ArmorItem
}

func (g *gallery) option(items []rkassets.ArmorItem, i int) wardrobeOption {
	if g.armorSlot < 0 {
		set := g.sets[i]
		return wardrobeOption{set.name, set.pieces[rkassets.BodyArmor]}
	}
	return wardrobeOption{items[i].Name, items[i]}
}

func (g *gallery) worn(s *scene, slot int) (int, wardrobeOption) {
	if slot >= 0 {
		items := armorChoices(s, slot)
		i := currentArmor(s, slot, items)
		return i, wardrobeOption{items[i].Name, items[i]}
	}
	for i, set := range g.sets {
		if set.equipped(s) {
			return i, wardrobeOption{set.name, set.pieces[rkassets.BodyArmor]}
		}
	}
	items := armorChoices(s, rkassets.BodyArmor)
	return -1, wardrobeOption{"Personalizado", items[currentArmor(s, rkassets.BodyArmor, items)]}
}

func (g *gallery) wardrobeCategory(s *scene, slot int) {
	g.armorSlot, g.notice = slot, ""
	i, _ := g.worn(s, slot)
	i = max(i, 0)
	row := i / wardrobeColumns
	g.collection = wardrobeCursor{row: row, column: i % wardrobeColumns, first: row, scroll: float32(row)}
	if slot < 0 {
		g.detailView = false
	}
}

func fittedLabel(font rl.Font, text string, width, size float32) string {
	if rl.MeasureTextEx(font, text, size*1.16, .2).X <= width {
		return text
	}
	r := []rune(text)
	for len(r) > 0 {
		r = r[:len(r)-1]
		if label := string(r) + "…"; rl.MeasureTextEx(font, label, size*1.16, .2).X <= width {
			return label
		}
	}
	return ""
}

func wardrobeTitle(slot int) string {
	if slot < 0 {
		return "Conjunto"
	}
	return armorLabels[slot]
}

func (g *gallery) wardrobeIcon(s *scene, slot int, item wardrobeOption, r rl.Rectangle) {
	if g.itemIcon(item.icon, r) {
		return
	}
	cx, cy := int32(r.X+r.Width/2), int32(r.Y+r.Height/2)
	switch {
	case slot >= rkassets.PrimarySkin:
		drawWeaponMark(cx, cy, s.actor.class.gear[slot-rkassets.PrimarySkin].clipPrefix)
	case item.name == "Sin pieza":
		rl.DrawCircleLines(cx, cy, 11, bronze)
		rl.DrawLine(cx-8, cy+8, cx+8, cy-8, bronze)
	default:
		galleryArt(&g.portraits[s.classIndex()], rl.NewRectangle(0, 0, 64, 64), r, ink)
	}
}

func (g *gallery) wardrobeTabs(s *scene, x, y, w float32) {
	lettering(g.body, "EQUIPO ACTUAL", x, y+3, 13, 1.4, gold)
	rightText(g.body, fmt.Sprintf("%02d  /  07", g.armorSlot+2), x+w-40, y+4, 13, 1, dim)
	next := g.armorSlot
	for i, prompt := range []inputPrompt{previousCategoryPrompt, nextCategoryPrompt} {
		bx, step := x+w-139, -1
		if i == 1 {
			bx, step = x+w-29, 1
		}
		button := rl.NewRectangle(bx, y-4, 31, 29)
		prompt.draw(bx, y-6, 31, ink)
		if rl.CheckCollisionPointRec(g.mouse, button) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			next = cycleIndex(g.armorSlot+1, step, rkassets.ArmorSlots+1) - 1
		}
	}
	left := x
	for offset := -1; offset <= 1; offset++ {
		slot := cycleIndex(g.armorSlot+1, offset, rkassets.ArmorSlots+1) - 1
		width := (w - 10) * .30
		active := offset == 0
		if active {
			width = (w - 10) * .40
		}
		r := rl.NewRectangle(left, y+29, width, 58)
		hot := rl.CheckCollisionPointRec(g.mouse, r)
		fill, label := rl.NewColor(32, 38, 41, 255), ink
		if active {
			fill, label = rl.NewColor(64, 55, 40, 255), gold
		} else if hot {
			fill = slate
		}
		rl.DrawRectangleRec(r, fill)
		if active {
			rl.DrawRectangle(int32(left), int32(r.Y+r.Height)-2, int32(width), 2, gold)
		}
		_, worn := g.worn(s, slot)
		side := min(float32(43), width*.26)
		g.wardrobeIcon(s, slot, worn, rl.NewRectangle(left+4, r.Y+(r.Height-side)/2, side, side))
		tx := left + side + 9
		available := width - side - 14
		title := wardrobeTitle(slot)
		if slot >= rkassets.PrimarySkin && available < 110 {
			title = []string{"Principal", "Secundaria"}[slot-rkassets.PrimarySkin]
		}
		lettering(g.body, fittedLabel(g.body, title, available, 15), tx, r.Y+9, 15, .2, label)
		lettering(g.body, fittedLabel(g.body, worn.name, available, 12), tx, r.Y+34, 12, .2, ink)
		if hot && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			next = slot
		}
		left += width + 5
	}
	if next != g.armorSlot {
		g.wardrobeCategory(s, next)
	}
}

func equippedCheck(x, y float32) {
	rl.DrawCircleV(rl.NewVector2(x, y), 9, gold)
	rl.DrawLineEx(rl.NewVector2(x-4, y), rl.NewVector2(x-1, y+3), 2, iron)
	rl.DrawLineEx(rl.NewVector2(x-1, y+3), rl.NewVector2(x+5, y-4), 2, iron)
}

func (g *gallery) wardrobeCard(s *scene, r rl.Rectangle, item wardrobeOption, focus, equipped bool) {
	top, bottom := rl.NewColor(50, 58, 60, 255), rl.NewColor(28, 34, 38, 255)
	if focus {
		top, bottom = rl.NewColor(90, 76, 52, 255), rl.NewColor(46, 41, 34, 255)
	}
	rl.DrawRectangleGradientV(int32(r.X), int32(r.Y), int32(r.Width), int32(r.Height), top, bottom)
	side := r.Width * .65
	g.wardrobeIcon(s, g.armorSlot, item, rl.NewRectangle(r.X+(r.Width-side)/2, r.Y+r.Height*.065, side, side))
	centered(g.body, fittedLabel(g.body, item.name, r.Width-12, 14), r.X+r.Width/2, r.Y+r.Height-25, 14, .2, ink)
	if focus {
		rl.DrawRectangleLinesEx(r, 2, gold)
	}
	if equipped {
		equippedCheck(r.X+r.Width-13, r.Y+13)
	}
}

// The grid is clipped in framebuffer coordinates; input and geometry remain
// in gallery units at every UI scale. Clipped cards never receive clicks.
func (g *gallery) wardrobeGrid(s *scene, r rl.Rectangle, items []rkassets.ArmorItem, count, worn int) {
	if count == 0 {
		return
	}
	c := &g.collection
	pitch := (r.Width + 7) / wardrobeColumns
	side := pitch - 7
	rows := (count + wardrobeColumns - 1) / wardrobeColumns
	visible := max(1, int((r.Height+7)/pitch))
	inside := rl.CheckCollisionPointRec(g.mouse, r)
	if rl.IsWindowFocused() {
		pad := gamepadMotion().walk
		dx := wardrobeAxis(pad.X, rl.KeyLeft, rl.KeyRight)
		dy := wardrobeAxis(pad.Z, rl.KeyUp, rl.KeyDown)
		if c.held(dx, dy, rl.GetTime()) {
			c.move(dx, dy, count)
		}
		wheel := rl.GetMouseWheelMove()
		if inside && wheel != 0 {
			step := 1
			if wheel > 0 {
				step = -1
			}
			c.move(0, step, count)
			c.first += step
		}
	} else {
		c.held(0, 0, rl.GetTime())
	}
	c.follow(count, visible, min(rl.GetFrameTime(), .12))
	scale := float32(rl.GetScreenWidth()) / g.width
	rl.BeginScissorMode(int32(r.X*scale), int32(r.Y*scale), int32(r.Width*scale+1), int32(r.Height*scale))
	defer rl.EndScissorMode()
	first := int(math.Floor(float64(c.scroll)))
	for row := first; ; row++ {
		top := r.Y + (float32(row)-c.scroll)*pitch
		if top >= r.Y+r.Height || rows <= visible && row >= rows {
			break
		}
		for col := 0; col < wardrobeColumns; col++ {
			i := catalogRow(row, rows)*wardrobeColumns + col
			if i >= count {
				break
			}
			card := rl.NewRectangle(r.X+float32(col)*pitch, top, side, side)
			if inside && rl.CheckCollisionPointRec(g.mouse, card) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				c.row, c.column = row, col
			}
			g.wardrobeCard(s, card, g.option(items, i), row == c.row && col == c.column, i == worn)
		}
	}
}

func (g *gallery) collectionPanel(s *scene, x, y, w float32) int {
	g.wardrobeTabs(s, x, y, w)
	count := len(g.sets)
	var items []rkassets.ArmorItem
	if g.armorSlot >= 0 {
		items = armorChoices(s, g.armorSlot)
		count = len(items)
	}
	title := wardrobeTitle(g.armorSlot)
	if g.armorSlot < 0 {
		title = "Conjuntos"
	}
	lettering(g.display, title, x, y+99, 30, 0, ink)
	browseGridPrompt.draw(x+w-111, y+103, 29, ink)
	rightText(g.body, "Explorar", x+w, y+110, 15, .2, ink)
	if count == 0 {
		lettering(g.body, "Sin conjuntos completos", x, y+158, 16, .2, dim)
		return -1
	}
	active, _ := g.worn(s, g.armorSlot)
	footer := g.height - 93
	grid := rl.NewRectangle(x, y+147, w, footer-y-163)
	g.wardrobeGrid(s, grid, items, count, active)
	i := g.collection.index(count)
	selected := g.option(items, i)
	rl.DrawRectangleGradientH(int32(x), int32(footer), int32(w), 1, bronze, rl.Fade(bronze, .25))
	status := "POR EQUIPAR"
	if i == active {
		status = "EN USO"
	}
	lettering(g.body, fmt.Sprintf("%s    /    %02d DE %02d", status, i+1, count), x, footer+11, 11, 1.1, bronze)
	lettering(g.body, fittedLabel(g.body, selected.name, w-164, 19), x, footer+30, 19, .2, ink)
	if g.armorSlot < 0 {
		parts := 4
		for _, weapon := range g.sets[i].pieces[rkassets.PrimarySkin:] {
			if weapon.ID != 0 {
				parts++
			}
		}
		note := []string{"Conserva tus armas", "Incluye un arma", "Incluye ambas armas"}[parts-4]
		lettering(g.body, fmt.Sprintf("%d piezas · %s", parts, note), x, footer+61, 13, .2, dim)
	}
	if i == active {
		equippedCheck(x+w-113, footer+38)
		rightText(g.body, "Equipado", x+w-12, footer+28, 16, .3, gold)
		return -1
	}
	if g.button(rl.NewRectangle(x+w-150, footer+18, 150, 42), "Equipar", true, confirmPrompt) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
		return i
	}
	return -1
}

func (g *gallery) dress(s *scene) (done bool) {
	step := 0
	if menuPress(rl.KeyQ, rl.GamepadButtonLeftTrigger1) {
		step--
	}
	if menuPress(rl.KeyE, rl.GamepadButtonRightTrigger1) {
		step++
	}
	if step != 0 {
		g.wardrobeCategory(s, cycleIndex(g.armorSlot+1, step, rkassets.ArmorSlots+1)-1)
	} else if menuPress(rl.KeyC, rl.GamepadButtonRightFaceLeft) {
		slot := -1
		if g.armorSlot < 0 {
			slot = rkassets.Helmet
		}
		g.wardrobeCategory(s, slot)
	}
	pick := -1
	layout := outfitView
	if g.detailView {
		layout = pieceView
	}
	g.frame(func(scale float32) { g.preview(s, layout, scale) }, func() {
		left := g.width * .45
		rl.DrawRectangleGradientH(int32(left)-62, 0, 63, int32(g.height)+1, rl.Blank, rl.Fade(iron, .96))
		rl.DrawRectangle(int32(left), 0, int32(g.width-left)+1, int32(g.height)+1, rl.Fade(iron, .96))
		g.chrome("Vestuario", s.actor.class.label+"   /   Arsenal")
		w := min(g.width-left-42, float32(700))
		pick = g.collectionPanel(s, left+(g.width-left-w)/2, max(float32(59), g.height*.085), w)
		if g.notice != "" {
			hudChip(g.notice, 24, int32(g.height)-90, 15, ink)
		}
		rotatePrompt.draw(24, g.height-47, 25, ink)
		lettering(g.body, "Girar", 55, g.height-42, 14, .2, ink)
		zoom := "Detalle"
		if g.detailView {
			zoom = "Cuerpo entero"
		}
		if g.button(rl.NewRectangle(108, g.height-53, 154, 38), zoom, false, detailPrompt) || menuPress(rl.KeyZ, rl.GamepadButtonRightFaceUp) {
			g.detailView = !g.detailView
		}
		done = g.button(rl.NewRectangle(272, g.height-53, 122, 38), "Volver", false, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight)
	})
	if !done && pick >= 0 {
		var err error
		if g.armorSlot < 0 {
			set := g.sets[pick]
			err = s.wearOutfit(set.body, set.outfit(s.actor.style), s.actor.weaponSlot, true)
		} else {
			err = s.equipArmor(g.armorSlot, armorChoices(s, g.armorSlot)[pick])
		}
		g.notice = ""
		if err != nil {
			g.notice = err.Error()
		}
	}
	return done
}
