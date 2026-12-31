package rkassets

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"
)

type keys struct {
	raw    []byte
	stride int
}

func (k keys) frame(i int) int {
	return int(binary.LittleEndian.Uint16(k.raw[i*k.stride:]))
}

// ANIM v14 uses a uint16 frame number, two padding bytes, then XYZ or WXYZ.
func readKeys(c *cursor, stride, frames int) keys {
	n := c.count(frames)
	k := keys{c.take(n * stride), stride}
	if c.err != nil {
		return k
	}
	prev := -1
	for i := 0; i < n; i++ {
		f := k.frame(i)
		if f <= prev || f >= frames {
			c.err = errors.New("orden de fotogramas BA inválido")
			break
		}
		prev = f
		v := cursor{data: k.raw[i*stride+4 : (i+1)*stride]}
		for len(v.data) > 0 && v.err == nil {
			v.float32()
		}
		if v.err != nil {
			c.err = v.err
			break
		}
	}
	return k
}

func (k keys) value(i int) (v [4]float32) {
	b := k.raw[i*k.stride+4 : (i+1)*k.stride]
	for j := 0; len(b) > 0; j++ {
		v[j] = math.Float32frombits(binary.LittleEndian.Uint32(b))
		b = b[4:]
	}
	return
}

func (k keys) sample(frame float32) [4]float32 {
	n := len(k.raw) / k.stride
	hi := sort.Search(n, func(i int) bool { return float32(k.frame(i)) >= frame })
	if hi == 0 {
		return k.value(0)
	}
	if hi == n {
		return k.value(n - 1)
	}
	a, b := k.value(hi-1), k.value(hi)
	t := (frame - float32(k.frame(hi-1))) / float32(k.frame(hi)-k.frame(hi-1))
	// Opposite quaternion signs represent the same rotation. Interpolate
	// along the short arc and normalize before forming the rotation matrix.
	if k.stride == 20 && a[0]*b[0]+a[1]*b[1]+a[2]*b[2]+a[3]*b[3] < 0 {
		for i := range b {
			b[i] = -b[i]
		}
	}
	for i := range a {
		a[i] += t * (b[i] - a[i])
	}
	return a
}

type boneTrack struct{ position, rotation keys }

type clip struct {
	name    string
	seconds float32
	frames  int
	tracks  []boneTrack
	steps   *[2]int // first planted frame of each foot; -1 for no contact
}

func readClips(data []byte, boneIDs map[string]int) ([]clip, error) {
	c := cursor{data: data}
	if string(c.take(4)) != "ANIM" || c.count(14) != 14 {
		return nil, errors.New("se requiere animación BA v14")
	}
	var clips []clip
	count := c.count(4096)
	if int64(count)*int64(len(boneIDs)) > 1_000_000 {
		return nil, errors.New("demasiadas pistas de animación BA")
	}
	for range count {
		c.skipString()
		a := clip{name: c.text(), seconds: c.float32(), frames: c.count(65536)}
		if a.seconds <= 0 || a.frames == 0 {
			return nil, errors.New("duración BA inválida")
		}
		c.take(12)
		a.tracks = make([]boneTrack, len(boneIDs))
		for range c.count(65536) {
			name := c.text()
			c.take(48)
			pos := readKeys(&c, 16, a.frames)
			rot := readKeys(&c, 20, a.frames)
			c.take(4)
			if c.err != nil {
				return nil, fmt.Errorf("%s/%s: %w", a.name, name, c.err)
			}
			if id, ok := boneIDs[name]; ok {
				a.tracks[id] = boneTrack{pos, rot}
			}
		}
		for range c.count(65536) {
			c.skipString()
			c.take(c.count(a.frames) * 4)
		}
		if c.err != nil {
			return nil, c.err
		}
		clips = append(clips, a)
	}
	if len(clips) == 0 || c.err != nil {
		return nil, errors.New("conjunto BA vacío o truncado")
	}
	return clips, nil
}

func (m bindMatrix) inverseRigid() (r bindMatrix) {
	for i := range r {
		for j := 0; j < 3; j++ {
			r[i][j] = m[j][i]
		}
		r[i][3] = -(r[i][0]*m[0][3] + r[i][1]*m[1][3] + r[i][2]*m[2][3])
	}
	return
}

