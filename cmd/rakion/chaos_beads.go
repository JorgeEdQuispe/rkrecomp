package main

import (
	_ "embed"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed hud_art/chaos_beads.png
var chaosBeadsPNG []byte
var chaosBeadsTexture rl.Texture2D

func loadChaosBeads() {
	img := rl.LoadImageFromMemory(".png", chaosBeadsPNG, int32(len(chaosBeadsPNG)))
	if img == nil {
		return
	}
	defer rl.UnloadImage(img)
	chaosBeadsTexture = rl.LoadTextureFromImage(img)
	rl.SetTextureFilter(chaosBeadsTexture, rl.FilterBilinear)
}

const chargeReveal = .36

func (m *waveRun) gainChaos(points int) {
	if points <= 0 {
		return
	}
	first := min(m.chaosPoints, chaosPointCost)
	m.chaosPoints += points
	for i := first; i < min(m.chaosPoints, chaosPointCost); i++ {
		m.beadUntil[i] = m.elapsed + chargeReveal + .065*float32(i-first)
	}
}

// Use half points for arena rewards and the round snapshot. Scripted
// campaign enemies continue to grant whole points from their own tables.
func (m *waveRun) arenaBeads() int {
	n := 2 * m.chaosPoints
	if m.chaosHalf {
		n++
	}
	return n
}

func (m *waveRun) restoreArenaBeads(n int) {
	m.chaosPoints, m.chaosHalf = n/2, n%2 != 0
}

func (m *waveRun) gainArenaChaos(halves int) {
	if halves <= 0 || m.chaosPoints >= chaosPointCost {
		return
	}
	n := min(duelChaosCost, m.arenaBeads()+halves)
	m.gainChaos(n/2 - m.chaosPoints)
	m.chaosHalf = n%2 != 0
	if m.chaosHalf {
		m.beadUntil[m.chaosPoints] = m.elapsed + chargeReveal
	}
}

func (m *waveRun) beadFill(i int) float32 {
	if m.chaosHalf && i == m.chaosPoints {
		return .5 * max(0, min(1, 1-(m.beadUntil[i]-m.elapsed)/chargeReveal))
	}
	if i >= m.chaosPoints {
		return 0
	}
	return max(0, min(1, 1-(m.beadUntil[i]-m.elapsed)/chargeReveal))
}

func drawEmber(p rl.Vector2, fill float32, fire bool, index int, clock float32) {
	const frames = 12
	frame := int(math.Round(float64(fill * (frames - 1))))
	row := 0
	if fire {
		row = 1
		frame = (int(clock*17) + index*2) % frames
	}
	if chaosBeadsTexture.ID == 0 {
		rl.DrawCircleV(p, chaosBeadRadius, hudWell)
		if fill > 0 {
			rl.DrawCircleV(p, chaosBeadRadius*fill, rl.Orange)
		}
		return
	}
	// The tile includes transparent headroom for flames; align its core, not its centre.
	const k = float32(chaosBeadRadius+1) / 19
	rl.DrawTexturePro(chaosBeadsTexture, rl.NewRectangle(float32(frame*64), float32(row*80), 64, 80), rl.NewRectangle(p.X-32*k, p.Y-52*k, 64*k, 80*k), rl.Vector2{}, 0, rl.White)
}
