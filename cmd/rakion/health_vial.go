package main

import (
	"errors"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Both healing objects use vertex paint and store emission and polish in UV.
type relicFinish struct {
	r, g, b      uint8
	emit, polish float32
}

type relicMesh struct {
	positions, normals, coords []float32
	colors                     []uint8
}

func (m *relicMesh) triangle(a, b, c rl.Vector3, f relicFinish) {
	n := rl.Vector3Normalize(rl.Vector3CrossProduct(rl.Vector3Subtract(b, a), rl.Vector3Subtract(c, a)))
	for _, v := range [...]rl.Vector3{a, b, c} {
		m.positions = append(m.positions, v.X, v.Y, v.Z)
		m.normals = append(m.normals, n.X, n.Y, n.Z)
		m.coords = append(m.coords, f.emit, f.polish)
		m.colors = append(m.colors, f.r, f.g, f.b, 255)
	}
}

func (m *relicMesh) quad(a, b, c, d rl.Vector3, f relicFinish) {
	m.triangle(a, b, c, f)
	m.triangle(a, c, d, f)
}

func newHealthVial() (rl.Model, error) {
	emerald := relicFinish{20, 158, 83, .36, .80}
	brass := relicFinish{182, 132, 74, 0, .92}
	iron := relicFinish{58, 53, 61, 0, .68}
	enamel := relicFinish{9, 62, 41, .16, .74}
	seam := relicFinish{77, 233, 139, .94, .52}
	ivory := relicFinish{204, 255, 221, 1.05, .5}
	var m relicMesh
	// Four broad windows separated by narrow corner facets. Each band
	// describes the finish of the bevel leading up to it.
	outline := [...][2]float32{{-.66, 1}, {.66, 1}, {1, .66}, {1, -.66}, {.66, -1}, {-.66, -1}, {-1, -.66}, {-1, .66}}
	type band struct {
		y, radius float32
		f         relicFinish
	}
	bands := [...]band{
		{.13, .106, iron}, {.16, .143, brass}, {.19, .15, iron}, {.202, .15, seam},
		{.223, .146, brass}, {.27, .175, emerald}, {.49, .175, emerald}, {.56, .105, emerald},
		{.574, .11, brass}, {.598, .112, iron}, {.61, .112, seam}, {.63, .12, brass},
		{.656, .119, iron}, {.677, .096, brass}, {.68, .072, iron}, {.705, .051, emerald},
	}
	vertex := func(b band, i int) rl.Vector3 {
		p := outline[i%len(outline)]
		return rl.NewVector3(b.radius*p[0], b.y, b.radius*p[1])
	}
	base, lid := bands[0], bands[len(bands)-1]
	for i := range outline {
		m.triangle(rl.NewVector3(0, base.y, 0), vertex(base, i+1), vertex(base, i), iron)
		for k, b := range bands[1:] {
			m.quad(vertex(bands[k], i), vertex(bands[k], i+1), vertex(b, i+1), vertex(b, i), b.f)
		}
		m.triangle(rl.NewVector3(0, lid.y, 0), vertex(lid, i), vertex(lid, i+1), seam)
	}
	for _, dir := range [...][2]float32{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
		// Inlaid lozenge and luminous cross on all four windows.
		at := func(x, y, depth float32) rl.Vector3 {
			return rl.NewVector3(dir[0]*depth+dir[1]*x, .38+y, dir[1]*depth-dir[0]*x)
		}
		diamond := func(w, h, depth float32, f relicFinish) {
			m.quad(at(-w, 0, depth), at(0, -h, depth), at(w, 0, depth), at(0, h, depth), f)
		}
		diamond(.109, .109, .176, brass)
		diamond(.098, .098, .177, enamel)
		bar := func(x, y, w, h float32) {
			m.quad(at(x, y, .178), at(x+w, y, .178), at(x+w, y+h, .178), at(x, y+h, .178), ivory)
		}
		bar(-.019, -.064, .038, .128)
		bar(-.064, -.019, .045, .038)
		bar(.019, -.019, .045, .038)
	}
	return m.upload()
}

func (m *relicMesh) upload() (rl.Model, error) {
	model, err := m.uploadPainted()
	if err == nil {
		model.GetMaterials()[0].Params[3] = -14 // Health vial finish in shadeSurface.
	}
	return model, err
}

func (m *relicMesh) uploadPainted() (rl.Model, error) {
	mesh := rl.Mesh{VertexCount: int32(len(m.positions) / 3), TriangleCount: int32(len(m.positions) / 9),
		Vertices: &m.positions[0], Normals: &m.normals[0], Colors: &m.colors[0], Texcoords: &m.coords[0]}
	var pin runtime.Pinner
	pin.Pin(mesh.Vertices)
	pin.Pin(mesh.Normals)
	pin.Pin(mesh.Colors)
	pin.Pin(mesh.Texcoords)
	rl.UploadMesh(&mesh, false)
	mesh.Vertices, mesh.Normals, mesh.Colors, mesh.Texcoords = nil, nil, nil, nil
	pin.Unpin()
	model := rl.LoadModelFromMesh(mesh)
	if mesh.VaoID == 0 || !rl.IsModelValid(model) {
		rl.UnloadModel(model)
		return rl.Model{}, errors.New("no se pudo subir la malla con color por vértice")
	}
	return model, nil
}
