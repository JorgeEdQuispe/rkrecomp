package main

import (
	"os"
	"runtime"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Keep setup, drawing and teardown on the same thread. A failed graphics
// context must stop the test before raylib tries to upload the first mesh.
func openTestWindow(t *testing.T, width, height int, title string) {
	t.Helper()
	runtime.LockOSThread()
	t.Cleanup(runtime.UnlockOSThread)
	// The Linux launcher may pick a different backend during fallback.
	t.Setenv("RAYLIB_PLATFORM", os.Getenv("RAYLIB_PLATFORM"))
	if err := openClientWindow(width, height, 0, title); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rl.CloseWindow)
}
