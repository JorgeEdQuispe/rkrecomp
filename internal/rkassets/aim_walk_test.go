package rkassets

import (
	"math"
	"testing"
)

// Measure actual ankles against the moving base pose, not the requested
// foot targets. A toe already off the floor in the source animation should
// not make an entire sliding stride look like a lifted step.
func TestV292AimStepClearance(t *testing.T) {
	pack := movementTestPack(t)
	// Base pace while aiming. The ninja uses a separate running throw.
	for _, h := range []struct {
		id    string
		speed float32
	}{{"mage", .4875}, {"swordman", 1.05}, {"battlebow", .98}, {"blacksmith", 1.008}} {
		path := "modelssv/players/" + h.id + "/standard/01_body/body_00/" + h.id + ".smc"
		player := func() *Playback {
			t.Helper()
			v, err := pack.NewPlayback(path, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !v.Select("Range_Standby") {
				t.Fatal(h.id, "missing aim pose")
			}
			return v
		}
		v, base := player(), player()
		for _, hz := range []int{30, 60, 120} {
			dt := float32(1) / float32(hz)
			for pattern, label := range []string{"directions", "pivot", "turn and walk", "stop and go"} {
				var pos [3]float32
				var yaw float64
				v.SampleGroundMotion(0, 1, pos, yaw, 0, GroundAim, [3]float32{}, 0)
				feet := [...]string{"L_Foot", "R_Foot"}
				var prev [2][3]float32
				for i, name := range feet {
					p, ok := v.BonePose(name)
					if !ok {
						t.Fatal(h.id, "missing", name)
					}
					prev[i] = bindMatrix(p).point([3]float32{})
				}
				var low, distance float32
				var plants [2]int
				for frame := range 16 * hz {
					sector := frame / (2 * hz)
					angle := float64([8]int{0, 2, 6, 3, 7, 1, 5, 4}[sector]) * math.Pi / 4
					speed := h.speed
					elapsed := float64(frame) * float64(dt)
					switch pattern {
					case 1:
						speed = 0
						yaw += float64(dt) * [8]float64{1.2, -1.2, 2.2, -2.2, 3.2, -3.2, 4.2, -4.2}[sector]
					case 2:
						yaw += float64(dt) * 2.6 * math.Cos(elapsed*1.2)
						angle -= yaw
					case 3:
						speed *= min(1, float32(math.Abs(math.Sin(elapsed*math.Pi)))*1.3)
					}
					step := [3]float32{float32(math.Sin(angle)) * dt * speed, 0, -float32(math.Cos(angle)) * dt * speed}
					pos = plusScaled(pos, step, 1)
					seconds := float64(frame+1) * float64(dt)
					base.Sample(seconds)
					landed := v.SampleGroundMotion(seconds, dt, pos, yaw, 0, GroundAim, step, 0)
					world := actorPlacement(pos, yaw)
					var supported bool
					for i, name := range feet {
						p, _ := v.BonePose(name)
						ref, _ := base.BonePose(name)
						foot := world.point(bindMatrix(p).point([3]float32{}))
						delta := difference(foot, prev[i])
						delta[1] = 0
						span := magnitude(delta)
						distance += span
						if foot[1]-ref[1][3] < .01 {
							low += span
							supported = true
						}
						if landed[i] {
							plants[i]++
						}
						prev[i] = foot
					}
					if !supported {
						t.Fatalf("%s %d Hz %s: both feet airborne at frame %d", h.id, hz, label, frame)
					}
				}
				if !(distance > 0 && low < distance*.25) || min(plants[0], plants[1]) == 0 {
					t.Fatalf("%s %d Hz %s: %.3f of %.3f m near floor, contacts %v", h.id, hz, label, low, distance, plants)
				}
				t.Logf("%s %d Hz %s: %.4f of %.4f m near floor, contacts %v", h.id, hz, label, low, distance, plants)
			}
		}
	}
}

// A release can happen halfway through a long recovery step. The elevated
// mesh must not move the hit volumes even for one frame of the transition.
func TestV292AimStepContacts(t *testing.T) {
	pack := movementTestPack(t)
	const path = "modelssv/players/battlebow/standard/01_body/body_00/battlebow.smc"
	v, err := pack.NewPlayback(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !v.Select("Range_Standby") {
		t.Fatal("missing aim pose")
	}
	const dt = 1.0 / 60
	step := [3]float32{0, 0, -.98 * dt}
	var pos [3]float32
	var raised string
	for i := 0; i < 120 && raised == ""; i++ {
		pos[2] += step[2]
		v.SampleGroundMotion(float64(i)*dt, dt, pos, 0, 0, GroundAim, step, 0)
		for _, name := range []string{"L_Foot", "R_Foot"} {
			mesh, _ := v.BonePose(name)
			hit, _ := v.ContactPose(name)
			if mesh[1][3] > hit[1][3]+.03 {
				raised = name
			}
		}
	}
	if raised == "" {
		t.Fatal("no recovery step with separate foot clearance")
	}
	var saved RecordedPose
	saved.Capture(v)
	foot, _ := v.BonePose(raised)
	support, _ := v.ContactPose(raised)

	// Start a second actor from the ground stance and blend both into
	// the same action. Hit detection must follow the grounded actor.
	base, err := pack.NewPlayback(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i, name := range v.boneNames {
		base.bones[i].global, _ = v.ContactPose(name)
	}
	base.current = v.current
	base.gait.sampled, base.gait.mode, base.gait.lastPos = true, GroundAim, pos
	for frame := range 24 {
		for _, actor := range []*Playback{v, base} {
			actor.SampleGroundMotion(float64(frame)*dt, dt, pos, .2, 0, GroundClip, [3]float32{}, 0)
		}
		for _, name := range []string{"L_Thigh", "L_Calf", "L_Foot", "R_Thigh", "R_Calf", "R_Foot", "R_Hand"} {
			hit, ok := v.ContactPose(name)
			ref, _ := base.BonePose(name)
			if !ok || hit != ref {
				t.Fatalf("frame %d: %s departed from the grounded pose", frame, name)
			}
		}
	}
	if !saved.Restore(v) {
		t.Fatal("failed to restore the step")
	}
	mesh, _ := v.BonePose(raised)
	hit, _ := v.ContactPose(raised)
	if mesh != foot || hit != support {
		t.Fatal("replay lost the contact pose or the visible foot")
	}
	v.Sample(0)
	mesh, _ = v.BonePose(raised)
	hit, _ = v.ContactPose(raised)
	if mesh != hit {
		t.Fatal("stale foot support after reset")
	}
}
