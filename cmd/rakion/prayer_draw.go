package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type runePoint struct {
	pos rl.Vector3
	uv  rl.Vector2
	lit bool
}
type runeFloor struct {
	origin    rl.Vector3
	triangles []runePoint
	edge      [96]runePoint
}

// Rebirth002 is a single 10 m square with four corners. Subdivide it
// across the 10 m radius and project the vertices onto the actual floor.
// Split the perimeter at ledges instead of hovering across empty space.
func (g *geometry) projectPrayer(center rl.Vector3, e *effectArt) *runeFloor {
	out := &runeFloor{origin: center}
	point := func(x, z float32) runePoint {
		foot := rl.Vector3Add(center, rl.NewVector3(x, 0, z))
		h := g.hitWithin(rl.Vector3Add(foot, rl.Vector3{Y: 1.11}), down, 2.22)
		if !h.Hit || abs32(h.Normal.Y) < .55 {
			return runePoint{}
		}
		return runePoint{pos: rl.Vector3Add(h.Point, rl.Vector3{Y: .039}), lit: true}
	}
	for i := range out.edge {
		x, z := math.Sincos(2 * math.Pi * float64(i) / float64(len(out.edge)))
		out.edge[i] = point(float32(x)*prayerRadius, float32(z)*prayerRadius)
	}
	if e == nil {
		return out
	}
	// The four UVs include the half-texel offsets authored for this material.
	var corners [2][2]rl.Vector2
	for _, v := range e.model.Corners {
		p := e.model.Frames[0][v.Index]
		x, z := 0, 0
		if p[0] > 0 {
			x = 1
		}
		if p[2] > 0 {
			z = 1
		}
		corners[x][z] = rl.NewVector2(v.U, v.V)
	}
	const cells = 16
	var grid [cells + 1][cells + 1]runePoint
	for x := range grid {
		for z := range grid[x] {
			u, v := float32(x)/cells, float32(z)/cells
			n := point((u*2-1)*prayerRadius, (v*2-1)*prayerRadius)
			n.uv = rl.Vector2Lerp(rl.Vector2Lerp(corners[0][0], corners[0][1], v), rl.Vector2Lerp(corners[1][0], corners[1][1], v), u)
			grid[x][z] = n
		}
	}
	out.triangles = make([]runePoint, 0, cells*cells*6)
	tri := func(a, b, c runePoint) {
		if a.lit && b.lit && c.lit && max(a.pos.Y, b.pos.Y, c.pos.Y)-min(a.pos.Y, b.pos.Y, c.pos.Y) < .9 {
			out.triangles = append(out.triangles, a, b, c)
		}
	}
	for i := range cells {
		for j := range cells {
			a, b, c, d := grid[i][j], grid[i][j+1], grid[i+1][j], grid[i+1][j+1]
			tri(a, b, d)
			tri(a, d, c)
		}
	}
	return out
}

func (s *scene) drawPrayer(center rl.Vector3, age float32, floor **runeFloor) {
	if age < 0 || age >= prayerSeconds {
		return
	}
	column, rune := s.actor.effect(prayerColumn), s.actor.effect(prayerRune)
	if *floor == nil || (*floor).origin != center {
		*floor = s.level.projectPrayer(center, rune)
	}
	field := *floor
	intensity := min(1, age*7, (prayerSeconds-age)*4)
	drawLuminous(func() {
		if rune != nil {
			rl.SetTexture(rune.texture.ID)
			rl.Begin(rl.Triangles)
			rl.Color4ub(239, 255, 177, uint8(158*intensity))
			for _, v := range field.triangles {
				rl.TexCoord2f(v.uv.X, v.uv.Y)
				rl.Vertex3f(v.pos.X, v.pos.Y, v.pos.Z)
			}
			rl.End()
			rl.SetTexture(0)
		}
		for i, p := range field.edge {
			next := field.edge[(i+1)%len(field.edge)]
			if p.lit && next.lit && abs32(next.pos.Y-p.pos.Y) < .6 {
				rl.DrawLine3D(p.pos, next.pos, rl.Fade(healMint, intensity*.85))
			}
		}
		if column != nil {
			column.draw(effectTransform(center, 0, 1), age, age, rl.Fade(rl.White, intensity*.49))
		}
	})
}

func (s *scene) drawPrayers() {
	if m := s.level.waves.sharedField(); m != nil {
		for i := range m.prayers {
			r := &m.prayers[i]
			s.drawPrayer(r.center, m.elapsed-r.start, &r.floor)
		}
	}
}
