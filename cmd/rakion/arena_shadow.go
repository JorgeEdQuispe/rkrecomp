package main

import (
	"image"
	"math"
	"runtime"
	"strings"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type arenaSunShadow struct {
	depth rl.Texture2D
	// Lower projected X/Z, square width, and minimum world Y.
	tiles        [9]sunTile // sampled along the upper half of the sun/moon orbit
	access       rl.Texture2D
	sunDepthStep float32    // metres per 16-bit direct-sun depth unit
	grid         rl.Vector4 // world origin and minimum cell spacing (zero when disabled)
	spacing      rl.Vector3
	zenith       rl.Vector4    // vertical sky depth in the last square of the left half
	skyRegions   [8]rl.Vector4 // retained hemisphere projections for contact occlusion
	moving       *doorShadows
}

type sunTile struct {
	region rl.Vector4
	// Slope X/Z, tile index (zero for the full-resolution noon map), size.
	projection rl.Vector4
}

// Each worker owns its scratch buffers and writes a disjoint slice of the
// atlas. Only the final upload needs to run on the graphics thread.
func bakeAtlasSlices(count int, worker func(<-chan int)) {
	jobs := make(chan int, count)
	for i := range count {
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	for range min(count, runtime.GOMAXPROCS(0), 8) {
		wg.Add(1)
		go func() { defer wg.Done(); worker(jobs) }()
	}
	wg.Wait()
}

func opaqueArenaTriangles(groups ...[]rkassets.CostumePart) [][3]rl.Vector3 {
	var triangles [][3]rl.Vector3
	for _, parts := range groups {
		for _, part := range parts {
			for _, surface := range part.Mesh.Surfaces {
				ref := part.Textures[strings.ToLower(surface.Texture)]
				v := surface.Visibility
				// Cutouts and blended layers must not cast a solid rectangle;
				// sky domes in particular must not roof over the whole arena.
				if ref == "" || arenaMaterials[ref] >= arenaSky || v.Alpha.Blended() || v.Alpha == rkassets.Cutout || v.Transparency != 0 {
					continue
				}
				for _, indices := range part.Mesh.Triangles[surface.FirstTriangle : surface.FirstTriangle+surface.TriangleCount] {
					var tri [3]rl.Vector3
					for j, k := range indices {
						tri[j] = worldPoint(part.Mesh.Positions[k])
					}
					triangles = append(triangles, tri)
				}
			}
		}
	}
	return triangles
}

func bakeArenaSun(moving bool, groups ...[]rkassets.CostumePart) arenaSunShadow {
	triangles := opaqueArenaTriangles(groups...)
	if len(triangles) == 0 {
		return arenaSunShadow{}
	}
	const size = 1024
	height := 2 * size
	if moving {
		height = 4 * size
	}
	atlas := image.NewNRGBA(image.Rect(0, 0, 2*size, height))
	var shadow arenaSunShadow
	noon, step := bakeDirectSunTile(atlas, triangles, 0, 0, size, -.62/.92, -.40/.92)
	shadow.sunDepthStep = step
	shadow.tiles[4] = sunTile{noon, rl.NewVector4(-.62/.92, -.40/.92, 0, size)}
	zenith := image.Rect(0, height-size, size, height)
	shadow.zenith = bakeShadowTile(atlas, triangles, zenith.Min.X, zenith.Min.Y, size, 0, 0)
	shadow.bakeSkyAccess(triangles, atlas, zenith)
	if moving {
		slot := 0
		for i := range shadow.tiles {
			if i == 4 {
				continue
			}
			key := skySun(float64(i-4) * 20 * skyCycleSeconds / 360)
			dx, dz := key.X/key.Y, key.Z/key.Y
			r, _ := bakeDirectSunTile(atlas, triangles, (slot%2)*size/2, size+(slot/2)*size/2, size/2, dx, dz)
			slot++
			shadow.tiles[i] = sunTile{r, rl.NewVector4(dx, dz, float32(slot), size/2)}
		}
	}
	shadow.depth = menuTexture(atlas)
	rl.SetTextureFilter(shadow.depth, rl.FilterPoint)
	return shadow
}

// Blend neighbouring shadow tests, never their encoded depths. At night
// the moon follows the same upper arc half a cycle behind the sun.
func (s *arenaSunShadow) samples(seconds float64) (a, b sunTile, blend float32) {
	if s.tiles[0].projection.W == 0 {
		return s.tiles[4], s.tiles[4], 0
	}
	phase := max(0., min(8., 4+math.Remainder(seconds, skyCycleSeconds/2)*360/skyCycleSeconds/20))
	i := int(phase)
	return s.tiles[i], s.tiles[min(i+1, 8)], float32(phase - float64(i))
}

// Sample sky visibility in empty space as well as on surfaces: the player,
// an enemy and the air in a doorway must all see the same opening. Integrate
// a cosine-weighted hemisphere, including straight up for deep light wells.
func (s *arenaSunShadow) bakeSkyAccess(triangles [][3]rl.Vector3, atlas *image.NRGBA, zenith image.Rectangle) {
	const layers, directions = 48, 16
	lo, hi := triangles[0][0], triangles[0][0]
	for _, tri := range triangles {
		for _, p := range tri {
			lo, hi = rl.Vector3Min(lo, p), rl.Vector3Max(hi, p)
		}
	}
	extent := rl.Vector3Subtract(hi, lo)
	cells := func(span float32) int { return max(4, min(144, int(math.Ceil(float64(span)/1.25))+3)) }
	nx, nz := cells(extent.X), cells(extent.Z)
	step := rl.NewVector3(max(.5, extent.X/float32(nx-3)), max(.5, extent.Y/(layers-3)), max(.5, extent.Z/float32(nz-3)))
	s.spacing = step
	grid := rl.NewVector4(lo.X-step.X, lo.Y-step.Y, lo.Z-step.Z, min(step.X, step.Y, step.Z))
	s.grid = grid
	gridTex := image.NewNRGBA(image.Rect(0, 0, nx*8, nz*layers/8))
	vertical := atlas.SubImage(zenith).(*image.NRGBA)
	side := zenith.Dx()
	probeSize := side / 2
	scratch := image.NewNRGBA(image.Rect(0, 0, probeSize, probeSize))
	for angle := 0; angle < directions; angle++ {
		r, depth := s.zenith, vertical
		var dx, dz float32
		if angle > 0 {
			radius2 := (float64(angle) + .5) / directions
			slope := math.Sqrt(radius2 / (1 - radius2))
			sin, cos := math.Sincos(float64(angle) * 2.399963229728653)
			dx, dz = float32(slope*cos), float32(slope*sin)
			if angle%2 == 1 {
				// Keep alternate directions in the right half of the same GPU
				// texture. The lighting pass can then test the receiver itself,
				// even if neighbouring air samples lie outside its room.
				slot := angle / 2
				x, y := side+(slot%2)*probeSize, (slot/2)*probeSize
				r = bakeShadowTile(atlas, triangles, x, y, probeSize, dx, dz)
				s.skyRegions[slot] = r
				depth = atlas.SubImage(image.Rect(x, y, x+probeSize, y+probeSize)).(*image.NRGBA)
			} else {
				clear(scratch.Pix)
				depth = scratch
				r = bakeShadowTile(depth, triangles, 0, 0, probeSize, dx, dz)
			}
		}
		size := depth.Rect.Dx()
		texels := float32(size) / r.Z
		for y := 0; y < layers; y++ {
			py := grid.Y + float32(y)*step.Y
			x0, z0 := grid.X-py*dx-r.X, grid.Z-py*dz-r.Y
			for z := 0; z < nz; z++ {
				v := (z0 + float32(z)*step.Z) * texels
				row := gridTex.PixOffset(y%8*nx, y/8*nz+z)
				for x := 0; x < nx; x++ {
					u := (x0 + float32(x)*step.X) * texels
					vis := float32(1)
					if u >= 0 && v >= 0 && int(u) < size && int(v) < size {
						i := int(v)*depth.Stride + int(u)*4
						h := int(depth.Pix[i])<<16 | int(depth.Pix[i+1])<<8 | int(depth.Pix[i+2])
						if h > 0 {
							// Depth is quantized to centimetres. Do not grant a
							// whole grid layer of outside light below a solid roof.
							vis = max(0, min(1, 1-(r.W+float32(h)*.01-py-.01)/.04))
						}
					}
					i := row + 4*x
					// Integer weights sum to exactly 255 for an open cell.
					weight := (angle+1)*255/directions - angle*255/directions
					gridTex.Pix[i] += byte(vis*float32(weight) + .5)
					if angle == 0 {
						gridTex.Pix[i+1] = byte(vis*255 + .5)
						gridTex.Pix[i+3] = 255
					}
				}
			}
		}
	}
	// Nearby differences in sky exposure locate thresholds and arches.
	// Uniformly open or closed regions should have no floating veil.
	for y := 0; y < layers; y++ {
		for z := 0; z < nz; z++ {
			for x := 0; x < nx; x++ {
				i := gridTex.PixOffset(y%8*nx+x, y/8*nz+z)
				low, high := gridTex.Pix[i], gridTex.Pix[i]
				for _, d := range [...][2]int{{-2, 0}, {2, 0}, {0, -2}, {0, 2}} {
					u, v := max(0, min(nx-1, x+d[0])), max(0, min(nz-1, z+d[1]))
					s := gridTex.Pix[gridTex.PixOffset(y%8*nx+u, y/8*nz+v)]
					low, high = min(low, s), max(high, s)
				}
				gridTex.Pix[i+2] = high - low
			}
		}
	}
	s.access = menuTexture(gridTex)
}

type sunUniforms struct{ regions, tiles, blend, depthStep, spacing, zenith, skyRegions, doorRegions, doorSun int32 }

func findSunUniforms(shader rl.Shader) sunUniforms {
	loc := func(name string) int32 { return rl.GetShaderLocation(shader, name) }
	return sunUniforms{loc("sunRegions[0]"), loc("sunTiles[0]"), loc("sunBlend"), loc("sunDepthStep"), loc("accessSpacing"), loc("zenithRegion"), loc("skyRegions[0]"), loc("doorRegions[0]"), loc("doorSun")}
}

func (u sunUniforms) set(shader rl.Shader, shadow *arenaSunShadow, seconds float64) {
	a, b, blend := shadow.samples(seconds)
	setPair := func(loc int32, a, b rl.Vector4) {
		rl.SetShaderValueV(shader, loc, []float32{a.X, a.Y, a.Z, a.W, b.X, b.Y, b.Z, b.W}, rl.ShaderUniformVec4, 2)
	}
	setPair(u.regions, a.region, b.region)
	setPair(u.tiles, a.projection, b.projection)
	rl.SetShaderValue(shader, u.blend, []float32{blend}, rl.ShaderUniformFloat)
	rl.SetShaderValue(shader, u.depthStep, []float32{shadow.sunDepthStep}, rl.ShaderUniformFloat)
	sp, r := shadow.spacing, shadow.zenith
	rl.SetShaderValue(shader, u.spacing, []float32{sp.X, sp.Y, sp.Z}, rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, u.zenith, []float32{r.X, r.Y, r.Z, r.W}, rl.ShaderUniformVec4)
	if u.skyRegions >= 0 {
		var data [32]float32
		for i, region := range shadow.skyRegions {
			copy(data[4*i:], []float32{region.X, region.Y, region.Z, region.W})
		}
		rl.SetShaderValueV(shader, u.skyRegions, data[:], rl.ShaderUniformVec4, 8)
	}
	var doorSun [3]float32
	if doors := shadow.moving; doors != nil && doors.texture.ID != 0 {
		doorSun = [3]float32{doors.key.X / doors.key.Y, doors.key.Z / doors.key.Y, 1}
		rl.SetShaderValueV(shader, u.doorRegions, doors.regions[:], rl.ShaderUniformVec4, 6)
	}
	rl.SetShaderValue(shader, u.doorSun, doorSun[:], rl.ShaderUniformVec3)
}

func shadowProjection(triangles [][3]rl.Vector3, slopeX, slopeZ float32) (rl.Vector4, float32) {
	v := triangles[0][0]
	lo := rl.NewVector3(v.X-v.Y*slopeX, v.Y, v.Z-v.Y*slopeZ)
	hi := lo
	for _, tri := range triangles {
		for _, v := range tri {
			p := rl.NewVector3(v.X-v.Y*slopeX, v.Y, v.Z-v.Y*slopeZ)
			lo, hi = rl.Vector3Min(lo, p), rl.Vector3Max(hi, p)
		}
	}
	width := max(hi.X-lo.X, hi.Z-lo.Z, 1) + 1
	return rl.NewVector4(lo.X-.5, lo.Z-.5, width, lo.Y-1), hi.Y - lo.Y + 1
}

func projectShadowTriangle(tri [3]rl.Vector3, region rl.Vector4, size int, slopeX, slopeZ float32) [3]rl.Vector3 {
	for j, v := range tri {
		tri[j] = rl.NewVector3((v.X-v.Y*slopeX-region.X)*float32(size)/region.Z, v.Y-region.W, (v.Z-v.Y*slopeZ-region.Y)*float32(size)/region.Z)
	}
	return tri
}

func bakeShadowTile(atlas *image.NRGBA, triangles [][3]rl.Vector3, x, y, size int, slopeX, slopeZ float32) rl.Vector4 {
	region, _ := shadowProjection(triangles, slopeX, slopeZ)
	tile := &image.NRGBA{Pix: atlas.Pix[atlas.PixOffset(x, y):], Stride: atlas.Stride, Rect: image.Rect(0, 0, size, size)}
	for _, tri := range triangles {
		tri = projectShadowTriangle(tri, region, size, slopeX, slopeZ)
		writeSunTriangle(tile, tri[0], tri[1], tri[2], nil)
	}
	return region
}

func writeSunTriangle(atlas *image.NRGBA, a, b, c rl.Vector3, centers []float32) {
	ab, ac := rl.Vector3Subtract(b, a), rl.Vector3Subtract(c, a)
	det := ab.X*ac.Z - ab.Z*ac.X
	if abs32(det) < 1e-6 {
		return
	}
	inv := 1 / det
	hx, hz := (ab.Y*ac.Z-ac.Y*ab.Z)*inv, (ac.Y*ab.X-ab.Y*ac.X)*inv
	low, high := min(a.Y, b.Y, c.Y), max(a.Y, b.Y, c.Y)
	x0 := max(0, int(math.Ceil(float64(min(a.X, b.X, c.X)-.5))))
	z0 := max(0, int(math.Ceil(float64(min(a.Z, b.Z, c.Z)-.5))))
	x1 := min(atlas.Rect.Dx()-1, int(max(a.X, b.X, c.X)-.5))
	z1 := min(atlas.Rect.Dy()-1, int(max(a.Z, b.Z, c.Z)-.5))
	for z := z0; z <= z1; z++ {
		dz := float32(z) + .5 - a.Z
		for x := x0; x <= x1; x++ {
			dx := float32(x) + .5 - a.X
			u, v := (dx*ac.Z-dz*ac.X)*inv, (ab.X*dz-ab.Z*dx)*inv
			if u < 0 || v < 0 || u+v > 1 {
				continue
			}
			h := a.Y + u*ab.Y + v*ac.Y
			height := int(h*100 + .5)
			i := atlas.PixOffset(x, z)
			stored := int(atlas.Pix[i])<<16 | int(atlas.Pix[i+1])<<8 | int(atlas.Pix[i+2])
			if height > stored {
				atlas.Pix[i], atlas.Pix[i+1], atlas.Pix[i+2], atlas.Pix[i+3] = byte(height>>16), byte(height>>8), byte(height), 255
				if centers != nil {
					// Compare all subsamples on their caster plane at the
					// parent texel centre, not at 16 different elevations.
					center := h + hx*(1.5-float32(x%4)) + hz*(1.5-float32(z%4))
					centers[i/4] = max(low, min(high, center))
				}
			}
		}
	}
}
