package main

import (
	"math"
	"testing"
)

func TestResonanceDistinctTagsAndDraftPreview(t *testing.T) {
	pairs := [tagBitCount][2]upgradeKind{
		{upEdge, upCadence}, {upCrit, upThunderCharge}, {upQte, upSlow},
		{upCutWave, upBladeQuake}, {upUltDamage, upEnergy}, {upArmor, upHealth}, {upDash, upMove},
	}
	for bit, pair := range pairs {
		w := newWorld(213)
		w.levels[pair[0]] = maxUpgradeLevel
		one := w.levels
		tag := runeTag(1 << bit)
		if w.stats().resonances != 0 || w.newResonances(pair[0]) != 0 || w.newResonances(pair[1]) != tag || w.levels != one {
			t.Errorf("tag %d counted a rank twice or mutated the preview", bit)
		}
		w.levels[pair[1]] = 1
		if w.stats().resonances != tag || w.newResonances(pair[1]) != 0 {
			t.Errorf("tag %d did not activate exactly once", bit)
		}
	}
	w := newWorld(41)
	w.loadout.skills = []upgradeKind{upEdge, upCrit, upEnergy, upHealth}
	w.NewRun()
	w.BeginBattle()
	w.finishStage()
	w.ContinueStageClear()
	w.choices = []upgradeKind{upPierceCrit, upEdge, upCrit}
	want := tagPrimary | tagCrit
	if got := w.newResonances(upPierceCrit); got != want {
		t.Fatalf("dual-tag preview = %b, want %b", got, want)
	}
	w.ChooseUpgrade(0)
	if w.stats().resonances != want || w.draftFocus != tagPrimary || w.newResonances(upStarSplash) != 0 {
		t.Fatalf("draft focus changed or dual tag did not resolve: %+v", w.stats())
	}
	w.NewRun()
	if w.stats().resonances != 0 || setupResonances(w.loadout) != 0 {
		t.Fatal("draft resonance leaked into next run")
	}
}

func TestResonancePrimaryAndCritAttackCadence(t *testing.T) {
	// Without 会心 there is no random crit chance. A forced crit must not
	// consume an otherwise absent RNG draw, even on a multi-frame swing.
	for wk := weaponKind(0); wk < weaponCount; wk++ {
		w := newBattleWorld(t, 199, wk, heroXingli, upPierceCrit, upStarSplash, upQte, upSlow)
		if w.stats().resonances != setupResonances(w.loadout) {
			t.Fatal("setup disagrees with combat")
		}
		for n := 1; n <= 12; n++ {
			if n == 4 {
				w.triggerQTE()
				w.triggerQTE()
			}
			expected := 1.0
			if n%4 == 0 {
				expected *= 1.30
			}
			if n == 4 {
				expected *= 1.40
			}
			crit := n%6 == 0
			if w.currentWeaponClass() == classSword {
				w.startAttack(vec{1, 0})
				w.resolveSlash()
				w.resolveSlash()
				if w.mech.swingMul != expected || w.mech.swingForceCrit != crit {
					t.Fatalf("weapon %d attack %d: mul %g crit %t", wk, n, w.mech.swingMul, w.mech.swingForceCrit)
				}
			} else {
				w.projectiles = w.projectiles[:0]
				w.firePrimary(vec{1, 0})
				p := w.projectiles[0]
				base := map[weaponKind]float64{weaponBow: 11, weaponCrossbow: 30, weaponStaff: 18, weaponChakram: 12}[wk]
				if crit {
					expected *= 1.5
				}
				if p.crit != crit || p.damage != int(math.Round(base*expected)) {
					t.Fatalf("weapon %d attack %d: damage %d crit %t", wk, n, p.damage, p.crit)
				}
			}
		}
		if w.combatRng.Uint64() != newWorld(199).combatRng.Uint64() {
			t.Fatalf("weapon %d consumed extra crit randomness", wk)
		}
	}
}

