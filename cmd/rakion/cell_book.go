package main

import (
	"fmt"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const cellsPerPage = 6

func cellLabel(class string) string {
	if kind, ok := rkassets.LookupCell(class); ok {
		return kind.Name
	}
	if class == "golem-event" {
		return "Gólem de evento"
	}
	return class
}

func cellPage(selected, step, count int) int {
	pages := (count + cellsPerPage - 1) / cellsPerPage
	page := cycleIndex(selected/cellsPerPage, step, pages)
	return min(count-1, page*cellsPerPage+selected%cellsPerPage)
}

func (s *scene) cellBook(g *gallery, p displaySettings, roster []cellTraining, selected, slot *int, notice *string) bool {
	const width, height int32 = 926, 560
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(p.scale(w, h, 958, 592), w/946, h/580)
	if scale <= 0 {
		return false
	}
	offset := rl.NewVector2((w-float32(width)*scale)/2, (h-float32(height)*scale)/2)
	mouse := rl.Vector2Scale(rl.Vector2Subtract(rl.GetMousePosition(), offset), 1/scale)
	click := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	before, prevSlot := *selected, *slot
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		*selected = cycleIndex(*selected, -1, len(roster))
	}
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		*selected = cycleIndex(*selected, 1, len(roster))
	}
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		*slot = cycleIndex(*slot, -1, len(s.cellTeam))
	}
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		*slot = cycleIndex(*slot, 1, len(s.cellTeam))
	}
	for i, key := range [...]int32{rl.KeyOne, rl.KeyTwo, rl.KeyThree} {
		if rl.IsKeyPressed(key) {
			*slot = i
		}
	}
	rl.BeginDrawing()
	menuBackdrop(g)
	rl.BeginMode2D(rl.Camera2D{Offset: offset, Zoom: scale})
	defer rl.EndDrawing()
	defer rl.EndMode2D()
	fieldPlate(0, 0, width, height)
	wheel := rl.GetMouseWheelMove()
	onCards := rl.CheckCollisionPointRec(mouse, rl.NewRectangle(28, 90, 870, 130))
	if campaignControl(mouse, 28, 133, 35, 40, "←", false) || menuPress(rl.KeyPageUp, rl.GamepadButtonLeftThumb) || onCards && wheel > 0 {
		*selected = cellPage(*selected, -1, len(roster))
	}
	if campaignControl(mouse, 863, 133, 35, 40, "→", false) || menuPress(rl.KeyPageDown, rl.GamepadButtonRightThumb) || onCards && wheel < 0 {
		*selected = cellPage(*selected, 1, len(roster))
	}
	first := *selected / cellsPerPage * cellsPerPage
	end := min(first+cellsPerPage, len(roster))
	card := func(i int) rl.Rectangle { return rl.NewRectangle(76+float32(i-first)*130, 96, 124, 124) }
	seat := func(i int) rl.Rectangle { return rl.NewRectangle(28+float32(i)*292, 372, 286, 65) }
	if click {
		for i := first; i < end; i++ {
			if rl.CheckCollisionPointRec(mouse, card(i)) {
				*selected = i
			}
		}
		for i := range s.cellTeam {
			if rl.CheckCollisionPointRec(mouse, seat(i)) {
				*slot = i
			}
		}
	}
	if *selected != before || *slot != prevSlot {
		*notice = ""
	}
	c := &roster[*selected]
	uiText("CAMPAÑA    /    BESTIARIO", 28, 18, 14, gold)
	uiText("Criaturas", 26, 37, 36, ink)
	uiText(fmt.Sprintf("Capacidad   %d CP", c.capacity), 262, 52, 16, hudMetal)
	pages := "Re Pág / Av Pág"
	if prompts.row != 0 {
		pages = "L3 / R3"
	}
	uiText(fmt.Sprintf("%d / %d   ·   %s", first/cellsPerPage+1, (len(roster)+cellsPerPage-1)/cellsPerPage, pages), 513, 52, 14, bronze)
	verticalPrompt.draw(756, 48, 26, ink)
	uiText("Elegir criatura", 791, 52, 15, ink)
	for i := first; i < end; i++ {
		cell := &roster[i]
		r := card(i)
		tint := hudMetal
		if i == *selected {
			tint = gold
			rl.DrawRectangleGradientV(int32(r.X), int32(r.Y), int32(r.Width), 124, rl.Fade(iron, .42), rl.Fade(bronze, .46))
		} else if rl.CheckCollisionPointRec(mouse, r) {
			tint = ink
			rl.DrawRectangleRec(r, rl.Fade(iron, .81))
		}
		cx := r.X + r.Width/2
		s.hudArt.drawCell(cell.Class, rl.NewRectangle(cx-34, r.Y+4, 68, 68), true)
		name := cellLabel(cell.Class)
		size := int32(15)
		for size > 12 && textWidth(name, size) > 119 {
			size--
		}
		uiText(name, int32(cx)-textWidth(name, size)/2, 170, size, tint)
		if slot := slices.Index(s.cellTeam[:], cell.Class); slot >= 0 {
			uiText(fmt.Sprintf("%d", slot+1), int32(r.X)+7, 100, 14, gold)
		}
		level := fmt.Sprintf("Nv. %d", cell.unlocked)
		uiText(level, int32(cx)-textWidth(level, 14)/2, 191, 14, ink)
		rl.DrawRectangle(int32(r.X), 218, int32(r.Width), 2, tint)
	}

	delta := 0
	if campaignControl(mouse, 624, 254, 40, 37, "-", false) || menuPress(rl.KeyMinus, rl.GamepadButtonLeftTrigger1) {
		delta--
	}
	if campaignControl(mouse, 771, 254, 40, 37, "+", false) || menuPress(rl.KeyEqual, rl.GamepadButtonRightTrigger1) {
		delta++
	}
	if !onCards && wheel > 0 {
		delta++
	} else if !onCards && wheel < 0 {
		delta--
	}
	if campaignControl(mouse, 821, 254, 76, 37, "Máx.", false) || menuPress(rl.KeyM, rl.GamepadButtonRightFaceUp) {
		delta = c.available() - c.level
		*notice = ""
	}
	if delta != 0 {
		*notice = ""
		if c.level+delta > c.unlocked {
			*notice = "Gana etapas con esta criatura equipada para desbloquear otro nivel."
		}
		c.level = min(c.unlocked, max(1, c.level+delta))
	}
	cell := c.spawn()
	label := fmt.Sprintf("Nivel %d", c.level)
	uiText(label, 718-textWidth(label, 17)/2, 262, 17, gold)
	keys := "Nivel de invocación    ·    - / +    ·    M"
	if prompts.row != 0 {
		keys = "Nivel de invocación    ·    L1 / R1    ·    Y"
	}
	uiText(keys, 624, 230, 14, hudMetal)
	earned, need := c.progress()
	prog := fmt.Sprintf("%d / %d EXP para el nivel %d", earned, need, c.unlocked+1)
	if c.unlocked == rkassets.CellLevelCap {
		prog = "Nivel máximo alcanzado"
	}
	uiText(prog, 28, 231, 15, ink)
	hudMeter(29, 258, 278, 6, earned, need, bronze, gold)
	uiText(fmt.Sprintf("Vida    %d      Golpe    %d", cell.Energy, alliedDamage(cell)), 28, 282, 16, ink)
	tint := gold
	if cell.SummonCP > c.capacity {
		tint = rl.NewColor(252, 151, 113, 255)
	}
	uiText(fmt.Sprintf("%d CP", cell.SummonCP), 359, 248, 25, tint)
	uiText("Coste de invocación", 359, 282, 15, hudMetal)
	rl.DrawRectangle(28, 319, width-56, 1, rl.Fade(hudMetal, .38))
	uiText("EQUIPO DE CAMPAÑA", 28, 340, 15, gold)
	horizontalPrompt.draw(750, 333, 26, ink)
	uiText("Elegir ranura", 787, 339, 15, ink)
	for i, name := range s.cellTeam {
		r := seat(i)
		rl.DrawRectangleRec(r, rl.Fade(iron, .84))
		if *slot == i {
			rl.DrawRectangleLinesEx(r, 1, bronze)
			rl.DrawRectangle(int32(r.X), int32(r.Y), 3, 65, gold)
		}
		s.hudArt.drawCell(name, rl.NewRectangle(r.X+9, r.Y+7, 51, 51), true)
		uiText(fmt.Sprintf("0%d   %s", i+1, strings.ToUpper(cellLabel(name))), int32(r.X)+72, 383, 16, ink)
		level := max(1, s.cellLevels[i])
		text := fmt.Sprintf("Nivel %d", level)
		for j := range roster {
			t := &roster[j]
			if t.Class != name {
				continue
			}
			if t.Stats[0].SummonCP > t.capacity {
				text = "Faltan CP de capacidad"
			} else if level > t.available() {
				text = fmt.Sprintf("Nivel %d con este héroe", t.available())
			}
		}
		uiText(text, int32(r.X)+72, 406, 14, hudMetal)
	}
	note := *notice
	if note == "" {
		note = "Cada victoria da EXP a las tres criaturas equipadas, aunque no las invoques."
		if c.Stats[0].SummonCP > c.capacity {
			note = "Aumenta la capacidad de CP del héroe para invocar esta criatura."
		} else if cell.SummonCP > c.capacity {
			note = fmt.Sprintf("Con los CP de este héroe entrará en nivel %d. Se conservará tu elección.", c.available())
		}
	}
	uiText(note, 28, 454, 16, gold)
	if campaignControl(mouse, 703, 496, 194, 40, "Equipar", true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
		*notice = s.setTrainedCell(*slot, c)
	}
	confirmPrompt.draw(725, 502, 27, iron)
	back := campaignControl(mouse, 28, 496, 150, 40, "Volver", false)
	backPrompt.draw(40, 502, 27, ink)
	return back || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight)
}
