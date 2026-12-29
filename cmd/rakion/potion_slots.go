package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

var potionKeys = [...]int32{rl.KeyOne, rl.KeyTwo, rl.KeyThree, rl.KeyFour, rl.KeyFive, rl.KeySix}

type potionSlots [len(potionKeys)]rkassets.Potion

// Keep the two original hotkeys and leave the HP-sacrificing pack opt-in.
func defaultPotions() potionSlots {
	return potionSlots{rkassets.Life, rkassets.LifePlus, rkassets.Armor, rkassets.ArmorPlus, rkassets.CellPower, rkassets.Fear}
}

func loadPotions(dir string) (potionSlots, error) {
	if dir == "" {
		return defaultPotions(), nil
	}
	data, err := os.ReadFile(filepath.Join(dir, "pociones.json"))
	if errors.Is(err, os.ErrNotExist) {
		return defaultPotions(), nil
	}
	if err != nil {
		return defaultPotions(), err
	}
	var saved []rkassets.Potion
	if err := json.Unmarshal(data, &saved); err != nil || len(saved) != len(potionKeys) {
		return defaultPotions(), errors.New("se requieren seis accesos en pociones.json")
	}
	var slots potionSlots
	for i, k := range saved {
		if !k.Valid() || slots.index(k) >= 0 {
			return defaultPotions(), fmt.Errorf("poción inválida o repetida en el acceso %d", i+1)
		}
		slots[i] = k
	}
	return slots, nil
}

func (slots potionSlots) index(k rkassets.Potion) int {
	for i, kind := range slots {
		if kind == k {
			return i
		}
	}
	return -1
}

func (s *scene) assignPotion(i int, k rkassets.Potion) error {
	if s.anonymousSeat() || i < 0 || i >= len(potionKeys) || !k.Valid() {
		return errors.New("acceso de poción inválido")
	}
	slots := s.potionSlots
	if old := slots.index(k); old >= 0 {
		slots[old] = slots[i]
	}
	slots[i] = k
	data, err := json.Marshal(slots)
	if err != nil {
		return err
	}
	if err := savePreference(s.progressDir, "pociones.json", string(data)); err != nil {
		return err
	}
	s.potionSlots = slots
	return nil
}

func pressedPotionSlot() int {
	for i, key := range potionKeys {
		if rl.IsKeyPressed(key) {
			return i
		}
	}
	return -1
}
