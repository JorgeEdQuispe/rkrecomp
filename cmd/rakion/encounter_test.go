package main

import (
	"os"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestV292PrimaryTechniques(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 models")
	}
	f, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for i := range classes {
		c := &classes[i]
		t.Run(c.id, func(t *testing.T) {
			parts, err := pack.ReadCostume(c.body())
			if err != nil {
				t.Fatal(err)
			}
			play, err := pack.NewPlayback(c.body(), parts)
			if err != nil {
				t.Fatal(err)
			}
			// Charged clips can now take real steps. Give the headless fixture
			// a walkable floor so those steps don't start a fall.
			floor := []float32{-20, 0, -20, 0, 0, 20, 20, 0, -20}
			mesh := rl.Mesh{VertexCount: 3, TriangleCount: 1, Vertices: &floor[0]}
			level := &geometry{collisionMeshes: []collisionMesh{{mesh: mesh, bounds: rl.GetMeshBoundingBox(mesh), transform: rl.MatrixIdentity()}}}
			s := scene{actor: &geometry{class: c, integratedWeapon: true, motion: &actorMotion{play: play}}, level: level, effects: &effectBank{}, mouseLook: true}
			d := &s.level.duel
			for _, frames := range []int{2, 10, 150} {
				s.effects.pending = nil
				for frame := range frames {
					if !s.techniqueInput(.02, false, frame == 0, true, false) || d.request != standing {
						t.Fatal("holding started an attack before release")
					}
				}
				if !s.techniqueInput(.02, false, false, false, true) || (d.request == chargedStrike) != (frames == 150) || d.chargeTime != 0 {
					t.Fatal("unexpected tap, cancellation or charged release", frames)
				}
				want := 0
				if frames >= 10 {
					want = 1
					if c.id != "mage" {
						want++
					}
				}
				cues := s.effects.pending
				if len(cues) != want || want > 0 && (cues[0].cue != "action/swing" || cues[0].source.anchor != playerWeapon) ||
					want == 2 && (cues[1].cue != "players/"+c.id+"/swing_draw_voice" || cues[1].source.anchor != playerHead) {
					t.Fatal("charge start sounds", frames, cues)
				}
			}
			*d = encounter{}
			d.playerWait, d.playerAttack = .2, meleeStrike
			if s.techniqueInput(.02, false, true, true, false) {
				t.Fatal("charge started during recovery")
			}
			if basic, alternate := s.weaponButtons(false, false, true); basic || alternate {
				t.Fatal("short R2 during recovery fed a combo or ranged shot")
			}
			*d = encounter{}
			if c.id == "blacksmith" {
				checkMaulClicks(t, &s)
			}
			maxLinks := map[string]int{"mage": 2, "battlebow": 2, "swordman": 3, "blacksmith": 2, "ninja": 4}[c.id]
			*d = encounter{}
			comboState := standing
			s.fight(.02, &comboState, false, true)
			for link := 1; link <= maxLinks; link++ {
				want := meleeStrike
				if link > 1 {
					want = comboTwo + movementState(link-2)
				}
				if d.playerAttack != want || !s.actor.motion.selectMovement(want) {
					t.Fatal(c.id, "missing combo link", link)
				}
				for d.playerWait > .3 {
					s.fight(.02, &comboState, false, false)
				}
				s.fight(.02, &comboState, false, true)
				for d.playerAttack == want && d.playerWait > 0 {
					s.fight(.02, &comboState, false, false)
				}
			}
			if d.playerAttack != meleeStrike {
				t.Fatal("combo did not restart")
			}
			for _, back := range []bool{false, true} {
				*d = encounter{}
				s.startRoll(back)
				if !d.rolling() || !s.actor.motion.selectMovement(d.playerAttack) {
					t.Fatal("missing roll", back)
				}
			}
			if c.id == "mage" {
				*d = encounter{}
				if s.advanceInput(.02, true, true, false) || !s.advanceInput(.1, true, true, false) {
					t.Fatal("projection input")
				}
				s.fight(.02, &comboState, false, false)
				if d.playerAttack != projection || !s.actor.motion.selectMovement(projection) {
					t.Fatal("projection without target")
				}
			}
			for _, tc := range []struct {
				move   movementState
				facing float32
				hp     int
			}{
				{frontGrip, 180, 55}, {backGrip, 0, 40}, {chargedStrike, 0, 35},
			} {
				s.pos, s.facing = rl.Vector3{}, 0
				*d = encounter{active: true, playerHP: 100, enemyHP: 100, pos: rl.NewVector3(0, 0, -1), facing: tc.facing}
				state := standing
				if tc.move == chargedStrike {
					s.techniqueInput(.02, false, true, true, false)
					s.techniqueInput(.02, false, false, false, true)
					if d.request != standing {
						t.Fatal("early release")
					}
					s.techniqueInput(.02, false, true, true, false)
					for range 150 {
						s.techniqueInput(.02, false, false, true, false)
					}
					s.techniqueInput(.02, false, false, false, true)
				} else {
					s.techniqueInput(.02, true, false, false, false)
				}
				s.attackTarget(d, d, .02, &state, false, false, true)
				if state != tc.move || d.enemyHP != 100 || !s.actor.motion.selectMovement(state) {
					t.Fatal("start", tc, state)
				}
				for range 200 {
					d.request = standing
					s.attackTarget(d, d, .02, &state, false, false, true)
					d.heldStep(.02)
				}
				expected := 100 - c.hitDamage(100-tc.hp, tc.move, d.foe())
				if c.id == "mage" && tc.move == chargedStrike {
					expected = 100
				}
				if d.enemyHP != expected || d.heldLeft > 0 || d.techniqueLocked() {
					t.Fatal("after recovery", tc, d.enemyHP)
				}
			}
			*d = encounter{}
			state := standing
			s.techniqueInput(.02, true, false, false, false)
			s.fight(.02, &state, false, false)
			if state != missedGrip || !s.actor.motion.selectMovement(state) {
				t.Fatal("no grip attempt in empty arena")
			}
			for d.playerWait > 0 {
				s.fight(.05, &state, false, false)
			}
			s.techniqueInput(.05, false, true, true, false)
			for range 60 {
				s.techniqueInput(.05, false, false, true, false)
			}
			s.techniqueInput(.05, false, false, false, true)
			s.fight(.05, &state, false, false)
			if state != chargedStrike || !s.actor.motion.selectMovement(state) {
				t.Fatal("no charged swing in empty arena")
			}
		})
	}
}