func TestResonanceCutRefund(t *testing.T) {
	w := newBattleWorld(t, 73, weaponBlade, heroBailu, upCutWave, upBladeQuake, upHealth, upEnergy)
	w.player.dashCooldown = 1
	w.startAttack(vec{1, 0})
	for range 2 {
		for i := range 2 {
			w.addProjectile(w.player.pos.add(vec{60, float64(i)}), vec{}, 6, 12, 1)
		}
		w.resolveSlash()
	}
	if w.player.dashCooldown != 0.6 || w.mech.swingCuts != 4 {
		t.Fatalf("four cuts should grant one refund: cd=%g cuts=%d", w.player.dashCooldown, w.mech.swingCuts)
	}
	w.loadout.weapon = weaponBow
	w.player.dashCooldown = 0.2
	w.firePrimary(vec{1, 0})
	w.addProjectile(w.projectiles[0].pos, vec{}, 10, 12, 1)
	w.stepProjectiles(0)
	if w.player.dashCooldown != 0 {
		t.Fatal("ranged primary cut did not clamp cooldown to zero")
	}
	w.player.dashCooldown = 1
	w.player.energy = energyMax
	w.tryUltimate(vec{1, 0})
	w.addProjectile(w.projectiles[0].pos, vec{}, 10, 12, 1)
	w.stepProjectiles(0)
	if w.player.dashCooldown != 1 {
		t.Fatal("ultimate cut incorrectly refunded cooldown")
	}
}

func TestResonanceSurvivalAndUltimate(t *testing.T) {
	w := newBattleWorld(t, 31, weaponStaff, heroXingli, upHealth, upLeech, upEnergy, upUltSize)
	p := &w.player
	p.invuln = 1
	if w.hurtPlayer(30, vec{}) {
		t.Fatal("invulnerable hit was accepted")
	}
	p.invuln = 0
	if !w.hurtPlayer(30, vec{}) || p.hp != p.maxHP-15 {
		t.Fatal("first real hit was not halved")
	}
	p.invuln = 0
	w.hurtPlayer(30, vec{})
	if p.hp != p.maxHP-45 {
		t.Fatal("second hit was discounted")
	}
	w.tryUltimate(vec{})
	if p.hp != p.maxHP-45 {
		t.Fatal("insufficient charge healed player")
	}
	p.energy = energyMax
	w.tryUltimate(vec{})
	if p.hp != p.maxHP-39 || w.healPopupAcc != 6 {
		t.Fatal("multi-shot ultimate should heal only once")
	}
	p.hp, p.energy = p.maxHP-2, energyMax
	w.tryUltimate(vec{})
	if p.hp != p.maxHP || w.healPopupAcc != 8 {
		t.Fatal("excess healing counted in popup")
	}
	w.TogglePause()
	w.RetryStage()
	w.hurtPlayer(30, vec{})
	if p.hp != p.maxHP-15 || w.runHits != 3 {
		t.Fatal("retry should restore guard and keep whole-run hit count")
	}
}

func TestResonanceHasteAndRetry(t *testing.T) {
	w := newBattleWorld(t, 2, weaponBlade, heroXingli, upMove, upReverseQi, upQte, upSlow)
	w.stepPlayer(stepInput{dashPressed: true}, stepTime)
	w.triggerQTE()
	w.TogglePause()
	w.Step(stepInput{})
	if w.mech.hasteTime != 1.5 || !w.mech.dodgeReady {
		t.Fatal("paused haste or dodge changed")
	}
	w.TogglePause()
	w.player.dashTimer = 0
	move := stepInput{move: vec{1, 0}}
	dx := playerSpeed * w.stats().moveMul * stepTime
	for _, factor := range []float64{1.2, 1} {
		x := w.player.pos.x
		w.stepPlayer(move, stepTime)
		if math.Abs(w.player.pos.x-x-dx*factor) > 1e-8 {
			t.Fatalf("haste speed mismatch: factor=%v", factor)
		}
		w.stepPlayer(stepInput{}, 1.5)
	}
	w.stepPlayer(stepInput{dashPressed: true}, stepTime)
	w.TogglePause()
	w.RetryStage()
	if w.mech.dodgeReady || w.mech.hasteTime != 0 || w.stats().resonances != tagQTE|tagMobility {
		t.Fatal("retry must keep tags and clear transient buffs")
	}
}

func TestResonanceAttackAllocs(t *testing.T) {
	w := newBattleWorld(t, 2, weaponBlade, heroXingli, upPierceCrit, upStarSplash, upQte, upSlow)
	if n := testing.AllocsPerRun(1000, func() {
		w.mech.dodgeReady = true
		w.consumePrimaryBuffs()
	}); n != 0 {
		t.Fatalf("resonant attack allocated %g times", n)
	}
}
