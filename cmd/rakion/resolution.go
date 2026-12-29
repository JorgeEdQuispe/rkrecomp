package main

import (
	"fmt"
	"slices"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type qualityMode struct {
	percent, goal int
	label         string
}

var sceneQualities = [...]qualityMode{
	{50, 0, "Baja  ·  50%"},
	{75, 0, "Media  ·  75%"},
	{100, 0, "Alta  ·  100%"},
	{100, 60, "Auto  ·  60 FPS"},
	{100, 100, "Auto  ·  100 FPS"},
}

func (p displaySettings) qualityIndex() int {
	fixed := 2
	for i, opt := range sceneQualities {
		if opt.goal != 0 && p.TargetFPS == opt.goal {
			return i
		}
		if opt.goal == 0 && p.Quality == opt.percent {
			fixed = i
		}
	}
	// Ignore an unrecognized target, keeping an existing fixed setting.
	return fixed
}

func (p *displaySettings) selectQuality(step int) {
	opt := sceneQualities[cycleIndex(p.qualityIndex(), step, len(sceneQualities))]
	p.Quality, p.TargetFPS = opt.percent, opt.goal
}

// One controller per window. Measure the complete simulation and all
// viewports together, including the GPU queue wait but excluding the
// frame limiter. It only changes the internal 3D target, never the HUD,
// camera, input sampling, timestep, or the user's saved resolution.
type sceneResolution struct {
	started                          time.Time
	goal, percent, floor, skip, fast int
	samples                          [5]time.Duration
	n                                int
}

func (r *sceneResolution) begin(goal, w, h int) {
	if goal == 0 {
		if r.goal != 0 {
			*r = sceneResolution{}
		}
		return
	}
	// Try to preserve at least 640x360 across the window. Share the
	// scale between panels, including the three-player layout.
	floor := 5 * min(20, max(10, (640*20+w-1)/max(w, 1), (360*20+h-1)/max(h, 1)))
	if goal != r.goal || floor != r.floor {
		*r = sceneResolution{goal: goal, floor: floor, percent: 100, skip: 2}
	}
	r.started = time.Now()
}

func (r *sceneResolution) measure(cost time.Duration) {
	if r.goal == 0 || cost <= 0 || cost > 150*time.Millisecond {
		return
	}
	if r.skip > 0 {
		r.skip--
		return
	}
	// Some drivers alternate a fast submit with a long queue wait.
	// Use pairs and reject the single worst pair (uploads, window moves).
	if r.n%2 == 0 {
		r.samples[r.n/2] = cost
	} else {
		r.samples[r.n/2] += cost
	}
	r.n++
	if r.n < 2*len(r.samples) {
		return
	}
	r.n = 0
	slices.Sort(r.samples[:])
	budget := time.Second / time.Duration(r.goal)
	load := float64(r.samples[3]) / float64(2*budget)
	next := r.percent
	switch {
	case load > .92:
		next -= 5
		if load > 1.04 {
			next -= 5
		}
		if load > 1.22 {
			next -= 5
		}
		if load > 1.5 {
			next -= 5
		}
		r.fast = 0
	case load < .71:
		r.fast++
		// Recover conservatively to avoid oscillation at transitions.
		if r.fast >= 10 {
			next += 5
			r.fast = 0
		}
	default:
		r.fast = 0
	}
	if next = max(r.floor, min(100, next)); next != r.percent {
		r.percent, r.skip = next, 2
	}
}

func (r *sceneSurface) quality(p displaySettings) int {
	if p.TargetFPS > 0 && r.resolution.goal > 0 {
		return r.resolution.percent
	}
	return p.Quality
}

func (r *sceneSurface) fpsText() string {
	text := fmt.Sprintf("%d FPS", rl.GetFPS())
	if r.resolution.goal > 0 {
		text += fmt.Sprintf("  ·  %d%%", r.resolution.percent)
	}
	return text
}
