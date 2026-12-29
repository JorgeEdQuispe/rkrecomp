package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	"image/png"
	"math"
	"strings"
	"sync"
)

const smithShoulder06 = "modelssv/players/blacksmith/standard/03_shoulder/shoulder_06/blacksmith_shoulder.tex"

// Bake the automatically traced curves once. Playing does not require
// either Potrace or Inkscape; see -vectorizar-material to recreate the SVG.
//
//go:generate inkscape relief/shoulder_06_auto.svg --export-filename=relief/shoulder_06_auto.png
//go:embed relief/shoulder_06_auto.png
var shoulderBevelPNG []byte

//go:embed relief/blacksmith.zip
var smithLayersZip []byte

type vectorLayer struct {
	pixels  *image.RGBA // premultiplied height and coverage
	regions []image.Rectangle
}

// Decode only worn pieces. Multiple models can share a reviewed atlas.
var smithLayers = func() map[string]func() vectorLayer {
	archive, err := zip.NewReader(bytes.NewReader(smithLayersZip), int64(len(smithLayersZip)))
	if err != nil {
		panic(err)
	}
	layers := make(map[string]func() vectorLayer, len(archive.File)+1)
	for _, file := range archive.File {
		ref := smithPrefix + strings.TrimSuffix(file.Name, ".png") + ".tex"
		layers[ref] = sync.OnceValue(func() vectorLayer {
			r, err := file.Open()
			if err != nil {
				panic(err)
			}
			defer r.Close()
			img, err := png.Decode(r)
			if err != nil {
				panic(err)
			}
			return newVectorLayer(img, smithCatalog[ref].Size)
		})
	}
	layers[smithShoulder06] = sync.OnceValue(func() vectorLayer {
		img, err := png.Decode(bytes.NewReader(shoulderBevelPNG))
		if err != nil {
			panic(err)
		}
		return newVectorLayer(img, smithCatalog[smithShoulder06].Size)
	})
	return layers
}()

// Derive refinement regions from the generated layer, not coordinates from
// the manual tracing. Join occupied tiles along each row to keep edge tests cheap.
func newVectorLayer(img image.Image, size image.Point) vectorLayer {
	b := img.Bounds()
	pixels := image.NewRGBA(b)
	draw.Draw(pixels, b, img, b.Min, draw.Src)
	const tile = 16
	var regions []image.Rectangle
	for y := 0; y < size.Y; y += tile {
		for x := 0; x < size.X; x += tile {
			r := image.Rect(x, y, min(x+tile, size.X), min(y+tile, size.Y))
			occupied := false
			for j := r.Min.Y; j < r.Max.Y && !occupied; j++ {
				for i := r.Min.X; i < r.Max.X; i++ {
					if pixels.RGBAAt(i*b.Dx()/size.X, j*b.Dy()/size.Y).A > 127 {
						occupied = true
						break
					}
				}
			}
			if !occupied {
				continue
			}
			last := len(regions) - 1
			if last >= 0 && regions[last].Min.Y == y && regions[last].Max.X == x {
				regions[last].Max.X = r.Max.X
			} else {
				regions = append(regions, r)
			}
		}
	}
	return vectorLayer{pixels, regions}
}

// Sample between texel centres when combining height fields at different
// resolutions (UVs are in source texels, not normalised coordinates).
func sampleGray(img *image.Gray, u, v float64) float64 {
	ix, iy := int(math.Floor(u-.5)), int(math.Floor(v-.5))
	fx, fy := u-.5-float64(ix), v-.5-float64(iy)
	row := func(j int) float64 { return (1-fx)*float64(img.GrayAt(ix, j).Y) + fx*float64(img.GrayAt(ix+1, j).Y) }
	return (1-fy)*row(iy) + fy*row(iy+1)
}

// Preserve the original profile at UV cuts: clipping a raised band hard
// against an island would draw a false step where the two halves meet.
func bevelInterior(mask *image.Gray) *image.Gray {
	taper := image.NewGray(mask.Rect)
	const radius = 4
	for y := 0; y < mask.Rect.Dy(); y++ {
		for x := 0; x < mask.Rect.Dx(); x++ {
			if mask.GrayAt(x, y).Y == 0 {
				continue
			}
			dist2 := radius * radius
			for dy := -radius; dy <= radius; dy++ {
				for dx := -radius; dx <= radius; dx++ {
					if mask.GrayAt(x+dx, y+dy).Y == 0 {
						dist2 = min(dist2, dx*dx+dy*dy)
					}
				}
			}
			t := max(0, (math.Sqrt(float64(dist2))-1)/(radius-1))
			taper.Pix[y*taper.Stride+x] = byte(255 * t * t * (3 - 2*t))
		}
	}
	return taper
}

func vectorHeight(base, mask *image.Gray, layer *image.RGBA) *image.Gray {
	b := layer.Bounds()
	field := image.NewGray(b)
	taper := bevelInterior(mask)
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			u := (float64(x) + .5) * float64(base.Rect.Dx()) / float64(b.Dx())
			v := (float64(y) + .5) * float64(base.Rect.Dy()) / float64(b.Dy())
			h := sampleGray(base, u, v)
			p := layer.RGBAAt(x, y)
			blend := sampleGray(taper, u, v) / 255
			field.Pix[y*field.Stride+x] = byte(math.Round(h + blend*(.65*float64(p.R)-float64(p.A)/255*h)))
		}
	}
	return field
}
