package main

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292HeldAttackDuringStandingHit(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		if err := s.actor.prepareChaos(s.shader); err != nil {
			t.Fatal(err)
		}
		nak := practiceTargets()[0]
		for _, chaos := range []bool{false, true} {
			if err := s.startPracticeTarget(&nak); err != nil {
				t.Fatal(err)
			}
			s.actor.equip(1)
			if chaos {
				s.level.setChaosTime(30)
			}
			practiceFrame(s, padMotion{})
			d := &s.level.duel
			s.startStandingHit()
			length := d.playerWait
			if length <= 0 || !strings.Contains(s.activeActor().motion.play.Name(), "Struck_") {
				t.Fatal("missing standing hit", s.actor.class.id, chaos)
			}
			for frame := 0; d.inStandingHit(); frame++ {
				if frame > 180 {
					t.Fatal("held attack prolonged reaction")
				}
				if frame == 5 {
					s.startStandingHit() // a new impact restarts the same clip
					if d.playerWait != length || s.activeActor().motion.time != 0 {
						t.Fatal("second impact did not restart recoil")
					}
				}
				button := attackButton{pressed: frame == 0, held: true}
				s.switchWeapon()
				if s.actor.weaponSlot != 1 {
					t.Fatal("weapon change interrupted recoil")
				}
				practiceFrame(s, padMotion{primary: button, secondary: button})
			}
			for range 90 {
				button := attackButton{held: true}
				practiceFrame(s, padMotion{primary: button, secondary: button})
				if d.playerWait > 0 || d.bowDrawn || d.chargeTime > 0 || d.chaos.charge > 0 || s.level.cast.charging != noSpell {
					t.Fatal("held input started an action after recoil", s.actor.class.id, chaos)
				}
			}
			release := attackButton{released: true}
			practiceFrame(s, padMotion{primary: release, secondary: release})
			if d.playerWait != 0 || d.comboQueued || d.chargeTime != 0 || d.chaos.charge != 0 || d.bowDrawn || d.practice.hits != 0 || s.level.cast.charging != noSpell || len(s.level.cast.bombs) != 0 {
				t.Fatal("held input leaked past recoil", s.actor.class.id, chaos)
			}
			s.level.setChaosTime(0)
		}
	})
}

// Drive the same player timer and contact dispatch used in duels and waves.
func TestV292Recovery(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		for slot := range 2 {
			s.actor.equip(slot)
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
					checkWakeAttack(t, s, target)
				}
			}
			checkWakeMovement(t, s)
		}
		checkIncomingRecovery(t, s)
	})
}

func checkWakeAttack(t *testing.T, s *scene, target practiceTarget) {
	t.Helper()
	d, wave := &s.level.duel, s.level.waves
	if msg, ok := s.consoleCommand("/derribo"); !ok {
		t.Fatal(msg)
	}
	right := s.actor.class.id == "swordman" && s.actor.weaponSlot == 0
	state := standing
	const dt = 1.0 / 30
	fall := d.playerWait
	for frame := 0; frame < 75; frame++ {
		var pad padMotion
		if frame == 0 {
			b := attackButton{held: true, pressed: true}
			if right {
				pad.secondary = b
			} else {
				pad.primary = b
			}
		}
		click, alt := s.combatInput(dt, pad)
		if wave == nil {
			s.fight(dt, &state, click, alt)
		} else {
			wave.update(s, dt, &state, click, alt, false)
		}
		if frame == 0 && d.wakeChoice != riseAttack {
			t.Fatal("input did not reserve wake-up attack", s.actor.class.id)
		}
		if float32(frame+1)*dt < fall && d.playerAttack != fallFront {
			t.Fatal("attack skipped the fall")
		}
		if target.id == "nak" && wave == nil && d.practice.hits > 0 && d.playerAttack == riseAttack && d.practiceHit.left > .99 {
			knock := s.actor.class.id == "ninja" || s.actor.class.id == "mage" && s.actor.weaponSlot == 0
			stun := !knock && !(s.actor.class.id == "swordman" && s.actor.weaponSlot == 1)
			if d.knockedDown != knock || (d.stunLeft > 0) != stun {
				t.Fatal("wrong reaction on contact", s.actor.class.id, s.actor.weaponSlot, d.knockedDown, d.stunLeft)
			}
		}
		if !d.recovering() {
			break
		}
	}
	if d.recovering() {
		t.Fatal("player did not regain control", target.id)
	}
	want := s.actor.class.hitDamage(35, riseAttack, &target.foe)
	if wave == nil {
		if d.practice.hits != 1 || d.practice.lastDamage != want {
			t.Fatalf("%s slot %d vs %s: %d hits, damage %d (want %d)", s.actor.class.id, s.actor.weaponSlot, target.id, d.practice.hits, d.practice.lastDamage, want)
		}
		return
	}
	total := 0
	for i, c := range wave.enemies {
		n := wave.formation.hits[i]
		if n > 1 || n == 1 && c.practiceHit.damage != want || target.id == "nak" && n != 1 {
			t.Fatalf("%s slot %d vs %s[%d]: %d hits, damage %d", s.actor.class.id, s.actor.weaponSlot, target.id, i, n, c.practiceHit.damage)
		}
		total += n
	}
	if total == 0 {
		t.Fatal("missed entire formation", target.id)
	}
}

