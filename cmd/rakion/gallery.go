package main

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"path/filepath"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

var bronze = color.RGBA{R: 203, G: 166, B: 107, A: 255}
var iron = color.RGBA{R: 17, G: 21, B: 23, A: 255}

type gallery struct {
	gearCamera           gearFraming
	gearFloor            rl.Vector3
	settings             *displaySettings
	stage                *geometry
	stageFailed          bool
	stagePos             rl.Vector3
	stageYaw             float64
	dragging             bool
	width, height        float32 // logical UI units; the scene uses the native viewport
	titleArt, hall, logo rl.Texture2D
	worldMap             rl.Texture2D
	modeIndex            int
	art                  *battleArt // owned by the scene
	mode                 modeOptions
	portraits            [len(classes)]rl.Texture2D
	armorSlot            int
	collection           wardrobeCursor
	profile              profileEditor
	market               gearMarket
	overview             *campaignBook
	sets                 []costumeSet
	detailView           bool
	icons                map[int]*rl.Texture2D
	texturePack          *rkassets.XFS2
	textureFile          *os.File
	display, body        rl.Font
	mouse                rl.Vector2
	angle                float32
	notice               string
}

func galleryFont(size int32, candidates ...string) rl.Font {
	chars := menuAlphabet()
	for _, name := range candidates {
		if _, err := os.Stat(name); err != nil {
			continue
		}
		font := rl.LoadFontEx(name, size, chars)
		if rl.IsFontValid(font) {
			rl.SetTextureFilter(font.Texture, rl.FilterBilinear)
			return font
		}
	}
	return rl.GetFontDefault()
}

func newGallery(s *scene, settings *displaySettings) *gallery {
	g := &gallery{art: s.hudArt, angle: 8, settings: settings, mode: modeOptions{arena: s.arenaIndex, targets: practiceTargets()}}
	fonts := filepath.Join(os.Getenv("WINDIR"), "Fonts")
	g.display = galleryFont(64, filepath.Join(fonts, "georgia.ttf"), "/usr/share/fonts/google-crosextra-caladea-fonts/Caladea-Regular.ttf", "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf", "/usr/share/fonts/TTF/DejaVuSerif.ttf")
	g.body = uiFont
	if s.level == nil || s.level.levelPack == "" {
		return g
	}
	g.mode.loadBattles(s.level.levelPack)
	f, pack, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "TexturesSV.xfs"))
	if err != nil {
		log.Print(err)
		return g
	}
	g.textureFile, g.texturePack, g.icons = f, pack, map[int]*rl.Texture2D{}
	load := func(slot *rl.Texture2D, name string) {
		loadUITexture(pack, slot, name)
	}
	load(&g.titleArt, "lobby/img_rakion_bg")
	load(&g.hall, "lobby/img_lobby_bg")
	load(&g.worldMap, "lobby/img_lobby_selectworldbg")
	load(&g.logo, "lobby/img_rakionlogo")
	for i, name := range [...]string{"mage", "swordman", "ninja", "archer", "blacksmith"} {
		load(&g.portraits[i], "playerface/face_"+name)
	}
	return g
}

func (g *gallery) close() {
	g.market.closeFitting()
	g.stage.unload()
	if g.textureFile != nil {
		g.textureFile.Close()
	}
	for _, tex := range g.icons {
		unloadUITexture(tex)
	}
	for i := range g.portraits {
		unloadUITexture(&g.portraits[i])
	}
	unloadUITexture(&g.hall)
	unloadUITexture(&g.worldMap)
	unloadUITexture(&g.logo)
	unloadUITexture(&g.titleArt)
	if g.display.Texture.ID != rl.GetFontDefault().Texture.ID {
		rl.UnloadFont(g.display)
	}
}

func loadUITexture(pack *rkassets.XFS2, slot *rl.Texture2D, name string) {
	ref := "texturessv/ui/" + name + ".tex"
	img, err := pack.TextureImage(ref)
	if err != nil {
		log.Print(err)
		return
	}
	*slot = menuTexture(img)
	localTextures.bind(slot, ref, false)
}

func unloadUITexture(tex *rl.Texture2D) {
	localTextures.unbind(tex)
	if tex.ID != 0 {
		rl.UnloadTexture(*tex)
		*tex = rl.Texture2D{}
	}
}

func menuTexture(img *image.NRGBA) rl.Texture2D {
	tex := rl.LoadTextureFromImage(rl.NewImage(img.Pix, int32(img.Rect.Dx()), int32(img.Rect.Dy()), 1, rl.UncompressedR8g8b8a8))
	runtime.KeepAlive(img)
	rl.SetTextureFilter(tex, rl.FilterBilinear)
	return tex
}

