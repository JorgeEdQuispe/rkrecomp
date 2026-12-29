package main

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestConsoleSkySpeed(t *testing.T) {
	s := scene{level: &geometry{outdoors: true, skySpeed: 1, skySeconds: 12}}
	for _, tc := range []struct {
		cmd  string
		want float64
	}{
		{"/tiempo 10", 32}, {"/tiempo 0", 32}, {"/tiempo 1", 34},
	} {
		if msg, ok := s.consoleCommand(tc.cmd); !ok {
			t.Fatal(msg)
		}
		s.level.advanceSky(2)
		if s.level.skySeconds != tc.want {
			t.Fatal(tc.cmd, s.level.skySeconds)
		}
	}
	for _, cmd := range []string{"/tiempo", "/tiempo -1", "/tiempo 121", "/tiempo 1 2", "/tiempo NaN", "/sol"} {
		if msg, ok := s.consoleCommand(cmd); ok || msg == "" || s.level.skySpeed != 1 || s.level.skySeconds != 34 {
			t.Fatal(cmd, msg)
		}
	}
	s.level.skySpeed, s.level.skySeconds = 0, skyCycleSeconds/2
	if _, ok := s.consoleCommand("/tiempo día"); !ok || s.level.skySeconds != skyCycleSeconds || s.level.skySpeed != 0 {
		t.Fatal("day command did not preserve a stopped clock")
	}
	s.level.outdoors = false
	if _, ok := s.consoleCommand("/tiempo 10"); ok || s.level.skySpeed != 0 {
		t.Fatal("changed indoor clock")
	}
}

// A console activation must also satisfy the campaign event clock, even
// when the stage started with no Chaos points. Never charge or grant points.
func TestConsoleChaos(t *testing.T) {
	actor := &geometry{class: &classes[0], chaosForm: &geometry{}}
	for _, waves := range []*waveRun{nil, {elapsed: 17, chaosPoints: 2}} {
		s := scene{actor: actor, level: &geometry{waves: waves}, onFloor: true}
		if _, ok := s.consoleCommand("caos"); ok || s.activeActor() != actor {
			t.Fatal("accepted a command without /")
		}
		if msg, ok := s.consoleCommand(" /ChAoS "); !ok || s.activeActor() != actor.chaosForm || s.level.chaosTime() != chaosDuration {
			t.Fatal(msg, s.level.chaosTime())
		}
		if waves != nil && (waves.chaosPoints != 2 || waves.chaosUntil != waves.elapsed+chaosDuration) {
			t.Fatal("campaign clock or points changed incorrectly")
		}
		if _, ok := s.consoleCommand("/caos extra"); ok || s.activeActor() != actor.chaosForm {
			t.Fatal("unknown command changed the form")
		}
		if _, ok := s.consoleCommand("/caos off"); !ok || s.activeActor() != actor {
			t.Fatal("normal form not restored")
		}
	}
}

func TestConsoleCompletions(t *testing.T) {
	for input, want := range map[string]string{"/CA": "/caos", "/caos ": "/caos off", "/chaos o": "/chaos off", "/a": "/ayuda"} {
		got := completions(input)
		if len(got) == 0 || got[0].name != want {
			t.Errorf("%q: got %v", input, got)
		}
	}
	if len(completions("ca")) != 0 {
		t.Fatal("bare names must not complete")
	}
}

func TestConsoleHitboxes(t *testing.T) {
	s := scene{actor: &geometry{class: &classes[2]}, level: &geometry{}, onFloor: true}
	for _, step := range []struct {
		cmd  string
		want bool
	}{
		{"/hitbox", true}, {"/hitbox on", true}, {"/HITBOXES off", false}, {"/hitbox off", false}, {"/hitboxes", true},
	} {
		if _, ok := s.consoleCommand(step.cmd); !ok || s.showHitboxes != step.want {
			t.Fatal(step.cmd, s.showHitboxes)
		}
	}
	d := &s.level.duel
	d.playerWait, d.impactAt, d.playerAttack = .4, .38, meleeStrike
	if !s.advancePlayerSwing(d, .04) || len(s.level.combatFX.contactSample.boxes) == 0 {
		t.Fatal("missing melee sample at the contact frame")
	}
	if _, ok := s.consoleCommand("/hitbox off"); !ok || s.level.combatFX.contactSample.left != 0 {
		t.Fatal("stale sample")
	}
}

func TestNoclipExitInPlace(t *testing.T) {
	start := rl.NewVector3(2, 3, 4)
	s := scene{level: &geometry{}, pos: start, onFloor: true, jumping: true, verticalSpeed: 3}
	if msg, ok := s.consoleCommand("/noclip"); !ok || s.noclip != nil || !s.noclipEnabled {
		t.Fatal(msg)
	}
	if s.tapJump(1) || s.tapJump(1.15) || !s.tapJump(1.3) || s.noclip == nil {
		t.Fatal("could not enter flight after enabling it")
	}
	s.fly(rl.Vector3{Y: -1, Z: -1}, 20)
	if s.pos.Y >= 0 || s.pos.Z >= 0 || abs32(rl.Vector3Distance(start, s.pos)-20) > .001 {
		t.Fatal("flight stopped at the floor or accelerated diagonally", s.pos)
	}
	if s.viewCamera().Target != rl.Vector3Add(s.pos, up) {
		t.Fatal("camera did not follow the flight")
	}
	destination := s.pos
	s.noclip.yaw, s.noclip.pitch = .7, -.4
	for _, command := range []string{"/NOCLIP on", "/noclip off", "/noclip off"} {
		if msg, ok := s.consoleCommand(command); !ok {
			t.Fatal(msg)
		}
	}
	if s.noclip != nil || s.pos != destination || !s.jumping || s.verticalSpeed != 0 || s.yaw != .7 || s.pitch != -.4 {
		t.Fatal("flight exit lost the destination or kept the takeoff velocity")
	}
	if s.tapJump(2) || s.tapJump(2.15) || s.tapJump(2.3) || s.noclip != nil {
		t.Fatal("/noclip off left the gesture enabled")
	}
	s.level = nil
	if _, ok := s.consoleCommand("/noclip"); ok || s.noclip != nil {
		t.Fatal("accepted noclip without a map")
	}
}

