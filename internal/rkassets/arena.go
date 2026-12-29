package rkassets

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
)

// Arena contains WorldBase geometry, ModelHolder3 placements and PlayerMarkers.
type Arena struct {
	// Includes scenery referenced by background brushes, which are not
	// part of the playable WorldBase mesh (e.g. the Icefield sky).
	TextureNames   []string
	Teleports      []WorldTeleport
	Rooms          map[string][]RoomBounds
	Parts          []CostumePart
	CliffTriangles [][3][3]float32
	PassableParts  []CostumePart
	ShadeParts     []CostumePart
	Starts         [][3]float32
	Battle         BattleSites
	HealthItems    []HealthItem
	Torches        []WorldTorch
	Doors          map[string][]CostumePart
	BrushMotions   map[string]BrushMotion
	props          []worldProp
}
type RoomBounds struct {
	Min, Max [3]float32
	tree     []roomPlane
}

type roomPlane struct {
	normal            [3]float32
	distance          float32
	kind, front, back int
}

// StageC's three sectors have overlapping bounding boxes. Classify the
// point using the sector BSP (inside/outside leaves) in world coordinates.
func (r RoomBounds) Contains(point [3]float32) bool {
	for i, v := range point {
		if v < r.Min[i]-.03 || v > r.Max[i]+.03 {
			return false
		}
	}
	index := 0
	for range r.tree {
		node := r.tree[index]
		switch node.kind {
		case 1:
			return true
		case 2:
			return false
		}
		if dot(node.normal, point) >= node.distance {
			index = node.front
		} else {
			index = node.back
		}
	}
	return len(r.tree) == 0
}

func roomTree(data []byte) ([]roomPlane, error) {
	c := cursor{data: data}
	n := c.count(len(data) / 48)
	nodes := make([]roomPlane, n)
	for i := range nodes {
		raw := c.take(32)
		k := c.count(3)
		children := c.take(8)
		c.take(4)
		if c.err != nil {
			return nil, c.err
		}
		nodes[i].kind = k
		switch k {
		case 1, 2: // Leaf plane fields are uninitialized.
		case 3:
			plane := cursor{data: raw}
			// Unlike brush vertices, the saved sector BSP uses world planes.
			nodes[i].normal = [3]float32{plane.coordinate(), plane.coordinate(), plane.coordinate()}
			nodes[i].distance = plane.coordinate()
			nodes[i].front = int(binary.LittleEndian.Uint32(children))
			nodes[i].back = int(binary.LittleEndian.Uint32(children[4:]))
			if plane.err != nil || nodes[i].front >= n || nodes[i].back >= n {
				return nil, errors.New("plano BSP de sector inválido")
			}
		default:
			return nil, errors.New("tipo BSP de sector inválido")
		}
	}
	if c.err != nil || len(c.data) != 0 {
		return nil, errors.New("tamaño BSP de sector inválido")
	}
	return nodes, nil
}

type WorldTeleport struct {
	Origin, Destination    [3]float32
	Width, Height, Heading float32
}

const HealthItemSMC = "modelssv/effects/cphp_item/hp_item/hp_item.smc"

type HealthItem struct {
	ID        int
	Transform [3][4]float32
}

func (c *cursor) expect(s string) {
	if string(c.take(len(s))) != s && c.err == nil {
		c.err = fmt.Errorf("falta el registro WLD %s", s)
	}
}

func worldDictionary(data []byte, offset int) ([]string, error) {
	if offset < 0 || offset > len(data) {
		return nil, errors.New("diccionario fuera del WLD")
	}
	c := cursor{data: data[offset:]}
	c.expect("DICT")
	var names []string
	for range c.count(65536) {
		c.expect("DFNM")
		names = append(names, assetName(c.text()))
		if c.err != nil {
			return nil, c.err
		}
	}
	c.expect("DEND")
	return names, c.err
}

func dictionaryName(c *cursor, names []string) string {
	id := c.count(len(names) - 1)
	if id >= len(names) {
		c.err = errors.New("nombre WLD fuera del diccionario")
		return ""
	}
	return names[id]
}

type brushPlacement struct {
	door     string
	marker   int
	seconds  float32
	position [3]float32
	matrix   [3][3]float32
}

