package main

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestBlessingRound(t *testing.T) {
	s := scene{actor: &geometry{class: &classes[0]}, level: &geometry{}}
	d := &s.level.duel
	d.startVitals(s.actor.class)
	b := &s.level.blessings
	for range 5 {
		s.placeBlessing()
	}
	s.collectBlessings()
	if b.casts != 4 || len(b.lights) != 4 {
		t.Fatal("limit or pickup with full health", b)
	}
	d.playerHP--
	s.collectBlessings()
	if d.playerHP != d.hero.maxHealth() || len(b.lights) != 3 {
		t.Fatal("self heal or double collection")
	}
	avatar := opponent{hp: 120, character: true}
	m := &waveRun{enemies: []stageCreature{
		{encounter: encounter{enemyHP: 1}, friendly: true},
		{encounter: encounter{stageFoe: &avatar, enemyHP: 1}},
		{encounter: encounter{stageFoe: &avatar, enemyHP: 119}, friendly: true},
	}}
	s.level.waves = m
	s.collectBlessings()
	if m.enemies[2].enemyHP != 120 || len(b.lights) != 2 || m.enemies[0].enemyHP != 1 || m.enemies[1].enemyHP != 1 {
		t.Fatal("wrong blessing recipient")
	}
	pulses := s.level.combatFX.heals
	if len(pulses) != 2 || pulses[0].target != healingPlayer || pulses[1].target != 2 || pulses[0].gain != 1 || pulses[1].gain != 1 {
		t.Fatalf("expected the actual healing of each recipient, got %+v", pulses)
	}
	s.stepCombatFX(healFlashLife)
	if len(s.level.combatFX.heals) != 0 {
		t.Fatal("healing effect did not expire")
	}
	foe := encounter{enemyHP: 100, attackWindup: .01, danger: combatSample{origin: b.lights[0].pos, reach: .5}}
	s.advanceFoe(&foe, d, .02, true)
	s.placeBlessing()
	if len(b.lights) != 0 || b.casts != 4 {
		t.Fatal("a hostile strike should destroy both lights without refunding casts")
	}
}

func TestV292RemainingMoves(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		id := s.actor.class.id
		if id == "mage" {
			checkBlessingCasts(t, s)
		}
		for _, target := range practiceTargets() {
			for _, group := range []bool{false, true} {
				s.actor.equip(0)
				for _, right := range []bool{false, true} {
					if right && s.actor.motion.play.ClipTime("Stab_R") == 0 {
						continue
					}
					// Start the variant against fresh bodies rather than
					// counting the first technique's knockdown again.
					s.pos, s.yaw, s.facing = rl.Vector3{}, 0, 0
					if group {
						if err := s.startPracticeGroup(target.id); err != nil {
							t.Fatal(err)
						}
					} else if err := s.startPracticeTarget(&target); err != nil {
						t.Fatal(err)
					}
					checkAdvance(t, s, target.id, right)
				}
				if id == "ninja" || id == "battlebow" {
					s.actor.equip(1)
					checkPracticeShot(t, s, target.id)
				}
			}
		}
		if id == "ninja" {
			checkNinjaSpecials(t, s)
		}
		if id == "ninja" || id == "battlebow" {
			checkRangedGuard(t, s)
			checkFanTargets(t, s)
		}
	})
}

