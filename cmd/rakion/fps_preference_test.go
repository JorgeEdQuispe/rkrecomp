package main

import "testing"

func TestFPSPreference(t *testing.T) {
	dir := t.TempDir()
	if err := savePreference(dir, "pantalla.json", `{"calidad_3d":75}`); err != nil {
		t.Fatal(err)
	}
	p := loadDisplaySettings(dir)
	if p.ShowFPS {
		t.Fatal("unexpected FPS overlay in existing settings")
	}
	for _, want := range []bool{true, false} {
		if err := changeDisplaySetting(&p, &scene{}, dir, fpsOption, 1); err != nil {
			t.Fatal(err)
		}
		p = loadDisplaySettings(dir)
		if p.ShowFPS != want || p.Quality != 75 {
			t.Fatalf("FPS toggle did not persist independently: %+v", p)
		}
	}
}
