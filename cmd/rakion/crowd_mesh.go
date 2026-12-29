package main

import (
	"fmt"
	"math"
	"slices"
	"sort"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Capture the original equipped triangles during viewer loading. The
// close-up model keeps its independently tessellated draw buffers.
var crowdSources map[*rl.Mesh]*crowdTopology

type crowdPoint struct {
	position, normal [3]float32
	uv               [2]float32
	skin, material   int
}

type crowdTopology struct {
	points  []crowdPoint
	indices [2][]int
}

type crowdEdge struct{ a, b int }

// Collapse only short connected edges on the same material. Pin open
// edges (UV seams, sleeve openings, cutouts) and retain original vertices:
// every surviving corner still follows its own v292 skin weights.
func crowdSimplify(m *rkassets.Mesh, s rkassets.Surface, step float32) [][3]int {
	tris := m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount]
	counts := make(map[crowdEdge]int, len(tris)*2)
	for _, t := range tris {
		for i, a := range t {
			b := t[(i+1)%3]
			counts[crowdEdge{min(a, b), max(a, b)}]++
		}
	}
	fixed := make(map[int]bool)
	var edges []crowdEdge
	for e, n := range counts {
		if n != 2 {
			fixed[e.a], fixed[e.b] = true, true
		} else {
			edges = append(edges, e)
		}
	}
	distance := func(a, b int) float32 {
		p, q := m.Positions[a], m.Positions[b]
		x, y, z := p[0]-q[0], p[1]-q[1], p[2]-q[2]
		return x*x + y*y + z*z
	}
	sort.Slice(edges, func(i, j int) bool {
		a, b := edges[i], edges[j]
		x, y := distance(a.a, a.b), distance(b.a, b.b)
		if x != y {
			return x < y
		}
		if a.a != b.a {
			return a.a < b.a
		}
		return a.b < b.b
	})
	rep := make(map[int]int)
	root := func(i int) int {
		for {
			next, ok := rep[i]
			if !ok {
				return i
			}
			i = next
		}
	}
	for _, e := range edges {
		if distance(e.a, e.b) > step*step {
			break
		}
		a, b := root(e.a), root(e.b)
		if a == b || fixed[a] && fixed[b] || distance(a, b) > step*step {
			continue
		}
		p, q := m.Normals[a], m.Normals[b]
		if p[0]*q[0]+p[1]*q[1]+p[2]*q[2] < .72 {
			continue
		}
		if s.UVMap >= 0 && s.UVMap < len(m.UVMaps) {
			u, v := m.UVMaps[s.UVMap][a], m.UVMaps[s.UVMap][b]
			if abs32(u[0]-v[0])+abs32(u[1]-v[1]) > .18 {
				continue
			}
		}
		if fixed[b] {
			a, b = b, a
		}
		rep[b] = a
	}
	out := make([][3]int, 0, len(tris))
	for _, t := range tris {
		a, b, c := root(t[0]), root(t[1]), root(t[2])
		if a != b && b != c && a != c {
			out = append(out, [3]int{a, b, c})
		}
	}
	if len(out) == 0 {
		return tris
	}
	return out
}

func crowdSource(parts, refined []rkassets.CostumePart, model rl.Model) *crowdTopology {
	out := new(crowdTopology)
	meshes, materials := model.GetMeshes(), meshMaterialIDs(model)
	base, corner, end, next := 0, 0, 0, 0
	for pi, part := range parts {
		m := part.Mesh
		for si, s := range m.Surfaces {
			if s.TriangleCount == 0 {
				continue
			}
			for corner >= end && next < len(meshes) {
				end += int(meshes[next].VertexCount)
				next++
			}
			if corner >= end {
				return nil
			}
			mat := int(materials[next-1])
			corner += refined[pi].Mesh.Surfaces[si].TriangleCount * 3
			remap := make(map[int]int)
			for level, step := range [2]float32{.085, .19} {
				for _, tri := range crowdSimplify(m, s, step) {
					for _, v := range tri {
						i, ok := remap[v]
						if !ok {
							var uv [2]float32
							if s.UVMap >= 0 && s.UVMap < len(m.UVMaps) {
								uv = m.UVMaps[s.UVMap][v]
							}
							i = len(out.points)
							remap[v] = i
							out.points = append(out.points, crowdPoint{m.Positions[v], m.Normals[v], uv, base + v, mat})
						}
						out.indices[level] = append(out.indices[level], i)
					}
				}
			}
		}
		base += len(m.Positions)
	}
	return out
}

