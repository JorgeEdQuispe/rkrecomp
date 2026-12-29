package main

import (
	"os"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestSoundSettings(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "pantalla.json")
	if err := os.WriteFile(out, []byte(`{"interfaz":90}`), 0600); err != nil {
		t.Fatal(err)
	}
	p := loadDisplaySettings(dir)
	if p.Sound != standardSound || p.Interface != 90 {
		t.Fatal("old preferences changed", p)
	}
	p.Sound = soundSettings{Master: 50, Music: 70, Voices: 0, Effects: 60, Stereo: 0}
	if err := p.save(dir); err != nil {
		t.Fatal(err)
	}
	mix := loadDisplaySettings(dir).Sound
	if mix != p.Sound || mix.gain("action/walkl") != .3 || mix.musicGain() != .35 || mix.gain("players/ninja/chaos/jump_voice") != 0 {
		t.Fatal(mix)
	}
	if v := (soundSettings{Master: 120, Music: -2, Effects: -1, Stereo: 50}).checked(); v.Master != 100 || v.Music != 35 || v.Effects != 100 || v.Stereo != 50 || v.Voices != 0 {
		t.Fatal(v)
	}
	b := effectBank{settings: &mix}
	b.emitClass("mage", "swing_1", false, soundSource{})
	b.emitClass("mage", "jump_voice", false, soundSource{})
	b.emitClass("ninja", "wound02", false, soundSource{})
	if len(b.pending) != 1 {
		t.Fatal("muted channel enqueued", b.pending)
	}
	b.toggleMute()
	b.playAt("action/land_ground", up)
	b.toggleMute()
	if b.muted || len(b.pending) != 0 {
		t.Fatal("sounds survived mute")
	}
	b.playAt("action/walkl", up)
	if len(b.pending) != 1 {
		t.Fatal("new sound discarded after unmute")
	}
}

func TestSplitSound(t *testing.T) {
	for n := 2; n <= 4; n++ {
		p := testParty(n)
		s := p.seats[0].body
		s.effects = &effectBank{}
		s.bindLocalAudio()
		views := make([]listener, n)
		for i := range views {
			b := s.localView(i)
			b.pos = rl.Vector3{X: float32(i) * 40}
			views[i] = listener{rl.Vector3Add(b.pos, up), rl.Vector3{X: 1}}
			b.effects.emit(guardRaiseCue, soundSource{anchor: playerBody})
		}
		if len(s.effects.pending) != n {
			t.Fatal("shared bank", n, s.effects.pending)
		}
		for i, e := range s.effects.pending {
			pos := e.source.worldPoint(nil, s.pos, 0)
			gain, pan := localLevels(views, pos)
			if pos != views[i].eye || gain != .5 || i%2 == 0 && pan > -.4 || i%2 == 1 && pan < .4 {
				t.Fatalf("%d J%d point %v gain %g pan %g", n, i+1, pos, gain, pan)
			}
		}
		s.effects.toggleMute()
		s.localView(1).effects.playAt("action/land_snow", up)
		if len(s.effects.pending) != 0 {
			t.Fatal("guest ignored mute")
		}
		s.effects = nil
		s.bindLocalAudio()
		for i := 1; i < n; i++ {
			if s.localView(i).effects != nil {
				t.Fatal("guest emitted while seeking")
			}
		}
	}
	a := listener{rl.Vector3{Y: 1}, rl.Vector3{X: 1}}
	if gain, pan := localLevels([]listener{a, a}, up); gain != .5 || pan != 0 {
		t.Fatalf("overlapping eyes: %g/%g", gain, pan)
	}
}

func TestFootingLayers(t *testing.T) {
	g := &geometry{collisionMeshes: []collisionMesh{}}
	var faces []collisionFace
	for _, y := range []float32{-3, 0} {
		faces = appendFace(faces, rl.NewVector3(-5, y, -5), rl.NewVector3(-5, y, 5), rl.NewVector3(5, y, -5))
		faces = appendFace(faces, rl.NewVector3(5, y, 5), rl.NewVector3(5, y, -5), rl.NewVector3(-5, y, 5))
	}
	g.floorSounds = []footMaterial{footSand, footSand, footWood, footSnow}
	g.staticCollision = buildCollisionTree(faces)
	s := scene{level: g, effects: &effectBank{}}
	s.footfall(nil, rl.Vector3{X: -1}, 0, true)
	s.footfall(nil, rl.Vector3{X: 1}, 0, false)
	s.land(rl.Vector3{X: 1})
	s.footfall(nil, rl.Vector3{X: 1, Y: -3}, 0, true)
	for i, want := range []string{"action/walkwoodl", "action/walksnowr", "action/land_snow", "action/walksandl"} {
		if got := s.effects.pending[i].cue; got != want {
			t.Fatalf("cue %d: %s, want %s", i, got, want)
		}
	}
	if got := g.footing(rl.Vector3{Y: -1}); got != footGround {
		t.Fatal("lower floor reached", got)
	}
}

