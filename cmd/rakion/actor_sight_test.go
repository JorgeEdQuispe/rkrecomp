package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"testing"
)

func TestActorSight(t *testing.T) {
	b := scene{level: &geometry{}, actor: &geometry{}, mouseLook: true, onFloor: true, cameraActorFade: .25}
	camera := rl.Camera3D{Position: rl.Vector3{Y: 2, Z: 4}}
	view := b.actorView(camera)
	foe := movementBody{foot: rl.Vector3{Z: 2}, height: 2.8, radius: .9}
	if got := view.cover(foe); got != .875 || view.heroFade(&b) != .25 {
		t.Fatal("wrong subject or unattenuated blocker", got)
	}
	for _, p := range []rl.Vector3{{Z: -1}, {Z: 2, X: 1.3}, {Z: 5.5}, {Z: 2, Y: 3}, {Z: 2, Y: -2}} {
		other := foe
		other.foot = p
		if view.cover(other) != 0 {
			t.Error("outside the line of sight", p)
		}
	}
	nak := foe
	nak.height, nak.radius = .55, .38
	if view.cover(nak) != 0 {
		t.Fatal("hidden low creature")
	}
	prior := float32(1)
	for i := 0; i <= 160; i++ {
		foe.foot.X = float32(i) / 100
		f := view.cover(foe)
		if f > prior || i > 0 && prior-f > .04 {
			t.Fatal("visible jump", i, prior, f)
		}
		prior = f
	}
	b.level.practiceFloor = true
	if b.actorView(camera).reach != 0 {
		t.Fatal("practice model changed")
	}
}

func TestActorSightSplit(t *testing.T) {
	p := &stageParty{seats: make([]stageSeat, 2)}
	for j := range p.seats {
		b := &scene{level: &geometry{waves: &waveRun{party: p, seat: j}}, actor: &geometry{}, mouseLook: true, onFloor: true, pos: rl.Vector3{X: float32(j * 4)}}
		b.level.duel.playerHP = 100
		p.seats[j].body = b
		p.seats[j].controls.watching = j
	}
	a, b := p.seats[0].body, p.seats[1].body
	cam := rl.Camera3D{Position: rl.Vector3{X: 4, Y: 1.35, Z: 5}}
	other := movementBody{foot: rl.Vector3{X: 4, Z: 2}, height: 3, radius: .9}
	if a.actorView(cam).cover(other) != 0 || b.actorView(cam).cover(other) != .875 {
		t.Fatal("camera leaked across panels")
	}
	a.level.duel.playerHP = 0
	p.seats[0].controls.watching = 1
	if v := a.actorView(cam); v.cover(other) != .875 || v.subject != b {
		t.Fatal("wrong spectator")
	}
}

func TestShoulderSightReticle(t *testing.T) {
	// The last Taurus in the mage tutorial passes in front of the reticle,
	// but the mage on the left of the screen is still unobstructed.
	b := scene{level: &geometry{}, actor: &geometry{}, pos: rl.Vector3{X: 55.59, Y: 8.3, Z: 68.1}, onFloor: true}
	camera := rl.Camera3D{Position: rl.Vector3{X: 52.34, Y: 8.41, Z: 69.18}, Target: rl.Vector3{X: 65.11, Y: 12.46, Z: 67.66}}
	taurus := movementBody{foot: rl.Vector3{X: 55.38, Y: 8.3, Z: 69.71}, radius: .9, height: 3.43}
	for _, capture := range []bool{false, true} {
		b.mouseLook = capture
		a := b.actorView(camera)
		if f := a.cover(taurus); f < .6 || f > .75 {
			t.Fatal("blocked reticle", capture, f)
		}
		a.aim = rl.Vector3{}
		if a.cover(taurus) != 0 {
			t.Fatal("missed the reticle-only case")
		}
	}
}
