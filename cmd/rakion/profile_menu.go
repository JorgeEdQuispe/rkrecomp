package main

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type profileEditor struct {
	draft    heroProfile
	saved    statPoints
	gear     gearEffects
	selected int
	repeat   menuRepeat
	problem  string
}

var attributeLabels = [rkassets.AttributeCount]struct{ name, help string }{
	rkassets.BasicPower:      {"Ataque básico", "Aumenta el daño de los golpes normales y sus combinaciones."},
	rkassets.RangedPower:     {"Ataque a distancia", "Refuerza los proyectiles y los ataques a distancia de tu clase."},
	rkassets.SpecialPower:    {"Ataque especial", "Aumenta el daño de los golpes cargados y las técnicas especiales de guardia."},
	rkassets.GripPower:       {"Agarre", "Mejora las llaves de frente y por la espalda contra rivales vulnerables."},
	rkassets.CellDestruction: {"Daño a criaturas", "Añade daño porcentual contra criaturas. No se aplica a héroes."},
	rkassets.ArmorPoints:     {"Armadura", "Absorbe la mitad de cada golpe hasta agotarse. Se repone al iniciar una etapa."},
	rkassets.EnergyPoints:    {"Vida", "Aumenta la vida máxima y el límite de recuperación con pociones."},
	rkassets.MoveSpeed:       {"Movimiento", "Aumenta la velocidad al caminar, correr y desplazarte en guardia."},
	rkassets.CellCapacity:    {"Capacidad de CP", "Permite acumular más CP para invocar criaturas. Consigue CP al derrotar enemigos."},
	rkassets.AttackSpeed:     {"Velocidad de ataque", "Acorta los golpes cuerpo a cuerpo y la espera entre ellos."},
}

func (g *gallery) loadProfile(s *scene, index int) {
	if g.overview == nil {
		b := s.readCampaignHistory(withRounds)
		g.overview = &b
	}
	p, err := s.profile(index, g.overview)
	g.profile = profileEditor{draft: p, saved: p.points}
	if err != nil {
		g.profile.problem = err.Error()
	}
}

func (p *heroProfile) expBar() (string, float32) {
	level := p.level()
	if level == rkassets.PlayerLevelCap {
		return fmt.Sprintf("%d EXP    ·    Nivel máximo", p.credit.exp), 1
	}
	lower := 0
	if level > 1 {
		lower = p.growth.Thresholds[level-2]
	}
	next := p.growth.Thresholds[level-1]
	return fmt.Sprintf("%d / %d EXP", p.credit.exp, next), float32(p.credit.exp-lower) / float32(next-lower)
}

func statValue(index int, value float32) string {
	if index == rkassets.EnergyPoints || index == rkassets.ArmorPoints {
		return fmt.Sprint(int(math.Round(float64(value))))
	}
	precision := 2
	if index == rkassets.MoveSpeed || index == rkassets.AttackSpeed {
		precision = 4
	}
	text := fmt.Sprintf("%.*f", precision, value)
	return strings.TrimRight(strings.TrimRight(text, "0"), ".")
}

const statRowTop = 112
const statRowStep = 34

func (g *gallery) profileInput() {
	e := &g.profile
	if !rl.IsWindowFocused() {
		e.repeat.held(0, 0, rl.GetTime())
		return
	}
	pad := gamepadMotion()
	dx, dy := wardrobeAxis(pad.walk.X, rl.KeyLeft, rl.KeyRight), wardrobeAxis(pad.walk.Z, rl.KeyUp, rl.KeyDown)
	n := len(e.draft.points)
	mouse := g.mouse
	if dx == 0 && dy == 0 && mouse.X >= 0 && mouse.X <= 568 && mouse.Y >= statRowTop && mouse.Y < statRowTop+float32(n)*statRowStep {
		if rl.IsMouseButtonDown(rl.MouseButtonLeft) || rl.GetMouseDelta() != (rl.Vector2{}) {
			e.selected = int(mouse.Y-statRowTop) / statRowStep
		}
		if rl.IsMouseButtonDown(rl.MouseButtonLeft) {
			if mouse.X >= 417 && mouse.X < 461 {
				dx = -1
			}
			if mouse.X >= 521 && mouse.X < 565 {
				dx = 1
			}
		}
	}
	if dy != 0 {
		dx = 0
	}
	if e.repeat.held(dx, dy, rl.GetTime()) {
		e.selected = (e.selected + dy + n) % n
		if rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift) || pad.primary.held {
			dx *= 5
		}
		if dx != 0 {
			e.draft.assign(e.selected, dx)
			g.notice = ""
		}
	}
}

