package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A fallen participant in a one-life battle can still watch a teammate.
// Only the camera and radar move. Keep the fallen hero's body, weapons
// and contacts where they were when the player was eliminated.
func (a *arenaBattle) watchTeammate(next bool) {
	old := a.watching
	for step := 0; step < len(a.players); step++ {
		if step == 0 && next {
			continue
		}
		i := (old + step) % len(a.players)
		p := &a.players[i]
		if i == 0 || p.team != a.players[0].team || p.body.level.duel.playerHP <= 0 {
			continue
		}
		if i != old {
			view := a.players[0].body
			view.cameraFollowing = false
			view.yaw, view.pitch = p.body.yaw, restingPitch
			a.watching = i
			a.guide = arenaGuide{}
		}
		return
	}
}

func (s *scene) cameraSubject() *scene {
	if s.level != nil && s.level.waves != nil {
		m := s.level.waves
		if m.party != nil {
			return m.party.subject(m.seat)
		}
		if g := m.guest(); g != nil {
			return m.battle.players[g.watching].body
		}
		if a := m.battle; a != nil && m.seat == 0 && a.watching != 0 {
			return a.players[a.watching].body
		}
	}
	return s
}

// The arena has no campaign inventory. Expose the score and the three
// summons in the same panel, including on a gamepad.
func (a *arenaBattle) inventory(s *scene, display displaySettings, row *int) (bool, int) {
	rl.BeginDrawing()
	defer rl.EndDrawing()
	const width = 642
	height := int32(284 + 25*len(a.players))
	mouse, ok := s.beginResult(display, width, height)
	if !ok {
		return false, 0
	}
	defer rl.EndMode2D()
	fieldPlate(0, 0, width, height)
	uiText(battleLabel(a.mode)+"   /   "+s.mapName, 29, 21, 18, gold)
	clock := stageClock(max(0, a.field.data.Limit-int(a.field.elapsed)))
	uiText(clock, width-30-textWidth(clock, 17), 21, 17, ink)
	rl.DrawRectangle(28, 51, width-56, 1, rl.Fade(hudMetal, .4))
	a.table(68, 68, 25)
	y := height - 178
	uiText("Invocaciones", 29, y, 18, gold)
	points := fmt.Sprintf("%d CP", a.field.cp)
	uiText(points, width-30-textWidth(points, 17), y, 17, ink)
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) || menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		*row = (*row + 2) % 3
	} else if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) || menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		*row = (*row + 1) % 3
	}
	for i, cell := range a.field.data.Cells {
		label := fmt.Sprintf("%s   ·   %d CP", cellLabel(cell.Class), cell.SummonCP)
		if c := a.field.activeCell(i + 1); c != nil {
			label = fmt.Sprintf("%s   ·   %d HP", cellLabel(cell.Class), c.enemyHP)
		}
		if campaignControl(mouse, 29+int32(i)*198, y+32, 188, 42, label, *row == i) {
			return true, i + 1
		}
	}
	uiText("La salud se recupera en el mapa.", 29, y+86, 15, hudMetal)
	if campaignControl(mouse, 29, height-58, 165, 36, "Volver   Esc / B", false) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
		return true, 0
	}
	if a.watching > 0 {
		if campaignControl(mouse, width-243, height-58, 213, 36, "Cambiar aliado   A", true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
			a.watchTeammate(true)
			return true, 0
		}
	} else if campaignControl(mouse, width-243, height-58, 213, 36, "Invocar   Intro / A", true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
		return true, *row + 1
	}
	return false, 0
}
