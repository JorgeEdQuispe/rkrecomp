package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	localPlayerCount = 6
	localNameLimit   = 16
	activePlayerFile = "jugador-activo.txt"
)

// Names are labels. Only a bounded slot number ever selects a directory.
// Slot one continues to read and write the original installation's receipts.
type localPlayers struct {
	root   string
	active int
	names  [localPlayerCount]string
}

func (p *localPlayers) directory(i int) string {
	if p.root == "" || i < 0 || i >= localPlayerCount {
		return ""
	}
	if i == 0 {
		return filepath.Join(p.root, "etapas")
	}
	return filepath.Join(p.root, "jugadores", strconv.Itoa(i+1), "etapas")
}

func nameChar(c rune) bool {
	return c == ' ' || c == '-' || c == '_' || c <= 255 && (unicode.IsLetter(c) || unicode.IsDigit(c))
}

func validLocalName(name string) bool {
	if len(name) == 0 || utf8.RuneCountInString(name) > localNameLimit || strings.TrimSpace(name) != name {
		return false
	}
	letter := false
	for _, c := range name {
		if !nameChar(c) {
			return false
		}
		letter = letter || unicode.IsLetter(c) || unicode.IsDigit(c)
	}
	return letter
}

func readLocalPlayers(root string) (localPlayers, error) {
	p := localPlayers{root: root}
	for i := range p.names {
		p.names[i] = fmt.Sprintf("Jugador %d", i+1)
	}
	if root == "" {
		return p, errors.New("carpeta de progreso no disponible")
	}
	var problem error
	if data, err := os.ReadFile(filepath.Join(root, activePlayerFile)); err == nil {
		n, err := strconv.Atoi(strings.TrimSpace(string(data)))
		if err == nil && n >= 1 && n <= len(p.names) {
			p.active = n - 1
		} else {
			problem = errors.New("no se reconoció el jugador activo")
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		problem = err
	}
	for i := range p.names {
		data, err := os.ReadFile(filepath.Join(p.directory(i), "nombre.txt"))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		name := strings.TrimSpace(string(data))
		if err != nil || !validLocalName(name) {
			problem = fmt.Errorf("no se pudo leer el nombre del jugador %d", i+1)
			continue
		}
		p.names[i] = name
	}
	return p, problem
}

func (p *localPlayers) rename(i int, value string) error {
	name := strings.Join(strings.Fields(value), " ")
	if i < 0 || i >= len(p.names) || !validLocalName(name) {
		return errors.New("escribe un nombre de hasta 16 letras o números")
	}
	for j, used := range p.names {
		if j != i && strings.EqualFold(name, used) {
			return errors.New("ya hay un jugador con ese nombre")
		}
	}
	if err := savePreference(p.directory(i), "nombre.txt", name); err != nil {
		return err
	}
	p.names[i] = name
	return nil
}

func (s *scene) loadPlayerSlots(dir string) error {
	s.progressDir = dir
	var a, b error
	s.potionSlots, a = loadPotions(dir)
	s.cellTeam, s.cellLevels, b = loadCellLoadout(dir)
	return errors.Join(a, b)
}

// Build a separate actor before committing the switch. A damaged outfit or
// failed preference write leaves the previous model and save path intact.
func (p *localPlayers) selectPlayer(s *scene, i int) error {
	dir := p.directory(i)
	if dir == "" {
		return errors.New("carpeta de progreso no disponible")
	}
	if i == p.active {
		return nil
	}
	if s.actor == nil || s.classIndex() < 0 || s.level.inStage() || s.level != nil && !s.level.canShop() {
		return errors.New("vuelve a la portada al terminar el combate")
	}
	next := scene{actor: &geometry{actorPack: s.actor.actorPack}, shader: s.shader, filter: s.filter, wardrobe: s.wardrobe, wardrobePack: s.wardrobePack}
	if err := next.loadPlayerSlots(dir); err != nil {
		return err
	}
	if err := next.selectClass(s.classIndex()); err != nil {
		return err
	}
	if err := savePreference(p.root, activePlayerFile, strconv.Itoa(i+1)); err != nil {
		next.actor.unload()
		return err
	}
	next.actor.shareArt(s.actor)
	s.actor.unload()
	s.actor, s.smc = next.actor, next.smc
	s.progressDir, s.potionSlots, s.cellTeam, s.cellLevels = dir, next.potionSlots, next.cellTeam, next.cellLevels
	s.wardrobe, s.wardrobePack = next.wardrobe, next.wardrobePack
	p.active = i
	return nil
}