func (m *bindMatrix) rotate(q [4]float32) {
	w, x, y, z := q[0], q[1], q[2], q[3]
	n := w*w + x*x + y*y + z*z
	if n < 1e-12 {
		return
	}
	k := 2 / n
	m[0][0], m[0][1], m[0][2] = 1-k*(y*y+z*z), k*(x*y-w*z), k*(x*z+w*y)
	m[1][0], m[1][1], m[1][2] = k*(x*y+w*z), 1-k*(x*x+z*z), k*(y*z-w*x)
	m[2][0], m[2][1], m[2][2] = k*(x*z-w*y), k*(y*z+w*x), 1-k*(x*x+y*y)
}

type poseBone struct {
	parent                        int
	local, inverse, global, delta bindMatrix
}
type skinnedPart struct {
	mesh       *Mesh
	attachment int
	bones      []int
	flex       *accessoryRig
	skirt      *skirtContact
}

// Playback updates vertex positions in the same part order as ReadCostume.
type Playback struct {
	contactParts   []BoneBox
	contactWeapons []BoneBox
	boneNames      []string
	playerRig      bool
	contactBones   []poseBone
	clips          []clip
	current        int
	bones          []poseBone
	boneIDs        map[string]int
	parts          []skinnedPart
	Positions      [][3]float32
	Normals        [][3]float32
	hasFlex        bool
	deferMesh      bool
	pendingMesh    bool
	bodyMotion     jointMotion
	spine          [3][]int // descendants attached to each successive spine joint
	gait           aimGait
	aimLegs        [2]aimLeg
}

// WithAnimationCache returns a view for loading a roster from this pack.
// Tracks are immutable. Per-actor step detection, clocks, joints, contacts,
// and deformation buffers must never cross between two fighters.
func (p XFS2) WithAnimationCache() *XFS2 {
	p.animationCache = &animationCache{}
	return &p
}

type animationCache struct {
	mu     sync.Mutex
	tracks map[[2]string][]clip
}

func (p *XFS2) animationClips(skeleton, name string, ids map[string]int) ([]clip, error) {
	cache := p.animationCache
	key := [2]string{assetName(skeleton), assetName(name)}
	if cache != nil {
		cache.mu.Lock()
		defer cache.mu.Unlock()
		if clips := cache.tracks[key]; clips != nil {
			return slices.Clone(clips), nil
		}
	}
	data, err := p.ReadFile(name)
	if err != nil {
		return nil, err
	}
	clips, err := readClips(data, ids)
	if cache != nil && err == nil {
		if cache.tracks == nil {
			cache.tracks = make(map[[2]string][]clip)
		}
		cache.tracks[key] = slices.Clone(clips)
	}
	return clips, err
}

