package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type controlRow struct{ action, key string }

func (s *scene) restartRun() error {
	if s.level.inStage() {
		if m := s.level.waves; m != nil {
			if a := m.battle; a != nil {
				series := a.series
				if m.finished {
					if a.finalRound() {
						series = battleSeries{total: a.rounds(), cpu: a.series.cpu, reverse: a.series.reverse}
					} else {
						series = a.standings()
					}
				}
				if series.cpu {
					return s.restartExhibition(a, series)
				}
				return s.startBattleRound(a.arena, a.mode, len(a.players), a.lineup, series)
			}
			if m.tutorial != nil {
				return s.enterTutorial(m.data.Tutorial == "stage")
			}
		}
		if id, _ := s.level.campaignTitle(); id > 0 {
			return s.repeatStage(id)
		}
	}
	return fmt.Errorf("no hay una partida que reiniciar")
}

func faceLabels(device int) [4]string {
	// Button names follow the manual or automatically detected icon family.
	return [4][4]string{
		{"Intro", "F2", "R", "N"},
		{"A", "B", "X", "Y"},
		{"Equis", "Círculo", "Cuadrado", "Triángulo"},
		{"Inferior", "Derecho", "Izquierdo", "Superior"},
	}[device]
}

func (s *scene) pauseControls(device int) (string, []controlRow) {
	g := s.level
	if !s.onFloor || g == nil {
		return "VISOR", []controlRow{{"Girar cámara", "Clic derecho"}, {"Distancia", "Rueda"}, {"Animación", "←  →"}, {"Pausar animación", "P"}}
	}
	buttons := faceLabels(device)
	if s.checkingPad() != nil {
		if device == 0 {
			return "PRUEBA DE MANDO", []controlRow{
				{"Simular / usar mando", "8"}, {"Cambiar clase", "F3"}, {"Reiniciar", "R"}, {"Salir de la prueba", "7"},
			}
		}
		guard, attack, swap := "L1", "R1", "L2"
		if device == 1 {
			guard, attack, swap = "LB", "RB", "LT"
		}
		return "PRUEBA DE MANDO", []controlRow{
			{"Mover / cámara", "Sticks"}, {"Alternar carrera", "L3"}, {"Saltar", buttons[0]}, {"Guardia", guard},
			{"Atacar", attack}, {"Simular / usar mando", buttons[2]}, {"Cambiar clase", swap},
			{"Usar este mando", "R3"}, {"Reiniciar", "R3"}, {"Salir de la prueba", buttons[3]},
		}
	}
	if ended, saved := g.campaignResult(); ended {
		if m := g.waves; m != nil && (m.battle != nil || m.tutorial != nil) {
			back := buttons[1]
			if device == 0 {
				back = "N"
			}
			enter := "Revancha"
			if m.tutorial != nil {
				enter = "Reintentar"
				if m.tutorial.won {
					enter = "Primera misión"
					if m.data.Tutorial == "stage" {
						enter = "Volver a modos"
					}
				}
			}
			if a := m.battle; a != nil && a.rounds() > 1 {
				enter = "Otra ronda"
				if a.finalRound() {
					enter = "Nueva serie"
				}
			}
			rows := []controlRow{{enter, buttons[0]}, {"Modos", back}}
			if a := m.battle; a != nil && a.rounds() > 1 {
				toggle := buttons[3]
				if device == 0 {
					toggle = "G"
				}
				rows = append(rows, controlRow{"Ronda / Serie", toggle})
			} else {
				rows = append(rows, controlRow{"Repetir", buttons[2]})
			}
			if device == 0 && m.battle != nil {
				rows = append(rows, controlRow{"Arena libre", "F2"})
			}
			return "RESULTADO", rows
		}
		action := "Reintentar"
		switch {
		case saved:
			action = "Continuar o ver etapas"
		case g.waves != nil && g.waves.saveError != nil || g.tower != nil && g.tower.saveError != nil:
			action = "Guardar"
		}
		rows := []controlRow{{action, buttons[0]}, {"Repetir etapa", buttons[2]}, {"Lista de etapas", buttons[3]}, {"Volver a la arena", buttons[1]}}
		if device == 0 {
			rows = append(rows, controlRow{"Etapa actual", "F10"}, controlRow{"Elegir arena", "F1"})
		}
		return "RESULTADO", rows
	}
	if p := s.splitRound(); p != nil && p.guestHelp {
		who := "J2"
		maps := "F8 / 7"
		if s.localCount() > 2 {
			who = fmt.Sprintf("J2–J%d", s.localCount())
			maps = fmt.Sprintf("F8–F%d / 7", 10-s.localCount())
		}
		if device > 0 {
			guard, attack, swap := "L1", "R1 / R2", "L2"
			if device == 1 {
				guard, attack, swap = "LB", "RB / RT", "LT"
			}
			rows := []controlRow{
				{"Mover / cámara", "Sticks"}, {"Caminar / correr", "Cruceta / Select"},
				{"Saltar / rodar", buttons[0] + " / L3"}, {"Guardia", guard}, {"Atacar / cargar", attack},
				{"Arma / agarre", swap + " / R3"}, {"Invocar", buttons[2]}, {"Caos", buttons[3]},
				{"Cambiar hombro", buttons[1]}, {"Pausa", "Start"},
			}
			if g.waves.party != nil && s.guide == nil {
				rows = append(rows, controlRow{"Mochila", guard + " + Select"})
			}
			return who + "    /    MANDO", rows
		}
		rows := []controlRow{
			{"Mover / correr", "IJKL / Ctrl der."}, {"Girar / inclinar", "U O / 8 9"},
			{"Saltar / rodar", "N / M"}, {"Guardia", "Mayús der."},
			{"Atacar / cargar", "Intro / H"}, {"Arma / agarre", "Punto / Y"},
			{"Invocar / Caos", "P / Coma"}, {"Mapa / objetivo", maps},
			{"Cambiar hombro", "Punto y coma"}, {"Distancia", "Re Pág / Av Pág"},
		}
		if g.waves.party != nil && s.guide == nil {
			rows = append(rows, controlRow{"Mochila", "0"})
		}
		return who + "    /    TECLADO", rows
	}
	if device > 0 {
		guard, attack, roll := "L1", "R1 / R2", "Stick + L2"
		if device == 1 {
			guard, attack, roll = "LB", "RB / RT", "Stick + LT"
		}
		rows := []controlRow{
			{"Mover / cámara", "Sticks"}, {"Caminar / correr", "Cruceta / L3"}, {"Saltar", buttons[0]}, {"Rodar", roll}, {"Guardia", guard}, {"Atacar / cargar", attack}, {"Cambiar arma", buttons[2]},
		}
		if m := g.waves; m != nil && m.tutorial != nil {
			rows = append(rows, controlRow{"Mapa", "R3"})
			if m.data.Tutorial != "stage" {
				rows = append(rows, controlRow{"Invocar a Taurus", "Select"})
			}
		} else if m != nil && m.battle != nil {
			rows = append(rows, controlRow{"Equipo / mapa", "Select / R3"}, controlRow{"Caos / espectador", buttons[3]})
			if m.battle.canOrder() {
				rows = append(rows, controlRow{"Órdenes", buttons[1]})
			}
		} else if g.inStage() {
			rows = append(rows, controlRow{"Mochila", "Select"}, controlRow{"Mapa", "R3"})
			if g.waves != nil {
				rows = append(rows, controlRow{"Transformación", buttons[3]})
			}
		} else if g.practiceFloor {
			rows = append(rows, controlRow{"Ver colisiones", "R3"})
		} else {
			neutral := "L2 sin mover"
			if device == 1 {
				neutral = "LT sin mover"
			}
			rows = append(rows, controlRow{"Duelo", neutral}, controlRow{"Desafío", buttons[3]}, controlRow{"Mapa", "R3"})
		}
		return "MANDO", rows
	}
	title := "MODERNO"
	guard, travel := "E", "WASD + Mayús"
	if s.controls == classic {
		title, guard, travel = "CLÁSICO", "E / Mayús", "WASD"
	}
	rows := []controlRow{
		{"Mover / correr", travel}, {"Saltar / rodar", "Espacio / B"}, {"Guardia", guard},
		{"Atacar / cargar", "Clic izq. / der."}, {"Arma / agarre", "Q / X"},
		{"Distancia", "Rueda"}, {"Cambiar hombro", "Clic en rueda"},
	}
	switch {
	case g.waves != nil && g.waves.tutorial != nil:
		rows = append(rows, controlRow{"Mapa", "Tab"})
		if g.waves.data.Tutorial != "stage" {
			rows = append(rows, controlRow{"Invocar a Taurus", "1"})
		}
	case s.splitRound() != nil:
		rows = rows[:5]
		return "J1    /    " + title, append(rows,
			controlRow{"Distancia / hombro", "Rueda / clic"},
			controlRow{"Chat / marcador", "R / G"},
			controlRow{"Equipo", "Retroceso"},
			controlRow{"Invocar / Caos", "Ctrl + 1-3 / C"},
			controlRow{"Mapa / objetivo", "Tab / T"})
	case g.waves != nil && g.waves.battle != nil:
		if g.waves.battle.canOrder() {
			rows = rows[:6]
			rows[5] = controlRow{"Distancia / hombro", "Rueda / clic"}
			rows = append(rows, controlRow{"Órdenes", "Intro y F1-F4"})
		}
		rows = append(rows, controlRow{"Equipo / marcador", "I / G"}, controlRow{"Invocar / Caos", "Ctrl + 1-3 / C"}, controlRow{"Mapa / objetivo", "Tab / T"})
	case g.inStage():
		rows = append(rows, controlRow{"Mochila / mapa", "I / Tab"})
		if g.waves != nil {
			rows = append(rows, controlRow{"Invocar / Caos", "Ctrl + 1-3 / C"})
		}
	case g.practiceFloor:
		rows = append(rows, controlRow{"Clase / blanco", "F3 / N"}, controlRow{"Grupo / medidas", "6 / 4"}, controlRow{"Ver movimientos", "Z"})
	default:
		rows = append(rows, controlRow{"Duelo / desafío", "F / G"}, controlRow{"Arenas / etapas", "F1 / F10"})
	}
	return title, rows
}

