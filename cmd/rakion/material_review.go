package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"rakion/internal/rkassets"
)

type reviewTile struct {
	Path, Result  string
	Materials     string
	Models, Edges int
	Preview       template.URL
}

type atlasUsage struct {
	mask                       *image.Gray
	models                     int
	physical, emissive, opaque bool
}

func scanAtlasUsage(pack *rkassets.XFS2, prefix, onlyRef string) (map[string]*atlasUsage, error) {
	entries := map[string]*atlasUsage{}
	for _, name := range pack.Files(prefix, ".smc") {
		parts, err := pack.ReadCostume(name)
		if errors.Is(err, rkassets.ErrEmptyCostume) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		seen := map[string]bool{}
		for _, part := range parts {
			for _, s := range part.Mesh.Surfaces {
				ref := part.Textures[strings.ToLower(s.Texture)]
				if !strings.HasPrefix(ref, prefix) || s.TriangleCount == 0 || onlyRef != "" && ref != onlyRef {
					continue
				}
				e := entries[ref]
				if e == nil {
					tex, err := pack.TextureImage(ref)
					if err != nil {
						return nil, err
					}
					e = &atlasUsage{mask: image.NewGray(image.Rectangle{Max: reviewSize(tex.Bounds())})}
					entries[ref] = e
				}
				if !seen[ref] {
					e.models++
					seen[ref] = true
				}
				if physicalSurface(s.Visibility) {
					markSurface(e.mask, part.Mesh, s)
					e.physical = true
					e.opaque = e.opaque || s.Visibility.Alpha == rkassets.Opaque
					e.emissive = e.emissive || s.Visibility.FullBright
				}
			}
		}
	}
	return entries, nil
}

func reviewMaterials(dir, class, reportPath string, out io.Writer) error {
	f, pack, err := openPack(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		return err
	}
	defer f.Close()
	prefix := "modelssv/players/" + class + "/"
	names := pack.Files(prefix, ".tex")
	if len(names) == 0 {
		return fmt.Errorf("sin texturas para %q", class)
	}
	entries, err := scanAtlasUsage(pack, prefix, "")
	if err != nil {
		return err
	}
	catalog := map[string]atlasReview{}
	player := slices.ContainsFunc(classes[:], func(c playerClass) bool { return c.id == class })
	var tiles []reviewTile
	for _, ref := range names {
		img, err := pack.TextureImage(ref)
		if err != nil {
			return fmt.Errorf("%s: %w", ref, err)
		}
		a := atlasReview{Size: reviewSize(img.Bounds()), Result: "Sin uso en malla LOD 0"}
		var materials string
		if e := entries[ref]; e != nil {
			a.Models = e.models
			a.Result = "Efecto sin volumen"
			if e.physical {
				if !e.opaque {
					maskCutouts(e.mask, img)
				}
				rigidity := func(u, v float32) float32 { return .55 }
				if player {
					surfaces := playerSurfaces(ref, img, color.RGBA{255, 255, 255, 255}, false)
					if reportPath != "" {
						materials = reviewSubstances(surfaces, e.mask)
					}
					rigidity = func(u, v float32) float32 {
						return surfaces.response(int(u*float32(a.Size.X)), int(v*float32(a.Size.Y)), a.Size).depth
					}
				}
				a.Ridges = findRidges(sampleAtlas(img, a.Size), e.mask, rigidity)
				a.Result = "Relieve de superficie"
				if len(a.Ridges) > 0 {
					a.Result = "Superficie y bordes"
				}
				if e.emissive {
					a.Result += " · emisión original"
				}
				if ref == smithLameAtlas {
					a.Result += " · láminas trazadas"
				}
			}
		}
		catalog[ref] = a
		if reportPath != "" {
			preview, err := reviewThumbnail(img, a)
			if err != nil {
				return err
			}
			tiles = append(tiles, reviewTile{Path: strings.TrimPrefix(ref, prefix), Result: a.Result, Materials: materials, Models: a.Models, Edges: len(a.Ridges), Preview: preview})
		}
	}
	if reportPath != "" {
		var page bytes.Buffer
		err := reviewPage.Execute(&page, struct {
			Class string
			Tiles []reviewTile
		}{class, tiles})
		if err != nil {
			return err
		}
		if err = os.WriteFile(reportPath, page.Bytes(), 0644); err != nil {
			return err
		}
	}
	// A single stable line per atlas makes review diffs manageable.
	var data bytes.Buffer
	data.WriteString("{\n")
	for i, name := range names {
		key, _ := json.Marshal(name)
		record, err := json.Marshal(catalog[name])
		if err != nil {
			return err
		}
		fmt.Fprintf(&data, "  %s: %s", key, record)
		if i+1 < len(names) {
			data.WriteByte(',')
		}
		data.WriteByte('\n')
	}
	data.WriteString("}\n")
	_, err = out.Write(data.Bytes())
	return err
}

