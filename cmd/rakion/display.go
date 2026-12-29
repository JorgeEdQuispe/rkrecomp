package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type displaySettings struct {
	Sound             soundSettings `json:"sonido"`
	Input             inputTuning   `json:"entrada"`
	PromptStyle       string        `json:"iconos_controles,omitempty"`
	Width             int           `json:"ancho"`
	Height            int           `json:"alto"`
	Fullscreen        bool          `json:"pantalla_completa"`
	GPU               string        `json:"tarjeta_grafica,omitempty"`
	Interface         int           `json:"interfaz"`
	Quality           int           `json:"calidad_3d"`
	TargetFPS         int           `json:"objetivo_fps,omitempty"`
	ClassicLight      bool          `json:"luz_clasica"`
	ShadowSize        int           `json:"resolucion_sombra"`
	TextureFilter     textureFilter `json:"filtro_texturas"`
	CustomTextures    bool          `json:"texturas_personalizadas"`
	SmoothModels      bool          `json:"sombreado_suave"`
	EnhancedMaterials bool          `json:"materiales_mejorados"`
	PlateDisplacement bool          `json:"relieve_de_placas"`
	ArenaRelief       int           `json:"relieve_de_escenarios"`
	FXAA              bool          `json:"antialiasing_fxaa"`
	LeftShoulder      bool          `json:"camara_hombro_izquierdo"`
	FieldOfView       int           `json:"campo_de_vision"`
	ShowFPS           bool          `json:"ver_fps"`
}

var interfaceSizes = []int{80, 90, 100, 110, 120}

const defaultFieldOfView = 52

var cameraFOVs = []int{45, defaultFieldOfView, 60, 65, 70, 75, 80}
var arenaReliefLabels = [...]string{"Desactivado", "Suave", "Marcado"}

const defaultArenaRelief = 2

var shadowSizes = []int{0, 256, 512, 1024, 2048}
var windowSizes = [][2]int{{760, 520}, {960, 540}, {1080, 660}, {1280, 720}, {1600, 900}, {1920, 1080}, {2560, 1440}, {3840, 2160}}

func displayConfigDir() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "rakion-recomp")
}

func loadDisplaySettings(dir string) displaySettings {
	defaults := displaySettings{Sound: standardSound, Input: standardInput, Width: 1080, Height: 660, Interface: 100, Quality: 100, ShadowSize: 1024, TextureFilter: trilinear, SmoothModels: true, EnhancedMaterials: true, PlateDisplacement: true, ArenaRelief: defaultArenaRelief, FXAA: true, FieldOfView: defaultFieldOfView}
	p := defaults
	if dir == "" {
		return p
	}
	data, err := os.ReadFile(filepath.Join(dir, "pantalla.json"))
	if errors.Is(err, os.ErrNotExist) {
		return p
	}
	if err == nil {
		err = json.Unmarshal(data, &p)
	}
	if err != nil {
		log.Print(err)
		return defaults
	}
	p.Input = p.Input.checked()
	p.Sound = p.Sound.checked()
	if !slices.Contains(interfaceSizes, p.Interface) {
		p.Interface = 100
	}
	p.selectQuality(0)
	if p.ArenaRelief < 0 || p.ArenaRelief >= len(arenaReliefLabels) {
		p.ArenaRelief = defaultArenaRelief
	}
	if !slices.Contains(cameraFOVs, p.FieldOfView) {
		p.FieldOfView = defaultFieldOfView
	}
	if !slices.Contains(shadowSizes, p.ShadowSize) {
		p.ShadowSize = defaults.ShadowSize
	}
	if !slices.Contains(textureFilters, p.TextureFilter) {
		p.TextureFilter = defaults.TextureFilter
	}
	if p.Width < 760 || p.Height < 520 {
		p.Width, p.Height = defaults.Width, defaults.Height
	}
	return p
}

func (p displaySettings) save(dir string) error {
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return savePreference(dir, "pantalla.json", string(data))
}

