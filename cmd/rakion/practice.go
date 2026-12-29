package main

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Practice reuses a local duel. Only the input, camera and target recovery
// differ; the weapon still has to reach the Nak to register damage.
type attackPractice struct {
	target           *practiceTarget
	demo             bool
	nextPress        float32
	eyeOffset        rl.Vector3
	hits, lastDamage int
}

const practiceMapName = "Sala de pruebas"

// Last confirmed HP loss, including on a dummy that immediately refills.
type practiceHit struct {
	// Count the individual rays without splitting one damage tick into
	// several combo hits. Only the movement lab requests this breakdown.
	pending, projectiles uint8
	damage               int
	left                 float32
}

func (h *practiceHit) update(damage int, dt float32) bool {
	h.projectiles, h.pending = h.pending, 0
	if damage <= 0 {
		h.left = max(0, h.left-dt)
		return false
	}
	h.damage, h.left = damage, 1
	return true
}

type practiceTarget struct {
	id, smc, stance string
	foe             opponent
}

// Include the campaign aliases as well as the distinct event models in v292.
func practiceTargets() []practiceTarget {
	var targets []practiceTarget
	// The order is also used by the repeatable mixed-population benchmark.
	for _, id := range []string{
		"nak", "bloodnak", "panzer", "assultpanzer", "blazer", "skyblazer", "golem", "irongolem",
		"dragon", "taurus", "crossbow", "longbow", "soulcannon", "blackblazer", "blackcrossbow",
		"blackpanzer", "blacktaurus", "golem-event", "icewind",
	} {
		kind, _ := rkassets.LookupCell(id)
		smc := kind.Model()
		foe, _ := stageOpponent(id)
		if id == "golem-event" {
			foe = opponents[2]
			foe.radius, foe.name = .95, id
			smc = "modelssv/npc/golem/event/golem.smc"
		}
		foe.hp = max(100, foe.hp)
		targets = append(targets, practiceTarget{id, smc, "", foe})
	}
	for _, c := range classes {
		foe := opponent{name: c.label, hp: c.maxHealth(), radius: .32, height: 1.8, character: true}
		targets = append(targets, practiceTarget{c.id, c.body(), c.gear[0].clipPrefix, foe})
		stance := c.gear[0].clipPrefix
		if c.id == "battlebow" {
			stance = "Bow"
		}
		foe.name += " Caos"
		targets = append(targets, practiceTarget{c.id + "-caos", "modelssv/players/" + c.id + "/chaos/" + c.id + ".smc", stance, foe})
	}
	return targets
}

func (s *scene) selectPracticeTarget(id string) (string, bool) {
	lines := []string{"Uso: /blanco nombre"}
	var names []string
	for _, target := range practiceTargets() {
		if id == target.id || id == strings.ToLower(target.foe.name) {
			if s.level == nil || !s.level.practiceFloor {
				return "Abre /practica antes de cambiar el blanco.", false
			}
			if err := s.startPracticeTarget(&target); err != nil {
				return err.Error(), false
			}
			return "Blanco: " + target.foe.name, true
		}
		names = append(names, target.id)
		if len(names) == 5 {
			lines = append(lines, strings.Join(names, ", "))
			names = names[:0]
		}
	}
	if len(names) > 0 {
		lines = append(lines, strings.Join(names, ", "))
	}
	return strings.Join(lines, "\n"), false
}

// Keep the archive path for returning to the arena; the practice floor
// itself is generated locally and has no obstacles, pickups or scripts.
func (s *scene) openPractice(levelPack string) error {
	var err error
	if s.level != nil && s.level.practiceFloor {
		err = s.startPractice()
	} else {
		err = s.preparePractice(levelPack, (*scene).startPractice)
	}
	if err == nil {
		s.showHitboxes = true
		s.level.measures.hidden = false
	}
	return err
}

