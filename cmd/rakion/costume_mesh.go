package main

import (
	"errors"
	"fmt"
	"runtime"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// One draw view over the contiguous runs of BM materials. The order of
// expanded triangle corners is also used for skeletal deformation, seam
// weights, clothing, picking and shared poses.
type costumeBatch struct {
	material        int32
	points, normals [][3]float32
	uv              [][2]float32
}

func costumeBatches(parts []rkassets.CostumePart) ([]costumeBatch, []costumeMaterial, error) {
	var runs []costumeBatch
	var keys []costumeMaterial
	ids := make(map[costumeMaterial]int32)
	for _, part := range parts {
		m := part.Mesh
		if m == nil || len(m.Positions) != len(m.Normals) {
			return nil, nil, errors.New("faltan normales en la malla BM")
		}
		for _, s := range m.Surfaces {
			if s.TriangleCount == 0 {
				continue
			}
			if s.TriangleCount < 0 || s.FirstTriangle < 0 || s.FirstTriangle > len(m.Triangles)-s.TriangleCount {
				return nil, nil, errors.New("superficie BM fuera de la malla")
			}
			ref := part.Textures[strings.ToLower(s.Texture)]
			if s.Texture != "" && ref == "" || ref != "" && (s.UVMap < 0 || s.UVMap >= len(m.UVMaps) || len(m.UVMaps[s.UVMap]) != len(m.Positions)) {
				return nil, nil, fmt.Errorf("material o coordenadas no encontrados: %s", s.Texture)
			}
			tint := part.Tint
			if tint.A == 0 {
				tint = rl.White
			}
			key := costumeMaterial{garmentSlot(part.SourceSMC, ref), ref, part.TextureOverrides[ref], tint, s.Visibility, part.CrackedArmor, part.ArmorPaint[ref]}
			id, ok := ids[key]
			if !ok {
				id = int32(len(keys))
				ids[key] = id
				keys = append(keys, key)
			}
			if len(runs) == 0 || runs[len(runs)-1].material != id {
				n := 3 * s.TriangleCount
				runs = append(runs, costumeBatch{material: id, points: make([][3]float32, 0, n), normals: make([][3]float32, 0, n), uv: make([][2]float32, 0, n)})
			}
			r := &runs[len(runs)-1]
			for _, tri := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
				for _, v := range tri {
					if v < 0 || v >= len(m.Positions) {
						return nil, nil, errors.New("vértice fuera de la malla BM")
					}
					r.points = append(r.points, m.Positions[v])
					r.normals = append(r.normals, m.Normals[v])
					var uv [2]float32
					if ref != "" {
						uv = m.UVMaps[s.UVMap][v]
					}
					r.uv = append(r.uv, uv)
				}
			}
		}
	}
	if len(runs) == 0 {
		return nil, nil, errors.New("el modelo no contiene triángulos")
	}
	return runs, keys, nil
}

// Each native owner releases a VAO, its VBOs and a material map. The
// joined view, including CPU coordinates used for bounds, belongs to Go.
// Keep its slices pinned until the last draw. Never give them to free().
type costumeBuffers struct {
	owners []rl.Model
	pins   runtime.Pinner
}

var wornModels = make(map[*rl.Mesh]*costumeBuffers) // render thread only

func (b *costumeBuffers) close() {
	for _, owner := range b.owners {
		rl.UnloadModel(owner)
	}
	b.pins.Unpin()
}

func uploadCostumeMeshes(runs []costumeBatch, keys []costumeMaterial, dynamic bool) (rl.Model, error) {
	owner := &costumeBuffers{}
	meshes := make([]rl.Mesh, len(runs))
	mats := make([]rl.Material, len(keys))
	ids := make([]int32, len(runs))
	model := rl.Model{Transform: rl.MatrixIdentity(), MeshCount: int32(len(runs)), MaterialCount: int32(len(keys)), Meshes: &meshes[0], MeshMaterial: &ids[0], Materials: &mats[0]}
	owner.pins.Pin(model.Meshes)
	owner.pins.Pin(model.Materials)
	owner.pins.Pin(model.MeshMaterial)
	for i, r := range runs {
		mesh := &meshes[i]
		mesh.VertexCount, mesh.TriangleCount = int32(len(r.points)), int32(len(r.points)/3)
		mesh.Vertices, mesh.Normals, mesh.Texcoords = &r.points[0][0], &r.normals[0][0], &r.uv[0][0]
		owner.pins.Pin(mesh.Vertices)
		var attributes runtime.Pinner
		attributes.Pin(mesh.Normals)
		attributes.Pin(mesh.Texcoords)
		rl.UploadMesh(mesh, dynamic)
		// Raylib needs the rest positions for bounding boxes. UVs and
		// normals already live in GPU buffers after this synchronous
		// upload. Skeletal normals come from the next sampled pose.
		mesh.Normals, mesh.Texcoords = nil, nil
		attributes.Unpin()
		native := *mesh
		native.Vertices = nil
		one := rl.LoadModelFromMesh(native)
		owner.owners = append(owner.owners, one)
		if mesh.VaoID == 0 || !rl.IsModelValid(one) {
			owner.close()
			return rl.Model{}, errors.New("no se pudo cargar la malla BM")
		}
		ids[i] = r.material
		if mats[r.material].Maps == nil {
			mat := one.GetMaterials()[0]
			tint := keys[r.material].tint
			mat.GetMap(rl.MapAlbedo).Color = rl.NewColor(tint.R, tint.G, tint.B, 255)
			mats[r.material] = mat
		}
	}
	wornModels[model.Meshes] = owner
	return model, nil
}
