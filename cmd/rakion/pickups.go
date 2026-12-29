package main

import (
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type pickup struct {
	id        int
	transform rl.Matrix
	collected bool
	amount    int
}

type pickups struct {
	model     rl.Model
	motion    *actorMotion
	vialAngle float32
	pickupProgress
}
type pickupProgress struct {
	placements []pickup
	collected  int
}

// The pickup trigger uses the player's foot position, independently of pose.
func (p pickup) triggerBox() contactBox {
	m := p.transform
	return alignedBox(rl.NewVector3(m.M12, m.M13+.275, m.M14), rl.NewVector3(.85, .725, .85))
}

func (p *pickupProgress) fresh() pickupProgress {
	items := append([]pickup(nil), p.placements...)
	for i := range items {
		items[i].collected = false
	}
	return pickupProgress{placements: items}
}

func (p *pickupProgress) collect(feet rl.Vector3) (int, int) {
	before := p.collected
	amount := 0
	for i := range p.placements {
		item := &p.placements[i]
		// The SMC's pickup box is one unit high. Reject contact from
		// beneath a platform; horizontal proximity alone isn't enough.
		if item.collected {
			continue
		}
		if !item.triggerBox().contains(feet) {
			continue
		}
		item.collected = true
		p.collected++
		amount += item.amount
		log.Printf("Objeto %d recogido (%d/%d)", item.id, p.collected, len(p.placements))
	}
	return p.collected - before, amount
}

func (g *geometry) activeItems() *pickupProgress {
	if g.duel.challenge {
		return &g.duel.supplies
	}
	return &g.items.pickupProgress
}

// Bound the fragment-light loop even in stages with many scripted supplies.
// Vials and placed blessings share the budget; the staff lamp stays separate.
func (l *sceneLights) setHealthLights(level *geometry, eye rl.Vector3) {
	var distances [8]float32
	var sources [8 * 4]float32
	count := 0
	add := func(center rl.Vector3, strength float32) {
		dist := rl.Vector3DistanceSqr(center, eye)
		i := count
		for i > 0 && dist < distances[i-1] {
			i--
		}
		if i == len(distances) {
			return
		}
		copy(distances[i+1:], distances[i:])
		copy(sources[4*(i+1):], sources[4*i:])
		distances[i] = dist
		sources[4*i], sources[4*i+1], sources[4*i+2], sources[4*i+3] = center.X, center.Y, center.Z, strength
		count = min(count+1, len(distances))
	}
	addVials := func(items *pickupProgress) {
		for _, item := range items.placements {
			if !item.collected {
				add(rl.Vector3Transform(rl.NewVector3(0, .38, 0), item.transform), 1)
			}
		}
	}
	if level != nil {
		addVials(level.activeItems())
		if level.waves != nil {
			addVials(&level.waves.heals.pickupProgress)
			if a := level.waves.battle; a != nil {
				for i := 1; i < len(a.players); i++ {
					for _, light := range a.players[i].body.level.blessings.lights {
						add(light.emitter())
					}
				}
			}
		}
		for _, light := range level.blessings.lights {
			add(light.emitter())
		}
	}
	l.scalar(l.healthCount, float32(count))
	if count > 0 {
		l.uniforms(l.healthPositions, sources[:4*count], rl.ShaderUniformVec4, int32(count))
	}
}

func (p *pickupProgress) collectWithSound(feet rl.Vector3, effects *effectBank) (int, int) {
	count, amount := p.collect(feet)
	if count > 0 {
		effects.emit("effects/itemget", soundSource{anchor: playerBody})
	}
	return count, amount
}

func (g *geometry) collectItems(feet rl.Vector3, effects *effectBank) {
	if g.waves != nil && g.waves.battle != nil {
		return
	}
	d := &g.duel
	if !d.challenge {
		if n, _ := g.items.collectWithSound(feet, effects); n > 0 {
			g.combatFX.showHeal(healingPlayer, 0)
		}
		return
	}
	maxHP := d.hero.maxHealth()
	if d.playerHP <= 0 || d.playerHP >= maxHP || d.enemyHP == 0 && d.rival == len(opponents)-1 {
		return
	}
	if n, _ := d.supplies.collectWithSound(feet, effects); n > 0 {
		g.combatFX.restoreHealth(healingPlayer, &d.playerHP, maxHP, 25*n)
	}
}

func (p *pickups) drawVials(progress *pickupProgress, dt float32, volume *viewVolume) {
	p.vialAngle += dt * 24
	if p.vialAngle >= 360 {
		p.vialAngle -= 360
	}
	p.draw(progress, dt, volume)
}

func (p *pickups) draw(progress *pickupProgress, dt float32, volume *viewVolume) {
	if progress.collected == len(progress.placements) {
		return
	}
	if p.motion != nil {
		p.motion.time += float64(dt)
		p.motion.sample(p.model)
	}
	model := p.model
	rotation := rl.MatrixRotateY(p.vialAngle * rl.Deg2rad)
	for _, item := range progress.placements {
		if !item.collected {
			m := item.transform
			if volume != nil && volume.outside(rl.NewVector3(m.M12, m.M13, m.M14), 3) {
				continue
			}
			model.Transform = rl.MatrixMultiply(rotation, item.transform)
			drawBM(model, rl.Vector3{}, up, 0, rl.NewVector3(1, 1, 1), rl.White)
		}
	}
}
