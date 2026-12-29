package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type textureAction int

const (
	noTextureAction textureAction = iota
	toggleCustom
	selectExport
	startExport
	openExports
	openCustom
	reloadCustom
)

func (o *optionsMenu) drawTextures(g *gallery) (textureAction, bool) {
	// A long export can finish while another tab is active. Leave the
	// result in its buffered channel until the player returns here.
	select {
	case o.notice = <-o.exportDone:
		o.exportDone = nil
	default:
	}
	const rows = int(reloadCustom)
	if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
		o.row = cycleIndex(o.row, 1, rows)
	}
	if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
		o.row = cycleIndex(o.row, -1, rows)
	}
	selected := textureAction(o.row + 1)
	action := noTextureAction
	step := 0
	if menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) {
		step = -1
	}
	if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) {
		step = 1
	}
	if menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) || (step != 0 && (selected == toggleCustom || selected == selectExport)) {
		action = selected
	}
	state := "Desactivadas"
	if g.settings.CustomTextures {
		state = "Activadas"
	}
	scope := "Todas las texturas"
	if o.textureScope == 1 {
		scope = "Escena en uso"
	} else if o.textureScope > 1 {
		scope = classes[o.textureScope-2].label
	}
	exportLabel := "Exportar originales"
	if o.exportDone != nil {
		exportLabel = "Exportando…"
	}
	labels := [...]string{"Texturas personalizadas", "Extraer desde el juego", "Originales locales", "Carpeta de originales", "Carpeta personalizada", "Aplicar archivos editados"}
	values := [...]string{state, scope, exportLabel, "Abrir carpeta", "Abrir carpeta", "Recargar PNG"}
	for i, label := range labels {
		key := textureAction(i + 1)
		y := float32(130 + i*36)
		lettering(g.body, label, 20, y+6, 16, .4, ink)
		if i == o.row {
			rl.DrawPoly(rl.NewVector2(4, y+14), 4, 4, 0, bronze)
		}
		if key == selectExport {
			centered(g.body, scope, 384, y+6, 15, .3, ink)
			if g.button(rl.NewRectangle(271, y, 36, 28), "<", false) {
				o.row, step, action = i, -1, key
			}
			if g.button(rl.NewRectangle(463, y, 36, 28), ">", false) {
				o.row, step, action = i, 1, key
			}
			continue
		}
		if g.button(rl.NewRectangle(274, y, 224, 28), values[i], i == o.row) {
			o.row, action = i, key
		}
	}
	if action == selectExport {
		if step == 0 {
			step = 1
		}
		o.textureScope = cycleIndex(o.textureScope, step, len(classes)+2)
		action = noTextureAction
	}
	lettering(g.body, "Exporta desde tu instalación local. Edita una copia del PNG", 0, 352, 14, .25, ink)
	lettering(g.body, "y conserva sus subcarpetas en texturas-personalizadas.", 0, 374, 14, .25, ink)
	if o.notice != "" {
		first, second, _ := strings.Cut(o.notice, "\n")
		lettering(g.body, fittedLabel(g.body, first, 480, 13), 0, 407, 13, .15, bronze)
		if second != "" {
			lettering(g.body, fittedLabel(g.body, second, 480, 13), 0, 427, 13, .15, bronze)
		}
	}
	back := g.button(rl.NewRectangle(0, 452, 172, 38), "Volver · Esc / B", true) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight)
	return action, back
}

func (o *optionsMenu) textureAction(action textureAction, p *displaySettings, s *scene, dir string) {
	if dir == "" {
		o.notice = "Carpeta de usuario no disponible."
		return
	}
	var err error
	switch action {
	case toggleCustom:
		next := *p
		next.CustomTextures = !next.CustomTextures
		if next.CustomTextures {
			err = os.MkdirAll(filepath.Join(dir, customFolder), 0755)
		}
		if err == nil {
			err = next.save(dir)
		}
		if err == nil {
			*p = next
			n, bad := localTextures.refresh(next.CustomTextures)
			o.notice = fmt.Sprintf("Reemplazos en uso: %d   ·   PNG inválidos: %d", n, bad)
			if !next.CustomTextures {
				o.notice = "Texturas originales activas."
			}
		}
	case reloadCustom:
		if !p.CustomTextures {
			o.notice = "Activa primero las texturas personalizadas."
			return
		}
		n, bad := localTextures.refresh(true)
		o.notice = fmt.Sprintf("Reemplazos en uso: %d   ·   PNG inválidos: %d", n, bad)
	case openExports, openCustom:
		folder := customFolder
		if action == openExports {
			folder = exportedFolder
		}
		err = openTextureFolder(filepath.Join(dir, folder))
	case startExport:
		if o.exportDone != nil {
			return
		}
		gameDir := o.gameDir
		if s.actor != nil && s.actor.actorPack != "" {
			gameDir = filepath.Dir(s.actor.actorPack)
		} else if s.level != nil && s.level.levelPack != "" {
			gameDir = filepath.Dir(s.level.levelPack)
		}
		var class string
		var refs []string
		if o.textureScope == 1 {
			refs = localTextures.visibleRefs()
		} else if o.textureScope > 1 {
			class = classes[o.textureScope-2].id
		}
		if gameDir == "" {
			o.notice = "No se encontró la carpeta de instalación."
			return
		}
		if o.textureScope == 1 && len(refs) == 0 {
			o.notice = "No hay texturas cargadas en la escena."
			return
		}
		done := make(chan string, 1)
		o.exportDone = done
		o.notice = "Exportando originales desde los paquetes locales…"
		go func() {
			result, err := exportTextures(gameDir, dir, class, refs)
			if err != nil {
				log.Print(err)
				done <- "No se completó la exportación. Consulta el registro."
				return
			}
			done <- result.summary()
		}()
	}
	if err != nil {
		log.Print(err)
		o.notice = "No se pudo completar la operación. Consulta el registro."
	}
}

func openTextureFolder(dir string) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	var program string
	switch runtime.GOOS {
	case "linux":
		program = "xdg-open"
	case "windows":
		program = "explorer.exe"
	case "darwin":
		program = "open"
	default:
		return errors.New("no hay explorador de archivos disponible")
	}
	cmd := exec.Command(program, dir)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
