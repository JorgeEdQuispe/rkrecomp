package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestChaosChargeThreshold(t *testing.T) {
	for i := range classes {
		c := &classes[i]
		s := scene{actor: &geometry{class: c}, level: &geometry{}}
		s.actor.chaosForm = &geometry{class: c}
		s.level.setChaosTime(20)
		for _, hz := range []int{20, 30, 60, 120, 144} {
			dt := 1 / float32(hz)
			ready := (hz*7 + 9) / 10
			for _, frames := range []int{1, ready - 1, ready, 2 * hz} {
				for j := range frames {
					if l, r := s.chaosInput(dt, attackButton{}, attackButton{held: true, pressed: j == 0}, false); l || r {
						t.Fatalf("%s %d Hz: fired on hold at frame %d", c.id, hz, j)
					}
				}
				l, r := s.chaosInput(dt, attackButton{}, attackButton{released: true}, false)
				if l || r != (frames >= ready) || s.level.duel.chaos.charge != 0 {
					t.Fatalf("%s %d Hz: released after %d frames, got %v %v", c.id, hz, frames, l, r)
				}
				if _, r := s.chaosInput(dt, attackButton{}, attackButton{released: true}, false); r {
					t.Fatal("second release fired again")
				}
			}
		}
	}
}

// Use the same order as updateCamera with one clock for movement, combat
// and the pose. This exercises actual button edges instead of issuing moves.
func motionFrame(s *scene, dt float32, pad padMotion) movementState {
	before := s.pos
	walk := pad.walk
	if s.level.duel.techniqueLocked() {
		walk = rl.Vector3{}
	}
	state := s.movePlayer(walk, dt, s.classSpeed(travelSpeed), pad.jumpPressed)
	travel := rl.Vector3Subtract(s.pos, before)
	left, right := s.combatInput(dt, pad)
	if m := s.level.waves; m != nil {
		m.update(s, dt, &state, left, right, false)
	} else {
		s.fight(dt, &state, left, right)
	}
	a := s.activeActor()
	rate := float32(1)
	if meleeTimed(state) {
		rate = a.class.meleeRate()
	}
	s.updatePlayerPose(a, state, travel, dt, rate)
	return state
}

func resetMotionTarget(t *testing.T, s *scene, chaos bool) {
	t.Helper()
	s.level.setChaosTime(0)
	s.land(rl.Vector3{})
	s.yaw, s.pitch, s.facing, s.padForwardHeld = 0, 0, 0, false
	s.moveDirection = rl.Vector3{}
	s.actor.equip(0)
	if err := s.startPracticeTarget(nil); err != nil {
		t.Fatal(err)
	}
	if chaos {
		if err := s.actor.prepareChaos(s.shader); err != nil {
			t.Fatal(err)
		}
		s.level.setChaosTime(30)
	}
	s.activeActor().motion.hasPoseYaw = false
	motionFrame(s, 1./60, padMotion{})
}

func TestV292ClassicGripAndSpecial(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		for _, layout := range []controls{classic, modern} {
			s.controls = layout
			both := attackButton{pressed: true, held: true}
			for _, want := range []movementState{frontGrip, backGrip, guardSpecial} {
				resetMotionTarget(t, s, false)
				d := &s.level.duel
				switch want {
				case backGrip:
					d.facing += 180
				case guardSpecial:
					d.pos.Z = -6
				}
				got := motionFrame(s, 1./60, padMotion{primary: both, secondary: both})
				if got != want || (want != guardSpecial) != d.gripped || d.chargeTime != 0 {
					t.Fatalf("%s %s chord: got %d gripped=%v want %d", s.actor.class.id, layout, got, d.gripped, want)
				}
			}
		}
	})
}