func (g *gallery) profilePanel() (cancel, apply bool) {
	g.profileInput()
	e := &g.profile
	p := &e.draft
	hero := classes[p.index]
	lettering(g.display, hero.label, -2, -6, 38, 0, ink)
	rightText(g.body, fmt.Sprintf("NIVEL  %d", p.level()), 565, 9, 19, 1.2, gold)
	text, ratio := p.expBar()
	lettering(g.body, text, 0, 43, 15, .3, ink)
	rightText(g.body, fmt.Sprintf("Puntos disponibles    %d", p.available()), 565, 42, 17, .2, gold)
	rl.DrawRectangle(0, 71, 565, 4, rl.Fade(hudMetal, .32))
	rl.DrawRectangleGradientH(0, 71, int32(565*ratio), 4, bronze, gold)
	lettering(g.body, "ATRIBUTO", 8, 89, 12, 1.2, hudMetal)
	rightText(g.body, "BASE", 292, 89, 12, 1.2, hudMetal)
	rightText(g.body, "TOTAL", 392, 89, 12, 1.2, hudMetal)
	centered(g.body, "PUNTOS", 491, 89, 12, 1.2, hudMetal)
	for i, label := range attributeLabels {
		y := float32(statRowTop + i*statRowStep)
		a := p.growth.Stats[i]
		n := p.points[i]
		fg, number := ink, ink
		if n > 0 || e.gear.stats[i] != 0 {
			number = healMint
		}
		if e.gear.stats[i] < 0 {
			number = rl.NewColor(248, 137, 108, 255)
		}
		if i == e.selected {
			rl.DrawRectangleGradientH(-4, int32(y), 574, statRowStep-1, rl.Fade(bronze, .32), rl.Fade(bronze, .12))
			rl.DrawRectangle(-4, int32(y), 3, statRowStep-1, gold)
			fg = gold
		} else if i%2 == 1 {
			rl.DrawRectangle(-4, int32(y), 574, statRowStep-1, rl.Fade(rl.Black, .2))
		}
		lettering(g.body, label.name, 8, y+7, 16, .1, fg)
		rightText(g.body, statValue(i, a.Base), 292, y+8, 15, .1, hudMetal)
		rightText(g.body, statValue(i, a.Value(n)+e.gear.stats[i]), 392, y+7, 16, .1, number)
		centered(g.body, fmt.Sprint(n), 491, y+7, 16, .1, fg)
		for _, step := range []struct {
			pos     int32
			enabled bool
		}{{439, n > 0}, {543, n < a.Limit && p.available() > 0}} {
			tint := gold
			if !step.enabled {
				tint = rl.Fade(hudMetal, .38)
			}
			barY := int32(y) + 16
			rl.DrawRectangle(step.pos-16, int32(y)+3, 32, 27, rl.Fade(iron, .62))
			rl.DrawRectangle(step.pos-6, barY-1, 12, 2, tint)
			if step.pos == 543 {
				rl.DrawRectangle(step.pos-1, barY-6, 2, 12, tint)
			}
		}
	}
	if g.notice != "" {
		lettering(g.body, fittedLabel(g.body, g.notice, 562, 15), 0, 470, 15, .2, gold)
	} else {
		verticalPrompt.draw(0, 464, 25, ink)
		lettering(g.body, "Elegir", 31, 468, 14, .1, ink)
		horizontalPrompt.draw(119, 464, 25, ink)
		lettering(g.body, "Ajustar", 150, 468, 14, .1, ink)
		largeStepPrompt.draw(246, 464, 25, ink)
		lettering(g.body, "De 5 en 5", 277, 468, 14, .1, ink)
		if e.saved != p.points {
			rightText(g.body, "Sin guardar", 565, 468, 14, .1, gold)
		}
	}
	cancel = g.button(rl.NewRectangle(0, 505, 147, 42), "Volver", false, backPrompt) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight)
	if g.button(rl.NewRectangle(158, 505, 216, 42), "Recuperar puntos", false, refundPrompt) || menuPress(rl.KeyR, rl.GamepadButtonRightFaceLeft) {
		p.points = statPoints{}
		g.notice = ""
	}
	apply = g.button(rl.NewRectangle(385, 505, 180, 42), "Guardar", true, confirmPrompt) || menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown)
	return
}

