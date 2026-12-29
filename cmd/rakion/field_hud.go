package main

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Inset plates share the same logical coordinate space as the world markers.
func fieldPlate(x, y, w, h int32) {
	rl.DrawRectangleGradientH(x, y, w, h, rl.NewColor(15, 20, 22, 239), rl.NewColor(26, 29, 30, 201))
	rl.DrawRectangle(x, y, w, 1, rl.Fade(hudMetal, .72))
	rl.DrawRectangle(x, y+h-1, w, 1, rl.Fade(bronze, .65))
	for _, edge := range []int32{x, x + w - 2} {
		rl.DrawRectangle(edge, y, 2, 6, hudMetal)
		rl.DrawRectangle(edge, y+h-6, 2, 6, bronze)
	}
}

func drawActionPlate(x, y int32, prompt inputPrompt, label string) int32 {
	prompt.draw(float32(x), float32(y), 23, ink)
	hudInscription(label, x+27, y+3, 14, ink)
	return 27 + textWidth(label, 14)
}

func (s *scene) drawArenaOrders(width int32) {
	d := &s.level.duel
	if d.practice != nil {
		d.practice.hud()
		return
	}
	const w int32 = 252
	x, y := width-w-20, int32(16)
	if s.showHitboxes {
		y = 79
	}
	heading := "ARENA   /   ENCUENTROS"
	if d.active {
		heading = "DUELO   /   RIVAL"
		if d.challenge {
			heading = fmt.Sprintf("DESAFÍO   /   RONDA %d DE %d", d.rival+1, len(opponents))
		}
	}
	hudInscription(heading, x+15, y+8, 12, gold)
	if !d.active {
		drawActionPlate(x+14, y+33, arenaDuelPrompt, "Duelo con "+s.level.duelName())
		drawActionPlate(x+14, y+60, arenaChallengePrompt, "Desafío de tres rondas")
	} else {
		foe := d.foe()
		s.hudArt.drawCell(portraitClass(strings.ToLower(foe.name)), rl.NewRectangle(float32(x+12), float32(y+31), 47, 47), true)
		hudInscription(d.duelLabel(), x+67, y+29, 18, ink)
		hp := fmt.Sprintf("%d / %d", d.enemyHP, foe.hp)
		hudInscription(hp, x+w-textWidth(hp, 12)-14, y+54, 12, ink)
		hudMeter(x+67, y+73, w-83, 5, d.enemyHP, foe.hp, rl.Maroon, rl.NewColor(236, 94, 82, 255))
		hudInscription(fmt.Sprintf("%.1f s", d.battleTime), x+67, y+54, 12, hudAmber)
		if d.challenge {
			drawActionPlate(x+14, y+89, arenaDuelPrompt, "Salir al duelo")
		} else if d.playerHP > 0 && d.enemyHP > 0 {
			drawActionPlate(x+14, y+89, arenaDuelPrompt, "Reiniciar duelo")
		}
		title, sub := "", ""
		next := arenaDuelPrompt
		switch {
		case d.playerHP == 0:
			title, sub = "Has caído", "Reintentar"
			if d.challenge {
				next = arenaChallengePrompt
			}
		case d.enemyHP == 0:
			title, sub = "Rival derrotado", "Otro duelo"
			if d.challenge {
				next = arenaChallengePrompt
				if d.rival+1 < len(opponents) {
					sub = "Siguiente rival: " + opponents[d.rival+1].name
				} else {
					title, sub = "¡Desafío superado!", "Volver a jugar"
				}
			}
		case d.attackWindup > 0:
			title, sub = foe.warning, fmt.Sprintf("¡Muévete!    %.1f s", d.attackWindup)
			hudMeter(width/2-78, 139, 156, 4, int(1000*(foe.windup-d.attackWindup)), int(1000*foe.windup), rl.Maroon, hudAmber)
			next = noPrompt
		}
		if title != "" {
			hudInscription(title, (width-textWidth(title, 22))/2, 83, 22, gold)
			if next == noPrompt {
				hudInscription(sub, (width-textWidth(sub, 14))/2, 116, 14, ink)
			} else {
				drawActionPlate((width-textWidth(sub, 14)-27)/2, 112, next, sub)
			}
		}
	}
	if d.message != "" {
		hudChip(d.message, 20, 79, 15, ink)
	}
}