// 100% preserves the adaptive layout. Leave enough logical space for
// controls at 120% even in the smallest supported window.
func (p displaySettings) scale(w, h, baseW, baseH float32) float32 {
	// Keep labels legible on a TV or a high-resolution monitor without
	// enlarging the native-resolution world behind them.
	desktop := max(float32(1), min(w/1440, h/850))
	return min(desktop, w/baseW, h/baseH) * float32(p.Interface) / 100
}

// Raylib's automatic Linux fallback tries direct DRM after a failed desktop
// connection. Only use it when explicitly requested by the launcher.
func linuxWindowBackends() []string {
	switch requested := os.Getenv("RAYLIB_PLATFORM"); requested {
	case "wayland", "x11", "drm":
		return []string{requested}
	}
	var backends []string
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		backends = append(backends, "wayland")
	}
	if os.Getenv("DISPLAY") != "" {
		backends = append(backends, "x11")
	}
	return backends
}

func openClientWindow(w, h int, flags uint32, title string) error {
	backends := []string{""}
	if runtime.GOOS == "linux" {
		backends = linuxWindowBackends()
		if len(backends) == 0 {
			return errors.New("No se detectó una sesión gráfica. Abre el juego desde el escritorio de Linux.")
		}
	}
	for _, backend := range backends {
		if backend != "" {
			if err := os.Setenv("RAYLIB_PLATFORM", backend); err != nil {
				return err
			}
		}
		rl.SetConfigFlags(flags)
		rl.InitWindow(int32(w), int32(h), title)
		if rl.IsWindowReady() {
			return nil
		}
	}
	return errors.New("No se pudo abrir la ventana del juego. Comprueba la sesión gráfica y el controlador de OpenGL.")
}

func monitorSize() (int, int) {
	m := rl.GetCurrentMonitor()
	return rl.GetMonitorWidth(m), rl.GetMonitorHeight(m)
}

func (p *displaySettings) resizeWindow() {
	w, h := monitorSize()
	p.Width, p.Height = min(p.Width, max(760, w)), min(p.Height, max(520, h))
	rl.SetWindowSize(p.Width, p.Height)
}

func (p *displaySettings) applyWindowMode() {
	p.resizeWindow()
	if p.Fullscreen && !rl.IsWindowState(rl.FlagBorderlessWindowedMode) {
		rl.ToggleBorderlessWindowed()
		p.Fullscreen = rl.IsWindowState(rl.FlagBorderlessWindowedMode)
	}
}

func cycleIndex(current, step, count int) int { return (current + step + count) % count }

// Shared by gameplay and the wardrobe. UI is drawn after the scene resolve.
type sceneSurface struct {
	queue      frameQueue
	resolution sceneResolution
	target     rl.RenderTexture2D
	fxaa       rl.Shader
}

func (r *sceneSurface) releaseTarget() {
	if r.target.ID != 0 {
		rl.UnloadRenderTexture(r.target)
		r.target = rl.RenderTexture2D{}
	}
}

func (r *sceneSurface) hasFXAA() bool {
	return r.fxaa.ID != 0 && r.fxaa.ID != rl.GetShaderIdDefault()
}

func (r *sceneSurface) close() {
	r.queue.close()
	r.releaseTarget()
	if r.hasFXAA() {
		rl.UnloadShader(r.fxaa)
	}
}

func (r *sceneSurface) draw(p displaySettings, clear rl.Color, draw func()) {
	r.drawIn(p, clear, rl.NewRectangle(0, 0, float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())), draw)
}

