package main

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Use the same solid brush surfaces and placed prop meshes as the viewer.
// Build the collision tree directly from the CPU vertices, without GL.
func loadBattleGeometry(dir string, arenaID int) (*geometry, error) {
	lf, levels, err := openPack(filepath.Join(dir, "LevelsSV.xfs"))
	if err != nil {
		return nil, err
	}
	defer lf.Close()
	mf, models, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		return nil, err
	}
	defer mf.Close()
	tf, textures, err := openPack(filepath.Join(dir, "TexturesSV.xfs"))
	if err != nil {
		return nil, err
	}
	defer tf.Close()
	name := arenas[arenaID]
	key := strings.ToLower(name)
	data, err := levels.ReadFile("levelssv/" + key + "/" + key + ".wld")
	if err != nil {
		return nil, err
	}
	arena, err := rkassets.ReadArena(data, textures, models)
	if err != nil {
		return nil, err
	}
	props, err := arena.ReadProps(models)
	if err != nil {
		return nil, err
	}
	var faces []collisionFace
	solid := [][]rkassets.CostumePart{arena.Parts, props.Solid}
	for _, door := range arena.Doors {
		solid = append(solid, door)
	}
	for _, parts := range solid {
		for _, part := range parts {
			m := part.Mesh
			for _, surf := range m.Surfaces {
				for _, tri := range m.Triangles[surf.FirstTriangle : surf.FirstTriangle+surf.TriangleCount] {
					faces = appendFace(faces, worldPoint(m.Positions[tri[0]]), worldPoint(m.Positions[tri[1]]), worldPoint(m.Positions[tri[2]]))
				}
			}
		}
	}
	var crystals []tombCrystal
	for _, prop := range props.Crystals {
		c := newTombCrystal(prop, rl.Model{})
		faces = c.collisionFaces(faces)
		crystals = append(crystals, c)
	}
	tree := buildCollisionTree(faces)
	if tree == nil {
		return nil, fmt.Errorf("%s no contiene superficies sólidas", name)
	}
	var pool *collisionTree
	if key == "lava" || key == "lava2" {
		lava, _ := lavaSurfaces(key, arena.Parts, arena.PassableParts, props.Visible)
		pool = buildCollisionTree(lava)
	}
	g := &geometry{name: name, crystals: crystals, lavaPool: pool, sites: arena.Battle, teleports: arena.Teleports, starts: arena.Starts, bounds: tree.box, staticCollision: tree, collisionMeshes: []collisionMesh{}, cliffSurfaces: indexCliffSurfaces(arena.CliffTriangles)}
	for _, item := range arena.HealthItems {
		g.items.placements = append(g.items.placements, pickup{id: item.ID, transform: affineMatrix(item.Transform)})
	}
	return g, nil
}

func loadDuelRound(dir string, arenaID int) (*pcRound, error) {
	level, err := loadBattleGeometry(dir, arenaID)
	if err != nil {
		return nil, err
	}
	if len(level.items.placements) > 64 {
		return nil, fmt.Errorf("demasiados frascos en %s", level.name)
	}
	mf, models, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		return nil, err
	}
	defer mf.Close()
	models = models.WithAnimationCache()
	s := scene{level: level, pitch: restingPitch}
	s.spawn()
	if !s.onFloor {
		return nil, fmt.Errorf("no se encontró el punto de aparición en %s", level.name)
	}
	r, err := newPCRound(&s)
	if err != nil {
		return nil, err
	}
	// Each participant owns their own playback. Even two identical heroes
	// can turn, attack and recover independently on the same server tick.
	for i := range r.roster {
		for j := range classes {
			g, err := duelActor(models, &classes[j])
			if err != nil {
				return nil, fmt.Errorf("%s: %w", classes[j].label, err)
			}
			r.roster[i][j] = g
		}
	}
	r.state.Arena = uint8(arenaID)
	r.state.Next = [2]uint8{1, 1}
	r.reset()
	return r, nil
}

