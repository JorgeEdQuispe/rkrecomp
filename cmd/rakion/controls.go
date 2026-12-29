package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// F-keys for local stages and practice are shared by both layouts.
type controls string

const (
	modern  controls = "moderno"
	classic controls = "clasico"
)

func profilePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "rakion-recomp", "controles.txt")
}

func initialControls(option string) (controls, error) {
	if option == "" {
		data, _ := os.ReadFile(profilePath())
		if strings.TrimSpace(string(data)) == string(classic) {
			return classic, nil
		}
		return modern, nil
	}
	switch strings.ToLower(option) {
	case "clásico", "clasico":
		return classic, nil
	case "moderno":
		return modern, nil
	}
	return "", fmt.Errorf("controles desconocidos: %s (usa moderno o clasico)", option)
}

func (s *scene) toggleControls() error {
	next := classic
	if s.controls == classic {
		next = modern
	}
	p := profilePath()
	if p == "" {
		return fmt.Errorf("no hay carpeta para guardar el perfil")
	}
	if err := savePreference(filepath.Dir(p), filepath.Base(p), string(next)); err != nil {
		return err
	}
	s.controls = next
	return nil
}

func (s *scene) guardHeld() bool {
	return rl.IsKeyDown(rl.KeyE) || s.controls == classic && rl.IsKeyDown(rl.KeyLeftShift)
}

type attackButton struct {
	pressed, held, released bool
}

func (b attackButton) wasHeld() bool {
	return b.released || b.held && !b.pressed
}

func bothAttacks(primary, secondary attackButton) bool {
	return primary.held && secondary.held && (primary.pressed || secondary.pressed)
}

const chordWindow = .05

// A held first button is not a new press when the previous swing ends.
// Keep a short grace period for the two physical switches to close.
type chordTiming [2]float32

func (c *chordTiming) simultaneous(dt float32, primary, secondary attackButton) bool {
	for i, b := range [...]attackButton{primary, secondary} {
		switch {
		case !b.held:
			c[i] = 0
		case b.pressed:
			c[i] = chordWindow + .00001
		default:
			c[i] = max(0, c[i]-dt)
		}
	}
	return c[0] > 0 && c[1] > 0 && (primary.pressed || secondary.pressed)
}

// The second switch can close a frame later than the first. Accept this
// only at the start of the first cut, before any active weapon frames.
func (d *encounter) canStartChord(dt float32) bool {
	if d.playerWait <= 0 {
		return true
	}
	w := d.blade
	if d.playerAttack != meleeStrike || w == nil || w.move != meleeStrike {
		return false
	}
	elapsed := w.duration/w.rate - d.playerWait + dt
	return elapsed <= chordWindow+.00001 && elapsed < w.open/w.rate
}

// Releasing one device while the other is held must not end a charge.
func (b attackButton) combined(other attackButton) attackButton {
	held := b.held || other.held
	wasHeld := b.wasHeld() || other.wasHeld()
	return attackButton{pressed: held && !wasHeld, held: held, released: wasHeld && !held}
}

func (s *scene) combatInput(dt float32, pad padMotion) (bool, bool) {
	return s.readCombat(dt, pad, !s.watchingGuide())
}

type desktopAttacks struct {
	left, right          attackButton
	guard, grip, forward bool
	recovery             rl.Vector3
}

// Read only the active player's device. AI and replay controls must never
// inherit a mouse press, the Mage's prayer key or a recovery direction.
func (s *scene) readCombat(dt float32, pad padMotion, local bool) (bool, bool) {
	var keys desktopAttacks
	if local {
		keys.left = mouseAttackButton(rl.MouseButtonLeft)
		keys.right = mouseAttackButton(rl.MouseButtonRight)
		keys.guard = rl.IsKeyDown(rl.KeyE)
		keys.grip = rl.IsKeyPressed(rl.KeyX)
		keys.forward = rl.IsKeyPressed(rl.KeyW)
		if s.level.duel.recovering() {
			keys.recovery = movementInput()
		}
	}
	return s.attackInputFrame(dt, pad, keys)
}