// Spread three Naks across separate rays. A fourth behind the centre and
// an ally beside the front row check occlusion and faction filtering.
func checkFanTargets(t *testing.T, s *scene) {
	t.Helper()
	for _, chaos := range []bool{false, true} {
		ninja := s.actor.class.id == "ninja"
		if !chaos && !ninja {
			continue
		}
		s.pos, s.yaw = rl.Vector3{}, 0
		if err := s.startPracticeGroup("nak"); err != nil {
			t.Fatal(err)
		}
		s.actor.equip(1)
		m := s.level.waves
		degrees := float32(12)
		if chaos {
			if err := s.actor.prepareChaos(s.shader); err != nil {
				t.Fatal(err)
			}
			s.level.setChaosTime(30)
			practiceFrame(s, padMotion{})
			degrees = 10 // outer arrows of Juicio
			if ninja {
				degrees = 12 // third ray from centre
			}
		}
		for i, angle := range []float32{-degrees, 0, degrees, 0, -degrees, 90} {
			dist := float32(8)
			if i == 3 {
				dist = 10
			} else if i == 4 {
				dist = 6
			}
			e := &m.enemies[i]
			e.pos = rl.Vector3RotateByAxisAngle(rl.Vector3{Z: -dist}, up, angle*rl.Deg2rad)
			e.friendly = i == 4
		}
		aimRouteCamera(s, rl.Vector3Subtract(m.enemies[1].bodyAim(), up))
		want := 1
		if chaos {
			for i := range 45 {
				practiceFrame(s, padMotion{secondary: attackButton{held: true, pressed: i == 0}})
			}
			if m.formation.hits != [6]int{} {
				t.Fatal("fan fired before release")
			}
			practiceFrame(s, padMotion{secondary: attackButton{released: true}})
			if ninja {
				want = 2
			}
		} else {
			practiceFrame(s, padMotion{primary: attackButton{held: true, pressed: true}})
		}
		for frame := range 120 {
			practiceFrame(s, padMotion{})
			if frame == 12 && m.formation.hits != [6]int{1, 1, 1, 0, 0, 0} {
				t.Fatalf("%s chaos=%t: first fan %v", s.actor.class.id, chaos, m.formation.hits)
			}
		}
		// Once the front Nak falls, a ray from the second volley may
		// pass over it and reach the rear Nak.
		got := m.formation.hits
		if got[3] > want-1 || got != [6]int{want, want, want, got[3], 0, 0} {
			t.Fatalf("fan %s chaos=%t: per-victim hits %v", s.actor.class.id, chaos, got)
		}
		s.level.setChaosTime(0)
	}
}

// Hold the same guard pose for each shot so a change in the target's
// silhouette cannot be mistaken for damage reduction.
func checkRangedGuard(t *testing.T, s *scene) {
	t.Helper()
	s.pos, s.yaw = rl.Vector3{}, 0
	if err := s.startPracticeGroup("blacksmith"); err != nil {
		t.Fatal(err)
	}
	s.actor.equip(1)
	m := s.level.waves
	for i := range m.enemies {
		m.enemies[i].friendly = i != 1
	}
	e := &m.enemies[1].encounter
	e.pos, e.facing, e.bodyClip = rl.Vector3{Z: -2.4}, 180, "Guard"
	d := &s.level.duel
	if !e.guardsFrom(s.pos) {
		t.Fatal("front guard missing")
	}
	if err := s.actor.prepareChaos(s.shader); err != nil {
		t.Fatal(err)
	}
	s.level.setChaosTime(30)
	aimRouteCamera(s, rl.Vector3Subtract(e.bodyAim(), up))
	for _, move := range []movementState{attacking, castingFireBall} {
		bypass := move == castingFireBall
		if s.actor.class.id == "ninja" {
			move = chargedStrike
			if bypass {
				move = phoenix
				e.pos.Z = -1
			}
		}
		hit := s.chaosStrike(move, e, true)[e]
		if (hit.damage > 0) != bypass || hit.knock != bypass {
			t.Fatalf("%s %d vs guard: %+v", s.actor.class.id, move, hit)
		}
	}
	e.pos.Z = -2.4
	s.level.setChaosTime(0)
	if s.shurikenEquipped() {
		for _, move := range []movementState{attacking, fallingStars} {
			aim := rl.Vector3Subtract(e.bodyAim(), up)
			if move == fallingStars {
				aim.Y -= .65
			}
			aimRouteCamera(s, aim)
			var damage [2]int
			for i := range damage {
				e.stunLeft = float32(i)
				d.starHits = nil
				s.throwStars(d, move)
				damage[i] = d.starHits[e]
			}
			if damage[1] == 0 || move == attacking && damage[0] != 0 || move == fallingStars && (damage[0] == 0 || damage[0] >= damage[1]) {
				t.Fatalf("stars %d: guarded/open damage %v", move, damage)
			}
		}
		return
	}
	for _, guard := range []bool{true, false} {
		e.stunLeft = 0
		if !guard {
			e.stunLeft = 1
		}
		d.bowHeld = bowDrawTime
		aimRouteCamera(s, rl.Vector3Subtract(e.bodyAim(), up))
		fx := &s.level.combatFX
		before := len(fx.contacts)
		s.sightMarker()
		if len(fx.contacts) != before || e.reactionClip != "" {
			t.Fatal("sight preview caused a combat effect")
		}
		fx.ballistics = append(fx.ballistics, s.newBallisticFlight("Bow"))
		damage := s.stepBallistics(1)[e]
		if guard && (damage != 0 || len(fx.contacts) != before+1 || !fx.contacts[before].blocked) || !guard && damage == 0 {
			t.Fatal("bow impact", guard, damage)
		}
	}
}

