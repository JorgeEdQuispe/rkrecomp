// Rakion opens the local desktop client. No network service is required.
package main

import (
	"errors"
	"flag"
	"fmt"
	"image/color"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

var (
	ink   = color.RGBA{R: 237, G: 234, B: 216, A: 255}
	gold  = color.RGBA{R: 227, G: 189, B: 122, A: 255}
	dim   = color.RGBA{R: 170, G: 183, B: 174, A: 255}
	slate = color.RGBA{R: 22, G: 30, B: 30, A: 255}
)

func fileSize(path string) (int64, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return 0, false
	}
	return info.Size(), true
}

func main() {
	game := flag.String("game", os.Getenv("RAKION_GAME_DIR"), "carpeta de la instalación local de Rakion")
	level := flag.String("map", "", "mapa: LevelsSV.xfs v292, WLD para inspección, OBJ/GLB para recorrer")
	arena := flag.String("arena", "Cage", "arena de LevelsSV.xfs: "+strings.Join(arenas[:], ", ")+" (con -simular-cpu o -recorrido-cpu también admite todas)")
	localDuel := flag.Bool("duelo-pc", false, "abrir dos ventanas conectadas para un duelo local")
	serverDuel := flag.Bool("duelo-servidor", false, "mantener una sala de duelo en esta PC sin abrir ventanas")
	joinRoom := flag.Bool("duelo-entrar", false, "entrar al puesto libre de la sala de duelo de esta PC")
	duelRTT := flag.Int("duelo-latencia", 0, "latencia simulada de J2 (0–500 ms, al crear la sala)")
	practice := flag.Bool("practica", false, "abrir la sala de ataques con demostración y hitboxes")
	freePractice := flag.Bool("practica-libre", false, "abrir la sala de pruebas en control manual y sin rival")
	groupPractice := flag.Bool("practica-grupo", false, "abrir la sala con seis blancos alrededor del héroe")
	actor := flag.String("model", "", "personaje: BM v16, OBJ, GLB o paquete ModelsSV.xfs (XFS2)")
	smc := flag.String("smc", "", "ruta del personaje SMC dentro de ModelsSV.xfs (por defecto el mago)")
	layout := flag.String("controles", "", "perfil de controles: moderno o clasico")
	review := flag.String("revisar-materiales", "", "inventariar los atlas de una clase y emitir JSON sin abrir una ventana")
	report := flag.String("informe-materiales", "", "archivo HTML opcional con los bordes detectados")
	trace := flag.String("vectorizar-material", "", "emitir un SVG de relieve a partir de un atlas .tex de jugador (requiere potrace)")
	traceSmith := flag.Bool("vectorizar-herrero", false, "emitir el ZIP de relieves del herrero (requiere Potrace e Inkscape)")
	crowd := flag.Int("multitud-herreros", 0, "visor de carga con los conjuntos v292 normales y Caos (1–10000)")
	arenaLoad := flag.Int("carga-arena", 0, "probar de 1 a 20000 criaturas y personajes en una arena v292")
	combatViews := flag.Int("medir-partida", 0, "simular un combate 5 contra 5 con 1 a 4 cámaras y -medir-fotogramas N")
	cpuCSV := flag.String("simular-cpu", "", "simular partidas de CPU en -arena (o todas) y guardar un CSV nuevo")
	cpuHTML := flag.String("recorrido-cpu", "", "guardar las posiciones, acciones y bajas en un HTML nuevo para verlas sin conexión")
	cpuWatch := flag.String("ver-cpu", "", "ver un combate por código de alineación o del registro, por ejemplo arena-1")
	cpuSet := flag.String("serie-cpu", "", "serie de simulación o recorrido: arena, equipos, duelos, quintetos o código de CPU")
	measure := flag.Int("medir-fotogramas", 0, "medir N fotogramas por vista de multitud, cantidad de rivales o partida y salir")
	gpu := flag.String("gpu", "", "GPU solo para esta ejecución (Linux): auto, integrada, dedicada o selector PCI")
	flag.Parse()
	configDir := displayConfigDir()
	saved := savedInstall(configDir)
	dir := *game
	if dir == "" {
		dir = saved
	}
	dir = rkassets.Locate(dir)
	if *duelRTT < 0 || *duelRTT > 500 || *duelRTT != 0 && !*localDuel && !*serverDuel {
		log.Fatal("usa -duelo-pc o -duelo-servidor con una latencia de ida y vuelta entre 0 y 500 ms")
	}
	duelClient := *localDuel || *joinRoom
	if duelClient || *serverDuel {
		if *serverDuel && duelClient || *localDuel && *joinRoom {
			log.Fatal("elige solo uno: -duelo-pc, -duelo-servidor o -duelo-entrar")
		}
		flag.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "duelo-pc", "duelo-servidor", "duelo-entrar", "duelo-latencia", "game", "gpu", "arena":
			default:
				log.Fatalf("el duelo no admite -%s", f.Name)
			}
		})
		if !*joinRoom {
			arenaID, err := arenaIndex(*arena)
			if err != nil {
				log.Fatal(err)
			}
			ln, err := net.Listen("tcp4", duelAddress)
			if err == nil {
				if err := runDuelServer(ln, dir, *gpu, *duelRTT, arenaID, *localDuel); err != nil {
					log.Fatal(err)
				}
				return
			}
			if *serverDuel {
				log.Fatalf("no se pudo abrir la sala: %v", err)
			}
			log.Printf("No se creó otra sala (%v); entrando como jugador", err)
		}
		*smc = classes[1].body()
	}
	if *freePractice || *groupPractice {
		*practice = true
	}
	display := loadDisplaySettings(configDir)
	if *cpuWatch != "" {
		flag.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "ver-cpu", "game", "gpu":
			default:
				log.Fatalf("el visor de CPU no admite -%s", f.Name)
			}
		})
	}
	if *cpuCSV != "" || *cpuHTML != "" || *cpuSet != "" {
		flag.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "simular-cpu", "recorrido-cpu", "serie-cpu", "game", "gpu":
			case "arena":
				if strings.Contains(*cpuSet, "-") {
					log.Fatal("el código de CPU ya incluye el mapa, omite -arena")
				}
			default:
				log.Fatalf("la simulación de CPU no admite -%s", f.Name)
			}
		})
		if err := selectGraphicsAdapter(display.GPU, *gpu); err != nil {
			log.Fatal(err)
		}
		if err := runCPUSet(dir, *arena, *cpuSet, *cpuCSV, *cpuHTML); err != nil {
			log.Fatal(err)
		}
		return
	}
	activeInput = display.Input
	if *arenaLoad < 0 || *arenaLoad > 20000 || *arenaLoad > 0 && (*crowd != 0 || *practice || *measure < 0) {
		log.Fatal("usa -carga-arena de 1 a 20000 por separado de práctica y multitud")
	}
	if *combatViews != 0 && (*combatViews < 1 || *combatViews > 4 || *measure < 1 || *arenaLoad != 0 || *crowd != 0 || *practice) {
		log.Fatal("usa -medir-partida de 1 a 4 con -medir-fotogramas N, por separado de práctica y multitud")
	}
	arenaTest := *arenaLoad > 0 || *combatViews > 0
	if *crowd != 0 || *measure != 0 && !arenaTest {
		if *crowd < 1 || *crowd > 10000 || *measure < 0 {
			log.Fatal("indica de 1 a 10000 herreros y un número no negativo de fotogramas")
		}
		if err := selectGraphicsAdapter(display.GPU, *gpu); err != nil {
			log.Fatal(err)
		}
		if err := runSmithCrowd(dir, *crowd, *measure, configDir, display); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *traceSmith {
		if err := traceSmithSet(dir, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *trace != "" {
		if err := traceMaterial(dir, *trace, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *review != "" {
		if err := reviewMaterials(dir, *review, *report, os.Stdout); err != nil {
			log.Fatal(err)
		}
		return
	}
	openGallery := !*practice
	if *practice && *smc == "" {
		*smc = classes[2].body()
	}
	explicitArena := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "arena" {
			explicitArena = true
		}
		switch f.Name {
		case "map", "model", "smc", "arena":
			openGallery = false // Explicit scene requests go straight to the viewer.
		}
	})
	if *arenaLoad > 0 && !explicitArena {
		*arena = "Icefield"
	}
	profile, err := initialControls(*layout)
	if err != nil {
		log.Fatal(err)
	}
	selected, err := arenaIndex(*arena)
	if err != nil {
		log.Fatal(err)
	}
	if err := selectGraphicsAdapter(display.GPU, *gpu); err != nil {
		log.Fatal(err)
	}
	title := "Rakion Recomp | Cliente nativo"
	flags := uint32(rl.FlagWindowResizable)
	// Match the first framebuffer to the saved window. On some drivers
	// a resize takes two swaps, clipping the first frames of a scene.
	w, h := min(display.Width, 3840), min(display.Height, 2160)
	if arenaTest && *measure > 0 {
		title, flags = "Rakion · Medición de arena", rl.FlagWindowHidden
		w, h = display.Width, display.Height
	} else if duelClient {
		flags |= rl.FlagWindowAlwaysRun
		w, h = 1080, 660
	}
	if err := openClientWindow(w, h, flags, title); err != nil {
		log.Fatal(err)
	}
	defer rl.CloseWindow()
	uiFont = loadInterfaceFont()
	defer rl.UnloadFont(uiFont)
	loadGamepadMappings(configDir)
	loadPrompts()
	defer rl.UnloadTexture(prompts.texture)
	loadChaosBeads()
	defer rl.UnloadTexture(chaosBeadsTexture)
	rl.SetExitKey(rl.KeyNull) // Esc opens the pause menu; the window close button still exits.
	rl.SetWindowMinSize(760, 520)
	localTextures = textureLibrary{root: configDir, enabled: display.CustomTextures, filter: display.TextureFilter}
	if !duelClient && (!arenaTest || *measure == 0) {
		display.applyWindowMode()
	}
	if !arenaTest {
		rl.SetTargetFPS(60)
	}

	// Only the interactive game needs setup; direct scene tools and servers keep
	// their existing non-interactive startup and explicit path overrides.
	if openGallery && !duelClient && !arenaTest && *game == "" && (saved == "" || validateInstall(saved) != nil) {
		var ok bool
		dir, ok = chooseInstall(configDir, dir, true)
		if !ok {
			return
		}
	}
	archive := "Instalación no detectada. Usa -game para indicar su carpeta."
	track := ""
	if dir != "" {
		modelPack := filepath.Join(dir, "ModelsSV.xfs")
		if _, ok := fileSize(modelPack); ok {
			archive = "Paquetes Xenesis locales detectados."
			if *level == "" && *actor == "" {
				*actor = modelPack
				mapPack := filepath.Join(dir, "LevelsSV.xfs")
				if _, ok := fileSize(mapPack); ok {
					*level = mapPack
				}
			}
		} else {
			info, err := rkassets.InspectArchive(filepath.Join(dir, "Rakion.xfs"))
			switch {
			case err == nil:
				archive = fmt.Sprintf("Rakion.xfs  /  SolFS  /  %d páginas de datos  /  modelos aún sin listar", info.DataPages)
				log.Printf("SolFS: %d páginas; páginas de directorio: %v", info.Pages, info.DirectoryPages)
			case errors.Is(err, os.ErrNotExist):
				archive = "No se encontró Rakion.xfs en la carpeta indicada."
			default:
				archive = "No se pudo leer la estructura SolFS de Rakion.xfs."
				log.Print(err)
			}
		}
		for _, rel := range []string{"SoundsSV/BG_Title.mp3", "SoundsSV/BG/BG_Title.mp3"} {
			path := filepath.Join(dir, rel)
			if _, ok := fileSize(path); ok {
				track = path
				break
			}
		}
		log.Printf("Carpeta del juego: %s", dir)
	}
	sceneVertex, sceneFragment := vertexShader, fragmentShader
	if *arenaLoad > 2048 {
		sceneVertex, sceneFragment = crowdSceneVertex, crowdSceneFragment
	}
	shader := rl.LoadShaderFromMemory(sceneVertex, sceneFragment)
	defer rl.UnloadShader(shader)
	s := scene{controls: profile, arenaIndex: selected, smc: *smc, shader: shader, radius: 5.5, pitch: restingPitch, yaw: .45, target: rl.NewVector3(0, .9, 0)}
	s.lights = newSceneLights(shader)
	s.leftShoulder = display.LeftShoulder
	s.surface.fxaa = rl.LoadShaderFromMemory("", fxaaFragment)
	defer s.surface.close()
	s.filter = display.TextureFilter
	defer s.lights.close()
	if s.smc == "" {
		s.smc = standardMage
	}
	defer func() { s.level.unload(); s.actor.unload() }()
	var players localPlayers
	s.players = &players
	var playerView localPlayerView
	var playerNotice string
	if *combatViews == 0 {
		players, err = readLocalPlayers(configDir)
		if err != nil {
			log.Print(err)
			playerNotice = "Revisa el perfil activo antes de jugar."
		}
		if err := s.loadPlayerSlots(players.directory(players.active)); err != nil {
			log.Print(err)
			playerNotice = "No se pudo leer todo el equipo del perfil."
		}
	}
	asMap := false
	message := ""
	var loadNotice string
	var noticeUntil float64
	load := func(path string, mapSlot bool) {
		if err := s.load(path, mapSlot); err != nil {
			message = "Error: " + err.Error()
		} else {
			asMap = mapSlot
			message = "Cargado: " + filepath.Base(path)
		}
		log.Print(message)
	}
	if *level != "" && !*practice {
		load(*level, true)
	}
	if *actor != "" {
		load(*actor, false)
		if *smc == "" && !duelClient {
			if err := s.restoreOutfit(); err != nil {
				log.Print(err)
			}
		}
	}
	if duelClient {
		if err := s.runPCDuel(display, *gpu); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *combatViews > 0 {
		if err := s.measureBattle(display, *combatViews, *measure); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *arenaLoad > 0 {
		if err := s.runArenaLoad(display, *arenaLoad, *measure); err != nil {
			log.Fatal(err)
		}
		return
	}

	music := titleTrack{path: track}
	defer music.close()
	s.effects = openEffects(dir)
	if s.effects != nil {
		s.effects.settings = &display.Sound
	}
	defer s.effects.close()
	menu := ""
	var heroes *gallery
	s.hudArt = new(battleArt)
	defer s.hudArt.close()
	front := ""
	if s.actor != nil && s.actor.class != nil && s.level != nil && s.level.levelPack != "" && openGallery {
		heroes = newGallery(&s, &display)
		front = "portada"
	}
	defer func() {
		if heroes != nil {
			heroes.close()
		}
	}()
	paused := false
	pauseRow := 0
	moveClass := -1
	movePage := 0
	if *practice {
		if err := s.openPractice(*level); err != nil {
			log.Fatal(err)
		}
		if *groupPractice {
			if err := s.startPracticeGroup("nak"); err != nil {
				log.Fatal(err)
			}
			log.Print("Sala de pruebas: seis blancos")
		} else if *freePractice {
			if err := s.togglePracticeTarget(); err != nil {
				log.Fatal(err)
			}
			log.Print("Sala de pruebas: movimiento libre")
		} else {
			log.Print("Sala de ataques: demostración activa")
		}
	}
	var console gameConsole
	optionsOpen := false
	options := optionsMenu{gameDir: dir, music: &music}
	defer func() {
		if options.exportDone != nil {
			<-options.exportDone
		}
	}()
	mapView := radarMap
	var chat fieldChat
	var journal fieldJournal
	highlight := selected
	lastStage := 0
	var book campaignBook
	var guide *stageGuide
	defer func() { guide.close() }()
	var exhibition *battleExhibition
	defer func() { exhibition.close() }()
	var lab *moveLab
	var replay practiceReplay
	defer func() { lab.close() }()
	var recap *campaignReport
	openStages := func(preferPending bool) {
		book = s.readCampaignBook()
		menu, highlight = "etapas", lastStage
		if preferPending && book.next > 0 {
			highlight = book.next - 1
		}
	}
	var supplies supplyMenu
	var roster []cellTraining
	cellSlot := 0
	cellNotice := ""
	var settleCursor int
	targetFPS := int32(60)
	logConnectedGamepads()
	s.loading = &matchLoad{music: &music, g: heroes}
	if *cpuWatch != "" {
		if heroes == nil {
			log.Fatal("el visor de CPU necesita los paquetes de la v292")
		}
		o := &heroes.mode
		if err := o.loadCPUReference(*cpuWatch); err != nil {
			log.Fatal(err)
		}
		exhibition, err = o.startExhibition(&s)
		if err != nil {
			log.Fatal(err)
		}
		o.exhibitions[o.editor.mode] = *o.editor
		front, heroes.modeIndex = "modos", arenaCard
	}
	for !rl.WindowShouldClose() {
		s.loading.g = heroes
		updatePromptDevice(display.PromptStyle)
		music.update(display.Sound)
		if s.level != nil {
			s.hudArt.use(s.level.levelPack)
		}
		focused := rl.IsWindowFocused()
		frameLimit := int32(60)
		if focused && s.level != nil && (front == "" && menu == "" && !paused && !optionsOpen || guide != nil && guide.manual || lab != nil && lab.manual || exhibition != nil) {
			frameLimit = 120
		}
		goal := 0
		if frameLimit > 60 {
			goal = display.TargetFPS
		}
		s.surface.resolution.begin(goal, rl.GetScreenWidth(), rl.GetScreenHeight())
		if frameLimit != targetFPS {
			rl.SetTargetFPS(frameLimit)
			targetFPS = frameLimit
		}
		s.classicLight = display.ClassicLight
		s.fieldOfView = display.FieldOfView
		s.smoothModels = display.SmoothModels
		s.lights.setShadowSize(display.ShadowSize)
		s.lights.setEnhancedMaterials(display.EnhancedMaterials && !display.ClassicLight, display.PlateDisplacement)
		s.lights.setArenaRelief(display.ArenaRelief)
		if s.filter != display.TextureFilter {
			s.filter = display.TextureFilter
			localTextures.filter = s.filter
			s.actor.setTextureFilter(s.filter)
			s.level.setTextureFilter(s.filter)
			if heroes != nil {
				heroes.stage.setTextureFilter(s.filter)
			}
		}
		if exhibition != nil {
			if exhibition.view(&s, display) {
				if exhibition.toModes {
					heroes.mode.editor = nil
				}
				exhibition.close()
				exhibition = nil
				heroes.notice = ""
				rl.EnableCursor()
			}
			continue
		}
		if replay.open {
			if replay.view(&s, display) {
				replay.close()
				s.mouseLook = false
				settleCursor = 2
			}
			continue
		}
		if replay.n != 0 && (!s.canReview() || !replay.same(&s)) {
			replay = practiceReplay{}
		}
		if lab != nil {
			if lab.view(&s, display) {
				rl.EnableCursor()
				lab.close()
				lab = nil
			}
			continue
		}
		if guide != nil {
			if guide.view(&s, display) {
				rl.EnableCursor()
				guide.close()
				guide = nil
			}
			continue
		}
		if optionsOpen {
			if heroes == nil {
				heroes = newGallery(&s, &display)
			}
			camera := s.lastCamera
			if front != "" {
				camera = rl.Camera3D{}
			}
			if options.draw(heroes, &s, configDir, camera) {
				optionsOpen = false
			}
			if options.chooseFolder {
				options.chooseFolder = false
				start := savedInstall(configDir)
				if start == "" {
					start = dir
				}
				if _, ok := chooseInstall(configDir, start, false); ok {
					options.notice = "Carpeta guardada para el próximo inicio sin -game ni RAKION_GAME_DIR."
				}
			}
			continue
		}
		if front != "" && menu == "" {
			dest := ""
			if front == "portada" {
				if menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
					break
				}
				enter, open, duel, profiles := heroes.cover(players.names[players.active], playerNotice)
				if duel {
					dest = "duelo"
				}
				optionsOpen = open
				if profiles {
					playerView = players.menu(&s)
					front = "jugadores"
				} else if enter {
					front = "heroes"
				}
			} else if front == "jugadores" {
				back, play := playerView.draw(heroes, &players)
				if back {
					front = "portada"
				} else if play {
					previous := players.active
					if err := players.selectPlayer(&s, playerView.selected); err != nil {
						log.Print(err)
						playerView.notice = "No se pudo cambiar de perfil. " + err.Error()
					} else {
						if previous != players.active {
							for i := range heroes.mode.lineups {
								for j := range heroes.mode.lineups[i] {
									heroes.mode.lineups[i][j].profile = 0
								}
							}
							book, lastStage, recap = campaignBook{}, 0, nil
							supplies, roster, cellSlot, cellNotice = supplyMenu{}, nil, 0, ""
							chat, journal, console = fieldChat{}, fieldJournal{}, gameConsole{}
							heroes.profile, heroes.mode.history = profileEditor{}, arenaHistoryView{}
							playerNotice = ""
						}
						front, heroes.overview, heroes.notice = "heroes", nil, ""
					}
				}
			} else if front == "vestuario" {
				if heroes.dress(&s) {
					front = "heroes"
				}
			} else if front == "atributos" {
				if heroes.editProfile(&s) {
					front, heroes.overview = "heroes", nil
				}
			} else if front == "equipo" {
				if heroes.shopEquipment(&s) {
					front, heroes.overview = heroes.market.origin, nil
					heroes.market = gearMarket{}
				}
			} else if front == "historial" {
				if heroes.arenaHistory() {
					front = "modos"
				}
			} else if front == "modos" {
				if heroes.mode.editor != nil {
					if heroes.editLineup(&s) {
						exhibition, err = heroes.mode.startExhibition(&s)
						heroes.notice = ""
						if err != nil {
							heroes.notice = err.Error()
							log.Print(err)
						}
					}
				} else {
					dest = heroes.selectMode()
				}
			} else {
				dest = heroes.selectHero(&s)
			}
			switch dest {
			case "historial":
				front, heroes.notice = dest, ""
				heroes.mode.history = arenaHistoryView{}
				if heroes.overview == nil {
					h := s.readCampaignHistory(withRounds)
					heroes.overview = &h
				}
			case "heroes", "modos", "atributos":
				front, heroes.notice = dest, ""
				if dest == "atributos" {
					_, heroes.profile.gear = s.campaignBuild()
				}
			case "duelo":
				exe, err := os.Executable()
				if err == nil {
					child := exec.Command(exe, heroes.duelArgs(dir, *gpu)...)
					child.Stdout, child.Stderr = os.Stdout, os.Stderr
					err = child.Start()
					if err == nil {
						return
					}
				}
				front, heroes.notice = "modos", "No se pudo abrir el duelo: "+err.Error()
				log.Print(heroes.notice)
			case "tienda", "criaturas":
				if dest == "tienda" {
					err = supplies.open(&s, true)
				} else {
					roster, err = s.cellCatalog()
				}
				if err != nil {
					heroes.notice = err.Error()
				} else {
					menu, highlight, cellNotice = dest, 0, ""
					heroes.notice = ""
				}
			case "opciones":
				optionsOpen = true
			case "equipo":
				a, err := s.openArmory()
				if err != nil {
					heroes.notice = err.Error()
				} else {
					heroes.market = gearMarket{armory: a, origin: front}
					heroes.market.focusSlot(0)
					front, heroes.notice = dest, ""
				}
			case "vestuario":
				if err := s.loadWardrobe(); err != nil {
					heroes.notice = err.Error()
				} else {
					heroes.sets = costumeSets(s.actor.class, s.wardrobe)
					heroes.wardrobeCategory(&s, -1)
					front = "vestuario"
				}
			case "portada":
				front = "portada"
			case "etapas":
				openStages(true)
			case "guia-tutorial":
				guide, err = newLessonGuide(&s, heroes.mode.lesson == practiceTemple)
				heroes.notice = ""
				if err != nil {
					heroes.notice = err.Error()
				}
			case "movimientos":
				lab, err = newMoveLab(&s, &heroes.mode.targets[heroes.mode.target], false)
				heroes.notice = ""
				if err != nil {
					heroes.notice = err.Error()
				}
			case "arena", "practica", "prueba-mando":
				if dest == "arena" {
					err = heroes.enterArena(&s)
				} else {
					err = heroes.enterLesson(&s)
					if err == nil && dest == "prueba-mando" {
						s.startPadTrial()
					}
				}
				if err != nil {
					heroes.notice = err.Error()
					log.Print(err)
				} else {
					front, heroes.notice, loadNotice = "", "", ""
					mapView = radarMap
				}
			}
			continue
		}
		if recap != nil && recap.level != s.level {
			recap = nil
		}
		if ended, _ := s.level.campaignResult(); ended && front == "" && menu == "" && !paused && !console.open {
			if recap == nil {
				if w := s.level.waves; w != nil && w.battle != nil {
					if err := w.battle.saveRound(&s); err != nil {
						log.Print(err)
					}
					if heroes != nil {
						heroes.overview = nil
					}
				}
				recap = s.stageReport()
				if recap.id > 0 {
					lastStage = recap.id - 1
					if heroes != nil {
						heroes.overview = nil
					}
				}
			}
			if s.mouseLook {
				rl.EnableCursor()
				s.mouseLook = false
			}
			choice := recap.draw(&s, display)
			var loadErr error
			switch choice {
			case reportWait:
			case reportPause:
				paused, pauseRow = true, 0
			case reportStages, reportCurrent:
				openStages(choice == reportStages && recap.saved)
			case reportArenas:
				menu, highlight = "arenas", s.arenaIndex
			case reportArena:
				loadErr = s.nextArena()
			case reportModes:
				// Leave the concluded run before enabling the gallery. Its
				// combat state would keep the wardrobe and cell slots locked.
				loadErr = s.nextArena()
				if loadErr == nil && heroes != nil {
					front, heroes.notice, heroes.overview = "modos", "", nil
				}
			case reportRematch:
				loadErr = s.restartRun()
			case reportTemple:
				loadErr = s.enterTutorial(true)
			case reportSave:
				if err := recap.retrySave(&s); err != nil {
					recap.notice = "El guardado volvió a fallar. Revisa la carpeta de progreso antes de salir."
					log.Print(err)
				} else {
					recap = s.stageReport()
				}
			default:
				loadErr = s.repeatStage(choice)
				if loadErr == nil {
					lastStage = choice - 1
				}
			}
			if loadErr != nil {
				recap.notice = loadErr.Error()
				log.Print(loadErr)
			} else if choice > 0 || choice == reportArena || choice == reportRematch || choice == reportModes || choice == reportTemple {
				mapView, s.showHitboxes = radarMap, false
			}
			continue
		}
		fieldInput := s.onFloor && s.actor != nil && !s.showSector && front == "" && menu == "" && !paused && moveClass < 0 && !console.open
		mapFrame := mapView == tacticalMap
		chatFrame := false
		if fieldInput && !mapFrame {
			var msg string
			var squad *arenaBattle
			if m := s.level.waves; m != nil {
				squad = m.battle
			}
			chat.squad = squad.canOrder()
			key := int32(rl.KeyEnter)
			if s.splitRound() != nil {
				key = rl.KeyR
			}
			chatFrame, msg = chat.input(key, rl.GamepadButtonRightFaceRight, s.hostPadPressed)
			chat.record("Tú", msg, rl.GetTime())
			if msg != "" && chat.squad {
				chat.record("Equipo azul", squad.issueOrder(msg), rl.GetTime())
			}
		}
		if fieldInput && !chatFrame && focused && s.level.minimap.texture.ID != 0 {
			if s.toggleLocalMap(&mapView) {
				mapFrame = true
			} else if mapFrame && s.hostPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight) {
				mapView = radarMap
			}
		}
		openingConsole := !chatFrame && !mapFrame && front == "" && menu == "" && moveClass < 0 && console.readInput()
		if openingConsole {
			if heroes == nil {
				heroes = newGallery(&s, &display)
			}
			rl.EnableCursor()
			s.mouseLook = false
			if s.level != nil {
				s.level.duel.cancelDraw()
				s.level.duel.chargeTime = 0
				s.level.duel.resetChain()
				s.level.cast.charging = noSpell
			}
		}
		// Consume the closing key in the console too: Esc must not pause
		// twice, nor should Tab toggle the minimap while completing text.
		consoleFrame := console.open
		if consoleFrame {
			if msg := console.edit(&s, openingConsole); msg != "" {
				loadNotice, noticeUntil = msg, rl.GetTime()+3
			}
		} else if !chatFrame && !mapFrame {
			if front == "" && menu == "" && (rl.IsKeyPressed(rl.KeyEscape) || focused && padPressed(rl.GamepadButtonMiddleRight)) {
				if moveClass >= 0 {
					moveClass = -1
				} else {
					paused = !paused
					pauseRow = 0
				}
			}
			if front == "" && !paused && s.level != nil && s.level.levelPack != "" {
				if menu == "" && s.hostPress(rl.KeyH, rl.GamepadButtonMiddleLeft) && s.level.canShop() && s.actor != nil && s.actor.class != nil {
					if heroes == nil {
						heroes = newGallery(&s, &display)
					}
					front, heroes.notice = "heroes", ""
					rl.EnableCursor()
					s.mouseLook = false
					continue
				}
				requested := ""
				if m := s.level.waves; m != nil && m.tutorial != nil {
					if menu == "" && s.hostPress(rl.KeyI, rl.GamepadButtonMiddleLeft) {
						loadNotice, err = m.summon(&s, 1)
						if err != nil {
							loadNotice = err.Error()
						}
						noticeUntil = rl.GetTime() + 3
					}
				} else if req := s.requestedBag(); req.seat >= 0 {
					battle := s.level.waves != nil && s.level.waves.battle != nil
					if menu != "mochila" && !battle {
						if err := supplies.openBag(&s, req); err != nil {
							log.Print(err)
						}
					}
					if menu != "mochila" || battle || !supplies.local || supplies.owner == req {
						requested, highlight = "mochila", 0
					}
				}
				if rl.IsKeyPressed(rl.KeyF1) {
					requested = "arenas"
					highlight = s.arenaIndex
				}
				if rl.IsKeyPressed(rl.KeyF10) {
					requested = "etapas"
				}
				if rl.IsKeyPressed(rl.KeyI) && s.level.canShop() {
					if menu == "tienda" {
						requested = "tienda"
					} else {
						if err := supplies.open(&s, true); err != nil {
							loadNotice, noticeUntil = err.Error(), rl.GetTime()+5
						} else {
							requested, highlight = "tienda", 0
						}
					}
				}
				if rl.IsKeyPressed(rl.KeyK) && s.level.canShop() {
					if menu == "criaturas" {
						requested = "criaturas"
					} else if roster, err = s.cellCatalog(); err != nil {
						loadNotice, noticeUntil = err.Error(), rl.GetTime()+5
					} else {
						requested, highlight, cellNotice = "criaturas", 0, ""
					}
				}
				if requested != "" {
					if menu == requested {
						menu = ""
					} else if requested == "etapas" {
						openStages(false)
					} else {
						menu = requested
					}
				}
			}
			capture := s.onFloor && !paused && menu == "" && focused
			if capture != s.mouseLook {
				s.mouseLook = capture
				if !capture && s.level != nil {
					s.level.duel.cancelDraw()
					s.level.duel.chargeTime = 0
					s.level.duel.resetChain()
					s.level.cast.charging = noSpell
				}
				if capture {
					s.jumpTaps = 0
					rl.DisableCursor()
					// Ignore both the old desktop delta and the cursor warp
					// reported by the next event poll after recapture.
					settleCursor = 2
				} else {
					rl.EnableCursor()
				}
			}
			if paused {
				resume, quit, open, leave, restart, review := pauseMenu(&s, heroes, display, &moveClass, &movePage, &pauseRow, replay.ready(&s))
				if review {
					replay.start(&s)
					continue
				}
				optionsOpen = open
				if restart {
					paused = false
					if err := s.restartRun(); err != nil {
						loadNotice, noticeUntil = err.Error(), rl.GetTime()+6
					} else {
						mapView, s.showHitboxes, loadNotice = radarMap, false, ""
					}
				}
				if leave {
					paused = false
					if err := s.selectArena(s.arenaIndex); err != nil {
						loadNotice, noticeUntil = err.Error(), rl.GetTime()+6
					} else {
						if heroes == nil {
							heroes = newGallery(&s, &display)
						}
						front, heroes.notice, loadNotice = "heroes", "", ""
						s.showHitboxes = false
						rl.EnableCursor()
					}
				}
				if quit {
					break
				}
				if resume {
					paused = false
				}
				continue
			}
			if menu != "" {
				if menu == "etapas" {
					confirm, back, watch := book.selectMission(&s, heroes, display, &highlight)
					if back || front != "" && rl.IsKeyPressed(rl.KeyF10) {
						menu = ""
					} else if watch {
						rl.EnableCursor()
						players := 1
						if book.party != nil {
							players = book.briefs[highlight].players
						}
						guide, err = newStageGuide(&s, highlight+1, players, s.guideHero(players))
						if err != nil {
							book.loadError = err.Error()
							log.Print(err)
						}
					} else if confirm {
						var slots partyLineup
						if book.party != nil {
							slots = book.party.draft
						}
						if err := s.enterParty(highlight+1, slots); err != nil {
							book.loadError = err.Error()
							log.Print(err)
						} else {
							lastStage, menu, front, mapView = highlight, "", "", radarMap
							s.showHitboxes = false
						}
					}
					continue
				}
				if menu == "criaturas" {
					if len(roster) == 0 {
						menu = ""
						continue
					}
					if s.cellBook(heroes, display, roster, &highlight, &cellSlot, &cellNotice) {
						menu = ""
					}
					continue
				}
				if menu == "mochila" && s.level.waves != nil && s.level.waves.battle != nil {
					done, slot := s.level.waves.battle.inventory(&s, display, &highlight)
					if slot > 0 {
						loadNotice, err = s.level.waves.summon(&s, slot)
						if err != nil {
							loadNotice = err.Error()
							log.Print(err)
						}
						noticeUntil = rl.GetTime() + 3
					}
					if done {
						menu = ""
					}
					continue
				}
				if heroes == nil {
					heroes = newGallery(&s, &display)
				}
				if menu == "arenas" {
					confirm, back := selectArenaMenu(heroes, display, &highlight)
					if back {
						menu = ""
					} else if confirm {
						if err := s.selectArena(highlight); err != nil {
							loadNotice, noticeUntil = err.Error(), rl.GetTime()+6
							log.Print(err)
						}
						menu = ""
					}
					continue
				}
				action := supplies.draw(s.localView(supplies.owner.seat), heroes, display)
				switch action {
				case supplyIdle:
					continue
				case supplyBack:
					menu = ""
					continue
				case supplyStages:
					openStages(false)
					continue
				case supplyDrink:
					loadNotice = supplies.drink(&s)
				case supplyArena:
					if err := s.selectArena(s.arenaIndex); err != nil {
						loadNotice = err.Error()
					} else {
						loadNotice = s.mapName
					}
				case supplySummon:
					loadNotice, err = supplies.summon(&s)
					if err != nil {
						loadNotice = err.Error()
						log.Print(err)
					}
				}
				if supplies.owner.seat > 0 {
					c := &s.level.waves.party.seats[supplies.owner.seat].controls
					c.message, c.until = loadNotice, s.level.waves.elapsed+3
					loadNotice = ""
				}
				noticeUntil = rl.GetTime() + 3
				menu = ""
				continue
			}
			if s.effects != nil && rl.IsKeyPressed(rl.KeyV) {
				loadNotice, noticeUntil = s.effects.toggleMute(), rl.GetTime()+1.6
			}
			if rl.IsKeyPressed(rl.KeyF9) {
				err := s.toggleControls()
				loadNotice = "Controles: " + string(s.controls)
				if err != nil {
					loadNotice += " (no se guardó el perfil)"
					log.Print(err)
				}
				noticeUntil = rl.GetTime() + 3
			}
			if id := stageShortcut(); id != 0 && s.splitRound() == nil {
				if err := s.enterStage(id); err != nil {
					loadNotice, noticeUntil = err.Error(), rl.GetTime()+6
					log.Print(err)
				} else {
					lastStage = id - 1
				}
			}
			if rl.IsKeyPressed(rl.KeyNine) && replay.ready(&s) {
				replay.start(&s)
				rl.EnableCursor()
				rl.PollInputEvents()
				continue
			}
			if rl.IsKeyPressed(rl.KeyZ) && s.level != nil && s.level.practiceFloor {
				group := s.level.waves != nil && s.level.waves.formation != nil
				lab, err = newMoveLab(&s, s.level.lastTarget, group)
				if err == nil {
					rl.EnableCursor()
					s.mouseLook = false
					continue
				}
				loadNotice, noticeUntil = err.Error(), rl.GetTime()+4
			}
			if rl.IsKeyPressed(rl.KeySeven) && s.level != nil && s.level.practiceFloor && !s.level.duel.active && s.level.waves == nil && s.actor != nil && s.actor.class != nil {
				if s.checkingPad() == nil {
					s.startPadTrial()
				} else {
					s.endPadTrial()
				}
			}
			if rl.IsKeyPressed(rl.KeySix) && s.level != nil && s.level.practiceFloor {
				s.endPadTrial()
				if err := s.togglePracticeFormation(); err != nil {
					loadNotice, noticeUntil = err.Error(), rl.GetTime()+4
				}
			}
			if (rl.IsKeyPressed(rl.KeyF3) || s.checkingPad() != nil && padPressed(rl.GamepadButtonLeftTrigger2)) && s.actor != nil && s.actor.actorPack != "" && !s.level.inStage() {
				if err := s.nextClass(); err != nil {
					loadNotice, noticeUntil = err.Error(), rl.GetTime()+4
					log.Print(err)
				}
			}
			if s.checkingPad() == nil && s.hostPress(rl.KeyQ, rl.GamepadButtonRightFaceLeft) {
				s.switchWeapon()
			}
			if rl.IsKeyPressed(rl.KeyL) && s.level != nil && s.level.canShop() && s.actor != nil && s.actor.class != nil {
				step := 1
				if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) {
					step = -1
				}
				loadNotice, err = s.cycleOutfit(step)
				if err != nil {
					loadNotice = err.Error()
				}
				noticeUntil = rl.GetTime() + 3
			}
			if rl.IsKeyPressed(rl.KeyF2) && s.level != nil && s.level.levelPack != "" {
				if err := s.nextArena(); err != nil {
					s.level.duel.message = err.Error()
					log.Print(err)
				}
			}
			cellControl := s.level != nil && s.level.waves != nil && s.level.waves.formation == nil && (rl.IsKeyDown(rl.KeyLeftControl) || s.level.waves.tutorial != nil)
			potionControl := s.level.hasBag() && !rl.IsKeyDown(rl.KeyLeftControl)
			if cellControl {
				for i, key := range [...]int32{rl.KeyOne, rl.KeyTwo, rl.KeyThree} {
					if !rl.IsKeyPressed(key) {
						continue
					}
					notice, err := s.level.waves.summon(&s, i+1)
					if err != nil {
						notice = err.Error()
						log.Print(err)
					}
					loadNotice, noticeUntil = notice, rl.GetTime()+3
				}
			} else if potionControl {
				if slot := pressedPotionSlot(); slot >= 0 {
					loadNotice, noticeUntil = s.usePotion(s.potionSlots[slot]), rl.GetTime()+3
				}
			} else if s.level.inStage() {
				// Battle and tutorial controls own the number keys in these modes.
			} else if rl.IsKeyPressed(rl.KeyOne) {
				asMap = true
				s.focusSlot(true)
			} else if rl.IsKeyPressed(rl.KeyTwo) {
				asMap = false
				s.focusSlot(false)
			}
			if rl.IsFileDropped() {
				for _, path := range rl.LoadDroppedFiles() {
					ext := strings.ToLower(filepath.Ext(path))
					load(path, ext == ".wld" || strings.EqualFold(filepath.Base(path), "LevelsSV.xfs") || (ext != ".bm" && ext != ".xfs" && asMap))
				}
			}
			if s.showSector && len(s.sectors) > 1 && rl.IsKeyPressed(rl.KeyTab) {
				s.sector = (s.sector + 1) % len(s.sectors)
				s.frameSector()
			} else if !fieldInput && s.onFloor && rl.IsKeyPressed(rl.KeyTab) {
				if mapView == radarMap {
					mapView = hiddenMap
				} else {
					mapView = radarMap
				}
			}
			if rl.IsKeyPressed(rl.KeyR) && s.level != nil && s.level.waves == nil {
				replay = practiceReplay{}
				s.spawn()
			}
			if rl.IsKeyPressed(rl.KeyM) && track != "" && s.splitRound() == nil {
				loadNotice = "Música detenida."
				if err := music.toggle(display.Sound); err != nil {
					loadNotice = err.Error()
				} else if music.playing {
					loadNotice = "Música activada."
				}
				noticeUntil = rl.GetTime() + 1.6
			}
		}
		rl.BeginDrawing()
		background := slate
		if s.level != nil && s.level.practiceFloor {
			background = rl.NewColor(104, 104, 104, 255)
		}
		rl.ClearBackground(background)
		width, height := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
		if s.level != nil || s.actor != nil || len(s.sectors) > 0 {
			var camera rl.Camera3D
			dt := rl.GetFrameTime()
			if consoleFrame || chatFrame || mapFrame || !focused {
				// Releasing the cursor is an input change. Keep exactly
				// the camera that was rendered, including the aim blend.
				camera = s.lastCamera
				if camera.Fovy == 0 {
					camera = s.viewCamera()
				}
				dt = 0
			} else {
				camera = s.updateCamera(settleCursor == 0)
				if s.canReview() {
					replay.capture(&s, dt, livePracticeInput(&s), camera)
				}
				s.lastCamera = camera
				settleCursor = max(0, settleCursor-1)
				if display.LeftShoulder != s.leftShoulder {
					display.LeftShoulder = s.leftShoulder
					if err := display.save(configDir); err != nil {
						log.Print(err)
					}
				}
			}
			s.listenField(camera)
			if !s.showSector {
				if event := s.level.advanceSky(dt); event != "" && rl.GetTime() >= noticeUntil {
					loadNotice, noticeUntil = event, rl.GetTime()+5
				}
			}
			shadow := s.onFloor && s.actorShadow(s.activeActor(), s.playerDrawPos(), s.poseFacing(), camera)
			if split := s.splitRound(); split != nil && !s.showSector && s.noclip == nil {
				s.drawSplitWorld(display, background, shadow, dt, mapView, &s.surface, height)
				if fieldInput {
					journal.update(&chat, &s, rl.GetTime())
					if mapView == tacticalMap {
						scale := min(display.scale(float32(width), float32(height), 1000, 590), float32(width)/860, float32(height)/465)
						if scale > 0 {
							rl.BeginMode2D(rl.Camera2D{Zoom: scale})
							view := s.localView(split.mapSeat)
							s.level.minimap.draw(view, int32(float32(width)/scale), int32(float32(height)/scale), mapView)
							rl.EndMode2D()
						}
					} else if chat.open || rl.GetTime() < max(noticeUntil, chat.until) {
						panel := localPanels(width, height, s.localCount())[0]
						if scale := splitScale(display, panel); scale > 0 {
							rl.BeginMode2D(rl.Camera2D{Zoom: scale})
							w, h := int32(panel.Width/scale), int32(panel.Height/scale)
							if chat.open {
								chat.draw(16, h/2+105, "LOCAL")
							} else if loadNotice != "" && rl.GetTime() < noticeUntil {
								hudChip(fittedLabel(uiFont, loadNotice, float32(w-50), 14), 15, 110, 14, gold)
							} else {
								chat.draw(16, h-166, "LOCAL")
							}
							rl.EndMode2D()
						}
					}
				}
				if console.open {
					console.draw(heroes.body, display)
				}
				s.surface.present()
				continue
			}
			s.surface.draw(display, background, func() { s.drawWorld(camera, shadow, dt) })
			if ended, _ := s.level.campaignResult(); ended {
				s.surface.present()
				continue
			}
			if !consoleFrame && !s.showSector && s.noclip == nil {
				s.drawSight(camera, display.scale(float32(width), float32(height), 1200, 660))
			}
		} else {
			rl.DrawRectangleGradientV(0, 0, width, height, slate, color.RGBA{R: 41, G: 47, B: 43, A: 255})
			y := height/2 - 96
			rl.DrawText("ARCHIVO LOCAL    /    01", 42, y, 16, gold)
			rl.DrawText("Recursos de Rakion", 40, y+34, 44, ink)
			rl.DrawText(archive, 42, y+100, 19, dim)
			rl.DrawText("Arrastra un personaje .bm o un mundo .wld sueltos a esta ventana.", 42, y+146, 18, ink)
			rl.DrawText("Para recorrer una escena exportada, elige 1 y arrastra su .obj o .glb.", 42, y+172, 18, ink)
		}
		// Fit overlays independently of the 3D target.
		scale := display.scale(float32(width), float32(height), 1200, 660)
		if scale <= 0 {
			s.surface.present()
			continue
		}
		width, height = int32(float32(width)/scale), int32(float32(height)/scale)
		rl.BeginMode2D(rl.Camera2D{Zoom: scale})
		combatHUD := s.onFloor && s.actor != nil && !s.showSector
		if combatHUD && !console.open {
			s.drawRivalHUD(s.lastCamera, scale, width, height)
			if s.checkingPad() == nil {
				s.drawCombatHUD(width, height)
			}
			if trial := s.checkingPad(); trial != nil {
				trial.draw(&s, width, height)
			} else if s.level.practiceFloor {
				s.drawPracticeMeasures(height)
			}
		}
		location := "Rakion  /  Archivo local"
		if s.onFloor {
			location = s.mapName
		}
		if s.noclip != nil {
			location += "  /  Noclip   ·   Pulsa salto 3 veces para salir"
		}
		if display.ShowFPS {
			location += "   ·   " + s.surface.fpsText()
		}
		if s.onFloor && s.level.inStage() && s.noclip == nil {
			// The mission header already names the map. Keep telemetry
			// above the minimap rather than repeating the archive name.
			if display.ShowFPS {
				fps := s.surface.fpsText()
				hudInscription(fps, width-textWidth(fps, 13)-22, 12, 13, hudMetal)
			}
		} else if combatHUD {
			hudInscription(location, 20, 15, 15, gold)
		} else {
			hudChip(location, 20, 15, 16, gold)
		}
		if s.showHitboxes && combatHUD && !console.open && s.checkingPad() == nil {
			x := int32(20)
			for _, key := range [...]struct {
				label string
				tint  rl.Color
			}{
				{"Héroe / aliado", rl.Lime}, {"Rival", rl.SkyBlue}, {"Arma / mira", rl.Gold}, {"Ataque", rl.Orange}, {"Contacto", rl.White}, {"Peligro", rl.Red}, {"Interacción", rl.Violet},
			} {
				hudChip(key.label, x, 45, 13, key.tint)
				x += textWidth(key.label, 13) + 23
			}
		}
		musicLabel := "Sin tema de título"
		if track != "" {
			musicLabel = "[M] Activar música"
		}
		if music.playing {
			musicLabel = "[M] Detener música"
		}
		if s.effects != nil {
			soundState := "Sonido"
			if s.effects.muted {
				soundState = "Sin sonido"
			}
			musicLabel = "[V] " + soundState + "   |   " + musicLabel
		}
		if !combatHUD {
			hudChip(musicLabel, width-textWidth(musicLabel, 14)-40, 15, 14, ink)
		}
		if mapView == radarMap && s.onFloor && s.level.minimap.texture.ID != 0 {
			s.level.minimap.draw(&s, width, height, mapView)
		}
		if s.onFloor && s.level.waves != nil {
			s.level.waves.hud(&s, width, height)
		} else if s.onFloor && s.level.tower != nil {
			s.level.tower.hud(&s)
		} else if s.onFloor && s.level.enemyPack != "" && s.actor != nil {
			if s.checkingPad() != nil {
				// The live controller view supplies its own controls.
			} else if s.level.practiceFloor && !s.level.duel.active {
				hudChip("Movimiento libre   ·   7  Mando   ·   N  Blanco   ·   F3  Clase   ·   Z  Movimientos   ·   9  Repetición", 20, 73, 16, gold)
			} else {
				s.drawArenaOrders(width)
			}
		}
		slot := "[2] Personaje"
		if asMap {
			slot = "[1] Mapa"
		}
		status := "Destino de OBJ/GLB: " + slot + "   |   1 Mapa   2 Personaje"
		if s.showSector {
			status = fmt.Sprintf("%s  |  sector %d/%d en líneas  |  Tab: cambiar sector", s.mapName, s.sector+1, len(s.sectors))
		} else if s.onFloor {
			status = ""
			if items := s.level.activeItems(); len(items.placements) > 0 {
				status = fmt.Sprintf("Objetos de salud: %d/%d", items.collected, len(items.placements))
				if s.level.duel.challenge {
					status += " (+25 vida)"
				}
			}
		} else if s.level != nil {
			status = s.mapName + "  |  Vista orbital: no se encontró un suelo de inicio"
		}
		if !console.open {
			statusY := height - 72
			if combatHUD {
				statusY = height - 96
			}
			if combatHUD {
				if status != "" {
					hudInscription(status, 20, statusY, 13, hudMetal)
				}
			} else {
				hudChip(status, 20, statusY-3, 17, ink)
			}
		}
		controls := "Esc  ·  Pausa y controles"
		if s.level != nil && s.level.levelPack != "" {
			if s.level.canShop() {
				controls = "H  Héroes     K  Criaturas     I  Pociones     Esc  Pausa"
			}
		}
		if !combatHUD {
			hudChip(controls, width-textWidth(controls, 14)-40, height-39, 14, ink)
		}
		detail := message
		if s.actor != nil && s.actor.motion != nil && !s.showSector {
			motion := s.actor.motion
			detail = fmt.Sprintf("%s   |   Izq/Der: animación   P: pausa", motion.play.Name())
			if motion.paused {
				detail += "   [pausa]"
			}
			if s.actor.class != nil {
				name := s.actor.class.label
				if gear := s.activeActor().gear(); gear != nil {
					name += " / " + gear.label
				}
				keys := "F3: clase   Q: arma"
				if s.level.inStage() {
					keys = "Q: arma"
				}
				detail = name + "   ·   " + keys
				if combatHUD {
					detail = ""
				}
				if s.activeActor() != s.actor {
					keys = "R1: combo   Mantén y suelta R2: carga"
					switch s.actor.class.id {
					case "mage":
						keys = "R1: proyección   Mantén R2: doble fuego   R1 + R2 o X: plegaria"
					case "battlebow":
						keys = "Mantén R1: tiro rápido   Mantén R2: abanico   R1 + R2: giro"
					case "swordman":
						keys += "   R1 + R2: tres estocadas"
					case "blacksmith":
						keys += "   R1 + R2: giro con avance"
					case "ninja":
						keys = "R1: combo   Mantén y suelta R2: dos salvas   R1 + R2: Fénix"
					}
					detail = fmt.Sprintf("%s   ·   Chaos %.0f s   ·   %s", name, s.level.chaosTime(), keys)
				}
			}
		}
		if rl.GetTime() < noticeUntil {
			detail = loadNotice
		}
		if s.onFloor && s.level.duel.chaos.charge > 0 {
			held := s.level.duel.chaos.charge
			detail = fmt.Sprintf("Caos · Cargando %d%%", int(held/chaosChargeTime*100))
			if held >= chaosChargeTime {
				detail = "Golpe listo · Suelta R2 o el clic derecho"
			}
		} else if s.onFloor && s.level.duel.chargeTime >= chargeHoldDelay && s.actor != nil && s.actor.motion != nil {
			duration := s.actor.motion.play.ClipTime("Swing_Draw")
			held := s.level.duel.chargeTime - chargeHoldDelay
			if s.shurikenEquipped() {
				duration = .7
				held = s.level.duel.chargeTime
			}
			detail = fmt.Sprintf("Golpe cargado: %.1f / %.1f s", held, duration)
			if held >= duration {
				detail = "Golpe listo: suelta R2 o el clic derecho"
			}
		} else if s.onFloor && s.level.cast.charging == fireBall {
			detail = fmt.Sprintf("Bola de fuego: %.1f / 2.0 s", s.level.cast.held)
			if s.level.cast.held >= 2 {
				detail = "Bola de fuego lista: suelta para disparar"
			}
		} else if s.onFloor && s.level.cast.charging == magicBomb {
			detail = fmt.Sprintf("Carga de la bomba: %.0f%%   |   Suelta el clic para lanzar", 50*s.level.cast.held)
		} else if s.usingSight() && s.actor.gear().clipPrefix == "Mace" && s.level.cast.fireWait > 0 {
			detail = fmt.Sprintf("Recarga de bola de fuego: %.1f s", s.level.cast.fireWait)
		}
		if !console.open {
			if combatHUD {
				if detail != "" {
					hudInscription(detail, (width-textWidth(detail, 14))/2, height-vitalOriginFromBottom-5, 14, ink)
				}
			} else {
				hudChip(detail, 20, height-39, 14, ink)
			}
		}
		if fieldInput {
			journal.update(&chat, &s, rl.GetTime())
			bottom := height - 102
			if s.level.supplies.active(s.level.missionTime()) {
				bottom -= 30
			}
			if s.level.practiceFloor {
				bottom = height - 246
			}
			chat.draw(20, bottom, "LOCAL")
		}
		if mapView == tacticalMap && fieldInput {
			s.level.minimap.draw(&s, width, height, mapView)
		}
		rl.EndMode2D()
		if console.open {
			console.draw(heroes.body, display)
		}
		s.surface.present()
	}
}

func hudChip(label string, x, y, size int32, tint color.RGBA) {
	if label == "" {
		return
	}
	r := rl.NewRectangle(float32(x), float32(y), float32(textWidth(label, size)+20), float32(size+12))
	rl.DrawRectangleRounded(r, .28, 8, rl.Fade(iron, .90))
	uiText(label, x+10, y+4, size, tint)
}

func menuBackdrop(g *gallery) {
	rl.ClearBackground(slate)
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	if g != nil && w > 0 && h > 0 {
		scale := max(float32(w)/1024, float32(h)/768)
		sw, sh := float32(w)/scale, float32(h)/scale
		galleryArt(&g.hall, rl.NewRectangle((1024-sw)/2, (768-sh)/2, sw, sh), rl.NewRectangle(0, 0, float32(w), float32(h)), rl.NewColor(110, 111, 103, 255))
	}
	rl.DrawRectangleGradientH(0, 0, w, h, rl.Fade(iron, .93), rl.Fade(iron, .45))
}

func pauseMenu(s *scene, g *gallery, p displaySettings, moveClass, movePage, selection *int, canReview bool) (resume, quit, options, leave, restart, review bool) {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(p.scale(w, h, 760, 520), w/720, h/480)
	if scale <= 0 {
		return
	}
	mouse := rl.Vector2Scale(rl.GetMousePosition(), 1/scale)
	cx, cy := int32(w/scale/2), int32(h/scale/2)
	x, y := cx-332, cy-204
	rl.BeginDrawing()
	menuBackdrop(g)
	rl.BeginMode2D(rl.Camera2D{Zoom: scale})
	defer rl.EndDrawing()
	defer rl.EndMode2D()
	if *moveClass >= 0 {
		s.drawMoveList(moveClass, movePage, cx-320, cy-232, mouse)
		return
	}
	uiText("Partida en pausa", x, y, 32, gold)
	verticalPrompt.draw(float32(x), float32(y+49), 27, ink)
	uiText("Elegir", x+34, y+52, 16, ink)
	confirmPrompt.draw(float32(x+111), float32(y+49), 27, ink)
	uiText("Confirmar", x+145, y+52, 16, ink)
	if split := s.splitRound(); split != nil && !s.level.waves.finished {
		key := "Tab"
		if prompts.row > 0 {
			key = "L1"
		}
		one := campaignControl(mouse, x+320, y+38, 165, 36, "J1   Controles", !split.guestHelp)
		guests := "J2   Controles"
		if s.localCount() > 2 {
			guests = "Invitados"
		}
		two := campaignControl(mouse, x+499, y+38, 165, 36, guests, split.guestHelp)
		hint := key + "   Alternar"
		if s.localCount() > 2 {
			hint += "   ·   F5   Cambiar teclado"
		}
		uiText(hint, x+493-textWidth(hint, 14)/2, y+11, 14, hudMetal)
		if one || two {
			split.guestHelp = two
		} else if menuPress(rl.KeyTab, rl.GamepadButtonLeftTrigger1) {
			split.guestHelp = !split.guestHelp
		}
	}
	s.drawPauseControls(x+320, y+88)
	count := 4
	canLeave := s.level != nil && s.level.levelPack != "" && s.actor != nil && s.actor.class != nil
	if canLeave {
		count++
	}
	ended, _ := s.level.campaignResult()
	canRestart := canLeave && !ended && s.level.inStage()
	spacing, buttonH := float32(66), float32(56)
	if canRestart || canReview {
		count++
		spacing, buttonH = 54, 48
	}
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		*selection = cycleIndex(*selection, 1, count)
	}
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		*selection = cycleIndex(*selection, -1, count)
	}
	confirm := menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
	button := func(label string, index int) bool {
		return pauseButton(mouse, rl.NewRectangle(float32(x), float32(y+88)+float32(index)*spacing, 298, buttonH), label, 17, index == *selection) || confirm && index == *selection
	}
	resumeLabel := "Reanudar"
	if ended {
		resumeLabel = "Volver al resultado"
	}
	resume = button(resumeLabel, 0) || padPressed(rl.GamepadButtonRightFaceRight)
	row := 1
	if canLeave {
		leave = button("Salir a la sala de héroes", row)
		row++
	}
	if canRestart {
		label := "Reiniciar etapa"
		if m := s.level.waves; m != nil {
			if m.battle != nil {
				label = "Reiniciar ronda"
			} else if m.tutorial != nil {
				label = "Reiniciar tutorial"
			}
		}
		restart = button(label, row)
		row++
	}
	if canReview {
		label := "Repetición     9"
		if prompts.row != 0 {
			label = "Repetición     X / □"
		}
		review = button(label, row) || menuPress(rl.KeyNine, rl.GamepadButtonRightFaceLeft)
		row++
	}
	if button("Lista de movimientos", row) || rl.IsKeyPressed(rl.KeyM) || padPressed(rl.GamepadButtonRightTrigger1) {
		*moveClass = s.moveListClass()
		*movePage = 0
	}
	movesPrompt.draw(float32(x+254), float32(y+88)+float32(row)*spacing+(buttonH-30)/2, 30, ink)
	options = button("Opciones", row+1) || menuPress(rl.KeyO, rl.GamepadButtonRightFaceUp)
	quit = button("Cerrar el juego", row+2)
	return
}