func TestV292ChaosMoves(t *testing.T) {
	withPracticeHeroes(t, []int{4, 1, 2, 3, 0}, func(t *testing.T, s *scene) {
		id := s.actor.class.id
		press := attackButton{held: true, pressed: true}
		reference := make(map[bool][2]rl.Vector3)
		for _, hz := range []int{30, 60, 120} {
			dt := 1 / float32(hz)
			for _, special := range []bool{false, true} {
				resetMotionTarget(t, s, true)
				d := &s.level.duel
				p := s.activeActor().motion.play
				if !special && (id == "ninja" || id == "battlebow" || id == "mage") {
					d.pos.Z = -6
					aimRouteCamera(s, rl.Vector3Subtract(d.bodyAim(), up))
				}
				if special {
					state := motionFrame(s, dt, padMotion{primary: press, secondary: press})
					want := guardSpecial
					switch id {
					case "ninja":
						want = phoenix
					case "mage":
						want = chaosPrayer
					}
					if state != want || p.Name() != "Swing_Invincible" || !d.specialProtected() {
						t.Fatalf("%s %d Hz: special state=%d want=%d clip=%s protected=%t", id, hz, state, want, p.Name(), d.specialProtected())
					}
				} else {
					for f := range (hz * 7) / 10 {
						state := motionFrame(s, dt, padMotion{secondary: attackButton{pressed: f == 0, held: true}})
						if d.practice.hits != 0 || d.playerWait > 0 || state != drawingStrike && state != drawingFireBall {
							t.Fatalf("%s %d Hz: attack or incorrect pose before release, frame %d state=%d", id, hz, f, state)
						}
					}
					state := motionFrame(s, dt, padMotion{secondary: attackButton{released: true}})
					if state != chargedStrike && state != castingFireBall {
						t.Fatalf("%s %d Hz: charge did not fire, state=%d", id, hz, state)
					}
				}
				clip := p.Name()
				if abs32(d.playerWait-p.ClipTime(clip)) > .001 {
					t.Fatalf("%s %s: cooldown %.3f vs clip %.3f", id, clip, d.playerWait, p.ClipTime(clip))
				}
				firstHit := -1
				down, stun := false, false
				protection := p.ClipFlagWindows(clip, "NoDamage_Switch")
				for frame := 0; frame < 3*hz; frame++ {
					elapsed := float32(frame) * dt
					if special && len(protection) != 0 && abs32(elapsed-protection[0][1]) > .0001 {
						if d.specialProtected() != (elapsed < protection[0][1]) {
							t.Fatalf("%s %d Hz: incorrect protection at %.3f s in %s", id, hz, elapsed, clip)
						}
					}
					if d.practice.hits > 0 && firstHit < 0 {
						firstHit = frame
						if start, ok := p.ClipFlagTime(clip, "HIT_Flag", true); ok && (elapsed < start-.0001 || elapsed > start+dt+.0001) {
							t.Errorf("%s %d Hz: first contact %.3f s, opening %.3f s", id, hz, elapsed, start)
						}
					}
					if special && d.knockedDown && (id == "swordman" && d.practice.hits < 3 || id == "blacksmith" && d.practice.hits < 2) {
						t.Errorf("%s: premature knockdown after %d hits", id, d.practice.hits)
					}
					down, stun = down || d.knockedDown, stun || d.stunLeft > 0
					if s.heroBody().overlaps(d.movementBody()) {
						t.Fatalf("%s %d Hz: crossed target in %s at frame %d", id, hz, clip, frame)
					}
					motionFrame(s, dt, padMotion{})
				}
				t.Logf("%s %d Hz %s: %d contacts, first %d, down=%v stun=%v hero=%.3f target=%.3f", id, hz, clip, d.practice.hits, firstHit, down, stun, -s.pos.Z, -d.pos.Z)
				if ref, ok := reference[special]; !ok {
					reference[special] = [2]rl.Vector3{s.pos, d.pos}
				} else if rl.Vector3Distance(ref[0], s.pos) > .002 || rl.Vector3Distance(ref[1], d.pos) > .002 {
					t.Errorf("%s %d Hz %s: end positions %v / %v differ from 30 Hz %v", id, hz, clip, s.pos, d.pos, ref)
				}
				if d.playerWait != 0 || d.specialProtected() || d.chaos.charge != 0 {
					t.Fatalf("%s %s: did not recover", id, clip)
				}
				if special {
					switch id {
					case "mage":
						if d.practice.hits != 0 {
							t.Error("prayer damaged target")
						}
					case "ninja":
						if d.practice.hits != 4 || !down {
							t.Error("Phoenix contacts")
						}
					case "battlebow":
						if d.practice.hits != 1 || !stun || down {
							t.Error("spin should stun exactly once")
						}
					case "blacksmith":
						if d.practice.hits != 2 || !down {
							t.Error("hammer spin contacts")
						}
					case "swordman":
						if d.practice.hits != 3 || !down {
							t.Error("three stabs must knock down on the last contact")
						}
					}
				} else {
					switch id {
					case "blacksmith":
						if d.practice.hits != 1 || !down || -d.pos.Z < 2 {
							t.Error("missing hammer impact or push")
						}
					case "swordman":
						if d.practice.hits != 4 || down {
							t.Error("charged sword flurry")
						}
					default:
						if d.practice.hits == 0 {
							t.Error("missing ranged attack")
						}
					}
				}
			}
		}
		s.level.setChaosTime(0)
	})
}

