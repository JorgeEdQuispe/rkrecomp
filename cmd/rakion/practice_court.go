package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const practiceWidth = 96

// Everything on the paving, including the inlays at 2, 5 and 10 metres, is
// painted on one plane. There are no seams in the floor's collision mesh.
func practicePaving() rl.Texture2D {
	const scale = 24
	const size = practiceWidth * scale
	pixels := make([]byte, size*size*4)
	for v := range size {
		for u := range size {
			x, z := float64(u-size/2)+.5, float64(v-size/2)+.5
			row := v / scale
			col := u + (row%2)*scale
			block := int(cloudHash(col/(2*scale), row, 0, 28)%11) - 5
			grain := int(cloudHash(u, v, 0, 37)%7) - 3
			patch := int(cloudHash(u/4, v/4, 0, 24)%5) - 2
			shade := block + grain + patch
			if col%(2*scale) == 0 || v%scale == 0 {
				shade -= 14
			} else if col%(2*scale) == 1 || v%scale == 1 {
				shade += 5
			}
			r, g, b := 54+shade, 64+shade, 74+shade
			d2 := x*x + z*z
			if d2 < 11*11*scale*scale {
				d := math.Sqrt(d2) / scale
				// Fold into one sixteenth of a turn for the eight points.
				a, h := max(math.Abs(x), math.Abs(z))/scale, min(math.Abs(x), math.Abs(z))/scale
				h = min(h, (a-h)/math.Sqrt2)
				band := min(math.Abs(d-2), math.Abs(d-5), math.Abs(d-10))
				// Cover fractional texels at the edges of the curves. The
				// meridians and arcs stay smooth even in the side camera.
				edge := band - .055
				if d > 4 {
					edge = min(edge, math.Abs(band-.24)-.035)
				}
				switch {
				case d < 1.9:
					edge = min(edge, math.Abs(h+.28*d-.53)-.045)
				case d > 2.22 && d < 4.78:
					edge = min(edge, math.Abs(h+.19*d-.91)-.04)
				case d > 5.35 && d < 9.65:
					edge = min(edge, h-.034, math.Abs(d-5.58)+h-.28)
				}
				if band < .22 || d < 1.82 || d < 4.75 && h+.19*d < .91 {
					r, g, b = 37+grain, 50+grain, 59+grain
				}
				if edge < .5/scale {
					coverage := min(1., .5-edge*scale)
					r += int(float64(148+grain-r) * coverage)
					g += int(float64(109+grain-g) * coverage)
					b += int(float64(58+grain-b) * coverage)
				}
			}
			i := 4 * (v*size + u)
			pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = byte(r), byte(g), byte(b), 255
		}
	}
	return rl.LoadTextureFromImage(rl.NewImage(pixels, size, size, 1, rl.UncompressedR8g8b8a8))
}

