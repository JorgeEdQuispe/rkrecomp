package rkassets

import "strings"

// Keep the native face, arms, hammer grip and belt. v292 puts the
// articulated belt plates in the upper half of the Chaos atlas. The
// spiked shoulders are separate islands covered by rigid pauldrons.
func smithUnderArmor(base *Mesh, cuirass, pauldrons bool) *Mesh {
	return costumeSubmesh(base, func(s Surface, tri [3]int) bool {
		var u, v float32
		for _, i := range tri {
			uv := base.UVMaps[s.UVMap][i]
			u += uv[0] * (256.0 / 3)
			v += uv[1] * (512.0 / 3)
		}
		if v >= 255 && v < 325 && u >= 58 && u < 209 {
			return !pauldrons
		}
		if !cuirass || u < 68 && v < 124 {
			return true // retain the buckle even under a cuirass
		}
		var keptWeight float32
		for _, i := range tri {
			for _, w := range base.Weights[i] {
				name := base.BoneNames[w.bone]
				if name == "Head" || smithArmBone(name) || v < 250 && strings.HasSuffix(name, "_Bone00") {
					keptWeight += w.weight
				}
			}
		}
		return keptWeight > .75
	})
}

// Follow the original sleeve all the way to the cuff: the larger Chaos
// shoulder is not joined to the same ring of vertices. Only omit the
// standard hand, which would add a second grip over the Chaos hammer.
func smithCuirassAndLegs(body *Mesh) *Mesh {
	return costumeSubmesh(body, func(s Surface, tri [3]int) bool {
		if !strings.EqualFold(s.Texture, "blacksmith_body") {
			return false
		}
		for _, i := range tri {
			for _, w := range body.Weights[i] {
				name := body.BoneNames[w.bone]
				if !strings.HasSuffix(name, "_Hand") && !strings.Contains(name, "_Thumb") && !strings.Contains(name, "_Finger") {
					return true
				}
			}
		}
		return false
	})
}
