package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"rakion/internal/rkassets"
)

type savedWardrobe struct {
	Body  string                   `json:"body"`
	Items [rkassets.ArmorSlots]int `json:"items"`
}

func (s *scene) loadWardrobe() error {
	if s.wardrobePack == s.actor.actorPack && s.wardrobe != nil {
		return nil
	}
	f, models, err := openPack(s.actor.actorPack)
	if err != nil {
		return err
	}
	defer f.Close()
	d, data, err := openPack(filepath.Join(filepath.Dir(s.actor.actorPack), "DataSetup.xfs"))
	if err != nil {
		return err
	}
	defer d.Close()
	options, err := data.ReadWardrobe(models)
	if err == nil {
		s.wardrobe, s.wardrobePack = options, s.actor.actorPack
	}
	return err
}

func (s *scene) wearOutfit(name string, style rkassets.ArmorSet, slot int, save bool) error {
	prev, class := s.smc, s.actor.class
	s.smc = name
	err := s.loadStyledScene(s.actor.actorPack, false, "", style, func(body *geometry) error {
		if body.class != class || body.motion == nil {
			return errors.New("traje incompatible con la clase")
		}
		for i, weapon := range s.actor.weapons {
			if weapon.MeshCount != 0 && body.weapons[i].MeshCount == 0 {
				return errors.New("al traje le falta el anclaje del arma")
			}
		}
		body.equip(slot)
		if save {
			record := savedWardrobe{Body: path.Base(path.Dir(name))}
			for i, item := range style {
				record.Items[i] = item.ID
			}
			data, err := json.Marshal(record)
			if err != nil {
				return err
			}
			return savePreference(s.progressDir, "armadura-"+class.id+".json", string(data))
		}
		return nil
	})
	if err != nil {
		s.smc = prev
	}
	return err
}

func (s *scene) restoreOutfit() error {
	if s.actor == nil || s.actor.class == nil || s.progressDir == "" {
		return nil
	}
	name, style, err := s.savedOutfit(s.actor.class)
	if err != nil || name == "" || name == s.smc && style == s.actor.style {
		return err
	}
	return s.wearOutfit(name, style, s.actor.weaponSlot, false)
}

// Resolve the destination before replacing the actor. F3 can then upload
// the dressed character directly instead of loading two skeletons in a row.
func (s *scene) savedOutfit(hero *playerClass) (string, rkassets.ArmorSet, error) {
	var style rkassets.ArmorSet
	if s.progressDir == "" {
		return "", style, nil
	}
	class := hero.id
	var record savedWardrobe
	data, err := os.ReadFile(filepath.Join(s.progressDir, "armadura-"+class+".json"))
	switch {
	case errors.Is(err, os.ErrNotExist):
		data, err = os.ReadFile(filepath.Join(s.progressDir, "traje-"+class+".txt"))
		if errors.Is(err, os.ErrNotExist) {
			return "", style, nil
		}
		if err != nil {
			return "", style, err
		}
		record.Body = strings.TrimSpace(string(data))
	case err != nil:
		return "", style, err
	default:
		if err := json.Unmarshal(data, &record); err != nil {
			return "", style, err
		}
		if err := s.loadWardrobe(); err != nil {
			return "", style, err
		}
		for slot, id := range record.Items {
			if id == 0 {
				continue
			}
			options := s.wardrobe[class][slot]
			i := slices.IndexFunc(options, func(item rkassets.ArmorItem) bool { return item.ID == id })
			if i < 0 {
				return "", style, fmt.Errorf("pieza %d no disponible para %s", id, class)
			}
			style[slot] = options[i]
		}
	}
	body := record.Body
	if ok, _ := path.Match("body_[0-9][0-9]", body); !ok {
		return "", style, errors.New("traje guardado inválido")
	}
	name := path.Join(path.Dir(path.Dir(hero.body())), body, class+".smc")
	if item := style[rkassets.BodyArmor]; item.ID != 0 {
		name = item.Model
	}
	return name, style, nil
}

func (s *scene) equipArmor(slot int, item rkassets.ArmorItem) error {
	style, name, weapon := s.actor.style, s.smc, s.actor.weaponSlot
	style[slot] = item
	if slot == rkassets.BodyArmor {
		name = s.actor.class.body()
		if item.ID != 0 {
			name = item.Model
		}
	}
	if slot >= rkassets.PrimarySkin {
		weapon = slot - rkassets.PrimarySkin
	}
	return s.wearOutfit(name, style, weapon, true)
}

func (s *scene) cycleOutfit(step int) (string, error) {
	if s.actor == nil || s.actor.class == nil || s.level == nil || !s.level.canShop() {
		return "", errors.New("elige un traje en una arena fuera de combate")
	}
	f, pack, err := openPack(s.actor.actorPack)
	if err != nil {
		return "", err
	}
	choices := pack.BodyOutfits(s.actor.class.id)
	f.Close()
	if len(choices) == 0 {
		return "", errors.New("no hay trajes para esta clase en el paquete")
	}
	index := (slices.Index(choices, strings.ToLower(strings.ReplaceAll(s.smc, `\`, "/"))) + step + len(choices)) % len(choices)
	style := s.actor.style
	style[rkassets.BodyArmor] = rkassets.ArmorItem{}
	if err := s.loadWardrobe(); err == nil {
		for _, item := range s.wardrobe[s.actor.class.id][rkassets.BodyArmor] {
			if item.Model == choices[index] {
				style[rkassets.BodyArmor] = item
				break
			}
		}
	}
	body := path.Base(path.Dir(choices[index]))
	if err := s.wearOutfit(choices[index], style, s.actor.weaponSlot, true); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s   |   Traje %d/%d   |   %s", s.actor.class.label, index+1, len(choices), body), nil
}
