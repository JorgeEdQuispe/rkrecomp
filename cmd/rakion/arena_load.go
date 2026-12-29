package main

import (
	"fmt"
	"math"
	"slices"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func (s *scene) prepareArenaLoad(settings displaySettings, frames int) error {
	if s.level == nil || s.level.enemyPack == "" || s.actor == nil || s.actor.class == nil || !s.onFloor || s.level.inStage() {
		return fmt.Errorf("la prueba necesita una arena y un personaje v292; indica -game con la carpeta original")
	}
	if frames > 0 && s.lights == nil {
		return fmt.Errorf("no se pudo compilar la iluminación 3D, medición cancelada")
	}
	s.classicLight, s.smoothModels = settings.ClassicLight, settings.SmoothModels
	s.lights.setShadowSize(settings.ShadowSize)
	s.lights.setEnhancedMaterials(settings.EnhancedMaterials && !settings.ClassicLight, settings.PlateDisplacement)
	s.lights.setArenaRelief(settings.ArenaRelief)
	return nil
}

// Use the same models, collision, AI and drawing path as a wave. The five
// playable classes are animated spectators, as in the practice gallery.
func (s *scene) runArenaLoad(settings displaySettings, maximum, frames int) error {
	if err := s.prepareArenaLoad(settings, frames); err != nil {
		return err
	}
	targets := practiceTargets()
	var roster []practiceTarget
	for _, id := range []string{"nak", classes[0].id, "panzer", classes[1].id, "blazer", classes[2].id, "golem", classes[3].id, "crossbow", classes[4].id, "dragon", "taurus"} {
		for _, t := range targets {
			if t.id == id {
				roster = append(roster, t)
				break
			}
		}
	}
	// Keep the original close-up benchmark reproducible. The panoramic
	// workload adds the event creatures, campaign variants and Chaos forms.
	panorama := maximum > 2048
	if panorama {
		for _, t := range targets {
			if !slices.ContainsFunc(roster, func(p practiceTarget) bool { return p.id == t.id }) {
				roster = append(roster, t)
			}
		}
	}
	m := &waveRun{skins: make(map[string]*creatureSkin), data: &rkassets.WaveStage{Limit: 86400}}
	s.level.waves = m
	for _, t := range roster[:min(len(roster), maximum)] {
		model, motion, err := importCostumeMesh(s.level.enemyPack, t.smc, panorama)
		if err != nil {
			return err
		}
		m.skins[t.id] = &creatureSkin{model: model, motion: motion, foe: t.foe}
		if motion == nil {
			return fmt.Errorf("%s: faltan las animaciones", t.id)
		}
		motion.stance = t.stance
		s.filter.filterModel(model, "")
		s.level.setCreatureShader(model, s.shader)
		if panorama && s.lights != nil {
			s.lights.crowdMaterials(model)
		}
	}
	forward := rl.Vector3Negate(cameraDirection(s.yaw, 0))
	center := rl.Vector3Add(s.pos, rl.Vector3Scale(forward, 7))
	if s.level.name == "Icefield" {
		s.pos = rl.NewVector3(-8, 4.2, 73)
		center, forward = rl.NewVector3(-8, 4.2, 82), rl.Vector3{Z: 1}
	}
	camera := rl.NewCamera3D(rl.Vector3Add(rl.Vector3Subtract(center, rl.Vector3Scale(forward, 17)), rl.Vector3{Y: 6}), rl.Vector3Add(center, up), up, float32(settings.FieldOfView), rl.CameraPerspective)
	width, depth, top, drop := float32(14), float32(16), center.Y+4, float32(7)
	var distance float32
	yaw := float64(0)
	if panorama {
		// Use solid geometry rather than the visual bounds of the sky dome.
		box := s.level.bounds
		if s.level.staticCollision != nil {
			box = s.level.staticCollision.box
		}
		// Exclude detached scenery islands hundreds of metres beyond the
		// spawn area and keep the panorama centred on the occupied terrain.
		box.Min.X = max(box.Min.X, s.pos.X-90)
		box.Max.X = min(box.Max.X, s.pos.X+90)
		box.Min.Z = max(box.Min.Z, s.pos.Z-125)
		box.Max.Z = min(box.Max.Z, s.pos.Z+125)
		center.X, center.Z = (box.Min.X+box.Max.X)/2, (box.Min.Z+box.Max.Z)/2
		width, depth = box.Max.X-box.Min.X, box.Max.Z-box.Min.Z
		top, drop = box.Max.Y+1, box.Max.Y-box.Min.Y+2
		m.crowd = &arenaCrowd{level: s.level, classic: s.classicLight}
		s.level.probeCells = newCollisionCells(s.level.staticCollision)
		if err := m.crowd.init(s, roster, maximum); err != nil {
			return err
		}
		if frames == 0 {
			m.crowd.focus.load()
		}
	}
	s.lastCamera = camera
	initial := make([]stageCreature, 0, maximum)
	for attempt := 0; len(initial) < maximum && attempt < maximum*64; attempt++ {
		// A low-discrepancy sequence keeps the same population prefix and
		// distributes even small groups across the entire camera view.
		x := float32(math.Mod(.5+float64(attempt)*.754877666, 1)-.5) * width
		z := float32(math.Mod(.5+float64(attempt)*.569840291, 1)-.5) * depth
		probe := rl.NewVector3(center.X+x, top, center.Z+z)
		hit := s.level.hitWithin(probe, down, drop)
		if !hit.Hit || abs32(hit.Normal.Y) < .55 {
			continue
		}
		if panorama && (hit.Point.Y > s.pos.Y+22 || hit.Point.Y < s.pos.Y-32) {
			continue
		}
		i := len(initial)
		t := roster[i%len(roster)]
		skin := m.skins[t.id]
		e := encounter{model: skin.model, motion: skin.motion, stageFoe: &skin.foe, pos: hit.Point, enemyHP: skin.foe.hp, facing: facingDirection(rl.Vector3Subtract(s.pos, hit.Point))}
		e.bodyClip = e.idleClip()
		initial = append(initial, stageCreature{encounter: e, class: t.id, clip: e.bodyClip, time: float64(i%11) / 11, dummy: t.foe.character, tint: rl.White})
	}
	if len(initial) != maximum {
		return fmt.Errorf("sin suelo suficiente para la prueba en %s", s.level.name)
	}
	var overviewTarget rl.Vector3
	var homeYaw float64
	var homeDistance float32
	if panorama {
		lo, hi := initial[0].pos, initial[0].pos
		for i := range initial {
			lo = rl.Vector3Min(lo, initial[i].pos)
			hi = rl.Vector3Max(hi, initial[i].pos)
		}
		camera.Target = rl.Vector3Lerp(lo, hi, .5)
		if hi.Z-lo.Z > hi.X-lo.X {
			yaw = math.Pi / 2
		}
		eye := cameraDirection(yaw, .52)
		side := rl.Vector3Normalize(rl.Vector3CrossProduct(up, eye))
		vertical := rl.Vector3CrossProduct(eye, side)
		h := float32(math.Tan(float64(camera.Fovy) * math.Pi / 360))
		w := h * float32(rl.GetScreenWidth()) / float32(rl.GetScreenHeight())
		for i := range initial {
			p := &initial[i]
			look := m.crowd.looks[p.class]
			v := rl.Vector3Subtract(rl.Vector3Add(p.pos, rl.Vector3{Y: look.center}), camera.Target)
			r := look.span / 2
			distance = max(distance, rl.Vector3DotProduct(v, eye)+r+max((abs32(rl.Vector3DotProduct(v, side))+r)/w, (abs32(rl.Vector3DotProduct(v, vertical))+r)/h))
		}
		distance *= 1.03
		overviewTarget, homeYaw, homeDistance = camera.Target, yaw, distance
	}
	fmt.Printf("Carga · %s · %dx%d · calidad %d%% · %d fotogramas por cantidad\n", s.level.name, rl.GetScreenWidth(), rl.GetScreenHeight(), settings.Quality, frames)
	if settings.TargetFPS != 0 {
		fmt.Printf("Resolución 3D automática · objetivo %d FPS\n", settings.TargetFPS)
	}
	count := maximum
	if frames > 0 {
		count = min(8, maximum)
		if panorama {
			count = min(2048, maximum)
		}
	}
	startSky, startPos, startDuel := s.level.skySeconds, s.pos, s.level.duel
	const heroDistance, minDistance = 26, 3
	viewIndex := 0
	views := [...]string{" · panorámica", " · cerca del héroe", " · zoom máximo junto al héroe"}
	for {
		m.enemies = append(m.enemies[:0], initial[:count]...)
		if panorama {
			clear(m.crowd.steps[:count])
			s.level.skySeconds = startSky
			s.pos, s.level.duel = startPos, startDuel
		}
		s.level.duel.startVitals(s.actor.class)
		m.elapsed = 0
		m.target = 0
		state := standing
		timings := make([]float64, 0, max(0, frames))
		const warmup = 20
		s.surface.resolution = sceneResolution{}
		low, high, total := 100, 0, 0
		var measuredStart time.Time
		for i := 0; frames == 0 || i < warmup+frames; i++ {
			if rl.WindowShouldClose() || rl.IsKeyPressed(rl.KeyEscape) {
				return nil
			}
			if frames > 0 && i == warmup {
				// Drain scene uploads and queued work from the previous
				// view before starting the measured interval.
				crowdSync()
				measuredStart = time.Now()
			}
			start := time.Now()
			s.surface.resolution.begin(settings.TargetFPS, rl.GetScreenWidth(), rl.GetScreenHeight())
			dt := float32(1. / 60)
			if frames == 0 {
				dt = min(.05, rl.GetFrameTime())
			}
			if panorama {
				if frames == 0 {
					if f := &m.crowd.focus; f.shader.ID != 0 && rl.IsKeyPressed(rl.KeyH) {
						f.enabled = !f.enabled
					}
					if rl.IsKeyPressed(rl.KeyHome) {
						if camera.Target == overviewTarget {
							camera.Target = rl.Vector3Add(s.pos, up)
							distance = heroDistance
						} else {
							camera.Target, yaw, distance = overviewTarget, homeYaw, homeDistance
						}
					}
					distance = max(minDistance, min(max(width, depth)*2, distance*float32(math.Exp(-.16*float64(rl.GetMouseWheelMove())))))
					if rl.IsKeyDown(rl.KeyA) {
						yaw -= float64(dt)
					}
					if rl.IsKeyDown(rl.KeyD) {
						yaw += float64(dt)
					}
				}
				camera.Position = rl.Vector3Add(camera.Target, rl.Vector3Scale(cameraDirection(yaw, .52), distance))
				s.lastCamera = camera
			}
			// Keep the player alive so repeated attacks cannot end the load.
			s.level.duel.playerHP = 1000000
			m.update(s, dt, &state, false, false, false)
			s.level.advanceSky(dt)
			rl.BeginDrawing()
			rl.ClearBackground(slate)
			shadow := s.actorShadow(s.actor, s.playerDrawPos(), s.poseFacing(), camera)
			s.surface.draw(settings, slate, func() { s.drawWorld(camera, shadow, dt) })
			if frames == 0 {
				m.crowd.viewerHUD(s.level.name, count, s.surface.fpsText())
			}
			if frames > 0 && i >= warmup && settings.TargetFPS != 0 {
				q := s.surface.quality(settings)
				low, high, total = min(low, q), max(high, q), total+q
			}
			s.surface.present()
			// EndDrawing polls once. Breaking the loop before the poll
			// reuses a single press until the population hits its limit.
			if frames == 0 {
				if rl.IsKeyPressed(rl.KeyLeft) && count > 1 {
					count = max(1, count/2)
					break
				}
				if rl.IsKeyPressed(rl.KeyRight) && count < maximum {
					count = min(maximum, count*2)
					break
				}
			}
			if frames > 0 && i >= warmup {
				timings = append(timings, time.Since(start).Seconds()*1000)
			}
		}
		if frames == 0 {
			continue
		}
		// Include the final GPU drain in throughput. The artificial
		// readback isn't a frame the player sees, so keep it out of P95.
		crowdSync()
		sum := time.Since(measuredStart).Seconds() * 1000
		view := ""
		if panorama {
			view = views[viewIndex]
		}
		unit := "actores"
		if count == 1 {
			unit = "actor"
		}
		reportArenaFrames(fmt.Sprintf("%4d %s%s", count, unit, view), timings, sum)
		if panorama {
			fmt.Printf("     En cámara: %d (%d mallas de cerca, %d mallas con pose compartida, %d siluetas dibujadas, %d siluetas ocultas o fuera del recorte)\n", m.crowd.visible, len(m.crowd.full), m.crowd.shared, len(m.crowd.instances), m.crowd.hiddenCards)
		}
		if settings.TargetFPS != 0 {
			fmt.Printf("     Escala 3D %d–%d%% · media %.1f%%\n", low, high, float64(total)/float64(frames))
		}
		if count == maximum {
			if panorama && viewIndex < len(views)-1 {
				viewIndex++
				camera.Target, distance = rl.Vector3Add(startPos, up), heroDistance
				if viewIndex == 2 {
					distance = minDistance
				}
				continue
			}
			return nil
		}
		count = min(count*2, maximum)
	}
}

// The last GPU drain belongs to throughput, but is not a frame.
func reportArenaFrames(label string, timings []float64, sum float64) {
	frames := len(timings)
	slices.Sort(timings)
	fmt.Printf("%s  %6.1f FPS  %6.2f ms/cuadro  P95 %6.2f ms\n", label, 1000*float64(frames)/sum, sum/float64(frames), timings[int(math.Ceil(.95*float64(frames)))-1])
	worst := timings[len(timings)-1]
	within60, within100 := 0, 0
	for _, ms := range timings {
		if ms > 1000./60 {
			break
		}
		within60++
		if ms <= 10 {
			within100++
		}
	}
	fmt.Printf("     Mínimo %.1f FPS (peor cuadro %.2f ms) · hasta 16,67 ms %d/%d · hasta 10 ms %d/%d\n", 1000/worst, worst, within60, len(timings), within100, len(timings))
}
