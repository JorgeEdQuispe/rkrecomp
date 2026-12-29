package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInvalidInstallNotRemembered(t *testing.T) {
	config, dir := t.TempDir(), t.TempDir()
	for _, name := range []string{"ModelsSV.xfs", "LevelsSV.xfs"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("not an archive"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := rememberInstall(config, dir); err == nil || !strings.Contains(err.Error(), "TexturesSV.xfs") {
		t.Fatalf("expected missing textures: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "TexturesSV.xfs"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := rememberInstall(config, dir); err == nil || !strings.Contains(err.Error(), "ModelsSV.xfs") {
		t.Fatalf("expected unreadable models: %v", err)
	}
	if _, err := os.Stat(filepath.Join(config, installPreference)); !os.IsNotExist(err) {
		t.Fatalf("unexpected preference: %v", err)
	}
}

func TestInstallBrowserNavigation(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "última"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	var b installBrowser
	b.browse(dir)
	b.scroll(installRows)
	if b.offset != 4 || b.cursor != 4 {
		t.Fatalf("unexpected page: %+v", b)
	}
	b.selectRow(20)
	last := filepath.Join(dir, "última")
	if b.selected() != last {
		t.Fatal("selection left the list")
	}
	b.browse(last)
	b.scroll(-1)
	if b.selected() != "" || b.cursor != -1 || b.offset != 0 {
		t.Fatal("selected a row in an empty folder")
	}
	b.browse(dir)
	if b.selected() != last || b.offset != 4 {
		t.Fatal("lost the current folder when returning to the parent")
	}
	b.selectRow(-2)
	if b.cursor != 0 || b.offset != 0 {
		t.Fatal("first row did not scroll back into view")
	}
}

func TestInstallBrowserRejectsStaleConfirmation(t *testing.T) {
	dir := t.TempDir()
	for _, invalid := range []string{"", "carpeta", filepath.Join(dir, "missing")} {
		b := installBrowser{ready: true, dir: dir, folders: []string{dir}}
		b.paste(invalid)
		if b.ready || b.selected() != "" || b.notice == "" || b.dir != dir {
			t.Errorf("stale selection after %q: %+v", invalid, b)
		}
	}
}

func TestRememberOriginalInstall(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires local v292 installation")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	config := t.TempDir()
	var b installBrowser
	b.paste("\"" + dir + "\"")
	if !b.ready || b.dir != dir {
		t.Fatal("did not recognize the quoted game path", b.notice)
	}
	if err := rememberInstall(config, dir); err != nil {
		t.Fatal(err)
	}
	if err := rememberInstall(config, t.TempDir()); err == nil {
		t.Fatal("accepted empty directory")
	}
	if got := savedInstall(config); got != dir {
		t.Fatalf("saved %q instead of %q", got, dir)
	}
}
