package rkassets

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
)

// Both v292 rigs have a ten-point seam around the neck. Identify it by
// positions shared across the cut, including duplicate vertices at UV seams.
func neckRing(m *Mesh, keep func(Surface, [3]int) bool) []int {
	in := map[[3]float32]int{}
	out := map[[3]float32]bool{}
	for _, s := range m.Surfaces {
		for _, t := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
			if keep(s, t) {
				for _, i := range t {
					in[m.Positions[i]] = i
				}
			} else {
				for _, i := range t {
					out[m.Positions[i]] = true
				}
			}
		}
	}
	var ring []int
	var center [3]float32
	for p, i := range in {
		if out[p] {
			ring = append(ring, i)
			center = plusScaled(center, p, 1)
		}
	}
	if len(ring) == 0 {
		return nil
	}
	for j := range center {
		center[j] /= float32(len(ring))
	}
	// Start between the back midline and its neighbour, so the minuscule
	// left/right asymmetry of the two bind poses cannot rotate the seam.
	angle := func(i int) float64 {
		p := difference(m.Positions[i], center)
		return math.Mod(math.Atan2(float64(p[0]), float64(p[2]))+2*math.Pi+.1, 2*math.Pi)
	}
	sort.Slice(ring, func(i, j int) bool { return angle(ring[i]) < angle(ring[j]) })
	return ring
}

func fitHeadAndBody(class string, native, suit *Mesh, deltas map[string]costumeFit) (*Mesh, *Mesh, error) {
	bodyFace := func(s Surface, _ [3]int) bool { return strings.EqualFold(s.Texture, class+"_body") }
	bottom := neckRing(suit, bodyFace)
	openNeck := len(bottom) == 10
	threshold := float32(0)
	if class == "battlebow" && openNeck {
		threshold = .9
	}
	headFace := func(s Surface, t [3]int) bool {
		// The archer's feather and wing surfaces include roots weighted to
		// the spine. Keep the whole translucent surface, including the roots.
		if class == "battlebow" && s.Visibility.Alpha.Blended() {
			return true
		}
		for _, i := range t {
			for _, w := range native.Weights[i] {
				name := native.BoneNames[w.bone]
				if name == "Head" && w.weight > threshold || !openNeck && name == "Neck" {
					return true
				}
			}
		}
		return false
	}
	head, body := costumeSubmesh(native, headFace), costumeSubmesh(suit, bodyFace)
	body.BoneNames = slices.Clone(body.BoneNames)
	for i, name := range body.BoneNames {
		// The archer's rear tabard pivots on a standard-only pelvis child.
		switch name {
		case "BTC_Bone00":
			body.BoneNames[i] = "Pelvis"
		case "L_forearm":
			body.BoneNames[i] = "L_Forearm"
		}
	}
	seam := map[[3]float32]int{}
	// Open-neck outfits meet the head edge-to-edge. Other outfits have
	// separate collars enclosing the neck; retain the longer native neck.
	if openNeck {
		top := neckRing(native, headFace)
		if len(top) != len(bottom) {
			return nil, nil, fmt.Errorf("%s: unión de cuello incompatible (%d/%d)", class, len(top), len(bottom))
		}
		for k, i := range bottom {
			seam[suit.Positions[i]] = top[k]
		}
	}
	// Keep all UV duplicates welded in animation as well as in bind pose.
	// Save their original positions before transforming the body in place.
	original := slices.Clone(body.Positions)
	if err := fitCostumeBody(body, deltas); err != nil {
		return nil, nil, err
	}
	for i, p := range original {
		j, ok := seam[p]
		if !ok {
			continue
		}
		body.Positions[i] = native.Positions[j]
		body.Normals[i] = native.Normals[j]
		var weights []boneWeight
		for _, w := range native.Weights[j] {
			name := native.BoneNames[w.bone]
			id := slices.Index(body.BoneNames, name)
			if id < 0 {
				id = len(body.BoneNames)
				body.BoneNames = append(body.BoneNames, name)
			}
			weights = append(weights, boneWeight{id, w.weight})
		}
		body.Weights[i] = weights
	}
	return head, body, nil
}