func (g *gallery) frame(background func(scale float32), draw func()) {
	// A large font preference must not clip the folder picker (852×570),
	// the wardrobe footer or the options panel on a small monitor.
	g.sizedFrame(888, 592, background, draw)
}

func (g *gallery) sizedFrame(minWidth, minHeight float32, background func(scale float32), draw func()) {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := g.settings.scale(w, h, 1060, 650)
	if minWidth > 0 && minHeight > 0 {
		scale = min(scale, w/minWidth, h/minHeight)
	}
	if scale <= 0 {
		return
	}
	g.width, g.height = w/scale, h/scale
	g.mouse = rl.Vector2Scale(rl.GetMousePosition(), 1/scale)
	ui := rl.Camera2D{Zoom: scale}
	rl.BeginDrawing()
	rl.ClearBackground(iron)
	if background == nil {
		g.dragging = false
		rl.BeginMode2D(ui)
		dst := rl.NewRectangle(0, 0, g.width, g.height)
		// Only the top 1024×768 pixels contain cover artwork.
		fill := max(dst.Width/1024, dst.Height/768)
		sw, sh := dst.Width/fill, dst.Height/fill
		galleryArt(&g.titleArt, rl.NewRectangle((1024-sw)/2, (768-sh)/2, sw, sh), dst, rl.White)
		rl.DrawRectangleGradientH(0, 0, int32(g.width)+1, int32(g.height)+1, rl.Fade(iron, .90), rl.Fade(iron, .09))
	} else {
		background(scale)
		rl.BeginMode2D(ui)
	}
	draw()
	if g.settings.ShowFPS {
		hudChip(fmt.Sprintf("%d FPS", rl.GetFPS()), int32(g.width)/2-40, 6, 14, ink)
	}
	rl.EndMode2D()
	rl.EndDrawing()
}

// Controls in a panel use local coordinates for both drawing and clicks.
func (g *gallery) panel(x, y float32, draw func()) {
	mouse := g.mouse
	g.mouse = rl.Vector2Subtract(mouse, rl.NewVector2(x, y))
	rl.PushMatrix()
	rl.Translatef(x, y, 0)
	draw()
	rl.PopMatrix()
	g.mouse = mouse
}

func (g *gallery) chrome(title, section string) {
	rl.DrawRectangleGradientV(0, 0, int32(g.width)+1, 82, rl.Fade(iron, .72), rl.Blank)
	galleryArt(&g.logo, rl.NewRectangle(0, 0, 512, 284), rl.NewRectangle(24, 4, 82, 45), rl.White)
	rl.DrawLine(124, 14, 124, 40, rl.Fade(bronze, .6))
	lettering(g.body, title, 142, 17, 16, 1.4, ink)
	rightText(g.body, section, g.width-26, 19, 12, 1.3, bronze)
	rl.DrawRectangleGradientV(0, int32(g.height)-94, int32(g.width)+1, 95, rl.Blank, rl.Fade(iron, .93))
}

func rightText(font rl.Font, text string, x, y, size, spacing float32, tint color.RGBA) {
	lettering(font, text, x-rl.MeasureTextEx(font, text, size*1.16, spacing).X, y, size, spacing, tint)
}

func galleryImage(tex rl.Texture2D, src, dst rl.Rectangle, tint color.RGBA) {
	if tex.ID != 0 {
		rl.DrawTexturePro(tex, src, dst, rl.Vector2{}, 0, tint)
	}
}

// Atlas regions in the UI layout are authored in original pixel coordinates.
func galleryArt(tex *rl.Texture2D, src, dst rl.Rectangle, tint color.RGBA) {
	if b := localTextures.slots[tex]; b != nil && b.custom != nil {
		x, y := float32(tex.Width)/float32(b.original.Width), float32(tex.Height)/float32(b.original.Height)
		src = rl.NewRectangle(src.X*x, src.Y*y, src.Width*x, src.Height*y)
	}
	galleryImage(*tex, src, dst, tint)
}

func lettering(font rl.Font, text string, x, y, size, spacing float32, tint color.RGBA) {
	rl.DrawTextEx(font, text, rl.NewVector2(x, y), size*1.16, spacing, tint)
}

func centered(font rl.Font, text string, x, y, size, spacing float32, tint color.RGBA) {
	width := rl.MeasureTextEx(font, text, size*1.16, spacing).X
	lettering(font, text, x-width/2, y, size, spacing, tint)
}

