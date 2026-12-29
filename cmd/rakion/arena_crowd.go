package main

import (
	"cmp"
	"fmt"
	"math"
	"runtime"
	"slices"
	"sync"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// The crowd shares draw representations. Each wave member still has
// its own position, AI, facing, collision, chosen clip and animation clock.
const arenaCrowdTile = 88 // Keep the entire v292 roster within a 4096² atlas.
const arenaCrowdFrames = 4

type cardClip struct {
	name   string
	first  int
	period float64
	// Medium-distance copies share a sampled 3D pose, not a position.
	poses [][]int
	cache []bakedPose
}
type crowdAppearance struct {
	span, center float32
	opaque       bool
	clips        map[string]cardClip
	order        []string
}
type cardFrame struct {
	offsetX, offsetY, span float32
}
type poseBatch struct {
	indices  []int
	id, clip string
	time     float64
	distance float32
	baked    *bakedPose
}
type arenaInstance struct {
	center     rl.Vector3
	span, tile float32
	crop       rl.Vector4
}
type crowdCandidate struct {
	index, cell               int
	center                    rl.Vector3
	depth, distanceSq, pixels float32
	look                      *crowdAppearance
}
type crowdStep struct {
	to   rl.Vector3
	left float32
	clip string
}
type arenaCrowd struct {
	level                               *geometry
	depth                               *rl.Material
	focus                               crowdFocus
	classic                             bool
	looks                               map[string]*crowdAppearance
	order                               []string
	full                                []int
	steps                               []crowdStep
	advanced                            []bool
	inSight                             []bool
	poseBytes                           int
	staging                             []poseVertex
	visible                             int
	shared                              int
	hiddenCards                         int
	instances                           []arenaInstance
	frames                              []cardFrame
	batches                             []poseBatch
	eye                                 rl.Vector3
	crops                               []rl.Vector4
	solid                               []rl.Vector4
	candidates                          []crowdCandidate
	depthBins                           [64][]arenaInstance
	transforms                          []rl.Matrix
	instanceMode                        int32
	sheet                               rl.RenderTexture2D
	columns                             int
	shader                              rl.Shader
	vao, vbo, indices                   uint32
	vp, right, vertical, exposure, grid int32
	sun                                 sunUniforms
}

const arenaCrowdVertex = `#version 330
layout(location=0) in vec4 body;
layout(location=1) in float tile;
layout(location=2) in vec4 crop;
uniform mat4 vp;
uniform vec3 right,vertical;
uniform vec4 exposure; // atlas columns, daylight, cloud cover, indoor fallback
out vec2 uv;
flat out vec3 light;
` + skyVisibilityShader + `
void main() {
    const vec2 corners[4]=vec2[](vec2(0,0),vec2(1,0),vec2(1,1),vec2(0,1));
    vec2 c=mix(crop.xy,crop.zw,corners[gl_VertexID]);
    vec3 center=body.xyz;
    gl_Position=vp*vec4(center+body.w*((c.x-.5)*right+(c.y-.5)*vertical),1);
    int cell=int(tile),columns=int(exposure.x);
    uv=(vec2(cell%columns,cell/columns)+clamp(c,.008,.992))/exposure.x;
    light=vec3(exposure.w);
    if(accessGrid.w>0.) {
        float sky=sampleAccess(center).r;
        float beam=mix(airSun(center,0),airSun(center,1),sunBlend);
        if(doorSun.z>.5) beam*=doorVisibility(center,0,doorSun.xy);
        float outdoor=.47*sky+.53*beam*(1.-.45*exposure.z);
        light=vec3(.34)+outdoor*mix(vec3(.11,.15,.25),vec3(.68),exposure.y);
    }
}`
const arenaCrowdFragment = `#version 330
in vec2 uv;
flat in vec3 light;
uniform sampler2D texture0;
out vec4 pixel;
void main() {
    vec4 c=texture(texture0,uv);
    if (c.a<.26) discard;
    // Filtering against the clear atlas border darkens RGB and alpha
    // together. Restore the edge colour before the opaque cutout pass.
    pixel=vec4(c.rgb*light/max(.45,c.a),1);
}`

// Fit each view separately. The conservative sphere enclosing every wing
// beat is correct for culling, but wastes much of a small atlas tile.
func frameForPose(points [][3]float32, model rl.Matrix, origin, right, vertical rl.Vector3) cardFrame {
	lo, hi := rl.Vector2{X: math.MaxFloat32, Y: math.MaxFloat32}, rl.Vector2{X: -math.MaxFloat32, Y: -math.MaxFloat32}
	for _, p := range points {
		v := rl.Vector3Subtract(rl.Vector3Transform(rl.NewVector3(p[0], p[1], p[2]), model), origin)
		x, y := rl.Vector3DotProduct(right, v), rl.Vector3DotProduct(vertical, v)
		lo.X, lo.Y = min(lo.X, x), min(lo.Y, y)
		hi.X, hi.Y = max(hi.X, x), max(hi.Y, y)
	}
	// Leave at least two transparent texels at each edge for filtering.
	return cardFrame{(lo.X + hi.X) * .5, (lo.Y + hi.Y) * .5, max(.1, max(hi.X-lo.X, hi.Y-lo.Y)*1.06)}
}

func (f cardFrame) center(p, right, vertical rl.Vector3) rl.Vector3 {
	return rl.Vector3Add(p, rl.Vector3Add(rl.Vector3Scale(right, f.offsetX), rl.Vector3Scale(vertical, f.offsetY)))
}

func (b *arenaCrowd) init(s *scene, roster []practiceTarget, maximum int) error {
	b.instanceMode = rl.GetShaderLocation(s.shader, "drawInstances")
	if s.lights == nil || b.instanceMode < 0 || s.shader.GetLocation(rl.ShaderLocVertexInstancetransform) < 0 {
		return fmt.Errorf("no se pudo preparar el dibujo por instancias 3D")
	}
	b.depth = &s.lights.brushDepth
	b.looks = make(map[string]*crowdAppearance)
	total := 0
	for _, t := range roster {
		skin := s.level.waves.skins[t.id]
		e := encounter{motion: skin.motion}
		look := &crowdAppearance{clips: make(map[string]cardClip)}
		look.opaque = solidCreature(skin.model)
		b.looks[t.id] = look
		b.order = append(b.order, t.id)
		play := skin.motion.play
		idle := e.idleClip()
		original := play.Name()
		lo, hi := float32(math.MaxFloat32), float32(-math.MaxFloat32)
		var radial float32
		names := []string{idle, t.foe.move, t.foe.attack}
		for i, name := range names {
			if name == "" || slices.Contains(names[:i], name) {
				continue
			}
			if !play.Select(name) {
				if i != 0 {
					look.clips[name] = look.clips[idle]
					continue
				}
				play.Select(original)
			}
			period := max(.001, play.Duration())
			clip := cardClip{name: play.Name(), first: total, period: period, poses: make([][]int, min(48, max(8, int(math.Ceil(period*20)))))}
			clip.cache = make([]bakedPose, len(clip.poses))
			look.clips[name] = clip
			look.order = append(look.order, name)
			total += arenaCrowdFrames * crowdViews
			// Derive capture bounds from all the poses that will actually
			// be drawn, including a dragon's wings and the event giants.
			for k := range arenaCrowdFrames {
				play.Sample(clip.period * float64(k) / arenaCrowdFrames)
				for _, p := range play.Positions {
					v := rl.Vector3Transform(rl.NewVector3(p[0], p[1], p[2]), skin.model.Transform)
					lo, hi = min(lo, v.Y), max(hi, v.Y)
					radial = max(radial, v.X*v.X+v.Z*v.Z)
				}
			}
		}
		look.center = (hi + lo) * .5
		look.span = 2.05 * float32(math.Sqrt(float64(radial+(hi-lo)*(hi-lo)*.25)))
		play.Select(original)
	}
	b.frames = make([]cardFrame, total)
	b.columns = int(math.Ceil(math.Sqrt(float64(total))))
	size := int32(b.columns * arenaCrowdTile)
	b.sheet = rl.LoadRenderTexture(size, size)
	if !rl.IsRenderTextureValid(b.sheet) {
		return fmt.Errorf("no se pudo crear el atlas de %d píxeles", size)
	}
	rl.SetTextureFilter(b.sheet.Texture, rl.FilterBilinear)
	studio := scene{shader: s.shader, lights: s.lights, smoothModels: s.smoothModels, classicLight: s.classicLight}
	rl.BeginTextureMode(b.sheet)
	rl.ClearBackground(rl.Blank)
	for _, t := range roster {
		look := b.looks[t.id]
		skin := s.level.waves.skins[t.id]
		target := rl.Vector3{Y: look.center}
		original := skin.motion.play.Name()
		for _, name := range look.order {
			clip := look.clips[name]
			skin.motion.play.Select(clip.name)
			for k := range arenaCrowdFrames {
				skin.motion.time = clip.period * float64(k) / arenaCrowdFrames
				skin.motion.sample(skin.model)
				for view := range crowdViews {
					cell := clip.first + view*arenaCrowdFrames + k
					dir := cameraDirection(float64(view)*2*math.Pi/crowdViews, .52)
					right := rl.Vector3Normalize(rl.Vector3CrossProduct(up, dir))
					vertical := rl.Vector3CrossProduct(dir, right)
					frame := frameForPose(skin.motion.play.Positions, skin.model.Transform, target, right, vertical)
					b.frames[cell] = frame
					focus := frame.center(target, right, vertical)
					camera := rl.NewCamera3D(rl.Vector3Add(focus, rl.Vector3Scale(dir, look.span+1)), focus, up, frame.span, rl.CameraOrthographic)
					studio.lighting(camera, nil, rl.Vector3{}, 0, nil, auraOff)
					rl.BeginMode3D(camera)
					rl.Viewport(int32(cell%b.columns)*arenaCrowdTile, int32(cell/b.columns)*arenaCrowdTile, arenaCrowdTile, arenaCrowdTile)
					drawBM(skin.model, rl.Vector3{}, up, 0, rl.Vector3{X: 1, Y: 1, Z: 1}, rl.White)
					rl.EndMode3D()
				}
			}
		}
		skin.motion.play.Select(original)
	}
	rl.EndTextureMode()
	img := rl.LoadImageFromTexture(b.sheet.Texture)
	if img == nil || img.Data == nil {
		return fmt.Errorf("no se pudo leer el atlas de la multitud")
	}
	pixels := rl.LoadImageColors(img)
	b.crops = make([]rl.Vector4, total)
	b.solid = make([]rl.Vector4, total)
	for cell := range b.crops {
		x0, y0 := cell%b.columns*arenaCrowdTile, cell/b.columns*arenaCrowdTile
		xmin, ymin, xmax, ymax := arenaCrowdTile, arenaCrowdTile, 0, 0
		// Largest square wholly inside the silhouette. Inset one texel
		// so bilinear filtering cannot bring in a transparent neighbour.
		var run [arenaCrowdTile + 1]int
		best, endX, endY := 0, 0, 0
		for y := 0; y < arenaCrowdTile; y++ {
			start := (y+y0)*int(img.Width) + x0
			diagonal := 0
			for x, p := range pixels[start : start+arenaCrowdTile] {
				above := run[x+1]
				run[x+1] = 0
				if p.A >= 128 {
					run[x+1] = 1 + min(above, diagonal, run[x])
					if run[x+1] > best {
						best, endX, endY = run[x+1], x+1, y+1
					}
				}
				diagonal = above
				if p.A >= 32 {
					xmin, ymin, xmax, ymax = min(xmin, x), min(ymin, y), max(xmax, x+1), max(ymax, y+1)
				}
			}
		}
		b.crops[cell] = rl.NewVector4(float32(max(0, xmin-1))/arenaCrowdTile, float32(max(0, ymin-1))/arenaCrowdTile, float32(min(arenaCrowdTile, xmax+1))/arenaCrowdTile, float32(min(arenaCrowdTile, ymax+1))/arenaCrowdTile)
		if best > 2 {
			b.solid[cell] = rl.NewVector4(float32(endX-best+1)/arenaCrowdTile, float32(endY-best+1)/arenaCrowdTile, float32(endX-1)/arenaCrowdTile, float32(endY-1)/arenaCrowdTile)
		}
	}
	rl.UnloadImageColors(pixels)
	rl.UnloadImage(img)
	b.shader = rl.LoadShaderFromMemory(arenaCrowdVertex, arenaCrowdFragment)
	loc := func(name string) int32 { return rl.GetShaderLocation(b.shader, name) }
	b.vp, b.right, b.vertical, b.exposure, b.grid = loc("vp"), loc("right"), loc("vertical"), loc("exposure"), loc("accessGrid")
	if b.vp < 0 {
		return fmt.Errorf("no se pudo compilar el sombreador de la población")
	}
	b.sun = findSunUniforms(b.shader)
	rl.EnableShader(b.shader.ID)
	for name, unit := range map[string]int32{"accessMap": skyAccessUnit, "sceneryDepth": sceneryDepthUnit, "doorDepth": doorDepthUnit} {
		rl.SetUniform(loc(name), []int32{unit}, int32(rl.ShaderUniformSampler2d), 1)
	}
	rl.DisableShader()
	b.steps = make([]crowdStep, maximum)
	b.advanced = make([]bool, maximum)
	b.inSight = make([]bool, maximum)
	b.instances = make([]arenaInstance, maximum)
	b.vao = rl.LoadVertexArray()
	if b.vao == 0 || !rl.EnableVertexArray(b.vao) {
		return fmt.Errorf("sin VAO para la población")
	}
	b.vbo = rl.LoadVertexBuffer(b.instances, true)
	rl.SetVertexAttribute(0, 4, rl.Float, false, 36, 0)
	rl.SetVertexAttribute(1, 1, rl.Float, false, 36, 16)
	rl.SetVertexAttribute(2, 4, rl.Float, false, 36, 20)
	for i := range uint32(3) {
		rl.EnableVertexAttribute(i)
		rl.SetVertexAttributeDivisor(i, 1)
	}
	b.indices = rl.LoadVertexBufferElement([]uint16{0, 1, 2, 0, 2, 3}, false)
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
	if b.vbo == 0 || b.indices == 0 {
		return fmt.Errorf("sin memoria para %d actores", maximum)
	}
	return nil
}

// For distant pursuit, amortize the wall/foot probes over one short,
// collision-checked step. Move every frame; entering combat range immediately
// returns to the normal per-frame decision. Never cache an attack or a fall.
func (b *arenaCrowd) stepFoe(s *scene, c *stageCreature, i int, dt float32, visible bool) string {
	if c.attackWindup > 0 || visible || rl.Vector3DistanceSqr(c.pos, s.pos) < 9*9 {
		b.steps[i] = crowdStep{}
		return s.advanceFoe(&c.encounter, &s.level.duel, dt, visible)
	}
	return b.pursue(s, c, i, dt)
}

func (b *arenaCrowd) pursue(s *scene, c *stageCreature, i int, dt float32) string {
	p := &b.steps[i]
	if p.left > 0 {
		used := min(p.left, dt)
		c.pos = rl.Vector3Lerp(c.pos, p.to, used/p.left)
		p.left -= used
		dt -= used
		if dt < .00001 {
			return p.clip
		}
	}
	old := c.pos
	// Distribute the first renewals as well as subsequent navigation work.
	period := float32(.19) + float32(i%17)*.003
	if p.clip == "" {
		period = max(dt, period*float32(1+i%11)/11)
	}
	clip := c.stepEnemy(s, s.pos, false, period, nil, nil)
	if c.dropRemaining > 0 {
		*p = crowdStep{}
		return clip
	}
	*p = crowdStep{to: c.pos, left: period - dt, clip: clip}
	c.pos = rl.Vector3Lerp(old, p.to, dt/period)
	return clip
}

// The mixed arena has a stationary player and static collision geometry.
// Pursuit reads that snapshot and writes exclusively to the creature's own
// slot. Attacks, cast impacts, hit reactions and other shared state remain
// on the game thread, after all navigation jobs have joined.
func (b *arenaCrowd) advanceIndependent(s *scene, enemies []stageCreature, dt float32) {
	workers := min(8, runtime.GOMAXPROCS(0), (len(enemies)+127)/128)
	var wg sync.WaitGroup
	for k := 0; k < workers; k++ {
		lo, hi := k*len(enemies)/workers, (k+1)*len(enemies)/workers
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := lo; i < hi; i++ {
				c := &enemies[i]
				b.inSight[i] = c.canTarget(s.level, s.pos)
				if c.enemyHP <= 0 || c.attackWindup > 0 || c.heldLeft > 0 || c.dropRemaining > 0 || c.stunLeft > 0 || c.knockedDown || c.reactionClip != "" {
					continue
				}
				if !c.dummy {
					if rl.Vector3DistanceSqr(c.pos, s.pos) < 9*9 {
						continue
					}
					clip := b.pursue(s, c, i, dt)
					if c.clip != clip {
						c.clip, c.time = clip, 0
					}
				}
				c.time += float64(dt)
				c.bodyClip, c.bodyTime = c.clip, c.time
				b.advanced[i] = true
			}
		}()
	}
	wg.Wait()
}

