package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292PracticeFormation(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		for _, target := range practiceTargets() {
			for _, group := range []bool{false, true} {
				for _, attack := range []movementState{meleeStrike, chargedStrike} {
					s.pos, s.yaw = rl.Vector3{}, 0
					var err error
					if group {
						err = s.startPracticeGroup(target.id)
					} else {
						err = s.startPracticeTarget(&target)
					}
					if err != nil {
						t.Fatal(err)
					}
					s.actor.motion.hasPoseYaw = false
					s.updatePlayerPose(s.actor, standing, rl.Vector3{}, 1./60, 1)
					verifyFormationAttack(t, s, target.id, group, attack)
				}
			}
		}
	})
}

func TestV292RightFinishers(t *testing.T) {
	withPracticeHeroes(t, []int{1, 4}, func(t *testing.T, s *scene) {
		p := s.actor.motion.play
		for _, clip := range []string{"Swing_1", "Swing_2_R"} {
			windows := p.ClipFlagWindows(clip, "HIT_Flag")
			if len(windows) != 1 {
				t.Fatalf("%s: expected one contact window, got %v", clip, windows)
			}
			t.Logf("%s %s: contacto %.3f–%.3f s", s.actor.class.id, clip, windows[0][0], windows[0][1])
		}
		checkRightFinisherInputs(t, s)
		for _, group := range []bool{false, true} {
			for _, target := range practiceTargets() {
				s.pos, s.yaw = rl.Vector3{}, 0
				var err error
				if group {
					err = s.startPracticeGroup(target.id)
				} else {
					err = s.startPracticeTarget(&target)
				}
				if err != nil {
					t.Fatal(err)
				}
				s.actor.motion.hasPoseYaw = false
				s.updatePlayerPose(s.actor, standing, rl.Vector3{}, 1./60, 1)
				verifyFormationAttack(t, s, target.id, group, comboTwoRight)
			}
		}
	})
}

func TestGuardStrikeButtons(t *testing.T) {
	press := attackButton{pressed: true, held: true}
	if !guardStrikePressed(true, press, padMotion{}) || !guardStrikePressed(false, attackButton{}, padMotion{guardHeld: true, primary: press}) {
		t.Fatal("guard + fresh primary press must start the special")
	}
	if guardStrikePressed(false, press, padMotion{secondary: press}) || guardStrikePressed(true, attackButton{held: true}, padMotion{}) {
		t.Fatal("two attack buttons or a held attack must not start the special")
	}
}

func TestV292GuardSpecials(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		for _, group := range []bool{false, true} {
			for _, target := range practiceTargets() {
				s.pos, s.yaw = rl.Vector3{}, 0
				var err error
				if group {
					err = s.startPracticeGroup(target.id)
				} else {
					err = s.startPracticeTarget(&target)
				}
				if err != nil {
					t.Fatal(err)
				}
				s.actor.motion.hasPoseYaw = false
				s.updatePlayerPose(s.actor, standing, rl.Vector3{}, 1./60, 1)
				if s.actor.class.id == "mage" {
					checkTornado(t, s, target.id)
				} else {
					verifyFormationAttack(t, s, target.id, group, guardSpecial)
				}
			}
		}
		checkSpecialProtection(t, s)
	})
}

