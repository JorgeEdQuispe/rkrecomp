package main

import (
	"image"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const cageFixture = "modelssv/objects/cage/w_topwindow/w_toplight.tex"
const panelLimit = 8
const panelTile = 192
const panelSpread = 1.8 // horizontal reach per metre below the emitter
const panelFar = 32

type ceilingLights struct {
	panels []rl.Vector4 // lower-face centre and short half-extent (negative if long axis is Z)
	frames []rl.Vector4 // aperture half-width/height; Z=1 for a wall facing into -Z
	glass  rl.Model     // panes added to the openings marked with legacy beam meshes
	depth  rl.Texture2D // inward view: depth in R, room colour in GBA
}

const snakeSlit = "modelssv/objects/snake/lightbeam_2/lightbeam.tex"
const snakeWell = "modelssv/objects/snake/lightbeam/lightbeam.tex"

// Both original Snake beams are open-ended boxes. Vertices 2, 3, 6 and
// 10 bound the narrow, emitting end in the placed BM, not the faded end.
func placedWindows(props []rkassets.CostumePart) (ceilingLights, []rkassets.CostumePart) {
	l := ceilingLights{panels: cagePanels(props)}
	for _, p := range l.panels {
		x, z := abs32(p.W), abs32(p.W)
		if p.W > 0 {
			x *= 1.4
		} else {
			z *= 1.4
		}
		l.frames = append(l.frames, rl.Vector4{X: x, Y: z})
	}
	var panes []rkassets.CostumePart
	for _, prop := range props {
		ref := prop.Textures["lightbeam"]
		if (ref != snakeSlit && ref != snakeWell) || len(prop.Mesh.Positions) != 16 {
			continue
		}
		var center rl.Vector3
		for _, i := range [...]int{2, 3, 6, 10} {
			center = rl.Vector3Add(center, worldPoint(prop.Mesh.Positions[i]))
		}
		center = rl.Vector3Scale(center, .25)
		// WLD: the square shaft is 4 x 4 m, capped 6 m above the beam;
		// the 0.5 x 4 m slits slope up 1 m per 2 m of wall depth.
		frame := rl.Vector4{X: 2, Y: 2}
		u0, u1 := float32(0), float32(1)
		if ref == snakeSlit {
			center.Y += .08
			center.Z += .16
			frame = rl.Vector4{X: .25, Y: 2, Z: 1}
			// One column of panes across the slit, not four compressed bars.
			u0, u1 = .128, .321
		} else {
			center.Y += 5.94
		}
		l.frames = append(l.frames, frame)
		l.panels = append(l.panels, rl.NewVector4(center.X, center.Y, center.Z, frame.X))
		m := &rkassets.Mesh{
			Triangles: [][3]int{{0, 1, 2}, {0, 2, 3}},
			UVMaps:    [][][2]float32{{{u0, 0}, {u1, 0}, {u1, 1}, {u0, 1}}},
			Surfaces:  []rkassets.Surface{{Texture: "glass", TriangleCount: 2, Visibility: rkassets.SurfaceVisibility{Alpha: rkassets.Opaque, DoubleSided: true}}},
		}
		for _, corner := range [...]rl.Vector3{{X: -frame.X, Z: -frame.Y}, {X: frame.X, Z: -frame.Y}, {X: frame.X, Z: frame.Y}, {X: -frame.X, Z: frame.Y}} {
			p := rl.Vector3Add(center, windowSpace(frame, corner))
			m.Positions = append(m.Positions, [3]float32{p.X, p.Y, p.Z})
		}
		panes = append(panes, rkassets.CostumePart{Mesh: m, Textures: map[string]string{"glass": cageFixture}})
	}
	return l, panes
}

func windowSpace(frame rl.Vector4, v rl.Vector3) rl.Vector3 {
	if frame.Z != 0 {
		return rl.Vector3{X: v.X, Y: v.Z, Z: v.Y}
	}
	return v
}

func cagePanels(props []rkassets.CostumePart) []rl.Vector4 {
	var panels []rl.Vector4
	for _, p := range props {
		for _, surface := range p.Mesh.Surfaces {
			if p.Textures[strings.ToLower(surface.Texture)] != cageFixture || surface.TriangleCount == 0 {
				continue
			}
			tris := p.Mesh.Triangles[surface.FirstTriangle : surface.FirstTriangle+surface.TriangleCount]
			lo := worldPoint(p.Mesh.Positions[tris[0][0]])
			hi := lo
			for _, tri := range tris {
				for _, i := range tri {
					v := worldPoint(p.Mesh.Positions[i])
					lo, hi = rl.Vector3Min(lo, v), rl.Vector3Max(hi, v)
				}
			}
			width, length := hi.X-lo.X, hi.Z-lo.Z
			radius := min(width, length) / 2
			if length > width {
				radius = -radius
			}
			panels = append(panels, rl.NewVector4((lo.X+hi.X)/2, lo.Y, (lo.Z+hi.Z)/2, radius))
			break
		}
	}
	return panels
}

// Bake the stationary room/prop occluders once. Depth is measured along the
// window normal; a floor below a catwalk cannot receive light through it.
func bakePanelDepth(l ceilingLights, packs rkassets.ArenaPacks, groups ...[]rkassets.CostumePart) *image.NRGBA {
	atlas := image.NewNRGBA(image.Rect(0, 0, panelTile*len(l.panels), panelTile))
	for i := 0; i < len(atlas.Pix); i += 4 {
		atlas.Pix[i] = 255
	}
	paints := make(map[string]*image.NRGBA)
	for id, panel := range l.panels {
		source := rl.NewVector3(panel.X, panel.Y, panel.Z)
		for _, parts := range groups {
			for _, part := range parts {
				m := part.Mesh
				for _, s := range m.Surfaces {
					ref := part.Textures[strings.ToLower(s.Texture)]
					if s.Visibility.Alpha.Blended() || s.Visibility.Alpha == rkassets.Cutout || s.Visibility.Transparency != 0 ||
						ref == cageFixture {
						continue
					}
					paint, cached := paints[ref]
					if !cached {
						if pack := packs.Find(ref); pack != nil {
							paint, _ = pack.TextureImage(ref)
						}
						paints[ref] = paint
					}
					for _, tri := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
						a := rl.Vector3Subtract(worldPoint(m.Positions[tri[0]]), source)
						b := rl.Vector3Subtract(worldPoint(m.Positions[tri[1]]), source)
						c := rl.Vector3Subtract(worldPoint(m.Positions[tri[2]]), source)
						var uv [3][2]float32
						if paint != nil {
							for j, index := range tri {
								uv[j] = m.UVMaps[s.UVMap][index]
							}
						}
						frame := l.frames[id]
						writePanelTriangle(atlas, id, windowSpace(frame, a), windowSpace(frame, b), windowSpace(frame, c), paint, uv)
					}
				}
			}
		}
	}
	return atlas
}