func (p *XFS2) NewPlayback(smc string, parts []CostumePart) (*Playback, error) {
	src, err := p.ReadFile(smc)
	if err != nil {
		return nil, err
	}
	skel, anim := smcSkeleton.FindSubmatch(src), smcAnimSet.FindSubmatch(src)
	if skel == nil || anim == nil {
		return nil, errors.New("el SMC no declara SKEL y ANIMSET")
	}
	data, err := p.ReadFile(string(skel[1]))
	if err != nil {
		return nil, err
	}
	skeleton, err := bindBones(data)
	if err != nil {
		return nil, err
	}
	ids := map[string]int{}
	v := &Playback{boneIDs: ids, playerRig: strings.HasPrefix(assetName(smc), "modelssv/players/")}
	for i, b := range skeleton {
		bone := poseBone{parent: -1, local: b.matrix, global: b.matrix, inverse: b.matrix.inverseRigid()}
		if b.parent != "" {
			id, ok := ids[b.parent]
			if !ok {
				return nil, fmt.Errorf("padre ausente o fuera de orden: %s", b.parent)
			}
			bone.parent = id
			bone.local = v.bones[id].inverse.child(b.matrix)
		}
		if _, ok := ids[b.name]; ok {
			return nil, fmt.Errorf("hueso duplicado: %s", b.name)
		}
		v.bones = append(v.bones, bone)
		ids[b.name] = i
		v.boneNames = append(v.boneNames, b.name)
		for j := i; j >= 0; j = v.bones[j].parent {
			var section int
			switch skeleton[j].name {
			case "Spine_Lower":
				section = 0
			case "Spine_Middle":
				section = 1
			case "Spine_Upper":
				section = 2
			default:
				continue
			}
			v.spine[section] = append(v.spine[section], i)
			break
		}
	}
	v.clips, err = p.animationClips(string(skel[1]), string(anim[1]), ids)
	if err != nil {
		return nil, err
	}
	// Several Chaos robes and standard skirts are skinned directly to
	// the main skeleton. Keep their BA pose and layer a smaller response.
	v.bodyMotion = newJointMotion(skeleton, v.bones, .5)
	v.hasFlex = len(v.bodyMotion.joints) > 0
	n := 0
	for _, part := range parts {
		s := skinnedPart{mesh: part.Mesh, attachment: -1}
		if len(s.mesh.Normals) != 0 && len(s.mesh.Normals) != len(s.mesh.Positions) {
			return nil, errors.New("cantidad de normales BM distinta de los vértices")
		}
		if part.rootAttachment != "" {
			id, ok := ids[part.rootAttachment]
			if !ok {
				return nil, fmt.Errorf("anclaje ausente: %s", part.rootAttachment)
			}
			s.attachment = id
			if len(part.flexSkeleton) > 0 {
				s.flex, s.bones, err = newAccessoryRig(part)
				if err != nil {
					return nil, err
				}
				v.hasFlex = true
				if part.skirtCenter != nil && len(v.parts) > 0 {
					s.skirt = newSkirtContact(v.parts[0].mesh, part, *part.skirtCenter)
				} else if part.rootAttachment == "Armor_D" && strings.HasPrefix(assetName(smc), "modelssv/players/ninja/standard/") && len(v.parts) > 0 {
					s.skirt = newSkirtContact(v.parts[0].mesh, part, skeleton[id].matrix.point([3]float32{}))
				}
			}
		} else {
			for _, name := range part.Mesh.BoneNames {
				id, ok := ids[name]
				// Some v292 outfits bind "L_forearm" to the standard
				// skeleton's "L_Forearm". Prefer exact names and only
				// accept a case-insensitive match if it is unambiguous.
				if !ok {
					for i, bone := range skeleton {
						if strings.EqualFold(bone.name, name) {
							if ok {
								return nil, fmt.Errorf("hueso de malla ambiguo: %s", name)
							}
							id, ok = i, true
						}
					}
				}
				if !ok {
					return nil, fmt.Errorf("hueso de malla ausente: %s", name)
				}
				s.bones = append(s.bones, id)
			}
		}
		v.parts = append(v.parts, s)
		n += len(part.Mesh.Positions)
	}
	v.Positions = make([][3]float32, n)
	v.Normals = make([][3]float32, n)
	for i, a := range v.clips {
		if strings.EqualFold(a.name, "Choice_Idle00") {
			v.current = i
			break
		}
	}
	return v, nil
}

func (v *Playback) Name() string { return v.clips[v.current].name }

// BonePose maps an attachment from bone space into the current actor pose.
func (v *Playback) BonePose(name string) ([3][4]float32, bool) {
	i, ok := v.boneIDs[name]
	if !ok {
		return [3][4]float32{}, false
	}
	return v.bones[i].global, true
}
func (v *Playback) LastFrameTime() float64 {
	a := v.clips[v.current]
	return float64(a.frames-1) * float64(a.seconds)
}

// The weapon-change clips pulse each weapon's switch from below to above
// zero when the model changes sockets. Ignore the mage's initial high key.
func (v *Playback) WeaponSwitchTime(bone string) float64 {
	if t, ok := v.flagTime(&v.clips[v.current], bone, true); ok {
		return t
	}
	return v.LastFrameTime()
}

// ClipTravel measures the signed forward displacement between two poses.
// TRANS_Root is a separate control track; it does not translate BODY_Root.
func (v *Playback) ClipTravel(name string, from, to float32) float32 {
	id, ok := v.boneIDs["TRANS_Root"]
	if !ok {
		return 0
	}
	for i := range v.clips {
		a := &v.clips[i]
		if a.name == name {
			k := a.tracks[id].position
			if len(k.raw) == 0 {
				return 0
			}
			start, end := max(0, from/a.seconds), min(float32(a.frames-1), to/a.seconds)
			var travel float32
			lock, hasLock := v.boneIDs["TransLock_Switch"]
			for start < end {
				frame := float32(int(start))
				next := min(end, frame+1)
				// An inactive frame is a reference pose, not a step to the
				// first active key (the archer's dagger would recoil 66 cm).
				if !hasLock || len(a.tracks[lock].position.raw) == 0 ||
					a.tracks[lock].position.sample(frame)[1] > 0 && a.tracks[lock].position.sample(frame + 1)[1] > 0 {
					travel += k.sample(start)[2] - k.sample(next)[2]
				}
				start = next
			}
			return travel
		}
	}
	return 0
}

