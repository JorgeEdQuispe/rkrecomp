package rkassets

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io/fs"
	"math"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// BodyOutfits returns authored standard bodies, not alternate skeletons,
// weapons or Chaos forms. Some packs skip numbers in the body series.
func (p *XFS2) BodyOutfits(class string) []string {
	pattern := "modelssv/players/" + class + "/standard/01_body/body_[0-9][0-9]/" + class + ".smc"
	var paths []string
	for name := range p.entries {
		if matches, _ := path.Match(pattern, name); matches {
			paths = append(paths, name)
		}
	}
	slices.Sort(paths)
	return paths
}

// The SKEL v6 first LOD stores each bone's absolute bind matrix as three
// rows (including translation), followed by its relative pose and lengths.
type bindMatrix [3][4]float32

// SMC offsets and skeletal poses are rigid: normals rotate with their
// vertices, but do not inherit the translation.
func (m bindMatrix) direction(v [3]float32) (n [3]float32) {
	for i, r := range m {
		n[i] = r[0]*v[0] + r[1]*v[1] + r[2]*v[2]
	}
	return
}

func (m bindMatrix) point(v [3]float32) (p [3]float32) {
	for i, r := range m {
		p[i] = r[0]*v[0] + r[1]*v[1] + r[2]*v[2] + r[3]
	}
	return
}

func (m bindMatrix) child(b bindMatrix) (r bindMatrix) {
	for i := range r {
		for j := range r[i] {
			r[i][j] = m[i][0]*b[0][j] + m[i][1]*b[1][j] + m[i][2]*b[2][j]
		}
		r[i][3] += m[i][3]
	}
	return
}

type bindBone struct {
	name, parent string
	matrix       bindMatrix
}

func bindBones(data []byte) ([]bindBone, error) {
	c := cursor{data: data}
	if string(c.take(4)) != "SKEL" || c.count(6) != 6 || c.count(1024) == 0 {
		return nil, errors.New("se requiere esqueleto SKEL v6")
	}
	c.skipString()
	c.take(4)
	var bones []bindBone
	for range c.count(65536) {
		name := c.text()
		parent := c.text()
		var matrix bindMatrix
		for i := range matrix {
			for j := range matrix[i] {
				matrix[i][j] = c.float32()
			}
		}
		c.take(36)
		if c.err != nil {
			return nil, c.err
		}
		bones = append(bones, bindBone{name, parent, matrix})
	}
	return bones, c.err
}

type CostumePart struct {
	SourceSMC        string // distinguishes a fitted helmet from a face using the same texture
	Mesh             *Mesh
	CrackedArmor     bool // rigid regions of armour fitted to the Chaos smith
	Textures         map[string]string
	TextureOverrides map[string]*image.NRGBA // fitted costume images keyed by source texture path
	ArmorPaint       map[string]*ArmorPaint  // equipment projected into the original Chaos atlas
	rootAttachment   string
	Tint             color.RGBA
	flexSkeleton     []bindBone  // child bind matrices in the assembled model's space
	skirtCenter      *[3]float32 // transplanted Armor_D socket, in the destination bind pose
}

var smcMesh = regexp.MustCompile(`(?im)^\s*MESH\s+TFNM\s+"([^"]+)"`)
var smcSkeleton = regexp.MustCompile(`(?im)^\s*SKELETON\s+TFNM\s+"([^"]+)"`)
var smcAnimSet = regexp.MustCompile(`(?im)^\s*ANIMSET\s+TFNM\s+"([^"]+)"`)
var smcTexture = regexp.MustCompile(`(?im)^\s*"([^"]+)"\s+TFNM\s+"([^"]+\.tex)"`)
var smcAttachment = regexp.MustCompile(`(?im)^\s*PARENTBONE\s+"([^"]+)";\s*#INCLUDE\s+TFNM\s+"([^"]+)"`)
var smcInclude = regexp.MustCompile(`(?im)^\s*#INCLUDE\b`)
var smcOffset = regexp.MustCompile(`(?im)^\s*OFFSET\b`)
var smcPlacement = regexp.MustCompile(`(?i)^\s*OFFSET\s+([^;]+);`)

func (p *XFS2) bonePlacements(name string, smc []byte) (map[string]bindMatrix, error) {
	bones, err := p.costumeBones(name, smc)
	if err != nil {
		return nil, err
	}
	matrices := make(map[string]bindMatrix, len(bones))
	for _, b := range bones {
		matrices[b.name] = b.matrix
	}
	return matrices, nil
}