func (g *gallery) button(rect rl.Rectangle, text string, primary bool, icon ...inputPrompt) bool {
	hover := rl.CheckCollisionPointRec(g.mouse, rect)
	fill, label := rl.Fade(iron, .68), ink
	if primary {
		fill, label = bronze, iron
	}
	if hover {
		fill, label = ink, iron
	}
	rl.DrawRectangleRounded(rect, .22, 8, fill)
	rl.DrawRectangleRoundedLines(rect, .22, 8, rl.Fade(bronze, .72))
	cx := rect.X + rect.Width/2
	if len(icon) != 0 {
		tw := rl.MeasureTextEx(g.body, text, 15*1.16, .3).X
		icon[0].draw(cx-(tw+30)/2, rect.Y+(rect.Height-24)/2, 24, label)
		cx += 15
	}
	centered(g.body, text, cx, rect.Y+(rect.Height-18)/2, 15, .3, label)
	return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

func (g *gallery) cover(player, notice string) (enter, options, duel, profiles bool) {
	g.frame(nil, func() {
		cx, cy := max(float32(250), g.width*.235), g.height/2
		lettering(g.body, "RAKION   /   INTERNACIONAL", 32, 27, 13, 2, ink)
		rightText(g.body, "ENERO 2008    /    V.292", g.width-32, 27, 13, 1, bronze)
		if g.logo.ID != 0 {
			galleryArt(&g.logo, rl.NewRectangle(0, 0, 512, 284), rl.NewRectangle(cx-193, cy-173, 386, 214), rl.White)
		} else {
			centered(g.display, "RAKION", cx, cy-108, 96, 5, ink)
		}
		rl.DrawLineEx(rl.NewVector2(cx-102, cy+58), rl.NewVector2(cx-10, cy+58), 1, bronze)
		rl.DrawPoly(rl.NewVector2(cx, cy+58), 4, 4, 0, bronze)
		rl.DrawLineEx(rl.NewVector2(cx+10, cy+58), rl.NewVector2(cx+102, cy+58), 1, bronze)
		centered(g.body, "E D I C I Ó N   L O C A L", cx, cy+75, 12, 1.6, ink)
		enter = g.button(rl.NewRectangle(cx-116, cy+119, 232, 42), "Entrar", true, confirmPrompt) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) || rl.IsKeyPressed(rl.KeySpace)
		duel = g.button(rl.NewRectangle(cx-170, cy+173, 174, 34), "Duelo en PC", false, duelPrompt) || rl.IsKeyPressed(rl.KeyF6)
		options = g.button(rl.NewRectangle(cx+12, cy+173, 158, 34), "Opciones", false, optionsPrompt) || menuPress(rl.KeyO, rl.GamepadButtonMiddleRight)
		profiles = g.button(rl.NewRectangle(26, g.height-57, 300, 38), "Perfil   /   "+fittedLabel(g.body, player, 183, 15), false, profilePrompt) || menuPress(rl.KeyP, rl.GamepadButtonRightFaceUp)
		if notice != "" {
			lettering(g.body, notice, 338, g.height-46, 13, 0, gold)
		}
		backPrompt.draw(g.width-112, g.height-44, 25, ink)
		rightText(g.body, "SALIR", g.width-32, g.height-36, 12, 2, ink)
	})
	return enter, options, duel, profiles
}