func (b *arenaCrowd) releasePoses() {
	for _, look := range b.looks {
		for _, name := range look.order {
			clip := look.clips[name]
			for i := range clip.cache {
				clip.cache[i].close()
			}
		}
	}
	b.poseBytes = 0
	b.staging = nil
}

func (b *arenaCrowd) close() {
	b.releasePoses()
	b.focus.close()
	if b.indices != 0 {
		rl.UnloadVertexBuffer(b.indices)
	}
	if b.vbo != 0 {
		rl.UnloadVertexBuffer(b.vbo)
	}
	if b.vao != 0 {
		rl.UnloadVertexArray(b.vao)
	}
	if b.shader.ID != 0 && b.shader.ID != rl.GetShaderIdDefault() {
		rl.UnloadShader(b.shader)
	}
	if b.sheet.ID != 0 {
		rl.UnloadRenderTexture(b.sheet)
	}
}

func (b *arenaCrowd) draw(enemies []stageCreature, cam rl.Camera3D, reliefRange float32) {
	forward := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(forward, up))
	vertical := rl.Vector3CrossProduct(right, forward)
	h := float32(math.Tan(float64(cam.Fovy) * math.Pi / 360))
	w := h * float32(rl.GetScreenWidth()) / float32(rl.GetScreenHeight())
	focal := float32(rl.GetScreenHeight()) / (2 * h)
	b.instances = b.instances[:0]
	b.candidates = b.candidates[:0]
	b.full = b.full[:0]
	for i := range b.depthBins {
		b.depthBins[i] = b.depthBins[i][:0]
	}
	// In a dense group, favour the foreground figure in each region
	// of the screen instead of uploading hundreds of overlapping skeletons.
	const cols, rows = 12, 8
	var nearest [cols * rows]float32
	var front [cols * rows / 4]float32
	var meshActor [cols * rows / 4]int
	var poseActor [cols * rows]int
	for i := range nearest {
		nearest[i] = math.MaxFloat32
	}
	for i := range front {
		front[i] = math.MaxFloat32
	}
	b.visible, b.shared = 0, 0
	for _, l := range b.looks {
		for _, clip := range l.clips {
			for p := range clip.poses {
				clip.poses[p] = clip.poses[p][:0]
			}
		}
	}
	for i := range enemies {
		c := &enemies[i]
		look := b.looks[c.class]
		center := rl.Vector3Add(c.pos, rl.Vector3{Y: look.center})
		delta := rl.Vector3Subtract(center, cam.Position)
		z := rl.Vector3DotProduct(delta, forward)
		r := look.span * .5
		if z+r <= 0 || abs32(rl.Vector3DotProduct(delta, right)) > (z+r)*w+r || abs32(rl.Vector3DotProduct(delta, vertical)) > (z+r)*h+r {
			continue
		}
		sx, sy := rl.Vector3DotProduct(delta, right), rl.Vector3DotProduct(delta, vertical)
		x := max(0, min(cols-1, int((1+sx/(max(.01, z)*w))*cols*.5)))
		y := max(0, min(rows-1, int((1+sy/(max(.01, z)*h))*rows*.5)))
		pixels := look.span * focal / max(.1, z-r)
		d := rl.Vector3LengthSqr(delta)
		cell := y*cols + x
		b.candidates = append(b.candidates, crowdCandidate{i, cell, center, z, d, pixels, look})
		if d < nearest[cell] {
			nearest[cell], poseActor[cell] = d, i
		}
		fcell := y/2*(cols/2) + x/2
		if d < front[fcell] {
			front[fcell], meshActor[fcell] = d, i
		}
	}
	b.visible = len(b.candidates)
	for _, v := range b.candidates {
		i, look, center := v.index, v.look, v.center
		c := &enemies[i]
		clip, ok := look.clips[c.clip]
		fcell := v.cell/cols/2*(cols/2) + (v.cell%cols)/2
		if c.enemyHP <= 0 || !ok || i == meshActor[fcell] && (v.pixels > 340 || v.distanceSq < max(12*12, reliefRange)) {
			b.full = append(b.full, i)
			continue
		}
		if v.pixels > arenaCrowdTile*1.35 && i == poseActor[v.cell] {
			p := int(c.time*float64(len(clip.poses))/clip.period) % len(clip.poses)
			clip.poses[p] = append(clip.poses[p], i)
			b.shared++
			continue
		}
		angle := math.Atan2(float64(cam.Position.X-center.X), float64(cam.Position.Z-center.Z)) - float64(c.facing)*math.Pi/180
		view := int(math.Floor(angle*(crowdViews/(2*math.Pi))+.5)) & (crowdViews - 1)
		phase := int(c.time*arenaCrowdFrames/clip.period) % arenaCrowdFrames
		cell := clip.first + view*arenaCrowdFrames + phase
		bin := min(len(b.depthBins)-1, max(0, int(v.depth*.5)))
		frame := b.frames[cell]
		b.depthBins[bin] = append(b.depthBins[bin], arenaInstance{frame.center(center, right, vertical), frame.span, float32(cell), b.crops[cell]})
	}
	// The full meshes are the front row. Give depth testing the closest
	// ones first and leave the shared, smaller poses until after them.
	b.eye = cam.Position
	b.sortFront(enemies, b.full)
	b.hiddenCards = 0
	if cam.Projection == rl.CameraPerspective && cam.Up == up && b.visible > 1024 && (b.shared > 0 || len(b.depthBins[0]) > 0) {
		b.collectUncovered(cam.Position, forward, right, vertical, rl.GetMatrixProjection())
	} else {
		for _, bin := range b.depthBins {
			b.instances = append(b.instances, bin...)
		}
	}
	b.frontDepth(enemies, reliefRange)
	if len(b.instances) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.UpdateVertexBuffer(b.vbo, b.instances, 0)
	grid := b.level.sunShadow.grid
	day, cover, base := float32(1), float32(0), float32(1)
	if b.classic {
		grid.W = 0
	} else {
		if b.level.outdoors {
			day = min(1, max(0, (skySun(b.level.skySeconds).Y+.16)/.36))
			cover = skyCloudCover(b.level.skySeconds)
		} else if len(b.level.ceiling.panels) > 0 {
			base = .68
		}
		if grid.W > 0 {
			b.sun.set(b.shader, &b.level.sunShadow, b.level.skySeconds)
		}
	}
	rl.EnableShader(b.shader.ID)
	rl.SetUniform(b.grid, []float32{grid.X, grid.Y, grid.Z, grid.W}, int32(rl.ShaderUniformVec4), 1)
	rl.SetUniform(b.exposure, []float32{float32(b.columns), day, cover, base}, int32(rl.ShaderUniformVec4), 1)
	rl.SetUniform(b.right, []float32{right.X, right.Y, right.Z}, int32(rl.ShaderUniformVec3), 1)
	rl.SetUniform(b.vertical, []float32{vertical.X, vertical.Y, vertical.Z}, int32(rl.ShaderUniformVec3), 1)
	rl.SetUniformMatrix(b.vp, rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection()))
	rl.ActiveTextureSlot(0)
	rl.EnableTexture(b.sheet.Texture.ID)
	rl.EnableVertexArray(b.vao)
	rl.DisableColorBlend()
	rl.DrawVertexArrayElementsInstanced(0, 6, nil, int32(len(b.instances)))
	rl.EnableColorBlend()
	rl.DisableVertexArray()
	rl.DisableTexture()
	rl.DisableShader()
}