func (p *XFS2) costumeBones(name string, smc []byte) ([]bindBone, error) {
	ref := smcSkeleton.FindSubmatch(smc)
	if ref == nil {
		return nil, fmt.Errorf("falta el esqueleto en %s", name)
	}
	data, err := p.ReadFile(string(ref[1]))
	if err != nil {
		return nil, err
	}
	return bindBones(data)
}

// SMC placements precede NAME and use XYZ followed by heading, pitch and
// bank in degrees. Apply them in the attachment's own coordinate frame.
func readPlacement(values string) (bindMatrix, error) {
	fields := strings.Split(values, ",")
	if len(fields) != 6 {
		return bindMatrix{}, errors.New("OFFSET SMC requiere seis componentes")
	}
	var v [6]float64
	for i, f := range fields {
		n, err := strconv.ParseFloat(strings.TrimSpace(f), 32)
		if err != nil || math.IsInf(n, 0) || math.IsNaN(n) {
			return bindMatrix{}, errors.New("OFFSET SMC inválido")
		}
		v[i] = n
	}
	h, ch := math.Sincos(v[3] * math.Pi / 180)
	p, cp := math.Sincos(v[4] * math.Pi / 180)
	b, cb := math.Sincos(v[5] * math.Pi / 180)
	return bindMatrix{
		{float32(ch*cb + h*p*b), float32(-ch*b + h*p*cb), float32(h * cp), float32(v[0])},
		{float32(cp * b), float32(cp * cb), float32(-p), float32(v[1])},
		{float32(-h*cb + ch*p*b), float32(h*b + ch*p*cb), float32(ch * cp), float32(v[2])},
	}, nil
}

// ReadCostume assembles static first-LOD geometry in the root's bind space.
// SMCs without a mesh (animation-only attachments) are allowed.
func (p *XFS2) ReadCostume(name string) ([]CostumePart, error) {
	return p.ReadDressedCostume(name, ArmorSet{})
}

func (p *XFS2) ReadDressedCostume(name string, set ArmorSet) ([]CostumePart, error) {
	return p.ReadEquippedCostume(name, set, [2]string{})
}

