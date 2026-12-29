// Package rkassets reads loose resources from a local game installation.
package rkassets

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"path"
)

// Mesh is the static geometry of the first (most detailed) SKA mesh LOD.
// Material, skeleton and animation data are not needed to inspect its shape.
type Mesh struct {
	Positions [][3]float32
	Normals   [][3]float32
	Triangles [][3]int
	UVMaps    [][][2]float32
	Surfaces  []Surface
	BoneNames []string
	Weights   [][]boneWeight
}

type boneWeight struct {
	bone   int
	weight float32
}

// HasFlexibleWeights reports whether a visible vertex uses one of the
// accessory joints. A skeleton can also declare unused attachment bones.
func (m *Mesh) HasFlexibleWeights() bool {
	for _, weights := range m.Weights {
		for _, w := range weights {
			if w.weight > 0 && isFlexJoint(m.BoneNames[w.bone]) {
				return true
			}
		}
	}
	return false
}

type bonePalette struct {
	first, span int
	bones       []byte
}
type Surface struct {
	FirstTriangle, TriangleCount int
	Texture                      string
	UVMap                        int
	Visibility                   SurfaceVisibility
}

type SurfaceVisibility struct {
	Alpha        AlphaMode
	DoubleSided  bool
	FullBright   bool
	Transparency uint8 // 0 is the default fully opaque material color
}

type AlphaMode uint8

const (
	DefaultAlpha AlphaMode = iota // no BM shader declaration (e.g. WLD brushes)
	Opaque
	Cutout
	Additive
	Translucent
	Modulate // WLD shade applied to the colour already behind a portal
)

func (a AlphaMode) Blended() bool { return a == Additive || a == Translucent || a == Modulate }

type cursor struct {
	data []byte
	err  error
}

func (c *cursor) take(n int) []byte {
	if c.err != nil {
		return nil
	}
	if n < 0 || n > len(c.data) {
		c.err = errors.New("datos de malla truncados")
		return nil
	}
	block := c.data[:n]
	c.data = c.data[n:]
	return block
}

func (c *cursor) count(limit int) int {
	b := c.take(4)
	if b == nil {
		return 0
	}
	value := binary.LittleEndian.Uint32(b)
	if uint64(value) > uint64(limit) {
		c.err = errors.New("cantidad fuera de rango en la malla")
		return 0
	}
	return int(value)
}

func (c *cursor) skipString()  { c.take(c.count(len(c.data))) }
func (c *cursor) text() string { return string(c.take(c.count(len(c.data)))) }

func (c *cursor) float32() float32 {
	b := c.take(4)
	if b == nil {
		return 0
	}
	v := math.Float32frombits(binary.LittleEndian.Uint32(b))
	if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
		c.err = errors.New("valor no finito")
	}
	return v
}

