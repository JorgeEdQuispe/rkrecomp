package main

import (
	"os"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func TestArenaSoundSources(t *testing.T) {
	for _, split := range []bool{false, true} {
		a := testBattle(golemBattle)
		if split {
			a.guests = []*splitArena{{seat: 1}}
		}
		host := a.players[0].body
		host.effects = &effectBank{}
		host.bindLocalAudio()
		for i := 1; i < len(a.players); i++ {
			b := a.players[i].body
			b.playerCue("jump_voice")
			b.pos.X += 1
		}
		bank := host.effects
		if len(bank.pending) != len(a.players)-1 {
			t.Fatalf("split %t lost or echoed sounds: %v", split, bank.pending)
		}
		for i, e := range bank.pending {
			if e.source.anchor != worldSound || e.source.pos != (rl.Vector3{X: float32((i + 1) * 2), Y: 1}) {
				t.Fatal("wrong actor or time", i, e)
			}
		}
		bank.pending = nil
		a.hitCreature(1, a.gold, 300)
		a.hitCreature(1, a.gold, 300)
		if len(bank.pending) != 1 || bank.pending[0].cue != "npcs/npcgolem/die" {
			t.Fatal("golden golem", bank.pending)
		}
		host.effects = nil
		host.bindLocalAudio()
		for i := 1; i < len(a.players); i++ {
			if a.players[i].body.effects != nil {
				t.Fatal("stale audio relay", i)
			}
		}
	}
}

func TestDuelSoundTransitions(t *testing.T) {
	b := &effectBank{}
	old := duelFighter{HP: 60, Armor: 5, Class: 1}
	next := old
	next.HP, next.Armor, next.HitLeft = 50, 0, .2
	b.duelSounds(old, next)
	b.duelSounds(next, next)
	if len(b.pending) != 3 || b.pending[0].cue != "action/armorbroken" || b.pending[2].cue != "action/hit02" {
		t.Fatal("missed or repeated injury", b.pending)
	}
	b.pending = nil
	old = next
	next.HitLeft, next.Blocked = .25, true
	b.duelSounds(old, next)
	if len(b.pending) != 1 || b.pending[0].cue != "action/hit_guard01" {
		t.Fatal("block", b.pending)
	}
}

func TestV292CombatSounds(t *testing.T) {
	dir := os.Getenv("RAKION_TEST_V292")
	if dir == "" {
		t.Skip("requires the v292 sound pack")
	}
	b := openEffects(dir)
	if b == nil {
		t.Skip("optional SoundsSV.xfs missing")
	}
	defer b.close()
	for i, c := range classes {
		b.pending = nil
		b.emitClass(c.id, "wound01", true, soundSource{})
		b.emitClass(c.id, "wound02", false, soundSource{})
		b.emitClass(c.id, "stab_r", false, soundSource{})
		count := 3
		if c.id == "ninja" || c.id == "mage" {
			count--
		}
		if len(b.pending) != count || b.pending[0].cue != "players/"+c.id+"/chaos/wound" {
			t.Fatal(c.id, b.pending)
		}
		if c.id == "battlebow" {
			b.pending = nil
			f := duelFighter{HP: 100, Class: uint8(i), Chaos: 5}
			cast := f
			cast.Pose = int32(castingFireBall)
			b.duelSounds(f, cast)
			release := cast
			release.Effects.TraceCount, release.Effects.TraceLeft = 5, .3
			b.duelSounds(cast, release)
			b.duelSounds(release, release)
			if len(b.pending) != 1 || b.pending[0].cue != "players/battlebow/chaos/shootarrow_chaos_multiple" {
				t.Fatal("judgment", b.pending)
			}
		}
		for _, v := range b.pending {
			data, err := b.pack.ReadFile("soundssv/" + v.cue + ".wav")
			if err != nil || len(data) < 45 || string(data[:4]) != "RIFF" {
				t.Fatal("invalid sample", v.cue, err)
			}
		}
	}
}

func TestV292ArenaInjurySound(t *testing.T) {
	r := setupDuelRound(t)
	for _, split := range []bool{false, true} {
		a := battleWithRigs(r)
		if split {
			a.guests = []*splitArena{{seat: 1}}
		}
		host := a.players[0].body
		bank := &effectBank{}
		host.effects = bank
		host.bindLocalAudio()
		b := a.players[1].body
		b.level.duel.playerArmor = 5
		a.hitPlayer(0, 1, 20, false, host.pos)
		a.hitPlayer(0, 1, 15, false, host.pos)
		if len(bank.pending) != 2 || bank.pending[0].cue != "action/armorbroken" || bank.pending[1].cue != "players/"+b.actor.class.id+"/wound02" {
			t.Fatal("first volley", bank.pending)
		}

		bank.pending = nil
		a.hitPlayer(0, 1, 500, false, host.pos)
		a.hitPlayer(0, 1, 500, false, host.pos)
		if len(bank.pending) != 1 || bank.pending[0].cue != "players/"+b.actor.class.id+"/death_voice" {
			t.Fatal("death", bank.pending)
		}
	}
}
