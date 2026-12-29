package main

import (
	"errors"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Percentages multiply the existing distance and stereo falloff. Missing
// fields use the original mix. Zero is a deliberate, persistent mute.
type soundSettings struct {
	Master  int `json:"general"`
	Effects int `json:"efectos"`
	Voices  int `json:"voces"`
	Music   int `json:"musica"`
	Stereo  int `json:"estereo"`
}

var standardSound = soundSettings{Master: 100, Effects: 100, Voices: 100, Music: 35, Stereo: 100}

func (a *soundSettings) sliders() [5]*int {
	return [5]*int{&a.Master, &a.Effects, &a.Voices, &a.Music, &a.Stereo}
}

func (a soundSettings) checked() soundSettings {
	defaults := standardSound.sliders()
	for i, v := range a.sliders() {
		if *v < 0 || *v > 100 {
			*v = *defaults[i]
		}
	}
	return a
}

func isVoice(cue string) bool {
	if !strings.HasPrefix(cue, "players/") {
		return false
	}
	leaf := cue[strings.LastIndexByte(cue, '/')+1:]
	return strings.HasSuffix(leaf, "_voice") || strings.HasPrefix(leaf, "wound") || leaf == "insult"
}

func (a soundSettings) gain(cue string) float32 {
	volume := a.Effects
	if isVoice(cue) {
		volume = a.Voices
	}
	return float32(a.Master*volume) / 10000
}
func (a soundSettings) musicGain() float32 {
	return float32(a.Master*a.Music) / 10000
}

func (b *effectBank) mix() soundSettings {
	if b != nil && b.settings != nil {
		return *b.settings
	}
	return standardSound
}

func (b *effectBank) silence() {
	if b == nil {
		return
	}
	b.pending = b.pending[:0]
	for _, voices := range b.sounds {
		for i := range voices {
			if voices[i].active {
				rl.StopSound(voices[i].sound)
				voices[i].active = false
			}
		}
	}
}

func (b *effectBank) toggleMute() string {
	if b == nil {
		return "Efectos no disponibles."
	}
	b.muted = !b.muted
	if b.muted {
		b.silence()
		return "Efectos y voces silenciados."
	}
	return "Efectos y voces activados."
}

// Playback is opt-in. Only the local title file previously selected from
// the player's installation is used. Keep the stream alive across menus.
type titleTrack struct {
	path            string
	stream          rl.Music
	loaded, playing bool
	gain            float32
}

func (t *titleTrack) toggle(a soundSettings) error {
	if t == nil || t.path == "" {
		return errors.New("No se encontró el tema de título local.")
	}
	if t.playing {
		rl.StopMusicStream(t.stream)
		t.playing = false
		return nil
	}
	if !t.loaded {
		if !rl.IsAudioDeviceReady() {
			rl.InitAudioDevice()
		}
		if !rl.IsAudioDeviceReady() {
			return errors.New("No se pudo abrir el dispositivo de audio.")
		}
		t.stream = rl.LoadMusicStream(t.path)
		t.loaded = rl.IsMusicValid(t.stream)
		if !t.loaded {
			return errors.New("No se pudo abrir la música local.")
		}
	}
	t.gain = a.musicGain()
	rl.SetMusicVolume(t.stream, t.gain)
	rl.PlayMusicStream(t.stream)
	t.playing = true
	return nil
}

func (t *titleTrack) update(a soundSettings) {
	if !t.playing {
		return
	}
	if gain := a.musicGain(); t.gain != gain {
		t.gain = gain
		rl.SetMusicVolume(t.stream, gain)
	}
	rl.UpdateMusicStream(t.stream)
}

func (t *titleTrack) close() {
	if t.loaded {
		rl.UnloadMusicStream(t.stream)
	}
	if rl.IsAudioDeviceReady() {
		rl.CloseAudioDevice()
	}
	*t = titleTrack{}
}