// The intermediate rings are textured, depth-writing triangles from the
// equipped body and both weapons. Interpolate the captured skeletal cycle
// on the GPU; copies of the same outfit share poses and a material atlas.
const crowdMeshVertex = `#version 330
layout(location=0) in vec3 p0; layout(location=1) in vec3 n0;
layout(location=2) in vec3 p1; layout(location=3) in vec3 n1;
layout(location=4) in vec4 surface; // UV, material tile, emissive
layout(location=5) in vec4 person; // XZ, sin and cos of heading
uniform mat4 vp;
uniform vec3 state; // pose fraction, atlas columns, Chaos
out vec2 uv; flat out float tile,opaque; out vec3 light;
void main(){
    mat2 rotate=mat2(person.w,-person.z,person.z,person.w);
    vec3 p=mix(p0,p1,state.x),n=normalize(mix(n0,n1,state.x));
    p.xz=rotate*p.xz+person.xy; n.xz=rotate*n.xz;
    float key=max(0.,dot(n,vec3(-.526,.780,-.339)));
    light=sqrt(mix(vec3(.18,.13,.10),vec3(.38,.48,.64),n.y*.5+.5)+key*vec3(2.10,1.66,1.19));
    opaque=step(2.,surface.w);
    light=mix(light,vec3(1),surface.w-2.*opaque)+state.z*vec3(.16,.055,.015);
    uv=surface.xy;tile=surface.z;gl_Position=vp*vec4(p,1);
}`

const crowdMeshFragment = `#version 330
in vec2 uv; flat in float tile,opaque; in vec3 light;
uniform sampler2D texture0;
uniform vec3 state;
out vec4 pixel;
void main(){
    vec2 origin=vec2(mod(tile,state.y),floor(tile/state.y));
    vec2 dx=dFdx(uv)*127.,dy=dFdy(uv)*127.;
    float footprint=max(length(dx),length(dy));
    float border=.5+clamp(footprint,0.,8.);
    vec2 at=(origin+clamp(0.5+fract(uv)*127.,border,128.-border)/128.)/state.y;
    // Derive LOD from unwrapped surface UVs, avoiding the adjacent
    // material at a tile edge or a wrap seam.
    float grad=min(1.,8./max(1.,footprint))/(128.*state.y);
    vec4 c=textureGrad(texture0,at,dx*grad,dy*grad);
    if(opaque<.5 && c.a<.4) discard;
    pixel=vec4(c.rgb*light,1);
}`

const meshFrames = 8

type crowdPosePoint struct{ p, n rl.Vector3 }
type crowdMeshLook struct {
	vao, poses, surfaces uint32
	elements             [2]uint32
	count                [2]int
	offset               [2]int32
	stride               int32
	period               float64
	center, half         rl.Vector3
	sheet                rl.RenderTexture2D
	cols                 int
	instances            [2][]rl.Vector4
	fire                 [meshFrames][4]rl.Vector4
}
type crowdMeshRenderer struct {
	looks                                   []crowdMeshLook
	shader                                  rl.Shader
	vp, state                               int32
	placements                              uint32
	visible                                 []rl.Vector4
	fireTexture                             rl.Texture2D
	fireShader                              rl.Shader
	fireVAO                                 uint32
	fireVP, fireRight, fireZones, fireClock int32
}

// The two mesh tiers of an outfit are adjacent in the placement buffer.
// Expand its four animated arm zones for every wearer in one draw.
const crowdFireVertex = `#version 330
layout(location=5) in vec4 person;
uniform mat4 vp;
uniform vec3 right;
uniform vec4 zones[4];
uniform vec2 clock; // first frame, number of frames
out vec2 uv;
void main() {
    const vec2 corners[6]=vec2[](vec2(0,0),vec2(1,0),vec2(1,1),vec2(0,0),vec2(1,1),vec2(0,1));
    int arm=gl_VertexID/6;
    vec2 corner=corners[gl_VertexID%6];
    vec4 z=zones[arm];
    vec3 p=z.xyz;
    p.xz=mat2(person.w,-person.z,person.z,person.w)*p.xz+person.xy;
    p+=right*((corner.x-.5)*2.25*z.w);
    p.y+=(.72+(corner.y-.5)*2.7)*z.w;
    uv=vec2(corner.x,(mod(clock.x+float(arm*7),clock.y)+1.-corner.y)/clock.y);
    gl_Position=vp*vec4(p,1.);
}`