func (a *Arena) readPlacements(data []byte, names []string) (map[int]brushPlacement, error) {
	i := bytes.Index(data, []byte("ENs2"))
	if i < 0 {
		return nil, errors.New("faltan entidades ENs2")
	}
	c := cursor{data: data[i+4:]}
	count := c.count(100000)
	type entity struct {
		name  string
		pos   [3]float32
		angle [3]float32
	}
	entities := make(map[int]entity, count)
	for range count {
		id := c.count(math.MaxInt32)
		e := entity{name: dictionaryName(&c, names), pos: [3]float32{c.float32(), c.float32(), c.float32()}}
		for j := range e.angle {
			e.angle[j] = c.float32()
		}
		if c.err != nil {
			return nil, c.err
		}
		entities[id] = e
		if e.name == "classes/playermarker.ecl" {
			a.Starts = append(a.Starts, e.pos)
		}
	}
	placements := map[int]brushPlacement{}
	markers := map[int]brushMarker{}
	for range count {
		c.expect("ENT4")
		id := c.count(math.MaxInt32)
		record := cursor{data: c.take(c.count(len(c.data)))}
		if c.err != nil {
			return nil, c.err
		}
		e, ok := entities[id]
		if !ok {
			return nil, errors.New("entidad WLD sin posición")
		}
		if e.name == "classes/gravitymarker.ecl" {
			a.Battle.Gravity = readGravityField(record.data, e.pos)
			continue
		}
		if e.name == "classes/playermarker.ecl" || e.name == "classes/mapnpc.ecl" {
			a.Battle.add(e.name, record.data, BattlePoint{e.pos, e.angle[0]})
			continue
		}
		if e.name == "classes/modelholder2.ecl" {
			if torch, found := readWorldTorch(record.data, names, e.pos); found {
				a.Torches = append(a.Torches, torch)
			}
			continue
		}
		if e.name == "classes/teleport.ecl" {
			i := bytes.LastIndex(record.data, []byte("PRPS"))
			if i < 0 {
				return nil, errors.New("teletransporte sin propiedades")
			}
			props := record.data[i+4:]
			active, _ := markerProperty(props, [4]byte{2, 6, 219, 0})
			if active == 0 {
				continue
			}
			link, ok := markerProperty(props, [4]byte{7, 2, 219, 0})
			dest, found := entities[int(link)]
			width, wok := markerProperty(props, [4]byte{3, 4, 219, 0})
			height, hok := markerProperty(props, [4]byte{3, 5, 219, 0})
			w, h := math.Float32frombits(width), math.Float32frombits(height)
			if !ok || !found || !wok || !hok || !(w > 0 && w <= 1024 && h > 0 && h <= 1024) {
				return nil, errors.New("teletransporte WLD inválido")
			}
			a.Teleports = append(a.Teleports, WorldTeleport{e.pos, dest.pos, w, h, dest.angle[0]})
			continue
		}
		isProp := e.name == "classes/modelholder3.ecl"
		isItem := e.name == "classes/mapitem.ecl"
		moving := a.Doors != nil && e.name == "classes/movingbrush.ecl"
		if a.Doors != nil && e.name == "classes/movingbrushmarker.ecl" {
			m, err := readBrushMarker(record.data, e.pos, e.angle)
			if err != nil {
				return nil, err
			}
			markers[id] = m
		}
		if !isProp && !isItem && !moving && e.name != "classes/worldbase.ecl" {
			continue
		}
		renderType := record.count(9)
		if isProp || isItem {
			if renderType != 9 {
				continue
			}
		} else if renderType == 2 && e.name == "classes/worldbase.ecl" {
			// StageG includes a WorldBase with no mesh or brush payload.
			continue
		} else if renderType != 4 {
			return nil, errors.New("WorldBase sin brush")
		}
		record.take(16)
		p := brushPlacement{position: e.pos}
		for j := range p.matrix {
			for k := range p.matrix[j] {
				p.matrix[j][k] = record.float32()
			}
		}
		if isProp || isItem {
			prop, err := readWorldProp(&record, names, p)
			if err != nil {
				return nil, fmt.Errorf("%s %d: %w", e.name, id, err)
			}
			if isProp {
				a.props = append(a.props, prop)
			} else if prop.source == HealthItemSMC {
				a.HealthItems = append(a.HealthItems, HealthItem{ID: id, Transform: prop.transform})
			}
			continue
		}
		brush := record.count(65535)
		if bytes.HasPrefix(record.data, []byte("PART")) {
			continue // parented brush, not a static WorldBase
		}
		record.expect("PRPS")
		if record.err != nil {
			return nil, record.err
		}
		if moving {
			record.count(65536)
			// MovingBrush property 101:1 is its string name.
			if !bytes.Equal(record.take(4), []byte{5, 1, 101, 0}) {
				continue
			}
			p.door = strings.ToLower(record.text())
			marker, ok := markerProperty(record.data, [4]byte{7, 3, 101, 0})
			speed, valid := markerProperty(record.data, [4]byte{3, 5, 101, 0})
			if !ok || !valid {
				return nil, errors.New("brush móvil sin propiedades")
			}
			p.marker, p.seconds = int(int32(marker)), math.Float32frombits(speed)
			if p.marker < 0 {
				p.door = ""
			} else if p.door == "moving brush" {
				p.door = fmt.Sprintf("bridge:%d", id)
			}
		}
		placements[brush] = p
	}
	for _, p := range placements {
		if p.door == "" {
			continue
		}
		m, err := motionBetween(p, markers)
		if err != nil {
			return nil, err
		}
		a.BrushMotions[p.door] = m
	}
	return placements, nil
}

