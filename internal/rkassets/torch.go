package rkassets

import (
	"bytes"
	"encoding/binary"
	"math"
)

type WorldTorch struct {
	Center        [3]float32
	Width, Height float32
	Texture       string
}

// ModelHolder2 is the animated MDL effect, distinct from the solid SMC
// fixture. Match its bound model AND skin: teleport rings use this entity too.
func readWorldTorch(data []byte, names []string, pos [3]float32) (WorldTorch, bool) {
	var torch WorldTorch
	c := cursor{data: data}
	if c.count(9) != 3 {
		return torch, false
	}
	c.take(16 + 9*4) // entity state and instance rotation
	model := dictionaryName(&c, names)
	var width, height, centerY float32
	switch model {
	case "modelssv/mdl/fire/001.mdl", "modelssv/mdl/fire2/001.mdl":
		width, height = 2.5, 2.5 // centred quad, AFIN bounds in 001.mdl
	case "modelssv/mdl/fire/fire.mdl":
		width, height, centerY = .22514, .30108, .15057 // pivot at the foot
	default:
		return torch, false
	}
	c.expect("ANOB")
	c.take(16)
	c.expect("MODT")
	c.take(8)
	sx, sy := c.float32(), c.float32()
	c.take(8)
	c.expect("MTEX")
	texture := dictionaryName(&c, names)
	switch texture {
	case "modelssv/mdl/fire/fire-1.tex", "modelssv/mdl/fire2/fire-1.tex",
		"modelssv/mdl/fire/fire01.tex", "modelssv/mdl/fire/fire02.tex", "modelssv/mdl/fire/fire03.tex":
	default:
		return torch, false
	}
	width *= float32(math.Abs(float64(sx)))
	height *= float32(math.Abs(float64(sy)))
	if c.err != nil || !(width > 0 && width < 100 && height > 0 && height < 100) {
		return torch, false
	}
	pos[1] += centerY * sy
	return WorldTorch{pos, width, height, texture}, true
}

// The torch strips have a single sequential ANIMADAT animation. The two
// versions of fire-1.tex have different authored frame durations.
func TorchFrameSeconds(data []byte, frames int) (float64, bool) {
	i := bytes.LastIndex(data, []byte("ANIMADAT"))
	if i < 0 || len(data)-i < 52 || int(binary.LittleEndian.Uint32(data[i+48:])) != frames {
		return 0, false
	}
	seconds := math.Float32frombits(binary.LittleEndian.Uint32(data[i+44:]))
	return float64(seconds), seconds > 0 && seconds <= 1
}