func checkBlessingCasts(t *testing.T, s *scene) {
	t.Helper()
	nak := practiceTargets()[0]
	if err := s.startPracticeTarget(&nak); err != nil {
		t.Fatal(err)
	}
	b := &s.level.blessings
	s.actor.equip(0)
	for cast := 0; cast <= 5; cast++ {
		frames := int((chargeHoldDelay+s.actor.motion.play.ClipTime("Swing_Draw"))*60) + 3
		if cast == 0 {
			frames = 3
		}
		for i := range frames {
			practiceFrame(s, padMotion{secondary: attackButton{pressed: i == 0, held: true}})
		}
		move := practiceFrame(s, padMotion{secondary: attackButton{released: true}})
		if cast > 0 && move != chargedStrike {
			t.Fatalf("staff release: state=%d, draw=%f slot=%d", move, s.actor.motion.play.ClipTime("Swing_Draw"), s.actor.weaponSlot)
		}
		for range 160 {
			practiceFrame(s, padMotion{})
		}
		if b.casts != min(4, cast) || len(b.lights) != min(4, cast) || s.level.duel.practice.hits != 0 {
			t.Fatalf("cast %d: %d used, %d available lights, Nak hits %d", cast, b.casts, len(b.lights), s.level.duel.practice.hits)
		}
	}
	if err := s.startPracticeTarget(&nak); err != nil || b.casts != 0 || len(b.lights) != 0 {
		t.Fatal("lights survived new round", err)
	}
}

// Let the live AI choose its attack, wind up and test the current bodies.
// The event-only skins and character mannequins have no stage AI to drive.
func TestV292IncomingAttacks(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		s.actor.equip(0)
		if err := s.actor.prepareChaos(s.shader); err != nil {
			t.Fatal(err)
		}
		for _, chaos := range []bool{false, true} {
			checkStageAttacks(t, s, chaos)
		}
		s.level.setChaosTime(0)
		s.jumping, s.guarding = false, false
	})
}

// Quick Shoot is one ray: with the same target and no intervening body,
// both combat modes must report the same effective HP loss.
func TestV292ChaosDamageByVictim(t *testing.T) {
	withPracticeHeroes(t, []int{3}, func(t *testing.T, s *scene) {
		if err := s.actor.prepareChaos(s.shader); err != nil {
			t.Fatal(err)
		}
		for _, target := range practiceTargets() {
			want := 50 // 30 strength at 80 ranged, +4% creature bonus, then double in Chaos.
			if target.foe.character {
				want = 48
			}
			for _, group := range []bool{false, true} {
				s.level.setChaosTime(0)
				s.land(rl.Vector3{})
				s.yaw, s.pitch = 0, 0
				var err error
				if group {
					err = s.startPracticeGroup(target.id)
				} else {
					err = s.startPracticeTarget(&target)
				}
				if err != nil {
					t.Fatal(err)
				}
				e := &s.level.duel
				if group {
					m := s.level.waves
					for i := range m.enemies {
						m.enemies[i].friendly = i != 1
					}
					e = &m.enemies[1].encounter
				}
				e.pos.Z = -6
				s.level.setChaosTime(30)
				practiceFrame(s, padMotion{})
				aimRouteCamera(s, rl.Vector3Subtract(e.bodyAim(), up))
				practiceFrame(s, padMotion{primary: attackButton{pressed: true, held: true}})
				if got := e.practiceHit.damage; got != want {
					t.Fatalf("Quick Shoot vs %s group=%t: %d HP, want %d", target.id, group, got, want)
				}
			}
		}
	})
}

