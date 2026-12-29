package rkassets

import (
	"image"
	"image/color"
	"math"
)

// The v292 atlases mirror each half of the chest and legs. Lay the
// holiday bib and trousers over the corresponding Chaos panels. Keeping
// the original weights at each seam lets the metal plates move over them.
type garmentPanel func(x, y float32) (u, v float32, covered bool)

func holidayBodyUV(x, y float32) (u, v float32, covered bool) {
	switch {
	case y >= 276 && y < 359 && x < 58: // bib and straps below the throat guard
		if y < 326 && (x < 34-(y-276)*.34 || x > 46+(y-276)*.15) {
			return 0, 0, false
		}
		return 20 + x*1.2, 76 + (y-276)*1.24, true
	case y >= 271 && y < 359 && x > 202: // back half, mirrored at the spine
		return 175 - (252-x)*1.4, 62 + (y-271)*1.32, true
	case y >= 390 && y < 462 && x >= 152: // thighs between the belt and greaves
		return 20 + (x-152)*1.52, 192 + (y-390)*1.84, true
	default:
		return 0, 0, false
	}
}

// Buckled leather around the root of the shoulder blades, and a laced
// cuff below the elbow. The silver points use separate atlas islands.
func holidayShoulderUV(x, y float32) (u, v float32, ok bool) {
	if x > 128 {
		x = 267 - x
	}
	if x < 64 || x > 88 || y < 258 || y > 306 {
		return 0, 0, false
	}
	return 65 + (x-64)*4.2, 80 + (y-258)*3.6, true
}

func holidayBracerUV(x, y float32) (u, v float32, ok bool) {
	if x > 84 || y < 433 || y > 466 {
		return 0, 0, false
	}
	return 42 + x*1.88, 40 + (y-433)*5, true
}

// Distance to the torn edge in original Chaos texels. The notches open
// from the armholes and side seams, tapering into the fabric. Keep the
// centre of each strap connected and the cloth below the belt intact.
func tornBibEdge(x, y float32) float32 {
	if y < 276 || y >= 359 {
		return 8
	}
	// Bring the front and back side seams into the same coordinates.
	back := x > 202
	if back {
		x = 58 - (x - 202)
	}
	// Frayed points at the tops of the two narrow front straps.
	distance := float32(8)
	if !back {
		tip := 279 + 2.6*math.Sin(float64(x)*.85) + 1.6*math.Sin(float64(x)*.38)
		distance = min(distance, y-float32(tip))
	}
	for i, rip := range [...]struct{ start, end, height, slope, width float32 }{
		{25, 38, 295, -.52, 3.6}, // inner strap
		{54, 41, 311, -.42, 4.8}, // outer strap
		{60, 34, 330, .48, 7.2},  // two unequal splits below the arm
		{60, 42, 343, -.34, 5.0},
	} {
		if back && i < 2 {
			// The back is a continuous panel; the strap cuts would have
			// square mouths here. Only tear from the back's side seam.
			continue
		}
		t := (x - rip.start) / (rip.end - rip.start)
		if t < 0 || t > 1 {
			continue
		}
		center := rip.height + (x-rip.start)*rip.slope
		d := float32(math.Abs(float64(y-center))) - rip.width*(1-t)
		distance = min(distance, d)
	}
	// Broken fibres and points along the hem, stable in the animated UVs.
	hem := 354.5 + 2.1*math.Sin(float64(x)*.48) + 1.4*math.Sin(float64(x)*.96)
	nap := .46*math.Sin(float64(x)*2.4+float64(y)*.8) + .38*math.Sin(float64(x)*.87-float64(y)*.25)
	return min(distance, float32(hem)-y) + float32(nap)
}

// Sample the corresponding panels in Santa's atlas: red bib with a
// fur border, trouser leg, riveted shoulder and pierced wrist band.
func santaPanel(key string, x, y, u, v float32) (float32, float32) {
	switch key {
	case "blacksmith_shoulder":
		return 26 + (u-65)*1.2, 42 + (v-80)*.65
	case "blacksmith_forearm":
		return 8 + (u-42)*1.48, 128 + (v-40)*.63
	}
	if y >= 390 {
		return 5 + (x-152)*.88, 386 + (y-390)*1.60
	}
	if x > 202 {
		x = 255 - x
	}
	return 161 + x*1.48, 18 + (y-271)*1.26
}

func (p *XFS2) holidayLayer(base *Mesh, suit CostumePart, key string, panel garmentPanel, santa bool) (CostumePart, error) {
	sourceSize := image.Pt(256, 256)
	if key == "blacksmith_body" {
		sourceSize.Y = 512
	}
	ref := suit.Textures[key]
	source, err := p.TextureImage(ref)
	if err != nil {
		return CostumePart{}, err
	}
	// Supersample the torn bib so narrow threads survive the alpha test.
	scale := 1
	if key == "blacksmith_body" {
		scale = 2
	}
	size := image.Pt(256*scale, 512*scale)
	atlas := image.NewNRGBA(image.Rectangle{Max: size})
	scaleX, scaleY := float32(source.Bounds().Dx())/float32(sourceSize.X), float32(source.Bounds().Dy())/float32(sourceSize.Y)
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			px, py := (float32(x)+.5)/float32(scale), (float32(y)+.5)/float32(scale)
			u, v, ok := panel(px, py)
			if !ok {
				continue
			}
			if santa {
				u, v = santaPanel(key, px, py, u, v)
			}
			c := source.NRGBAAt(int(u*scaleX), int(v*scaleY))
			if santa && key == "blacksmith_body" && max(c.R, c.G, c.B) < 18 {
				continue // padding outside the fur-trimmed panel
			}
			if !santa && (int(c.R) <= int(c.B)+18 || int(c.G) <= int(c.B)+8) {
				continue
			}
			if key == "blacksmith_body" {
				d := tornBibEdge(px, py)
				if d < 0 {
					continue
				}
				if d < 1.2 {
					// A narrow lighter nap reads as a raw edge rather than
					// a printed black line. The hole shows the native mesh.
					c = color.NRGBA{c.R + (255-c.R)/3, c.G + (255-c.G)/4, c.B + (255-c.B)/5, c.A}
				}
			}
			atlas.SetNRGBA(x, y, c)
		}
	}
	cover := costumeSubmesh(base, func(s Surface, tri [3]int) bool {
		// A narrow strap can cross a large triangle even if all three
		// corners are outside. Include any triangle overlapping its mask.
		a, b, c := base.UVMaps[s.UVMap][tri[0]], base.UVMaps[s.UVMap][tri[1]], base.UVMaps[s.UVMap][tri[2]]
		width, height := float32(size.X), float32(size.Y)
		x0, x1 := max(0, int(min(a[0], b[0], c[0])*width)-1), min(size.X-1, int(max(a[0], b[0], c[0])*width)+1)
		y0, y1 := max(0, int(min(a[1], b[1], c[1])*height)-1), min(size.Y-1, int(max(a[1], b[1], c[1])*height)+1)
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				if atlas.NRGBAAt(x, y).A != 0 {
					return true
				}
			}
		}
		return false
	})
	for i, n := range cover.Normals {
		for k := range n {
			cover.Positions[i][k] += .004 * n[k]
		}
	}
	for i := range cover.Surfaces {
		cover.Surfaces[i].Texture = key
		cover.Surfaces[i].Visibility.Alpha = Cutout
	}
	return CostumePart{Mesh: cover, Tint: suit.Tint, Textures: suit.Textures, TextureOverrides: map[string]*image.NRGBA{ref: atlas}}, nil
}
