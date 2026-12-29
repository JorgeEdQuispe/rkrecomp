package main

import (
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292DuelArenas(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 maps and characters")
	}
	potions, portals := 0, 0
	for index, name := range arenas {
		t.Run(name, func(t *testing.T) {
			r, err := loadDuelRound(dir, index)
			if err != nil {
				t.Fatal(err)
			}
			if int(r.state.Arena) != index || r.bodies[1].level.name != name {
				t.Fatal("wrong arena")
			}
			before := r.state.Fighters[1].HP
			for frame := range 90 {
				r.step([2]duelControls{{Attack: frame == 0}, {}}, 1./60)
			}
			if r.state.Fighters[1].HP >= before || r.state.Chains[0].Hits > 1 || r.bodies[0].heroBody().overlaps(r.bodies[1].heroBody()) {
				t.Errorf("opening sword strike: spacing %.9f, HP %d, chain %v", floorDistance(r.bodies[0].pos, r.bodies[1].pos), r.state.Fighters[1].HP, r.state.Chains[0])
			}
			checkDuelWorld(t, r)
			potions += len(r.bodies[0].level.items.placements)
			portals += len(r.bodies[0].level.teleports)
		})
	}
	if potions != 37 || portals != 25 {
		t.Fatal("vials and portals", potions, portals)
	}
}

func TestV292DuelMovement(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 maps and characters")
	}
	r, err := loadDuelRound(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	const dt = 1. / 60
	input := func(first, second duelControls) { r.step([2]duelControls{first, second}, dt) }
	for i, c := range classes {
		t.Run(c.id, func(t *testing.T) {
			r.state.Next = [2]uint8{uint8(i), 1}
			r.reset()
			start := r.state.Fighters[0]
			if start.HP != int32(c.maxHealth()) || start.Armor != int32(c.stats.armor) || start.Class != uint8(i) {
				t.Fatal("incorrect class", start)
			}
			defending := duelControls{Guard: true}
			blocked := false
			for frame := range 100 {
				input(duelControls{Attack: frame == 0}, defending)
				blocked = blocked || r.state.Fighters[1].Blocked
			}
			if !blocked || r.state.Fighters[1].HP != 150 || r.state.Chains[0].Hits != 0 {
				t.Error("failed frontal guard", r.state.Fighters)
			}
			r.reset()
			var peak float32
			for frame := range 114 {
				input(duelControls{Jump: frame == 0, Attack: frame == 18}, duelControls{})
				peak = max(peak, r.state.Fighters[0].Pos.Y-start.Pos.Y)
			}
			if peak < 2 || r.bodies[0].jumping || rl.Vector3Distance(start.Pos, r.state.Fighters[0].Pos) > .05 {
				t.Error("jump", peak, r.state.Fighters[0].Pos, start.Pos)
			}
			r.reset()
			hits := 0
			var poses []movementState
			for frame := range 195 {
				old := r.state.Fighters[1].HP
				input(duelControls{Attack: frame%9 == 0}, duelControls{})
				if r.state.Fighters[1].HP < old {
					hits++
				}
				pose := movementState(r.state.Fighters[0].Pose)
				if isCombo(pose) && (len(poses) == 0 || poses[len(poses)-1] != pose) {
					poses = append(poses, pose)
				}
			}
			if hits < 2 || len(poses) < 2 {
				t.Error("missing combination", poses, hits)
			}
			t.Log("poses", poses, "hits", hits)
			r.reset()
			play := r.bodies[0].actor.motion.play
			held := int((chargeHoldDelay+play.ClipTime("Swing_Draw"))/dt) + 3
			for frame := range held + int(play.ClipTime("Swing_Shoot")/dt) + 4 {
				input(duelControls{Heavy: frame < held}, defending)
			}
			if c.id == "mage" {
				if r.state.Fighters[0].LightCount != 1 {
					t.Error("missing blessing", r.bodies[0].level.blessings, r.bodies[0].actor.motion.play.ClipTime("Swing_Draw"), r.bodies[0].actor.motion.play.ClipTime("Swing_Shoot"))
				}
			} else if r.state.Fighters[1].HP == 150 {
				t.Error("charged strike did not pierce guard", r.state.Fighters)
			}
		})
	}
}