func (s *scene) preparePractice(levelPack string, setup func(*scene) error) error {
	if s.actor == nil || s.actor.class == nil || s.actor.actorPack == "" || s.level.inStage() {
		return fmt.Errorf("entra en una arena con un héroe v292")
	}
	model := rl.LoadModelFromMesh(rl.GenMeshPlane(practiceWidth, practiceWidth, 1, 1))
	g := &geometry{name: practiceMapName, practiceFloor: true, model: model, levelPack: levelPack, enemyPack: s.actor.actorPack, starts: [][3]float32{{0, 0, 0}}}
	if !rl.IsModelValid(model) {
		g.unload()
		return fmt.Errorf("no se pudo crear el suelo de pruebas")
	}
	tile := model.GetMaterials()[0].GetMap(rl.MapAlbedo)
	if floor := practicePaving(); floor.ID != 0 {
		tile.Texture = floor
	} else {
		tile.Color = rl.NewColor(61, 73, 82, 255)
	}
	// The horizon has no collision geometry. A fixed morning keeps trials
	// comparable until the user explicitly starts the sky with /tiempo.
	g.outdoors, g.skySeconds = true, -51
	if decor, err := practiceCourt(); err == nil {
		g.decor = decor
	}
	g.bounds = rl.GetModelBoundingBox(model)
	g.applyShader(s.shader)
	g.setTextureFilter(s.filter)
	trial := *s
	trial.level, trial.mapName, trial.sectors, trial.showSector = g, g.name, nil, false
	trial.spawn()
	if err := setup(&trial); err != nil {
		g.unload()
		return err
	}
	s.level.unload()
	*s = trial
	return nil
}

func (s *scene) startPractice() error {
	if s.level != nil && s.level.waves != nil && s.level.waves.formation != nil {
		return s.startPracticeTarget(&s.level.waves.formation.target)
	}
	if s.level != nil && s.level.duel.practice != nil {
		return s.startPracticeTarget(s.level.duel.practice.target)
	}
	if s.level != nil {
		return s.startPracticeTarget(s.level.lastTarget)
	}
	return fmt.Errorf("abre primero la sala de práctica")
}

// A replay or a change of formation only needs a fresh simulation. Keep
// the uploaded mesh and skeleton when the same dummy is already present.
// Move ownership out of the formation before it is unloaded.
func (g *geometry) reuseDummy(target *practiceTarget) bool {
	d := &g.duel
	if m := g.waves; m != nil && m.formation != nil && m.formation.target.id == target.id {
		if skin := m.skins[target.id]; skin != nil && d.model.MeshCount == 0 {
			d.model, d.motion = skin.model, skin.motion
			delete(m.skins, target.id)
			return true
		}
	}
	return d.model.MeshCount > 0 && d.practice != nil && d.practice.target != nil && d.practice.target.id == target.id
}

func (s *scene) startPracticeTarget(target *practiceTarget) error {
	if !s.onFloor || s.actor == nil || s.actor.class == nil || s.level == nil || s.level.inStage() || s.level.enemyPack == "" {
		return fmt.Errorf("entra en una arena con un héroe v292")
	}
	if err := s.startTargetEncounter(false, target); err != nil {
		return err
	}
	if s.level.waves != nil && s.level.waves.formation != nil {
		s.level.waves.unload()
		s.level.waves = nil
	}
	d := &s.level.duel
	dir := rl.Vector3Normalize(rl.Vector3Subtract(d.pos, s.pos))
	spot := rl.Vector3Add(s.pos, rl.Vector3Scale(dir, s.heroBody().radius+d.foe().radius+.03))
	if floor := s.level.hit(rl.Vector3Add(spot, up), down); floor.Hit && floor.Distance < 2 && floor.Normal.Y > .55 {
		d.pos = floor.Point
	}
	d.facing = facingDirection(dir) + 180
	s.facing = facingDirection(dir)
	s.yaw = float64(s.facing) * rl.Deg2rad
	s.guarding = false
	s.level.lastTarget = target
	p := &attackPractice{target: target, demo: true, nextPress: .25}
	d.practice = p
	focus := p.focus(s)
	side := rl.Vector3CrossProduct(dir, up)
	best := float32(0)
	for _, angle := range []float32{0, math.Pi, .7, -.7, 2.4, -2.4} {
		offset := rl.Vector3Add(rl.Vector3Scale(rl.Vector3RotateByAxisAngle(side, up, angle), 4.3), rl.Vector3Scale(up, 1.45))
		direction := rl.Vector3Normalize(offset)
		dist := rl.Vector3Length(offset)
		if wall := s.level.hitWithin(focus, direction, dist); wall.Hit {
			dist = max(.2, wall.Distance-.18)
		}
		if dist > best {
			best = dist
			p.eyeOffset = rl.Vector3Scale(direction, dist)
		}
	}
	return nil
}

type practiceFormation struct {
	target practiceTarget
	hits   [6]int
	damage [6]int
}

