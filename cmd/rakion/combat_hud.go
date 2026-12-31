package main

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	hudMetal = rl.NewColor(193, 184, 146, 255)
	hudWell  = rl.NewColor(16, 24, 25, 235)
	hudAmber = rl.NewColor(231, 179, 96, 255)
)

// Coordinates here are logical HUD pixels, shared with the stage overlays.
func hudMeter(x, y, w, h int32, value, capacity int, dark, light rl.Color) {
	rl.DrawRectangle(x-2, y-2, w+4, h+4, hudWell)
	rl.DrawRectangle(x-1, y-1, w+2, h+2, hudMetal)
	rl.DrawRectangle(x, y, w, h, hudWell)
	fill := int32(float32(w) * float32(max(0, min(value, capacity))) / float32(max(1, capacity)))
	if fill > 0 {
		rl.DrawRectangleGradientV(x, y, fill, h, light, dark)
		rl.DrawRectangle(x+fill-1, y, 1, h, light)
	}
}

func hudInscription(label string, x, y, size int32, tint rl.Color) {
	uiText(label, x+1, y+1, size, rl.Black)
	uiText(label, x, y, size, tint)
}

func hudSeal(x, y, radius int32, accent rl.Color) {
	rl.DrawCircle(x, y+1, float32(radius+2), hudWell)
	rl.DrawCircle(x, y, float32(radius), hudMetal)
	rl.DrawCircle(x, y, float32(radius-1), hudWell)
	rl.DrawCircleLines(x, y, float32(radius-4), accent)
}

// Logical HUD pixels; enlarge the combat cluster without changing the menu/radar scale.
const (
	vitalRadius           = 134
	vitalOriginFromBottom = 168
	vitalLabelOffset      = 75
	vitalLabelFromBottom  = 46
	vitalLabelSize        = 18
	chaosBeadRadius       = 10
	cellSlotSize          = 34
	cellSlotPitch         = 42
)

func (s *scene) drawCombatHUD(width, height int32) {
	s.level.hitChain.draw(width, height)
	class := s.combatClass()
	// Keep actions in the equipment corner, away from the hero and the sight.
	x := int32(20)
	row := height - 33
	if s.lab {
		x += drawActionPlate(x, row, backPrompt, "Volver al visor") + 14
		hudInscription("R / Select    Repetir", x, row, 15, gold)
	} else if s.guide != nil {
		x += drawActionPlate(x, row, backPrompt, "Volver a la guía") + 14
		if m := s.level.waves; m != nil && m.tutorial != nil {
			if m.tutorial.loan && !m.tutorial.summoned {
				drawActionPlate(x, row, bagPrompt, "Taurus")
			}
		} else if m != nil {
			drawActionPlate(x, row, bagPrompt, "Invocar")
		}
	} else {
		x += drawActionPlate(x, row, pausePrompt, "Pausa") + 12
		channel := "Chat"
		if m := s.level.waves; m != nil && m.battle.canOrder() {
			channel = "Órdenes"
		}
		x += drawActionPlate(x, row, chatPrompt, channel) + 12
		if m := s.level.waves; m != nil && m.tutorial != nil {
			if m.tutorial.loan && !m.tutorial.summoned {
				drawActionPlate(x, row, bagPrompt, "Taurus")
			}
		} else if m != nil && m.battle != nil {
			drawActionPlate(x, row, bagPrompt, "Equipo")
		} else if s.level.inStage() {
			drawActionPlate(x, row, bagPrompt, "Mochila")
			s.level.drawPotionTimes(height)
		}
	}
	d := &s.level.duel
	maxHP, maxArmor := class.maxHealth(), 0
	if class != nil {
		maxArmor = class.stats.armor
	}
	hp, armor := maxHP, maxArmor
	if d.active || s.level.inStage() {
		hp, armor = d.playerHP, d.playerArmor
	}
	cx := width / 2
	center := rl.NewVector2(float32(cx), float32(height-vitalOriginFromBottom))
	tint := healGreen
	label := "Vida"
	if hp*4 <= maxHP {
		label = "Vida baja"
		tint = rl.Orange
	}
	drawVitalArc(center, vitalRadius, 15, hp, maxHP, tint)
	right := cx - vitalLabelOffset
	text := fmt.Sprintf("%s  %d/%d", label, hp, maxHP)
	hudInscription(text, right-textWidth(text, vitalLabelSize), height-vitalLabelFromBottom, vitalLabelSize, ink)
	if maxArmor > 0 {
		drawVitalArc(center, vitalRadius-19, 4, armor, maxArmor, hudAmber)
		text = fmt.Sprintf("Armadura  %d", armor)
		hudInscription(text, right-textWidth(text, 14), height-23, 14, hudAmber)
	}
	if s.guarding {
		hudInscription("Guardia", cx-192, height-99, 14, rl.SkyBlue)
	}
	if class != nil {
		s.drawChaosBeads(center, height)
	}
	if d.hurtLeft > 0 {
		text = fmt.Sprintf("-%d vida  ·  -%d armadura", d.hurtHP, d.hurtArmor)
		hudInscription(text, cx-textWidth(text, 14)/2, height-124, 14, rl.Fade(hudAmber, min(1, d.hurtLeft*3)))
	}
	for _, h := range s.level.combatFX.heals {
		if h.target == healingPlayer && h.gain > 0 && hp > 0 {
			text = fmt.Sprintf("+%d vida", h.gain)
			hudInscription(text, cx-textWidth(text, 14)/2, height-96, 14, rl.Fade(healGreen, min(1, h.left*3)))
		}
	}
	actor := s.activeActor()
	gear := actor.gear()
	if gear == nil {
		return
	}
	y := height - 61
	hudSeal(35, y+5, 14, hudMetal)
	drawWeaponMark(35, y+5, gear.clipPrefix)
	name := strings.ToUpper(gear.label)
	hudInscription(name, 57, y-4, 15, ink)
	after := int32(64) + textWidth(name, 15)
	if actor == s.actor {
		combatWeaponPrompt.draw(float32(after), float32(y-6), 21, ink)
		after += 25
	}
	caption := "Cambiar"
	switch {
	case actor != s.actor:
		caption = "Forma Caos"
	case s.shurikenEquipped():
		caption = fmt.Sprintf("%d/%d listos", shurikenCapacity-d.shurikenUsed, shurikenCapacity)
	case class != nil && class.id == "mage" && actor.weaponSlot == 0:
		caption = fmt.Sprintf("Bendición %d/4", 4-s.level.blessings.casts)
	}
	hudInscription(caption, after, y-2, 13, hudMetal)
}

