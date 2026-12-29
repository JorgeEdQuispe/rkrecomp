package main

import (
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type armament struct {
	clipPrefix, label, bone string
	ranged                  bool
}

type playerClass struct {
	id, label string
	gear      [2]armament
	chaosTint [3]float32
	stats     classStats
}

// Base attributes from v292 DataSetup.xfs / players.dat, without equipment.
type classStats struct {
	basic, ranged, special, grip, cellDestruction float32
	health, armor                                 int
	attackSpeed, moveSpeed                        float32
	cellCapacity                                  int
}

var classes = [...]playerClass{
	{"mage", "Mago", [2]armament{{"Wand", "bastón", "Weapon01_ON", true}, {"Mace", "maza", "Weapon02_ON", false}}, [3]float32{.33, 1, .09}, classStats{60, 90, 100, 100, 17, 125, 125, 98, 6.5, 3500}},
	{"swordman", "Espadachín", [2]armament{{"Sword", "espada", "Weapon01_ON", false}, {"Dagger", "daga", "Weapon02_ON", true}}, [3]float32{.14, .29, 1}, classStats{90, 100, 110, 100, 15, 150, 150, 98, 7.5, 2500}},
	{"ninja", "Ninja", [2]armament{{"Katana", "katana", "Weapon01_ON", false}, {"Shuriken", "shuriken", "Weapon02_ON", true}}, [3]float32{1, .09, .06}, classStats{70, 90, 100, 100, 0, 130, 120, 98, ninjaMoveStat, 1600}},
	{"battlebow", "Arquera", [2]armament{{"Dirk", "puñal", "Weapon01_ON", false}, {"Bow", "arco", "L_Weapon", true}}, [3]float32{1, 1, 1}, classStats{60, 80, 120, 100, 4, 130, 130, 98, 7, 2000}},
	{"blacksmith", "Herrero", [2]armament{{"Maul", "martillo", "Weapon01_ON_R", false}, {"Axe", "hacha", "Weapon02_ON", true}}, [3]float32{1, .43, .09}, classStats{80, 120, 125, 120, 18, 180, 180, 98, 7.2, 3000}},
}

func (c playerClass) body() string {
	return fmt.Sprintf("modelssv/players/%s/standard/01_body/body_00/%s.smc", c.id, c.id)
}

func (c playerClass) weaponFile(slot int) string {
	group := []string{"primary", "secondary"}[slot]
	return fmt.Sprintf("modelssv/players/%s/standard/05_item/weapon_%s/%s_00/%s.smc", c.id, group, group, strings.ToLower(c.gear[slot].clipPrefix))
}

func (g *geometry) equip(slot int) {
	g.weaponSlot = slot
	m := g.motion
	m.stance = g.class.gear[slot].clipPrefix
	m.idle = m.stance + "_Stand"
	m.play.Select(m.idle)
	m.time, m.state = 0, standing
	m.aiming, m.aimPitch, m.aimPace = false, 0, 0
	m.sample(g.model)
	if m.standingHeight == 0 {
		// Measure the dressed, standing mesh once. The mage's Head joint
		// is at the base of a tall helmet, well below its visible top.
		m.measureStandingHeight(g.model)
	}
	if weapon := g.weaponMotions[slot]; weapon != nil {
		weapon.sample(g.weapons[slot])
	}
}

func (m *actorMotion) measureStandingHeight(model rl.Model) {
	for _, v := range m.play.Positions {
		point := rl.Vector3Transform(rl.NewVector3(v[0], v[1], v[2]), model.Transform)
		m.standingHeight = max(m.standingHeight, point.Y)
	}
}

func (g *geometry) gear() *armament {
	if g.class == nil || !g.integratedWeapon && g.weapons[g.weaponSlot].MeshCount == 0 {
		return nil
	}
	return &g.class.gear[g.weaponSlot]
}

func (s *scene) nextClass() error {
	old := s.activeActor().motion
	if err := s.selectClass((s.classIndex() + 1) % len(classes)); err != nil {
		return err
	}
	if old == nil || !s.onFloor {
		return nil
	}
	m := s.actor.motion
	// Keep the physical jump and the stride in phase across F3. Attacks
	// belong to the old weapon and must not be resumed on the new body.
	state := old.state
	switch {
	case s.jumping:
		m.selectMovement(airborne)
		elapsed := old.time
		if state != airborne {
			elapsed = max(0, float64((s.jumpLaunchSpeed()-s.verticalSpeed)/gravity))
		}
		m.time = min(m.play.LastFrameTime(), elapsed)
	case state == striding || state == landing || state == defending || state >= firstGuardStep:
		if m.selectMovement(state) {
			m.time = math.Mod(old.time, old.play.Duration()) * m.play.Duration() / old.play.Duration()
		}
	}
	m.sample(s.actor.model)
	return nil
}

func (s *scene) classIndex() int {
	for i := range classes {
		if s.actor.class == &classes[i] {
			return i
		}
	}
	return -1
}

func (s *scene) selectClass(index int) error {
	prev := s.smc
	hero := &classes[index]
	name, style, err := s.savedOutfit(hero)
	if err != nil {
		return err
	}
	if name == "" {
		name = hero.body()
	}
	s.smc = name
	if err := s.loadStyledScene(s.actor.actorPack, false, "", style, func(g *geometry) error {
		if g.class != hero || g.motion == nil {
			return fmt.Errorf("faltan animaciones de %s en %s", hero.label, name)
		}
		return nil
	}); err != nil {
		s.smc = prev
		return err
	}
	if s.level != nil {
		d := &s.level.duel
		if d.practice != nil {
			d.resetPracticeHero()
		} else if d.active {
			unloadTexturedModel(d.model)
			*d = encounter{}
		}
		if s.level.practiceFloor {
			d.startVitals(hero)
			s.level.hitChain = hitChain{}
		}
	}
	return nil
}

func (s *scene) switchWeapon() {
	g := s.actor
	if g == nil || g.class == nil || g.motion == nil || g.changingWeapon() || s.jumping || s.activeActor() != g {
		return
	}
	if s.level != nil && (s.level.duel.playerWait > 0 || !s.canAttack()) {
		return
	}
	slot := 1 - g.weaponSlot
	if g.integratedWeapon || g.weapons[slot].MeshCount != 0 {
		if s.level != nil {
			s.level.cast.charging = noSpell
			s.level.duel.cancelDraw()
			s.level.duel.chargeTime = 0
			s.level.duel.resetChain()
		}
		g.beginWeaponChange(slot)
		s.playerCue(fmt.Sprintf("changeto_weapon%02d", slot+1))
	}
}

func (g *geometry) beginWeaponChange(slot int) {
	g.equip(slot)
	m := g.motion
	if m.play.Select(fmt.Sprintf("ChangeTo_Weapon%02d", slot+1)) {
		m.state = changingWeapon
		m.switchAt = [2]float64{m.play.WeaponSwitchTime("Weapon01_Switch"), m.play.WeaponSwitchTime("Weapon02_Switch")}
		m.sample(g.model)
	}
}

func (g *geometry) changingWeapon() bool {
	return g != nil && g.motion != nil && g.motion.state == changingWeapon
}