type mapBuilder struct {
	Arena
	texturePacks  ArenaPacks
	mexSize       map[string][2]float32
	meshByTexture map[worldMaterial]*Mesh
	names         []string
}

// A brush can bind a TEX from either TexturesSV or ModelsSV.
type ArenaPacks []*XFS2

func (packs ArenaPacks) Find(name string) *XFS2 {
	for _, p := range packs {
		if p != nil && p.HasFile(name) {
			return p
		}
	}
	return nil
}

type worldMaterial struct {
	name       string
	shade      bool
	passable   bool
	visibility SurfaceVisibility
}

func (b *mapBuilder) textureMesh(material worldMaterial) (*Mesh, [2]float32, error) {
	name := material.name
	// Blended polygons need their own centers for back-to-front drawing.
	if mesh := b.meshByTexture[material]; mesh != nil {
		return mesh, b.mexSize[name], nil
	}
	size, known := b.mexSize[name]
	if !known {
		pack := b.texturePacks.Find(name)
		if pack == nil {
			return nil, size, fmt.Errorf("textura de mapa ausente: %s", name)
		}
		data, err := pack.ReadFile(name)
		if err != nil {
			return nil, size, err
		}
		if len(data) < 40 || string(data[:4]) != "TVER" || string(data[8:12]) != "TDAT" {
			return nil, size, errors.New("cabecera TEX de mapa inválida")
		}
		size = [2]float32{float32(binary.LittleEndian.Uint32(data[16:])), float32(binary.LittleEndian.Uint32(data[20:]))}
		if size[0] <= 0 || size[1] <= 0 {
			return nil, size, errors.New("dimensiones de textura nulas")
		}
		b.mexSize[name] = size
	}
	mesh := &Mesh{UVMaps: make([][][2]float32, 1), Surfaces: []Surface{{Texture: name, Visibility: material.visibility}}}
	part := CostumePart{Mesh: mesh, Textures: map[string]string{name: name}}
	if material.shade {
		b.ShadeParts = append(b.ShadeParts, part)
	} else if material.passable {
		b.PassableParts = append(b.PassableParts, part)
	} else {
		b.Parts = append(b.Parts, part)
	}
	if !material.visibility.Alpha.Blended() {
		b.meshByTexture[material] = mesh
	}
	return mesh, size, nil
}

// WLD v14 stores precise sector geometry in doubles.
func (c *cursor) coordinate() float32 {
	b := c.take(8)
	if b == nil {
		return 0
	}
	v := math.Float64frombits(binary.LittleEndian.Uint64(b))
	if math.IsNaN(v) || math.Abs(v) > math.MaxFloat32 {
		c.err = errors.New("coordenada WLD no válida")
	}
	return float32(v)
}