func (s *scene) attackInputFrame(dt float32, pad padMotion, keys desktopAttacks) (bool, bool) {
	forward := s.padForwardPress(pad.walk.Z) || keys.forward
	if !s.mouseLook || !s.canAttack() || s.activeActor().changingWeapon() {
		s.level.duel.chord = chordTiming{}
		s.level.duel.cancelDraw()
		s.level.duel.request, s.level.duel.chargeTime = standing, 0
		s.level.cast.charging = noSpell
		s.level.duel.resetChain()
		s.level.duel.chaos.charge, s.level.duel.chaos.special = 0, false
		return false, false
	}
	primary := pad.primary.combined(keys.left)
	secondary := pad.secondary.combined(keys.right)
	d := &s.level.duel
	if d.inStandingHit() {
		d.chord = chordTiming{}
		d.discardPrimary, d.discardSecondary = primary.held, secondary.held
		return false, false
	}
	// A held charge or automatic shot started during recoil must not fire
	// on release or on the first free frame. Fresh presses still work.
	guardStrike := (!d.discardPrimary || primary.pressed) && guardStrikePressed(keys.guard, keys.left, pad)
	primary = primary.afterStandingHit(&d.discardPrimary)
	secondary = secondary.afterStandingHit(&d.discardSecondary)
	if d := &s.level.duel; d.playerAttack.isRecovery() && d.playerWait > 0 {
		direction := keys.recovery
		if direction == (rl.Vector3{}) {
			direction = pad.walk
		}
		s.chooseRecovery(primary.pressed, secondary.pressed, direction)
		return false, false
	}
	// A mouse click while holding a trigger on another device is not a chord.
	chord := d.chord.simultaneous(dt, primary, secondary) && (bothAttacks(keys.left, keys.right) || bothAttacks(pad.primary, pad.secondary))
	if s.activeActor() != s.actor {
		prayer := keys.grip && s.actor.class.id == "mage" && d.playerWait <= 0
		return s.chaosInput(min(dt, .05), primary, secondary, chord || prayer)
	}
	// Both gamepad layouts need a grip button. The mouse uses this shortcut
	// in classic mode and retains the explicit X grip in both layouts.
	if chord && (s.controls == classic || bothAttacks(pad.primary, pad.secondary)) && d.chargeTime < chargeHoldDelay && s.basicMeleeReady() && d.canStartChord(dt) {
		d.resetChain()
		d.playerWait, d.blade = 0, nil
		d.request, d.chargeTime = frontGrip, 0
		if s.aimedOpponent(d) == nil {
			d.request = guardSpecial
		}
		d.discardPrimary, d.discardSecondary = true, true
		return false, false
	}
	if guardStrike && s.normalPrimaryEquipped() {
		d := &s.level.duel
		if !s.jumping && d.playerWait <= 0 {
			d.resetChain()
			s.guarding = false
			d.request, d.chargeTime = guardSpecial, 0
		}
		return false, false
	}
	if !s.shurikenEquipped() {
		s.queueRightFinisher(secondary)
		if s.advanceInput(dt, forward, primary.pressed, secondary.pressed) {
			s.level.duel.chargeTime = 0
			return false, false
		}
		if s.techniqueInput(dt, keys.grip, secondary.pressed, secondary.held, secondary.released) {
			return false, false
		}
	}
	return s.weaponInput(dt, primary, secondary)
}

// Solo, split-screen and the two-window room consume the same press,
// hold and release edges for the second weapon, including aerial attacks.
func (s *scene) weaponInput(dt float32, primary, secondary attackButton) (bool, bool) {
	left := primary.pressed
	if s.shurikenEquipped() {
		d := &s.level.duel
		d.request = standing
		left = d.starPress(dt, primary, s.guarding || d.techniqueLocked() || secondary.held || secondary.released)
		if !s.jumping && !s.guarding && d.playerWait == 0 && (secondary.held || secondary.released) {
			if secondary.held {
				d.chargeTime += min(dt, .05)
			}
			if secondary.released {
				tap := (d.chargeTime > 0 || secondary.pressed) && d.chargeTime < chargeHoldDelay
				if d.chargeTime+1e-6 >= rainCharge {
					s.facing = float32(s.yaw) * rl.Rad2deg
					d.request = fallingStars
				}
				d.chargeTime = 0
				return false, tap
			}
			return false, false
		}
		d.chargeTime = 0
		return left, false
	}
	released := primary.released
	gear := s.activeActor().gear()
	if gear == nil || gear.clipPrefix != "Mace" || s.activeActor() != s.actor || s.jumping {
		s.level.cast.charging = noSpell
		return s.weaponButtons(left, released, secondary.pressed)
	}
	press, release := noSpell, noSpell
	if left {
		press = magicBomb
	} else if secondary.pressed {
		press = fireBall
	}
	if released && s.level.cast.charging != fireBall {
		release = magicBomb
	} else if secondary.released {
		release = fireBall
	}
	if s.mouseLook {
		s.holdSpell(dt, press, release)
	}
	return false, false
}