func TestV292ChaosChains(t *testing.T) {
	withPracticeHeroes(t, []int{1, 2, 4}, func(t *testing.T, s *scene) {
		id := s.actor.class.id
		press := attackButton{pressed: true, held: true}
		for _, hz := range []int{30, 60, 120} {
			dt := 1 / float32(hz)
			resetMotionTarget(t, s, true)
			d := &s.level.duel
			// Three distinct taps before the first link opens should play
			// exactly three swings. Holding one button must never auto-chain.
			last := standing
			var links []movementState
			for frame := range 4 * hz {
				var input padMotion
				if frame == 0 || frame == hz/10 || frame == hz/5 {
					input.primary = press
				}
				state := motionFrame(s, dt, input)
				if isCombo(state) && state != last {
					links = append(links, state)
				}
				last = state
			}
			want := 3
			if id == "swordman" {
				want = 4
			}
			if len(links) != 3 || links[0] != meleeStrike || links[1] != comboTwo || links[2] != comboThree || d.practice.hits != want || d.playerWait > 0 || d.comboQueued {
				t.Errorf("%s %d Hz taps: links=%v, hits=%d, cooldown=%.3f", id, hz, links, d.practice.hits, d.playerWait)
			}
			resetMotionTarget(t, s, true)
			d.pos.Z = -20
			for frame := range 2 * hz {
				motionFrame(s, dt, padMotion{walk: rl.Vector3{Z: -1}, primary: attackButton{pressed: frame == 0, held: true}})
				if d.playerAttack != meleeStrike {
					t.Fatalf("%s: holding advanced to %d", id, d.playerAttack)
				}
				if d.playerWait == 0 {
					break
				}
			}
			p := s.activeActor().motion.play
			travel := p.ClipTravel("Swing_1", 0, p.ClipTime("Swing_1"))
			if abs32(-s.pos.Z-travel-s.classSpeed(travelSpeed)*dt) > .002 {
				t.Errorf("%s %d Hz: extra run during swing, Z=%.3f clip=%.3f", id, hz, s.pos.Z, travel)
			}
			resetMotionTarget(t, s, true)
			if state := motionFrame(s, dt, padMotion{jumpPressed: true, primary: press}); state != jumpStrike || p.Name() != "Swing_Jumping" {
				t.Errorf("%s %d Hz: airborne attack selected state=%d clip=%s", id, hz, state, p.Name())
			}
			for range 2 * hz {
				motionFrame(s, dt, padMotion{})
			}
			if s.jumping || d.playerWait != 0 || d.practice.hits > 1 || d.comboQueued {
				t.Errorf("%s: incomplete airborne recovery", id)
			}
		}
		s.level.setChaosTime(0)
	})
}

