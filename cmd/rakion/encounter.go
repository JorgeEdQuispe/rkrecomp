package main

import (
	"fmt"
	"log"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// These opponents use the original models and clips. Their combat rules
// and sequence are for the local challenge, not scripted WLD encounters.
type opponent struct {
	character                                                    bool // practice avatar rather than a cell
	name, move, attack, warning                                  string
	hp, damage                                                   int
	speed, radius, height, reach, windup, impactRadius, recovery float32
}

var opponents = [...]opponent{
	{name: "Nak", move: "Move", attack: "Shoot_Poison", warning: "Nak prepara veneno", hp: 100, damage: 10, speed: 2.6, radius: .35, height: 1.8, reach: 4.5, windup: .8, impactRadius: 1, recovery: 1.2},
	{name: "Panzer", move: "Run", attack: "Attack_01", warning: "Panzer prepara su estocada", hp: 125, damage: 16, speed: 3.5, radius: .28, height: 1.8, reach: 2.2, windup: .55, impactRadius: .9, recovery: 1.0},
	{name: "Golem", move: "Walk", attack: "Attack_01", warning: "Golem prepara su golpe", hp: 180, damage: 28, speed: 2.1, radius: 1.10, height: 4.2, reach: 3.2, windup: 1.15, impactRadius: 1.8, recovery: 1.6},
}

type encounter struct {
	bodyTint                                rl.Color
	blade, lastBlade                        *bladeWindow
	body                                    bodyPose
	bodyClip                                string // per-instance animation when wave creatures share a render model
	bodyTime                                float64
	reactionClip                            string
	afterGripFall                           string
	knockedDown                             bool
	gripProtected                           bool
	stunLeft                                float32
	reactionTime                            float32
	strike                                  combatSample
	dangerLeft                              float32
	danger                                  combatSample
	cellStrike                              *cellStrike
	shurikenUsed                            int
	starHits                                map[*encounter]int
	shurikenRefill, repeatStars             float32
	chaos                                   chaosCombat
	stageFoe                                *opponent
	stationary                              bool
	practice                                *attackPractice
	practiceHit                             practiceHit
	throwingStone                           bool
	fallSpeed, dropRemaining                float32
	pushDir                                 rl.Vector3
	pushLeft                                float32
	model                                   rl.Model
	motion                                  *actorMotion
	pos                                     rl.Vector3
	facing                                  float32
	active                                  bool
	playerHP, enemyHP                       int
	hero                                    *playerClass
	playerArmor                             int
	hurtLeft                                float32
	hurtHP, hurtArmor                       int
	discardPrimary, discardSecondary        bool // held during a standing hit, until release
	chord                                   chordTiming
	enemyWait, playerWait                   float32
	playerAttack                            movementState
	protectedWait                           [2]float32 // remaining recovery interval for NoDamage_Switch
	wakeChoice                              movementState
	tornadoSeed                             rl.Vector3
	request                                 movementState
	heldClip                                string
	gripped                                 bool
	chargeTime, impactAt, heldLeft          float32
	bowDrawn                                bool
	bowHeld                                 float32
	comboQueued                             bool
	thirdBasicQueued                        bool // ninja: third I pressed before Swing_2 begins
	queuedRight, rightFinisherPending       movementState
	comboBranchAt                           float32 // time remaining at the authored follow-up pose
	comboLeft, forwardTap, projectionWindow float32
	attackWindup                            float32
	challenge                               bool
	rival                                   int
	battleTime                              float32
	supplies                                pickupProgress
	aim                                     rl.Vector3
	detourSign                              float32
	detourDir                               rl.Vector3
	detourRemaining                         float32
	message                                 string
}

func (d *encounter) foe() *opponent {
	if d.stageFoe != nil {
		return d.stageFoe
	}
	return &opponents[d.rival]
}

func (s *scene) startEncounter(challenge bool) error {
	if r := s.level.singleRival; !challenge && r != nil {
		if err := s.startTargetEncounter(false, &r.target); err != nil {
			return err
		}
		s.level.duel.bodyTint = r.tint
		return nil
	}
	return s.startTargetEncounter(challenge, nil)
}

func (s *scene) startTargetEncounter(challenge bool, target *practiceTarget) error {
	d := &s.level.duel
	rival, elapsed := 0, float32(0)
	if challenge && d.challenge && d.playerHP > 0 {
		if d.enemyHP > 0 {
			return nil
		} // G only advances a completed round.
		if d.rival+1 < len(opponents) {
			rival, elapsed = d.rival+1, d.battleTime
		}
	}
	foe := opponents[rival]
	id := strings.ToLower(foe.name)
	smc := "modelssv/npc/" + id + "/" + id + ".smc"
	if target != nil {
		foe, smc = target.foe, target.smc
	}
	if s.jumping {
		return fmt.Errorf("Pisa el suelo para iniciar el duelo")
	}
	var spot rl.Vector3
	found := false
	for _, turn := range []float64{0, .6, -.6, 1.2, -1.2, math.Pi} {
		dir := rl.Vector3Negate(cameraDirection(s.yaw+turn, 0))
		if wall := s.level.hit(rl.Vector3Add(s.pos, up), dir); wall.Hit && wall.Distance < 4.5 {
			continue
		}
		probe := rl.Vector3Add(rl.Vector3Add(s.pos, up), rl.Vector3Scale(dir, 4))
		hit := s.level.hit(probe, down)
		if hit.Hit && hit.Distance < 2 && math.Abs(float64(hit.Normal.Y)) >= .55 {
			ceiling := s.level.hit(rl.Vector3Add(hit.Point, rl.NewVector3(0, .1, 0)), up)
			if ceiling.Hit && ceiling.Distance < foe.height-.1 {
				continue
			}
			spot, found = hit.Point, true
			break
		}
	}
	if !found {
		return fmt.Errorf("Busca espacio libre para iniciar el duelo")
	}
	if s.level.practiceFloor && target != nil && s.level.reuseDummy(target) {
		// A replay starts with a clean encounter, even mid-throw or mid-fall.
		*d = encounter{model: d.model, motion: d.motion}
	} else if d.model.MeshCount == 0 || rival != d.rival || target != nil || d.stageFoe != nil {
		model, motion, err := importCostume(s.level.enemyPack, smc)
		if err != nil {
			return err
		}
		if target != nil && motion == nil {
			unloadTexturedModel(model)
			return fmt.Errorf("faltan animaciones para %s", foe.name)
		}
		if d.model.MeshCount != 0 {
			unloadTexturedModel(d.model)
		}
		d.model, d.motion = model, motion
		s.filter.filterModel(model, "")
		s.level.setCreatureShader(d.model, s.shader)
	}
	d.bodyTint = rl.White
	if target == nil || !foe.character && s.level.singleRival != nil {
		s.level.prepareCellArt(foe.name, s.shader)
	}
	d.pos, d.active, d.enemyHP = spot, true, foe.hp
	d.stageFoe = nil
	d.stationary, d.throwingStone = false, false
	d.danger, d.dangerLeft = combatSample{}, 0
	d.cellStrike = nil
	d.bodyClip, d.bodyTime = "", 0
	d.body = bodyPose{}
	d.reactionClip, d.afterGripFall = "", ""
	d.knockedDown, d.gripped = false, false
	d.stunLeft, d.pushLeft = 0, 0
	if target != nil {
		d.stageFoe = &target.foe
		d.motion.stance = target.stance
	}
	d.practice = nil
	d.chaos = chaosCombat{}
	s.level.blessings = blessingRound{}
	s.level.combatFX.heals = nil
	d.practiceHit = practiceHit{}
	s.level.hitChain = hitChain{}
	s.level.combatFX.damage = damageFeed{}
	s.level.combatFX.contacts = nil
	s.level.combatFX.tornadoLeft, s.level.combatFX.ninjaBlastLeft = 0, 0
	d.cancelDraw()
	d.shurikenUsed, d.shurikenRefill = 0, 0
	s.level.combatFX.shots, s.level.combatFX.fadingTrails, s.level.combatFX.spent = nil, nil, nil
	s.level.combatFX.ballistics = nil
	if rival == 0 {
		d.startVitals(s.actor.class)
	}
	d.challenge, d.rival, d.battleTime = challenge, rival, elapsed
	if challenge && rival == 0 {
		d.supplies = s.level.items.fresh()
	}
	d.playerWait, d.enemyWait = 0, 2
	d.discardPrimary, d.discardSecondary = false, false
	d.chord = chordTiming{}
	d.playerAttack = standing
	d.chargeTime, d.heldLeft, d.request = 0, 0, standing
	d.heldClip, d.protectedWait = "", [2]float32{}
	d.resetChain()
	d.blade, d.lastBlade = nil, nil
	d.attackWindup, d.detourSign = 0, 1
	d.detourRemaining = 0
	d.message = ""
	if d.motion != nil {
		d.motion.play.Select(d.idleClip())
		d.motion.time = 0
		d.motion.sample(d.model)
	}
	return nil
}

func (s *scene) updateEncounter(dt float32, state *movementState, click, secondary, padDuel bool) {
	d := &s.level.duel
	if s.level.practiceFloor && rl.IsKeyPressed(rl.KeyN) {
		if err := s.togglePracticeTarget(); err != nil {
			d.message = err.Error()
			log.Print(err)
		}
		click, secondary = false, false
	}
	challenge := menuPress(rl.KeyG, rl.GamepadButtonRightFaceUp)
	if s.level.enemyPack != "" && s.level.tower == nil && (challenge || padDuel || rl.IsKeyPressed(rl.KeyF)) {
		if err := s.startEncounter(challenge); err != nil {
			d.message = err.Error()
			log.Print(err)
		}
	}
	s.fight(dt, state, click, secondary)
}

func (s *scene) fight(dt float32, state *movementState, click, staff bool) {
	d := &s.level.duel
	dt = min(dt, .05)
	s.level.hitChain.advance(dt)
	s.collectBlessings()
	s.stepCombatFX(dt)
	blast := s.spellStep(dt)
	if !s.canAttack() {
		return
	}
	projectileDamage := s.stepBallistics(dt)
	if d.pushLeft > 0 {
		d.advancePush(s, dt)
	}
	var aim *encounter
	if click || staff || d.request == frontGrip {
		aim = s.aimedOpponent(d)
	}
	fire := s.advanceChaosFire(dt)
	activeChaos, impacts := s.chaosStep(dt, state, click, staff, aim)
	if !d.active {
		if !activeChaos {
			s.attackTarget(d, nil, dt, state, click, staff, false)
		}
		return
	}
	if d.practice == nil && d.enemyHP > 0 {
		d.battleTime += dt
	}
	before := d.enemyHP
	s.applyBallisticDamage(d, projectileDamage[d])
	s.applyChaosHit(d, fire[d])
	if d.enemyHP > 0 {
		damage, _ := s.spellDamage(blast, d)
		d.enemyHP = max(0, d.enemyHP-damage)
	}
	contact := !activeChaos && s.advancePlayerSwing(d, dt)
	inRange := d.enemyHP > 0 && d.canTarget(s.level, s.pos)
	if activeChaos {
		s.applyChaosHit(d, impacts[d])
	} else {
		if contact && d.enemyHP > 0 {
			s.swingContact(d, d.playerAttack, inRange, d.strike)
		}
		s.attackInput(d, aim, state, click, staff, inRange)
		s.applyBallisticDamage(d, d.starHits[d])
	}
	if s.level.arenaChaosLeft > 0 && d.enemyHP < before {
		d.enemyHP = max(0, d.enemyHP-(before-d.enemyHP))
	}
	if d.practiceHit.update(before-d.enemyHP, dt) {
		s.level.hitChain.record(before - d.enemyHP)
		s.level.combatFX.damage.record(d.hitAnchor(), before-d.enemyHP)
		if p := d.practice; p != nil {
			p.lastDamage = before - d.enemyHP
			p.hits++
			d.enemyHP = d.foe().hp
		}
	}
	if before == 0 {
		if d.motion != nil {
			d.motion.time = min(d.motion.time+float64(dt), d.motion.play.LastFrameTime())
			d.motion.sample(d.model)
		}
		return
	}
	name := s.advanceFoe(d, d, dt, inRange)
	if d.motion != nil {
		name, at := d.hitPose(name, dt)
		if name != d.motion.play.Name() {
			d.motion.play.Select(name)
			d.motion.time = 0
		}
		d.motion.time += float64(dt)
		if at >= 0 {
			d.motion.time = at
		}
		if d.heldLeft > 0 {
			d.motion.time = min(d.motion.time, d.motion.play.LastFrameTime())
		}
		d.motion.sample(d.model)
	}
}

// The player has one recovery timer, even with several simultaneous targets.
func (s *scene) attackTarget(player, d *encounter, dt float32, state *movementState, click, staff, inRange bool) {
	if s.advancePlayerSwing(player, dt) && d != nil && d.enemyHP > 0 {
		s.swingContact(d, player.playerAttack, inRange, player.strike)
	}
	s.attackInput(player, d, state, click, staff, inRange)
}

// Apply the signed step through the same floor and body collisions as walking.
func (s *scene) moveWithClip(clip string, from, to, facing float32) {
	travel := s.activeActor().motion.play.ClipTravel(clip, from, to)
	if travel == 0 {
		return
	}
	dir := cameraDirection(float64(facing)*rl.Deg2rad, 0)
	if travel > 0 {
		dir = rl.Vector3Negate(dir)
	}
	before := s.pos
	// A fast lunge can cross several stair treads in a single rendered
	// frame. Check the same local supports as a player running over them.
	for remaining := abs32(travel); remaining > 0; {
		step := min(.2, remaining)
		s.moveOnMap(dir, step)
		remaining -= step
	}
	if !s.jumping && before != s.pos {
		s.stepOffset = s.level.stairOffset(s.pos)
	}
}

func (s *scene) advancePlayerSwing(player *encounter, dt float32) bool {
	player.starHits = nil
	player.shurikenRefill = max(0, player.shurikenRefill-dt)
	if player.shurikenRefill == 0 {
		player.shurikenUsed = 0
	}
	if player.bowDrawn {
		player.bowHeld = min(bowDrawTime, player.bowHeld+dt)
	}
	previous := player.playerWait
	hit := player.advanceSwing(dt)
	contact := hit
	if player.playerAttack.isRecovery() {
		return s.advanceRecovery(player, previous)
	}
	if player.playerAttack == fallingStars && previous > 0 {
		clip := strikeClip(fallingStars)
		length := s.actor.motion.play.ClipTime(clip)
		start, end := length-previous, length-player.playerWait
		if previous > player.impactAt && player.playerWait <= player.impactAt {
			// Split the step exactly at HIT_Flag, even on a long frame.
			release := length - player.impactAt
			s.moveWithClip(clip, start, release, s.facing)
			s.throwStars(player, fallingStars)
			start = release
		}
		s.moveWithClip(clip, start, end, s.facing)
		return false
	}
	if previous > 0 && (player.playerAttack == chargedStrike || player.playerAttack == guardSpecial || player.playerAttack == thrust || player.playerAttack == thrustRight) && s.normalPrimaryEquipped() {
		// The maul has a ground impact rather than a blade window. Movement
		// belongs to the whole release, including gaps between contacts.
		clip := strikeClip(player.playerAttack)
		duration, rate := s.actor.motion.play.ClipTime(clip), s.combatClass().meleeRate()
		s.moveWithClip(clip, duration-previous*rate, duration-player.playerWait*rate, s.facing)
	}
	if player.playerAttack == chargedStrike && s.actor.class != nil && s.actor.class.id == "mage" {
		if hit {
			s.placeBlessing()
		}
		return false
	}
	if player.playerAttack == guardSpecial && s.actor.class.id == "mage" {
		center, radius, _ := s.formingTornado()
		if hit {
			center, radius = s.pos, tornadoRadius
			s.level.combatFX.tornadoPos, s.level.combatFX.tornadoLeft = center, tornadoWallTime
			s.level.combatFX.tornadoFoot = player.tornadoSeed
		}
		contact = radius > 0
		if contact {
			player.strike = combatSample{origin: center, reach: radius, window: player.blade}
			s.rememberContact(player.strike)
		}
	} else if player.playerAttack == guardSpecial && s.actor.class.id == "ninja" {
		if hit {
			f := &s.level.combatFX
			center := s.pos
			f.ninjaBlastPos, f.ninjaBlastLeft = center, ninjaBlastLife
			s.effects.playAt("npcs/npcsoulcannon/explosion", center)
			player.strike = combatSample{origin: center, reach: ninjaBlastRadius, window: player.blade}
			s.rememberContact(player.strike)
		}
	} else if player.blade != nil && player.blade.move == player.playerAttack {
		if previous > 0 && isCombo(player.playerAttack) && s.groundedSwing() {
			w := player.blade
			s.moveWithClip(comboClip(w.move), w.duration-previous*w.rate, w.duration-player.playerWait*w.rate, s.facing)
		}
		if player.playerAttack == comboFourRight {
			if hit {
				player.strike = s.ninjaBlast(player.blade)
			}
		} else {
			player.strike, contact = s.bladeStep(player, previous)
		}
		if contact {
			s.rememberContact(player.strike)
		}
	} else if hit {
		if s.groundSkill(player.playerAttack) {
			player.strike = s.groundSample(player.playerAttack, player.impactAt)
		} else {
			player.strike = s.meleeSample(player.playerAttack, meleeReach)
		}
		s.rememberContact(player.strike)
	}
	if hit && s.maulSwing(player.playerAttack) {
		cue := strings.ToLower(comboClip(player.playerAttack))
		if player.playerAttack == comboTwoRight {
			cue = "swing_maul_cutdown"
		}
		s.playerCue(cue)
	}
	if hit && player.playerAttack == chargedStrike && s.groundSkill(chargedStrike) {
		s.emitHammer(player.strike.origin)
	}
	return contact
}

const meleeReach = 1.6

func (s *scene) swingContact(d *encounter, move movementState, visible bool, q combatSample) {
	if s.groundSkill(move) {
		s.hitGroundSkill(d, move, q)
		return
	}
	if !visible || s.jumping && move != jumpStrike {
		return
	}
	if move == guardSpecial && s.actor.class.id == "mage" {
		s.repelFromTornado(d, q)
		return
	}
	if q.window != nil && d.lastBlade == q.window {
		return
	}
	part, ok := q.firstPart(d.bodyBoxes())
	if !ok {
		return
	}
	basic := (isCombo(move) || move == jumpStrike) && s.normalPrimaryEquipped()
	stun := move == comboThreeRight && s.actor.class.id == "swordman"
	if move == thrust || move == thrustRight {
		basic = true
		stun = move == thrustRight && s.actor.class.id == "swordman"
	}
	if (basic || move == meleeStrike || move == jumpStrike || move == guardSpecial || move == riseAttack) && !(stun && move == comboThreeRight) && move != comboFourRight && d.guardsFrom(s.pos) {
		d.lastBlade = q.window
		s.emitContact(contactFlash{point: part.center, part: part, blocked: true})
		return
	}
	damage := 35
	switch move {
	case frontGrip, backGrip:
		if !d.gripped || d.heldLeft <= 0 {
			return
		}
		d.gripped = false
		damage = 45
		if move == backGrip {
			damage = 60
			if d.motion != nil && (s.actor.class.id == "swordman" || s.actor.class.id == "battlebow") {
				d.afterGripFall = d.fallReaction(true, true)
			}
		}
	case chargedStrike, guardSpecial:
		damage = 65
	}
	damage = s.combatClass().hitDamage(damage, move, d.foe())
	if w := q.window; w != nil && w.cuts > 1 {
		// Split the existing full-charge damage across the authored cuts.
		damage = damage*w.cut/w.cuts - damage*(w.cut-1)/w.cuts
	}
	d.enemyHP = max(0, d.enemyHP-damage)
	d.lastBlade = q.window
	finisher := move == guardSpecial || basic && s.actor.class.basicKnockdown(move) || move == chargedStrike && q.window != nil && q.window.cut == 3
	if move == thrust || move == thrustRight {
		finisher = !stun && q.window != nil && q.window.next == nil
	}
	if move == riseAttack {
		basic = true
		finisher = s.actor.class.id == "ninja" || s.actor.class.id == "mage" && s.actor.weaponSlot == 0
		stun = !finisher && !(s.actor.class.id == "swordman" && s.actor.weaponSlot == 1)
	}
	s.showMeleeHit(d, move, part, basic, finisher)
	if stun && d.enemyHP > 0 && !d.knockedDown {
		d.stun()
	}
}

func (d *encounter) stun() {
	d.attackWindup = 0
	d.stunLeft = .5 // fallback for victims without a struck animation
	if d.motion != nil && d.reactionClip != "" {
		d.stunLeft = d.motion.play.ClipTime(d.reactionClip)
	}
}

func (s *scene) showMeleeHit(d *encounter, move movementState, part contactBox, basic, finisher bool) {
	s.meleeReaction(d, move, basic, finisher)
	s.emitContact(contactFlash{point: part.center, part: part})
	if s.showHitboxes {
		s.level.combatFX.confirmPart(part)
	}
}

func (s *scene) meleeReaction(d *encounter, move movementState, basic, finisher bool) {
	refreshFall := move == chargedStrike && finisher
	if (isCombo(move) || basic || move == chargedStrike || move == guardSpecial) && d.motion != nil && d.heldLeft <= 0 && (!d.knockedDown || refreshFall) {
		side := "Struck_Left"
		if move == comboTwo || move == comboFour || move == comboTwoRight {
			side = "Struck_Right"
		}
		if move == comboThreeRight && s.actor.class.id == "swordman" && d.reactionName("Struck_StabFront") != "" {
			side = "Struck_StabFront"
		}
		if finisher && d.dropRemaining == 0 {
			fallback := move == chargedStrike || move == comboTwoRight || move == comboFourRight || move == guardSpecial || move == riseAttack || move == thrust || move == thrustRight || move == projection
			if clip := d.fallReaction(!d.facingPoint(s.pos), fallback); clip != "" {
				d.knockedDown, d.attackWindup = true, 0
				d.reactionClip, d.reactionTime = clip, 0
				return
			}
		}
		if name := d.reactionName(side); name != "" {
			d.reactionClip, d.reactionTime = name, 0
		}
	}
}

func (d *encounter) fallReaction(back, fallback bool) string {
	first, other := "Struck_FrontDown", "Struck_BackDown"
	if back {
		first, other = other, first
	}
	if clip := d.reactionName(first); clip != "" || !fallback {
		return clip
	}
	for _, name := range []string{other, "FallDown", "Struck_DownSlide"} {
		if clip := d.reactionName(name); clip != "" {
			return clip
		}
	}
	return ""
}

func (s *scene) attackInput(player, d *encounter, state *movementState, click, staff, inRange bool) {
	if player.inStandingHit() {
		*state = struckStanding
		return
	}
	hasTarget := d != nil && d.enemyHP > 0
	inRange = inRange && hasTarget
	if player.techniqueLocked() {
		*state = player.playerAttack
		return
	}
	if player.request != standing && player.playerWait == 0 {
		s.startTechnique(player, d, inRange, state)
		return
	}
	if s.guarding {
		player.resetChain()
		return
	}
	if player.shurikenUsed >= shurikenCapacity && s.shurikenEquipped() {
		click = false
	}
	if s.jumping {
		player.comboQueued = false
		if click && player.playerWait <= 0 && s.shurikenEquipped() {
			s.throwShot(player, d, airThrow, hasTarget)
			*state = airThrow
		} else if player.playerWait <= 0 && click {
			player.playerAttack, player.playerWait = jumpStrike, 1/s.combatClass().meleeRate()
			player.impactAt = player.playerWait * .7
			if a := s.actor.motion; a != nil {
				if length := a.play.ClipTime("Swing_Jumping"); length > 0 {
					rate := s.combatClass().meleeRate()
					player.playerWait = length / rate
					t, ok := a.play.ClipFlagTime("Swing_Jumping", "HIT_Flag", true)
					if !ok {
						t = .3 * length
					}
					player.impactAt = (length - t) / rate
				}
			}
			s.playerCue("swing_jumping")
			s.openBlade(player, jumpStrike)
		}
		if (player.playerAttack == jumpStrike || player.playerAttack == airThrow) && s.showAttackPose(player) {
			*state = player.playerAttack
		}
		return
	}
	moving := *state == striding
	if player.playerAttack != airThrow && s.showAttackPose(player) {
		*state = player.playerAttack
	}
	if player.playerWait > 0 {
		if (click || staff) && (player.comboBranchAt > 0 || player.playerWait <= .4) && s.comboInput(click, staff) && isCombo(player.playerAttack) {
			if player.comboQueued && player.playerAttack == meleeStrike && s.basicMeleeReady() && s.actor.class.id == "ninja" && player.queuedRight == standing && player.rightFinisherPending == standing {
				player.thirdBasicQueued = true
			}
			player.comboQueued = true
		}
		if !player.comboQueued || player.playerWait > player.comboBranchAt {
			return
		}
	}
	if !(click || staff || player.comboQueued) {
		return
	}
	gear := s.activeActor().gear()
	if gear == nil && !click {
		return
	}
	if player.comboQueued || gear != nil && (!gear.ranged || staff) {
		s.swing(player)
	} else {
		move := attacking
		if moving && s.shurikenEquipped() {
			move = runningThrow
		}
		s.throwShot(player, d, move, hasTarget)
	}
	*state = player.playerAttack
}

// Returning to locomotion doesn't end the cooldown. An interrupted or
// completed throw must not start again during the rest of that cooldown.
func (s *scene) showAttackPose(player *encounter) bool {
	move := player.playerAttack
	if move == jumpStrike || isCombo(move) && s.groundedSwing() {
		return player.playerWait > 0
	}
	if move == attacking && s.ballisticWeapon() == "Bow" && s.actor.motion != nil && s.actor.motion.state == attacking {
		m := s.actor.motion
		return player.playerWait > 0 && (m.play.Name() != bowPickupClip || m.time < m.play.LastFrameTime())
	}
	if !s.shurikenEquipped() || move != attacking && move != runningThrow && move != airThrow {
		return player.playerWait > .2
	}
	m := s.actor.motion
	if m == nil {
		return player.playerWait > 0
	}
	return m.state == move && m.time < m.play.LastFrameTime()
}

func (s *scene) advanceFoe(d, player *encounter, dt float32, inRange bool) string {
	name := "Die"
	if d.enemyHP > 0 {
		if d.heldStep(dt) {
			return d.heldClip
		}
		if d.practice != nil || d.knockedDown || d.stunLeft > 0 {
			return d.idleClip()
		}
		windup := d.attackWindup
		name = d.stepEnemy(s, s.pos, inRange, dt, s.playerBoxes, func(damage int, part contactBox) {
			if player.specialProtected() || player.recoveryProtected() {
				return
			}
			if s.guarding && s.faces(d.pos) {
				if m := s.level.waves; m != nil && m.tutorial != nil {
					m.tutorial.blocked = true
				}
				s.emitContact(contactFlash{point: part.center, part: part, blocked: true})
				return
			}
			first := player.hurtLeft <= .3
			player.takeHit(damage)
			s.injurySound(player, first)
			s.level.combatFX.addContactFlash(contactFlash{point: part.center, part: part})
			s.effects.playAt("action/hit01", part.center)
			if player.playerHP > 0 {
				s.creatureImpact(d)
			}
			if player.playerHP == 0 {
				s.playerCue("death_voice")
			}
		})
		if windup > 0 && d.attackWindup == 0 && !d.blockedMissile() {
			s.strikeBlessings(rl.Vector3Add(d.pos, up), d.danger)
		}
	} else {
		s.cellDeath(d.foe().name, rl.Vector3Add(d.pos, up))
	}
	return name
}

func (d *encounter) idleClip() string {
	if d.motion != nil && d.motion.stance != "" {
		return d.motion.stance + "_Stand"
	}
	return "Idle00"
}

// Keep the visual reaction per victim even when multiple enemies share a skin.
func (d *encounter) hitPose(base string, dt float32) (string, float64) {
	d.stunLeft = max(0, d.stunLeft-dt)
	if d.reactionClip != "" {
		if d.knockedDown && d.reactionTime >= d.motion.play.ClipTime(d.reactionClip) && strings.Contains(d.reactionClip, "Down") {
			front, back := "Rise_Front", "Rise_Back"
			if strings.Contains(d.reactionClip, "BackDown") {
				front, back = back, front
			}
			for _, rise := range []string{front, back, "Rise"} {
				if name := d.reactionName(rise); name != "" {
					d.reactionClip, d.reactionTime = name, 0
					break
				}
			}
		}
		if d.enemyHP > 0 && d.heldLeft <= 0 && d.dropRemaining <= 0 && d.reactionTime < d.motion.play.ClipTime(d.reactionClip) {
			at := d.reactionTime
			d.reactionTime += dt
			return d.reactionClip, float64(at)
		}
		d.reactionClip = ""
		d.knockedDown = false
	}
	return d.cellPose(base)
}

func (d *encounter) reactionName(name string) string {
	if stance := d.motion.stance; stance != "" && d.motion.play.ClipTime(stance+"_"+name) > 0 {
		return stance + "_" + name
	}
	if d.motion.play.ClipTime(name) > 0 {
		return name
	}
	return ""
}

func (d *encounter) facingPoint(point rl.Vector3) bool {
	forward := rl.Vector3Negate(cameraDirection(float64(d.facing)*rl.Deg2rad, 0))
	return rl.Vector3DotProduct(forward, rl.Vector3Subtract(point, d.pos)) >= 0
}

func (d *encounter) guardsFrom(point rl.Vector3) bool {
	if d.motion == nil || d.knockedDown || d.stunLeft > 0 || d.heldLeft > 0 {
		return false
	}
	clip := d.bodyClip
	if clip == "" {
		clip = d.motion.play.Name()
	}
	return strings.HasPrefix(strings.TrimPrefix(clip, d.motion.stance+"_"), "Guard") && d.facingPoint(point)
}

func (s *scene) faces(target rl.Vector3) bool {
	forward := rl.Vector3Negate(cameraDirection(float64(s.facing)*math.Pi/180, 0))
	dir := rl.Vector3Subtract(target, s.pos)
	dir.Y = 0
	return rl.Vector3DotProduct(forward, dir) >= 0
}

func (d *encounter) advanceSwing(dt float32) bool {
	d.comboLeft = max(0, d.comboLeft-dt)
	previous := d.playerWait
	d.playerWait = max(0, previous-dt)
	if d.playerAttack == frontGrip || d.playerAttack == backGrip || d.playerAttack == chargedStrike || d.playerAttack == guardSpecial || d.playerAttack == projection || d.playerAttack >= comboTwo && d.playerAttack <= comboFourRight {
		return previous > d.impactAt && d.playerWait <= d.impactAt
	}
	// The opening edge also drives the sound; weapon overlap continues
	// independently until the closing edge of the authored window.
	return (d.playerAttack == meleeStrike || d.playerAttack == jumpStrike) && previous > d.contactTime() && d.playerWait <= d.contactTime()
}
func (d *encounter) contactTime() float32 {
	if d.impactAt == 0 && (d.playerAttack == meleeStrike || d.playerAttack == jumpStrike) {
		return .7
	}
	return d.impactAt
}
func (d *encounter) canTarget(level *geometry, player rl.Vector3) bool {
	return d.canSeeWithin(level, player, 8)
}

func (d *encounter) canSeeWithin(level *geometry, player rl.Vector3, reach float32) bool {
	toPlayer := rl.Vector3Subtract(player, d.pos)
	distance := rl.Vector3Length(toPlayer)
	if distance > reach {
		return false
	}
	if distance < .001 {
		return true
	}
	block := level.hitWithin(rl.Vector3Add(d.pos, up), rl.Vector3Scale(toPlayer, 1/distance), distance)
	return !block.Hit || block.Distance >= distance
}

func facingDirection(dir rl.Vector3) float32 {
	return float32(math.Atan2(float64(-dir.X), float64(-dir.Z)) * 180 / math.Pi)
}

// A cast locks the target at its start. Neither pursuit nor an expired
// cooldown can skip the windup, even when line of sight has just returned.
func (d *encounter) stepEnemy(s *scene, player rl.Vector3, visible bool, dt float32, body func() []contactBox, hit func(int, contactBox)) string {
	level := s.level
	d.dangerLeft = max(0, d.dangerLeft-dt)
	foe := d.foe()
	if d.stationary && (foe.name == "Golem" || foe.name == "IronGolem") {
		if d.attackWindup == 0 {
			d.throwingStone = visible && rl.Vector3Distance(d.pos, player) > foe.reach
		}
		if d.throwingStone {
			rock := *foe
			rock.attack, rock.reach = "ThrowStone", stageRockRange
			foe = &rock
		}
	}
	if d.attackWindup > 0 {
		before := d.attackWindup
		d.attackWindup = max(0, d.attackWindup-dt)
		if cast := d.cellStrike; cast != nil {
			firing, blocked := cast.launched, cast.blocked
			cast.advance(level, before, d.attackWindup)
			if cast.launched && !firing {
				s.cellSound(foe.name, cast.kind, cast.start)
			}
			if cast.blocked && !blocked {
				d.dangerLeft = sampleTime
			}
		}
		if d.attackWindup == 0 {
			if !d.blockedMissile() {
				d.dangerLeft = sampleTime
			}
			if visible && !d.blockedMissile() && rl.Vector3Distance(player, d.pos) <= foe.reach+foe.impactRadius {
				if part, ok := d.danger.firstPart(body()); ok {
					hit(foe.damage, part)
				}
			}
			d.enemyWait = foe.recovery
		}
		return foe.attack
	}
	d.enemyWait = max(0, d.enemyWait-dt)
	toPlayer := rl.Vector3Subtract(player, d.pos)
	if visible && rl.Vector3Length(toPlayer) <= foe.reach {
		d.detourRemaining = 0
		d.facing = facingDirection(toPlayer)
		if d.enemyWait == 0 {
			d.aim, d.attackWindup = player, foe.windup
			d.danger = d.enemyStrike(foe)
			if len(d.danger.boxes) > 1 && !d.stationary && !d.danger.touches(body()) {
				// Within AI detection range but still too far for the spear.
				d.attackWindup = 0
				dir := toPlayer
				dir.Y = 0
				if rl.Vector3LengthSqr(dir) > .2 && d.chase(s, rl.Vector3Normalize(dir), dt, 0) {
					return foe.move
				}
			}
			if d.attackWindup > 0 {
				d.cellStrike = d.beginCellStrike(foe)
				if d.cellStrike == nil || d.cellStrike.kind == cellMelee {
					s.cellSound(foe.name, cellMelee, rl.Vector3Add(d.pos, up))
				}
			}
			return foe.attack
		}
		return "Idle00"
	}
	toPlayer.Y = 0
	if d.stationary {
		return "Idle00"
	}
	if foe.name == "Dragon" {
		// The original dragon starts in the air above the statue. Glide
		// towards a point above the target instead of probing for footfall.
		dest := rl.Vector3Add(player, rl.NewVector3(0, 1.7, 0))
		dir := rl.Vector3Normalize(rl.Vector3Subtract(dest, d.pos))
		step := dt * foe.speed
		if wall := level.hit(d.pos, dir); wall.Hit && wall.Distance <= step+foe.radius {
			// Holy Spring's dragons launch from the tops of maze walls.
			// Gain clearance before gliding down to a player in a passage.
			if overhead := level.hit(d.pos, up); overhead.Hit && overhead.Distance <= step+foe.radius {
				return "Idle00"
			}
			dir = up
		}
		delta := rl.Vector3Scale(dir, step)
		t := d.stepLimit(s, delta)
		next := rl.Vector3Add(d.pos, rl.Vector3Scale(delta, t))
		if s.tornadoBlocks(d, next) {
			return "Idle00"
		}
		d.pos = next
		d.facing = facingDirection(toPlayer)
		return foe.move
	}
	// In wave stages ground creatures can descend onto the player's floor.
	// Do not chase over an edge with no landing, or down past the target.
	drop := float32(0)
	if level.waves != nil {
		drop = d.pos.Y - player.Y
	}
	if rl.Vector3Length(toPlayer) > .1 && d.chase(s, rl.Vector3Normalize(toPlayer), dt, drop) {
		return foe.move
	}
	return "Idle00"
}

// Local steering uses the same solid meshes as the mage. Try a turn on
// either side of a crate, keeping the successful side for the next frame.
func (d *encounter) chase(s *scene, forward rl.Vector3, dt, drop float32) bool {
	radius := d.foe().radius
	step := dt * d.foe().speed
	if d.detourRemaining > 0 {
		if d.tryStep(s, d.detourDir, step, radius, 0) {
			d.detourRemaining -= step
			return true
		}
		d.detourRemaining = 0
	}
	for _, angle := range []float32{0, .65, -.65, math.Pi / 2, -math.Pi / 2} {
		dir := rl.Vector3RotateByAxisAngle(forward, up, angle*d.detourSign)
		allowed := float32(0)
		if angle == 0 {
			allowed = drop
		}
		if !d.tryStep(s, dir, step, radius, allowed) {
			continue
		}
		if angle < 0 {
			d.detourSign = -d.detourSign
		}
		if angle != 0 {
			d.detourDir, d.detourRemaining = dir, 2*radius
		}
		return true
	}
	return false
}

func (d *encounter) tryStep(s *scene, dir rl.Vector3, step, radius, drop float32) bool {
	level := s.level
	if level.wallContact(d.pos, dir, step, radius, .45, d.foe().height-.25).Hit {
		return false
	}
	next := rl.Vector3Add(d.pos, rl.Vector3Scale(dir, step))
	if s.tornadoBlocks(d, next) {
		return false
	}
	ground := level.hit(rl.Vector3Add(next, rl.NewVector3(0, .45, 0)), down)
	if !ground.Hit || !walkableContact(ground, d.pos.Y) {
		return false
	}
	destination := ground.Point
	if ground.Distance > 1.1 {
		destination = next
	}
	if d.stepLimit(s, rl.Vector3Subtract(destination, d.pos)) < 1 {
		return false
	}
	if ground.Distance > 1.1 {
		distance := next.Y - ground.Point.Y
		if distance > drop+.1 {
			return false
		}
		d.pos, d.facing = next, facingDirection(dir)
		d.fallSpeed, d.dropRemaining = 0, distance
		return true
	}
	d.pos, d.facing = ground.Point, facingDirection(dir)
	return true
}

func (d *encounter) draw(lights *sceneLights, sight actorSight) {
	if d.active && (d.enemyHP > 0 || d.motion != nil && d.motion.time < d.motion.play.LastFrameTime()) {
		tint := d.bodyTint
		if tint.A == 0 {
			tint = rl.White
		}
		if sight.begin(lights, d.movementBody()) {
			defer lights.scalar(lights.cameraFade, 0)
		}
		drawBM(d.model, d.pos, up, d.facing, rl.NewVector3(1, 1, 1), tint)
	}
}
