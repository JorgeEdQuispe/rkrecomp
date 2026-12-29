package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

var hallNotes = [...]struct{ role, tactic string }{
	{"Artes arcanas", "Alterna el bastón con la magia de la maza."},
	{"Combate cercano", "Domina la distancia con espada y daga."},
	{"Ataque veloz", "Acorta distancias o lanza el shuriken."},
	{"Tiro de precisión", "Tensa el arco y suelta al apuntar."},
	{"Armas pesadas", "Golpea con el martillo o lanza el hacha."},
}

func (g *gallery) hallBackdrop() {
	w, h := int32(g.width)+1, int32(g.height)+1
	shade := rl.NewColor(14, 23, 29, 252)
	// A continuous scrim follows the text, leaving the courtyard and
	// the space on the right of the character completely open.
	rl.DrawRectangleGradientH(0, 0, w*7/10, h, shade, rl.Blank)
	rl.DrawRectangleGradientH(0, 0, w/2, h, rl.Fade(shade, .62), rl.Blank)
	rl.DrawRectangleGradientV(0, 0, w, 122, shade, rl.Blank)
	rl.DrawRectangleGradientV(0, h-198, w, 198, rl.Blank, shade)
}

func (g *gallery) hallTab(x, width float32, label string, shortcut inputPrompt, active bool) bool {
	rect := rl.NewRectangle(x, 10, width, 56)
	hover := rl.CheckCollisionPointRec(g.mouse, rect)
	tint := ink
	if active || hover {
		tint = gold
		rl.DrawRectangleGradientH(int32(x), 61, int32(width), 2, gold, rl.Fade(gold, .08))
	}
	lettering(g.body, label, x, 32, 19, .3, tint)
	shortcut.draw(x+rl.MeasureTextEx(g.body, label, 19*1.16, .3).X+9, 30, 26, ink)
	return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

func (g *gallery) hallLoadout(actor *geometry, index int, x float32) (change, inspect bool) {
	y := min(g.height*.44-120, g.height-446)
	note := hallNotes[index]
	rl.DrawRectangle(int32(x), int32(y)+9, 36, 2, gold)
	heading := fmt.Sprintf("SALA DE HÉROES    /    %02d", index+1)
	if p := &g.profile.draft; p.growth != nil && g.profile.problem == "" {
		heading = fmt.Sprintf("CAMPAÑA    /    NIVEL %d", p.level())
		if n := p.available(); n > 0 {
			heading += fmt.Sprintf("    /    %d PTOS. LIBRES", n)
		}
	}
	lettering(g.body, heading, x+47, y, 14, 1.6, gold)
	lettering(g.display, actor.class.label, x-3, y+19, 74, -.9, ink)
	lettering(g.body, strings.ToUpper(note.role), x+2, y+110, 17, 2, gold)
	lettering(g.body, note.tactic, x+2, y+140, 16, .15, ink)

	lettering(g.body, "ARMAS", x, y+191, 13, 1.3, gold)
	shortcut := func(left, width float32, icon inputPrompt, label string) bool {
		r := rl.NewRectangle(x+left, y+181, width, 32)
		hover := rl.CheckCollisionPointRec(g.mouse, r)
		tint := ink
		if hover {
			tint = gold
			rl.DrawRectangleRec(r, rl.Fade(iron, .55))
		}
		icon.draw(r.X+5, y+185, 25, tint)
		lettering(g.body, label, r.X+36, y+190, 14, .15, tint)
		return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	}
	change = shortcut(71, 108, hallWeaponPrompt, "Alternar")
	inspect = shortcut(187, 151, hallLabPrompt, "Movimientos")
	for slot, weapon := range actor.class.gear {
		r := rl.NewRectangle(x+float32(slot)*154, y+214, 146, 42)
		hover := rl.CheckCollisionPointRec(g.mouse, r)
		equipped := slot == actor.weaponSlot
		tint := ink
		if equipped || hover {
			tint = gold
			rl.DrawRectangleGradientH(int32(r.X), int32(r.Y), int32(r.Width), int32(r.Height), rl.Fade(bronze, .27), rl.Blank)
		}
		if !g.itemIcon(actor.style[rkassets.PrimarySkin+slot], rl.NewRectangle(r.X+1, r.Y+4, 32, 32)) {
			drawWeaponMark(int32(r.X)+17, int32(r.Y)+20, weapon.clipPrefix)
		}
		lettering(g.body, strings.ToUpper(weapon.label), r.X+38, r.Y+11, 14, .8, tint)
		if equipped {
			rl.DrawRectangle(int32(r.X), int32(r.Y+r.Height)-2, int32(r.Width)-12, 2, gold)
		}
		if hover && !equipped && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			change = true
		}
	}
	return change, inspect
}

func (g *gallery) hallRoster(index int, x float32) int {
	y := g.height - 146
	lettering(g.body, "ELEGIR CLASE", x, y-30, 14, 1.5, gold)
	horizontalPrompt.draw(x+139, y-38, 31, ink)
	picked := -1
	for j, class := range classes {
		cx := x + 35 + float32(j)*82
		r := rl.NewRectangle(cx-39, y-7, 78, 89)
		hover := rl.CheckCollisionPointRec(g.mouse, r)
		radius := float32(24)
		tint := rl.Fade(ink, .77)
		if j == index || hover {
			radius, tint = 29, gold
		}
		center := rl.NewVector2(cx, y+28)
		rl.DrawCircleV(center, radius+2, rl.Fade(iron, .83))
		galleryArt(&g.portraits[j], rl.NewRectangle(0, 0, 64, 64), rl.NewRectangle(cx-radius, center.Y-radius, radius*2, radius*2), rl.White)
		rl.DrawRing(center, radius, radius+1.5, 0, 360, 48, tint)
		if j == index {
			rl.DrawRing(center, radius+4, radius+6, 198, 342, 24, gold)
			rl.DrawPoly(rl.NewVector2(cx, center.Y-radius-4), 4, 4, 0, gold)
		}
		centered(g.body, class.label, cx, y+63, 14, .1, tint)
		if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			picked = j
		}
	}
	return picked
}

func (g *gallery) hallPlay(margin float32) bool {
	x, y := g.width-margin-224, g.height-103
	r := rl.NewRectangle(x, y, 224, 61)
	hover := rl.CheckCollisionPointRec(g.mouse, r)
	fill := rl.NewColor(150, 54, 31, 255)
	if hover {
		fill = rl.NewColor(184, 69, 37, 255)
	}
	// A notched banner echoes the red enamel of the Rakion crest.
	rl.DrawRectangleRec(r, fill)
	rl.DrawTriangle(rl.NewVector2(x, y), rl.NewVector2(x-15, y+61), rl.NewVector2(x, y+61), fill)
	rl.DrawRectangleGradientH(int32(x), int32(y), 224, 2, gold, bronze)
	lettering(g.display, "Jugar", x+17, y+5, 36, 0, ink)
	confirmPrompt.draw(x+170, y+11, 38, ink)
	rotatePrompt.draw(g.width/2-42, y+65, 24, ink)
	lettering(g.body, "Girar", g.width/2-12, y+69, 14, .1, ink)
	return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}