func TestGroundMovesAgainstAWave(t *testing.T) {
	for _, move := range []movementState{projection, chargedStrike} {
		m := &waveRun{target: 1, data: &rkassets.WaveStage{Limit: 30}}
		class := &classes[0]
		if move == chargedStrike {
			class = &classes[4]
		}
		s := scene{actor: &geometry{class: class, integratedWeapon: true}, level: &geometry{waves: m, collisionMeshes: []collisionMesh{}, duel: encounter{playerHP: 100, playerAttack: move, playerWait: .52, impactAt: .5}}}
		for _, pos := range []rl.Vector3{{Z: -2}, {Z: -1}, {X: 2.1}, {Z: -2}, {Z: -9}} {
			m.enemies = append(m.enemies, stageCreature{encounter: encounter{pos: pos, enemyHP: 100}, dummy: true})
		}
		m.enemies[3].friendly = true
		state := standing
		for range 8 {
			m.update(&s, .05, &state, false, false, false)
		}
		want := [5]int{47, 47, 100, 100, 100}
		if move == chargedStrike {
			want = [5]int{4, 4, 4, 100, 100}
		}
		for i, hp := range want {
			if m.enemies[i].enemyHP != hp {
				t.Fatalf("%v: enemy %d got %d want %d", move, i, m.enemies[i].enemyHP, hp)
			}
		}
		if s.level.combatFX.groundLeft <= 0 {
			t.Fatal("missing ground effect")
		}
	}
}

func TestWaveMeleeContactsWithoutSelection(t *testing.T) {
	m := &waveRun{target: 0, data: &rkassets.WaveStage{Limit: 30}}
	s := scene{actor: &geometry{class: &classes[0], integratedWeapon: true}, level: &geometry{waves: m}}
	s.level.duel.startVitals(s.actor.class)
	// The HUD references a distant Nak. Two others cross the staff in front;
	// a third stands behind the mage and an allied Nak stands beside the hit.
	for i, p := range []rl.Vector3{{Z: -6}, {X: -.5, Z: -1.5}, {X: .5, Z: -1.5}, {Z: 1.1}, {Z: -.8}} {
		m.enemies = append(m.enemies, stageCreature{encounter: encounter{enemyHP: 100, pos: p}, dummy: true, friendly: i == 4})
	}
	state := standing
	m.update(&s, .05, &state, false, true, false)
	for range 5 {
		m.update(&s, .05, &state, false, false, false)
	}
	if m.enemies[1].enemyHP != 100 {
		t.Fatal("hit registered before contact")
	}
	for range 18 {
		m.update(&s, .05, &state, false, false, false)
	}
	damage := s.actor.class.hitDamage(35, meleeStrike, m.enemies[1].foe())
	for i, want := range []int{100, 100 - damage, 100 - damage, 100, 100} {
		if got := m.enemies[i].enemyHP; got != want {
			t.Fatalf("Nak %d HP = %d; want %d", i, got, want)
		}
	}
}

