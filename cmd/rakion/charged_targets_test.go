package main

import (
	"math"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Exercise the same R2 edges, v292 poses and target health accounting as
// manual practice. Count actual hits, not animation flags or swing sounds.
func TestV292ChargedTargets(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		for _, target := range practiceTargets() {
			if err := s.startPracticeTarget(&target); err != nil {
				t.Fatal(target.id, err)
			}
			d := &s.level.duel
			origin, near, yaw := s.pos, d.pos, s.yaw
			for _, trial := range []string{"corta", "incompleta", "frente", "espaldas", "lejos", "guardia"} {
				if trial == "guardia" && target.id != "blacksmith" {
					continue
				}
				s.pos, d.pos, s.yaw = origin, near, yaw
				d.bodyClip = ""
				d.knockedDown, d.reactionClip = false, ""
				switch trial {
				case "espaldas":
					s.yaw += math.Pi // hero faces away; target stays in place
				case "lejos":
					dir := rl.Vector3Normalize(rl.Vector3Subtract(near, s.pos))
					d.pos = rl.Vector3Add(near, rl.Vector3Scale(dir, 16))
				case "guardia":
					d.bodyClip = "Guard"
					if !d.guardsFrom(s.pos) {
						t.Fatal("guard must face the attacker")
					}
				}
				d.motion.play.Select(d.idleClip())
				d.motion.time = 0
				d.motion.sample(d.model)
				checkChargedRelease(t, s, target.id, trial)
			}
			s.pos, s.yaw = origin, yaw
		}
		checkChargedGroup(t, s)
	})
}

// All four actors share the same real v292 skeleton but have independent
// health and poses. Select the distant one so selection cannot grant a hit.
func checkChargedGroup(t *testing.T, s *scene) {
	t.Helper()
	const dt = float32(1. / 60)
	d := &s.level.duel
	m := &waveRun{data: &rkassets.WaveStage{Limit: 30}, target: 0}
	s.level.waves = m
	defer func() { s.level.waves = nil }()
	for i, offset := range []rl.Vector3{{Z: -16}, {X: -.36, Z: -.9}, {X: .36, Z: -.9}, {Z: -.75}} {
		e := encounter{pos: rl.Vector3Add(s.pos, offset), facing: 180, stageFoe: d.stageFoe, model: d.model, motion: d.motion, enemyHP: 500}
		m.enemies = append(m.enemies, stageCreature{encounter: e, dummy: true, friendly: i == 3, clip: d.idleClip()})
	}
	s.yaw, s.facing = 0, 0
	p := s.actor.motion.play
	held := int((chargeHoldDelay+p.ClipTime("Swing_Draw"))/dt) + 3
	frames := held + int(p.ClipTime("Swing_Shoot")/(s.actor.class.meleeRate()*dt)) + 5
	for frame := range frames {
		state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
		click, alt := s.combatInput(dt, padMotion{secondary: attackButton{pressed: frame == 0, held: frame < held, released: frame == held}})
		m.update(s, dt, &state, click, alt, false)
		if d.chargeTime >= chargeHoldDelay {
			state = drawingStrike
		}
		s.updatePlayerPose(s.actor, state, rl.Vector3{}, dt, 1)
	}
	damage := make([]int, len(m.enemies))
	for i, e := range m.enemies {
		damage[i] = 500 - e.enemyHP
	}
	if damage[0] != 0 || damage[3] != 0 || d.playerWait > 0 {
		t.Fatal("group: distant target or ally damaged, or recovery unfinished", damage)
	}
	if s.actor.class.id != "mage" && (damage[1] <= 0 || damage[2] <= 0) {
		t.Fatal("group: charged attack missed a nearby hostile", damage)
	}
	t.Logf("R2 grupo %s: daño [seleccionado lejos, izquierda, derecha, aliado]=%v", s.actor.class.id, damage)
}

