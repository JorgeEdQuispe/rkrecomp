package main

import (
	"os"
	"path"
	"path/filepath"
	"runtime"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Probe the GPU texture at points just behind real door faces. Opening a
// scripted door must uncover some of these points; closing it restores them.
func TestV292StageDoorLight(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires original stage geometry")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rl.InitWindow(64, 64, "Stage door light")
	defer rl.CloseWindow()
	packPath := filepath.Join(dir, "LevelsSV.xfs")
	f, pack, err := openPack(packPath)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, wld := range pack.Files("levelssv/stage", ".wld") {
		name := path.Base(path.Dir(wld))
		if path.Base(wld) == name+".wld" {
			checkDoorLight(t, packPath, name)
		}
	}
}

func checkDoorLight(t *testing.T, packPath, name string) {
	t.Helper()
	g := &geometry{}
	defer g.unload()
	if err := importArena(packPath, name, g, false); err != nil {
		t.Fatal(err)
	}
	if len(g.doors) == 0 {
		return
	}
	g.updateDoorShadows(0)
	ds := g.sunShadow.moving
	if ds == nil || ds.texture.ID == 0 {
		t.Fatal(name, "missing door depth")
	}
	var probes []rl.Vector3
	for _, tri := range ds.triangles {
		center := rl.Vector3Scale(rl.Vector3Add(tri[0], rl.Vector3Add(tri[1], tri[2])), 1./3)
		probes = append(probes, rl.Vector3Subtract(center, rl.Vector3Scale(ds.key, 1.5)))
	}
	read := func() []bool {
		img := rl.LoadImageFromTexture(ds.texture)
		defer rl.UnloadImage(img)
		pixels := rl.LoadImageColors(img)
		defer rl.UnloadImageColors(pixels)
		r := ds.regions
		size := int(ds.texture.Width / 2)
		shaded := make([]bool, len(probes))
		for i, p := range probes {
			u, v := (p.X-p.Y*ds.key.X/ds.key.Y-r[0])/r[2], (p.Z-p.Y*ds.key.Z/ds.key.Y-r[1])/r[2]
			if min(u, v) < 0 || max(u, v) >= 1 {
				continue
			}
			c := pixels[int(v*float32(size))*2*size+int(u*float32(size))]
			h := int(c.R)<<16 | int(c.G)<<8 | int(c.B)
			shaded[i] = h > 0 && float32(h)*.01+r[3] > p.Y+.32
		}
		return shaded
	}
	closed := read()
	for i := range g.doors {
		d := &g.doors[i]
		if d.path.Seconds > 0 {
			d.open = true
			d.advance(d.path.Seconds * .9)
		}
	}
	g.updateDoorShadows(1)
	open := read()
	for i := range g.doors {
		d := &g.doors[i]
		d.open = false
		d.fraction = 0
		d.model.Transform = rl.MatrixIdentity()
	}
	g.updateDoorShadows(2)
	restored := read()
	var uncovered int
	for i := range closed {
		if closed[i] && !open[i] {
			uncovered++
		}
		if restored[i] != closed[i] {
			t.Fatal(name, "closing did not restore the door shadow")
		}
	}
	if uncovered == 0 {
		t.Fatal(name, "opening the doors uncovered no receivers")
	}
}
