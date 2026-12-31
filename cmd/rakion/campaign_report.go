package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// A report only reads completed receipts. Opening the book or coming back
// from pause must never award the same clear for a second time.
type campaignReport struct {
	battle                                      *arenaBattle
	tutorial                                    *waveRun
	level                                       *geometry
	id, next, kills                             int
	seconds                                     float32
	reward                                      rkassets.StageRank
	saved, complete                             bool
	levelLabel, levelUp                         string
	name, title, progress, note, detail, notice string
}

func reportTime(seconds float32) string {
	tenths := int(seconds*10 + .5)
	return fmt.Sprintf("%s.%d", stageClock(tenths/10), tenths%10)
}

func (s *scene) stageReport() *campaignReport {
	g := s.level
	ended, saved := g.campaignResult()
	if ended && g.waves != nil && g.waves.battle != nil {
		return &campaignReport{level: g, battle: g.waves.battle}
	}
	if ended && g.waves != nil && g.waves.tutorial != nil {
		return &campaignReport{level: g, tutorial: g.waves}
	}
	id, name := g.campaignTitle()
	if !ended || id == 0 {
		return nil
	}
	b := s.readCampaignHistory(totalsOnly)
	r := &campaignReport{level: g, id: id, name: name, saved: saved}
	var brief stageBrief
	if t := g.tower; t != nil {
		r.kills, r.seconds, r.reward = t.room, t.elapsed, t.reward
		brief = stageBrief{mode: "timeattack", limit: t.data.Limit, ranks: t.data.Ranks}
	} else {
		m := g.waves
		r.kills, r.seconds, r.reward = m.kills, m.elapsed, m.reward
		brief = stageBrief{mode: m.data.Mode, limit: m.data.Limit, ranks: m.data.Ranks, protected: len(m.data.Protected)}
	}
	r.progress = fmt.Sprintf("%d de %d superadas", b.cleared, len(campaignNames))
	if b.incomplete {
		r.progress = "Historial parcial"
	}
	if r.reward.Class == "" {
		r.title = "Etapa perdida"
		_, r.detail = brief.mission(id)
		switch {
		case g.waves != nil && g.waves.party != nil && g.waves.party.alive() == 0:
			r.note = "El equipo se quedó sin vida."
		case g.duel.playerHP <= 0 && (g.waves == nil || g.waves.party == nil):
			r.note = "Te quedaste sin vida."
		case brief.mode == "guard":
			r.note = "La defensa de los aliados falló."
		case brief.mode == "butchery":
			r.note = "Faltaron bajas para alcanzar el mínimo."
		case r.seconds >= float32(brief.limit):
			r.note = "Se agotó el tiempo."
		default:
			r.note = "El objetivo quedó pendiente."
		}
		return r
	}
	r.title = "¡Victoria!"
	if !saved {
		r.note = "No se pudo guardar esta victoria."
		if g.waves != nil && g.waves.party != nil {
			if paid := g.waves.party.receipts.labels(); paid != "" {
				r.note = "Guardado para " + paid + ". Faltan otros perfiles."
			}
		}
		r.detail = "Revisa el espacio y los permisos de la carpeta. Pulsa Guardar antes de salir."
		return r
	}
	r.complete = b.cleared == len(campaignNames)
	r.next = b.next
	if s.actor != nil && s.actor.class != nil && !b.incomplete {
		index := s.classIndex()
		if growth, err := s.growthFor(index); err == nil {
			xp := b.credits[index].exp
			level := growth.Level(xp)
			r.levelLabel = fmt.Sprintf("%s   ·   Nivel %d", s.actor.class.label, level)
			if diff := level - growth.Level(xp-r.reward.Exp); diff > 0 {
				r.levelUp = fmt.Sprintf("Subiste de nivel    ·    +%d puntos en Héroes / Atributos", diff*3)
			}
		}
	}
	history := b.stages[id-1]
	switch {
	case r.complete:
		r.title = "¡Campaña completa!"
		r.note = fmt.Sprintf("Ganancias de campaña    %d oro    ·    %d EXP", b.earnedGold, b.earnedExp)
		r.detail = fmt.Sprintf("Superaste las %d etapas. Elige cualquier misión para mejorar tus marcas.", len(campaignNames))
	case b.incomplete:
		r.note = "Victoria guardada. No se pudo leer todo el historial."
		r.detail = "Puedes elegir otra misión en la lista de etapas."
	default:
		r.note = "Primera victoria guardada"
		if history.Clears > 1 {
			r.note = fmt.Sprintf("%d victorias    ·    Mejor rango %s    ·    Mejor tiempo %s", history.Clears, history.BestRank, reportTime(history.Best))
		}
		if r.next > 0 {
			r.detail = fmt.Sprintf("Siguiente pendiente    %02d   /   %s", r.next, campaignNames[r.next-1])
		}
	}
	return r
}

