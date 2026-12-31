package main

import (
	"fmt"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Only the interactive client installs this view. Advance it between real
// tasks on the GL thread, never from a timer or inside a gameplay frame.
type matchLoad struct {
	g     *gallery
	music *titleTrack
	guide string
	brief loadBrief
	last  time.Time
	phase int
	level *geometry
}

type loadBrief struct {
	category, title, goal, detail string
}

func battleBrief(name, mode string, n int, series battleSeries) loadBrief {
	if series.cpu {
		return loadBrief{battleLabel(mode), name, "CPU vs CPU    ·    Elige a quién seguir con las flechas.", fmt.Sprintf("%d combatientes    ·    Ronda %d de %d", n, series.played+1, series.total)}
	}
	var goal string
	switch mode {
	case teamBattle:
		goal = "Lleva a tu equipo a diez bajas."
	case soloBattle:
		goal = "Consigue cinco bajas antes que tus rivales."
	case leaderBattle:
		goal = "Protege a tu líder y elimina al líder rival."
	case golemBattle:
		goal = "Derriba al gólem dorado y usa la espada contra el maestro rival."
	}
	return loadBrief{battleLabel(mode), name, goal, fmt.Sprintf("%d combatientes    ·    Ronda %d de %d", n, series.played+1, series.total)}
}

func missionBrief(id, players int, m stageBrief) loadBrief {
	if id < 1 || id > len(campaignNames) {
		return loadBrief{}
	}
	mode, goal := m.mission(id)
	seats := "Individual"
	if players > 1 {
		seats = fmt.Sprintf("%d jugadores", players)
	}
	return loadBrief{fmt.Sprintf("Etapa %02d    /    %s", id, mode), campaignNames[id-1], goal, seats + "    ·    " + stageClock(m.limit)}
}

func (l *matchLoad) begin(b loadBrief) {
	if l == nil || l.g == nil {
		return
	}
	if l.guide != "" {
		b.category = "Guía    /    " + b.category
		b.detail = l.guide + "    ·    Sin recompensas"
	}
	l.brief, l.phase = b, -1
	l.mark(0, 0, 0)
}

func (l *matchLoad) end() {
	if l != nil {
		l.brief, l.level = loadBrief{}, nil
	}
}

var loadPhases = [...]string{"Escenario", "Combatientes", "Criaturas y Caos", "Iluminación"}

func (l *matchLoad) mark(phase, done, total int) {
	if l == nil || l.brief.title == "" {
		return
	}
	if l.music != nil {
		l.music.update(l.g.settings.Sound)
	}
	if phase == l.phase && time.Since(l.last) < 65*time.Millisecond {
		return
	}
	l.phase = phase
	l.draw(phase, done, total)
	l.last = time.Now()
}

func (l *matchLoad) draw(phase, done, total int) {
	g, b := l.g, l.brief
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := min(g.settings.scale(w, h, 1100, 680), w/800, h/460)
	if scale <= 0 {
		return
	}
	w, h = w/scale, h/scale
	rl.BeginDrawing()
	defer rl.EndDrawing()
	rl.ClearBackground(iron)
	rl.BeginMode2D(rl.Camera2D{Zoom: scale})
	defer rl.EndMode2D()

	// Centre crop the local lobby chart, preserving its aspect ratio.
	fit := max(w/1000, h/730)
	sw, sh := w/fit, h/fit
	galleryArt(&g.worldMap, rl.NewRectangle(508-sw/2, 377-sh/2, sw, sh), rl.NewRectangle(0, 0, w, h), rl.White)
	rl.DrawRectangleGradientV(0, 0, int32(w)+1, int32(h)+1, rl.Fade(iron, .10), rl.Fade(iron, .95))
	rl.DrawRectangleGradientH(0, 0, int32(w)+1, int32(h)+1, rl.Fade(iron, .95), rl.Fade(iron, .07))
	left := max(42, w*.065)
	galleryArt(&g.logo, rl.NewRectangle(0, 0, 512, 284), rl.NewRectangle(left, 19, 122, 68), rl.White)
	rightText(g.body, strings.ToUpper(b.detail), w-left, 44, 15, 1.35, ink)
	y := h*.48 - 52
	rl.DrawRectangleRec(rl.NewRectangle(left, y+9, 43, 2), bronze)
	lettering(g.body, strings.ToUpper(b.category), left+58, y, 16, 2, bronze)
	space := w - left*2
	radius := min(float32(222), w*.16, h*.235)
	available := space - 2*radius - 52
	titleSize := min(float32(70), float32(69)*available/max(1, rl.MeasureTextEx(g.display, b.title, 70*1.16, 0).X))
	lettering(g.display, b.title, left-2, y+24, titleSize, 0, ink)
	goal := consoleReplyLines(b.goal, func(line string) bool { return rl.MeasureTextEx(g.body, line, 20*1.16, 0).X <= available })
	for i, line := range goal {
		lettering(g.body, line, left, y+39+1.11*titleSize+float32(i)*27, 20, 0, ink)
	}
	if l.level != nil && l.level.minimap.shader.ID != 0 {
		l.drawMap(rl.NewVector2(w-left-radius-6, h*.475), radius)
	}
	bottom := h - max(56, h*.095)
	label := "Cargando"
	if phase >= len(loadPhases) {
		label = "Abriendo partida"
		if l.guide != "" {
			label = "Abriendo guía"
		}
	} else if total > 1 {
		label = fmt.Sprintf("Cargando    ·    %d / %d", done, total)
	}
	lettering(g.body, label, left, bottom-49, 17, .65, ink)
	part := space / float32(len(loadPhases))
	for i, step := range loadPhases {
		x := left + float32(i)*part
		width := part - 5
		tint := rl.Color{R: 178, G: 181, B: 179, A: 255}
		progress := float32(0)
		if i < phase {
			tint = ink
			progress = 1
		}
		if i == phase {
			tint = gold
			if total > 0 {
				progress = float32(done) / float32(total)
			}
		}
		rl.DrawRectangleRec(rl.NewRectangle(x, bottom-10, width, 3), rl.Fade(ink, .25))
		if progress > 0 {
			rl.DrawRectangleRec(rl.NewRectangle(x, bottom-10, width*progress, 3), bronze)
		}
		if i == phase {
			rl.DrawRectanglePro(rl.NewRectangle(x+width*progress, bottom-8.5, 8, 8), rl.Vector2{X: 4, Y: 4}, 45, gold)
		}
		lettering(g.body, step, x, bottom+5, 15, .4, tint)
	}
}

const previewSpan = 1.16

// Fit the spawn and its halo inside the circular crop, even for a base
// in a corner. Keep the same UV transform for the walls and the marker.
func (m *arenaMinimap) projectEntry(pos rl.Vector3, radius float32) (span float32, offset rl.Vector2, ok bool) {
	dx, dz := m.BottomRight[0]-m.UpperLeft[0], m.BottomRight[1]-m.UpperLeft[1]
	if dx == 0 || dz == 0 || radius <= 16 {
		return previewSpan, rl.Vector2{}, false
	}
	d := rl.NewVector2(((pos.X-m.UpperLeft[0])/dx-.5)*2*radius, ((pos.Z-m.UpperLeft[1])/dz-.5)*2*radius)
	span = max(float32(previewSpan), rl.Vector2Length(d)/(radius-16))
	return span, rl.Vector2Scale(d, 1/span), true
}

// Reuse the uploaded radar and its walls. The entry is known once the
// chosen roster and spawn points have been validated for this round.
func (l *matchLoad) drawMap(center rl.Vector2, r float32) {
	m := &l.level.minimap
	var start *[3]float32
	if run := l.level.waves; run != nil && run.data != nil {
		start = &run.data.Start
	} else if tower := l.level.tower; tower != nil && tower.data != nil {
		start = &tower.data.Start
	}
	span, layer := float32(previewSpan), -1
	var delta rl.Vector2
	var ok bool
	if start != nil {
		pos := worldPoint(*start)
		span, delta, ok = m.projectEntry(pos, r)
		if ok {
			layer = m.walls.layer(pos.Y + 1)
		}
	}
	rl.DrawCircleV(center, r+6, rl.Fade(iron, .86))
	rl.DrawRing(center, r+5, r+6, 0, 360, 120, bronze)
	rl.BeginShaderMode(m.shader)
	rl.SetShaderValue(m.shader, m.viewLoc, []float32{.5, .5, span, float32(layer)}, rl.ShaderUniformVec4)
	if layer >= 0 {
		rl.SetShaderValueTexture(m.shader, m.wallsLoc, m.walls.texture)
	}
	rl.DrawTexturePro(m.texture, rl.NewRectangle(0, 0, float32(m.texture.Width), float32(m.texture.Height)), rl.NewRectangle(center.X-r, center.Y-r, 2*r, 2*r), rl.Vector2{}, 0, rl.White)
	rl.EndShaderMode()
	for _, offset := range [...]rl.Vector2{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}} {
		rl.DrawPoly(rl.Vector2Add(center, rl.Vector2Scale(offset, r+5)), 4, 4, 0, gold)
	}
	if !ok {
		return
	}
	marker := rl.Vector2Add(center, delta)
	rl.DrawCircleV(marker, 7, iron)
	rl.DrawCircleV(marker, 5, rl.SkyBlue)
	rl.DrawRing(marker, 10, 11, 0, 360, 48, rl.SkyBlue)
}
