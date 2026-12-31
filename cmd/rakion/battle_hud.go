package main

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (a *arenaBattle) objective() (string, *stageCreature) {
	m := a.field
	switch a.mode {
	case leaderBattle:
		enemy := a.avatar(a.leader(1))
		if a.isLeader(0) {
			return "Eres el líder. Derrota al líder rojo.", enemy
		}
		return "Protege a " + a.players[a.leader(0)].name + " y derrota al líder rojo.", enemy
	case golemBattle:
		switch {
		case a.openMasters:
			return "Espada para todos. Destruye al maestro rojo.", &m.enemies[a.masters[1]]
		case a.carrier < 0:
			return "Derriba al gólem dorado para ganar la espada.", &m.enemies[a.gold]
		case a.carrier == 0:
			return "¡Tienes la espada! Destruye al maestro rojo.", &m.enemies[a.masters[1]]
		case a.players[a.carrier].team == 0:
			return "Protege a " + a.players[a.carrier].name + " con la espada.", a.avatar(a.carrier)
		default:
			return "Detén al portador de la espada.", a.avatar(a.carrier)
		}
	case soloBattle:
		return fmt.Sprintf("Sé el primero en conseguir %d bajas.", a.target), nil
	}
	return fmt.Sprintf("Equipo azul   ·   Llega a %d bajas.", a.target), nil
}

func (a *arenaBattle) scoreText() string {
	switch a.mode {
	case teamBattle:
		return fmt.Sprintf("Azul    %d    /    %d    Rojo", a.score[0], a.score[1])
	case soloBattle:
		if a.series.cpu {
			lead := &a.players[a.soloLeader]
			return fmt.Sprintf("%s    ·    %d / %d bajas", lead.name, lead.kills, a.target)
		}
		if len(a.guests) > 0 {
			score := fmt.Sprintf("Bajas   J1 %d", a.players[0].kills)
			for j, g := range a.guests {
				score += fmt.Sprintf("  ·  J%d %d", j+2, a.players[g.seat].kills)
			}
			return score
		}
		best := 0
		for i := range a.players {
			best = max(best, a.players[i].kills)
		}
		return fmt.Sprintf("Tus bajas    %d     ·     Récord de ronda    %d", a.players[0].kills, best)
	case leaderBattle:
		return fmt.Sprintf("Líder azul    %d HP    /    %d HP    Líder rojo", a.players[a.leader(0)].body.level.duel.playerHP, a.players[a.leader(1)].body.level.duel.playerHP)
	default:
		return fmt.Sprintf("Maestro azul    %d    /    %d    Maestro rojo", a.field.enemies[a.masters[0]].enemyHP, a.field.enemies[a.masters[1]].enemyHP)
	}
}

