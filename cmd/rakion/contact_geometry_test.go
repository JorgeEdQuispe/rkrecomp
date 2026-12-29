package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestRotatedContacts(t *testing.T) {
	box := transformedBox(rl.BoundingBox{Min: rl.NewVector3(-1, -.1, -.1), Max: rl.NewVector3(1, .1, .1)}, rl.MatrixRotateY(math.Pi/4))
	worldZ := rl.NewVector3(0, 0, 1)
	if dist, ok := box.ray(rl.NewVector3(0, 0, -2), worldZ, 2); !ok || abs32(dist-(2-.1*math.Sqrt2)) > .0001 {
		t.Fatal("incorrect first face", dist)
	}
	if _, ok := box.ray(rl.NewVector3(0, .2, -2), worldZ, 3); ok {
		t.Fatal("ray above the arm")
	}
	if dist, ok := box.ray(box.center, worldZ, 2); !ok || dist != 0 {
		t.Fatal("origin inside", dist)
	}
	corner := alignedBox(rl.NewVector3(.65, 0, .65), rl.NewVector3(.1, .1, .1))
	if box.overlaps(corner) || corner.overlaps(box) {
		t.Fatal("empty corner of world bounds registered a hit")
	}
}

func TestBladeWindowDamageOncePerTarget(t *testing.T) {
	s := scene{actor: &geometry{class: &classes[2]}, level: &geometry{}}
	w := &bladeWindow{move: meleeStrike}
	q := combatSample{window: w, boxes: []contactBox{alignedBox(rl.NewVector3(0, 1, -1), rl.NewVector3(.08, .12, .5))}}
	one := encounter{enemyHP: 100, pos: rl.NewVector3(0, 0, -1)}
	two := one
	for range 4 {
		s.swingContact(&one, meleeStrike, true, q)
		s.swingContact(&two, meleeStrike, true, q)
	}
	want := 100 - s.actor.class.hitDamage(35, meleeStrike, one.foe())
	if one.enemyHP != want || two.enemyHP != want {
		t.Fatalf("one sweep: HP %d, %d; want %d", one.enemyHP, two.enemyHP, want)
	}
	q.window = &bladeWindow{move: comboTwo}
	s.swingContact(&one, comboTwo, true, q)
	if one.enemyHP >= want || two.enemyHP != want {
		t.Fatal("new swing did not get an independent hit")
	}
}

func TestV292ContactPoses(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 models")
	}
	f, p, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	load := func(name string) *rkassets.Playback {
		parts, err := p.ReadCostume(name)
		if err != nil {
			t.Fatal(err)
		}
		play, err := p.NewPlayback(name, parts)
		if err != nil {
			t.Fatal(err)
		}
		return play
	}
	for _, c := range classes {
		for _, name := range []string{c.body(), "modelssv/players/" + c.id + "/chaos/" + c.id + ".smc"} {
			play := load(name)
			bind := posedBoxes(nil, play, play.BonePose, rl.MatrixIdentity())
			swing := posedBoxes(nil, play, play.PoseAt("Swing_1", .13), rl.MatrixIdentity())
			if len(bind) < 8 || len(swing) != len(bind) {
				t.Fatal(name, len(bind), len(swing))
			}
			moved := false
			for i := range swing {
				if rl.Vector3Distance(swing[i].center, bind[i].center) > .05 {
					moved = true
					break
				}
			}
			if !moved && play.ClipTime("Swing_1") > 0 {
				t.Fatal(name, "did not follow the clip")
			}
		}
	}
	panzer := load("modelssv/npc/panzer/panzer.smc")
	if len(panzer.WeaponBoxes()) == 0 {
		t.Fatal("missing separate spear")
	}
	nak := load("modelssv/npc/nak/nak.smc")
	m := &actorMotion{play: nak}
	one := encounter{motion: m, model: rl.Model{Transform: rl.MatrixIdentity()}, bodyClip: "Move", bodyTime: .01}
	two := encounter{motion: m, model: one.model, bodyClip: "Move", bodyTime: .22}
	a, b := one.bodyBoxes(), two.bodyBoxes()
	if len(a) < 12 || len(a) != len(b) {
		t.Fatal("missing Nak legs")
	}
	for i := range a {
		if a[i] != b[i] && one.bodyBoxes()[i] == a[i] {
			return
		}
	}
	t.Fatal("shared wave skin lost its independent pose")
}