const crowdFireFragment = `#version 330
in vec2 uv;
uniform sampler2D texture0;
out vec4 pixel;
void main(){pixel=texture(texture0,uv);}`

func (r *crowdMeshRenderer) init(count, looks int) error {
	r.looks = make([]crowdMeshLook, looks)
	r.shader = rl.LoadShaderFromMemory(crowdMeshVertex, crowdMeshFragment)
	r.vp = rl.GetShaderLocation(r.shader, "vp")
	r.state = rl.GetShaderLocation(r.shader, "state")
	if r.vp < 0 {
		return fmt.Errorf("no se pudo compilar el sombreador de las mallas intermedias")
	}
	r.visible = make([]rl.Vector4, count)
	r.placements = rl.LoadVertexBuffer(r.visible, true)
	if r.placements == 0 {
		return fmt.Errorf("sin memoria para las instancias 3D")
	}
	r.fireShader = rl.LoadShaderFromMemory(crowdFireVertex, crowdFireFragment)
	r.fireVP = rl.GetShaderLocation(r.fireShader, "vp")
	r.fireRight = rl.GetShaderLocation(r.fireShader, "right")
	r.fireZones = rl.GetShaderLocation(r.fireShader, "zones[0]")
	r.fireClock = rl.GetShaderLocation(r.fireShader, "clock")
	r.fireVAO = rl.LoadVertexArray()
	if r.fireVP < 0 || r.fireZones < 0 || r.fireVAO == 0 || !rl.EnableVertexArray(r.fireVAO) {
		return fmt.Errorf("no se pudo preparar el fuego instanciado del Caos")
	}
	rl.EnableVertexBuffer(r.placements)
	rl.SetVertexAttribute(5, 4, rl.Float, false, 0, 0)
	rl.EnableVertexAttribute(5)
	rl.SetVertexAttributeDivisor(5, 1)
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
	return nil
}
func (r *crowdMeshRenderer) close() {
	if r.fireVAO != 0 {
		rl.UnloadVertexArray(r.fireVAO)
	}
	if r.fireShader.ID != 0 && r.fireShader.ID != rl.GetShaderIdDefault() {
		rl.UnloadShader(r.fireShader)
	}
	for _, l := range r.looks {
		if l.vao != 0 {
			rl.UnloadVertexArray(l.vao)
		}
		for _, id := range []uint32{l.poses, l.surfaces, l.elements[0], l.elements[1]} {
			if id != 0 {
				rl.UnloadVertexBuffer(id)
			}
		}
		if l.sheet.ID != 0 {
			rl.UnloadRenderTexture(l.sheet)
		}
	}
	if r.placements != 0 {
		rl.UnloadVertexBuffer(r.placements)
	}
	if r.shader.ID != 0 && r.shader.ID != rl.GetShaderIdDefault() {
		rl.UnloadShader(r.shader)
	}
}

