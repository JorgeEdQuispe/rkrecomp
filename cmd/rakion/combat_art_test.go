package main

import "testing"

func TestV292SharedCombatArt(t *testing.T) {
	before := len(wornModels)
	t.Cleanup(func() {
		if got := len(wornModels); got != before {
			t.Errorf("retained %d costume models after battle, campaign and duel", got-before)
		}
	})
	saved := localTextures
	localTextures = textureLibrary{root: t.TempDir()}
	t.Cleanup(func() { localTextures = saved })
	var s scene
	initCageScene(t, &s)
	s.lights = newSceneLights(s.shader)
	defer s.lights.close()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var lineup botLineup
	for i := 1; i < 10; i++ {
		lineup[i] = botSlot{classNumber: i%5 + 1, difficulty: veteranBot, cell: i%3 + 1}
	}
	must(s.startConfiguredBattle(0, teamBattle, 10, lineup))
	m := s.level.waves
	art := s.actor.combatArt
	if art == nil || !art.ready || !art.spellsLoaded || art.owners != 10 {
		t.Fatal("missing shared effects")
	}
	for i, p := range m.battle.players {
		g := p.body.actor
		g.shareArt(s.actor)
		if g.combatArt != art || art.owners != 10 || g.chaosForm == nil {
			t.Fatal("second copy", i)
		}
		if i != 0 {
			if c, ok := lineup[i].companion(m.battle.cells, i); !ok || m.skins[c.Class] == nil {
				t.Fatal("cold companion", i, c.Class)
			}
		}
	}
	for _, c := range m.data.Cells {
		if m.skins[c.Class] == nil {
			t.Fatal("cold roster", c.Class)
		}
	}
	for i := range art.spellTextures {
		tex := &art.spellTextures[i]
		if tex.ID == 0 || localTextures.slots[tex] == nil {
			t.Fatal("cold texture", i)
		}
	}
	for k, e := range art.effectModels {
		if e == nil || e.texture.ID == 0 || localTextures.slots[&e.texture] == nil {
			t.Fatal("cold effect", k)
		}
	}
	must(s.enterParty(19, partyLineup{count: 4, classes: [4]int{0, 1, 2, 3}, cells: [4]int{0, 1, 2, 1}}))
	if art.owners != 4 {
		t.Fatal("leaked arena", art.owners)
	}
	s.filter = trilinear
	s.actor.setTextureFilter(s.filter)
	s.level.setTextureFilter(s.filter)
	if art.filter != s.filter || art.spellTextures[0].Mipmaps < 2 {
		t.Fatal("stale filter")
	}
	for i, seat := range s.level.waves.party.seats {
		if seat.body.actor.combatArt != art || seat.body.actor.filter != s.filter || seat.body.actor.chaosForm == nil {
			t.Fatal("party", i)
		}
	}
	must(s.selectArena(0))
	must(s.selectClass(1))
	if s.actor.combatArt != art || art.owners != 1 {
		t.Fatal("lost effects on swap", art.owners)
	}
	profiles := localPlayers{root: t.TempDir()}
	for _, id := range []int{1, 2, 0} {
		must(profiles.selectPlayer(&s, id))
		if s.actor.combatArt != art || art.owners != 1 || !art.ready {
			t.Fatal("lost effects on profile change", id)
		}
	}
	f, pack, err := openPack(s.actor.actorPack)
	must(err)
	defer f.Close()
	var remote *geometry
	must(s.duelActorView(pack, &remote, 3))
	defer func() { remote.unload() }()
	must(s.duelActorView(pack, &remote, 2))
	if art.owners != 2 || remote.combatArt != art {
		t.Fatal("remote", art.owners)
	}
	s.actor.releaseArt()
	if art.owners != 1 || remote.effect(0) == nil {
		t.Fatal("premature release")
	}
	remote.releaseArt()
	if art.owners != 0 {
		t.Fatal("owners", art.owners)
	}
	for i := range art.spellTextures {
		tex := &art.spellTextures[i]
		if tex.ID != 0 || localTextures.slots[tex] != nil {
			t.Fatal("texture still bound", i)
		}
	}
	for k, e := range art.effectModels {
		if e.texture.ID != 0 || localTextures.slots[&e.texture] != nil {
			t.Fatal("effect still bound", k)
		}
	}
}

func TestV292DuelViews(t *testing.T) {
	before := len(wornModels)
	t.Cleanup(func() {
		if len(wornModels) != before {
			t.Error("duel kept native models after leaving")
		}
	})
	var s scene
	initCageScene(t, &s)
	s.actor.prepareArt()
	first := s.actor
	var v duelViews
	defer v.close(&s)
	next := 0
	if err := v.prepare(&s, func(i int) {
		if i != next {
			t.Fatalf("loading %d after %d", i, next-1)
		}
		next++
	}); err != nil {
		t.Fatal(err)
	}
	art := first.combatArt
	if v[0][s.classIndex()] != first || art.owners != 2*len(classes) || next != len(classes) {
		t.Fatal("roster ownership")
	}
	for i := range classes {
		a, b := v[0][i], v[1][i]
		if a.class != &classes[i] || b.class != a.class || a.combatArt != art || b.combatArt != art {
			t.Fatal(i, "wrong model or effects")
		}
		for _, pair := range [][2]*geometry{{a, b}, {a.chaosForm, b.chaosForm}} {
			local, rival := pair[0], pair[1]
			if local == nil || rival == nil || local.motion.play == rival.motion.play || local.model.Meshes == rival.model.Meshes {
				t.Fatal(i, "missing or shared fighter buffers")
			}
			pose := rival.motion.play.Name()
			p := rival.motion.play.Positions[0]
			local.motion.play.Next(1)
			local.motion.play.Sample(.23)
			if pose != rival.motion.play.Name() || p != rival.motion.play.Positions[0] {
				t.Fatal(i, "movement crossed over")
			}
		}
		a.equip(1)
		if b.weaponSlot != 0 || a.weaponSlot != 1 {
			t.Fatal(i, "weapon crossed over")
		}
		s.actor = a
	}
	v.close(&s)
	if art.owners != 1 || s.actor.combatArt != art || s.actor.model.Meshes == nil {
		t.Fatal("left duel without the active model")
	}
}
