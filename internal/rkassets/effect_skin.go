package rkassets

import (
	"encoding/binary"
	"errors"
	"image"
	"math"
	"path"
	"strings"
)

type EffectSkin struct {
	Texture string
	Strip   *image.NRGBA
	Frames  int
	Seconds float32
	order   []int
}

func (s *EffectSkin) Duration() float32 { return float32(len(s.order)) * s.Seconds }
func (s *EffectSkin) Frame(age float32) int {
	if s.Frames == 1 || !(age > 0) {
		return 0
	}
	n := math.Mod(float64(age)/float64(s.Seconds), float64(len(s.order)))
	if !(n >= 0 && n < float64(len(s.order))) {
		return 0
	}
	return s.order[int(n)]
}

var effectSurfaces = map[string]string{
	"modelssv/effects/spine/spine":           "glass",
	"modelssv/effects/magehold/curst":        "curst",
	"modelssv/effects/magebackhold/backhold": "curst",
	"modelssv/effects/smithboom/smithboom00": "smithboom00",
	"modelssv/effects/hpcharge/hpcharge":     "charge",
}

// Some standalone effects have no INI. The mage's Rebirth and the archer's
// Ray both specify a different base texture in their WTEX reference.
func (p *XFS2) ReadEffect(name string) (*EffectModel, *EffectSkin, error) {
	name = assetName(name)
	raw, err := p.ReadFile(name + ".mdl")
	if err != nil {
		return nil, nil, err
	}
	model, err := ReadEffectModel(raw)
	if err != nil {
		return nil, nil, err
	}
	texture := name + ".tex"
	// Some v292 effects omit WTEX or retain an authoring path under
	// Mdl/test. Keep those bindings local to the model's own directory.
	if surface := effectSurfaces[name]; surface != "" {
		texture = path.Join(path.Dir(name), surface+".tex")
	} else if p.HasFile(name + ".ini") {
		ini, err := p.ReadFile(name + ".ini")
		if err != nil {
			return nil, nil, err
		}
		c := cursor{data: ini}
		if string(c.take(4)) != "WTEX" || c.count(1) != 1 || string(c.take(4)) != "DFNM" {
			return nil, nil, errors.New("efecto sin textura WTEX")
		}
		texture = assetName(c.text())
		if c.err != nil || path.Dir(texture) != path.Dir(name) || !strings.HasSuffix(texture, ".tex") {
			return nil, nil, errors.New("ruta de efecto inválida")
		}
	}
	skin, err := p.ReadEffectSkin(texture)
	if err != nil {
		return nil, nil, err
	}
	return model, skin, nil
}

func (p *XFS2) ReadEffectSkin(ref string) (*EffectSkin, error) {
	raw, err := p.ReadFile(ref)
	if err != nil {
		return nil, err
	}
	w, h, err := texture4Size(raw)
	if err != nil {
		return nil, err
	}
	count := int(binary.LittleEndian.Uint32(raw[32:]))
	if count < 1 || count > 256 || h*count > 8192 || w*h*count > 1<<23 {
		return nil, errors.New("efecto TEX demasiado grande")
	}
	if count == 1 {
		img, err := ReadTexture4(raw)
		if err != nil {
			return nil, err
		}
		return &EffectSkin{Texture: ref, Strip: img, Frames: 1}, nil
	}
	strip, n, err := ReadRGBAFrameStrip(raw)
	if err != nil {
		return nil, err
	}
	c := cursor{data: raw[40+len(strip.Pix):]}
	if string(c.take(8)) != "ANIMADAT" || c.count(1) != 1 {
		return nil, errors.New("falta animación TEX")
	}
	c.take(32)
	step := c.float32()
	length := c.count(4096)
	if !(step > 0 && step <= 5) || length < 1 {
		return nil, errors.New("duración TEX inválida")
	}
	order := make([]int, length)
	for i := range order {
		order[i] = c.count(n - 1)
	}
	if c.err != nil {
		return nil, c.err
	}
	return &EffectSkin{Texture: ref, Strip: strip, Frames: n, Seconds: step, order: order}, nil
}