// Only the narrow track is shaded; the interior of the crescent is transparent.
func drawVitalArc(center rl.Vector2, radius, thickness float32, value, capacity int, tint rl.Color) {
	const start, end = 119, 169
	rl.DrawRing(center, radius-thickness-1, radius+1, start, end, 22, hudWell)
	if value > 0 && capacity > 0 {
		amount := float32(min(value, capacity)) / float32(capacity)
		rl.DrawRing(center, radius-thickness, radius, start, start+(end-start)*amount, 22, tint)
	}
}

// Positions run from the foot of the arc up its right side, mirroring the life arc.
var chaosBeadOffsets = func() (out [chaosPointCost]rl.Vector2) {
	for i := range out {
		angle := (61 - float64(i)*50/float64(len(out)-1)) * math.Pi / 180
		out[i] = rl.NewVector2(vitalRadius*float32(math.Cos(angle)), vitalRadius*float32(math.Sin(angle)))
	}
	return
}()

func (s *scene) drawChaosBeads(center rl.Vector2, height int32) {
	m, active := s.level.waves, s.level.chaosTime()
	var label string
	switch {
	case active > 0:
		label = fmt.Sprintf("Caos  %d s", int(math.Ceil(float64(active))))
	case m != nil && m.formation == nil:
		filled := min(chaosPointCost, max(0, m.chaosPoints))
		label = fmt.Sprintf("Caos  %d/%d", filled, chaosPointCost)
		if m.chaosHalf && filled < chaosPointCost {
			label = fmt.Sprintf("Caos  %d,5/%d", filled, chaosPointCost)
		}
	default:
		return
	}
	fire := active <= 0 && m.chaosReady() && m.beadFill(chaosPointCost-1) >= 1
	clock := float32(0)
	if m != nil {
		clock = m.elapsed
	}
	if fire { // A continuous ember trail links the five flames only at full charge.
		for i := 1; i < len(chaosBeadOffsets); i++ {
			a, b := rl.Vector2Add(center, chaosBeadOffsets[i-1]), rl.Vector2Add(center, chaosBeadOffsets[i])
			rl.DrawLineEx(a, b, 8, rl.NewColor(255, 83, 10, 65))
			rl.DrawLineEx(a, b, 2, rl.NewColor(255, 167, 40, 210))
		}
	}
	for i, offset := range chaosBeadOffsets {
		var fill float32
		if active > 0 {
			duration := float32(chaosDuration)
			if m != nil {
				duration += m.chaosBonus
			}
			fill = min(1, max(0, chaosPointCost*active/duration-float32(i)))
		} else {
			fill = m.beadFill(i)
		}
		drawEmber(rl.Vector2Add(center, offset), fill, fire, i, clock)
	}
	x := int32(center.X) + vitalLabelOffset
	hudInscription(label, x, height-vitalLabelFromBottom, vitalLabelSize, ink)
	if active <= 0 && m.chaosReady() {
		chaosPrompt.draw(float32(x), float32(height-24), 21, gold)
		hudInscription("Transformar", x+25, height-23, 14, gold)
	}
}

