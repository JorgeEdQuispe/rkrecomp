package main

import (
	"image"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const lavaLightUnit int32 = 9

type lavaLightField struct {
	atlas  rl.Texture2D
	origin rl.Vector4 // XYZ of first probe; reciprocal grid spacing
	dims   rl.Vector4 // X/Y/Z probe counts; atlas tile columns
}

// Trace the little hemisphere of lava visible from each receiver. The mine
// uses a whole lava sheet underneath its platforms, so emitting from every
// triangle centre would light the middle of solid ground as well.
func lavaSurfaces(world string, groups ...[]rkassets.CostumePart) ([]collisionFace, []collisionFace) {
	var faces, stone []collisionFace
	for _, parts := range groups {
		for _, part := range parts {
			m := part.Mesh
			for _, s := range m.Surfaces {
				ref := part.Textures[strings.ToLower(s.Texture)]
				finish := arenaFinish(world, ref, s.Visibility)
				target := &faces
				if -finish%arenaAtlasFlag == arenaEmberStone && s.Visibility.Alpha == rkassets.Opaque {
					// The glowing fissures are painted onto a solid slab
					// above the pool; the slab blocks the metal below it.
					target = &stone
				} else if !moltenFinish(finish) && !stageCLava(world, ref, s.Visibility) {
					continue
				}
				for _, tri := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
					*target = appendFace(*target, worldPoint(m.Positions[tri[0]]), worldPoint(m.Positions[tri[1]]), worldPoint(m.Positions[tri[2]]))
				}
			}
		}
	}
	return faces, stone
}

func bakeLavaLight(world string, groups ...[]rkassets.CostumePart) lavaLightField {
	faces, stone := lavaSurfaces(world, groups...)
	emitters := len(faces)
	if emitters == 0 {
		return lavaLightField{}
	}
	lo, hi := faces[0].bounds.Min, faces[0].bounds.Max
	for _, f := range faces {
		lo, hi = rl.Vector3Min(lo, f.bounds.Min), rl.Vector3Max(hi, f.bounds.Max)
	}
	const reach = 4.5
	margin := rl.NewVector3(reach, reach, reach)
	lo, hi = rl.Vector3Subtract(lo, margin), rl.Vector3Add(hi, margin)
	size := rl.Vector3Subtract(hi, lo)
	spacing := max(float32(.74), size.X/128, size.Z/128, size.Y/240)
	nx, ny, nz := int(size.X/spacing)+2, int(size.Y/spacing)+2, int(size.Z/spacing)+2
	cols := int(math.Ceil(math.Sqrt(float64(ny))))
	rows := (ny + cols - 1) / cols
	img := image.NewNRGBA(image.Rect(0, 0, nx*cols, nz*rows))
	active := make([]bool, ny)
	for _, f := range faces {
		for y := max(0, int((f.bounds.Min.Y-1.6-lo.Y)/spacing)); y <= min(ny-1, int((f.bounds.Max.Y+reach-lo.Y)/spacing)+1); y++ {
			active[y] = true
		}
	}
	faces = append(faces, stone...)
	for _, tri := range opaqueArenaTriangles(groups...) {
		faces = appendFace(faces, tri[0], tri[1], tri[2])
	}
	var directions [28]rl.Vector3
	for i := range directions {
		angle := float64(i) * 2.39996323
		y := (float64(i) + .5) / float64(len(directions))
		r := math.Sqrt(1 - y*y)
		directions[i] = rl.NewVector3(float32(math.Cos(angle)*r), -float32(y), float32(math.Sin(angle)*r))
	}
	// Directions are shared by every probe. Project each triangle onto a
	// slice once per direction instead of searching the entire BVH per ray.
	bakeAtlasSlices(ny, func(jobs <-chan int) {
		distances, energy := make([]float32, nx*nz), make([]float32, nx*nz)
		for y := range jobs {
			if !active[y] {
				continue
			}
			clear(energy)
			origin := lo
			origin.Y += float32(y)*spacing + .66
			for _, dir := range directions {
				for i := range faces {
					projectLavaFace(&faces[i], i < emitters, dir, origin, spacing, reach, nx, nz, distances)
				}
				for i, d := range distances {
					if d > 0 {
						fade := 1 - d/reach
						energy[i] += fade * fade
						distances[i] = 0
					}
				}
			}
			for z := 0; z < nz; z++ {
				k := img.PixOffset((y%cols)*nx, (y/cols)*nz+z)
				for x := 0; x < nx; x++ {
					img.Pix[k+4*x] = byte(min(255, energy[z*nx+x]*(255/float32(len(directions)))))
					img.Pix[k+4*x+3] = 255
				}
			}
		}
	})
	return lavaLightField{menuTexture(img), rl.NewVector4(lo.X, lo.Y, lo.Z, 1/spacing), rl.NewVector4(float32(nx), float32(ny), float32(nz), float32(cols))}
}