// A dummy's health refills immediately. In group practice the counters
// follow the original formation, even if a strike moves a particular body.
func (f *practiceFormation) drawScores(width int32, enemies []stageCreature) {
	f.drawScoresAt(width-214, 73, enemies)
}

func (f *practiceFormation) drawScoresAt(x, y int32, enemies []stageCreature) {
	const w int32 = 196
	fieldPlate(x, y, w, 148)
	title := "IMPACTOS  /  DAÑO"
	hudInscription(title, x+(w-textWidth(title, 13))/2, y+8, 13, gold)
	for i, offset := range [...][2]int32{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {0, 1}} {
		cx, cy := x+w/2+offset[0]*60, y+84+offset[1]*38
		color := ink
		if enemies[i].practiceHit.left > 0 {
			color = gold
			rl.DrawRectangle(cx-28, cy-17, 56, 34, rl.Fade(bronze, .34))
		}
		count, damage := fmt.Sprint(f.hits[i]), fmt.Sprint(f.damage[i])
		hudInscription(count, cx-textWidth(count, 16)/2, cy-16, 16, color)
		hudInscription(damage, cx-textWidth(damage, 12)/2, cy+1, 12, hudMetal)
	}
	rl.DrawPoly(rl.NewVector2(float32(x+w/2), float32(y+84)), 3, 9, -90, gold)
}

func (s *scene) togglePracticeFormation() error {
	if m := s.level.waves; m != nil && m.formation != nil {
		if err := s.startPractice(); err != nil {
			return err
		}
		s.level.duel.practice.demo = false
		s.pitch = restingPitch
	} else {
		if err := s.startPracticeGroup(""); err != nil {
			return err
		}
		s.pitch = .83
	}
	return nil
}

// Three abreast in front, one on each flank and one behind. Keep the
// centre at the single-target distance and leave room for larger bodies.
func (s *scene) startPracticeGroup(id string) error {
	if s.level == nil || !s.level.practiceFloor {
		return fmt.Errorf("abre primero la sala con /practica")
	}
	if id == "" {
		id = "nak"
		if m := s.level.waves; m != nil && m.formation != nil {
			id = m.formation.target.id
		} else if p := s.level.duel.practice; p != nil && p.target != nil {
			id = p.target.id
		} else if s.level.lastTarget != nil {
			id = s.level.lastTarget.id
		}
	}
	for _, target := range practiceTargets() {
		if target.id != id {
			continue
		}
		r := target.foe.radius
		near, spacing := s.heroBody().radius+r+.03, 2*r+.03
		row := max(near, spacing)
		margin := float32(math.Hypot(float64(row), float64(spacing))) + r
		b := s.level.bounds
		if s.pos.X < b.Min.X+margin || s.pos.X > b.Max.X-margin || s.pos.Z < b.Min.Z+margin || s.pos.Z > b.Max.Z-margin {
			return fmt.Errorf("acércate al centro de la sala para colocar el grupo")
		}
		if err := s.startPracticeTarget(&target); err != nil {
			return err
		}
		d := &s.level.duel
		side := max(near, float32(math.Sqrt(float64(max(0, spacing*spacing-near*near)))))
		offsets := [...]rl.Vector3{{X: -spacing, Z: -row}, {Z: -near}, {X: spacing, Z: -row}, {X: -side}, {X: side}, {Z: near}}
		// Transfer the duel's loaded model to the shared wave skin. Each
		// creature has independent collision, animation time and contacts.
		skin := &creatureSkin{model: d.model, motion: d.motion, foe: target.foe}
		m := &waveRun{data: &rkassets.WaveStage{}, target: 1, formation: &practiceFormation{target: target}, skins: map[string]*creatureSkin{id: skin}}
		for _, offset := range offsets {
			dir := rl.Vector3RotateByAxisAngle(offset, up, float32(s.yaw))
			e := encounter{stageFoe: &skin.foe, enemyHP: skin.foe.hp, model: skin.model, motion: skin.motion,
				pos: rl.Vector3Add(s.pos, dir), facing: facingDirection(dir) + 180, bodyClip: d.idleClip()}
			m.enemies = append(m.enemies, stageCreature{encounter: e, class: id, clip: e.bodyClip, tint: rl.White, dummy: true})
		}
		*d = encounter{}
		d.startVitals(s.actor.class)
		s.level.waves = m
		return nil
	}
	return fmt.Errorf("blanco desconocido: %s; /blanco lista los nombres", id)
}

