package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

func openPack(path string) (*os.File, *rkassets.XFS2, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	info, err := f.Stat()
	if err == nil {
		var pack *rkassets.XFS2
		pack, err = rkassets.OpenXFS2(f, info.Size())
		if err == nil {
			return f, pack, nil
		}
	}
	f.Close()
	return nil, nil, err
}

var arenas = [...]string{"Cage", "Icefield", "Castle", "Tomb", "Draco", "Snake", "Altar", "Covolt", "Lava", "Lava2", "Gravity", "Mammoth", "Underground", "EightArenas", "AnotherTomb"}

func arenaIndex(name string) (int, error) {
	for i, arena := range arenas {
		if strings.EqualFold(name, arena) {
			return i, nil
		}
	}
	return 0, fmt.Errorf("arena desconocida %q: elige %s", name, strings.Join(arenas[:], ", "))
}

func importArena(path, name string, g *geometry, playable bool) error {
	levelFile, levels, err := openPack(path)
	if err != nil {
		return err
	}
	defer levelFile.Close()
	key := strings.ToLower(name)
	data, err := levels.ReadFile("levelssv/" + key + "/" + key + ".wld")
	if err != nil {
		return err
	}
	file, textures, err := openPack(filepath.Join(filepath.Dir(path), "TexturesSV.xfs"))
	if err != nil {
		return err
	}
	defer file.Close()
	modelFile, models, modelErr := openPack(filepath.Join(filepath.Dir(path), "ModelsSV.xfs"))
	if modelErr == nil {
		defer modelFile.Close()
	}
	reader := rkassets.ReadArena
	if strings.HasPrefix(key, "stage") {
		reader = rkassets.ReadStageArena
	}
	arena, err := reader(data, textures, models)
	if err != nil {
		return err
	}
	var floorMeshes []footMaterial
	model, err := uploadSurfaceModel(key, textures, arena.Parts, true, &floorMeshes, models)
	if err != nil {
		return err
	}
	g.name, g.model, g.starts, g.levelPack = name, model, arena.Starts, path
	// The collision tree retains each triangle's original order.
	for i, mesh := range model.GetMeshes() {
		for range mesh.TriangleCount {
			g.floorSounds = append(g.floorSounds, floorMeshes[i])
		}
	}
	g.hallSkylight = key == "icefield"
	g.cliffSurfaces = indexCliffSurfaces(arena.CliffTriangles)
	for _, ref := range arena.TextureNames {
		if arenaMaterials[ref] == arenaSky {
			g.outdoors = true
			g.skySpeed = 1
			break
		}
	}
	g.sites = arena.Battle
	g.rooms = arena.Rooms
	g.teleports = arena.Teleports
	if playable {
		g.minimap, err = loadMinimap(levels, filepath.Dir(path), name)
		if g.minimap.shader.ID != 0 {
			g.minimap.bakeWalls(opaqueArenaTriangles(arena.Parts))
		}
		localTextures.bind(&g.minimap.texture, g.minimap.Texture, false)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Printf("%s sin minimapa: %v", name, err)
		}
	}
	for id, parts := range arena.Doors {
		var steps []footMaterial
		door, err := uploadSurfaceModel(key, textures, parts, true, &steps, models)
		if err != nil {
			return fmt.Errorf("puerta %s: %w", id, err)
		}
		g.doors = append(g.doors, levelDoor{id: id, floorMeshes: steps, model: door, path: arena.BrushMotions[id], casters: opaqueArenaTriangles(parts)})
	}
	if len(arena.ShadeParts) > 0 {
		g.detail, err = uploadArenaParts(key, textures, arena.ShadeParts, false, models)
		if err != nil {
			return err
		}
		g.bindLavaRipple()
	}
	if len(arena.PassableParts) > 0 {
		g.passable, err = uploadArenaParts(key, textures, arena.PassableParts, false, models)
		if err != nil {
			return err
		}
	}
	g.indexBlendedLayers(&g.model)
	g.indexBlendedLayers(&g.passable)
	for i := range g.doors {
		g.indexBlendedLayers(&g.doors[i].model)
	}
	for _, layer := range []rl.Model{model, g.detail, g.passable} {
		for _, m := range layer.GetMaterials() {
			if m.Maps != nil {
				rl.SetTextureWrap(m.GetMap(rl.MapAlbedo).Texture, rl.WrapRepeat)
				rl.SetTextureFilter(m.GetMap(rl.MapAlbedo).Texture, rl.FilterBilinear)
			}
		}
	}
	log.Printf("%s: %d materiales, %d puntos de aparición", name, len(arena.Parts), len(arena.Starts))
	var decor []rkassets.CostumePart
	sites := arena.Torches
	if modelErr != nil {
		log.Printf("%s sin decorado ni objetos recogibles: %v", name, modelErr)
		sites = nil
	} else {
		g.enemyPack = modelFile.Name()
		decor, err = loadDecor(models, textures, arena, g)
		if err != nil {
			log.Printf("%s se cargó sin decorado: %v", name, err)
		}
	}
	if !localTextures.baseOnly && (g.outdoors || g.ceiling.depth.ID == 0) {
		g.sunShadow = bakeArenaSun(g.outdoors, arena.Parts, arena.PassableParts, decor)
	}
	if key == "lava" || key == "lava2" {
		lava, _ := lavaSurfaces(key, arena.Parts, arena.PassableParts, decor)
		g.lavaPool = buildCollisionTree(lava)
	}
	if !localTextures.baseOnly {
		g.lavaLight = bakeLavaLight(key, arena.Parts, arena.PassableParts, decor)
	}
	var ice []iceEmitter
	if key == "mammoth" {
		ice = mammothEmitters(arena.Parts)
		ice = append(ice, mammothPropEmitters(decor)...)
	}
	if err := g.torches.load(models, sites, ice, arena.Parts, arena.PassableParts, decor); err != nil {
		log.Printf("%s: antorchas: %v", name, err)
	}
	if modelErr == nil && playable && len(arena.HealthItems) > 0 {
		g.items.model, err = newHealthVial()
		if err != nil {
			return err
		}
		for _, item := range arena.HealthItems {
			transform := affineMatrix(item.Transform)
			g.items.placements = append(g.items.placements, pickup{id: item.ID, transform: transform})
		}
		log.Printf("%s: %d objetos de salud", name, len(g.items.placements))
	}
	return nil
}