// Weapon cases are separate SMCs next to the equipped weapon skin. They
// stay attached to the body while the weapon moves in and out of the hand.
func (p *XFS2) ReadEquippedCostume(name string, set ArmorSet, weapons [2]string) ([]CostumePart, error) {
	var parts []CostumePart
	rootDir := path.Dir(assetName(name))
	// The v292 Santa cap has an open underside; unlike the enclosed
	// helmets it relies on the body's Hair.SMC to close the scalp.
	openCap := path.Base(path.Dir(set[Helmet].Model)) == "helmet_18"
	nodes := 0
	active := map[string]bool{}
	var visit func(string, bindMatrix, string, color.RGBA) error
	visit = func(name string, transform bindMatrix, rootAttachment string, tint color.RGBA) error {
		nodes++
		name = assetName(name)
		if nodes > 64 || active[name] {
			return fmt.Errorf("jerarquía SMC excesiva o circular: %s", name)
		}
		active[name] = true
		defer delete(active, name)
		src, err := p.ReadFile(name)
		if err != nil {
			return err
		}
		if len(src) > 1<<20 {
			return errors.New("SMC demasiado grande")
		}
		if prefix := smcPlacement.FindSubmatch(src); prefix != nil {
			offset, err := readPlacement(string(prefix[1]))
			if err != nil {
				return err
			}
			transform = transform.child(offset)
			src = src[len(prefix[0]):]
		}
		textures := map[string]string{}
		for _, match := range smcTexture.FindAllStringSubmatch(string(src), -1) {
			textures[strings.ToLower(match[1])] = assetName(match[2])
		}
		for _, match := range smcMesh.FindAllSubmatch(src, -1) {
			b, err := p.ReadFile(string(match[1]))
			if err != nil {
				return err
			}
			mesh, err := ReadMesh16(b)
			if err != nil {
				return fmt.Errorf("%s: %w", match[1], err)
			}
			// Some standard NPC SMCs omit a BM material (Panzer_LOD).
			// Use an exact matching local TEX only if the pack contains it.
			for _, surface := range mesh.Surfaces {
				key := strings.ToLower(surface.Texture)
				if key == "" || textures[key] != "" || path.Base(assetName(key)) != key {
					continue
				}
				meshDir := path.Dir(assetName(string(match[1])))
				for _, dir := range []string{meshDir, rootDir, path.Dir(meshDir)} {
					ref := path.Join(dir, key+".tex")
					if _, ok := p.entries[ref]; ok {
						textures[key] = ref
						break
					}
				}
			}
			if openCap && path.Base(name) == "hair.smc" && rootAttachment == "Helmet_D" {
				// Fit the clipping plane just inside each authored brim.
				brim, slope := float32(.016), float32(0)
				if strings.HasPrefix(name, "modelssv/players/battlebow/") {
					brim, slope = .012, .08
				}
				mesh = hairUnderCap(mesh, brim, slope)
			}
			for i, v := range mesh.Positions {
				mesh.Positions[i] = transform.point(v)
				mesh.Normals[i] = transform.direction(mesh.Normals[i])
			}
			part := CostumePart{SourceSMC: name, Mesh: mesh, Textures: textures, rootAttachment: rootAttachment, Tint: tint}
			if rootAttachment != "" && slices.ContainsFunc(mesh.BoneNames, isFlexJoint) {
				skel := smcSkeleton.FindSubmatch(src)
				if skel == nil {
					return fmt.Errorf("falta el esqueleto flexible en %s", name)
				}
				data, err := p.ReadFile(string(skel[1]))
				if err != nil {
					return err
				}
				part.flexSkeleton, err = bindBones(data)
				if err != nil {
					return err
				}
				for i := range part.flexSkeleton {
					b := &part.flexSkeleton[i]
					b.matrix = transform.child(b.matrix)
				}
			}
			parts = append(parts, part)
		}
		children := smcAttachment.FindAllSubmatch(src, -1)
		if len(children) != len(smcInclude.FindAll(src, -1)) || smcOffset.Match(src) {
			return fmt.Errorf("transformación SMC no admitida: %s", name)
		}
		type attachment struct {
			bone, model string
			tint        color.RGBA
		}
		var attachments []attachment
		for _, child := range children {
			ref := assetName(string(child[2]))
			// Hair and the separately anchored ponytail are different
			// pieces. The latter exits the socket at the back of a helmet.
			if rootAttachment == "" && set[Helmet].ID != 0 && !openCap && path.Base(ref) == "hair.smc" {
				continue
			}
			attachments = append(attachments, attachment{string(child[1]), ref, tint})
		}
		if rootAttachment == "" {
			for slot, weapon := range weapons {
				if weapon == "" {
					continue
				}
				ref := strings.TrimSuffix(assetName(weapon), ".smc") + "_case.smc"
				if path.Base(weapon) == "bow.smc" {
					ref = path.Join(path.Dir(ref), "arrow_case.smc")
				}
				if p.HasFile(ref) {
					bone := "Case_D"
					if slot == 0 {
						bone = "Weapon01_OFF"
						if strings.HasPrefix(ref, "modelssv/players/battlebow/standard/") && path.Base(ref) == "dirk_case.smc" {
							// The case is modeled across the waist. Ponytail_D
							// is the archer's pelvis socket; Weapon01_OFF is
							// oriented along the stowed blade, not the case.
							bone = "Ponytail_D"
						}
					}
					attachments = append(attachments, attachment{bone, ref, set[PrimarySkin+slot].Tint})
				}
			}
			for _, gear := range []struct {
				slot  int
				bones []string
			}{
				{Helmet, []string{"Helmet_D"}}, {Shoulders, []string{"L_Shoulder_D", "R_Shoulder_D"}}, {Bracers, []string{"L_Forearm_D", "R_Forearm_D"}},
			} {
				item := set[gear.slot]
				if item.ID == 0 {
					continue
				}
				for side, bone := range gear.bones {
					ref := item.Model
					if side == 1 {
						ref = otherSide(ref)
					}
					attachments = append(attachments, attachment{bone, ref, item.Tint})
				}
			}
		}
		if len(attachments) == 0 {
			return nil
		}
		matrices, err := p.bonePlacements(name, src)
		if err != nil {
			return err
		}
		if rootAttachment == "" && set[Helmet].ID != 0 && strings.HasPrefix(assetName(set[Helmet].Model), "modelssv/players/ninja/standard/02_helmet/") && len(parts) > 0 {
			tuckNinjaFringe(parts[0].Mesh, transform.child(matrices["Helmet_D"]))
		}
		for _, child := range attachments {
			bone := child.bone
			m, ok := matrices[bone]
			if !ok {
				return fmt.Errorf("no se encontró el hueso %s", bone)
			}
			attachment := rootAttachment
			if attachment == "" {
				attachment = bone
			}
			if err := visit(child.model, transform.child(m), attachment, child.tint); err != nil {
				return err
			}
			if rootAttachment == "" && bone == "Helmet_D" && strings.HasPrefix(assetName(child.model), "modelssv/players/ninja/standard/02_helmet/helmet_") {
				fitNinjaMask(parts[len(parts)-1].Mesh, transform.child(m))
			}
		}
		return nil
	}
	err := visit(name, bindMatrix{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}}, "", set[BodyArmor].Tint)
	if err == nil && len(parts) == 0 {
		err = ErrEmptyCostume
	}
	return parts, err
}

