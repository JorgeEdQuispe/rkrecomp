package main

import (
	"math"
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292TutorialReplays(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	for i, lesson := range []string{"mage", "swordman", "ninja", "archer", "blacksmith", "stage"} {
		s.smc = classes[i%len(classes)].body()
		if err := s.load(s.actor.actorPack, false); err != nil {
			t.Fatal(err)
		}
		g := gallery{}
		g.mode.lesson = practiceTutorial
		want := 11
		if lesson == "stage" {
			g.mode.lesson = practiceTemple
			want = 12
		}
		if err := g.enterLesson(&s); err != nil {
			t.Fatal(err)
		}
		s.mouseLook, s.controls = true, classic
		m := s.level.waves
		if m.data.Tutorial != lesson || s.actor.weaponSlot != 0 {
			t.Fatal("lesson load", lesson)
		}
		if msg, err := m.summon(&s, 1); err != nil || msg == "" || m.activeCell(1) != nil {
			t.Fatal("premature Taurus", err)
		}
		for _, device := range []int{0, 1, 2} {
			_, rows := s.pauseControls(device)
			loan := false
			for _, row := range rows {
				loan = loan || row.action == "Invocar a Taurus"
			}
			if loan != (lesson != "stage") {
				t.Fatalf("wrong summon prompt for %s on device %d", lesson, device)
			}
		}
		replayLesson(t, &s, lesson)
		l := m.tutorial
		if !m.finished || !l.won || m.kills != want || len(l.completed) != l.total || m.reward.Class != "" || l.summoned != (lesson != "stage") {
			key, _ := m.currentExercise()
			t.Fatalf("%s at %.2fs, %s, %d/%d checks and %d kills", lesson, m.elapsed, key, len(l.completed), l.total, m.kills)
		}
		if r := s.stageReport(); r == nil || r.tutorial != m || r.saved {
			t.Fatal("tutorial report", lesson)
		}
		t.Logf("%s, %d/%d objectives, %d defeats, %d HP, %.2fs", lesson, len(l.completed), l.total, m.kills, s.level.duel.playerHP, m.elapsed)
	}
	if files, err := os.ReadDir(s.progressDir); err != nil || len(files) > 0 {
		t.Fatal("tutorial changed campaign files", files, err)
	}
}

func replayLesson(t *testing.T, s *scene, name string) {
	t.Helper()
	tracks, err := loadTracks("lesson-"+name, 1, true)
	if err != nil {
		t.Fatal(err)
	}
	for frame := range tracks[0] {
		if err := playLessonFrame(s, tracks[0], frame); err != nil {
			t.Fatalf("%s frame %d: %v", name, frame, err)
		}
		m := s.level.waves
		if frame%10 == 0 {
			title, help := m.tutorialTask(s)
			if title == "" || help == "" {
				t.Fatal("missing hint", name, frame)
			}
			if p, ok := m.tutorialGoal(s); ok && math.IsNaN(float64(rl.Vector3LengthSqr(p))) {
				t.Fatal("invalid beacon", name, frame)
			}
		}

	}
}

func TestV292TutorialRetry(t *testing.T) {
	var s scene
	initCageScene(t, &s)
	if err := s.enterTutorial(false); err != nil {
		t.Fatal(err)
	}
	s.mouseLook = true
	stage := s.level.waves
	s.pos = rl.NewVector3(42, -6, 0)
	s.jumping = true
	s.stepPlayer(.05, rl.Vector3{}, padMotion{}, nil, false, false)
	if !stage.tutorial.cameraReady || s.jumping || s.pos != worldPoint(stage.data.Start) || stage.finished {
		t.Fatalf("failed to recover from first bridge at %v", s.pos)
	}
	s.pos = rl.NewVector3(-10, .5, 70)
	stage.recoverTutorial(&s)
	if s.pos.Y != .5 {
		t.Fatal("bypassed the real return portal")
	}
	stage.elapsed = float32(stage.data.Limit) - .01
	s.stepPlayer(.05, rl.Vector3{}, padMotion{}, nil, false, false)
	if !stage.finished || stage.tutorial.won || s.stageReport().tutorial != stage {
		t.Fatal("time limit")
	}
	if err := s.restartRun(); err != nil {
		t.Fatal(err)
	}
	m := s.level.waves
	if m == stage || m.elapsed != 0 || m.finished || m.tutorial == nil || m.tutorial.loan || s.pos != worldPoint(m.data.Start) {
		t.Fatal("retry")
	}
	s.level.duel.playerHP = 0
	s.stepPlayer(.05, rl.Vector3{}, padMotion{}, nil, false, false)
	if !m.finished || m.tutorial.won || s.stageReport() == nil {
		t.Fatal("defeat")
	}
	if err := s.enterTutorial(true); err != nil {
		t.Fatal(err)
	}
	m = s.level.waves
	safe := rl.NewVector3(145, 0, -4)
	s.pos, s.facing = safe, 172
	m.recoverTutorial(&s)
	s.pos.Y = -26
	m.recoverTutorial(&s)
	if s.pos.Y != -26 {
		t.Fatal("lower temple floor inaccessible")
	}
	s.level.duel.takeHit(12)
	hp := s.level.duel.playerHP
	s.jumping, s.pos.Y = true, -31
	m.recoverTutorial(&s)
	if s.jumping || s.pos != safe || s.facing != 172 || s.level.duel.playerHP != hp {
		t.Fatal("temple recovery", s.pos)
	}
	if err := s.selectArena(0); err != nil || s.level.inStage() || s.stageReport() != nil {
		t.Fatal("return to free arena", err)
	}
	if err := s.startConfiguredBattle(0, leaderBattle, 4, botLineup{}); err != nil {
		t.Fatal(err)
	}
	before := s.level.waves.battle
	if _, err := before.field.summon(&s, 1); err != nil {
		t.Fatal(err)
	}
	c := before.field.activeCell(1)
	if c == nil || c.movementBody().overlaps(s.heroBody()) {
		t.Fatal("summon overlaps hero")
	}
	if err := s.restartRun(); err != nil {
		t.Fatal(err)
	}
	after := s.level.waves.battle
	if before == after || after.field.cp != 800 || after.field.activeCell(1) != nil || after.mode != leaderBattle || len(after.players) != 4 {
		t.Fatal("round restart")
	}
	if err := s.enterStage(1); err != nil {
		t.Fatal(err)
	}
	m = s.level.waves
	if err := s.restartRun(); err != nil || m == s.level.waves || s.level.waves.data.ID != 1 {
		t.Fatal("campaign restart", err)
	}
}
