package main

import (
	"errors"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type geometry struct {
	*combatArt
	gearTiers        [rkassets.ArmorSlots]int
	supplies         potionEffects
	creatureShader   rl.Shader // non-owning, selected for this level
	hitChain         hitChain  // player's outgoing damage in this encounter
	practiceFloor    bool
	lastTarget       *practiceTarget
	singleRival      *arenaRival
	manualTarget     bool
	measures         practiceMeasures
	minimap          arenaMinimap
	sites            rkassets.BattleSites
	doors            []levelDoor
	name             string
	model            rl.Model
	filter           textureFilter
	weapons          [2]rl.Model
	arrow            rl.Model // standard archer's nocked arrow, separate from the bow
	quiverNock       rl.Vector3
	heldArrowLength  float32
	projectile       rl.Model // v292 pr_* model for the equipped secondary skin
	axePivot         rl.Vector3
	projectileBite   rl.Vector3 // embedded blade tip, in projectile space
	sight            rl.Texture2D
	sightLoaded      bool
	weaponMotions    [2]*actorMotion
	style            rkassets.ArmorSet
	weaponSlot       int
	weaponTip        [2]rl.Vector3
	weaponBounds     [2][]rl.BoundingBox
	maul             maulHead
	flameSites       []rl.Vector3 // primary weapon surface, in grip space
	integratedWeapon bool
	class            *playerClass
	chaosForm        *geometry    // cached by the hero that owns the costume
	armFire          rl.Texture2D // animated flame strip owned by the Chaos smith
	arenaChaosLeft   float32      // non-wave levels have no event clock
	duelChaosReady   bool
	duelRoom         bool
	actorPack        string
	bodySMC          string
	detail           rl.Model
	passable         rl.Model
	bounds           rl.BoundingBox
	motion           *actorMotion
	starts           [][3]float32
	decor, obstacles rl.Model
	crystals         []tombCrystal
	ceiling          ceilingLights
	torches          arenaTorches
	lavaLight        lavaLightField
	lavaRipple       rl.Shader
	rippleTime       int32
	lavaPool         *collisionTree
	scenerySeconds   float64
	outdoors         bool
	hallSkylight     bool
	skySeconds       float64
	skySpeed         int
	sunShadow        arenaSunShadow
	decorLayers      []decorLayer
	items            pickups
	cellArt          [cellMissiles]*cellArt
	enemyPack        string
	levelPack        string
	collisionMeshes  []collisionMesh
	floorSounds      []footMaterial
	staticCollision  *collisionTree
	cameraBlockers   *collisionTree
	cutaway          decorCutaway
	cliffSurfaces    *collisionTree
	probeCells       *collisionCells
	duel             encounter
	cast             mageCast
	blessings        blessingRound
	blessingModel    *rl.Model // shared by this level's placed blessings, loaded on first draw
	combatFX         combatEffects

	tower     *towerRun
	waves     *waveRun
	rooms     map[string][]rkassets.RoomBounds
	teleports []rkassets.WorldTeleport
}

func (g *geometry) inStage() bool {
	return g != nil && (g.tower != nil || g.waves != nil && g.waves.formation == nil)
}

func readLoose(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 256<<20 {
		return nil, errors.New("se requiere un archivo suelto de hasta 256 MiB")
	}
	return os.ReadFile(path)
}

// A loose BM has no SMC texture bindings. Preview its original surfaces
// untextured, preserving the same culling as the equipped model.
func importBM(path string) (rl.Model, error) {
	data, err := readLoose(path)
	if err != nil {
		return rl.Model{}, err
	}
	mesh, err := rkassets.ReadMesh16(data)
	if err != nil {
		return rl.Model{}, err
	}
	for i := range mesh.Surfaces {
		mesh.Surfaces[i].Texture = ""
	}
	return uploadParts(nil, []rkassets.CostumePart{{Mesh: mesh}})
}

func loadGeometry(path, smc string, asMap bool, arena string, style rkassets.ArmorSet) (*geometry, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("se requiere un archivo")
	}
	g := &geometry{name: filepath.Base(path), style: style}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".xfs":
		if asMap {
			err = importArena(path, arena, g, true)
		} else {
			err = g.loadActor(path, smc)
		}
	case ".bm":
		g.model, err = importBM(path)
	case ".obj", ".glb":
		g.model = rl.LoadModel(path)
	default:
		return nil, errors.New("formato no admitido")
	}
	return checkGeometry(g, err)
}

func checkGeometry(g *geometry, err error) (*geometry, error) {
	if err != nil {
		g.unload()
		return nil, err
	}
	if !rl.IsModelValid(g.model) {
		g.unload()
		return nil, errors.New("no se pudo cargar la geometría")
	}
	bounds := rl.GetModelBoundingBox(g.model)
	extent := rl.Vector3Distance(bounds.Min, bounds.Max)
	if extent <= 0 || math.IsNaN(float64(extent)) || math.IsInf(float64(extent), 0) {
		g.unload()
		return nil, errors.New("la geometría no tiene dimensiones válidas")
	}
	g.bounds = bounds
	return g, nil
}

func (g *geometry) unload() {
	if g == nil {
		return
	}
	g.chaosForm.unload()
	g.releaseArt()
	for _, art := range g.cellArt {
		if art != nil && art.model.MeshCount > 0 {
			unloadTexturedModel(art.model)
		}
	}
	for _, gem := range g.crystals {
		unloadTexturedModel(gem.model)
	}
	g.torches.close()
	if g.lavaRipple.ID != 0 {
		rl.UnloadShader(g.lavaRipple)
	}
	if g.lavaLight.atlas.ID != 0 {
		rl.UnloadTexture(g.lavaLight.atlas)
	}
	if g.sunShadow.depth.ID != 0 {
		rl.UnloadTexture(g.sunShadow.depth)
	}
	if g.sunShadow.access.ID != 0 {
		rl.UnloadTexture(g.sunShadow.access)
	}
	if ds := g.sunShadow.moving; ds != nil && ds.texture.ID != 0 {
		rl.UnloadTexture(ds.texture)
	}
	if g.ceiling.depth.ID != 0 {
		rl.UnloadTexture(g.ceiling.depth)
	}
	localTextures.unbind(&g.sight)
	localTextures.unbind(&g.armFire)
	localTextures.unbind(&g.minimap.texture)
	if g.sight.ID != 0 {
		rl.UnloadTexture(g.sight)
	}
	if g.armFire.ID != 0 {
		rl.UnloadTexture(g.armFire)
	}
	if g.minimap.texture.ID != 0 {
		rl.UnloadTexture(g.minimap.texture)
	}
	if g.minimap.walls.texture.ID != 0 {
		rl.UnloadTexture(g.minimap.walls.texture)
	}
	if g.minimap.shader.ID != 0 {
		rl.UnloadShader(g.minimap.shader)
	}
	if g.waves != nil {
		g.waves.unload()
	}
	if g.blessingModel != nil && g.blessingModel.MeshCount > 0 {
		unloadTexturedModel(*g.blessingModel)
	}
	for _, door := range g.doors {
		unloadTexturedModel(door.model)
	}
	for _, model := range []rl.Model{g.model, g.weapons[0], g.weapons[1], g.arrow, g.projectile, g.detail, g.passable, g.decor, g.obstacles, g.ceiling.glass, g.items.model, g.duel.model} {
		if model.Meshes != nil || model.Materials != nil {
			unloadTexturedModel(model)
		}
	}
}

func unloadTexturedModel(model rl.Model) {
	if lod := reliefLODs[model.Meshes]; lod != nil {
		lod.close()
		delete(reliefLODs, model.Meshes)
	}
	// UnloadModel releases the maps but leaves their textures to the caller.
	// A texture can be referenced by several materials in a single file.
	seen := map[uint32]bool{0: true, rl.GetTextureIdDefault(): true}
	for _, material := range model.GetMaterials() {
		if material.Maps == nil {
			continue
		}
		localTextures.unbind(&material.GetMap(rl.MapAlbedo).Texture)
		for i := int32(rl.MapAlbedo); i <= rl.MapBrdf; i++ {
			texture := material.GetMap(i).Texture
			if !seen[texture.ID] {
				rl.UnloadTexture(texture)
				seen[texture.ID] = true
			}
		}
	}
	if buffers := wornModels[model.Meshes]; buffers != nil {
		delete(wornModels, model.Meshes)
		buffers.close()
		return
	}
	rl.UnloadModel(model)
}

type collisionMesh struct {
	floor     footMaterial
	mesh      rl.Mesh
	transform rl.Matrix
	bounds    rl.BoundingBox
	door      *levelDoor
}