func (r *sceneSurface) drawIn(p displaySettings, clear rl.Color, dst rl.Rectangle, draw func()) {
	w, h := int32(dst.Width), int32(dst.Height)
	if w <= 0 || h <= 0 {
		return
	}
	p.Quality = r.quality(p)
	filter := p.FXAA && r.hasFXAA()
	full := dst.X == 0 && dst.Y == 0 && w == int32(rl.GetScreenWidth()) && h == int32(rl.GetScreenHeight())
	if full && p.Quality == 100 && !filter {
		r.releaseTarget()
		draw()
		return
	}
	rw, rh := max(1, w*int32(p.Quality)/100), max(1, h*int32(p.Quality)/100)
	if r.target.Texture.Width != rw || r.target.Texture.Height != rh {
		r.releaseTarget()
		r.target = rl.LoadRenderTexture(rw, rh)
		if rl.IsRenderTextureValid(r.target) {
			rl.SetTextureFilter(r.target.Texture, rl.FilterBilinear)
			rl.SetTextureWrap(r.target.Texture, rl.WrapClamp)
		}
	}
	if !rl.IsRenderTextureValid(r.target) {
		if full {
			draw()
		}
		return
	}
	rl.BeginTextureMode(r.target)
	rl.ClearBackground(clear)
	draw()
	rl.EndTextureMode()
	r.drawTarget(dst, filter)
}

func (r *sceneSurface) drawTarget(dst rl.Rectangle, filter bool) {
	tex := r.target.Texture
	if filter {
		rl.BeginShaderMode(r.fxaa)
	}
	rl.DrawTexturePro(tex, rl.NewRectangle(0, 0, float32(tex.Width), -float32(tex.Height)), dst, rl.Vector2{}, 0, rl.White)
	if filter {
		rl.EndShaderMode()
	}
}

// The paused world does not advance. Reuse the existing off-screen frame
// only while the menu owns it, and only for the same settings and camera.
type optionsPreview struct {
	settings displaySettings
	camera   rl.Camera3D
	dst      rl.Rectangle
	target   uint32
}

type optionsMenu struct {
	music        *titleTrack
	chooseFolder bool
	row          int
	tab          int
	textureScope int
	gameDir      string
	exportDone   <-chan string
	notice       string
	calibration  *stickCalibration
	previewStick int // 0 idle, 1 movement, 2 camera
	preview      optionsPreview
	prepareAt    float64
	prepared     bool
	adjustedView bool
}

const (
	screenModeOption = iota
	resolutionOption
	qualityOption
	interfaceOption
	controlsOption
	lightOption
	shadowOption
	filterOption
	shadingOption
	antialiasOption
	materialsOption
	platesOption
	gpuOption
	terrainOption
	fpsOption
	promptsOption
	fieldOfViewOption
	shoulderOption
)

type optionRow struct {
	key                int
	label, value, hint string
	disabled           bool
}

func choiceLabel(selected bool, on, off string) string {
	if selected {
		return on
	}
	return off
}

func (p displaySettings) generalOptions(s *scene) []optionRow {
	style := promptStyles[max(0, slices.Index(promptStyles, p.PromptStyle))]
	return []optionRow{
		{interfaceOption, "Tamaño de interfaz", fmt.Sprintf("%d %%", p.Interface), "Cambia los menús y los indicadores sin ampliar al personaje.", false},
		{controlsOption, "Controles", choiceLabel(s.controls == classic, "Clásico", "Moderno"), "Elige el esquema de movimiento y combate.", false},
		{promptsOption, "Iconos de controles", style, "En automático se muestran los iconos del dispositivo que usas.", false},
		{fpsOption, "Ver FPS", choiceLabel(p.ShowFPS, "Activado", "Desactivado"), "Muestra los fotogramas por segundo durante la partida.", false},
		{fieldOfViewOption, "Campo de visión", fmt.Sprintf("%d°", p.FieldOfView), "Un ángulo mayor muestra más entorno. El valor inicial es 52°.", false},
		{shoulderOption, "Cámara al hombro", choiceLabel(p.LeftShoulder, "Izquierdo", "Derecho"), "Durante la partida también puedes pulsar la rueda del ratón.", false},
	}
}

