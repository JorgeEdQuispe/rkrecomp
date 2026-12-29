package main

import (
	"image"
	"image/color"
	"path"
	"strings"
)

// Optical response and displacement are independent: an antler is rigid
// but does not reflect the environment like steel. Values are rendering
// choices; v292 supplies the paint, UVs and shop descriptions, not PBR data.
type smithSubstance byte

const (
	ironPlate smithSubstance = iota
	goldTrim
	leather
	woven
	plush
	bone
	antler
	ice
	beryl
	frozenShell
	oceanFinish
	skin
	wood
)

type surfaceResponse struct{ metal, gloss, depth float32 }

var smithResponses = [...]surfaceResponse{
	ironPlate: {.82, .55, 1}, goldTrim: {.88, .64, 1},
	leather: {.025, .26, .43}, woven: {0, .07, .22}, plush: {0, .025, .14},
	bone: {0, .36, .80}, antler: {0, .29, .72},
	ice: {0, .83, .88}, beryl: {0, .94, .96}, frozenShell: {.09, .51, .78}, oceanFinish: {.02, .74, .72}, skin: {0, .15, .29}, wood: {0, .31, .66},
}

// Store material IDs in the original atlas coordinates. A replacement may
// change colour and resolution without turning a red metal visor into cloth.
type smithSurfaceMap struct{ ids *image.Gray }

func smithSurfaces(ref string, original *image.NRGBA, tint color.RGBA, fitted bool) smithSurfaceMap {
	name := path.Base(ref)
	dir := path.Base(path.Dir(ref))
	slot, set, _ := strings.Cut(dir, "_")
	itemWeapon := strings.Contains(ref, "/05_item/weapon_")
	// Frozen weapons share their .tex and SMC. The v292 Beryl item uses
	// a yellow dye on this blue base, e.g. hammer 3434 in items.dat.
	berylWeapon := itemWeapon && set == "05" && tint.R == 255 && tint.G == 255 && tint.B == 50
	mask := image.NewGray(image.Rectangle{Max: original.Rect.Size()})
	w, h := mask.Rect.Dx(), mask.Rect.Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			u, v := (float32(x)+.5)/float32(w), (float32(y)+.5)/float32(h)
			c := original.NRGBAAt(original.Rect.Min.X+x, original.Rect.Min.Y+y)
			var s smithSubstance
			switch {
			case fitted && set == "18":
				s = woven
				if int(c.R)-int(c.G) < 28 {
					if slot == "body" {
						s = plush
					} else {
						s = ironPlate
					}
				}
			case fitted:
				s = plush // remapped Rudolf garment, in Chaos UVs
			case name == "blacksmith_head.tex":
				s = skin
			case name == "wing.tex":
				s = leather
			case dir == "chaos":
				s = ironPlate
				if v > .63 || v > .35 && v < .50 || v < .35 && u > .48 && u < .87 {
					s = skin
				}
			case itemWeapon && set == "05" || set == "17" || set == "20" || set == "21":
				s = frozenSurface(slot, set == "21" || berylWeapon, u, v, c)
			case set == "18" || set == "19":
				s = holidaySurface(slot, set, u, v, c)
			case !itemWeapon && (set == "10" || set == "11" || set == "12"):
				s = houndSurface(slot, set, u, v, c)
			default:
				s = standardSurface(slot, set, itemWeapon, u, v, c)
			}
			mask.Pix[y*mask.Stride+x] = byte(s)
		}
	}
	return smithSurfaceMap{mask}
}

func (m smithSurfaceMap) response(x, y int, size image.Point) surfaceResponse {
	return smithResponses[m.substance(x, y, size)]
}

func (m smithSurfaceMap) substance(x, y int, size image.Point) smithSubstance {
	return smithSubstance(m.ids.GrayAt(x*m.ids.Rect.Dx()/size.X, y*m.ids.Rect.Dy()/size.Y).Y)
}

func holidaySurface(slot, set string, u, v float32, c color.NRGBA) smithSubstance {
	r, g, b := int(c.R), int(c.G), int(c.B)
	if set == "19" {
		switch slot {
		case "helmet":
			// The branching ivory island is below the stitched hood, beside
			// (not including) the gold collar and the red costume nose.
			if v > .68 && u > .27 && r-g < 32 && g-b < 63 {
				return antler
			}
			if v > .80 && u < .23 && r > g+45 {
				return leather
			}
			if u > .15 && u < .30 && v > .33 && v < .46 && g-r < 20 && b+24 > g {
				return goldTrim
			}
		case "body":
			if u > .29 && u < .58 && v > .34 && v < .54 || v > .80 && u < .74 || v < .20 && r > g+35 && g-b < 50 {
				return leather
			} // lacing and gloves
		}
		return plush
	}
	switch slot {
	case "helmet":
		if v < .42 {
			return ironPlate
		}
		if v > .78 && r-g < 38 {
			return plush
		}
		return woven
	case "shoulder", "forearm":
		if r > g+28 && r > b+28 {
			return woven
		}
		return ironPlate // studs, rim and the pierced bracer over red backing
	case "body":
		if r > g+30 && g > b+8 && v < .23 && u < .63 {
			return leather
		}
		if r > g+25 && r > b+25 {
			return woven
		}
		if u < .16 && v < .32 || u > .60 && v < .24 || u > .24 && u < .41 && v > .65 && v < .76 {
			return plush
		}
		if u > .18 && u < .52 && v > .20 && v < .40 || u > .72 && v > .78 {
			return skin
		}
		return ironPlate
	}
	return woven
}

