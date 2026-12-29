package main

import (
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type gameConsole struct {
	open                     bool
	input                    []rune
	cursor, anchor           int // rune indices; a nonempty range is the selection
	reply                    string
	selected                 int
	cycle                    []consoleEntry // original matches while Tab cycles the filled text
	history                  []string
	recall                   int // number of entries back from the draft
	draft                    string
	draftCursor, draftAnchor int
}

type consoleEntry struct{ name, alias, hint, usage, example string }

var commandList = []consoleEntry{
	{"/caos", "/chaos", "Transformar al héroe", "[off]", "/caos off"},
	{"/noclip", "/noclip", "Habilitar vuelo con triple salto", "[on|off]", "/noclip on"},
	{"/stats", "/estadisticas", "Ver atributos de la clase", "", "/stats"},
	{"/hitbox", "/hitboxes", "Mostrar u ocultar contactos", "[on|off]", "/hitbox on"},
	{"/practica", "/práctica", "Abrir la sala de ataques", "", "/practica"},
	{"/blanco", "/blanco", "Elegir el rival en práctica", "[rival]", "/blanco nak"},
	{"/grupo", "/grupo", "Rodear al héroe con seis blancos", "[rival]", "/grupo panzer"},
	{"/derribo", "/derribo", "Ensayar una caída en práctica", "[atras]", "/derribo atras"},
	{"/tiempo", "/tiempo", "Ajustar el cielo de Icefield", "[0–120|dia|perihelio|superluna]", "/tiempo 10"},
	{"/sol", "/sol", "Dónde mirar para ver el sol", "", "/sol"},
	{"/luna", "/luna", "Dónde mirar para ver la luna", "", "/luna"},
	{"/ayuda", "/help", "Consultar los comandos", "[comando]", "/ayuda noclip"},
}

func consoleTopic(name string) (consoleEntry, bool) {
	name = "/" + strings.TrimPrefix(name, "/")
	switch name {
	case "/?":
		name = "/ayuda"
	case "/estadísticas":
		name = "/stats"
	}
	for _, entry := range commandList {
		if name == entry.name || name == entry.alias {
			return entry, true
		}
	}
	return consoleEntry{}, false
}

func (e consoleEntry) syntax() string {
	return strings.TrimSpace(e.name + " " + e.usage)
}

var consoleArguments = func() map[string][]string {
	args := map[string][]string{
		"/caos": {"off"}, "/chaos": {"off"},
		"/noclip": {"on", "off"}, "/hitbox": {"on", "off"}, "/hitboxes": {"on", "off"},
		"/derribo": {"atras"}, "/tiempo": {"dia", "perihelio", "superluna", "0", "1", "10", "120"},
	}
	for _, target := range practiceTargets() {
		args["/blanco"] = append(args["/blanco"], target.id)
	}
	args["/grupo"] = args["/blanco"]
	return args
}()

func completions(input string) []consoleEntry {
	prefix := strings.ToLower(strings.TrimLeft(input, " "))
	var matches []consoleEntry
	if name, arg, ok := strings.Cut(prefix, " "); ok {
		if name == "/ayuda" || name == "/help" || name == "/?" {
			arg = strings.TrimSpace(arg)
			if strings.Contains(arg, " ") {
				return nil
			}
			for _, topic := range completions("/" + strings.TrimPrefix(arg, "/")) {
				value := topic.name
				if !strings.HasPrefix(arg, "/") {
					value = strings.TrimPrefix(value, "/")
				}
				matches = append(matches, consoleEntry{name: name + " " + value, hint: topic.hint})
			}
			return matches
		}
		for _, option := range consoleArguments[name] {
			if strings.HasPrefix(option, strings.TrimSpace(arg)) {
				matches = append(matches, consoleEntry{name: name + " " + option})
			}
		}
		return matches
	}
	for _, cmd := range commandList {
		switch {
		case strings.HasPrefix(cmd.name, prefix):
			matches = append(matches, cmd)
		case strings.HasPrefix(cmd.alias, prefix):
			cmd.name = cmd.alias
			matches = append(matches, cmd)
		}
	}
	return matches
}

// Commands operate on the current local match. A successful transformation
// closes the console so that the player sees the form immediately.
func (s *scene) consoleCommand(input string) (string, bool) {
	command := strings.Join(strings.Fields(strings.ToLower(input)), " ")
	name, arg, hasArg := strings.Cut(command, " ")
	if name == "/ayuda" || name == "/help" || name == "/?" {
		if !hasArg {
			var names []string
			for _, entry := range commandList {
				names = append(names, entry.name)
			}
			return strings.Join(names, "  ") + "\nEscribe /ayuda comando para ver su uso.\nEjemplo: /ayuda noclip", false
		}
		if topic, ok := consoleTopic(arg); ok {
			return fmt.Sprintf("%s\nUso: %s\nEjemplo: %s", topic.hint, topic.syntax(), topic.example), false
		}
		return "No hay ayuda para ese comando. Escribe /ayuda para ver la lista.", false
	}
	if command == "/tiempo" || strings.HasPrefix(command, "/tiempo ") || command == "/sol" || command == "/luna" {
		if !s.level.hasSolarCycle() || s.showSector {
			return "Este escenario no tiene ciclo solar. Pruébalo en Icefield.", false
		}
		if command == "/sol" || command == "/luna" {
			return s.skyBearing(command == "/luna"), false
		}
		if command == "/tiempo" {
			cover := skyCloudCover(s.level.skySeconds)
			weather := "parcialmente nublado"
			if cover <= .08 {
				weather = "despejado"
			} else if cover >= .82 {
				weather = "cubierto"
			}
			return fmt.Sprintf("Reloj del cielo: ×%d · %s.\n/tiempo 10 acelera; 1 normal; 0 detiene.\n/tiempo dia salta al mediodía.\nEventos: /tiempo perihelio y /tiempo superluna.", s.level.skySpeed, weather), false
		}
		if command == "/tiempo perihelio" {
			s.level.skySeconds = nearSun.nextPeak(s.level.skySeconds)
			return "Perihelio: amanecer dorado. Usa /sol para localizarlo.", true
		}
		if command == "/tiempo superluna" {
			s.level.skySeconds = nearMoon.nextPeak(s.level.skySeconds)
			return "Superluna. Usa /luna para localizarla.", true
		}
		if command == "/tiempo dia" || command == "/tiempo día" {
			s.level.skySeconds = math.Ceil(s.level.skySeconds/skyCycleSeconds) * skyCycleSeconds
			return "Mediodía. Usa /sol para localizar el disco solar.", true
		}
		speed, err := strconv.Atoi(strings.TrimPrefix(command, "/tiempo "))
		if err != nil || speed < 0 || speed > 120 {
			return "Uso: /tiempo N (entero de 0 a 120).", false
		}
		s.level.skySpeed = speed
		if speed == 0 {
			return "Cielo detenido. /tiempo 1 lo reanuda.", true
		}
		return fmt.Sprintf("Reloj del cielo: ×%d.", speed), true
	}
	if command == "/grupo" || strings.HasPrefix(command, "/grupo ") {
		if err := s.startPracticeGroup(strings.TrimSpace(strings.TrimPrefix(command, "/grupo"))); err != nil {
			return err.Error(), false
		}
		return "Seis blancos en posición. /practica vuelve al blanco único.", true
	}
	if command == "/blanco" || strings.HasPrefix(command, "/blanco ") {
		return s.selectPracticeTarget(strings.TrimPrefix(command, "/blanco "))
	}
	switch command {
	case "/noclip", "/noclip on", "/noclip off":
		return s.setNoclip(command == "/noclip on" || command == "/noclip" && !s.noclipEnabled)
	case "/derribo", "/derribo atras", "/derribo atrás":
		if s.level == nil || !s.level.practiceFloor || !s.knockPlayerDown(command == "/derribo") {
			return "Usa /derribo en práctica, con el héroe normal listo.", false
		}
		if p := s.level.duel.practice; p != nil {
			p.demo = false
		}
		return "Derribado: mantén WASD o el stick para rodar en cuatro direcciones; pulsa ataque para contraatacar.", true
	case "/practica", "/práctica":
		if s.level == nil {
			return "Entra en una arena con un héroe v292.", false
		}
		if err := s.openPractice(s.level.levelPack); err != nil {
			return err.Error(), false
		}
		return "Sala de ataques. Y: tomar el control.", true
	case "/hitbox", "/hitboxes", "/hitbox on", "/hitboxes on", "/hitbox off", "/hitboxes off":
		if s.level == nil || s.actor == nil || !s.onFloor {
			return "Entra en una arena o etapa con un héroe.", false
		}
		switch {
		case strings.HasSuffix(command, " on"):
			s.showHitboxes = true
		case strings.HasSuffix(command, " off"):
			s.showHitboxes = false
		default:
			s.showHitboxes = !s.showHitboxes
		}
		s.level.combatFX.contactSample = combatSample{}
		s.level.combatFX.debugTraces = nil
		s.level.combatFX.confirmed = nil
		if s.showHitboxes {
			return "Hitbox: verde = héroe/aliado, azul = rival, amarillo = arma, naranja = ataque, rojo = peligro, violeta = interacción.", true
		}
		return "Hitbox desactivadas.", true
	case "/stats", "/estadisticas", "/estadísticas":
		if s.actor == nil || s.actor.class == nil {
			return "Selecciona una clase para consultar sus atributos.", false
		}
		return s.combatClass().statSheet(), false
	case "/caos", "/chaos", "/caos off", "/chaos off":
	default:
		if !strings.HasPrefix(command, "/") {
			return "Empieza el comando con /.", false
		}
		if entry, ok := consoleTopic(name); ok {
			return "Uso: " + entry.syntax() + "\nEjemplo: " + entry.example, false
		}
		return "Comando desconocido. Prueba /ayuda.", false
	}
	if s.actor == nil || s.actor.class == nil || s.level == nil || !s.onFloor {
		return "Entra en una arena o etapa con un héroe.", false
	}
	if strings.HasSuffix(command, " off") {
		s.level.setChaosTime(0)
		return "Forma normal.", true
	}
	if m := s.level.waves; m != nil && m.finished {
		return "La etapa ha terminado.", false
	}
	if s.level.duel.recovering() {
		return "Espera a que el héroe termine de levantarse.", false
	}
	if t := s.level.tower; t != nil && (t.phase == towerWon || t.phase == towerLost) {
		return "La etapa ha terminado.", false
	}
	if err := s.actor.prepareChaos(s.shader); err != nil {
		log.Printf("Consola: %v", err)
		return "No se pudo cargar la forma Chaos de la v292.", false
	}
	s.level.setChaosTime(chaosDuration)
	return fmt.Sprintf("Chaos: %s · %d s", s.actor.class.label, chaosDuration), true
}

func (s *scene) skyBearing(moon bool) string {
	body := skySun(s.level.skySeconds)
	label := "Sol"
	if moon {
		body = rl.Vector3Scale(body, -1)
		label = "Luna"
		if body.Y < 0 {
			return "La luna está bajo el horizonte.\nUsa /tiempo superluna para ver la próxima."
		}
	} else if body.Y < 0 {
		return "El sol está bajo el horizonte.\nUsa /tiempo dia para pasar al mediodía."
	}
	cam := s.lastCamera
	if cam.Fovy == 0 {
		cam = s.viewCamera()
	}
	f := rl.Vector3Subtract(cam.Target, cam.Position)
	turn := math.Atan2(float64(-f.Z*body.X+f.X*body.Z), float64(f.X*body.X+f.Z*body.Z)) * 180 / math.Pi
	bearing := "Mira al frente"
	if math.Abs(turn) > 6 {
		side := "a la derecha"
		if turn < 0 {
			side = "a la izquierda"
		}
		bearing = fmt.Sprintf("Gira %.0f° %s", math.Abs(turn), side)
	}
	return fmt.Sprintf("%s.\n%s: %.0f° sobre el horizonte.\nLas nubes y el relieve pueden tapar la vista.", bearing, label, math.Asin(float64(body.Y))*180/math.Pi)
}

func (c *gameConsole) begin() {
	*c = gameConsole{open: true, history: c.history}
	c.setLine("/")
}

func (c *gameConsole) edited() {
	c.reply, c.selected, c.cycle, c.recall = "", 0, nil, 0
}

// Use the typed character: the slash is Shift+7 on Spanish keyboards.
func (c *gameConsole) readInput() (opening bool) {
	if !c.open && rl.IsKeyPressed(rl.KeyF11) {
		c.begin()
		opening = true
	}
	for ch := rl.GetCharPressed(); ch != 0; ch = rl.GetCharPressed() {
		if !c.open {
			if ch != '/' {
				continue
			}
			c.begin()
			opening = true
		}
		if ch == '/' && c.reply != "" {
			c.setLine("/")
			c.edited()
			continue
		}
		if (rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)) && !rl.IsKeyDown(rl.KeyRightAlt) {
			continue
		}
		c.insert(string(ch))
	}
	return opening
}