func TestV292DuelReactions(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 maps and characters")
	}
	r, err := loadDuelRound(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	const dt = 1. / 60
	tick := func(a, b duelControls) { r.step([2]duelControls{a, b}, dt) }
	none, grip, attack := duelControls{}, duelControls{Grip: true}, duelControls{Attack: true}
	tick(grip, grip)
	if r.state.Fighters[0].Held != 0 || r.state.Fighters[1].Held != 0 {
		t.Fatal("one simultaneous grip took priority")
	}
	for i, c := range classes {
		for _, rear := range []bool{false, true} {
			r.state.Next = [2]uint8{uint8(i), 1}
			r.reset()
			expected := frontGrip
			strength := 45
			if rear {
				r.state.Fighters[1].Facing = r.state.Fighters[0].Facing
				r.bodies[1].facing = r.bodies[0].facing
				expected = backGrip
				strength = 60
			}
			tick(grip, duelControls{Guard: true})
			if movementState(r.state.Fighters[1].Held) != expected {
				t.Fatalf("%s grip %v: %v", c.id, rear, r.state.Fighters)
			}
			start := r.bodies[1].pos
			for frame := 0; r.state.Fighters[1].Held != 0 && frame < 300; frame++ {
				tick(none, duelControls{Forward: -1, Attack: true, Jump: true})
				if r.state.Fighters[1].Held != 0 && r.bodies[1].pos != start {
					t.Fatal("held player moved")
				}
			}
			loss := 300 - r.state.Fighters[1].HP - r.state.Fighters[1].Armor
			if int(loss) != c.hitDamage(strength, expected, &opponent{character: true}) || r.state.Fighters[1].Held != 0 || !r.bodies[1].level.duel.recovering() {
				t.Errorf("%s rear %v, lost %v, held %v, recovery %v", c.id, rear, loss, r.state.Fighters[1].Held, r.bodies[1].level.duel.playerAttack)
			}
		}
	}
	r.state.Next = [2]uint8{1, 1}
	r.reset()
	for i := range r.bodies {
		r.bodies[i].level.duel.playerHP = 1
	}
	tick(attack, attack)
	for range 70 {
		tick(none, none)
	}
	if r.state.Fighters[0].HP != 0 || r.state.Fighters[1].HP != 0 || r.state.Wins != ([2]uint32{}) {
		t.Error("simultaneous KO lost symmetry", r.state.Fighters)
	}
	tick(duelControls{Rematch: true}, none)
	tick(duelControls{Change: true}, none)
	if r.state.Fighters[0].Class != 2 {
		t.Fatal("no pre-fight class change")
	}
	for frame := range 2400 {
		tick(duelControls{Attack: frame%10 == 0, Change: frame == 10}, none)
		if r.state.Fighters[1].HP == 0 {
			break
		}
	}
	if r.state.Fighters[0].Class != 2 || r.state.Wins != ([2]uint32{1, 0}) {
		t.Error("round/class", r.state.Wins, r.state.Fighters)
	}
	tick(none, duelControls{Change: true})
	tick(none, duelControls{Rematch: true})
	if r.state.Fighters[1].Class != 2 || r.state.Fighters[1].HP != 130 || r.state.Wins[0] != 1 || r.state.Started {
		t.Fatal("next class or score reset")
	}
}

func TestDuelGamepadAndEdges(t *testing.T) {
	pad := padMotion{walk: rl.Vector3{Z: -.87}, look: rl.Vector2{X: .65}, jumpPressed: true, guardHeld: true, sprintPressed: true, primary: attackButton{pressed: true}, secondary: attackButton{held: true}}
	a, b := duelControls{Grip: true, Swap: true, HeavyPress: true, ForwardPress: true}, duelControls{Change: true, Turn: 1}
	a = a.applyPad(pad)
	if !a.Grip || a.Sticks[2] != 83 || a.Sticks[1] != -110 || !a.Jump || !a.Guard || !a.Heavy || !a.Roll || !a.Attack || b.Turn != 1 || b.Jump || b.Guard {
		t.Fatal(a, b)
	}
	merged := b.withEdges(a)
	if !merged.Swap || !merged.HeavyPress || !merged.ForwardPress || !merged.Grip || !merged.Jump || !merged.Attack || !merged.Roll || !merged.Change || merged.Guard || merged.Heavy || merged.Forward != 0 {
		t.Fatal(merged)
	}
	merged.clearEdges()
	if merged != (duelControls{Turn: 1}) {
		t.Fatal(merged)
	}
	a.clearEdges()
	if !a.Guard || !a.Heavy || a.Sticks[1] != -110 || a.Grip || a.Attack || a.HeavyPress || a.ForwardPress || a.Swap {
		t.Fatal(a)
	}
}

