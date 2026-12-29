package main

import (
	"image"
	"sync"

	"rakion/internal/rkassets"
)

type garmentContact struct {
	distance *image.Gray
	// Summed 4x4-texel tiles containing a contact edge. Test a proposed
	// tessellation edge in constant time without scanning all the laces.
	tiles  []int
	stride int
}

var garmentContacts = func() map[string]func() *garmentContact {
	layers := make(map[string]func() *garmentContact, len(rkassets.GarmentMasks))
	for ref, load := range rkassets.GarmentMasks {
		layers[ref] = sync.OnceValue(func() *garmentContact {
			return newGarmentContact(load())
		})
	}
	return layers
}()

func newGarmentContact(mask *image.Gray) *garmentContact {
	w, h := mask.Rect.Dx(), mask.Rect.Dy()
	stride := (w+3)/4 + 1
	rows := (h+3)/4 + 1
	c := &garmentContact{mask, make([]int, stride*rows), stride}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			d := mask.GrayAt(x, y).Y
			if d > 0 && d <= 16 {
				c.tiles[(y/4+1)*stride+x/4+1] = 1
			}
		}
	}
	for y := 1; y < rows; y++ {
		for x := 1; x < stride; x++ {
			i := y*stride + x
			c.tiles[i] += c.tiles[i-1] + c.tiles[i-stride] - c.tiles[i-stride-1]
		}
	}
	return c
}

func (c *garmentContact) at(x, y int, size image.Point) byte {
	b := c.distance.Bounds()
	return c.distance.GrayAt(x*b.Dx()/size.X, y*b.Dy()/size.Y).Y
}

func (c *garmentContact) crosses(p, q [2]float32) bool {
	b := c.distance.Bounds()
	tile := func(v float32, size int) int { return max(0, min(size-1, int(v*float32(size)))) / 4 }
	x0, x1 := tile(min(p[0], q[0]), b.Dx()), tile(max(p[0], q[0]), b.Dx())+1
	y0, y1 := tile(min(p[1], q[1]), b.Dy())*c.stride, (tile(max(p[1], q[1]), b.Dy())+1)*c.stride
	return c.tiles[y1+x1]-c.tiles[y0+x1]-c.tiles[y1+x0]+c.tiles[y0+x0] > 0
}

// Build the physical step before taking its gradient: the colour and shadow
// passes see the same lip. Keep each thread at native atlas resolution even
// if the general relief detector found no highlights and used a smaller grid.
func (c *garmentContact) heightField(base, occupied *image.Gray, surfaces smithSurfaceMap) *image.Gray {
	out := image.NewGray(c.distance.Bounds())
	size := out.Rect.Size()
	for y := 0; y < size.Y; y++ {
		for x := 0; x < size.X; x++ {
			d := c.distance.GrayAt(x, y).Y
			if d == 0 || occupied.GrayAt(x*occupied.Rect.Dx()/size.X, y*occupied.Rect.Dy()/size.Y).Y == 0 {
				continue
			}
			u, v := (float64(x)+.5)*float64(base.Rect.Dx())/float64(size.X), (float64(y)+.5)*float64(base.Rect.Dy())/float64(size.Y)
			response := surfaces.response(x, y, size)
			detail := float32(sampleGray(base, u, v)) * response.depth
			// A fitted backing with a rounded hem. A two-texel tie still
			// rises; broad flat panels keep their own folds and engravings.
			edge := max(float32(0), 1-float32(d)/160)
			fade := min(float32(1), max(float32(0), (192-float32(d))/96))
			// At the shader's 18 mm full scale, a thin hem needs only
			// 1–3 mm. Do not stack an atlas highlight on top of the lip:
			// on pale piping it used to look like a second metal plate.
			thickness := (12 + 30*edge*edge) * fade
			detail += (min(detail*.2, 12) - detail) * fade
			shoulder := min(float32(1), float32(d)/7)
			out.Pix[y*out.Stride+x] = byte(min(255, (thickness+detail)*shoulder))
		}
	}
	return out
}
