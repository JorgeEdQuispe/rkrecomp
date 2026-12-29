package main

import (
	"image"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Keep moving leaves and bridges out of the immutable world depth. The top
// row holds direct and overhead visibility; smaller oblique views attenuate
// sky fill from the sides. Empty space in a door mesh stays empty.
type doorShadows struct {
	texture   rl.Texture2D
	atlas     *image.NRGBA
	triangles [][3]rl.Vector3
	key       rl.Vector3
	updated   float64
	regions   [24]float32
}

const doorDepthUnit int32 = 11

func (g *geometry) updateDoorShadows(now float64) {
	if len(g.doors) == 0 || g.sunShadow.depth.ID == 0 {
		return
	}
	ds := g.sunShadow.moving
	if ds == nil {
		ds = &doorShadows{}
		g.sunShadow.moving = ds
	}
	if ds.texture.ID != 0 && now-ds.updated < 1./24 {
		return
	}
	key := skySun(0)
	if g.outdoors {
		key = skySun(g.skySeconds)
		if key.Y < 0 {
			key = rl.Vector3Scale(key, -1)
		}
		key.Y = max(.04, key.Y)
		key = rl.Vector3Normalize(key)
	}
	dirty := ds.atlas == nil || rl.Vector3DotProduct(ds.key, key) < .99985
	for i := range g.doors {
		d := &g.doors[i]
		dirty = dirty || len(d.casters) > 0 && d.shadowPose != d.model.Transform
	}
	if !dirty {
		return
	}
	ds.triangles = ds.triangles[:0]
	for i := range g.doors {
		d := &g.doors[i]
		for _, tri := range d.casters {
			for j, v := range tri {
				tri[j] = rl.Vector3Transform(v, d.model.Transform)
			}
			ds.triangles = append(ds.triangles, tri)
		}
		d.shadowPose = d.model.Transform
	}
	ds.key, ds.updated = key, now
	const size = 512
	if ds.atlas == nil {
		ds.atlas = image.NewNRGBA(image.Rect(0, 0, 2*size, size+size/2))
	}
	if len(ds.triangles) == 0 {
		return
	}
	clear(ds.atlas.Pix)
	for i, dir := range [...][2]float32{{key.X / key.Y, key.Z / key.Y}, {0, 0}, {1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
		x, y, res := i*size, 0, size
		if i >= 2 {
			x, y, res = (i-2)*size/2, size, size/2
		}
		r := bakeShadowTile(ds.atlas, ds.triangles, x, y, res, dir[0], dir[1])
		ds.regions[4*i], ds.regions[4*i+1], ds.regions[4*i+2], ds.regions[4*i+3] = r.X, r.Y, r.Z, r.W
	}
	if ds.texture.ID == 0 {
		ds.texture = menuTexture(ds.atlas)
		rl.SetTextureFilter(ds.texture, rl.FilterPoint)
	} else {
		rl.UpdateTexture(ds.texture, ds.atlas.Pix)
	}
}
