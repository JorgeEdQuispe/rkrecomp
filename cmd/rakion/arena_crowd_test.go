package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestCrowdBatchesUseNearestInstance(t *testing.T) {
	b := arenaCrowd{order: []string{"a", "b"}, looks: map[string]*crowdAppearance{
		"a": {order: []string{"run"}, clips: map[string]cardClip{
			"run": {name: "run", period: 2, cache: make([]bakedPose, 2), poses: [][]int{nil, {0, 1}}},
		}},
		"b": {order: []string{"walk"}, clips: map[string]cardClip{
			"walk": {name: "walk", period: 3, cache: make([]bakedPose, 1), poses: [][]int{{2, 3}}},
		}},
	}}
	enemies := make([]stageCreature, 4)
	for i, z := range []float32{10, 6, 1, 7} {
		enemies[i].pos.Z = z
	}
	b.groupPoses(enemies)
	if len(b.batches) != 2 || b.batches[0].id != "b" || !slices.Equal(b.batches[1].indices, []int{1, 0}) || b.batches[1].time != 1 {
		t.Fatal(b.batches)
	}
	b.eye.Z = 11
	b.groupPoses(enemies)
	if len(b.batches) != 2 || b.batches[0].id != "a" || !slices.Equal(b.batches[1].indices, []int{3, 2}) {
		t.Fatal(b.batches)
	}
}

func TestCrowdOcclusionKeepsPartialSilhouettes(t *testing.T) {
	full := rl.NewVector4(0, 0, 1, 1)
	b := arenaCrowd{solid: []rl.Vector4{rl.NewVector4(.125, .125, .875, .875), {}}}
	front := arenaInstance{center: rl.Vector3{Z: 2}, span: 4, crop: full}
	back := arenaInstance{center: rl.Vector3{Z: 5}, span: 1, tile: 1, crop: full}
	edge := back
	edge.center.X = 3.6
	// A narrow card in the same depth bin cannot be assumed to be behind
	// the first entry, even where their projected rectangles coincide.
	sameBin := back
	sameBin.center.Z = 1.9
	b.depthBins[0] = []arenaInstance{front, sameBin}
	b.depthBins[1] = []arenaInstance{back, edge}
	b.collectUncovered(rl.Vector3{}, rl.Vector3{Z: 1}, rl.Vector3{X: 1}, up, rl.MatrixIdentity())
	if b.hiddenCards != 1 || len(b.instances) != 3 || b.instances[1] != sameBin || b.instances[2] != edge {
		t.Fatalf("expected only the fully hidden rear card to be skipped: %+v", b.instances)
	}
}

