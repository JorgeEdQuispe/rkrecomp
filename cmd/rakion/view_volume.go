package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Only reject whole models beyond the sides or behind the camera. Read
// the active projection after BeginMode3D: a split view has a different
// aspect ratio from the window, including at odd resolutions.
type viewVolume struct {
	eye, forward, side, vertical rl.Vector3
	sideLength, verticalLength   float32
}

func cameraVolume(camera rl.Camera3D, projection rl.Matrix) viewVolume {
	if camera.Projection != rl.CameraPerspective || projection.M0 <= 0 || projection.M5 <= 0 || projection.M8 != 0 || projection.M9 != 0 {
		return viewVolume{}
	}
	f := rl.Vector3Normalize(rl.Vector3Subtract(camera.Target, camera.Position))
	right := rl.Vector3Normalize(rl.Vector3CrossProduct(f, camera.Up))
	if rl.Vector3LengthSqr(right) < .99 {
		return viewVolume{}
	}
	return viewVolume{
		eye: camera.Position, forward: f,
		side: rl.Vector3Scale(right, projection.M0), vertical: rl.Vector3Scale(rl.Vector3CrossProduct(right, f), projection.M5),
		sideLength:     float32(math.Sqrt(1 + float64(projection.M0*projection.M0))),
		verticalLength: float32(math.Sqrt(1 + float64(projection.M5*projection.M5))),
	}
}

func (v *viewVolume) outside(center rl.Vector3, radius float32) bool {
	if v.sideLength == 0 {
		return false
	}
	d := rl.Vector3Subtract(center, v.eye)
	z := rl.Vector3DotProduct(d, v.forward)
	return z < -radius || abs32(rl.Vector3DotProduct(d, v.side)) > z+radius*v.sideLength || abs32(rl.Vector3DotProduct(d, v.vertical)) > z+radius*v.verticalLength
}

// The golem's front grab moves the victim over ten metres from the
// actor origin. Keep this outer bound for distant models and for the
// transformed smith's flames, whose billboards extend past the mesh.
const fighterRadius = 12

func (v *viewVolume) fighter(pos rl.Vector3, actor *geometry) bool {
	center := rl.Vector3Add(pos, up)
	if !v.outside(center, 2) {
		return true
	}
	if v.outside(center, fighterRadius) {
		return false
	}
	return !v.outside(center, actor.poseRadius())
}

// Only measure a pose near a viewport edge, once across all split
// views. Include the stowed weapon, moving bow and nocked arrow. The
// radius about the vertical axis is invariant under the fighter's yaw.
// Flying weapons, trails and spells are drawn independently.
func (g *geometry) poseRadius() float32 {
	m := g.motion
	if m == nil || m.play == nil || g.armFire.ID != 0 {
		return fighterRadius
	}
	if m.drawRadius == 0 {
		var far float32
		g.previewPoints(0, -1, func(p rl.Vector3) {
			far = max(far, rl.Vector3DistanceSqr(p, up))
		})
		m.drawRadius = float32(math.Sqrt(float64(far))) + .35 // relief and aura
	}
	return m.drawRadius
}