// ClipFlagTime reads an event without changing the displayed clip.
func (v *Playback) ClipFlagTime(name, bone string, rising bool) (float32, bool) {
	for i := range v.clips {
		if v.clips[i].name == name {
			t, ok := v.flagTime(&v.clips[i], bone, rising)
			return float32(t), ok
		}
	}
	return 0, false
}

func (v *Playback) flagTime(a *clip, bone string, rising bool) (float64, bool) {
	if id, ok := v.boneIDs[bone]; ok {
		k := a.tracks[id].position
		for i := 1; k.stride > 0 && i*k.stride < len(k.raw); i++ {
			y0, y1 := k.value(i - 1)[1], k.value(i)[1]
			if rising && y0 < 0 && y1 >= 0 || !rising && y0 > 0 && y1 <= 0 {
				return flagCrossing(k, i, y0, y1, a.seconds), true
			}
		}
	}
	return 0, false
}

func flagCrossing(k keys, i int, y0, y1, seconds float32) float64 {
	f := float64(k.frame(i-1)) + float64(k.frame(i)-k.frame(i-1))*float64(-y0)/float64(y1-y0)
	return f * float64(seconds)
}

// FlagActive samples the local switch track of the current clip. Reading a
// blended bone in world space can leak a signal across a pose transition.
func (v *Playback) FlagActive(bone string, seconds float64) bool {
	i, ok := v.boneIDs[bone]
	if !ok || len(v.clips) == 0 {
		return false
	}
	a := &v.clips[v.current]
	k := a.tracks[i].position
	if k.stride == 0 || len(k.raw) < k.stride {
		return false
	}
	frame := float32(math.Mod(seconds/float64(a.seconds), float64(a.frames)))
	return k.sample(frame)[1] > 0
}

// ClipFlagWindows returns the authored positive intervals in playback order.
func (v *Playback) ClipFlagWindows(name, bone string) [][2]float32 {
	id, ok := v.boneIDs[bone]
	if !ok {
		return nil
	}
	for _, a := range v.clips {
		if a.name != name {
			continue
		}
		k := a.tracks[id].position
		if k.stride == 0 || len(k.raw) < k.stride {
			return nil
		}
		var windows [][2]float32
		start := float32(0)
		active := k.value(0)[1] > 0
		for i := 1; i*k.stride < len(k.raw); i++ {
			y0, y1 := k.value(i - 1)[1], k.value(i)[1]
			if !active && y0 < 0 && y1 >= 0 {
				start = float32(flagCrossing(k, i, y0, y1, a.seconds))
				active = true
			} else if active && y0 > 0 && y1 <= 0 {
				windows = append(windows, [2]float32{start, float32(flagCrossing(k, i, y0, y1, a.seconds))})
				active = false
			}
		}
		if active {
			windows = append(windows, [2]float32{start, float32(a.frames-1) * a.seconds})
		}
		return windows
	}
	return nil
}

// Duration includes the last frame's display interval in a looping clip.
func (v *Playback) Duration() float64 {
	a := v.clips[v.current]
	return float64(a.frames) * float64(a.seconds)
}

// ClipTime returns the time of the last frame without changing the pose.
func (v *Playback) ClipTime(name string) float32 {
	for _, a := range v.clips {
		if strings.EqualFold(a.name, name) {
			return float32(a.frames-1) * a.seconds
		}
	}
	return 0
}
func (v *Playback) Select(name string) bool {
	for i, a := range v.clips {
		if strings.EqualFold(a.name, name) {
			v.current = i
			return true
		}
	}
	return false
}
func (v *Playback) SelectSuffix(suffix string) bool {
	for i, a := range v.clips {
		if strings.HasSuffix(a.name, suffix) {
			v.current = i
			return true
		}
	}
	return false
}
func (v *Playback) Next(step int) { v.current = (v.current + step + len(v.clips)) % len(v.clips) }

func poseSkeleton(bones []poseBone, a *clip, frame float32) {
	for i := range bones {
		b := &bones[i]
		local := b.local
		t := &a.tracks[i]
		if len(t.position.raw) > 0 {
			pos := t.position.sample(frame)
			for j := range local {
				local[j][3] = pos[j]
			}
		}
		if len(t.rotation.raw) > 0 {
			local.rotate(t.rotation.sample(frame))
		}
		b.global = local
		if b.parent >= 0 {
			b.global = bones[b.parent].global.child(local)
		}
		b.delta = b.global.child(b.inverse)
	}
}

