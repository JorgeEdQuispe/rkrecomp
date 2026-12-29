package rkassets

import (
	"fmt"
	"path"
	"strings"
)

const RedNinjaBody = "modelssv/players/ninja/standard/01_body/body_02/ninja.smc"
const RudolfSmithBody = "modelssv/players/blacksmith/standard/01_body/body_19/blacksmith.smc"
const santaSmithBody = "modelssv/players/blacksmith/standard/01_body/body_18/blacksmith.smc"
const smithChaos = "modelssv/players/blacksmith/chaos/blacksmith.smc"
const baseSmithBody = "modelssv/players/blacksmith/standard/01_body/body_00/blacksmith.smc"

// ReadChaosCostume fits the equipped pieces in the transformed bind pose.
func (p *XFS2) ReadChaosCostume(smc, body string, set ArmorSet) ([]CostumePart, error) {
	class := path.Base(path.Dir(path.Dir(smc)))
	replaceBody := class == "ninja" || class == "battlebow"
	dressedBody := body == RudolfSmithBody || body == santaSmithBody
	capID, shoulders, bracers := set[Helmet].ID, set[Shoulders].ID, set[Bracers].ID
	holidayShoulders := shoulders == 3251 || shoulders == 3252
	holidayBracers := bracers == 3351 || bracers == 3352
	if body == "" && smc == smithChaos {
		body = baseSmithBody
	}
	armoredBody := !dressedBody && (body != baseSmithBody || set[BodyArmor].ID != 0)
	smith := smc == smithChaos && (dressedBody || armoredBody || capID != 0 || shoulders != 0 || bracers != 0)
	if !smith {
		switch class {
		case "ninja", "swordman", "battlebow", "mage":
			prefix := "modelssv/players/" + class + "/"
			if smc != prefix+"chaos/"+class+".smc" || !strings.HasPrefix(body, prefix+"standard/01_body/") {
				return p.ReadCostume(smc)
			}
		default:
			return p.ReadCostume(smc)
		}
	}
	outfit, err := p.ReadDressedCostume(body, set)
	if err != nil {
		return nil, err
	}
	chaos, err := p.ReadCostume(smc)
	if err != nil {
		return nil, err
	}
	data, err := p.ReadFile(body)
	if err != nil {
		return nil, err
	}
	bones, err := p.costumeBones(body, data)
	if err != nil {
		return nil, err
	}
	data, err = p.ReadFile(smc)
	if err != nil {
		return nil, err
	}
	dst, err := p.bonePlacements(smc, data)
	if err != nil {
		return nil, err
	}
	deltas := make(map[string]costumeFit)
	src := make(map[string]bindMatrix, len(bones))
	// Fit the equipped meshes in their corresponding Chaos bone frames.
	targets := make(map[string]string, len(bones))
	for _, b := range bones {
		src[b.name] = b.matrix
		name := b.name
		scale := float32(1)
		switch class {
		case "mage":
			name = "S_" + strings.ReplaceAll(name, "Forearm", "ForeArm")
			scale = .80
		case "blacksmith":
			scale = smithChaosScale(name)
		case "swordman":
			scale = 1.45
		case "battlebow":
			scale = 1.09
		case "ninja":
			scale = 1.06
			if name == "Head" {
				scale = 1.07
			}
			if name == "Pelvis" {
				scale = 1.10
			}
		}
		target, ok := dst[name]
		if !ok {
			continue
		}
		position, normal := target, target
		for i := range position {
			for j := 0; j < 3; j++ {
				position[i][j] *= scale
				normal[i][j] /= scale
			}
		}
		from := b.matrix.inverseRigid()
		targets[b.name] = name
		deltas[b.name] = costumeFit{position.child(from), normal.child(from)}
	}
	var parts []CostumePart
	if smith {
		if capID != 0 && capID != 3052 {
			removeSmithHelmetCrest(chaos[0].Mesh)
		}
		rigidShoulders := shoulders != 0 && !holidayShoulders
		if armoredBody || rigidShoulders {
			chaos[0].Mesh = smithUnderArmor(chaos[0].Mesh, armoredBody, rigidShoulders)
		}
		parts = chaos
		if dressedBody {
			cover, err := p.holidayLayer(chaos[0].Mesh, outfit[0], "blacksmith_body", holidayBodyUV, body == santaSmithBody)
			if err != nil {
				return nil, err
			}
			parts = append(parts, cover)
		} else if armoredBody {
			armor := outfit[0]
			armor.Mesh = smithCuirassAndLegs(armor.Mesh)
			if err := fitCostumeBody(armor.Mesh, deltas); err != nil {
				return nil, err
			}
			armor.CrackedArmor = true
			armor.Tint = set[BodyArmor].Tint
			parts = append(parts, armor)
		}
	} else {
		parts = chaos
		if class == "mage" {
			robe, err := mageRiderRobe(outfit[0], src["Pelvis"][1][3], targets, deltas)
			if err != nil {
				return nil, err
			}
			parts = append(parts, robe)
		}
		if !replaceBody && (!strings.Contains(body, "/body_00/") || set[BodyArmor].ID != 0) {
			identity := bindMatrix{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}}
			if err := p.paintChaosPiece(&parts[0], outfit[0], "torso", "torso", identity, identity, dst["Pelvis"][1][3]-.022); err != nil {
				return nil, err
			}
		}
		if class == "ninja" {
			hair := ninjaHair(outfit[0])
			if capID != 0 {
				// In Chaos the scalp and mask both follow Head rigidly. Tuck
				// the tips above the eye openings before fitting the fringe.
				socket := src["Helmet_D"]
				inv := socket.inverseRigid()
				for i, v := range hair.Mesh.Positions {
					p := inv.point(v)
					fringe := min(float32(1), max(0, (-p[2]-.035)/.045)) * min(float32(1), max(0, (.08-p[1])/.055))
					p[1] += .012 * fringe
					p[2] += .008 * fringe
					hair.Mesh.Positions[i] = socket.point(p)
				}
			}
			hair.rootAttachment = "Helmet_D"
			if len(hair.Mesh.Triangles) > 0 {
				outfit = append(outfit, hair)
			}
		}
	}
	// Standard dummy sockets do not exist in Chaos. Keep their offset
	// from the matching anatomical bone rather than snapping to its pivot.
	anchors := map[string]string{
		"Armor_D": "Pelvis", "Helmet_D": "Head", "Ponytail_D": "Head", "HairPonytail_D": "Head", "Pelvis": "Pelvis",
		"L_Shoulder_D": "L_UpperArm", "R_Shoulder_D": "R_UpperArm",
		"L_Forearm_D": "L_Forearm", "R_Forearm_D": "R_Forearm",
	}
	for _, part := range outfit[1:] {
		if !smith {
			// Use the native ponytails and headpieces. Normal hair, robe
			// tails and skirts are not replacements for the rider's limbs.
			if part.rootAttachment == "Ponytail_D" || part.rootAttachment == "HairPonytail_D" || part.rootAttachment == "Pelvis" ||
				part.rootAttachment == "Armor_D" && class != "ninja" {
				continue
			}
			if part.rootAttachment == "Helmet_D" && class != "ninja" {
				helmet := false
				for _, s := range part.Mesh.Surfaces {
					if strings.Contains(part.Textures[strings.ToLower(s.Texture)], "/02_helmet/helmet_") {
						helmet = true
						break
					}
				}
				if !helmet {
					continue
				}
			}
		}
		// One layer covers the two mirror-image armor pieces.
		var panel garmentPanel
		var key string
		var santa bool
		switch {
		case smith && holidayShoulders && strings.HasSuffix(part.rootAttachment, "_Shoulder_D"):
			panel, key, santa = holidayShoulderUV, "blacksmith_shoulder", shoulders == 3251
		case smith && holidayBracers && strings.HasSuffix(part.rootAttachment, "_Forearm_D"):
			panel, key, santa = holidayBracerUV, "blacksmith_forearm", bracers == 3351
		}
		if panel != nil {
			if strings.HasPrefix(part.rootAttachment, "L_") {
				layer, err := p.holidayLayer(chaos[0].Mesh, part, key, panel, santa)
				if err != nil {
					return nil, err
				}
				parts = append(parts, layer)
			}
			continue
		}
		bone, ok := anchors[part.rootAttachment]
		if !ok {
			return nil, fmt.Errorf("anclaje de traje sin equivalente Chaos: %s", part.rootAttachment)
		}
		if class == "mage" || !smith && class != "ninja" && bone == "Head" {
			headY := float32(0)
			target := bone
			if bone == "Head" {
				target = targets[bone]
				headY = dst[target][1][3] + .085
				if class == "swordman" {
					headY += .055
				}
			}
			if err := p.paintChaosPiece(&parts[0], part, "", target, src[bone].inverseRigid(), dst[target].inverseRigid(), headY); err != nil {
				return nil, err
			}
			// Mage's painted plates stay on the giant; its passenger
			// also wears the physical pieces on the separate S_ skeleton.
			if class != "mage" {
				continue
			}
		}
		fit, ok := deltas[bone]
		if !ok {
			return nil, fmt.Errorf("falta el hueso Chaos %s", bone)
		}
		m := fit.position
		if smith && part.rootAttachment == "Helmet_D" {
			switch capID {
			case 3051:
				// Use the Chaos faceguard. Santa's standard metal insert
				// occupies the top 42% of its v292 atlas, on islands
				// separate from the fabric crown and the white band.
				cap := part.Mesh
				part.Mesh = costumeSubmesh(cap, func(s Surface, tri [3]int) bool {
					return cap.UVMaps[s.UVMap][tri[0]][1] > .425
				})
			case 3052:
				m[1][3] += .065
				m[2][3] += .022
			}
		}
		if class == "ninja" && part.rootAttachment == "Armor_D" {
			short := part.shortNinjaSkirt()
			if !short {
				m[1][3] += .008
			}
			center := m.child(src["Armor_D"]).point([3]float32{})
			part.skirtCenter = &center
			// The fitted standard body is narrower than the old Chaos hip.
			// Tailor the belt and its panel hinges together about Armor_D,
			// without shortening the panels or changing the socket height.
			if short {
				const width = .84
				for _, axis := range [...]int{0, 2} {
					for j := range 3 {
						m[axis][j] *= width
						fit.normal[axis][j] /= width
					}
					m[axis][3] = center[axis] + width*(m[axis][3]-center[axis])
				}
			}
		}
		part.rootAttachment = targets[bone]
		part.CrackedArmor = smith && !(bone == "Head" && (capID == 3051 || capID == 3052))
		if !smith {
			part.CrackedArmor = bone != "Pelvis" && !(class == "ninja" && len(part.Mesh.Surfaces) == 1 && strings.EqualFold(part.Mesh.Surfaces[0].Texture, "ninja_head"))
		}
		for i, v := range part.Mesh.Positions {
			part.Mesh.Positions[i] = m.point(v)
			part.Mesh.Normals[i] = fit.normal.direction(part.Mesh.Normals[i])
		}
		if class == "swordman" && strings.HasSuffix(bone, "_Forearm") {
			hand := strings.TrimSuffix(bone, "Forearm") + "Hand"
			fitSwordBracer(parts[0].Mesh, part.Mesh, dst[bone].point([3]float32{}), dst[hand].point([3]float32{}))
		}
		for i := range part.flexSkeleton {
			b := &part.flexSkeleton[i]
			// Keep flex joint axes rigid even when the costume is resized.
			placed := m.child(b.matrix)
			rotation := dst[targets[bone]].child(src[bone].inverseRigid()).child(b.matrix)
			for k := range rotation {
				rotation[k][3] = placed[k][3]
			}
			b.matrix = rotation
		}
		parts = append(parts, part)
	}
	if replaceBody {
		bodyPart := outfit[0]
		head, fitted, err := fitHeadAndBody(class, parts[0].Mesh, bodyPart.Mesh, deltas)
		if err != nil {
			return nil, err
		}
		parts[0].Mesh = head
		bodyPart.Mesh, bodyPart.CrackedArmor = fitted, true
		// Kd would dye the skin as well. Apply coloured variants to the
		// fabric in its original UVs, also when a PNG replaces the atlas.
		tint := bodyPart.Tint
		ref := bodyPart.Textures[class+"_body"]
		if mask := GarmentMasks[ref]; mask != nil && tint.A != 0 && min(tint.R, tint.G, tint.B) < 255 {
			img, err := p.TextureImage(ref)
			if err != nil {
				return nil, err
			}
			bodyPart.ArmorPaint = map[string]*ArmorPaint{ref: {Base: ref, original: img, bodyDye: tint}}
			bodyPart.Tint.A = 0
		}
		// The skirt's contact solver reads the legs from the first part.
		parts = append([]CostumePart{bodyPart}, parts...)
	}
	return parts, nil
}

