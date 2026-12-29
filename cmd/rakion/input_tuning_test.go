package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestStickPreview(t *testing.T) {
	var o optionsMenu
	pad := stickPair{left: rl.NewVector2(-.3, .1), right: rl.NewVector2(.2, .9)}
	left, right := stickCenter(0), stickCenter(1)
	drag := func(at rl.Vector2, pressed bool) stickPair {
		return o.previewSticks(pad, at, pressed, true)
	}
	if got := drag(left, true); got.left != (rl.Vector2{}) || got.right != pad.right {
		t.Fatal("the center should be neutral on just the selected stick", got)
	}
	near := drag(rl.Vector2Add(left, rl.NewVector2(6, 0)), false)
	if near.left.X <= 0 || standardInput.adjusted(near).left != (rl.Vector2{}) {
		t.Fatal("a signal inside the dead zone must have zero response", near)
	}
	half := drag(rl.Vector2Add(left, rl.NewVector2(stickRadius/2.0, 0)), false)
	if half.left.X != .5 || abs32(standardInput.adjusted(half).left.X-.28/.78) > .0001 {
		t.Fatal("the response should match a real stick half-way to the edge", half)
	}
	if got := drag(right, false); abs32(got.left.X-1) > 1e-6 || got.left.Y != 0 || got.right != pad.right {
		t.Fatal("a long drag should stop at full movement without switching sides", got)
	}
	if got := o.previewSticks(pad, right, false, false); got != pad || o.previewStick != 0 {
		t.Fatal("release did not restore the real input", got)
	}
	if got := drag(rl.Vector2{}, true); got != pad || drag(left, false) != pad {
		t.Fatal("drag entered from another control", got)
	}
	up := drag(rl.Vector2Subtract(right, rl.NewVector2(0, stickRadius)), true)
	cfg := standardInput
	cfg.InvertStick, cfg.StickSpeed = true, 250
	if up.left != pad.left || up.right.Y != -1 || abs32(cfg.adjusted(up).right.Y-2.5) > 1e-6 {
		t.Fatal("camera preview ignored speed or inversion", up)
	}
	o.calibration = &stickCalibration{}
	if got := drag(left, true); got != pad || o.previewStick != 0 {
		t.Fatal("mouse sample leaked into calibration", got)
	}
}

func TestInputSettings(t *testing.T) {
	dir := t.TempDir()
	if err := savePreference(dir, "pantalla.json", `{"interfaz":110,"calidad_3d":75}`); err != nil {
		t.Fatal(err)
	}
	p := loadDisplaySettings(dir)
	if p.Input != standardInput || p.Interface != 110 {
		t.Fatal("missing backward-compatible defaults", p)
	}
	for i := range 7 {
		p.Input.adjust(i, 1)
	}
	if err := p.save(dir); err != nil {
		t.Fatal(err)
	}
	got := loadDisplaySettings(dir)
	if got.Input != p.Input || got.Quality != 75 || !got.Input.InvertMouse || !got.Input.InvertStick {
		t.Fatal(got)
	}
	if err := savePreference(dir, "pantalla.json", `{"entrada":{"mando":22,"zona_movimiento":0,"zona_camara":90,"velocidad_stick":-1,"velocidad_raton":300}}`); err != nil {
		t.Fatal(err)
	}
	want := standardInput
	want.WalkZone = 0
	if s := loadDisplaySettings(dir).Input; s != want {
		t.Fatalf("out of range values or intentional zero: %+v", s)
	}
}

func TestCalibratedInput(t *testing.T) {
	values := []int{0, 1, 8, 16, 22, 40, 50}
	for _, zone := range values {
		cfg := standardInput
		cfg.WalkZone, cfg.LookZone = zone, zone
		cfg.StickSpeed, cfg.InvertStick, cfg.InvertMouse, cfg.MouseSpeed = 150, true, true, 75
		if v := cfg.mouse(rl.NewVector2(-12, 4)); v != (rl.Vector2{X: -9, Y: -3}) {
			t.Fatal(v)
		}
		for i := 0; i <= 150; i++ {
			v := float32(i) / 100
			for n := range 8 {
				a := float64(n) * math.Pi / 4
				stick := rl.NewVector2(v*float32(math.Cos(a)), v*float32(math.Sin(a)))
				out := cfg.adjusted(stickPair{stick, stick})
				strength := max(0, min(1, (100*v-float32(zone))/float32(100-zone)))
				if abs32(rl.Vector2Length(out.left)-strength) > .0001 || abs32(out.right.X-1.5*out.left.X) > .0001 || abs32(out.right.Y+1.5*out.left.Y) > .0001 {
					t.Fatalf("zone %d, raw %v, scaled %+v", zone, stick, out)
				}
			}
		}
	}
}

func TestChooseController(t *testing.T) {
	if id, _ := selectPad(0, [4]bool{}, [4]padMotion{}); id >= 0 {
		t.Fatal("invented a controller")
	}
	present := [4]bool{true, false, true, false}
	var pads [4]padMotion
	pads[0].walk.X = .11
	pads[2].jumpPressed = true
	for _, p := range []int{0, 2, 3, 4} {
		if id, input := selectPad(p, present, pads); id != 2 || !input.jumpPressed || input.walk.X != 0 {
			t.Fatal("drift swallowed the second pad", p, id, input)
		}
	}
	if id, input := selectPad(1, present, pads); id != 0 || input.jumpPressed {
		t.Fatal("ignored preferred device")
	}
	present[0] = false
	if id, _ := selectPad(1, present, pads); id != 2 {
		t.Fatal("unplugging prevented fallback")
	}
}

func TestIdleCalibration(t *testing.T) {
	actual := standardInput
	c := stickCalibration{slot: 2, name: "Gamepad"}
	raw := stickPair{left: rl.Vector2{X: .12, Y: .05}, right: rl.Vector2{X: .04}}
	for i := range 130 {
		done, _ := c.observe(1./60, 2, "Gamepad", raw, &actual)
		if done {
			if i < 118 || actual.WalkZone != 17 || actual.LookZone != 8 {
				t.Fatal("bad rest sample", i, actual)
			}
			break
		}
		if actual != standardInput {
			t.Fatal("persisted incomplete calibration")
		}
	}
	if actual == standardInput {
		t.Fatal("failed to finish calibration")
	}
	for _, tc := range []struct {
		slot  int32
		name  string
		value float32
	}{{-1, "", 0}, {1, "Gamepad", 0}, {2, "New", 0}, {2, "Gamepad", .405}, {2, "Gamepad", float32(math.NaN())}} {
		c = stickCalibration{slot: 2, name: "Gamepad"}
		saved := actual
		done, msg := c.observe(.1, tc.slot, tc.name, stickPair{right: rl.Vector2{Y: tc.value}}, &actual)
		if !done || msg == "" || saved != actual {
			t.Fatal("changed preferences after failed calibration", tc, msg, actual)
		}
	}
}
