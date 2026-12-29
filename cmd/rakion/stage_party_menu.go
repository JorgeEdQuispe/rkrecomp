package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type partyEditor struct {
	draft    partyLineup
	selected int
	teams    [4]rkassets.CellTeam
}

func (e *partyEditor) readTeam(s *scene, i int) error {
	number := e.draft.profiles[i]
	if number == 0 {
		e.teams[i] = s.cellTeam
		if !e.teams[i].Valid() {
			e.teams[i] = rkassets.DefaultCellTeam()
		}
		return nil
	}
	if !s.players.available(number, nil) {
		return fmt.Errorf("perfil no disponible para J%d", i+1)
	}
	team, err := loadCellTeam(s.players.directory(number - 1))
	e.teams[i] = team
	return err
}

func (e *partyEditor) cycleProfile(s *scene) error {
	l, i := &e.draft, e.selected
	l.profiles[i] = s.players.nextSeat(l.profiles[i], 1, l.profiles[1:l.count])
	return e.readTeam(s, i)
}

func newPartyEditor(s *scene, limit int) *partyEditor {
	l := partyLineup{count: 2, cells: [4]int{0, 0, 1, 2}}
	hero := max(0, s.classIndex())
	for i := 1; i < len(l.classes); i++ {
		l.classes[i] = (hero + i) % len(classes)
	}
	if s.level != nil && s.level.waves != nil && s.level.waves.party != nil {
		l = s.level.waves.party.lineup
		l.count = min(l.count, limit)
	}
	l.classes[0] = hero
	e := &partyEditor{draft: l, selected: 1}
	for i := 1; i < len(e.teams); i++ {
		if i >= l.count {
			e.draft.profiles[i] = 0
		}
		if err := e.readTeam(s, i); err != nil {
			e.draft.profiles[i] = 0
			e.readTeam(s, i)
		}
	}
	return e
}