func frozenSurface(slot string, mineral bool, u, v float32, c color.NRGBA) smithSubstance {
	crystal := ice
	if mineral {
		crystal = beryl
	}
	switch slot {
	case "helmet":
		if v > .30 && v < .61 && (u < .24 || u > .54) || v > .50 && u < .40 {
			return frozenShell
		}
	case "shoulder":
		if !mineral {
			// Separate the long strap on the left and the curved cap from
			// the icicles and the two pale points below it.
			if u < .19-.06*v || v < .25+.77*(u-.26)*(u-.26) {
				return frozenShell
			}
			return ice
		}
		if v < .31 || u > .82 && v < .58 {
			return frozenShell
		}
	case "body":
		if u < .43 && v > .49 && v < .66 || u > .67 && u < .94 && v > .18 && v < .28 {
			return woven
		}
		if v > .79 && u < .55 || v > .13 && v < .45 && u > .14 && u < .69 {
			return frozenShell
		}
	case "primary":
		if v > .88 && u < .61 {
			return leather
		}
		if v > .79 && v < .88 && u < .57 {
			return ironPlate
		}
		chroma := int(c.B) - int(c.R)
		if chroma < 48 || 2*chroma < int(c.R) {
			return frozenShell
		}
	case "secondary":
		if u > .83 && v > .19 && v < .75 {
			return leather
		}
		if u < .21 || v < .44 || v > .86 || u > .85 {
			return frozenShell
		}
	}
	return crystal
}

func houndSurface(slot, set string, u, v float32, c color.NRGBA) smithSubstance {
	r, g, b := int(c.R), int(c.G), int(c.B)
	// Black Hound adds gold to layered leather. Other sets use the same
	// silhouettes, but their ivory/horn fittings should not turn metallic.
	if set == "11" && r > b+30 && g > b+20 && g*3 > r*2 {
		return goldTrim
	}
	switch slot {
	case "helmet":
		if v > .46 && u > .20 || r > g+28 && g < b+25 || set == "11" && r+g+b < 230 {
			return leather
		}
	case "body":
		if u > .5 && v < .17 || u < .48 && v > .46 && v < .71 || u > .55 && v > .31 && v < .54 {
			return leather
		}
		if g*4 < r*3 && b*4 < r*3 {
			return leather
		}
	case "shoulder":
		// Rounded padded centre, surrounding rib and applied ornament.
		if u > .13 && u < .80 && v > .14 && v < .73 && (u+v < 1.27 || v < .58) {
			return leather
		}
	case "forearm":
		// The slender bones sit over leather; colour separates the ribs on
		// Hound, while brightness separates them on the untinted Bone atlas.
		if r > g+25 && g < b+22 || int(c.R)+g+b < 300 {
			return leather
		}
	case "primary":
		if u < .082 {
			return leather
		}
	case "secondary":
		if u > .71 && v < .84 {
			return leather
		}
		if v > .85 {
			return ironPlate
		}
	}
	return bone
}

func standardSurface(slot, set string, itemWeapon bool, u, v float32, c color.NRGBA) smithSubstance {
	if itemWeapon {
		switch set {
		case "04": // Golden hammer / axe, not the Waclock weapons in standard.
			if slot == "primary" && u > .89 && v < .56 {
				return leather
			}
			return goldTrim
		case "06": // Oceanus: the axe has a luminous sea creature on a metal shaft.
			if slot == "secondary" && u < .84 {
				return oceanFinish
			}
			return ironPlate
		}
	}
	switch slot {
	case "primary":
		if set == "08" && !itemWeapon {
			if u > .65 && u < .75 && v < .49 {
				return leather
			}
		} else if u < .20 {
			return leather
		}
	case "secondary":
		if itemWeapon && ((set == "00" && u < .30) || (set != "00" && u > .70)) || !itemWeapon && (set < "06" && u < .29 || set >= "06" && u > .78) {
			return leather
		}
	case "forearm":
		// Divinity's buckle and the four elemental recolours of this layout.
		if (set == "08" || set >= "13" && set <= "16") && u > .22 && u < .44 && v < .87 {
			if u > .27 && u < .39 && v > .30 && v < .49 {
				return ironPlate
			}
			return leather
		}
	case "body":
		switch set {
		case "00", "01", "02", "04":
			if u > .68 && v < .43 || u > .16 && u < .59 && v > .39 && v < .76 {
				return skin
			}
			if u > .12 && u < .62 && v < .38 {
				return leather
			}
		case "03", "05":
			if u < .31 && v > .36 && v < .71 {
				return leather
			}
			if u > .35 && u < .54 && v > .48 {
				return woven
			}
		case "06":
			if u > .63 && v > .10 && v < .24 {
				return plush
			}
			if u > .48 && u < .63 && v > .07 && v < .44 || u > .25 && u < .68 && v > .81 {
				return leather
			}
		case "07":
			if u > .70 && v < .16 || u > .35 && u < .67 && v > .62 && v < .77 {
				return woven
			}
		case "08":
			if u > .05 && u < .32 && v > .62 || u > .55 && u < .73 && v > .42 {
				return leather
			}
		case "09":
			if v > .80 {
				return leather
			}
		}
	}
	if int(c.R) > int(c.B)+46 && int(c.G) > int(c.B)+22 && int(c.G)*4 > int(c.R)*3 {
		return goldTrim
	}
	return ironPlate
}
