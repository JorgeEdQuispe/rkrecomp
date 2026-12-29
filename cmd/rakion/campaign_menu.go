package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const stagesPerPage = 8

// A page turn preserves the position in the list. The final, incomplete
// page (if there is one) ends on the last available mission.
func campaignPage(index, delta int) int {
	pages := (len(campaignNames) + stagesPerPage - 1) / stagesPerPage
	page := cycleIndex(index/stagesPerPage, delta, pages)
	return min(len(campaignNames)-1, page*stagesPerPage+index%stagesPerPage)
}

func campaignControl(mouse rl.Vector2, x, y, w, h int32, label string, primary bool) bool {
	box := rl.NewRectangle(float32(x), float32(y), float32(w), float32(h))
	hover := rl.CheckCollisionPointRec(mouse, box)
	paper, border, letter := iron, bronze, ink
	if primary {
		paper, border, letter = gold, gold, iron
	}
	if hover {
		if primary {
			paper = ink
		} else {
			paper, letter = rl.ColorBrightness(iron, .14), gold
		}
		border = ink
	}
	rl.DrawRectangleRec(box, paper)
	rl.DrawRectangleLinesEx(box, 1.45, border)
	uiText(label, x+(w-textWidth(label, 16))/2, y+(h-16)/2-2, 16, letter)
	return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

func (b *campaignBook) title() string {
	if b.cleared == len(campaignNames) {
		return "¡Campaña completa!"
	}
	return "Campaña"
}

func (b *campaignBook) selectMission(s *scene, g *gallery, p displaySettings, selected *int) (confirm, back, guide bool) {
	if b.party != nil {
		confirm, guide = b.editParty(s, g, p, *selected)
		return confirm, false, guide
	}
	const width, height int32 = 1000, 620
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(p.scale(w, h, 1040, 656), w/1020, h/640)
	if scale <= 0 {
		return false, false, false
	}
	offset := rl.NewVector2((w-float32(width)*scale)/2, (h-float32(height)*scale)/2)
	mouse := rl.Vector2Scale(rl.Vector2Subtract(rl.GetMousePosition(), offset), 1/scale)
	click := rl.IsMouseButtonPressed(rl.MouseButtonLeft)
	wheel := rl.GetMouseWheelMove()
	previous := *selected
	const count = len(campaignNames)
	switch {
	case menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown):
		*selected = cycleIndex(*selected, 1, count)
	case menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp):
		*selected = cycleIndex(*selected, -1, count)
	case rl.IsKeyPressed(rl.KeyHome):
		*selected = 0
	case rl.IsKeyPressed(rl.KeyEnd):
		*selected = count - 1
	case menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) || menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1) || wheel < 0:
		*selected = campaignPage(*selected, 1)
	case menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) || menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1) || wheel > 0:
		*selected = campaignPage(*selected, -1)
	}
	confirm = menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
	back = menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight)
	rl.BeginDrawing()
	defer rl.EndDrawing()
	menuBackdrop(g)
	if g != nil && g.worldMap.ID != 0 {
		// Crop the map with the screen aspect, so the lobby artwork
		// remains visible without stretching its geography.
		srcW, srcH := float32(g.worldMap.Width), float32(g.worldMap.Height)
		fit := max(w/srcW, h/srcH)
		part := rl.NewRectangle((srcW-w/fit)/2, (srcH-h/fit)/2, w/fit, h/fit)
		galleryArt(&g.worldMap, part, rl.NewRectangle(0, 0, w, h), rl.Fade(rl.White, .52))
		rl.DrawRectangleGradientV(0, 0, int32(w), int32(h), rl.Fade(iron, .54), rl.Fade(iron, .81))
	}
	rl.BeginMode2D(rl.Camera2D{Zoom: scale, Offset: offset})
	defer rl.EndMode2D()
	uiText("CAMPAÑA LOCAL    /    STAGES", 0, 4, 14, gold)
	title := b.title()
	if g != nil && g.display.Texture.ID != 0 {
		lettering(g.display, title, -2, 24, 42, 0, ink)
	} else {
		uiText(title, 0, 22, 36, ink)
	}
	total := fmt.Sprintf("%d de %d superadas", b.cleared, count)
	if b.incomplete {
		total = "Historial parcial"
	}
	uiText(total, width-textWidth(total, 22), 11, 22, gold)
	earnings := fmt.Sprintf("Ganancias    %d oro    ·    %d EXP", b.earnedGold, b.earnedExp)
	uiText(earnings, width-textWidth(earnings, 15), 44, 15, ink)
	// All 48 segments are direct navigation targets. A missing or malformed
	// receipt is visually distinct from a confirmed, still-pending stage.
	for i, stage := range b.stages {
		x, right := int32(i)*width/int32(count), int32(i+1)*width/int32(count)
		tint := rl.NewColor(84, 88, 89, 255)
		if stage.Clears > 0 {
			tint = bronze
		}
		if b.unreadable[i] {
			tint = rl.NewColor(169, 84, 72, 255)
		}
		if rl.CheckCollisionPointRec(mouse, rl.NewRectangle(float32(x), 75, float32(right-x), 24)) {
			tint = ink
			if click {
				*selected = i
			}
		}
		if i == *selected {
			tint = gold
			rl.DrawPoly(rl.NewVector2(float32(x+right)/2, 76), 4, 4, 0, gold)
		}
		rl.DrawRectangle(x, 83, right-x-3, 7, tint)
	}
	fieldPlate(0, 110, 420, 408)
	fieldPlate(440, 110, 560, 408)
	if campaignControl(mouse, 18, 123, 36, 29, "←", false) {
		*selected = campaignPage(*selected, -1)
	}
	if campaignControl(mouse, 366, 123, 36, 29, "→", false) {
		*selected = campaignPage(*selected, 1)
	}
	start := *selected / stagesPerPage * stagesPerPage
	heading := fmt.Sprintf("MISIONES    %02d  -  %02d", start+1, min(start+stagesPerPage, count))
	uiText(heading, 210-textWidth(heading, 15)/2, 129, 15, gold)
	for i := start; i < min(start+stagesPerPage, count); i++ {
		y := int32(i-start)*43 + 163
		rect := rl.NewRectangle(10, float32(y), 400, 42)
		hover := rl.CheckCollisionPointRec(mouse, rect)
		if hover && click {
			*selected, confirm = i, true
		}
		color, num := ink, hudMetal
		if i == *selected {
			rl.DrawRectangleGradientH(10, y, 400, 42, rl.Fade(bronze, .45), rl.Fade(bronze, .12))
			rl.DrawRectangle(10, y, 4, 42, gold)
			num, color = gold, gold
		} else if hover {
			rl.DrawRectangleRec(rect, rl.Fade(ink, .1))
		}
		uiText(fmt.Sprintf("%02d", i+1), 24, y+11, 16, num)
		uiText(campaignNames[i], 65, y+10, 17, color)
		if n := b.briefs[i].players; n > 1 {
			uiText(fmt.Sprintf("%d J", n), 320, y+12, 14, partyColor(n-1))
		}
		if rank := b.stages[i].BestRank; rank != "" {
			rl.DrawPoly(rl.NewVector2(384, float32(y+21)), 4, 16, 0, bronze)
			uiText(rank, 384-textWidth(rank, 14)/2, y+12, 14, iron)
		} else if b.unreadable[i] {
			uiText("?", 379, y+11, 16, hudAmber)
		} else if b.next == i+1 {
			rl.DrawPoly(rl.NewVector2(384, float32(y+21)), 4, 5, 0, gold)
		}
	}
	if previous != *selected {
		b.loadError = ""
	}
	b.drawBrief(*selected)
	if n := b.briefs[*selected].players; n > 1 {
		label := fmt.Sprintf("Cooperativo 2–%d    D / Select", n)
		if n == 2 {
			label = "Cooperativo 2 J    D / Select"
		}
		if campaignControl(mouse, 421, 17, 272, 43, label, false) || menuPress(rl.KeyD, rl.GamepadButtonMiddleLeft) {
			b.party = newPartyEditor(s, n)
			b.loadError = ""
			return false, false, false
		}
	} else {
		uiText("Etapa individual", 490, 29, 16, hudMetal)
	}
	status := "↑ ↓  Elegir       ← →  Página       Rueda / L1 / R1  Cambiar página"
	if b.loadError != "" {
		status = b.loadError
		if lines := consoleReplyLines(status, func(line string) bool { return textWidth(line, 15) <= width }); len(lines) > 0 {
			status = lines[0]
		}
	}
	uiText(status, 1, 532, 15, ink)
	back = campaignControl(mouse, 0, 570, 166, 44, "Volver    Esc / B", false) || back
	guideLabel := fmt.Sprintf("Guía   ·   %s    G / X", classes[s.guideHero(1)].label)
	guide = campaignControl(mouse, 180, 570, 272, 44, guideLabel, false) || menuPress(rl.KeyG, rl.GamepadButtonRightFaceLeft)
	if b.next > 0 {
		label := fmt.Sprintf("Continuar  %02d    C / Y", b.next)
		if campaignControl(mouse, 499, 570, 235, 44, label, false) || menuPress(rl.KeyC, rl.GamepadButtonRightFaceUp) {
			*selected, confirm = b.next-1, true
		}
	}
	playLabel := fmt.Sprintf("Jugar  %02d    Intro / A", *selected+1)
	confirm = campaignControl(mouse, 748, 570, 252, 44, playLabel, true) || confirm
	return confirm, back, guide
}

