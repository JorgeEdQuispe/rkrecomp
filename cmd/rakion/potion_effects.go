package main

import (
	"fmt"
	"math"

	"rakion/internal/rkassets"
)

// Times belong to a single mission. Opening a menu, pausing or losing
// focus must not eat into a timed purchase.
type potionEffects struct {
	steamUntil, scoutUntil float32
	boosted                playerClass
}

func (a *potionEffects) active(now float32) bool {
	return a.steamUntil > now || a.scoutUntil > now
}

const fearReach = 6 // local radius in metres, not given by items.dat

func (g *geometry) missionTime() float32 {
	if g.waves != nil {
		return g.waves.elapsed
	}
	if g.tower != nil {
		return g.tower.elapsed
	}
	return 0
}

func (g *geometry) hasBag() bool {
	return g.inStage() && (g.waves == nil || g.waves.battle == nil && g.waves.tutorial == nil)
}

func potionName(k rkassets.Potion) string {
	switch k {
	case rkassets.Life, rkassets.LifePlus:
		return fmt.Sprintf("Vida %d%%", k.Percent())
	case rkassets.Armor, rkassets.ArmorPlus:
		return fmt.Sprintf("Armadura %d%%", k.Percent())
	case rkassets.CellPower:
		return "CP 30%"
	case rkassets.SteamPack:
		return "SteamPack"
	case rkassets.Fear:
		return "Fear"
	case rkassets.Scouter:
		return "Scouter"
	}
	return "Poción desconocida"
}

func potionDetail(k rkassets.Potion) string {
	switch k {
	case rkassets.Life, rkassets.LifePlus:
		return fmt.Sprintf("Recupera un %d%% de la vida máxima.", k.Percent())
	case rkassets.Armor, rkassets.ArmorPlus:
		return fmt.Sprintf("Repara un %d%% de la armadura máxima.", k.Percent())
	case rkassets.CellPower:
		return "Recupera un 30% de los CP para invocar."
	case rkassets.SteamPack:
		return "Gasta un 30% de vida y da +30% de ataque durante 30 s."
	case rkassets.Fear:
		return "Derriba a los enemigos visibles en un radio de 6 m."
	case rkassets.Scouter:
		return "Muestra la vida exacta de tus rivales durante 60 s."
	}
	return ""
}

func (s *scene) fearTargets() []*encounter {
	g := s.level
	var targets []*encounter
	add := func(d *encounter) {
		if d.enemyHP > 0 && !d.gripped && !d.knockedDown && d.heldLeft <= 0 && d.dropRemaining <= 0 && d.canSeeWithin(g, s.pos, fearReach) {
			targets = append(targets, d)
		}
	}
	if m := g.waves; m != nil {
		for i := range m.enemies {
			c := &m.enemies[i]
			if !c.friendly && !c.immortal && !c.dummy {
				add(&c.encounter)
			}
		}
	} else if g.duel.active {
		add(&g.duel)
	}
	return targets
}

func (s *scene) frighten(d *encounter) {
	d.reactionClip, d.reactionTime = "", 0
	if d.motion != nil {
		d.reactionClip = d.fallReaction(!d.facingPoint(s.pos), true)
		d.knockedDown = d.reactionClip != ""
	}
	d.stun()
	d.cellStrike = nil
	d.dangerLeft = 0
}

