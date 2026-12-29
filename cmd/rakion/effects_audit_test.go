package main

import (
	"fmt"
	"strings"
	"testing"
)

// A fresh duel for each command, with the same 60 Hz clock used for
// input, body contact, health, recovery and animation. Run with -v to
// compare individual targets, including misses and non-damaging effects.
func TestV292EffectsByVictim(t *testing.T) {
	checkEffectsByVictim(t, false)
}

func TestV292EffectsInFormation(t *testing.T) {
	checkEffectsByVictim(t, true)
}

func checkEffectsByVictim(t *testing.T, group bool) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		if err := s.actor.prepareChaos(s.shader); err != nil {
			t.Fatal(err)
		}
		moves := moveSequences(s.actor)
		for _, target := range practiceTargets() {
			for _, seq := range moves {
				auditMove(t, s, target, seq, group)
			}
		}
		s.level.setChaosTime(0)
	})
}

func auditMove(t *testing.T, s *scene, target practiceTarget, seq moveSequence, group bool) {
	t.Helper()
	run, err := seq.start(s, target, group)
	if err != nil {
		t.Fatal(err)
	}
	id, form, cmd := s.actor.class.id, seq.form, seq.cmd
	victims := run.victims
	records := make([]victimRecord, len(victims))
	for i, e := range victims {
		records[i] = newVictimRecord(e)
		// Dummies never tick an AI windup. A live sentinel distinguishes
		// cancellation by the hit path from merely playing a struck clip.
		e.attackWindup = 1
	}
	for frame := range maxDemoFrames {
		run.advance(s)
		for i, e := range victims {
			records[i].observe(frame, e)
		}
		s.effects.pending = s.effects.pending[:0]
		if run.complete(s) {
			break
		}
	}
	if !run.complete(s) {
		t.Fatalf("unfinished %s/%s %s vs %s", id, form, cmd, target.id)
	}
	for i, r := range records {
		if r.blocked {
			t.Fatalf("unfinished reaction %s/%s/%s vs %s #%d", id, form, cmd, target.id, i+1)
		}
		if form == "principal" && ((cmd == "carga" || cmd == "guardia+I") && id == "mage" || cmd == "avance+D" && id == "ninja") && r.total != 0 {
			t.Fatalf("%s %s dealt %d", id, cmd, r.total)
		}
		if !group {
			support := id == "mage" && (cmd == "carga" || cmd == "I+D" || cmd == "guardia+I") || id == "ninja" && cmd == "avance+D"
			tooLarge := strings.HasPrefix(cmd, "llave-") && !victims[i].canBeGripped()
			if (r.total == 0) != (support || tooLarge) {
				t.Errorf("%s/%s %s against %s: damage %d", id, form, cmd, target.id, r.total)
			}
		}
		if form == "caos" && id == "mage" && cmd == "I+D" && r.total != 0 {
			t.Errorf("prayer hit %s for %d", target.id, r.total)
		}
		if !group && form == "caos" && id == "blacksmith" && cmd == "D" && target.id == "nak" && (r.total == 0 || r.downCount != 1) {
			t.Errorf("charged hammer vs Nak: damage=%d falls=%d", r.total, r.downCount)
		}
		if cmd == "llave-posterior" && (id == "swordman" || id == "battlebow") && r.total > 0 && victims[i].fallReaction(true, true) != "" && r.downCount != 1 {
			t.Errorf("%s rear grip vs %s: damage %d, knockdowns %d", id, target.id, r.total, r.downCount)
		}
		slot := 0
		if group {
			slot = i + 1
		}
		var events []string
		for _, event := range r.events {
			if event.effect != "libre" {
				events = append(events, fmt.Sprintf("%d:%d:%s", event.frame, event.damage, event.effect))
			}
		}
		t.Logf("MEDIDA;%s;%s;%s;%s;%d;%s;%d;%d;%d;%d;%.2f", id, form, cmd, target.id, slot, strings.Join(events, " "), r.total, r.downCount, r.interrupt, r.free, floorDistance(victims[i].pos, r.start))
	}
}
