package main

import rl "github.com/gen2brain/raylib-go/raylib"

type textureFilter string

const (
	point     textureFilter = "Puntual"
	bilinear  textureFilter = "Bilineal"
	trilinear textureFilter = "Trilineal"
	aniso4    textureFilter = "Anisotrópico 4×"
	aniso8    textureFilter = "Anisotrópico 8×"
)

var textureFilters = []textureFilter{point, bilinear, trilinear, aniso4, aniso8}

func (f textureFilter) apply(tex *rl.Texture2D, previous textureFilter) {
	if f == "" || tex.ID == 0 || tex.ID == rl.GetTextureIdDefault() {
		return
	}
	if previous == aniso4 || previous == aniso8 {
		rl.TextureParameters(tex.ID, rl.TextureFilterAnisotropic, 1)
	}
	if f == point || f == bilinear {
		// Sample the original image even when a previous filter built mipmaps.
		base := *tex
		base.Mipmaps = 1
		mode := rl.FilterPoint
		if f == bilinear {
			mode = rl.FilterBilinear
		}
		rl.SetTextureFilter(base, mode)
		return
	}
	if tex.Mipmaps <= 1 && (tex.Width > 1 || tex.Height > 1) {
		rl.GenTextureMipmaps(tex)
	}
	if tex.Mipmaps > 1 {
		rl.SetTextureFilter(*tex, rl.FilterTrilinear)
	} else {
		rl.SetTextureFilter(*tex, rl.FilterBilinear)
	}
	switch f {
	case aniso4:
		rl.SetTextureFilter(*tex, rl.FilterAnisotropic4x)
	case aniso8:
		rl.SetTextureFilter(*tex, rl.FilterAnisotropic8x)
	}
}

func (f textureFilter) filterModel(model rl.Model, previous textureFilter) {
	// Multiple materials can reference the same GPU texture by value.
	levels := map[uint32]int32{}
	for _, m := range model.GetMaterials() {
		if m.Maps == nil {
			continue
		}
		tex := &m.GetMap(rl.MapAlbedo).Texture
		if count, ok := levels[tex.ID]; ok {
			tex.Mipmaps = count
			continue
		}
		f.apply(tex, previous)
		levels[tex.ID] = tex.Mipmaps
	}
}

func (g *geometry) setTextureFilter(f textureFilter) {
	if g == nil || g.filter == f {
		return
	}
	for _, model := range []rl.Model{g.model, g.weapons[0], g.weapons[1], g.arrow, g.projectile, g.decor, g.detail, g.passable, g.items.model, g.duel.model} {
		f.filterModel(model, g.filter)
	}
	for _, door := range g.doors {
		f.filterModel(door.model, g.filter)
	}
	for _, gem := range g.crystals {
		f.filterModel(gem.model, g.filter)
	}
	for _, art := range g.cellArt {
		if art != nil && art.model.MeshCount > 0 {
			f.filterModel(art.model, g.filter)
		}
	}
	if g.waves != nil {
		if a := g.waves.battle; a != nil && g.waves.seat == 0 {
			for i := 1; i < len(a.players); i++ {
				a.players[i].body.actor.setTextureFilter(f)
			}
		}
		if p := g.waves.party; p != nil && g.waves.seat == 0 {
			for i := 1; i < len(p.seats); i++ {
				p.seats[i].body.actor.setTextureFilter(f)
			}
		}
		for _, skin := range g.waves.skins {
			f.filterModel(skin.model, g.filter)
		}
	}
	g.chaosForm.setTextureFilter(f)
	g.combatArt.setFilter(f)
	g.filter = f
}
