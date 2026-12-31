package rkassets

import (
	"math"
	"path"
	"strings"
)

// Armor_D is attached to the pelvis, not the legs. Fit a ring of hinged
// supports under its PT panels using the actual posed hip and thigh skin.
// Opening a support swings the hem up rather than stretching it to the knee.
const skirtSectors = 24

type skirtSector struct {
	out              [3]float32
	rim, push, angle float32
}

type skirtBodyFace struct {
	indices [3]int
	lo, hi  [3]float32 // bounds of the posed skin triangle in waist space
}

type skirtContact struct {
	center        [3]float32
	length        float32
	contactMargin float32
	fittedHip     bool
	sectors       [skirtSectors]skirtSector
	edges         [][2]int
	vertices      []int
	local         [][3]float32
	bind          [][3]float32
	waist, legs   [][3]float32
	bodyFaces     []skirtBodyFace
	rest          [][3]float32
}

// The first three v292 ninja bodies share the short four-panel skirt.
// Other Armor_D accessories include long open tabards with different pivots.
func (part CostumePart) shortNinjaSkirt() bool {
	switch path.Base(path.Dir(part.Textures["ninja_body"])) {
	case "body_00", "body_01", "body_02":
		return true
	}
	return false
}

func newSkirtContact(body *Mesh, part CostumePart, center [3]float32) *skirtContact {
	if len(body.Weights) == 0 {
		return nil
	}
	cloth := part.Mesh
	c := &skirtContact{center: center, contactMargin: .030, bind: body.Positions, rest: cloth.Positions, local: make([][3]float32, len(body.Positions))}
	if part.skirtCenter != nil {
		c.contactMargin = .042
		if part.shortNinjaSkirt() {
			c.fittedHip, c.contactMargin = true, .026
		}
	}
	for _, p := range cloth.Positions {
		c.length = max(c.length, center[1]-p[1])
	}
	if c.length < .015 {
		return nil
	}
	for j := range c.sectors {
		x, z := math.Sincos(2 * math.Pi * float64(j) / skirtSectors)
		sector := &c.sectors[j]
		sector.out = [3]float32{float32(x), 0, float32(z)}
		for _, p := range cloth.Positions {
			if p[1] >= center[1]-.025 {
				sector.rim = max(sector.rim, dot(p, sector.out)-dot(center, sector.out))
			}
		}
	}
	near := make([]bool, len(body.Positions))
	for i, weights := range body.Weights {
		for _, w := range weights {
			b := body.BoneNames[w.bone]
			if b == "Pelvis" || b == "Spine_Lower" || strings.HasSuffix(b, "_Thigh") || strings.HasSuffix(b, "_Calf") || strings.HasSuffix(b, "_Foot") || strings.HasSuffix(b, "_Toe") {
				near[i] = true
				c.vertices = append(c.vertices, i)
				break
			}
		}
	}
	seen := map[[2]int]bool{}
	for _, tri := range body.Triangles {
		if near[tri[0]] && near[tri[1]] && near[tri[2]] {
			c.bodyFaces = append(c.bodyFaces, skirtBodyFace{indices: tri})
		}
		for j, a := range tri {
			b := tri[(j+1)%3]
			key := [2]int{min(a, b), max(a, b)}
			if near[a] && near[b] && !seen[key] {
				c.edges = append(c.edges, key)
				seen[key] = true
			}
		}
	}
	// Some variants only have a back flap. Its missing front and side
	// vertices do not mean that the attachment has zero waist radius.
	for i := range c.sectors {
		s := &c.sectors[i]
		for _, e := range c.edges {
			p, ok := skirtSlice(body.Positions[e[0]], body.Positions[e[1]], center[1])
			if ok {
				s.rim = max(s.rim, dot(p, s.out)-dot(center, s.out))
			}
		}
	}
	return c
}

func skirtSlice(a, b [3]float32, y float32) ([3]float32, bool) {
	if y < min(a[1], b[1]) || y > max(a[1], b[1]) || a[1] == b[1] {
		return [3]float32{}, false
	}
	t := (y - a[1]) / (b[1] - a[1])
	return [3]float32{a[0] + t*(b[0]-a[0]), y, a[2] + t*(b[2]-a[2])}, true
}