func checkChargedRelease(t *testing.T, s *scene, target, trial string) {
	t.Helper()
	const dt = float32(1. / 60)
	d, actor := &s.level.duel, s.actor
	p := actor.motion.play
	held := int((chargeHoldDelay+p.ClipTime("Swing_Draw"))/dt) + 3
	if trial == "corta" {
		held = 3
	} else if trial == "incompleta" {
		held = int((chargeHoldDelay + p.ClipTime("Swing_Draw")/2) / dt)
	}
	finish := held + int(p.ClipTime("Swing_Shoot")/(actor.class.meleeRate()*dt)) + 5
	var impacts []int
	var cuts []int
	startHits := d.practice.hits
	var release, reacted, down, ground bool
	windows := p.ClipFlagWindows("Swing_Shoot", "HIT_Flag")
	for frame := 0; frame <= finish; frame++ {
		s.effects.pending = s.effects.pending[:0]
		before := d.practice.hits
		state := s.movePlayer(rl.Vector3{}, dt, travelSpeed, false)
		button := attackButton{pressed: frame == 0, held: frame < held, released: frame == held}
		click, alt := s.combatInput(dt, padMotion{secondary: button})
		var impactBody []contactBox
		if s.groundSkill(chargedStrike) && d.playerAttack == chargedStrike && d.playerWait > d.impactAt && d.playerWait-dt <= d.impactAt {
			impactBody = slices.Clone(d.bodyBoxes())
		}
		s.fight(dt, &state, click, alt)
		if d.chargeTime >= chargeHoldDelay {
			state = drawingStrike
		}
		rate := float32(1)
		if meleeTimed(state) {
			rate = actor.class.meleeRate()
		}
		s.updatePlayerPose(actor, state, rl.Vector3{}, dt, rate)
		if frame == held {
			release = state == chargedStrike && p.Name() == "Swing_Shoot"
		}
		hit := d.practice.hits > before
		if len(impactBody) > 0 {
			// Turning away can carry the maul beyond a flying target. Measure
			// from the actual floor impact, using the target's pre-hit pose.
			wave := combatSample{origin: s.level.combatFX.ground, reach: 3.5}
			if want := wave.touches(impactBody); hit != want {
				t.Errorf("%s/%s: hammer impact at %v: hit=%v, overlap=%v", target, trial, wave.origin, hit, want)
			}
		}
		hasCue := func(name string) bool {
			return slices.ContainsFunc(s.effects.pending, func(e soundEvent) bool { return e.cue == name })
		}
		ground = ground || hasCue("action/hit_ground")
		if target == "nak" {
			s.sampleSwingTrail(actor, state, dt)
			wantFire := state == drawingStrike
			if state == chargedStrike {
				wantFire = d.playerWait > d.impactAt
				if s.groundSkill(state) {
					wantFire = !ground
				} else if len(windows) > 0 {
					elapsed := p.ClipTime("Swing_Shoot") - d.playerWait*rate
					wantFire = elapsed < windows[len(windows)-1][1]
				}
			}
			if s.weaponBurning() != wantFire {
				t.Fatalf("%s/%s: fire=%t, expected %t at frame %d", actor.class.id, trial, s.weaponBurning(), wantFire, frame)
			}
		}
		if hasCue("action/hit02") != hit {
			t.Errorf("%s/%s: impact sound without matching damage", target, trial)
		}
		if hit {
			if frame <= held || d.practice.lastDamage <= 0 {
				t.Errorf("%s/%s: premature or empty hit at frame %d", target, trial, frame)
			}
			impacts = append(impacts, d.practice.lastDamage)
			if w := d.lastBlade; w != nil && w.move == chargedStrike {
				if len(cuts) > 0 && cuts[len(cuts)-1] >= w.cut {
					t.Fatalf("%s/%s: duplicate or out-of-order charged cut %d after %v", target, trial, w.cut, cuts)
				}
				cuts = append(cuts, w.cut)
				if w.cuts == 3 && d.knockedDown != (w.cut == 3) {
					t.Errorf("%s/%s: charged cut %d knockdown=%t pose=%s", target, trial, w.cut, d.knockedDown, d.reactionClip)
				}
			}
			reacted = reacted || d.reactionClip != ""
			down = down || d.knockedDown
			if d.reactionClip == "" || d.practiceHit.damage != d.practice.lastDamage || d.practiceHit.left <= 0 {
				t.Errorf("%s/%s: charged damage without visible feedback", target, trial)
			}
		}
	}
	full := trial != "corta" && trial != "incompleta"
	if actor.class.id == "mage" && len(impacts) > 0 {
		t.Fatal("Bendición causó daño", target, trial, impacts)
	}
	if trial == "frente" && (actor.class.id == "swordman" || actor.class.id == "battlebow" || actor.class.id == "ninja") {
		if !slices.Equal(cuts, []int{1, 2, 3}) || !down {
			t.Errorf("%s/%s: frontal charge cuts=%v knockdown=%t", actor.class.id, target, cuts, down)
		}
		total := 0
		for _, damage := range impacts {
			total += damage
		}
		if total != actor.class.hitDamage(65, chargedStrike, d.foe()) {
			t.Errorf("%s/%s: incorrect full-charge damage %v", actor.class.id, target, impacts)
		}
	}
	if release != full || d.chargeTime != 0 || d.playerWait != 0 || d.practice.hits-startHits != len(impacts) {
		t.Errorf("%s/%s: release=%v recovery=%.3f hits=%v", target, trial, release, d.playerWait, impacts)
	}
	if (!full || trial == "lejos") && len(impacts) != 0 {
		t.Errorf("%s/%s: unexpected damage %v", target, trial, impacts)
	}
	// Positive controls: the radial hammer strike reaches every frontal target;
	// each offensive charge reaches the guarding blacksmith from the front.
	if (trial == "frente" && s.groundSkill(chargedStrike) || trial == "guardia" && actor.class.id != "mage") && len(impacts) == 0 {
		t.Errorf("%s/%s: no damage from a verified contact", target, trial)
	}
	if ground != (full && s.groundSkill(chargedStrike)) {
		t.Errorf("%s/%s: unexpected ground effect sound %v", target, trial, ground)
	}
	t.Logf("R2 %s %s %s: contador=%d→%d cortes=%v impactos=%d daño=%v reacción=%v derribo=%v", actor.class.id, target, trial, startHits, d.practice.hits, cuts, len(impacts), impacts, reacted, down)
}