// Plan against the current state first. Only commit an effect after the
// receipt has been linked. Neither an empty bag nor a failed save can
// give an effect, and a full gauge cannot cost an item.
func (s *scene) potionAction(k rkassets.Potion) (apply func() string, reason string) {
	g := s.level
	if !g.hasBag() {
		return nil, "Las pociones se reservan para la campaña."
	}
	if s.anonymousSeat() {
		return nil, "Elige un perfil para llevar tus pociones."
	}
	d, m := &g.duel, g.waves
	if d.playerHP <= 0 || m != nil && m.finished || g.tower != nil && g.tower.phase >= towerWon {
		return nil, "La etapa ya terminó."
	}
	maxHP := d.hero.maxHealth()
	amount := func(limit int) int { return (limit*k.Percent() + 50) / 100 }
	now := g.missionTime()
	effects := &g.supplies
	switch k {
	case rkassets.Life, rkassets.LifePlus:
		if d.playerHP >= maxHP {
			return nil, "Ya tienes toda la vida."
		}
		return func() string {
			gain := g.combatFX.restoreHealth(healingPlayer, &d.playerHP, maxHP, amount(maxHP))
			return fmt.Sprintf("+%d de vida", gain)
		}, ""
	case rkassets.Armor, rkassets.ArmorPlus:
		if d.hero == nil || d.playerArmor >= d.hero.stats.armor {
			return nil, "La armadura está intacta."
		}
		gain := min(d.hero.stats.armor-d.playerArmor, amount(d.hero.stats.armor))
		return func() string {
			d.playerArmor += gain
			return fmt.Sprintf("+%d de armadura", gain)
		}, ""
	case rkassets.CellPower:
		if d.hero == nil || m == nil || m.data == nil || m.data.Cells[0].Class == "" {
			return nil, "Esta etapa no admite invocaciones."
		}
		capacity := d.hero.stats.cellCapacity
		if m.cp >= capacity {
			return nil, "Ya tienes todos los CP."
		}
		return func() string {
			before := m.cp
			m.addCP(amount(capacity), d.hero)
			return fmt.Sprintf("+%d CP", m.cp-before)
		}, ""
	case rkassets.SteamPack:
		if effects.steamUntil > now {
			return nil, "SteamPack sigue activo."
		}
		cost := amount(maxHP)
		if d.hero == nil || d.playerHP <= cost {
			return nil, fmt.Sprintf("Necesitas más de %d de vida para usar SteamPack.", cost)
		}
		return func() string {
			d.playerHP -= cost
			effects.boosted = *d.hero
			stats := &effects.boosted.stats
			stats.basic *= 1.3
			stats.ranged *= 1.3
			stats.special *= 1.3
			stats.grip *= 1.3
			effects.steamUntil = now + 30
			return fmt.Sprintf("-%d de vida   ·   +30%% de ataque durante 30 s", cost)
		}, ""
	case rkassets.Scouter:
		if effects.scoutUntil > now {
			return nil, "Scouter sigue activo."
		}
		return func() string {
			effects.scoutUntil = now + 60
			return "Vida enemiga visible durante 60 s"
		}, ""
	case rkassets.Fear:
		targets := s.fearTargets()
		if len(targets) == 0 {
			return nil, "Acércate a un enemigo a menos de 6 m."
		}
		return func() string {
			for _, d := range targets {
				s.frighten(d)
			}
			return fmt.Sprintf("Enemigos afectados  %d", len(targets))
		}, ""
	}
	return nil, "Poción desconocida."
}

func (s *scene) usePotion(k rkassets.Potion) string {
	apply, reason := s.potionAction(k)
	if apply == nil {
		return reason
	}
	bag, err := tradeInventory(s.progressDir, inventoryTrade{Item: k, Qty: -1})
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("%s   ·   %s ×%d", apply(), potionName(k), bag.stock[k])
}

func (g *geometry) drawPotionTimes(height int32) {
	a, now := &g.supplies, g.missionTime()
	x := int32(20)
	if t := a.steamUntil - now; t > 0 {
		label := fmt.Sprintf("Ataque +30%%  %.0f s", math.Ceil(float64(t)))
		hudInscription(label, x, height-122, 15, hudAmber)
		x += textWidth(label, 15) + 18
	}
	if t := a.scoutUntil - now; t > 0 {
		hudInscription(fmt.Sprintf("Scouter  %.0f s", math.Ceil(float64(t))), x, height-122, 15, healGreen)
	}
}
