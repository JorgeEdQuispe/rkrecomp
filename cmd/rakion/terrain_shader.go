package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// The lighting equations are shared with actors. Compiling out plate
// fractures, animated lava, grilles and other unused paths keeps the
// landscape and creature shaders small enough to shade more pixels in parallel.
const terrainFragment = "#version 330\n#define TERRAIN\n" + surfaceFragment
const solidBrushFragment = "#version 330\n#define TERRAIN\n#define SOLID_BRUSH\n" + surfaceFragment
const creatureFragment = "#version 330\n#define CREATURE\n" + surfaceFragment
const crowdCreature = "#version 330\n#define CREATURE\n#define CROWD_INSTANCES\n"
const crowdCreatureVertex = crowdCreature + actorVertexBody
const crowdCreatureFragment = crowdCreature + surfaceFragment
const solidSkinFragment = crowdCreature + "#define SOLID_BRUSH\n" + surfaceFragment
const roomShader = "#version 330\n#define TERRAIN\n#define SOLID_BRUSH\n#define CEILING_ROOM\n"
const fighterShader = "#version 330\n#define SOLID_BRUSH\n#define OPAQUE_FIGHTER\n"
const crowdFighter = fighterShader + "#define CROWD_INSTANCES\n"
const terrainVertex = "#version 330\n#define TERRAIN\n" + actorVertexBody

type lightingVariant struct {
	grain            rl.RenderTexture2D
	shader           rl.Shader
	scenery          sunUniforms
	state, instances int32
	locations        map[int32]int32
	failed           bool
}

func (l *sceneLights) variants() [7]*lightingVariant {
	return [7]*lightingVariant{&l.terrain, &l.solidBrush, &l.creatures, &l.solidSkins, &l.roomBrush, &l.fighter, &l.fighterDepth}
}

func (p *lightingVariant) close() {
	if p.grain.ID != 0 {
		rl.UnloadRenderTexture(p.grain)
	}
	if p.shader.ID != 0 {
		rl.UnloadShader(p.shader)
	}
	*p = lightingVariant{}
}

func (l *sceneLights) prepareTerrain(g *geometry) {
	if l == nil || g.levelPack == "" {
		return
	}
	if l.fighter.shader.ID == 0 && !l.fighter.failed {
		program := fighterShader
		if l.shader.GetLocation(rl.ShaderLocVertexInstancetransform) >= 0 {
			program = crowdFighter
		}
		l.fighter.load(l, program+actorVertexBody, program+surfaceFragment)
	}
	l.prepareFighterDepth()
	if g.torches.ice || g.lavaLight.atlas.ID != 0 {
		return
	}
	if len(g.ceiling.panels) > 0 {
		l.prepareRoom(g)
		return
	}
	if l.terrain.failed {
		return
	}
	// Scripted spawns can be loaded before the level is installed. Bind
	// those here and use the same selection for later summons and duels.
	if l.creatures.shader.ID == 0 && !l.creatures.failed {
		if l.shader.GetLocation(rl.ShaderLocVertexInstancetransform) >= 0 {
			l.creatures.load(l, crowdCreatureVertex, crowdCreatureFragment)
			if !l.creatures.failed {
				l.solidSkins.load(l, crowdCreatureVertex, solidSkinFragment)
			}
		} else {
			l.creatures.load(l, vertexShader, creatureFragment)
		}
	}
	g.creatureShader = l.creatures.shader
	if m := g.waves; m != nil && g.creatureShader.ID != 0 {
		for _, skin := range m.skins {
			g.setCreatureShader(skin.model, l.shader)
		}
	}
	p := &l.terrain
	if p.shader.ID == 0 {
		p.load(l, terrainVertex, terrainFragment)
		if p.failed {
			return
		}
	}
	// Opaque WLD brushes can reject hidden pixels before computing
	// relief. A decorative pillar may fade when it covers the hero.
	if l.solidBrush.shader.ID == 0 && !l.solidBrush.failed {
		l.solidBrush.load(l, terrainVertex, solidBrushFragment)
	}
	for _, model := range [...]rl.Model{g.model, g.passable, g.decor} {
		mats := model.GetMaterials()
		for i := range mats {
			m := &mats[i]
			if !terrainMaterial(*m) {
				continue
			}
			shading := p
			if l.solidBrush.shader.ID != 0 && opaqueBrush(*m) {
				shading = &l.solidBrush
			}
			shading.assign(m)
		}
	}
}

// A closed room with horizontal glazing has no outdoor shadow volume.
// Mixed rooms and wall slits (Snake) retain the full lighting program.
func (l *sceneLights) prepareRoom(g *geometry) {
	p := &l.roomBrush
	if p.failed || g.outdoors || g.ceiling.depth.ID == 0 || g.sunShadow.grid.W != 0 {
		return
	}
	for _, frame := range g.ceiling.frames {
		if frame.Z != 0 {
			return
		}
	}
	if p.shader.ID == 0 {
		p.load(l, roomShader+actorVertexBody, roomShader+surfaceFragment)
		if p.failed {
			return
		}
	}
	for _, model := range [...]rl.Model{g.model, g.passable, g.decor} {
		mats := model.GetMaterials()
		for i := range mats {
			m := &mats[i]
			if terrainMaterial(*m) && opaqueBrush(*m) {
				p.assign(m)
			}
		}
	}
}

func terrainMaterial(m rl.Material) bool {
	flags := -int(m.Params[3])
	kind := flags % arenaAtlasFlag
	return kind > 0 && kind < arenaSky && kind != arenaSnow && flags&arenaIceGlowFlag == 0 && !rkassets.AlphaMode(m.Params[0]).Blended()
}

func (p *lightingVariant) assign(m *rl.Material) {
	m.Shader = p.shader
	m.Params[2] = float32(p.state + 1)
}