func checkTornado(t *testing.T, s *scene, target string) {
	t.Helper()
	d, wave := &s.level.duel, s.level.waves
	victims := []*encounter{d}
	if wave != nil {
		victims = nil
		for i := range wave.enemies {
			victims = append(victims, &wave.enemies[i].encounter)
		}
	}
	state := standing
	pad := padMotion{guardHeld: true, primary: attackButton{held: true, pressed: true}}
	const dt = 1. / 60
	active := false
	var previousRadius float32
	before := make([]rl.Vector3, len(victims))
	pushed := make([]bool, len(victims))
	for range 360 {
		for i, v := range victims {
			before[i] = v.pos
		}
		click, alt := s.combatInput(dt, pad)
		pad.primary.pressed = false
		if wave != nil {
			wave.update(s, dt, &state, click, alt, false)
		} else {
			s.fight(dt, &state, click, alt)
		}
		left := s.level.combatFX.tornadoLeft
		center, radius, age := s.formingTornado()
		if radius > 0 {
			if previousRadius == 0 && (radius > .35 || age > dt || floorDistance(center, s.pos) < .1 || abs32(center.Y-s.pos.Y) > .02) {
				t.Fatalf("tornado must start small at the planted staff: center %v radius %.3f age %.3f", center, radius, age)
			}
			if radius < previousRadius || left > 0 {
				t.Fatal("tornado growth interrupted or ward released early", radius, previousRadius)
			}
			previousRadius = radius
		}
		if left > 0 && !active && previousRadius < tornadoRadius-.02 {
			t.Fatal("wall appeared before the visual funnel reached full size", previousRadius)
		}
		for i, v := range victims {
			if left == 0 && !active {
				edge := radius + v.foe().radius
				reached := radius > 0 && floorDistance(before[i], center) <= edge
				if reached {
					if !pushed[i] && !v.knockedDown || floorDistance(v.pos, center) < edge-.002 {
						t.Fatalf("%s slot %d: missed growing edge at radius %.2f", target, i, radius)
					}
					pushed[i] = true
				} else if v.pos != before[i] || !pushed[i] && v.knockedDown {
					t.Fatalf("%s slot %d moved before wind contact", target, i)
				}
			}
			if v.enemyHP != v.foe().hp || v.practiceHit.damage != 0 {
				t.Fatalf("%s slot %d: tornado damaged victim", target, i)
			}
			if left > 0 && !active {
				if !pushed[i] || floorDistance(v.pos, s.pos) < tornadoRadius-.01 {
					t.Fatalf("%s slot %d: missing expulsion at %v; down=%v", target, i, v.pos, v.knockedDown)
				}
				if !s.tornadoBlocks(v, rl.Vector3Lerp(v.pos, s.pos, .1)) {
					t.Fatalf("%s slot %d: may enter live tornado", target, i)
				}
			}
		}
		if left > 0 {
			active = true
		}
	}
	if !active || s.level.combatFX.tornadoLeft > 0 || s.tornadoBlocks(victims[0], s.pos) {
		t.Fatal("tornado did not appear and expire", target)
	}
}

func checkSpecialProtection(t *testing.T, s *scene) {
	t.Helper()
	nak := practiceTargets()[0]
	if err := s.startPracticeTarget(&nak); err != nil {
		t.Fatal(err)
	}
	d := &s.level.duel
	state := standing
	s.guarding = true
	click, alt := s.combatInput(.01, padMotion{guardHeld: true, primary: attackButton{pressed: true, held: true}})
	s.fight(.01, &state, click, alt)
	if state != guardSpecial || s.guarding || d.protectedWait[1] <= d.protectedWait[0] {
		t.Fatalf("%s: guard did not yield to the special", s.actor.class.id)
	}
	// Complete a Nak attack once during protection and again during the
	// recovery of the same move. Neither impact can be blocked by guard.
	d.practice = nil
	for _, protected := range []bool{true, false} {
		d.playerWait = d.protectedWait[0] / 2
		if protected {
			d.playerWait = (d.protectedWait[1] + d.protectedWait[0]) / 2
		}
		hp, armor := d.playerHP, d.playerArmor
		d.attackWindup = .01
		d.danger = combatSample{boxes: s.playerBoxes()}
		s.advanceFoe(d, d, .02, true)
		if (hp == d.playerHP && armor == d.playerArmor) != protected {
			t.Fatalf("%s: Nak impact during protection=%t: HP %d→%d armor %d→%d", s.actor.class.id, protected, hp, d.playerHP, armor, d.playerArmor)
		}
	}
}

func TestV292ThirdRightFinishers(t *testing.T) {
	checkLongRightFinisher(t, []int{1, 2}, comboThreeRight)
}

func TestV292FourthRightFinisher(t *testing.T) {
	checkLongRightFinisher(t, []int{2}, comboFourRight)
}

