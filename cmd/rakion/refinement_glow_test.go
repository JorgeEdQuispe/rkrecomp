package main

import (
	"image/color"
	"slices"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Render the same pose with and without each layer. The next draw must
// be exactly unchanged, even when the previous pose mixed both colours.
func TestV292RefinementGlow(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		s.lights = newSceneLights(s.shader)
		if s.lights == nil {
			t.Fatal("missing lighting")
		}
		defer func() { s.lights.close(); s.lights = nil }()
		a := testArmory(t, s)
		var style rkassets.ArmorSet
		for i := range style {
			style[i] = a.rows[i][0].ArmorItem
		}
		if s.actor.class.id == "battlebow" {
			style[0] = a.byID[2018].ArmorItem
		}
		if err := s.wearOutfit(style[rkassets.BodyArmor].Model, style, 1, false); err != nil {
			t.Fatal(err)
		}
		g := s.actor
		s.updatePlayerPose(g, standing, rl.Vector3{}, .02, 1)
		pos := s.playerDrawPos()
		center := rl.Vector3Add(pos, rl.Vector3{Y: g.bounds.Max.Y * .5})
		tex := rl.LoadRenderTexture(560, 500)
		defer rl.UnloadRenderTexture(tex)
		cam := rl.NewCamera3D(rl.Vector3Add(center, rl.NewVector3(.7, .6, -3.3)), center, up, 40, rl.CameraPerspective)
		guest := &scene{level: &geometry{}, actor: g, lights: s.lights}
		render := func(tiers [6]int) []color.RGBA {
			s.lighting(cam, g, pos, 0, nil, auraOff)
			rl.BeginTextureMode(tex)
			rl.ClearBackground(slate)
			rl.BeginMode3D(cam)
			guest.level.gearTiers = tiers
			guest.drawFighter(s, g, pos, 0, cam, 0, 0, auraOff)
			rl.EndMode3D()
			rl.EndTextureMode()
			img := rl.LoadImageFromTexture(tex.Texture)
			defer rl.UnloadImage(img)
			pixels := rl.LoadImageColors(img)
			defer rl.UnloadImageColors(pixels)
			return slices.Clone(pixels)
		}
		base := render([6]int{})
		for i := range style {
			var tiers [6]int
			tiers[i] = 4
			yellow := render(tiers)
			tiers[i] = 5
			green := render(tiers)
			if slices.Equal(base, yellow) || slices.Equal(base, green) || slices.Equal(yellow, green) {
				t.Fatalf("%s no aura in slot %d", g.class.label, i)
			}
		}
		render([6]int{1, 8, 2, 9, 10, 4})
		if !slices.Equal(base, render([6]int{})) {
			t.Fatal("residual halo")
		}
	})
}
