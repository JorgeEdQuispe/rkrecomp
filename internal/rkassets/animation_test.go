package rkassets

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestV292DaggerOpeningTravel(t *testing.T) {
	pack := movementTestPack(t)
	p, err := pack.NewPlayback("modelssv/players/battlebow/standard/01_body/body_00/battlebow.smc", nil)
	if err != nil {
		t.Fatal(err)
	}
	const frame = float32(1.0 / 30)
	if got := p.ClipTravel("Swing_1", 0, frame); math.Abs(float64(got)) > .00001 {
		t.Fatalf("dagger reference pose moved the player %.3f m", got)
	}
	// A slow frame can span both the reference key and an actual step.
	want := p.ClipTravel("Swing_1", frame, frame*2)
	if got := p.ClipTravel("Swing_1", 0, frame*2); want <= 0 || math.Abs(float64(got-want)) > .00001 {
		t.Fatalf("first active dagger step: %.3f m, slow frame %.3f m", want, got)
	}
}

func movementTestPack(t *testing.T) *XFS2 {
	t.Helper()
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 player models")
	}
	f, err := os.Open(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	pack, err := OpenXFS2(f, info.Size())
	if err != nil {
		t.Fatal(err)
	}
	return pack
}

func TestV292WalkingSteps(t *testing.T) {
	pack := movementTestPack(t)
	for _, class := range []string{"ninja", "swordman", "blacksmith", "battlebow", "mage"} {
		for _, form := range []string{"standard/01_body/body_00", "chaos"} {
			if class == "ninja" && form != "chaos" {
				continue // original weapon strides are covered by TestV292FootContacts
			}
			t.Run(class+"/"+form, func(t *testing.T) {
				v, err := pack.NewPlayback("modelssv/players/"+class+"/"+form+"/"+class+".smc", nil)
				if err != nil {
					t.Fatal(err)
				}
				if !v.SelectSuffix("_Stand") {
					t.Fatal("missing standing pose for walk")
				}
				var plants [2]int
				const dt = 1. / 60
				var last = -1
				for i := range 120 {
					travel := [3]float32{0, 0, -1.5 * dt}
					contacts := v.SampleGroundMotion(float64(i)*dt, dt, [3]float32{0, 0, float32(i) * travel[2]}, 0, 0, GroundWalk, travel, 0)
					for side, down := range contacts {
						if down {
							if last == side {
								t.Fatal("two consecutive plants on the same foot")
							}
							plants[side]++
							last = side
						}
					}
				}
				if plants[0] < 2 || plants[1] < 2 {
					t.Fatalf("missing alternating foot contacts: %v", plants)
				}
			})
		}
	}
}

// Compare poses at the same clip time: playing the trot faster alone
// must not pass this test. Check both swing and the authored toe plants.
func TestV292SprintStride(t *testing.T) {
	pack := movementTestPack(t)
	for class, weapon := range map[string]string{"battlebow": "Dirk", "blacksmith": "Maul", "mage": "Wand", "ninja": "Katana", "swordman": "Sword"} {
		v, err := pack.NewPlayback("modelssv/players/"+class+"/standard/01_body/body_00/"+class+".smc", nil)
		if err != nil {
			t.Fatal(err)
		}
		if !v.Select(weapon + "_MoveForward") {
			t.Fatal(class, "missing stride cycle")
		}
		for _, name := range []string{"L_Toe", "R_Toe"} {
			var planted bool
			var lift, reach float32
			for i := range 60 {
				tm := float64(i) * v.Duration() / 60
				v.Sample(tm)
				before, _ := v.BonePose(name)
				v.SampleGroundMotion(tm, 1./60, [3]float32{}, 0, 0, GroundClip, [3]float32{}, 1)
				after, _ := v.BonePose(name)
				if before[1][3] <= .02 {
					planted = true
					if after != before {
						t.Fatal(class, name, "sprint displaced a planted toe")
					}
				}
				lift = max(lift, after[1][3]-before[1][3])
				reach = max(reach, float32(math.Abs(float64(after[2][3]-before[2][3]))))
			}
			if !planted || lift < .025 || reach < .025 {
				t.Fatal(class, name, "indistinct sprint stride", planted, lift, reach)
			}
		}
	}
}

