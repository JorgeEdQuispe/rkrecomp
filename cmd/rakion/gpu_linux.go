package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
)

func detectGraphicsAdapters() []graphicsAdapter {
	// switcheroo also supplies the vendor-specific offload variables for
	// proprietary drivers. Persist the selector, never its list ordinal.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "switcherooctl", "list")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	if data, err := cmd.Output(); err == nil {
		if adapters := parseSwitcheroo(string(data)); len(adapters) > 0 {
			return adapters
		}
	}
	// Mesa desktops without switcheroo-control still expose stable PCI
	// addresses through DRM render nodes. Card and render numbers can move.
	var adapters []graphicsAdapter
	nodes, _ := filepath.Glob("/sys/class/drm/renderD*/device")
	for _, node := range nodes {
		device, err := filepath.EvalSymlinks(node)
		if err != nil {
			continue
		}
		addr := filepath.Base(device)
		if ok, _ := filepath.Match("????:??:??.?", addr); !ok {
			continue
		}
		driver, _ := filepath.EvalSymlinks(filepath.Join(device, "driver"))
		if !slices.Contains([]string{"amdgpu", "radeon", "i915", "xe", "nouveau"}, filepath.Base(driver)) {
			continue
		}
		id := "pci-" + strings.NewReplacer(":", "_", ".", "_").Replace(addr)
		adapters = append(adapters, graphicsAdapter{id: id, name: filepath.Base(driver) + " " + addr, env: []string{"DRI_PRIME=" + id}})
	}
	return adapters
}

func parseSwitcheroo(list string) []graphicsAdapter {
	var adapters []graphicsAdapter
	for _, block := range strings.Split(list, "Device:") {
		var g graphicsAdapter
		for _, line := range strings.Split(block, "\n") {
			key, v, _ := strings.Cut(strings.TrimSpace(line), ":")
			v = strings.TrimSpace(v)
			switch key {
			case "Name":
				g.name = v
				if at := strings.LastIndex(v, "["); at >= 0 && strings.HasSuffix(v, "]") {
					g.name = v[at+1 : len(v)-1]
				}
			case "Discrete":
				if v == "yes" {
					g.kind = "Dedicada"
				} else if v == "no" {
					g.kind = "Integrada"
				}
			case "Environment":
				for _, entry := range strings.Fields(v) {
					k, value, ok := strings.Cut(entry, "=")
					if !ok || value == "" {
						continue
					}
					switch k {
					case "DRI_PRIME", "__NV_PRIME_RENDER_OFFLOAD", "__NV_PRIME_RENDER_OFFLOAD_PROVIDER", "__GLX_VENDOR_LIBRARY_NAME":
						g.env = append(g.env, entry)
						if k == "DRI_PRIME" {
							g.id = value
						}
					}
				}
			}
		}
		if g.name == "" || len(g.env) == 0 {
			continue
		}
		if g.id == "" {
			g.id = g.name + ":" + strings.Join(g.env, ",")
		}
		adapters = append(adapters, g)
	}
	return adapters
}

func applyGraphicsAdapter(g graphicsAdapter) error {
	// The pure-Go build loads native GL. Start with the environment
	// already present in libc instead of changing it after GL is loaded.
	env := os.Environ()
	changed := false
	for _, k := range []string{"DRI_PRIME", "__NV_PRIME_RENDER_OFFLOAD", "__NV_PRIME_RENDER_OFFLOAD_PROVIDER", "__GLX_VENDOR_LIBRARY_NAME"} {
		if _, ok := os.LookupEnv(k); ok && !slices.ContainsFunc(g.env, func(e string) bool { return strings.HasPrefix(e, k+"=") }) {
			env = slices.DeleteFunc(env, func(e string) bool { return strings.HasPrefix(e, k+"=") })
			changed = true
		}
	}
	for _, entry := range g.env {
		k, v, _ := strings.Cut(entry, "=")
		if os.Getenv(k) == v {
			continue
		}
		env = slices.DeleteFunc(env, func(e string) bool { return strings.HasPrefix(e, k+"=") })
		env = append(env, entry)
		changed = true
	}
	if !changed {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return syscall.Exec(exe, os.Args, env)
}
