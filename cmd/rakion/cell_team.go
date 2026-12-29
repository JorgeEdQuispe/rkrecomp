package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"rakion/internal/rkassets"
)

func loadCellTeam(dir string) (rkassets.CellTeam, error) {
	team, _, err := loadCellLoadout(dir)
	return team, err
}

func loadCellLoadout(dir string) (rkassets.CellTeam, [3]int, error) {
	defaults := rkassets.DefaultCellTeam()
	base := [3]int{1, 1, 1}
	if dir == "" {
		return defaults, base, nil
	}
	data, err := os.ReadFile(filepath.Join(dir, "criaturas.txt"))
	if errors.Is(err, os.ErrNotExist) {
		return defaults, base, nil
	}
	if err != nil {
		return defaults, base, err
	}
	ids := strings.Fields(string(data))
	levels := base
	if len(ids) == len(defaults) {
		for i, text := range ids {
			if id, raw, ok := strings.Cut(text, "@"); ok {
				n, err := strconv.Atoi(raw)
				if err != nil || n < 1 || n > rkassets.CellLevelCap {
					return defaults, base, errors.New("nivel de criatura inválido")
				}
				ids[i], levels[i] = id, n
			}
		}
		if team := rkassets.CellTeam(ids); team.Valid() {
			return team, levels, nil
		}
	}
	return defaults, base, errors.New("equipo de criaturas inválido. Se usará el inicial")
}

func (s *scene) equipCellLevel(slot int, class string, level int) error {
	team, levels := s.cellTeam, s.cellLevels
	if slot < 0 || slot >= len(team) || s.level == nil || !s.level.canShop() {
		return errors.New("elige una ranura fuera de combate")
	}
	if level < 1 || level > rkassets.CellLevelCap {
		return errors.New("nivel de criatura inválido")
	}
	if other := slices.Index(team[:], class); other >= 0 {
		team[other], levels[other] = team[slot], levels[slot]
	}
	team[slot], levels[slot] = class, level
	if !team.Valid() {
		return errors.New("equipo de criaturas inválido")
	}
	rows := team
	for i := range rows {
		levels[i] = max(1, levels[i])
		if levels[i] > 1 {
			rows[i] += "@" + strconv.Itoa(levels[i])
		}
	}
	if err := savePreference(s.progressDir, "criaturas.txt", strings.Join(rows[:], "\n")); err != nil {
		return err
	}
	s.cellTeam, s.cellLevels = team, levels
	return nil
}

func savePreference(dir, name, value string) error {
	if dir == "" {
		return errors.New("carpeta de progreso no disponible")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, name+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = fmt.Fprintln(f, value)
	if err = errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(dir, name))
}
