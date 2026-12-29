package main

import (
	_ "embed"
	"log"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

const guardRaiseCue = "guard_raise"

//go:embed sounds/guard_raise.wav
var guardRaiseWAV []byte

// Decode only cues that actually play. The game can also run without the
// optional sound pack or an audio device.
type effectBank struct {
	relay    localEmitter
	file     *os.File
	pack     *rkassets.XFS2
	sounds   map[string][]effectVoice
	pending  []soundEvent
	muted    bool
	testLeft bool
	settings *soundSettings
}

type soundSource struct {
	pos    rl.Vector3 // fixed world point for contacts, impacts and NPCs
	anchor soundAnchor
}

type soundAnchor uint8

const (
	worldSound soundAnchor = iota
	playerHead
	playerWeapon
	playerBody
)

type soundEvent struct {
	cue    string
	source soundSource
}

type effectVoice struct {
	sound  rl.Sound
	source soundSource
	active bool
}

func openEffects(dir string) *effectBank {
	if dir == "" {
		return nil
	}
	file, pack, err := openPack(filepath.Join(dir, "SoundsSV.xfs"))
	if err != nil {
		return nil
	}
	return &effectBank{file: file, pack: pack, sounds: map[string][]effectVoice{}}
}

func (b *effectBank) playAt(cue string, pos rl.Vector3) {
	b.emit(cue, soundSource{pos: pos})
}

func (b *effectBank) emit(cue string, source soundSource) {
	if b == nil || b.muted || cue == "" {
		return
	}
	if b.relay.bank != nil {
		if b.relay.bank.muted || b.relay.bank.mix().gain(cue) == 0 {
			return
		}
		if source.anchor != worldSound {
			a := b.relay.body
			source = soundSource{pos: source.worldPoint(a.activeActor(), a.playerDrawPos(), a.poseFacing())}
		}
		b.relay.bank.emit(cue, source)
		return
	}
	if b.mix().gain(cue) > 0 {
		b.pending = append(b.pending, soundEvent{cue, source})
	}
}

// Zoom and orbit use the actual eye position, including the shortened boom
// near walls. The soft minimum distance keeps close-up sounds comfortable.
func spatialLevels(eye, right, source rl.Vector3) (volume, pan float32) {
	delta := rl.Vector3Subtract(source, eye)
	dist := rl.Vector3Length(delta)
	return .5 / (1 + .22*dist + .012*dist*dist), .85 * rl.Vector3DotProduct(delta, right) / max(1, dist)
}

func (src soundSource) worldPoint(actor *geometry, player rl.Vector3, facing float32) rl.Vector3 {
	if src.anchor == worldSound {
		return src.pos
	}
	if actor != nil && actor.motion != nil {
		var pose [3][4]float32
		var ok bool
		switch {
		case src.anchor == playerWeapon && actor.class != nil:
			pose, ok = actor.weaponPose(actor.weaponSlot)
		case src.anchor == playerHead:
			pose, ok = actor.motion.play.BonePose("Head")
		default:
			pose, ok = actor.motion.play.BonePose("Pelvis")
		}
		if ok {
			return actor.posePoint(pose, player, facing)
		}
	}
	return rl.Vector3Add(player, up)
}

func (v *effectVoice) place(views []listener, actor *geometry, player rl.Vector3, facing float32, gain, stereo float32) {
	volume, pan := localLevels(views, v.source.worldPoint(actor, player, facing))
	rl.SetSoundVolume(v.sound, volume*gain)
	rl.SetSoundPan(v.sound, pan*stereo)
}

// Independent cursors let two enemies use the same sample from different
// positions without restarting or panning each other's voice.
func (b *effectBank) voice(cue string) *effectVoice {
	voices, ok := b.sounds[cue]
	if !ok {
		var sound rl.Sound
		var data []byte
		if cue == guardRaiseCue {
			data = guardRaiseWAV
		} else {
			data, _ = b.pack.ReadFile("soundssv/" + cue + ".wav")
		}
		if len(data) > 0 {
			w := rl.LoadWaveFromMemory(".wav", data, int32(len(data)))
			if rl.IsWaveValid(w) {
				sound = rl.LoadSoundFromWave(w)
				rl.UnloadWave(w)
			}
		}
		if !rl.IsSoundValid(sound) {
			log.Printf("Sonido no disponible: %s", cue)
			b.sounds[cue] = nil
			return nil
		}
		voices = []effectVoice{{sound: sound}}
		b.sounds[cue] = voices
	}
	for i := range voices {
		if !voices[i].active {
			return &voices[i]
		}
	}
	if len(voices) == 0 || len(voices) >= 8 {
		return nil
	}
	alias := rl.LoadSoundAlias(voices[0].sound)
	if !rl.IsSoundValid(alias) {
		return nil
	}
	voices = append(voices, effectVoice{sound: alias})
	b.sounds[cue] = voices
	return &voices[len(voices)-1]
}

func (b *effectBank) listen(camera rl.Camera3D, actor *geometry, player rl.Vector3, facing float32) {
	b.listenViews([]listener{soundListener(camera)}, actor, player, facing)
}

func (b *effectBank) listenViews(views []listener, actor *geometry, player rl.Vector3, facing float32) {
	if b == nil || b.muted {
		return
	}
	if len(b.pending) > 0 && !rl.IsAudioDeviceReady() {
		rl.InitAudioDevice()
		if !rl.IsAudioDeviceReady() {
			b.muted = true
			b.pending = nil
			return
		}
	}

	mix := b.mix()
	stereo := float32(mix.Stereo) / 100
	for cue, voices := range b.sounds {
		for i := range voices {
			v := &voices[i]
			if v.active {
				v.active = rl.IsSoundPlaying(v.sound)
				if v.active {
					v.place(views, actor, player, facing, mix.gain(cue), stereo)
				}
			}
		}
	}
	for _, e := range b.pending {
		if v := b.voice(e.cue); v != nil {
			v.active, v.source = true, e.source
			v.place(views, actor, player, facing, mix.gain(e.cue), stereo)
			rl.PlaySound(v.sound)
		}
	}
	b.pending = b.pending[:0]
}

func (b *effectBank) close() {
	if b == nil {
		return
	}
	for _, voices := range b.sounds {
		for i := len(voices) - 1; i > 0; i-- {
			rl.UnloadSoundAlias(voices[i].sound)
		}
		if len(voices) > 0 {
			rl.UnloadSound(voices[0].sound)
		}
	}
	if b.file != nil {
		b.file.Close()
	}
}

func (s *scene) playerCue(cue string) {
	anchor := playerWeapon
	if strings.HasSuffix(cue, "_voice") {
		anchor = playerHead
	}
	s.classCue(cue, soundSource{anchor: anchor})
}

func (s *scene) classCue(cue string, source soundSource) {
	if s.actor == nil || s.actor.class == nil || s.effects == nil || cue == "" {
		return
	}
	s.effects.emitClass(s.actor.class.id, cue, s.activeActor() != s.actor, source)
}

func (b *effectBank) emitClass(class, cue string, chaos bool, source soundSource) {
	if b == nil || b.muted || cue == "" {
		return
	}
	base := "players/" + class + "/"
	if chaos {
		chaosCue := cue
		switch cue {
		case "shootarrow":
			chaosCue = "shootarrow_chaos"
		case "shootarrow_multi_chaos":
			chaosCue = "shootarrow_chaos_multiple"
		case "wound01", "wound02", "wound03":
			chaosCue = "wound"
		}
		if b.pack != nil && b.pack.HasFile("soundssv/"+base+"chaos/"+chaosCue+".wav") {
			b.emit(base+"chaos/"+chaosCue, source)
			return
		}
	}
	if cue == "stab_r" && class != "ninja" {
		cue = "stab"
	}
	// Some normal characters have no wound recordings in this pack.
	if b.pack != nil && !b.pack.HasFile("soundssv/"+base+cue+".wav") {
		return
	}
	b.emit(base+cue, source)
}

// A volley may contain several same-frame hits. Emit the break at the
// transition through zero, and one reaction at the start of the volley.
func (s *scene) injurySound(d *encounter, first bool) {
	if s.effects == nil {
		return
	}
	if d.playerArmor == 0 && d.hurtArmor > 0 {
		s.effects.emit("action/armorbroken", soundSource{anchor: playerBody})
	}
	if first && d.playerHP > 0 && d.hurtHP > 0 {
		s.classCue(woundCue(d.hurtHP+d.hurtArmor), soundSource{anchor: playerHead})
	}
}

func woundCue(amount int) string {
	switch {
	case amount >= 35:
		return "wound03"
	case amount >= 15:
		return "wound02"
	default:
		return "wound01"
	}
}

var shotSounds = map[string]string{"mage": "fireballshoot", "battlebow": "shootarrow", "blacksmith": "throwaxe", "swordman": "throwdagger", "ninja": "throwdagger"}
var enemySounds = map[string]string{"nak": "firepoison", "panzer": "stabattack", "golem": "swinghand", "blazer": "fireball", "crossbow": "shootcrossbow", "taurus": "closeattack", "dragon": "fireflame", "icewind": "fireice", "soulcannon": "fire", "longbow": "shootlongbow"}

func (s *scene) cellSound(name string, kind cellMissile, pos rl.Vector3) {
	if s.effects == nil {
		return
	}
	family := creatureFamily(name)
	cue := enemySounds[family]
	if kind == cellStone {
		cue = "throwstone"
	}
	if cue != "" {
		s.effects.playAt("npcs/npc"+family+"/"+cue, pos)
	}
}

func (s *scene) cellDeath(name string, pos rl.Vector3) {
	if s.effects == nil {
		return
	}
	family := creatureFamily(name)
	if enemySounds[family] != "" {
		s.effects.playAt("npcs/npc"+family+"/die", pos)
	}
}