func checkLongRightFinisher(t *testing.T, heroes []int, finisher movementState) {
	t.Helper()
	withPracticeHeroes(t, heroes, func(t *testing.T, s *scene) {
		moves := []movementState{meleeStrike, comboTwo}
		if finisher == comboFourRight {
			moves = append(moves, comboThree)
			if hits := s.actor.motion.play.ClipFlagWindows(comboClip(finisher), "HIT_Flag"); len(hits) != 0 {
				t.Fatal("unexpected blade windows during the explosion", hits)
			}
		}
		for _, move := range append(moves, finisher) {
			clip := comboClip(move)
			if move == comboFourRight {
				continue // this finisher hits on landing, not a blade window
			}
			windows := s.actor.motion.play.ClipFlagWindows(clip, "HIT_Flag")
			if len(windows) != 1 {
				t.Fatalf("%s: expected one damage window, got %v", clip, windows)
			}
			t.Logf("%s %s %.3f–%.3f s", s.actor.class.id, clip, windows[0][0], windows[0][1])
		}
		// Start with the Nak, then check the same attack on every body size.
		for _, group := range []bool{false, true} {
			for _, target := range practiceTargets() {
				s.pos, s.yaw = rl.Vector3{}, 0
				var err error
				if group {
					err = s.startPracticeGroup(target.id)
				} else {
					err = s.startPracticeTarget(&target)
				}
				if err != nil {
					t.Fatal(err)
				}
				s.actor.motion.hasPoseYaw = false
				s.updatePlayerPose(s.actor, standing, rl.Vector3{}, 1./60, 1)
				verifyFormationAttack(t, s, target.id, group, finisher)
			}
		}
		checkQuickLongRight(t, s, finisher)
	})
}

func checkQuickLongRight(t *testing.T, s *scene, finisher movementState) {
	t.Helper()
	const dt = float32(1. / 60)
	for _, trial := range []string{"lejos", "guardia", "carga"} {
		s.pos, s.yaw = rl.Vector3{}, 0
		if msg, ok := s.selectPracticeTarget("blacksmith"); !ok {
			t.Fatal(msg)
		}
		d := &s.level.duel
		if trial == "guardia" {
			d.bodyClip = "Guard"
		} else {
			d.pos = rl.Vector3Add(d.pos, rl.Vector3Scale(rl.Vector3Normalize(rl.Vector3Subtract(d.pos, s.pos)), 20))
		}
		start := s.facing
		var moves []movementState
		press := 4
		if finisher == comboFourRight {
			press = 6
		}
		release := press + 2
		if trial == "carga" {
			release = 240
		}
		for frame := range release + 300 {
			// All follow-ups arrive before Swing_1's link frame.
			left := frame < press && frame%2 == 0
			pad := padMotion{
				primary:   attackButton{pressed: left, held: left, released: frame < press && !left},
				secondary: attackButton{pressed: frame == press, held: frame >= press && frame < release, released: frame == release},
			}
			state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
			click, alt := s.combatInput(dt, pad)
			old, wait := d.playerAttack, d.playerWait
			s.fight(dt, &state, click, alt)
			if d.playerWait > 0 && (old != d.playerAttack || d.playerWait > wait) {
				moves = append(moves, d.playerAttack)
			}
			s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, s.actor.class.meleeRate())
			if fx := &s.level.combatFX; fx.ninjaBlastLeft == ninjaBlastLife {
				hand, ok := s.actor.motion.play.BonePose("R_Hand")
				if !ok || s.actor.motion.play.Name() != "Swing_4_R" {
					t.Fatal("missing hand in the blast pose")
				}
				point := s.actor.posePoint(hand, s.playerDrawPos(), s.poseFacing())
				if point.Y-s.pos.Y > .55 || abs32(fx.ninjaBlastPos.Y-s.pos.Y) > .01 || d.strike.origin != fx.ninjaBlastPos {
					t.Fatalf("blast before ground strike or above floor: hand %v, blast %v, floor %.3f", point, fx.ninjaBlastPos, s.pos.Y)
				}
			}
			if trial != "carga" && s.actor.class.id == "ninja" && d.playerAttack == finisher {
				if math.Abs(math.Remainder(float64(s.poseFacing()-start), 360)) > .02 {
					t.Fatalf("%s: el remate cambió el rumbo sin entrada: %.1f → %.1f", trial, start, s.poseFacing())
				}
			}
		}
		want := []movementState{meleeStrike, comboTwo}
		if finisher == comboFourRight {
			want = append(want, comboThree)
		}
		if trial == "carga" {
			want = append(want, chargedStrike)
		} else {
			want = append(want, finisher)
		}
		if !slices.Equal(moves, want) {
			t.Fatalf("%s: secuencia rápida para %s produjo %v", trial, comboClip(finisher), moves)
		}
		hits := 0
		if trial == "guardia" && (s.actor.class.id == "swordman" || finisher == comboFourRight) {
			hits = 1
		}
		if d.practice.hits != hits {
			t.Fatalf("%s: %d impactos, se esperaban %d", trial, d.practice.hits, hits)
		}
	}
}