func loadDecor(models, textures *rkassets.XFS2, arena *rkassets.Arena, g *geometry) ([]rkassets.CostumePart, error) {
	props, err := arena.ReadProps(models)
	if err != nil {
		return nil, err
	}
	var extra geometry
	for _, prop := range props.Crystals {
		model, err := uploadArenaParts("", models, prop.Parts, false)
		if err != nil {
			extra.unload()
			return nil, err
		}
		extra.crystals = append(extra.crystals, newTombCrystal(prop, model))
	}
	for _, batch := range []struct {
		parts  []rkassets.CostumePart
		target *rl.Model
	}{
		{props.Visible, &extra.decor}, {props.Solid, &extra.obstacles},
	} {
		if len(batch.parts) == 0 {
			continue
		}
		*batch.target, err = uploadArenaParts(strings.ToLower(g.name), models, batch.parts, false)
		if err == nil && !rl.IsModelValid(*batch.target) {
			err = errors.New("malla de decorado inválida")
		}
		if err != nil {
			extra.unload()
			return nil, err
		}
	}
	g.decor, g.obstacles = extra.decor, extra.obstacles
	g.indexCameraBlockers()
	g.crystals = extra.crystals
	g.poseCrystals()
	for i := range g.crystals {
		g.indexBlendedLayers(&g.crystals[i].model)
	}
	fixtures, panes := placedWindows(props.Visible)
	if !localTextures.baseOnly && len(fixtures.panels) > 0 && len(fixtures.panels) <= panelLimit {
		fixtures.depth = menuTexture(bakePanelDepth(fixtures, rkassets.ArenaPacks{textures, models}, arena.Parts, arena.PassableParts, props.Visible))
		if fixtures.depth.ID != 0 {
			if len(panes) != 0 {
				fixtures.glass, err = uploadArenaParts("", models, panes, false)
				if err != nil {
					rl.UnloadTexture(fixtures.depth)
					return props.Visible, err
				}
			}
			g.ceiling = fixtures
			g.skySpeed = 1
		}
	}
	g.indexBlendedLayers(&g.decor)
	log.Printf("%s: %d objetos de decorado, %d con colisión", g.name, props.Instances, props.SolidInstances)
	return props.Visible, nil
}