func checkStageAttacks(t *testing.T, s *scene, chaos bool) {
	t.Helper()
	for _, target := range practiceTargets() {
		foe, err := stageOpponent(target.id)
		if err != nil {
			// Gallery skins and avatars do not have an attacking stage AI.
			// Leave the encounter in its actual practice mode for this case.
			s.pos, s.yaw, s.jumping = rl.Vector3{}, 0, false
			if err := s.startPracticeTarget(&target); err != nil {
				t.Fatal(err)
			}
			if chaos {
				s.level.setChaosTime(30)
			} else {
				s.level.setChaosTime(0)
			}
			d := &s.level.duel
			hp, armor := d.playerHP, d.playerArmor
			for range 180 {
				practiceFrame(s, padMotion{})
			}
			if hp != d.playerHP || armor != d.playerArmor || d.recovering() || d.attackWindup != 0 {
				t.Fatalf("passive %s attacked %s", target.id, s.actor.class.id)
			}
			continue
		}
		for _, stone := range []bool{false, true} {
			if stone && target.id != "golem" && target.id != "irongolem" {
				continue
			}
			for _, defense := range []string{"open", "guard", "back", "dodge"} {
				guard := defense == "guard"
				s.pos, s.yaw, s.jumping = rl.Vector3{}, 0, false
				s.stepOffset, s.verticalSpeed = 0, 0
				if err := s.startPracticeTarget(&target); err != nil {
					t.Fatal(err)
				}
				d := &s.level.duel
				d.practice, d.stageFoe, d.enemyWait = nil, &foe, 0
				if chaos {
					s.level.setChaosTime(30)
				} else {
					s.level.setChaosTime(0)
				}
				start := s.pos
				d.pos.Z = -foe.reach * .85
				if stone {
					d.stationary = true
					d.pos.Z = -6
				}
				s.facing = facingDirection(rl.Vector3Subtract(d.pos, s.pos))
				if defense == "back" {
					s.facing += 180
				}
				s.guarding = guard || defense == "back"
				pose := standing
				if s.guarding {
					pose = defending
				}
				for range 12 {
					s.updatePlayerPose(s.activeActor(), pose, rl.Vector3{}, 1./60, 1)
				}
				hp, armor := d.playerHP, d.playerArmor
				beforeFlashes := len(s.level.combatFX.contacts)
				startFrame, endFrame := -1, -1
				clip := ""
				for frame := range 400 {
					previous := d.attackWindup
					name := s.advanceFoe(d, d, 1./60, true)
					if previous == 0 && d.attackWindup > 0 {
						startFrame, clip = frame, name
						if defense == "dodge" {
							// Leave the locked area before the contact frame.
							s.pos.X += 4
							start = s.pos
						}
					}
					if previous > 0 && d.attackWindup == 0 {
						endFrame = frame
						break
					}
					if d.playerHP != hp || d.playerArmor != armor || d.recovering() || len(s.level.combatFX.contacts) != beforeFlashes {
						t.Fatalf("%s registered a hit before contact", target.id)
					}
				}
				damage := foe.damage
				if guard || defense == "dodge" {
					damage = 0
				}
				if startFrame < 0 || endFrame < 0 || d.throwingStone != stone || hp-d.playerHP != damage-damage/2 || armor-d.playerArmor != damage/2 {
					t.Fatalf("%s vs %s chaos=%t %s stone=%t frames=%d..%d: HP %d→%d armor %d→%d", target.id, s.actor.class.id, chaos, defense, stone, startFrame, endFrame, hp, d.playerHP, armor, d.playerArmor)
				}
				if elapsed := float32(endFrame-startFrame) / 60; elapsed < foe.windup-.001 || elapsed > foe.windup+1./60+.001 {
					t.Fatal("wrong time to impact", target.id, elapsed)
				}
				flashes := s.level.combatFX.contacts[beforeFlashes:]
				if defense == "dodge" {
					if len(flashes) != 0 {
						t.Fatalf("%s: effect on a missed attack", target.id)
					}
				} else if len(flashes) != 1 || flashes[0].blocked != guard || flashes[0].point != flashes[0].part.center || !d.danger.touches([]contactBox{flashes[0].part}) {
					t.Fatalf("%s/%s: expected one %s contact on the struck body part", target.id, s.actor.class.id, defense)
				}
				if d.recovering() != ((target.id == "taurus" || target.id == "blacktaurus") && damage > 0 && !chaos) {
					t.Fatal("unexpected knockdown", target.id, guard)
				}
				if target.id == "panzer" && !chaos && defense == "open" {
					s.updatePlayerPose(s.actor, standing, rl.Vector3{}, 1./60, 1)
					if d.hurtHP != hp-d.playerHP || d.hurtArmor != armor-d.playerArmor || !strings.Contains(s.actor.motion.play.Name(), "Struck_") {
						t.Fatalf("%s received Panzer hit: pose=%s, losses=%d/%d", s.actor.class.id, s.actor.motion.play.Name(), d.hurtHP, d.hurtArmor)
					}
				}
				if pushed := floorDistance(start, s.pos) > .1; pushed != (damage > 0 && (target.id == "blazer" || target.id == "skyblazer" || target.id == "blackblazer")) {
					t.Fatal("unexpected push", target.id, pushed)
				}
				if d.recovering() && (s.verticalSpeed <= 0 || (d.playerAttack == fallBack) != (defense == "back")) {
					t.Fatal("wrong launch direction", target.id, defense)
				}
				if defense == "open" {
					t.Logf("incoming %s %s vs %s chaos=%t frame=%d hp=%d armor=%d down=%t", target.id, clip, s.actor.class.id, chaos, endFrame-startFrame, hp-d.playerHP, armor-d.playerArmor, d.recovering())
					if !d.recovering() {
						checkStandingHitClicks(t, s, target.id)
					}
				}
			}
		}
	}
	s.guarding = false
}