func TestV292DuelRanged(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 maps and characters")
	}
	r, err := loadDuelRound(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	const dt = 1. / 60
	tick := func(a, b duelControls) { r.step([2]duelControls{a, b}, dt) }
	var none duelControls
	for _, test := range []struct {
		name  string
		class uint8
		heavy bool
		hold  int
		shots uint8
	}{{"Bomb", 0, false, 12, 1}, {"Flames", 0, true, 126, 0}, {"Dagger", 1, false, 22, 1}, {"Shuriken", 2, false, 1, 3}, {"Falling stars", 2, true, 47, 9}, {"Bow", 3, false, 62, 1}, {"Axe", 4, false, 16, 1}} {
		t.Run(test.name, func(t *testing.T) {
			r.state.Next = [2]uint8{test.class, 1}
			r.reset()
			for frame := range 90 {
				tick(duelControls{Swap: frame == 0}, none)
			}
			if r.state.Fighters[0].Weapon.Slot != 1 || r.bodies[0].actor.changingWeapon() {
				t.Fatal("missing secondary weapon", r.state.Fighters[0].Pose)
			}
			var peak float32
			var shots uint8
			var flames bool
			for frame := range test.hold + 150 {
				in := duelControls{Attack: !test.heavy && frame == 0, Hold: !test.heavy && frame < test.hold, Heavy: test.heavy && frame < test.hold}
				tick(in, none)
				f := r.state.Fighters[0]
				peak = max(peak, f.Charge)
				shots = max(shots, f.Weapon.Count)
				flames = flames || f.Weapon.Spell.Flying == fireBall || f.Weapon.Spell.Flames[0].Flash > 0
			}
			t.Log("charged", peak, "shots", shots, "flames", flames, "damage", 300-r.state.Fighters[1].HP-r.state.Fighters[1].Armor, "HP", r.state.Fighters[1].HP)
			if shots < test.shots || test.name == "Flames" && !flames || r.state.Fighters[1].HP >= 150 {
				t.Error("weapon failed at close range")
			}
			for frame := range 90 {
				tick(duelControls{Swap: frame == 0}, none)
			}
			if r.state.Fighters[0].Weapon.Slot != 0 || r.bodies[0].actor.changingWeapon() {
				t.Error("failed to return to primary")
			}
		})
	}
}

func TestV292DuelTechniques(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 maps and characters")
	}
	r, err := loadDuelRound(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	const dt = 1. / 60
	tick := func(a, b duelControls) { r.step([2]duelControls{a, b}, dt) }
	var none duelControls
	for i, c := range classes {
		t.Run(c.id, func(t *testing.T) {
			r.state.Next = [2]uint8{uint8(i), 1}
			r.reset()
			tick(duelControls{Guard: true, Attack: true}, none)
			if movementState(r.state.Fighters[0].Pose) != guardSpecial {
				t.Fatal("guard attack never started", r.state.Fighters[0].Pose)
			}
			invincible, burst, wall := false, false, false
			farthest := float32(0)
			for range 190 {
				invincible = invincible || r.bodies[0].level.duel.specialProtected()
				tick(none, none)
				fx := r.state.Fighters[0].Effects
				burst = burst || fx.BlastLeft > 0
				wall = wall || fx.WallLeft > 0
				farthest = max(farthest, floorDistance(r.bodies[0].pos, r.bodies[1].pos))
			}
			if !invincible || c.id != "mage" && r.state.Fighters[1].HP == 150 {
				t.Error("guard technique", r.state.Fighters[1].HP, "protected", invincible, "distance", farthest)
			}
			if c.id == "mage" {
				if !wall || farthest < tornadoRadius || r.state.Fighters[1].HP != 150 {
					t.Error("wind wall must displace without damage", wall, farthest)
				}
				for range 30 {
					tick(none, duelControls{Forward: 1})
				}
				if r.state.Fighters[0].Effects.WallLeft > 0 && floorDistance(r.bodies[0].pos, r.bodies[1].pos) < tornadoRadius {
					t.Error("walked through the wall")
				}
			} else if c.id == "ninja" && !burst {
				t.Error("missing ninja explosion")
			}
			for _, right := range []bool{false, true} {
				r.reset()
				move := thrust
				if right {
					move = thrustRight
				} else if c.id == "mage" {
					move = projection
				}
				if r.bodies[0].actor.motion.play.ClipTime(strikeClip(move)) == 0 {
					continue
				}
				tick(duelControls{Forward: 1}, none)
				for range 4 {
					tick(none, none)
				}
				tick(duelControls{Forward: 1, Attack: !right, HeavyPress: right}, none)
				if movementState(r.state.Fighters[0].Pose) != move {
					t.Fatalf("advance right %v, got %v want %v", right, r.state.Fighters[0].Pose, move)
				}
				peak := uint8(0)
				for range 152 {
					tick(none, none)
					peak = max(peak, r.state.Fighters[0].Effects.Ice.Lines)
				}
				if move == projection && peak != 1 {
					t.Error("missing ice path")
				}
				t.Log("advance", move, "HP", r.state.Fighters[1].HP)
			}
			r.reset()
			tick(duelControls{Attack: true, Hold: true}, none)
			tick(duelControls{Hold: true, Heavy: true}, none)
			if r.state.Fighters[1].Held == 0 {
				t.Error("staggered grip failed")
			}
			r.reset()
			for range 24 {
				tick(none, duelControls{Forward: -1})
			}
			tick(duelControls{Attack: true, Heavy: true}, none)
			if movementState(r.state.Fighters[0].Pose) != guardSpecial {
				t.Error("missed chord not resolved as special", r.state.Fighters[0].Pose)
			}
		})
	}
}