func (c *skirtContact) fit(anchor bindMatrix, body, cloth, normals [][3]float32) {
	inv := anchor.inverseRigid()
	c.waist, c.legs = c.waist[:0], c.legs[:0]
	var legLift float32
	for _, i := range c.vertices {
		p := inv.point(body[i])
		for k := range p {
			p[k] -= c.center[k]
		}
		c.local[i] = p
		restY := c.bind[i][1] - c.center[1]
		if c.fittedHip && restY < -.08 {
			// A foot still below the hem must not open the skirt. Fade in
			// its influence as it approaches the bottom of the panels.
			legLift = max(legLift, min(p[1]-restY, p[1]+c.length+.08))
		}
		if p[1] >= -c.length && p[1] <= .10 && (p[1] <= -.045 || c.bind[i][1] < c.center[1]-.08) {
			c.legs = append(c.legs, p)
		}
	}
	for _, e := range c.edges {
		a, b := c.local[e[0]], c.local[e[1]]
		// The belt has a finite height and straight faces between its
		// corners. A single slice through its middle misses the hip seam.
		for _, y := range [3]float32{-.018, 0, .018} {
			if p, ok := skirtSlice(a, b, y); ok {
				c.waist = append(c.waist, p)
			}
		}
		// The endpoints of each clipped edge bound its angle as seen
		// from the waistband; no need to scan the intervening triangles.
		// Torso vertices already above the belt in the bind pose are
		// not raised legs. Including them here can invert an idle panel.
		for _, y := range [3]float32{.10, -.045, -c.length} {
			if p, ok := skirtSlice(a, b, y); ok {
				t := (y - a[1]) / (b[1] - a[1])
				restY := c.bind[e[0]][1] + t*(c.bind[e[1]][1]-c.bind[e[0]][1])
				if y > -.045 && restY >= c.center[1]-.08 {
					continue
				}
				c.legs = append(c.legs, p)
			}
		}
	}
	for i := range c.sectors {
		s := &c.sectors[i]
		s.push = 0
		for _, p := range c.waist {
			s.push = max(s.push, dot(p, s.out)+.017-s.rim)
		}
		// The belt is sewn to the pelvis. A knee passing at belt height
		// cannot enlarge it; allow only a small seam allowance.
		s.push = min(.012, s.push)
		s.angle = 0
		for _, p := range c.legs {
			// A raised knee can be ABOVE the hinge. In that case the
			// panel must fold past horizontal, not move the belt forwards.
			offset := dot(p, s.out) - s.rim - s.push + c.contactMargin
			side := p[0]*s.out[2] - p[2]*s.out[0]
			// Only the panel over the contacting thigh needs its full
			// deflection. Fade across the edge rather than tipping the
			// whole front and both side panels on every high step.
			const contactWidth = .11
			if offset <= 0 || side*side >= contactWidth*contactWidth || p[1] > 0 && offset < .010 {
				continue
			}
			angle := float32(math.Atan2(float64(offset), float64(-p[1])))
			weight := min(1, (contactWidth-float32(math.Abs(float64(side))))/.035)
			weight = weight * weight * (3 - 2*weight)
			s.angle = max(s.angle, weight*min(.75*math.Pi, angle))
		}
	}
	for i := range c.bodyFaces {
		face := &c.bodyFaces[i]
		a, b, d := c.local[face.indices[0]], c.local[face.indices[1]], c.local[face.indices[2]]
		for k := range a {
			face.lo[k] = min(a[k], b[k], d[k])
			face.hi[k] = max(a[k], b[k], d[k])
		}
	}
	// A raised knee can contact the middle of a panel before its corners.
	// Reserve that extra space only as the leg rises into the skirt.
	hemClearance := .012 + .047*min(1, max(0, (legLift-.12)/.04))
	for i, p := range cloth {
		local := inv.point(p)
		offset := [3]float32{local[0] - c.center[0], 0, local[2] - c.center[2]}
		radius := float32(math.Sqrt(float64(dot(offset, offset))))
		if radius < .04 {
			continue // hidden cap inside the belt
		}
		at := math.Atan2(float64(offset[0]), float64(offset[2]))*skirtSectors/(2*math.Pi) + skirtSectors
		idx := int(at)
		t := float32(at - float64(idx))
		a, b := c.sectors[idx%skirtSectors], c.sectors[(idx+1)%skirtSectors]
		rim := a.rim + t*(b.rim-a.rim)
		extra := a.push + t*(b.push-a.push)
		drop := c.center[1] - local[1]
		angle := float64(a.angle + t*(b.angle-a.angle))
		var previous, bentRadius, bentDrop float64
		if drop > .005 {
			// The free cloth can already be farther out due to the spring.
			x := radius - rim
			previous = math.Atan2(float64(x), float64(drop))
			if previous < angle {
				sin, cos := math.Sincos(angle)
				reach := math.Hypot(float64(x), float64(drop))
				bentRadius, bentDrop = reach*sin, reach*cos
				extra += float32(bentRadius) - x
				local[1] = c.center[1] - float32(bentDrop)
			}
		}
		// The side above a lifted thigh rides up a little; its waist
		// circumference stays fitted even at the top of the tucked jump.
		local[1] += .04 * float32(max(0, min(1, (angle-.9)/.7)))
		local[0] += extra * offset[0] / radius
		local[2] += extra * offset[2] / radius
		bent := drop > .005 && previous < angle
		var sag float32
		if c.fittedHip && bent {
			// A short panel can rest against the hip halfway down, yet
			// its free hem is still far from the thigh. Let it hang back
			// inward as well as down, bounded by the posed skin below it.
			rest := difference(c.rest[i], c.center)
			restRadius := math.Hypot(float64(rest[0]), float64(rest[2]))
			inward := max(0, radius+extra-float32(restRadius))
			down := max(0, local[1]-c.rest[i][1])
			travel := float32(math.Hypot(float64(inward), float64(down)))
			if travel > 0 {
				fraction := c.freeTravel(local, travel, hemClearance) / travel
				inward *= fraction
				sag = down * fraction
				local[0] -= inward * offset[0] / radius
				local[2] -= inward * offset[2] / radius
				bentRadius -= float64(inward)
			}
		} else {
			sag = c.hemSag(local, c.rest[i][1])
		}
		local[1] -= sag
		if bent {
			// Rotate the authored normal with the draped panel, including
			// normals on its inside face.
			sn, cs := math.Sincos(math.Atan2(bentRadius, bentDrop+float64(sag)) - previous)
			n := inv.direction(normals[i])
			radial := (n[0]*offset[0] + n[2]*offset[2]) / radius
			change := radial*(float32(cs)-1) - n[1]*float32(sn)
			n[0] += change * offset[0] / radius
			n[2] += change * offset[2] / radius
			n[1] = radial*float32(sn) + n[1]*float32(cs)
			normals[i] = anchor.direction(n)
		}
		cloth[i] = anchor.point(local)
	}
}