func TestV292FootSounds(t *testing.T) {
	var s scene
	dir := initCageScene(t, &s)
	if b := openEffects(dir); b != nil {
		defer b.close()
		for _, fx := range footCues {
			for _, cue := range []string{fx.land, fx.left, fx.right} {
				data, err := b.pack.ReadFile("soundssv/" + cue + ".wav")
				if err != nil {
					t.Fatal(err)
				}
				w := rl.LoadWaveFromMemory(".wav", data, int32(len(data)))
				if !rl.IsWaveValid(w) {
					t.Fatal(cue)
				}
				rl.UnloadWave(w)
			}
		}
	}
	check := func(g *geometry, material footMaterial) {
		t.Helper()
		seen := 0
		var visit func(*collisionTree)
		visit = func(b *collisionTree) {
			if b == nil {
				return
			}
			for _, f := range b.faces {
				if f.order >= len(g.floorSounds) || g.floorSounds[f.order] != material {
					continue
				}
				if rl.Vector3Normalize(rl.Vector3CrossProduct(f.ab, f.ac)).Y < .55 {
					continue
				}
				at := rl.Vector3Add(f.a, rl.Vector3Scale(rl.Vector3Add(f.ab, f.ac), 1./3))
				if g.footing(at) == material {
					seen++
				}
			}
			visit(b.left)
			visit(b.right)
		}
		visit(g.staticCollision)
		if seen == 0 {
			t.Fatalf("%s has no walkable surfaces for %s", g.name, footCues[material].left)
		}
		t.Log(g.name, footCues[material].left, seen)
	}
	check(s.level, footWood)
	for _, item := range []struct {
		name string
		m    []footMaterial
	}{
		{"Icefield", []footMaterial{footSnow, footGrass}},
		{"Snake", []footMaterial{footSand}},
		{"StageA", []footMaterial{footSand, footGrass}},
		{"StageC", nil},
	} {
		func() {
			g := &geometry{}
			if err := importArena(filepath.Join(dir, "LevelsSV.xfs"), item.name, g, false); err != nil {
				t.Fatal(err)
			}
			defer g.unload()
			g.indexCollisions()
			for _, k := range item.m {
				check(g, k)
			}
			if item.name == "StageC" {
				testBridgeFooting(t, g)
			}
		}()
	}
}

func testBridgeFooting(t *testing.T, g *geometry) {
	t.Helper()
	bridges := 0
	for _, part := range g.collisionMeshes {
		if part.floor != footWood || part.door == nil {
			continue
		}
		door := part.door
		prev := *door
		if prev.path.Seconds <= 0 || prev.path.Degrees == 0 {
			continue
		}
		faces := appendCollisionFaces(nil, part.mesh)
		door.open = true
		for i := 0; i <= 4; i++ {
			if i > 0 {
				door.advance(door.path.Seconds * .25)
			}
			probes, wood := 0, 0
			for _, face := range faces {
				p := rl.Vector3Add(face.a, rl.Vector3Scale(rl.Vector3Add(face.ab, face.ac), 1./3))
				at := rl.Vector3Transform(p, door.model.Transform)
				from := rl.Vector3Add(at, rl.Vector3{Y: .22})
				hit := g.hitWithin(from, down, .44)
				// At a hinge the landing may cover the deck, and some sides
				// of the bridge are too steep to support the player.
				if !hit.Hit || abs32(hit.Normal.Y) < .55 || abs32(hit.Distance-.22) > .002 {
					continue
				}
				probes++
				if g.footing(at) == footWood {
					wood++
				}
			}
			t.Logf("wooden bridge %s at %.0f degrees: %d of %d contacts", door.id, door.fraction*door.path.Degrees, wood, probes)
			if probes > 0 && wood == 0 || i == 4 && wood == 0 {
				t.Error("no wood on accessible deck")
			}
		}
		*door = prev
		bridges++
	}
	if bridges < 2 {
		t.Fatal("missing stage 5 bridges")
	}
}

func TestV292DuelFootfalls(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	s.effects = &effectBank{}
	for i, c := range classes {
		if err := s.selectClass(i); err != nil {
			t.Fatal(err)
		}
		s.effects.pending = nil
		g := s.actor
		m := g.motion
		m.selectMovement(striding)
		base := duelFighter{Pos: s.pos, Pose: int32(striding), HP: 100, Class: uint8(i)}
		copy(base.Clip[:], m.play.Name())
		for tick := 1; tick <= 60; tick++ {
			now := base
			now.Pos.X += .03
			now.PoseTime = float32(float64(tick) * m.play.Duration() / 60)
			poseDuelActor(g, now, duelFighter{}, now.Pos, 1./60)
			s.duelFootfalls(g, now.Pos, base, now)
			s.duelFootfalls(g, now.Pos, now, now)
			base = now
		}
		if len(s.effects.pending) != 2 {
			t.Fatalf("%s: %v", c.id, s.effects.pending)
		}
		next := base
		next.Pose = int32(landing)
		s.duelFootfalls(g, next.Pos, base, next)
		s.duelFootfalls(g, next.Pos, next, next)
		if len(s.effects.pending) != 3 {
			t.Fatal("double landing", c.id, s.effects.pending)
		}
	}
}
