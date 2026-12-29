package main

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"sync"
)

type graphicsAdapter struct {
	id, name, kind string
	env            []string
}

var graphicsAdapters = sync.OnceValue(func() []graphicsAdapter {
	return append([]graphicsAdapter{{name: "Automática (sistema)"}}, detectGraphicsAdapters()...)
})

func graphicsIndex(id string) int {
	return slices.IndexFunc(graphicsAdapters(), func(g graphicsAdapter) bool { return g.id == id })
}

// An absent preference leaves the launcher's environment and the OS
// default alone. A disconnected adapter must not prevent startup.
func selectGraphicsAdapter(id, override string) error {
	if override != "" {
		if override == "auto" {
			return nil
		}
		var match *graphicsAdapter
		for _, g := range graphicsAdapters() {
			if override == g.id || strings.EqualFold(override, g.kind) {
				if match != nil {
					return fmt.Errorf("hay varias GPU de tipo %s; elige una en Opciones → Gráficos", override)
				}
				match = &g
			}
		}
		if match == nil {
			return fmt.Errorf("GPU solicitada no disponible: %s", override)
		}
		id = match.id
	}
	if id == "" {
		return nil
	}
	i := graphicsIndex(id)
	if i < 0 {
		log.Printf("GPU %q no disponible; se usará la selección del sistema.", id)
		return nil
	}
	return applyGraphicsAdapter(graphicsAdapters()[i])
}