// FootContacts reports plants crossed in (from, to], including across the
// loop seam. The v292 locomotion clips have one stride per cycle. Measure
// each toe separately: the leading foot and planted frames vary by stance.
func (v *Playback) FootContacts(from, to float64) [2]bool {
	return v.footContacts(&v.clips[v.current], from, to)
}

func (v *Playback) footContacts(a *clip, from, to float64) [2]bool {
	var hit [2]bool
	if a.steps == nil {
		v.measureSteps(a)
	}
	if to <= from {
		return hit
	}
	period := float64(a.frames) * float64(a.seconds)
	for foot, frame := range a.steps {
		if frame >= 0 {
			at := float64(frame) * float64(a.seconds)
			hit[foot] = math.Floor((to-at)/period) > math.Floor((from-at)/period)
		}
	}
	return hit
}

func (v *Playback) measureSteps(a *clip) {
	steps := [2]int{-1, -1}
	left, hasLeft := v.boneIDs["L_Toe"]
	right, hasRight := v.boneIDs["R_Toe"]
	if hasLeft && hasRight {
		bones := append([]poseBone(nil), v.bones...)
		heights := make([][2]float32, a.frames)
		var reach [2]float32
		var leadingFrame [2]int
		// Some guard steps slide the trailing sole along the floor.
		// It takes weight where its travel in the step direction ends.
		var dx, dz float32
		if strings.Contains(a.name, "Move") {
			if strings.Contains(a.name, "Left") {
				dx = -1
			} else if strings.Contains(a.name, "Right") {
				dx = 1
			}
			if strings.Contains(a.name, "Forward") {
				dz = -1
			} else if strings.Contains(a.name, "Backward") {
				dz = 1
			}
			if dx != 0 && dz != 0 {
				dx, dz = dx/math.Sqrt2, dz/math.Sqrt2
			}
		}
		for i := range heights {
			poseSkeleton(bones, a, float32(i))
			for foot, id := range [2]int{left, right} {
				pose := bones[id].global
				heights[i][foot] = pose[1][3]
				along := dx*pose[0][3] + dz*pose[2][3]
				if i == 0 || along > reach[foot] {
					reach[foot], leadingFrame[foot] = along, i
				}
			}
		}
		for foot := range steps {
			steps[foot] = plantFrame(heights, foot)
			if steps[foot] < 0 && (dx != 0 || dz != 0) && heights[leadingFrame[foot]][foot] <= .018 {
				steps[foot] = leadingFrame[foot]
			}
		}
	}
	a.steps = &steps
}

func plantFrame(heights [][2]float32, foot int) int {
	lowest, peak := 0, heights[0][foot]
	for i, h := range heights {
		if h[foot] < heights[lowest][foot] {
			lowest = i
		}
		peak = max(peak, h[foot])
	}
	low := heights[lowest][foot]
	if low > .06 || peak-low < .008 {
		return -1 // floating Chaos mage, or a foot that never lifts
	}
	// Walk back from the lowest pose to the first grounded frame, even if
	// the planted interval straddles frame zero. Guard steps lift only cm.
	threshold := max(0, low) + min(.018, (peak-low)*.15)
	frame := lowest
	for range len(heights) - 1 {
		prev := (frame + len(heights) - 1) % len(heights)
		if heights[prev][foot] > threshold {
			break
		}
		frame = prev
	}
	return frame
}

func (v *Playback) Sample(seconds float64) {
	v.gait.reset()
	v.sample(seconds, 0, bindMatrix{})
}

// SampleActor advances secondary motion in real time, independently of
// clip changes or a held animation frame. Heading is in world radians.
func (v *Playback) SampleActor(seconds float64, dt float32, pos [3]float32, heading float64) {
	var world bindMatrix
	if v.hasFlex {
		world = actorPlacement(pos, heading)
	}
	v.sample(seconds, dt, world)
}

func actorPlacement(pos [3]float32, heading float64) bindMatrix {
	s, c := math.Sincos(heading)
	return bindMatrix{{float32(c), 0, float32(s), pos[0]}, {0, 1, 0, pos[1]}, {-float32(s), 0, float32(c), pos[2]}}
}

