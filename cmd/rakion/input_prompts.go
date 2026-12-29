package main

import (
	_ "embed"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Columns are actions; rows are keyboard/mouse, Xbox and DualSense.
//
//go:embed input_art/prompts.png
var promptPNG []byte

type inputPrompt int

const (
	hallWeaponPrompt inputPrompt = iota
	combatWeaponPrompt
	confirmPrompt
	backPrompt
	wardrobePrompt
	optionsPrompt
	campaignPrompt
	horizontalPrompt
	chaosPrompt
	pausePrompt
	bagPrompt
	cellsPrompt
	potionsPrompt
	rotatePrompt
	movesPrompt
	verticalPrompt
	outfitPrompt
	detailPrompt
	tabPrompt
	attackPrompt
	duelPrompt
	previousCategoryPrompt
	nextCategoryPrompt
	browseGridPrompt
	arenaDuelPrompt
	arenaChallengePrompt
	mapPrompt
	chatPrompt
	roomChatPrompt
	profilePrompt
	refundPrompt
	largeStepPrompt
	armoryPrompt
	unequipPrompt
	copyLookPrompt
	refineryPrompt
	fitGearPrompt
	nameSavePrompt
	nameErasePrompt
	nameCasePrompt
	hallLabPrompt
	noPrompt inputPrompt = -1
)

var prompts struct {
	texture rl.Texture2D
	row     int
	pad     int32
}

func loadPrompts() {
	image := rl.LoadImageFromMemory(".png", promptPNG, int32(len(promptPNG)))
	defer rl.UnloadImage(image)
	prompts.texture = rl.LoadTextureFromImage(image)
	rl.SetTextureFilter(prompts.texture, rl.FilterBilinear)
}

var promptStyles = []string{"Automático", "Teclado", "Xbox", "PS5", "Genérico"}

func updatePromptDevice(style string) {
	if i := slices.Index(promptStyles, style); i > 0 {
		prompts.row = i - 1
		return
	}
	if prompts.row != 0 && !rl.IsGamepadAvailable(prompts.pad) {
		prompts.row = 0
	}
	if !rl.IsWindowFocused() {
		return
	}
	for id := int32(0); id < 4; id++ {
		if !rl.IsGamepadAvailable(id) {
			continue
		}
		used := false
		for b := int32(rl.GamepadButtonLeftFaceUp); b <= rl.GamepadButtonRightThumb && !used; b++ {
			used = rl.IsGamepadButtonPressed(id, b)
		}
		for axis := int32(0); axis < 4 && !used; axis++ {
			v := rl.GetGamepadAxisMovement(id, axis)
			used = v > .35 || v < -.35
		}
		if used {
			prompts.pad, prompts.row = id, padIconRow(rl.GetGamepadName(id))
			return
		}
	}
	if prompts.row == 0 {
		return
	}
	// Don't consume the key/character queues used by the console.
	for _, key := range [...]int32{rl.KeyF, rl.KeyG, rl.KeyT, rl.KeyTab, rl.KeyBackspace, rl.KeyQ, rl.KeyE, rl.KeyW, rl.KeyA, rl.KeyS, rl.KeyD, rl.KeyL, rl.KeyO, rl.KeyP, rl.KeyR, rl.KeyC, rl.KeyI, rl.KeyK, rl.KeyM, rl.KeyZ, rl.KeyEscape, rl.KeyEnter, rl.KeySpace, rl.KeyF10, rl.KeyUp, rl.KeyDown, rl.KeyLeft, rl.KeyRight} {
		if rl.IsKeyPressed(key) {
			prompts.row = 0
			return
		}
	}
	if rl.IsMouseButtonPressed(rl.MouseButtonLeft) || rl.IsMouseButtonPressed(rl.MouseButtonRight) || rl.GetMouseWheelMove() != 0 {
		prompts.row = 0
	}
}

func (action inputPrompt) draw(x, y, size float32, tint rl.Color) {
	if action == noPrompt || prompts.texture.ID == 0 {
		return
	}
	row := prompts.row
	if action == campaignPrompt || action == duelPrompt {
		row = 0 // F6 and F10 are keyboard-only shortcuts.
	}
	if action >= arenaDuelPrompt || row == 3 {
		// Neutral face buttons are identified by their physical position, not A/B lettering.
		if row == 3 {
			if dir, ok := facePositions[action]; ok {
				for i, p := range [4]rl.Vector2{{X: .5, Y: .23}, {X: .77, Y: .5}, {X: .5, Y: .77}, {X: .23, Y: .5}} {
					c := rl.Fade(tint, .4)
					if i == dir {
						c = tint
					}
					rl.DrawCircleV(rl.NewVector2(x+size*p.X, y+size*p.Y), size*.116, c)
				}
				return
			}
		}
		label := neutralIcons[action]
		if labels, ok := fieldIcons[action]; ok {
			label = labels[row]
		}
		r := rl.NewRectangle(x, y+size*.12, size, size*.76)
		rl.DrawRectangleRounded(r, .25, 6, hudWell)
		if tint == iron {
			tint = ink
		}
		rl.DrawRectangleRoundedLines(r, .25, 6, tint)
		fs := int32(size * .48)
		for fs > 7 && textWidth(label, fs) > int32(size)-2 {
			fs--
		}
		uiText(label, int32(x)+(int32(size)-textWidth(label, fs))/2, int32(y)+(int32(size)-fs)/2-1, fs, tint)
		return
	}
	galleryImage(prompts.texture, rl.NewRectangle(float32(action)*64, float32(row)*64, 64, 64), rl.NewRectangle(x, y, size, size), tint)
}

// 0: keyboard, 1: Xbox, 2: PlayStation, 3: position-based standard gamepad.
func padIconRow(name string) int {
	name = strings.ToLower(name)
	for _, part := range []string{"dualsense", "dualshock", "playstation", "ps5", "ps4", "sony"} {
		if strings.Contains(name, part) {
			return 2
		}
	}
	if strings.Contains(name, "xbox") || strings.Contains(name, "x-box") || strings.Contains(name, "xinput") {
		return 1
	}
	if name == "wireless controller" {
		return 2
	}
	return 3
}

var facePositions = map[inputPrompt]int{confirmPrompt: 2, backPrompt: 1, wardrobePrompt: 3, combatWeaponPrompt: 3, cellsPrompt: 3, potionsPrompt: 0, detailPrompt: 0, chaosPrompt: 0, outfitPrompt: 3, arenaChallengePrompt: 0, chatPrompt: 1, unequipPrompt: 3, copyLookPrompt: 0}
var neutralIcons = map[inputPrompt]string{hallWeaponPrompt: "R1", optionsPrompt: "Start", horizontalPrompt: "←→", pausePrompt: "Start", bagPrompt: "Sel", rotatePrompt: "RS", movesPrompt: "R1", verticalPrompt: "↑↓", tabPrompt: "R1", attackPrompt: "R1", previousCategoryPrompt: "L1", nextCategoryPrompt: "R1", browseGridPrompt: "D+"}
var fieldIcons = map[inputPrompt][4]string{
	hallLabPrompt:  {"Z", "RS", "R3", "R3"},
	nameSavePrompt: {"Intro", "Y", "Tri", "↑"}, nameErasePrompt: {"←", "X", "□", "←"}, nameCasePrompt: {"May", "LB", "L1", "L1"},
	fitGearPrompt: {"T", "LS", "L3", "L3"}, refineryPrompt: {"F", "View", "Pad", "Sel"}, armoryPrompt: {"E", "LB", "L1", "L1"}, unequipPrompt: {"Q", "X", "□", "←"}, copyLookPrompt: {"R", "Y", "Tri", "↑"},
	profilePrompt: {"P", "Y", "Tri", "↑"}, refundPrompt: {"R", "X", "□", "←"}, largeStepPrompt: {"May", "RB", "R1", "R1"},
	arenaDuelPrompt: {"F", "LT", "L2", "L2"}, arenaChallengePrompt: {"G", "Y", "Tri", "↑"}, mapPrompt: {"Tab", "RS", "R3", "R3"}, chatPrompt: {"Intro", "B", "O", "→"}, roomChatPrompt: {"T", "View", "Pad", "Sel"},
}
