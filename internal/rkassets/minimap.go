package rkassets

import (
	"errors"
	"math"
	"path"
	"strconv"
	"strings"
)

type Minimap struct {
	Texture                string
	UpperLeft, BottomRight [2]float32
}

// The level definition, not the WLD bounding box (which can include sky),
// defines the projection of world X/Z onto the original minimap texture.
func (p *XFS2) ReadMinimap(arena string) (Minimap, error) {
	var m Minimap
	key := strings.ToLower(arena)
	file := "datasetup/leveldata/stage_004.txt"
	if key == "stagei" {
		file = "datasetup/leveldata/stage_001.txt"
	} else if key == "stagea" {
		file = "datasetup/leveldata/stage_002.txt"
	} else if key == "stageb" {
		file = "datasetup/leveldata/stage_003.txt"
	} else if key == "stagec" {
		file = "datasetup/leveldata/stage_005.txt"
	} else if key == "stageg" {
		file = "datasetup/leveldata/stage_008.txt"
	} else if key == "stageh" {
		file = "datasetup/leveldata/stage_009.txt"
	} else if key == "stagee" {
		file = "datasetup/leveldata/stage_031.txt"
	} else if key == "stagef" {
		file = "datasetup/leveldata/stage_021.txt"
	} else if key != "staged" {
		list, err := p.ReadFile("datasetup/leveldata/levellist.txt")
		if err != nil {
			return m, err
		}
		file = ""
		for _, line := range strings.Split(string(list), "\n") {
			n := assetName(strings.TrimSpace(line))
			if strings.HasPrefix(path.Base(n), "battle_") && strings.HasSuffix(n, "_"+key+".txt") {
				file = n
				break
			}
		}
		if file == "" {
			return m, errors.New("arena sin definición de minimapa")
		}
	}
	data, err := p.ReadFile(file)
	if err != nil {
		return m, err
	}
	for _, line := range strings.Split(string(data), "\n") {
		line, _, _ = strings.Cut(line, "//")
		if strings.TrimSpace(line) == "}" {
			break
		}
		field, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), "[] ")
		var point *[2]float32
		switch strings.ToLower(strings.TrimSpace(field)) {
		case "minimap":
			m.Texture = assetName(value)
			continue
		case "minimapcoordul":
			point = &m.UpperLeft
		case "minimapcoordbr":
			point = &m.BottomRight
		default:
			continue
		}
		vals := strings.Split(value, ",")
		if len(vals) != 2 {
			return m, errors.New("coordenadas de minimapa inválidas")
		}
		for i, v := range vals {
			f, err := strconv.ParseFloat(strings.TrimSpace(v), 32)
			if err != nil || math.IsInf(f, 0) || math.IsNaN(f) {
				return m, errors.New("coordenada de minimapa no válida")
			}
			point[i] = float32(f)
		}
	}
	if m.Texture == "" || m.BottomRight[0] == m.UpperLeft[0] || m.BottomRight[1] == m.UpperLeft[1] {
		return m, errors.New("minimapa incompleto")
	}
	return m, nil
}