// Exercise the real archive, atlas shaders and wave tick together. The
// population must survive switching between all three draw representations.
func TestV292MixedArenaPopulation(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original v292 packs")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(800, 480, "Población mixta v292")
	defer rl.CloseWindow()
	sh := rl.LoadShaderFromMemory(crowdSceneVertex, crowdSceneFragment)
	defer rl.UnloadShader(sh)
	index, err := arenaIndex("Icefield")
	if err != nil {
		t.Fatal(err)
	}
	s := scene{arenaIndex: index, shader: sh, lights: newSceneLights(sh), smc: standardMage}
	defer s.lights.close()
	if err := s.load(filepath.Join(dir, "LevelsSV.xfs"), true); err != nil {
		t.Fatal(err)
	}
	defer s.level.unload()
	if err := s.load(filepath.Join(dir, "ModelsSV.xfs"), false); err != nil {
		t.Fatal(err)
	}
	defer s.actor.unload()
	defer s.surface.close()
	const population = 12000
	settings := loadDisplaySettings("")
	if err := s.runArenaLoad(settings, population, 1); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	img := rl.LoadImageFromTexture(m.crowd.sheet.Texture)
	if img == nil || img.Data == nil {
		t.Fatal("unreadable crowd atlas")
	}
	defer rl.UnloadImage(img)
	pixels := rl.LoadImageColors(img)
	defer rl.UnloadImageColors(pixels)
	if s.lights.creatures.failed || s.lights.creatures.shader.ID == 0 || s.lights.creatures.instances < 0 {
		t.Fatal("the crowd lighting shader is unavailable")
	}
	if s.lights.solidSkins.failed || s.lights.solidSkins.shader.ID == 0 {
		t.Fatal("the opaque creature shader is unavailable")
	}
	if s.lights.fighter.failed || s.lights.fighter.shader.ID == 0 || s.lights.fighter.instances < 0 {
		t.Fatal("the crowd armour program is unavailable")
	}
	hard, masked := 0, 0
	for id, skin := range m.skins {
		for _, mat := range skin.model.GetMaterials() {
			if mat.Shader.ID == s.lights.fighter.shader.ID || mat.Shader.ID == s.lights.solidSkins.shader.ID {
				if !opaqueBrush(mat) || mat.Params[3] < 0 {
					t.Fatal("lost alpha test on", id)
				}
				if mat.Shader.ID == s.lights.fighter.shader.ID {
					hard++
				}
			} else if !opaqueBrush(mat) {
				masked++
			}
		}
	}
	if hard == 0 || masked == 0 {
		t.Fatal("expected both armour and cutouts", hard, masked)
	}
	checkCard := func(id string, cell int) {
		t.Helper()
		x, y := cell%m.crowd.columns*arenaCrowdTile, cell/m.crowd.columns*arenaCrowdTile
		var opaque int
		for row := y; row < y+arenaCrowdTile; row++ {
			start := row*int(img.Width) + x
			for col, p := range pixels[start : start+arenaCrowdTile] {
				if p.A >= 67 {
					opaque++
					if col == 0 || row == y || col == arenaCrowdTile-1 || row == y+arenaCrowdTile-1 {
						t.Errorf("%s: clipped silhouette in tile %d", id, cell)
						return
					}
				}
			}
		}
		if opaque == 0 || opaque == arenaCrowdTile*arenaCrowdTile {
			t.Errorf("%s: invalid silhouette in tile %d (%d covered pixels)", id, cell, opaque)
		}
	}
	checked := 0
	for id, look := range m.crowd.looks {
		wantSolid := id != "dragon" && id != "icewind" && !m.skins[id].foe.character
		if look.opaque != wantSolid {
			t.Errorf("%s: front depth eligibility %t, want %t", id, look.opaque, wantSolid)
		}
		for _, name := range look.order {
			first := look.clips[name].first
			for i := range arenaCrowdFrames * crowdViews {
				checkCard(id, first+i)
				checked++
			}
		}
	}
	t.Logf("%d appearances, %d atlas frames", len(m.crowd.looks), checked)
	overview := rl.NewCamera3D(rl.Vector3{Y: 170, Z: 250}, rl.Vector3{}, up, 65, rl.CameraPerspective)
	rl.BeginDrawing()
	rl.ClearBackground(slate)
	s.drawWorld(overview, false, 0)
	rl.EndDrawing()
	if len(m.enemies) != population || m.live() != population || m.crowd.visible < population*99/100 {
		t.Fatalf("expected full overview: %d actors, %d alive, %d in frame", len(m.enemies), m.live(), m.crowd.visible)
	}
	classes := map[string]int{}
	for i := range m.enemies {
		c := &m.enemies[i]
		classes[c.class]++
	}
	for _, tgt := range practiceTargets() {
		if classes[tgt.id] == 0 {
			t.Errorf("missing %s from mixed crowd", tgt.id)
		}
	}
	if len(m.crowd.instances) < population/2 {
		t.Fatal("distant actors did not batch")
	}
	focus := rl.Vector3Add(m.enemies[0].pos, up)
	cam := rl.NewCamera3D(rl.Vector3Add(focus, rl.Vector3{Z: 2}), focus, up, 60, rl.CameraPerspective)
	rl.BeginDrawing()
	rl.ClearBackground(slate)
	s.drawWorld(cam, false, 0)
	rl.EndDrawing()
	if !slices.Contains(m.crowd.full, 0) || m.crowd.shared == 0 || len(m.crowd.instances) == 0 {
		t.Fatalf("close view: full actors=%v, shared 3D=%d, distant=%d", m.crowd.full, m.crowd.shared, len(m.crowd.instances))
	}
	checkSharedPoses(t, &s, m, cam)
	checkFrontDepth(t, &s, m)
}

