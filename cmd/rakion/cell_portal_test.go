package main

import (
	"sort"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestV292CellPortals(t *testing.T) {
	// These ten scripts contain every distinct destination in v292.
	var s scene
	initCageScene(t, &s)
	seen := map[[3]float32]bool{}
	for _, id := range []int{5, 14, 15, 27, 33, 37, 44, 45, 47, 48} {
		if err := s.enterStage(id); err != nil {
			t.Fatal(err)
		}
		m := s.level.waves
		var keys []string
		for k, v := range m.data.Events {
			if v.Warp.Width > 0 {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			w := m.data.Events[k].Warp
			if seen[w.Destination] {
				continue
			}
			seen[w.Destination] = true
			s.pos, s.facing = worldPoint(w.Origin), 0
			s.level.teleports = []rkassets.WorldTeleport{w}
			m.enemies = nil
			for i, cell := range m.data.Cells {
				if err := m.loadSkin(s.level, s.shader, cell.Class); err != nil {
					t.Fatal(err)
				}
				skin := m.skins[cell.Class]
				m.enemies = append(m.enemies, stageCreature{
					encounter: encounter{stageFoe: &skin.foe, motion: skin.motion, pos: rl.Vector3{X: 600 + float32(i)*5}, enemyHP: 5},
					cellSlot:  i + 1, class: cell.Class, friendly: true,
				})
			}
			m.checkPortal(&s)
			if s.pos != worldPoint(w.Destination) {
				t.Fatal(id, k, w, s.pos)
			}
			h := s.level.hit(rl.Vector3Add(s.pos, up), down)
			if !h.Hit {
				t.Fatal(id, k, s.pos)
			}
			hero := s.heroBody()
			hero.foot = h.Point
			for j, c := range m.enemies {
				b := c.movementBody()
				floor := s.level.hit(rl.Vector3Add(c.pos, up), down)
				if !floor.Hit || abs32(floor.Distance-1) > .01 || b.overlaps(hero) || rl.Vector3Distance(c.pos, h.Point) > 6 || c.clip != "Recall" {
					t.Error("at", id, k, j, w.Destination, c.pos, h.Point)
				}
				for i := 0; i < j; i++ {
					if b.overlaps(m.enemies[i].movementBody()) {
						t.Error("occupied", id, k, j, i, c.pos)
					}
				}
			}
		}
	}
	if len(seen) != 28 {
		t.Fatalf("tested %d portal exits", len(seen))
	}
}