func (l *sceneLights) restoreSurface(m *rl.Material) {
	m.Shader = l.shader
	m.Params[2] = float32(l.surfaceState + 1)
}

// Imported PC outfits may share a crowd with creatures. Retain their
// displacement, fabric, armour and Chaos effects, including in shared poses.
func (g *geometry) setCreatureShader(model rl.Model, fallback rl.Shader) {
	shader := g.creatureShader
	if shader.ID == 0 {
		shader = fallback
	} else {
		for _, mat := range model.GetMaterials() {
			if mat.Params[3] != 0 && mat.Params[3] != fullBrightFinish {
				shader = fallback
				break
			}
		}
	}
	setModelShader(model, shader)
}

func (p *lightingVariant) load(l *sceneLights, vertex, fragment string) {
	sh := rl.LoadShaderFromMemory(vertex, fragment)
	loc := func(name string) int32 { return rl.GetShaderLocation(sh, name) }
	if sh.ID == 0 || sh.ID == rl.GetShaderIdDefault() {
		p.failed = true
		return
	}
	if p == &l.fighter {
		sh.UpdateLocation(rl.ShaderLocMapRoughness, loc("garmentMask"))
	}
	p.shader = sh
	if p == &l.terrain && !p.bakeGrain() {
		p.close()
		p.failed = true
		return
	}
	p.state = loc("surfaceState")
	p.instances = -1
	if vertex == crowdCreatureVertex || vertex == crowdFighter+actorVertexBody {
		p.instances = loc("drawInstances")
		if p.instances < 0 || sh.GetLocation(rl.ShaderLocVertexInstancetransform) < 0 {
			p.close()
			p.failed = true
			return
		}
	}

	p.scenery = findSunUniforms(sh)
	p.locations = make(map[int32]int32)
	// GL links each program independently. Match only values the level and
	// the actor share, never material bindings, instance flags or draw passes.
	for _, name := range []string{
		"modern", "modelNormals", "enhancedMaterials", "arenaReliefMode",
		"eye", "cameraFade", "lamp", "lampColor", "shadowRegion", "receiveShadow", "stageBounce",
		"chaosTint", "auraStrength", "chaosSource", "weaponLights[0]", "crystalLights[0]",
		"healthLightCount", "healthLights[0]", "cloudCover", "iceHall", "skyOrbit",
		"panels[0]", "panelFrames[0]", "panelCount", "panelKey", "fireZones[0]",
		"lavaOrigin", "lavaDims", "cavernIce",
		"torchGrid", "sceneryClock", "eventLight", "accessGrid", "passageScreen", "receiverPixel", "decorSight",
	} {
		src, dst := rl.GetShaderLocation(l.shader, name), loc(name)
		if src >= 0 && dst >= 0 {
			p.locations[src] = dst
		}
	}
	rl.EnableShader(sh.ID)
	for name, unit := range map[string]int32{
		"panelDepth": panelDepthUnit, "lavaAtlas": lavaLightUnit,
		"actorShadow": shadowUnit, "sceneryDepth": sceneryDepthUnit, "doorDepth": doorDepthUnit,
		"grainTile": windowNoiseUnit, "torchField": torchUnit, "accessMap": skyAccessUnit, "receiverCache": receiverUnit, "passageAtlas": passageUnit,
	} {
		rl.SetUniform(loc(name), []int32{unit}, int32(rl.ShaderUniformSampler2d), 1)
	}
	rl.DisableShader()
	// Options may have been set before the first outdoor map was loaded.
	l.scalar(l.arenaLoc, float32(l.arenaMode))
	l.scalar(l.materialLoc, l.activeMaterialMode)
}

func (l *sceneLights) uniform(loc int32, values []float32, kind rl.ShaderUniformDataType) {
	l.uniforms(loc, values, kind, 1)
}

func (l *sceneLights) uniforms(loc int32, values []float32, kind rl.ShaderUniformDataType, count int32) {
	rl.SetShaderValueV(l.shader, loc, values, kind, count)
	for _, p := range l.variants() {
		if dst, ok := p.locations[loc]; ok {
			rl.SetShaderValueV(p.shader, dst, values, kind, count)
		}
	}
}

// Bake with the same floating-point operations and driver as the fallback
// shader. All four corner values fit in a single unfiltered texture fetch.
const grainFragment = `#version 330
out vec4 pixel;
` + grainSeedGLSL + `
void main() {
    vec2 cell=floor(gl_FragCoord.xy), next=mod(cell+1.0,128.0);
    pixel=vec4(grainSeed(cell),grainSeed(vec2(next.x,cell.y)),
               grainSeed(vec2(cell.x,next.y)),grainSeed(next));
}`

func (p *lightingVariant) bakeGrain() bool {
	sh := rl.LoadShaderFromMemory(skyVertex, grainFragment)
	if sh.ID == 0 || sh.ID == rl.GetShaderIdDefault() {
		return false
	}
	defer rl.UnloadShader(sh)
	rl.DrawRenderBatchActive()
	old, w, h := sceneViewport()
	defer func() { rl.EnableFramebuffer(old); rl.Viewport(0, 0, w, h) }()
	p.grain = rl.LoadRenderTexture(128, 128)
	if !rl.IsRenderTextureValid(p.grain) {
		return false
	}
	rl.EnableFramebuffer(p.grain.ID)
	rl.Viewport(0, 0, 128, 128)
	rl.ClearBackground(rl.Blank)
	rl.DisableColorBlend()
	rl.BeginShaderMode(sh)
	rl.DrawRectangle(-1, -1, 2, 2, rl.White)
	rl.EndShaderMode()
	rl.EnableColorBlend()
	return true
}