// A tight camera is sensitive to differences between CPU matrix math
// and the rotation applied by DrawModelEx on the final pass.
func checkFrontDepth(t *testing.T, s *scene, m *waveRun) {
	t.Helper()
	b := m.crowd
	wasFull, wasEye := b.full, b.eye
	defer func() { b.full, b.eye = wasFull, wasEye }()
	b.full = nil
	b.eye = rl.NewVector3(-8, 6, 75)
	actors := make([]stageCreature, 0, 8)
	for i, id := range []string{"blacktaurus", "dragon", "golem-event", "icewind", "panzer", "blackblazer", "crossbow", "irongolem"} {
		c := stageCreature{class: id, clip: b.looks[id].order[0], tint: rl.White, time: .32}
		c.enemyHP = 1
		c.pos = rl.NewVector3(-8.65+float32(i%3)*.7, 4.2, 73.6-float32(i)*.4)
		c.facing = float32(19.78 + 65.68*float64(i))
		actors = append(actors, c)
		b.full = append(b.full, i)
	}
	b.sortFront(actors, b.full)
	cam := rl.NewCamera3D(b.eye, rl.Vector3{X: -8, Y: 5.4, Z: 73}, up, 55, rl.CameraPerspective)
	rt := rl.LoadRenderTexture(708, 396)
	defer rl.UnloadRenderTexture(rt)
	mode := s.lights.activeMaterialMode
	defer s.lights.applyMaterialMode(mode)
	render := func(prepass bool, limit float32) []rl.Color {
		rl.BeginTextureMode(rt)
		rl.ClearBackground(rl.Blank)
		rl.BeginMode3D(cam)
		if prepass {
			b.frontDepth(actors, limit)
		}
		for _, i := range b.full {
			c := &actors[i]
			skin := m.skins[c.class]
			a := skin.motion
			a.play.Select(c.clip)
			a.time = c.time
			a.sample(skin.model)
			drawBM(skin.model, c.pos, up, c.facing, rl.NewVector3(1, 1, 1), c.tint)
		}
		rl.EndMode3D()
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(rt.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	for _, limit := range []float32{0, 200} {
		s.lights.applyMaterialMode(1)
		if limit > 0 {
			s.lights.applyMaterialMode(2)
		}
		ref, got := render(false, limit), render(true, limit)
		covered, changed := 0, 0
		for i, c := range ref {
			if c.A > 0 {
				covered++
			}
			if c != got[i] {
				changed++
			}
			if c.A != got[i].A {
				t.Fatalf("depth prepass changed coverage at pixel %d: %v to %v", i, c, got[i])
			}
		}
		t.Logf("depth prepass, relief %t: %d covered pixels, %d differences", limit > 0, covered, changed)
		if covered < 10000 || changed > covered/1000 {
			t.Fatal("inconsistent actor depth")
		}
	}
}

// Compare the actual draw calls, including UV and index buffer bindings.
// Exhausting the budget must only change how positions reach the GPU.
func checkSharedPoses(t *testing.T, s *scene, m *waveRun, cam rl.Camera3D) {
	t.Helper()
	b := m.crowd
	if b.poseBytes <= 0 || b.poseBytes > crowdPoseBudget {
		t.Fatalf("unexpected pose bytes: %d", b.poseBytes)
	}
	target := rl.LoadRenderTexture(800, 480)
	defer rl.UnloadRenderTexture(target)
	render := func() []rl.Color {
		rl.BeginTextureMode(target)
		rl.ClearBackground(rl.Blank)
		rl.BeginMode3D(cam)
		b.drawShared(m, s.lights)
		rl.EndMode3D()
		rl.EndTextureMode()
		img := rl.LoadImageFromTexture(target.Texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		return slices.Clone(pixels)
	}
	size := b.poseBytes
	ref := render()
	if b.poseBytes != size {
		t.Fatalf("same pose allocated twice: %d -> %d", size, b.poseBytes)
	}
	b.releasePoses()
	for _, batch := range b.batches {
		if batch.baked.buffer != 0 || batch.baked.model.MeshCount != 0 {
			t.Fatal("released pose still references the GPU")
		}
	}
	b.poseBytes = crowdPoseBudget
	fallback := render()
	b.poseBytes = 0
	restored := render()
	visible, changed := 0, 0
	for i, p := range ref {
		if p.A != 0 {
			visible++
		}
		if p != fallback[i] || p != restored[i] {
			changed++
		}
	}
	t.Logf("%d shared poses, %d bytes, %d visible pixels, %d differences", len(b.batches), size, visible, changed)
	if visible < 100 || changed > visible/1000 || b.poseBytes == 0 || b.poseBytes > crowdPoseBudget {
		t.Fatal("cached poses and fallback must preserve the image")
	}
}
