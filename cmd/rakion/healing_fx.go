package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	healingPlayer = -1 // other targets are indices in the current wave
	healFlashLife = 1.15
)

var healGreen = rl.NewColor(63, 219, 124, 255)
var healMint = rl.NewColor(188, 255, 210, 255)

type healFlash struct {
	target, gain int
	left         float32
}

func (f *combatEffects) restoreHealth(target int, hp *int, limit, amount int) int {
	gain := min(amount, limit-*hp)
	if *hp <= 0 || gain <= 0 {
		return 0
	}
	*hp += gain
	f.showHeal(target, gain)
	return gain
}

func (f *combatEffects) showHeal(target, gain int) {
	for i := range f.heals {
		if h := &f.heals[i]; h.target == target {
			if gain > 0 || h.gain == 0 {
				h.gain += gain
				h.left = healFlashLife
			}
			return
		}
	}
	f.heals = append(f.heals, healFlash{target, gain, healFlashLife})
}

func (h healFlash) draw(camera rl.Camera3D, lights *sceneLights, feet rl.Vector3, height float32) {
	t := 1 - h.left/healFlashLife
	opacity := min(1, (1-t)*3)
	view := rl.Vector3Normalize(rl.Vector3Subtract(camera.Position, camera.Target))
	side := rl.Vector3Normalize(rl.Vector3CrossProduct(camera.Up, view))
	vertical := rl.Vector3CrossProduct(view, side)

	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DrawCircle3D(rl.Vector3Add(feet, rl.Vector3{Y: .06}), .24+.53*t, rl.Vector3{X: 1}, 90, rl.Fade(healGreen, opacity))
	// A pickup without restored HP leaves small motes; only a real heal
	// produces the larger crosses and a numeric confirmation.
	count := 7
	if h.gain == 0 {
		count = 4
	}
	for i := range count {
		rise := .12 + .62*t + .10*float32(i%3)
		angle := 2*math.Pi*float64(i)/float64(count) + 1.5*float64(t)
		sin, cos := math.Sincos(angle)
		radius := .34 + .12*t
		p := rl.Vector3Add(feet, rl.NewVector3(radius*float32(cos), height*rise, radius*float32(sin)))
		size := (.055 + .014*float32(i%3)) * (.65 + .35*opacity)
		if lights != nil {
			rl.DrawBillboard(camera, lights.glowTexture(), p, 5*size, rl.Fade(healGreen, .75*opacity))
		}
		if h.gain == 0 {
			rl.DrawSphere(p, .36*size, rl.Fade(healGreen, opacity))
			continue
		}
		// Two flat bars stay legible in daylight and face the camera
		// even when viewed from above. Depth testing hides the far side.
		bar := func(w, h float32, color rl.Color) {
			x, y := rl.Vector3Scale(side, w), rl.Vector3Scale(vertical, h)
			l, r := rl.Vector3Subtract(p, x), rl.Vector3Add(p, x)
			rl.DrawTriangleStrip3D([]rl.Vector3{rl.Vector3Add(l, y), rl.Vector3Subtract(l, y), rl.Vector3Add(r, y), rl.Vector3Subtract(r, y)}, rl.Fade(color, opacity))
		}
		bar(size, .31*size, healGreen)
		bar(.31*size, size, healGreen)
		bar(.74*size, .16*size, healMint)
		bar(.16*size, .74*size, healMint)
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}