func (s *scene) drawPauseControls(x, y int32) {
	device := prompts.row
	if p := s.splitRound(); p != nil && !p.guestHelp && device > 0 {
		if s.localPads()[0] < 0 {
			device = 0
		}
	}
	title, rows := s.pauseControls(device)
	fieldPlate(x, y, 344, 320)
	uiText("CONTROLES", x+17, y+14, 14, hudMetal)
	uiText(title, x+327-textWidth(title, 14), y+14, 14, gold)
	rl.DrawRectangle(x+17, y+41, 310, 1, rl.Fade(hudMetal, .35))
	for i, r := range rows {
		yy := y + 50 + int32(i)*26
		if i%2 == 1 {
			rl.DrawRectangle(x+8, yy-2, 328, 24, rl.Fade(rl.White, .032))
		}
		uiText(r.action, x+17, yy, 15, ink)
		uiText(r.key, x+327-textWidth(r.key, 15), yy, 15, gold)
	}
	if len(rows) < 10 && s.onFloor && prompts.row == 0 {
		hint := "F9  Perfil    ·    F11  Consola"
		if id, _ := s.level.campaignTitle(); id > 0 {
			if ended, _ := s.level.campaignResult(); ended {
				hint = fmt.Sprintf("Etapa %02d    ·    Partida finalizada", id)
			}
		}
		uiText(hint, x+17, y+285, 14, hudMetal)
	}
}
