package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const installPreference = "instalacion.json"

func savedInstall(config string) string {
	if config == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(config, installPreference))
	var dir string
	if err != nil || json.Unmarshal(b, &dir) != nil || !filepath.IsAbs(dir) {
		return ""
	}
	return dir
}

// Check the three required indices without unpacking or modifying player data.
func validateInstall(dir string) error {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return errors.New("No se puede abrir esa carpeta.")
	}
	var missing []string
	names := []string{"ModelsSV.xfs", "LevelsSV.xfs", "TexturesSV.xfs"}
	for _, n := range names {
		if _, ok := fileSize(filepath.Join(dir, n)); !ok {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("Faltan: %s", strings.Join(missing, ", "))
	}
	for _, n := range names {
		f, _, err := openPack(filepath.Join(dir, n))
		if err != nil {
			return fmt.Errorf("No se puede leer %s como paquete XFS2.", n)
		}
		f.Close()
	}
	return nil
}

func rememberInstall(config, dir string) error {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if err := validateInstall(dir); err != nil {
		return err
	}
	b, err := json.Marshal(dir)
	if err != nil {
		return err
	}
	return savePreference(config, installPreference, string(b))
}

const installRows = 6

type installBrowser struct {
	dir, notice    string
	folders        []string
	cursor, offset int
	ready          bool
}

// An invalid drop or paste must never confirm the last valid installation.
// Leave the list visible so the player can recover without starting over.
func (b *installBrowser) browse(path string) {
	b.ready, b.cursor = false, -1
	path, err := filepath.Abs(path)
	if err != nil {
		b.notice = "Ruta no válida."
		return
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		b.notice = "No se pudo abrir esa carpeta. Elige otra o pulsa F5 para volver a comprobar la actual."
		return
	}
	old := b.dir
	b.dir, b.offset, b.folders = path, 0, nil
	for _, e := range entries {
		p := filepath.Join(path, e.Name())
		if !e.IsDir() {
			if e.Type()&os.ModeSymlink == 0 {
				continue
			}
			if info, err := os.Stat(p); err != nil || !info.IsDir() {
				continue
			}
		}
		b.folders = append(b.folders, p)
		if p == old {
			b.cursor = len(b.folders) - 1
		}
	}
	if err := validateInstall(path); err != nil {
		b.notice = err.Error()
	} else {
		b.ready = true
		b.notice = "Paquetes encontrados. Pulsa Intro o A para usar esta carpeta."
	}
	b.selectRow(b.cursor)
}

func (b *installBrowser) paste(text string) {
	path := strings.Trim(strings.TrimSpace(text), "\"")
	if !filepath.IsAbs(path) {
		b.ready, b.cursor = false, -1
		b.notice = "Copia la ruta completa de la carpeta. Pulsa F5 para volver a comprobar la actual."
		return
	}
	b.browse(path)
}

func (b *installBrowser) selectRow(i int) {
	if len(b.folders) == 0 {
		b.cursor, b.offset = -1, 0
		return
	}
	b.cursor = min(max(i, 0), len(b.folders)-1)
	b.offset = min(b.cursor, max(b.offset, b.cursor-installRows+1))
}

func (b *installBrowser) scroll(delta int) {
	b.offset = max(0, min(len(b.folders)-installRows, b.offset+delta))
	b.selectRow(min(b.offset+installRows-1, max(b.offset, b.cursor)))
}

func (b *installBrowser) selected() string {
	if b.cursor < 0 || b.cursor >= len(b.folders) {
		return ""
	}
	return b.folders[b.cursor]
}

func (g *gallery) folderRow(y int32, name string, selected bool) bool {
	box := rl.NewRectangle(0, float32(y), 708, 30)
	hover := rl.CheckCollisionPointRec(g.mouse, box)
	fill, label := rl.Fade(ink, .04), ink
	if selected {
		fill, label = rl.Fade(bronze, .20), gold
	}
	if hover {
		fill, label = ink, iron
	}
	rl.DrawRectangleRec(box, fill)
	if selected {
		rl.DrawRectangle(0, y, 3, 30, bronze)
	}
	rl.DrawRectangle(15, y+10, 16, 11, label)
	rl.DrawRectangle(15, y+8, 7, 2, label)
	for r := []rune(name); len(r) > 1 && textWidth(name, 15) > 620; {
		r = r[:len(r)-1]
		name = string(r) + "…"
	}
	uiText(name, 44, y+6, 15, label)
	uiText("→", 674, y+4, 17, label)
	return hover && rl.IsMouseButtonPressed(rl.MouseButtonLeft)
}

