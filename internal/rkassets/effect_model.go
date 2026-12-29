package rkassets

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
)

// V010 MDL effects in ModelsSV use a morph mesh and a separate animation
// list. In particular the last pose of Rebirth001 is referenced twice.
type EffectModel struct {
	Frames  [][][3]float32
	Corners []EffectVertex
	Order   []int
	Seconds float32
}
type EffectVertex struct {
	Index int
	U, V  float32
}

func (m *EffectModel) Duration() float32 { return m.Seconds * float32(len(m.Order)) }

// Sample clamps at the last key. A looping effect wraps its clock at the
// caller. No new geometry is allocated when interpolating an animation.
func (m *EffectModel) Sample(seconds float32) (a, b [][3]float32, mix float32) {
	t := max(0, min(seconds/m.Seconds, float32(len(m.Order)-1)))
	if !(t >= 0) {
		t = 0
	}
	frame := int(t)
	return m.Frames[m.Order[frame]], m.Frames[m.Order[min(frame+1, len(m.Order)-1)]], t - float32(frame)
}

func ReadEffectModel(data []byte) (*EffectModel, error) {
	bad := errors.New("modelo de efecto MDAT V010 inválido")
	c := cursor{data: data}
	tag := func(name string) bool { return string(c.take(len(name))) == name }
	chunk := func(name string, n int) bool { return tag(name) && c.count(n) == n && c.err == nil }
	if len(data) > 16<<20 || !tag("MDATV010") || c.count(255)&16 == 0 || !chunk("IVTX", 4) {
		return nil, bad
	}
	vertices := c.count(8192)
	if vertices == 0 || !chunk("IFRM", 4) {
		return nil, bad
	}
	frames := c.count(512)
	if frames == 0 || vertices*frames > 1<<19 || !chunk("AV17", vertices*frames*8) {
		return nil, bad
	}
	packed := c.take(vertices * frames * 8)
	if !chunk("AFIN", frames*24) {
		return nil, bad
	}
	limits := cursor{data: c.take(frames * 24)}
	if !chunk("AMMV", vertices*12) {
		return nil, bad
	}
	c.take(vertices * 12)
	if !chunk("AVMK", vertices*4) {
		return nil, bad
	}
	c.take(vertices * 4)
	if !chunk("IMIP", 4) || c.count(1) != 1 || !chunk("FMIP", 128) {
		return nil, bad
	}
	c.take(128)
	if !chunk("IPOL", 4) {
		return nil, bad
	}
	triangles := c.count(16384)
	if triangles < 1 || len(c.data) < triangles*44 {
		return nil, bad
	}
	corners := make([]EffectVertex, triangles*3)
	textureIDs := make([]int, len(corners))
	for i := range triangles {
		if !tag("MDP2") || c.count(3) != 3 {
			return nil, bad
		}
		for j := i * 3; j < (i+1)*3; j++ {
			corners[j].Index = c.count(vertices - 1)
			textureIDs[j] = c.count(65535)
		}
		c.take(12)
	}
	textures := c.count(65536)
	if textures < 1 || !chunk("TXV2", textures*52) {
		return nil, bad
	}
	coords := c.take(textures * 52)
	// The material, collision, attachment and patch tables are not drawn.
	// Read the tagged scale and centre after them, before the default clip.
	if k := bytes.LastIndex(c.data, []byte("STXW")); k >= 0 {
		c.take(k)
	}
	if !chunk("STXW", 4) {
		return nil, bad
	}
	width := c.count(65536)
	if !chunk("STXH", 4) {
		return nil, bad
	}
	height := c.count(65536)
	if width < 1 || height < 1 {
		return nil, bad
	}
	c.take(4)
	scale := [3]float32{c.float32(), c.float32(), c.float32()}
	center := [3]float32{c.float32(), c.float32(), c.float32()}
	if k := bytes.LastIndex(c.data, []byte("ADAT")); k >= 0 {
		c.take(k)
	}
	if !tag("ADAT") || c.count(1) != 1 {
		return nil, bad
	}
	c.take(32)
	step := c.float32()
	count := c.count(8192)
	if !(step > 0 && step <= 5) || count < 1 || len(c.data) != 4*count+16 {
		return nil, bad
	}
	m := &EffectModel{Seconds: step, Order: make([]int, count), Corners: corners, Frames: make([][][3]float32, frames)}
	for i := range m.Order {
		m.Order[i] = c.count(frames - 1)
	}
	if c.err != nil {
		return nil, c.err
	}
	for i, id := range textureIDs {
		if id >= textures {
			return nil, bad
		}
		uv := coords[id*52+12:]
		u := float32(int32(binary.LittleEndian.Uint32(uv))) / float32(width)
		v := float32(int32(binary.LittleEndian.Uint32(uv[4:]))) / float32(height)
		if u < -16 || u > 16 || v < -16 || v > 16 {
			return nil, bad
		}
		corners[i].U, corners[i].V = u, v
	}
	positions := make([][3]float32, frames*vertices)
	for i := range m.Frames {
		m.Frames[i] = positions[i*vertices : (i+1)*vertices]
		var bounds [6]float32
		for k := range bounds {
			bounds[k] = limits.float32()
		}
		for j := range m.Frames[i] {
			v := packed[8*(i*vertices+j):]
			for k := range 3 {
				val := float32(int16(binary.LittleEndian.Uint16(v[2*k:])))*scale[k] + center[k]
				// Allow one quantisation step on either side of an authored AABB.
				tolerance := float32(math.Abs(float64(scale[k]))) + .00001
				if !(val >= -1000 && val <= 1000 && tolerance < 1 && bounds[k] <= bounds[k+3] && val >= bounds[k]-tolerance && val <= bounds[k+3]+tolerance) {
					return nil, bad
				}
				m.Frames[i][j][k] = val
			}
		}
	}
	if limits.err != nil {
		return nil, limits.err
	}
	return m, nil
}
