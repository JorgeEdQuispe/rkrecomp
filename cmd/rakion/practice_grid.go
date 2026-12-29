package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The reference follows the room, not the target: changing weapons, removing
// the Nak, or restarting the demonstration must not reset a measurement.
type practiceMeasures struct {
	mark   rl.Vector3
	hidden bool
	trial  *padTrial
}

const gridY = .007 // Slightly above the floor; below the body footprints.

var (
	gridFine  = rl.NewColor(232, 244, 253, 36)
	gridMeter = rl.NewColor(232, 244, 253, 84)
	gridFive  = rl.NewColor(232, 244, 253, 144)
	gridX     = rl.NewColor(255, 138, 95, 255)
	gridZ     = rl.NewColor(74, 183, 255, 255)
	gridTape  = rl.NewColor(246, 154, 255, 255)
)

func floorLine(x1, z1, x2, z2 float32, tint rl.Color) {
	rl.DrawLine3D(rl.NewVector3(x1, gridY, z1), rl.NewVector3(x2, gridY, z2), tint)
}

func (s *scene) drawPracticeGrid() {
	b := s.level.bounds
	// Keep the quarter-metre subdivisions local so the distant floor does
	// not shimmer. All lines remain anchored to world coordinates.
	const fineRadius = 5
	cx, cz := float32(math.Floor(float64(s.pos.X))), float32(math.Floor(float64(s.pos.Z)))
	x1, x2 := max(cx-fineRadius, b.Min.X), min(cx+fineRadius, b.Max.X)
	z1, z2 := max(cz-fineRadius, b.Min.Z), min(cz+fineRadius, b.Max.Z)
	if x1 < x2 && z1 < z2 {
		for i := int(x1) * 4; i <= int(x2)*4; i++ {
			if i%4 != 0 {
				x := float32(i) / 4
				floorLine(x, z1, x, z2, gridFine)
			}
		}
		for i := int(z1) * 4; i <= int(z2)*4; i++ {
			if i%4 != 0 {
				z := float32(i) / 4
				floorLine(x1, z, x2, z, gridFine)
			}
		}
	}
	for i := int(b.Min.X); i <= int(b.Max.X); i++ {
		tint := gridMeter
		zMin, zMax := max(b.Min.Z, cz-16), min(b.Max.Z, cz+16)
		if i%5 == 0 {
			tint = gridFive
			zMin, zMax = b.Min.Z, b.Max.Z
		} else if abs32(float32(i)-cx) > 16 || zMin >= zMax {
			continue
		}
		if i == 0 {
			tint = gridZ
		}
		x := float32(i)
		floorLine(x, zMin, x, zMax, tint)
	}
	for i := int(b.Min.Z); i <= int(b.Max.Z); i++ {
		tint := gridMeter
		xMin, xMax := max(b.Min.X, cx-16), min(b.Max.X, cx+16)
		if i%5 == 0 {
			tint = gridFive
			xMin, xMax = b.Min.X, b.Max.X
		} else if abs32(float32(i)-cz) > 16 || xMin >= xMax {
			continue
		}
		if i == 0 {
			tint = gridX
		}
		z := float32(i)
		floorLine(xMin, z, xMax, z, tint)
	}

	mark := s.level.measures.mark
	// The horizontal tape and its vertical leg distinguish floor travel
	// from jump height. The mark keeps the real Y at the key press.
	corner := rl.NewVector3(s.pos.X, mark.Y, s.pos.Z)
	lift := rl.Vector3{Y: .022}
	from := rl.Vector3Add(mark, lift)
	bend := rl.Vector3Add(corner, lift)
	rl.DrawCircle3D(from, .1, rl.Vector3{X: 1}, 90, gridTape)
	rl.DrawLine3D(from, bend, gridTape)
	rl.DrawLine3D(bend, rl.Vector3Add(s.pos, lift), gridTape)

	// Put the ruler alongside the two footprints so short distances and
	// ticks remain visible even when the bodies are touching.
	if d := &s.level.duel; d.active && d.enemyHP > 0 {
		drawTargetRuler(s.pos, d.pos, max(s.heroBody().radius, d.movementBody().radius)+.15)
	}
}

func drawTargetRuler(hero, target rl.Vector3, offset float32) {
	length := floorDistance(hero, target)
	if length < .001 {
		return
	}
	axis := rl.NewVector3((target.X-hero.X)/length, 0, (target.Z-hero.Z)/length)
	side := rl.NewVector3(-axis.Z, 0, axis.X)
	hero.Y, target.Y = .018, .018
	start := rl.Vector3Add(hero, rl.Vector3Scale(side, offset))
	end := rl.Vector3Add(target, rl.Vector3Scale(side, offset))
	rl.DrawLine3D(start, end, gridTape)
	rl.DrawLine3D(hero, start, gridTape)
	rl.DrawLine3D(target, end, gridTape)
	for tick := 0; float32(tick)*.25 < length; tick++ {
		pos := rl.Vector3Add(start, rl.Vector3Scale(axis, float32(tick)*.25))
		size := float32(.055)
		if tick%4 == 0 {
			size = .13
		}
		rl.DrawLine3D(pos, rl.Vector3Add(pos, rl.Vector3Scale(side, size)), gridTape)
	}
	rl.DrawLine3D(end, rl.Vector3Add(end, rl.Vector3Scale(side, .13)), gridTape)
}

func floorDistance(a, b rl.Vector3) float32 {
	return float32(math.Hypot(float64(a.X-b.X), float64(a.Z-b.Z)))
}

func (s *scene) drawPracticeMeasures(height int32) {
	y := height - 245
	targets := "[6]  Seis blancos"
	if m := s.level.waves; m != nil && m.formation != nil {
		targets = "[6]  Un blanco"
	}
	if s.level.measures.hidden {
		hudChip("[4]  Medidas     [5 / R3]  Contactos     "+targets, 20, y, 14, ink)
		return
	}
	hudChip("[4]  25 cm / 1 m / 5 m     [5 / R3]  Contactos     "+targets, 20, y, 14, gold)
	hudChip(fmt.Sprintf("Posición (m)   X %+.2f   Y %+.2f   Z %+.2f", s.pos.X, s.pos.Y, s.pos.Z), 20, y+27, 14, ink)
	mark := s.level.measures.mark
	hudChip(fmt.Sprintf("Marca [U]   Suelo %.2f m   ·   Altura %+.2f m", floorDistance(s.pos, mark), s.pos.Y-mark.Y), 20, y+54, 14, ink)
	if d := &s.level.duel; d.active && d.enemyHP > 0 {
		dist := floorDistance(s.pos, d.pos)
		gap := max(0, dist-s.heroBody().radius-d.movementBody().radius)
		hudChip(fmt.Sprintf("%s   Centros %.2f m   ·   Hueco %.2f m", d.foe().name, dist, gap), 20, y+81, 14, ink)
	}
}