// The v292 passenger has an upper body but no visible legs. Take the
// jacket and sleeves from the equipped body, stopping at the seated waist.
// Compact its skin palette so playback only sees joints on the passenger.
func mageRiderRobe(body CostumePart, waist float32, targets map[string]string, deltas map[string]costumeFit) (CostumePart, error) {
	m := body.Mesh
	source := make(map[int]string)
	for i, name := range m.BoneNames {
		switch strings.ToLower(name) {
		case "pelvis", "spine_lower", "spine_middle", "spine_upper", "l_clavicle", "r_clavicle", "l_upperarm", "r_upperarm", "l_forearm", "r_forearm":
			if name == "Spine_Middle" && targets[name] == "" {
				name = "Spine_Lower"
			}
			for bone := range targets {
				if strings.EqualFold(bone, name) {
					source[i] = bone
					break
				}
			}
		}
	}
	robe := costumeSubmesh(m, func(s Surface, tri [3]int) bool {
		if !strings.EqualFold(s.Texture, "Mage_Body") && !strings.EqualFold(s.Texture, "Mage_LOD") {
			return false
		}
		for _, i := range tri {
			if m.Positions[i][1] < waist-.025 || len(m.Weights[i]) == 0 {
				return false
			}
			for _, w := range m.Weights[i] {
				if source[w.bone] == "" {
					return false
				}
			}
		}
		return true
	})
	if len(robe.Triangles) == 0 {
		return CostumePart{}, fmt.Errorf("la túnica equipada del mago no tiene torso")
	}
	robe.BoneNames = nil
	indices := make(map[string]int)
	for i, ws := range robe.Weights {
		weights := make([]boneWeight, len(ws))
		for j, w := range ws {
			name := source[w.bone]
			idx, ok := indices[name]
			if !ok {
				idx = len(robe.BoneNames)
				indices[name] = idx
				robe.BoneNames = append(robe.BoneNames, name)
			}
			weights[j] = boneWeight{idx, w.weight}
		}
		robe.Weights[i] = weights
	}
	if err := fitCostumeBody(robe, deltas); err != nil {
		return CostumePart{}, err
	}
	for i, name := range robe.BoneNames {
		robe.BoneNames[i] = targets[name]
	}
	body.Mesh = robe
	body.CrackedArmor = true
	return body, nil
}

