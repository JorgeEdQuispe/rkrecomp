package main

import (
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// A working animation is not enough: dropping Hair.SMC punches a hole
// through the Santa cap, while drawing a full scalp through plate is wrong.
func TestV292HelmetLayers(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 models and items")
	}
	f, models, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	d, items, err := openPack(filepath.Join(dir, "DataSetup.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	catalog, err := items.ReadWardrobe(models)
	if err != nil {
		t.Fatal(err)
	}
	t.Run("SmithChaosArmory", func(t *testing.T) {
		checkChaosArmory(t, models, catalog)
	})
	for _, class := range classes[:4] {
		t.Run("NativeChaos/"+class.id, func(t *testing.T) {
			smc := "modelssv/players/" + class.id + "/chaos/" + class.id + ".smc"
			native, err := models.ReadCostume(smc)
			if err != nil {
				t.Fatal(err)
			}
			plain, err := models.NewPlayback(smc, native)
			if err != nil {
				t.Fatal(err)
			}
			for _, set := range costumeSets(&class, catalog) {
				parts, err := models.ReadChaosCostume(smc, set.body, set.pieces)
				if err != nil {
					t.Fatal(set.name, err)
				}
				if len(parts) < len(native) {
					t.Fatal(set.name, "missing native accessory")
				}
				play, err := models.NewPlayback(smc, parts)
				if err != nil {
					t.Fatal(err)
				}
				plain.Sample(.31)
				play.Sample(.31)
				if class.id == "ninja" || class.id == "battlebow" {
					if len(parts) < 1+len(native) {
						t.Fatal(set.name, "missing Chaos head or ponytail")
					}
					body, head := parts[0], parts[1]
					for _, s := range body.Mesh.Surfaces {
						key := strings.ToLower(s.Texture)
						if key != class.id+"_body" || !strings.HasPrefix(body.Textures[key], path.Dir(set.body)+"/") {
							t.Fatal(set.name, "unexpected fitted body surface", s.Texture)
						}
					}
					if len(body.Mesh.Triangles) < 1000 || len(head.Mesh.Triangles) < 400 || len(head.Mesh.Triangles) >= len(native[0].Mesh.Triangles) {
						t.Fatal(set.name, "incomplete body or untrimmed native model")
					}
					if class.id == "battlebow" && head.Mesh.Surfaces[len(head.Mesh.Surfaces)-1].TriangleCount != native[0].Mesh.Surfaces[2].TriangleCount {
						t.Fatal(set.name, "lost wing surface")
					}
					checkRetainedChaosPose(t, set.name, native[0].Mesh, head.Mesh, plain.Positions, play.Positions[len(body.Mesh.Positions):])
					for j, p := range native[1:] {
						if !reflect.DeepEqual(p, parts[2+j]) {
							t.Fatal(set.name, "replaced native accessory")
						}
					}
					continue
				}
				for i, p := range native {
					want := *p.Mesh
					got := parts[i].Mesh
					if class.id == "swordman" && i == 0 {
						// The bracer can hide native stud faces, never deform the arm.
						j := 0
						for _, tri := range want.Triangles {
							if j < len(got.Triangles) && tri == got.Triangles[j] {
								j++
								continue
							}
							spike := false
							for _, k := range tri {
								u, v := want.UVMaps[0][k][0], want.UVMaps[0][k][1]
								spike = spike || (u > .5524 && u < .5527 && v > .3185 && v < .3188) || (u > .6371 && u < .6375 && v > .2328 && v < .2332)
							}
							if !spike {
								t.Fatal(set.name, "removed native arm instead of a stud")
							}
						}
						if j != len(got.Triangles) || set.name == "Santa" && len(want.Triangles)-j != 26 {
							t.Fatal(set.name, "unexpected bracer coverage", len(want.Triangles)-j)
						}
						want.Triangles, want.Surfaces = got.Triangles, got.Surfaces
					}
					if !reflect.DeepEqual(&want, got) || !reflect.DeepEqual(p.Textures, parts[i].Textures) {
						t.Fatal(set.name, "replaced native geometry or UVs")
					}
				}
				if !slices.Equal(plain.Positions, play.Positions[:len(plain.Positions)]) {
					t.Fatal(set.name, "changed the native posed silhouette")
				}
				if class.id == "mage" {
					if set.name != "Inicial" && parts[0].ArmorPaint[parts[0].Textures["mage_chaos"]] == nil {
						t.Fatal(set.name, "giant lost its fitted armor")
					}
					if len(parts) == len(native) || !slices.Contains(parts[len(native)].Mesh.BoneNames, "S_Spine_Upper") {
						t.Fatal(set.name, "missing rider's robe")
					}
					for _, bone := range parts[len(native)].Mesh.BoneNames {
						if !strings.HasPrefix(bone, "S_") || strings.Contains(bone, "Thigh") || strings.Contains(bone, "Calf") || strings.Contains(bone, "Foot") {
							t.Fatal(set.name, "unexpected rider garment joint", bone)
						}
					}
				} else if set.name != "Inicial" && len(parts[0].ArmorPaint) == 0 {
					t.Fatal(set.name, "missing fitted armor")
				}
			}
		})
	}
	t.Run("NinjaMasks", func(t *testing.T) {
		const transformed = "modelssv/players/ninja/chaos/ninja.smc"
		for _, helmet := range catalog["ninja"][rkassets.Helmet] {
			if helmet.Model == "" {
				continue
			}
			set := rkassets.ArmorSet{rkassets.Helmet: helmet}
			check := func(parts []rkassets.CostumePart, err error) {
				t.Helper()
				if err != nil {
					t.Fatal(helmet.Name, err)
				}
				var heads, masks int
				for _, p := range parts {
					for _, s := range p.Mesh.Surfaces {
						switch strings.ToLower(s.Texture) {
						case "ninja_head":
							heads++
						case "ninja_hairband":
							masks++
						}
					}
				}
				if heads != 1 || masks != 1 {
					t.Fatalf("%s: got %d heads and %d mask surfaces", helmet.Name, heads, masks)
				}
			}
			check(models.ReadChaosCostume(transformed, rkassets.RedNinjaBody, set))
			parts, err := models.ReadDressedCostume(rkassets.RedNinjaBody, set)
			check(parts, err)
			if strings.Contains(helmet.Model, "/helmet_07/") {
				// Master is a full-face shell molded directly on the original
				// nose. Coincident triangles produced a patchwork of face and mask.
				var nose, front float32
				for _, p := range parts {
					for _, s := range p.Mesh.Surfaces {
						for _, tri := range p.Mesh.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
							for _, i := range tri {
								z := p.Mesh.Positions[i][2]
								switch s.Texture {
								case "Ninja_Head":
									nose = min(nose, z)
								case "Ninja_Hairband":
									front = min(front, z)
								}
							}
						}
					}
				}
				if front > nose-.004 {
					t.Fatal("Master mask intersects the nose", front, nose)
				}
			}
		}
	})
	for _, outfit := range []struct {
		name, class, grip string
		items             [4]int
		layers            int
		clips             []string
	}{
		{"RudolfChaos", "blacksmith", "Weapon01_ON_R", [4]int{3052, 3152, 3252, 3352}, 4, []string{"Maul_MoveForward", "Maul_Jump", "Swing_1"}},
		{"SantaChaos", "blacksmith", "Weapon01_ON_R", [4]int{3051, 3151, 3251, 3351}, 4, []string{"Maul_MoveForward", "Maul_Jump", "Swing_1"}},
		{"AdvanceChaos", "ninja", "Weapon01_ON", [4]int{5004, 5104, 5204, 5304}, 7, []string{"Katana_MoveForward", "Jump", "Swing_3"}},
	} {
		t.Run(outfit.name, func(t *testing.T) {
			chaos := "modelssv/players/" + outfit.class + "/chaos/" + outfit.class + ".smc"
			var set rkassets.ArmorSet
			for slot, id := range outfit.items {
				options := catalog[outfit.class][slot]
				i := slices.IndexFunc(options, func(item rkassets.ArmorItem) bool { return item.ID == id })
				if i < 0 {
					t.Fatalf("missing outfit item %d", id)
				}
				set[slot] = options[i]
			}
			parts, err := models.ReadChaosCostume(chaos, set[rkassets.BodyArmor].Model, set)
			if err != nil {
				t.Fatal(err)
			}
			native, err := models.ReadCostume(chaos)
			if err != nil {
				t.Fatal(err)
			}
			if outfit.class == "ninja" {
				bare, err := models.ReadDressedCostume(set[rkassets.BodyArmor].Model, set)
				if err != nil {
					t.Fatal(err)
				}
				hairs := 0
				for _, p := range parts[len(native):] {
					for _, s := range p.Mesh.Surfaces {
						if s.Texture != "Ninja_Head" {
							continue
						}
						hairs++
						for _, tri := range p.Mesh.Triangles[s.FirstTriangle : s.FirstTriangle+s.TriangleCount] {
							for _, i := range tri {
								if p.Mesh.UVMaps[s.UVMap][i][0] < .33 {
									t.Fatal("transplanted standard face, not just the hair")
								}
							}
						}
						if s.TriangleCount >= bare[0].Mesh.Surfaces[len(bare[0].Mesh.Surfaces)-1].TriangleCount {
							t.Fatal("transplanted the entire head")
						}
					}
				}
				if hairs != 1 {
					t.Fatal("missing or duplicate fringe")
				}
			} else {
				if len(parts) != len(native)+outfit.layers {
					t.Fatalf("unexpected part count: %d", len(parts))
				}
				if outfit.items[rkassets.Helmet] == 3051 {
					body := parts[0].Mesh
					if len(native[0].Mesh.Triangles)-len(body.Triangles) != 70 {
						t.Fatal("expected only the detached v292 crest to be hidden")
					}
					for _, tri := range body.Triangles {
						for _, v := range tri {
							if body.Positions[v][1] > 2.32 {
								t.Fatal("Chaos crest protrudes above the Santa cap")
							}
						}
					}
					for _, part := range parts[len(native):] {
						if part.Textures["blacksmith_helmet"] != "" {
							for _, uv := range part.Mesh.UVMaps[0] {
								if uv[1] <= .425 {
									t.Fatal("duplicate Santa visor over the Chaos faceguard")
								}
							}
						}
					}
				} else if !reflect.DeepEqual(native, parts[:len(native)]) {
					t.Fatal("Rudolf must retain the entire native Chaos model")
				}
				bib := parts[len(native)]
				cutout := bib.TextureOverrides[bib.Textures["blacksmith_body"]]
				if cutout == nil {
					t.Fatal("missing fitted bib")
				}
				alpha := func(x, y int) uint8 {
					return cutout.NRGBAAt(x*cutout.Rect.Dx()/256, y*cutout.Rect.Dy()/512).A
				}
				if alpha(50, 325) != 0 || alpha(45, 333) < 128 {
					t.Fatal("armhole must expose the native plate beside the surviving cloth")
				}
				// The wardrobe equips individual pieces as well as full sets.
				// A seasonal cuff on ordinary armour must not add a bib or cap.
				cuff, err := models.ReadChaosCostume(chaos, classes[4].body(), rkassets.ArmorSet{rkassets.Bracers: set[rkassets.Bracers]})
				if err != nil {
					t.Fatal(err)
				}
				if len(cuff) != len(native)+1 || cuff[len(native)].Textures["blacksmith_forearm"] == "" {
					t.Fatal("seasonal cuff lost or equipped another costume piece")
				}
			}
			for _, part := range parts {
				if len(part.Mesh.Triangles) == 0 {
					t.Fatal("empty outfit layer")
				}
			}
			plain, err := models.NewPlayback(chaos, native)
			if err != nil {
				t.Fatal(err)
			}
			play, err := models.NewPlayback(chaos, parts)
			if err != nil {
				t.Fatal(err)
			}
			for _, clip := range outfit.clips {
				if !play.Select(clip) {
					t.Fatal(clip)
				}
				play.Sample(play.LastFrameTime() / 2)
				plain.Select(clip)
				plain.Sample(plain.LastFrameTime() / 2)
				if outfit.class == "ninja" {
					checkRetainedChaosPose(t, clip, native[0].Mesh, parts[1].Mesh, plain.Positions, play.Positions[len(parts[0].Mesh.Positions):])
				} else if !slices.Equal(play.Positions[:len(plain.Positions)], plain.Positions) {
					t.Fatalf("%s changed the Chaos silhouette", clip)
				}
				if _, ok := play.BonePose(outfit.grip); !ok {
					t.Fatal("lost Chaos weapon grip")
				}
			}
		})
	}
	for _, class := range classes {
		slots := catalog[class.id]
		for _, slot := range []int{rkassets.Helmet, rkassets.Shoulders, rkassets.Bracers} {
			if !slices.ContainsFunc(slots[slot], func(a rkassets.ArmorItem) bool { return a.ID < 0 && a.Icon == 0 }) {
				t.Fatal("missing base armor", class.id, slot)
			}
		}
		helmets := slots[rkassets.Helmet]
		capIndex := slices.IndexFunc(helmets, func(a rkassets.ArmorItem) bool { return a.Name == "Santa Helmet" })
		if capIndex < 0 {
			t.Fatal("missing Santa Helmet", class.id)
		}
		for _, body := range models.BodyOutfits(class.id) {
			bare, err := models.ReadCostume(body)
			if err != nil {
				t.Fatal(err)
			}
			for _, h := range []rkassets.ArmorItem{helmets[capIndex], helmets[0]} {
				parts, err := models.ReadDressedCostume(body, rkassets.ArmorSet{rkassets.Helmet: h})
				want := len(bare) + 1
				if h.ID != helmets[capIndex].ID && (class.id == "swordman" || class.id == "battlebow") {
					want--
				}
				if err != nil || len(parts) != want {
					t.Fatalf("%s / %s: got %d layers, want %d: %v", body, h.Name, len(parts), want, err)
				}
			}
		}
	}
}

func checkRetainedChaosPose(t *testing.T, name string, native, head *rkassets.Mesh, plain, fitted [][3]float32) {
	t.Helper()
	// UV duplicates at a bind position can have different skin weights.
	posed := map[[3]float32][][3]float32{}
	for j, v := range native.Positions {
		posed[v] = append(posed[v], plain[j])
	}
	for j, v := range head.Positions {
		if !slices.Contains(posed[v], fitted[j]) {
			t.Fatal(name, "changed native head or wing pose")
		}
	}
	accessories := plain[len(native.Positions):]
	if !slices.Equal(accessories, fitted[len(head.Positions):len(head.Positions)+len(accessories)]) {
		t.Fatal(name, "changed native accessory pose")
	}
}

func checkChaosArmory(t *testing.T, models *rkassets.XFS2, catalog rkassets.Wardrobe) {
	class := &classes[4]
	const chaos = "modelssv/players/blacksmith/chaos/blacksmith.smc"
	check := func(body string, set rkassets.ArmorSet, wantCracked int) {
		t.Helper()
		parts, err := models.ReadChaosCostume(chaos, body, set)
		if err != nil {
			t.Fatal(err)
		}
		cracked := 0
		for _, part := range parts {
			if part.CrackedArmor {
				cracked++
				if len(part.Mesh.Triangles) == 0 {
					t.Fatal("empty armour mesh", set)
				}
			}
		}
		if cracked != wantCracked {
			t.Fatalf("%s %v: %d cracked parts, want %d", body, set, cracked, wantCracked)
		}
		play, err := models.NewPlayback(chaos, parts)
		if err != nil {
			t.Fatal(err)
		}
		for _, clip := range []string{"Maul_MoveForward", "Maul_Jump", "Swing_1"} {
			if !play.Select(clip) {
				t.Fatal(clip)
			}
			play.Sample(play.LastFrameTime() / 2)
			if _, ok := play.BonePose("Weapon01_ON_R"); !ok {
				t.Fatal("missing Chaos hammer grip")
			}
		}
	}
	check(class.body(), rkassets.ArmorSet{}, 0)
	var santa, bone costumeSet
	for _, set := range costumeSets(class, catalog) {
		switch set.name {
		case "Santa":
			santa = set
		case "Bone":
			bone = set
		}
		if set.name == "Inicial" {
			check(set.body, set.pieces, 5) // three native accessory slots, no body item
		} else if set.name != "Santa" && set.name != "Rudolf" {
			check(set.body, set.pieces, 6)
		}
	}
	// Cross the two fitting paths in both directions (cutout textile
	// over a cuirass; rigid pauldrons over an otherwise torn costume).
	mixed := bone.pieces
	mixed[rkassets.Shoulders] = santa.pieces[rkassets.Shoulders]
	mixed[rkassets.Helmet] = santa.pieces[rkassets.Helmet]
	check(bone.body, mixed, 3)
	mixed = santa.pieces
	mixed[rkassets.Shoulders] = bone.pieces[rkassets.Shoulders]
	check(santa.body, mixed, 2)
	// Include elemental accessories whose matching body isn't in v292.
	for _, slot := range []int{rkassets.Helmet, rkassets.Shoulders, rkassets.Bracers} {
		for _, item := range catalog[class.id][slot] {
			count := 2
			if slot == rkassets.Helmet {
				count = 1
			}
			if item.ID%100 == 51 || item.ID%100 == 52 {
				count = 0
			}
			var solo rkassets.ArmorSet
			solo[slot] = item
			check(class.body(), solo, count)
		}
	}
}

func TestCellTeamPreference(t *testing.T) {
	s := scene{progressDir: t.TempDir(), level: &geometry{}}
	var err error
	s.cellTeam, err = loadCellTeam(s.progressDir)
	if err != nil || s.cellTeam != rkassets.DefaultCellTeam() {
		t.Fatal(s.cellTeam, err)
	}
	if err := s.equipCellLevel(0, "crossbow", 1); err != nil {
		t.Fatal(err)
	}
	if err := s.equipCellLevel(1, "blazer", 1); err != nil {
		t.Fatal(err)
	}
	if err := s.equipCellLevel(1, "invalid", 1); err == nil {
		t.Fatal("unknown creature equipped")
	}
	s.level.duel.active, s.level.duel.playerHP, s.level.duel.enemyHP = true, 90, 50
	if err := s.equipCellLevel(1, "golem", 1); err == nil {
		t.Fatal("team changed during combat")
	}
	want := rkassets.CellTeam{"crossbow", "blazer", "nak"}
	loaded, err := loadCellTeam(s.progressDir)
	if err != nil || loaded != want || s.cellTeam != want {
		t.Fatal(loaded, s.cellTeam, err)
	}
}

func checkFreeEquipment(t *testing.T, s *scene) {
	t.Helper()
	if err := s.selectArena(0); err != nil {
		t.Fatal(err)
	}
	s.progressDir = t.TempDir()
	s.cellTeam = rkassets.DefaultCellTeam()
	roster, err := s.cellRoster()
	if err != nil || len(roster) != 18 {
		t.Fatal(roster, err)
	}
	for _, cell := range roster[3:] {
		if err := s.equipCellLevel(0, cell.Class, 1); err != nil {
			t.Fatal(err)
		}
		if err := s.enterStage(9); err != nil {
			t.Fatal(err)
		}
		m := s.level.waves
		if m.data.Cells[0] != cell || cell.Level != 1 || cell.SummonCP <= 0 {
			t.Fatal("incorrect stage loadout", cell)
		}
		m.cp = cell.SummonCP
		if _, err := m.summon(s, 1); err != nil {
			t.Fatal(err)
		}
		c := m.activeCell(1)
		if c == nil || c.class != cell.Class || c.enemyHP != cell.Energy || m.cp != 0 {
			t.Fatal("incorrect custom summon", cell)
		}
		if err := s.selectArena(0); err != nil {
			t.Fatal(err)
		}
	}
	current := s.actor.class
	outfit := ""
	for range classes {
		s.actor.equip(1)
		slot, pos := s.actor.weaponSlot, s.pos
		if _, err := s.cycleOutfit(-1); err != nil {
			t.Fatal(err)
		}
		if s.actor.weaponSlot != slot || s.actor.gear() == nil || s.actor.motion.stance != s.actor.gear().clipPrefix || s.pos != pos || s.smc == s.actor.class.body() {
			t.Fatal("cosmetic changed loadout or failed to change body", s.smc)
		}
		if s.actor.class == current {
			outfit = s.smc
		}
		if err := s.nextClass(); err != nil {
			t.Fatal(err)
		}
	}
	if s.actor.class != current || s.smc != outfit {
		t.Fatal("class did not restore its outfit", s.smc, outfit)
	}
	checkWardrobe(t, s)
}

func checkWardrobe(t *testing.T, s *scene) {
	t.Helper()
	if err := s.loadWardrobe(); err != nil {
		t.Fatal(err)
	}
	for range classes {
		class := s.actor.class.id
		for slot, options := range s.wardrobe[class] {
			if len(options) == 0 {
				t.Fatal(class, "missing slot", slot)
			}
			if err := s.equipArmor(slot, options[0]); err != nil {
				t.Fatal(class, slot, err)
			}
		}
		style := s.actor.style
		if s.actor.model.Transform != rl.MatrixIdentity() {
			t.Fatal(class, "lost authored scale")
		}
		if err := s.load(s.actor.actorPack, false); err != nil {
			t.Fatal(err)
		}
		if err := s.restoreOutfit(); err != nil || s.actor.style != style {
			t.Fatal(class, "restore", err)
		}
		if err := s.equipArmor(rkassets.Helmet, rkassets.ArmorItem{}); err != nil {
			t.Fatal(err)
		}
		style[rkassets.Helmet] = rkassets.ArmorItem{}
		if style != s.actor.style {
			t.Fatal(class, "removing helmet changed another slot")
		}
		if err := s.nextClass(); err != nil {
			t.Fatal(err)
		}
	}
}
