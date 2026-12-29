package main

import (
	"runtime"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Cache only slowly varying sunlight and sky exposure. Normal maps,
// surface relief, actor shadows, attack lights and specular highlights
// are still evaluated at the selected scene resolution.
const receiverVertex = `#version 330
uniform mat4 mvp, matModel;
in vec3 vertexPosition;
out vec3 world;
void main() {
    world=(matModel*vec4(vertexPosition,1.0)).xyz;
    gl_Position=mvp*vec4(vertexPosition,1.0);
}`

const receiverFragment = `#version 330
in vec3 world;
out vec4 pixel;
` + sunSpace + skyVisibilityShader + surfaceVisibilityGLSL + `
void main() {
    vec3 face=normalize(cross(dFdx(world),dFdy(world)));
    vec3 key=outsideKey();
    float enclosure;
    vec3 channels=sampleSurfaceLight(face,dot(face,key)>0.0,enclosure);
    pixel=vec4(channels,gl_FragCoord.w);
}`

const receiverUnit int32 = 6

type receiverMap struct {
	mat                 rl.Material
	target              rl.RenderTexture2D
	scenery             sunUniforms
	grid, solar, screen int32
	failed              bool
}

func (r *receiverMap) close() {
	if r.target.ID != 0 {
		rl.UnloadRenderTexture(r.target)
	}
	if r.mat.Maps != nil {
		rl.UnloadMaterial(r.mat)
	}
	*r = receiverMap{}
}
func (r *receiverMap) load(l *sceneLights) {
	sh := rl.LoadShaderFromMemory(receiverVertex, receiverFragment)
	loc := func(name string) int32 { return rl.GetShaderLocation(sh, name) }
	r.grid = loc("accessGrid")
	if r.grid < 0 {
		if sh.ID != 0 && sh.ID != rl.GetShaderIdDefault() {
			rl.UnloadShader(sh)
		}
		r.failed = true
		return
	}
	r.mat = rl.LoadMaterialDefault()
	r.mat.Shader = sh
	r.scenery = findSunUniforms(sh)
	r.solar = loc("skyOrbit")
	r.screen = rl.GetShaderLocation(l.shader, "receiverPixel")
	rl.EnableShader(sh.ID)
	for name, unit := range map[string]int32{"accessMap": skyAccessUnit, "sceneryDepth": sceneryDepthUnit, "doorDepth": doorDepthUnit} {
		rl.SetUniform(loc(name), []int32{unit}, int32(rl.ShaderUniformSampler2d), 1)
	}
	rl.DisableShader()
}
func (r *receiverMap) fit(w, h int32) bool {
	if r.target.Texture.Width == w && r.target.Texture.Height == h {
		return true
	}
	if r.target.ID != 0 {
		rl.UnloadRenderTexture(r.target)
	}
	// Half floats retain reciprocal depth across near stairs and distant
	// mountains. Fall back to the surface shader on older drivers.
	r.target = rl.RenderTexture2D{}
	pixels := make([]uint16, 4*w*h)
	tex := rl.LoadTextureFromImage(&rl.Image{Data: unsafe.Pointer(&pixels[0]), Width: w, Height: h, Format: rl.UncompressedR16g16b16a16, Mipmaps: 1})
	runtime.KeepAlive(pixels)
	if tex.ID == 0 {
		r.failed = true
		return false
	}
	rl.SetTextureFilter(tex, rl.FilterBilinear)
	rl.SetTextureWrap(tex, rl.WrapClamp)
	id := rl.LoadFramebuffer()
	if id == 0 {
		rl.UnloadTexture(tex)
		r.failed = true
		return false
	}
	r.target = rl.RenderTexture2D{ID: id, Texture: tex, Depth: rl.Texture2D{ID: rl.LoadTextureDepth(w, h, true), Width: w, Height: h, Mipmaps: 1}}
	if r.target.Depth.ID == 0 {
		r.failed = true
		return false
	}
	rl.FramebufferAttach(r.target.ID, tex.ID, rl.AttachmentColorChannel0, rl.AttachmentTexture2d, 0)
	rl.FramebufferAttach(r.target.ID, r.target.Depth.ID, rl.AttachmentDepth, rl.AttachmentRenderbuffer, 0)
	if !rl.FramebufferComplete(r.target.ID) {
		r.failed = true
		return false
	}
	return true
}

// Preserve half resolution in previews, at least 640x360 at HD and
// one third for a large scene. A reduction from 100 to 95% at 1080p
// must not double the amount of work in the lighting pass.
func receiverSize(w, h int32) (int32, int32) {
	return min((w+1)/2, max(640, (w+2)/3)), min((h+1)/2, max(360, (h+2)/3))
}

func (s *scene) prepareReceivers(old uint32, w, h int32) {
	l := s.lights
	r := &l.receivers
	if r.failed {
		return
	}
	if r.mat.Maps == nil {
		r.load(l)
	}
	if r.failed {
		return
	}
	if !r.fit(receiverSize(w, h)) {
		rl.EnableFramebuffer(old)
		return
	}
	sh := r.mat.Shader
	grid := s.level.sunShadow.grid
	r.scenery.set(sh, &s.level.sunShadow, s.level.skySeconds)
	rl.SetShaderValue(sh, r.grid, []float32{grid.X, grid.Y, grid.Z, grid.W}, rl.ShaderUniformVec4)
	solar := rl.NewVector3(0, 0, 0)
	if s.level.outdoors && l.sky.noise.ID != 0 {
		solar = skySun(s.level.skySeconds)
	}
	rl.SetShaderValue(sh, r.solar, []float32{solar.X, solar.Y, solar.Z, rl.Vector3Length(solar)}, rl.ShaderUniformVec4)
	rl.DrawRenderBatchActive()
	rl.EnableFramebuffer(r.target.ID)
	rl.Viewport(0, 0, r.target.Texture.Width, r.target.Texture.Height)
	rl.ClearBackground(rl.Blank)
	rl.DisableColorBlend()
	rl.ColorMask(false, false, false, false)
	s.level.drawOpaqueBrushes(l.brushDepth)
	rl.ColorMask(true, true, true, true)
	s.level.drawOpaqueBrushes(r.mat)
	rl.EnableColorBlend()
	rl.EnableFramebuffer(old)
	rl.Viewport(0, 0, w, h)
	rl.ActiveTextureSlot(receiverUnit)
	rl.EnableTexture(r.target.Texture.ID)
	rl.ActiveTextureSlot(0)
	l.uniform(r.screen, []float32{1 / float32(w), 1 / float32(h)}, rl.ShaderUniformVec2)
}
