package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (s *scene) localCount() int {
	if p := s.level.waves.party; p != nil {
		return len(p.seats)
	}
	if a := s.level.waves.battle; a != nil {
		return len(a.guests) + 1
	}
	return 1
}

func (s *scene) localView(index int) *scene {
	if index == 0 {
		return s
	}
	m := s.level.waves
	if p := m.party; p != nil {
		return p.seats[index].body
	}
	return m.battle.players[m.battle.guests[index-1].seat].body
}

func (m *waveRun) localNumber() int {
	if m.party != nil {
		return m.seat + 1
	}
	if m.battle != nil {
		return m.battle.number(m.seat)
	}
	return 1
}

func localPanels(w, h int32, count int) [4]rl.Rectangle {
	var views [4]rl.Rectangle
	height := h
	if count > 2 {
		height = h / 2
	}
	first := splitViews(w, height)
	views[0], views[1] = first[0], first[1]
	if count > 2 {
		for i, v := range first {
			v.Y = float32(h - height)
			views[i+2] = v
		}
	}
	return views
}

func partyColor(seat int) rl.Color {
	return [...]rl.Color{rl.NewColor(140, 214, 255, 255), rl.NewColor(255, 204, 108, 255), rl.NewColor(131, 239, 189, 255), rl.NewColor(222, 177, 255, 255)}[seat]
}

func (p *stageParty) score() string {
	m := p.field
	switch m.data.Mode {
	case "survival":
		return fmt.Sprintf("Resiste    ·    Vida del equipo   %d %%", p.health())
	case "guard":
		status := "Protege"
		for i, name := range m.data.Protected {
			c := m.protectedAlly(name)
			if c == nil {
				return "Protege a los aliados"
			}
			if len(m.data.Protected) == 1 {
				return fmt.Sprintf("Protege al %s    ·    %d / %d HP", c.foe().name, c.enemyHP, c.foe().hp)
			}
			status += fmt.Sprintf("     G%d   %d %%", i+1, c.healthPercent())
		}
		return status
	case "butchery":
		return fmt.Sprintf("Bajas    %d / %d    ·    En pie   %d", m.kills, m.data.Goal, p.alive())
	}
	return fmt.Sprintf("Bajas   %d    ·    Rivales   %d    ·    En pie   %d", m.kills, m.live(), p.alive())
}

func (m *waveRun) protectedAlly(name string) *stageCreature {
	for i := range m.enemies {
		if m.enemies[i].name == name {
			return &m.enemies[i]
		}
	}
	return nil
}

func (c *stageCreature) healthPercent() int {
	if c.enemyHP <= 0 {
		return 0
	}
	return max(1, c.enemyHP*100/max(1, c.foe().hp))
}