func (a *arenaBattle) hud(s *scene, width, height int32) {
	m := a.field
	subject := s.cameraSubject()
	label, goal := a.objective()
	y := int32(15)
	if s.showHitboxes || s.noclip != nil {
		y = 80
	}
	timer := stageClock(max(0, m.data.Limit-int(m.elapsed)))
	heading := battleLabel(a.mode) + "    /    " + s.mapName
	if a.rounds() > 1 {
		heading += fmt.Sprintf("    ·    %d/%d", a.roundNumber(), a.rounds())
	}
	hudInscription(heading, 22, y, 18, ink)
	hudInscription(timer, 22+textWidth(heading, 18)+16, y+1, 17, gold)
	hudInscription(a.scoreText(), 22, y+26, 16, hudMetal)
	hudInscription(label, 22, y+50, 15, gold)
	if goal != nil && goal.enemyHP > 0 {
		dist := rl.Vector3Distance(subject.pos, goal.pos)
		detail := fmt.Sprintf("%s   ·   %.0f m", goal.name, dist)
		if h := goal.pos.Y - subject.pos.Y; abs32(h) > 3 {
			arrow := "↑"
			if h < 0 {
				arrow = "↓"
			}
			detail += fmt.Sprintf("   %s %.0f m", arrow, abs32(h))
		}
		hudInscription(detail, 22, y+72, 14, ink)
	}
	if a.order != orderFree && a.canOrder() {
		hudInscription(a.orderLabel(), 22, y+95, 14, rl.SkyBlue)
	}
	if a.mode == golemBattle {
		x := width - 22
		if a.openMasters {
			uiText("Ataque final", x-textWidth("Ataque final", 16), y+20, 16, gold)
		} else if a.carrier < 0 {
			hudInscription("Gólem dorado", x-textWidth("Gólem dorado", 15), y+19, 15, gold)
			for i, hp := range a.goldHP {
				tint := []rl.Color{rl.SkyBlue, rl.NewColor(249, 119, 80, 255)}[i]
				dy := y + 42 + int32(i)*15
				hudMeter(x-149, dy, 149, 8, hp, m.enemies[a.gold].foe().hp, hudWell, tint)
				n := fmt.Sprint(hp)
				hudInscription(n, x-158-textWidth(n, 13), dy-3, 13, tint)
			}
		} else {
			info := "Espada    " + stageClock(max(0, int(math.Ceil(float64(a.expires-m.elapsed)))))
			hudInscription(info, x-textWidth(info, 17), y+23, 17, gold)
		}
	}
	p := &a.players[0]
	summary := fmt.Sprintf("Bajas  %d   ·   Muertes  %d", p.kills, p.deaths)
	hudInscription(summary, width-22-textWidth(summary, 14), y+77, 14, ink)
	hint := "G   Marcador     ·     I   Invocar"
	if prompts.row != 0 {
		hint = "Select   Marcador e invocaciones"
	}
	hudInscription(hint, width-22-textWidth(hint, 13), y+98, 13, hudMetal)
	message := ""
	if a.until > m.elapsed {
		message = a.notice
	}
	if p.body.level.duel.playerHP == 0 {
		message = "Fuera de combate   ·   Tu equipo sigue en pie"
		if a.watching > 0 {
			ally := &a.players[a.watching]
			message = fmt.Sprintf("Viendo a %s   ·   %d HP   ·   T / Y   Cambiar", ally.name, ally.body.level.duel.playerHP)
		} else if p.revive > 0 {
			message = fmt.Sprintf("Reapareces en %d", max(1, int(math.Ceil(float64(p.revive-m.elapsed)))))
		}
	}
	if message != "" {
		hudChip(message, width/2-textWidth(message, 16)/2-10, height-183, 16, gold)
	}
	if rl.IsKeyDown(rl.KeyG) && !m.finished {
		const w = 535
		h := int32(56 + 25*len(a.players))
		x, y := (width-w)/2, (height-h)/2
		fieldPlate(x, y, w, h)
		a.table(x+18, y+16, 25)
	}
}

func (a *arenaBattle) table(x, y, step int32) {
	a.drawScores(x, y, step, nil)
}

// Leave room for three-digit series totals after the role column.
const scoreRoleEdge = 220

func (a *arenaBattle) scoreRole(id int, live bool) string {
	role := ""
	switch {
	case a.isLeader(id):
		role = "Líder"
	case a.mode == golemBattle && a.carrier == id:
		role = "Espada"
	}
	if live {
		if remaining := a.players[id].body.level.chaosTime(); remaining > 0 {
			if role != "" {
				role += " · "
			}
			role += fmt.Sprintf("Caos %d s", int(math.Ceil(float64(remaining))))
		}
	}
	return role
}

func scoreLabelSize(name, role string) int32 {
	size := int32(15)
	for size > 12 && textWidth(name, size)+8+textWidth(role, size) > scoreRoleEdge {
		size--
	}
	return size
}

