package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func (b *arenaCrowd) viewerHUD(name string, count int, fps string) {
	title := fmt.Sprintf("%s   ·   %d actores   ·   %s", name, count, fps)
	if count == 1 {
		title = fmt.Sprintf("%s   ·   1 actor   ·   %s", name, fps)
	}
	controls := "← →  Cantidad   ·   Esc  Salir"
	if b != nil {
		title += fmt.Sprintf("   ·   %d en cámara", b.visible)
		controls = "Inicio  Vista   ·   A/D  Girar   ·   Rueda  Zoom   ·   " + controls
		if b.focus.shader.ID != 0 {
			verb := "Mostrar"
			if b.focus.enabled {
				verb = "Ocultar"
			}
			controls = "H  " + verb + " silueta   ·   " + controls
		}
	}
	chip := func(text string, y, size int32, color rl.Color) {
		for size > 11 && textWidth(text, size) > int32(rl.GetScreenWidth())-48 {
			size--
		}
		hudChip(text, 14, y, size, color)
	}
	chip(title, 12, 16, gold)
	chip(controls, int32(rl.GetScreenHeight())-40, 15, ink)
}

// The interactive load viewer can place the eye inside several moving
// bodies. Mark just the hero, keeping the actual crowd and its depth intact.
// The normal draw that follows replaces the mark wherever the hero is visible.
const crowdFocusVertex = `#version 330
in vec3 vertexPosition, vertexNormal;
in vec2 vertexTexCoord;
uniform mat4 mvp, matNormal;
out vec3 norm;
out vec2 uv;
void main() {
    gl_Position=mvp*vec4(vertexPosition,1.);
    norm=mat3(matNormal)*vertexNormal;
    uv=vertexTexCoord;
}`

const crowdFocusFragment = `#version 330
in vec3 norm;
in vec2 uv;
uniform sampler2D texture0;
uniform float cut;
out vec4 pixel;
void main() {
    ivec2 p=ivec2(gl_FragCoord.xy);
    if(((p.x+p.y)&1)!=0) discard;
    if(cut>0. && texture(texture0,uv).a<cut) discard;
    float value=.5+.5*dot(normalize(vec3(.5,.8,.3)),norm*inversesqrt(max(dot(norm,norm),.000001)));
    pixel=vec4(mix(vec3(.84,.48,.13),vec3(1.,.93,.59),value),1.);
}`

type crowdFocus struct {
	shader  rl.Shader
	cut     int32
	enabled bool
}

func (v *crowdFocus) load() {
	sh := rl.LoadShaderFromMemory(crowdFocusVertex, crowdFocusFragment)
	if sh.ID != 0 && sh.ID != rl.GetShaderIdDefault() {
		v.shader, v.cut, v.enabled = sh, rl.GetShaderLocation(sh, "cut"), true
	}
}

func (v *crowdFocus) close() {
	if v.shader.ID != 0 {
		rl.UnloadShader(v.shader)
	}
	*v = crowdFocus{}
}

func (v *crowdFocus) draw(actor *geometry, eye, pos rl.Vector3, angle float32) {
	if !v.enabled || rl.Vector3DistanceSqr(pos, eye) > 38*38 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableDepthTest()
	actor.eachActorModel(func(model rl.Model) {
		model = reliefDrawView(model, !drawDisplaced)
		meshes, mats := model.GetMeshes(), model.GetMaterials()
		group := model
		var id int32
		group.MaterialCount, group.MeshCount, group.MeshMaterial = 1, 1, &id
		for i, idx := range meshMaterialIDs(model) {
			mat := mats[idx]
			mode := rkassets.AlphaMode(mat.Params[0])
			if mode.Blended() {
				continue
			}
			var cut float32
			if mode != rkassets.Opaque {
				cut = .5
			}
			rl.SetShaderValue(v.shader, v.cut, []float32{cut}, rl.ShaderUniformFloat)
			mat.Shader = v.shader
			group.Materials, group.Meshes = &mat, &meshes[i]
			if mat.Params[1] == 1 {
				rl.DisableBackfaceCulling()
			}
			rl.DrawModelEx(group, pos, up, angle, rl.NewVector3(1, 1, 1), rl.White)
			if mat.Params[1] == 1 {
				rl.EnableBackfaceCulling()
			}
		}
	})
	rl.EnableDepthTest()
	rl.EnableDepthMask()
}
