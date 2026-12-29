package rkassets

import (
	"image"
	"image/color"
	"testing"
)

func TestArmorPaintOpaqueCoverage(t *testing.T) {
	base := image.NewNRGBA(image.Rect(0, 0, 3, 1))
	blue := color.NRGBA{R: 8, G: 14, B: 230, A: 255}
	for x := 0; x < 3; x++ {
		base.SetNRGBA(x, 0, blue)
	}
	src := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	// The Base shader ignores the atlas alpha, whereas a cutout respects it.
	src.SetNRGBA(0, 0, color.NRGBA{R: 240, G: 88, B: 60, A: 0})
	cloth := armorLayer{ref: "cloth", original: src, tint: color.RGBA{255, 255, 255, 255}, texels: []armorTexel{{index: 0}}}
	trim := cloth
	trim.cutout = true
	trim.texels = []armorTexel{{index: 1}}
	paint := ArmorPaint{Base: "base", original: base, layers: []armorLayer{cloth, trim}}
	img := paint.Image(nil)
	if got := img.NRGBAAt(0, 0); got != (color.NRGBA{R: 240, G: 88, B: 60, A: 255}) {
		t.Fatalf("base color or alpha leaked into the garment: %v", got)
	}
	if img.NRGBAAt(1, 0) != blue || img.NRGBAAt(2, 0) != blue {
		t.Fatal("cutout or uncovered texel was overwritten")
	}
	ids := image.NewGray(base.Rect)
	coverage := paint.FitMaterials(ids, 1, func(string, *image.NRGBA, color.RGBA) *image.Gray {
		material := image.NewGray(src.Rect)
		material.Pix[0] = 7
		return material
	})
	for x := 0; x < 3; x++ {
		if (ids.GrayAt(x, 0).Y == 7) != (x == 0) || (coverage.NRGBAAt(x, 0).R == 255) != (x == 0) {
			t.Fatal("material or fracture mask leaked outside the equipped panel", x)
		}
	}
	src2 := image.NewNRGBA(src.Rect)
	src2.SetNRGBA(0, 0, color.NRGBA{G: 230, A: 255})
	img = paint.Image(map[string]*image.NRGBA{"cloth": src2})
	if img.NRGBAAt(0, 0) != src2.NRGBAAt(0, 0) || img.NRGBAAt(1, 0) != src2.NRGBAAt(0, 0) {
		t.Fatal("replacement PNG lost its opaque coverage")
	}
}

func TestWaistUnderlayUsesNativeSkin(t *testing.T) {
	native := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	originalBrief := color.NRGBA{R: 140, A: 255}
	tone := color.NRGBA{R: 205, G: 165, B: 135, A: 255}
	native.SetNRGBA(0, 0, originalBrief)
	native.SetNRGBA(1, 0, tone)
	layer := armorLayer{ref: "chaos", original: native, tint: color.RGBA{255, 255, 255, 255}, skin: true, texels: []armorTexel{{0, [2]float32{.75, .5}}}}
	paint := ArmorPaint{Base: "chaos", original: native, layers: []armorLayer{layer}}
	if paint.Image(nil).NRGBAAt(0, 0) != tone || native.NRGBAAt(0, 0) != originalBrief {
		t.Fatal("expected visible skin without changing the undressed Chaos atlas")
	}
	ids := image.NewGray(native.Rect)
	coverage := paint.FitMaterials(ids, 13, nil)
	if ids.Pix[0] != 13 || coverage.NRGBAAt(0, 0).R != 0 {
		t.Fatal("the repainted waist received armor material or cracks")
	}
	custom := image.NewNRGBA(native.Rect)
	custom.SetNRGBA(1, 0, color.NRGBA{R: 86, G: 61, B: 45, A: 255})
	if paint.Image(map[string]*image.NRGBA{"chaos": custom}).NRGBAAt(0, 0) != custom.NRGBAAt(1, 0) {
		t.Fatal("the waist ignored the replacement skin tone")
	}
}