// List the interpreted finishes on occupied UVs, excluding padding and
// fully transparent islands. Percentages refer to the atlas, not screen area.
func reviewSubstances(m smithSurfaceMap, mask *image.Gray) string {
	names := [...]string{ironPlate: "metal", goldTrim: "metal dorado", leather: "cuero", woven: "tela", plush: "felpa / pelo", bone: "hueso", antler: "asta", ice: "hielo", beryl: "berilo", frozenShell: "placa Frozen", oceanFinish: "acabado marino", skin: "piel", wood: "madera"}
	var counts [len(names)]int
	total := 0
	for y := 0; y < m.ids.Rect.Dy(); y++ {
		for x := 0; x < m.ids.Rect.Dx(); x++ {
			if mask.GrayAt(x*mask.Rect.Dx()/m.ids.Rect.Dx(), y*mask.Rect.Dy()/m.ids.Rect.Dy()).Y == 0 {
				continue
			}
			counts[m.ids.GrayAt(x, y).Y]++
			total++
		}
	}
	var labels []string
	for i, n := range counts {
		if n > 0 {
			labels = append(labels, fmt.Sprintf("%s %.1f%%", names[i], float64(n)*100/float64(total)))
		}
	}
	return strings.Join(labels, " · ")
}

func reviewThumbnail(img *image.NRGBA, a atlasReview) (template.URL, error) {
	thumb := image.NewRGBA(image.Rectangle{Max: a.Size})
	for y := 0; y < a.Size.Y; y++ {
		for x := 0; x < a.Size.X; x++ {
			thumb.Set(x, y, img.NRGBAAt(img.Rect.Min.X+x*img.Rect.Dx()/a.Size.X, img.Rect.Min.Y+y*img.Rect.Dy()/a.Size.Y))
		}
	}
	for _, r := range a.Ridges {
		for i := -4; i <= 4; i++ {
			thumb.SetRGBA(r[0]+i*r[2], r[1]+i*r[3], color.RGBA{83, 255, 199, 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, thumb, &jpeg.Options{Quality: 86}); err != nil {
		return "", err
	}
	return template.URL("data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(b.Bytes())), nil
}

var reviewPage = template.Must(template.New("review").Parse(`<!doctype html>
<html lang="es"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Materiales · {{.Class}}</title>
<style>*{box-sizing:border-box}body{margin:0 auto;padding:clamp(20px,4vw,64px);max-width:1600px;background:#191a18;color:#eee8db;font:16px Georgia,serif}header{border-top:3px solid #b99565;padding:24px 0;max-width:900px}small,code{font:12px monospace;color:#d2b78c}h1{font-size:clamp(32px,5vw,68px);margin:12px 0;color:#fff6df}p{line-height:1.6}main{display:grid;grid-template-columns:repeat(auto-fit,minmax(225px,1fr));gap:1px;background:#665d4f;border:1px solid #665d4f}article{background:#22241f;padding:15px;display:grid;gap:8px;align-content:start}img{width:100%;height:128px;object-fit:contain;background:#171814}code{overflow-wrap:anywhere}b{font-weight:normal}span{color:#72e2b6}</style>
<header><small>RAKION / ARCHIVO DE MATERIALES · v292</small><h1>{{.Class}}</h1><p>{{len .Tiles}} atlas del paquete local. Las marcas <span>verdes</span> señalan crestas detectadas en zonas que la malla utiliza. El relieve base cubre la superficie física aunque no tenga marcas.{{if eq .Class "blacksmith"}} Las siete láminas trazadas a mano de la coraza 08 se conservan aparte.{{end}}</p></header>
<main>{{range .Tiles}}<article><img loading="lazy" src="{{.Preview}}" alt="Atlas {{.Path}}"><code>{{.Path}}</code><b>{{.Result}}</b>{{if .Materials}}<small>Acabados estimados en UV: {{.Materials}}</small>{{end}}<small>{{.Models}} SMC · {{.Edges}} crestas detectadas</small></article>{{end}}</main></html>`))