func (s *scene) togglePracticeTarget() error {
	d := &s.level.duel
	if !d.active {
		if err := s.startPractice(); err != nil {
			return err
		}
		d.practice.demo = !s.level.manualTarget
		return nil
	}
	if d.practice != nil {
		s.level.manualTarget = !d.practice.demo
	}
	d.practice, d.active, d.challenge = nil, false, false
	d.enemyHP, d.attackWindup = 0, 0
	d.cancelDraw()
	d.resetChain()
	return nil
}

// F3 can be pressed mid-jump or beside a wall. Keep the already placed
// target and its mesh. Loading a new encounter there would require a second
// spawn point and could also move the camera or restart the demonstration.
func (d *encounter) resetPracticeHero() {
	p := d.practice
	*d = encounter{
		active: true, practice: p, model: d.model, motion: d.motion,
		stageFoe: d.stageFoe, pos: d.pos, facing: d.facing,
		enemyHP: d.foe().hp, enemyWait: 2, detourSign: 1,
	}
	p.hits, p.lastDamage, p.nextPress = 0, 0, .25
	if d.motion != nil {
		d.motion.play.Select(d.idleClip())
		d.motion.time = 0
		d.motion.sample(d.model)
	}
}

func (p *attackPractice) focus(s *scene) rl.Vector3 {
	return rl.Vector3Add(rl.Vector3Lerp(s.pos, s.level.duel.pos, .5), rl.Vector3Scale(up, .85))
}

// Walk back into range after a retreat. Never replace the player's world
// position at a combo boundary; even the demonstration uses floor collision.
func (p *attackPractice) approach(s *scene) bool {
	d := &s.level.duel
	return s.basicMeleeReady() && d.playerWait == 0 && d.comboLeft == 0 &&
		floorDistance(s.pos, d.pos) > s.heroBody().radius+d.foe().radius+.06
}

func (p *attackPractice) walkInput(s *scene) rl.Vector3 {
	if !p.approach(s) {
		return rl.Vector3{}
	}
	s.yaw = float64(facingDirection(rl.Vector3Subtract(s.level.duel.pos, s.pos))) * rl.Deg2rad
	return rl.Vector3{Z: -1}
}

func (p *attackPractice) input(s *scene, dt float32) (bool, bool) {
	d := &s.level.duel
	melee := s.basicMeleeReady()
	final := melee && d.playerAttack == s.actor.class.lastBasicSwing()
	aim := rl.Vector3Subtract(d.bodyAim(), rl.Vector3Add(s.pos, up))
	s.facing = facingDirection(aim)
	s.yaw = float64(s.facing) * rl.Deg2rad
	s.pitch = -math.Atan2(float64(aim.Y), math.Hypot(float64(aim.X), float64(aim.Z)))
	if s.activeActor().changingWeapon() || p.approach(s) {
		return false, false
	}
	p.nextPress -= dt
	if final && (d.comboLeft > 0 || d.playerWait > 0 || d.knockedDown) {
		return false, false
	}
	link := melee && isCombo(d.playerAttack) && d.comboBranchAt > 0 && !d.comboQueued
	pressed := p.nextPress <= 0 && (d.playerWait <= 0 || link) && !d.bowDrawn && s.level.cast.charging == noSpell
	if pressed {
		p.nextPress = .34
	}
	if s.activeActor() != s.actor {
		return pressed, false
	}
	if g := s.actor.gear(); g != nil && g.clipPrefix == "Mace" {
		var press, release mageSpell
		if pressed {
			press = magicBomb
		}
		if s.level.cast.held >= .65 {
			release = magicBomb
		}
		s.holdSpell(dt, press, release)
		return false, false
	}
	return s.weaponButtons(pressed, d.bowDrawn && d.bowHeld >= bowDrawTime, false)
}

func (p *attackPractice) hud() {
	mode := "Libre   |   Y: ver demostración"
	if p.demo {
		mode = "Demostración a ½ velocidad   |   Y: tomar el control"
	}
	hudChip("Sala de ataques   /   "+mode+"   ·   Z  Movimientos   ·   9  Repetición", 20, 73, 17, gold)
	name := "Nak"
	if p.target != nil {
		name = p.target.foe.name
	}
	hudChip(fmt.Sprintf("%s   ·   Impactos: %d   ·   Último daño: %d   |   N: quitar blanco   F3: clase   Q: arma", name, p.hits, p.lastDamage), 20, 103, 15, ink)
}