func (p *stageParty) hud(i int, w, h int32) {
	m := p.field
	seat := &p.seats[i]
	b := seat.body
	local := b.level.waves
	rl.DrawRectangleGradientV(0, 0, w, 118, rl.Fade(iron, .84), rl.Blank)
	hudInscription(fmt.Sprintf("J%d    /    %s", i+1, b.actor.class.label), 16, 13, 19, partyColor(i))
	clock := fmt.Sprintf("Etapa %02d    ·    %s", m.data.ID, stageClock(max(0, m.data.Limit-int(m.elapsed))))
	hudInscription(clock, w-17-textWidth(clock, 16), 15, 16, gold)
	hudInscription(p.score(), 16, 40, 15, ink)
	if m.messageUntil > m.elapsed {
		hudInscription(fittedLabel(uiFont, m.message, float32(w-30), 14), 16, 64, 14, gold)
	} else if local.target >= 0 && local.target < len(m.enemies) {
		c := &m.enemies[local.target]
		if c.enemyHP > 0 {
			hudInscription(fmt.Sprintf("%s   ·   Nv. %d    /    %d HP    /    %.0f m", c.foe().name, c.level, c.enemyHP, rl.Vector3Distance(b.pos, c.pos)), 16, 64, 14, hudMetal)
		}
	}
	if hint := b.groupInstruction(); hint != "" {
		hudInscription(hint, 16, 87, 14, gold)
	}
	guide := p.seats[0].body.guide
	if b.level.duel.playerHP <= 0 {
		key := "7"
		if i == 0 {
			key = "T"
		}
		msg := fmt.Sprintf("Viendo a J%d", seat.controls.watching+1)
		if guide == nil || guide.manual {
			msg += "    ·    " + key + "   Cambiar"
		}
		hudChip(msg, w/2-textWidth(msg, 15)/2-8, h/2, 15, gold)
	}
	if seat.controls.until > m.elapsed {
		hudInscription(fittedLabel(uiFont, seat.controls.message, float32(w-32), 14), 16, h-158, 14, gold)
	}
	b.splitVitals(w, h)
	if t := b.level.supplies.steamUntil - m.elapsed; t > 0 {
		hudInscription(fmt.Sprintf("Ataque +30%%   %.0f s", math.Ceil(float64(t))), 310, h-128, 14, hudAmber)
	}
	if t := b.level.supplies.scoutUntil - m.elapsed; t > 0 {
		hudInscription(fmt.Sprintf("Scouter   %.0f s", math.Ceil(float64(t))), 310, h-105, 14, healGreen)
	}
	if guide != nil && !guide.manual {
		action := guide.action(i)
		if b.level.duel.playerHP <= 0 {
			action = "Fuera de combate"
		}
		hudInscription(fittedLabel(uiFont, action, float32(w-170), 16), 16, h-43, 16, partyColor(i))
		return
	}
	if i == 0 {
		for j, cell := range m.data.Cells {
			b.hudArt.drawCell(cell.Class, rl.NewRectangle(float32(228+31*j), float32(h-82), 27, 27), m.cp >= cell.SummonCP || m.activeCell(j+1) != nil)
		}
		hint := "G   Equipo     Retroceso   Mochila     C   Caos"
		if len(p.seats) == 3 {
			hint = "G   Mapa del equipo     Retroceso   Mochila     C   Caos"
		}
		hudInscription(hint, 16, h-45, 13, ink)
		note := "Esc   Pausa y controles"
		if guide != nil {
			note = "Práctica sin premios    ·    Esc   Volver a la guía"
		}
		hudInscription(note, 16, h-24, 13, hudMetal)
	} else {
		cell := seat.cell
		live := local.activeCell(1)
		b.hudArt.drawCell(cell.Class, rl.NewRectangle(228, float32(h-82), 28, 28), local.cp >= cell.SummonCP || live != nil)
		note := fmt.Sprintf("%s    ·    %d CP", cellLabel(cell.Class), cell.SummonCP)
		if live != nil {
			note = fmt.Sprintf("%s    ·    %d HP", cellLabel(cell.Class), live.enemyHP)
		}
		control := guestHint(i, p.keyboard, p.devices)
		if guide == nil {
			if p.keyboard == i {
				control += "     0   Mochila"
			} else if p.devices[i] >= 0 {
				control += "     L1 + Select   Mochila"
			}
		}
		hudInscription(note, 16, h-45, 14, ink)
		hudInscription(fittedLabel(uiFont, control, float32(w-32), 13), 16, h-24, 13, hudMetal)
	}
}