var ErrEmptyCostume = errors.New("el SMC no contiene mallas")

// An effect can be present even if the authoring atlas it refers to
// was never shipped. Keep this distinct from a missing requested file.
var ErrMissingTextureBase = errors.New("falta la imagen base del efecto")

// TextureImage resolves the authored base image of an FXDT effect. The
// procedural distortion is not baked into the base frame.
func (p *XFS2) TextureImage(name string) (*image.NRGBA, error) {
	data, err := p.ReadFile(name)
	if err != nil {
		return nil, err
	}
	if len(data) >= 40 && string(data[:4]) == "TVER" && binary.LittleEndian.Uint32(data[4:]) == 4 && string(data[36:40]) == "FXDT" {
		i := bytes.LastIndex(data, []byte("BASTDFNM"))
		if i < 40 {
			return nil, errors.New("efecto TEX sin textura base")
		}
		c := cursor{data: data[i+8:]}
		ref := c.text()
		if c.err != nil {
			return nil, c.err
		}
		// Some v292 effects still reference the author's work directory.
		// The shipped base atlas is beside the effect under its original name.
		if !p.HasFile(ref) {
			sibling := path.Join(path.Dir(assetName(name)), path.Base(assetName(ref)))
			if p.HasFile(sibling) {
				ref = sibling
			}
		}
		data, err = p.ReadFile(ref)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%w: %w", ErrMissingTextureBase, err)
		}
		if err != nil {
			return nil, err
		}
	}
	return ReadTexture4(data)
}

func texture4Size(data []byte) (int, int, error) {
	if len(data) < 40 || string(data[:4]) != "TVER" || binary.LittleEndian.Uint32(data[4:]) != 4 ||
		string(data[8:12]) != "TDAT" {
		return 0, 0, errors.New("se requiere textura TVER 4 con cabecera TDAT")
	}
	word := binary.LittleEndian.Uint32
	shift := word(data[28:])
	w, h := word(data[16:])>>shift, word(data[20:])>>shift
	if w == 0 || h == 0 || w > 8192 || h > 8192 || word(data[32:]) == 0 {
		return 0, 0, errors.New("dimensiones TEX inválidas")
	}
	return int(w), int(h), nil
}

// ReadRGBAFrameStrip exposes consecutive uncompressed RGBA frames as one
// vertical image and returns the frame count. The pixels alias data; trailing ANIM data is not
// part of the strip.
func ReadRGBAFrameStrip(data []byte) (*image.NRGBA, int, error) {
	w, h, err := texture4Size(data)
	if err != nil {
		return nil, 0, err
	}
	word := binary.LittleEndian.Uint32
	if string(data[36:40]) != "FRMS" || word(data[12:])&1 == 0 {
		return nil, 0, errors.New("se requieren cuadros TEX RGBA sin compresión")
	}
	n := uint64(word(data[32:]))
	length := uint64(w*h*4) * n
	if length > uint64(len(data)-40) {
		return nil, 0, errors.New("animación TEX truncada")
	}
	return &image.NRGBA{Pix: data[40 : 40+int(length)], Stride: w * 4, Rect: image.Rect(0, 0, w, h*int(n))}, int(n), nil
}

// ReadTexture4 reads the top mip of the first TVER 4 frame.
func ReadTexture4(data []byte) (*image.NRGBA, error) {
	w, h, err := texture4Size(data)
	if err != nil {
		return nil, err
	}
	word := binary.LittleEndian.Uint32
	switch string(data[36:40]) {
	case "FRMC":
		flags := word(data[12:])
		if flags != 4 && flags != 37 {
			return nil, errors.New("formato de compresión TEX no admitido")
		}
		return readBlockFrame(data[40:], w, h, flags == 37)
	case "FRMS":
	default:
		return nil, errors.New("tipo de cuadro TEX no admitido")
	}
	channels := 3 + int(word(data[12:])&1)
	if len(data)-40 < w*h*channels {
		return nil, errors.New("cuadro TEX truncado")
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	pixels := data[40:]
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i+3] = 255
		copy(img.Pix[i:i+channels], pixels[:channels])
		pixels = pixels[channels:]
	}
	return img, nil
}