// The part resting on a knee stays supported. A free corner can hang
// back toward its rest height. Distance to the skin's bounding boxes
// underestimates the available room and varies continuously at seams.
func (c *skirtContact) hemSag(p [3]float32, restY float32) float32 {
	const clearance, fraction = .036, .60
	maxSag := min(p[1]-restY, .6*(c.center[1]-restY-.035))
	if maxSag <= 0 {
		return 0
	}
	return fraction * c.freeTravel(p, maxSag/fraction, clearance)
}

func (c *skirtContact) freeTravel(p [3]float32, travel, clearance float32) float32 {
	for k := range p {
		p[k] -= c.center[k]
	}
	limit := travel + clearance
	nearest := limit * limit
	for i := range c.bodyFaces {
		face := &c.bodyFaces[i]
		// A gap of at least limit on any axis cannot shorten the travel.
		// The vertical test rules out most faces above a skirt vertex.
		if face.lo[1]-p[1] >= limit || p[1]-face.hi[1] >= limit ||
			face.lo[0]-p[0] >= limit || p[0]-face.hi[0] >= limit ||
			face.lo[2]-p[2] >= limit || p[2]-face.hi[2] >= limit {
			continue
		}
		var distance float32
		for k, x := range p {
			gap := max(0, face.lo[k]-x, x-face.hi[k])
			distance += gap * gap
		}
		nearest = min(nearest, distance)
		if nearest <= clearance*clearance {
			return 0
		}
	}
	return min(travel, float32(math.Sqrt(float64(nearest)))-clearance)
}
