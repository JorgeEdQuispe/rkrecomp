package rkassets

import (
	"bytes"
	"encoding/binary"
	"math"
	"slices"
	"testing"
)

const prayerRef = "modelssv/effects/chaos/mage/swing_invincible/rebirth001.mdl"

func TestV292EffectModels(t *testing.T) {
	p := v292Pack(t, "ModelsSV")
	for _, sample := range []struct {
		name                              string
		poses, vertices, triangles, steps int
		seconds                           float32
	}{
		{"mage/swing_invincible/rebirth001", 60, 96, 48, 61, .02},
		{"mage/swing_invincible/rebirth002", 1, 4, 2, 1, .1},
		{"mage/swing_invincible/rebirth003", 1, 4, 2, 1, .1},
		{"mage/shield/shield", 1, 27, 39, 1, .1},
		{"mage/chaosmagefireball/magefireball", 10, 108, 48, 10, .05},
		{"battlebow/swing_invincible/ray", 1, 162, 180, 1, .1},
		{"transformation/transformation/spin/spin", 10, 195, 180, 10, .1},
		{"transformation/transformation/ray/ray", 1, 96, 48, 1, .1},
	} {
		raw, err := p.ReadFile("modelssv/effects/chaos/" + sample.name + ".mdl")
		if err != nil {
			t.Fatal(err)
		}
		m, err := ReadEffectModel(raw)
		if err != nil {
			t.Fatal(sample.name, err)
		}
		if len(m.Order) != sample.steps || len(m.Corners) != sample.triangles*3 || len(m.Frames) != sample.poses || len(m.Frames[0]) != sample.vertices || m.Seconds != sample.seconds {
			t.Fatalf("%s: %d frames %d keys at %.3f", sample.name, len(m.Frames), len(m.Order), m.Seconds)
		}
		for i, frame := range m.Order {
			if frame != min(i, sample.poses-1) {
				t.Fatal("frame", i, frame)
			}
		}
		a, b, tween := m.Sample(.5 * m.Seconds)
		if sample.poses > 1 && (!slices.Equal(a, m.Frames[0]) || !slices.Equal(b, m.Frames[1]) || tween != .5) {
			t.Fatal("bad interpolation")
		}
		last, _, mix := m.Sample(m.Duration() + 20)
		if !slices.Equal(last, m.Frames[len(m.Frames)-1]) || mix != 0 {
			t.Fatal("missed last pose")
		}
	}
}

func TestV292EffectModelInvalid(t *testing.T) {
	b, err := v292Pack(t, "ModelsSV").ReadFile(prayerRef)
	if err != nil {
		t.Fatal(err)
	}
	for _, end := range []int{0, 12, 40, 240, 1024, len(b) - 1} {
		if _, err := ReadEffectModel(b[:end]); err == nil {
			t.Fatal("accepted cut at", end)
		}
	}
	for _, key := range []struct {
		tag    string
		offset int
		value  uint32
	}{
		{"IVTX", 8, 0}, {"IFRM", 8, 1 << 30}, {"AV17", 4, 100}, {"AFIN", 8, math.Float32bits(float32(math.NaN()))},
		{"MDP2", 8, 96}, {"MDP2", 12, 96}, {"TXV2", 20, 0xffffffff >> 1}, {"STXW", 8, 0}, {"STXH", 16, math.Float32bits(float32(math.Inf(1)))}, {"ADAT", 40, 0}, {"ADAT", 48, 60},
	} {
		data := bytes.Clone(b)
		at := bytes.Index(data, []byte(key.tag)) + key.offset
		binary.LittleEndian.PutUint32(data[at:], key.value)
		if _, err := ReadEffectModel(data); err == nil {
			t.Fatal("accepted", key)
		}
	}
}

func TestV292EffectSkins(t *testing.T) {
	p := v292Pack(t, "ModelsSV")
	for _, sample := range []struct {
		name         string
		frames, side int
		seconds      float32
	}{
		{"mage/swing_invincible/rebirth001", 24, 64, .03},
		{"mage/swing_invincible/rebirth002", 1, 128, 0},
		{"mage/swing_invincible/rebirth003", 20, 64, .06},
		{"mage/shield/shield", 20, 64, .05},
		{"mage/chaosmagefireball/magefireball", 1, 256, 0},
		{"battlebow/swing_invincible/ray", 30, 64, .05},
		{"transformation/transformation/spin/spin", 18, 64, .08},
		{"transformation/transformation/ray/ray", 17, 128, .06},
	} {
		m, s, err := p.ReadEffect("modelssv/effects/chaos/" + sample.name)
		if err != nil {
			t.Fatal(sample.name, err)
		}
		if s.Frames != sample.frames || s.Strip.Bounds().Dx() != sample.side || s.Strip.Bounds().Dy() != sample.side*s.Frames || s.Seconds != sample.seconds || m.Seconds <= 0 {
			t.Fatal(s.Texture, s.Frames, s.Strip.Bounds(), s.Seconds)
		}
		for i := 0; i < 2*s.Frames; i++ {
			if f := s.Frame((float32(i) + .3) * s.Seconds); f != i%s.Frames {
				t.Fatal(s.Texture, i, f)
			}
		}
	}
}
