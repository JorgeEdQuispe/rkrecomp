package main

import (
	"runtime"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// The base draw view shares the equipped materials, including live PNG
// replacements, but owns small vertex buffers with the original topology.
// Upload a pose only to the LOD actually drawn, once across all its passes.
type reliefLOD struct {
	owners               []rl.Model
	meshes               []rl.Mesh
	materials            []int32
	order                []uint32
	motion               *actorMotion
	baseDirty, fineDirty bool
	indexPins            runtime.Pinner
}

// Model creation, animation, drawing and destruction all run on the GL thread.
var reliefLODs = make(map[*rl.Mesh]*reliefLOD)
var drawDisplaced bool

func attachReliefLOD(model rl.Model, parts, refined []rkassets.CostumePart, motion *actorMotion) {
	lod := &reliefLOD{motion: motion}
	ids, meshes := meshMaterialIDs(model), model.GetMeshes()
	partOffset, meshIndex, meshEnd, corner := 0, 0, 0, 0
	for pi, part := range parts {
		m := part.Mesh
		for si, s := range m.Surfaces {
			if s.TriangleCount == 0 {
				continue
			}
			for corner >= meshEnd && meshIndex < len(meshes) {
				meshEnd += int(meshes[meshIndex].VertexCount)
				meshIndex++
			}
			if corner >= meshEnd {
				lod.close()
				return
			}
			material := ids[meshIndex-1]
			corner += refined[pi].Mesh.Surfaces[si].TriangleCount * 3
			count := 3 * s.TriangleCount
			var indices []uint16
			var remap map[int]uint16
			capacity := count
			if len(m.Positions) <= 1<<16 {
				// One BM vertex has one normal and one UV on this surface.
				// Reuse both the pose upload and the GPU vertex transform.
				capacity = min(count, len(m.Positions))
				indices = make([]uint16, 0, count)
				remap = make(map[int]uint16, capacity)
			}
			pos, norm, uv := make([][3]float32, 0, capacity), make([][3]float32, 0, capacity), make([][2]float32, 0, capacity)
			for _, tri := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
				for _, v := range tri {
					if remap != nil {
						index, seen := remap[v]
						if !seen {
							index = uint16(len(pos))
							remap[v] = index
						}
						indices = append(indices, index)
						if seen {
							continue
						}
					}
					pos = append(pos, m.Positions[v])
					norm = append(norm, m.Normals[v])
					var coord [2]float32
					if s.UVMap >= 0 && s.UVMap < len(m.UVMaps) {
						coord = m.UVMaps[s.UVMap][v]
					}
					uv = append(uv, coord)
					if motion != nil {
						lod.order = append(lod.order, uint32(partOffset+v))
					}
				}
			}
			mesh := rl.Mesh{VertexCount: int32(len(pos)), TriangleCount: int32(s.TriangleCount), Vertices: &pos[0][0], Normals: &norm[0][0], Texcoords: &uv[0][0]}
			mesh.Indices = unsafe.SliceData(indices)
			if mesh.Indices != nil {
				lod.indexPins.Pin(mesh.Indices)
			}
			var pin runtime.Pinner
			pin.Pin(mesh.Vertices)
			pin.Pin(mesh.Normals)
			pin.Pin(mesh.Texcoords)
			rl.UploadMesh(&mesh, motion != nil)
			// UploadMesh copies the data. Only the VAO/VBOs belong to
			// raylib; never let UnloadMesh free these staging slices.
			mesh.Vertices, mesh.Normals, mesh.Texcoords = nil, nil, nil
			pin.Unpin()
			// Transfer native buffer ownership to a raylib model. The draw
			// view borrows only the VAO and the equipped model's materials.
			ownerMesh := mesh
			// DrawMesh uses the indices pointer to select the indexed GPU
			// draw. The owner frees the element VBO, never the Go slice.
			ownerMesh.Indices = nil
			lod.owners = append(lod.owners, rl.LoadModelFromMesh(ownerMesh))
			lod.meshes = append(lod.meshes, mesh)
			lod.materials = append(lod.materials, material)
			if mesh.VaoID == 0 {
				lod.close()
				return
			}
		}
		partOffset += len(m.Positions)
	}
	if len(lod.meshes) > 0 {
		reliefLODs[model.Meshes] = lod
	}
}

func (l *reliefLOD) close() {
	for _, owner := range l.owners {
		rl.UnloadModel(owner)
	}
	l.indexPins.Unpin()
}

func reliefDrawView(model rl.Model, base bool) rl.Model {
	l := reliefLODs[model.Meshes]
	if l == nil {
		return model
	}
	if base {
		model.Meshes = unsafe.SliceData(l.meshes)
		model.MeshMaterial = unsafe.SliceData(l.materials)
		model.MeshCount = int32(len(l.meshes))
		if l.baseDirty {
			l.motion.writePose(model, l.order, false)
			l.baseDirty = false
		}
	} else if l.fineDirty {
		l.motion.writePose(model, l.motion.vertices, true)
		l.fineDirty = false
	}
	return model
}