func checkRightFinisherInputs(t *testing.T, s *scene) {
	t.Helper()
	const dt = float32(1. / 60)
	for _, trial := range []string{"nak", "lejos", "carga"} {
		s.pos = rl.Vector3{}
		if err := s.startPracticeTarget(nil); err != nil {
			t.Fatal(err)
		}
		d := &s.level.duel
		if trial == "lejos" {
			dir := rl.Vector3Normalize(rl.Vector3Subtract(d.pos, s.pos))
			d.pos = rl.Vector3Add(d.pos, rl.Vector3Scale(dir, 16))
		}
		var alternate, charged bool
		release := 7
		if trial == "carga" {
			release = 180
		}
		for frame := range 360 {
			pad := padMotion{
				primary:   attackButton{pressed: frame == 0, held: frame == 0, released: frame == 1},
				secondary: attackButton{pressed: frame == 5, held: frame >= 5 && frame < release, released: frame == release},
			}
			state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
			click, alt := s.combatInput(dt, pad)
			s.fight(dt, &state, click, alt)
			alternate = alternate || state == comboTwoRight
			charged = charged || state == chargedStrike
			s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, s.actor.class.meleeRate())
		}
		if alternate != (trial != "carga") || charged != (trial == "carga") ||
			(trial == "nak" && d.practice.hits != 2) || (trial == "lejos" && d.practice.hits != 0) {
			t.Fatalf("%s/%s: remate=%t carga=%t impactos=%d", s.actor.class.id, trial, alternate, charged, d.practice.hits)
		}
	}
}

func TestV292RightFinisherTiming(t *testing.T) {
	withPracticeHeroes(t, []int{1, 4}, func(t *testing.T, s *scene) {
		opening := s.actor.motion.play.ClipTime("Swing_1") / s.actor.class.meleeRate()
		draw := s.actor.motion.play.ClipTime("Swing_Draw")
		for _, hz := range []int{30, 60, 120} {
			dt := 1 / float32(hz)
			for _, tc := range []struct {
				name           string
				press, release float32 // seconds after the initial R1
				want           movementState
			}{
				{"rápido", dt, 2 * dt, comboTwoRight},
				{"gatillo", .10, .34, comboTwoRight},
				{"cruza recuperación", opening - .12, opening + .09, comboTwoRight},
				{"último instante", opening + .30, opening + .40, comboTwoRight},
				{"fuera del combo", opening + .41, opening + .49, standing},
				{"carga incompleta", .1, opening + chargeHoldDelay + .10, standing},
				{"carga completa", .1, opening + chargeHoldDelay + draw + .12, chargedStrike},
			} {
				d := &s.level.duel
				s.pos = rl.Vector3{}
				first := int(tc.press*float32(hz) + .5)
				last := int(tc.release*float32(hz) + .5)
				// The fastest link is two separate taps. Holding the first
				// through a second press within 50 ms is the grip command.
				releaseFirst := first + 1
				if tc.press <= chordWindow {
					releaseFirst = first
				}
				var started []movementState
				for frame := 0; frame < last+4*hz; frame++ {
					pad := padMotion{
						primary:   attackButton{pressed: frame == 0, held: frame < releaseFirst, released: frame == releaseFirst},
						secondary: attackButton{pressed: frame == first, held: frame >= first && frame < last, released: frame == last},
					}
					state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
					click, alt := s.combatInput(dt, pad)
					wait, move := d.playerWait, d.playerAttack
					s.fight(dt, &state, click, alt)
					if d.playerWait > 0 && (d.playerAttack != move || d.playerWait > wait) {
						started = append(started, d.playerAttack)
					}
				}
				if len(started) == 0 || started[0] != meleeStrike ||
					tc.want == standing && len(started) != 1 ||
					tc.want != standing && (len(started) != 2 || started[1] != tc.want) {
					t.Errorf("%s %s a %d Hz: ataques %v, remate esperado %v", s.actor.class.label, tc.name, hz, started, tc.want)
				}
			}
		}
	})
}

