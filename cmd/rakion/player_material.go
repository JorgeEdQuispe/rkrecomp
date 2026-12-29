package main

import (
	"image"
	"image/color"
	"path"
	"strings"

	"rakion/internal/rkassets"
)

func playerFinish(ref string, visibility rkassets.SurfaceVisibility) int {
	if strings.HasPrefix(ref, smithPrefix) {
		return smithFinish(ref, visibility)
	}
	if !physicalSurface(visibility) || playerCatalog[ref].Models == 0 {
		return paintedFinish
	}
	if visibility.FullBright {
		return luminousReliefFinish
	}
	return reliefFinish
}

// These atlases have their own layouts. Estimate materials from the item
// family, the type of piece and its original paint, not the displayed dye.
// Keep the original mask when loading a replacement PNG.
func playerSurfaces(ref string, original *image.NRGBA, tint color.RGBA, fitted bool) smithSurfaceMap {
	if strings.HasPrefix(ref, smithPrefix) {
		return smithSurfaces(ref, original, tint, fitted)
	}
	name := strings.TrimSuffix(path.Base(ref), ".tex")
	class, part, _ := strings.Cut(name, "_")
	dir := path.Base(path.Dir(ref))
	slot, set, _ := strings.Cut(dir, "_")
	weapon := slot == "primary" || slot == "secondary"
	crystal := set == "17" || set == "20" || set == "21" || weapon && set == "05" && strings.Contains(ref, "/05_item/")
	mineral := set == "21" || weapon && tint.R == 255 && tint.G == 255 && tint.B == 50
	holiday := set == "18" || set == "19"
	skinAtlas := part == "head" || part == "face"
	hair := part == "hair"
	var contact *garmentContact
	if load := garmentContacts[ref]; load != nil {
		contact = load()
	}
	mask := image.NewGray(image.Rectangle{Max: original.Rect.Size()})
	for y := 0; y < mask.Rect.Dy(); y++ {
		for x := 0; x < mask.Rect.Dx(); x++ {
			c := original.NRGBAAt(original.Rect.Min.X+x, original.Rect.Min.Y+y)
			u, v := (float32(x)+.5)/float32(mask.Rect.Dx()), (float32(y)+.5)/float32(mask.Rect.Dy())
			r, g, b := int(c.R), int(c.G), int(c.B)
			flesh := (class == "ninja" || class == "battlebow") && (part == "body" || part == "chaos") && r > 135 && r > g+12 && g > b+6 && b*2 > r
			if contact != nil {
				flesh = contact.at(x, y, mask.Rect.Size()) == 0
			}
			var material smithSubstance
			switch {
			case skinAtlas:
				material = skin
			case hair:
				material = woven
			case name == "wing":
				material = leather
			case flesh:
				material = skin
			case class == "ninja" && slot == "body" && set == "02" && u >= .14 && u < .48 && v >= .36 && v < .58:
				// The gold zigzag on the Advance bodice is cord, not a chain.
				material = woven
			case class == "ninja" && slot == "body" && set == "09" && u < .54 && v >= .62 && v < .79:
				material = woven // embroidered blue stocking, including its dark yarn
			case slot == "body" && set == "08" && (class == "battlebow" || class == "ninja") && max(r, g, b) < 65:
				material = leather // Divinity's black inset, beside the gilt and silver
			case crystal && b > r+18 && g > r+8:
				material = ice
				if mineral {
					material = beryl
				}
			case crystal:
				material = frozenShell
			case set == "19" && slot == "helmet" && y*2 > mask.Rect.Dy() && b*3 > r*2 && r > 100:
				material = antler
			case set == "19":
				material = plush
			case holiday && r > g+18 && r > b+18:
				material = woven
			case holiday && (slot == "forearm" || slot == "shoulder" || class == "ninja" && slot == "helmet"):
				material = ironPlate
			case holiday:
				material = plush
			case r > b+45 && g > b+20 && g*4 > r*3:
				material = goldTrim
			case r > g+12 && r > b+15 && g >= b && g*4 < r*3:
				material = leather
			case part == "body" && class == "mage" || part == "hairband":
				material = woven
			case part == "bow" || part == "wand":
				material = wood
			case part == "body" && (class == "ninja" || class == "battlebow") && max(r, g, b)-min(r, g, b) > 32:
				material = woven
			default:
				material = ironPlate
			}
			mask.Pix[y*mask.Stride+x] = byte(material)
		}
	}
	return smithSurfaceMap{mask}
}