// Hold the body pose still so head movement cannot disguise a rigid
// ponytail. Include every body variant: some replace the attachment rig.
func TestV292CostumeSecondaryMotion(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 player models")
	}
	f, err := os.Open(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		t.Fatal(err)
	}
	pack, err := OpenXFS2(f, info.Size())
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"mage", "ninja", "battlebow", "swordman", "blacksmith"} {
		checkWeaponCases(t, pack, class)
		paths := append(pack.BodyOutfits(class), "modelssv/players/"+class+"/chaos/"+class+".smc")
		moving := 0
		for _, path := range paths {
			parts, err := pack.ReadCostume(path)
			if err != nil {
				t.Fatal(path, err)
			}
			v, err := pack.NewPlayback(path, parts)
			if err != nil {
				t.Fatal(path, err)
			}
			if path == "modelssv/players/mage/standard/01_body/body_02/mage.smc" || path == "modelssv/players/battlebow/standard/01_body/body_08/battlebow.smc" {
				checkRearViewJump(t, v, path)
			}
			v.Sample(0)
			rest := slices.Clone(v.Positions)
			for frame := range 20 {
				v.SampleActor(0, 1./60, [3]float32{0, 0, -float32(frame) * .12}, 0)
			}
			offset, flex := 0, 0
			bodyFlex := make(map[int]bool)
			for _, joint := range v.bodyMotion.joints {
				bodyFlex[joint.bone] = true
			}
			for _, part := range v.parts {
				var maxDistSq float32
				hasMovingWeight := false
				for i := range part.mesh.Positions {
					canMove := part.flex != nil
					if part.attachment < 0 && len(part.mesh.Weights) > 0 {
						for _, w := range part.mesh.Weights[i] {
							if w.weight > 0 && bodyFlex[part.bones[w.bone]] {
								canMove = true
								hasMovingWeight = true
							}
						}
					}
					var distSq float32
					for j, x := range v.Positions[offset+i] {
						dx := x - rest[offset+i][j]
						distSq += dx * dx
					}
					if math.IsNaN(float64(distSq)) {
						t.Fatal(path, "non-finite vertex")
					}
					maxDistSq = max(maxDistSq, distSq)
					if !canMove && distSq > 1e-12 {
						t.Fatal(path, "secondary motion displaced an unweighted vertex")
					}
				}
				if part.flex != nil || hasMovingWeight {
					flex++
					if maxDistSq < 1e-8 {
						t.Fatalf("%s: %s stayed rigid", path, part.mesh.BoneNames)
					}
				} else if maxDistSq != 0 {
					t.Fatal(path, "secondary motion displaced a rigid piece or the body")
				}
				offset += len(part.mesh.Positions)
			}
			if path == "modelssv/players/mage/standard/01_body/body_00/mage.smc" && flex != 2 {
				t.Fatal("expected both mage cape and ponytail")
			}
			moving += flex
		}
		t.Logf("%s: %d bodies, %d flexible meshes", class, len(paths), moving)
	}
}

