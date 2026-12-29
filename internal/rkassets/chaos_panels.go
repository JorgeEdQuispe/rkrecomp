package rkassets

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
)

// A transfer changes only paint on a native draw surface. Keep the lookup
// into the original equipment UVs so repainted PNGs use the same fit.
type ArmorPaint struct {
	Base     string
	original *image.NRGBA
	layers   []armorLayer
	bodyDye  color.RGBA // fitted body already has the item's own UVs and materials
}
type armorLayer struct {
	ref      string
	original *image.NRGBA
	tint     color.RGBA
	cutout   bool
	texels   []armorTexel
	skin     bool // exposed skin in the fitted outfit is neither dyed nor fractured
}
type armorTexel struct {
	index int
	uv    [2]float32
}

func (a *ArmorPaint) Sources() []string {
	names := []string{a.Base}
	for _, l := range a.layers {
		if !slices.Contains(names, l.ref) {
			names = append(names, l.ref)
		}
	}
	return names
}

func uvColor(img *image.NRGBA, u, v float32) color.NRGBA {
	b := img.Bounds()
	return img.NRGBAAt(b.Min.X+max(0, min(b.Dx()-1, int(u*float32(b.Dx())))), b.Min.Y+max(0, min(b.Dy()-1, int(v*float32(b.Dy())))))
}

// FitMaterials uses the same clothing UVs for material IDs as for color.
// For example, the mage's red velvet must not inherit the shine of the
// giant's breastplate or become metal when its PNG is dyed a different color.
func (a *ArmorPaint) FitMaterials(base *image.Gray, skinID byte, classify func(string, *image.NRGBA, color.RGBA) *image.Gray) *image.NRGBA {
	if a.bodyDye.A != 0 {
		return nil
	}
	coverage := image.NewNRGBA(base.Rect)
	for _, l := range a.layers {
		if l.skin {
			for _, t := range l.texels {
				base.Pix[t.index] = skinID
				coverage.SetNRGBA(t.index%base.Rect.Dx(), t.index/base.Rect.Dx(), color.NRGBA{})
			}
			continue
		}
		materials := classify(l.ref, l.original, l.tint)
		size := materials.Rect.Size()
		for _, t := range l.texels {
			u, v := t.uv[0], t.uv[1]
			if l.cutout && uvColor(l.original, u, v).A < 128 {
				continue
			}
			x := max(0, min(size.X-1, int(u*float32(size.X))))
			y := max(0, min(size.Y-1, int(v*float32(size.Y))))
			base.Pix[t.index] = materials.GrayAt(x, y).Y
			coverage.SetNRGBA(t.index%base.Rect.Dx(), t.index/base.Rect.Dx(), color.NRGBA{255, 255, 255, 255})
		}
	}
	return coverage
}

func (a *ArmorPaint) Image(replacements map[string]*image.NRGBA) *image.NRGBA {
	base := a.original
	if img := replacements[a.Base]; img != nil {
		base = img
	}
	if tint := a.bodyDye; tint.A != 0 {
		mask := GarmentMasks[a.Base]()
		size := base.Rect.Size()
		out := image.NewNRGBA(image.Rectangle{Max: size})
		for y := 0; y < size.Y; y++ {
			for x := 0; x < size.X; x++ {
				c := base.NRGBAAt(base.Rect.Min.X+x, base.Rect.Min.Y+y)
				if mask.GrayAt((2*x+1)*mask.Rect.Dx()/(2*size.X), (2*y+1)*mask.Rect.Dy()/(2*size.Y)).Y != 0 {
					c.R = uint8(uint16(c.R) * uint16(tint.R) / 255)
					c.G = uint8(uint16(c.G) * uint16(tint.G) / 255)
					c.B = uint8(uint16(c.B) * uint16(tint.B) / 255)
				}
				out.SetNRGBA(x, y, c)
			}
		}
		return out
	}
	size := a.original.Rect.Size()
	out := image.NewNRGBA(image.Rectangle{Max: size})
	if base.Rect == out.Rect {
		copy(out.Pix, base.Pix)
	} else {
		for y := 0; y < size.Y; y++ {
			for x := 0; x < size.X; x++ {
				out.SetNRGBA(x, y, uvColor(base, (float32(x)+.5)/float32(size.X), (float32(y)+.5)/float32(size.Y)))
			}
		}
	}
	for _, l := range a.layers {
		src := l.original
		if img := replacements[l.ref]; img != nil {
			src = img
		}
		for _, t := range l.texels {
			x, y := t.index%size.X, t.index/size.X
			c := uvColor(src, t.uv[0], t.uv[1])
			if l.cutout && c.A < 128 {
				continue
			}
			// Cloth covers the native paint. Its shading comes from the
			// posed mesh and the equipped fabric, not the plate underneath.
			out.SetNRGBA(x, y, color.NRGBA{
				R: uint8(uint16(c.R) * uint16(l.tint.R) / 255),
				G: uint8(uint16(c.G) * uint16(l.tint.G) / 255),
				B: uint8(uint16(c.B) * uint16(l.tint.B) / 255),
				A: 255,
			})
		}
	}
	return out
}

