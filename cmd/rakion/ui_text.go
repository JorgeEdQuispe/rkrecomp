package main

import (
	_ "embed"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

//go:embed fonts/DejaVuSans.ttf
var bodyTypeface []byte

var uiFont rl.Font

func menuAlphabet() []rune {
	chars := []rune("…–—")
	for c := rune(32); c <= 255; c++ {
		if c < 127 || c >= 160 {
			chars = append(chars, c)
		}
	}
	return chars
}

func loadInterfaceFont() rl.Font {
	chars := append(menuAlphabet(), []rune("←↑→↓−△○□")...)
	f := rl.LoadFontFromMemory(".ttf", bodyTypeface, 36, chars)
	rl.SetTextureFilter(f.Texture, rl.FilterBilinear)
	return f
}

func uiText(text string, x, y, size int32, tint rl.Color) {
	if uiFont.Texture.ID == 0 {
		rl.DrawText(text, x, y, size, tint)
		return
	}
	rl.DrawTextEx(uiFont, text, rl.NewVector2(float32(x), float32(y)), float32(size)*1.2, .25, tint)
}

func textWidth(text string, size int32) int32 {
	if uiFont.Texture.ID == 0 {
		return rl.MeasureText(text, size)
	}
	return int32(math.Ceil(float64(rl.MeasureTextEx(uiFont, text, float32(size)*1.2, .25).X)))
}

// The same actions are edge-triggered on both devices, including after reconnects.
func menuPress(key, button int32) bool {
	return rl.IsKeyPressed(key) || rl.IsWindowFocused() && padPressed(button)
}