// Positive choices are campaign stage numbers.
const (
	reportWait = -iota
	reportArena
	reportStages
	reportCurrent
	reportArenas
	reportPause
	reportSave
	reportCopyCPU
	reportCPUTrack
	reportModes
	reportRematch
	reportTemple
)

// Only an unsuccessful write of this specific run may be retried.
// The stage controllers clear saveError immediately after a successful rename.
func (r *campaignReport) retrySave(s *scene) error {
	if r.battle != nil && r.level == s.level && r.battle.saveError != nil {
		return r.battle.saveRound(s)
	}
	ended, saved := s.level.campaignResult()
	if !ended || saved || s.level != r.level || r.reward.Class == "" {
		return nil
	}
	if t := s.level.tower; t != nil {
		if t.saveError != nil {
			t.saveVictory(s)
		}
		return t.saveError
	}
	m := s.level.waves
	if m.saveError != nil {
		m.saveVictory(s)
	}
	return m.saveError
}

func (r *campaignReport) primary() (int, string) {
	switch {
	case r.reward.Class == "":
		return r.id, "Reintentar"
	case !r.saved:
		return reportSave, "Guardar"
	case r.level != nil && r.level.waves != nil && r.level.waves.party != nil:
		return reportStages, "Ver etapas"
	case r.next > 0:
		return r.next, fmt.Sprintf("Continuar %02d", r.next)
	default:
		return reportStages, "Ver etapas"
	}
}

// Freeze the final camera and pose, including the wall fade. No combat input
// or timer advances while the result is open.
func (s *scene) beginResult(p displaySettings, panelWidth, panelHeight int32) (rl.Vector2, bool) {
	rl.ClearBackground(slate)
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	width, height := float32(panelWidth), float32(panelHeight)
	scale := min(p.scale(w, h, 760, 485), w/(width+32), h/(height+28))
	if scale <= 0 {
		return rl.Vector2{}, false
	}
	camera := s.lastCamera
	if camera.Fovy != 0 {
		shadow := s.actorShadow(s.activeActor(), s.playerDrawPos(), s.poseFacing(), camera)
		s.surface.draw(p, slate, func() { s.drawWorld(camera, shadow, 0) })
	}
	rl.DrawRectangleGradientV(0, 0, int32(w), int32(h), rl.Fade(iron, .36), rl.Fade(iron, .68))
	offset := rl.NewVector2((w-width*scale)/2, (h-height*scale)/2)
	mouse := rl.Vector2Scale(rl.Vector2Subtract(rl.GetMousePosition(), offset), 1/scale)
	rl.BeginMode2D(rl.Camera2D{Zoom: scale, Offset: offset})
	return mouse, true
}