func (p displaySettings) graphicsOptions(s *scene) []optionRow {
	resolution := fmt.Sprintf("%d × %d", rl.GetScreenWidth(), rl.GetScreenHeight())
	shadow := "Desactivada"
	if p.ShadowSize > 0 && !p.ClassicLight {
		shadow = fmt.Sprintf("%d × %d", p.ShadowSize, p.ShadowSize)
	}
	aa := "No disponible"
	if s.surface.hasFXAA() {
		aa = choiceLabel(p.FXAA, "FXAA", "Desactivado")
	}
	gpu, gpuHint := "Automática", "Usa la GPU del sistema. Los cambios se aplican al volver a abrir."
	if runtime.GOOS == "windows" {
		gpu, gpuHint = "Elegir en Windows", "Abre la preferencia gráfica de Windows para rakion.exe."
	} else if p.GPU != "" {
		if idx := graphicsIndex(p.GPU); idx >= 0 {
			device := graphicsAdapters()[idx]
			gpu = device.name
			gpuHint = device.kind + " · " + device.name + " · Al volver a abrir."
		} else {
			gpu, gpuHint = "No disponible", "La GPU guardada está desconectada. Se usa la del sistema."
		}
	}
	onlySystem := runtime.GOOS != "windows" && p.GPU == "" && len(graphicsAdapters()) == 1
	noMaterials := p.ClassicLight || s.lights == nil
	relief := p.EnhancedMaterials && !noMaterials
	needMaterials := "Requiere iluminación moderna y materiales mejorados."
	return []optionRow{
		{screenModeOption, "Modo de pantalla", choiceLabel(p.Fullscreen, "Pantalla completa", "Ventana"), "Pantalla completa usa la resolución del monitor.", false},
		{resolutionOption, "Resolución", resolution, choiceLabel(p.Fullscreen, "Cambia a Ventana para elegir otra resolución.", "Tamaño de la ventana en píxeles."), p.Fullscreen},
		{gpuOption, "Tarjeta gráfica", gpu, gpuHint, onlySystem},
		{qualityOption, "Calidad 3D", sceneQualities[p.qualityIndex()].label, "Auto ajusta la resolución 3D según los FPS y conserva el texto nítido.", false},
		{antialiasOption, "Antialiasing", aa, "Suaviza los bordes de la escena 3D sin filtrar la interfaz.", !s.surface.hasFXAA()},
		{lightOption, "Iluminación", choiceLabel(p.ClassicLight, "Clásica", "Moderna"), "La iluminación moderna proyecta sombras y luces de magia.", false},
		{shadowOption, "Sombra del héroe", shadow, choiceLabel(p.ClassicLight, "La sombra requiere iluminación moderna.", "Más resolución perfila mejor la silueta del héroe y su arma."), p.ClassicLight},
		{filterOption, "Filtro de texturas", string(p.TextureFilter), "El filtro anisotrópico conserva el detalle en suelos oblicuos.", false},
		{shadingOption, "Sombreado de modelos", choiceLabel(p.SmoothModels, "Suave", "Plano"), "Suave une la luz entre triángulos. Plano resalta sus caras.", false},
		{materialsOption, "Materiales mejorados", choiceLabel(relief, "Activados", "Desactivados"), choiceLabel(noMaterials, "Los materiales requieren iluminación moderna.", "Activa los materiales del héroe y el relieve del escenario."), noMaterials},
		{terrainOption, "Relieve de escenarios", choiceLabel(relief, arenaReliefLabels[p.ArenaRelief], arenaReliefLabels[0]), choiceLabel(relief, "Profundidad de la lava y de las grietas en suelos y muros.", needMaterials), !relief},
		{platesOption, "Relieve de placas", choiceLabel(relief && p.PlateDisplacement, "Activado", "Desactivado"), choiceLabel(relief, "Relieve de los personajes, sus armas y sus formas Caos.", needMaterials), !relief},
	}
}

// Preview a candidate view without changing the live camera, aim or position.
func (s *scene) optionsCamera(p displaySettings) rl.Camera3D {
	view := *s
	view.leftShoulder, view.fieldOfView = p.LeftShoulder, p.FieldOfView
	if view.onFloor {
		view.mouseLook, view.cameraFollowing = true, false
		view.followCamera(0)
	}
	return view.viewCamera()
}

