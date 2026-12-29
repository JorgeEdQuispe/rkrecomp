package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// One hit is one resolved damage result on a victim. A sweep can count
// several victims; the Caos multiplier increases damage, not the hit count.
type hitChain struct {
	Hits, Damage int32
	Left         float32
}

func (h *hitChain) advance(dt float32) {
	h.Left -= dt
	if h.Left <= 0 {
		*h = hitChain{}
	}
}

func (h *hitChain) record(damage int) {
	if damage > 0 {
		h.Hits++
		h.Damage += int32(damage)
		h.Left = 2
	}
}

func (h hitChain) draw(width, height int32) {
	if h.Hits == 0 {
		return
	}
	title := fmt.Sprintf("Hit ×%d", h.Hits)
	label := fmt.Sprintf("%d de daño", h.Damage)
	right, y := width-22, height/2-22
	w := textWidth(title, 26)
	hudInscription(title, right-w, y, 26, gold)
	hudInscription(label, right-textWidth(label, 15), y+31, 15, ink)
	n := int32(float32(w) * h.Left / 2)
	rl.DrawRectangle(right-n, y+52, n, 2, gold)
}