func checkWeaponCases(t *testing.T, pack *XFS2, class string) {
	t.Helper()
	names := map[string][2]string{
		"mage": {"wand", "mace"}, "ninja": {"katana", "shuriken"}, "battlebow": {"dirk", "bow"},
		"swordman": {"sword", "dagger"}, "blacksmith": {"maul", "axe"},
	}[class]
	root := "modelssv/players/" + class + "/standard/"
	weapons := [2]string{
		root + "05_item/weapon_primary/primary_01/" + names[0] + ".smc",
		root + "05_item/weapon_secondary/secondary_01/" + names[1] + ".smc",
	}
	body := root + "01_body/body_00/" + class + ".smc"
	parts, err := pack.ReadEquippedCostume(body, ArmorSet{}, weapons)
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]int{}
	for _, part := range parts {
		cases[part.rootAttachment]++
	}
	// Other classes also use Ponytail_D for parts of the base costume.
	base, err := pack.ReadCostume(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range base {
		cases[part.rootAttachment]--
	}
	if (cases["Case_D"] == 1) != (class != "mage") || (cases["Ponytail_D"] == 1) != (class == "battlebow") || cases["Weapon01_OFF"] != 0 {
		t.Fatal(class, "weapon cases attached to wrong sockets", cases)
	}
}

// A mostly depth-only bend is practically invisible from the gameplay
// camera. Compare the lower half of each actual mesh to its rigid socket
// during a vertical jump in the pictured outfits, not just one bone angle.
func checkRearViewJump(t *testing.T, v *Playback, path string) {
	t.Helper()
	if !v.SelectSuffix("_Jump") {
		t.Fatal(path, "missing jump")
	}
	peak := make([]float32, len(v.parts))
	for frame := 0; frame < 60; frame++ {
		at := float64(frame) / 60
		y := max(0, float32(9.8*at-10*at*at))
		v.SampleActor(min(at, v.LastFrameTime()), 1./60, [3]float32{0, y, 0}, 0)
		offset := 0
		for i, part := range v.parts {
			if part.flex != nil && frame >= 30 {
				lo, hi := part.mesh.Positions[0][1], part.mesh.Positions[0][1]
				for _, p := range part.mesh.Positions {
					lo = min(lo, p[1])
					hi = max(hi, p[1])
				}
				var sum float32
				var count int
				for k, p := range part.mesh.Positions {
					if p[1] > (hi+lo)*.5 {
						continue
					}
					base := v.bones[part.attachment].delta.point(p)
					// Screen horizontal axis for the straight rear view.
					sum += float32(math.Abs(float64(v.Positions[offset+k][0] - base[0])))
					count++
				}
				if count > 0 && hi > lo {
					peak[i] = max(peak[i], sum/(float32(count)*(hi-lo)))
				}
			}
			offset += len(part.mesh.Positions)
		}
	}
	for i, p := range v.parts {
		if p.flex != nil && peak[i] < .12 {
			t.Fatalf("%s, mesh %d: rear-view sweep only %.1f%% of length", path, i, 100*peak[i])
		}
	}
}

func TestV292HeldWeaponOrnaments(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 weapon skins")
	}
	openPack := func(name string) *XFS2 {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		info, err := f.Stat()
		if err != nil {
			t.Fatal(err)
		}
		pack, err := OpenXFS2(f, info.Size())
		if err != nil {
			t.Fatal(err)
		}
		return pack
	}
	models := openPack("ModelsSV.xfs")
	catalog, err := openPack("DataSetup.xfs").ReadWardrobe(models)
	if err != nil {
		t.Fatal(err)
	}
	var checked int
	for _, slots := range catalog {
		for _, weapons := range slots[PrimarySkin:] {
			for _, item := range weapons {
				parts, err := models.ReadCostume(item.Model)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.ContainsFunc(parts, func(p CostumePart) bool { return p.Mesh.HasFlexibleWeights() }) {
					continue
				}
				v, err := models.NewPlayback(item.Model, parts)
				if err != nil {
					t.Fatal(err)
				}
				v.Sample(0)
				rest := slices.Clone(v.Positions)
				for frame := range 20 {
					// The wielder stands still while the hand swings the weapon.
					s, c := float32(math.Sin(float64(frame)*.07)), float32(math.Cos(float64(frame)*.07))
					grip := bindMatrix{{c, -s, 0, float32(frame) * .045}, {s, c, 0, 1}, {0, 0, 1, 0}}
					v.SampleHeldWeapon(1./60, [3]float32{}, .8, grip)
				}
				moved := false
				offset := 0
				for _, p := range parts {
					for i, weights := range p.Mesh.Weights {
						at := offset + i
						delta := [3]float32{}
						for k := range delta {
							delta[k] = v.Positions[at][k] - rest[at][k]
						}
						if dot(delta, delta) > 1e-10 {
							if !slices.ContainsFunc(weights, func(w boneWeight) bool { return w.weight > 0 && isFlexJoint(p.Mesh.BoneNames[w.bone]) }) {
								t.Fatalf("%s %d: rigid weapon vertex moved", item.Name, item.ID)
							}
							moved = true
						}
					}
					offset += len(p.Mesh.Positions)
				}
				if !moved {
					t.Fatalf("%s %d: ornament stayed rigid", item.Name, item.ID)
				}
				checked++
			}
		}
	}
	if checked != 11 {
		t.Fatalf("checked %d v292 ornamented weapon skins, want 11", checked)
	}
}