func (o *optionsMenu) drawPreview(s *scene, p displaySettings, camera rl.Camera3D, dst rl.Rectangle) {
	key := optionsPreview{settings: p, camera: camera, dst: dst, target: s.surface.target.ID}
	if key.target != 0 && key == o.preview && rl.IsRenderTextureValid(s.surface.target) {
		s.surface.drawTarget(dst, p.FXAA && s.surface.hasFXAA())
		return
	}
	// A zero camera requests a fresh view from the selected shoulder.
	// A still preview should not repeat the collision queries every frame.
	if camera.Fovy == 0 {
		camera = s.optionsCamera(p)
	}
	shadow := s.onFloor && s.actorShadow(s.activeActor(), s.playerDrawPos(), s.poseFacing(), camera)
	s.surface.drawIn(p, slate, dst, func() { s.drawWorld(camera, shadow, 0) })
	key.target = s.surface.target.ID
	o.preview = key
	o.prepared = true
}

func (o *optionsMenu) selectTab(tab int) {
	if tab != o.tab {
		o.tab, o.row, o.notice = tab, 0, ""
		o.calibration, o.previewStick, o.prepareAt = nil, 0, 0
	}
}

func (o *optionsMenu) draw(g *gallery, s *scene, dir string, camera rl.Camera3D) (back bool) {
	p := g.settings
	tabs := [...]string{"GENERAL", "GRÁFICOS", "TEXTURAS", "ENTRADA", "SONIDO"}
	// Navigate before preparing a preview, even on the first cold frame.
	previous := rl.IsKeyPressed(rl.KeyTab) && (rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift))
	if previous || rl.IsWindowFocused() && padPressed(rl.GamepadButtonLeftTrigger1) {
		o.selectTab(cycleIndex(o.tab, -1, len(tabs)))
	} else if menuPress(rl.KeyTab, rl.GamepadButtonRightTrigger1) {
		o.selectTab(cycleIndex(o.tab, 1, len(tabs)))
	}
	step := 0
	var setting int
	var preview func(float32)
	var rows []optionRow
	cameraRow := false
	if o.tab == 0 {
		rows = p.generalOptions(s)
		key := rows[o.row].key
		cameraRow = key == fieldOfViewOption || key == shoulderOption
	}
	waiting := false
	if (cameraRow || o.tab == 1 || o.tab == 2) && (s.level != nil || s.actor != nil || len(s.sectors) > 0) {
		// First-use driver setup can be expensive. Let the player pass
		// through Graphics and Textures without starting a 3D render.
		if !o.prepared && camera.Fovy == 0 {
			if o.prepareAt == 0 {
				o.prepareAt = rl.GetTime() + .45
			}
			waiting = rl.GetTime() < o.prepareAt
		}
		preview = func(scale float32) {
			if waiting {
				return
			}
			if cameraRow || o.adjustedView {
				camera = rl.Camera3D{}
			}
			left := max(float32(28), g.width*.035) + 540
			dst := rl.NewRectangle(left*scale, 0, (g.width-left)*scale, g.height*scale)
			dst.Height = min(dst.Height, dst.Width*.8)
			dst.Y = (float32(rl.GetScreenHeight()) - dst.Height) / 2
			o.drawPreview(s, *p, camera, dst)
			rl.DrawLine(int32(dst.X)-1, int32(dst.Y), int32(dst.X)-1, int32(dst.Y+dst.Height), bronze)
		}
	} else {
		o.prepareAt = 0
		o.preview = optionsPreview{}
	}
	action := noTextureAction
	g.frame(preview, func() {
		x, y := max(float32(28), g.width*.035), g.height/2-245
		if preview == nil {
			rl.DrawRectangleGradientH(0, 0, int32(x+760), int32(g.height)+1, rl.Fade(iron, .78), rl.Blank)
		} else if waiting {
			centered(g.body, "Preparando vista 3D…", (g.width+x+540)/2, g.height/2-10, 16, .3, gold)
		}
		tabPrompt.draw(g.width-236, 20, 27, ink)
		lettering(g.body, "Sección", g.width-203, 26, 15, .3, ink)
		horizontalPrompt.draw(g.width-130, 20, 27, ink)
		lettering(g.body, "Ajustar", g.width-97, 26, 15, .3, ink)
		g.panel(x, y, func() {
			lettering(g.body, "PREFERENCIAS    /    CLIENTE LOCAL", 0, 0, 12, 1.6, bronze)
			lettering(g.display, "Opciones", 0, 24, 42, 0, ink)
			for i, label := range tabs {
				if g.button(rl.NewRectangle(float32(i)*102, 86, 94, 33), label, o.tab == i) {
					o.selectTab(i)
				}
			}
			tab := o.tab
			if tab == 4 {
				back = o.drawSound(g, s, dir)
				return
			}
			if tab == 3 {
				back = o.drawInput(g, dir)
				return
			}
			if tab == 2 {
				action, back = o.drawTextures(g)
				return
			}
			if tab == 1 {
				rows = p.graphicsOptions(s)
			} else {
				if rows == nil {
					rows = p.generalOptions(s)
				}
				if g.button(rl.NewRectangle(0, 369, 288, 36), "Elegir carpeta del juego (F)", false) || rl.IsKeyPressed(rl.KeyF) {
					o.chooseFolder = true
				}
			}
			if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
				o.row = cycleIndex(o.row, 1, len(rows))
			}
			if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
				o.row = cycleIndex(o.row, -1, len(rows))
			}
			for i, row := range rows {
				top := float32(129 + i*26)
				if tab == 0 {
					top = float32(140 + i*34)
				}
				tint := ink
				if i == o.row {
					rl.DrawRectangleGradientH(0, int32(top), 502, 25, rl.Fade(bronze, .24), rl.Blank)
					rl.DrawPoly(rl.NewVector2(5, top+13), 4, 4, 0, bronze)
					tint = gold
				}
				if row.disabled {
					tint = dim
				}
				lettering(g.body, row.label, 20, top+4, 16, .4, tint)
				value := row.value
				if row.key == gpuOption {
					value = fittedLabel(g.body, value, 147, 15)
				}
				centered(g.body, value, 385, top+5, 15, .4, tint)
				if row.disabled {
					continue
				}
				if g.button(rl.NewRectangle(271, top, 36, 25), "<", false) {
					o.row, step = i, -1
				}
				if g.button(rl.NewRectangle(463, top, 36, 25), ">", false) {
					o.row, step = i, 1
				}
			}
			selected := rows[o.row]
			if !selected.disabled {
				if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
					step = -1
				} else if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
					step = 1
				}
			}
			setting = selected.key
			hint := selected.hint
			if o.notice != "" {
				hint = o.notice
			}
			lettering(g.body, fittedLabel(g.body, hint, 518, 13), 0, 441, 13, .25, ink)
			back = g.button(rl.NewRectangle(0, 463, 172, 38), "Volver", true, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
		})
	})
	if action != noTextureAction {
		o.textureAction(action, p, s, dir)
	}
	if back || action == toggleCustom || action == reloadCustom {
		o.preview, o.prepareAt = optionsPreview{}, 0
	}
	// Window mode changes reset the GL viewport. Wait until all gallery
	// transforms have been popped and the frame has been presented.
	if step != 0 {
		o.notice = ""
		if err := changeDisplaySetting(p, s, dir, setting, step); err != nil {
			o.notice = "No se pudo guardar la preferencia."
			log.Print(err)
		} else if setting == fieldOfViewOption || setting == shoulderOption {
			// The camera passed in from pause predates these edits.
			o.adjustedView = true
		}
	}
	if back {
		o.adjustedView = false
	}
	return back
}