// Return the order actually drawn so clicking a row follows the correct
// fighter even when damage has just changed the rankings.
func (a *arenaBattle) drawScores(x, y, step int32, series *battleSeries) []int {
	order := make([]int, len(a.players))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int {
		p, q := &a.players[i], &a.players[j]
		if a.mode != soloBattle && p.team != q.team {
			return p.team - q.team
		}
		if series != nil {
			l, r := series.scores[i], series.scores[j]
			if l.wins != r.wins {
				return r.wins - l.wins
			}
			if l.kills != r.kills {
				return r.kills - l.kills
			}
			return r.damage - l.damage
		}
		if p.kills != q.kills {
			return q.kills - p.kills
		}
		return q.damage - p.damage
	})
	last := "VIDA"
	if series != nil {
		last = "VICT."
	}
	columns := [...]int32{262, 332, 389, 440, 490}
	if a.mode == soloBattle {
		columns = [...]int32{265, 348, 0, 419, 486}
	}
	uiText("JUGADOR", x, y, 12, hudMetal)
	for i, title := range [...]string{"BAJAS", "MUERTES", "ASIST.", "DAÑO", last} {
		if columns[i] > 0 {
			uiText(title, x+columns[i]-textWidth(title, 12), y, 12, hudMetal)
		}
	}
	rl.DrawRectangle(x, y+18, 497, 1, rl.Fade(hudMetal, .4))
	for j, id := range order {
		p := &a.players[id]
		yy := y + step*int32(j+1)
		tint := rl.SkyBlue
		if a.mode == soloBattle {
			tint = ink
		} else if p.team != 0 {
			tint = rl.NewColor(248, 137, 108, 255)
		}
		if a.number(id) > 0 || a.series.cpu && !a.field.finished && id == a.watching {
			rl.DrawRectangle(x-7, yy-2, 511, step-1, rl.Fade(gold, .13))
		}
		size := int32(15)
		if role := a.scoreRole(id, series == nil && !a.field.finished); role != "" {
			size = scoreLabelSize(p.name, role)
			uiText(role, x+scoreRoleEdge-textWidth(role, size), yy+(15-size)/2, size, gold)
		}
		uiText(p.name, x, yy+(15-size)/2, size, tint)
		stats := [...]int{p.kills, p.deaths, p.assists, p.damage, p.body.level.duel.playerHP}
		if series != nil {
			t := series.scores[id]
			stats = [5]int{t.kills, t.deaths, t.assists, t.damage, t.wins}
		}
		for k, n := range stats {
			if columns[k] == 0 {
				continue
			}
			str := fmt.Sprint(n)
			uiText(str, x+columns[k]-textWidth(str, 15), yy, 15, ink)
		}
	}
	return order
}

type battleResultText struct {
	title, score, clock, detail, footer string
	accent                              rl.Color
}

func (text battleResultText) headingSizes(space int32) (title, score int32) {
	title, score = 33, 15
	for textWidth(text.title, title)+textWidth(text.score, score) > space {
		switch {
		case title > 25:
			title--
		case score > 12:
			score--
		case title > 19:
			title--
		default:
			return
		}
	}
	return
}

// Switch the whole report at once. The last round and the series can have
// opposite winners, and the final round clock excludes the earlier rounds.
func (a *arenaBattle) resultText(total battleSeries) battleResultText {
	title, accent := "Victoria", gold
	if a.winner < 0 {
		title = "Empate"
	} else if a.series.cpu && a.mode == soloBattle {
		title = "Gana " + a.players[a.winner].name
	} else if len(a.guests) > 0 || a.series.cpu {
		if a.mode == soloBattle {
			if number := a.number(a.winner); number > 0 {
				title = fmt.Sprintf("Gana J%d", number)
			} else {
				title = "Gana la IA"
			}
		} else if a.winner == 0 {
			title = "Gana el equipo azul"
		} else {
			title = "Gana el equipo rojo"
		}
	} else if a.winner != 0 {
		title, accent = "Derrota", rl.NewColor(247, 157, 118, 255)
	}
	elapsed := reportTime(a.field.elapsed)
	if a.totalsView {
		summary := "Serie en curso"
		if a.finalRound() {
			summary = a.seriesWinner(total)
		}
		return battleResultText{
			title: summary, accent: gold, score: a.seriesText(total),
			clock:  fmt.Sprintf("Serie %d/%d    ·    %s", total.played, a.rounds(), reportTime(total.elapsed)),
			detail: "Victorias, bajas y daño por puesto",
			footer: fmt.Sprintf("Ronda %d    ·    %s    ·    %s", a.roundNumber(), title, elapsed),
		}
	}

	info := fmt.Sprintf("Criaturas derrotadas   %d", a.players[0].cellKills)
	if a.rounds() > 1 {
		info = a.seriesText(total)
		if a.finalRound() {
			info = a.seriesWinner(total) + "   ·   " + info
		}
	} else if a.series.cpu {
		top := &a.players[0]
		for i := range a.players {
			if p := &a.players[i]; p.damage > top.damage {
				top = p
			}
		}
		info = fmt.Sprintf("Mayor daño   ·   %s    /    %d", top.name, top.damage)
	}
	return battleResultText{
		title: title, accent: accent, score: a.scoreText(), detail: a.reason, footer: info,
		clock: fmt.Sprintf("Ronda %d/%d    ·    %s", a.roundNumber(), a.rounds(), elapsed),
	}
}

