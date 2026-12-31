package main

import (
	"fmt"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const (
	practiceDemo = iota
	practiceSingle
	practiceGroup
	practiceFree
	practiceTutorial
	practiceTemple
	practiceLab
)

const arenaCard = 1

var lessonNames = [...]string{"Demostración", "Un blanco", "Seis blancos", "Movimiento libre", "Tutorial de clase", "Primera misión", "Visor de movimientos"}
var arenaGames = [...]string{"Exploración", "Duelo con criatura", "Desafío de tres rondas"}
var duelDelays = [...]int{0, 50, 100, 200, 350, 500}

type modeOptions struct {
	lineups         [len(battleChoices)]botLineup
	rounds          [len(battleChoices)]int
	exhibitions     [len(battleChoices)]lineupEditor
	editor          *lineupEditor
	codeCopiedUntil float64
	history         arenaHistoryView
	arena, activity int
	lesson, target  int
	latency, seats  int
	battles         map[string]rkassets.BattleMap
	targets         []practiceTarget
	rival           int
	rivals          []arenaRival
	botCells        []rkassets.StageSpawn
}

func (g *gallery) duelArgs(dir, gpu string) []string {
	return []string{"-duelo-pc", "-game", dir, "-gpu", gpu, "-arena", arenas[g.mode.arena], "-duelo-latencia", strconv.Itoa(duelDelays[g.mode.latency])}
}

func (g *gallery) enterArena(s *scene) error {
	if i := g.mode.activity - len(arenaGames); i >= 0 && i < len(battleChoices) {
		series := battleSeries{total: max(1, g.mode.rounds[i])}
		return s.startBattleRound(g.mode.arena, battleChoices[i].key, g.mode.seats, g.mode.lineups[i], series)
	}
	// Returning from a practice floor or a concluded fight must not bring
	// the old targets, invocations or hit boxes into the selected arena.
	if s.arenaIndex != g.mode.arena || s.level.practiceFloor || s.level.inStage() || s.level.duel.active || g.mode.activity != 0 {
		if err := s.selectArena(g.mode.arena); err != nil {
			return err
		}
		s.showHitboxes = false
	}
	s.level.singleRival = nil
	if g.mode.activity == 1 && len(g.mode.rivals) > 0 {
		s.level.singleRival = &g.mode.rivals[g.mode.rival]
	}
	if g.mode.activity != 0 {
		return s.startEncounter(g.mode.activity == 2)
	}
	return nil
}

func (g *gallery) enterLesson(s *scene) error {
	if g.mode.lesson == practiceTutorial || g.mode.lesson == practiceTemple {
		return s.enterTutorial(g.mode.lesson == practiceTemple)
	}
	target := &g.mode.targets[g.mode.target]
	return s.preparePractice(s.level.levelPack, func(trial *scene) error {
		trial.showHitboxes = false
		trial.level.measures.hidden = true
		trial.level.manualTarget = g.mode.lesson != practiceDemo
		trial.pitch = restingPitch
		switch g.mode.lesson {
		case practiceGroup:
			trial.pitch = .83
			return trial.startPracticeGroup(target.id)
		case practiceFree:
			trial.level.duel.startVitals(trial.actor.class)
			return nil
		default:
			if err := trial.startPracticeTarget(target); err != nil {
				return err
			}
			trial.level.duel.practice.demo = g.mode.lesson == practiceDemo
			return nil
		}
	})
}

// Each option can be changed without leaving the mode selector. Use the
// D-pad for the first row and the shoulder buttons for the second.
func (g *gallery) modeChoice(x, y float32, title, value string, index *int, n int, second bool) {
	left, right, key := "←", "→", "↑ ↓"
	prev, next := rl.KeyUp, rl.KeyDown
	l, r := rl.GamepadButtonLeftFaceUp, rl.GamepadButtonLeftFaceDown
	if second {
		prev, next = rl.KeyPageUp, rl.KeyPageDown
		l, r = rl.GamepadButtonLeftTrigger1, rl.GamepadButtonRightTrigger1
		key = "Re Pág / Av Pág"
	}
	if prompts.row != 0 && second {
		key = "L1 / R1"
	}
	lettering(g.body, title, x, y+7, 15, .5, bronze)
	if g.button(rl.NewRectangle(x+122, y, 47, 33), left, false) || menuPress(int32(prev), int32(l)) {
		*index = cycleIndex(*index, -1, n)
	}
	if g.button(rl.NewRectangle(x+458, y, 47, 33), right, false) || menuPress(int32(next), int32(r)) {
		*index = cycleIndex(*index, 1, n)
	}
	centered(g.body, value, x+314, y+6, 17, 0, ink)
	lettering(g.body, key, x+524, y+9, 13, .4, dim)
}

// The lower quarter of the original 1024-wide lobby art is padding.
func (g *gallery) selectMode() (dest string) {
	const cardW, cardH, gap = 232, 278, 14
	cards := [...]struct {
		mode, tag, title, first, second string
		image                           *rl.Texture2D
		crop                            rl.Rectangle
	}{
		{"etapas", "01    /    CAMPAÑA", "Stages", "48 misiones, 33 con", "modo cooperativo.", &g.worldMap, rl.NewRectangle(60, 50, 860, 610)},
		{"arena", "02    /    1–4 JUGADORES", "Arena libre", "15 mapas, CPU vs CPU", "y pantalla dividida.", &g.hall, rl.NewRectangle(160, 85, 700, 495)},
		{"duelo", "03    /    DOS JUGADORES", "Duelo en PC", "Elige tu clase y enfrenta", "a otro jugador local.", &g.titleArt, rl.NewRectangle(257, 165, 562, 426)},
		{"practica", "04    /    ENTRENAMIENTO", "Práctica", "Tutoriales de clase y", "combate con 29 blancos.", &g.titleArt, rl.NewRectangle(590, 14, 430, 322)},
	}
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		g.modeIndex = cycleIndex(g.modeIndex, -1, len(cards))
		g.notice = ""
	}
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		g.modeIndex = cycleIndex(g.modeIndex, 1, len(cards))
		g.notice = ""
	}
	const total = float32(len(cards)*cardW + (len(cards)-1)*gap)
	g.sizedFrame(total+48, 600, nil, func() {
		rl.DrawRectangle(0, 0, int32(g.width)+1, int32(g.height)+1, rl.Fade(iron, .84))
		g.chrome("SALA DE HÉROES", "ARCHIVO LOCAL   /   V.292")
		left := (g.width - total) / 2
		top := g.height/2 - 164
		lettering(g.body, "JUGAR    /    MODOS DISPONIBLES", left, top-84, 14, 1.6, bronze)
		lettering(g.display, "Elige tu destino", left-2, top-64, 38, 0, ink)
		for i, card := range cards {
			x := left + float32(i)*(cardW+gap)
			rect := rl.NewRectangle(x, top, cardW, cardH)
			hover := rl.CheckCollisionPointRec(g.mouse, rect)
			selected := i == g.modeIndex
			edge := rl.Fade(bronze, .42)
			if selected || hover {
				edge = gold
			}
			rl.DrawRectangleRec(rect, edge)
			rl.DrawRectangle(int32(x)+2, int32(top)+2, cardW-4, cardH-4, iron)
			galleryArt(card.image, card.crop, rl.NewRectangle(x+3, top+3, cardW-6, 155), rl.White)
			rl.DrawRectangleGradientV(int32(x)+3, int32(top)+92, cardW-6, 67, rl.Blank, iron)
			lettering(g.body, card.tag, x+13, top+135, 12, .75, gold)
			lettering(g.display, card.title, x+13, top+166, 28, 0, ink)
			lettering(g.body, card.first, x+14, top+216, 15, 0, ink)
			lettering(g.body, card.second, x+14, top+239, 15, 0, ink)
			if selected {
				rl.DrawRectangle(int32(x), int32(top+cardH)-5, cardW, 5, gold)
				rl.DrawPoly(rl.NewVector2(x+cardW/2, top-8), 4, 5, 0, gold)
			}
			if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
				g.modeIndex, g.notice = i, ""
				if selected || i == 0 {
					dest = card.mode
				}
			}
		}
		y := top + cardH + 17
		opt := &g.mode
		switch cards[g.modeIndex].mode {
		case "etapas":
			if g.button(rl.NewRectangle(left, y, 195, 38), "Criaturas", false, cellsPrompt) || menuPress(rl.KeyK, rl.GamepadButtonRightFaceLeft) {
				dest = "criaturas"
			}
			if g.button(rl.NewRectangle(left+205, y, 195, 38), "Pociones", false, potionsPrompt) || menuPress(rl.KeyI, rl.GamepadButtonRightFaceUp) {
				dest = "tienda"
			}
			if g.button(rl.NewRectangle(left+410, y, 195, 38), "Armería", false, armoryPrompt) || menuPress(rl.KeyE, rl.GamepadButtonLeftTrigger1) {
				dest = "equipo"
			}
		case "practica":
			g.modeChoice(left, y, "Ejercicio", lessonNames[opt.lesson], &opt.lesson, len(lessonNames), false)
			if opt.lesson == practiceTutorial || opt.lesson == practiceTemple {
				if g.button(rl.NewRectangle(left+total-195, y+40, 195, 38), "Ver guía", false, arenaChallengePrompt) || menuPress(rl.KeyG, rl.GamepadButtonRightFaceUp) {
					dest = "guia-tutorial"
				}
			} else if opt.lesson == practiceFree {
				lettering(g.body, "Comprueba el movimiento en la sala de práctica.", left, y+51, 16, 0, ink)
				if g.button(rl.NewRectangle(left+total-245, y+40, 245, 38), "Prueba de mando", false, arenaChallengePrompt) || menuPress(rl.KeyG, rl.GamepadButtonRightFaceUp) {
					dest = "prueba-mando"
				}
			}
			if opt.lesson == practiceTutorial {
				lettering(g.body, "Aprende a moverte, atacar y defenderte con tu clase.   ·   15 min", left, y+51, 16, 0, ink)
			} else if opt.lesson == practiceTemple {
				lettering(g.body, "Avanza por el templo y despeja el camino al santuario.   ·   10 min", left, y+51, 16, 0, ink)
			} else if opt.lesson != practiceFree {
				g.modeChoice(left, y+43, "Blanco", opt.targets[opt.target].foe.name, &opt.target, len(opt.targets), true)
			}
		case "arena", "duelo":
			g.modeChoice(left, y, "Mapa", arenas[opt.arena], &opt.arena, len(arenas), false)
			if cards[g.modeIndex].mode == "duelo" {
				label := "Sin retraso añadido"
				if opt.latency != 0 {
					label = fmt.Sprintf("%d ms de ida y vuelta", duelDelays[opt.latency])
				}
				g.modeChoice(left, y+43, "Latencia J2", label, &opt.latency, len(duelDelays), true)
			} else {
				if g.button(rl.NewRectangle(left+total-198, top-64, 198, 37), "Historial", false, arenaChallengePrompt) || menuPress(rl.KeyG, rl.GamepadButtonRightFaceUp) {
					dest = "historial"
				}
				g.selectArenaGame(left, y)
				if g.button(rl.NewRectangle(left+total-443, top-64, 231, 37), "Código o CSV   Ctrl + V", false) || controlPress(rl.KeyV) {
					g.pasteCPUCode()
				} else if modes := opt.modesForMap(); len(modes) > len(arenaGames) {
					key := "V"
					if prompts.row != 0 {
						key = "Select"
					}
					if g.button(rl.NewRectangle(left+174, g.height-48, 207, 35), key+"    CPU vs CPU", false) || menuPress(rl.KeyV, rl.GamepadButtonMiddleLeft) {
						g.notice = ""
						if opt.activity < len(arenaGames) {
							opt.activity = modes[len(arenaGames)]
						}
						opt.editExhibition(opt.activity - len(arenaGames))
					}
				}
				if i := opt.activity - len(arenaGames); i >= 0 {
					if g.button(rl.NewRectangle(left+total-395, g.height-48, 192, 35), "Alineación", false, cellsPrompt) || menuPress(rl.KeyK, rl.GamepadButtonRightFaceLeft) {
						opt.editor = &lineupEditor{draft: opt.lineups[i], seat: 1, mode: i, rounds: max(1, opt.rounds[i])}
					}
				}
			}
		}
		if g.notice != "" {
			lettering(g.body, fittedLabel(g.body, g.notice, total-10, 14), left, y+86, 14, 0, gold)
		}
		if g.button(rl.NewRectangle(left, g.height-48, 160, 35), "Volver", false, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
			dest = "heroes"
		}
		horizontalPrompt.draw(g.width/2-51, g.height-49, 30, ink)
		lettering(g.body, "Modo", g.width/2-15, g.height-40, 15, 0, ink)
		if g.button(rl.NewRectangle(left+total-185, g.height-48, 185, 35), "Entrar", true, confirmPrompt) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
			dest = cards[g.modeIndex].mode
		}
	})
	if dest == "practica" && g.mode.lesson == practiceLab {
		return "movimientos"
	}
	return
}