func writePanelTriangle(atlas *image.NRGBA, id int, a, b, c rl.Vector3, paint *image.NRGBA, uv [3][2]float32) {
	if min(a.Y, b.Y, c.Y) >= -.02 || max(a.Y, b.Y, c.Y) <= -panelFar {
		return
	}
	// Bound the ray tests to the projected triangle. A face crossing the
	// emitter plane may reach any edge of this tile.
	x0, z0, x1, z1 := 0, 0, panelTile-1, panelTile-1
	if max(a.Y, b.Y, c.Y) < -.02 {
		x0, z0, x1, z1 = panelTile, panelTile, -1, -1
		for _, p := range [...]rl.Vector3{a, b, c} {
			x := int(math.Floor(float64((.5 - p.X/(2*panelSpread*p.Y)) * panelTile)))
			z := int(math.Floor(float64((.5 - p.Z/(2*panelSpread*p.Y)) * panelTile)))
			x0, z0, x1, z1 = min(x0, x), min(z0, z), max(x1, x), max(z1, z)
		}
	}
	e1, e2 := rl.Vector3Subtract(b, a), rl.Vector3Subtract(c, a)
	normal := rl.Vector3CrossProduct(e1, e2)
	plane := rl.Vector3DotProduct(a, normal)
	// Barycentric coordinates of the intersection with a ray from the origin.
	uAxis, vAxis := rl.Vector3CrossProduct(c, a), rl.Vector3CrossProduct(a, b)
	for z := max(0, z0); z <= min(panelTile-1, z1); z++ {
		for x := max(0, x0); x <= min(panelTile-1, x1); x++ {
			ray := rl.NewVector3(((float32(x)+.5)/panelTile-.5)*2*panelSpread, -1, ((float32(z)+.5)/panelTile-.5)*2*panelSpread)
			det := rl.Vector3DotProduct(normal, ray)
			if abs32(det) < 1e-8 {
				continue
			}
			t := plane / det
			if t <= .02 || t >= panelFar {
				continue
			}
			u, v := rl.Vector3DotProduct(uAxis, ray)/det, rl.Vector3DotProduct(vAxis, ray)/det
			if u >= 0 && v >= 0 && u+v <= 1 {
				i := atlas.PixOffset(id*panelTile+x, z)
				depth := byte(t*(255.0/panelFar) + .5)
				if depth >= atlas.Pix[i] {
					continue
				}
				atlas.Pix[i] = depth
				if paint == nil {
					clear(atlas.Pix[i+1 : i+4])
					continue
				}
				s := uv[0][0]*(1-u-v) + u*uv[1][0] + v*uv[2][0]
				r := uv[0][1]*(1-u-v) + u*uv[1][1] + v*uv[2][1]
				px := int((float64(s) - math.Floor(float64(s))) * float64(paint.Rect.Dx()))
				py := int((float64(r) - math.Floor(float64(r))) * float64(paint.Rect.Dy()))
				src := paint.PixOffset(px, py)
				copy(atlas.Pix[i+1:i+4], paint.Pix[src:src+3])
			}
		}
	}
}