// Use the same default gear, bone volumes and weapon sections as the
// visible character. The room has no graphics context or texture uploads.
func duelActor(models *rkassets.XFS2, c *playerClass) (*geometry, error) {
	weapons := [2]string{c.weaponFile(0), c.weaponFile(1)}
	parts, err := models.ReadEquippedCostume(c.body(), rkassets.ArmorSet{}, weapons)
	if err != nil {
		return nil, err
	}
	play, err := models.NewPlayback(c.body(), parts)
	if err != nil {
		return nil, err
	}
	stance := c.gear[0].clipPrefix
	a := &geometry{class: c, integratedWeapon: true, motion: &actorMotion{play: play, stance: stance, idle: stance + "_Stand"}}
	a.model.Transform = rl.MatrixIdentity()
	for slot, name := range weapons {
		if err := a.duelWeaponBounds(models, name, slot); err != nil {
			return nil, err
		}
	}
	if c.id == "battlebow" && play.Select(bowPickupClip) {
		a.motion.pickupAt = play.WeaponSwitchTime("Weapon02_Switch")
	}
	if len(play.BodyBoxes()) == 0 || !play.Select(a.motion.idle) || play.ClipTime("Swing_1") <= 0 {
		return nil, fmt.Errorf("faltan los contactos o animaciones del duelo")
	}
	a.chaosForm, err = duelChaosActor(models, c)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (a *geometry) duelWeaponBounds(models *rkassets.XFS2, name string, slot int) error {
	weapon, err := models.ReadCostume(name)
	if err != nil {
		return err
	}
	var box rl.BoundingBox
	found := false
	for _, part := range weapon {
		for _, v := range part.Mesh.Positions {
			pt := worldPoint(v)
			if !found {
				box.Min, box.Max, found = pt, pt, true
			}
			box.Min = rl.Vector3Min(box.Min, pt)
			box.Max = rl.Vector3Max(box.Max, pt)
		}
	}
	a.setWeaponGeometry(slot, weapon, box)
	if !found || len(a.weaponBounds[slot]) == 0 {
		return fmt.Errorf("faltan los contactos de %s", a.class.gear[slot].label)
	}
	return nil
}

// The server needs the transformed skeleton, hit flags and weapon sections,
// but no textures or dynamic meshes. Each seat has its own playback clocks.
func duelChaosActor(models *rkassets.XFS2, c *playerClass) (*geometry, error) {
	base := "modelssv/players/" + c.id + "/chaos/"
	smc := base + c.id + ".smc"
	parts, err := models.ReadChaosCostume(smc, c.body(), rkassets.ArmorSet{})
	if err != nil {
		return nil, err
	}
	play, err := models.NewPlayback(smc, parts)
	if err != nil {
		return nil, err
	}
	slot := 0
	if c.id == "battlebow" {
		slot = 1
	}
	a := &geometry{class: c, integratedWeapon: true, motion: &actorMotion{play: play}}
	a.model.Transform = rl.MatrixIdentity()
	if c.id != "mage" {
		name := base + "weapon/" + strings.ToLower(c.gear[slot].clipPrefix) + ".smc"
		if err := a.duelWeaponBounds(models, name, slot); err != nil {
			return nil, err
		}
	}
	a.equip(slot)
	if len(play.BodyBoxes()) == 0 || play.Name() == "" {
		return nil, fmt.Errorf("faltan contactos de la forma Caos")
	}
	return a, nil
}

// Reward usable space behind both combatants. Check the eye paths for
// J1 and J2 as well as the path of a retreat and a level footing. Keep
// both players in range of an opening sword strike.
func duelStartingPair(s *scene) ([2]duelFighter, bool) {
	var best [2]duelFighter
	bestScore := float32(-1)
	g := s.level
	probe := func(p rl.Vector3) bool {
		if g.inLava(p) {
			return false
		}
		for j := range 16 {
			yaw := s.yaw + float64(j)*math.Pi/8
			dir := rl.Vector3Negate(cameraDirection(yaw, 0))
			next := rl.Vector3Add(p, rl.Vector3Scale(dir, 1.45))
			floor := g.hitWithin(rl.Vector3Add(next, up), down, 1.4)
			if !floor.Hit || abs32(floor.Normal.Y) < .55 || g.inLava(floor.Point) || g.wallContact(p, dir, 1.45, .32, .35, 1.55).Hit {
				continue
			}
			rise := abs32(p.Y - floor.Point.Y)
			a := g.duelClearance(p, yaw)
			b := g.duelClearance(floor.Point, yaw+math.Pi)
			score := a + b + min(a, b) - 20*rise
			if bestScore < 0 || score > bestScore+.001 {
				bestScore = max(0, score)
				best[0] = duelFighter{Pos: p, Facing: facingDirection(dir)}
				best[1] = duelFighter{Pos: floor.Point, Facing: facingDirection(rl.Vector3Negate(dir))}
				if score >= 3*maxDuelClearance-.001 {
					return true
				}
			}
		}
		return false
	}
	if !probe(s.pos) {
		for _, start := range g.starts {
			h := g.hitWithin(rl.Vector3Add(worldPoint(start), rl.Vector3{Y: .6}), down, 1.5)
			if h.Hit && abs32(h.Normal.Y) >= .55 && probe(h.Point) {
				break
			}
		}
	}
	return best, bestScore >= 0
}

const maxDuelClearance = 4 + 8

func (g *geometry) duelClearance(p rl.Vector3, yaw float64) float32 {
	back, right := cameraDirection(yaw, 0), cameraDirection(yaw+math.Pi/2, 0)
	floor := float32(4)
	if wall := g.wallContact(p, back, floor, .38, .52, 1.55); wall.Hit {
		floor = max(0, wall.Distance-.38)
	}
	for d := float32(.75); d <= floor; d += .75 {
		origin := rl.Vector3Add(rl.Vector3Add(p, up), rl.Vector3Scale(back, d))
		if h := g.hitWithin(origin, down, 1.55); !h.Hit || abs32(h.Normal.Y) < .55 || g.inLava(h.Point) {
			floor = d - .75
			break
		}
	}
	free := float32(8)
	for _, pitch := range [...]float64{0, restingPitch} {
		for _, offset := range [...]float32{-.08, restingShoulderOffset, .46} {
			ray := rl.Vector3Normalize(rl.Vector3Add(cameraDirection(yaw, pitch), rl.Vector3Scale(right, offset)))
			if h := g.hitWithin(rl.Vector3Add(p, rl.Vector3{Y: 1.47}), ray, free); h.Hit {
				free = h.Distance
			}
		}
	}
	return floor + free
}
