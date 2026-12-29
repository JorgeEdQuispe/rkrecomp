package main

import (
	"fmt"
	"log"
	"unicode"
	"unicode/utf8"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type localPlayerView struct {
	selected      int
	records       [localPlayerCount]playerSummary
	editing       bool
	draft, notice string
	key           int
	upper         bool
}

type playerSummary struct {
	cleared, next, rounds, wins, gold, exp int
	levels                                 [len(classes)]int
	partial                                bool
}

func (p *localPlayers) menu(s *scene) localPlayerView {
	v := localPlayerView{selected: p.active}
	for i := range p.names {
		slot := scene{progressDir: p.directory(i)}
		b := slot.readCampaignHistory(totalsOnly)
		a := b.arena.total
		r := playerSummary{cleared: b.cleared, next: b.next, rounds: a.rounds, wins: a.wins, gold: b.earnedGold + a.Gold, exp: b.earnedExp + a.Exp, partial: b.incomplete || b.arenaError != nil}
		for j := range classes {
			if growth, err := s.growthFor(j); err == nil {
				r.levels[j] = growth.Level(b.credits[j].exp)
			}
		}
		v.records[i] = r
	}
	return v
}

func (v *localPlayerView) draw(g *gallery, p *localPlayers) (back, play bool) {
	if !v.editing {
		step := 0
		wheel := rl.GetMouseWheelMove()
		if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) || wheel < 0 {
			step = 1
		}
		if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) || wheel > 0 {
			step = -1
		}
		if step != 0 {
			v.selected = cycleIndex(v.selected, step, len(p.names))
			v.notice = ""
		}
	}
	g.frame(nil, func() {
		g.chrome("JUGADORES", "LOCAL    /    GUARDADO EN ESTA PC")
		g.panel((g.width-830)/2, (g.height-482)/2+9, func() {
			fieldPlate(0, 0, 830, 482)
			lettering(g.display, "Elige tu perfil", 25, 15, 31, .3, ink)
			rightText(g.body, "Tu campaña, equipo y criaturas se guardan juntos.", 803, 30, 15, 0, bronze)
			rl.DrawLine(26, 68, 804, 68, rl.Fade(bronze, .58))
			for i, name := range p.names {
				y := float32(86 + 51*i)
				r := rl.NewRectangle(24, y, 328, 45)
				hover := !v.editing && rl.CheckCollisionPointRec(g.mouse, r)
				if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
					v.selected, v.notice = i, ""
				}
				label, number := ink, bronze
				if v.selected == i {
					rl.DrawRectangleRounded(r, .15, 6, bronze)
					label, number = iron, iron
				} else if hover {
					rl.DrawRectangleRounded(r, .15, 6, rl.Fade(bronze, .2))
				} else {
					rl.DrawLine(34, int32(y)+47, 346, int32(y)+47, rl.Fade(bronze, .20))
				}
				lettering(g.body, fmt.Sprintf("%02d", i+1), 36, y+14, 14, .8, number)
				lettering(g.body, fittedLabel(g.body, name, 191, 17), 74, y+11, 17, .15, label)
				if i == p.active {
					rightText(g.body, "ACTIVO", 339, y+15, 12, .6, number)
				}
			}
			rl.DrawLine(372, 86, 372, 386, rl.Fade(bronze, .48))
			if v.editing {
				v.editName(g, p)
			} else {
				v.records[v.selected].draw(g, p.names[v.selected])
				back = g.button(rl.NewRectangle(24, 417, 145, 40), "Volver", false, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight)
				edit := g.button(rl.NewRectangle(180, 417, 172, 40), "Renombrar", false, refundPrompt) || menuPress(rl.KeyR, rl.GamepadButtonRightFaceLeft)
				play = g.button(rl.NewRectangle(603, 417, 201, 40), "Jugar", true, confirmPrompt) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
				if edit {
					v.editing, v.upper, v.key, v.draft, v.notice = true, true, 0, "", ""
					for rl.GetCharPressed() != 0 {
					}
				}
			}
			if v.notice != "" {
				centered(g.body, fittedLabel(g.body, v.notice, 758, 14), 415, 392, 14, .1, gold)
			}
		})
	})
	return back, play
}