func (b *campaignBook) drawBrief(i int) {
	stage, progress := b.briefs[i], b.stages[i]
	mode, objective := stage.mission(i + 1)
	uiText(fmt.Sprintf("ETAPA  %02d     /     %s", i+1, mode), 464, 128, 15, gold)
	if stage.limit > 0 {
		time := stageClock(stage.limit)
		uiText(time, 976-textWidth(time, 17), 126, 17, hudMetal)
	}
	uiText(campaignNames[i], 462, 155, 26, ink)
	uiText(objective, 464, 196, 15, ink)
	rl.DrawRectangle(464, 231, 512, 1, rl.Fade(bronze, .75))
	if len(stage.ranks) == 0 {
		uiText("No se pudo leer la tabla de recompensas.", 464, 255, 16, hudAmber)
	} else {
		for j, label := range []string{"Rango", stage.criterion(), "Oro", "EXP"} {
			uiText(label, []int32{474, 571, 799, 896}[j], 244, 14, gold)
		}
		for j, rank := range stage.ranks {
			y := int32(272 + j*30)
			color := ink
			if rank.Class == progress.BestRank {
				rl.DrawRectangle(464, y-3, 512, 29, rl.Fade(bronze, .25))
				color = gold
			} else if j%2 == 0 {
				rl.DrawRectangle(464, y-3, 512, 29, rl.Fade(ink, .045))
			}
			uiText(rank.Class, 492, y, 16, color)
			uiText(stage.threshold(rank.Value), 571, y, 16, color)
			uiText(fmt.Sprint(rank.Gold), 799, y, 16, color)
			uiText(fmt.Sprint(rank.Exp), 896, y, 16, color)
		}
	}
	rl.DrawRectangle(464, 432, 512, 1, rl.Fade(bronze, .75))
	switch {
	case b.unreadable[i]:
		uiText("Historial no disponible", 464, 445, 15, hudAmber)
		uiText("Puedes jugar sin borrar las partidas guardadas.", 464, 471, 15, ink)
	case progress.Clears == 0:
		uiText("Pendiente", 464, 445, 16, gold)
		uiText("Tu primera victoria quedará registrada aquí.", 464, 471, 15, hudMetal)
	default:
		uiText(fmt.Sprintf("Mejor rango  %s    ·    Mejor tiempo  %.1f s", progress.BestRank, progress.Best), 464, 445, 16, gold)
		uiText(fmt.Sprintf("%d victorias    ·    %d oro    ·    %d EXP", progress.Clears, progress.Gold, progress.Exp), 464, 471, 15, ink)
	}
}
