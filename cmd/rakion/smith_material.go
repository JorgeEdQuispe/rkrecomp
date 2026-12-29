package main

import (
	"image"
	"path"
	"strings"

	"rakion/internal/rkassets"
)

// surfaceState.y is shared by the colour and shadow shaders.
const (
	paintedFinish = iota
	fullBrightFinish
	reliefFinish
	plateFinish
	lameFinish
	raisedPlateFinish
	luminousReliefFinish
)

func smithFinish(ref string, visibility rkassets.SurfaceVisibility) int {
	if !physicalSurface(visibility) || !strings.HasPrefix(ref, "modelssv/players/blacksmith/") {
		return paintedFinish
	}
	if visibility.FullBright {
		return luminousReliefFinish
	}
	switch path.Base(ref) {
	case "blacksmith_helmet.tex", "blacksmith_forearm.tex", "blacksmith_shoulder.tex":
		layout := path.Base(path.Dir(ref))
		if strings.HasSuffix(layout, "_18") || strings.HasSuffix(layout, "_19") {
			return reliefFinish // fitted cloth, not a rigid shell
		}
		return plateFinish
	case "blacksmith_maul.tex", "blacksmith_axe.tex", "axe.tex", "blacksmith_body.tex", "blacksmith_chaos.tex", "blacksmith_head.tex", "wing.tex":
		return reliefFinish
	}
	return paintedFinish
}

// R/G encode relief slopes, B metal and A cavity (0.62–1), with the
// unused bottom of A reserved for ice. This mask follows the original
// UVs even on repainted Frozen armour and excludes Beryl's shared weapon.
func smithDetailMap(src *image.NRGBA, surfaces smithSurfaceMap) *image.NRGBA {
	// Keep narrow bevels at the original atlas resolution. Mipmaps soften
	// them at a distance, without rounding them off in a close-up.
	w, h := src.Rect.Dx(), src.Rect.Dy()
	detail := image.NewNRGBA(image.Rect(0, 0, w, h))
	height := make([]float32, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src.NRGBAAt(src.Rect.Min.X+x, src.Rect.Min.Y+y)
			height[y*w+x] = (.21*float32(c.R) + .72*float32(c.G) + .07*float32(c.B)) / 255
		}
	}
	at := func(x, y int) float32 {
		return height[max(0, min(h-1, y))*w+max(0, min(w-1, x))]
	}
	encode := func(slope float32) byte {
		return byte(128 + 127*max(-1, min(1, slope)))
	}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*detail.Stride + x*4
			detail.Pix[i] = encode(1.2*(at(x-1, y)-at(x+1, y)) + .6*(at(x-3, y)-at(x+3, y)))
			detail.Pix[i+1] = encode(1.2*(at(x, y-1)-at(x, y+1)) + .6*(at(x, y-3)-at(x, y+3)))
			material := surfaces.substance(x, y, detail.Rect.Size())
			detail.Pix[i+2] = byte(255 * smithResponses[material].metal)
			around := .25 * (at(x-3, y) + at(x+3, y) + at(x, y-3) + at(x, y+3))
			detail.Pix[i+3] = byte(255 * (1 - min(.38, max(0, around-at(x, y)))))
			if material == ice {
				detail.Pix[i+3] = 16
			}
		}
	}
	return detail
}