func (g *gallery) profileHint() {
	p := &g.profile.draft
	i := g.profile.selected
	info := attributeLabels[i]
	n := p.points[i]
	a := p.growth.Stats[i]
	title := info.name
	if n >= a.Limit {
		title += "   ·   Máximo"
	} else {
		gain := a.Value(n+1) - a.Value(n)
		if i == rkassets.EnergyPoints || i == rkassets.ArmorPoints {
			gain = float32(math.Round(float64(a.Value(n+1))) - math.Round(float64(a.Value(n))))
		}
		title += "   +" + statValue(i, gain)
	}
	rl.DrawRectangleGradientV(-20, -15, 382, 153, rl.Fade(iron, .84), rl.Fade(iron, .98))
	rl.DrawRectangle(-20, -15, 382, 1, rl.Fade(bronze, .8))
	lettering(g.body, title, 0, 0, 18, .2, gold)
	lines := consoleReplyLines(info.help, func(s string) bool { return rl.MeasureTextEx(g.body, s, 16*1.16, .1).X <= 343 })
	for i, line := range lines {
		lettering(g.body, line, 0, 31+float32(i)*20, 16, .1, ink)
	}
	footer := "Solo campaña    ·    3 puntos por nivel"
	if v := g.profile.gear.stats[i]; v != 0 {
		sign := "+"
		if v < 0 {
			sign = ""
		}
		footer = "Entrenado  " + statValue(i, a.Value(n)) + "    ·    Equipo  " + sign + statValue(i, v)
	}
	lettering(g.body, footer, 0, 102, 14, .2, hudMetal)
}

func (g *gallery) editProfile(s *scene) (done bool) {
	var cancel, apply bool
	g.sizedFrame(1060, 650, func(scale float32) { g.preview(s, attributeView, scale) }, func() {
		g.hallBackdrop()
		p := &g.profile.draft
		g.chrome("ATRIBUTOS DE CAMPAÑA", fmt.Sprintf("ETAPAS   %d    /    VICTORIAS   %d    /    BAJAS   %d", p.credit.stages, p.credit.wins, p.credit.kills))
		top := float32(69) + (g.height-650)*.43
		x := max(float32(37), g.width*.045)
		rl.DrawRectangleGradientH(0, int32(top)-18, int32(x)+598, 583, rl.Fade(iron, .68), rl.Fade(iron, .88))
		g.panel(x, top, func() { cancel, apply = g.profilePanel() })
		g.panel(g.width-x-342, top+414, g.profileHint)
	})
	if cancel {
		g.notice = ""
		return true
	}
	if apply {
		if g.profile.saved != g.profile.draft.points {
			if err := s.saveProfile(g.profile.draft); err != nil {
				g.notice = err.Error()
				return false
			}
			g.notice = "Atributos guardados para la próxima etapa"
		}
		return true
	}
	return false
}