func (r *campaignReport) draw(s *scene, p displaySettings) int {
	if r.battle != nil {
		return r.battle.result(s, p, r.notice)
	}
	if r.tutorial != nil {
		return r.tutorial.tutorialResult(s, p, r.notice)
	}
	rl.BeginDrawing()
	defer rl.EndDrawing()
	const width, height = 704, 404
	mouse, ok := s.beginResult(p, width, height)
	if !ok {
		return reportWait
	}
	defer rl.EndMode2D()
	fieldPlate(0, 0, width, height)
	accent := gold
	if !r.saved {
		accent = rl.NewColor(247, 157, 118, 255)
	}
	heading := fmt.Sprintf("CAMPAÑA     /     ETAPA %02d", r.id)
	coop := s.level.waves != nil && s.level.waves.party != nil
	if coop {
		heading = fmt.Sprintf("COOPERATIVO    /    ETAPA %02d", r.id)
	}
	uiText(heading, 28, 21, 14, hudMetal)
	if r.levelLabel != "" {
		uiText(r.levelLabel, (width-textWidth(r.levelLabel, 15))/2, 20, 15, gold)
	}
	uiText(r.progress, width-28-textWidth(r.progress, 15), 20, 15, hudMetal)
	rl.DrawRectangle(28, 50, width-56, 1, rl.Fade(hudMetal, .40))
	uiText(r.title, 26, 71, 37, accent)
	uiText(r.name, 29, 122, 21, ink)
	if coop {
		stats := "Bajas"
		allies := r.kills
		for i, slot := range s.level.waves.party.seats {
			stats += fmt.Sprintf("     J%d   %d", i+1, slot.kills)
			allies -= slot.kills
		}
		if allies > 0 {
			stats += fmt.Sprintf("     Aliados   %d", allies)
		}
		uiText(stats, 29, 149, 14, hudMetal)
	}
	r.drawRank(accent)
	rl.DrawRectangleGradientH(0, 171, width, 82, rl.Fade(rl.Black, .26), rl.Fade(rl.Black, .14))
	prizeGold, prizeExp := "+0", "+0"
	credited := r.saved
	if coop && s.level.waves.party.receipts.labels() != "" {
		credited = true
	}
	if credited {
		prizeGold, prizeExp = fmt.Sprintf("+%d", r.reward.Gold), fmt.Sprintf("+%d", r.reward.Exp)
	}
	if coop && credited {
		label := s.level.waves.party.receipts.labels()
		if label == "" {
			label = "J1"
		}
		uiText("Por perfil    "+label, 28, 234, 13, gold)
	}
	for i, item := range [...]struct{ title, value string }{
		{"TIEMPO", reportTime(r.seconds)}, {"BAJAS", fmt.Sprint(r.kills)}, {"ORO", prizeGold}, {"EXP", prizeExp},
	} {
		x := 28 + int32(i)*169
		if i > 0 {
			rl.DrawRectangle(x-20, 187, 1, 50, rl.Fade(hudMetal, .38))
		}
		uiText(item.title, x, 184, 13, hudMetal)
		tint := ink
		if i >= 2 && credited {
			tint = gold
		}
		uiText(item.value, x-1, 204, 26, tint)
	}
	if credited && r.reward.Class != "" && cellReward(r.reward.Exp) > 0 {
		uiText(fmt.Sprintf("+%d por criatura", cellReward(r.reward.Exp)), 535, 234, 13, gold)
	}
	uiText(r.note, 28, 261, 17, accent)
	detail := r.detail
	if r.notice != "" {
		detail = r.notice
	} else if r.levelUp != "" {
		uiText(r.levelUp, 28, 318, 15, healMint)
	}
	lines := consoleReplyLines(detail, func(line string) bool { return textWidth(line, 15) <= width-56 })
	for i, line := range lines[:min(2, len(lines))] {
		uiText(line, 28, 281+int32(i)*18, 15, ink)
	}
	primary, label := r.primary()
	step, x := int32(145), int32(28)
	if primary == reportStages || r.reward.Class == "" {
		step = 218
	}
	button := func(text string) bool {
		click := campaignControl(mouse, x, 342, step-10, 40, text, false)
		x += step
		return click
	}
	action := reportWait
	if button("Arena   F2 / B") || menuPress(rl.KeyF2, rl.GamepadButtonRightFaceRight) {
		action = reportArena
	}
	if primary != reportStages && button("Etapas   N / Y") || menuPress(rl.KeyN, rl.GamepadButtonRightFaceUp) {
		action = reportStages
	}
	if r.reward.Class != "" && button("Repetir   R / X") || menuPress(rl.KeyR, rl.GamepadButtonRightFaceLeft) {
		action = r.id
	}
	if campaignControl(mouse, x, 342, width-x-28, 40, label+"   Intro / A", true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
		action = primary
	}
	switch {
	case !rl.IsWindowFocused():
		return reportWait
	case menuPress(rl.KeyEscape, rl.GamepadButtonMiddleRight):
		return reportPause
	case rl.IsKeyPressed(rl.KeyF10):
		return reportCurrent
	case rl.IsKeyPressed(rl.KeyF1):
		return reportArenas
	case rl.IsKeyPressed(rl.KeyF9):
		if err := s.toggleControls(); err != nil {
			r.notice = "No se pudo guardar el perfil de controles."
		}
	case rl.IsKeyPressed(rl.KeyV) && s.effects != nil:
		s.effects.toggleMute()
	}
	if id := stageShortcut(); id != 0 {
		return id
	}
	return action
}

func (r *campaignReport) drawRank(accent rl.Color) {
	center := rl.NewVector2(609, 110)
	for _, side := range []int32{-1, 1} {
		for i := int32(0); i < 3; i++ {
			y := int32(center.Y) - 6 + 6*i
			rl.DrawLine(609, y, 609+side*(77-9*i), y, rl.Fade(accent, .75))
		}
	}
	rl.DrawPoly(center, 4, 54, 0, accent)
	rl.DrawPoly(center, 4, 52, 0, iron)
	rl.DrawPolyLines(center, 4, 47, 0, bronze)
	glyph := r.reward.Class
	if glyph == "" {
		glyph = "×"
	}
	uiText(glyph, 609-textWidth(glyph, 38)/2, 80, 38, accent)
	if r.reward.Class != "" {
		uiText("RANGO", 609-textWidth("RANGO", 10)/2, 124, 10, hudMetal)
	}
}

func stageShortcut() int {
	for i, key := range [...]int32{rl.KeyF5, rl.KeyF6, rl.KeyF7, rl.KeyF4, rl.KeyF8} {
		if rl.IsKeyPressed(key) {
			return i + 1
		}
	}
	return 0
}