func (g *geometry) indexCollisions() {
	g.collisionMeshes = []collisionMesh{}
	var faces []collisionFace
	add := func(model rl.Model, door *levelDoor) {
		for i, mesh := range model.GetMeshes() {
			if door == nil && model.Transform == rl.MatrixIdentity() {
				faces = appendCollisionFaces(faces, mesh)
				continue
			}
			// Raylib loads level geometry in world space, with an identity
			// model transform. Include a small margin on planar boxes.
			b := rl.GetMeshBoundingBox(mesh)
			margin := rl.NewVector3(.002, .002, .002)
			b.Min, b.Max = rl.Vector3Subtract(b.Min, margin), rl.Vector3Add(b.Max, margin)
			if door != nil {
				p := door.path
				if p.Degrees != 0 {
					pivot := worldPoint(p.Pivot)
					a, c := rl.Vector3Subtract(b.Min, pivot), rl.Vector3Subtract(b.Max, pivot)
					r := rl.Vector3Length(rl.NewVector3(max(abs32(a.X), abs32(c.X)), max(abs32(a.Y), abs32(c.Y)), max(abs32(a.Z), abs32(c.Z))))
					ext := rl.NewVector3(r, r, r)
					b.Min, b.Max = rl.Vector3Subtract(pivot, ext), rl.Vector3Add(pivot, ext)
				} else {
					offset := worldPoint(p.Offset)
					b.Min, b.Max = rl.Vector3Min(b.Min, rl.Vector3Add(b.Min, offset)), rl.Vector3Max(b.Max, rl.Vector3Add(b.Max, offset))
				}
			}
			var floor footMaterial
			if door != nil && i < len(door.floorMeshes) {
				floor = door.floorMeshes[i]
			}
			g.collisionMeshes = append(g.collisionMeshes, collisionMesh{floor, mesh, model.Transform, b, door})
		}
	}
	add(g.model, nil)
	add(g.obstacles, nil)
	for i := range g.crystals {
		faces = g.crystals[i].collisionFaces(faces)
	}
	g.staticCollision = buildCollisionTree(faces)
	for i := range g.doors {
		add(g.doors[i].model, &g.doors[i])
	}
}

func abs32(v float32) float32 { return max(v, -v) }

// Reject meshes outside the ray before crossing the native raylib boundary.
// Crowded campaign rooms run these queries for each creature's feet and sides.
func intersectsBox(origin, direction rl.Vector3, box rl.BoundingBox, limit float32) bool {
	near, far := float32(0), limit
	for _, axis := range [3][4]float32{
		{origin.X, direction.X, box.Min.X, box.Max.X},
		{origin.Y, direction.Y, box.Min.Y, box.Max.Y},
		{origin.Z, direction.Z, box.Min.Z, box.Max.Z},
	} {
		pos, dir, lo, hi := axis[0], axis[1], axis[2], axis[3]
		if dir == 0 {
			if pos < lo || pos > hi {
				return false
			}
			continue
		}
		a, b := (lo-pos)/dir, (hi-pos)/dir
		near, far = max(near, min(a, b)), min(far, max(a, b))
		if near > far {
			return false
		}
	}
	return true
}

func (g *geometry) hit(origin, direction rl.Vector3) rl.RayCollision {
	return g.hitWithin(origin, direction, math.MaxFloat32)
}

func (g *geometry) hitWithin(origin, direction rl.Vector3, limit float32) rl.RayCollision {
	return g.traceHit(origin, direction, limit, nil)
}

func (g *geometry) traceHit(origin, direction rl.Vector3, limit float32, floor *footMaterial) rl.RayCollision {
	var nearest rl.RayCollision
	ray := rl.NewRay(origin, direction)
	if g.collisionMeshes == nil {
		g.indexCollisions()
	}
	if g.staticCollision != nil {
		order := 0
		if g.probeCells == nil || !g.probeCells.trace(ray, &limit, &order, &nearest) {
			g.staticCollision.trace(ray, &limit, &order, &nearest)
		}
		if floor != nil && nearest.Hit && order < len(g.floorSounds) {
			*floor = g.floorSounds[order]
		}
	}
	for _, part := range g.collisionMeshes {
		if (part.door != nil || part.transform == rl.MatrixIdentity()) && !intersectsBox(origin, direction, part.bounds, limit) {
			continue
		}
		transform := part.transform
		if part.door != nil {
			transform = part.door.model.Transform
		}
		hit := rl.GetRayCollisionMesh(ray, part.mesh, transform)
		if hit.Hit && hit.Distance <= limit && (!nearest.Hit || hit.Distance < nearest.Distance) {
			nearest = hit
			if floor != nil {
				*floor = part.floor
			}
			limit = hit.Distance
		}
	}
	return nearest
}

var up = rl.NewVector3(0, 1, 0)
var down = rl.NewVector3(0, -1, 0)

type scene struct {
	loading                *matchLoad
	guide                  *stageGuide
	lab                    bool // private practice floor in the movement viewer
	hudArt                 *battleArt
	padForwardHeld         bool
	controls               controls
	mouseLook, guarding    bool
	padSprinting           bool
	moveDirection          rl.Vector3 // requested world direction, even when blocked
	leftShoulder           bool
	jumpBuffer, ledgeGrace float32
	jumpTaps               int
	lastJumpTap            float64
	progressDir            string
	players                *localPlayers
	potionSlots            potionSlots
	growth                 map[string]*rkassets.PlayerGrowth
	cellTeam               rkassets.CellTeam
	cellLevels             [3]int
	wardrobe               rkassets.Wardrobe
	wardrobePack           string
	effects                *effectBank
	arenaIndex             int
	smc                    string
	shader                 rl.Shader
	lights                 *sceneLights
	classicLight           bool
	smoothModels           bool
	surface                sceneSurface
	filter                 textureFilter
	level, actor           *geometry
	sectors                []rkassets.Sector
	sector                 int
	showSector             bool
	showHitboxes           bool
	heroBoxes              []contactBox
	mapName                string
	pos, target            rl.Vector3
	radius                 float32
	yaw, pitch             float64
	facing                 float32
	onFloor                bool
	jumping                bool
	verticalSpeed          float32
	cornerSlide            rl.Vector3
	timeOnBody             float32
	cameraFollowing        bool
	cameraFloorY           float32
	cameraLiftSpeed        float32
	cameraDistance         float32
	shoulderZoomSteps      float32     // wheel position relative to the default framing
	cameraEyeOffset        rl.Vector3  // collision correction from the nominal boom
	lastCamera             rl.Camera3D // gameplay view retained while the console or options are open
	noclip                 *flightView
	noclipEnabled          bool // /noclip on permits triple-jump flight
	cameraDeflection       rl.Vector3
	cameraActorFade        float32
	framing                shoulderFraming
	fieldOfView            int
	cameraObstructionHold  float32
	stepOffset             float32
}

func (s *scene) load(path string, asMap bool) error {
	return s.loadScene(path, asMap, arenas[s.arenaIndex], nil)
}

func (s *scene) loadScene(path string, asMap bool, name string, prepare func(*geometry) error) error {
	return s.loadStyledScene(path, asMap, name, rkassets.ArmorSet{}, prepare)
}

func (s *scene) loadStyledScene(path string, asMap bool, name string, style rkassets.ArmorSet, prepare func(*geometry) error) error {
	ext := strings.ToLower(filepath.Ext(path))
	if asMap && ext == ".wld" {
		data, err := readLoose(path)
		if err != nil {
			return err
		}
		sectors, err := rkassets.WorldSectors(data)
		if err != nil {
			return err
		}
		s.level.unload()
		s.level, s.sectors, s.sector = nil, sectors, 0
		s.noclip = nil
		s.onFloor, s.mapName, s.pos = false, filepath.Base(path), rl.Vector3{}
		s.focusSlot(true)
		return nil
	}
	if ext == ".wld" || (asMap && ext == ".bm") {
		return errors.New("BM y ModelsSV.xfs son para personaje; WLD es para mapa")
	}
	g, err := loadGeometry(path, s.smc, asMap, name, style)
	if err != nil {
		return err
	}
	if asMap && s.loading != nil && s.loading.brief.title != "" {
		s.loading.level = g
		s.loading.mark(1, 0, 0)
	}
	if prepare != nil {
		if err := prepare(g); err != nil {
			g.unload()
			return err
		}
	}
	if asMap {
		s.loading.mark(2, 0, 0)
		s.prepareCombat(g)
		s.loading.mark(3, 0, 0)
	}
	g.applyShader(s.shader)
	g.setTextureFilter(s.filter)
	if asMap {
		s.lights.prepareTerrain(g)
		s.level.unload()
		s.level, s.sectors, s.mapName = g, nil, g.name
		s.spawn()
		s.loading.mark(4, 0, 0)
	} else {
		height := g.bounds.Max.Y - g.bounds.Min.Y
		if height <= 0 {
			g.unload()
			return errors.New("el personaje no tiene altura en el eje Y")
		}
		// Standard characters already share the map's units and foot origin.
		// Framing an arbitrary import must not rescale a hero or their armor.
		if g.class == nil {
			center := rl.Vector3Lerp(g.bounds.Min, g.bounds.Max, .5)
			g.model.Transform = rl.MatrixMultiply(g.model.Transform, rl.MatrixTranslate(-center.X, -g.bounds.Min.Y, -center.Z))
			g.model.Transform = rl.MatrixMultiply(g.model.Transform, rl.MatrixScale(1.8/height, 1.8/height, 1.8/height))
		}
		if s.actor != nil && s.actor.combatArt != nil {
			g.shareArt(s.actor)
		}
		if s.lights != nil {
			g.prepareArt()
		}
		s.actor.unload()
		s.actor = g
		if s.level != nil {
			// A model dropped onto a running map can belong to another class.
			// Keep its spent health and armor instead of refilling on import.
			d := &s.level.duel
			if d.hero != g.class && (d.active || s.level.inStage()) {
				hp, armor, old := d.playerHP, d.playerArmor, d.hero
				d.startVitals(g.class)
				d.playerHP = min(hp, d.playerHP)
				if old != nil {
					d.playerArmor = min(armor, d.playerArmor)
				}
				if m := s.level.waves; m != nil && g.class != nil {
					m.cp = min(m.cp, g.class.stats.cellCapacity)
				}
			}
			s.level.setChaosTime(0)
			s.level.cast = mageCast{fireWait: s.level.cast.fireWait}
			s.level.duel.cancelDraw()
			s.level.duel.resetChain()
			s.level.duel.playerAttack, s.level.duel.playerWait = standing, 0
			s.level.duel.request, s.level.duel.chargeTime = standing, 0
			s.level.combatFX = combatEffects{}
		}
	}
	if s.level != nil && s.actor != nil && s.actor.class != nil {
		s.actor.equip(s.actor.weaponSlot)
	}
	s.focusSlot(asMap)
	if ext == ".xfs" && s.level == nil {
		s.yaw, s.pitch, s.radius = math.Pi-.22, .12, 3.8
	}
	return nil
}