func (c *gameConsole) matches() []consoleEntry {
	if c.cycle != nil {
		return c.cycle
	}
	if c.anchor != c.cursor {
		return nil
	}
	return completions(string(c.input[:c.cursor]))
}

func (c *gameConsole) complete(step int) {
	if c.cycle != nil {
		c.selected = cycleIndex(c.selected, step, len(c.cycle))
	} else {
		matches := c.matches()
		if len(matches) == 0 {
			return
		}
		c.cycle = matches
		if step < 0 {
			c.selected = cycleIndex(c.selected, step, len(matches))
		}
	}
	c.applySuggestion(c.cycle[c.selected].name)
}

func (c *gameConsole) recallCommand(step int) {
	if c.recall == 0 {
		c.draft = string(c.input)
		c.draftCursor, c.draftAnchor = c.cursor, c.anchor
	}
	c.recall = max(0, min(len(c.history), c.recall+step))
	text := c.draft
	if c.recall > 0 {
		text = c.history[len(c.history)-c.recall]
	}
	c.setLine(text)
	if c.recall == 0 {
		c.cursor, c.anchor = c.draftCursor, c.draftAnchor
	}
	c.cycle, c.selected, c.reply = nil, 0, ""
}

func (c *gameConsole) edit(s *scene, opening bool) (notice string) {
	ctrl := rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	shift := rl.IsKeyDown(rl.KeyLeftShift) || rl.IsKeyDown(rl.KeyRightShift)
	c.editLine(ctrl, shift)
	step := 0
	if rl.IsKeyPressed(rl.KeyUp) {
		step = -1
	} else if rl.IsKeyPressed(rl.KeyDown) {
		step = 1
	}
	wheel := rl.GetMouseWheelMove()
	if wheel != 0 {
		step = 1
		if wheel > 0 {
			step = -1
		}
	}
	if step != 0 {
		empty := len(c.input) == 0 || string(c.input) == "/"
		if wheel == 0 && len(c.history) > 0 && (c.recall > 0 || ctrl || empty && step < 0 && c.selected == 0) {
			c.recallCommand(-step)
		} else if matches := c.matches(); len(matches) > 0 {
			c.selected = cycleIndex(c.selected, step, len(matches))
			c.recall = 0
			c.reply = ""
			if c.cycle != nil {
				c.applySuggestion(matches[c.selected].name)
			}
		}
	}
	if rl.IsKeyPressed(rl.KeyTab) {
		step := 1
		if shift {
			step = -1
		}
		c.complete(step)
	}
	if rl.IsKeyPressed(rl.KeyF1) {
		name, _, _ := strings.Cut(strings.TrimSpace(string(c.input)), " ")
		if matches := c.matches(); name != "/" && len(matches) > 0 {
			name, _, _ = strings.Cut(matches[c.selected].name, " ")
		}
		c.reply, _ = s.consoleCommand(strings.TrimSpace("/ayuda " + strings.TrimPrefix(name, "/")))
	}
	if rl.IsKeyPressed(rl.KeyEscape) || (!opening && rl.IsKeyPressed(rl.KeyF11)) {
		c.open = false
	} else if rl.IsKeyPressed(rl.KeyEnter) || rl.IsKeyPressed(rl.KeyKpEnter) {
		return c.submit(s, shift)
	}
	return notice
}

