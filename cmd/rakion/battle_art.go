package main

import (
	"fmt"
	"log"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type cellPortrait struct{ charged, uncharged rl.Texture2D }

type battleArt struct {
	levelPack string
	cells     map[string]*cellPortrait
}

func (a *battleArt) use(levelPack string) {
	if a.levelPack == levelPack {
		return
	}
	a.close()
	a.levelPack = levelPack
	if levelPack == "" {
		return
	}
	f, pack, err := openPack(filepath.Join(filepath.Dir(levelPack), "TexturesSV.xfs"))
	if err != nil {
		log.Print(err)
		return
	}
	defer f.Close()
	a.cells = make(map[string]*cellPortrait)
	for _, kind := range rkassets.CellTypes() {
		class, id := kind.Class, kind.Portrait
		p := new(cellPortrait)
		loadUITexture(pack, &p.charged, fmt.Sprintf("cells/charged_%d", id))
		loadUITexture(pack, &p.uncharged, fmt.Sprintf("cells/uncharged_%d", id))
		a.cells[class] = p
	}
}

func (a *battleArt) close() {
	for _, p := range a.cells {
		unloadUITexture(&p.charged)
		unloadUITexture(&p.uncharged)
	}
	a.cells, a.levelPack = nil, ""
}

func (a *battleArt) drawCell(class string, r rl.Rectangle, charged bool) {
	if a != nil {
		if p := a.cells[class]; p != nil {
			tex := &p.charged
			if !charged {
				tex = &p.uncharged
			}
			if tex.ID != 0 {
				galleryArt(tex, rl.NewRectangle(12, 12, 41, 41), r, rl.White)
				return
			}
		}
	}
	cx, cy := int32(r.X+r.Width/2), int32(r.Y+r.Height/2)
	hudSeal(cx, cy, int32(r.Height/2), bronze)
	for _, initial := range class {
		label := strings.ToUpper(string(initial))
		uiText(label, cx-textWidth(label, 15)/2, cy-9, 15, ink)
		break
	}
}