func (s *scene) nextArena() error {
	if s.level.inStage() || s.level.practiceFloor {
		return s.load(s.level.levelPack, true)
	}
	return s.selectArena((s.arenaIndex + 1) % len(arenas))
}

func (s *scene) selectArena(index int) error {
	old := s.arenaIndex
	s.arenaIndex = index
	if err := s.load(s.level.levelPack, true); err != nil {
		s.arenaIndex = old
		return err
	}
	return nil
}

func (s *scene) focusSlot(asMap bool) {
	s.showSector = len(s.sectors) > 0 && (asMap || s.actor == nil)
	if s.showSector {
		s.frameSector()
	} else if s.level == nil {
		s.target, s.radius = rl.NewVector3(0, .9, 0), 5.5
	}
}

func (s *scene) frameSector() {
	points := s.sectors[s.sector].Points
	a := rl.NewVector3(points[0][0], points[0][1], points[0][2])
	b := a
	for _, p := range points[1:] {
		v := rl.NewVector3(p[0], p[1], p[2])
		a, b = rl.Vector3Min(a, v), rl.Vector3Max(b, v)
	}
	s.target = rl.Vector3Lerp(a, b, .5)
	s.radius = max(2, rl.Vector3Distance(a, b)*1.25)
}

func (s *scene) spawn() {
	s.noclip = nil
	s.jumpTaps = 0
	if actor := s.activeActor(); actor != nil && actor.motion != nil {
		actor.motion.hasPoseYaw = false
	}
	s.cameraFollowing = false
	s.stepOffset = 0
	s.cameraObstructionHold = 0
	s.jumpBuffer, s.ledgeGrace = 0, 0
	s.jumping, s.verticalSpeed = false, 0
	if s.level.inStage() {
		if m := s.level.tower; m != nil {
			s.pos, s.facing = worldPoint(m.data.Start), m.data.Heading
		} else {
			m := s.level.waves
			s.pos, s.facing = worldPoint(m.data.Start), m.data.Heading
			if m.party != nil && m.seat > 0 {
				start := m.data.Starts[m.seat]
				s.pos, s.facing = worldPoint(start.Position), start.Heading
			}
		}
		s.yaw, s.pitch, s.radius = float64(s.facing)*math.Pi/180, restingPitch, 5
		s.onFloor = true
		return
	}
	b := s.level.bounds
	s.target = rl.Vector3Lerp(b.Min, b.Max, .5)
	s.onFloor = false
	var bestClearance float32 = -1
	for _, p := range s.level.starts {
		hit := s.level.hit(rl.NewVector3(p[0], p[1]+.6, p[2]), down)
		if hit.Hit && hit.Distance < 1.5 && math.Abs(float64(hit.Normal.Y)) >= .55 {
			yaw := math.Atan2(float64(p[0]-s.target.X), float64(p[2]-s.target.Z))
			clearance := float32(5)
			if wall := s.level.hit(rl.Vector3Add(hit.Point, up), cameraDirection(yaw, s.pitch)); wall.Hit {
				clearance = min(clearance, wall.Distance)
			}
			front := float32(12)
			if wall := s.level.hit(rl.Vector3Add(hit.Point, up), rl.Vector3Negate(cameraDirection(yaw, 0))); wall.Hit {
				front = min(front, wall.Distance)
			}
			clearance += front
			if clearance > bestClearance {
				bestClearance = clearance
				s.pos, s.onFloor, s.radius = hit.Point, true, 5
				s.yaw, s.facing = yaw, float32(yaw*180/math.Pi)
			}
			if clearance == 17 {
				break
			}
		}
	}
	if s.onFloor {
		return
	}
	// Search the centre first, then other areas for maps with a central void.
	for _, x := range []float32{.5, .25, .75} {
		for _, z := range []float32{.5, .25, .75} {
			origin := rl.NewVector3(b.Min.X+(b.Max.X-b.Min.X)*x, b.Max.Y+1, b.Min.Z+(b.Max.Z-b.Min.Z)*z)
			hit := s.level.hit(origin, down)
			if hit.Hit && math.Abs(float64(hit.Normal.Y)) >= .55 {
				s.pos, s.onFloor, s.radius = hit.Point, true, 6
				return
			}
		}
	}
	s.radius = max(2, rl.Vector3Distance(b.Min, b.Max))
}

func movementInput() rl.Vector3 {
	dir := rl.Vector3{}
	if rl.IsKeyDown(rl.KeyW) {
		dir.Z--
	}
	if rl.IsKeyDown(rl.KeyS) {
		dir.Z++
	}
	if rl.IsKeyDown(rl.KeyA) {
		dir.X--
	}
	if rl.IsKeyDown(rl.KeyD) {
		dir.X++
	}
	return dir
}

// Sweep the centre and sides of the actor. Keep the component along the
// contact plane, checking it again so a second wall can stop a corner slide.
func (g *geometry) wallContact(pos, dir rl.Vector3, step, radius, low, high float32) rl.RayCollision {
	side := rl.NewVector3(-dir.Z*radius, 0, dir.X*radius)
	var nearest rl.RayCollision
	for i := range g.crystals {
		gem := &g.crystals[i]
		if h := gem.bodyContact(pos, dir, step, radius, high+.25); h.Hit {
			// The crystal sweep already includes the body radius. Express
			// its distance in the same units as the wall probes below.
			h.Distance += radius
			if !nearest.Hit || h.Distance < nearest.Distance {
				nearest = h
			}
		}
	}
	if g.probeCells != nil && g.collisionMeshes != nil && len(g.collisionMeshes) == 0 && g.probeCells.clearSweep(pos, side, dir, step+radius, low, high) {
		return nearest
	}
	for _, height := range []float32{low, high} {
		center := rl.Vector3Add(pos, rl.NewVector3(0, height, 0))
		for _, origin := range []rl.Vector3{center, rl.Vector3Add(center, side), rl.Vector3Subtract(center, side)} {
			h := g.hitWithin(origin, dir, step+radius)
			if h.Hit && math.Abs(float64(h.Normal.Y)) < .55 && (!nearest.Hit || h.Distance < nearest.Distance) {
				nearest = h
			}
		}
	}
	return nearest
}

// Some meshes are two-sided. In Covolt a downward face can instead be
// the bottom of a solid bridge, up to eight metres below the actual deck.
func (g *geometry) bridgeUnderside(hit rl.RayCollision) bool {
	return g.name == "Covolt" && hit.Normal.Y < -.55
}

const jumpHeadroom = 1.8

// The sloping ridge under Covolt's bridge rises right into its underside.
// A horizontal wall check alone cannot catch the loss of headroom while
// walking uphill. Check the same height as the upward jump sweep.
func (g *geometry) lowBridge(pos rl.Vector3) bool {
	if g.name != "Covolt" {
		return false
	}
	h := g.hitWithin(rl.Vector3Add(pos, rl.Vector3{Y: .01}), up, jumpHeadroom-.01)
	return h.Hit && g.bridgeUnderside(h)
}

// Find a suspended slab between the two horizontal wall probes. Looking
// from both sides distinguishes a slab from a single walkable ramp face.
func (g *geometry) insideShelf(pos rl.Vector3, low float32) bool {
	const high = 1.55
	under := g.hitWithin(rl.Vector3Add(pos, rl.Vector3{Y: low}), up, high-low)
	if !under.Hit || abs32(under.Normal.Y) < .9 {
		return false
	}
	top := g.hitWithin(rl.Vector3Add(pos, rl.Vector3{Y: high}), down, high-low)
	return top.Hit && abs32(top.Normal.Y) > .9 && top.Point.Y > under.Point.Y+.001
}

const (
	groundSpeedScale   = .95
	travelSpeed        = 7 * groundSpeedScale
	strideClipSpeed    = 7 // movement speed at the original animation cadence
	ninjaMoveStat      = 7.6
	runSpeed           = 9.5 * groundSpeedScale
	guardSpeed         = 3.5 * groundSpeedScale
	aimWalkSpeed       = 1.12 * groundSpeedScale
	meleeSlideDistance = .10 // extra stick travel per swing, independent of the clip's movement
	mageAimWalkSpeed   = .60 * groundSpeedScale
	rollSpeed          = 5 * groundSpeedScale
	jumpSpeed          = 9.8
	gravity            = 20
	maxStepUp          = .501 // half-metre risers, with 1 mm for transformed mesh coordinates
	// A walkable uphill normal (y >= .55) rises by at most 1.52
	// times the horizontal distance. Include a small rounding margin.
	maxWalkGradient = 1.53
)

func (s *scene) classSpeed(speed float32) float32 {
	if s.actor == nil || s.actor.class == nil {
		return speed
	}
	return speed * (s.combatClass().stats.moveSpeed / ninjaMoveStat)
}

func (s *scene) aimedWalkSpeed() float32 {
	// The mage's lower leg and thigh together reach only 37 cm.
	if s.actor.class.id == "mage" {
		return s.classSpeed(mageAimWalkSpeed)
	}
	return s.classSpeed(aimWalkSpeed)
}

