package main

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const exportedFolder = "texturas-exportadas"
const customFolder = "texturas-personalizadas"

// Keep archive directories: e.g. all 22 smith helmets have the same basename.
func texturePNG(ref string) (string, error) {
	ref = strings.ToLower(strings.ReplaceAll(ref, `\`, "/"))
	if !fs.ValidPath(ref) || !strings.HasSuffix(ref, ".tex") || strings.Contains(ref, ":") {
		return "", fmt.Errorf("ruta de textura inválida: %q", ref)
	}
	return filepath.Localize(strings.TrimSuffix(ref, ".tex") + ".png")
}

// Some packs also contain editable source artwork (occasionally next to a
// TEX of the same name). Keep those files byte-for-byte in their own format.
func exportedTextureName(ref string) (string, error) {
	if strings.HasSuffix(ref, ".bmp") || strings.HasSuffix(ref, ".tga") {
		if !fs.ValidPath(ref) || strings.ContainsAny(ref, `:\`) {
			return "", fmt.Errorf("ruta de imagen inválida: %q", ref)
		}
		return filepath.Localize(ref)
	}
	return texturePNG(ref)
}

type replacement struct {
	texture     rl.Texture2D
	arenaHeight rl.Texture2D // shared by opaque brushes that use this replacement
	paint       *image.NRGBA // bounded input for live tracing; shared by uses of this PNG
	users       int
}

type colorBinding struct {
	ref         string
	cacheKey    string
	paint       *rkassets.ArmorPaint
	original    rl.Texture2D
	custom      *replacement
	worldFilter bool
	relief      *reliefBinding
}

// A material owns its map slots; two uses of the same colour atlas can have
// different occupied UVs. Keep their generated layers and lifetimes separate.
type reliefBinding struct {
	surfaces                       smithSurfaceMap
	mat                            *rl.Material
	mask                           *image.Gray
	cutout                         bool
	originalDetail, originalHeight rl.Texture2D
}

func (b *reliefBinding) arena() bool {
	return b != nil && b.mat.Params[3] < 0
}

func (b *reliefBinding) apply(ref string, paint *image.NRGBA) {
	mask := b.mask
	if b.cutout {
		mask = image.NewGray(mask.Bounds())
		copy(mask.Pix, b.mask.Pix)
		maskCutouts(mask, paint)
	}
	detail := menuTexture(smithDetailMap(paint, b.surfaces))
	height := menuTexture(playerCatalog[ref].heightMap(ref, paint, mask, false, b.surfaces))
	if detail.ID == 0 || height.ID == 0 {
		if detail.ID != 0 {
			rl.UnloadTexture(detail)
		}
		if height.ID != 0 {
			rl.UnloadTexture(height)
		}
		log.Printf("No se pudo cargar el relieve personalizado de %s", ref)
		return
	}
	trilinear.apply(&detail, "")
	trilinear.apply(&height, "")
	normal, spec := b.mat.GetMap(rl.MapNormal), b.mat.GetMap(rl.MapMetalness)
	b.originalDetail, b.originalHeight = normal.Texture, spec.Texture
	normal.Texture, spec.Texture = detail, height
}

func (b *reliefBinding) restore() {
	if b.originalHeight.ID == 0 {
		return
	}
	if b.arena() {
		b.mat.GetMap(rl.MapMetalness).Texture = b.originalHeight
		b.originalHeight = rl.Texture2D{}
		return
	}
	normal, height := b.mat.GetMap(rl.MapNormal), b.mat.GetMap(rl.MapMetalness)
	rl.UnloadTexture(normal.Texture)
	rl.UnloadTexture(height.Texture)
	normal.Texture, height.Texture = b.originalDetail, b.originalHeight
	b.originalHeight = rl.Texture2D{}
}

// Material maps are shared by the model and all its draw views. Register
// their albedo slots for their lifetime, exclusively on the GL thread.
type textureLibrary struct {
	baseOnly bool // CSV simulation loads base materials without baking relief or light maps.
	root     string
	enabled  bool
	filter   textureFilter
	slots    map[*rl.Texture2D]*colorBinding
	cache    map[string]*replacement
}

var localTextures textureLibrary

func (l *textureLibrary) bind(slot *rl.Texture2D, ref string, worldFilter bool) {
	l.bindWithRelief(slot, ref, worldFilter, nil)
}

func (l *textureLibrary) bindWithRelief(slot *rl.Texture2D, ref string, worldFilter bool, relief *reliefBinding) {
	l.bindPaint(slot, ref, worldFilter, relief, nil)
}

func (l *textureLibrary) bindPaint(slot *rl.Texture2D, ref string, worldFilter bool, relief *reliefBinding, paint *rkassets.ArmorPaint) {
	if l.root == "" || ref == "" || slot.ID == 0 || slot.ID == rl.GetTextureIdDefault() {
		return
	}
	if l.slots == nil {
		l.slots = make(map[*rl.Texture2D]*colorBinding)
	}
	if l.slots[slot] != nil {
		return
	}
	b := &colorBinding{ref: strings.ToLower(strings.ReplaceAll(ref, `\`, "/")), worldFilter: worldFilter, relief: relief, paint: paint}
	b.cacheKey = b.ref
	if paint != nil {
		b.cacheKey = fmt.Sprintf("%s:%p", b.ref, paint)
	} else if relief.arena() {
		b.cacheKey += ":arena"
	}
	l.slots[slot] = b
	if l.enabled {
		l.apply(slot, b)
	}
}

func (l *textureLibrary) apply(slot *rl.Texture2D, b *colorBinding) {
	if l.cache == nil {
		l.cache = make(map[string]*replacement)
	}
	r, ok := l.cache[b.cacheKey]
	if !ok {
		var err error
		r, err = l.load(b, *slot)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			log.Printf("Textura personalizada %s: %v", b.ref, err)
			r = &replacement{} // Distinguish unreadable PNGs from absent ones.
		}
		l.cache[b.cacheKey] = r
	}
	if r != nil && r.texture.ID != 0 {
		b.original, b.custom = *slot, r
		*slot = r.texture
		r.users++
		if r.arenaHeight.ID != 0 {
			height := b.relief.mat.GetMap(rl.MapMetalness)
			b.relief.originalHeight, height.Texture = height.Texture, r.arenaHeight
		} else if b.relief != nil && r.paint != nil {
			b.relief.apply(b.ref, r.paint)
		}
	}
}

func (l *textureLibrary) readPNG(ref string, original rl.Texture2D) (*image.NRGBA, error) {
	name, err := texturePNG(ref)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(l.root, customFolder, name))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	size, err := png.DecodeConfig(f)
	if err != nil {
		return nil, err
	}
	if size.Width > 8192 || size.Height > 8192 || int64(size.Width)*int64(size.Height) > 32<<20 {
		return nil, errors.New("PNG demasiado grande (máx. 8192 por lado y 32 megapíxeles)")
	}
	if ref == armFireRef && int64(size.Height)*int64(original.Width) != int64(size.Width)*int64(original.Height) {
		return nil, errors.New("la tira de fuego debe conservar todos sus cuadros cuadrados")
	}
	if _, err = f.Seek(0, 0); err != nil {
		return nil, err
	}
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	rgba, ok := img.(*image.NRGBA)
	if !ok {
		rgba = image.NewNRGBA(img.Bounds())
		draw.Draw(rgba, rgba.Rect, img, img.Bounds().Min, draw.Src)
	}
	return rgba, nil
}

func (l *textureLibrary) load(b *colorBinding, original rl.Texture2D) (*replacement, error) {
	var rgba *image.NRGBA
	if b.paint != nil {
		images := map[string]*image.NRGBA{}
		for _, ref := range b.paint.Sources() {
			img, err := l.readPNG(ref, original)
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			if err != nil {
				return nil, err
			}
			images[ref] = img
		}
		if len(images) == 0 {
			return nil, fs.ErrNotExist
		}
		rgba = b.paint.Image(images)
	} else {
		var err error
		rgba, err = l.readPNG(b.ref, original)
		if err != nil {
			return nil, err
		}
	}
	tex := menuTexture(rgba)
	if tex.ID == 0 {
		return nil, errors.New("no se pudo cargar el PNG en la GPU")
	}
	if b.worldFilter {
		rl.SetTextureWrap(tex, rl.WrapRepeat)
		l.filter.apply(&tex, "")
	}
	r := &replacement{texture: tex}
	if b.relief.arena() {
		r.arenaHeight = arenaHeightTexture(rgba)
		if r.arenaHeight.ID == 0 {
			rl.UnloadTexture(tex)
			return nil, errors.New("no se pudo cargar el relieve del escenario")
		}
	} else if review := playerCatalog[b.ref]; review.Models > 0 {
		r.paint = reliefPaint(rgba, review.Size.Mul(2))
	}
	return r, nil
}

func (l *textureLibrary) restore(slot *rl.Texture2D, b *colorBinding) {
	if b.custom == nil {
		return
	}
	*slot = b.original
	if b.relief != nil {
		b.relief.restore()
	}
	r := b.custom
	b.custom = nil
	r.users--
	if r.users == 0 {
		if r.arenaHeight.ID != 0 {
			rl.UnloadTexture(r.arenaHeight)
		}
		rl.UnloadTexture(r.texture)
		delete(l.cache, b.cacheKey)
	}
}

func (l *textureLibrary) unbind(slot *rl.Texture2D) {
	if b := l.slots[slot]; b != nil {
		l.restore(slot, b)
		delete(l.slots, slot)
	}
}

func (l *textureLibrary) refresh(enabled bool) (applied, invalid int) {
	for slot, b := range l.slots {
		if b.custom != nil {
			l.restore(slot, b)
			if b.worldFilter {
				l.filter.apply(slot, aniso8)
			}
		}
	}
	clear(l.cache)
	l.enabled = enabled
	if !enabled {
		return 0, 0
	}
	for slot, b := range l.slots {
		l.apply(slot, b)
	}
	for _, r := range l.cache {
		if r == nil {
			continue
		}
		if r.texture.ID == 0 {
			invalid++
		} else {
			applied++
		}
	}
	return applied, invalid
}

func (l *textureLibrary) visibleRefs() []string {
	unique := map[string]bool{}
	for _, b := range l.slots {
		unique[b.ref] = true
		if b.paint != nil {
			for _, ref := range b.paint.Sources() {
				unique[ref] = true
			}
		}
	}
	refs := make([]string, 0, len(unique))
	for ref := range unique {
		refs = append(refs, ref)
	}
	sort.Strings(refs)
	return refs
}

// Publish complete images and never replace an existing export. The
// exclusive-create fallback also works on removable filesystems without links.
func exportColor(pack *rkassets.XFS2, ref, root string) (bool, error) {
	rel, err := exportedTextureName(ref)
	if err != nil {
		return false, err
	}
	name := filepath.Join(root, exportedFolder, rel)
	if st, err := os.Lstat(name); err == nil {
		if !st.Mode().IsRegular() {
			return false, fmt.Errorf("destino no es un archivo: %s", name)
		}
		return false, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if err = os.MkdirAll(filepath.Dir(name), 0755); err != nil {
		return false, err
	}
	stage, err := os.CreateTemp(filepath.Dir(name), ".exportando-*")
	if err != nil {
		return false, err
	}
	defer os.Remove(stage.Name())
	if err = errors.Join(writeOriginalTexture(stage, pack, ref), stage.Close()); err != nil {
		return false, err
	}
	if err = os.Link(stage.Name(), name); err == nil {
		return true, nil
	} else if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	src, err := os.Open(stage.Name())
	if err != nil {
		return false, err
	}
	defer src.Close()
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_, copyErr := io.Copy(f, src)
	if err = errors.Join(copyErr, f.Close()); err != nil {
		os.Remove(name)
		return false, err
	}
	return true, nil
}

func writeOriginalTexture(out io.Writer, pack *rkassets.XFS2, ref string) error {
	var img *image.NRGBA
	var err error
	switch {
	case !strings.HasSuffix(ref, ".tex"):
		data, err := pack.ReadFile(ref)
		if err != nil {
			return err
		}
		_, err = out.Write(data)
		return err
	case ref == armFireRef:
		data, err := pack.ReadFile(ref)
		if err != nil {
			return err
		}
		strip, _, err := rkassets.ReadRGBAFrameStrip(data)
		if err != nil {
			return err
		}
		img = strip
	default:
		img, err = pack.TextureImage(ref)
		if err != nil {
			return err
		}
	}
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	return encoder.Encode(out, img)
}

type textureExport struct {
	written, existing, failed, missing int
	firstBase                          string
}

func (r textureExport) summary() string {
	msg := fmt.Sprintf("Nuevas: %d   ·   Existentes: %d   ·   Fallidas: %d", r.written, r.existing, r.failed)
	if r.missing > 0 {
		msg += fmt.Sprintf("\nSin imagen base: %d", r.missing)
		if r.firstBase != "" {
			msg += "   ·   " + r.firstBase
		}
	}
	return msg
}

// Without a class or scene snapshot, discover every XFS in the installation.
func exportTextures(dir, root, class string, refs []string) (textureExport, error) {
	var result textureExport
	if dir == "" || root == "" {
		return result, errors.New("carpeta de instalación o de usuario no disponible")
	}
	byPack := map[string][]string{}
	if class == "" && refs == nil {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return result, err
		}
		for _, e := range entries {
			if !e.IsDir() && strings.EqualFold(filepath.Ext(e.Name()), ".xfs") {
				byPack[e.Name()] = nil
			}
		}
		if len(byPack) == 0 {
			return result, errors.New("no se encontraron paquetes XFS")
		}
	} else if class != "" {
		byPack["ModelsSV.xfs"] = nil
	} else {
		for _, ref := range refs {
			switch {
			case strings.HasPrefix(ref, "modelssv/"):
				byPack["ModelsSV.xfs"] = append(byPack["ModelsSV.xfs"], ref)
			case strings.HasPrefix(ref, "texturessv/"):
				byPack["TexturesSV.xfs"] = append(byPack["TexturesSV.xfs"], ref)
			case strings.HasPrefix(ref, "levelssv/"):
				byPack["LevelsSV.xfs"] = append(byPack["LevelsSV.xfs"], ref)
			default:
				return result, fmt.Errorf("paquete desconocido para %s", ref)
			}
		}
	}
	var packErrors error
	names := make([]string, 0, len(byPack))
	for name := range byPack {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		list := byPack[name]
		f, pack, err := openPack(filepath.Join(dir, name))
		if err != nil {
			packErrors = errors.Join(packErrors, fmt.Errorf("%s: %w", name, err))
			continue
		}
		if class != "" {
			list = pack.Files("modelssv/players/"+class+"/", ".tex")
		} else if list == nil {
			list = pack.Files("", ".tex")
			list = append(list, pack.Files("", ".bmp")...)
			list = append(list, pack.Files("", ".tga")...)
		}
		for _, ref := range list {
			done, err := exportColor(pack, ref, root)
			switch {
			case errors.Is(err, rkassets.ErrMissingTextureBase):
				result.missing++
				var base *fs.PathError
				if result.firstBase == "" && errors.As(err, &base) {
					result.firstBase = filepath.Base(strings.ReplaceAll(base.Path, "\\", "/"))
				}
				log.Printf("Omitida %s: %v", ref, err)
			case err != nil:
				result.failed++
				log.Printf("Exportar %s: %v", ref, err)
			case done:
				result.written++
			default:
				result.existing++
			}
		}
		f.Close()
	}
	return result, packErrors
}