func drawWeaponMark(x, y int32, weapon string) {
	line := func(x1, y1, x2, y2 int32) {
		rl.DrawLineEx(rl.NewVector2(float32(x+x1), float32(y+y1)), rl.NewVector2(float32(x+x2), float32(y+y2)), 2, ink)
	}
	switch weapon {
	case "Bow":
		line(-8, -11, 3, -7)
		line(3, -7, 8, 0)
		line(8, 0, 3, 7)
		line(3, 7, -8, 11)
		line(-8, 11, -8, -11)
		line(-11, 0, 12, 0)
	case "Shuriken":
		line(-12, 1, -1, -4)
		line(-1, -4, 1, -12)
		line(1, -12, 4, -1)
		line(4, -1, 12, 1)
		line(12, 1, 1, 4)
		line(1, 4, -1, 12)
		line(-1, 12, -4, 1)
		line(-4, 1, -12, 1)
		rl.DrawCircle(x, y, 3, hudWell)
	case "Axe", "Maul":
		line(-8, 11, 6, -9)
		line(-2, -10, 11, -1)
		line(-4, -7, 9, 2)
	case "Mace", "Wand":
		line(-8, 12, 4, -5)
		rl.DrawPoly(rl.NewVector2(float32(x+5), float32(y-7)), 4, 6, 0, ink)
	default: // Sword, katana, dirk or throwing dagger.
		line(-8, 11, 7, -9)
		line(-8, 0, 2, 7)
		line(1, 2, 9, -12)
	}
}

// The six self-refilling dummies share a damage board. Avoid six
// overlapping nameplates, but keep their per-hit numbers in the world.
func (s *scene) drawRivalHUD(camera rl.Camera3D, scale float32, width, height int32) {
	var labels overheadLayout
	draw := func(d *encounter, ally, focus, practice bool) {
		if d.enemyHP <= 0 {
			return
		}
		hp := d.enemyHP
		name := d.foe().name
		if !d.foe().character {
			name = d.duelLabel()
		}
		if !ally && s.level.supplies.scoutUntil > s.level.missionTime() {
			name += fmt.Sprintf(" · %d/%d HP", hp, d.foe().hp)
		}
		if hit := d.practiceHit; hit.left > 0 {
			if practice {
				hp = max(1, hp-hit.damage)
			}
			if d.knockedDown {
				name += " · Derribo"
			}
		}
		s.drawOverhead(rl.Vector3Add(d.pos, rl.Vector3{Y: d.hudHeight()}), name, hp, d.foe().hp, ally, focus, camera, scale, width, height, &labels)
	}
	if m := s.level.waves; m != nil {
		if !m.finished && m.formation == nil {
			if a := m.battle; a != nil && a.series.cpu {
				labels.used[0] = labelBounds{0, 0, width, 87}
				labels.used[1] = labelBounds{width/2 - 376, height - 176, width/2 + 376, height}
				labels.n = 2
				if a.watching != 0 {
					draw(&a.human.encounter, a.mode != soloBattle, false, false)
				}
			}
			if m.party != nil {
				labels.used[0] = labelBounds{0, 0, width, 102}
				labels.used[1] = labelBounds{width/2 - 12, height/2 - 12, width/2 + 12, height/2 + 12}
				labels.n = 2
				for i, seat := range m.party.seats {
					b := seat.body
					if b == s.cameraSubject() || b.level.duel.playerHP <= 0 {
						continue
					}
					head := rl.Vector3Add(b.playerDrawPos(), rl.Vector3{Y: 2})
					point, ok := s.hudProjection(head, camera, scale, width, height)
					if !ok {
						continue
					}
					x, y, ok := labels.partyMarker(int32(point.X), int32(point.Y), width, height)
					if !ok {
						continue
					}
					tint := partyColor(i)
					rl.DrawRectangle(x-31, y-9, 62, 18, rl.Fade(hudWell, .81))
					hudInscription(fmt.Sprintf("J%d", i+1), x-28, y-7, 12, tint)
					hudMeter(x-8, y-2, 35, 4, b.level.duel.playerHP, b.level.duel.hero.maxHealth(), iron, tint)
				}
			}
			if m.target >= 0 && m.target < len(m.enemies) {
				c := &m.enemies[m.target]
				draw(&c.encounter, c.friendly, true, false)
			}
			for i := range m.enemies {
				if i == m.target || m.battle != nil && m.battle.series.cpu && i+1 == m.battle.watching {
					continue
				}
				c := &m.enemies[i]
				draw(&c.encounter, c.friendly, false, false)
			}
		}
	} else if d := &s.level.duel; d.active {
		draw(d, false, true, d.practice != nil)
	}
	if m := s.level.waves; m == nil || m.battle == nil || !m.battle.series.cpu {
		s.drawDamageMarks(&s.level.combatFX.damage, camera, scale, width, height)
	}
}