// The colonnade and ridges are a single static batch outside the walkable
// square. Its vertex colours work with the classic and solar light paths.
func practiceCourt() (rl.Model, error) {
	paint := func(r, g, b byte) relicFinish { return relicFinish{r: r, g: g, b: b} }
	stone, dark, edge := paint(90, 98, 109), paint(50, 57, 72), paint(135, 133, 125)
	brass, gold := paint(155, 102, 49), paint(219, 175, 94)
	red, velvet := paint(151, 36, 40), paint(96, 26, 44)
	var mesh relicMesh
	const reach = practiceWidth/2 + 1
	for side := range 4 {
		// Local x runs along the wall, z points into the court.
		p := func(x, y, z float32) rl.Vector3 {
			z -= reach
			for range side {
				x, z = -z, x
			}
			return rl.NewVector3(x, y, z)
		}
		face := func(a, b, y, top, z float32, tint relicFinish) {
			mesh.quad(p(a, y, z), p(b, y, z), p(b, top, z), p(a, top, z), tint)
		}
		// Chamfered posts, caps and trim.
		post := func(x, w, y, top, depth float32, tint relicFinish) {
			face(x-w, x+w, y, top, depth, tint)
			for _, sign := range []float32{-1, 1} {
				l, r := x+sign*w, x+sign*(w+.24)
				front, back := depth, depth-.3
				if sign < 0 {
					l, r, front, back = r, l, back, front
				}
				mesh.quad(p(l, y, front), p(r, y, back), p(r, top, back), p(l, top, front), tint)
			}
			mesh.quad(p(x-w-.24, top, depth), p(x+w+.24, top, depth), p(x+w+.24, top, -1), p(x-w-.24, top, -1), edge)
		}
		face(-reach, reach, -10, 1.3, 0, dark)
		face(-reach, reach, 1.3, 1.48, .04, edge)
		const span = float32(2*reach) / 8
		for i := range 9 {
			x := float32(i-4) * span
			post(x, .94, 0, 1.73, .85, dark)
			post(x, .92, 1.73, 1.94, .86, edge)
			post(x, .59, 1.94, 6.58, .56, stone)
			post(x, .67, 6.58, 6.83, .68, brass)
			post(x, .88, 6.83, 7.18, .82, edge)
			post(x, .55, 7.18, 11.02, .45, dark)
			post(x, .74, 11, 11.28, .6, edge)
			if i%2 == 0 {
				face(x-1.43, x+1.43, 9.64, 9.79, .84, brass)
				for _, flag := range []struct {
					w, tail, z float32
					tint       relicFinish
				}{
					{1.08, 2.74, .85, gold}, {1, 2.86, .86, red}, {.82, 3.21, .87, velvet},
				} {
					w, y, z := flag.w, flag.tail, flag.z
					face(x-w, x+w, y+1, 9.64, z, flag.tint)
					mesh.triangle(p(x-w, y+1, z), p(x, y, z), p(x+w, y+1, z), flag.tint)
				}
				mesh.quad(p(x-.59, 6.58, .89), p(x, 5.02, .89), p(x+.59, 6.58, .89), p(x, 8.14, .89), gold)
				mesh.quad(p(x-.32, 6.58, .9), p(x, 5.62, .9), p(x+.32, 6.58, .9), p(x, 7.54, .9), red)
			}
			if i == 8 {
				break
			}
			// Arches keep the sky visible behind each distance marker.
			const pieces = 16
			arc := func(k int, offset, z float32) rl.Vector3 {
				t := math.Pi * float64(k) / pieces
				return p(x+span/2-(span/2-.68+offset)*float32(math.Cos(t)), 7.1+(3.24+offset)*float32(math.Sin(t)), z)
			}
			for k := range pieces {
				brick := stone
				if k == 7 || k == 8 {
					brick = brass
				} else if k%3 == 1 {
					brick = edge
				}
				mesh.quad(arc(k, 0, .32), arc(k+1, 0, .32), arc(k+1, .56, .32), arc(k, .56, .32), brick)
				mesh.quad(arc(k, 0, -.85), arc(k+1, 0, -.85), arc(k+1, 0, .32), arc(k, 0, .32), dark)
			}
		}
	}
	const slices = 192
	for layer, tint := range []relicFinish{paint(157, 171, 189), paint(104, 126, 153), paint(64, 82, 105)} {
		radius := 209 - float64(layer)*56
		ridge := func(i int, foot bool) rl.Vector3 {
			i %= slices
			t := 2 * math.Pi * float64(i) / slices
			y := -22.
			if !foot {
				y = radius * (.3 - .104*float64(layer) + .07*math.Sin(7*t+float64(layer)) + .034*math.Sin(13*t) + .018*math.Cos(33*t))
				y += float64(cloudHash(i, layer, 0, 113)%100) * .045
			}
			return rl.NewVector3(float32(radius*math.Sin(t)), float32(y), float32(-radius*math.Cos(t)))
		}
		for i := range slices {
			mesh.quad(ridge(i, true), ridge(i+1, true), ridge(i+1, false), ridge(i, false), tint)
		}
	}
	return mesh.uploadPainted()
}