// Blend back into a run after a shot. Both duel seats and solo play use
// the same transition, including the first frame after releasing the bow.
func (s *scene) sightTravelSpeed(input rl.Vector3, dt, speed float32) float32 {
	if s.usingSight() && s.actor.motion != nil && !s.shurikenEquipped() {
		m := s.actor.motion
		if m.aiming || s.level.duel.bowDrawn || s.level.cast.charging != noSpell {
			m.aimPace = 1
		} else if input != (rl.Vector3{}) {
			m.aimPace = max(0, m.aimPace-dt/.3)
		}
		speed -= m.aimPace * max(0, speed-s.aimedWalkSpeed())
	}
	return speed
}

func (s *scene) movePlayer(input rl.Vector3, dt, speed float32, jump bool) movementState {
	d := &s.level.duel
	if d.rolling() && s.canAttack() {
		facing := s.facing
		dir := cameraDirection(float64(facing)*rl.Deg2rad, 0)
		if d.playerAttack == rollFront {
			dir = rl.Vector3Negate(dir)
		}
		s.travel(dir, min(dt, .05, d.playerWait), rollSpeed, false)
		s.facing = facing
		if s.jumping {
			d.playerWait = 0
			return airborne
		}
		return d.playerAttack
	}
	state := standing
	dir := input
	if dir != (rl.Vector3{}) {
		dir = rl.Vector3RotateByAxisAngle(rl.Vector3Normalize(dir), up, float32(s.yaw))
	}
	s.moveDirection = dir
	if d.chaos.form != nil && d.playerWait > 0 && isCombo(d.playerAttack) && d.chaos.form.class.id != "mage" {
		// A Chaos lunge already advances with the weapon. Keep the input
		// direction for the next cut without adding a second run on top.
		dir, jump = rl.Vector3{}, false
	}
	w := d.blade
	steering := w != nil && w.move == d.playerAttack && d.playerWait > 0 && isCombo(w.move) && s.groundedSwing()
	swingFacing := s.facing
	if steering {
		goal := s.facing
		if dir != (rl.Vector3{}) {
			goal = facingDirection(dir)
			if !jump && w.duration > 0 {
				speed = min(speed, meleeSlideDistance*w.rate/w.duration)
				// Advance on the combat clock, including the partial last frame.
				dt = min(dt, .05, d.playerWait)
			}
		} else if s.yaw != w.cameraYaw {
			goal = float32(s.yaw) * rl.Rad2deg
		}
		swingFacing = w.steer(s.facing, goal, dt)
		w.cameraYaw = s.yaw
	}
	if s.guarding {
		state = defending
		jump = false
		s.jumpBuffer = 0
		actor := s.activeActor()
		if actor != nil && actor == s.actor && actor.class != nil && actor.class.id == "blacksmith" && input != (rl.Vector3{}) {
			// WASD follows the camera; the guard step animation follows
			// the direction of travel relative to the fixed shield.
			state = firstGuardStep + movementState(travelOctant(dir, s.facing))
			speed = s.classSpeed(guardSpeed)
		} else {
			dir = rl.Vector3{}
		}
	} else if input != (rl.Vector3{}) {
		state = striding
	}
	chargeWalk := (d.chargeTime >= chargeHoldDelay || d.chaos.charge > 0) && !s.guarding && !s.jumping && !jump
	if chargeWalk {
		speed = min(speed, s.aimedWalkSpeed())
	}
	s.travel(dir, dt, speed*min(1, rl.Vector3Length(input)), jump)
	if s.jumping {
		s.guarding = false
		return airborne
	}
	if steering {
		// Walking can set facing from the stick. Restore the actual cut
		// heading before root travel, weapon contacts and rendering.
		s.faceMelee(swingFacing)
	}
	if chargeWalk {
		// Keep the release facing the camera even when strafing on that frame.
		s.facing = float32(s.yaw) * rl.Rad2deg
	}
	return state
}

func travelOctant(dir rl.Vector3, facing float32) int {
	local := rl.Vector3RotateByAxisAngle(dir, up, -facing*rl.Deg2rad)
	angle := math.Atan2(float64(local.X), float64(-local.Z))
	return (int(math.Round(angle/(math.Pi/4))) + 8) % 8
}

// Consume slow frames in short collision sweeps rather than dropping motion.
// Limit catch-up after a suspended window, and consume a jump press only once.
func (s *scene) travel(dir rl.Vector3, dt, speed float32, jump bool) {
	before := s.pos
	dt = min(dt, .2)
	steps := max(1, int(math.Ceil(float64(dt*40))))
	step := dt / float32(steps)
	for i := range steps {
		slide := s.jumpStep(step, jump && i == 0)
		// A committed exit has used this step's horizontal travel.
		// Steering into the same corner would undo it before gravity acts.
		if s.timeOnBody >= bodySlideDelay && s.cornerSlide != (rl.Vector3{}) {
			continue
		}
		walk := dir
		pace := speed
		if inward := rl.Vector3DotProduct(dir, slide); inward < 0 {
			walk = rl.Vector3Subtract(dir, rl.Vector3Scale(slide, inward))
			pace *= rl.Vector3Length(walk)
			walk = rl.Vector3Normalize(walk)
		}
		if walk != (rl.Vector3{}) && pace > .0001 {
			s.walkAtSpeed(walk, step, pace)
		}
	}
	if s.jumping {
		// Carry any remaining foot offset smoothly through takeoff.
		s.stepOffset *= float32(math.Exp(-30 * float64(dt)))
	} else if s.pos != before || !s.cameraFollowing {
		s.stepOffset = s.level.stairOffset(s.pos)
	}
}

func (s *scene) walkAtSpeed(dir rl.Vector3, dt, speed float32) {
	step := min(dt, .05) * speed
	if !s.guarding {
		s.facing = facingDirection(dir)
	}
	s.moveOnMap(dir, step)
}

func (s *scene) moveOnMap(dir rl.Vector3, step float32) {
	low := float32(maxStepUp + .01)
	if s.jumping {
		low = .05
	}
	const skin = .0001
	radius := s.heroBody().radius
	if wall := s.level.wallContact(s.pos, dir, step, radius, low, 1.55); wall.Hit {
		// Spend only the part after contact on sliding. Discarding the
		// entire approach leaves a gap up to one physics step wide.
		if approach := min(step, wall.Distance-radius-skin); approach > skin {
			s.stepOnMap(dir, approach, low)
			step -= approach
		}
		normal := rl.Vector3Normalize(rl.NewVector3(wall.Normal.X, 0, wall.Normal.Z))
		tangent := rl.Vector3Subtract(dir, rl.Vector3Scale(normal, rl.Vector3DotProduct(dir, normal)))
		step *= rl.Vector3Length(tangent)
		if step < skin {
			return
		}
		dir = rl.Vector3Normalize(tangent)
		if second := s.level.wallContact(s.pos, dir, step, radius, low, 1.55); second.Hit {
			step = min(step, second.Distance-radius-skin)
			if step < skin {
				return
			}
		}
	}
	s.stepOnMap(dir, step, low)
}

func (s *scene) stepOnMap(dir rl.Vector3, step, low float32) {
	pos := rl.Vector3Add(s.pos, rl.Vector3Scale(dir, step))
	travel, normal, _ := s.sweepCreatures(rl.Vector3Scale(dir, step))
	if travel < 1 {
		if travel*step > .001 {
			step = max(0, travel*step-.0001)
		} else {
			// Slide along the body only if the new path also clears the map
			// and the other creatures (including a second body in a corner).
			tangent := rl.Vector3Subtract(dir, rl.Vector3Scale(normal, rl.Vector3DotProduct(dir, normal)))
			step *= rl.Vector3Length(tangent)
			if step < .0001 {
				return
			}
			dir = rl.Vector3Normalize(tangent)
			if s.level.wallContact(s.pos, dir, step, .32, low, 1.55).Hit {
				return
			}
			t, _, _ := s.sweepCreatures(rl.Vector3Scale(dir, step))
			step *= t
		}
		pos = rl.Vector3Add(s.pos, rl.Vector3Scale(dir, step))
	}
	front := rl.Vector3Add(pos, rl.Vector3Scale(dir, .32))
	if s.level.cliffSurfaces != nil {
		rise := maxStepUp + maxWalkGradient*step
		if next := s.level.cliffGround(pos, rise); next.Hit {
			old := s.level.cliffGround(s.pos, rise)
			if !old.Hit || next.Point.Y > old.Point.Y+.0001 {
				return
			}
		}
	}
	if (s.level.insideShelf(front, low) || s.level.insideShelf(pos, low)) && !s.level.insideShelf(s.pos, low) {
		return
	}
	if s.jumping {
		if s.level.lowBridge(pos) {
			return
		}
		// Vertical integration checked the floor at the OLD x/z. Even on
		// the way up, horizontal travel can meet a rising ramp before
		// the next gravity step. Probe only the rise reachable in this
		// step (a walkable normal has y >= .55).
		const skin = .001
		rise := maxWalkGradient*step + skin
		floor := s.level.hitWithin(rl.Vector3Add(pos, rl.NewVector3(0, rise, 0)), down, rise+skin)
		if floor.Hit && abs32(floor.Normal.Y) >= .55 {
			n := floor.Normal
			if n.Y < 0 {
				n = rl.Vector3Negate(n)
			}
			// Horizontal movement can only land on an uphill face. Leave
			// flat landings to gravity; a bridge just above or behind the
			// feet is not a contact along this path.
			if rl.Vector3DotProduct(dir, n) < 0 && rl.Vector3DotProduct(rl.Vector3Subtract(s.pos, floor.Point), n) >= -skin {
				if !s.level.lowBridge(floor.Point) {
					s.land(floor.Point)
				}
				return
			}
			// At a ramp's side the top can be a few centimetres above
			// the soles but below the lowest wall probe. Do not cross the
			// actual side face; a nearby overhead surface alone is harmless.
			if edge := s.level.hitWithin(s.pos, dir, step); edge.Hit && abs32(edge.Normal.Y) < .55 {
				return
			}
		}
		s.pos = pos
		return
	}
	// On a diagonal approach the edge can be a legal step, yet the
	// uphill end of this movement is higher than the step allowance.
	// Start above that surface, or the down ray sees the room beneath it.
	extraRise := maxWalkGradient * step
	const stepDown = .65
	reach := maxStepUp + extraRise + stepDown
	origin := rl.Vector3Add(pos, rl.NewVector3(0, maxStepUp+extraRise, 0))
	hit := s.level.battleFloor(origin, s.level.hitWithin(origin, down, reach))
	// The lip of EightArenas’ chutes is almost vertical. A
	// short step samples its side, a longer step sees empty air. Both
	// leave the edge and must start falling at the same position.
	if !hit.Hit || hit.Distance >= reach || s.level.name == "EightArenas" && hit.Point.Y < s.pos.Y-.0001 && abs32(hit.Normal.Y) < .1 {
		s.pos = pos
		s.jumping, s.verticalSpeed = true, 0
		s.ledgeGrace = .08
	} else if walkableContact(hit, s.pos.Y) {
		if hit.Point.Y > s.pos.Y+maxStepUp {
			// Verify the top actually crossed the step-height ray. A
			// vertical ledge of the same final height must remain solid.
			from := rl.Vector3Add(s.pos, rl.NewVector3(0, maxStepUp, 0))
			edge := s.level.hitWithin(from, dir, step)
			if !edge.Hit || edge.Normal.Y < .55 || rl.Vector3DotProduct(dir, edge.Normal) >= 0 {
				return
			}
		}
		if s.level.lowBridge(hit.Point) || s.level.bridgeUnderside(hit) {
			return
		}
		s.pos = hit.Point
	}
}