type panelFace struct {
	p  [3][3]float32
	uv [3][2]float32
}

// Select anatomy by skin weights, never by similarity of flesh and leather.
// Native fingers, feet, ponytails, wings and the small mage's lower body
// are not targets. Only the crown of a headpiece may receive helmet paint.
func panelFaces(m *Mesh, s Surface, bone string, frame bindMatrix, minY float32) []panelFace {
	var faces []panelFace
	for _, tri := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
		var f panelFace
		var matching float32
		for j, i := range tri {
			f.p[j] = frame.point(m.Positions[i])
			f.uv[j] = m.UVMaps[s.UVMap][i]
			for _, w := range m.Weights[i] {
				n := m.BoneNames[w.bone]
				if n == bone || bone == "torso" && (strings.HasPrefix(n, "Spine_") || n == "Pelvis" || n == "Hip") {
					matching += w.weight
				}
			}
		}
		if bone != "" && matching < 1.75 {
			continue
		}
		if minY != 0 && min(m.Positions[tri[0]][1], m.Positions[tri[1]][1], m.Positions[tri[2]][1]) < minY {
			continue
		}
		faces = append(faces, f)
	}
	return faces
}
func normalizePanel(fs []panelFace) {
	lo, hi := fs[0].p[0], fs[0].p[0]
	for _, f := range fs {
		for _, p := range f.p {
			for k, v := range p {
				lo[k] = min(lo[k], v)
				hi[k] = max(hi[k], v)
			}
		}
	}
	for i := range fs {
		for j := range fs[i].p {
			for k, v := range fs[i].p[j] {
				fs[i].p[j][k] = (v - lo[k]) / max(.0001, hi[k]-lo[k])
			}
		}
	}
}