func TestV292AttackTransitions(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		const dt = 1. / 60
		id := s.actor.class.id
		press, hold := attackButton{pressed: true, held: true}, attackButton{held: true}
		s.controls = classic
		for _, rightFirst := range []bool{true, false} {
			resetMotionTarget(t, s, false)
			first, second := padMotion{primary: press}, padMotion{primary: hold, secondary: press}
			if rightFirst {
				first, second = padMotion{secondary: press}, padMotion{primary: press, secondary: hold}
			}
			motionFrame(s, dt, first)
			got := motionFrame(s, dt, second)
			if got != frontGrip {
				t.Errorf("%s one-frame chord right first=%v got=%d", id, rightFirst, got)
			}
		}
		// A simulated pad cannot stand in for the two physical mouse
		// buttons. Only classic mouse controls enable the normal grip chord.
		for _, tc := range []struct {
			layout controls
			pad    padMotion
			keys   desktopAttacks
			grip   bool
		}{
			{classic, padMotion{}, desktopAttacks{left: press, right: press}, true},
			{modern, padMotion{}, desktopAttacks{left: press, right: press}, false},
			{modern, padMotion{primary: press, secondary: press}, desktopAttacks{}, true},
			{classic, padMotion{primary: press}, desktopAttacks{right: press}, false},
			{classic, padMotion{secondary: press}, desktopAttacks{left: press}, false},
			{modern, padMotion{primary: press}, desktopAttacks{right: press}, false},
		} {
			resetMotionTarget(t, s, false)
			s.controls = tc.layout
			left, right := s.attackInputFrame(dt, tc.pad, tc.keys)
			got := standing
			s.fight(dt, &got, left, right)
			if (got == frontGrip) != tc.grip || got == guardSpecial || s.level.duel.gripped != tc.grip {
				t.Fatalf("%s %s, pad %+v mouse %+v: move %d, expected grip %v", id, tc.layout, tc.pad, tc.keys, got, tc.grip)
			}
		}
		resetMotionTarget(t, s, true)
		d := &s.level.duel
		for j := range 48 {
			motionFrame(s, dt, padMotion{secondary: attackButton{pressed: j == 0, held: true}})
		}
		s.level.setChaosTime(0)
		motionFrame(s, dt, padMotion{secondary: attackButton{released: true}})
		if d.playerWait > 0 || d.chaos.charge > 0 || d.request != standing || d.chargeTime != 0 || d.practice.hits > 0 {
			t.Errorf("%s: released into a different form", id)
		}
		if id == "battlebow" {
			resetMotionTarget(t, s, true)
			d.pos.Z = -5
			motionFrame(s, dt, padMotion{primary: press, secondary: press})
			for range 120 {
				motionFrame(s, dt, padMotion{primary: hold, secondary: hold})
			}
			if d.practice.hits > 0 || d.chaos.charge != 0 || d.playerWait > 0 {
				t.Error("distant archer spin reached target or repeated")
			}
		}
		s.level.setChaosTime(0)
	})
}

func TestGripTiming(t *testing.T) {
	press, held := attackButton{held: true, pressed: true}, attackButton{held: true}
	for _, hz := range []int{30, 60, 120, 240} {
		dt := 1 / float32(hz)
		for delay := 0; delay < hz; delay++ {
			for _, rightFirst := range []bool{false, true} {
				var timing chordTiming
				for i := 0; i <= delay; i++ {
					a, b := held, attackButton{}
					if i == 0 {
						a = press
					}
					if i == delay {
						b = press
					}
					if rightFirst {
						a, b = b, a
					}
					want := i == delay && float32(delay)*dt <= chordWindow+.00001
					if timing.simultaneous(dt, a, b) != want {
						t.Fatalf("%d Hz, first right %t, delay %d, step %d, expected simultaneous %t", hz, rightFirst, delay, i, want)
					}
				}
				if timing.simultaneous(dt, held, held) {
					t.Fatal("holding both buttons repeated the grip")
				}
			}
		}
	}
}