func cross(a, b [3]float32) [3]float32 {
	return [3]float32{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}
func dot(a, b [3]float32) float32 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func unit(v [3]float32) [3]float32 {
	length := math.Hypot(math.Hypot(float64(v[0]), float64(v[1])), float64(v[2]))
	if length == 0 {
		return [3]float32{}
	}
	for j := range v {
		v[j] = float32(float64(v[j]) / length)
	}
	return v
}

// WLD texture mappings split a sector vertex into several draw vertices.
// Keep the original vertex identity for lighting, independent of its UV
// or material, but keep sharp corners such as stair edges and battlements.
type brushCorner struct {
	mesh   *Mesh
	index  int
	normal [3]float32
}

func smoothSector(corners [][]brushCorner) {
	for _, fan := range corners {
		if len(fan) < 2 || len(fan) > 128 {
			// Isolated faces and pathological high-valence vertices retain
			// their plane normals without a quadratic import cost.
			continue
		}
		for _, corner := range fan {
			var sum [3]float32
			for _, neighbour := range fan {
				if dot(corner.normal, neighbour.normal) > .6 {
					for j := range sum {
						sum[j] += neighbour.normal[j]
					}
				}
			}
			corner.mesh.Normals[corner.index] = unit(sum)
		}
	}
}

func skipShadow(c *cursor) {
	c.expect("LSHM")
	c.take(24)
	c.expect("SHAL")
	c.take(12)
	for range c.count(65536) {
		c.take(4)
		bits := c.count(math.MaxInt32)
		c.take((bits + 7) / 8)
		c.take(16)
	}
	c.take(4) // shadow color
}

func (b *mapBuilder) polygon(c *cursor, p brushPlacement, points, planes [][3]float32, corners [][]brushCorner) error {
	plane := c.count(len(planes) - 1)
	c.take(4)
	flags := c.count(math.MaxUint32)
	var layers [3]struct {
		name    string
		mapping [6]float32
		blend   byte
		alpha   byte
	}
	for i := range layers {
		layer := &layers[i]
		layer.name = dictionaryName(c, b.names)
		// Unused detail slots may contain uninitialized mapping floats.
		mapping := cursor{data: c.take(24)}
		settings := c.take(8)
		if c.err != nil {
			return c.err
		}
		layer.blend = settings[1]
		layer.alpha = settings[4]
		if i > 0 && (layer.name == "" || layer.blend != 1) {
			continue
		}
		for k := range layer.mapping {
			layer.mapping[k] = mapping.float32()
		}
		if mapping.err != nil {
			// A few v292 polygons (Altar stairs, for example) have no
			// finite UV transform. Preserve the solid triangle and its TEX
			// using the brush plane axes; omit an invalid optional overlay.
			if i == 0 {
				layer.mapping = [6]float32{1, 0, 0, 1, 0, 0}
			} else {
				layer.name = ""
			}
		}
	}
	properties := c.take(8)
	c.take(c.count(len(c.data)/4) * 4)
	n := c.count(len(points))
	indices := make([]int, n)
	for i := range indices {
		indices[i] = c.count(len(points) - 1)
	}
	elements := c.take(c.count(len(c.data)/4) * 4)
	skipShadow(c)
	if c.err != nil {
		return c.err
	}
	// Ordinary sector portals are invisible. A masked or translucent
	// portal carries a visible surface, but must never become a new wall.
	portal := flags&(1<<22) != 0
	masked := flags&(1<<5) != 0
	if len(elements) == 0 || flags&(1<<17) != 0 || (portal && !masked && flags&(1<<15) == 0) || !b.arenaTexture(layers[0].name) {
		return nil
	}
	if plane >= len(planes) || len(elements)%12 != 0 {
		return errors.New("triangulación WLD inválida")
	}
	axis := [3]float32{0, 1, 0}
	normal := planes[plane]
	if math.Abs(float64(normal[1])) > .5 {
		axis = [3]float32{1, 0, 0}
	}
	u := cross(axis, normal)
	length := float32(math.Sqrt(float64(dot(u, u))))
	if length == 0 {
		return errors.New("plano WLD degenerado")
	}
	for j := range u {
		u[j] /= length
	}
	v := cross(u, normal)
	positions := make([][3]float32, len(indices))
	projected := make([][2]float32, len(indices))
	for k, index := range indices {
		if index >= len(points) {
			return errors.New("vértice WLD fuera de rango")
		}
		local := points[index]
		world := p.position
		for i, r := range p.matrix {
			world[i] += dot(r, local)
		}
		positions[k] = world
		projected[k] = [2]float32{dot(u, local), dot(v, local)}
	}
	triangles := make([][3]int, 0, len(elements)/12)
	for len(elements) > 0 {
		var tri [3]int
		for j := range tri {
			id := int(binary.LittleEndian.Uint32(elements))
			elements = elements[4:]
			if id >= n {
				return errors.New("elemento WLD fuera de rango")
			}
			tri[j] = id
		}
		triangles = append(triangles, tri)
	}
	// Icefield paints the paths and surrounding ridges with the same
	// textures. The first polygon property distinguishes the ridge (0x13)
	// from the playable valley floor (0x11), even on shallow triangles.
	if properties[0] == 0x13 && !portal {
		switch layers[0].name {
		case "texturessv/levels/icefield/greenfield_a8.tex", "texturessv/levels/icefield/greenfield_b1.tex", "texturessv/levels/icefield/icefield_h5.tex":
			for _, tri := range triangles {
				b.CliffTriangles = append(b.CliffTriangles, [3][3]float32{positions[tri[0]], positions[tri[1]], positions[tri[2]]})
			}
		}
	}
	for i, layer := range layers {
		if i > 0 && (layer.blend != 1 || !b.arenaTexture(layer.name)) {
			continue
		}
		material := worldMaterial{name: layer.name, shade: i > 0, passable: i == 0 && (portal || p.door == "" && flags&(1<<11) != 0)}
		material.visibility.DoubleSided = flags&(1<<3) != 0
		if i == 0 {
			material.visibility.FullBright = flags&(1<<14) != 0
			material.visibility.Transparency = 255 - layer.alpha
			switch {
			case portal && layer.blend == 1:
				material.visibility.Alpha = Modulate
			case layer.blend == 3:
				material.visibility.Alpha = Additive
			case masked:
				material.visibility.Alpha = Cutout
			case layer.blend == 2:
				material.visibility.Alpha = Translucent
			case layer.blend == 0:
				material.visibility.Alpha = Opaque
			}
		}
		mesh, size, err := b.textureMesh(material)
		if err != nil {
			return err
		}
		base := len(mesh.Positions)
		mesh.Positions = append(mesh.Positions, positions...)
		if i == 0 {
			face := unit([3]float32{dot(p.matrix[0], normal), dot(p.matrix[1], normal), dot(p.matrix[2], normal)})
			for k, id := range indices {
				mesh.Normals = append(mesh.Normals, face)
				corners[id] = append(corners[id], brushCorner{mesh, base + k, face})
			}
		}
		m := layer.mapping
		for _, st := range projected {
			s, t := st[0], st[1]
			// WLD stores the displacement of the mapping origin, not a
			// translation to add to the projected vertex. The sign matters
			// even on adjacent triangles using the same repeating TEX.
			uv := [2]float32{(s*m[0] + t*m[1] - m[4]) * 1024 / size[0], (s*m[2] + t*m[3] - m[5]) * 1024 / size[1]}
			mesh.UVMaps[0] = append(mesh.UVMaps[0], uv)
		}
		for _, tri := range triangles {
			mesh.Triangles = append(mesh.Triangles, [3]int{base + tri[0], base + tri[1], base + tri[2]})
		}
		mesh.Surfaces[0].TriangleCount += len(triangles)
	}
	return nil
}

func (b *mapBuilder) arenaTexture(name string) bool {
	return strings.HasPrefix(name, "texturessv/") || strings.HasPrefix(name, "modelssv/") && b.texturePacks.Find(name) != nil
}

func (b *mapBuilder) brush(data []byte, p brushPlacement) error {
	c := cursor{data: data}
	c.expect("BR3D")
	if c.count(14) != 14 || c.count(1024) != 1 {
		return errors.New("se requiere brush v14 de un nivel")
	}
	c.expect("BRMP")
	c.take(4)
	for range c.count(65536) {
		c.expect("BSC ")
		if c.count(3) != 3 {
			return errors.New("se requiere sector v3")
		}
		name := strings.ToLower(c.text())
		c.take(20)
		c.expect("VTXs")
		points := make([][3]float32, c.count(min(len(c.data)/24, 2_000_000)))
		for i := range points {
			for j := range points[i] {
				points[i][j] = c.coordinate()
			}
		}
		named := b.Rooms != nil && name != "" && len(points) > 0
		var room RoomBounds
		if named {
			for i, local := range points {
				for j, row := range p.matrix {
					v := dot(row, local) + p.position[j]
					if i == 0 || v < room.Min[j] {
						room.Min[j] = v
					}
					if i == 0 || v > room.Max[j] {
						room.Max[j] = v
					}
				}
			}
		}
		c.expect("PLNs")
		planes := make([][3]float32, c.count(min(len(c.data)/32, 2_000_000)))
		for i := range planes {
			for j := range planes[i] {
				planes[i][j] = c.coordinate()
			}
			c.take(8)
		}
		c.expect("EDGs")
		c.take(c.count(len(c.data)/8) * 8)
		c.expect("BPOs")
		if c.count(4) != 4 {
			return errors.New("se requieren polígonos v4")
		}
		corners := make([][]brushCorner, len(points))
		for range c.count(65536) {
			if err := b.polygon(&c, p, points, planes, corners); err != nil {
				return err
			}
		}
		smoothSector(corners)
		c.expect("BSP0")
		if c.count(1) == 1 {
			data := c.take(c.count(len(c.data)))
			if named {
				var err error
				room.tree, err = roomTree(data)
				if err != nil {
					return err
				}
			}
			c.expect("BSPE")
		}
		if c.err != nil {
			return c.err
		}
		if named {
			b.Rooms[name] = append(b.Rooms[name], room)
		}
	}
	c.expect("BREN")
	return c.err
}

// ReadArena reads the v292 layout verified with LevelsSV/Cage. The two
// dictionaries index different resources (textures, then entity classes).
func ReadArena(data []byte, textures ...*XFS2) (*Arena, error) {
	return readArena(data, textures, false)
}
func ReadStageArena(data []byte, textures ...*XFS2) (*Arena, error) {
	return readArena(data, textures, true)
}
func readArena(data []byte, textures ArenaPacks, doors bool) (*Arena, error) {
	brushStart := bytes.Index(data, []byte("BRAR"))
	state := bytes.Index(data, []byte("WSTA"))
	if brushStart < 8 || state < brushStart+8 || string(data[brushStart-8:brushStart-4]) != "DPOS" || string(data[state-8:state-4]) != "DPOS" {
		return nil, errors.New("faltan archivos de brushes o entidades WLD")
	}
	word := binary.LittleEndian.Uint32
	texOffset := int(word(data[brushStart-4:]))
	entOffset := int(word(data[state-4:]))
	if texOffset < brushStart+8 || texOffset > state-8 || entOffset < state || entOffset > len(data) {
		return nil, errors.New("índices WLD inválidos")
	}
	texNames, err := worldDictionary(data, texOffset)
	if err != nil {
		return nil, err
	}
	classes, err := worldDictionary(data, entOffset)
	if err != nil {
		return nil, err
	}
	b := mapBuilder{texturePacks: textures, mexSize: map[string][2]float32{}, meshByTexture: map[worldMaterial]*Mesh{}, names: texNames}
	b.TextureNames = texNames
	if doors {
		b.Rooms = map[string][]RoomBounds{}
		b.Doors = map[string][]CostumePart{}
		b.BrushMotions = map[string]BrushMotion{}
	}
	placements, err := b.readPlacements(data[state:entOffset], classes)
	if err != nil {
		return nil, err
	}
	cur := cursor{data: data[brushStart+4 : texOffset]}
	for i := range cur.count(65536) {
		end := bytes.Index(cur.data, []byte("BREN"))
		if end < 0 || !bytes.HasPrefix(cur.data, []byte("BR3D")) {
			return nil, errors.New("límites de brush WLD inválidos")
		}
		brush := cur.take(end + 4)
		if place, ok := placements[i]; ok {
			builder := &b
			if place.door != "" {
				builder = &mapBuilder{texturePacks: textures, mexSize: b.mexSize, meshByTexture: map[worldMaterial]*Mesh{}, names: texNames}
			}
			if err := builder.brush(brush, place); err != nil {
				return nil, fmt.Errorf("brush %d: %w", i, err)
			}
			if place.door != "" {
				b.Doors[place.door] = builder.Parts
			}
		}
	}
	if len(b.Parts) == 0 {
		return nil, errors.New("no se encontraron superficies de WorldBase")
	}
	return &b.Arena, nil
}
