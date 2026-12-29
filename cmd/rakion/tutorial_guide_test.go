package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"os"
	"testing"
)

func TestLessonRecordings(t *testing.T) {
	for _, bad := range [][]routeFrame{nil, {{walk: rl.Vector3{X: 1, Z: 1}}}, {{buttons: 512}}, {{buttons: lessonZoomIn | lessonZoomOut}}, {{yaw: math.NaN()}}, {{buttons: lessonSummon}, {buttons: lessonSummon}}} {
		if _, err := decodeControls(testTracks(bad), 1, true); err == nil {
			t.Fatal("invalid lesson accepted", bad)
		}
	}
	for _, name := range []string{"mage", "swordman", "blacksmith", "ninja", "archer", "stage", "stage-swordman", "stage-blacksmith", "stage-ninja", "stage-battlebow"} {
		tracks, err := loadTracks("lesson-"+name, 1, true)
		if err != nil || len(tracks) != 1 || len(tracks[0]) < routeHz {
			t.Fatal(name, err)
		}
	}
}

func TestV292LessonGuides(t *testing.T) {
	var src scene
	initCageScene(t, &src)
	src.controls = modern
	for i, c := range classes {
		src.smc = c.body()
		if err := src.load(src.actor.actorPack, false); err != nil {
			t.Fatal(err)
		}
		hero, base, origin := src.actor, src.level, src.pos
		for _, temple := range []bool{false, true} {
			r, err := newLessonGuide(&src, temple)
			if err != nil {
				t.Fatal(c.id, err)
			}
			if r.world.actor.class.id != c.id || r.world.actor.weaponSlot != 0 || r.world.level == base || r.world.actor == hero || r.world.progressDir != "" {
				t.Fatal("wrong hero, equipment or world", c.id, temple)
			}
			seek := func() {
				t.Helper()
				for r.next < r.seek && r.fail == "" {
					r.tick(&src, 0)
				}
				if r.fail != "" {
					t.Fatal(c.id, temple, r.next, r.fail)
				}
			}
			for steps := 0; !r.finished(); steps++ {
				prev := r.next
				r.seekExercise(&src, 1)
				seek()
				if r.next <= prev || !r.paused || r.caption() == "" || steps > 24 {
					t.Fatal("step did not advance", steps, prev, r.next)
				}
			}
			m := r.world.level.waves
			if !m.tutorial.won || len(m.tutorial.completed) != m.tutorial.total || m.kills != map[bool]int{true: 12, false: 11}[temple] || len(r.lesson.marks) < 6 {
				t.Fatal(c.id, temple, r.lesson.marks, m.kills)
			}
			t.Logf("%s temple=%v, %d objectives, %d stops, %.2f s", c.id, temple, m.tutorial.total, len(r.lesson.marks), m.elapsed)
			if i == 0 && !temple {
				r.seekExercise(&src, -1)
				seek()
				if r.finished() || r.next == 0 {
					t.Fatal("last step unreachable")
				}
				b := r.world
				pos, at := b.pos, r.next
				r.takeControl(&src)
				if !r.manual || b.controls != modern {
					t.Fatal("manual control failed")
				}
				for range 8 {
					b.stepPlayer(.05, rl.Vector3{X: 1}, padMotion{}, nil, false, false)
				}
				r.jumpTo(&src, at)
				seek()
				if r.manual || r.world.pos != pos || r.world == b || r.next != at {
					t.Fatal("failed to restore the recorded step")
				}
			}
			r.close()
			if src.actor != hero || src.level != base || src.pos != origin || src.controls != modern {
				t.Fatal("contaminated host")
			}
		}
	}
	if files, err := os.ReadDir(src.progressDir); err != nil || len(files) > 0 {
		t.Fatal("guide wrote rewards", files, err)
	}
}