func changeDisplaySetting(saved *displaySettings, s *scene, dir string, setting, step int) error {
	p := *saved
	switch setting {
	case promptsOption:
		p.PromptStyle = promptStyles[cycleIndex(max(0, slices.Index(promptStyles, p.PromptStyle)), step, len(promptStyles))]
	case screenModeOption:
		if !p.Fullscreen {
			p.Width, p.Height = rl.GetScreenWidth(), rl.GetScreenHeight()
		}
		rl.ToggleBorderlessWindowed()
		p.Fullscreen = rl.IsWindowState(rl.FlagBorderlessWindowedMode)
		if !p.Fullscreen {
			p.resizeWindow()
		}
	case resolutionOption:
		if p.Fullscreen {
			return nil
		}
		w, h := monitorSize()
		var sizes [][2]int
		for _, v := range windowSizes {
			if v[0] <= w && v[1] <= h {
				sizes = append(sizes, v)
			}
		}
		if len(sizes) == 0 {
			return nil
		}
		current := [2]int{rl.GetScreenWidth(), rl.GetScreenHeight()}
		i := slices.Index(sizes, current)
		if i < 0 && step < 0 {
			i = 0
		}
		v := sizes[cycleIndex(i, step, len(sizes))]
		p.Width, p.Height = v[0], v[1]
	case qualityOption:
		p.selectQuality(step)
	case interfaceOption:
		p.Interface = interfaceSizes[cycleIndex(slices.Index(interfaceSizes, p.Interface), step, len(interfaceSizes))]
	case controlsOption:
		return s.toggleControls()
	case lightOption:
		p.ClassicLight = !p.ClassicLight
	case shadowOption:
		if p.ClassicLight {
			return nil
		}
		p.ShadowSize = shadowSizes[cycleIndex(slices.Index(shadowSizes, p.ShadowSize), step, len(shadowSizes))]
	case filterOption:
		p.TextureFilter = textureFilters[cycleIndex(slices.Index(textureFilters, p.TextureFilter), step, len(textureFilters))]
	case shadingOption:
		p.SmoothModels = !p.SmoothModels
	case antialiasOption:
		if !s.surface.hasFXAA() {
			return nil
		}
		p.FXAA = !p.FXAA
	case materialsOption:
		if p.ClassicLight || s.lights == nil {
			return nil
		}
		p.EnhancedMaterials = !p.EnhancedMaterials
	case platesOption:
		if !p.EnhancedMaterials || p.ClassicLight || s.lights == nil {
			return nil
		}
		p.PlateDisplacement = !p.PlateDisplacement
	case gpuOption:
		if runtime.GOOS == "windows" {
			cmd := exec.Command("explorer.exe", "ms-settings:display-advancedgraphics")
			if err := cmd.Start(); err != nil {
				return err
			}
			go cmd.Wait()
			return nil
		}
		adapters := graphicsAdapters()
		i := graphicsIndex(p.GPU)
		next := ""
		if i >= 0 {
			next = adapters[cycleIndex(i, step, len(adapters))].id
		}
		p.GPU = next
	case terrainOption:
		if !p.EnhancedMaterials || p.ClassicLight || s.lights == nil {
			return nil
		}
		p.ArenaRelief = cycleIndex(p.ArenaRelief, step, len(arenaReliefLabels))
	case fpsOption:
		p.ShowFPS = !p.ShowFPS
	case fieldOfViewOption:
		p.FieldOfView = cameraFOVs[cycleIndex(slices.Index(cameraFOVs, p.FieldOfView), step, len(cameraFOVs))]
	case shoulderOption:
		p.LeftShoulder = !p.LeftShoulder
	default:
		return fmt.Errorf("opción de pantalla desconocida")
	}
	if err := p.save(dir); err != nil {
		if setting == screenModeOption && saved.Fullscreen != p.Fullscreen {
			rl.ToggleBorderlessWindowed()
			if !saved.Fullscreen {
				rl.SetWindowSize(p.Width, p.Height)
			}
		}
		return err
	}
	*saved = p
	switch setting {
	case resolutionOption:
		saved.resizeWindow()
	case fieldOfViewOption, shoulderOption:
		s.fieldOfView, s.leftShoulder = p.FieldOfView, p.LeftShoulder
	}
	return nil
}