func TestWaveProjectileHitsFirstBody(t *testing.T) {
	m := &waveRun{target: 0, data: &rkassets.WaveStage{Limit: 30}}
	s := scene{actor: &geometry{class: &classes[3], integratedWeapon: true, weaponSlot: 1}, level: &geometry{waves: m}}
	s.level.duel.startVitals(s.actor.class)
	for _, p := range []rl.Vector3{{X: 3, Z: -4}, {Z: -10}, {Z: -5}} {
		m.enemies = append(m.enemies, stageCreature{encounter: encounter{enemyHP: 100, pos: p}, dummy: true})
	}
	state := standing
	s.level.duel.bowHeld = bowDrawTime
	m.update(&s, .05, &state, true, false, false)
	for range 4 {
		m.update(&s, .05, &state, false, false, false)
	}
	for i, want := range []int{100, 100, 100 - s.actor.class.hitDamage(45, attacking, m.enemies[2].foe())} {
		if got := m.enemies[i].enemyHP; got != want {
			t.Fatalf("arrow hit wrong Nak: index %d HP = %d, want %d", i, got, want)
		}
	}
}

func TestThrownWeaponInputs(t *testing.T) {
	for _, index := range []int{1, 2, 3, 4} {
		s := scene{actor: &geometry{class: &classes[index], weaponSlot: 1, integratedWeapon: true}, level: &geometry{collisionMeshes: []collisionMesh{}}}
		d := &s.level.duel
		immediate := classes[index].id == "ninja"
		if s.primaryAttack(true, false) != immediate || d.bowDrawn == immediate {
			t.Fatal(classes[index].id, "press")
		}
		if s.primaryAttack(false, true) == immediate || d.bowDrawn {
			t.Fatal(classes[index].id, "release")
		}
		if immediate {
			for _, moving := range []bool{false, true} {
				*d = encounter{}
				state := striding
				s.jumping = !moving
				s.fight(.016, &state, true, false)
				if moving && state != runningThrow || !moving && state != airThrow {
					t.Fatal("incorrect shuriken animation", state)
				}
			}
		}
	}
}

// Drive press and release separately: holding the button is still one
// attack, and a quick second press must survive the first swing's windup.
func checkMaulClicks(t *testing.T, s *scene) {
	t.Helper()
	d := &s.level.duel
	for _, secondClick := range []int{-1, 5, 46} {
		*d = encounter{}
		target := encounter{enemyHP: 100, pos: rl.NewVector3(0, 0, -1)}
		hits, followUps := 0, 0
		firstFrameOfSecond := -1
		prev := standing
		for frame := range 180 {
			click := s.primaryAttack(frame == 0 || frame == secondClick, frame == 3 || secondClick >= 0 && frame == secondClick+2)
			before := target.enemyHP
			state := standing
			s.attackTarget(d, &target, 1./60, &state, click, false, true)
			if prev != state && state == comboTwo {
				firstFrameOfSecond = frame
				followUps++
				if prev != meleeStrike {
					t.Fatal("maul returned to idle before follow-up")
				}
			}
			if target.enemyHP < before {
				hits++
			}
			prev = state
		}
		if secondClick < 0 {
			if hits != 1 || followUps != 0 {
				t.Fatal("one click did not produce exactly one strike", hits, followUps)
			}
		} else if followUps != 1 || hits != 2 || firstFrameOfSecond < 46 || firstFrameOfSecond > 49 {
			t.Fatal("missed the hand-off before recovery", secondClick, firstFrameOfSecond, hits, followUps)
		}
	}
}

