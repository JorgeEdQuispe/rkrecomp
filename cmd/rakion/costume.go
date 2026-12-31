package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const standardMage = "modelssv/players/mage/standard/01_body/body_00/mage.smc"

func (g *geometry) loadActor(path, smc string) error {
	f, pack, err := openPack(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return g.readActor(pack, path, smc)
}

func (g *geometry) readActor(pack *rkassets.XFS2, path, smc string) error {
	g.actorPack = path
	name := strings.ToLower(strings.ReplaceAll(smc, `\`, "/"))
	g.bodySMC = name
	var weapons [2]string
	for i := range classes {
		class := &classes[i]
		if !strings.HasPrefix(name, "modelssv/players/"+class.id+"/standard/01_body/") || !strings.HasSuffix(name, "/"+class.id+".smc") {
			continue
		}
		g.class = class
		for slot := range weapons {
			weapons[slot] = class.weaponFile(slot)
			if skin := g.style[rkassets.PrimarySkin+slot]; skin.ID != 0 {
				weapons[slot] = skin.Model
			}
		}
		break
	}
	parts, err := pack.ReadEquippedCostume(smc, g.style, weapons)
	if err != nil {
		return err
	}
	g.model, g.motion, err = animateParts(pack, smc, parts)
	if err != nil || g.motion == nil {
		return err
	}
	if class := g.class; class != nil {
		for slot, item := range class.gear {
			if _, ok := g.motion.play.BonePose(item.bone); !ok {
				continue
			}
			name := weapons[slot]
			skin := g.style[rkassets.PrimarySkin+slot]
			parts, err := pack.ReadCostume(name)
			if err == nil {
				for i := range parts {
					parts[i].Tint = skin.Tint
				}
				err = g.loadWeapon(pack, name, parts, slot)
				if err == nil {
					b := rl.GetModelBoundingBox(g.weapons[slot])
					g.setWeaponGeometry(slot, parts, b)
				}
			}
			if err != nil {
				log.Printf("%s sin %s: %v", class.label, item.label, err)
			}
			if item.clipPrefix == "Bow" && err == nil {
				previous := g.motion.play.Name()
				g.arrow, err = loadWeaponPart(pack, name, "arrow.smc", skin)
				if err != nil {
					log.Printf("%s sin flecha: %v", class.label, err)
				} else if g.motion.play.Select(bowPickupClip) {
					// The tail of the original equip clip takes an arrow
					// from Case_D to the ready position. Measure the pickup
					// in quiver space so it follows a moving shoulder.
					play := g.motion.play
					g.motion.pickupAt = play.WeaponSwitchTime("Weapon02_Switch")
					play.Sample(g.motion.pickupAt)
					grip, _ := play.BonePose("Weapon02_ON")
					quiver, _ := play.BonePose("Case_D")
					g.quiverNock = rl.Vector3Transform(rl.NewVector3(grip[0][3], grip[1][3], grip[2][3]), rl.MatrixInvert(affineMatrix(quiver)))
					g.heldArrowLength = -rl.GetModelBoundingBox(g.arrow).Min.X
					play.Select(previous)
					play.Sample(g.motion.time)
				}
			}
			if slot == 1 && item.ranged {
				projectile := "pr_" + strings.ToLower(item.clipPrefix) + ".smc"
				if item.clipPrefix == "Bow" {
					projectile = "pr_arrow.smc"
				}
				g.projectile, err = loadWeaponPart(pack, name, projectile, skin)
				if err != nil && name != class.weaponFile(slot) {
					// Some skins reuse the class's standard thrown model.
					g.projectile, err = loadWeaponPart(pack, class.weaponFile(slot), projectile, skin)
				}
				if err != nil {
					log.Printf("%s sin modelo de proyectil: %v", class.label, err)
				} else if item.clipPrefix == "Axe" {
					bounds := rl.GetModelBoundingBox(g.projectile)
					g.axePivot = rl.Vector3Lerp(bounds.Min, bounds.Max, .5)
					g.projectileBite = axeBitePoint(g.projectile)
				} else if item.clipPrefix == "Shuriken" {
					// The four points lie on the local X and Z axes. The
					// texture's transparent corners are not cutting edges.
					g.projectileBite = rl.NewVector3(0, 0, rl.GetModelBoundingBox(g.projectile).Max.Z)
				} else if item.clipPrefix == "Bow" || item.clipPrefix == "Dagger" {
					g.projectileBite = rl.NewVector3(0, 0, rl.GetModelBoundingBox(g.projectile).Min.Z)
				}
			}
		}
	}
	return nil
}

// The local room and renderer must agree on the blade volume, bow grip
// and staff tip even when the server has no graphics context.
func (g *geometry) setWeaponGeometry(slot int, parts []rkassets.CostumePart, b rl.BoundingBox) {
	class := g.class
	item := class.gear[slot]
	g.weaponBounds[slot] = weaponSections(parts, b)
	if slot == 0 {
		g.flameSites = weaponFlameSites(parts, b)
	}
	tip := rl.Vector3Lerp(b.Min, b.Max, .5)
	size := rl.Vector3Subtract(b.Max, b.Min)
	switch {
	case item.clipPrefix == "Maul":
		g.maul = measureMaulHead(parts)
		tip = g.maul.outer
	case class.id == "mage":
		tip.Y = b.Max.Y - size.Y*.11
	case item.clipPrefix == "Sword" || item.clipPrefix == "Katana" || item.clipPrefix == "Dirk":
		tip = bladeTip(parts)
	case size.X > size.Y && size.X > size.Z:
		tip.X = outerEdge(b.Min.X, b.Max.X)
	case size.Z > size.Y:
		tip.Z = outerEdge(b.Min.Z, b.Max.Z)
	default:
		tip.Y = outerEdge(b.Min.Y, b.Max.Y)
	}
	g.weaponTip[slot] = tip
}

func loadWeaponPart(pack *rkassets.XFS2, weapon, part string, skin rkassets.ArmorItem) (rl.Model, error) {
	parts, err := pack.ReadCostume(filepath.Join(filepath.Dir(weapon), part))
	if err != nil {
		return rl.Model{}, err
	}
	for i := range parts {
		parts[i].Tint = skin.Tint
	}
	return uploadParts(pack, parts)
}

func outerEdge(a, b float32) float32 {
	if abs32(a) > abs32(b) {
		return a
	}
	return b
}

func (g *geometry) drawActor(pos rl.Vector3, facing float32) {
	g.drawActorMeshes(pos, facing, false)
}

func (g *geometry) drawActorMeshes(pos rl.Vector3, facing float32, solidOnly bool) {
	scale := rl.NewVector3(1, 1, 1)
	g.eachActorModel(func(model rl.Model) {
		if solidOnly {
			drawBMPass(reliefDrawView(model, true), pos, up, facing, scale, rl.White, false)
		} else {
			drawBM(model, pos, up, facing, scale, rl.White)
		}
	})
}

func (g *geometry) eachActorModel(draw func(rl.Model)) {
	draw(g.model)
	for slot, model := range g.weapons {
		if model.MeshCount != 0 {
			if bone, ok := g.weaponPose(slot); ok {
				model.Transform = rl.MatrixMultiply(affineMatrix(bone), g.model.Transform)
				draw(model)
			}
		}
	}
	if pose, ok := g.heldArrowPose(); ok {
		arrow := g.arrow
		arrow.Transform = rl.MatrixMultiply(pose, g.model.Transform)
		draw(arrow)
	}
}

const bowPickupClip = "ChangeTo_Weapon02"

func (g *geometry) heldArrowPose() (rl.Matrix, bool) {
	if g.arrow.MeshCount == 0 || !g.weaponInHand(1) {
		return rl.Matrix{}, false
	}
	m := g.motion
	grip, _ := m.play.BonePose("Weapon02_ON")
	mat := affineMatrix(grip)
	name := m.play.Name()
	// Release already created the flying projectile. Its replacement
	// stays inside the case until the right hand reaches the next nock.
	if name == "Range_Shoot" {
		return rl.Matrix{}, false
	}
	if name != bowPickupClip || g.heldArrowLength <= 0 {
		return mat, true
	}
	t := float32((m.time - m.pickupAt) / max(.001, m.play.LastFrameTime()-m.pickupAt))
	if t <= 0 {
		return rl.Matrix{}, false
	}
	if t >= 1 {
		return mat, true
	}
	quiver, _ := m.play.BonePose("Case_D")
	mouth := rl.Vector3Transform(g.quiverNock, affineMatrix(quiver))
	// Work in grip space: -X is the held shaft (the flying model uses
	// -Z). Initially only the length between the hand and case is out.
	toCase := rl.Vector3Transform(mouth, rl.MatrixInvert(mat))
	exposed := min(1, rl.Vector3Length(toCase)/g.heldArrowLength)
	free := max(0, min(1, (t-.35)/.65))
	free = free * free * (3 - 2*free)
	scale := exposed + (1-exposed)*free
	if scale < .015 {
		return rl.Matrix{}, false
	}
	turn := rl.QuaternionFromVector3ToVector3(rl.NewVector3(-1, 0, 0), rl.Vector3Normalize(toCase))
	rotation := rl.QuaternionToMatrix(rl.QuaternionSlerp(turn, rl.QuaternionIdentity(), free))
	return rl.MatrixMultiply(rl.MatrixMultiply(rl.MatrixScale(scale, 1, 1), rotation), mat), true
}

func (g *geometry) weaponInHand(slot int) bool {
	held := slot == g.weaponSlot
	if m := g.motion; m.state == changingWeapon && m.time < m.switchAt[slot] {
		return !held
	}
	return held
}

func (g *geometry) weaponPose(slot int) ([3][4]float32, bool) {
	// The bow stays in the left hand even with the dirk equipped.
	// Weapon02_ON draws the arrow, which has no separate mesh in Chaos.
	if !g.weaponInHand(slot) && g.class.gear[slot].clipPrefix != "Bow" {
		return g.motion.play.BonePose([2]string{"Weapon01_OFF", "Weapon02_OFF"}[slot])
	}
	return g.handPose(&g.class.gear[slot])
}

func (g *geometry) handPose(item *armament) ([3][4]float32, bool) {
	return weaponHand(item.bone, g.motion.play.BonePose)
}

func weaponHand(bone string, joint func(string) ([3][4]float32, bool)) ([3][4]float32, bool) {
	if bone == "Weapon01_ON_R" {
		// The smith hands the maul across during swings as well as equips.
		if hand, ok := joint("Weapon01_Hand_Switch"); ok && hand[1][3] < 0 {
			if left, ok := joint("Weapon01_ON_L"); ok {
				return left, true
			}
		}
	}
	return joint(bone)
}

func (g *geometry) weaponTransform(item *armament) rl.Matrix {
	bone, _ := g.handPose(item)
	return rl.MatrixMultiply(affineMatrix(bone), g.model.Transform)
}

func (g *geometry) loadWeapon(pack *rkassets.XFS2, name string, parts []rkassets.CostumePart, slot int) error {
	var err error
	for _, p := range parts {
		if p.Mesh.HasFlexibleWeights() || g.class.id == "battlebow" && g.bodySMC != "" && slot == 1 {
			g.weapons[slot], g.weaponMotions[slot], err = animateParts(pack, name, parts)
			return err
		}
	}
	g.weapons[slot], err = uploadParts(pack, parts)
	return err
}

func (g *geometry) sampleWeapon(dt float32, pos rl.Vector3, facing float32) {
	for slot, m := range g.weaponMotions {
		if m == nil {
			continue
		}
		grip, ok := g.weaponPose(slot)
		if !ok {
			continue
		}
		if slot == 1 && g.arrow.MeshCount != 0 {
			clip, t := "Bow", float64(0)
			switch g.motion.play.Name() {
			case "Range_Draw":
				clip = "Range_Draw"
				t = float64(g.motion.bowTension) * float64(m.play.ClipTime(clip))
			case "Range_Shoot":
				clip, t = g.motion.play.Name(), g.motion.time
			case "Range_Standby":
				clip, t = "Range_Draw", float64(m.play.ClipTime("Range_Draw"))
			}
			m.play.Select(clip)
			m.play.Sample(min(t, m.play.LastFrameTime()))
		} else {
			m.play.SampleHeldWeapon(dt, [3]float32{pos.X, pos.Y, pos.Z}, float64(facing)*math.Pi/180, grip)
		}
		m.uploadPose(g.weapons[slot])
	}
}

// The transformed characters have their own skeletons, weapons and clips.
// Render them at the same world scale as their standard counterparts.
func (g *geometry) loadChaosActor(pack *rkassets.XFS2, shader rl.Shader) (*geometry, error) {
	if pack == nil {
		f, models, err := openPack(g.actorPack)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		pack = models
	}
	c := g.class
	base := "modelssv/players/" + c.id + "/chaos/"
	form := &geometry{class: c, integratedWeapon: c.id == "mage"}
	smc := base + c.id + ".smc"
	parts, err := pack.ReadChaosCostume(smc, g.bodySMC, g.style)
	if err != nil {
		return nil, err
	}
	form.model, form.motion, err = animateParts(pack, smc, parts)
	if err != nil {
		return nil, err
	}
	if form.motion == nil {
		form.unload()
		return nil, fmt.Errorf("faltan animaciones Chaos de %s", c.id)
	}
	slot := 0
	if c.id == "battlebow" {
		slot = 1
	}
	// Mage's Chaos weapon SMCs contain a skeleton and clips only.
	if c.id != "mage" {
		name := base + "weapon/" + strings.ToLower(c.gear[slot].clipPrefix) + ".smc"
		parts, err := pack.ReadCostume(name)
		if err == nil {
			err = form.loadWeapon(pack, name, parts, slot)
		}
		if err != nil {
			form.unload()
			return nil, err
		}
		form.setWeaponGeometry(slot, parts, rl.GetModelBoundingBox(form.weapons[slot]))
	}
	form.model.Transform = g.model.Transform
	if c.id == "blacksmith" {
		form.armFire, err = loadArmFire(pack)
		localTextures.bind(&form.armFire, armFireRef, false)
		if err != nil {
			log.Printf("Chaos sin fuego de brazos: %v", err)
		}
	}
	form.bounds = rl.GetModelBoundingBox(form.model)
	for _, model := range []rl.Model{form.model, form.weapons[slot]} {
		setModelShader(model, shader)
	}
	form.equip(slot)
	return form, nil
}

func (g *geometry) prepareChaos(shader rl.Shader) error {
	return g.prepareChaosFrom(nil, shader)
}

func (g *geometry) prepareChaosFrom(pack *rkassets.XFS2, shader rl.Shader) error {
	if g.chaosForm != nil {
		return nil
	}
	form, err := g.loadChaosActor(pack, shader)
	if err != nil {
		return err
	}
	form.setTextureFilter(g.filter)
	g.chaosForm = form
	return nil
}

const chaosDuration = 20

func (g *geometry) setChaosTime(seconds float32) {
	if g.waves != nil {
		g.waves.chaosUntil = g.waves.elapsed + seconds
	} else {
		g.arenaChaosLeft = seconds
	}
}

func (g *geometry) chaosTime() float32 {
	if g == nil {
		return 0
	}
	if g.waves != nil {
		return max(0, g.waves.chaosUntil-g.waves.elapsed)
	}
	return g.arenaChaosLeft
}

func (s *scene) activeActor() *geometry {
	if s.actor != nil && s.actor.chaosForm != nil && s.level.chaosTime() > 0 {
		return s.actor.chaosForm
	}
	return s.actor
}

func affineMatrix(bone [3][4]float32) rl.Matrix {
	return rl.Matrix{
		M0: bone[0][0], M4: bone[0][1], M8: bone[0][2], M12: bone[0][3],
		M1: bone[1][0], M5: bone[1][1], M9: bone[1][2], M13: bone[1][3],
		M2: bone[2][0], M6: bone[2][1], M10: bone[2][2], M14: bone[2][3], M15: 1,
	}
}

func (g *geometry) posePoint(bone [3][4]float32, pos rl.Vector3, facing float32) rl.Vector3 {
	local := rl.Vector3Transform(rl.NewVector3(bone[0][3], bone[1][3], bone[2][3]), g.model.Transform)
	return rl.Vector3Add(pos, rl.Vector3RotateByAxisAngle(local, up, facing*rl.Deg2rad))
}

func importCostume(path, smc string) (rl.Model, *actorMotion, error) {
	return importCostumeMesh(path, smc, false)
}

func importCostumeMesh(path, smc string, indexed bool) (rl.Model, *actorMotion, error) {
	f, pack, err := openPack(path)
	if err != nil {
		return rl.Model{}, nil, err
	}
	defer f.Close()
	parts, err := pack.ReadCostume(smc)
	if err != nil {
		return rl.Model{}, nil, err
	}
	model, motion, err := animateParts(pack, smc, parts)
	// The shared poses use the base topology even on creatures that do
	// not have an additional tessellated armour surface.
	if indexed && err == nil && motion != nil && len(motion.midpoints) == 0 {
		attachReliefLOD(model, parts, parts, motion)
	}
	if err == nil && motion != nil && strings.HasPrefix(smc, "modelssv/npc/") {
		previous := motion.play.Name()
		if motion.play.Select("Idle00") {
			motion.play.Sample(0)
			motion.measureStandingHeight(model)
			motion.play.Select(previous)
			motion.play.Sample(0)
		}
	}
	return model, motion, err
}

func animateParts(pack *rkassets.XFS2, smc string, parts []rkassets.CostumePart) (rl.Model, *actorMotion, error) {
	// The playback keeps its original skeleton and vertex indices. Only
	// the render mesh gets extra samples along the overlapping plates.
	renderParts := slices.Clone(parts)
	motion := &actorMotion{}
	total := 0
	for _, part := range parts {
		total += len(part.Mesh.Positions)
	}
	offset := 0
	for i, part := range parts {
		mesh, parents := tessellateLames(part)
		renderParts[i].Mesh = mesh
		n := len(part.Mesh.Positions)
		newBase := total + len(motion.midpoints)
		index := func(v int) uint32 {
			if v < n {
				return uint32(offset + v)
			}
			return uint32(newBase + v - n)
		}
		for _, pair := range parents {
			motion.midpoints = append(motion.midpoints, [2]uint32{index(pair[0]), index(pair[1])})
		}
		for _, surface := range mesh.Surfaces {
			for _, tri := range mesh.Triangles[surface.FirstTriangle : surface.FirstTriangle+surface.TriangleCount] {
				for _, v := range tri {
					motion.vertices = append(motion.vertices, index(v))
				}
			}
		}
		offset += n
	}
	model, err := uploadRenderParts(pack, renderParts, motion)
	if err != nil {
		return rl.Model{}, nil, err
	}
	if crowdSources != nil {
		crowdSources[model.Meshes] = crowdSource(parts, renderParts, model)
	}
	play, err := pack.NewPlayback(smc, parts)
	if err != nil {
		log.Printf("%s en pose estática: %v", smc, err)
		return model, nil, nil
	}
	motion.play = play
	if len(motion.midpoints) != 0 {
		motion.refined = make([][3]float32, total+len(motion.midpoints))
	}
	count := 0
	for _, m := range model.GetMeshes() {
		count += int(m.VertexCount)
	}
	if count != len(motion.vertices) {
		log.Print("Topología GPU distinta; personaje estático")
		return model, nil, nil
	}
	if count > len(poseScratch) {
		poseScratch = make([][3]float32, count)
	}
	if len(motion.midpoints) > 0 {
		attachReliefLOD(model, parts, renderParts, motion)
	}
	log.Printf("%s: %d piezas, animación %s", smc, len(parts), play.Name())
	return model, motion, nil
}

type actorMotion struct {
	garmentsIndexed bool
	garmentVertices [rkassets.PrimarySkin][]int
	garmentSlots    []int // indexed by draw material
	standingHeight  float32
	drawRadius      float32
	play            *rkassets.Playback
	vertices        []uint32
	midpoints       [][2]uint32
	refined         [][3]float32
	time            float64
	paused          bool
	state           movementState
	idle            string
	stance          string
	switchAt        [2]float64
	aiming          bool
	aimTravel       rl.Vector3
	aimPace         float32
	sprintBlend     float32
	stepContacts    [2]bool
	bowTension      float32
	aimPitch        float64
	poseYaw         float32
	hasPoseYaw      bool
	posePosition    rl.Vector3
	pickupAt        float64
}

// Keep input and hit direction immediate. The visible rig follows a fast
// mouse turn along the short arc instead of jumping across its planted feet.
func (a *actorMotion) turnTo(goal, dt float32, pos rl.Vector3) float32 {
	if !a.hasPoseYaw || dt > .2 || rl.Vector3DistanceSqr(pos, a.posePosition) > 4 {
		a.poseYaw = goal
	} else {
		delta := float32(math.Remainder(float64(goal-a.poseYaw), 360))
		limit := 360 * dt
		if a.aiming {
			limit = 235 * dt // a drawn stance turns on alternating short steps
		}
		a.poseYaw += max(-limit, min(limit, delta))
	}
	a.poseYaw = float32(math.Remainder(float64(a.poseYaw), 360))
	a.hasPoseYaw, a.posePosition = true, pos
	return a.poseYaw
}

func (s *scene) poseFacing() float32 {
	if a := s.activeActor(); a != nil && a.motion != nil && a.motion.hasPoseYaw {
		return a.motion.poseYaw
	}
	return s.facing
}

type movementState int

const (
	standing movementState = iota
	striding
	airborne
	landing
	attacking
	meleeStrike
	defeated
	defending
	jumpStrike
	drawingBow
	drawingFireBall
	castingFireBall
	frontGrip
	backGrip
	missedGrip
	drawingStrike
	chargedStrike
	guardSpecial
	comboTwo
	comboThree
	comboFour
	comboTwoRight
	comboThreeRight
	comboFourRight
	projection
	thrust
	thrustRight
	fallingStars
	phoenix
	airThrow
	runningThrow
	rollFront
	rollBack
	chaosPrayer
	changingWeapon
	walking
	struckStanding
	fallFront
	fallBack
	riseInPlace
	riseForward
	riseBackward
	riseLeft
	riseRight
	riseAttack
	firstGuardStep // eight directions clockwise from the hero's forward axis
)

var strideClips = [...]string{
	"_MoveForward", "_MoveForwardRight", "_MoveRight", "_MoveBackwardRight",
	"_MoveBackward", "_MoveBackwardLeft", "_MoveLeft", "_MoveForwardLeft",
}

func (a *actorMotion) selectMovement(state movementState) bool {
	if a.state == state {
		return false
	}
	if a.state == standing && a.stance == "" {
		a.idle = a.play.Name()
	}
	a.state = state
	if index := int(state - firstGuardStep); index >= 0 && index < len(strideClips) {
		return a.play.Select("Guard"+strideClips[index]) || a.play.Select("Guard")
	}
	switch state {
	case struckStanding:
		return a.stanceClip("Struck_Left") || a.play.Select(a.idle)
	case fallFront, fallBack, riseInPlace, riseForward, riseBackward, riseLeft, riseRight, riseAttack:
		return a.play.Select(a.recoveryClip(state))
	case airborne:
		return a.stanceClip("Jump")
	case landing:
		if a.stanceClip("Landing") {
			return true
		}
		return a.play.Select(a.idle)
	case striding:
		return a.stanceClip("MoveForward")
	case walking:
		return a.stanceClip("Stand")
	case attacking:
		return a.play.Select("Range_Shoot") || a.play.Select("Range_Shoot_R")
	case drawingBow:
		return a.play.Select("Range_Draw")
	case drawingFireBall:
		return a.play.Select("Range_Draw_R")
	case castingFireBall:
		return a.play.Select("Range_Shoot_R")
	case chaosPrayer, guardSpecial, phoenix:
		return a.play.Select("Swing_Invincible")
	case meleeStrike:
		return a.play.Select("Swing_1")
	case comboTwo, comboThree, comboFour, comboTwoRight, comboThreeRight, comboFourRight:
		return a.play.Select(comboClip(state))
	case projection, thrust, thrustRight, fallingStars:
		return a.play.Select(strikeClip(state))
	case airThrow:
		return a.play.Select("Range_Shoot_Jumping")
	case runningThrow:
		return a.play.Select("Range_Shoot_Run")
	case rollFront:
		return a.stanceClip("RollFront")
	case rollBack:
		return a.stanceClip("RollBack")
	case defeated:
		return a.stanceClip("Die")
	case defending:
		return a.play.Select("Guard")
	case jumpStrike:
		return a.play.Select("Swing_Jumping")
	case frontGrip:
		return a.play.Select("HoldFront")
	case backGrip:
		return a.play.Select("HoldBack")
	case missedGrip:
		return a.play.Select("Holding")
	case drawingStrike:
		return a.play.Select("Swing_Draw")
	case chargedStrike:
		return a.play.Select("Swing_Shoot")
	default:
		return a.play.Select(a.idle)
	}
}

func (a *actorMotion) stanceClip(name string) bool {
	return a.play.Select(a.stance+"_"+name) || a.play.Select(name) || a.play.SelectSuffix("_"+name)
}

func (a *actorMotion) walkingClip() bool {
	name := a.play.Name()
	switch {
	case a.state == striding:
		return name == "MoveForward" || strings.HasSuffix(name, "_MoveForward")
	case a.state >= firstGuardStep && int(a.state-firstGuardStep) < len(strideClips):
		return strings.HasPrefix(name, "Guard_Move")
	case a.state == runningThrow:
		return name == "Range_Shoot_Run"
	}
	return false
}

func (a *actorMotion) update(model rl.Model, dt, rate float32, state movementState, pos rl.Vector3, facing float32) {
	if state != defeated && !state.isRecovery() && a.advanceWeaponChange(model, dt, pos, facing) {
		return
	}
	if state == standing || state == striding || state == walking {
		end := a.play.LastFrameTime()
		if state != standing {
			end = min(end, .08)
		}
		// Swing_Jumping already contains the crouch and recovery. Playing
		// the weapon's Landing clip afterwards bends the knees a second time.
		if a.state == airborne || a.state == airThrow || a.state == landing && a.time < end {
			state = landing
		}
	}
	previous := a.state
	changed := a.selectMovement(state)
	if changed && isCombo(previous) && isCombo(state) && state != meleeStrike {
		// Finish the handoff before the next clip's first weapon contact.
		hit, ok := a.comboImpactTime(state)
		if ok {
			a.play.BlendFromCurrentPose(min(.075, hit))
		}
	}
	if changed && previous == jumpStrike {
		a.play.BlendFromCurrentPose(.10)
	}
	if state == drawingBow && a.stance == "Bow" && a.play.Name() == "Range_Draw" {
		a.time = float64(a.bowTension) * a.play.LastFrameTime()
		if a.bowTension >= 1 && a.play.Select("Range_Standby") {
			a.time = 0
		}
	} else if changed {
		a.time = 0
		if previous == jumpStrike && state == airborne {
			// A ledge can leave time to fall after the strike. Start in the
			// descending pose instead of showing takeoff again in mid-air.
			a.time = a.play.LastFrameTime()
		}
	} else if !a.paused {
		if state == attacking && a.stance == "Bow" && a.play.Name() == bowPickupClip {
			// Give the hand time to clear the quiver and settle on the bow.
			rate *= .62
		}
		a.time += float64(dt * rate)
		if state == drawingBow && a.play.Name() == "Range_Draw" && a.time >= a.play.LastFrameTime() && a.play.Select("Range_Standby") {
			a.time = 0
		} else if state == drawingFireBall && a.play.Name() == "Range_Draw_R" && a.time >= a.play.LastFrameTime() && a.play.Select("Range_Standby_R") {
			a.time = 0
		} else if state == drawingStrike && a.play.Name() == "Swing_Draw" && a.time >= a.play.LastFrameTime() {
			if a.play.Select("Swing_Standby") {
				a.time = 0
			} else {
				a.time = a.play.LastFrameTime()
			}
		} else if state == attacking && a.stance == "Bow" && a.play.Name() == "Range_Shoot" && a.time >= a.play.LastFrameTime() && a.pickupAt > 0 {
			over := a.time - a.play.LastFrameTime()
			if a.play.Select(bowPickupClip) {
				a.time = min(a.play.LastFrameTime(), a.pickupAt+over*.62)
			}
		} else if state == airborne || state == airThrow || state == runningThrow || state == attacking || state == jumpStrike || state == defeated || state == frontGrip || state == backGrip || state == chargedStrike || state.isRecovery() {
			a.time = min(a.time, a.play.LastFrameTime())
		}
	} else {
		return
	}
	a.sampleActor(model, dt, pos, facing)
}

func (a *actorMotion) advanceWeaponChange(model rl.Model, dt float32, pos rl.Vector3, facing float32) bool {
	if a.state != changingWeapon {
		return false
	}
	a.time += float64(dt)
	if a.time >= a.play.Duration() {
		a.selectMovement(standing)
		a.time = 0
	}
	a.sampleActor(model, dt, pos, facing)
	return true
}

func (a *actorMotion) sample(model rl.Model) {
	a.play.Sample(a.time)
	a.uploadPose(model)
}

func (a *actorMotion) sampleActor(model rl.Model, dt float32, pos rl.Vector3, facing float32) {
	position := [3]float32{pos.X, pos.Y, pos.Z}
	heading := float64(facing) * math.Pi / 180
	travel := [3]float32{a.aimTravel.X, 0, a.aimTravel.Z}
	pitch := a.aimPitch
	if a.stance == "Bow" && a.state == attacking {
		// Follow the sight through release, then stand upright to
		// reach over the shoulder even after a steeply angled shot.
		weight := max(0, min(1, (.32-a.time)/.24))
		pitch *= weight * weight * (3 - 2*weight)
	}
	sprint := float32(0)
	if a.state == striding && a.walkingClip() {
		sprint = a.sprintBlend
	}
	mode := rkassets.GroundClip
	switch {
	case a.state == walking:
		mode = rkassets.GroundWalk
	case a.aiming && a.stance == "Shuriken":
		mode = rkassets.GroundThrow
	case a.aiming || a.state == drawingStrike:
		mode = rkassets.GroundAim
	}
	a.stepContacts = a.play.SampleGroundMotion(a.time, dt, position, heading, pitch, mode, travel, sprint)
	a.uploadPose(model)
}

func (a *actorMotion) uploadPose(model rl.Model) {
	if a.play != nil && a.play.MeshPending() {
		return
	}
	a.drawRadius = 0
	if l := reliefLODs[model.Meshes]; l != nil {
		l.baseDirty, l.fineDirty = true, true
		return
	}
	a.writePose(model, a.vertices, true)
}

func (a *actorMotion) writePose(model rl.Model, order []uint32, refine bool) {
	a.uploadAttribute(model, 0, a.play.Positions, order, refine)
	a.uploadAttribute(model, 2, a.play.Normals, order, refine)
}

// Only the GL thread writes a pose, and UpdateMeshBuffer copies the
// data before returning. A single staging slice suffices for every body,
// including both detail levels. The GPU meshes themselves stay independent.
var poseScratch [][3]float32

// The uploader expands each triangle corner to a GPU vertex. Both attributes must
// use the same corner order when the skeleton changes pose.
func (a *actorMotion) uploadAttribute(model rl.Model, slot int, values [][3]float32, order []uint32, refine bool) {
	if refine && len(a.midpoints) > 0 {
		copy(a.refined, values)
		for j, pair := range a.midpoints {
			a.refined[len(values)+j] = mean3(a.refined[pair[0]], a.refined[pair[1]])
		}
		values = a.refined
	}
	for j, i := range order {
		poseScratch[j] = values[i]
	}
	// Upload the contiguous native float triples directly. No corner
	// serialization, conversion or allocation in the animation loop.
	b := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(poseScratch))), len(order)*12)
	for _, mesh := range model.GetMeshes() {
		n := int(mesh.VertexCount) * 12
		rl.UpdateMeshBuffer(mesh, slot, b[:n], 0)
		b = b[n:]
	}
}

func uploadParts(pack *rkassets.XFS2, parts []rkassets.CostumePart) (rl.Model, error) {
	renderParts := slices.Clone(parts)
	refined := false
	for i, part := range parts {
		mesh, parents := tessellateLames(part)
		renderParts[i].Mesh = mesh
		refined = refined || len(parents) > 0
	}
	model, err := uploadRenderParts(pack, renderParts, nil)
	if err == nil && crowdSources != nil {
		crowdSources[model.Meshes] = crowdSource(parts, renderParts, model)
	}
	if err == nil && refined {
		attachReliefLOD(model, parts, renderParts, nil)
	}
	return model, err
}

type costumeMaterial struct {
	garment    int
	ref        string
	override   *image.NRGBA
	tint       color.RGBA
	visibility rkassets.SurfaceVisibility
	cracked    bool
	paint      *rkassets.ArmorPaint
}

// Hand the original RGBA samples to the GPU without a temporary PNG
// round trip. Bind each successful upload to its owner immediately, so
// a later failure is covered by the model's usual cleanup.
func (key costumeMaterial) upload(pack *rkassets.XFS2, parts []rkassets.CostumePart, mat *rl.Material) (*reliefBinding, error) {
	setVisibility(mat, key.visibility)
	if key.ref == "" {
		return nil, nil
	}
	img := key.override
	if img == nil {
		var err error
		img, err = pack.TextureImage(key.ref)
		if err != nil {
			return nil, err
		}
	}
	albedo := img
	if key.paint != nil {
		albedo = key.paint.Image(nil)
	}
	put := func(slot int32, pixels *image.NRGBA) error {
		tex := menuTexture(pixels)
		if tex.ID == 0 {
			return errors.New("no se pudo cargar la textura de equipo")
		}
		rl.SetTextureWrap(tex, rl.WrapRepeat)
		mat.GetMap(slot).Texture = tex
		return nil
	}
	if err := put(rl.MapAlbedo, albedo); err != nil {
		return nil, err
	}
	finish := playerFinish(key.ref, key.visibility)
	if localTextures.baseOnly || finish == paintedFinish {
		return nil, nil
	}
	surfaces := playerSurfaces(key.ref, img, key.tint, key.override != nil)
	var coverage *image.NRGBA
	if key.paint != nil {
		coverage = key.paint.FitMaterials(surfaces.ids, byte(skin), func(ref string, original *image.NRGBA, tint color.RGBA) *image.Gray {
			return playerSurfaces(ref, original, tint, false).ids
		})
	}
	if err := put(rl.MapNormal, smithDetailMap(albedo, surfaces)); err != nil {
		return nil, err
	}
	if !key.visibility.FullBright {
		mat.Params[3] = float32(finish)
	}
	trilinear.apply(&mat.GetMap(rl.MapNormal).Texture, "")
	review := playerCatalog[key.ref]
	if review.Models == 0 {
		return nil, nil
	}
	mask := occupiedAtlas(parts, key.ref, key.override, review.Size)
	var binding *reliefBinding
	if key.override == nil {
		binding = &reliefBinding{mat: mat, mask: mask, surfaces: surfaces, cutout: key.visibility.Alpha == rkassets.Cutout}
	}
	if key.visibility.Alpha == rkassets.Cutout {
		original := mask
		mask = image.NewGray(original.Bounds())
		copy(mask.Pix, original.Pix)
		maskCutouts(mask, albedo)
	}
	heights := review.heightMap(key.ref, albedo, mask, key.override == nil && key.paint == nil, surfaces)
	if err := put(rl.MapMetalness, heights); err != nil {
		return nil, err
	}
	trilinear.apply(&mat.GetMap(rl.MapMetalness).Texture, "")
	mat.Params[3] = lameFinish
	if finish == plateFinish {
		mat.Params[3] = raisedPlateFinish
	}
	if key.visibility.FullBright {
		mat.Params[3] = luminousReliefFinish
	}
	if coverage != nil {
		if err := put(rl.MapRoughness, coverage); err != nil {
			return nil, err
		}
		trilinear.apply(&mat.GetMap(rl.MapRoughness).Texture, "")
	}
	if coverage != nil || key.cracked {
		mat.Params[3] += crackedFinishFlag
	}
	return binding, nil
}

func uploadRenderParts(pack *rkassets.XFS2, parts []rkassets.CostumePart, motion *actorMotion) (rl.Model, error) {
	runs, ordered, err := costumeBatches(parts)
	if err != nil {
		return rl.Model{}, err
	}
	model, err := uploadCostumeMeshes(runs, ordered, motion != nil)
	if err != nil {
		return rl.Model{}, err
	}
	if motion != nil {
		for _, key := range ordered {
			motion.garmentSlots = append(motion.garmentSlots, key.garment)
		}
	}
	reliefBindings := make([]*reliefBinding, len(ordered))
	for i, key := range ordered {
		binding, err := key.upload(pack, parts, &model.GetMaterials()[i])
		if err != nil {
			unloadTexturedModel(model)
			return rl.Model{}, fmt.Errorf("%s: %w", key.ref, err)
		}
		reliefBindings[i] = binding
	}
	if err := attachSeamWeights(model, parts); err != nil {
		unloadTexturedModel(model)
		return rl.Model{}, err
	}
	for i, key := range ordered {
		// Fitted overlays can use a different alpha mask on the same atlas.
		if key.override == nil {
			mat := &model.GetMaterials()[i]
			relief := reliefBindings[i]
			localTextures.bindPaint(&mat.GetMap(rl.MapAlbedo).Texture, key.ref, true, relief, key.paint)
		}
	}
	return model, nil
}