func checkIncomingRecovery(t *testing.T, s *scene) {
	t.Helper()
	nak := practiceTargets()[0]
	if err := s.startPracticeTarget(&nak); err != nil {
		t.Fatal(err)
	}
	d := &s.level.duel
	d.practice = nil
	hit := func(foe opponent) {
		d.stageFoe = &foe
		d.attackWindup = .01
		d.danger = combatSample{boxes: s.playerBoxes()}
		s.advanceFoe(d, d, .02, true)
	}
	hp := d.playerHP
	hit(nak.foe)
	if hp <= d.playerHP || d.recovering() {
		t.Fatal("poison must hurt without knocking down")
	}
	taurus, err := stageOpponent("taurus")
	if err != nil {
		t.Fatal(err)
	}
	s.guarding = true
	hp = d.playerHP
	hit(taurus)
	if hp != d.playerHP || d.recovering() {
		t.Fatal("blocked Taurus launched player")
	}
	s.guarding = false
	hit(taurus)
	if d.playerAttack != fallFront || !s.jumping || d.playerHP >= hp {
		t.Fatal("Taurus did not launch player on hit")
	}
	// Consume the same gravity and swing steps used during a real fight.
	fallLength := d.playerWait
	for frame := 0; frame < 150 && d.playerAttack != riseAttack; frame++ {
		pressed := frame%2 == 0
		button := attackButton{pressed: pressed, held: pressed, released: !pressed}
		click, alt := s.combatInput(1./60, padMotion{primary: button, secondary: button})
		if click || alt || d.wakeChoice != riseAttack || d.comboQueued {
			t.Fatal("click escaped the fall instead of reserving the wake-up attack")
		}
		s.movePlayer(rl.Vector3{}, 1./60, 0, false)
		s.advancePlayerSwing(d, 1./60)
		if float32(frame+1)/60 < fallLength-.001 && d.playerAttack != fallFront {
			t.Fatal("mashing attack shortened the fall")
		}
	}
	if d.playerAttack != riseAttack || s.jumping {
		t.Fatal("never reached grounded wake attack")
	}
	hp, armor := d.playerHP, d.playerArmor
	flashes := len(s.level.combatFX.contacts)
	hit(nak.foe)
	if d.playerHP != hp || d.playerArmor != armor || len(s.level.combatFX.contacts) != flashes {
		t.Fatal("early wake protection failed")
	}
	for d.recoveryProtected() {
		s.advancePlayerSwing(d, .01)
	}
	hit(nak.foe)
	if d.playerHP >= hp || d.playerArmor >= armor {
		t.Fatal("wake-up recovery protected too long")
	}
}

func checkWakeMovement(t *testing.T, s *scene) {
	t.Helper()
	// The Nak must not obstruct an otherwise free three-metre roll.
	s.pos = rl.Vector3{}
	if err := s.startPracticeTarget(nil); err != nil {
		t.Fatal(err)
	}
	d := &s.level.duel
	d.pos.X += 10
	for _, dir := range []rl.Vector3{{}, {Z: -1}, {Z: 1}, {X: -1}, {X: 1}} {
		s.pos = rl.Vector3{}
		s.facing = 35
		if !s.knockPlayerDown(false) || d.playerAttack != fallBack {
			t.Fatal("missing rear fall")
		}
		state := standing
		for frame := 0; frame < 100; frame++ {
			s.chooseRecovery(false, false, dir)
			s.fight(1./30, &state, false, false)
			if !d.recovering() {
				break
			}
		}
		offset := rl.Vector3Scale(dir, 3)
		if dir == (rl.Vector3{}) && s.actor.motion.stance == "Dirk" {
			offset.Z = -.25 // the archer's Dirk_Rise takes a short step
		}
		want := rl.Vector3RotateByAxisAngle(offset, up, 35*rl.Deg2rad)
		if floorDistance(s.pos, want) > .04 || s.facing != 35 || d.practice.hits != 0 || d.recovering() {
			t.Fatalf("input %v: position %v, want %v, facing %v, hits %d", dir, s.pos, want, s.facing, d.practice.hits)
		}
	}
}

// Both a player and a bot use this recovery. A long fall through the
// low-gravity shaft must not pin either to the last frame of a hit.
func TestV292GravityRecovery(t *testing.T) {
	g := loadRouteMap(t, "Gravity")
	for _, move := range []movementState{fallFront, fallBack} {
		for _, sample := range []struct {
			y, speed float32
			steer    bool
		}{
			{-12, -3, true},    // more than a second to the floor
			{-12, 4, true},     // still rising
			{-31.8, -3, false}, // about to land
			{2.1, -3, false},   // normal gravity above the rim
		} {
			s := scene{level: g, pos: rl.NewVector3(-1.35, sample.y, .85), jumping: true, verticalSpeed: sample.speed}
			d := encounter{playerAttack: move, playerWait: .25, wakeChoice: riseAttack}
			if s.advanceRecovery(&d, .3) || !d.recovering() || d.playerAttack != move {
				t.Fatal("interrupted the knockdown clip", sample)
			}
			d.advanceSwing(.25)
			if s.advanceRecovery(&d, .25) || !s.jumping || s.verticalSpeed != sample.speed || d.blade != nil {
				t.Fatal("changed the fall or started a wake-up strike in midair", sample)
			}
			if sample.steer {
				if d.recovering() || d.playerAttack != standing || d.wakeChoice != riseInPlace {
					t.Errorf("stuck in a long fall: %+v", sample)
				}
			} else if !d.recovering() || d.playerAttack != move || d.wakeChoice != riseAttack {
				t.Errorf("lost the queued recovery: %+v", sample)
			}
		}
	}
}