func (p *stageParty) roster(x, y, w int32) {
	m := p.field
	title := fmt.Sprintf("%02d    /    %s", m.data.ID, campaignNames[m.data.ID-1])
	uiText(title, x, y, 21, gold)
	uiText(p.score(), x, y+34, 16, ink)
	for j, txt := range [...]string{"Equipo", "Vida", "Armadura", "Bajas", "CP"} {
		uiText(txt, x+[...]int32{0, 174, 270, 373, 441}[j], y+78, 14, hudMetal)
	}
	for i, seat := range p.seats {
		yy := y + 104 + int32(i)*36
		b := seat.body
		d := &b.level.duel
		rl.DrawRectangle(x-3, yy-4, w, 31, rl.Fade(ink, .045))
		uiText(fmt.Sprintf("J%d   %s", i+1, b.actor.class.label), x, yy, 16, partyColor(i))
		uiText(fmt.Sprintf("%d/%d", d.playerHP, d.hero.maxHealth()), x+174, yy, 15, ink)
		uiText(fmt.Sprint(d.playerArmor), x+270, yy, 15, ink)
		uiText(fmt.Sprint(seat.kills), x+373, yy, 15, gold)
		uiText(fmt.Sprint(b.level.waves.cp), x+441, yy, 15, ink)
		hudMeter(x+174, yy+20, 72, 3, d.playerHP, d.hero.maxHealth(), hudWell, healMint)
		hudMeter(x+270, yy+20, 72, 3, d.playerArmor, max(1, d.hero.stats.armor), hudWell, bronze)
	}
	if len(p.seats) == 3 {
		uiText("Mantén G para ver el mapa del equipo", x, y+223, 14, hudMetal)
	}
	if p.seats[0].body.watchingGuide() {
		uiText("La guía se detiene al abrir el mapa táctico", x, y+260, 15, gold)
	} else if len(p.seats) > 2 {
		uiText(fmt.Sprintf("F5   Cambiar teclado de invitado    ·    J%d", p.keyboard+1), x, y+260, 15, gold)
	}
}

func (p *stageParty) drawTeamPanel(view rl.Rectangle, showMap bool) {
	scale := min(view.Width/560, view.Height/330)
	if scale <= 0 {
		return
	}
	rl.DrawRectangleRec(view, iron)
	rl.DrawRectangleGradientV(int32(view.X), int32(view.Y), int32(view.Width), int32(view.Height), rl.Fade(hudWell, .9), rl.Blank)
	origin := rl.NewVector2(view.X+view.Width/2-250*scale, view.Y+view.Height/2-136*scale)
	rl.BeginMode2D(rl.Camera2D{Offset: origin, Zoom: scale})
	host := p.seats[0].body
	if showMap && host.level.minimap.texture.ID != 0 {
		rl.DrawRectangle(0, 0, 270, 270, hudWell)
		rl.DrawRectangleLines(0, 0, 270, 270, bronze)
		host.level.minimap.draw(host, 270, 270, teamMap)
		uiText("MAPA DEL EQUIPO", 293, 1, 15, gold)
		uiText(stageClock(max(0, p.field.data.Limit-int(p.field.elapsed))), 293, 26, 22, ink)
		for i, seat := range p.seats {
			d := &seat.body.level.duel
			y := int32(66 + i*51)
			uiText(fmt.Sprintf("J%d   %s", i+1, seat.body.actor.class.label), 293, y, 16, partyColor(i))
			hudMeter(293, y+24, 128, 7, d.playerHP, d.hero.maxHealth(), hudWell, healMint)
			uiText(fmt.Sprintf("%d HP", d.playerHP), 432, y+19, 14, ink)
		}
		uiText("Suelta G para ver las bajas", 293, 246, 14, hudMetal)
	} else {
		p.roster(0, 0, 503)
	}
	rl.EndMode2D()
}

func (p *stageParty) drawRoster(w, h int32) {
	scale := min(1.32, float32(w)/580, float32(h)/345)
	if scale <= 0 {
		return
	}
	rl.BeginMode2D(rl.Camera2D{Offset: rl.NewVector2(float32(w)/2-274*scale, float32(h)/2-156*scale), Zoom: scale})
	fieldPlate(0, 0, 548, 312)
	p.roster(23, 20, 503)
	rl.EndMode2D()
}