// ReadMesh16 reads the MESH v16 layout used for loose Rakion .bm files.
// Indices are uint16 and relative to each surface, not the whole LOD.
func ReadMesh16(data []byte) (*Mesh, error) {
	c := cursor{data: data}
	if string(c.take(4)) != "MESH" {
		return nil, errors.New("falta la firma MESH")
	}
	version := c.count(math.MaxInt32)
	if version != 16 {
		return nil, fmt.Errorf("versión BM %d; el lector admite la 16", version)
	}
	c.take(4) // Stored file size.
	if c.count(1024) == 0 {
		return nil, errors.New("la malla no contiene niveles de detalle")
	}
	vertices, uvMaps, surfaces := c.count(2_000_000), c.count(64), c.count(65536)
	weightMaps, morphs, packedWeights := c.count(65536), c.count(65536), c.count(vertices)
	c.skipString()
	c.take(8) // LOD distance and flags.
	positions := cursor{data: c.take(vertices * 12)}
	normals := cursor{data: c.take(vertices * 12)}
	if c.err != nil {
		return nil, c.err
	}
	m := Mesh{Positions: make([][3]float32, vertices), Normals: make([][3]float32, vertices)}
	for i := range m.Positions {
		for axis := range m.Positions[i] {
			m.Positions[i][axis] = positions.float32()
			m.Normals[i][axis] = normals.float32()
		}
	}
	if err := errors.Join(positions.err, normals.err); err != nil {
		return nil, err
	}
	for range uvMaps {
		c.skipString()
		uvData := cursor{data: c.take(vertices * 8)}
		if c.err != nil {
			return nil, c.err
		}
		coords := make([][2]float32, vertices)
		for i := range coords {
			coords[i] = [2]float32{uvData.float32(), uvData.float32()}
		}
		if uvData.err != nil {
			return nil, uvData.err
		}
		m.UVMaps = append(m.UVMaps, coords)
	}
	var palettes []bonePalette
	for range surfaces {
		c.skipString()
		c.take(4)
		first := c.count(vertices)
		span := c.count(vertices - first)
		count := c.count(2_000_000 - len(m.Triangles))
		surface := Surface{FirstTriangle: len(m.Triangles), TriangleCount: count}
		indices := c.take(count * 6)
		if c.err != nil {
			return nil, c.err
		}
		for range count {
			var triangle [3]int
			for i := range triangle {
				v := int(binary.LittleEndian.Uint16(indices))
				if v >= span {
					return nil, errors.New("índice fuera de la superficie")
				}
				triangle[i] = first + v
				indices = indices[2:]
			}
			m.Triangles = append(m.Triangles, triangle)
		}
		palettes = append(palettes, bonePalette{first, span, c.take(c.count(len(c.data)))})
		if c.count(1) == 1 {
			textures := c.count(4096)
			uvParams := c.count(4096)
			colors, floats := c.count(4096), c.count(4096)
			shader := path.Base(assetName(c.text()))
			for i := range textures {
				texture := c.text()
				if i == 0 {
					surface.Texture = texture
				}
			}
			if uvParams > 0 {
				surface.UVMap = c.count(math.MaxInt32)
				c.take((uvParams - 1) * 4)
			}
			params := c.take((colors + floats) * 4)
			if colors > 0 && params != nil {
				// Packed COLOR is 0xRRGGBBAA, little endian in the BM.
				surface.Visibility.Transparency = 255 - params[0]
			}
			flags := c.count(math.MaxUint32)
			surface.Visibility.DoubleSided = flags&1 != 0
			surface.Visibility.FullBright = flags&2 != 0
			switch shader {
			case "base.sha", "multilayer.sha":
				surface.Visibility.Alpha = Opaque
				if surface.Visibility.Transparency != 0 {
					surface.Visibility.Alpha = Translucent
				}
			case "basetransparent.sha":
				surface.Visibility.Alpha = Cutout
			case "add.sha":
				surface.Visibility.Alpha = Additive
			case "translucent.sha":
				surface.Visibility.Alpha = Translucent
			}
		}
		m.Surfaces = append(m.Surfaces, surface)
		if c.err != nil {
			return nil, c.err
		}
	}
	if len(m.Triangles) == 0 {
		return nil, errors.New("la primera malla no contiene triángulos")
	}
	if weightMaps != 0 {
		m.Weights = make([][]boneWeight, vertices)
	}
	for bone := range weightMaps {
		m.BoneNames = append(m.BoneNames, c.text())
		for range c.count(vertices) {
			v := c.count(vertices - 1)
			w := c.float32()
			if c.err != nil || w < 0 {
				return nil, errors.New("peso de vértice BM inválido")
			}
			if packedWeights == 0 && w > 0 {
				m.Weights[v] = append(m.Weights[v], boneWeight{bone, w})
			}
		}
	}
	for range morphs {
		c.skipString()
		c.take(4)
		c.take(c.count(vertices) * 28)
	}
	if packedWeights != 0 {
		raw := c.take(packedWeights * 8)
		if packedWeights != vertices || weightMaps == 0 || c.err != nil {
			return nil, errors.New("tabla de pesos BM inválida")
		}
		for _, p := range palettes {
			for i := p.first; i < p.first+p.span; i++ {
				entry := raw[i*8 : i*8+8]
				var weights []boneWeight
				for j, w := range entry[4:] {
					if w == 0 {
						continue
					}
					index := int(entry[j])
					if index >= len(p.bones) || int(p.bones[index]) >= weightMaps {
						return nil, errors.New("índice de hueso BM inválido")
					}
					weights = append(weights, boneWeight{int(p.bones[index]), float32(w) / 255})
				}
				m.Weights[i] = weights
			}
		}
	}
	if c.err != nil {
		return nil, c.err
	}
	return &m, nil
}
