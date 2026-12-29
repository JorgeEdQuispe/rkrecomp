package rkassets

import (
	"math"
	"strings"
)

// BoneBox encloses vertices in the joint's bind coordinate system. Attached
// weapons, skirts and hair are separate meshes, not damageable body parts.
type BoneBox struct {
	Bone     string
	Min, Max [3]float32
}

// Rigid NPC weapons such as the Panzer's spear are placed in model space
// by ReadCostume. Undo the socket bind transform once, as the renderer does.
func (v *Playback) WeaponBoxes() []BoneBox {
	if v.contactWeapons != nil {
		return v.contactWeapons
	}
	v.contactWeapons = []BoneBox{}
	for _, p := range v.parts {
		if p.attachment < 0 || len(p.mesh.Positions) == 0 {
			continue
		}
		name := v.boneNames[p.attachment]
		if strings.Contains(strings.ToLower(name), "weapon") {
			inverse := v.bones[p.attachment].inverse
			point := inverse.point(p.mesh.Positions[0])
			box := BoneBox{name, point, point}
			for _, raw := range p.mesh.Positions[1:] {
				point = inverse.point(raw)
				for k := range point {
					box.Min[k] = min(box.Min[k], point[k])
					box.Max[k] = max(box.Max[k], point[k])
				}
			}
			v.contactWeapons = append(v.contactWeapons, box)
		}
	}
	return v.contactWeapons
}

func (v *Playback) BodyBoxes() []BoneBox {
	if v.contactParts != nil {
		return v.contactParts
	}
	v.contactParts = []BoneBox{}
	owners := make([]int, len(v.bones))
	for i, b := range v.bones {
		owners[i] = i
		if b.parent >= 0 {
			parent := owners[b.parent]
			name := strings.ToLower(v.boneNames[parent])
			if strings.HasSuffix(name, "hand") || strings.HasSuffix(name, "foot") {
				owners[i] = parent
			}
		}
	}
	byBone := make(map[int]int)
	for _, part := range v.parts {
		if part.attachment >= 0 || len(part.bones) == 0 {
			continue
		}
		for i, weights := range part.mesh.Weights {
			best, weight := -1, float32(0)
			for _, w := range weights {
				if w.weight > weight {
					best, weight = w.bone, w.weight
				}
			}
			if best < 0 {
				continue
			}
			name := part.mesh.BoneNames[best]
			if v.playerRig && (strings.HasPrefix(name, "PT_") || strings.HasPrefix(name, "PTS_")) || strings.Contains(name, "Weapon") {
				continue
			}
			id := owners[part.bones[best]]
			point := v.bones[id].inverse.point(part.mesh.Positions[i])
			index, ok := byBone[id]
			if !ok {
				// The mesh's case can differ from the skeleton's.
				name = v.boneNames[id]
				byBone[id] = len(v.contactParts)
				v.contactParts = append(v.contactParts, BoneBox{name, point, point})
				continue
			}
			box := &v.contactParts[index]
			for k := range point {
				box.Min[k] = min(box.Min[k], point[k])
				box.Max[k] = max(box.Max[k], point[k])
			}
		}
	}
	return v.contactParts
}

// ContactPose keeps the hit volumes on the support stance during the
// cosmetic lift of a trailing foot. The mesh and attachments use BonePose.
func (v *Playback) ContactPose(name string) ([3][4]float32, bool) {
	id, ok := v.boneIDs[name]
	if !ok {
		return [3][4]float32{}, false
	}
	return v.gait.support.pose(id, v.bones[id].global), true
}

// PoseAt samples joints only. Multiple creatures can use the same model in
// different poses without selecting a clip or modifying the rendered pose.
// The returned lookup is valid until the next PoseAt on this playback.
func (v *Playback) PoseAt(name string, seconds float64) func(string) ([3][4]float32, bool) {
	for i := range v.clips {
		a := &v.clips[i]
		if !strings.EqualFold(a.name, name) {
			continue
		}
		if v.contactBones == nil {
			v.contactBones = append([]poseBone(nil), v.bones...)
		}
		frame := float32(math.Mod(seconds/float64(a.seconds), float64(a.frames)))
		poseSkeleton(v.contactBones, a, frame)
		return func(name string) ([3][4]float32, bool) {
			if id, ok := v.boneIDs[name]; ok {
				return v.contactBones[id].global, true
			}
			return [3][4]float32{}, false
		}
	}
	return v.ContactPose
}