// Each v292 forearm has three triangular studs and a longer elbow spur.
// UV seams duplicate the tips, but all faces of a spike share its tip
// position. Omit a whole spike only if its span overlaps the worn cuff.
func fitSwordBracer(body, cuff *Mesh, elbow, hand [3]float32) {
	if len(cuff.Positions) == 0 {
		return
	}
	axis := unit(difference(hand, elbow))
	along := func(p [3]float32) float32 { return dot(difference(p, elbow), axis) }
	lo, hi := along(cuff.Positions[0]), along(cuff.Positions[0])
	for _, p := range cuff.Positions[1:] {
		d := along(p)
		lo, hi = min(lo, d), max(hi, d)
	}
	tip := func(s Surface, tri [3]int) int {
		for _, i := range tri {
			uv := body.UVMaps[s.UVMap][i]
			stud := uv[0] > .5524 && uv[0] < .5527 && uv[1] > .3185 && uv[1] < .3188
			spur := uv[0] > .6371 && uv[0] < .6375 && uv[1] > .2328 && uv[1] < .2332
			if (stud || spur) && body.Positions[i][0]*elbow[0] > 0 {
				return i
			}
		}
		return -1
	}
	covered := map[[3]float32]bool{}
	for _, s := range body.Surfaces {
		for _, tri := range body.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
			i := tip(s, tri)
			if i < 0 {
				continue
			}
			a, b, c := along(body.Positions[tri[0]]), along(body.Positions[tri[1]]), along(body.Positions[tri[2]])
			if min(a, b, c) <= hi && max(a, b, c) >= lo {
				covered[body.Positions[i]] = true
			}
		}
	}
	omitCostumeFaces(body, func(s Surface, tri [3]int) bool {
		i := tip(s, tri)
		return i >= 0 && covered[body.Positions[i]]
	})
	// The two v292 forearms are substantially thicker than the standard
	// rig. Open each ring around the elbow-to-wrist line; uniform scaling
	// would also lengthen the bracer into the hand. The tightest authored
	// bands (Frozen and Rudolf) need 1.43x radial clearance in bind pose.
	const radiusScale = 1.45
	for i, p := range cuff.Positions {
		center := plusScaled(elbow, axis, along(p))
		cuff.Positions[i] = plusScaled(center, difference(p, center), radiusScale)
		n := cuff.Normals[i]
		cuff.Normals[i] = unit(plusScaled(n, axis, (radiusScale-1)*dot(n, axis)))
	}
}