func (b attackButton) afterStandingHit(discard *bool) attackButton {
	if *discard && !b.pressed {
		*discard = b.held
		return attackButton{}
	}
	*discard = false
	return b
}

func guardStrikePressed(eHeld bool, mouseLeft attackButton, pad padMotion) bool {
	return eHeld && mouseLeft.pressed || pad.guardHeld && pad.primary.pressed
}

func mouseAttackButton(button rl.MouseButton) attackButton {
	return attackButton{
		pressed:  rl.IsMouseButtonPressed(button),
		held:     rl.IsMouseButtonDown(button),
		released: rl.IsMouseButtonReleased(button),
	}
}

// Pressing inside the link window reserves I+D. Release confirms the link
// unless Swing_Draw has actually started; recovery itself is not charge time.
func (s *scene) queueRightFinisher(button attackButton) {
	d := &s.level.duel
	if !s.basicMeleeReady() || d.chargeTime >= chargeHoldDelay || d.queuedRight != standing {
		d.rightFinisherPending = standing
		return
	}
	if button.pressed && d.comboLeft > 0 {
		after := d.playerAttack
		if d.comboQueued {
			switch {
			case d.thirdBasicQueued || after == comboTwo:
				after = comboThree
			case after == meleeStrike:
				after = comboTwo
			default:
				after = standing
			}
		}
		d.rightFinisherPending = s.actor.class.rightFinisher(after)
		if d.rightFinisherPending != standing && s.actor.motion.play.ClipTime(comboClip(d.rightFinisherPending)) == 0 {
			d.rightFinisherPending = standing
		}
	}
	if button.released && d.rightFinisherPending != standing {
		d.comboQueued, d.queuedRight = true, d.rightFinisherPending
	}
	if !button.held {
		d.rightFinisherPending = standing
	}
}

// Right-button finishers are queued separately; R2 never acts as R1.
func (s *scene) weaponButtons(pressed, released, secondary bool) (bool, bool) {
	primary := s.primaryAttack(pressed, released)
	if s.normalPrimaryEquipped() {
		secondary = false
	}
	if gear := s.activeActor().gear(); gear != nil && gear.clipPrefix == "Wand" && !s.jumping {
		return secondary, primary
	}
	return primary, secondary
}

// The v292 archer tutorial calls for holding the button to aim and
// releasing it to shoot. The numerical reach is local to this client.
const bowRange = 32
const bowDrawTime = .625
const shurikenCapacity = 5
const shurikenInterval = .22
const shurikenReload = .8

func (s *scene) canAttack() bool {
	g := s.level
	if g.waves != nil && (g.waves.finished || g.waves.heldInBattle()) || g.tower != nil && g.tower.phase >= towerWon {
		return false
	}
	// A free arena has no encounter health pool until the first duel.
	return !g.duel.active && !g.inStage() || g.duel.playerHP > 0
}

func (s *scene) primaryAttack(pressed, released bool) bool {
	d := &s.level.duel
	gear := s.activeActor().gear()
	if gear == nil || (gear.clipPrefix != "Bow" && gear.clipPrefix != "Axe" && gear.clipPrefix != "Dagger") || s.jumping {
		d.cancelDraw()
		return pressed
	}
	if s.guarding || d.playerWait > 0 || !s.canAttack() {
		d.cancelDraw()
		return false
	}
	if pressed {
		d.bowDrawn = true
		d.bowHeld = 0
		if gear.clipPrefix == "Bow" {
			s.playerCue("range_draw")
		}
	}
	if d.bowDrawn {
		s.facing = float32(s.yaw) * rl.Rad2deg
	}
	if released && d.bowDrawn {
		d.bowDrawn = false
		return true
	}
	return false
}

func (d *encounter) cancelDraw() {
	d.bowDrawn, d.bowHeld, d.repeatStars = false, 0, 0
}
