package main

import (
	"slices"
	"testing"
	"time"
)

func TestLinuxWindowBackends(t *testing.T) {
	for _, tc := range []struct {
		requested, wayland, x11 string
		want                    []string
	}{
		{"", "", "", nil},
		{"", "wayland-0", "", []string{"wayland"}},
		{"", "", ":99", []string{"x11"}},
		{"", "wayland-0", ":99", []string{"wayland", "x11"}},
		{"auto", "", ":99", []string{"x11"}},
		{"x11", "wayland-0", ":99", []string{"x11"}},
		{"wayland", "wayland-0", ":99", []string{"wayland"}},
		{"drm", "", "", []string{"drm"}},
	} {
		t.Setenv("RAYLIB_PLATFORM", tc.requested)
		t.Setenv("WAYLAND_DISPLAY", tc.wayland)
		t.Setenv("DISPLAY", tc.x11)
		if got := linuxWindowBackends(); !slices.Equal(got, tc.want) {
			t.Errorf("platform %q, Wayland %q, X11 %q: got %v, want %v", tc.requested, tc.wayland, tc.x11, got, tc.want)
		}
	}
}

func TestQualitySettings(t *testing.T) {
	dir := t.TempDir()
	p := loadDisplaySettings(dir)
	if p.TargetFPS != 0 || p.Quality != 100 {
		t.Fatalf("unexpected default %+v", p)
	}
	for _, step := range []int{1, -1} {
		for n := 0; n < len(sceneQualities); n++ {
			prev := p.qualityIndex()
			if err := changeDisplaySetting(&p, &scene{}, dir, qualityOption, step); err != nil {
				t.Fatal(err)
			}
			p = loadDisplaySettings(dir)
			want := sceneQualities[cycleIndex(prev, step, len(sceneQualities))]
			if p.Quality != want.percent || p.TargetFPS != want.goal {
				t.Fatalf("wanted %v, loaded %v", want, p)
			}
		}
	}
	for _, tc := range []struct{ percent, goal, want, target int }{
		{0, 0, 100, 0}, {75, 50, 75, 0}, {32, -1, 100, 0}, {50, 60, 100, 60}, {75, 100, 100, 100},
	} {
		p.Quality, p.TargetFPS = tc.percent, tc.goal
		if err := p.save(dir); err != nil {
			t.Fatal(err)
		}
		p = loadDisplaySettings(dir)
		if p.Quality != tc.want || p.TargetFPS != tc.target {
			t.Fatalf("normalize %+v, got %d @%d", tc, p.Quality, p.TargetFPS)
		}
	}
}

func TestSceneResolution(t *testing.T) {
	const ms = time.Millisecond
	var surface sceneSurface
	p := displaySettings{Quality: 100, TargetFPS: 60}
	test := func(n int, a, b time.Duration) {
		t.Helper()
		for i := 0; i < n; i++ {
			surface.resolution.begin(p.TargetFPS, 1920, 1080)
			// All local views rendered within one frame have the same
			// quality. A fixed menu preview ignores the ongoing sample.
			q := surface.quality(p)
			if q < 50 || q > 100 || q%5 != 0 || surface.quality(displaySettings{Quality: 75}) != 75 {
				t.Fatalf("bad quality %d", q)
			}
			if i%2 == 0 {
				surface.resolution.measure(a)
			} else {
				surface.resolution.measure(b)
			}
		}
	}
	test(102, 26*ms, 2*ms)
	surface.resolution.measure(95 * ms)
	test(9, 14*ms, 14*ms)
	if surface.quality(p) != 100 {
		t.Fatal("paired frames or one upload lowered the quality")
	}
	test(10, 18*ms, 18*ms)
	if surface.quality(p) != 90 {
		t.Fatalf("slow frame adaptation: %+v", surface.resolution)
	}
	test(300, 14*ms, 14*ms)
	if surface.quality(p) != 90 {
		t.Fatal("target oscillated")
	}
	test(260, 9*ms, 9*ms)
	if surface.quality(p) != 100 {
		t.Fatal("did not recover")
	}
	p.TargetFPS = 100
	test(100, 22*ms, 22*ms)
	if surface.quality(p) != 50 {
		t.Fatal("did not reach lower bound")
	}
	if p.Quality != 100 {
		t.Fatal("sample changed saved preference")
	}
	surface.resolution.begin(0, 1920, 1080)
	if surface.resolution != (sceneResolution{}) || surface.quality(p) != 100 {
		t.Fatal("menu retained combat measurements")
	}
}

func TestSceneResolutionLimits(t *testing.T) {
	for _, size := range windowSizes {
		var r sceneResolution
		w, h := size[0], size[1]
		r.begin(60, w, h)
		for i := 0; i < 150; i++ {
			r.measure(50 * time.Millisecond)
		}
		if w*r.percent/100 < 640 || h*r.percent/100 < 360 || r.percent < 50 || r.percent > 100 {
			t.Fatalf("wrong minimum %v: %d", size, r.percent)
		}
		if r.percent > 50 && w*(r.percent-5)/100 >= 640 && h*(r.percent-5)/100 >= 360 {
			t.Fatalf("unused headroom %v: %d", size, r.percent)
		}
		var x, y int32
		for p := 50; p <= 100; p++ {
			a, b := receiverSize(int32(w*p/100), int32(h*p/100))
			if a < x || b < y {
				t.Fatalf("larger scene shrank light map at %v, %d: %d,%d -> %d,%d", size, p, x, y, a, b)
			}
			x, y = a, b
		}
		if w == 1920 && h == 1080 && (x != 640 || y != 360) {
			t.Fatal("unexpected cost for 1080p")
		}
	}
}