func (b *campaignBook) editParty(s *scene, g *gallery, display displaySettings, index int) (play, watch bool) {
	const width, height = 1000, 620
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(display.scale(w, h, 1040, 656), w/1020, h/640)
	if scale <= 0 {
		return false, false
	}
	offset := rl.NewVector2((w-width*scale)/2, (h-height*scale)/2)
	mouse := rl.Vector2Scale(rl.Vector2Subtract(rl.GetMousePosition(), offset), 1/scale)
	rl.BeginDrawing()
	defer rl.EndDrawing()
	menuBackdrop(g)
	rl.BeginMode2D(rl.Camera2D{Zoom: scale, Offset: offset})
	defer rl.EndMode2D()
	e := b.party
	l := &e.draft
	limit := b.briefs[index].players
	uiText("CAMPAÑA   /   PANTALLA DIVIDIDA", 0, 6, 14, gold)
	uiText(fmt.Sprintf("%02d    %s", index+1, campaignNames[index]), 0, 34, 28, ink)
	fieldPlate(0, 88, 423, 433)
	fieldPlate(440, 88, 560, 433)
	uiText("JUGADORES", 20, 112, 15, hudMetal)
	if limit > 2 {
		if campaignControl(mouse, 201, 102, 40, 35, "−", false) || menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger2) {
			if l.count > 2 {
				l.count--
				l.profiles[l.count] = 0
				e.readTeam(s, l.count)
			}
		}
		if campaignControl(mouse, 363, 102, 40, 35, "+", false) || menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger2) {
			l.count = min(limit, l.count+1)
		}
	}
	uiText(fmt.Sprintf("%d   /   %d", l.count, limit), 273, 111, 17, gold)
	e.selected = min(e.selected, l.count-1)
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		e.selected = 1 + cycleIndex(e.selected-1, -1, l.count-1)
	}
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		e.selected = 1 + cycleIndex(e.selected-1, 1, l.count-1)
	}
	for i := 0; i < l.count; i++ {
		y := int32(155 + 83*i)
		rect := rl.NewRectangle(12, float32(y), 399, 74)
		if i > 0 && rl.CheckCollisionPointRec(mouse, rect) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			e.selected = i
		}
		if e.selected == i {
			rl.DrawRectangleGradientH(12, y, 399, 74, rl.Fade(bronze, .33), rl.Fade(bronze, .05))
			rl.DrawRectangleLinesEx(rect, 1.4, bronze)
		}
		uiText(fmt.Sprintf("J%d", i+1), 26, y+24, 18, partyColor(i))
		if g != nil {
			galleryArt(&g.portraits[l.classes[i]], rl.NewRectangle(0, 0, 64, 64), rl.NewRectangle(67, float32(y+7), 60, 60), rl.White)
		}
		name := "Perfil local"
		if s.players != nil {
			name = s.players.seatName(s.players.active + 1)
		}
		label := classes[l.classes[i]].label
		if i > 0 {
			name = s.players.seatName(l.profiles[i])
			cell := e.teams[i][l.cells[i]]
			label += "   ·   " + cellLabel(cell)
			s.hudArt.drawCell(cell, rl.NewRectangle(349, float32(y+14), 46, 46), true)
		}
		uiText(fittedLabel(uiFont, name, 200, 18), 143, y+13, 18, ink)
		uiText(fittedLabel(uiFont, label, 200, 14), 143, y+41, 14, hudMetal)
	}
	uiText("Cada perfil guarda su victoria. Los invitados no.", 20, 493, 14, hudMetal)
	j := e.selected
	team := e.teams[j]
	uiText(fmt.Sprintf("J%d    /    CLASE", j+1), 465, 111, 15, partyColor(j))
	uiText("←  →   Cambiar", 837, 111, 15, hudMetal)
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		l.classes[j] = cycleIndex(l.classes[j], -1, len(classes))
	}
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		l.classes[j] = cycleIndex(l.classes[j], 1, len(classes))
	}
	for i, c := range classes {
		x := int32(462 + 104*i)
		rect := rl.NewRectangle(float32(x), 143, 95, 112)
		if rl.CheckCollisionPointRec(mouse, rect) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			l.classes[j] = i
		}
		tint := hudMetal
		if i == l.classes[j] {
			tint = gold
			rl.DrawRectangleRec(rect, rl.Fade(bronze, .22))
			rl.DrawRectangleLinesEx(rect, 1.5, gold)
		}
		if g != nil {
			galleryArt(&g.portraits[i], rl.NewRectangle(0, 0, 64, 64), rl.NewRectangle(float32(x+13), 149, 69, 69), rl.White)
		}
		uiText(c.label, x+47-textWidth(c.label, 14)/2, 227, 14, tint)
	}
	uiText("CRIATURA", 465, 284, 15, hudMetal)
	uiText("Q / E   ·   L1 / R1", 819, 284, 15, hudMetal)
	if menuPress(rl.KeyQ, rl.GamepadButtonLeftTrigger1) {
		l.cells[j] = cycleIndex(l.cells[j], -1, len(team))
	}
	if menuPress(rl.KeyE, rl.GamepadButtonRightTrigger1) {
		l.cells[j] = cycleIndex(l.cells[j], 1, len(team))
	}
	for k, cell := range team {
		x := int32(462 + 174*k)
		if campaignControl(mouse, x, 313, 164, 38, cellLabel(cell), k == l.cells[j]) {
			l.cells[j] = k
		}
	}
	rl.DrawRectangle(464, 376, 511, 1, rl.Fade(bronze, .65))
	uiText(fmt.Sprintf("PERFIL DE J%d", j+1), 465, 398, 15, partyColor(j))
	profile := s.players.seatName(l.profiles[j])
	if campaignControl(mouse, 606, 386, 370, 39, "P / Y    ·    "+fittedLabel(uiFont, profile, 235, 17)+"    →", l.profiles[j] > 0) || menuPress(rl.KeyP, rl.GamepadButtonRightFaceUp) {
		b.loadError = ""
		if err := e.cycleProfile(s); err != nil {
			b.loadError = err.Error()
		}
	}
	uiText("J1   Teclado y ratón    ·    J2   IJKL, U/O, Intro", 465, 439, 15, ink)
	uiText("Los mandos se reparten entre los jugadores.", 465, 464, 15, ink)
	uiText("F5   Pasa el teclado al siguiente jugador sin mando.", 465, 489, 14, hudMetal)
	note := "↑ ↓   Elegir puesto    ·    Esc   Volver"
	if limit > 2 {
		note += "    ·    Re Pág / Av Pág o L2 / R2   Cambiar cantidad"
	}
	if b.loadError != "" {
		note = fittedLabel(uiFont, b.loadError, 960, 15)
	}
	uiText(note, 0, 536, 15, hudMetal)
	if campaignControl(mouse, 0, 570, 192, 44, "Volver    Esc / B", false) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
		b.party = nil
		b.loadError = ""
		return false, false
	}
	watch = campaignControl(mouse, 207, 570, 380, 44, fmt.Sprintf("Ver guía con %d arqueras    G / X", limit), false) || menuPress(rl.KeyG, rl.GamepadButtonRightFaceLeft)
	play = campaignControl(mouse, 628, 570, 372, 44, fmt.Sprintf("Jugar con %d personas    Intro / A", l.count), true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
	return play, watch
}
