package main

import (
	"fmt"
	rl "github.com/gen2brain/raylib-go/raylib"
	"strings"
	"unicode"
	"unicode/utf8"
)

const chatBytes = 144

var quickChat = [...]string{"¡Hola!", "¡Vamos!", "Necesito ayuda.", "Objetivo a la vista.", "¡Buen duelo!"}

type fieldChat struct {
	open    bool
	squad   bool
	draft   string
	choice  int
	history []string
	until   float64
}

func cleanChat(text string) string {
	var b strings.Builder
	for _, r := range text {
		if !unicode.IsPrint(r) || r == utf8.RuneError {
			continue
		}
		if b.Len()+utf8.RuneLen(r) > chatBytes {
			break
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}
func (c *fieldChat) record(author, text string, now float64) {
	if text = cleanChat(text); text != "" {
		if len(c.history) == 12 {
			copy(c.history, c.history[1:])
			c.history = c.history[:11]
		}
		c.history = append(c.history, author+"  ·  "+text)
		c.until = now + 7
	}
}

func (c *fieldChat) choices() int {
	if c.squad {
		return len(battleCommands) + len(quickChat)
	}
	return len(quickChat)
}
func (c *fieldChat) phrase() string {
	i := c.choice
	if c.squad {
		if i >= 0 && i < len(battleCommands) {
			return battleCommands[i].call
		}
		i -= len(battleCommands)
	}
	if i < 0 || i >= len(quickChat) {
		return ""
	}
	return quickChat[i]
}

// Returns true for the entire open/close frame so text never triggers gameplay.
func (c *fieldChat) input(key, button int32, pressed func(int32) bool) (bool, string) {
	if !rl.IsWindowFocused() {
		return c.open, ""
	}
	if !c.open {
		fromPad := pressed(button)
		if !rl.IsKeyPressed(key) && !fromPad {
			return false, ""
		}
		c.open = true
		c.draft = ""
		c.choice = -1
		for rl.GetCharPressed() != 0 {
		}
		if fromPad {
			c.choice = 0
		}
		return true, ""
	}
	if rl.IsKeyPressed(rl.KeyEscape) || pressed(rl.GamepadButtonRightFaceRight) {
		c.open = false
		return true, ""
	}
	if c.squad {
		for i, cmd := range battleCommands {
			if rl.IsKeyPressed(rl.KeyF1 + int32(i)) {
				c.open = false
				return true, cmd.call
			}
		}
	}
	if rl.IsKeyPressed(rl.KeyDown) || pressed(rl.GamepadButtonLeftFaceDown) {
		c.choice = (c.choice + 1) % c.choices()
	} else if rl.IsKeyPressed(rl.KeyUp) || pressed(rl.GamepadButtonLeftFaceUp) {
		c.choice = (max(0, c.choice) + c.choices() - 1) % c.choices()
	}
	for r := rl.GetCharPressed(); r != 0; r = rl.GetCharPressed() {
		if unicode.IsPrint(r) && len(c.draft)+utf8.RuneLen(r) <= chatBytes {
			c.draft += string(r)
			c.choice = -1
		}
	}
	if consoleKey(rl.KeyBackspace) {
		_, n := utf8.DecodeLastRuneInString(c.draft)
		c.draft = c.draft[:len(c.draft)-n]
		c.choice = -1
	}
	if rl.IsKeyPressed(rl.KeyEnter) || pressed(rl.GamepadButtonRightFaceDown) {
		msg := c.draft
		if c.choice >= 0 {
			msg = c.phrase()
		}
		c.open = false
		return true, cleanChat(msg)
	}
	return true, ""
}

// Wrap long unbroken words as well as sentences. The editor stays bounded at any UI scale.
func chatRows(text string, w, size int32) []string {
	var rows []string
	line := ""
	for _, r := range text {
		next := line + string(r)
		if line != "" && textWidth(next, size) > w {
			rows = append(rows, line)
			next = string(r)
		}
		line = next
	}
	return append(rows, line)
}
func (c *fieldChat) draw(x, bottom int32, channel string) {
	const w int32 = 370
	if !c.open {
		if len(c.history) > 0 && rl.GetTime() < c.until {
			rows := chatRows(c.history[len(c.history)-1], w-24, 14)
			h := 12 + int32(len(rows))*18
			for i, row := range rows {
				hudInscription(row, x, bottom-h+5+int32(i)*18, 14, ink)
			}
		}
		return
	}
	const h int32 = 210
	y := bottom - h
	fieldPlate(x, y, w, h)
	orders := c.squad && c.draft == "" && c.choice < len(battleCommands)
	if orders {
		channel = "EQUIPO AZUL    /    ÓRDENES"
	}
	uiText("CHAT   /   "+channel, x+12, y+8, 13, gold)
	var rows []string
	for i := len(c.history) - 1; i >= 0 && len(rows) < 5; i-- {
		rows = append(chatRows(c.history[i], w-24, 14), rows...)
	}
	if len(rows) > 5 {
		rows = rows[len(rows)-5:]
	}
	if len(rows) == 0 {
		rows = []string{"Todavía no hay mensajes."}
	}
	if orders {
		for i, order := range battleCommands {
			yy := y + 34 + int32(i)*23
			tint := ink
			if c.choice == i {
				tint = gold
				rl.DrawRectangle(x+8, yy-2, w-16, 22, rl.Fade(bronze, .17))
			}
			uiText(fmt.Sprintf("F%d", i+1), x+13, yy, 14, gold)
			uiText(order.call, x+47, yy, 14, tint)
			uiText(order.key, x+274, yy, 13, hudMetal)
		}
	} else {
		for i, line := range rows {
			uiText(line, x+12, y+36+int32(i)*18, 14, ink)
		}
	}
	draft := c.draft + "|"
	if c.draft == "" {
		draft = "Escribe o elige una frase…"
	}
	if c.choice >= 0 {
		draft = c.phrase()
	}
	lines := chatRows(draft, w-34, 15)
	rl.DrawRectangle(x+10, y+132, w-20, 31, hudWell)
	uiText(lines[len(lines)-1], x+16, y+137, 15, ink)
	at := x + 10
	at += drawActionPlate(at, y+174, verticalPrompt, "Frases") + 12
	at += drawActionPlate(at, y+174, confirmPrompt, "Enviar") + 12
	drawActionPlate(at, y+174, backPrompt, "Cerrar")
}

// Solo play shares the chat panel with a short, factual encounter journal.
type fieldJournal struct {
	level    *geometry
	supplies int
	rival    string
	defeated bool
}

func (j *fieldJournal) update(c *fieldChat, s *scene, now float64) {
	d := &s.level.duel
	n := s.level.activeItems().collected
	if j.level != s.level {
		*j = fieldJournal{level: s.level, supplies: n}
		if id, title := s.level.campaignTitle(); id > 0 {
			c.record("Campaña", fmt.Sprintf("Etapa %02d · %s", id, title), now)
		} else if m := s.level.waves; m != nil && m.tutorial != nil {
			c.record("Entrenamiento", m.tutorialName(s), now)
		} else if !s.level.practiceFloor {
			c.record("Arena", "Has entrado en "+s.mapName+".", now)
		}
		// The split HUD already names the match. Keep the entry in the
		// journal without displaying it over a second player's camera.
		if s.splitRound() != nil {
			c.until = now
		}
	}
	if n > j.supplies {
		c.record("Objetos", fmt.Sprintf("Salud recogida: %d / %d", n, len(s.level.activeItems().placements)), now)
	}
	j.supplies = n
	if !d.active || s.level.inStage() || s.level.practiceFloor {
		j.rival = ""
		j.defeated = false
		return
	}
	foe := d.duelLabel()
	defeated := d.enemyHP == 0 || d.playerHP == 0
	if j.rival != foe || j.defeated && !defeated {
		c.record("Arena", "Duelo con "+foe+".", now)
	} else if defeated && !j.defeated {
		msg := foe + " derrotado."
		if d.playerHP == 0 {
			msg = "Has caído."
		}
		c.record("Arena", msg, now)
	}
	j.rival, j.defeated = foe, defeated
}