// A single cutout (e.g. hair) shouldn't disable early depth rejection
// on the rest of a crowd model. Keep armour on the fighter shader, which
// still samples the surface detail, raised plates and garment coverage.
func (l *sceneLights) crowdMaterials(model rl.Model) {
	mats := model.GetMaterials()
	for i := range mats {
		mat := &mats[i]
		if mat.Params[3] < 0 || !opaqueBrush(*mat) {
			continue
		}
		switch mat.Shader.ID {
		case l.creatures.shader.ID:
			if l.solidSkins.shader.ID != 0 {
				l.solidSkins.assign(mat)
			}
		case l.shader.ID:
			if l.fighter.shader.ID != 0 && l.fighter.instances >= 0 {
				l.fighter.assign(mat)
			}
		}
	}
}

// Only opaque, undisplaced creature skins can share the plain depth
// material. Hair, wings, additive details and raised plates need the
// coverage or vertex offsets from their own shader.
func solidCreature(model rl.Model) bool {
	mats := model.GetMaterials()
	for _, id := range meshMaterialIDs(model) {
		mat := mats[id]
		if mat.Params[3] != 0 && mat.Params[3] != fullBrightFinish || !opaqueBrush(mat) {
			return false
		}
	}
	return model.MeshCount > 0
}

// When the camera enters the crowd, a few overlapping bodies can cover
// the entire image many times. Get their nearest depth before drawing the
// cards and the lit meshes. DrawModelEx must do the same axis/angle math
// in both passes. A slightly different rotation leaves pinholes at zoom.
func (b *arenaCrowd) frontDepth(enemies []stageCreature, reliefRange float32) {
	if b.depth == nil {
		return
	}
	masked := false
	for _, i := range b.full {
		c := &enemies[i]
		d2 := rl.Vector3DistanceSqr(b.eye, rl.Vector3Add(c.pos, up))
		if d2 > 5.5*5.5 {
			break // sorted by distance from the eye
		}
		if !b.looks[c.class].opaque || c.enemyHP <= 0 || c.heldLeft > 0 || c.tint.A != 255 {
			continue
		}
		skin := b.level.waves.skins[c.class]
		a := skin.motion
		if !a.play.Select(c.clip) {
			continue
		}
		a.time = c.time
		a.sample(skin.model)
		model := reliefDrawView(skin.model, d2 > reliefRange)
		if !masked {
			rl.ColorMask(false, false, false, false)
			masked = true
		}
		meshes, mats := model.GetMeshes(), model.GetMaterials()
		var materialID int32
		group := model
		group.MeshCount, group.MaterialCount = 1, 1
		group.MeshMaterial, group.Materials = &materialID, b.depth
		for j, id := range meshMaterialIDs(model) {
			group.Meshes = &meshes[j]
			twoSided := mats[id].Params[1] == 1
			if twoSided {
				rl.DisableBackfaceCulling()
			}
			rl.DrawModelEx(group, c.pos, up, c.facing, rl.NewVector3(1, 1, 1), rl.White)
			if twoSided {
				rl.EnableBackfaceCulling()
			}
		}
	}
	if masked {
		rl.ColorMask(true, true, true, true)
	}
}

