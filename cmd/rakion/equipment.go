package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

	"rakion/internal/rkassets"
)

// The account owns purchases. Each campaign class remembers its own ten
// slots. A ring needs a second receipt to occupy a second slot in one build.
type equipment [rkassets.EquipmentSlots]int
type gearEffects struct {
	tiers           [rkassets.ArmorSlots]int
	stats           [rkassets.AttributeCount]float32
	discount, chaos int
}
type armory struct {
	profile heroProfile
	bag     playerInventory
	worn    equipment
	byID    map[int]rkassets.GearItem
	catalog []rkassets.GearItem
	rows    [rkassets.Ring + 1][]rkassets.GearItem
}

func maxCopies(id int) int {
	if id >= 7000 && id < 8000 {
		return rkassets.EquipmentSlots - rkassets.Ring
	}
	return 1
}
func gearFile(id string) string { return "equipo-" + id + ".json" }

func (s *scene) openArmory() (*armory, error) {
	r := profileRead{scene: s}
	return r.armory()
}

func (s *profileRead) armory() (*armory, error) {
	if s.actor == nil || s.actor.class == nil || s.level == nil || s.level.levelPack == "" || s.progressDir == "" {
		return nil, errors.New("elige un héroe con una carpeta de progreso")
	}
	history := s.book()
	profile, err := s.profile(s.classIndex(), history)
	if err != nil {
		return nil, err
	}
	bag, err := readTrades(s.progressDir, history.earnedGold+history.arena.total.Gold)
	if err != nil {
		return nil, err
	}
	f, data, err := openPack(filepath.Join(filepath.Dir(s.level.levelPack), "DataSetup.xfs"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	items, err := data.ReadEquipment()
	if err != nil {
		return nil, err
	}
	a := &armory{catalog: items, profile: profile, bag: bag, byID: make(map[int]rkassets.GearItem)}
	for _, v := range items {
		if !v.Fits(s.actor.class.id, v.Slot) {
			continue
		}
		a.byID[v.ID] = v
		a.rows[v.Slot] = append(a.rows[v.Slot], v)
	}
	for i, rows := range a.rows {
		if len(rows) == 0 {
			return nil, fmt.Errorf("falta equipo para la ranura %d", i+1)
		}
		slices.SortStableFunc(rows, func(x, y rkassets.GearItem) int {
			if x.Level != y.Level {
				return x.Level - y.Level
			}
			return x.Gold - y.Gold
		})
	}
	a.worn, err = readWorn(s.progressDir, s.actor.class.id)
	if err != nil {
		return nil, err
	}
	if err := a.validate(a.worn); err != nil {
		return nil, err
	}
	return a, nil
}

func (a *armory) validate(worn equipment) error {
	used := make(map[int]int)
	for slot, id := range worn {
		if id == 0 {
			continue
		}
		v := a.byID[id]
		if !v.Fits(classes[a.profile.index].id, slot) {
			return fmt.Errorf("equipo incompatible en ranura %d", slot+1)
		}
		if v.Level > a.profile.level() {
			return fmt.Errorf("%s requiere nivel %d", v.Name, v.Level)
		}
		used[id]++
		if used[id] > a.bag.owned[id] {
			return fmt.Errorf("necesitas otra unidad de %s", v.Name)
		}
	}
	return nil
}

func (a *armory) effects(worn equipment) gearEffects {
	var e gearEffects
	for slot, id := range worn {
		if id == 0 {
			continue
		}
		level := a.bag.refined[a.wornCopy(worn, slot)].Level
		if slot < len(e.tiers) {
			e.tiers[slot] = level
		}
		v := refinedGear(a.byID[id], level)
		for i, d := range v.Bonus {
			e.stats[i] += d
		}
		e.discount += v.CPDiscount
		e.chaos += v.ChaosSeconds
	}
	return e
}

func (e gearEffects) apply(base *playerClass) *playerClass {
	if e.stats == [rkassets.AttributeCount]float32{} {
		return base
	}
	c := *base
	p, v := &c.stats, e.stats
	p.basic += v[rkassets.BasicPower]
	p.ranged += v[rkassets.RangedPower]
	p.special += v[rkassets.SpecialPower]
	p.grip += v[rkassets.GripPower]
	p.cellDestruction += v[rkassets.CellDestruction]
	p.health += int(v[rkassets.EnergyPoints])
	p.armor += int(v[rkassets.ArmorPoints])
	p.moveSpeed += v[rkassets.MoveSpeed]
	p.cellCapacity += int(v[rkassets.CellCapacity])
	p.attackSpeed += v[rkassets.AttackSpeed]
	return &c
}

// Prices are resolved by ID at purchase. All classes and both shops use
// the same no-overwrite, sequential receipt ledger in the progress folder.
func (a *armory) buy(s *scene, id int) error {
	v, ok := a.byID[id]
	if !ok || s.classIndex() != a.profile.index || !v.Fits(s.actor.class.id, v.Slot) {
		return errors.New("objeto no disponible para esta clase")
	}
	if a.profile.level() < v.Level {
		return fmt.Errorf("requiere nivel %d", v.Level)
	}
	bag, err := tradeInventory(s.progressDir, inventoryTrade{Gear: id, Gold: v.Gold, Qty: 1})
	if err == nil {
		a.bag = bag
	}
	return err
}

func (a *armory) equip(s *scene, slot, id int) error {
	if slot < 0 || slot >= len(a.worn) || s.classIndex() != a.profile.index {
		return errors.New("ranura no disponible")
	}
	next := a.worn
	next[slot] = id
	if err := a.validate(next); err != nil {
		return err
	}
	guard, err := lockEquipment(s.progressDir)
	if err != nil {
		return err
	}
	defer guard.Close()
	fresh, err := s.openArmory()
	if err != nil {
		return err
	}
	piece := a.wornCopy(next, slot)
	if fresh.worn != a.worn || id != 0 && a.bag.purchases[piece] != fresh.bag.purchases[fresh.wornCopy(next, slot)] {
		return errors.New("el equipo cambió en otra ventana. Vuelve a la armería")
	}
	if err := fresh.validate(next); err != nil {
		return err
	}
	b, err := json.Marshal(next)
	if err != nil {
		return err
	}
	if err := savePreference(s.progressDir, gearFile(s.actor.class.id), string(b)); err != nil {
		return err
	}
	a.worn, a.bag = next, fresh.bag
	return nil
}

// Cosmetic choices remain independent and free. Match by mesh and tint,
// since several stat tiers share the same appearance in the wardrobe.
func (a *armory) applyLook(s *scene) error {
	if err := s.loadWardrobe(); err != nil {
		return err
	}
	name, style := s.smc, s.actor.style
	for slot := range rkassets.ArmorSlots {
		item := a.byID[a.worn[slot]]
		if item.ID == 0 {
			continue
		}
		choices := s.wardrobe[s.actor.class.id][slot]
		i := slices.IndexFunc(choices, func(v rkassets.ArmorItem) bool { return v.Model == item.Model && v.Tint == item.Tint })
		if i < 0 {
			return fmt.Errorf("falta la apariencia de %s", item.Name)
		}
		style[slot] = choices[i]
		if slot == rkassets.BodyArmor {
			name = item.Model
		}
	}
	if name == s.smc && style == s.actor.style {
		return nil
	}
	return s.wearOutfit(name, style, s.actor.weaponSlot, true)
}

func (s *scene) campaignBuild() (*playerClass, gearEffects) {
	r := profileRead{scene: s}
	return r.build()
}

func (s *profileRead) build() (*playerClass, gearEffects) {
	var bonus gearEffects
	if s.actor == nil {
		return nil, bonus
	}
	if s.actor.class != nil && s.progressDir != "" {
		if _, err := os.Stat(filepath.Join(s.progressDir, gearFile(s.actor.class.id))); !errors.Is(err, os.ErrNotExist) {
			a, err := s.armory()
			if err == nil {
				bonus = a.effects(a.worn)
				return bonus.apply(a.profile.trained()), bonus
			}
			log.Printf("Equipo de %s: %v. Se usan los atributos sin equipo.", s.actor.class.label, err)
		}
	}
	return s.trainedHero(), bonus
}

func (e gearEffects) cost(cp int) int {
	if e.discount == 0 || cp <= 0 {
		return cp
	}
	return max(1, (cp*(100-e.discount)+50)/100)
}
func (e gearEffects) reduce(c *rkassets.CellGrowth) {
	for i := range c.Stats {
		v := &c.Stats[i]
		v.SummonCP = e.cost(v.SummonCP)
	}
}