func verifyFormationAttack(t *testing.T, s *scene, target string, group bool, attack movementState) {
	t.Helper()
	const dt = float32(1. / 60)
	d, m := &s.level.duel, s.level.waves
	const labels = "123456" // front row, left flank, right flank, rear
	if group {
		for i := range m.enemies {
			e := &m.enemies[i]
			for j := range i {
				if floorDistance(e.pos, m.enemies[j].pos) < 2*e.foe().radius {
					t.Fatalf("%s: overlapping slots %d and %d", target, i, j)
				}
			}
		}
	}
	held := int((chargeHoldDelay+s.actor.motion.play.ClipTime("Swing_Draw"))/dt) + 3
	links := len(basicMoveNames[s.actor.class.id])
	charged := attack == chargedStrike
	if charged || attack == guardSpecial {
		links = 1
	} else if attack == comboTwoRight {
		links = 2
	} else if attack == comboThreeRight {
		links = 3
	} else if attack == comboFourRight {
		links = 4
	}
	masks := make([]uint8, links)
	triple := charged && (s.actor.class.id == "swordman" || s.actor.class.id == "ninja" || s.actor.class.id == "battlebow")
	if triple {
		masks = make([]uint8, 3)
	}
	var counts [6]int
	presses, started := 0, 0
	rightRelease := -1
	for frame := range 600 {
		pad := padMotion{}
		if attack == guardSpecial {
			pad.guardHeld = true
			pad.primary = attackButton{pressed: frame == 0, held: true}
			s.guarding = d.playerWait <= 0
		} else if charged {
			pad.secondary = attackButton{pressed: frame == 0, held: frame < held, released: frame == held}
		} else if frame == 0 || presses < links && d.comboBranchAt > 0 && !d.comboQueued && d.playerWait <= d.comboBranchAt+.08 {
			if attack >= comboTwoRight && attack <= comboFourRight && presses == links-1 {
				pad.secondary = attackButton{pressed: true, held: true}
				rightRelease = frame + 1
			} else {
				pad.primary = attackButton{pressed: true, held: true}
			}
			presses++
		}
		if frame == rightRelease {
			pad.secondary.released = true
		}
		state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
		click, alt := s.combatInput(dt, pad)
		move := d.playerAttack // contact is evaluated before the next queued link
		if group {
			m.update(s, dt, &state, click, alt, false)
		} else {
			s.fight(dt, &state, click, alt)
		}
		var hits [6]int
		if group {
			hits = m.formation.hits
		} else {
			hits[1] = d.practice.hits
		}
		contacts := 0
		for i, h := range hits {
			if h == counts[i] {
				continue
			}
			contacts++
			victim := d
			if group {
				victim = &m.enemies[i].encounter
			}
			targetHit := victim.practiceHit
			if targetHit.left <= 0 || targetHit.damage <= 0 {
				t.Fatalf("%s: missing damage indicator for slot %d", target, i+1)
			}
			link := 0
			if triple {
				w := victim.lastBlade
				if w == nil || w.cuts != 3 || victim.knockedDown != (w.cut == 3) {
					t.Fatalf("%s: incorrect charged reaction for slot %d", target, i+1)
				}
				link = w.cut - 1
			} else if attack >= comboTwoRight && attack <= comboFourRight {
				if move == attack {
					link = links - 1
				} else if links >= 3 && move == comboTwo {
					link = 1
				} else if links == 4 && move == comboThree {
					link = 2
				} else if move != meleeStrike {
					t.Fatalf("%s: unexpected strike %v during %s", target, move, comboClip(attack))
				}
				if want := s.actor.class.hitDamage(35, move, victim.foe()); targetHit.damage != want {
					t.Fatalf("%s: slot %d lost %d HP; want %d", target, i+1, targetHit.damage, want)
				}
				if victim.knockedDown != s.actor.class.basicKnockdown(move) {
					t.Fatalf("%s/%s: wrong knockdown in slot %d", target, comboClip(move), i+1)
				}
				if move == comboThreeRight && (victim.stunLeft > 0) != (s.actor.class.id == "swordman") {
					t.Fatalf("%s: unexpected stun in slot %d", target, i+1)
				}
			} else if attack == guardSpecial {
				if move != guardSpecial || targetHit.damage != s.actor.class.hitDamage(65, move, victim.foe()) || !victim.knockedDown {
					t.Fatalf("%s/%s: special damage %d down %t move %d", s.actor.class.id, target, targetHit.damage, victim.knockedDown, move)
				}
			} else if !charged && move != meleeStrike {
				link = 1 + int(move-comboTwo)
			}
			if started == 0 || link < 0 || link >= len(masks) || h != counts[i]+1 {
				t.Fatalf("%s: unexpected impact, move %v", target, move)
			}
			if masks[link]&(1<<i) != 0 {
				t.Fatal("duplicate contact", target, move, link, i)
			}
			masks[link] |= 1 << i
		}
		flashes := 0
		for _, flash := range s.level.combatFX.contacts {
			if flash.left == contactFlashLife && !flash.blocked {
				flashes++
			}
		}
		if flashes != contacts {
			t.Fatalf("%s: %d damage flashes for %d contacts", target, flashes, contacts)
		}
		counts = hits
		if (isCombo(state) || state == chargedStrike || state == guardSpecial) && (started == 0 || state != move) {
			started++
		}
		if d.chargeTime >= chargeHoldDelay {
			state = drawingStrike
		}
		rate := float32(1)
		if meleeTimed(state) {
			rate = s.actor.class.meleeRate()
		}
		s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, rate)
		if state >= comboTwoRight && state <= comboFourRight && s.actor.motion.play.Name() != comboClip(state) {
			t.Fatal("incorrect pose on alternate finisher", s.actor.motion.play.Name())
		}
		if started == links && d.playerWait == 0 {
			break
		}
	}
	if started != links || d.playerWait > 0 {
		t.Fatal("incomplete attack", s.actor.class.id, target, started, links)
	}
	var report []string
	for _, mask := range masks {
		var slots string
		for i := range labels {
			if mask&(1<<i) != 0 {
				slots += labels[i : i+1]
			}
		}
		if slots == "" {
			slots = "-"
		}
		if (!charged || triple) && mask&(1<<1) == 0 {
			t.Errorf("%s/%s: missed centre target (group=%v, charged=%v)", s.actor.class.id, target, group, charged)
		}
		if charged && group && s.actor.class.id == "blacksmith" && mask != 0x3f {
			t.Errorf("%s: radial strike missed part of the group: %s", target, slots)
		}
		report = append(report, slots)
	}
	if group {
		rl.BeginDrawing()
		rl.BeginMode3D(s.viewCamera())
		m.draw(dt, s.lights, s.viewCamera(), actorSight{})
		rl.EndMode3D()
		m.hud(s, int32(rl.GetScreenWidth()), 400)
		rl.EndDrawing()
	}
	t.Logf("formación %s %s grupo=%t ataque=%s: %s", s.actor.class.id, target, group, strikeClip(attack), strings.Join(report, "/"))
}
