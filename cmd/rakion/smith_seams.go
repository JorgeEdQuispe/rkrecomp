package main

import (
	"errors"
	"slices"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Count edges by BM vertex index, within one draw surface. A UV split,
// hard normal, material change or separate costume part is a boundary even
// when its two sides have exactly the same position in the rest pose.
// Work on the final topology so every inserted point on either lip is fixed.
func seamWeights(tris [][3]int, vertices int) []float32 {
	counts := make(map[[2]int]int, len(tris)*2)
	for _, tri := range tris {
		for j, a := range tri {
			b := tri[(j+1)%3]
			counts[[2]int{min(a, b), max(a, b)}]++
		}
	}
	weights := make([]float32, vertices)
	for i := range weights {
		weights[i] = 1
	}
	for edge, n := range counts {
		if n != 2 {
			weights[edge[0]], weights[edge[1]] = 0, 0
		}
	}
	// Feather one ring toward the interior, without moving the seam itself.
	for _, tri := range tris {
		if min(weights[tri[0]], weights[tri[1]], weights[tri[2]]) == 0 {
			for _, v := range tri {
				weights[v] = min(weights[v], .5)
			}
		}
	}
	return weights
}

// The uploader expands triangle corners in draw order. Attach a static weight to each
// corner in the unused second UV channel; animation only updates positions
// and normals. The mesh owns this VBO and releases it with its other buffers.
func attachSeamWeights(model rl.Model, parts []rkassets.CostumePart) error {
	mats := model.GetMaterials()
	if !slices.ContainsFunc(mats, func(m rl.Material) bool { return m.Params[3] >= lameFinish }) {
		return nil
	}
	var coords [][2]float32
	for _, part := range parts {
		m := part.Mesh
		for _, s := range m.Surfaces {
			tris := m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount]
			weights := seamWeights(tris, len(m.Positions))
			for _, tri := range tris {
				for _, v := range tri {
					coords = append(coords, [2]float32{weights[v], 0})
				}
			}
		}
	}
	const uv2 = 5 // raylib's vertexTexCoord2 attribute and mesh VBO slot
	ids := meshMaterialIDs(model)
	for i, mesh := range model.GetMeshes() {
		n := int(mesh.VertexCount)
		if n > len(coords) {
			return errors.New("topología de dibujo distinta de la malla de relieve")
		}
		data := coords[:n]
		coords = coords[n:]
		if mats[ids[i]].Params[3] < lameFinish || n == 0 {
			continue
		}
		if mesh.VboID == nil || !rl.EnableVertexArray(mesh.VaoID) {
			return errors.New("no se pudo asociar el relieve a la malla")
		}
		id := rl.LoadVertexBuffer(data, false)
		if id == 0 {
			rl.DisableVertexArray()
			return errors.New("no se pudo cargar el peso de las costuras")
		}
		unsafe.Slice(mesh.VboID, uv2+1)[uv2] = id
		rl.EnableVertexBuffer(id)
		rl.SetVertexAttribute(uv2, 2, rl.Float, false, 0, 0)
		rl.EnableVertexAttribute(uv2)
		rl.DisableVertexArray()
		rl.DisableVertexBuffer()
	}
	if len(coords) != 0 {
		return errors.New("faltan vértices en la malla de relieve")
	}
	return nil
}
