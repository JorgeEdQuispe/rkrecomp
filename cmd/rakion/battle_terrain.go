package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// A diagram of the collision surfaces, independent of the minimap texture.
// Keep the game's X/Z projection and the actual elevation of each fighter.
// A single plan can only show one of several overlapping floors.
type cpuTerrain struct {
	Bounds [4]int
	Plan   []byte
}

func (a *arenaBattle) cpuTerrain() (cpuTerrain, error) {
	g := a.players[0].body.level
	x, z := g.minimap.UpperLeft[0], g.minimap.UpperLeft[1]
	dx, dz := g.minimap.BottomRight[0]-x, g.minimap.BottomRight[1]-z
	if dx == 0 || dz == 0 {
		x, z = g.bounds.Min.X, g.bounds.Min.Z
		dx, dz = g.bounds.Max.X-x, g.bounds.Max.Z-z
	}
	base := a.players[0].base.Position[1]
	if len(g.sites.Blue) > 0 {
		base = g.sites.Blue[0].Position[1]
	} else if len(g.sites.Solo) > 0 {
		base = g.sites.Solo[0].Position[1]
	}
	const side = 224
	var heights [side * side]float32
	const empty = 1e6
	for i := range heights {
		best := float32(empty)
		origin := rl.Vector3{X: x + (float32(i%side)+.5)/side*dx, Y: g.bounds.Max.Y + 2, Z: z + (float32(i/side)+.5)/side*dz}
		ceiling := origin.Y
		for range 12 {
			h := g.hitWithin(origin, down, origin.Y-g.bounds.Min.Y+1)
			if !h.Hit {
				break
			}
			y := h.Point.Y
			if ceiling-y > 1.78 && abs32(h.Normal.Y) >= .55 && !g.bridgeUnderside(h) && !g.inLava(h.Point) && abs32(y-base) < abs32(best-base) {
				best = y
			}
			if y <= base && best != empty {
				break
			}
			ceiling, origin.Y = y, y-.04
		}
		heights[i] = best
	}
	palette := color.Palette{color.RGBA{15, 23, 26, 255}, color.RGBA{125, 139, 130, 255}}
	for i := uint8(0); i < 24; i++ {
		palette = append(palette, color.RGBA{24 + 2*i, 37 + 2*i, 42 + 2*i, 255})
	}
	plan := image.NewPaletted(image.Rect(0, 0, side, side), palette)
	for i, y := range heights {
		if y == empty {
			continue
		}
		shade := uint8(2 + max(0, min(23, 10+int((y-base)*2))))
		if i%side > 0 && abs32(y-heights[i-1]) > 1 || i >= side && abs32(y-heights[i-side]) > 1 {
			shade = 1
		}
		plan.Pix[i] = shade
	}
	var data bytes.Buffer
	if err := png.Encode(&data, plan); err != nil {
		return cpuTerrain{}, err
	}
	return cpuTerrain{Bounds: [4]int{cpuCM(x), cpuCM(z), cpuCM(dx), cpuCM(dz)}, Plan: data.Bytes()}, nil
}
