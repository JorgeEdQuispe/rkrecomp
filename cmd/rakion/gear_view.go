package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

// The body, helmet and both sets of paired armour can share a skeleton.
// Index original vertices by visible slot once, ignoring render-only
// midpoints on the edges (already bounded by the two endpoints).
func (a *geometry) indexGarments() {
	m := a.motion
	if m.garmentsIndexed {
		return
	}
	m.garmentsIndexed = true
	ids := meshMaterialIDs(a.model)
	first := 0
	for i, mesh := range a.model.GetMeshes() {
		end := first + int(mesh.VertexCount)
		slot := m.garmentSlots[ids[i]]
		if slot >= 0 {
			for _, index := range m.vertices[first:end] {
				if int(index) < len(m.play.Positions) {
					m.garmentVertices[slot] = append(m.garmentVertices[slot], int(index))
				}
			}
		}
		first = end
	}
	for i, v := range m.garmentVertices {
		slices.Sort(v)
		m.garmentVertices[i] = slices.Compact(v)
	}
}

func visitGearBox(b rl.BoundingBox, mat rl.Matrix, visit func(rl.Vector3)) {
	for _, x := range [2]float32{b.Min.X, b.Max.X} {
		for _, y := range [2]float32{b.Min.Y, b.Max.Y} {
			for _, z := range [2]float32{b.Min.Z, b.Max.Z} {
				visit(rl.Vector3Transform(rl.NewVector3(x, y, z), mat))
			}
		}
	}
}

// Return animated points relative to the feet. The stowed weapon is still
// visible on some classes, while others have no OFF socket for it.
func (a *geometry) previewPoints(facing float32, slot int, visit func(rl.Vector3)) {
	m := a.motion
	place := placedModel(a.model.Transform, rl.Vector3{}, facing)
	if slot < 0 {
		for _, p := range m.play.Positions {
			visit(rl.Vector3Transform(rl.NewVector3(p[0], p[1], p[2]), place))
		}
	} else if slot < rkassets.PrimarySkin {
		a.indexGarments()
		if vertices := m.garmentVertices[slot]; len(vertices) > 0 {
			for _, i := range vertices {
				p := m.play.Positions[i]
				visit(rl.Vector3Transform(rl.NewVector3(p[0], p[1], p[2]), place))
			}
		} else {
			joint := [...]string{"Helmet_D", "Armor_D", "L_Shoulder_D", "L_Forearm_D"}[slot]
			if p, ok := m.play.BonePose(joint); ok {
				visit(rl.Vector3Transform(rl.NewVector3(p[0][3], p[1][3], p[2][3]), place))
			} else {
				visit(rl.Vector3{Y: m.standingHeight * .58})
			}
		}
		return
	}
	for i, boxes := range a.weaponBounds {
		if slot >= 0 && slot != rkassets.PrimarySkin+i {
			continue
		}
		pose, ok := a.weaponPose(i)
		if !ok || len(boxes) == 0 {
			if slot >= 0 {
				a.previewPoints(facing, -1, visit)
				return
			}
			continue
		}
		mat := rl.MatrixMultiply(affineMatrix(pose), place)
		for _, b := range boxes {
			visitGearBox(b, mat, visit)
		}
		if moving := a.weaponMotions[i]; moving != nil {
			for _, p := range moving.play.Positions {
				visit(rl.Vector3Transform(rl.NewVector3(p[0], p[1], p[2]), mat))
			}
		}
	}
	if slot < 0 || slot == rkassets.SecondarySkin {
		if arrow, ok := a.heldArrowPose(); ok {
			visitGearBox(rl.GetModelBoundingBox(a.arrow), rl.MatrixMultiply(arrow, place), visit)
		}
	}
}

type gearFraming struct {
	mesh    uint32
	slot    int
	u, v, d float32
}

// Project the current body, armor and weapons into a viewport whose
// four edges can reserve different amounts of space for the interface.
func (a *geometry) projectPose(facing float32, slot int, dir rl.Vector3, left, right, top, bottom float32) (labShot, rl.Vector3, rl.Vector3) {
	x := rl.Vector3Normalize(rl.Vector3CrossProduct(up, dir))
	y := rl.Vector3CrossProduct(dir, x)
	b := labShot{left: 1e9, right: -1e9, bottom: 1e9, top: -1e9, depth: -1e9}
	a.previewPoints(facing, slot, func(p rl.Vector3) {
		u, v, d := rl.Vector3DotProduct(p, x), rl.Vector3DotProduct(p, y), rl.Vector3DotProduct(p, dir)
		b.left = min(b.left, u-left*d)
		b.right = max(b.right, u+right*d)
		b.bottom = min(b.bottom, v-bottom*d)
		b.top = max(b.top, v+top*d)
		b.depth = max(b.depth, d)
	})
	return b, x, y
}

// Fit the asymmetric part of the viewport to the left of the item list.
// For any animated point (u,v,d), eye.x is in [u-right*(z-d),
// u+left*(z-d)]. Intersect the bounds before positioning the camera.
// A rotation around the feet compensates for the off-centre projection.
func (f *gearFraming) camera(a *geometry, pos rl.Vector3, facing float32, slot int, yaw float64, aspect, dt float32) rl.Camera3D {
	const fov = 38
	slope := float32(math.Tan(fov * math.Pi / 360))
	left, right, top, bottom := slope*aspect*.941, -slope*aspect*.19, slope*.76, slope*.75
	if slot >= 0 {
		left -= slope * aspect * .053
		right -= slope * aspect * .053
		top -= .026
		bottom -= .026
	}
	dir := cameraDirection(yaw-math.Atan(float64(left-right)/2), .088)
	b, x, y := a.projectPose(facing, slot, dir, left, right, top, bottom)
	near := float32(1.15)
	if slot >= 0 {
		near = .72
	}
	depth := max((b.right-b.left)/(left+right), (b.top-b.bottom)/(top+bottom), b.depth+near)
	id := a.model.GetMeshes()[0].VaoID
	blend := float32(1)
	if f.mesh == id && f.slot == slot && f.d > 0 {
		blend = 1 - float32(math.Exp(-float64(dt)*13))
	}
	f.mesh, f.slot = id, slot
	// Slowly approach the piece when there is extra room, but never let
	// inertia move a freshly drawn bow or the tip of the maul out of frame.
	f.d = max(depth, f.d+(depth*1.044-f.d)*blend)
	center := func(lo, hi, prev float32) float32 {
		aim := (lo + hi) * .5
		return max(lo, min(hi, prev+(aim-prev)*blend))
	}
	f.u = center(b.right-right*f.d, b.left+left*f.d, f.u)
	f.v = center(b.top-top*f.d, b.bottom+bottom*f.d, f.v)
	target := rl.Vector3Add(pos, rl.Vector3Add(rl.Vector3Scale(x, f.u), rl.Vector3Scale(y, f.v)))
	eye := rl.Vector3Add(target, rl.Vector3Scale(dir, f.d))
	return rl.NewCamera3D(eye, target, up, fov, rl.CameraPerspective)
}