// Submit nearer poses first. Depth testing then skips fragments of
// creatures behind the front row even when their animation differs.
func (b *arenaCrowd) sortFront(enemies []stageCreature, indices []int) float32 {
	distance := func(i int) float32 { return rl.Vector3DistanceSqr(b.eye, rl.Vector3Add(enemies[i].pos, up)) }
	slices.SortStableFunc(indices, func(i, j int) int { return cmp.Compare(distance(i), distance(j)) })
	if len(indices) == 0 {
		return 0
	}
	return distance(indices[0])
}

func (b *arenaCrowd) groupPoses(enemies []stageCreature) {
	b.batches = b.batches[:0]
	for _, id := range b.order {
		look := b.looks[id]
		for _, name := range look.order {
			clip := look.clips[name]
			for phase, indices := range clip.poses {
				if len(indices) == 0 {
					continue
				}
				dist := b.sortFront(enemies, indices)
				time := clip.period * float64(phase) / float64(len(clip.poses))
				b.batches = append(b.batches, poseBatch{indices, id, clip.name, time, dist, &clip.cache[phase]})
			}
		}
	}
	slices.SortStableFunc(b.batches, func(a, b poseBatch) int { return cmp.Compare(a.distance, b.distance) })
}

func (b *arenaCrowd) drawShared(m *waveRun, lights *sceneLights) {
	if b.shared == 0 {
		return
	}
	if lights.materialMode == 2 {
		lights.applyMaterialMode(1)
	}
	var mode int32
	setMode := func(value int32) {
		if mode == value {
			return
		}
		mode = value
		rl.EnableShader(lights.shader.ID)
		rl.SetUniform(b.instanceMode, []int32{value}, int32(rl.ShaderUniformInt), 1)
		for _, p := range [...]*lightingVariant{&lights.creatures, &lights.solidSkins, &lights.fighter} {
			if p.shader.ID != 0 && p.instances >= 0 {
				rl.EnableShader(p.shader.ID)
				rl.SetUniform(p.instances, []int32{value}, int32(rl.ShaderUniformInt), 1)
			}
		}
		rl.DisableShader()
	}
	defer setMode(0)
	b.groupPoses(m.enemies)
	for _, batch := range b.batches {
		skin := m.skins[batch.id]
		indices := batch.indices
		model := b.poseModel(batch, skin)
		if len(indices) == 1 {
			// A lone pose uses the existing model buffers directly.
			// No instance transform buffer is needed for its meshes.
			setMode(0)
			c := &m.enemies[indices[0]]
			drawBM(model, c.pos, up, c.facing, rl.NewVector3(1, 1, 1), rl.White)
			continue
		}
		setMode(1)
		b.transforms = b.transforms[:0]
		for _, i := range indices {
			c := &m.enemies[i]
			b.transforms = append(b.transforms, placedModel(skin.model.Transform, c.pos, c.facing))
		}
		mats, ids := model.GetMaterials(), meshMaterialIDs(model)
		for _, blend := range [...]bool{false, true} {
			for i, mesh := range model.GetMeshes() {
				mat := mats[ids[i]]
				if rkassets.AlphaMode(mat.Params[0]).Blended() != blend {
					continue
				}
				withBMState(mat, func() { rl.DrawMeshInstanced(mesh, mat, b.transforms, len(indices)) })
			}
		}
	}
}
