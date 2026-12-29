package main

import (
	"slices"
	"testing"
)

func TestV292ModeSelection(t *testing.T) {
	withPracticeHeroes(t, []int{1}, func(t *testing.T, s *scene) {
		g := gallery{mode: modeOptions{targets: practiceTargets(), target: 2, latency: 2, arena: 2}}
		args := g.duelArgs("v292", "auto")
		if !slices.Equal(args, []string{"-duelo-pc", "-game", "v292", "-gpu", "auto", "-arena", "Castle", "-duelo-latencia", "100"}) {
			t.Fatal(args)
		}
		for _, lesson := range []int{practiceSingle, practiceDemo, practiceGroup, practiceFree} {
			g.mode.lesson = lesson
			if err := g.enterLesson(s); err != nil {
				t.Fatal(err)
			}
			if !s.level.practiceFloor || s.showHitboxes || !s.level.measures.hidden {
				t.Fatalf("lesson %d opened with the wrong overlay", lesson)
			}
			d := &s.level.duel
			pos, model := d.pos, d.model.Meshes
			old := s.classIndex()
			s.jumping = true
			if err := s.nextClass(); err != nil {
				t.Fatal(err)
			}
			if s.classIndex() == old || !s.jumping || s.showHitboxes || d.hero != s.actor.class || d.playerHP != d.hero.maxHealth() {
				t.Fatalf("lesson %d lost class, jump or settings", lesson)
			}
			s.jumping = false
			switch lesson {
			case practiceSingle, practiceDemo:
				if !d.active || d.practice == nil || d.practice.target.id != "panzer" || d.practice.demo != (lesson == practiceDemo) || d.pos != pos || d.model.Meshes != model {
					t.Fatal("F3 replaced the dummy or changed the control mode")
				}
				if err := s.togglePracticeTarget(); err != nil || d.active {
					t.Fatal("remove", err)
				}
				if err := s.togglePracticeTarget(); err != nil || d.practice == nil || d.practice.target.id != "panzer" || d.practice.demo != (lesson == practiceDemo) || s.showHitboxes {
					t.Fatal("restore", err)
				}
			case practiceGroup:
				if m := s.level.waves; m == nil || m.formation == nil || m.formation.target.id != "panzer" || len(m.enemies) != 6 || d.active {
					t.Fatal("missing formation")
				}
				if err := s.togglePracticeFormation(); err != nil || d.practice == nil || d.practice.demo || d.practice.target.id != "panzer" || s.level.waves != nil {
					t.Fatal("practice formation to single", err)
				}
				if err := s.togglePracticeFormation(); err != nil || s.level.waves == nil || len(s.level.waves.enemies) != 6 || s.level.waves.formation.target.id != "panzer" || d.active {
					t.Fatal("single to practice formation", err)
				}
			case practiceFree:
				if d.active || s.level.waves != nil || d.practice != nil {
					t.Fatal("dummy left on empty floor")
				}
			}
		}
		for _, activity := range []int{2, 1, 0} {
			g.mode.activity = activity
			if err := g.enterArena(s); err != nil {
				t.Fatal(err)
			}
			d := &s.level.duel
			if s.arenaIndex != g.mode.arena || s.level.practiceFloor || d.challenge != (activity == 2) || d.active != (activity != 0) || s.showHitboxes {
				t.Fatal("wrong arena activity", activity)
			}
		}
	})
}
