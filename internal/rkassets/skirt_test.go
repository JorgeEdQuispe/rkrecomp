package rkassets

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const ninjaChaos = "modelssv/players/ninja/chaos/ninja.smc"

// Check the rendered panel triangles against the rendered legs, independently
// of the contact model. A moving hem can still let the knee poke through it.
func TestV292NinjaSkirtClearance(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires v292 ninja costume")
	}
	file, err := os.Open(filepath.Join(dir, "ModelsSV.xfs"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		t.Fatal(err)
	}
	pack, err := OpenXFS2(file, info.Size())
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"body_01", "body_02"} {
		t.Run(body, func(t *testing.T) {
			path := "modelssv/players/ninja/standard/01_body/" + body + "/ninja.smc"
			parts, err := pack.ReadCostume(path)
			if err != nil {
				t.Fatal(err)
			}
			checkNinjaSkirt(t, pack, path, parts)
		})
	}
	t.Run("chaos_body_02", func(t *testing.T) {
		parts, err := pack.ReadChaosCostume(ninjaChaos, RedNinjaBody, ArmorSet{})
		if err != nil {
			t.Fatal(err)
		}
		checkNinjaSkirt(t, pack, ninjaChaos, parts)
	})
}

func checkNinjaSkirt(t *testing.T, pack *XFS2, path string, parts []CostumePart) {
	play, err := pack.NewPlayback(path, parts)
	if err != nil {
		t.Fatal(err)
	}
	var legs, panels [][3]int
	// The top rim is attached to Armor_D. A clearance test alone can
	// pass by blowing the entire waistband out around a raised shin.
	var rim []int
	var belt *Mesh
	beltStart := 0
	anchor := "Armor_D"
	hinge, _ := play.BonePose(anchor)
	center := bindMatrix(hinge).point([3]float32{})
	for _, tri := range parts[0].Mesh.Triangles {
		leg := false
		for _, w := range parts[0].Mesh.Weights[tri[0]] {
			b := parts[0].Mesh.BoneNames[w.bone]
			leg = leg || b == "Pelvis" || strings.HasSuffix(b, "_Thigh") || strings.HasSuffix(b, "_Calf")
		}
		if leg {
			legs = append(legs, tri)
		}
	}
	offset := 0
	for _, part := range parts {
		if part.skirtCenter != nil {
			center, anchor = *part.skirtCenter, part.rootAttachment
		}
		if part.rootAttachment == "Armor_D" || part.skirtCenter != nil {
			belt, beltStart = part.Mesh, offset
			for i, p := range belt.Positions {
				if p[1] >= center[1]-.004 {
					rim = append(rim, i)
				}
			}
			for _, tri := range part.Mesh.Triangles {
				panel := false
				for _, i := range tri {
					for _, w := range part.Mesh.Weights[i] {
						panel = panel || isFlexJoint(part.Mesh.BoneNames[w.bone])
					}
				}
				if panel {
					panels = append(panels, [3]int{tri[0] + offset, tri[1] + offset, tri[2] + offset})
				}
			}
		}
		offset += len(part.Mesh.Positions)
	}
	if len(legs) == 0 || len(panels) == 0 || len(rim) == 0 {
		t.Fatal("missing skirt, belt or legs")
	}
	clips := []string{"Katana_Stand", "Guard", "Katana_MoveForward", "Jump", "Swing_Jumping"}
	if path == ninjaChaos {
		clips = append(clips, "Swing_1", "Swing_2", "Swing_3")
	} else {
		clips = append(clips, "Shuriken_Stand", "Shuriken_MoveForward")
	}
	for _, clip := range clips {
		if !play.Select(clip) {
			t.Fatal(clip)
		}
		play.Sample(0)
		walking := strings.HasSuffix(clip, "_MoveForward")
		frames := 60
		if walking {
			frames = 120
		}
		for frame := range frames {
			at := float64(frame) / 60
			var pos [3]float32
			clipTime := min(at, play.LastFrameTime())
			if walking {
				pos[2] = -7 * float32(at)
				clipTime = at // loop through both raised knees at ground speed
			}
			if clip == "Jump" || clip == "Swing_Jumping" {
				pos[1] = float32(max(0, 9.8*at-10*at*at))
			}
			play.SampleActor(clipTime, 1./60, pos, 0)
			toBind := play.bones[play.boneIDs[anchor]].delta.inverseRigid()
			if walking {
				// A knee may lift the cloth immediately above it, but
				// must not lift the whole front edge across the belt.
				var drop, restDrop float32
				for i, p := range belt.Positions {
					if center[1]-p[1] > .17 && p[2] < center[2]-.08 {
						restDrop += center[1] - p[1]
						drop += center[1] - toBind.point(play.Positions[beltStart+i])[1]
					}
				}
				if restDrop == 0 || drop < .18*restDrop {
					t.Fatalf("%s frame %d: front hem hangs %.1f%% of its rest length", clip, frame, 100*drop/restDrop)
				}
			}
			if strings.HasSuffix(clip, "_Stand") || clip == "Guard" {
				var radiusSum float64
				var hemVertices int
				for i, rest := range belt.Positions {
					// In a grounded stance all four panels should hang
					// down, even if there is skin above their hinge.
					drop := center[1] - rest[1]
					if drop > .17 {
						p := toBind.point(play.Positions[beltStart+i])
						if center[1]-p[1] < .55*drop {
							t.Fatalf("%s frame %d: hem %d lifted while standing", clip, frame, i)
						}
						radiusSum += math.Hypot(float64(p[0]-center[0]), float64(p[2]-center[2]))
						hemVertices++
					}
				}
				// A low hem can still float out sideways. In the v292 Chaos
				// idle the short skirt should sit near the two fitted thighs.
				if path == ninjaChaos && clip == "Katana_Stand" && radiusSum > .22*float64(hemVertices) {
					t.Fatalf("%s frame %d: average hem radius %.3f", clip, frame, radiusSum/float64(hemVertices))
				}
			}
			for _, i := range rim {
				p := toBind.point(play.Positions[beltStart+i])
				rest := belt.Positions[i]
				if math.Hypot(float64(p[0]-rest[0]), float64(p[2]-rest[2])) > .015 || math.Abs(float64(p[1]-rest[1])) > .042 {
					t.Fatalf("%s frame %d: waistband detached at %d", clip, frame, i)
				}
			}
			if frame%4 != 0 {
				continue
			}
			for _, panel := range panels {
				for _, leg := range legs {
					for j := range 3 {
						if edgePiercesPanel(play.Positions, panel, j, leg) || edgePiercesPanel(play.Positions, leg, j, panel) {
							t.Fatalf("%s frame %d: leg %v intersects skirt %v", clip, frame, leg, panel)
						}
					}
				}
			}
		}
	}
}

func edgePiercesPanel(points [][3]float32, edge [3]int, i int, face [3]int) bool {
	sub := func(a, b [3]float32) [3]float32 { return [3]float32{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }
	start := points[edge[i]]
	dir := sub(points[edge[(i+1)%3]], start)
	a := points[face[0]]
	u, v := sub(points[face[1]], a), sub(points[face[2]], a)
	h := cross(dir, v)
	det := dot(u, h)
	if det > -1e-9 && det < 1e-9 {
		return false
	}
	s := sub(start, a)
	q := cross(s, u)
	x, y, t := dot(s, h)/det, dot(dir, q)/det, dot(v, q)/det
	return x >= 0 && y >= 0 && x+y <= 1 && t > 0 && t < 1
}
