package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func TestV292GearFitting(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		a := testArmory(t, s)
		m := gearMarket{armory: a}
		defer m.closeFitting()
		actor, style, slot := s.actor, s.actor.style, s.actor.weaponSlot
		count, angles := 0, 0
		for category, options := range m.rows {
			m.focusSlot(category)
			for row, v := range options {
				if testing.Short() && row != 0 && v.ID != 2018 {
					continue
				}
				m.selectOffer(row)
				if err := m.openFitting(s); err != nil {
					t.Fatalf("%d %s: %s", v.ID, v.Name, err)
				}
				f := m.fitting
				if f.actor == actor || f.actor.motion == actor.motion || f.actor.model.Meshes == actor.model.Meshes || f.item.ID != v.ID {
					t.Fatal("shared mannequin", v)
				}
				for lv := range 11 {
					m.tryTier(lv)
					if f.effects.stats != refinedGear(v, lv).Bonus || category < rkassets.ArmorSlots && f.effects.tiers[category] != lv {
						t.Fatal("unexpected preview", v.ID, lv, f.effects)
					}
				}
				count++
				if category < rkassets.ArmorSlots {
					if f.actor.style[category].ID != v.ID {
						t.Fatal("previewed wrong skin", v.ID)
					}
					if category < rkassets.PrimarySkin {
						f.actor.indexGarments()
						if len(f.actor.motion.garmentVertices[category]) == 0 {
							t.Fatal("no geometry for piece", v)
						}
					}
					angles += checkGearCamera(t, f.actor, category)
				}
				m.closeFitting()
				if s.actor != actor || s.actor.style != style || s.actor.weaponSlot != slot || m.worn != (equipment{}) || m.bag.trades != 0 {
					t.Fatal("preview altered the live actor or gear")
				}
			}
		}
		for _, file := range []string{"inventario", gearFile(s.actor.class.id), "armadura-" + s.actor.class.id + ".json"} {
			if _, err := os.Stat(filepath.Join(s.progressDir, file)); !os.IsNotExist(err) {
				t.Fatal("unexpected save", file, err)
			}
		}
		t.Logf("probador %s, %d piezas y %d vistas", actor.class.label, count, angles)
	})
}

func checkGearCamera(t *testing.T, a *geometry, slot int) int {
	t.Helper()
	var f gearFraming
	feet := rl.NewVector3(0, 0, 0)
	views := 0
	for _, mode := range []int{-1, slot} {
		for i := range 24 {
			aspect := [...]float32{760. / 520, 16. / 9, 21. / 9, 4. / 3}[i%4]
			c := f.camera(a, feet, 90, mode, float64(i)*math.Pi/12, aspect, .033)
			z := rl.Vector3Normalize(rl.Vector3Subtract(c.Position, c.Target))
			x := rl.Vector3Normalize(rl.Vector3CrossProduct(c.Up, z))
			y := rl.Vector3CrossProduct(z, x)
			k := float32(math.Tan(float64(c.Fovy) * math.Pi / 360))
			d := rl.Vector3Subtract(c.Position, feet)
			samples := 0
			a.previewPoints(90, mode, func(v rl.Vector3) {
				ray := rl.Vector3Subtract(d, v)
				depth := rl.Vector3DotProduct(ray, z)
				u := .5 - rl.Vector3DotProduct(ray, x)/(2*k*depth*aspect)
				vpos := .5 + rl.Vector3DotProduct(ray, y)/(2*k*depth)
				if !(depth > .1 && u > .018 && u < .416 && vpos > .10 && vpos < .90) {
					t.Fatalf("item %d slot %d orbit %d: %.2f,%.2f at %.2f", a.style[slot].ID, mode, i, u, vpos, depth)
				}
				samples++
			})
			if samples == 0 {
				t.Fatal("empty preview", slot)
			}
			views++
		}
	}
	return views
}