func checkStandingHitClicks(t *testing.T, s *scene, foe string) {
	t.Helper()
	d, actor := &s.level.duel, s.activeActor()
	clip, length, hp := actor.motion.play.Name(), d.playerWait, d.enemyHP
	if !d.inStandingHit() || !strings.Contains(clip, "Struck_") || length != actor.motion.play.ClipTime(clip) {
		t.Fatalf("%s hit %s: expected standing reaction, got %s for %.3fs", foe, actor.class.id, clip, length)
	}
	d.enemyWait = length + 2
	start := s.pos
	for frame := 0; d.inStandingHit(); frame++ {
		if frame > 180 {
			t.Fatal("standing hit never finished", foe, clip)
		}
		before := d.playerWait
		s.movePlayer(rl.Vector3{X: 1}, 1./60, 1, false)
		button := attackButton{pressed: frame%2 == 0, held: frame%2 == 0, released: frame%2 != 0}
		practiceFrame(s, padMotion{primary: button, secondary: button})
		if d.playerAttack != struckStanding || d.comboQueued || d.enemyHP != hp || d.playerWait >= before ||
			d.playerWait > 0 && (actor.motion.play.Name() != clip || abs32(float32(actor.motion.time)-(length-d.playerWait)) > .001) {
			t.Fatalf("%s vs %s: rapid input changed recoil at frame %d (%s, %.3f left)", foe, actor.class.id, frame, actor.motion.play.Name(), d.playerWait)
		}
	}
	if floorDistance(start, s.pos) < .05 {
		t.Fatal("could not retreat during standing reaction", foe, actor.class.id)
	}
	practiceFrame(s, padMotion{})
	if d.playerWait > 0 || d.enemyHP != hp {
		t.Fatal("attack buffered during standing reaction")
	}
	practiceFrame(s, padMotion{primary: attackButton{pressed: true, held: true}})
	if d.playerWait <= 0 || d.inStandingHit() {
		t.Fatal("fresh attack after recoil was lost", foe, actor.class.id)
	}
	if foe == "panzer" {
		t.Logf("%s chaos=%t: %s %.3f s", actor.class.id, actor != s.actor, clip, length)
	}
}

func practiceFrame(s *scene, pad padMotion) movementState {
	state := standing
	const dt = 1. / 60
	click, alt := s.combatInput(dt, pad)
	if m := s.level.waves; m != nil {
		m.update(s, dt, &state, click, alt, false)
	} else {
		s.fight(dt, &state, click, alt)
	}
	rate := float32(1)
	if meleeTimed(state) {
		rate = s.actor.class.meleeRate()
	}
	s.updatePlayerPose(s.activeActor(), state, rl.Vector3{}, dt, rate)
	return state
}

