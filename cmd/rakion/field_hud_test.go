package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPadIconFamilies(t *testing.T) {
	for name, want := range map[string]int{"XInput Controller": 1, "PS4 Controller": 2, "Nintendo Switch Pro Controller": 3, "USB gamepad": 3} {
		if row := padIconRow(name); row != want {
			t.Errorf("%s: %d", name, row)
		}
	}
}
func TestChatBounds(t *testing.T) {
	var c fieldChat
	for i := 0; i < 17; i++ {
		c.record("Tú", strings.Repeat("á", 100), 0)
	}
	c.record("Tú", " \n\t ", 1)
	if len(c.history) != 12 || !utf8.ValidString(c.history[0]) || len(cleanChat(strings.Repeat("á", 100))) > chatBytes {
		t.Fatal(c.history)
	}
}