func TestTripleJumpTogglesFlight(t *testing.T) {
	s := scene{level: &geometry{collisionMeshes: []collisionMesh{}}, onFloor: true}
	platform := appendFace(nil, rl.NewVector3(-3, 2, -10), rl.NewVector3(0, 2, -3), rl.NewVector3(3, 2, -10))
	s.level.staticCollision = buildCollisionTree(platform)
	if s.tapJump(.1) || s.tapJump(.2) || s.tapJump(.3) || s.noclip != nil {
		t.Fatal("triple jump entered flight without enabling it first")
	}
	if msg, ok := s.consoleCommand("/noclip on"); !ok || s.noclip != nil || s.jumping {
		t.Fatal("enabling the gesture should preserve normal movement", msg)
	}
	for _, now := range []float64{1, 1.15, 2, 2.12} {
		if s.tapJump(now) || s.noclip != nil {
			t.Fatal("slow or incomplete sequence activated flight")
		}
	}
	if !s.tapJump(2.24) || s.noclip == nil {
		t.Fatal("third rapid press did not activate flight")
	}
	s.fly(rl.Vector3{Y: 1, Z: -1}, 10)
	destination := s.pos
	if s.tapJump(2.36) || s.tapJump(2.48) || !s.tapJump(2.60) || s.noclip != nil || s.pos != destination {
		t.Fatal("second sequence did not exit in place")
	}
	s.jumpStep(.04, false)
	if s.pos.Z != destination.Z || s.pos.X != destination.X || s.pos.Y >= destination.Y {
		t.Fatal("gravity did not resume at the flight destination")
	}
	for range 60 {
		s.jumpStep(.04, false)
	}
	if s.jumping || s.pos != rl.NewVector3(destination.X, 2, destination.Z) {
		t.Fatal("did not land on the platform reached in flight", s.pos)
	}
	if s.tapJump(4) || s.tapJump(4.1) || !s.tapJump(4.2) || s.noclip == nil {
		t.Fatal("leaving flight with three presses should keep the gesture enabled")
	}
}

func TestConsoleCyclesArgumentsAndRecallsDraft(t *testing.T) {
	c := gameConsole{history: []string{"/stats", "/noclip off"}}
	c.begin()
	c.setLine("/hitboxes o")
	for _, step := range []struct {
		dir  int
		want string
	}{{1, "/hitboxes on"}, {1, "/hitboxes off"}, {1, "/hitboxes on"}, {-1, "/hitboxes off"}} {
		c.complete(step.dir)
		if string(c.input) != step.want {
			t.Fatalf("got %q, want %s", string(c.input), step.want)
		}
	}
	c.setLine("/blanco na")
	c.edited()
	c.recallCommand(1)
	if string(c.input) != "/noclip off" {
		t.Fatal("did not recall the last command")
	}
	c.recallCommand(-1)
	c.complete(1)
	if string(c.input) != "/blanco nak" {
		t.Fatal("lost draft or practice target suggestions", string(c.input))
	}
}

func TestConsoleEditAndCompleteAtCursor(t *testing.T) {
	c := gameConsole{}
	c.begin()
	c.insert("/práctica\n/noclip on")
	if string(c.input) != "/práctica" {
		t.Fatal("paste did not replace slash or stop at newline", string(c.input))
	}
	c.anchor, c.cursor = 1, len(c.input)
	c.insert("no off")
	c.anchor, c.cursor = 3, 3
	c.complete(1)
	if string(c.input) != "/noclip off" || c.cursor != len("/noclip") {
		t.Fatal("completion discarded the argument or misplaced the caret", string(c.input))
	}
	c.setLine("/tiempo día")
	c.anchor = c.nextCursor(-1, true)
	c.insert("10")
	if string(c.input) != "/tiempo 10" {
		t.Fatal("word selection did not replace the accented argument")
	}
	c.insert(strings.Repeat("á", 200))
	if len(c.input) != consoleLineLimit || c.cursor != consoleLineLimit {
		t.Fatal("long paste broke line or caret bounds")
	}
}

func TestConsoleHelpAndSubmit(t *testing.T) {
	s := scene{level: &geometry{}, onFloor: true}
	c := gameConsole{}
	c.begin()
	c.setLine("/help /hitb")
	c.complete(1)
	c.submit(&s, false)
	if !c.open || !strings.Contains(c.reply, "/hitbox [on|off]") || s.showHitboxes {
		t.Fatal("help should explain a command without applying it", c.reply)
	}
	c.setLine("/noclip onn")
	c.submit(&s, false)
	if string(c.input) != "/noclip onn" || !strings.Contains(c.reply, "[on|off]") || s.noclipEnabled {
		t.Fatal("invalid command should stay editable")
	}
	c.setLine("/noclip on")
	if msg := c.submit(&s, true); msg != "" || !s.noclipEnabled || !c.open || string(c.input) != "/" || c.reply == "" {
		t.Fatal("keep-open submit failed")
	}
	c.setLine("/noclip off")
	if msg := c.submit(&s, false); msg == "" || c.open || s.noclipEnabled {
		t.Fatal("ordinary Enter should still close on success")
	}
}
