package main

import (
	"math"
	"math/rand/v2"
	"testing"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestViewVolume(t *testing.T) {
	rng := rand.New(rand.NewPCG(603, 422))
	for _, aspect := range []float32{.65, .889, 1, 16. / 9, 2.37} {
		for _, fov := range []float32{35, 60, 105} {
			for _, pitch := range []float32{-1.4, 0, .84} {
				eye := rl.Vector3{X: 100, Y: 36, Z: -42}
				dir := rl.Vector3Normalize(rl.Vector3{X: -.45, Y: pitch, Z: .7})
				cam := rl.NewCamera3D(eye, rl.Vector3Add(eye, dir), up, fov, rl.CameraPerspective)
				projection := rl.MatrixPerspective(fov*math.Pi/180, aspect, .01, 1000)
				v := cameraVolume(cam, projection)
				right := rl.Vector3Normalize(rl.Vector3CrossProduct(dir, up))
				vertical := rl.Vector3CrossProduct(right, dir)
				if !v.outside(rl.Vector3Subtract(eye, rl.Vector3Scale(dir, 12)), 5) || !v.outside(rl.Vector3Add(eye, rl.Vector3Scale(right, 100)), 5) {
					t.Fatal("model behind or to side not culled", v)
				}
				for range 1000 {
					depth := rng.Float32()*300 + .2
					p := rl.Vector3Add(eye, rl.Vector3Scale(dir, depth))
					p = rl.Vector3Add(p, rl.Vector3Scale(right, depth*(2*rng.Float32()-1)/projection.M0))
					p = rl.Vector3Add(p, rl.Vector3Scale(vertical, depth*(2*rng.Float32()-1)/projection.M5))
					delta := rl.Vector3{X: rng.Float32()*10 - 5, Y: rng.Float32()*10 - 5, Z: rng.Float32()*10 - 5}
					if v.outside(rl.Vector3Add(p, delta), rl.Vector3Length(delta)+.01) {
						t.Fatal("sphere contains visible point", aspect, fov, pitch, p)
					}
				}
			}
		}
	}
}

func TestV292FighterVolume(t *testing.T) {
	withPracticeHeroes(t, []int{0, 1, 2, 3, 4}, func(t *testing.T, s *scene) {
		if err := s.actor.prepareChaos(s.shader); err != nil {
			t.Fatal(err)
		}
		for _, g := range []*geometry{s.actor, s.actor.chaosForm} {
			play := g.motion.play
			start := play.Name()
			samples := 0
			maxSq := float32(0)
			var radius float32
			var clip string
			track := func(p rl.Vector3, transform rl.Matrix) {
				v := rl.Vector3Transform(p, transform)
				if rl.Vector3DistanceSqr(v, up) > radius*radius {
					t.Fatalf("pose clipped at %s %.3fs, point %v, radius %.3f", play.Name(), g.motion.time, v, radius)
				}
				if d := rl.Vector3DistanceSqr(v, up); d > maxSq {
					maxSq, clip = d, play.Name()
				}
			}
			for {
				steps := max(8, int(math.Ceil(30*play.LastFrameTime())))
				for i := range steps + 1 {
					samples++
					g.motion.time = play.LastFrameTime() * float64(i) / float64(steps)
					play.Sample(g.motion.time)
					g.motion.drawRadius = 0
					radius = g.poseRadius()
					for _, p := range play.Positions {
						track(rl.Vector3{X: p[0], Y: p[1], Z: p[2]}, g.model.Transform)
					}
					g.eachActorModel(func(model rl.Model) {
						if model.Meshes == g.model.Meshes {
							return
						}
						for _, mesh := range model.GetMeshes() {
							for _, p := range unsafe.Slice((*rl.Vector3)(unsafe.Pointer(mesh.Vertices)), mesh.VertexCount) {
								track(p, model.Transform)
							}
						}
					})
				}
				play.Next(1)
				if play.Name() == start {
					break
				}
			}
			t.Logf("%d poses, maximum reach %.3f m at %s, bound %.3f", samples, math.Sqrt(float64(maxSq)), clip, float32(fighterRadius))
			if r := float32(fighterRadius); maxSq > r*r {
				t.Errorf("model exceeds visibility bound at %s", clip)
			}
		}
	})
}
