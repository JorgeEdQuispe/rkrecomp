package rkassets

import (
	"bufio"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// Locate uses Steam's library list so libraries on external drives work too.
// An explicit directory always takes precedence, including for diagnostics.
func Locate(explicit string) string {
	if explicit != "" {
		return filepath.Clean(explicit)
	}
	home, _ := os.UserHomeDir()
	data := os.Getenv("XDG_DATA_HOME")
	if runtime.GOOS == "windows" {
		data = os.Getenv("LOCALAPPDATA")
	} else if data == "" && home != "" {
		data = filepath.Join(home, ".local/share")
	}
	if data != "" {
		dir := filepath.Join(data, "rakion-recomp", "RIS_v292")
		if info, err := os.Stat(filepath.Join(dir, "ModelsSV.xfs")); err == nil && info.Mode().IsRegular() {
			return dir
		}
	}
	roots := []string{filepath.Join(home, ".local/share/Steam"), filepath.Join(home, ".steam/steam"),
		filepath.Join(home, ".var/app/com.valvesoftware.Steam/data/Steam")}
	if runtime.GOOS == "windows" {
		roots = nil
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
			if dir := os.Getenv(env); dir != "" {
				roots = append(roots, filepath.Join(dir, "Steam"))
			}
		}
	}
	for _, root := range roots {
		libraries := []string{root}
		file, err := os.Open(filepath.Join(root, "steamapps", "libraryfolders.vdf"))
		if err == nil {
			lines := bufio.NewScanner(file)
			for lines.Scan() {
				key, value, ok := strings.Cut(strings.TrimSpace(lines.Text()), `"path"`)
				if ok && key == "" {
					if dir, err := strconv.Unquote(strings.TrimSpace(value)); err == nil {
						libraries = append(libraries, dir)
					}
				}
			}
			file.Close()
		}
		for _, library := range libraries {
			dir := filepath.Join(library, "steamapps", "common", "Rakion")
			if info, err := os.Stat(filepath.Join(dir, "Rakion.xfs")); err == nil && info.Mode().IsRegular() {
				return dir
			}
		}
	}
	return ""
}
