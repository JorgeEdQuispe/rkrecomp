package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Fog varies over metres. Share its integral between nearby sight lines,
// while each surface still selects its own depth at full resolution.
const fogFragment = `#version 330
uniform vec3 observer, forwardRay, rightRay, upRay, solar;
out vec4 pixel;
` + icefieldSkylight + passageDensity + `
void main() {
    const vec2 size=vec2(128,80);
    ivec2 tile=ivec2(gl_FragCoord.xy/size);
    float k=float(tile.x+4*tile.y)/15.0;
    vec2 ndc=fract(gl_FragCoord.xy/size)*2.0-1.0;
    vec3 ray=normalize(forwardRay+ndc.x*rightRay+ndc.y*upRay);
    // Quadratic slices pack more samples near the camera. Store the
    // remaining light at each third of this slice. Each interval on the
    // ray is integrated once, even if many surfaces are visible behind it.
    float start=40.0*k*k;
    float stride=(40.0/675.0)*(30.0*k+1.0);
    vec3 interval;
    float path=0.0;
    for(int i=0;i<3;i++) {
        vec3 p=observer+(start+(float(i)+.5)*stride)*ray;
        path+=passageSpill(p,solar);
        interval[i]=path;
    }
    pixel=vec4(exp(-.24*stride*interval),1);
}`

// Compose the transmittance to the start of the current slice. A ray
// stopped at a wall never includes samples from the room behind it.
const fogPrefix = `#version 330
uniform sampler2D segments;
out vec4 pixel;
void main() {
    const ivec2 size=ivec2(128,80);
    ivec2 coord=ivec2(gl_FragCoord.xy);
    ivec2 tile=coord/size, ray=coord%size;
    int n=tile.x+4*tile.y;
    float t=1.0;
    for(int i=0;i<n;i++) {
        ivec2 uv=ray+size*ivec2(i%4,i/4);
        t*=texelFetch(segments,uv,0).b;
    }
    // Alpha holds the first sample of the next slice. It uses
    // exactly the same accumulated product and bilinear weights.
    vec3 partial=texelFetch(segments,coord,0).rgb;
    pixel=vec4(1)-t*vec4(1,partial);
}`

const passageUnit int32 = 8

type passageRenderer struct {
	shader, prefix                                  rl.Shader
	target, parts                                   rl.RenderTexture2D
	scenery                                         sunUniforms
	grid, observer, forward, right, up, solar, hall int32
}