func rasterPanel(t [3][2]float32, w, h int, visit func(int, [3]float32)) {
	for i := range t {
		t[i][0] *= float32(w)
		t[i][1] *= float32(h)
	}
	a, b, c := t[0], t[1], t[2]
	d := (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
	if math.Abs(float64(d)) < 1e-6 {
		return
	}
	for y := max(0, int(min(a[1], b[1], c[1]))); y < min(h, int(max(a[1], b[1], c[1]))+1); y++ {
		for x := max(0, int(min(a[0], b[0], c[0]))); x < min(w, int(max(a[0], b[0], c[0]))+1); x++ {
			dx, dy := float32(x)+.5-a[0], float32(y)+.5-a[1]
			v, u := (dx*(c[1]-a[1])-dy*(c[0]-a[0]))/d, ((b[0]-a[0])*dy-(b[1]-a[1])*dx)/d
			if v >= 0 && u >= 0 && u+v <= 1 {
				visit(y*w+x, [3]float32{1 - v - u, v, u})
			}
		}
	}
}

// Both torsos have their own silhouette. Unwrap them around the vertical
// axis so the chest, flanks and back meet even when the donor has a narrower
// waist. Split the angular seam in parameter space, never in the garment UVs.
func torsoChart(f panelFace) (chart [3][2]float32, radius [3]float32) {
	for i, p := range f.p {
		x, z := float64(p[0]-.5), float64(p[2]-.5)
		u := float32(math.Atan2(x, z)/(2*math.Pi) + .5)
		if i > 0 {
			u -= float32(math.Round(float64(u - chart[0][0])))
		}
		chart[i] = [2]float32{u, p[1]}
		radius[i] = float32(math.Hypot(x, z))
	}
	return
}

func transferTorso(donor, native []panelFace, size image.Point, mask *image.Gray) []armorTexel {
	const width, height = 384, 192
	type sample struct {
		radius float32
		uv     [2]float32
	}
	fabric := make([]sample, width*height)
	for _, f := range donor {
		chart, radius := torsoChart(f)
		for shift := -1; shift <= 1; shift++ {
			t := chart
			for i := range t {
				t[i][0] += float32(shift)
			}
			rasterPanel(t, width, height, func(i int, b [3]float32) {
				r := b[0]*radius[0] + b[1]*radius[1] + b[2]*radius[2]
				if r <= fabric[i].radius {
					return
				}
				var uv [2]float32
				for k, w := range b {
					uv[0] += w * f.uv[k][0]
					uv[1] += w * f.uv[k][1]
				}
				fabric[i] = sample{r, uv}
			})
		}
	}
	var texels []armorTexel
	for _, f := range native {
		chart, _ := torsoChart(f)
		rasterPanel(f.uv, size.X, size.Y, func(i int, b [3]float32) {
			var u, v float32
			for k, w := range b {
				u += w * chart[k][0]
				v += w * chart[k][1]
			}
			x := int((u-float32(math.Floor(float64(u))))*width) % width
			y := max(0, min(height-1, int(v*height)))
			s := fabric[y*width+x]
			if s.radius == 0 || mask != nil && mask.GrayAt(int(s.uv[0]*float32(mask.Rect.Dx())), int(s.uv[1]*float32(mask.Rect.Dy()))).Y == 0 {
				return
			}
			texels = append(texels, armorTexel{i, s.uv})
		})
	}
	return texels
}

// Sample the outermost donor fabric in each orthographic view; a flat
// projection alone stretches the chest pattern around the ribs. Pick the
// most face-on view for each native triangle, then bake in its own UVs.
func transferPanel(donor, native []panelFace, size image.Point, mask *image.Gray, torso bool) []armorTexel {
	if torso {
		return transferTorso(donor, native, size, mask)
	}
	const grid = 192
	type sample struct {
		depth float32
		uv    [2]float32
	}
	var views [6][]sample
	for i := range views {
		views[i] = make([]sample, grid*grid)
	}
	for axis := range 3 {
		u, v := (axis+1)%3, (axis+2)%3
		for _, f := range donor {
			var projected [3][2]float32
			for j, p := range f.p {
				projected[j] = [2]float32{p[u], p[v]}
			}
			rasterPanel(projected, grid, grid, func(i int, b [3]float32) {
				var depth float32
				var uv [2]float32
				for j, k := range b {
					depth += k * f.p[j][axis]
					uv[0] += k * f.uv[j][0]
					uv[1] += k * f.uv[j][1]
				}
				for side, z := range [2]float32{2 - depth, 1 + depth} {
					s := &views[axis*2+side][i]
					if z > s.depth {
						*s = sample{z, uv}
					}
				}
			})
		}
	}
	var result []armorTexel
	for _, f := range native {
		a, b, c := f.p[0], f.p[1], f.p[2]
		axis, area := 0, float32(0)
		for k := range 3 {
			u, v := (k+1)%3, (k+2)%3
			d := (b[u]-a[u])*(c[v]-a[v]) - (b[v]-a[v])*(c[u]-a[u])
			if math.Abs(float64(d)) > math.Abs(float64(area)) {
				axis, area = k, d
			}
		}
		u, v := (axis+1)%3, (axis+2)%3
		rasterPanel(f.uv, size.X, size.Y, func(i int, bc [3]float32) {
			var p [3]float32
			for j, k := range bc {
				for a := range p {
					p[a] += k * f.p[j][a]
				}
			}
			idx := max(0, min(grid-1, int(p[v]*grid)))*grid + max(0, min(grid-1, int(p[u]*grid)))
			near, far := views[axis*2][idx], views[axis*2+1][idx]
			if near.depth == 0 {
				return
			}
			s := near
			if math.Abs(float64(p[axis]-(far.depth-1))) < math.Abs(float64(p[axis]-(2-near.depth))) {
				s = far
			}
			if mask != nil && mask.GrayAt(int(s.uv[0]*float32(mask.Rect.Dx())), int(s.uv[1]*float32(mask.Rect.Dy()))).Y == 0 {
				return
			}
			result = append(result, armorTexel{i, s.uv})
		})
	}
	return result
}

func (p *XFS2) paintChaosPiece(base *CostumePart, piece CostumePart, sourceBone, targetBone string, src, dst bindMatrix, minY float32) error {
	m := base.Mesh
	type panelSource struct {
		ref    string
		cutout bool
	}
	sources := map[panelSource][]panelFace{}
	var order []panelSource
	for _, s := range piece.Mesh.Surfaces {
		if s.Visibility.Alpha.Blended() {
			continue // effect shells are not part of the solid garment
		}
		key := strings.ToLower(s.Texture)
		if sourceBone == "torso" && !strings.HasSuffix(key, "_body") && !strings.HasSuffix(key, "_lod") {
			continue
		}
		source := panelSource{piece.Textures[key], s.Visibility.Alpha == Cutout}
		if _, ok := sources[source]; !ok {
			order = append(order, source)
		}
		sources[source] = append(sources[source], panelFaces(piece.Mesh, s, sourceBone, src, 0)...)
	}
	for _, source := range order {
		ref, from := source.ref, sources[source]
		if len(from) == 0 {
			continue
		}
		img, err := p.TextureImage(ref)
		if err != nil {
			return err
		}
		var mask *image.Gray
		if load := GarmentMasks[ref]; load != nil {
			mask = load()
		}
		// Adjacent material groups of the same plate share an extent.
		var all []panelFace
		var refs []string
		sizes := map[string]int{}
		for _, surface := range m.Surfaces {
			dest := base.Textures[strings.ToLower(surface.Texture)]
			if _, ok := sizes[dest]; !ok {
				refs = append(refs, dest)
				sizes[dest] = 0
			}
		}
		for _, dest := range refs {
			for _, surface := range m.Surfaces {
				if base.Textures[strings.ToLower(surface.Texture)] != dest {
					continue
				}
				faces := panelFaces(m, surface, targetBone, dst, minY)
				all = append(all, faces...)
				sizes[dest] += len(faces)
			}
		}
		if len(all) == 0 {
			continue
		}
		normalizePanel(from)
		// Normalize all native faces in the same frame, not per BM subgroup.
		normalizePanel(all)
		for _, dest := range refs {
			if sizes[dest] == 0 {
				continue
			}
			faces := all[:sizes[dest]]
			all = all[len(faces):]
			paint := base.ArmorPaint[dest]
			if paint == nil {
				original, err := p.TextureImage(dest)
				if err != nil {
					return err
				}
				paint = &ArmorPaint{Base: dest, original: original}
			}
			size := paint.original.Rect.Size()
			texels := transferPanel(from, faces, size, mask, sourceBone == "torso")
			// Some disconnected triangles reuse texels. Reserve face, leg,
			// wing and rider islands even when a torso UV overlaps them.
			blocked := make([]bool, size.X*size.Y)
			for _, surface := range m.Surfaces {
				if base.Textures[strings.ToLower(surface.Texture)] != dest {
					continue
				}
				for _, tri := range m.Triangles[surface.FirstTriangle : surface.FirstTriangle+surface.TriangleCount] {
					protect := false
					var uv [3][2]float32
					for k, i := range tri {
						uv[k] = m.UVMaps[surface.UVMap][i]
						for _, w := range m.Weights[i] {
							n := m.BoneNames[w.bone]
							if w.weight > .5 && (strings.Contains(n, "Wing_Bone") || strings.HasSuffix(n, "_Thigh") || strings.HasSuffix(n, "_Calf") || strings.HasSuffix(n, "_Foot") ||
								(strings.HasSuffix(n, "Head") || strings.HasPrefix(n, "S_")) && (n != targetBone || m.Positions[i][1] < minY)) {
								protect = true
							}
						}
					}
					if protect {
						rasterPanel(uv, size.X, size.Y, func(i int, _ [3]float32) { blocked[i] = true })
					}
				}
			}
			texels = slices.DeleteFunc(texels, func(t armorTexel) bool { return blocked[t.index] })
			if len(texels) == 0 {
				continue
			}
			tint := piece.Tint
			if tint.A == 0 {
				tint = color.RGBA{255, 255, 255, 255}
			}
			paint.layers = append(paint.layers, armorLayer{ref: ref, original: img, tint: tint, cutout: source.cutout, texels: texels})
			if base.ArmorPaint == nil {
				base.ArmorPaint = map[string]*ArmorPaint{}
			}
			base.ArmorPaint[dest] = paint
		}
	}
	return nil
}
