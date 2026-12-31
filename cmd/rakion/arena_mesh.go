package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// Keep large static levels off the OBJ text parser. Use a binary vertex
// buffer and one glTF primitive per material. Untextured collision meshes
// are split spatially so a ray need only test nearby triangles.
func uploadArenaParts(world string, pack *rkassets.XFS2, parts []rkassets.CostumePart, solidBrush bool, extra ...*rkassets.XFS2) (rl.Model, error) {
	return uploadSurfaceModel(world, pack, parts, solidBrush, nil, extra...)
}

func uploadSurfaceModel(world string, pack *rkassets.XFS2, parts []rkassets.CostumePart, solidBrush bool, footing *[]footMaterial, extra ...*rkassets.XFS2) (rl.Model, error) {
	packs := append(rkassets.ArenaPacks{pack}, extra...)
	type batch struct {
		texture    string
		x, z       int
		normals    bool
		iceGlow    bool
		visibility rkassets.SurfaceVisibility
		instance   int
	}
	type vertex struct {
		pos [3]float32
		uv  [2]float32
	}
	var batches []batch
	vertices := map[batch][]vertex{}
	normals := map[batch][][3]float32{}
	for index, p := range parts {
		m := p.Mesh
		for _, surface := range m.Surfaces {
			ref := p.Textures[strings.ToLower(surface.Texture)]
			if surface.Texture != "" && (ref == "" || surface.UVMap >= len(m.UVMaps)) {
				return rl.Model{}, fmt.Errorf("material de arena inválido: %s", surface.Texture)
			}
			visibility := surface.Visibility
			if stageCLava(world, ref, visibility) {
				// Draw before the WLD shade pass. Drawing the opaque base in
				// the sorted alpha pass would paint over all of lava_01_fx.
				visibility.Alpha = rkassets.Opaque
			}
			// WLD rooms may have only an inward-facing wall (e.g. Luman's
			// portal rooms seen from the bridge). Its back must also occlude.
			if solidBrush && visibility.Alpha == rkassets.Opaque && visibility.Transparency == 0 && arenaMaterials[ref] < arenaSky {
				visibility.DoubleSided = true
			}
			for _, tri := range m.Triangles[surface.FirstTriangle : surface.FirstTriangle+surface.TriangleCount] {
				key := batch{texture: ref, normals: ref != "" && len(m.Normals) == len(m.Positions), visibility: visibility}
				key.iceGlow = world == "mammoth" && mammothLuminousIce(ref, m, tri)
				if surface.Visibility.Alpha.Blended() {
					key.instance = index + 1
				}
				if ref == "" {
					center := m.Positions[tri[0]]
					key.x = int(math.Floor(float64(center[0]) / 16))
					key.z = int(math.Floor(float64(center[2]) / 16))
				}
				if _, ok := vertices[key]; !ok {
					batches = append(batches, key)
				}
				for _, index := range tri {
					v := vertex{pos: m.Positions[index]}
					if ref != "" {
						v.uv = m.UVMaps[surface.UVMap][index]
					}
					if key.normals {
						normals[key] = append(normals[key], m.Normals[index])
					}
					vertices[key] = append(vertices[key], v)
				}
			}
		}
	}
	if len(batches) == 0 {
		return rl.Model{}, errors.New("arena sin triángulos")
	}
	dir, err := os.MkdirTemp("", "rakion-arena-")
	if err != nil {
		return rl.Model{}, err
	}
	defer os.RemoveAll(dir)
	type object = map[string]any
	var views, accessors, primitives, materials []object
	var data bytes.Buffer
	for _, key := range batches {
		list := vertices[key]
		start := data.Len()
		if err := binary.Write(&data, binary.LittleEndian, list); err != nil {
			return rl.Model{}, err
		}
		view := len(views)
		views = append(views, object{"buffer": 0, "byteOffset": start, "byteLength": data.Len() - start, "byteStride": binary.Size(vertex{})})
		lo, hi := list[0].pos, list[0].pos
		for _, v := range list {
			for j, x := range v.pos {
				lo[j] = min(lo[j], x)
				hi[j] = max(hi[j], x)
			}
		}
		attributes := object{"POSITION": len(accessors)}
		accessors = append(accessors, object{"bufferView": view, "componentType": 5126, "count": len(list), "type": "VEC3", "min": lo, "max": hi})
		primitive := object{"attributes": attributes}
		if key.normals {
			start := data.Len()
			if err := binary.Write(&data, binary.LittleEndian, normals[key]); err != nil {
				return rl.Model{}, err
			}
			attributes["NORMAL"] = len(accessors)
			accessors = append(accessors, object{"bufferView": len(views), "componentType": 5126, "count": len(list), "type": "VEC3"})
			views = append(views, object{"buffer": 0, "byteOffset": start, "byteLength": data.Len() - start})
		}
		if key.texture != "" {
			attributes["TEXCOORD_0"] = len(accessors)
			accessors = append(accessors, object{"bufferView": view, "byteOffset": 12, "componentType": 5126, "count": len(list), "type": "VEC2"})
			primitive["material"] = len(materials)
			materials = append(materials, object{"pbrMetallicRoughness": object{"metallicFactor": 0}})
		}
		primitives = append(primitives, primitive)
	}
	doc := object{"asset": object{"version": "2.0"}, "scene": 0, "scenes": []object{{"nodes": []int{0}}}, "nodes": []object{{"mesh": 0}}, "meshes": []object{{"primitives": primitives}},
		"buffers": []object{{"uri": "mesh.bin", "byteLength": data.Len()}}, "bufferViews": views, "accessors": accessors}
	if len(materials) > 0 {
		doc["materials"] = materials
	}
	meta, err := json.Marshal(doc)
	if err != nil {
		return rl.Model{}, err
	}
	if err = os.WriteFile(filepath.Join(dir, "mesh.bin"), data.Bytes(), 0600); err != nil {
		return rl.Model{}, err
	}
	path := filepath.Join(dir, "map.gltf")
	if err = os.WriteFile(path, meta, 0600); err != nil {
		return rl.Model{}, err
	}
	model := rl.LoadModel(path)
	if int(model.MeshCount) != len(batches) || !rl.IsModelValid(model) {
		unloadTexturedModel(model)
		return rl.Model{}, errors.New("no se pudo cargar la malla de arena")
	}
	mats := model.GetMaterials()
	albedos := map[string]rl.Texture2D{}
	heights := map[string]rl.Texture2D{}
	var lavaTile rl.Texture2D
	for i, id := range meshMaterialIDs(model) {
		b := batches[i]
		if footing != nil {
			*footing = append(*footing, footTexture(b.texture))
		}
		mat := &mats[id]
		setVisibility(mat, b.visibility)
		var relief *reliefBinding
		// Primary WLD faces have normals; the secondary shade pass has none
		// and modulates the framebuffer with its authored texture.
		finish := 0
		if b.normals || strings.HasPrefix(b.texture, "modelssv/objects/") {
			finish = arenaFinish(world, b.texture, b.visibility)
			if b.iceGlow {
				finish = -(-finish | arenaIceGlowFlag)
			}
		} else if b.texture == "texturessv/levels/stagec/lava_01_fx.tex" {
			finish = -arenaLavaRipple
		}
		// Upload decoded pixels directly; PNG encoding a temporary file and
		// decoding it again on the render thread adds no information.
		needsHeight := !localTextures.baseOnly && finish != 0 && (-finish)%arenaAtlasFlag < arenaSky
		albedo := albedos[b.texture]
		if b.texture != "" && (albedo.ID == 0 || needsHeight && heights[b.texture].ID == 0) {
			source := packs.Find(b.texture)
			if source == nil {
				unloadTexturedModel(model)
				return rl.Model{}, fmt.Errorf("textura de arena ausente: %s", b.texture)
			}
			paint, err := source.TextureImage(b.texture)
			if err != nil {
				unloadTexturedModel(model)
				return rl.Model{}, fmt.Errorf("%s: %w", b.texture, err)
			}
			if albedo.ID == 0 {
				albedo = menuTexture(paint)
				if albedo.ID == 0 {
					unloadTexturedModel(model)
					return rl.Model{}, fmt.Errorf("no se pudo cargar %s", b.texture)
				}
				rl.SetTextureWrap(albedo, rl.WrapRepeat)
				albedos[b.texture] = albedo
			}
			if needsHeight {
				heights[b.texture] = arenaHeightTexture(paint)
			}
		}
		if albedo.ID != 0 {
			mat.GetMap(rl.MapAlbedo).Texture = albedo
		}
		if moltenFinish(finish) {
			if lavaTile.ID == 0 {
				lavaTile = lavaReliefTexture()
			}
			mat.GetMap(rl.MapMetalness).Texture = lavaTile
			mat.Params[3] = float32(finish)
		} else if (-finish)%arenaAtlasFlag >= arenaSky {
			mat.Params[3] = float32(finish)
		} else if needsHeight {
			if height := heights[b.texture]; height.ID != 0 {
				mat.Params[3] = float32(finish)
				mat.GetMap(rl.MapMetalness).Texture = height
				relief = &reliefBinding{mat: mat}
			}
		}
		localTextures.bindWithRelief(&mat.GetMap(rl.MapAlbedo).Texture, b.texture, true, relief)
	}
	return model, nil
}