func TestV292ActionSounds(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 sound pack")
	}
	f, pack, err := openPack(filepath.Join(dir, "SoundsSV.xfs"))
	if os.IsNotExist(err) {
		t.Skip("optional sound pack missing")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cues := []string{"action/swing", "action/rollfront", "action/rollback", "action/spinejut", "action/hit_ground", "action/hit_guard01", "action/hit02", "action/walkl", "action/walkr", "players/ninja/hold_front", "players/ninja/hold_back", "players/battlebow/range_draw", "players/battlebow/chaos/shootarrow_chaos", "players/mage/stab"}
	for _, c := range classes {
		base := "players/" + c.id + "/"
		for _, cue := range []string{"swing_1", "swing_2", "swing_jumping", "swing_shoot", shotSounds[c.id]} {
			cues = append(cues, base+cue)
		}
		if c.id != "mage" {
			cues = append(cues, base+"swing_draw_voice")
		}
		if c.id == "swordman" || c.id == "ninja" {
			cues = append(cues, base+"swing_3")
		}
	}
	cues = append(cues, "players/ninja/swing_4")
	cues = append(cues, "players/blacksmith/swing_1_voice", "players/blacksmith/swing_2_voice")
	cues = append(cues, "players/blacksmith/swing_maul_cutdown")
	for _, cue := range cues {
		data, err := pack.ReadFile("soundssv/" + cue + ".wav")
		if err != nil {
			t.Fatal(cue, err)
		}
		w := rl.LoadWaveFromMemory(".wav", data, int32(len(data)))
		if !rl.IsWaveValid(w) {
			t.Fatal("invalid sound", cue)
		}
		rl.UnloadWave(w)
	}
}

func TestFreeAttacks(t *testing.T) {
	for i := range classes {
		s := scene{actor: &geometry{class: &classes[i], integratedWeapon: true}, level: &geometry{collisionMeshes: []collisionMesh{}}}
		state := standing
		d := &s.level.duel
		want := meleeStrike
		if s.actor.gear().ranged {
			want = attacking
		}
		s.fight(.05, &state, true, false)
		if state != want || d.playerWait == 0 {
			t.Fatal(classes[i].id, "empty arena", state)
		}
		d.active, d.playerHP, d.enemyHP = true, 100, 100
		d.pos = rl.NewVector3(0, 0, -50)
		d.stationary = true
		for range 21 {
			s.fight(.05, &state, false, false)
		}
		s.fight(.05, &state, true, false)
		if state != want || d.enemyHP != 100 {
			t.Fatal(classes[i].id, "out of range", d.enemyHP)
		}
		m := &waveRun{target: -1, data: &rkassets.WaveStage{Limit: 30}}
		s.level.waves = m
		*d = encounter{playerHP: 100}
		state = standing
		m.update(&s, .05, &state, true, false, false)
		if state != want || d.playerWait == 0 || m.kills != 0 {
			t.Fatal(classes[i].id, "empty wave", state)
		}
	}
}

func TestBowRelease(t *testing.T) {
	s := scene{
		actor: &geometry{class: &classes[3], weaponSlot: 1, integratedWeapon: true},
		level: &geometry{collisionMeshes: []collisionMesh{}},
	}
	player := &s.level.duel
	player.playerHP = 100
	target := encounter{enemyHP: 100, pos: rl.NewVector3(20, 0, 0)}
	state := standing
	s.level.duel = encounter{}
	s.primaryAttack(true, false)
	s.fight(.05, &state, s.primaryAttack(false, true), false)
	if state != attacking || player.bowDrawn {
		t.Fatal("bow did not fire in an empty arena")
	}
	player.playerWait = 0
	if s.primaryAttack(false, true) || s.primaryAttack(true, false) || s.primaryAttack(false, false) || !player.bowDrawn {
		t.Fatal("the bow should wait for the release of a drawn arrow")
	}
	s.attackTarget(player, &target, .05, &state, s.primaryAttack(false, true), false, false)
	if player.bowDrawn || target.enemyHP != 100 || len(s.level.combatFX.ballistics) != 2 {
		t.Fatal("release must launch an independent arrow without instant damage")
	}
	player.playerWait = 0
	s.primaryAttack(true, false)
	s.guarding = true
	if s.primaryAttack(false, true) || player.bowDrawn {
		t.Fatal("guard should cancel the drawn arrow")
	}
}

func TestStaffStrikeAtContact(t *testing.T) {
	for _, hit := range []bool{false, true} {
		d := encounter{enemyHP: 100, playerAttack: meleeStrike, playerWait: 1}
		s := scene{actor: &geometry{}}
		state := standing
		for range 10 {
			s.attackTarget(&d, &d, .02, &state, false, false, !hit)
		}
		if d.enemyHP != 100 {
			t.Fatal("damage before contact")
		}
		for range 10 {
			s.attackTarget(&d, &d, .02, &state, false, false, hit)
		}
		for range 50 {
			s.attackTarget(&d, &d, .02, &state, false, false, true)
		}
		want := 100
		if hit {
			want = 65
		}
		if d.enemyHP != want {
			t.Fatalf("hit=%t hp=%d want=%d", hit, d.enemyHP, want)
		}
	}
}
