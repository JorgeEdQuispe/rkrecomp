package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func controlPress(key int32) bool {
	return (rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)) && rl.IsKeyPressed(key)
}

func (g *gallery) pasteCPUCode() {
	g.notice, g.mode.codeCopiedUntil = "", 0
	if err := g.mode.pasteCPU(rl.GetClipboardText()); err != nil {
		g.notice = err.Error()
	}
}

func (g *gallery) editLineup(s *scene) (watch bool) {
	hero := s.classIndex()
	o := &g.mode
	if o.editor.cpu && controlPress(rl.KeyV) {
		g.pasteCPUCode()
	}
	e := o.editor
	n, game := o.seats, battleChoices[e.mode]
	start, title, confirm := 1, "Alineación", "Aplicar"
	if e.cpu {
		start, title, confirm = 0, "CPU vs CPU", "Ver combate"
		hero = e.draft.exhibitionHero(hero)
	}
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		e.seat = start + cycleIndex(e.seat-start, -1, n-start)
	}
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		e.seat = start + cycleIndex(e.seat-start, 1, n-start)
	}
	g.sizedFrame(970, 636, nil, func() {
		rl.DrawRectangle(0, 0, int32(g.width+1), int32(g.height+1), rl.Fade(iron, .89))
		g.chrome("ARENA LIBRE", "PARTIDA LOCAL   /   V.292")
		x, y := g.width/2-456, g.height/2-257
		lettering(g.display, title, x-1, y-3, 36, 0, ink)
		flag := fmt.Sprintf("%s    /    %s    /    %d jugadores", arenas[o.arena], game.label, n)
		lettering(g.body, flag, x+213, y+11, 16, .25, bronze)
		keysRounds := ", / ."
		if prompts.row != 0 {
			keysRounds = "L2/R2"
		}
		if g.button(rl.NewRectangle(x+651, y+2, 34, 34), "-", false) || menuPress(rl.KeyComma, rl.GamepadButtonLeftTrigger2) {
			e.rounds = 1 + cycleIndex(e.rounds-1, -1, maxArenaRounds)
		}
		if g.button(rl.NewRectangle(x+880, y+2, 34, 34), "+", false) || menuPress(rl.KeyPeriod, rl.GamepadButtonRightTrigger2) {
			e.rounds = 1 + cycleIndex(e.rounds-1, 1, maxArenaRounds)
		}
		centered(g.body, fmt.Sprintf("Rondas   %d    ·    %s", e.rounds, keysRounds), x+782, y+10, 16, 0, ink)
		side := func(seat int) (string, rl.Color) {
			if game.key == soloBattle {
				return "Individual", hudMetal
			}
			if seat%2 == 1 {
				return "Rojo", rl.NewColor(255, 142, 119, 255)
			}
			return "Azul", rl.NewColor(139, 205, 248, 255)
		}
		first := y + 58
		if e.cpu && game.key != soloBattle {
			team, _ := side(e.seat)
			if g.button(rl.NewRectangle(x, first+425, 133, 32), "T   Nivel "+strings.ToLower(team), false) || rl.IsKeyPressed(rl.KeyT) {
				e.setSideLevel(n)
			}
			if g.button(rl.NewRectangle(x+140, first+425, 139, 32), "U   Repetir bot", false) || rl.IsKeyPressed(rl.KeyU) {
				e.repeatBot(o.arena, hero, n)
				hero = e.draft.exhibitionHero(hero)
			}
			if g.button(rl.NewRectangle(x+286, first+425, 153, 32), "I   Igualar lados", false) || rl.IsKeyPressed(rl.KeyI) {
				e.mirrorRoster(o.arena, hero, n)
				hero = e.draft.exhibitionHero(hero)
			}
		}
		for i := 0; i < n; i++ {
			row := rl.NewRectangle(x, first+float32(42*i), 439, 39)
			hover := i >= start && rl.CheckCollisionPointRec(g.mouse, row)
			if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				e.seat = i
			}
		}
		guestKey := "P"
		if prompts.row != 0 {
			guestKey = "Select"
		}
		guest := e.draft[e.seat].guest
		players := len(e.draft.guests(n)) + 1
		button := fmt.Sprintf("%s   Asignar J%d", guestKey, players+1)
		if players == 4 {
			button = "4 puestos ocupados"
		}
		if guest {
			button = guestKey + "   Volver a IA"
		}
		if e.cpu {
			button = guestKey + "   Todos · " + e.draft[e.seat].level()
		}
		if g.button(rl.NewRectangle(x+446, g.height-49, 225, 36), button, guest) || menuPress(rl.KeyP, rl.GamepadButtonMiddleLeft) {
			if e.cpu {
				e.setTeamLevels(n)
			} else if rl.IsKeyDown(rl.KeyLeftShift) {
				e.draft.toggleGuest(e.seat)
			} else {
				e.draft.toggleLocal(e.seat, n)
			}
		}
		slot := &e.draft[e.seat]
		if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
			slot.classNumber = cycleIndex(slot.classNumber, -1, len(classes)+1)
		}
		if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
			slot.classNumber = cycleIndex(slot.classNumber, 1, len(classes)+1)
		}
		if !slot.guest && menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1) {
			slot.difficulty = cycleIndex(slot.difficulty+1, -1, 3) - 1
		}
		if !slot.guest && menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1) {
			slot.difficulty = cycleIndex(slot.difficulty+1, 1, 3) - 1
		}
		rx := x + 474
		label, tint := side(e.seat)
		summary := fmt.Sprintf("IA %02d", e.seat)
		if e.cpu {
			summary = fmt.Sprintf("CPU %02d", e.seat+1)
		}
		if slot.guest {
			summary = fmt.Sprintf("J%d", e.draft.seatNumber(e.seat, n))
		}
		lettering(g.body, summary+"    /    "+strings.ToUpper(label), rx, first, 16, 1.1, tint)
		horizontalPrompt.draw(rx+254, first-4, 24, ink)
		lettering(g.body, "Cambiar clase", rx+293, first+1, 15, 0, ink)
		for i, c := range classes {
			r := rl.NewRectangle(rx+89*float32(i), first+42, 81, 107)
			hover := rl.CheckCollisionPointRec(g.mouse, r)
			if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				slot.classNumber = i + 1
			}
			color := hudMetal
			if hover {
				color = ink
			}
			if slot.classNumber == i+1 {
				color = gold
				rl.DrawRectangleRec(r, rl.Fade(bronze, .24))
			}
			galleryArt(&g.portraits[i], rl.NewRectangle(0, 0, 64, 64), rl.NewRectangle(r.X+10, r.Y+7, 61, 61), rl.White)
			centered(g.body, c.label, r.X+40.5, r.Y+75, 13, 0, color)
			rl.DrawRectangle(int32(r.X), int32(r.Y)+104, 81, 3, color)
		}
		if g.button(rl.NewRectangle(rx, first+164, 438, 35), "Selección automática", slot.classNumber == 0) {
			slot.classNumber = 0
		}
		if slot.guest {
			keys := "Re Pág / Av Pág"
			if prompts.row != 0 {
				keys = "L1 / R1"
			}
			lettering(g.body, summary+"    /    PERFIL", rx, first+210, 15, 1.15, bronze)
			lettering(g.body, keys, rx+300, first+210, 14, 0, hudMetal)
			if g.button(rl.NewRectangle(rx, first+232, 42, 34), "←", false) || menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1) {
				slot.profile = s.players.nextSeat(slot.profile, -1, e.draft.usedProfiles(n, e.seat))
			}
			if g.button(rl.NewRectangle(rx+396, first+232, 42, 34), "→", false) || menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1) {
				slot.profile = s.players.nextSeat(slot.profile, 1, e.draft.usedProfiles(n, e.seat))
			}
			centered(g.body, s.players.seatName(slot.profile), rx+219, first+239, 18, 0, gold)
			note := "Invitado sin guardado. F5 cambia el teclado."
			if slot.profile > 0 {
				note = summary + " guarda sus premios. Atributos de base."
			}
			lettering(g.body, note, rx, first+274, 15, 0, hudMetal)
		} else {
			lettering(g.body, "NIVEL DE IA", rx, first+210, 15, 1.15, bronze)
			keys := "Re Pág / Av Pág"
			if prompts.row != 0 {
				keys = "L1 / R1"
			}
			lettering(g.body, keys, rx+300, first+210, 14, 0, hudMetal)
			for i := trainingBot; i <= veteranBot; i++ {
				opt := botSlot{difficulty: i}
				if g.button(rl.NewRectangle(rx+float32(i+1)*149, first+234, 140, 34), opt.level(), slot.difficulty == i) {
					slot.difficulty = i
				}
			}
			desc := "Combina golpes, defensa y ataques a distancia."
			switch slot.difficulty {
			case trainingBot:
				desc = "Deja más tiempo entre sus ataques."
			case veteranBot:
				desc = "Anticipa golpes y contraataca al levantarse."
			}
			lettering(g.body, desc, rx, first+274, 15, 0, ink)
		}
		var keys string
		label, keys = "Criatura", "- / +"
		if prompts.row != 0 {
			keys = "L3 / R3"
		}
		delta := g.arenaStepper(rx, first+302, 438)
		slot.cell = cycleIndex(slot.cell+1, delta, len(o.botCells)+2) - 1
		class := e.draft.class(o.arena, game.key, n, hero, e.seat)
		limit := classes[class].stats.cellCapacity
		notes := "Sin invocación"
		if slot.cell == 0 {
			notes = "Auto   ·   Sin invocación"
		}
		if cell, ok := slot.companion(o.botCells, e.seat); ok {
			notes = fmt.Sprintf("%s    ·    %d CP", cellLabel(cell.Class), cell.SummonCP)
			if slot.cell == 0 {
				notes = "Auto   ·   " + notes
			}
			g.art.drawCell(cell.Class, rl.NewRectangle(rx+63, first+302, 33, 33), cell.SummonCP <= limit)
			if cell.SummonCP > limit {
				label, tint = fmt.Sprintf("No alcanza los CP. Máximo en la ronda   %d", limit), rl.NewColor(255, 140, 103, 255)
			} else if cell.SummonCP > 800 {
				label = "Acumula CP al hacer daño y lograr bajas"
			} else if slot.cell == 0 && slot.difficulty == regularBot && !slot.guest {
				label = "Disponible tras la primera baja"
			} else {
				label = "Disponible al empezar"
			}
		}
		centered(g.body, notes, rx+232, first+309, 16, .1, ink)
		lettering(g.body, label, rx, first+340, 14, 0, tint)
		lettering(g.body, keys, rx+373, first+340, 14, 0, hudMetal)
		if g.button(rl.NewRectangle(rx, first+370, 210, 36), "Restablecer", false) || menuPress(rl.KeyR, rl.GamepadButtonRightFaceUp) {
			e.draft = botLineup{}
			e.rounds, e.reverse = 1, false
		}
		restoreKey := "R"
		if prompts.row != 0 {
			restoreKey = "Y / △"
		}
		if game.key == leaderBattle {
			label := "L    Elegir líder"
			if prompts.row != 0 {
				label = "X    Elegir líder"
			}
			leader := e.draft.leader(e.seat%2, n) == e.seat
			if leader {
				label = "Líder del equipo"
			}
			if g.button(rl.NewRectangle(rx+224, first+370, 214, 36), label, leader) || menuPress(rl.KeyL, rl.GamepadButtonRightFaceLeft) {
				e.draft.toggleLeader(e.seat)
			}
		} else {
			lettering(g.body, restoreKey+"    ·    Todos los puestos", rx+227, first+375, 14, 0, hudMetal)
		}
		for i := 0; i < n; i++ {
			row := rl.NewRectangle(x, first+float32(42*i), 439, 39)
			fill := rl.Fade(iron, .82)
			if i == e.seat {
				fill = rl.Fade(bronze, .25)
			} else if i >= start && rl.CheckCollisionPointRec(g.mouse, row) {
				fill = rl.Fade(bronze, .1)
			}
			rl.DrawRectangleRec(row, fill)
			team, tint := side(i)
			if game.key == leaderBattle && e.draft.leader(i%2, n) == i {
				team += " · Líder"
			}
			rl.DrawRectangle(int32(x), int32(row.Y), 3, 39, tint)
			place, level := fmt.Sprintf("IA %02d", i), e.draft[i].level()
			if e.cpu {
				place = fmt.Sprintf("CPU %02d", i+1)
			} else if i == 0 {
				place, level = "Tú", "Jugador"
				if e.draft.guestSeat(n) > 0 {
					place = "J1"
				}
			} else if e.draft[i].guest {
				place, level = fmt.Sprintf("J%d", e.draft.seatNumber(i, n)), fittedLabel(g.body, s.players.seatName(e.draft[i].profile), 76, 14)
			}
			if i == e.seat {
				rl.DrawRectangleLinesEx(row, 1.4, gold)
			}
			class := e.draft.class(o.arena, game.key, n, hero, i)
			lettering(g.body, place, x+14, row.Y+10, 15, 0, ink)
			lettering(g.body, team, x+78, row.Y+11, 14, 0, tint)
			galleryArt(&g.portraits[class], rl.NewRectangle(0, 0, 64, 64), rl.NewRectangle(x+165, row.Y+3, 33, 33), rl.White)
			lettering(g.body, classes[class].label, x+211, row.Y+10, 15, 0, ink)
			lettering(g.body, level, x+322, row.Y+11, 14, 0, hudMetal)
			if cell, ok := e.draft[i].companion(o.botCells, i); i >= start && ok {
				g.art.drawCell(cell.Class, rl.NewRectangle(x+401, row.Y+5, 29, 29), cell.SummonCP <= classes[class].stats.cellCapacity)
			}
		}
		if g.button(rl.NewRectangle(x, g.height-49, 172, 36), "Cancelar", false, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
			o.editor = nil
			return
		}
		if !e.cpu {
			verticalPrompt.draw(x+238, g.height-45, 26, ink)
			lettering(g.body, "Elegir puesto", x+272, g.height-39, 15, 0, ink)
		} else {
			label := "Copiar código   Ctrl + C"
			if rl.GetTime() < o.codeCopiedUntil {
				label = "Código copiado"
			}
			if g.button(rl.NewRectangle(x+190, g.height-49, 238, 36), label, false) || controlPress(rl.KeyC) {
				rl.SetClipboardText(o.cpuCode(s.classIndex()))
				o.codeCopiedUntil = rl.GetTime() + 1.6
				g.notice = ""
			}
			hint := "Sin premios ni guardado"
			if g.notice != "" {
				hint = g.notice
			}
			if game.key == teamBattle || game.key == leaderBattle {
				start := "B   Salida normal"
				if e.reverse {
					start = "B   Salida invertida"
				}
				if g.button(rl.NewRectangle(rx, first+425, 210, 32), start, e.reverse) || rl.IsKeyPressed(rl.KeyB) {
					e.reverse = !e.reverse
				}
				centered(g.body, fittedLabel(g.body, hint, 218, 14), rx+331, first+433, 14, 0, gold)
			} else {
				centered(g.body, fittedLabel(g.body, hint, 430, 14), rx+219, first+433, 14, 0, gold)
			}
		}
		if g.button(rl.NewRectangle(x+699, g.height-49, 213, 36), confirm, true, confirmPrompt) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
			if e.cpu {
				o.exhibitions[e.mode] = *e
				watch = true
				return
			}
			o.lineups[e.mode] = e.draft
			o.rounds[e.mode] = e.rounds
			o.editor = nil
		}
	})
	return watch
}
