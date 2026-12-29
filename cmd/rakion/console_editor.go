package main

import (
	"strings"
	"unicode"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const consoleLineLimit = 128

func (c *gameConsole) setLine(text string) {
	c.input = []rune(text)
	c.cursor, c.anchor = len(c.input), len(c.input)
}

func (c *gameConsole) selection() (int, int) {
	return min(c.anchor, c.cursor), max(c.anchor, c.cursor)
}

func (c *gameConsole) replace(start, end int, text []rune) {
	text = text[:min(len(text), consoleLineLimit-len(c.input)+(end-start))]
	line := make([]rune, 0, len(c.input)-(end-start)+len(text))
	line = append(line, c.input[:start]...)
	line = append(line, text...)
	c.input = append(line, c.input[end:]...)
	c.cursor = start + len(text)
	c.anchor = c.cursor
}

func (c *gameConsole) insert(text string) {
	start, end := c.selection()
	var chars []rune
	for _, ch := range text {
		if ch == '\n' || ch == '\r' || len(chars) == consoleLineLimit {
			break
		}
		if unicode.IsPrint(ch) {
			chars = append(chars, ch)
		}
	}
	if len(chars) == 0 {
		return
	}
	if c.reply != "" && chars[0] == '/' {
		start, end = 0, len(c.input)
	} else if start == 1 && len(c.input) == 1 && c.input[0] == '/' && chars[0] == '/' {
		start = 0 // paste a complete command over the opening slash
	}
	c.replace(start, end, chars)
	c.edited()
}

func (c *gameConsole) nextCursor(dir int, word bool) int {
	i := c.cursor
	if !word {
		return max(0, min(len(c.input), i+dir))
	}
	if dir < 0 {
		for i > 0 && unicode.IsSpace(c.input[i-1]) {
			i--
		}
		for i > 0 && !unicode.IsSpace(c.input[i-1]) {
			i--
		}
	} else {
		for i < len(c.input) && !unicode.IsSpace(c.input[i]) {
			i++
		}
		for i < len(c.input) && unicode.IsSpace(c.input[i]) {
			i++
		}
	}
	return i
}

func (c *gameConsole) applySuggestion(name string) {
	end := c.cursor
	for end < len(c.input) && !unicode.IsSpace(c.input[end]) {
		end++
	}
	c.replace(0, end, []rune(name))
	c.reply, c.recall = "", 0
}

func consoleKey(key int32) bool {
	return rl.IsKeyPressed(key) || rl.IsKeyPressedRepeat(key)
}

func (c *gameConsole) editLine(ctrl, shift bool) {
	start, end := c.selection()
	switch {
	case ctrl && rl.IsKeyPressed(rl.KeyA):
		c.anchor, c.cursor = 0, len(c.input)
	case ctrl && rl.IsKeyPressed(rl.KeyV):
		c.insert(rl.GetClipboardText())
		return
	case ctrl && (rl.IsKeyPressed(rl.KeyC) || rl.IsKeyPressed(rl.KeyX)):
		if start != end {
			rl.SetClipboardText(string(c.input[start:end]))
			if rl.IsKeyPressed(rl.KeyX) {
				c.replace(start, end, nil)
				c.edited()
			}
		}
		return
	case consoleKey(rl.KeyBackspace), consoleKey(rl.KeyDelete):
		if start == end {
			if consoleKey(rl.KeyBackspace) {
				start = c.nextCursor(-1, ctrl)
			} else {
				end = c.nextCursor(1, ctrl)
			}
		}
		c.replace(start, end, nil)
		c.edited()
		return
	default:
		switch {
		case consoleKey(rl.KeyLeft):
			c.cursor = c.nextCursor(-1, ctrl)
			if !shift && start != end {
				c.cursor = start
			}
		case consoleKey(rl.KeyRight):
			c.cursor = c.nextCursor(1, ctrl)
			if !shift && start != end {
				c.cursor = end
			}
		case rl.IsKeyPressed(rl.KeyHome):
			c.cursor = 0
		case rl.IsKeyPressed(rl.KeyEnd):
			c.cursor = len(c.input)
		default:
			return
		}
		if !shift {
			c.anchor = c.cursor
		}
	}
	c.edited()
}

// Keep each explicit line (stat sheets and help), and wrap long replies
// using the actual panel font so a hint never crosses the panel border.
func consoleReplyLines(text string, fits func(string) bool) []string {
	var lines []string
	for _, paragraph := range strings.Split(text, "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			next := strings.TrimSpace(line + " " + word)
			if line != "" && !fits(next) {
				lines = append(lines, line)
				line = word
			} else {
				line = next
			}
		}
		lines = append(lines, line)
	}
	return lines
}