// Classify the support reachable from the feet, including during a jump.
// A stone threshold above the ridge takes precedence, and a tunnel roof
// above the probe isn't a floor the player can step onto.
func (g *geometry) cliffGround(pos rl.Vector3, rise float32) rl.RayCollision {
	origin := rl.Vector3Add(pos, rl.Vector3{Y: rise})
	limit, order := origin.Y-g.cliffSurfaces.box.Min.Y, 0
	var cliff rl.RayCollision
	g.cliffSurfaces.trace(rl.NewRay(origin, down), &limit, &order, &cliff)
	if cliff.Hit {
		if ground := g.hitWithin(origin, down, cliff.Distance+.001); ground.Hit && ground.Distance < cliff.Distance-.001 {
			return rl.RayCollision{}
		}
	}
	return cliff
}

func walkableContact(hit rl.RayCollision, previousY float32) bool {
	normalY := abs32(hit.Normal.Y)
	// StageG's final ramp drops 18 m over 11 m horizontally. Keep
	// contact when descending it without turning steep walls into stairs.
	return normalY >= .55 || normalY >= .5 && hit.Point.Y < previousY
}

// Keep the usual short platform jumps on the deck. In the shaft the
// reduced acceleration lets a player steer onto either higher floor.
func (g *geometry) accelerationAt(pos rl.Vector3) float32 {
	if g != nil && g.name == "Gravity" && pos.Y < -.02 {
		if field := g.sites.Gravity; field != nil {
			p := rl.Vector3Subtract(pos, worldPoint(field.Center))
			if abs32(p.X)*2 <= field.Size[0] && abs32(p.Y)*2 <= field.Size[1] && abs32(p.Z)*2 <= field.Size[2] {
				return gravity * field.Scale
			}
		}
	}
	return gravity
}

func (s *scene) jumpLaunchSpeed() float32 {
	if rise := s.mineExitRise(); rise > 0 {
		// Keep a normal jump's headroom and steering time above the rim.
		return float32(math.Sqrt(float64(jumpSpeed*jumpSpeed + 2*gravity*rise)))
	}
	// Gravity's paired platforms rise 2.5 m per tier. A normal jump
	// peaks at 2.40 m, below the lip even with a running approach.
	if s.level != nil && s.level.name == "Gravity" {
		return 10.5
	}
	return jumpSpeed
}

// Vertical motion is local to the walkable scene. A landing uses the same
// terrain and solid props as walking, including the tops of Cage's platforms.
func (s *scene) jumpStep(dt float32, pressed bool) rl.Vector3 {
	slide, contact := s.cornerSlide, s.timeOnBody
	s.cornerSlide, s.timeOnBody = rl.Vector3{}, 0
	dt = min(dt, .05)
	if pressed {
		s.jumpBuffer = .12
	}
	if s.jumpBuffer > 0 && (!s.jumping || s.ledgeGrace > 0) && !s.level.lowBridge(s.pos) {
		// A cut from the ground or the previous jump cannot carry its
		// contact window or recovery into a new jump.
		d := &s.level.duel
		if d.playerAttack == jumpStrike || isCombo(d.playerAttack) && s.groundedSwing() {
			d.resetChain()
			d.playerAttack, d.playerWait, d.impactAt = standing, 0, 0
			d.blade, d.strike = nil, combatSample{}
		}
		if a := s.activeActor(); a != nil && a.motion != nil {
			m := a.motion
			if m.state == jumpStrike || m.state == airborne {
				// This is a real takeoff, not the airborne recovery of
				// Swing_Jumping on a long fall. Restart the jump clip.
				m.selectMovement(airborne)
				m.time = 0
				m.play.BlendFromCurrentPose(.08)
			}
		}
		s.jumpBuffer, s.ledgeGrace = 0, 0
		s.jumping, s.verticalSpeed = true, s.jumpLaunchSpeed()
		s.playerCue("jump_voice")
	}
	s.jumpBuffer = max(0, s.jumpBuffer-dt)
	s.ledgeGrace = max(0, s.ledgeGrace-dt)
	if !s.jumping {
		return rl.Vector3{}
	}
	acceleration := s.level.accelerationAt(s.pos)
	dy := s.verticalSpeed*dt - .5*acceleration*dt*dt
	s.verticalSpeed -= acceleration * dt
	for i := range s.level.crystals {
		if travel := s.level.crystals[i].verticalTravel(s.heroBody(), dy); travel != dy {
			if dy < 0 {
				s.land(rl.Vector3Add(s.pos, rl.Vector3{Y: travel}))
				return rl.Vector3{}
			}
			s.verticalSpeed, dy = 0, travel
		}
	}
	bodyTime, normal, obstacle := s.sweepCreatures(rl.Vector3Scale(up, dy))
	dy *= bodyTime
	if dy > 0 {
		head := rl.Vector3Add(s.pos, rl.NewVector3(0, jumpHeadroom, 0))
		if ceiling := s.level.hit(head, up); ceiling.Hit && ceiling.Distance <= dy {
			s.verticalSpeed = 0
			dy = max(0, ceiling.Distance-.01)
		}
	} else {
		origin := rl.Vector3Add(s.pos, rl.NewVector3(0, .05, 0))
		floor := s.level.battleFloor(origin, s.level.hit(origin, down))
		if floor.Hit && floor.Distance <= .05-dy {
			s.land(floor.Point)
			return rl.Vector3{}
		}
	}
	s.pos.Y += dy
	if bodyTime < 1 {
		s.verticalSpeed = 0
		if normal.Y > 0 {
			// Battle crowds can pin a fighter between opponents. Campaign
			// guides depend on the original timing of creature collisions.
			if m := s.level.waves; m != nil && m.battle != nil {
				s.timeOnBody = contact + dt
			}
			return s.slideOffBody(obstacle, slide, dt*travelSpeed)
		}
	}
	if s.pos.Y < s.level.bounds.Min.Y-2 {
		s.spawn()
	}
	return rl.Vector3{}
}

func (s *scene) land(at rl.Vector3) {
	s.pos = at
	s.jumping, s.verticalSpeed = false, 0
	if s.effects != nil {
		s.effects.playAt(footCues[s.level.footing(at)].land, at)
	}
}