func TestAccessoryJumpAndLanding(t *testing.T) {
	// A short pinned strand, inclined backwards like the mage's ponytail.
	bind := bindMatrix{{1, 0, 0, 0}, {0, 1, 0, 1}, {0, 0, 1, 0}}
	end := bind
	end[1][3], end[2][3] = .8, .12
	part := CostumePart{Mesh: &Mesh{}, flexSkeleton: []bindBone{{"PT_000", "", bind}, {"PT_001", "PT_000", end}}}
	identity := bindMatrix{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}}
	var reference [2]float32
	for _, fps := range []int{144, 60, 30, 12} {
		r, _, err := newAccessoryRig(part)
		if err != nil {
			t.Fatal(err)
		}
		idle, _, err := newAccessoryRig(part)
		if err != nil {
			t.Fatal(err)
		}
		dt := 1 / float32(fps)
		var bends [2]float32
		for frame := 0; frame <= 3*fps; frame++ {
			at := float32(frame) * dt
			world := identity
			world[1][3] = max(0, 10*at*(1-at))
			r.pose(identity, world, dt)
			idle.pose(identity, identity, dt)
			root, tip := r.bones[0].global, r.bones[1].global
			if root.point([3]float32{}) != bind.point([3]float32{}) {
				t.Fatal("jump detached root")
			}
			link := between(root, tip)
			rest := between(bind, end)
			if math.Abs(float64(dot(link, link)-dot(rest, rest))) > 1e-6 {
				t.Fatal("jump stretched link")
			}
			if frame == fps/3 {
				bends[0] = r.motion.joints[0].angle[0]
			}
			if frame == fps {
				bends[1] = r.motion.joints[0].angle[0]
			}
		}
		if bends[0] < .035 || bends[1] > -.035 {
			t.Fatalf("%d FPS: missing distinct ascent/descent: %v", fps, bends)
		}
		if fps == 144 {
			reference = bends
		}
		for i, x := range bends {
			if math.Abs(float64(x-reference[i])) > .025 {
				t.Fatalf("%d FPS: bend %v vs %v", fps, bends, reference)
			}
		}
		for i, joint := range r.motion.joints {
			for k, angle := range joint.angle {
				if math.Abs(float64(angle-idle.motion.joints[i].angle[k])) > 1e-4 {
					t.Fatal("landing impulse did not settle back to idle", joint.angle)
				}
			}
		}
	}
}