// Returns the destination only when the player confirms; the live preview
// samples animation without advancing the arena, AI, physics or player input.
func (g *gallery) selectHero(s *scene) (destination string) {
	i := s.classIndex()
	if g.overview == nil || g.profile.draft.index != i {
		g.loadProfile(s, i)
	}
	next := i
	changeWeapon := menuPress(rl.KeyQ, rl.GamepadButtonRightTrigger1)
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) || menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		next = (i + 1) % len(classes)
	}
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) || menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		next = (i + len(classes) - 1) % len(classes)
	}
	g.sizedFrame(882, 572, func(scale float32) { g.preview(s, hallView, scale) }, func() {
		g.hallBackdrop()
		margin := max(float32(32), g.width*.045)
		galleryArt(&g.logo, rl.NewRectangle(0, 0, 512, 284), rl.NewRectangle(margin, 5, 107, 59), rl.White)
		fit := min(float32(1), (g.width-2*margin-258)/630)
		nav := margin + 120
		g.hallTab(nav, 96*fit, "Héroes", noPrompt, true)
		if g.hallTab(nav+110*fit, 168*fit, "Vestuario", wardrobePrompt, false) || menuPress(rl.KeyL, rl.GamepadButtonRightFaceLeft) {
			destination = "vestuario"
		}
		if g.hallTab(nav+286*fit, 164*fit, "Campaña", campaignPrompt, false) || rl.IsKeyPressed(rl.KeyF10) {
			destination = "etapas"
		}
		if g.hallTab(nav+457*fit, 165*fit, "Atributos", profilePrompt, false) || menuPress(rl.KeyP, rl.GamepadButtonRightFaceUp) {
			if g.profile.problem != "" {
				g.notice = g.profile.problem
			} else {
				destination = "atributos"
			}
		}
		if g.hallTab(g.width-margin-138, 138, "Opciones", optionsPrompt, false) || menuPress(rl.KeyO, rl.GamepadButtonMiddleRight) {
			destination = "opciones"
		}
		toggle, inspect := g.hallLoadout(s.actor, i, margin)
		changeWeapon = changeWeapon || toggle
		if inspect || menuPress(rl.KeyZ, rl.GamepadButtonRightThumb) {
			destination = "movimientos"
		}
		if picked := g.hallRoster(i, margin); picked >= 0 {
			next = picked
		}
		if g.button(rl.NewRectangle(g.width-margin-224, g.height-157, 224, 40), "Armería", false, armoryPrompt) || menuPress(rl.KeyE, rl.GamepadButtonLeftTrigger1) {
			destination = "equipo"
		}
		if g.hallPlay(margin) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) {
			destination = "modos"
		}
		back := rl.NewRectangle(margin-6, g.height-46, 160, 39)
		hover := rl.CheckCollisionPointRec(g.mouse, back)
		tint := ink
		if hover {
			tint = gold
		}
		backPrompt.draw(margin, back.Y+3, 25, tint)
		lettering(g.body, "Portada", margin+31, back.Y+8, 15, .2, tint)
		if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
			destination = "portada"
		}
		if g.notice != "" {
			hudChip(g.notice, int32(margin), 77, 16, ink)
		}
	})
	var err error
	switch {
	case next != i:
		err = s.selectClass(next)
	case changeWeapon:
		s.switchWeapon()
	default:
		return destination
	}
	g.notice = ""
	if err != nil {
		g.notice = err.Error()
		return ""
	}
	return destination
}

func (g *gallery) loadStage(s *scene) {
	if g.stage != nil || g.stageFailed {
		return
	}
	stage := &geometry{}
	if err := importArena(s.level.levelPack, "Castle", stage, false); err != nil {
		stage.unload()
		g.stageFailed = true
		log.Printf("Sala 3D: %v; se usa la arena activa", err)
		return
	}
	stage.applyShader(s.shader)
	s.lights.prepareTerrain(stage)
	stage.setTextureFilter(s.filter)
	// The v292 Castle courtyard has space to orbit on the flagstones
	// between the two bannered towers. Its combat starts are along walls.
	floor := stage.hit(rl.NewVector3(-9, 1.5, 6), down)
	if !floor.Hit {
		stage.unload()
		g.stageFailed = true
		log.Print("No se encontró el patio de Castle; se usa la arena activa")
		return
	}
	g.stage, g.stagePos, g.stageYaw = stage, floor.Point, -math.Pi/2
	g.gearFloor = floor.Point
	// Keep enough space behind the camera for a full turn with a longbow.
	if pad := stage.hit(rl.NewVector3(0, 1.5, 0), down); pad.Hit && pad.Distance < 2.3 {
		g.gearFloor = pad.Point
	}

}

type previewLayout uint8

const (
	hallView previewLayout = iota
	attributeView
	outfitView
	pieceView
)