func (s *scene) updateCamera(readMouseDelta bool) rl.Camera3D {
	// Loading a world or resuming a suspended window can span seconds.
	// Those frames have no player input and must not consume the round.
	dt := min(rl.GetFrameTime(), .2)
	if trial := s.checkingPad(); trial != nil {
		s.updatePadTrial(trial, dt)
		s.followCamera(dt)
		return s.viewCamera()
	}
	var pad padMotion
	split := s.splitRound()
	if split != nil {
		dt = min(dt, .05)
		pad = s.localInputs()
	} else if s.onFloor && s.mouseLook {
		pad = gamepadMotion()
	}
	jumpPressed := pad.jumpPressed || rl.IsKeyPressed(rl.KeySpace) || split == nil && rl.IsKeyPressed(rl.KeyJ)
	if jumpPressed && s.mouseLook && !s.lab && s.tapJump(rl.GetTime()) {
		jumpPressed = false
	}
	if flight := s.noclip; flight != nil {
		var mouse rl.Vector2
		if readMouseDelta && s.mouseLook {
			mouse = activeInput.mouse(rl.GetMouseDelta())
		}
		step := min(dt, .05)
		flight.yaw -= float64(mouse.X)*.008 + float64(pad.look.X*step)*2.6
		flight.pitch = max(-1.54, min(1.54, flight.pitch+float64(mouse.Y)*.007+float64(pad.look.Y*step)*1.8))
		input := movementInput()
		if input == (rl.Vector3{}) {
			input = pad.walk
		}
		if rl.IsKeyDown(rl.KeySpace) || rl.IsKeyDown(rl.KeyJ) || pad.jumpHeld {
			input.Y++
		}
		if rl.IsKeyDown(rl.KeyLeftControl) || pad.guardHeld {
			input.Y--
		}
		speed := float32(travelSpeed)
		if rl.IsKeyDown(rl.KeyLeftShift) {
			speed *= 3
		}
		s.fly(input, speed*min(dt, .2))
		return s.viewCamera()
	}
	keys := movementInput()
	var demo *attackPractice
	if s.onFloor && !s.lab && s.level.duel.practice != nil {
		p := s.level.duel.practice
		manual := pad.walk != (rl.Vector3{}) || jumpPressed || pad.guardHeld || pad.primary.pressed || pad.secondary.pressed || pad.roll(s.level)
		manual = manual || s.mouseLook && (keys != (rl.Vector3{}) || s.guardHeld() || rl.IsKeyPressed(rl.KeyB) || rl.IsKeyPressed(rl.KeyX) || rl.IsMouseButtonPressed(rl.MouseButtonLeft) || rl.IsMouseButtonPressed(rl.MouseButtonRight))
		if rl.IsKeyPressed(rl.KeyY) || p.demo && manual {
			if p.demo {
				p.demo = false
				s.level.duel.cancelDraw()
				s.level.cast.charging = noSpell
				readMouseDelta = false
			} else if err := s.startPractice(); err != nil {
				log.Print(err)
			}
		}
		if p = s.level.duel.practice; p.demo {
			demo = p
			dt *= .5
		}
	}
	s.scrollCamera(rl.GetMouseWheelMove())
	if s.shoulderCamera() && rl.IsMouseButtonPressed(rl.MouseButtonMiddle) {
		s.leftShoulder = !s.leftShoulder
	}
	if demo == nil && (s.mouseLook || !s.onFloor && rl.IsMouseButtonDown(rl.MouseButtonRight)) {
		var delta rl.Vector2
		if readMouseDelta {
			delta = activeInput.mouse(rl.GetMouseDelta())
		}
		s.turnView(delta, pad.look, min(dt, .05))
	}
	chaosPressed := s.onFloor && s.level.waves != nil && s.hostPress(rl.KeyC, rl.GamepadButtonRightFaceUp)
	s.stepPlayer(dt, keys, pad, demo, jumpPressed, chaosPressed)
	if s.onFloor {
		s.followCamera(dt)
	}
	return s.viewCamera()
}

// Resolve one frame in the same order for live controls and campaign
// replays. In particular, aim speed depends on the previous pose and
// a shot originates at the animated hand after the character has moved.
func (s *scene) stepPlayer(dt float32, keys rl.Vector3, pad padMotion, demo *attackPractice, jumpPressed, chaosPressed bool) {
	s.bindLocalAudio()
	var padWalking bool
	state := standing
	speed := float32(travelSpeed)
	moved := false
	var travelDelta rl.Vector3
	if s.onFloor && s.level.waves.heldInBattle() {
		if s.level.waves.guest() == nil {
			s.level.waves.update(s, dt, &state, false, false, false)
		}
		return
	}
	if s.onFloor {
		guest := s.level.waves.guest()
		if m := s.level.waves; m != nil && m.tutorial != nil && m.tutorial.zooming() {
			if pad.primary.pressed {
				s.scrollCamera(1)
			}
			if pad.secondary.pressed {
				s.scrollCamera(-1)
			}
			pad.primary, pad.secondary = attackButton{}, attackButton{}
		}
		trial := s.checkingPad() != nil
		if s.level.practiceFloor && !trial {
			if s.hostPress(rl.KeyFive, rl.GamepadButtonRightThumb) {
				s.showHitboxes = !s.showHitboxes
			}
			if rl.IsKeyPressed(rl.KeyFour) {
				s.level.measures.hidden = !s.level.measures.hidden
			}
			if rl.IsKeyPressed(rl.KeyU) {
				s.level.measures.mark = s.pos
				s.level.measures.hidden = false
			}
		}
		s.level.arenaChaosLeft = max(0, s.level.arenaChaosLeft-min(dt, .05))
		fallen := (s.level.duel.challenge || s.level.inStage()) && s.level.duel.playerHP == 0
		swapping := s.activeActor().changingWeapon()
		live := guest == nil && !s.watchingGuide() && !trial
		wasGuarding := s.guarding
		s.guarding = demo == nil && !fallen && !swapping && !s.jumping && s.level.duel.playerWait <= 0 && (pad.guardHeld || live && s.guardHeld())
		padRoll := pad.roll(s.level)
		if demo == nil && !swapping && (padRoll || live && rl.IsKeyPressed(rl.KeyB)) {
			s.startRoll(live && rl.IsKeyDown(rl.KeyS) || padRoll && (pad.walk.Z > .25 || keys.Z > .25))
		}
		locked := swapping || s.level.duel.techniqueLocked() && s.canAttack()
		var input rl.Vector3
		jump := false
		if demo != nil {
			input = demo.walkInput(s)
		}
		if demo == nil && !locked && !fallen {
			input, speed, padWalking = s.travelInput(keys, pad, live && rl.IsKeyDown(rl.KeyLeftShift) || guest != nil && guest.keys.Sprint)
			speed = s.sightTravelSpeed(input, dt, speed)
			jump = jumpPressed
		} else {
			s.padSprinting = false
		}
		before := s.pos
		airborneBefore := s.jumping
		state = s.movePlayer(input, dt, speed, jump)
		if m := s.level.waves; m != nil && m.tutorial != nil {
			m.tutorial.observe(s, before, jump && !airborneBefore && s.jumping && s.verticalSpeed > 0)
		}
		if s.guarding && !wasGuarding {
			s.effects.emit(guardRaiseCue, soundSource{anchor: playerBody})
		}
		travelDelta = rl.Vector3Subtract(s.pos, before)
		moved = s.pos.X != before.X || s.pos.Z != before.Z
		if !moved && state == striding {
			state = standing
		} else if !moved && state >= firstGuardStep {
			state = defending
		}
		if s.actor != nil {
			if m := s.level.waves; m != nil {
				if !swapping && !s.level.duel.recovering() && !s.level.duel.inStandingHit() && !fallen && chaosPressed && m.chaosReady() && s.actor.class != nil {
					if err := s.actor.prepareChaos(s.shader); err != nil {
						log.Print(err)
					} else {
						m.activateChaos()
					}
				}
			}
			var click, secondary bool
			if demo != nil {
				click, secondary = demo.input(s, dt)
			} else if guest != nil {
				click, secondary = s.attackInputFrame(dt, pad, guest.attacks)
			} else if trial {
				click, secondary = s.attackInputFrame(dt, pad, desktopAttacks{})
			} else {
				click, secondary = s.combatInput(dt, pad)
			}
			if guest != nil {
				s.level.waves.resolveCombat(s, dt, &state, click, secondary)
			} else if m := s.level.waves; m != nil {
				m.update(s, dt, &state, click, secondary, live && rl.IsKeyPressed(rl.KeyT) || fallen && chaosPressed)
				if m.heldInBattle() {
					return
				}
			} else if s.lab || trial {
				s.fight(dt, &state, click, secondary)
			} else {
				s.updateEncounter(dt, &state, click, secondary, pad.leftTriggerPressed && !padRoll)
			}
			state = s.combatPose(state)
			if tower := s.level.tower; tower != nil {
				before := s.pos
				tower.update(s, dt)
				if !s.jumping && s.pos != before {
					s.stepOffset = s.level.stairOffset(s.pos)
				}
			}
			if guest == nil {
				s.level.collectItems(s.pos, s.effects)
			}
			if s.level.duel.recovering() {
				state = s.level.duel.playerAttack
			}
			if (s.level.duel.challenge || s.level.inStage()) && s.level.duel.playerHP == 0 {
				state = defeated
			}
		}
	} else {
		s.padSprinting = false
	}
	actor := s.activeActor()
	if actor != nil && actor.motion != nil {
		rate := float32(1)
		if meleeTimed(state) {
			rate = s.combatClass().meleeRate()
		}
		m := actor.motion
		previousTime, previousClip := m.time, m.play.Name()
		// The standard ninja uses the equipped weapon's original stride
		// at every stick speed, including the slow end of the range.
		standardNinja := actor == s.actor && actor.class != nil && actor.class.id == "ninja"
		if state == striding && padWalking && !standardNinja {
			state = walking
		}
		s.updatePlayerPose(actor, state, travelDelta, dt, rate)
		plantedSteps := m.state == walking || m.state == drawingStrike || m.aiming && !s.shurikenEquipped()
		if !s.jumping && !m.paused && (moved && m.walkingClip() || plantedSteps) {
			if m.play.Name() != previousClip || m.time < previousTime {
				previousTime = -0.000001 // include a plant on frame zero
			}
			contacts := m.stepContacts
			if !plantedSteps {
				contacts = m.play.FootContacts(previousTime, m.time)
			}
			if contacts[0] {
				s.footfall(actor, s.playerDrawPos(), s.poseFacing(), true)
			}
			if contacts[1] {
				s.footfall(actor, s.playerDrawPos(), s.poseFacing(), false)
			}
		}
		if s.level != nil {
			s.sampleSwingTrail(actor, state, dt)
		}
	}
}