func (r *crowdMeshRenderer) build(g *geometry, look int) error {
	l := &r.looks[look]
	models := [3]rl.Model{g.model, g.weapons[0], g.weapons[1]}
	for slot := range g.weapons {
		if _, ok := g.weaponPose(slot); !ok {
			models[slot+1] = rl.Model{}
		}
	}
	motions := [3]*actorMotion{g.motion, g.weaponMotions[0], g.weaponMotions[1]}
	var surfaces []rl.Vector4
	var indices [2][]uint16
	var mats []rl.Material
	for _, model := range models {
		if model.MeshCount == 0 {
			continue
		}
		src := crowdSources[model.Meshes]
		if src == nil {
			return fmt.Errorf("topología ausente para la apariencia %d", look)
		}
		first := len(surfaces)
		if first+len(src.points) > 1<<16 {
			return fmt.Errorf("demasiados vértices en la apariencia %d", look)
		}
		for _, v := range src.points {
			emit := float32(0)
			mat := model.GetMaterials()[v.material]
			if mat.Params[3] == fullBrightFinish {
				emit = 1
			}
			if mat.Params[0] == float32(rkassets.Opaque) {
				emit += 2
			}
			surfaces = append(surfaces, rl.NewVector4(v.uv[0], v.uv[1], float32(len(mats)+v.material), emit))
		}
		for level, ix := range src.indices {
			for _, i := range ix {
				indices[level] = append(indices[level], uint16(first+i))
			}
		}
		mats = append(mats, model.GetMaterials()...)
	}
	l.cols = int(math.Ceil(math.Sqrt(float64(len(mats)))))
	l.sheet = rl.LoadRenderTexture(int32(l.cols*128), int32(l.cols*128))
	if !rl.IsRenderTextureValid(l.sheet) {
		return fmt.Errorf("no se pudo crear el atlas intermedio")
	}
	rl.BeginTextureMode(l.sheet)
	rl.ClearBackground(rl.White)
	rl.DisableColorBlend()
	for i, m := range mats {
		diff := m.GetMap(rl.MapAlbedo)
		tex := diff.Texture
		dst := rl.NewRectangle(float32(i%l.cols*128), float32((l.cols-1-i/l.cols)*128), 128, 128)
		if tex.ID == 0 {
			rl.DrawRectangleRec(dst, diff.Color)
		} else {
			rl.DrawTexturePro(tex, rl.NewRectangle(0, 0, float32(tex.Width), -float32(tex.Height)), dst, rl.Vector2{}, 0, diff.Color)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableColorBlend()
	rl.EndTextureMode()
	trilinear.apply(&l.sheet.Texture, "")
	g.motion.play.Select("Maul_MoveForward")
	l.period = max(.01, g.motion.play.LastFrameTime())
	poses := make([]crowdPosePoint, 0, len(surfaces)*meshFrames)
	for frame := range meshFrames {
		g.motion.play.Sample(l.period * float64(frame) / meshFrames)
		g.sampleWeapon(0, rl.Vector3{}, 0)
		for slot, model := range models {
			if model.MeshCount == 0 {
				continue
			}
			transform := g.model.Transform
			if slot > 0 {
				bone, ok := g.weaponPose(slot - 1)
				if !ok {
					return fmt.Errorf("anclaje de arma ausente")
				}
				transform = rl.MatrixMultiply(affineMatrix(bone), transform)
			}
			rotation := transform
			rotation.M12, rotation.M13, rotation.M14 = 0, 0, 0
			for _, v := range crowdSources[model.Meshes].points {
				p, n := v.position, v.normal
				if m := motions[slot]; m != nil {
					p, n = m.play.Positions[v.skin], m.play.Normals[v.skin]
				}
				poses = append(poses, crowdPosePoint{rl.Vector3Transform(rl.NewVector3(p[0], p[1], p[2]), transform), rl.Vector3Transform(rl.NewVector3(n[0], n[1], n[2]), rotation)})
			}
		}
		if look%2 == 1 {
			l.fire[frame] = g.armFireZones(rl.Vector3{}, 0)
			if g.armFire.ID != 0 {
				r.fireTexture = g.armFire
			}
		}
	}
	l.vao = rl.LoadVertexArray()
	if l.vao == 0 || !rl.EnableVertexArray(l.vao) {
		return fmt.Errorf("sin VAO para la apariencia %d", look)
	}
	l.surfaces = rl.LoadVertexBuffer(surfaces, false)
	rl.SetVertexAttribute(4, 4, rl.Float, false, 0, 0)
	rl.EnableVertexAttribute(4)
	l.poses = rl.LoadVertexBuffer(poses, false)
	l.stride = int32(len(surfaces) * 24)
	lo, hi := g.bounds.Min, g.bounds.Max
	for _, v := range poses {
		lo = rl.Vector3Min(lo, v.p)
		hi = rl.Vector3Max(hi, v.p)
	}
	for _, zones := range l.fire {
		for _, z := range zones {
			if z.W > 0 {
				lo = rl.Vector3Min(lo, rl.NewVector3(z.X-1.4*z.W, z.Y-z.W, z.Z-1.4*z.W))
				hi = rl.Vector3Max(hi, rl.NewVector3(z.X+1.4*z.W, z.Y+2.2*z.W, z.Z+1.4*z.W))
			}
		}
	}
	l.center = rl.Vector3Lerp(lo, hi, .5)
	l.half = rl.Vector3Add(rl.Vector3Scale(rl.Vector3Subtract(hi, lo), .5), rl.NewVector3(.1, .1, .1))
	for i := range 4 {
		rl.EnableVertexAttribute(uint32(i))
	}
	rl.EnableVertexBuffer(r.placements)
	rl.SetVertexAttribute(5, 4, rl.Float, false, 0, 0)
	rl.EnableVertexAttribute(5)
	rl.SetVertexAttributeDivisor(5, 1)
	for level, ix := range indices {
		l.count[level] = len(ix)
		l.elements[level] = rl.LoadVertexBufferElement(ix, false)
	}
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
	if l.poses == 0 || l.surfaces == 0 || slices.Contains(l.elements[:], 0) {
		return fmt.Errorf("sin memoria para la apariencia %d", look)
	}
	return nil
}

func (r *crowdMeshRenderer) uploadInstances() {
	r.visible = r.visible[:0]
	for i := range r.looks {
		l := &r.looks[i]
		for k, instances := range l.instances {
			l.offset[k] = int32(len(r.visible) * 16)
			r.visible = append(r.visible, instances...)
		}
	}
	rl.UpdateVertexBuffer(r.placements, r.visible, 0)
}

func (r *crowdMeshRenderer) draw(cam rl.Camera3D, seconds float64) {
	if len(r.visible) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.EnableShader(r.shader.ID)
	rl.SetUniformMatrix(r.vp, rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection()))
	rl.ActiveTextureSlot(0)
	rl.DisableBackfaceCulling()
	rl.DisableColorBlend()
	for look := range r.looks {
		l := &r.looks[look]
		if len(l.instances[0])+len(l.instances[1]) == 0 {
			continue
		}
		t := math.Mod(seconds/l.period+float64(look)*.137, 1) * meshFrames
		frame := int(t)
		rl.SetUniform(r.state, []float32{float32(t - float64(frame)), float32(l.cols), float32(look % 2)}, int32(rl.ShaderUniformVec3), 1)
		rl.EnableTexture(l.sheet.Texture.ID)
		rl.EnableVertexArray(l.vao)
		rl.EnableVertexBuffer(l.poses)
		for i, k := range [2]int{frame, (frame + 1) % meshFrames} {
			off := int32(k) * l.stride
			rl.SetVertexAttribute(uint32(2*i), 3, rl.Float, false, 24, off)
			rl.SetVertexAttribute(uint32(2*i+1), 3, rl.Float, false, 24, off+12)
		}
		for level, instances := range l.instances {
			if len(instances) == 0 {
				continue
			}
			rl.EnableVertexBuffer(r.placements)
			rl.SetVertexAttribute(5, 4, rl.Float, false, 0, l.offset[level])
			rl.EnableVertexBufferElement(l.elements[level])
			rl.DrawVertexArrayElementsInstanced(0, int32(l.count[level]), nil, int32(len(instances)))
		}
	}
	rl.EnableColorBlend()
	rl.EnableBackfaceCulling()
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
	rl.DisableTexture()
	rl.DisableShader()
	r.drawFire(cam, seconds)
}

// All wearers of this outfit share the same local arm pose; the GPU
// transforms the four flames using the existing placement buffer.
func (r *crowdMeshRenderer) drawFire(cam rl.Camera3D, seconds float64) {
	if r.fireTexture.ID == 0 {
		return
	}
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	rl.EnableShader(r.fireShader.ID)
	rl.EnableTexture(r.fireTexture.ID)
	rl.EnableVertexArray(r.fireVAO)
	rl.EnableVertexBuffer(r.placements)
	rl.SetUniformMatrix(r.fireVP, rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection()))
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(rl.Vector3Subtract(cam.Target, cam.Position), cam.Up))
	rl.SetUniform(r.fireRight, []float32{right.X, right.Y, right.Z}, int32(rl.ShaderUniformVec3), 1)
	frames := int(r.fireTexture.Height / r.fireTexture.Width)
	for look := 1; look < len(r.looks); look += 2 {
		l := &r.looks[look]
		count := len(l.instances[0]) + len(l.instances[1])
		if count == 0 {
			continue
		}
		t := math.Mod(seconds/l.period+float64(look)*.137, 1) * meshFrames
		k := int(t)
		f := float32(t - float64(k))
		var zones [16]float32
		for i, a := range l.fire[k] {
			b := l.fire[(k+1)%meshFrames][i]
			zones[4*i] = a.X + (b.X-a.X)*f
			zones[4*i+1] = a.Y + (b.Y-a.Y)*f
			zones[4*i+2] = a.Z + (b.Z-a.Z)*f
			zones[4*i+3] = a.W + (b.W-a.W)*f
		}
		rl.SetUniform(r.fireZones, zones[:], int32(rl.ShaderUniformVec4), 4)
		rl.SetUniform(r.fireClock, []float32{float32((int(seconds/.06) + look) % frames), float32(frames)}, int32(rl.ShaderUniformVec2), 1)
		rl.SetVertexAttribute(5, 4, rl.Float, false, 0, l.offset[0])
		rl.DrawVertexArrayInstanced(0, 24, int32(count))
	}
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
	rl.DisableTexture()
	rl.DisableShader()
	rl.EndBlendMode()
	rl.EnableDepthMask()
}