func (g *gallery) preview(s *scene, layout previewLayout, scale float32) {
	actor := s.actor
	if f := g.market.fitting; f != nil {
		actor = f.actor
	}
	g.loadStage(s)
	stage, pos, yaw := g.stage, g.stagePos, g.stageYaw
	if stage == nil {
		stage, pos, yaw = s.level, s.pos, s.yaw
	} else if layout == outfitView || layout == pieceView {
		pos = g.gearFloor
	}
	dt := min(rl.GetFrameTime(), .1)
	// Only initiate a drag in the viewport, never on a portrait, piece or
	// button. Once held, the pointer can cross a panel without selecting it.
	viewport := rl.NewRectangle(0, 58, g.width*.45, g.height-124)
	if layout == attributeView {
		left := max(float32(37), g.width*.045) + 598
		viewport = rl.NewRectangle(left, 63, g.width-left, g.height-263)
	} else if layout == hallView {
		viewport = rl.NewRectangle(g.width*.43, 75, g.width*.57, g.height-230)
	}
	if !rl.IsWindowFocused() || !rl.IsMouseButtonDown(rl.MouseButtonLeft) {
		g.dragging = false
	} else if rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		g.dragging = rl.CheckCollisionPointRec(g.mouse, viewport)
	} else if g.dragging {
		g.angle += rl.GetMouseDelta().X * 220 / (viewport.Width * scale)
	}
	if rl.IsKeyDown(rl.KeyA) {
		g.angle -= dt * 85
	}
	if rl.IsKeyDown(rl.KeyD) {
		g.angle += dt * 85
	}
	if rl.IsWindowFocused() {
		g.angle += gamepadMotion().look.X * dt * 110
	}
	facing := float32(yaw*180/math.Pi) + 180
	if m := actor.motion; m != nil {
		if !m.advanceWeaponChange(actor.model, dt, pos, facing) {
			m.time += float64(dt)
			m.sampleActor(actor.model, dt, pos, facing)
		}
		actor.sampleWeapon(dt, pos, facing)
	}
	var camera rl.Camera3D
	if (layout == outfitView || layout == pieceView) && actor.motion != nil {
		slot := -1
		if layout == pieceView {
			slot = g.armorSlot
		}
		camera = g.gearCamera.camera(actor, pos, facing, slot, yaw-float64(g.angle)*math.Pi/180, g.width/g.height, dt)
	} else {
		// Keep the full silhouette in view as the window changes shape.
		aspectFit := max(1., 1.45*float64(g.height)/float64(g.width))
		fov := float32(2 * math.Atan(math.Tan(39*math.Pi/360)*aspectFit) * 180 / math.Pi)
		targetY, rise, distance := float32(.92), float32(.28), float32(4.3)
		if actor.motion != nil && actor.motion.standingHeight > 0 {
			h := actor.motion.standingHeight
			targetY, rise, distance = h*.46, h*.19, h*2.48
			if layout == attributeView {
				targetY, distance = h*.31, h*3.05
			}
		}
		target := rl.Vector3Add(pos, rl.NewVector3(0, targetY, 0))
		offset := rl.Vector3Scale(cameraDirection(yaw-float64(g.angle)*math.Pi/180, 0), distance)
		offset.Y = rise
		dir := rl.Vector3Normalize(offset)
		if wall := stage.hit(target, dir); wall.Hit && wall.Distance < rl.Vector3Length(offset)+.12 {
			offset = rl.Vector3Scale(dir, max(.15, wall.Distance-.12))
		}
		camera = rl.NewCamera3D(rl.Vector3Add(target, offset), target, up, fov, rl.CameraPerspective)
		// The hall and stats panels occupy the left side of the screen.
		right := rl.Vector3Normalize(rl.Vector3CrossProduct(rl.Vector3Negate(dir), up))
		pan := -min(.29, .095*g.width/g.height)
		if layout == attributeView {
			pan = -min(.32, .18*g.width/g.height)
		}
		camera.Target = rl.Vector3Add(target, rl.Vector3Scale(right, rl.Vector3Length(offset)*pan))
	}
	s.effects.listen(camera, actor, pos, facing)
	// The hall renders Castle even when the active encounter is in Cage.
	stageView := scene{level: stage, lights: s.lights, classicLight: s.classicLight, smoothModels: s.smoothModels}
	stage.advanceSky(dt)
	shadow := stageView.actorShadow(actor, pos, facing, camera)
	// The WLD has open sky above the ramparts.
	sky := rl.NewColor(112, 130, 141, 255)
	rl.ClearBackground(sky)
	s.surface.draw(*g.settings, sky, func() {
		fx := stageView.lighting(camera, actor, pos, facing, nil, auraOff)
		rl.BeginMode3D(camera)
		stageView.preparePassage(camera)
		if shadow {
			s.lights.receiveActorShadow(true)
		}
		if !s.classicLight && s.lights != nil {
			stage.drawBrushDepth(s.lights.brushDepth)
		}
		stage.drawScenery()
		stageView.drawSky(camera)
		if f := g.market.fitting; f != nil && s.lights != nil && f.effects.tiers != [rkassets.ArmorSlots]int{} {
			s.lights.drawRefinement(actor, pos, facing, rl.GetTime(), f.effects.tiers, auraOff)
		}
		actor.drawActor(pos, facing)
		s.lights.drawHalo(camera, fx)
		stage.drawDecorLayers(camera)
		rl.EndMode3D()
		if s.lights != nil && s.lights.passage.target.ID != 0 {
			s.lights.setPassageViewport(0, 0)
		}
		if shadow {
			s.lights.receiveActorShadow(false)
		}
	})
}