// The draw, release and spell poses must use the same weapon clock in
// live play and when stepping through a demonstration.
func (s *scene) combatPose(state movementState) movementState {
	cast := &s.level.cast
	if s.level.duel.chargeTime >= chargeHoldDelay {
		state = drawingStrike
		if s.shurikenEquipped() {
			state = drawingFireBall
		}
	} else if s.level.duel.bowDrawn || cast.charging == magicBomb {
		state = drawingBow
	} else if cast.charging == fireBall {
		state = drawingFireBall
	} else if !s.guarding && cast.flying != noSpell && cast.age < .6 {
		state = attacking
		if cast.flying == fireBall {
			state = castingFireBall
		}
	} else if !s.guarding && len(cast.bombs) > 0 && cast.bombs[len(cast.bombs)-1].age < .35 && cast.bombWait > 0 {
		state = attacking
	}
	return state
}

func (s *scene) updatePlayerPose(actor *geometry, state movementState, travel rl.Vector3, dt, rate float32) {
	m := actor.motion
	if s.onFloor && s.level != nil && s.level.duel.inStandingHit() && state != defeated {
		state, rate = struckStanding, 1
	}
	if !s.onFloor {
		step := 0
		if rl.IsKeyPressed(rl.KeyLeft) {
			step--
		}
		if rl.IsKeyPressed(rl.KeyRight) {
			step++
		}
		if step != 0 {
			m.play.Next(step)
			m.time = 0
		}
		if rl.IsKeyPressed(rl.KeyP) {
			m.paused = !m.paused
		}
	} else {
		m.paused = false
		if state == standing && m.state == standing && m.stance != "" && m.play.Name() != m.idle {
			if m.play.Select(m.idle) {
				m.time = 0
			}
		}
	}
	m.aiming = false
	m.aimTravel = travel
	m.aimPitch = 0
	if (travel.X != 0 || travel.Z != 0 || state == striding) && dt > 0 {
		// Follow the distance actually covered, including sliding against a
		// wall. Keep the cycle phase when Shift changes midway through a step.
		pace := rl.Vector2Length(rl.NewVector2(travel.X, travel.Z)) / min(dt, .2)
		jog, sprint := s.classSpeed(travelSpeed), s.classSpeed(runSpeed)
		target := max(0, min(1, (pace-jog)/max(.001, sprint-jog)))
		m.sprintBlend += max(-dt/.14, min(dt/.14, target-m.sprintBlend))
		// A sprint gains speed from a longer stride as well as cadence.
		if state == striding {
			rate = pace / (strideClipSpeed * (1 + .23*m.sprintBlend))
		}
	} else {
		m.sprintBlend = 0
	}
	if state == drawingBow && m.stance == "Bow" {
		m.bowTension = s.level.duel.bowHeld / bowDrawTime
	}
	if state == drawingStrike {
		s.facing = float32(s.yaw) * rl.Rad2deg
	} else if actor != s.actor && state == drawingFireBall {
		m.aiming, m.aimPitch = true, s.pitch
		s.facing = float32(s.yaw) * rl.Rad2deg
	} else if !s.jumping && s.usingSight() {
		switch state {
		case drawingBow, drawingFireBall, attacking, castingFireBall, runningThrow:
			m.aiming = true
			if !s.shurikenEquipped() {
				m.aimPitch = s.pitch
				s.facing = float32(s.yaw) * rl.Rad2deg
			}
		}
	}
	facing := m.turnTo(state.rollFacing(s.facing), dt, s.pos)
	pos := s.playerDrawPos()
	if state == struckStanding || state.isRecovery() && s.level != nil && s.level.duel.recovering() {
		// Draw the exact pose used by the combat clock (including the
		// ninja's reappearance on the single explosion frame).
		m.selectMovement(state)
		m.time = max(0, m.play.LastFrameTime()-float64(s.level.duel.playerWait*rate))
		m.sampleActor(actor.model, dt, pos, facing)
	} else {
		m.update(actor.model, dt, rate, state, pos, facing)
	}
	if !m.paused {
		actor.sampleWeapon(dt, pos, facing)
	}
}

// Follow horizontal input immediately. A critically damped vertical spring
// absorbs individual risers in either direction without bobbing on level ground.
func (s *scene) followCamera(dt float32) {
	dt = min(dt, .2)
	subject := s.cameraSubject()
	pivot := rl.Vector3Add(subject.playerDrawPos(), up)
	desired := s.radius
	shoulder := s.shoulderCamera()
	liftRate := float32(14)
	if shoulder {
		if !subject.jumping || !s.cameraFollowing || s.framing.distance == 0 {
			s.cameraFloorY = subject.pos.Y
		}
		s.updateShoulderFraming(dt)
		pivot.Y += s.framing.height - 1
		if subject.jumping {
			// Leave some of the arc in frame. When zoom or a wall shortens
			// the boom, there is less vertical room for the hero to rise.
			distance := min(s.cameraDistance, s.framing.distance)
			halfView := distance * float32(math.Tan(float64(s.cameraFOV())*math.Pi/360))
			wideViewBlend := max(0, min(1, (halfView-.85)/2.5))
			rise := max(0, subject.pos.Y-s.cameraFloorY)
			pivot.Y -= min(1.85, .77*wideViewBlend*rise)
			liftRate += 48 * (1 - wideViewBlend)
		}
		desired = s.framing.distance
	} else {
		s.framing = shoulderFraming{}
	}
	if s.cameraFollowing {
		offset := s.target.Y - pivot.Y
		slope := s.cameraLiftSpeed + liftRate*offset
		decay := float32(math.Exp(-float64(liftRate) * float64(dt)))
		lag := float32(.65)
		if shoulder {
			lag += 1.9 // also ease up to a higher deck after a jump
		}
		pivot.Y += max(-lag, min(lag, (offset+slope*dt)*decay))
		s.cameraLiftSpeed = (s.cameraLiftSpeed - liftRate*slope*dt) * decay
	} else {
		s.cameraLiftSpeed = 0
	}
	if shoulder {
		shift := s.framing.offset
		if length := rl.Vector3Length(shift); length > .001 {
			dir := rl.Vector3Scale(shift, 1/length)
			if hit := s.level.hitWithin(pivot, dir, length+.18); hit.Hit {
				shift = rl.Vector3Scale(dir, max(0, hit.Distance-.18))
			}
		}
		pivot = rl.Vector3Add(pivot, shift)
	}
	s.target = pivot
	s.placeCamera(subject, desired, dt, shoulder)
}

// Resolve the boom at the current viewing angle. A guide can look in a
// different direction from its player between input ticks.
func (s *scene) placeCamera(subject *scene, desired, dt float32, shoulder bool) {
	pivot := s.target
	boom := s.cameraBoom()
	s.cameraEyeOffset = rl.Vector3{}
	lift := float32(0)
	if shoulder {
		// The smoothed framing pivot can still be below the lid as the
		// player clears a crate. Probe from above the soles toward the
		// SAME desired eye: a clear jump must not move the camera.
		lift = max(0, subject.pos.Y+.32-pivot.Y)
	}
	collisionPivot := rl.Vector3Add(pivot, rl.Vector3{Y: lift})
	originalRay := rl.Vector3Subtract(rl.Vector3Scale(boom, desired), rl.Vector3{Y: lift})
	eyeRay, clearance := s.cameraWallClearance(collisionPivot, originalRay, desired, dt, shoulder)
	if shoulder {
		// The shoulder ray can clear a slope or pillar while the lower
		// half of the character is hidden. Keep both sides in view.
		low := rl.Vector3Add(subject.playerDrawPos(), rl.NewVector3(0, .32, 0))
		if !subject.jumping {
			// A tread may hide a boot without hiding the player. Keep the
			// sight probes above a walkable lip even during stair smoothing.
			low.Y = subject.pos.Y + maxStepUp + .02
		}
		limit := s.level.lowerClearance(low, collisionPivot, eyeRay, desired, clearance)
		if (limit < min(3, clearance) || s.framing.inset > .001) && clearance == desired &&
			lift == 0 && s.framing.aim < .01 && rl.Vector3LengthSqr(s.cameraDeflection) <= .000001 {
			if ray, fits := s.fitShoulder(low, collisionPivot, desired, limit < clearance); fits {
				eyeRay, limit = ray, desired
			}
		}
		clearance = limit
	}
	if !s.cameraFollowing || clearance < s.cameraDistance {
		s.cameraDistance = clearance
	}
	if clearance < desired && clearance <= s.cameraDistance+.02 {
		s.cameraObstructionHold = .12
	} else {
		s.cameraObstructionHold = max(0, s.cameraObstructionHold-dt)
	}
	if s.cameraObstructionHold == 0 {
		// After a stair edge or wall clears, ease out instead of zooming
		// all the way back on the first unobstructed frame.
		s.cameraDistance += (clearance - s.cameraDistance) * float32(-math.Expm1(-6*float64(dt)))
	}
	recovering := s.cameraFollowing && s.cameraActorFade > 0
	s.cameraActorFade = 0
	if shoulder {
		fraction := s.cameraDistance / desired
		s.cameraEyeOffset = rl.Vector3Scale(rl.Vector3Subtract(eyeRay, originalRay), fraction)
		s.cameraEyeOffset.Y += lift * (1 - fraction)
		if clearance < desired || recovering {
			// Only an obstacle may fade the actor, never manual zoom or aim.
			compression := max(0, min(1, (desired-s.cameraDistance)/.4))
			s.cameraActorFade = compression * max(0, min(1, (1.65-s.cameraDistance)/.9))
		}
	}
	s.cameraFollowing = true
}