func TestV292DuelRangeDefense(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 maps and characters")
	}
	r, err := loadDuelRound(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	const dt = 1. / 60
	var none duelControls
	for _, attacker := range []int{0, 1} {
		for _, index := range []uint8{1, 2, 3} {
			victim := 1 - attacker
			tick := func(in, out duelControls) {
				var inputs [2]duelControls
				inputs[attacker], inputs[victim] = in, out
				r.step(inputs, dt)
			}
			r.state.Next = [2]uint8{1, 1}
			r.state.Next[attacker] = index
			r.reset()
			for frame := range 90 {
				tick(duelControls{Swap: frame == 0}, none)
			}
			tick(duelControls{Attack: true}, duelControls{Guard: true})
			blocked := false
			for range 35 {
				blocked = blocked || r.state.Fighters[victim].HitLeft > 0 && r.state.Fighters[victim].Blocked
				tick(none, duelControls{Guard: true})
			}
			if !blocked || r.state.Fighters[victim].HP != 150 {
				t.Errorf("J%d %s blocking on release: blocked %v HP %d", attacker+1, classes[index].id, blocked, r.state.Fighters[victim].HP)
			}
			r.reset()
			for frame := range 90 {
				tick(duelControls{Swap: frame == 0}, none)
			}
			// The same guard cannot stop a hit from behind.
			r.state.Fighters[victim].Facing = r.state.Fighters[attacker].Facing
			// Compensate for the drop of a loose arrow. Facing away
			// exposes the back above the offset waist of the guard pose.
			if index == 3 {
				for range 12 {
					tick(duelControls{Tilt: -1}, duelControls{Guard: true})
				}
			}
			for frame := range 36 {
				tick(duelControls{Attack: frame == 0}, duelControls{Guard: true})
			}
			if r.state.Fighters[victim].HP >= 150 {
				t.Errorf("J%d %s: back hit blocked", attacker+1, classes[index].id)
			}
			r.reset()
			for frame := range 180 {
				tick(duelControls{Swap: frame == 0, Tilt: -1}, none)
			}
			tick(duelControls{Attack: true}, none)
			for range 35 {
				tick(none, none)
			}
			if r.state.Fighters[victim].HP != 150 || r.state.Fighters[attacker].Weapon.Pitch >= -.1 {
				t.Error("tilted shot hit an upright foe")
			}
		}
	}
}

func TestDuelAnalogAndMouse(t *testing.T) {
	var neutral duelControls
	tilted := neutral.applyPad(padMotion{walk: rl.Vector3{Z: -.42}, look: rl.Vector2{X: .2, Y: .63}})
	full := neutral.applyPad(padMotion{walk: rl.Vector3{Z: -1}, look: rl.Vector2{X: 1, Y: 1}})
	s := scene{actor: &geometry{class: &classes[1]}}
	speeds := func(in duelControls) float32 {
		keys, pad := in.moveAxes()
		travel, speed, _ := s.travelInput(keys, pad, in.Sprint)
		return speed * rl.Vector3Length(travel)
	}
	walk, run := duelControls{Forward: 1}, duelControls{Forward: 1, Sprint: true}
	if speeds(tilted) <= 0 || speeds(tilted) >= speeds(full) || abs32(speeds(full)-speeds(walk)) > .00001 || speeds(walk) >= speeds(run) {
		t.Fatal("lost speed curve", speeds(tilted), speeds(full), speeds(walk), speeds(run))
	}
	if abs32(speeds(run)-speeds(duelControls{Side: 1, Forward: 1, Sprint: true})) > .001 {
		t.Fatal("diagonal boost")
	}
	turn, tilt := tilted.cameraAxes(1. / 60)
	fast, steep := full.cameraAxes(1. / 60)
	if fast >= turn || turn >= 0 || steep <= tilt || tilt <= 0 {
		t.Fatal("analog look", fast, turn, steep, tilt)
	}
	a, b := duelControls{MouseX: 42, MouseY: -8}, duelControls{MouseX: -12, MouseY: 2}
	combined := b.withEdges(a)
	yaw, pitch := combined.cameraAxes(1. / 60)
	if abs32(yaw+30*.008*rl.Rad2deg) > .0001 || abs32(pitch+6*.007) > .00001 {
		t.Fatal("missing mouse motion", yaw, pitch)
	}
	combined.clearEdges()
	if combined != neutral {
		t.Fatal("repeated mouse motion", combined)
	}
	if (duelPacket{Epoch: 4}).withEdges(duelPacket{Epoch: 3, Own: a}).Own != neutral {
		t.Error("previous round moved the camera")
	}
}
