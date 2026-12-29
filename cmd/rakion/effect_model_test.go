package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestV292CombatArt(t *testing.T) {
	withPracticeHeroes(t, []int{0}, func(t *testing.T, s *scene) {
		// Own the set separately from the actor so the test can verify
		// the texture bindings disappear on leaving the practice room.
		g := &geometry{actorPack: s.actor.actorPack}
		defer g.unload()
		surface := rl.LoadRenderTexture(300, 240)
		defer rl.UnloadRenderTexture(surface)
		cam := rl.NewCamera3D(rl.NewVector3(1, 2, 4), rl.Vector3{Y: .5}, up, 58, rl.CameraPerspective)
		for k := effectKind(0); k < effectKinds; k++ {
			e := g.effect(k)
			if e == nil || e != g.effect(k) || e.skin.Strip != nil {
				t.Fatal(effectPaths[k], "texture unavailable or reloaded")
			}
			rl.BeginTextureMode(surface)
			rl.ClearBackground(rl.Black)
			rl.BeginMode3D(cam)
			drawLuminous(func() {
				e.draw(effectTransform(rl.Vector3{}, 0, 1), .36, .36, rl.White)
			})
			rl.EndMode3D()
			rl.EndTextureMode()
			img := rl.LoadImageFromTexture(surface.Texture)
			pixels := rl.LoadImageColors(img)
			n := 0
			for _, v := range pixels {
				if max(v.R, v.G, v.B) > 6 {
					n++
				}
			}
			rl.UnloadImageColors(pixels)
			rl.UnloadImage(img)
			if n < 8 {
				t.Errorf("%s: just %d visible pixels", effectPaths[k], n)
			}
			t.Log(effectPaths[k], n)
			e.close()
			if e.texture.ID != 0 || localTextures.slots[&e.texture] != nil {
				t.Fatal(effectPaths[k], "still bound")
			}
		}
	})
}