// Describe a marked point relative to the camera. The ground ring can
// be behind the hero when a delayed switch becomes active.
func (s *scene) fieldDirection(label string, goal rl.Vector3) string {
	v := rl.Vector3Subtract(goal, s.pos)
	distance := rl.Vector3Length(v)
	rise := v.Y
	v.Y = 0
	if distance < 1 {
		return label
	}
	direction := "Delante"
	if rl.Vector3LengthSqr(v) > 1 {
		v = rl.Vector3Normalize(v)
		back := cameraDirection(s.yaw, 0)
		along := rl.Vector3DotProduct(back, v)
		if along > .70 {
			direction = "A tu espalda"
		} else if along > -.70 {
			direction = "A la izquierda"
			if rl.Vector3DotProduct(rl.Vector3CrossProduct(up, back), v) > 0 {
				direction = "A la derecha"
			}
		}
	} else if rise > 1 {
		direction = "Arriba"
	} else if rise < -1 {
		direction = "Abajo"
	}
	return fmt.Sprintf("%s    ·    %s    ·    %.0f m", label, direction, distance)
}

func (s *scene) groupInstruction() string {
	m := s.level.waves
	if m.finished || s.level.duel.playerHP <= 0 {
		return ""
	}
	if s.mineExitRise() > 0 {
		return "Salta y avanza hasta el borde del pozo"
	}
	if m.data.Mode == "guard" {
		low := 100
		var label string
		var pos rl.Vector3
		for i, name := range m.data.Protected {
			ally := m.protectedAlly(name)
			if ally != nil && ally.enemyHP > 0 && ally.healthPercent() < low {
				low, pos = ally.healthPercent(), ally.pos
				label = ally.foe().name
				if len(m.data.Protected) > 1 {
					label = fmt.Sprintf("G%d", i+1)
				}
			}
		}
		if low < 100 && floorDistance(pos, s.pos) > 8 {
			return s.fieldDirection("Defiende a "+label, pos)
		}
	}
	if clue := s.lumanRoute(); clue.text != "" {
		if clue.guard != nil {
			return s.fieldDirection("Guardia bajo el puente", clue.guard.pos)
		}
		return s.fieldDirection("Portal verde", worldPoint(clue.pad.Origin))
	}
	if m.linkedRooms() {
		if warp, ok := s.routePortal(); ok {
			label := "Portal verde"
			if warp.Origin[1] > s.pos.Y+s.heroBody().height {
				label = "Salta al portal verde"
			}
			return s.fieldDirection(label, worldPoint(warp.Origin))
		}
	}
	if e, ok := s.locateMarker(); ok {
		return s.fieldDirection("Pisa la marca dorada", worldPoint(e.Position))
	}
	if pad, ok := s.activeLift(); ok && !s.jumping {
		return s.fieldDirection("Ascensor activo", pad)
	}
	if m.data.ID == 45 && m.armed["switch:room1_enter"] && s.level.inRoom("room1", s.pos) && m.party.alive() > 1 {
		return "Reúne al equipo en el paso central"
	}
	if r := s.springRoute(); r != nil && len(r.path) > 0 {
		if r.target >= 0 {
			return "Sigue la ruta hacia el rival marcado"
		}
		return "Sigue la ruta del radar hasta la salida"
	}
	if m.target < 0 && !m.linkedRooms() {
		if portal, ok := s.routePortal(); ok {
			return s.fieldDirection("Portal verde", worldPoint(portal.Origin))
		}
	}
	if m.target < 0 && m.hasGate && m.data.TimeAttack && m.live() == 0 {
		return s.fieldDirection("Puerta abierta", m.lastGate)
	}
	return ""
}

func guestHint(i, keyboard int, devices [4]int32) string {
	if keyboard == i {
		return "IJKL   Mover     Intro   Atacar     P   Invocar"
	}
	if id := devices[i]; id >= 0 {
		return fmt.Sprintf("Mando %d    ·    X / Cuadrado   Invocar", id+1)
	}
	return "F5   Tomar el control"
}