func (r *passageRenderer) load() {
	r.shader = rl.LoadShaderFromMemory(skyVertex, fogFragment)
	if r.shader.ID == 0 || r.shader.ID == rl.GetShaderIdDefault() {
		return
	}
	loc := func(name string) int32 { return rl.GetShaderLocation(r.shader, name) }
	r.grid, r.observer, r.forward, r.right, r.up = loc("accessGrid"), loc("observer"), loc("forwardRay"), loc("rightRay"), loc("upRay")
	r.solar, r.hall = loc("solar"), loc("iceHall")
	r.scenery = findSunUniforms(r.shader)
	rl.EnableShader(r.shader.ID)
	for name, unit := range map[string]int32{"accessMap": skyAccessUnit, "sceneryDepth": sceneryDepthUnit, "doorDepth": doorDepthUnit} {
		rl.SetUniform(loc(name), []int32{unit}, int32(rl.ShaderUniformSampler2d), 1)
	}
	rl.DisableShader()
	r.prefix = rl.LoadShaderFromMemory(skyVertex, fogPrefix)
	if r.prefix.ID == 0 || r.prefix.ID == rl.GetShaderIdDefault() {
		return
	}
	rl.EnableShader(r.prefix.ID)
	rl.SetUniform(rl.GetShaderLocation(r.prefix, "segments"), []int32{passageUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.DisableShader()
	r.parts = rl.LoadRenderTexture(4*128, 4*80)
	if !rl.IsRenderTextureValid(r.parts) {
		return
	}
	r.target = rl.LoadRenderTexture(4*128, 4*80)
	if rl.IsRenderTextureValid(r.target) {
		rl.SetTextureFilter(r.target.Texture, rl.FilterBilinear)
	}
}

func (r *passageRenderer) close() {
	for _, target := range [...]rl.RenderTexture2D{r.parts, r.target} {
		if target.ID != 0 {
			rl.UnloadRenderTexture(target)
		}
	}
	for _, shader := range [...]rl.Shader{r.prefix, r.shader} {
		if shader.ID != 0 && shader.ID != rl.GetShaderIdDefault() {
			rl.UnloadShader(shader)
		}
	}
	*r = passageRenderer{}
}

func sceneViewport() (uint32, int32, int32) {
	old := rl.GetActiveFramebuffer()
	w, h := rl.GetFramebufferWidth(), rl.GetFramebufferHeight()
	if old == 0 {
		// EndTextureMode restores the window viewport, but rlgl still
		// reports the dimensions of the last texture (often the square
		// shadow map). The window can also use a different DPI scale.
		w, h = int32(rl.GetRenderWidth()), int32(rl.GetRenderHeight())
	}
	return old, w, h
}

func (s *scene) preparePassage(camera rl.Camera3D) {
	l := s.lights
	if l == nil || s.classicLight || s.level == nil || s.level.sunShadow.grid.W == 0 || camera.Projection != rl.CameraPerspective {
		return
	}
	old, w, h := sceneViewport()
	if int64(w)*int64(h) <= 4*128*4*80/3 {
		// One direct ray takes many samples. Even at 480x270 per
		// player, sharing the grid and surface lighting is faster.
		// Reserve direct integration for thumbnail-size previews.
		return
	}
	r := &l.passage
	if r.shader.ID == 0 {
		r.load()
		rl.EnableFramebuffer(old)
	}
	if !rl.IsRenderTextureValid(r.target) {
		return
	}
	grid := s.level.sunShadow.grid
	r.scenery.set(r.shader, &s.level.sunShadow, s.level.skySeconds)
	rl.SetShaderValue(r.shader, r.grid, []float32{grid.X, grid.Y, grid.Z, grid.W}, rl.ShaderUniformVec4)
	set := func(loc int32, v rl.Vector3) {
		rl.SetShaderValue(r.shader, loc, []float32{v.X, v.Y, v.Z}, rl.ShaderUniformVec3)
	}
	f := rl.Vector3Normalize(rl.Vector3Subtract(camera.Target, camera.Position))
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(f, camera.Up))
	p := rl.GetMatrixProjection()
	set(r.observer, camera.Position)
	set(r.forward, f)
	set(r.right, rl.Vector3Scale(right, 1/p.M0))
	set(r.up, rl.Vector3Scale(rl.Vector3CrossProduct(right, f), 1/p.M5))
	solar := rl.Vector3Normalize(rl.NewVector3(-.62, .92, -.40))
	var hall float32
	if s.level.outdoors && l.sky.noise.ID != 0 {
		solar = skySun(s.level.skySeconds)
		if s.level.hallSkylight {
			hall = 1
		}
	}
	set(r.solar, solar)
	rl.SetShaderValue(r.shader, r.hall, []float32{hall}, rl.ShaderUniformFloat)

	// drawWorld can itself be inside a preview or quality render target.
	// Only switch the framebuffer and viewport; retain its 3D matrices.
	rl.DrawRenderBatchActive()
	rl.EnableFramebuffer(r.parts.ID)
	rl.Viewport(0, 0, r.target.Texture.Width, r.target.Texture.Height)
	rl.DisableDepthTest()
	rl.BeginShaderMode(r.shader)
	rl.DrawRectangle(-1, -1, 2, 2, rl.White)
	rl.EndShaderMode()
	rl.EnableFramebuffer(r.target.ID)
	rl.ActiveTextureSlot(passageUnit)
	rl.EnableTexture(r.parts.Texture.ID)
	rl.ActiveTextureSlot(0)
	rl.DisableColorBlend() // alpha stores an independent density sample
	rl.BeginShaderMode(r.prefix)
	rl.DrawRectangle(-1, -1, 2, 2, rl.White)
	rl.EndShaderMode()
	rl.EnableColorBlend()
	rl.EnableDepthTest()
	rl.EnableFramebuffer(old)
	rl.Viewport(0, 0, w, h)
	rl.ActiveTextureSlot(passageUnit)
	rl.EnableTexture(r.target.Texture.ID)
	rl.ActiveTextureSlot(0)
	l.setPassageViewport(1/float32(w), 1/float32(h))
	if len(s.level.ceiling.panels) == 0 {
		s.prepareReceivers(old, w, h)
	}
}

func (l *sceneLights) setPassageViewport(x, y float32) {
	size := []float32{x, y}
	if x == 0 && l.receivers.target.ID != 0 {
		l.uniform(l.receivers.screen, size, rl.ShaderUniformVec2)
	}
	l.uniform(l.passageScreen, size, rl.ShaderUniformVec2)
	if l.sky.noise.ID != 0 {
		rl.SetShaderValue(l.sky.shader, l.sky.passageScreen, size, rl.ShaderUniformVec2)
	}
}