// SampleHeldWeapon keeps the weapon in its authored grip pose. Its
// flexible ornaments experience the motion of the hand as well as the hero.
func (v *Playback) SampleHeldWeapon(dt float32, pos [3]float32, heading float64, grip [3][4]float32) {
	v.sample(0, dt, actorPlacement(pos, heading).child(grip))
}
func (v *Playback) sample(seconds float64, dt float32, world bindMatrix) {
	v.gait.support = v.gait.support[:0]
	a := &v.clips[v.current]
	frame := float32(math.Mod(seconds/float64(a.seconds), float64(a.frames)))
	poseSkeleton(v.bones, a, frame)
	v.skin(dt, world)
}

func (v *Playback) pitchTorso(pitch float64) {
	if pitch == 0 {
		return
	}
	count := 0
	for _, bones := range v.spine {
		if len(bones) > 0 {
			count++
		}
	}
	if count == 0 {
		return
	}
	// Share the look angle between the three articulated joints instead
	// of folding at a single waist seam. Hands inherit the full angle.
	s, c := math.Sincos(-pitch / float64(count))
	parent := actorPlacement([3]float32{}, 0)
	for _, bones := range v.spine {
		if len(bones) == 0 {
			continue
		}
		pivot := parent.child(v.bones[bones[0]].global)
		tilt := bindMatrix{{1, 0, 0, 0}, {0, float32(c), -float32(s), 0}, {0, float32(s), float32(c), 0}}
		for i := 1; i <= 2; i++ {
			tilt[i][3] = pivot[i][3] - tilt[i][1]*pivot[1][3] - tilt[i][2]*pivot[2][3]
		}
		parent = tilt.child(parent)
		for _, id := range bones {
			b := &v.bones[id]
			b.global = parent.child(b.global)
			b.delta = b.global.child(b.inverse)
		}
	}
}

func (v *Playback) skin(dt float32, world bindMatrix) {
	v.bodyMotion.apply(v.bones, world, dt)
	if v.hasFlex {
		for _, part := range v.parts {
			if part.flex != nil {
				var anchor bindMatrix
				if part.attachment >= 0 {
					anchor = v.bones[part.attachment].delta
				}
				part.flex.pose(anchor, world, dt)
			}
		}
	}
	if v.deferMesh {
		v.pendingMesh = true
		return
	}
	v.skinPose()
}

// DeferMesh keeps joints, foot contacts and secondary motion live while
// advancing several simulation ticks before a single drawing pass.
func (v *Playback) DeferMesh() { v.deferMesh = true }

// MeshPending reports whether Positions and Normals still describe an earlier tick.
func (v *Playback) MeshPending() bool { return v.pendingMesh }

// FlushMesh ends the batch. It reports whether the renderer needs a new upload.
func (v *Playback) FlushMesh() bool {
	v.deferMesh = false
	if !v.pendingMesh {
		return false
	}
	v.skinPose()
	return true
}

// The current body and accessory matrices are enough to reconstruct a
// frame. Replaying it must leave the live spring integrators untouched.
func (v *Playback) skinPose() {
	v.pendingMesh = false
	start := 0
	for _, part := range v.parts {
		var anchor bindMatrix
		palette := v.bones
		if part.attachment >= 0 {
			anchor = v.bones[part.attachment].delta
		}
		if part.flex != nil {
			palette = part.flex.bones
		}
		for i, pos := range part.mesh.Positions {
			result := pos
			var normal [3]float32
			if len(part.mesh.Normals) > 0 {
				normal = part.mesh.Normals[i]
			}
			posedNormal := normal
			if part.attachment >= 0 {
				result = anchor.point(pos)
				posedNormal = anchor.direction(normal)
			}
			if len(part.bones) > 0 && len(part.mesh.Weights) > 0 {
				var sum, normalSum [3]float32
				var total float32
				for _, w := range part.mesh.Weights[i] {
					// Apply each matrix row to both attributes while it is in hand.
					delta := &palette[part.bones[w.bone]].delta
					for j, row := range delta {
						sum[j] += w.weight * (row[0]*pos[0] + row[1]*pos[1] + row[2]*pos[2] + row[3])
						normalSum[j] += w.weight * (row[0]*normal[0] + row[1]*normal[1] + row[2]*normal[2])
					}
					total += w.weight
				}
				if total > 0 {
					posedNormal = normalSum // normalized by the vertex shader
					for j := range result {
						result[j] = sum[j] / total
					}
				}
			}
			v.Positions[start+i] = result
			v.Normals[start+i] = posedNormal
		}
		end := start + len(part.mesh.Positions)
		if part.skirt != nil {
			part.skirt.fit(anchor, v.Positions[:len(v.parts[0].mesh.Positions)], v.Positions[start:end], v.Normals[start:end])
		}
		start = end
	}
}