func (c *gameConsole) submit(s *scene, stayOpen bool) string {
	command := strings.TrimSpace(string(c.input))
	if command == "" || command == "/" {
		return ""
	}
	if len(c.history) == 0 || c.history[len(c.history)-1] != command {
		c.history = append(c.history, command)
		if len(c.history) > 32 {
			c.history = c.history[1:]
		}
	}
	c.edited()
	reply, applied := s.consoleCommand(command)
	c.reply = reply
	if applied {
		c.setLine("/")
		if !stayOpen {
			c.open = false
			return reply
		}
	}
	return ""
}

// A compact HUD panel: the input stays anchored to the lower left while
// the list of matching commands grows upwards.
func (c *gameConsole) draw(font rl.Font, p displaySettings) {
	w, h := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	scale := p.scale(w, h, 960, 580)
	if scale <= 0 {
		return
	}
	matches := c.matches()
	if c.reply != "" {
		matches = nil
	}
	rows := min(len(matches), 6)
	first := max(0, c.selected-rows+1)
	width := min(float32(424), w/scale*.49)
	height := float32(124 + 26*rows)
	var replyLines []string
	if c.reply != "" {
		replyLines = consoleReplyLines(c.reply, func(text string) bool {
			return rl.MeasureTextEx(font, text, 12*1.16, 0).X <= width-32
		})
		height += 10 + 18*float32(len(replyLines))
	}
	x, y := float32(16), h/scale-height-16
	panel := rl.NewRectangle(x, y, width, height)
	mouse := rl.Vector2Scale(rl.GetMousePosition(), 1/scale)
	rl.BeginMode2D(rl.Camera2D{Zoom: scale})
	defer rl.EndMode2D()
	rl.DrawRectangleRounded(panel, .10, 12, rl.NewColor(19, 24, 25, 232))
	rl.DrawRectangleRoundedLines(panel, .10, 12, rl.Fade(bronze, .72))
	rl.DrawPoly(rl.NewVector2(x+19, y+18), 4, 4, 0, bronze)
	lettering(font, "CONSOLA  /  LOCAL", x+32, y+10, 11, 1.3, ink)
	header := "EN PAUSA"
	if rows < len(matches) {
		header = fmt.Sprintf("%d/%d   ·   EN PAUSA", c.selected+1, len(matches))
	}
	rightText(font, header, x+width-15, y+10, 10, 1, bronze)
	rowY := y + 33
	for i := first; i < first+rows; i++ {
		entry := matches[i]
		row := rl.NewRectangle(x+8, rowY, width-16, 25)
		hover := rl.CheckCollisionPointRec(mouse, row)
		if i == c.selected || hover {
			rl.DrawRectangleRounded(row, .28, 8, rl.Fade(bronze, .16))
		}
		lettering(font, entry.name, x+18, rowY+3, 14, .2, ink)
		rightText(font, entry.hint, x+width-18, rowY+5, 12, 0, dim)
		if hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
			c.applySuggestion(entry.name)
			c.edited()
		}
		rowY += 26
	}
	if c.reply != "" {
		for _, line := range replyLines {
			lettering(font, line, x+16, rowY+4, 12, 0, ink)
			rowY += 18
		}
		rowY += 10
	}
	guide := "Escribe un comando   ·   F1 para ver la ayuda"
	name, _, _ := strings.Cut(strings.TrimSpace(string(c.input)), " ")
	if entry, ok := consoleTopic(name); ok {
		guide = "Uso: " + entry.syntax() + "   ·   F1 ayuda"
	} else if name != "" && name != "/" && len(matches) == 0 && c.reply == "" {
		guide = "Sin coincidencias   ·   Escribe /ayuda para ver los comandos"
	}
	if c.reply != "" && name != "/" {
		guide = "Edita la línea o pulsa / para otro comando"
	}
	lettering(font, guide, x+16, rowY+2, 11, 0, bronze)
	rowY += 22
	field := rl.NewRectangle(x+8, rowY+2, width-16, 34)
	rl.DrawRectangleRounded(field, .32, 8, rl.NewColor(9, 14, 15, 228))
	firstChar, endChar := 0, len(c.input)
	measure := func(from, to int) float32 {
		return rl.MeasureTextEx(font, string(c.input[from:to]), 19, .3).X
	}
	for firstChar < c.cursor && measure(firstChar, c.cursor) > field.Width-36 {
		firstChar++
	}
	for endChar > c.cursor && measure(firstChar, endChar) > field.Width-36 {
		endChar--
	}
	visible := c.input[firstChar:endChar]
	textPos := rl.NewVector2(x+20, field.Y+6)
	if rl.CheckCollisionPointRec(mouse, field) && rl.IsMouseButtonPressed(rl.MouseButtonLeft) {
		c.cursor = firstChar
		for c.cursor < endChar && mouse.X-textPos.X > (measure(firstChar, c.cursor)+measure(firstChar, c.cursor+1))/2 {
			c.cursor++
		}
		if !rl.IsKeyDown(rl.KeyLeftShift) && !rl.IsKeyDown(rl.KeyRightShift) {
			c.anchor = c.cursor
		}
		c.edited()
	}
	start, end := c.selection()
	start, end = max(start, firstChar), min(end, endChar)
	if start < end {
		left := measure(firstChar, start)
		rl.DrawRectangleRec(rl.NewRectangle(textPos.X+left, textPos.Y, measure(firstChar, end)-left, 22), rl.Fade(bronze, .42))
	}
	if len(visible) == 0 {
		rl.DrawTextEx(font, "/comando", textPos, 19, .3, dim)
	}
	rl.DrawTextEx(font, string(visible), textPos, 19, .3, ink)
	caret := textPos.X + measure(firstChar, c.cursor) + 1
	if c.cursor == len(c.input) && len(c.input) > 0 && c.selected < len(matches) {
		prefix := strings.ToLower(string(c.input))
		if suffix, ok := strings.CutPrefix(matches[c.selected].name, prefix); ok && caret+rl.MeasureTextEx(font, suffix, 19, .3).X < field.X+field.Width-8 {
			rl.DrawTextEx(font, suffix, rl.NewVector2(caret, textPos.Y), 19, .3, dim)
		}
	}
	if int(rl.GetTime()*2)%2 == 0 {
		rl.DrawRectangleRec(rl.NewRectangle(caret, textPos.Y+2, 1.5, 17), bronze)
	}
	lettering(font, "TAB  Completar   ·   Flechas  Elegir   ·   INTRO  Ejecutar", x+16, field.Y+40, 11, .35, ink)
	rightText(font, "ESC  Cerrar", x+width-16, field.Y+40, 11, .35, dim)
}
