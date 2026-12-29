package main

import (
	"github.com/ebitengine/purego"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Both colour and depth must choose exactly the same samples. A 4x4 Bayer
// pattern still lets the scene behind the player show through the holes.
const screenDoor = `
bool coveredByFade(float amount) {
    const int bayer[16] = int[16](0,8,2,10,12,4,14,6,3,11,1,9,15,7,13,5);
    ivec2 cell = ivec2(gl_FragCoord.xy)&ivec2(3);
    return (float(bayer[cell.y*4+cell.x])+0.5)/16.0 < amount;
}
`

const fighterDepthFragment = `#version 330
uniform vec3 surfaceState;
uniform float cameraFade;
uniform sampler2D texture0;
uniform vec4 colDiffuse;
in vec2 uv;
in vec4 tint;
out vec4 pixel;
` + screenDoor + `
void main() {
    float alpha=colDiffuse.a*tint.a;
    if (surfaceState.x!=1.0) alpha*=texture(texture0,uv).a;
    if (coveredByFade(cameraFade) || alpha<(surfaceState.x==2.0 ? 0.5 : 0.01)) discard;
    pixel=vec4(1);
}`

func (l *sceneLights) prepareFighterDepth() {
	if l.fighter.shader.ID == 0 || l.depthFunc != nil || l.fighterDepth.failed {
		return
	}
	ptr := uintptr(rl.GetProcAddress("glDepthFunc"))
	if ptr < 4096 || ptr == ^uintptr(0) {
		l.fighterDepth.failed = true
		return
	}
	purego.RegisterFunc(&l.depthFunc, ptr)
	l.fighterDepth.load(l, vertexShader, fighterDepthFragment)
}

// A character pressed against the camera may cover the entire viewport
// with several overlapping pieces. Resolve coverage first so that only
// visible armour receives the full lighting and relief calculation.
func (l *sceneLights) drawMaskedFighter(model rl.Model, pos rl.Vector3, facing float32) {
	const (
		equal       = 0x0202
		lessOrEqual = 0x0203 // raylib's default
	)
	scale := rl.NewVector3(1, 1, 1)
	mats := model.GetMaterials()
	for _, m := range mats {
		if m.Shader.ID != l.shader.ID || m.Params[3] < 0 {
			drawBM(model, pos, up, facing, scale, rl.White)
			return
		}
	}
	rl.DrawRenderBatchActive()
	for i := range mats {
		l.fighterDepth.assign(&mats[i])
	}
	rl.ColorMask(false, false, false, false)
	blend := drawBMPass(model, pos, up, facing, scale, rl.White, false)
	rl.ColorMask(true, true, true, true)

	for i := range mats {
		l.restoreSurface(&mats[i])
	}
	l.useSolidMaterials(mats)
	l.depthFunc(equal)
	drawBMPass(model, pos, up, facing, scale, rl.White, false)
	l.depthFunc(lessOrEqual)
	l.restoreFighter(mats)
	if blend {
		drawBMPass(model, pos, up, facing, scale, rl.White, true)
	}
}
