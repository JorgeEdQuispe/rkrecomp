package main

import (
	"fmt"
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Each window can see both participants in any of the five classes. Even
// matching classes need separate animation and weapon buffers. Decode the
// costumes before joining so a selection cannot stall the first attack.
type duelViews [2][len(classes)]*geometry

func (v *duelViews) prepare(s *scene, progress func(int)) error {
	f, models, err := openPack(s.actor.actorPack)
	if err != nil {
		return err
	}
	defer f.Close()
	models = models.WithAnimationCache()
	if i := s.classIndex(); i >= 0 {
		v[0][i] = s.actor
	}
	for i := range classes {
		if progress != nil {
			progress(i)
		}
		for j := range v {
			entry := &v[j][i]
			if err := s.duelActorView(models, entry, uint8(i)); err != nil {
				return err
			}
			// A missing optional costume need not interrupt a normal round.
			if err := (*entry).prepareChaosFrom(models, s.shader); err != nil {
				log.Printf("Caos de %s: %v", classes[i].label, err)
			}
		}
	}
	return nil
}

func (v *duelViews) close(s *scene) {
	// The scene retains ownership of the active local body.
	for j := range v {
		for i, actor := range v[j] {
			if actor != s.actor {
				actor.unload()
			}
			v[j][i] = nil
		}
	}
}

func drawDuelLoad(i int) {
	drawDuelProgress(fmt.Sprintf("Preparando %s y Caos    ·    %d / %d", classes[i].label, i+1, len(classes)), i)
}

func drawDuelProgress(label string, i int) {
	rl.BeginDrawing()
	defer rl.EndDrawing()
	rl.ClearBackground(iron)
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	centered(uiFont, "Duelo en PC", w/2, h/2-60, 34, .4, ink)
	centered(uiFont, label, w/2, h/2, 18, .5, gold)
	for j := range classes {
		x := w/2 + (float32(j)-float32(len(classes))/2)*62
		tint := slate
		if j < i {
			tint = bronze
		} else if j == i {
			tint = gold
		}
		rl.DrawRectangleRec(rl.NewRectangle(x, h/2+48, 58, 3), tint)
	}
}