func (g *geometry) applyShader(shader rl.Shader) {
	for _, gem := range g.crystals {
		setModelShader(gem.model, shader)
	}
	for _, model := range []rl.Model{g.model, g.passable, g.weapons[0], g.weapons[1], g.arrow, g.projectile, g.decor, g.ceiling.glass, g.items.model, g.duel.model} {
		setModelShader(model, shader)
	}
	for _, door := range g.doors {
		setModelShader(door.model, shader)
	}
}

// Seed depth with opaque brush surfaces and props before evaluating lighting.
// Cutouts, blended layers and the procedural sky need their colour shader
// to decide coverage and cannot serve as solid occluders.
func (g *geometry) drawBrushDepth(material rl.Material) {
	rl.DrawRenderBatchActive()
	rl.ColorMask(false, false, false, false)
	g.drawOpaqueBrushes(material)
	rl.ColorMask(true, true, true, true)
}

func (g *geometry) drawOpaqueBrushes(material rl.Material) {
	for group, model := range [...]rl.Model{g.model, g.passable, g.decor} {
		if group == 2 && g.cutaway.length > 0 {
			// A discarded fragment must not leave an invisible depth occluder.
			continue
		}
		meshes, mats := model.GetMeshes(), model.GetMaterials()
		for i, id := range meshMaterialIDs(model) {
			mat := mats[id]
			if !opaqueBrush(mat) {
				continue
			}
			if mat.Params[1] == 1 {
				rl.DisableBackfaceCulling()
			}
			rl.DrawMesh(meshes[i], material, model.Transform)
			if mat.Params[1] == 1 {
				rl.EnableBackfaceCulling()
			}
		}
	}
}

func opaqueBrush(mat rl.Material) bool {
	kind := -int(mat.Params[3]) % arenaAtlasFlag
	return rkassets.AlphaMode(mat.Params[0]) == rkassets.Opaque && mat.GetMap(rl.MapAlbedo).Color.A >= 3 && kind != arenaSky && kind != arenaWindowBeam
}

// A visible pillar can have a smaller or absent collision brush. Respect
// its silhouette for the lens and labels without modifying combat or feet.
func (g *geometry) indexCameraBlockers() {
	var faces []collisionFace
	meshes, mats := g.decor.GetMeshes(), g.decor.GetMaterials()
	for i, id := range meshMaterialIDs(g.decor) {
		// The mine also draws solid rock with no BM alpha declaration.
		// It occludes the lens but must stay out of the physics tree.
		m := mats[id]
		if opaqueBrush(m) || (rkassets.AlphaMode(m.Params[0]) == rkassets.DefaultAlpha && m.GetMap(rl.MapAlbedo).Color.A >= 128) {
			faces = appendCollisionFaces(faces, meshes[i])
		}
	}
	g.cameraBlockers = buildCollisionTree(faces)
}

// Static scenery can be drawn without ticking an encounter or the player.
func (g *geometry) drawScenery() {
	scale := rl.NewVector3(1, 1, 1)
	drawBMPass(g.model, rl.Vector3{}, up, 0, scale, rl.White, false)
	drawBMPass(g.passable, rl.Vector3{}, up, 0, scale, rl.White, false)
	for _, door := range g.doors {
		drawBMPass(door.model, rl.Vector3{}, up, 0, scale, rl.White, false)
	}
	if g.detail.MeshCount > 0 {
		// The WLD shade layer modulates the underlying diffuse color.
		if g.lavaRipple.ID != 0 {
			rl.SetShaderValue(g.lavaRipple, g.rippleTime, []float32{float32(g.scenerySeconds)}, rl.ShaderUniformFloat)
		}
		rl.SetBlendFactors(rl.DstColor, rl.SrcColor, rl.FuncAdd)
		rl.BeginBlendMode(rl.BlendCustom)
		rl.DisableDepthMask()
		drawBM(g.detail, rl.Vector3{}, up, 0, scale, rl.White)
		rl.EnableDepthMask()
		rl.EndBlendMode()
	}
	if g.decor.MeshCount > 0 {
		g.cutaway.draw(g.decor)
	}
	for _, gem := range g.crystals {
		drawBMPass(gem.model, rl.Vector3{}, up, 0, scale, rl.White, false)
	}
}