func smithArmBone(name string) bool {
	limb := strings.TrimPrefix(strings.TrimPrefix(name, "L_"), "R_")
	return limb == "UpperArm" || limb == "Forearm" || limb == "Hand" || strings.HasPrefix(limb, "Thumb") || strings.HasPrefix(limb, "Finger")
}

// Thickness of the transformed body in each bone's bind frame.
func smithChaosScale(name string) float32 {
	limb := strings.TrimPrefix(strings.TrimPrefix(name, "L_"), "R_")
	switch limb {
	case "UpperArm":
		return 1.85
	case "Forearm":
		return 1.54
	case "Head":
		return 1.32
	case "Spine_Upper", "Spine_Middle":
		return 1.45
	case "Spine_Lower", "Clavicle", "Pelvis":
		return 1.32
	case "Thigh", "Calf", "Foot", "Toe":
		return 1.18
	case "Hand", "Thumb00", "Thumb01", "Finger00", "Finger01":
		return 1.50
	default:
		return 1
	}
}

type costumeFit struct{ position, normal bindMatrix }

func fitCostumeBody(body *Mesh, deltas map[string]costumeFit) error {
	for i, weights := range body.Weights {
		var pos, normal [3]float32
		var total float32
		for _, w := range weights {
			name := body.BoneNames[w.bone]
			m, ok := deltas[name]
			if !ok {
				return fmt.Errorf("hueso de traje sin equivalente Chaos: %s", name)
			}
			v, n := m.position.point(body.Positions[i]), m.normal.direction(body.Normals[i])
			for k := range pos {
				pos[k] += w.weight * v[k]
				normal[k] += w.weight * n[k]
			}
			total += w.weight
		}
		if total > 0 {
			for k := range pos {
				body.Positions[i][k] = pos[k] / total
				body.Normals[i][k] = normal[k] / total
			}
		}
	}
	return nil
}

// A fitted layer inherits the pose and UVs of the surface it covers.
func costumeSubmesh(m *Mesh, keep func(Surface, [3]int) bool) *Mesh {
	dst := &Mesh{BoneNames: m.BoneNames, UVMaps: make([][][2]float32, len(m.UVMaps))}
	indices := make(map[int]int)
	for _, s := range m.Surfaces {
		first := len(dst.Triangles)
		for _, tri := range m.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
			if !keep(s, tri) {
				continue
			}
			for k, i := range tri {
				idx, ok := indices[i]
				if !ok {
					idx = len(dst.Positions)
					indices[i] = idx
					dst.Positions = append(dst.Positions, m.Positions[i])
					dst.Normals = append(dst.Normals, m.Normals[i])
					dst.Weights = append(dst.Weights, m.Weights[i])
					for j, uv := range m.UVMaps {
						dst.UVMaps[j] = append(dst.UVMaps[j], uv[i])
					}
				}
				tri[k] = idx
			}
			dst.Triangles = append(dst.Triangles, tri)
		}
		if len(dst.Triangles) > first {
			s.FirstTriangle, s.TriangleCount = first, len(dst.Triangles)-first
			dst.Surfaces = append(dst.Surfaces, s)
		}
	}
	return dst
}
