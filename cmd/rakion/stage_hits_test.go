package main

import (
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Use the real mine and its first wave. The creature under the weapon
// is deliberately not the one whose vitals the stage HUD is inspecting.
func TestV292MineBasicHit(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		if err := s.enterStage(40); err != nil {
			t.Fatal(err)
		}
		m := s.level.waves
		for frame := 0; frame < 420; frame++ {
			practiceFrame(s, padMotion{})
			for i := range m.enemies {
				a := &m.enemies[i]
				for j := 0; j < i; j++ {
					b := &m.enemies[j]
					if a.enemyHP > 0 && b.enemyHP > 0 && a.movementBody().overlaps(b.movementBody()) {
						t.Fatalf("frame %d: %s at %v and %s at %v overlap", frame, a.name, a.pos, b.name, b.pos)
					}
				}
			}
		}
		other := slices.IndexFunc(m.enemies, func(c stageCreature) bool { return c.class == "blazer" && !c.friendly })
		victim := slices.IndexFunc(m.enemies, func(c stageCreature) bool { return c.class == "panzer" && !c.friendly })
		if victim < 0 || other < 0 {
			t.Fatalf("missing first wave: %+v", m.pending)
		}
		e := &m.enemies[victim]
		pos := e.pos
		pos.Z += s.heroBody().radius + e.foe().radius + .03
		if floor := s.level.hit(rl.Vector3Add(pos, up), down); floor.Hit {
			pos.Y = floor.Point.Y
		}
		s.land(pos)
		s.actor.equip(0)
		s.yaw, s.facing, s.stepOffset = 0, 0, 0
		s.actor.motion.hasPoseYaw = false
		m.target = other
		selectedHP, hp := m.enemies[other].enemyHP, e.enemyHP
		want := min(hp, s.actor.class.hitDamage(35, meleeStrike, e.foe()))
		for frame := range 60 {
			practiceFrame(s, padMotion{primary: attackButton{pressed: frame == 0, held: frame == 0}})
			if e.enemyHP == hp {
				continue
			}
			if hp-e.enemyHP != want || e.practiceHit.damage != want || e.knockedDown || e.enemyHP > 0 && !strings.Contains(e.clip, "Struck_") {
				t.Fatalf("%s frame %d: HP %d→%d, label=%d clip=%s down=%t", s.actor.class.id, frame, hp, e.enemyHP, e.practiceHit.damage, e.clip, e.knockedDown)
			}
			if m.target != other || m.enemies[other].enemyHP != selectedHP {
				t.Fatal("hitting Panzer changed the selected Blazer")
			}
			if h := s.level.hitChain; h.Hits < 1 || h.Damage < int32(want) {
				t.Fatalf("HUD missed the hit on the unselected Panzer: %+v", h)
			}
			t.Logf("%s frame=%d Panzer=%d→%d pose=%s Blazer=%d", s.actor.class.id, frame, hp, e.enemyHP, e.clip, selectedHP)
			return
		}
		t.Fatalf("%s missed Panzer at %v from %v, pose=%s", s.actor.class.id, e.pos, s.pos, e.clip)
	})
}

// Run the wave damage and rendering clocks without the practice HP refill.
// An unselected central victim, an ally and an inspected but distant enemy
// share the same model. A first click must change only contacted hostiles.
func TestV292StandingWaveHits(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		for _, target := range practiceTargets() {
			s.land(rl.Vector3{})
			s.yaw, s.facing, s.stepOffset = 0, 0, 0
			s.actor.equip(0)
			s.actor.motion.hasPoseYaw = false
			if err := s.startPracticeGroup(target.id); err != nil {
				t.Fatal(err)
			}
			m := s.level.waves
			formation := m.formation
			m.formation = nil
			m.data.Limit = 60
			m.enemies[0].friendly = true
			m.enemies[5].pos.Z = 15
			m.target = 5
			e := &m.enemies[1]
			hp := e.enemyHP
			want := s.actor.class.hitDamage(35, meleeStrike, e.foe())
			seen, animated := false, false
			for frame := range 115 {
				practiceFrame(s, padMotion{primary: attackButton{pressed: frame == 0, held: frame == 0}})
				if !seen && e.enemyHP < hp {
					if !strings.Contains(e.clip, "Struck_") || e.practiceHit.damage != want || e.knockedDown || e.stunLeft > 0 {
						t.Fatalf("%s vs %s: %d damage clip=%s", s.actor.class.id, target.id, e.practiceHit.damage, e.clip)
					}
					seen = true
				}
				if strings.Contains(e.bodyClip, "Struck_") && e.bodyTime > 0 {
					animated = true
				}
			}
			if !seen || !animated || e.enemyHP != hp-want || e.practiceHit.left > 0 || m.target != 5 || m.enemies[0].enemyHP != hp || m.enemies[5].enemyHP != hp {
				t.Fatalf("%s vs %s: HP %d→%d, reaction=%t, selection=%d", s.actor.class.id, target.id, hp, e.enemyHP, animated, m.target)
			}
			for frame := range 60 {
				practiceFrame(s, padMotion{primary: attackButton{pressed: frame == 0, held: frame == 0}})
			}
			if e.enemyHP != max(0, hp-2*want) || m.enemies[5].enemyHP != hp {
				t.Fatalf("%s vs %s: second hit left %d HP on victim, %d on selection", s.actor.class.id, target.id, e.enemyHP, m.enemies[5].enemyHP)
			}
			m.formation = formation
		}
	})
}

