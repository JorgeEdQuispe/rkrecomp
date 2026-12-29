package main

import (
	"image/color"
	"sort"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// The low three bits retain the material finish. Pass the Chaos overlay
// separately so displacement, cutouts and Frozen emission keep their modes.
const crackedFinishFlag = 8

// Keep the BM render state with the material so equipment, animation
// and shadow passes use the same cutouts and culling.
func setVisibility(m *rl.Material, v rkassets.SurfaceVisibility) {
	m.Params[0] = float32(v.Alpha)
	m.Params[1] = 0
	if v.DoubleSided {
		m.Params[1] = 1
	}
	m.Params[3] = 0
	if v.FullBright {
		m.Params[3] = fullBrightFinish
	}
	if v.Transparency != 0 {
		diffuse := m.GetMap(rl.MapAlbedo)
		diffuse.Color.A = uint8(uint16(diffuse.Color.A) * uint16(255-v.Transparency) / 255)
	}
}

func meshMaterialIDs(model rl.Model) []int32 {
	return unsafe.Slice(model.MeshMaterial, model.MeshCount)
}

func setModelShader(model rl.Model, shader rl.Shader) {
	mats := model.GetMaterials()
	if len(mats) == 0 {
		return
	}
	loc := rl.GetShaderLocation(shader, "surfaceState")
	for i := range mats {
		mats[i].Shader = shader
		mats[i].Params[2] = float32(loc + 1) // Zero is an unassigned shader.
	}
}

func drawBM(model rl.Model, pos, axis rl.Vector3, angle float32, scale rl.Vector3, tint color.RGBA) {
	if drawBMPass(model, pos, axis, angle, scale, tint, false) {
		drawBMPass(model, pos, axis, angle, scale, tint, true)
	}
}

func drawBMPass(model rl.Model, pos, axis rl.Vector3, angle float32, scale rl.Vector3, tint color.RGBA, blended bool) bool {
	model = reliefDrawView(model, !drawDisplaced)
	meshes, ids, mats := model.GetMeshes(), meshMaterialIDs(model), model.GetMaterials()
	hasBlend := false
	for first := 0; first < len(meshes); {
		mat := mats[ids[first]]
		end := first + 1
		for end < len(meshes) && mats[ids[end]].Params == mat.Params && mats[ids[end]].Shader.ID == mat.Shader.ID {
			end++
		}
		mode := rkassets.AlphaMode(mat.Params[0])
		hasBlend = hasBlend || mode.Blended()
		if mode.Blended() == blended {
			group := model
			group.Meshes, group.MeshMaterial, group.MeshCount = &meshes[first], &ids[first], int32(end-first)
			drawBMGroup(group, mat, pos, axis, angle, scale, tint)
		}
		first = end
	}
	return hasBlend
}

func drawBMGroup(group rl.Model, mat rl.Material, pos, axis rl.Vector3, angle float32, scale rl.Vector3, tint color.RGBA) {
	withBMState(mat, func() { rl.DrawModelEx(group, pos, axis, angle, scale, tint) })
}

func withBMState(mat rl.Material, draw func()) {
	mode := rkassets.AlphaMode(mat.Params[0])
	loc := int32(mat.Params[2]) - 1
	hasState := loc >= 0 && (mode != rkassets.DefaultAlpha || mat.Params[3] != 0)
	if hasState {
		finish := int(mat.Params[3])
		cracks := float32(0)
		if finish < 0 {
			// Negative state.z preserves atlas coverage and classic fullbright
			// without colliding with the character's positive Chaos overlay.
			flags := -finish
			cracks = -float32(flags / arenaAtlasFlag)
			finish = -(flags % arenaAtlasFlag)
		} else if finish&crackedFinishFlag != 0 {
			finish &^= crackedFinishFlag
			cracks = 1
			if mat.GetMap(rl.MapRoughness).Texture.ID != 0 {
				cracks = 2
			}
		}
		rl.SetShaderValue(mat.Shader, loc, []float32{float32(mode), float32(finish), cracks}, rl.ShaderUniformVec3)
	}
	if mat.Params[1] == 1 {
		rl.DisableBackfaceCulling()
	}
	if mode.Blended() {
		if mode == rkassets.Additive {
			rl.BeginBlendMode(rl.BlendAdditive)
		} else if mode == rkassets.Modulate {
			rl.SetBlendFactors(rl.DstColor, rl.SrcColor, rl.FuncAdd)
			rl.BeginBlendMode(rl.BlendCustom)
		}
		rl.DisableDepthMask()
	}
	draw()
	if mode.Blended() {
		rl.EnableDepthMask()
		if mode == rkassets.Additive || mode == rkassets.Modulate {
			rl.EndBlendMode()
		}
	}
	if mat.Params[1] == 1 {
		rl.EnableBackfaceCulling()
	}
	if hasState {
		rl.SetShaderValue(mat.Shader, loc, []float32{0, 0, 0}, rl.ShaderUniformVec3)
	}
}

type decorLayer struct {
	model     rl.Model // non-owning single-mesh view
	center    rl.Vector3
	transform *rl.Matrix // moving brushes update this after upload
	depth     float32
}

func (g *geometry) indexBlendedLayers(model *rl.Model) {
	meshes, ids, mats := model.GetMeshes(), meshMaterialIDs(*model), model.GetMaterials()
	for i, id := range ids {
		if rkassets.AlphaMode(mats[id].Params[0]).Blended() {
			b := rl.GetMeshBoundingBox(meshes[i])
			layer := *model
			layer.Meshes, layer.MeshMaterial, layer.MeshCount = &meshes[i], &ids[i], 1
			g.decorLayers = append(g.decorLayers, decorLayer{model: layer, center: rl.Vector3Lerp(b.Min, b.Max, .5), transform: &model.Transform})
		}
	}
}

func (g *geometry) drawDecorLayers(camera rl.Camera3D) {
	if len(g.decorLayers) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	forward := rl.Vector3Subtract(camera.Target, camera.Position)
	for i := range g.decorLayers {
		layer := &g.decorLayers[i]
		layer.model.Transform = *layer.transform
		layer.depth = rl.Vector3DotProduct(rl.Vector3Transform(layer.center, layer.model.Transform), forward)
	}
	sort.SliceStable(g.decorLayers, func(i, j int) bool {
		return g.decorLayers[i].depth > g.decorLayers[j].depth
	})
	for _, layer := range g.decorLayers {
		mat := layer.model.GetMaterials()[*layer.model.MeshMaterial]
		drawBMGroup(layer.model, mat, rl.Vector3{}, up, 0, rl.NewVector3(1, 1, 1), rl.White)
	}
}
