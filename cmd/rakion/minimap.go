package main

import (
	"fmt"
	"path/filepath"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type arenaMinimap struct {
	rkassets.Minimap
	texture           rl.Texture2D
	walls             minimapWalls
	shader            rl.Shader
	viewLoc, wallsLoc int32
}

func loadMinimap(levels *rkassets.XFS2, dir, name string) (arenaMinimap, error) {
	var result arenaMinimap
	f, setup, err := openPack(filepath.Join(dir, "DataSetup.xfs"))
	if err != nil {
		return result, err
	}
	defer f.Close()
	m, err := setup.ReadMinimap(name)
	if err != nil {
		return result, err
	}
	data, err := levels.ReadFile(m.Texture)
	if err != nil {
		return result, err
	}
	img, err := rkassets.ReadTexture4(data)
	if err != nil {
		return result, err
	}
	size := img.Rect.Size()
	image := rl.NewImage(img.Pix, int32(size.X), int32(size.Y), 1, rl.UncompressedR8g8b8a8)
	result.Minimap, result.texture = m, rl.LoadTextureFromImage(image)
	runtime.KeepAlive(img)
	if result.texture.ID != 0 {
		rl.SetTextureFilter(result.texture, rl.FilterBilinear)
		shader := rl.LoadShaderFromMemory("", minimapFragment)
		if shader.ID != 0 && shader.ID != rl.GetShaderIdDefault() {
			result.shader = shader
			result.viewLoc = rl.GetShaderLocation(shader, "view")
			result.wallsLoc = rl.GetShaderLocation(shader, "walls")
		}
	}
	return result, nil
}

// fragTexCoord spans the radar disk's bounding square, independent of HUD scaling.
const minimapFragment = `#version 330
in vec2 fragTexCoord;
uniform sampler2D texture0;
uniform sampler2D walls;
uniform vec4 view; // player UV, visible fraction of the map, wall slice (-1 if absent)
out vec4 finalColor;
void main() {
    vec2 offset = fragTexCoord - 0.5;
    float r = length(offset);
    float aa = fwidth(r);
    bool atlas = view.z < 0.0;
    if (!atlas && r > 0.5) discard;
    vec2 uv = view.xy + offset * abs(view.z);
    vec3 color = vec3(0.055, 0.09, 0.10);
    if (all(greaterThanEqual(uv, vec2(0))) && all(lessThanEqual(uv, vec2(1)))) {
        vec4 map = texture(texture0, uv);
        color = mix(color, map.rgb, map.a);
        if (view.w >= 0.0) {
            vec2 size = vec2(textureSize(walls, 0));
            float tile = size.x / 4.0;
            vec2 cell = vec2(mod(view.w, 4.0), floor(view.w / 4.0));
            vec2 texel = cell * tile + clamp(uv * tile, vec2(0.5), vec2(tile - 0.5));
            color = mix(color, vec3(0.90, 0.82, 0.62), 0.80 * texture(walls, texel / size).r);
        }
    }
    if (atlas) { finalColor = vec4(color, 1.0); return; }
    color *= 1.0 - 0.22 * smoothstep(0.36, 0.5, r);
    color = mix(color, vec3(0.11, 0.14, 0.14), smoothstep(0.478-aa, 0.478, r));
    float ring = smoothstep(0.483-aa, 0.483, r) * (1.0-smoothstep(0.49-aa, 0.49, r));
    color = mix(color, vec3(0.76, 0.72, 0.57), ring);
    finalColor = vec4(color, 1.0 - smoothstep(0.5-aa, 0.5, r));
}`

type mapMode uint8

const (
	radarMap mapMode = iota
	tacticalMap
	hiddenMap
	teamMap // an inset for the team panel or guide, never a selectable map mode
)

// Keep a six-metre passage wide enough to distinguish two walls, a route
// and a marker. The atlas still uses the entire authored map projection.
func radarZoom(dx, dz float32) float32 {
	return max(2, max(abs32(dx), abs32(dz))/54)
}

func objectiveOffset(d rl.Vector2, radius float32, full bool) rl.Vector2 {
	if full {
		return rl.Vector2Scale(d, 1/max(1, max(abs32(d.X), abs32(d.Y))/(radius-6)))
	}
	// Preserve the bearing even when a nearby goal is under the hero arrow.
	length := rl.Vector2Length(d)
	if length < .001 {
		return d
	}
	return rl.Vector2Scale(d, max(13, min(length, radius-10))/length)
}

// A close rival can fall entirely under the eight-pixel hero icon, even
// on the large map. Preserve the bearing and keep the pin inside the frame.
func duelMapOffset(hero, rival rl.Vector2, radius float32, full bool) rl.Vector2 {
	if !full {
		return objectiveOffset(rival, radius, false)
	}
	d := rl.Vector2Subtract(rival, hero)
	if rl.Vector2LengthSqr(d) < 13*13 {
		rival = rl.Vector2Add(hero, objectiveOffset(d, radius, false))
	}
	return objectiveOffset(rival, radius, true)
}

func (m *arenaMinimap) draw(s *scene, width, height int32, mode mapMode) {
	m.drawMap(s, width, height, mode, nil)
}

type duelRadar struct {
	rival rl.Vector3
	key   string
}

// Leave both rosters room for a full name, three-digit vitals
// and their margins even at the largest interface scale.
func exhibitionMapSide(w, h int32) int32 {
	return min(h-240, w-2*(268+44), 540)
}

func exhibitionRosterWidth(w, side int32) int32 {
	return min(294, (w-side)/2-44)
}

type battleMapPins [len(botLineup{})]struct {
	point rl.Vector2
	label rl.Rectangle
	shown bool
}

// Use the final label placement. In a crowd the number can be several
// rows away from its dot, and either one can be clicked.
func (pins *battleMapPins) pick(at rl.Vector2) int {
	seat, best := -1, float32(10*10)
	for i, p := range pins {
		if !p.shown {
			continue
		}
		if p.label.Width > 0 && rl.CheckCollisionPointRec(at, p.label) {
			return i
		}
		if d := rl.Vector2DistanceSqr(at, p.point); d < best {
			best, seat = d, i
		}
	}
	return seat
}

// Reserve the dots first. Number plates may move aside but must stay
// inside the map and leave every actual position available for clicks.
func (pins *battleMapPins) arrange(area rl.Rectangle) {
	for i := range pins {
		p := &pins[i]
		p.label = rl.Rectangle{}
		if !p.shown {
			continue
		}
		for radius := 1; radius <= 8 && p.label.Width == 0; radius++ {
			best := float32(1e9)
			for row := -radius; row <= radius; row++ {
				for col := -radius; col <= radius; col++ {
					if row != -radius && row != radius && col != -radius && col != radius {
						continue
					}
					dx, dy := 28*float32(col), 23*float32(row)
					cost := dx*dx + dy*dy
					if cost >= best {
						continue
					}
					box := rl.NewRectangle(p.point.X+dx-12, p.point.Y+dy-10, 24, 20)
					if box.X < area.X+1 || box.Y < area.Y+1 ||
						box.X+box.Width > area.X+area.Width-1 || box.Y+box.Height > area.Y+area.Height-1 {
						continue
					}
					if pins.free(i, box) {
						best, p.label = cost, box
					}
				}
			}
		}
	}
}

func (pins *battleMapPins) free(seat int, box rl.Rectangle) bool {
	for j, p := range pins {
		if !p.shown {
			continue
		}
		if abs32(p.point.X-(box.X+12)) < 21 && abs32(p.point.Y-(box.Y+10)) < 19 {
			return false
		}
		if j < seat && p.label.Width > 0 && abs32(p.label.X-box.X) < 26 && abs32(p.label.Y-box.Y) < 22 {
			return false
		}
	}
	return true
}

func (pins *battleMapPins) draw(a *arenaBattle, area rl.Rectangle, focus int) {
	pins.arrange(area)
	// Put all leader lines under the plates, even across team colours.
	for seat, p := range pins {
		if !p.shown || p.label.Width == 0 {
			continue
		}
		to := rl.NewVector2(p.label.X+12, p.label.Y+10)
		rl.DrawLineEx(p.point, to, 2.5, slate)
		rl.DrawLineEx(p.point, to, 1.25, a.ringColor(seat, 0))
	}
	for seat, p := range pins {
		if !p.shown {
			continue
		}
		tint := a.ringColor(seat, 0)
		if seat != focus {
			rl.DrawCircleV(p.point, 6, slate)
			rl.DrawCircleV(p.point, 4.5, tint)
		}
		if p.label.Width == 0 {
			continue
		}
		fill, border := hudWell, tint
		if seat == focus {
			fill, border, tint = gold, slate, slate
		}
		rl.DrawRectangleRounded(p.label, .3, 6, fill)
		rl.DrawRectangleRoundedLines(p.label, .3, 6, border)
		label := fmt.Sprintf("%02d", seat+1)
		uiText(label, int32(p.label.X)+12-textWidth(label, 14)/2, int32(p.label.Y)+3, 14, tint)
	}
}

func markBattleTarget(from, to rl.Vector2) {
	dist := rl.Vector2Distance(from, to)
	if dist > 12 {
		for at := float32(8); at < dist-7; at += 11 {
			begin := rl.Vector2Lerp(from, to, at/dist)
			end := rl.Vector2Lerp(from, to, min(at+6, dist-7)/dist)
			rl.DrawLineEx(begin, end, 3.5, slate)
			rl.DrawLineEx(begin, end, 1.8, gold)
		}
	}
	rl.DrawCircleLinesV(to, 8, gold)
}

func (m *arenaMinimap) drawMap(s *scene, width, height int32, mode mapMode, room *duelRadar) (pins battleMapPins) {
	dx, dz := m.BottomRight[0]-m.UpperLeft[0], m.BottomRight[1]-m.UpperLeft[1]
	if dx == 0 || dz == 0 {
		return
	}
	subject := s.cameraSubject()
	exhibition := s.level.waves != nil && s.level.waves.battle != nil && s.level.waves.battle.series.cpu
	full := mode == tacticalMap || mode == teamMap
	radius, zoom := float32(70), radarZoom(dx, dz)
	center := rl.NewVector2(float32(width)-radius-22, float32(height)-radius-43)
	if mode == teamMap {
		radius = float32(min(width, height)) / 2
		zoom = 1
		center = rl.NewVector2(float32(width)/2, float32(height)/2)
	} else if full {
		side := min(height-152, width-84, int32(540))
		if exhibition {
			side = exhibitionMapSide(width, height)
		}
		radius = float32(side) / 2
		zoom = 1
		center = rl.NewVector2(float32(width)/2, float32(height)/2+3)
		x, y := int32(center.X-radius), int32(center.Y-radius)
		rl.DrawRectangle(0, 0, width, height, rl.Fade(rl.Black, .6))
		fieldPlate(x-13, y-53, side+26, side+116)
		heading := "CARTOGRAFÍA   /   MAPA TÁCTICO"
		if g := s.splitRound(); g != nil {
			heading = fmt.Sprintf("J%d   /   MAPA TÁCTICO", s.level.waves.localNumber())
		}
		uiText(heading, x, y-46, 12, gold)
		_, title := s.level.campaignTitle()
		if title == "" {
			title = s.mapName
		}
		size := int32(20)
		for size > 12 && textWidth(title, size) > side {
			size--
		}
		uiText(title, x, y-30, size, ink)
		if w := s.level.waves; w != nil && len(w.chargers.placements) > 0 {
			mapChargeMark(rl.NewVector2(float32(x+side-33), float32(y-38)))
			uiText("CP", x+side-21, y-46, 13, ink)
		}
		ly := y + side + 8
		if !exhibition {
			drawMapLegend(x, ly, side, room != nil)
		}
		if exhibition {
			m := subject.level.waves
			p := &m.battle.players[m.seat]
			label := p.name + "   " + p.exhibitionTarget()
			uiText(fittedLabel(uiFont, label, float32(side), 15), x, ly, 15, gold)
			hint := "Clic   Seguir     ·     M / Esc   Volver"
			if prompts.row != 0 {
				hint = "Select / B    Volver al combate"
			}
			uiText(hint, x, ly+28, 14, ink)
		} else if room != nil {
			uiText(room.key+"   Ocultar    ·    Esc   Radar", x, ly+29, 14, ink)
			rightText(uiFont, "En juego", float32(x+side), float32(ly+29), 13, .1, gold)
		} else if s.splitRound() != nil {
			keys := "Tab   J1     F8   J2"
			if s.localCount() >= 3 {
				keys += "     F7   J3"
			}
			if s.localCount() >= 4 {
				keys += "     F6   J4"
			}
			uiText(keys+"     Esc   Radar", x, ly+29, 14, ink)
		} else {
			drawActionPlate(x, ly+22, mapPrompt, "Ocultar")
			drawActionPlate(x+123, ly+22, backPrompt, "Volver al radar")
		}
	} else if room != nil {
		radius = 54
		center = rl.NewVector2(73, 176)
		label := room.key + "   Mapa"
		hudInscription(label, 73-textWidth(label, 13)/2, 235, 13, ink)
	} else if s.splitRound() != nil && s.level.waves.guest() != nil {
		hudInscription(fmt.Sprintf("F%d   Mapa táctico", 10-s.level.waves.localNumber()), width-137, height-26, 13, ink)
	} else {
		drawActionPlate(width-151, height-33, mapPrompt, "Mapa táctico")
	}
	u, v := (subject.pos.X-m.UpperLeft[0])/dx, (subject.pos.Z-m.UpperLeft[1])/dz
	view := 1 / zoom
	if full {
		u, v, view = .5, .5, -1
	}
	src := rl.NewRectangle(0, 0, float32(m.texture.Width), float32(m.texture.Height))
	dst := rl.NewRectangle(center.X-radius, center.Y-radius, radius*2, radius*2)
	if m.shader.ID != 0 {
		layer := m.walls.layer(subject.pos.Y + 1) // horizontal cut at torso height
		rl.BeginShaderMode(m.shader)
		rl.SetShaderValue(m.shader, m.viewLoc, []float32{u, v, view, float32(layer)}, rl.ShaderUniformVec4)
		if layer >= 0 {
			rl.SetShaderValueTexture(m.shader, m.wallsLoc, m.walls.texture)
		}
		rl.DrawTexturePro(m.texture, src, dst, rl.Vector2{}, 0, rl.White)
		rl.EndShaderMode()
	} else if full {
		rl.DrawTexturePro(m.texture, src, dst, rl.Vector2{}, 0, rl.White)
	} else {
		rl.DrawCircleV(center, radius, hudWell)
	}
	offset := func(pos rl.Vector3) rl.Vector2 {
		scale := radius * 2 * zoom
		return rl.NewVector2(((pos.X-m.UpperLeft[0])/dx-u)*scale, ((pos.Z-m.UpperLeft[1])/dz-v)*scale)
	}
	limit := radius - 4
	if full {
		limit = radius - 1
	}
	drawSection := func(a, b rl.Vector3) {
		start, end, visible := clipMapLine(offset(a), offset(b), limit, full)
		if visible {
			rl.DrawLineEx(rl.Vector2Add(center, start), rl.Vector2Add(center, end), 1.7, gold)
		}
	}
	for i := range s.level.doors {
		s.level.doors[i].mapSection(subject.pos.Y+1, drawSection)
	}
	pin := func(pos rl.Vector3, c rl.Color, r float32) {
		d := offset(pos)
		limit := radius - r - 4
		if full && (abs32(d.X) > limit || abs32(d.Y) > limit) || !full && d.X*d.X+d.Y*d.Y > limit*limit {
			return
		}
		p := rl.NewVector2(center.X+d.X, center.Y+d.Y)
		rl.DrawCircleV(p, r+1, slate)
		rl.DrawCircleV(p, r, c)
	}
	objective := func(pos rl.Vector3, c rl.Color) {
		p := rl.Vector2Add(center, objectiveOffset(offset(pos), radius, full))
		rl.DrawPoly(p, 4, 6, 0, slate)
		rl.DrawPoly(p, 4, 4.5, 0, c)
	}
	// Keep other floors' supplies on the overview, off the local radar.
	supplies := func(p *pickupProgress, mark func(rl.Vector2)) {
		for _, item := range p.placements {
			if item.collected || !full && abs32(item.transform.M13-subject.pos.Y) > 4 {
				continue
			}
			d := offset(rl.NewVector3(item.transform.M12, 0, item.transform.M14))
			if full && max(abs32(d.X), abs32(d.Y)) < radius-6 || !full && rl.Vector2Length(d) < radius-10 {
				mark(rl.Vector2Add(center, d))
			}
		}
	}
	supplies(s.level.activeItems(), mapHealthMark)
	if w := s.level.waves; w != nil {
		supplies(&w.heals.pickupProgress, mapHealthMark)
		supplies(&w.chargers.pickupProgress, mapChargeMark)
	}
	if t := s.level.tower; t != nil && t.phase == towerSearch {
		objective(worldPoint(t.data.Rooms[t.room].Gate), gold)
	}
	if d := &s.level.duel; room == nil && d.active && d.enemyHP > 0 {
		pin(d.pos, rl.Red, 4)
	}
	if room != nil {
		for _, gate := range s.level.teleports {
			d := offset(worldPoint(gate.Origin))
			if full && max(abs32(d.X), abs32(d.Y)) < radius-6 || !full && rl.Vector2Length(d) < radius-7 {
				rl.DrawPoly(rl.Vector2Add(center, d), 4, 4, 0, rl.Green)
			}
		}
		d := duelMapOffset(offset(subject.pos), offset(room.rival), radius, full)
		mark := rl.Vector2Add(center, d)
		rl.DrawCircleV(mark, 5, hudWell)
		rl.DrawCircleV(mark, 3.8, rl.Red)
	}
	if m := s.level.waves; m != nil {
		warp, routed := s.routePortal()
		guide := s.springRoute()
		if routed && !m.finished {
			objective(worldPoint(warp.Origin), rl.Green)
		} else if q := s.lumanRoute(); q.guard != nil {
			objective(q.guard.pos, gold)
		}
		if !m.finished {
			for _, r := range s.level.rooms["magic square"] {
				if subject.pos.Y >= r.Min[1]-1 && subject.pos.Y < r.Max[1]-1 && s.level.poweredShaft(r) {
					objective(rl.Vector3Lerp(worldPoint(r.Min), worldPoint(r.Max), .5), rl.Green)
				}
			}
			if m.tutorial != nil {
				if p, ok := m.tutorialGoal(s); ok && !routed {
					objective(p, gold)
				}
			} else if guide != nil && len(guide.path) > 0 {
				from := subject.pos
				for _, p := range guide.path {
					a, b, visible := clipMapLine(offset(from), offset(p), limit, full)
					if visible && rl.Vector2DistanceSqr(a, b) > .01 {
						a, b = rl.Vector2Add(center, a), rl.Vector2Add(center, b)
						rl.DrawLineEx(a, b, 3.4, slate)
						rl.DrawLineEx(a, b, 1.6, ink)
					}
					from = p
				}
			} else if goal, hint := s.springExit(); hint != "" {
				objective(goal, gold)
			} else if e, ok := s.locateMarker(); ok && !(routed && m.linkedRooms()) {
				objective(worldPoint(e.Position), gold)
			} else if !routed && m.hasGate && !m.holySpring() && m.live() == 0 {
				objective(m.lastGate, gold)
			}
		}
		if a := m.battle; a != nil {
			goal := a.mapGoal(m.seat)
			from := subject.pos
			for _, step := range a.guidePath(subject, goal) {
				to := step.to.pos
				tint := gold
				if step.portal > 0 {
					to = worldPoint(s.level.teleports[step.portal-1].Origin)
					tint = rl.Green
				}
				start, end, visible := clipMapLine(offset(from), offset(to), limit, full)
				if visible && rl.Vector2DistanceSqr(start, end) > .01 {
					start, end = rl.Vector2Add(center, start), rl.Vector2Add(center, end)
					rl.DrawLineEx(start, end, 3.8, slate)
					rl.DrawLineEx(start, end, 1.85, tint)
				}
				if step.portal > 0 && !full {
					break
				}
				from = step.to.pos
			}
			for _, w := range s.level.teleports {
				pin(worldPoint(w.Origin), rl.Green, 3)
			}
		}
		for i := range m.enemies {
			c := &m.enemies[i]
			if exhibition && i < len(m.battle.players)-1 {
				continue // draw the numbered roster, including seat zero, below
			}
			if c.enemyHP > 0 {
				color := rl.Red
				if c.friendly {
					color = rl.SkyBlue
				} else if guide != nil && guide.target == i {
					continue
				} else if c.marked {
					objective(c.pos, gold)
					continue
				}
				if full || abs32(c.pos.Y-subject.pos.Y) <= 6 {
					pin(c.pos, color, 3)
				}
			}
		}
		if a := m.battle; a != nil {
			if full && exhibition {
				for seat, p := range a.players {
					if p.body.level.duel.playerHP > 0 {
						pins[seat].point = rl.Vector2Add(center, objectiveOffset(offset(p.body.pos), radius, true))
						pins[seat].shown = true
					}
				}
				focus := subject.level.waves.seat
				if c := a.players[focus].exhibitionFocus(); c != nil {
					from := pins[focus].point
					to := rl.Vector2Add(center, objectiveOffset(offset(c.pos), radius, true))
					markBattleTarget(from, to)
				}
				pins.draw(a, dst, focus)
			} else if len(a.guests) > 0 {
				for seat, p := range a.players {
					num := a.number(seat)
					if num == 0 || p.body == subject || p.body.level.duel.playerHP <= 0 {
						continue
					}
					d := offset(p.body.pos)
					if !full && (abs32(p.body.pos.Y-subject.pos.Y) > 6 || rl.Vector2LengthSqr(d) > (radius-7)*(radius-7)) {
						continue
					}
					pt := rl.Vector2Add(center, objectiveOffset(d, radius, full))
					tint := a.ringColor(seat, m.seat)
					rl.DrawCircleV(pt, 6, slate)
					rl.DrawCircleV(pt, 4.5, tint)
					if full {
						x, y := int32(pt.X)+7, int32(pt.Y)-16
						if d.X > radius-30 {
							x -= 31
						}
						if d.Y < 16-radius {
							y += 17
						}
						hudInscription(fmt.Sprintf("J%d", num), x, y, 13, tint)
					}
				}
			}
			goal := a.mapGoal(m.seat)
			if goal != nil && goal.enemyHP > 0 {
				objective(goal.pos, gold)
			}
		}
		if guide != nil && len(guide.path) > 0 {
			objective(guide.path[len(guide.path)-1], gold)
		}
		if p := m.party; p != nil {
			if m.data.Mode == "guard" {
				for i, name := range m.data.Protected {
					ally := m.protectedAlly(name)
					if ally == nil || ally.enemyHP <= 0 {
						continue
					}
					at := rl.Vector2Add(center, objectiveOffset(offset(ally.pos), radius, full))
					tint := healMint
					if ally.healthPercent() < 35 {
						tint = hudAmber
					}
					x, y := int32(at.X), int32(at.Y)
					rl.DrawCircleV(at, 9, slate)
					rl.DrawCircleLines(x, y, 9, tint)
					label := fmt.Sprintf("G%d", i+1)
					if mode == tacticalMap {
						label += fmt.Sprintf("   %d %%", ally.healthPercent())
					}
					hudInscription(label, x-7, y-6, 12, tint)
				}
			}
			for i, seat := range p.seats {
				if seat.body == subject || seat.body.level.duel.playerHP <= 0 {
					continue
				}
				d := objectiveOffset(offset(seat.body.pos), radius, full)
				pt := rl.Vector2Add(center, d)
				rl.DrawCircleV(pt, 6, slate)
				rl.DrawCircleV(pt, 4.5, partyColor(i))
				if full && rl.Vector2Distance(offset(subject.pos), d) > 15 {
					hudInscription(fmt.Sprintf("J%d", i+1), int32(pt.X)+6, int32(pt.Y)-10, 12, partyColor(i))
				}
			}
		}
	}
	forward := rl.Vector3Negate(cameraDirection(float64(subject.facing)*rl.Deg2rad, 0))
	dir := rl.Vector2Normalize(rl.NewVector2(forward.X/dx, forward.Z/dz))
	player := offset(subject.pos)
	center = rl.Vector2Add(center, rl.NewVector2(max(-radius, min(radius, player.X)), max(-radius, min(radius, player.Y))))
	tip := rl.NewVector2(center.X+7*dir.X, center.Y+7*dir.Y)
	rl.DrawCircleV(center, 8, hudWell)
	tint := rl.SkyBlue
	if exhibition {
		tint = gold
	}
	for _, side := range [...]float32{-1, 1} {
		wing := rl.NewVector2(center.X-4*dir.X+side*5*dir.Y, center.Y-4*dir.Y-side*5*dir.X)
		rl.DrawLineEx(wing, tip, 3, tint)
	}
	return pins
}

func drawMapLegend(x, ly, side int32, duel bool) {
	for i, mark := range []struct {
		label string
		c     rl.Color
	}{{"Héroe", rl.SkyBlue}, {"Rival", rl.Red}, {"Aliado", rl.SkyBlue}, {"Objetivo", gold}, {"Portal", rl.Green}, {"Salud", healMint}} {
		lx := x + int32(i)*side/6
		if duel {
			if i == 2 || i == 3 {
				continue
			}
			column := i
			if i > 3 {
				column -= 2
			}
			lx = x + int32(column)*side/4
		}
		pt := rl.NewVector2(float32(lx+5), float32(ly+8))
		if i == 5 {
			mapHealthMark(pt)
		} else if i >= 3 {
			rl.DrawPoly(pt, 4, 5, 0, mark.c)
		} else if i == 0 {
			rl.DrawText("^", lx, ly, 14, mark.c)
		} else {
			rl.DrawCircleV(pt, 4, mark.c)
		}
		uiText(mark.label, lx+15, ly, 12, ink)
	}
}

func mapChargeMark(at rl.Vector2) {
	rl.DrawCircleV(at, 6, hudWell)
	rl.DrawPoly(at, 4, 5, 0, rl.SkyBlue)
	rl.DrawPoly(at, 4, 2, 0, hudWell)
}

func mapHealthMark(at rl.Vector2) {
	x, y := int32(at.X), int32(at.Y)
	rl.DrawCircle(x, y, 6, hudWell)
	rl.DrawRectangle(x-4, y-1, 9, 3, healMint)
	rl.DrawRectangle(x-1, y-4, 3, 9, healMint)
}