func TestV292EnemySpacing(t *testing.T) {
	withPracticeHeroes(t, []int{0}, func(t *testing.T, s *scene) {
		if err := s.startPracticeGroup("panzer"); err != nil {
			t.Fatal(err)
		}
		m := s.level.waves
		m.enemies = nil
		m.data.ID = 40
		marker := rkassets.StageSpawn{Class: "panzer", Position: [3]float32{0, 0, -3}}
		m.spawn(s.level, []rkassets.StageSpawn{marker, marker})
		a, b := &m.enemies[0], &m.enemies[1]
		if a.movementBody().overlaps(b.movementBody()) {
			t.Fatal("coincident reinforcements")
		}
		// The rear Panzer tries to follow the same line as the first.
		b.pos.Z, a.pos.Z = -6, -5
		b.pos.X, a.pos.X = 0, 0
		a.stationary = true
		for range 180 {
			s.advanceFoe(&b.encounter, &s.level.duel, 1./60, true)
			if a.movementBody().overlaps(b.movementBody()) {
				t.Fatal("overlapping pursuers", a.pos, b.pos)
			}
		}
		if b.pos.Z <= a.pos.Z {
			t.Fatal("rear Panzer never went around the front one", b.pos)
		}
		a.pos = rl.Vector3{Z: -1}
		b.pos = rl.Vector3{Z: -2}
		delta := rl.Vector3{Z: 1}
		if b.stepLimit(s, delta) >= 1 {
			t.Fatal("passed through live Panzer")
		}
		a.enemyHP = 0
		if b.stepLimit(s, delta) != 1 {
			t.Fatal("corpse blocked pursuit")
		}
		a.enemyHP = 10
		a.pos.Y += 5
		if b.stepLimit(s, delta) != 1 {
			t.Fatal("separate floors blocked pursuit")
		}
	})
}

// Press just before the spear connects, then alternate press/release on
// every frame while walking away. Exercise the wave loop and its real AI.
func TestV292MineHitDuringSwing(t *testing.T) {
	withPracticeHeroes(t, []int{2}, func(t *testing.T, s *scene) {
		if err := s.enterStage(40); err != nil {
			t.Fatal(err)
		}
		m := s.level.waves
		for range 420 {
			practiceFrame(s, padMotion{})
		}
		index := slices.IndexFunc(m.enemies, func(c stageCreature) bool { return c.class == "panzer" && !c.friendly })
		if index < 0 {
			t.Fatal("no Panzer in the mine")
		}
		e := &m.enemies[index]
		pos := e.pos
		pos.Z += e.foe().reach * .85
		if floor := s.level.hit(rl.Vector3Add(pos, up), down); floor.Hit {
			pos.Y = floor.Point.Y
		}
		s.land(pos)
		s.yaw, s.facing = 0, 0
		d := &s.level.duel
		hp, enemyHP := d.playerHP, e.enemyHP
		started := false
		for frame := 0; frame < 180 && d.playerHP == hp; frame++ {
			press := !started && e.attackWindup > .018 && e.attackWindup < .05
			practiceFrame(s, padMotion{primary: attackButton{pressed: press, held: press}})
			if press {
				started = d.playerAttack == meleeStrike
			}
		}
		if !started || !d.inStandingHit() || d.playerHP != hp-2 || d.blade != nil {
			t.Fatalf("Panzer contact: swing=%t, HP %d→%d, action=%v, Panzer HP=%d pose=%s position %v vs %v", started, hp, d.playerHP, d.playerAttack, e.enemyHP, e.clip, e.pos, s.pos)
		}
		length := s.actor.motion.play.ClipTime(s.actor.motion.play.Name())
		start := s.pos
		for frame := 0; d.inStandingHit(); frame++ {
			if frame > 120 {
				t.Fatal("never recovered")
			}
			click := frame%2 == 0
			s.movePlayer(rl.Vector3{Z: 1}, 1./60, travelSpeed, false)
			practiceFrame(s, padMotion{primary: attackButton{pressed: click, held: click, released: !click}})
			if d.playerAttack != struckStanding || e.enemyHP != enemyHP || d.comboQueued || d.playerHP != hp-2 {
				t.Fatalf("frame %d: attack escaped recoil or additional contact", frame)
			}
		}
		if floorDistance(start, s.pos) < .1 {
			t.Fatal("retreat did not move the player")
		}
		practiceFrame(s, padMotion{primary: attackButton{pressed: true, held: true}})
		if d.playerAttack != meleeStrike || d.playerWait <= 0 {
			t.Fatal("could not attack after recoil")
		}
		t.Logf("Panzer: %d→%d HP, reaction %.3fs, retreat %.2fm", hp, d.playerHP, length, floorDistance(start, s.pos))
	})
}
