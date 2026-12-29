package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const damageLife = .82

// Anchors survive target removal, practice HP resets and switches of target.
type damageMark struct {
	point       rl.Vector3
	amount      int
	left, drift float32
}
type damageFeed struct {
	marks    []damageMark
	sequence uint32
}

func (f *damageFeed) record(p rl.Vector3, amount int) {
	if amount <= 0 {
		return
	}
	if len(f.marks) >= 32 {
		copy(f.marks, f.marks[1:])
		f.marks = f.marks[:31]
	}
	drift := [3]float32{0, -18, 18}[f.sequence%3]
	f.sequence++
	f.marks = append(f.marks, damageMark{p, amount, damageLife, drift})
}
func (f *damageFeed) advance(dt float32) {
	out := f.marks[:0]
	for _, m := range f.marks {
		m.left -= dt
		if m.left > 0 {
			out = append(out, m)
		}
	}
	f.marks = out
}
func (d *encounter) hudHeight() float32 {
	if d.motion != nil && d.motion.standingHeight > 0 {
		return d.motion.standingHeight
	}
	return d.foe().height
}
func (d *encounter) hitAnchor() rl.Vector3 {
	return rl.Vector3Add(d.pos, rl.Vector3{Y: d.hudHeight() * .7})
}

// Cull behind-camera and offscreen anchors before testing wall occlusion.
func (s *scene) hudProjection(point rl.Vector3, cam rl.Camera3D, scale float32, w, h int32) (rl.Vector2, bool) {
	ray := rl.Vector3Subtract(point, cam.Position)
	if rl.Vector3DotProduct(ray, rl.Vector3Subtract(cam.Target, cam.Position)) <= 0 {
		return rl.Vector2{}, false
	}
	p := rl.Vector2Scale(s.projectView(point, cam), 1/scale)
	if p.X < 0 || p.X >= float32(w) || p.Y < 0 || p.Y >= float32(h) {
		return p, false
	}
	dist := rl.Vector3Length(ray)
	return p, !s.level.cameraBlocked(cam.Position, rl.Vector3Scale(ray, 1/dist), dist-.1)
}
func (s *scene) drawDamageMarks(f *damageFeed, cam rl.Camera3D, scale float32, w, h int32) {
	for _, m := range f.marks {
		p, ok := s.hudProjection(m.point, cam, scale, w, h)
		if !ok {
			continue
		}
		t := 1 - m.left/damageLife
		size := int32(24 + 9*max(0, 1-t*4))
		text := fmt.Sprint(m.amount)
		x := int32(p.X+m.drift*(.4+t)) - textWidth(text, size)/2
		y := int32(p.Y - 12 - 39*t)
		a := min(1, m.left*5)
		edge := rl.Fade(rl.Black, a)
		for _, d := range [...][2]int32{{-2, 0}, {2, 0}, {0, -2}, {0, 2}} {
			uiText(text, x+d[0], y+d[1], size, edge)
		}
		uiText(text, x, y, size, rl.Fade(rl.NewColor(255, 226, 119, 255), a))
	}
}

type labelBounds struct{ left, top, right, bottom int32 }

func (b labelBounds) overlaps(c labelBounds) bool {
	return b.left < c.right && b.right > c.left && b.top < c.bottom && b.bottom > c.top
}

// Place the focus first. Keep a second or third label near the same head
// readable, then omit excess labels instead of pointing at unrelated actors.
type overheadLayout struct {
	used [64]labelBounds
	n    int
}

// Shared doors and lifts often put several heads at the same pixel.
// Keep their short player markers side by side and leave the sight clear.
func (l *overheadLayout) partyMarker(x, y, w, h int32) (int32, int32, bool) {
	if l.n == len(l.used) {
		return 0, 0, false
	}
	x = max(36, min(w-36, x))
	y = max(113, min(h-142, y-14))
	for _, dy := range [...]int32{0, -22, 22} {
		for _, dx := range [...]int32{0, -68, 68, -136, 136} {
			cx, cy := x+dx, y+dy
			box := labelBounds{cx - 33, cy - 10, cx + 33, cy + 10}
			if box.left < 2 || box.right > w-2 || box.top < 102 || box.bottom > h-131 {
				continue
			}
			clear := true
			for _, prev := range l.used[:l.n] {
				if box.overlaps(prev) {
					clear = false
					break
				}
			}
			if clear {
				l.used[l.n] = box
				l.n++
				return cx, cy, true
			}
		}
	}
	return 0, 0, false
}

func (l *overheadLayout) place(cx, bar, width, size, screen int32) (int32, int32, bool) {
	half := (width+1)/2 + 3
	cx = max(half, min(screen-half, cx))
	base := bar + 6
	bottom := base
	for bottom >= base-60 && bottom >= size+14 {
		box := labelBounds{cx - half, bottom - size - 13, cx + half, bottom}
		if l == nil {
			return cx, bottom - 6, true
		}
		if l.n == len(l.used) {
			break
		}
		for _, other := range l.used[:l.n] {
			if box.overlaps(other) {
				bottom = min(bottom, other.top-2)
			}
		}
		if bottom == box.bottom {
			l.used[l.n] = box
			l.n++
			return cx, bottom - 6, true
		}
	}
	return 0, 0, false
}

func (s *scene) drawOverhead(head rl.Vector3, name string, hp, total int, friendly, focus bool, cam rl.Camera3D, scale float32, w, h int32, labels *overheadLayout) {
	if hp <= 0 {
		return
	}
	p, ok := s.hudProjection(head, cam, scale, w, h)
	if !ok {
		return
	}
	dist := rl.Vector3Distance(cam.Position, head)
	width := int32(60 - min(float32(23), dist*.38))
	size := int32(14 - min(float32(3), dist*.05))
	if focus {
		width += 6
	}
	nameWidth := textWidth(name, size)
	cx, y, ok := labels.place(int32(p.X), int32(p.Y)-8, max(nameWidth, width), size, w)
	if !ok {
		return
	}
	x := cx - width/2
	color := rl.NewColor(230, 78, 64, 255)
	if friendly {
		color = rl.SkyBlue
	}
	rl.DrawRectangle(x-1, y-1, width+2, 6, hudWell)
	fill := int32(math.Ceil(float64(width*int32(min(hp, total))) / float64(max(1, total))))
	rl.DrawRectangleGradientV(x, y, fill, 4, color, rl.ColorBrightness(color, -.32))
	for i := int32(1); i < 5; i++ {
		rl.DrawRectangle(x+i*width/5, y, 1, 4, rl.Fade(hudWell, .78))
	}
	tint := ink
	if focus {
		tint = gold
	}
	hudInscription(name, cx-nameWidth/2, y-size-5, size, tint)
}
