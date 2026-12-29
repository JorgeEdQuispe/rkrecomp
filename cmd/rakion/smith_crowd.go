package main

import (
	"errors"
	"fmt"
	"image"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Each appearance occupies eight views of four poses. The
// colour, cutouts, weapon and Chaos fire are baked from the local models.
// One instance record, rather than a skeleton and a set of material maps,
// is sufficient for a distant character.
const crowdTile = 112
const crowdViews = 8
const crowdSpan = 4.4 // world-space width and height of an atlas cell
const crowdCenter = 1.28
const crowdSpacing = 2.9

const crowdVertex = `#version 330
layout(location=0) in vec4 anchor; // ground XZ, billboard right XZ
layout(location=1) in vec4 bounds;
layout(location=2) in vec3 animation; // first cell, phase, playback rate
uniform mat4 vp;
uniform vec2 atlas; // columns and animation clock
out vec2 uv;
void main() {
    const vec2 corners[6] = vec2[](vec2(0,0),vec2(1,0),vec2(1,1),vec2(0,0),vec2(1,1),vec2(0,1));
    vec2 corner = mix(bounds.xy,bounds.zw,corners[gl_VertexID]);
    float cell = animation.x+mod(floor(atlas.y*animation.z+animation.y),4.0);
    uv = (vec2(mod(cell,atlas.x),floor(cell/atlas.x)) + clamp(corner,0.0053,0.9947))/atlas.x;
    vec2 ground = anchor.xy+(corner.x-0.5)*4.4*anchor.zw;
    gl_Position = vp*vec4(ground.x,1.28+(corner.y-0.5)*4.4,ground.y,1.0);
}`

const crowdFragment = `#version 330
in vec2 uv;
uniform sampler2D texture0;
out vec4 pixel;
void main(){
    vec4 c=texture(texture0,uv);
    if(c.a<0.16) discard;
    pixel=vec4(c.rgb,1.0);
}`

type crowdBatch struct {
	people    []crowdPerson
	columns   int
	sheet     rl.RenderTexture2D
	shader    rl.Shader
	vao, vbo  uint32
	vp, atlas int32
	crops     []rl.Vector4
	visible   []crowdInstance
	camera    rl.Camera3D
	aspect    float32
	near      []int
	meshes    crowdMeshRenderer
	tiers     []uint8
	height    int
}

type crowdPerson struct {
	x, z, heading      float32
	forwardX, forwardZ float32
	look               int
}

type crowdInstance struct {
	anchor, bounds rl.Vector4
	animation      rl.Vector3
}

func (b *crowdBatch) close() {
	b.meshes.close()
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

func (b *crowdBatch) init(count, looks int) error {
	if err := b.meshes.init(count, looks); err != nil {
		return err
	}
	b.tiers = make([]uint8, count)
	b.columns = int(math.Ceil(math.Sqrt(float64(looks * crowdViews * 4))))
	size := int32(b.columns * crowdTile)
	b.sheet = rl.LoadRenderTexture(size, size)
	if !rl.IsRenderTextureValid(b.sheet) {
		return errors.New("no se pudo crear el atlas de multitud")
	}
	b.shader = rl.LoadShaderFromMemory(crowdVertex, crowdFragment)
	b.vp = rl.GetShaderLocation(b.shader, "vp")
	if b.vp < 0 {
		return errors.New("no se pudo compilar el sombreador de multitud")
	}
	b.atlas = rl.GetShaderLocation(b.shader, "atlas")
	b.people = make([]crowdPerson, count)
	side := int(math.Ceil(math.Sqrt(float64(count))))
	for i := range b.people {
		// Include every appearance before repeating it, alternating forms.
		seed := uint32(i+1) * 2654435761
		x := float32(i%side) - float32(side-1)*.5
		z := float32(i/side) - float32(side-1)*.5
		heading := float32(seed%628) * .01
		sin, cos := math.Sincos(float64(heading))
		b.people[i] = crowdPerson{x*crowdSpacing + float32(seed%61)*.008, z * crowdSpacing, heading, float32(sin), float32(cos), i % looks}
	}
	b.vao = rl.LoadVertexArray()
	if b.vao == 0 || !rl.EnableVertexArray(b.vao) {
		return errors.New("sin matrices de vértices para la multitud")
	}
	b.visible = make([]crowdInstance, count)
	b.vbo = rl.LoadVertexBuffer(b.visible, true)
	if b.vbo == 0 {
		rl.DisableVertexArray()
		return errors.New("sin memoria para instancias")
	}
	for i, size := range []int32{4, 4, 3} {
		rl.SetVertexAttribute(uint32(i), size, rl.Float, false, 44, int32(i*16))
		rl.EnableVertexAttribute(uint32(i))
		rl.SetVertexAttributeDivisor(uint32(i), 1)
	}
	rl.DisableVertexArray()
	rl.DisableVertexBuffer()
	rl.BeginTextureMode(b.sheet)
	rl.ClearBackground(rl.Blank)
	rl.EndTextureMode()
	return nil
}

func (b *crowdBatch) bake(s *scene, g *geometry, look int) {
	mode := auraOff
	if look%2 == 1 {
		mode = auraTransformed
	}
	m := g.motion
	m.play.Select("Maul_MoveForward")
	target := rl.NewVector3(0, crowdCenter, 0)
	rl.BeginTextureMode(b.sheet)
	for frame := 0; frame < 4; frame++ {
		m.time = m.play.LastFrameTime() * float64(frame) / 4
		m.sample(g.model)
		g.sampleWeapon(0, rl.Vector3{}, 0)
		for view := 0; view < crowdViews; view++ {
			cell := (look*crowdViews+view)*4 + frame
			camera := rl.NewCamera3D(rl.Vector3Add(target, rl.Vector3Scale(cameraDirection(float64(view)*2*math.Pi/crowdViews, .14), 8)), target, up, crowdSpan, rl.CameraOrthographic)
			s.lighting(camera, g, rl.Vector3{}, 0, nil, mode)
			rl.BeginMode3D(camera)
			rl.Viewport(int32(cell%b.columns*crowdTile), int32(cell/b.columns*crowdTile), crowdTile, crowdTile)
			if mode == auraTransformed {
				s.lights.drawChaosActor(g, rl.Vector3{}, 0, m.time, camera, mode)
			} else {
				g.drawActor(rl.Vector3{}, 0)
			}
			rl.EndMode3D()
		}
	}
	rl.EndTextureMode()
}

// Union the four animated silhouettes per view. Keep one bilinear texel
// of padding, including semi-transparent flames, at each cropped edge.
func (b *crowdBatch) measureSilhouettes(looks int) error {
	img := rl.LoadImageFromTexture(b.sheet.Texture)
	if img == nil || img.Data == nil {
		return errors.New("no se pudo leer el atlas de la multitud")
	}
	defer rl.UnloadImage(img)
	pixels := rl.LoadImageColors(img)
	defer rl.UnloadImageColors(pixels)
	if len(pixels) != int(img.Width)*int(img.Height) {
		return errors.New("atlas de multitud incompleto")
	}
	b.crops = make([]rl.Vector4, looks*crowdViews)
	for view := range b.crops {
		var bounds image.Rectangle
		for phase := 0; phase < 4; phase++ {
			cell := view*4 + phase
			x0, y0 := cell%b.columns*crowdTile, cell/b.columns*crowdTile
			for y := 0; y < crowdTile; y++ {
				row := (y0+y)*int(img.Width) + x0
				for x, c := range pixels[row : row+crowdTile] {
					if c.A >= 40 {
						bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
		}
		bounds = bounds.Inset(-1).Intersect(image.Rect(0, 0, crowdTile, crowdTile))
		b.crops[view] = rl.NewVector4(float32(bounds.Min.X)/crowdTile, float32(bounds.Min.Y)/crowdTile, float32(bounds.Max.X)/crowdTile, float32(bounds.Max.Y)/crowdTile)
	}
	return nil
}

func (b *crowdBatch) prepareView(cam rl.Camera3D) {
	height := max(1, rl.GetRenderHeight())
	aspect := float32(rl.GetRenderWidth()) / float32(height)
	if cam == b.camera && aspect == b.aspect && b.height == height {
		return
	}
	b.camera, b.aspect, b.height = cam, aspect, height
	b.near = b.near[:0]
	b.visible = b.visible[:0]
	for i := range b.meshes.looks {
		for k := range 2 {
			b.meshes.looks[i].instances[k] = b.meshes.looks[i].instances[k][:0]
		}
	}
	forward := rl.Vector3Normalize(rl.Vector3Subtract(cam.Target, cam.Position))
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(forward, up))
	vertical := rl.Vector3CrossProduct(right, forward)
	h := float32(math.Tan(float64(cam.Fovy) * math.Pi / 360))
	w := h * aspect
	focal := float32(height) / (2 * h)
	const sphere = crowdSpan * .71 // encloses the entire untrimmed quad
	padX := sphere * float32(math.Sqrt(float64(1+w*w)))
	padY := sphere * float32(math.Sqrt(float64(1+h*h)))
	for j := range b.people {
		i := j
		if forward.Z < 0 {
			i = len(b.people) - 1 - j
		}
		p := b.people[i]
		v := rl.NewVector3(p.x-cam.Position.X, crowdCenter-cam.Position.Y, p.z-cam.Position.Z)
		d := rl.Vector3DotProduct(v, forward)
		if d < -sphere || abs32(rl.Vector3DotProduct(v, right)) > d*w+padX || abs32(rl.Vector3DotProduct(v, vertical)) > d*h+padY {
			continue
		}
		// Use output pixels, not the dynamic render-target size: lowering
		// resolution must never turn a screen-filling neighbour into a card.
		span := crowdSpan * focal / max(.1, d-sphere)
		if span >= crowdTile*.90 {
			// Unlike a card, a close suit can clip the screen even if its
			// feet or centre are outside. Test the animated body, hammer
			// and flame bounds, in the character's own orientation.
			l := &b.meshes.looks[p.look]
			c := l.center
			center := rl.NewVector3(p.x+p.forwardZ*c.X+p.forwardX*c.Z-cam.Position.X, c.Y-cam.Position.Y, p.z-p.forwardX*c.X+p.forwardZ*c.Z-cam.Position.Z)
			extent := func(n rl.Vector3) float32 {
				return l.half.X*abs32(n.X*p.forwardZ-n.Z*p.forwardX) + l.half.Y*abs32(n.Y) + l.half.Z*abs32(n.X*p.forwardX+n.Z*p.forwardZ)
			}
			depth := rl.Vector3DotProduct(center, forward)
			r := extent(forward)
			if depth+r <= 0 || abs32(rl.Vector3DotProduct(center, right)) > (depth+r)*w+extent(right) || abs32(rl.Vector3DotProduct(center, vertical)) > (depth+r)*h+extent(vertical) {
				continue
			}
			span = crowdSpan * focal / max(.1, depth-r)
		}
		tier := crowdDistanceTier(span, b.tiers[i])
		b.tiers[i] = tier
		if tier == 1 {
			b.near = append(b.near, i)
			continue
		}
		if tier == 2 || tier == 3 {
			l := &b.meshes.looks[p.look]
			l.instances[tier-2] = append(l.instances[tier-2], rl.NewVector4(p.x, p.z, p.forwardX, p.forwardZ))
			continue
		}
		// Eight baked directions; only recompute when the camera moves.
		front := -v.X*p.forwardX - v.Z*p.forwardZ
		side := -v.X*p.forwardZ + v.Z*p.forwardX
		view := p.look*crowdViews + (int(math.Floor(math.Atan2(float64(side), float64(front))*(crowdViews/(2*math.Pi))+.5)) & (crowdViews - 1))
		length := max(.001, float32(math.Sqrt(float64(v.X*v.X+v.Z*v.Z))))
		b.visible = append(b.visible, crowdInstance{rl.NewVector4(p.x, p.z, -v.Z/length, v.X/length), b.crops[view], rl.NewVector3(float32(view*4), float32(p.look)*(.137*4), float32(4/b.meshes.looks[p.look].period))})
	}
	rl.UpdateVertexBuffer(b.vbo, b.visible, 0)
	b.meshes.uploadInstances()
}

// The sprite occupies only part of its capture cell. Don't magnify
// even the full cell. A small dead band keeps armour stable during zooms.
func crowdDistanceTier(span float32, previous uint8) uint8 {
	for i, limit := range [...]float32{900, 275, crowdTile} {
		tier := uint8(i + 1)
		if previous > 0 && previous <= tier {
			limit *= .91
		}
		if span >= limit {
			return tier
		}
	}
	return 4
}

func (b *crowdBatch) draw(cam rl.Camera3D, seconds float32) {
	rl.DrawRenderBatchActive()
	rl.EnableShader(b.shader.ID)
	rl.SetUniformMatrix(b.vp, rl.MatrixMultiply(rl.GetMatrixModelview(), rl.GetMatrixProjection()))
	rl.SetUniform(b.atlas, []float32{float32(b.columns), seconds}, int32(rl.ShaderUniformVec2), 1)
	rl.ActiveTextureSlot(0)
	rl.EnableTexture(b.sheet.Texture.ID)
	rl.EnableVertexArray(b.vao)
	rl.DisableColorBlend() // survivors of the cutout shader are opaque
	rl.DrawVertexArrayInstanced(0, 6, int32(len(b.visible)))
	rl.EnableColorBlend()
	rl.DisableVertexArray()
	rl.DisableTexture()
	rl.DisableShader()
	b.meshes.draw(cam, float64(seconds))
}

func runSmithCrowd(dir string, count, measure int, root string, settings displaySettings) error {
	pack := filepath.Join(dir, "ModelsSV.xfs")
	if _, err := os.Stat(pack); err != nil {
		return err
	}
	if err := openClientWindow(1080, 660, rl.FlagWindowResizable, "Rakion · Multitud de herreros v292"); err != nil {
		return err
	}
	defer rl.CloseWindow()
	if measure == 0 {
		settings.applyWindowMode()
	}
	localTextures = textureLibrary{root: root, enabled: settings.CustomTextures, filter: settings.TextureFilter}
	sh := rl.LoadShaderFromMemory(vertexShader, fragmentShader)
	defer rl.UnloadShader(sh)
	s := scene{shader: sh, lights: newSceneLights(sh), smoothModels: settings.SmoothModels, classicLight: settings.ClassicLight, actor: &geometry{actorPack: pack}}
	if s.lights == nil {
		return errors.New("sin sombreador de materiales")
	}
	defer s.lights.close()
	s.lights.setEnhancedMaterials(settings.EnhancedMaterials && !s.classicLight, settings.PlateDisplacement)
	if err := s.loadWardrobe(); err != nil {
		return err
	}
	sets := costumeSets(&classes[4], s.wardrobe)
	if len(sets) == 0 {
		return errors.New("sin conjuntos del herrero")
	}
	// Only prepare appearances actually present. Retain one model per
	// distinct outfit/form, not per instance: crossing the crowd never
	// parses an XFS, tessellates a plate or uploads a new texture.
	looks := min(count, len(sets)*2)
	sets = sets[:(looks+1)/2]
	models := make([]*geometry, len(sets))
	defer func() {
		for _, g := range models {
			g.unload()
		}
	}()
	var batch crowdBatch
	defer batch.close()
	if err := batch.init(count, looks); err != nil {
		return err
	}
	crowdSources = make(map[*rl.Mesh]*crowdTopology)
	defer func() { crowdSources = nil }()
	load := func(set costumeSet) (*geometry, error) {
		g, err := loadGeometry(pack, set.body, false, "", set.pieces)
		if err != nil {
			return nil, err
		}
		g.applyShader(sh)
		g.equip(0)
		g.setTextureFilter(settings.TextureFilter)
		return g, nil
	}
	for i, set := range sets {
		if rl.WindowShouldClose() {
			return nil
		}
		rl.BeginDrawing()
		rl.ClearBackground(slate)
		rl.DrawText(fmt.Sprintf("Preparando %s (%d/%d)", set.name, i+1, len(sets)), 24, 28, 24, rl.White)
		rl.EndDrawing()
		g, err := load(set)
		if err != nil {
			return err
		}
		models[i] = g
		if g.motion == nil {
			return fmt.Errorf("%s sin animación", set.name)
		}
		batch.bake(&s, g, 2*i)
		if err = batch.meshes.build(g, 2*i); err != nil {
			return err
		}
		if 2*i+1 < looks {
			if err = g.prepareChaos(sh); err != nil {
				return err
			}
			batch.bake(&s, g.chaosForm, 2*i+1)
			if err = batch.meshes.build(g.chaosForm, 2*i+1); err != nil {
				return err
			}
		}
		clear(crowdSources)
	}
	rl.SetTextureFilter(batch.sheet.Texture, rl.FilterBilinear)
	if err := batch.measureSilhouettes(looks); err != nil {
		return err
	}
	fastLight := newCrowdLighting()
	useCompact := fastLight.eye >= 0 && settings.SmoothModels && settings.EnhancedMaterials && !s.classicLight && bakeCrowdCoatings(models)
	if fastLight.eye >= 0 {
		defer rl.UnloadShader(fastLight.shader)
	}
	defer s.surface.close()
	maxQuality := settings.Quality
	// Prefer keeping output pixels to running the full fragment lighting
	// on every neighbouring suit. Probe full lighting again after sustained
	// headroom at the requested resolution, or when leaving the group.
	budgetLighting := false
	var slow, fast int
	target := rl.NewVector3(0, 1, 0)
	radius := max(7, math.Sqrt(float64(count))*4.7)
	yaw, pitch := .18, .68
	if measure == 0 {
		rl.SetTargetFPS(120)
	}
	var times []time.Duration
	posed := make([]bool, looks)
	var start time.Time
	view := 0
	viewNames := [...]string{"panorámica", "cercana", "órbita cercana"}
	const warmup = 36
	for frame := 0; !rl.WindowShouldClose(); frame++ {
		if frame == 0 && measure == 0 {
			log.Printf("Visor: %d × %d, pantalla completa: %t", rl.GetRenderWidth(), rl.GetRenderHeight(), rl.IsWindowState(rl.FlagBorderlessWindowedMode))
		}
		if measure > 0 && frame == warmup {
			crowdSync()
			start = time.Now()
		}
		t := time.Now()
		dt := min(rl.GetFrameTime(), .1)
		if view == 2 {
			yaw += .42 * float64(dt)
		}
		if measure == 0 && rl.IsKeyPressed(rl.KeyHome) {
			target = rl.NewVector3(0, 1, 0)
			if radius > 8 {
				radius, pitch = 5, .3
			} else {
				radius, pitch = max(7, math.Sqrt(float64(count))*4.7), .68
			}
		}
		radius = max(3, min(1200, radius*math.Exp(-.15*float64(rl.GetMouseWheelMove()))))
		if rl.IsMouseButtonDown(rl.MouseButtonRight) {
			delta := rl.GetMouseDelta()
			yaw += float64(delta.X) * .008
			pitch = max(.06, min(1.38, pitch+float64(delta.Y)*.008))
		}
		speed := float32(radius*.65) * dt
		if rl.IsKeyDown(rl.KeyW) {
			target.Z -= speed
		}
		if rl.IsKeyDown(rl.KeyS) {
			target.Z += speed
		}
		if rl.IsKeyDown(rl.KeyA) {
			target.X -= speed
		}
		if rl.IsKeyDown(rl.KeyD) {
			target.X += speed
		}
		cam := rl.NewCamera3D(rl.Vector3Add(target, rl.Vector3Scale(cameraDirection(yaw, pitch), float32(radius))), target, up, 40, rl.CameraPerspective)
		batch.prepareView(cam)
		clear(posed)
		seconds := rl.GetTime()
		if len(batch.near) == 0 {
			budgetLighting = false
		}
		compact := useCompact && (budgetLighting || settings.Quality <= 70)
		s.lights.setEnhancedMaterials(settings.EnhancedMaterials && !s.classicLight, settings.PlateDisplacement)
		rl.BeginDrawing()
		rl.ClearBackground(slate)
		s.surface.draw(settings, slate, func() {
			rl.BeginMode3D(cam)
			batch.draw(cam, float32(seconds))
			for _, id := range batch.near {
				p := batch.people[id]
				form := p.look % 2
				g := models[p.look/2]
				mode := auraOff
				if form == 1 {
					g = g.chaosForm
					mode = auraTransformed
				}
				pos := rl.NewVector3(p.x, 0, p.z)
				angle := p.heading * rl.Rad2deg
				shader, filter := sh, settings.TextureFilter
				if compact {
					s.lights.fitRelief(cam, pos)
					shader = fastLight.shader
					if filter == aniso4 || filter == aniso8 {
						filter = trilinear
					}
				}
				if g.model.GetMaterials()[0].Shader.ID != shader.ID {
					g.applyShader(shader)
				}
				g.setTextureFilter(filter)
				// Copies of one appearance have the same local walk. Reuse
				// the body and weapon pose, even across different placements.
				if !posed[p.look] {
					period := batch.meshes.looks[p.look].period
					g.motion.time = math.Mod(seconds/period+float64(p.look)*.137, 1) * period
					g.motion.sample(g.model)
					g.sampleWeapon(0, rl.Vector3{}, 0)
					posed[p.look] = true
				}
				if compact {
					fastLight.draw(g, cam, pos, angle, form == 1, seconds)
				} else {
					s.lighting(cam, g, pos, angle, nil, mode)
					if form == 1 {
						s.lights.drawChaosActor(g, pos, angle, seconds, cam, mode)
					} else {
						g.drawActor(pos, angle)
					}
				}
			}
			rl.EndMode3D()
		})
		rl.DrawText(fmt.Sprintf("%d herreros  |  %d conjuntos  |  %d FPS  |  3D %d%%", count, len(sets), rl.GetFPS(), settings.Quality), 16, 12, 22, rl.White)
		rl.DrawText("Rueda: zoom    Boton derecho: orbitar    WASD: mover    Inicio: grupo / panorama", 16, 42, 16, rl.LightGray)
		s.surface.present()
		elapsed := time.Since(t)
		// Budget for 100 Hz. Reduce only the 3D target (never the HUD)
		// and recover gradually. Freeze the scale during each timed sample.
		if measure == 0 || frame < warmup {
			if elapsed > 9500*time.Microsecond {
				slow++
				fast = 0
			} else if elapsed < 9*time.Millisecond {
				fast++
				slow = 0
			} else {
				fast, slow = 0, 0
			}
			if slow >= 4 {
				if useCompact && !compact && len(batch.near) > 0 {
					budgetLighting = true
				} else {
					settings.Quality = min(maxQuality, max(50, settings.Quality-15))
				}
				slow = 0
			} else if fast >= 120 && settings.Quality < maxQuality {
				settings.Quality = min(maxQuality, settings.Quality+5)
				fast = 0
			} else if fast >= 600 {
				budgetLighting = false
				fast = 0
			}
		}
		if measure > 0 && frame >= warmup {
			times = append(times, elapsed)
			if len(times) == measure {
				crowdSync()
				avg := time.Since(start) / time.Duration(measure)
				sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
				var mid, low int
				for _, l := range batch.meshes.looks {
					mid += len(l.instances[0])
					low += len(l.instances[1])
				}
				log.Printf("Multitud (%s): %d instancias, %d apariencias; en cámara: %d detalladas + %d medias + %d bajas en 3D, %d imágenes; %d fotogramas a %dx%d (3D %d%%, luz por vértice: %t); media %.2f ms (%.1f FPS), p95 de presentación %.2f ms", viewNames[view], count, looks, len(batch.near), mid, low, len(batch.visible), measure, rl.GetRenderWidth(), rl.GetRenderHeight(), settings.Quality, compact, avg.Seconds()*1000, 1/avg.Seconds(), times[(len(times)*95-1)/100].Seconds()*1000)
				if view == len(viewNames)-1 {
					break
				}
				view++
				radius, pitch = 5, .3
				times, frame = times[:0], -1
			}
		}
	}
	return nil
}

// Only at the two boundaries of a timed run: don't report the time to
// enqueue draws while the GPU still has a backlog of work.
func crowdSync() {
	img := rl.LoadImageFromScreen()
	rl.UnloadImage(img)
}