func (s *scene) cameraBoom() rl.Vector3 {
	if s.shoulderCamera() {
		side := s.framing.side
		if s.framing.distance == 0 {
			side = restingShoulderOffset
			if s.leftShoulder {
				side = -side
			}
		}
		return s.shoulderBoom(side)
	}
	return cameraDirection(s.yaw, s.pitch)
}

func (s *scene) shoulderCamera() bool {
	// Finishing a stage or losing the last HP disables attacks, but the
	// camera still needs its shoulder clearance and close-wall fade.
	return s.mouseLook && s.onFloor && s.level != nil && s.actor != nil
}

func (s *scene) cameraFOV() int {
	if s.fieldOfView == 0 {
		return defaultFieldOfView
	}
	return s.fieldOfView
}

func (s *scene) viewCamera() rl.Camera3D {
	if flight := s.noclip; flight != nil {
		target := rl.Vector3Add(s.pos, up)
		eye := rl.Vector3Add(target, rl.Vector3Scale(cameraDirection(flight.yaw, flight.pitch), 4))
		return rl.NewCamera3D(eye, target, up, float32(s.cameraFOV()), rl.CameraPerspective)
	}
	if s.onFloor && s.level.duel.practice != nil && s.level.duel.practice.demo {
		p := s.level.duel.practice
		target := p.focus(s)
		return rl.NewCamera3D(rl.Vector3Add(target, p.eyeOffset), target, up, 40, rl.CameraPerspective)
	}
	offset := s.cameraBoom()
	distance := s.radius
	if s.onFloor && s.cameraFollowing {
		distance = s.cameraDistance
	}
	target := s.target
	if s.shoulderCamera() {
		origin, _ := s.shotRay()
		target = rl.Vector3Lerp(target, origin, s.framing.aim)
		dir := cameraDirection(s.yaw, s.pitch)
		target = rl.Vector3Subtract(target, rl.Vector3Scale(dir, 10))
		// When the eye slides along a wall, keep the character in the
		// shot. At very short range retain the player's forward view.
		target = rl.Vector3Subtract(target, rl.Vector3Scale(s.cameraDeflection, min(8, 3*distance)*(1-s.framing.aim)))
	}
	eye := rl.Vector3Add(s.target, rl.Vector3Scale(offset, distance))
	if s.onFloor && s.cameraFollowing {
		eye = rl.Vector3Add(eye, s.cameraEyeOffset)
	}
	return rl.NewCamera3D(eye, target, up, float32(s.cameraFOV()), rl.CameraPerspective)
}

func (s *scene) drawWorld(camera rl.Camera3D, shadow bool, dt float32) {
	actor := s.activeActor()
	// A brief flash, ice column or weapon trail should not cover the
	// victory pose indefinitely. Pausing and rewinding keep every effect.
	portrait := s.showingGuideVictory()
	var cast *mageCast
	if s.level != nil {
		if !portrait {
			cast = &s.level.cast
		}
		s.level.scenerySeconds += float64(dt)
		s.level.poseCrystals()
	}
	pos := s.playerDrawPos()
	view := s
	if split := s.splitRound(); split != nil {
		view = s.localView(split.viewer)
	}
	sight := view.actorView(camera)
	aura := s.chaosAuraFor(actor)
	facing := s.poseFacing()
	fx := s.lighting(camera, actor, pos, facing, cast, aura)
	if s.level != nil {
		feet := sight.subject.playerDrawPos()
		s.level.cutaway = s.decorView(camera, feet)
	}
	rl.BeginMode3D(camera)
	if !s.showSector {
		sight.volume = cameraVolume(camera, rl.GetMatrixProjection())
		s.preparePassage(camera)
	}
	if shadow {
		s.lights.receiveActorShadow(true)
	}
	if s.showSector {
		sector := s.sectors[s.sector]
		for _, edge := range sector.Edges {
			a, b := sector.Points[edge[0]], sector.Points[edge[1]]
			rl.DrawLine3D(rl.NewVector3(a[0], a[1], a[2]), rl.NewVector3(b[0], b[1], b[2]), gold)
		}
	} else {
		if s.level != nil {
			if s.level.levelPack != "" && !s.classicLight && s.lights != nil {
				s.level.drawBrushDepth(s.lights.brushDepth)
			}
			// The crowd's cutout silhouettes write opaque depth. Draw them
			// before shading the terrain they hide in a packed arena.
			if m := s.level.waves; m != nil && m.crowd != nil {
				var reliefRange float32
				if s.lights.materialMode == 2 {
					reliefRange = reliefRangeSquared(camera)
				}
				m.crowd.draw(m.enemies, camera, reliefRange)
				// Let nearby opaque meshes occlude expensive terrain pixels too.
				m.draw(dt, s.lights, camera, sight)
			}
			s.level.drawScenery()
			if !s.classicLight && s.lights != nil && s.level.ceiling.glass.MeshCount != 0 {
				drawBM(s.level.ceiling.glass, rl.Vector3{}, up, 0, rl.NewVector3(1, 1, 1), rl.White)
			}
			s.drawSky(camera)
			if s.level.practiceFloor && !s.level.measures.hidden {
				s.drawPracticeGrid()
			}
		}
		if s.level != nil {
			s.level.items.drawVials(s.level.activeItems(), dt, &sight.volume)
			if s.level.waves != nil || s.level.duelRoom {
				for _, w := range s.level.teleports {
					rl.DrawCircle3D(worldPoint(w.Origin), w.Width/2, rl.NewVector3(1, 0, 0), 90, rl.Green)
				}
			}
			if m := s.level.waves; m != nil {
				if m.crowd == nil {
					m.draw(dt, s.lights, camera, sight)
				}
				if m.tutorial != nil && !m.finished {
					m.drawTutorialBeacon(s)
				} else if e, ok := view.locateMarker(); ok && !m.finished {
					rl.DrawCircle3D(worldPoint(e.Position), e.Radius, rl.NewVector3(1, 0, 0), 90, gold)
				}
			} else {
				s.level.duel.draw(s.lights, sight)
			}
			if m := s.level.tower; m != nil && m.phase == towerSearch {
				room := m.data.Rooms[m.room]
				rl.DrawCircle3D(worldPoint(room.Gate), room.Radius, rl.NewVector3(1, 0, 0), 90, gold)
			}
		} else {
			rl.DrawGrid(16, 1)
		}
		if s.actor != nil && (s.level == nil || s.onFloor) {
			if sight.subject == s && s.jumping && s.shoulderCamera() {
				s.drawJumpFootprint()
			}
			if sight.subject != s && s.level.duel.playerHP > 0 && (view != s || s.level.waves != nil && s.level.waves.battle != nil && s.level.waves.battle.series.cpu) {
				tint := partyColor(0)
				if a := s.level.waves.battle; a != nil {
					tint = a.ringColor(0, sight.subject.level.waves.seat)
				}
				s.partnerRing(tint)
			}
			fade := sight.heroFade(s)
			if actor.hidesForStrike() {
				fade = 1
			}
			var weaponPower float32
			if !portrait {
				weaponPower = s.weaponFirePower()
			}
			if fade < 1 && (s.lights != nil || fade < .5) && (sight.subject == s || sight.volume.fighter(pos, actor)) {
				if s.level != nil && s.level.waves != nil && s.level.waves.crowd != nil {
					s.level.waves.crowd.focus.draw(actor, camera.Position, pos, facing)
				}
				s.drawFighter(s, actor, pos, facing, camera, fade, weaponPower, aura)
			}
			if !portrait {
				if s.level != nil {
					s.drawCombatFX(camera, weaponPower)
				}
				s.lights.drawHalo(camera, fx)
			}
		} else if s.onFloor {
			rl.DrawCircle3D(rl.Vector3Add(s.pos, rl.NewVector3(0, .02, 0)), .25, rl.NewVector3(1, 0, 0), 90, gold)
		}
	}
	if !s.showSector && s.level != nil {
		s.level.drawDecorLayers(camera)
		s.level.drawCrystalHalos(camera, s.lights)
		s.level.torches.draw(camera, s.level.scenerySeconds)
		if !portrait {
			s.drawSpell(camera)
			if s.actor != nil {
				s.drawPrayers()
				s.drawCellLights()
			}
		}
		if s.showHitboxes && s.actor != nil && s.onFloor {
			s.drawHitboxes()
		}
	}
	rl.EndMode3D()
	if s.lights != nil && s.lights.passage.target.ID != 0 {
		s.lights.setPassageViewport(0, 0)
	}
	if shadow {
		s.lights.receiveActorShadow(false)
	}
}

func cameraDirection(yaw, pitch float64) rl.Vector3 {
	return rl.NewVector3(float32(math.Sin(yaw)*math.Cos(pitch)), float32(math.Sin(pitch)), float32(math.Cos(yaw)*math.Cos(pitch)))
}

func (g *geometry) hidesForStrike() bool {
	if g.motion == nil || (g.motion.state != guardSpecial && g.motion.state != riseAttack) || g.class == nil || g.class.id != "ninja" {
		return false
	}
	hide, ok := g.motion.play.BonePose("Dummy01_Switch")
	return ok && hide[1][3] > 0
}