// Use the same browser on both platforms. No native picker or original UI assets
// are required; the selected directory remains independent of the executable.
func chooseInstall(config, start string, first bool) (string, bool) {
	home, _ := os.UserHomeDir()
	if home == "" {
		home, _ = os.Getwd()
	}
	var b installBrowser
	if start == "" {
		start = home
	}
	b.browse(start)
	if b.dir == "" && start != home {
		b.browse(home)
		if !b.ready {
			b.notice = "La instalación anterior no está disponible. Elige su nueva carpeta."
		}
	}
	g := gallery{body: uiFont, settings: &displaySettings{Interface: 100}}
	label := "Guardar para el próximo inicio"
	if first {
		label = "Usar esta carpeta y jugar"
	}
	for !rl.WindowShouldClose() {
		if rl.IsFileDropped() {
			if paths := rl.LoadDroppedFiles(); len(paths) > 0 {
				b.browse(paths[0])
			}
		}
		if wheel := int(rl.GetMouseWheelMove()); wheel != 0 {
			b.scroll(-wheel)
		}
		if menuPress(rl.KeyUp, rl.GamepadButtonLeftFaceUp) {
			b.selectRow(b.cursor - 1)
		}
		if menuPress(rl.KeyDown, rl.GamepadButtonLeftFaceDown) {
			b.selectRow(b.cursor + 1)
		}
		if menuPress(rl.KeyPageDown, rl.GamepadButtonRightTrigger1) {
			b.scroll(installRows)
		}
		if menuPress(rl.KeyPageUp, rl.GamepadButtonLeftTrigger1) {
			b.scroll(-installRows)
		}
		var next string
		accept := menuPress(rl.KeyEnter, rl.GamepadButtonRightFaceDown) || rl.IsKeyPressed(rl.KeyKpEnter)
		confirm := accept && b.ready
		if menuPress(rl.KeyRight, rl.GamepadButtonLeftFaceRight) || accept && !b.ready {
			next = b.selected()
		}
		cancel, paste, drives := false, false, false
		g.frame(nil, func() {
			g.panel((g.width-852)/2, (g.height-570)/2, func() {
				lettering(uiFont, "RAKION INTERNACIONAL    /    v292", 0, 0, 14, 1.5, bronze)
				rl.DrawLine(338, 9, 852, 9, rl.Fade(bronze, .42))
				lettering(uiFont, "Elige la carpeta del juego", 0, 29, 34, 0, ink)
				lettering(uiFont, "Busca tu instalación original, pega su ruta o arrastra la carpeta a esta ventana.", 0, 82, 16, 0, ink)
				if (g.button(rl.NewRectangle(0, 123, 150, 34), "← Subir un nivel", false) ||
					menuPress(rl.KeyLeft, rl.GamepadButtonLeftFaceLeft) || rl.IsKeyPressed(rl.KeyBackspace)) && b.dir != "" {
					next = filepath.Dir(b.dir)
					drives = hasInstallDrives && next == b.dir
				}
				if g.button(rl.NewRectangle(160, 123, 108, 34), "Inicio", false) || menuPress(rl.KeyHome, rl.GamepadButtonRightFaceUp) {
					next = home
				}
				paste = g.button(rl.NewRectangle(278, 123, 197, 34), "Pegar ruta   Ctrl + V", false) || (rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)) && rl.IsKeyPressed(rl.KeyV)
				if hasInstallDrives && (g.button(rl.NewRectangle(485, 123, 130, 34), "Unidades", false) || menuPress(rl.KeyTab, rl.GamepadButtonMiddleLeft)) {
					drives = true
				}
				if g.button(rl.NewRectangle(670, 123, 182, 34), "Comprobar   F5", false) || menuPress(rl.KeyF5, rl.GamepadButtonRightFaceLeft) {
					next = b.dir
				}
				path := b.dir
				if path == "" {
					path = "Unidades"
				}
				for r := []rune(path); len(r) > 1 && textWidth(path, 17) > 848; {
					r = r[1:]
					path = "…" + string(r)
				}
				uiText(path, 0, 177, 17, gold)
				if len(b.folders) == 0 {
					uiText("Sin subcarpetas", 0, 229, 15, dim)
				}
				for i := b.offset; i < min(len(b.folders), b.offset+installRows); i++ {
					name := filepath.Base(b.folders[i])
					if b.dir == "" {
						name = b.folders[i]
					}
					if g.folderRow(int32(218+34*(i-b.offset)), name, i == b.cursor) {
						next = b.folders[i]
					}
				}
				if b.offset > 0 && g.button(rl.NewRectangle(724, 218, 128, 30), "Anterior", false) {
					b.scroll(-installRows)
				}
				if len(b.folders) > installRows {
					centered(uiFont, fmt.Sprintf("%d-%d / %d", b.offset+1, min(b.offset+installRows, len(b.folders)), len(b.folders)), 788, 307, 14, .25, dim)
				}
				if b.offset+installRows < len(b.folders) && g.button(rl.NewRectangle(724, 388, 128, 30), "Siguiente", false) {
					b.scroll(installRows)
				}
				uiText("↑ ↓  Seleccionar     →  Abrir     ←  Subir     Av Pág / Re Pág  Recorrer la lista", 0, 434, 14, dim)
				rl.DrawLine(0, 467, 852, 467, rl.Fade(bronze, .38))
				tint := ink
				if b.ready {
					tint = gold
					confirm = g.button(rl.NewRectangle(0, 523, 332, 42), label, true) || confirm
				} else if b.selected() != "" && g.button(rl.NewRectangle(0, 523, 332, 42), "Abrir subcarpeta   Intro", true) {
					next = b.selected()
				}
				uiText(b.notice, 0, 483, 16, tint)
				// Present this frame before returning, so Escape doesn't close Options too.
				cancel = g.button(rl.NewRectangle(678, 523, 174, 42), "Cancelar   Esc", false) || menuPress(rl.KeyEscape, rl.GamepadButtonRightFaceRight)
			})
		})
		switch {
		case cancel:
			return "", false
		case paste:
			b.paste(rl.GetClipboardText())
		case drives:
			b = installBrowser{folders: installDrives(), notice: "Elige una unidad."}
			b.selectRow(0)
		case next != "":
			b.browse(next)
		case confirm:
			if err := rememberInstall(config, b.dir); err == nil {
				return b.dir, true
			} else {
				log.Print(err)
				b.ready = validateInstall(b.dir) == nil
				b.notice = "No se pudo guardar. Revisa los paquetes y los permisos de configuración."
			}
		}
	}
	return "", false
}