func checkAdvance(t *testing.T, s *scene, target string, right bool) {
	t.Helper()
	d := &s.level.duel
	s.pos = rl.Vector3{}
	m := s.level.waves
	if m != nil {
		m.enemies[0].friendly = true
	}
	first := padMotion{walk: rl.Vector3{Z: -1}}
	practiceFrame(s, first)
	practiceFrame(s, padMotion{})
	press := attackButton{pressed: true, held: true}
	second := first
	if right {
		second.secondary = press
	} else {
		second.primary = press
	}
	want := thrust
	if right {
		want = thrustRight
	} else if s.actor.class.id == "mage" {
		want = projection
	}
	if got := practiceFrame(s, second); got != want {
		t.Fatalf("%s: doble avance %v: estado %d, esperado %d", target, right, got, want)
	}
	if want == thrustRight && d.specialProtected() != (s.actor.class.id == "ninja") {
		t.Fatal("wrong dash protection", s.actor.class.id)
	}
	checkDash := want == thrustRight && s.actor.class.id == "ninja" && target == "nak" && m == nil
	if checkDash {
		checkNakDamage(t, s, true)
	}
	counts := [6]int{}
	lastHits := [6]int{}
	if m == nil {
		lastHits[0] = d.practice.hits
	} else {
		lastHits = m.formation.hits
	}
	for range 180 {
		practiceFrame(s, padMotion{})
		slots := 1
		if m != nil {
			slots = len(m.enemies)
		}
		for i := range slots {
			victim := d
			hits := 0
			if m == nil {
				hits = d.practice.hits
			} else {
				victim = &m.enemies[i].encounter
				hits = m.formation.hits[i]
			}
			if hits != lastHits[i] {
				counts[i]++
				lastHits[i] = hits
				if victim.practiceHit.damage <= 0 || m != nil && m.enemies[i].friendly {
					t.Fatalf("%s %d hit %s slot %d: damage %d", s.actor.class.id, want, target, i, victim.practiceHit.damage)
				}
				if want != projection && (victim.lastBlade == nil || victim.lastBlade.move != want) {
					t.Fatal("advance outside its hit window", target, want, i)
				}
				if target == "nak" {
					stun := want == thrustRight && s.actor.class.id == "swordman"
					knock := !stun && (want == projection || victim.lastBlade.next == nil)
					if victim.knockedDown != knock || (victim.stunLeft > 0) != stun {
						t.Fatalf("%s %s vs Nak %d, contact %d: down=%t stun=%.3f", s.actor.class.id, strikeClip(want), i, counts[i], victim.knockedDown, victim.stunLeft)
					}
				}
			}
		}
		if d.playerWait <= 0 {
			break
		}
	}
	if checkDash {
		checkNakDamage(t, s, false)
		// The next exercise fires the secondary weapon. The unprotected
		// poison hit must finish its standing reaction before that input.
		if !d.inStandingHit() {
			t.Fatal("unprotected Nak hit did not start recoil")
		}
		frames := int(d.playerWait*60) + 2
		for range frames {
			practiceFrame(s, padMotion{})
		}
		if d.inStandingHit() {
			t.Fatal("Nak recoil outlasted its clip")
		}
	}
	maxHits := 1
	if want == thrust && s.actor.class.id == "blacksmith" {
		maxHits = 3
	}
	if want == thrustRight && s.actor.class.id == "ninja" {
		maxHits = 0
	}
	for _, n := range counts {
		if n > maxHits {
			t.Fatal("repeated advance contact", target, want, counts)
		}
	}
	center := 0
	if m != nil {
		center = 1
	}
	if target == "nak" {
		if counts[center] == 0 && maxHits != 0 {
			t.Fatal(s.actor.class.id, want, "missing frontal Nak contact", m != nil)
		}
		t.Logf("%s %s group=%t Nak hits %v", s.actor.class.id, strikeClip(want), m != nil, counts)
	}
	if d.techniqueLocked() {
		t.Fatal("stuck in advance", target)
	}
}

func checkNakDamage(t *testing.T, s *scene, protected bool) {
	t.Helper()
	d := &s.level.duel
	hp, armor := d.playerHP, d.playerArmor
	foe := encounter{enemyHP: 100, pos: s.pos, attackWindup: .01, danger: combatSample{boxes: s.playerBoxes()}}
	s.advanceFoe(&foe, d, .02, true)
	if (d.playerHP == hp && d.playerArmor == armor) != protected {
		t.Fatalf("Nak vs move %d: protected=%t hp %d→%d armor %d→%d", d.playerAttack, protected, hp, d.playerHP, armor, d.playerArmor)
	}
}

