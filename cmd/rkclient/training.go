package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"math"
	"net/http"
	"os"
	"time"
)

// The training floor and combat values are provisional, independent of Steam assets.
type fighter struct {
	X, Y float64
	HP   int
}

type drill struct {
	ID, Name, Class, Result string
	Player, Rival           fighter
	last                    time.Time
	playerReady, rivalReady float64
}

type movement struct {
	ID     string
	X, Y   float64
	Attack bool
}

func (d *drill) advance(input movement, dt float64) {
	if d.Result != "" {
		return
	}
	length := math.Max(1, math.Hypot(input.X, input.Y))
	d.Player.X = min(9.5, max(.5, d.Player.X+input.X/length*dt*3.8))
	d.Player.Y = min(7.5, max(.5, d.Player.Y+input.Y/length*dt*3.8))
	dx, dy := d.Player.X-d.Rival.X, d.Player.Y-d.Rival.Y
	distance := math.Hypot(dx, dy)
	if distance > .75 {
		step := min(distance-.75, dt*1.8)
		d.Rival.X += dx / distance * step
		d.Rival.Y += dy / distance * step
		distance -= step
	}
	reach := 1.5
	if d.Class == "archer" || d.Class == "mage" {
		reach = 4.5
	}
	d.playerReady -= dt
	d.rivalReady -= dt
	if input.Attack && distance <= reach && d.playerReady <= 0 {
		d.Rival.HP = max(0, d.Rival.HP-20)
		d.playerReady = .45
	}
	if d.Rival.HP == 0 {
		d.Result = "Victoria"
	} else if distance <= 1 && d.rivalReady <= 0 {
		d.Player.HP = max(0, d.Player.HP-12)
		d.rivalReady = 1
		if d.Player.HP == 0 {
			d.Result = "Derrota"
		}
	}
}

func (c *client) registerTraining(mux *http.ServeMux) {
	var current drill
	mux.HandleFunc("POST /api/training", func(w http.ResponseWriter, r *http.Request) {
		c.mu.Lock()
		defer c.mu.Unlock()
		var input movement
		if r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&input) != nil {
			http.Error(w, "Entrada de entrenamiento no válida.", 400)
			return
		}
		now := time.Now()
		if input.ID == "" {
			data, err := os.ReadFile(c.save)
			var state roster
			if err != nil || json.Unmarshal(data, &state) != nil {
				http.Error(w, "No se pudo cargar el registro de personajes.", 409)
				return
			}
			var active character
			for _, ch := range state.Characters {
				if ch.Name == state.Active {
					active = ch
					break
				}
			}
			if active.Name == "" {
				http.Error(w, "Selecciona un personaje.", 409)
				return
			}
			var id [16]byte
			if _, err := rand.Read(id[:]); err != nil {
				http.Error(w, "No se pudo iniciar el entrenamiento.", 500)
				return
			}
			current = drill{ID: hex.EncodeToString(id[:]), Name: active.Name, Class: active.Class,
				Player: fighter{2, 4, 100}, Rival: fighter{8, 4, 100}}
		} else if input.ID != current.ID {
			http.Error(w, "Se ha iniciado otro entrenamiento.", 409)
			return
		} else {
			current.advance(input, min(.15, now.Sub(current.last).Seconds()))
		}
		current.last = now
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(current)
	})
}
