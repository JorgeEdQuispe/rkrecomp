package main

import (
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// One pack, one set of textures for all the fighters in the same scene.
// Render calls fill the temporary vertex positions sequentially on the
// GL thread. Clocks, casts and projectiles remain individual.
type combatArt struct {
	spellTextures       [chargeFireTexture + 1]rl.Texture2D
	effectModels        [effectKinds]*effectArt
	filter              textureFilter
	owners              int
	spellsLoaded, ready bool
}

func (g *geometry) acquireArt() *combatArt {
	if g.combatArt == nil {
		g.combatArt = &combatArt{owners: 1, filter: g.filter}
	}
	return g.combatArt
}

func (g *geometry) shareArt(src *geometry) {
	if g == nil || src == nil || src.actorPack == "" || g.actorPack != src.actorPack {
		return
	}
	a := src.acquireArt()
	if g.combatArt != a {
		g.releaseArt()
		a.owners++
		g.combatArt = a
	}
}

func (g *geometry) releaseArt() {
	a := g.combatArt
	if a == nil {
		return
	}
	g.combatArt = nil
	a.owners--
	if a.owners != 0 {
		return
	}
	for _, e := range a.effectModels {
		e.close()
	}
	for i := range a.spellTextures {
		// Unbinding a custom skin restores the original owned texture.
		tex := &a.spellTextures[i]
		localTextures.unbind(tex)
		if tex.ID != 0 {
			rl.UnloadTexture(*tex)
			*tex = rl.Texture2D{}
		}
	}
}

func (a *combatArt) setFilter(f textureFilter) {
	if a == nil || a.filter == f {
		return
	}
	for i := range a.spellTextures[:chargeFireTexture] {
		f.apply(&a.spellTextures[i], a.filter)
	}
	a.filter = f
}

func (a *combatArt) readEffect(pack *rkassets.XFS2, kind effectKind) {
	slot := &a.effectModels[kind]
	if *slot != nil {
		return
	}
	*slot = new(effectArt)
	if err := (*slot).load(pack, kind); err != nil {
		log.Printf("Efecto %s: %v", effectPaths[kind], err)
	}
}

// Decode effects through one index before entering combat. Failure to
// load an optional effect leaves the usual geometric fallback available.
func (g *geometry) prepareArt() {
	if g == nil || g.class == nil || g.actorPack == "" {
		return
	}
	a := g.acquireArt()
	if a.ready {
		return
	}
	f, pack, err := openPack(g.actorPack)
	if err != nil {
		log.Print(err)
		return
	}
	defer f.Close()
	a.readSpells(pack)
	for k := effectKind(0); k < effectKinds; k++ {
		a.readEffect(pack, k)
	}
	a.ready = true
}

// The level owns each creature mesh once. Load only the equipped roster
// and selected companions, not all the creatures in the catalogue.
func (s *scene) prepareCombat(g *geometry) {
	m := g.waves
	if m == nil || m.data == nil || m.formation != nil || s.actor == nil || s.lights == nil {
		return
	}
	s.actor.prepareArt()
	// Bodies and skeletons remain individual. A first transformation
	// must not decode a second costume in the middle of an attack.
	actors := []*geometry{s.actor}
	warm := func(cell rkassets.StageSpawn) {
		if cell.Class != "" {
			if err := m.loadSkin(g, s.shader, cell.Class); err != nil {
				log.Printf("Invocación de %s: %v", cell.Class, err)
			}
		}
	}
	if a := m.battle; a != nil && a.series.cpu {
		// In an exhibition the first seat also uses the bot roster.
		if cell, ok := a.lineup[0].companion(a.cells, 0); ok {
			warm(cell)
		}
	} else {
		for _, cell := range m.data.Cells {
			warm(cell)
		}
	}
	if p := m.party; p != nil {
		for i := 1; i < len(p.seats); i++ {
			actors = append(actors, p.seats[i].body.actor)
			warm(p.seats[i].cell)
		}
	}
	if a := m.battle; a != nil {
		for i := 1; i < len(a.players); i++ {
			if a.lineup[i].guest || a.lineup[i].difficulty != trainingBot {
				actors = append(actors, a.players[i].body.actor)
			}
			if cell, ok := a.lineup[i].companion(a.cells, i); ok {
				warm(cell)
			}
		}
	}
	f, pack, err := openPack(s.actor.actorPack)
	if err != nil {
		log.Printf("Modelos de Caos: %v", err)
		return
	}
	defer f.Close()
	pack = pack.WithAnimationCache()
	for i, actor := range actors {
		if err := actor.prepareChaosFrom(pack, s.shader); err != nil {
			log.Printf("Caos de %s: %v", actor.class.label, err)
		}
		s.loading.mark(2, i+1, len(actors))
	}
}
