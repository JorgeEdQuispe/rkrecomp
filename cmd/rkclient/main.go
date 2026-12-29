// rkclient serves the standalone character screen on loopback.
package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:embed web
var assets embed.FS

type character struct {
	Name  string `json:"name"`
	Class string `json:"class"`
}

type roster struct {
	Characters []character `json:"characters"`
	Active     string      `json:"active"`
}

type client struct {
	mu    sync.Mutex
	save  string
	track string
}

func (c *client) characters(w http.ResponseWriter, r *http.Request) {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := roster{Characters: []character{}}
	data, err := os.ReadFile(c.save)
	if err == nil {
		err = json.Unmarshal(data, &state)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		http.Error(w, "No se pudo leer la partida guardada.", 500)
		return
	}
	if r.Method == http.MethodPost {
		var req struct {
			character
			Action string `json:"action"`
		}
		if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&req) != nil {
			http.Error(w, "Petición no válida.", 400)
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		var existing string
		for _, ch := range state.Characters {
			if strings.EqualFold(ch.Name, req.Name) {
				existing = ch.Name
			}
		}
		switch req.Action {
		case "select":
			if existing == "" {
				http.Error(w, "El personaje ya no está en el registro.", 404)
				return
			}
			state.Active = existing
		case "create":
			switch req.Class {
			case "swordsman", "archer", "mage", "blacksmith", "ninja":
			default:
				http.Error(w, "Clase desconocida.", 400)
				return
			}
			length := utf8.RuneCountInString(req.Name)
			invalid := strings.IndexFunc(req.Name, func(r rune) bool {
				return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-')
			})
			if length < 2 || length > 20 || invalid >= 0 {
				http.Error(w, "Usa entre 2 y 20 letras, números, espacios o guiones.", 400)
				return
			}
			if existing != "" || len(state.Characters) >= 5 {
				http.Error(w, "Nombre ocupado o registro completo.", 409)
				return
			}
			state.Characters = append(state.Characters, req.character)
			state.Active = req.Name
		default:
			http.Error(w, "Acción desconocida.", 400)
			return
		}
		if err := c.persist(state); err != nil {
			log.Printf("guardar: %v", err)
			http.Error(w, "No se pudo guardar el personaje.", 500)
			return
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(state)
}

func (c *client) persist(state roster) error {
	dir := filepath.Dir(c.save)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "roster-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	err = json.NewEncoder(file).Encode(state)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	return os.Rename(file.Name(), c.save)
}

func main() {
	port := flag.String("port", "8765", "puerto local")
	game := flag.String("game", os.Getenv("RAKION_GAME_DIR"), "carpeta Rakion de Steam (opcional)")
	flag.Parse()
	dir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal(err)
	}
	c := &client{save: filepath.Join(dir, "rakion-recomp", "personajes.json")}
	if *game != "" {
		path := filepath.Join(*game, "SoundsSV", "BG_Title.mp3")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			c.track = path
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/characters", c.characters)
	mux.HandleFunc("POST /api/characters", c.characters)
	c.registerTraining(mux)
	mux.HandleFunc("GET /api/music", func(w http.ResponseWriter, r *http.Request) {
		if c.track == "" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		http.ServeFile(w, r, c.track)
	})
	web, err := fs.Sub(assets, "web")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("GET /", http.FileServer(http.FS(web)))
	addr := "127.0.0.1:" + *port
	log.Printf("Pantalla de personaje: http://%s · Guardado: %s", addr, c.save)
	server := http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
