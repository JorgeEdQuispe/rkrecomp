package rkassets

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

type propMesh struct {
	path     string
	textures map[string]string
}

type worldProp struct {
	source    string
	transform bindMatrix
	visible   []propMesh
	brushes   []string
}

// MISF identifies the source SMC. The serialized instance's MSHI and BRSI
// blocks give the actual visual meshes, texture bindings and collision meshes.
func readWorldProp(c *cursor, names []string, p brushPlacement) (worldProp, error) {
	var prop worldProp
	version := string(c.take(4))
	if version != "MI03" && version != "MI3A" {
		return prop, errors.New("versión de instancia WLD no admitida")
	}
	c.expect("MISF")
	prop.source = dictionaryName(c, names)
	c.skipString()
	c.take(4)
	scale := [3]float32{c.float32(), c.float32(), c.float32()}
	for i, row := range p.matrix {
		for j, r := range row {
			prop.transform[i][j] = r * scale[j]
		}
		prop.transform[i][3] = p.position[i]
	}
	c.take(4) // instance color
	c.expect("MSHI")
	for range c.count(256) {
		c.expect("MESH")
		m := propMesh{path: dictionaryName(c, names), textures: map[string]string{}}
		c.expect("MITS")
		for range c.count(256) {
			c.expect("TITX")
			path := dictionaryName(c, names)
			m.textures[strings.ToLower(c.text())] = path
		}
		prop.visible = append(prop.visible, m)
	}
	if version == "MI3A" {
		c.expect("BRSI")
		for range c.count(256) {
			c.expect("MESH")
			prop.brushes = append(prop.brushes, dictionaryName(c, names))
		}
	}
	c.expect("SKEL")
	return prop, c.err
}

type PropGeometry struct {
	Visible, Solid            []CostumePart
	Crystals                  []CrystalProp
	Instances, SolidInstances int
}

// Keep the opaque core and transparent shell of each floating Tomb gem on
// one pivot. Its stone plinth is a separate, stationary brush instance.
type CrystalProp struct {
	Origin [3]float32
	Parts  []CostumePart
}

// These v292 scenery models have no BRSI mesh. Use their placed solid
// surfaces, rather than a bounding box spanning foliage or door openings.
func propSurfaceObstacle(source string, alpha AlphaMode) bool {
	dir := path.Dir(source)
	switch dir {
	case "modelssv/objects/castle/c_ironbars":
		return true // the cutout sheet is a grate
	case "modelssv/objects/castle/c_wall_p", "modelssv/objects/castle/c_wall",
		"modelssv/objects/anothertomb/refin",
		"modelssv/objects/castle/c_m_p",
		"modelssv/objects/altar/altar_pillar", "modelssv/objects/altar/altar_door_pillar",
		"modelssv/objects/altar/altar2_dr_p", "modelssv/objects/altar/altar3_dr_p",
		"modelssv/objects/gravity/g_pillar",
		"modelssv/objects/icefield/green_build01", "modelssv/objects/icefield/green_build01b",
		"modelssv/objects/icefield/green_build01c", "modelssv/objects/icefield/green_build01d",
		"modelssv/objects/icefield/rock01", "modelssv/objects/icefield/rock02",
		"modelssv/objects/stageg/g_point",
		"modelssv/objects/ko/rock01", "modelssv/objects/ko/tree02", "modelssv/objects/ko/tree03":
		return alpha == Opaque
	}
	return strings.HasPrefix(dir, "modelssv/objects/icefield/tree/") && alpha == Opaque
}

func (a *Arena) ReadProps(models *XFS2) (*PropGeometry, error) {
	result := &PropGeometry{Instances: len(a.props)}
	cache := map[string]*Mesh{}
	placed := func(path string, t bindMatrix, visible bool) (*Mesh, error) {
		m := cache[path]
		if m == nil {
			data, err := models.ReadFile(path)
			if err != nil {
				return nil, err
			}
			m, err = ReadMesh16(data)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			cache[path] = m
		}
		// A reflected placement reverses a triangle's front face. Keep the
		// original winding in world space without mutating the cached mesh.
		out := *m
		x := t.direction([3]float32{1, 0, 0})
		y := t.direction([3]float32{0, 1, 0})
		z := t.direction([3]float32{0, 0, 1})
		if visible && dot(cross(x, y), z) < 0 {
			out.Triangles = slices.Clone(m.Triangles)
			for i, tri := range out.Triangles {
				out.Triangles[i] = [3]int{tri[0], tri[2], tri[1]}
			}
		}
		out.Normals = nil
		if visible && len(m.Normals) > 0 {
			// The instance matrix is rotation times axis scale. Its inverse
			// transpose divides each column by its squared length.
			normals := t
			for j := 0; j < 3; j++ {
				column := [3]float32{t[0][j], t[1][j], t[2][j]}
				length2 := dot(column, column)
				if length2 > 0 {
					for i := range normals {
						normals[i][j] /= length2
					}
				}
			}
			out.Normals = make([][3]float32, len(m.Normals))
			for i, n := range m.Normals {
				out.Normals[i] = unit(normals.direction(n))
			}
		}
		out.Positions = make([][3]float32, len(m.Positions))
		for i, v := range m.Positions {
			out.Positions[i] = t.point(v)
		}
		return &out, nil
	}
	for _, p := range a.props {
		before := len(result.Solid)
		crystal := p.source == "modelssv/objects/tomb/a1_ob4_1/a1_ob4_1.smc"
		placement := p.transform
		if crystal {
			result.Crystals = append(result.Crystals, CrystalProp{Origin: placement.point([3]float32{})})
			placement[0][3], placement[1][3], placement[2][3] = 0, 0, 0
		}
		for _, v := range p.visible {
			mesh, err := placed(v.path, placement, true)
			if err != nil {
				return nil, err
			}
			part := CostumePart{Mesh: mesh, Textures: v.textures}
			if crystal {
				gem := &result.Crystals[len(result.Crystals)-1]
				gem.Parts = append(gem.Parts, part)
				continue
			}
			result.Visible = append(result.Visible, part)
			if len(p.brushes) == 0 {
				for _, s := range mesh.Surfaces {
					if s.TriangleCount > 0 && propSurfaceObstacle(p.source, s.Visibility.Alpha) {
						solid := &Mesh{
							Positions: mesh.Positions,
							Triangles: mesh.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount],
							Surfaces:  []Surface{{TriangleCount: s.TriangleCount}},
						}
						result.Solid = append(result.Solid, CostumePart{Mesh: solid})
					}
				}
			}
		}
		if len(p.brushes) > 0 || len(result.Solid) != before {
			result.SolidInstances++
		}
		for _, path := range p.brushes {
			mesh, err := placed(path, p.transform, false)
			if err != nil {
				return nil, err
			}
			mesh.UVMaps = nil
			mesh.Surfaces = []Surface{{TriangleCount: len(mesh.Triangles)}}
			result.Solid = append(result.Solid, CostumePart{Mesh: mesh})
		}
	}
	return result, nil
}