func TestAnimationUsesParentSpaceAndLoops(t *testing.T) {
	// A root translates by two units between frames 0 and 2. Its child
	// starts one unit to the right. Both a weighted vertex and an attached
	// mesh are already in model space; neither should gain that unit twice.
	var b bytes.Buffer
	b.WriteString("ANIM")
	put(t, &b, uint32(14), uint32(1), uint32(0), uint32(4))
	b.WriteString("idle")
	put(t, &b, float32(.5), uint32(3), [3]uint32{}, uint32(1), uint32(4))
	b.WriteString("root")
	put(t, &b, [12]float32{}, uint32(2), uint16(0), uint16(65535), [3]float32{},
		uint16(2), uint16(1111), [3]float32{2}, uint32(0), float32(0), uint32(0))
	clips, err := readClips(b.Bytes(), map[string]int{"root": 0, "child": 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := readClips(b.Bytes()[:b.Len()-1], map[string]int{"root": 0}); err == nil {
		t.Fatal("accepted truncated clip")
	}
	identity := bindMatrix{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}}
	child := identity
	child[0][3] = 1
	mesh := &Mesh{Positions: [][3]float32{{2, 3, 4}}, Normals: [][3]float32{{0, 1, 0}}, Weights: [][]boneWeight{{{bone: 0, weight: 1}}}}
	p := Playback{clips: clips, bones: []poseBone{{parent: -1, local: identity, inverse: identity}, {parent: 0, local: child, inverse: child.inverseRigid()}},
		parts: []skinnedPart{{mesh: mesh, attachment: -1, bones: []int{1}}, {mesh: mesh, attachment: 1}}, Positions: make([][3]float32, 2), Normals: make([][3]float32, 2)}
	for _, seconds := range []float64{.25, 1.75} {
		p.Sample(seconds)
		for i, pos := range p.Positions {
			if p.Normals[i] != mesh.Normals[0] {
				t.Fatalf("translation changed normal: %v", p.Normals[i])
			}
			if pos != [3]float32{2.5, 3, 4} {
				t.Fatalf("time %g: %v", seconds, pos)
			}
		}
	}
}

func TestV292WeaponSignals(t *testing.T) {
	p := movementTestPack(t)
	active, windows := 0, 0
	for _, name := range []string{"swordman", "ninja", "blacksmith", "battlebow", "mage"} {
		for _, form := range []string{"/standard/01_body/body_00/", "/chaos/"} {
			smc := "modelssv/players/" + name + form + name + ".smc"
			v, err := p.NewPlayback(smc, nil)
			if err != nil {
				t.Fatal(err)
			}
			for i := range v.clips {
				v.current = i
				touched := false
				for _, bone := range []string{"THUNDER_Flag", "SPARK_Flag", "FLAME_Flag", "CHI_Flag"} {
					intervals := v.ClipFlagWindows(v.Name(), bone)
					if len(intervals) == 0 {
						if v.FlagActive(bone, 0) {
							t.Fatal("stale signal", smc, v.Name(), bone)
						}
						continue
					}
					touched = true
					last := float32(0)
					for _, span := range intervals {
						if span[0] > last && v.FlagActive(bone, float64(last+span[0])/2) {
							t.Fatal("gap", smc, v.Name(), bone, span)
						}
						point := float64(span[0]+span[1]) / 2
						if !v.FlagActive(bone, point) || !v.FlagActive(bone, point+v.Duration()) {
							t.Fatal("pulse", smc, v.Name(), bone, span)
						}
						windows++
						last = span[1]
					}
					if last+1e-4 < float32(v.LastFrameTime()) && v.FlagActive(bone, v.LastFrameTime()) {
						t.Fatal("trailing signal", smc, v.Name(), bone)
					}
				}
				if touched {
					active++
				}
			}
		}
	}
	if active != 61 {
		t.Fatal("clips", active)
	}
	t.Log(active, "clips", windows, "pulses")
}

func TestV292SharedAnimationTracks(t *testing.T) {
	src := movementTestPack(t)
	pack := src.WithAnimationCache()
	if src.animationCache != nil {
		t.Fatal("borrowed pack was mutated")
	}
	for _, class := range []string{"ninja", "swordman", "blacksmith", "battlebow", "mage"} {
		for _, form := range []string{"standard/01_body/body_00", "chaos"} {
			path := "modelssv/players/" + class + "/" + form + "/" + class + ".smc"
			load := func() *Playback {
				v, err := pack.NewPlayback(path, nil)
				if err != nil {
					t.Fatal(err)
				}
				return v
			}
			a, b := load(), load()
			i := a.current
			if &a.clips[i] == &b.clips[i] || &a.clips[i].tracks[0] != &b.clips[i].tracks[0] || &a.bones[0] == &b.bones[0] {
				t.Fatal("ownership", path)
			}
			saved := slices.Clone(b.bones)
			a.FootContacts(0, .25)
			a.Next(1)
			a.Sample(.22)
			if b.current != i || a.current == i || !slices.Equal(saved, b.bones) || a.clips[i].steps == nil || b.clips[i].steps != nil || load().clips[i].steps != nil {
				t.Fatal("playback contamination", path)
			}
		}
	}
}

func TestV292AccessoryRestart(t *testing.T) {
	pack := movementTestPack(t)
	const path = "modelssv/players/ninja/standard/01_body/body_00/ninja.smc"
	parts, err := pack.ReadCostume(path)
	if err != nil {
		t.Fatal(err)
	}
	v, err := pack.NewPlayback(path, parts)
	if err != nil || !v.Select("Katana_MoveForward") {
		t.Fatal("ninja stride", err)
	}
	stride := func() {
		v.Sample(0)
		for i := range 50 {
			v.SampleActor(float64(i)/60, 1./60, [3]float32{0, 0, float32(i) * .05}, .3)
		}
	}
	stride()
	positions, normals := slices.Clone(v.Positions), slices.Clone(v.Normals)
	stride()
	if !slices.Equal(positions, v.Positions) || !slices.Equal(normals, v.Normals) {
		t.Fatal("the first stride inherited accessory motion from the previous round")
	}
}

// Deferring a render must keep all the data consumed by combat up to date,
// including foot contacts and attachments that move independently of a clip.
func TestV292DeferredMesh(t *testing.T) {
	pack := movementTestPack(t).WithAnimationCache()
	for class, weapon := range map[string]string{"battlebow": "Dirk", "blacksmith": "Maul", "mage": "Wand", "ninja": "Katana", "swordman": "Sword"} {
		path := "modelssv/players/" + class + "/standard/01_body/body_00/" + class + ".smc"
		parts, err := pack.ReadCostume(path)
		if err != nil {
			t.Fatal(err)
		}
		newRig := func() *Playback {
			v, err := pack.NewPlayback(path, parts)
			if err != nil || !v.Select(weapon+"_MoveForward") {
				t.Fatal(class, "load stride", err)
			}
			v.Sample(0)
			return v
		}
		full, batched := newRig(), newRig()
		batched.DeferMesh()
		if batched.FlushMesh() || batched.MeshPending() {
			t.Fatal(class, "empty batch")
		}
		frame := 0
		for _, ticks := range []int{1, 4, 24, 48} {
			before := slices.Clone(batched.Positions)
			batched.DeferMesh()
			for range ticks {
				frame++
				sample := func(v *Playback) [2]bool {
					tm := float64(frame) / 60
					pos := [3]float32{0, 0, float32(frame) * .05}
					return v.SampleGroundMotion(tm, 1./60, pos, tm, 0, GroundWalk, [3]float32{0, 0, .05}, .8)
				}
				if sample(full) != sample(batched) || !batched.MeshPending() || !slices.Equal(before, batched.Positions) {
					t.Fatal(class, frame, "foot contacts or early mesh update")
				}
				for _, name := range full.boneNames {
					want, ok := full.ContactPose(name)
					if got, found := batched.ContactPose(name); found != ok || got != want {
						t.Fatal(class, frame, name, "stale contact pose")
					}
				}
			}
			if !batched.FlushMesh() || batched.MeshPending() || batched.FlushMesh() ||
				!slices.Equal(full.Positions, batched.Positions) || !slices.Equal(full.Normals, batched.Normals) {
				t.Fatal(class, ticks, "different visible pose after flush")
			}
		}
	}
}