func (l *sceneLights) useCeilingLights(level *geometry, pos rl.Vector3) {
	count := 0
	var key [4]float32
	if level != nil && level.ceiling.depth.ID != 0 {
		panels := level.ceiling.panels
		count = len(panels)
		var data [4 * panelLimit]float32
		var frames [4 * panelLimit]float32
		best := float32(math.MaxFloat32)
		key[3] = -1 // use the sun outside the reach of the panels
		for i, p := range panels {
			frame := level.ceiling.frames[i]
			frames[4*i], frames[4*i+1], frames[4*i+2] = frame.X, frame.Y, frame.Z
			data[4*i], data[4*i+1], data[4*i+2], data[4*i+3] = p.X, p.Y, p.Z, p.W
			to := rl.NewVector3(p.X-pos.X, p.Y-pos.Y-1, p.Z-pos.Z)
			if level.outdoors {
				local := windowSpace(frame, to)
				reach := 1.48 * (local.Y + .55*abs32(p.W))
				if local.Y <= .03 || local.X*local.X+local.Z*local.Z >= reach*reach {
					continue
				}
			}
			if d := rl.Vector3LengthSqr(to); d < best {
				best = d
				n := rl.Vector3Normalize(to)
				key = [4]float32{n.X, n.Y, n.Z, float32(i)}
			}
		}
		l.uniforms(l.panelPositions, data[:4*count], rl.ShaderUniformVec4, int32(count))
		l.uniforms(l.panelFrames, frames[:4*count], rl.ShaderUniformVec4, int32(count))
		rl.ActiveTextureSlot(panelDepthUnit)
		rl.EnableTexture(level.ceiling.depth.ID)
		rl.ActiveTextureSlot(0)
	}
	if count == 0 {
		if !l.indoor {
			return
		}
		rl.ActiveTextureSlot(panelDepthUnit)
		rl.DisableTexture()
		rl.ActiveTextureSlot(0)
	}
	l.indoor = count > 0
	l.scalar(l.panelCount, float32(count))
	l.uniform(l.panelKey, key[:], rl.ShaderUniformVec4)
}