func (a *arenaBattle) result(s *scene, display displaySettings, notice string) int {
	rl.BeginDrawing()
	defer rl.EndDrawing()
	const width = 620
	extra := int32(0)
	if len(a.guests) > 1 {
		extra = 24
	}
	height := int32(327+25*len(a.players)) + extra
	mouse, ok := s.beginResult(display, width, height)
	if !ok {
		return reportWait
	}
	defer rl.EndMode2D()
	fieldPlate(0, 0, width, height)
	uiText(battleLabel(a.mode)+"   /   "+s.mapName, 28, 21, 16, hudMetal)
	rl.DrawRectangle(28, 49, width-56, 1, rl.Fade(hudMetal, .4))
	total := a.standings()
	action := reportWait
	if a.rounds() > 1 {
		toggle := "G   Ver serie"
		if a.totalsView {
			toggle = "G   Ver ronda"
		}
		if prompts.row != 0 {
			toggle = "Y   Ronda / Serie"
		}
		if campaignControl(mouse, width-185, 102, 157, 30, toggle, false) || menuPress(rl.KeyG, rl.GamepadButtonRightFaceUp) {
			a.totalsView = !a.totalsView
		}
	}
	text := a.resultText(total)
	uiText(text.clock, width-textWidth(text.clock, 16)-28, 21, 16, hudMetal)
	titleSize, scoreSize := text.headingSizes(width - 74)
	uiText(text.title, 27, 63+(33-titleSize)/2, titleSize, text.accent)
	uiText(text.detail, 28, 108, 17, ink)
	uiText(text.score, width-28-textWidth(text.score, scoreSize), 74, scoreSize, gold)
	if a.totalsView {
		a.drawScores(62, 148, 25, &total)
	} else {
		a.table(62, 148, 25)
	}
	rl.DrawRectangle(28, height-144-extra, width-56, 1, rl.Fade(hudMetal, .4))
	pay := total.scores[0].pay
	award := fmt.Sprintf("Ronda    +%d oro    ·    +%d EXP", pay.Gold-a.series.scores[0].pay.Gold, pay.Exp-a.series.scores[0].pay.Exp)
	if a.totalsView {
		award = fmt.Sprintf("Serie    %d oro    ·    %d EXP", pay.Gold, pay.Exp)
	}
	if len(a.guests) > 0 {
		award = "J1    /    " + award
	}
	profiles := 1
	for _, g := range a.guests {
		if a.lineup[g.seat].profile != 0 {
			profiles++
		}
	}
	if a.series.cpu {
		uiText("CPU vs CPU    ·    Sin premios", 28, height-129, 15, gold)
	} else if profiles > 1 || extra != 0 {
		for j := 0; j <= len(a.guests); j++ {
			i := 0
			if j > 0 {
				i = a.guests[j-1].seat
			}
			pay := total.scores[i].pay
			if !a.totalsView {
				pay.Gold -= a.series.scores[i].pay.Gold
				pay.Exp -= a.series.scores[i].pay.Exp
			}
			line := fmt.Sprintf("J%d   %d oro  ·  %d EXP", j+1, pay.Gold, pay.Exp)
			color := gold
			if j > 0 && a.lineup[i].profile == 0 {
				line = fmt.Sprintf("J%d   Invitado", j+1)
				color = hudMetal
			}
			uiText(line, 28+int32(j%2)*184, height-130-extra+24*int32(j/2), 14, color)
		}
	} else {
		uiText(award, 28, height-131, 16, gold)
	}
	uiText(text.footer, 28, height-105, 15, ink)
	if a.series.cpu {
		label, record := "Copiar CSV   S", "Recorrido   T"
		if prompts.row != 0 {
			label, record = "Copiar CSV   L1", "Recorrido   R1"
		}
		if a.recordingURL != "" && !a.csvCopied {
			record = "Ruta copiada"
			if notice == "" {
				notice = "HTML guardado. Pega la ruta en el navegador con Ctrl + V."
			}
		}
		if campaignControl(mouse, 269, height-135, 159, 30, record, false) || menuPress(rl.KeyT, rl.GamepadButtonRightTrigger1) {
			action = reportCPUTrack
		}
		if a.csvCopied {
			label = "CSV copiado"
			if notice == "" {
				notice = "Pega las rondas en el Registro de arena con Ctrl + V."
			}
		}
		if campaignControl(mouse, 436, height-135, 156, 30, label, false) || menuPress(rl.KeyS, rl.GamepadButtonLeftTrigger1) {
			action = reportCopyCPU
		}
		if notice == "" {
			notice = "Recorrido guarda un mapa interactivo para abrir en el navegador."
		}
	} else if a.saveError != nil {
		if campaignControl(mouse, 394, height-135, 198, 30, "Guardar de nuevo   S", false) || menuPress(rl.KeyS, rl.GamepadButtonLeftTrigger1) {
			action = reportSave
		}
		if notice == "" {
			notice = "Premio sin guardar. Reintenta antes de salir."
			if saved := a.receipts.labels(); saved != "" {
				notice = "Guardado para " + saved + ". Vuelve a guardar el premio pendiente."
			}
		}
	} else if a.saved {
		status := "Guardado"
		if profiles > 1 {
			status = fmt.Sprintf("%d perfiles guardados", profiles)
		} else if !a.finalRound() {
			status = fmt.Sprintf("Guardado   ·   %d CP al volver", total.scores[0].cp)
		}
		uiText(status, width-28-textWidth(status, 14), height-129, 14, healMint)
	}
	if notice != "" {
		uiText(notice, 28, height-83, 13, gold)
	}
	back := "Modos   N / B"
	if a.series.cpu {
		back = "Alineación   Esc"
		if prompts.row != 0 {
			back = "Alineación   B"
		}
	}
	if campaignControl(mouse, 28, height-61, 155, 39, back, false) || menuPress(rl.KeyN, rl.GamepadButtonRightFaceRight) {
		action = reportModes
	}
	if a.series.cpu {
		if campaignControl(mouse, 193, height-61, 170, 39, "Modos    F2", false) || rl.IsKeyPressed(rl.KeyF2) {
			action = reportArena
		}
	} else if campaignControl(mouse, 193, height-61, 170, 39, "Arena libre   F2", false) || rl.IsKeyPressed(rl.KeyF2) {
		action = reportArena
	}
	next := "Revancha   Intro / A"
	if !a.finalRound() {
		next = "Otra ronda   Intro / A"
	} else if a.rounds() > 1 {
		next = "Nueva serie   Intro / A"
	}
	if campaignControl(mouse, 373, height-61, 219, 39, next, true) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) || menuPress(rl.KeyR, rl.GamepadButtonRightFaceLeft) {
		action = reportRematch
	}
	if !rl.IsWindowFocused() {
		return reportWait
	}
	if menuPress(rl.KeyEscape, rl.GamepadButtonMiddleRight) {
		return reportPause
	}
	return action
}
