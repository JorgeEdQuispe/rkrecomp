package main

import (
	"embed"
	"encoding/json"
	"image"
	"maps"
	"math"
	"strings"
)

// Generated from the local v292 pack by -revisar-materiales blacksmith.
// Only coordinates are shipped. No game textures or geometry are embedded.
//
//go:embed smith_catalog.json
var smithCatalogJSON []byte

//go:embed relief/catalogs/*.json
var classCatalogs embed.FS

type atlasReview struct {
	Size   image.Point `json:"grid"`
	Models int         `json:"models"`
	Result string      `json:"result"`
	// Centre and tangent in review-grid texels (not screen coordinates).
	Ridges [][4]int `json:"ridges,omitempty"`
}

var smithCatalog = func() map[string]atlasReview {
	var entries map[string]atlasReview
	if err := json.Unmarshal(smithCatalogJSON, &entries); err != nil {
		panic(err)
	}
	return entries
}()

var playerCatalog = func() map[string]atlasReview {
	entries := maps.Clone(smithCatalog)
	for _, c := range classes {
		if c.id == "blacksmith" {
			continue
		}
		data, err := classCatalogs.ReadFile("relief/catalogs/" + c.id + ".json")
		if err != nil {
			panic(err)
		}
		if err = json.Unmarshal(data, &entries); err != nil {
			panic(err)
		}
	}
	return entries
}()

func ridgeRegion(r [4]int) image.Rectangle {
	dx, dy := r[2], r[3]
	x := 5*absInt(dx) + 3*absInt(dy) + 2
	y := 5*absInt(dy) + 3*absInt(dx) + 2
	return image.Rect(r[0]-x, r[1]-y, r[0]+x+1, r[1]+y+1)
}

func absInt(v int) int { return max(v, -v) }

func (a atlasReview) heightMap(ref string, src *image.NRGBA, mask *image.Gray, original bool, surfaces smithSurfaceMap) *image.NRGBA {
	field := baseRelief(src, mask)
	if !original {
		if layer := liveVectorLayer(src, mask); layer != nil {
			field = vectorHeight(field, mask, layer)
		}
		return finishPlateHeight(ref, field, mask, a.Size, surfaces)
	}
	for _, r := range a.Ridges {
		bounds := ridgeRegion(r).Intersect(field.Bounds())
		dx, dy := float64(r[2]), float64(r[3])
		length := math.Hypot(dx, dy)
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				u, v := float64(x-r[0]), float64(y-r[1])
				along := math.Abs(u*dx+v*dy) / (length * length)
				across := (-u*dy + v*dx) / length
				// Round both ends and leave the lip steeper on the shadow side.
				h := max(0, min(1, (5-along)/2)) * max(0, min(1+across/2.8, 1-across/1.7))
				h = h * h * (3 - 2*h)
				i := y*field.Stride + x
				if mask.Pix[i] != 0 && mask.GrayAt(x-1, y).Y != 0 && mask.GrayAt(x+1, y).Y != 0 && mask.GrayAt(x, y+1).Y != 0 && mask.GrayAt(x, y-1).Y != 0 {
					field.Pix[i] = max(field.Pix[i], uint8(125*h))
				}
			}
		}
	}
	if layer := smithLayers[ref]; layer != nil {
		field = vectorHeight(field, mask, layer().pixels)
	} else if !strings.HasPrefix(ref, smithPrefix) {
		// Trace the worn islands in the installed atlas, never a smith UV
		// template. Unworn gear has no runtime tracing or texture cost.
		if layer := liveVectorLayer(src, mask); layer != nil {
			field = vectorHeight(field, mask, layer)
		}
	}
	return finishPlateHeight(ref, field, mask, a.Size, surfaces)
}

func finishPlateHeight(ref string, field, mask *image.Gray, grid image.Point, surfaces smithSurfaceMap) *image.NRGBA {
	if load := garmentContacts[ref]; load != nil {
		contact := load()
		field = contact.heightField(field, mask, surfaces)
		return packPlateHeight(field, 2*field.Rect.Dx()/grid.X, surfaces, contact)
	}
	radius := 2 * field.Rect.Dx() / grid.X
	if ref == smithLameAtlas {
		traced := smithLameHeightMap()
		// Preserve the reviewed seven lips exactly. Fill the remaining
		// islands (front, flanks, etc.) from their own UVs.
		for y := 0; y < traced.Rect.Dy(); y++ {
			for x := 0; x < traced.Rect.Dx(); x++ {
				if x >= 100 && x < 164 && y >= 47 && y < 170 {
					continue
				}
				u := (float64(x) + .5) * float64(field.Rect.Dx()) / float64(traced.Rect.Dx())
				v := (float64(y) + .5) * float64(field.Rect.Dy()) / float64(traced.Rect.Dy())
				traced.Pix[y*traced.Stride+x] = byte(sampleGray(field, u, v))
			}
		}
		field, radius = traced, 2
	}
	return packPlateHeight(field, radius, surfaces, nil)
}
