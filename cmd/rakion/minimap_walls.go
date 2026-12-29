package main

import (
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type minimapWalls struct {
	texture    rl.Texture2D
	base, step float32
	count      int
}

// The wall atlas covers static geometry. Intersect moving brushes with the
// same horizontal plane using their current collision transform. Drawing
// these few segments avoids rebuilding the atlas when a puzzle changes.
func (d *levelDoor) mapSection(y float32, line func(rl.Vector3, rl.Vector3)) {
	for _, tri := range d.casters {
		a := rl.Vector3Transform(tri[0], d.model.Transform)
		b := rl.Vector3Transform(tri[1], d.model.Transform)
		c := rl.Vector3Transform(tri[2], d.model.Transform)
		if a.Y > b.Y {
			a, b = b, a
		}
		if b.Y > c.Y {
			b, c = c, b
		}
		if a.Y > b.Y {
			a, b = b, a
		}
		if y < a.Y || y >= c.Y {
			continue
		}
		n := rl.Vector3CrossProduct(rl.Vector3Subtract(b, a), rl.Vector3Subtract(c, a))
		if n.Y*n.Y >= .25*(n.X*n.X+n.Z*n.Z) {
			continue
		}
		start := rl.Vector3Lerp(a, c, (y-a.Y)/(c.Y-a.Y))
		if y < b.Y {
			line(start, rl.Vector3Lerp(a, b, (y-a.Y)/(b.Y-a.Y)))
		} else {
			line(start, rl.Vector3Lerp(b, c, (y-b.Y)/(c.Y-b.Y)))
		}
	}
}

// Endpoints can both lie outside the radar even when the middle of a
// doorway is visible. Clip the whole segment to the disk or overview.
func clipMapLine(a, b rl.Vector2, radius float32, full bool) (rl.Vector2, rl.Vector2, bool) {
	v := rl.Vector2Subtract(b, a)
	low, high := float32(0), float32(1)
	length2 := rl.Vector2DotProduct(v, v)
	if length2 < .001 || radius <= 0 {
		return a, b, false
	}
	if full {
		for _, axis := range [2][2]float32{{a.X, v.X}, {a.Y, v.Y}} {
			p, step := axis[0], axis[1]
			if step == 0 {
				if abs32(p) > radius {
					return a, b, false
				}
				continue
			}
			t0, t1 := (-radius-p)/step, (radius-p)/step
			low, high = max(low, min(t0, t1)), min(high, max(t0, t1))
		}
	} else {
		center := -rl.Vector2DotProduct(a, v) / length2
		closest := rl.Vector2Add(a, rl.Vector2Scale(v, center))
		span := radius*radius - rl.Vector2DotProduct(closest, closest)
		if span <= 0 {
			return a, b, false
		}
		half := float32(math.Sqrt(float64(span / length2)))
		low, high = max(low, center-half), min(high, center+half)
	}
	if low >= high {
		return a, b, false
	}
	return rl.Vector2Lerp(a, b, low), rl.Vector2Lerp(a, b, high), true
}

func (w minimapWalls) layer(y float32) int {
	if w.texture.ID == 0 || y < w.base || y >= w.base+float32(w.count)*w.step {
		return -1
	}
	return int((y - w.base) / w.step)
}

// Bake horizontal sections of static walls into a bounded atlas. Movement and
// changes of floor only change the sampling coordinates, never the geometry.
func (m *arenaMinimap) bakeWalls(triangles [][3]rl.Vector3) {
	const tile, columns, maxLayers = 256, 4, 32
	dx, dz := m.BottomRight[0]-m.UpperLeft[0], m.BottomRight[1]-m.UpperLeft[1]
	var lo, hi float32
	walls := triangles[:0]
	for _, tri := range triangles {
		a, b, c := tri[0], tri[1], tri[2]
		n := rl.Vector3CrossProduct(rl.Vector3Subtract(b, a), rl.Vector3Subtract(c, a))
		if n.Y*n.Y >= .25*(n.X*n.X+n.Z*n.Z) {
			continue // floors, ceilings and walkable slopes
		}
		if a.Y > b.Y {
			a, b = b, a
		}
		if b.Y > c.Y {
			b, c = c, b
		}
		if a.Y > b.Y {
			a, b = b, a
		}
		if len(walls) == 0 {
			lo, hi = a.Y, c.Y
		}
		lo, hi = min(lo, a.Y), max(hi, c.Y)
		walls = append(walls, [3]rl.Vector3{a, b, c})
	}
	if len(walls) == 0 {
		return
	}
	step := max(1, (hi-lo)/maxLayers)
	count := max(1, min(maxLayers, int(math.Ceil(float64((hi-lo)/step)))))
	atlas := image.NewNRGBA(image.Rect(0, 0, columns*tile, (count+columns-1)/columns*tile))
	project := func(p rl.Vector3) rl.Vector2 {
		return rl.NewVector2((p.X-m.UpperLeft[0])/dx*tile, (p.Z-m.UpperLeft[1])/dz*tile)
	}
	for _, tri := range walls {
		a, b, c := tri[0], tri[1], tri[2]
		first := max(0, int((a.Y-lo)/step))
		last := min(count-1, int((c.Y-lo)/step))
		for layer := first; layer <= last; layer++ {
			y := lo + (float32(layer)+.5)*step
			if y < a.Y || y >= c.Y {
				continue
			}
			p, q := a, b
			if y >= b.Y {
				p, q = b, c
			}
			start := project(rl.Vector3Lerp(a, c, (y-a.Y)/(c.Y-a.Y)))
			end := project(rl.Vector3Lerp(p, q, (y-p.Y)/(q.Y-p.Y)))
			minimapWallLine(atlas, layer%columns*tile, layer/columns*tile, tile, start, end)
		}
	}
	m.walls = minimapWalls{menuTexture(atlas), lo, step, count}
}

// Step only along the visible part of the longer axis, including for walls
// which cross the map from outside the authored projection.
func minimapWallLine(atlas *image.NRGBA, ox, oy, size int, a, b rl.Vector2) {
	steep := abs32(b.Y-a.Y) > abs32(b.X-a.X)
	if steep {
		a.X, a.Y, b.X, b.Y = a.Y, a.X, b.Y, b.X
	}
	if b.X < a.X {
		a, b = b, a
	}
	for i := max(0, int(math.Floor(float64(a.X)))); i <= min(size-1, int(math.Floor(float64(b.X)))); i++ {
		t := min(1, max(0, (float32(i)+.5-a.X)/max(.0001, b.X-a.X)))
		y := a.Y + (b.Y-a.Y)*t
		if y >= 0 && y < float32(size) {
			x, row := i, int(y)
			if steep {
				x, row = row, x
			}
			atlas.Pix[atlas.PixOffset(ox+x, oy+row)] = 255
		}
	}
}