func (r *playerSummary) draw(g *gallery, name string) {
	const x = 398
	lettering(g.display, fittedLabel(g.display, name, 390, 26), x, 84, 26, .3, ink)
	if r.partial {
		lettering(g.body, "Historial incompleto. Revisa la carpeta de progreso.", x, 148, 14, 0, gold)
		return
	}
	lettering(g.body, "CAMPAÑA", x, 135, 14, 1, bronze)
	rightText(g.body, fmt.Sprintf("%d / %d", r.cleared, len(campaignNames)), 803, 132, 17, .15, ink)
	rl.DrawRectangle(x, 160, 405, 5, rl.Fade(bronze, .25))
	rl.DrawRectangle(x, 160, int32(r.cleared*405/len(campaignNames)), 5, bronze)
	next := "¡Campaña completa!"
	if r.next > 0 {
		next = fmt.Sprintf("Siguiente   %02d   %s", r.next, campaignNames[r.next-1])
	}
	lettering(g.body, fittedLabel(g.body, next, 405, 15), x, 175, 15, 0, ink)
	lettering(g.body, "ARENA", x, 211, 14, 1, bronze)
	rightText(g.body, fmt.Sprintf("%d victorias en %d rondas", r.wins, r.rounds), 803, 210, 15, .1, ink)
	lettering(g.body, "PREMIOS", x, 242, 14, 1, bronze)
	rightText(g.body, fmt.Sprintf("%d oro   /   %d EXP", r.gold, r.exp), 803, 241, 15, .1, ink)
	rl.DrawLine(x, 277, 803, 277, rl.Fade(bronze, .48))
	for i, level := range r.levels {
		cx := float32(437 + 82*i)
		galleryArt(&g.portraits[i], rl.NewRectangle(0, 0, 64, 64), rl.NewRectangle(cx-31, 288, 62, 62), rl.White)
		title := "–"
		if level > 0 {
			title = fmt.Sprintf("Nv. %d", level)
		}
		centered(g.body, title, cx, 358, 15, .1, ink)
	}
}

// Ten columns with a space, hyphen and underscore in the last row.
// Physical typing and the on-screen keys use the same name validation.
var nameKeyboard = []rune("ABCDEFGHIJKLMNÑOPQRSTUVWXYZ0123456789 -_")

func (v *localPlayerView) typeLetter(c rune) {
	if nameChar(c) && utf8.RuneCountInString(v.draft) < localNameLimit {
		v.draft += string(c)
		v.notice = ""
	}
}

func (v *localPlayerView) editName(g *gallery, p *localPlayers) {
	lettering(g.body, "NUEVO NOMBRE", 398, 88, 14, 1, bronze)
	for code := rl.GetCharPressed(); code != 0; code = rl.GetCharPressed() {
		v.typeLetter(rune(code))
	}
	const cols = 10
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		v.key = cycleIndex(v.key, 1, len(nameKeyboard))
	}
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		v.key = cycleIndex(v.key, -1, len(nameKeyboard))
	}
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		v.key = cycleIndex(v.key, cols, len(nameKeyboard))
	}
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		v.key = cycleIndex(v.key, -cols, len(nameKeyboard))
	}
	for i, c := range nameKeyboard {
		if !v.upper {
			c = unicode.ToLower(c)
		}
		key := rl.NewRectangle(float32(397+i%cols*41), float32(171+i/cols*41), 36, 36)
		if g.button(key, string(c), i == v.key) || i == v.key && rl.IsWindowFocused() && padPressed(rl.GamepadButtonRightFaceDown) {
			v.typeLetter(c)
			v.key = i
			v.upper = c == ' '
		}
		if c == ' ' {
			tint := ink
			if i == v.key || rl.CheckCollisionPointRec(g.mouse, key) {
				tint = iron
			}
			x, y := int32(key.X), int32(key.Y)
			rl.DrawRectangle(x+8, y+21, 20, 2, tint)
			rl.DrawRectangle(x+8, y+15, 2, 6, tint)
			rl.DrawRectangle(x+26, y+15, 2, 6, tint)
		}
	}
	if g.button(rl.NewRectangle(397, 338, 175, 38), "Aa", false, nameCasePrompt) || menuPress(rl.KeyLeftShift, rl.GamepadButtonLeftTrigger1) || rl.IsKeyPressed(rl.KeyRightShift) {
		v.upper = !v.upper
	}
	if g.button(rl.NewRectangle(581, 338, 222, 38), "Borrar letra", false, nameErasePrompt) || menuPress(rl.KeyBackspace, rl.GamepadButtonRightFaceLeft) || rl.IsKeyPressedRepeat(rl.KeyBackspace) {
		if len(v.draft) > 0 {
			_, size := utf8.DecodeLastRuneInString(v.draft)
			v.draft = v.draft[:len(v.draft)-size]
			v.upper = v.draft == ""
		}
	}
	lettering(g.body, fittedLabel(g.body, v.draft+"|", 330, 20), 398, 115, 20, .1, ink)
	rightText(g.body, fmt.Sprintf("%d / %d", utf8.RuneCountInString(v.draft), localNameLimit), 804, 119, 14, 0, bronze)
	rl.DrawLine(398, 151, 803, 151, bronze)
	if g.button(rl.NewRectangle(24, 417, 145, 40), "Cancelar", false, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
		v.editing, v.notice = false, ""
		return
	}
	if g.button(rl.NewRectangle(603, 417, 201, 40), "Guardar", true, nameSavePrompt) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceUp) {
		if err := p.rename(v.selected, v.draft); err != nil {
			log.Print(err)
			v.notice = "No se pudo guardar el nombre. " + err.Error()
		} else {
			v.editing, v.notice = false, "Nombre guardado"
		}
	}
}