// First collect the nearest molten hit in each ray, then erase hits hidden
// by opaque faces. This also handles a platform covering only part of a sheet.
func projectLavaFace(f *collisionFace, emitter bool, dir, origin rl.Vector3, spacing, reach float32, nx, nz int, depth []float32) {
	if origin.Y < f.bounds.Min.Y || origin.Y+dir.Y*reach > f.bounds.Max.Y {
		return
	}
	project := func(p rl.Vector3) (float32, float32) {
		t := (origin.Y - p.Y) / dir.Y
		return p.X + t*dir.X, p.Z + t*dir.Z
	}
	ax, az := project(f.a)
	bx, bz := project(rl.Vector3Add(f.a, f.ab))
	cx, cz := project(rl.Vector3Add(f.a, f.ac))
	x0 := max(0, int((min(ax, bx, cx)-origin.X)/spacing))
	x1 := min(nx-1, int((max(ax, bx, cx)-origin.X)/spacing)+1)
	z0 := max(0, int((min(az, bz, cz)-origin.Z)/spacing))
	z1 := min(nz-1, int((max(az, bz, cz)-origin.Z)/spacing)+1)
	p := rl.Vector3CrossProduct(dir, f.ac)
	det := rl.Vector3DotProduct(f.ab, p)
	if abs32(det) < .000001 {
		return
	}
	inv := 1 / det
	for z := z0; z <= z1; z++ {
		v := rl.NewVector3(0, origin.Y-f.a.Y, origin.Z+float32(z)*spacing-f.a.Z)
		for x := x0; x <= x1; x++ {
			i := z*nx + x
			if !emitter && depth[i] == 0 {
				continue
			}
			v.X = origin.X + float32(x)*spacing - f.a.X
			u := rl.Vector3DotProduct(v, p) * inv
			if u < 0 || u > 1 {
				continue
			}
			q := rl.Vector3CrossProduct(v, f.ab)
			b := rl.Vector3DotProduct(dir, q) * inv
			if b < 0 || u+b > 1 {
				continue
			}
			d := rl.Vector3DotProduct(f.ac, q) * inv
			if d <= .000001 || d > reach || depth[i] != 0 && d >= depth[i] {
				continue
			}
			if emitter {
				depth[i] = d
			} else {
				depth[i] = 0
			}
		}
	}
}

func (l *sceneLights) useLavaLight(g *geometry) {
	var origin rl.Vector4
	if g != nil && g.lavaLight.atlas.ID != 0 && l.activeMaterialMode > .5 {
		f := g.lavaLight
		origin = f.origin
		rl.ActiveTextureSlot(lavaLightUnit)
		rl.EnableTexture(f.atlas.ID)
		rl.ActiveTextureSlot(0)
		l.uniform(l.lavaDims, []float32{f.dims.X, f.dims.Y, f.dims.Z, f.dims.W}, rl.ShaderUniformVec4)
	}
	l.uniform(l.lavaOrigin, []float32{origin.X, origin.Y, origin.Z, origin.W}, rl.ShaderUniformVec4)
}

const lavaLightShader = `
uniform sampler2D lavaAtlas;
uniform vec4 lavaOrigin,lavaDims;
float lavaSlice(vec2 xz,int layer) {
    // Integer tile addresses: a rounded reciprocal at a row boundary can
    // otherwise project a near-floor slice onto a wall several metres up.
    int columns=int(lavaDims.w);
    ivec2 tile=ivec2(layer%columns,layer/columns);
    return textureLod(lavaAtlas,(vec2(tile)*lavaDims.xz+xz+.5)/vec2(textureSize(lavaAtlas,0)),0.0).r;
}
vec3 lavaIrradiance(vec3 pos,vec3 n) {
    if(lavaOrigin.w==0.0) return vec3(0);
    vec3 p=(pos+.12*n-lavaOrigin.xyz)*lavaOrigin.w;
    if(any(lessThan(p,vec3(0))) || any(greaterThan(p,lavaDims.xyz-1.0))) return vec3(0);
    int y=int(p.y);
    float e=mix(lavaSlice(p.xz,y),lavaSlice(p.xz,min(y+1,int(lavaDims.y)-1)),fract(p.y));
    float swell=1.0+.055*sin(dot(pos.xz,vec2(1.05,.64))-.51*sceneryClock.y);
    return vec3(11.0,2.65,.49)*e*swell;
}`