func checkPracticeShot(t *testing.T, s *scene, target string) {
	t.Helper()
	d := &s.level.duel
	enemy := d
	m := s.level.waves
	if m != nil {
		enemy = &m.enemies[1].encounter
	}
	// Shoot from outside the formation at its front rank. Shooting through
	// the rear rank would correctly hit a different Nak first.
	out := rl.Vector3Normalize(rl.Vector3{X: enemy.pos.X, Z: enemy.pos.Z})
	s.pos = rl.Vector3Add(enemy.pos, rl.Vector3Scale(out, 5))
	aimRouteCamera(s, rl.Vector3Subtract(enemy.bodyAim(), up))
	press := attackButton{pressed: true, held: true}
	hits := 0
	if m != nil {
		hits = m.formation.hits[1]
	} else {
		hits = d.practice.hits
	}
	practiceFrame(s, padMotion{primary: press})
	if s.shurikenEquipped() {
		if len(s.level.combatFX.shots) < 3 {
			t.Fatal("missing three stars", target)
		}
	} else {
		for range 42 {
			practiceFrame(s, padMotion{primary: attackButton{held: true}})
		}
		aimRouteCamera(s, rl.Vector3Subtract(enemy.bodyAim(), up))
		practiceFrame(s, padMotion{primary: attackButton{released: true}})
		for range 60 {
			practiceFrame(s, padMotion{})
		}
	}
	if m != nil {
		if m.formation.hits[0] != 0 {
			t.Fatal("projectile hit ally")
		}
		if target == "nak" && m.formation.hits[1] <= hits {
			t.Fatal("missed Nak in group", s.actor.class.id)
		}
	} else if target == "nak" && d.practice.hits <= hits {
		t.Fatal("missed Nak", s.actor.class.id)
	}
}

func checkNinjaSpecials(t *testing.T, s *scene) {
	t.Helper()
	s.pos, s.yaw = rl.Vector3{}, 0
	if err := s.startPracticeGroup("nak"); err != nil {
		t.Fatal(err)
	}
	s.actor.equip(1)
	for range 45 {
		practiceFrame(s, padMotion{secondary: attackButton{held: true}})
	}
	if got := practiceFrame(s, padMotion{secondary: attackButton{released: true}}); got != fallingStars {
		t.Fatal("missing charged jump", got)
	}
	peak := 0
	for range 100 {
		practiceFrame(s, padMotion{})
		peak = max(peak, len(s.level.combatFX.shots))
	}
	if peak != 9 {
		t.Fatal("normal charged projectiles", peak)
	}
	s.actor.equip(0)
	if err := s.actor.prepareChaos(s.shader); err != nil {
		t.Fatal(err)
	}
	s.level.setChaosTime(30)
	practiceFrame(s, padMotion{})
	for range 45 {
		practiceFrame(s, padMotion{secondary: attackButton{held: true}})
	}
	practiceFrame(s, padMotion{secondary: attackButton{released: true}})
	bursts := 0
	last := 0
	for range 110 {
		practiceFrame(s, padMotion{})
		n := len(s.level.combatFX.chaosTraces)
		if n > last {
			if n-last != 9 {
				t.Fatal("incorrect Chaos salvo size", n-last)
			}
			bursts++
		}
		last = n
	}
	if bursts != 2 {
		t.Fatal("Chaos salvos", bursts)
	}
	s.pos = rl.Vector3{}
	both := attackButton{held: true, pressed: true}
	if got := practiceFrame(s, padMotion{primary: both, secondary: both}); got != phoenix {
		t.Fatal("missing Phoenix", got)
	}
	if !s.level.duel.specialProtected() {
		t.Fatal("Phoenix windup is unprotected")
	}
	checkNakDamage(t, s, true)
	m := s.level.waves
	hits := m.formation.hits[1]
	for frame := range 150 {
		practiceFrame(s, padMotion{})
		d := &s.level.duel
		if frame == 80 {
			checkNakDamage(t, s, false)
		}
		if d.playerWait > 0 && d.playerWait < 1 && d.specialProtected() {
			t.Fatal("Phoenix recovery protected too long")
		}
	}
	if m.formation.hits[1]-hits < 2 {
		t.Fatal("missing consecutive Phoenix hits")
	}
	s.level.setChaosTime(0)
}
