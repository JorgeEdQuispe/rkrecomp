package main

import (
	"bytes"
	"compress/gzip"
	"embed"
	"encoding/binary"
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// These recordings contain only controls, with no game assets or saved
// positions. Each 50 ms frame stores stick X/Z, buttons and camera yaw/pitch
// for each seat in order. Button transitions are independent for every seat.
//
//go:embed testdata/archer-*.bin.gz testdata/solo/*.bin.gz testdata/party-*.bin.gz testdata/lesson-*.bin.gz
var guideRecordings embed.FS

const (
	jumpButton uint16 = 1 << iota
	heldPrimary
	guardButton
	nakButton
	panzerButton
	crossbowButton
	pressPrimary
	releasePrimary
	chaosButton
	heldSecondary
	pressSecondary
	releaseSecondary
	swapButton
)

const routeHz = 20
const guideArcher = 3

type routeFrame struct {
	walk       rl.Vector3
	buttons    uint16
	yaw, pitch float64
}

func readGuideTracks(id, seats, hero int) ([][]routeFrame, error) {
	if hero < 0 || hero >= len(classes) || seats > 1 && hero != guideArcher {
		return nil, fmt.Errorf("clase de guía no disponible")
	}
	prefix := "archer"
	if seats > 1 {
		prefix = "party"
	} else if hero != guideArcher {
		prefix = "solo/" + classes[hero].id
	}
	return loadTracks(fmt.Sprintf("%s-%02d", prefix, id), seats, false)
}

func loadTracks(name string, seats int, lesson bool) ([][]routeFrame, error) {
	file, err := guideRecordings.Open("testdata/" + name + ".bin.gz")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	recording, err := gzip.NewReader(file)
	if err != nil {
		return nil, err
	}
	defer recording.Close()
	// Reading to EOF also verifies the gzip checksum.
	var data bytes.Buffer
	if _, err := data.ReadFrom(recording); err != nil {
		return nil, err
	}
	return decodeControls(data.Bytes(), seats, lesson)
}

// tools/guia.py writes one track per seat. Grouping the same byte of
// successive samples lets gzip compress repeated button masks and float
// exponents without quantizing either the movement or the aim.
const sampleBytes = 4 + 4 + 2 + 8 + 8 // X, Z, buttons, yaw, pitch

func decodeControls(data []byte, seats int, lesson bool) ([][]routeFrame, error) {
	if seats < 1 || seats > 4 || lesson && seats != 1 {
		return nil, fmt.Errorf("guía para %d jugadores no disponible", seats)
	}
	if len(data) < 8 || string(data[:3]) != "RK\x01" || int(data[3]) != seats {
		return nil, fmt.Errorf("cabecera de guía inválida para %d jugadores", seats)
	}
	order := binary.LittleEndian
	count := order.Uint32(data[4:8])
	data = data[8:]
	if count == 0 || uint64(count)*sampleBytes*uint64(seats) != uint64(len(data)) {
		return nil, fmt.Errorf("longitud de guía inválida")
	}
	n := int(count)
	tracks := make([][]routeFrame, seats)
	for seat := range tracks {
		tracks[seat] = make([]routeFrame, n)
		var previous uint16
		for i := range tracks[seat] {
			var sample [sampleBytes]byte
			for column := range sample {
				sample[column] = data[column*n+i]
			}
			f := &tracks[seat][i]
			f.walk.X = math.Float32frombits(order.Uint32(sample[0:4]))
			f.walk.Z = math.Float32frombits(order.Uint32(sample[4:8]))
			f.buttons = order.Uint16(sample[8:10])
			f.yaw = math.Float64frombits(order.Uint64(sample[10:18]))
			f.pitch = math.Float64frombits(order.Uint64(sample[18:26]))
			validAim := !math.IsNaN(f.yaw) && !math.IsInf(f.yaw, 0) && f.pitch >= -1.1 && f.pitch <= 1.45
			if !validRouteButtons(f.buttons, previous, seat, lesson) || !validAim || !(f.walk.X*f.walk.X+f.walk.Z*f.walk.Z <= 1.00001) {
				return nil, fmt.Errorf("entrada de guía inválida para J%d en el cuadro %d", seat+1, i)
			}
			previous = f.buttons
		}
		data = data[n*sampleBytes:]
	}
	return tracks, nil
}

func (f routeFrame) setGuest(seat *stageSeat, first bool) {
	b, g := seat.body, &seat.controls
	if b.level.duel.playerHP <= 0 {
		return
	}
	b.yaw, b.pitch = f.yaw, f.pitch
	g.keys = duelControls{Swap: first, Chaos: f.buttons&chaosButton != 0}
	g.pad = padMotion{walk: f.walk, primary: routePrimary(f.buttons), guardHeld: f.buttons&guardButton != 0, jumpPressed: f.buttons&jumpButton != 0}
	g.summon = f.buttons&nakButton != 0
}

func routePrimary(buttons uint16) attackButton {
	return attackButton{pressed: buttons&pressPrimary != 0, held: buttons&heldPrimary != 0, released: buttons&releasePrimary != 0}
}

func routeSecondary(buttons uint16) attackButton {
	return attackButton{pressed: buttons&pressSecondary != 0, held: buttons&heldSecondary != 0, released: buttons&releaseSecondary != 0}
}

func (f routeFrame) play(s *scene) error {
	const dt = float32(1.0 / routeHz)
	m := s.level.waves
	s.yaw, s.pitch = f.yaw, f.pitch
	buttons := f.buttons
	if buttons&swapButton != 0 {
		slot := s.actor.weaponSlot
		s.switchWeapon()
		if slot == s.actor.weaponSlot {
			return fmt.Errorf("no se pudo cambiar de arma")
		}
	}
	for _, cell := range []struct {
		button uint16
		slot   int
	}{{panzerButton, 2}, {crossbowButton, 3}, {nakButton, 1}} {
		if buttons&cell.button != 0 {
			if m == nil {
				return fmt.Errorf("invocaciones no disponibles")
			}
			// The same shortcut can bring a distant ally back after a
			// portal or lift. A recall keeps that body and costs no CP.
			before, ally := m.cp, m.activeCell(cell.slot)
			var recallAt float32
			if ally != nil {
				recallAt = ally.recallAt
			}
			msg, err := m.summon(s, cell.slot)
			if err != nil {
				return err
			}
			if ally != nil {
				if m.cp != before || ally.recallAt <= recallAt {
					return fmt.Errorf("llamada %d: %s", cell.slot, msg)
				}
			} else if m.cp >= before || m.activeCell(cell.slot) == nil {
				return fmt.Errorf("invocación %d: %s", cell.slot, msg)
			}
		}
	}
	pad := padMotion{walk: f.walk, primary: routePrimary(buttons), secondary: routeSecondary(buttons), guardHeld: buttons&guardButton != 0}
	chaos := buttons&chaosButton != 0
	if chaos && !m.chaosReady() {
		return fmt.Errorf("Caos no disponible")
	}
	s.stepPlayer(dt, rl.Vector3{}, pad, nil, buttons&jumpButton != 0, chaos)
	s.followCamera(dt)
	if chaos && s.activeActor() == s.actor {
		return fmt.Errorf("no se activó el Caos")
	}
	return nil
}

func validRouteButtons(keys, last uint16, j int, lesson bool) bool {
	if lesson {
		return keys < 2*lessonZoomOut && keys&(lessonZoomIn|lessonZoomOut) != (lessonZoomIn|lessonZoomOut) && keys&last&(lessonSwap|lessonSummon) == 0
	}
	repeated := last & keys & (nakButton | panzerButton | crossbowButton | jumpButton | chaosButton | swapButton)
	if repeated != 0 || keys >= 2*swapButton || keys&swapButton != 0 && keys&chaosButton != 0 {
		return false
	}
	if j > 0 && keys&(panzerButton|crossbowButton|heldSecondary|pressSecondary|releaseSecondary|swapButton) != 0 {
		return false
	}
	edge := func(b attackButton, held bool) bool {
		return b.pressed == (b.held && !held) && b.released == (!b.held && held)
	}
	return edge(routePrimary(keys), last&heldPrimary != 0) && edge(routeSecondary(keys), last&heldSecondary != 0)
}
