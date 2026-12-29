package main

import (
	"math"
	"testing"
)

// Tests for Batch 1A rule/promise fixes: qteFlash decay, bullet-cut energy and
// cut budgets, bow light homing, stone slow, imp target lock + touchCD, Boss
// stun ordering and Boss phase-shift immunity feedback.

func TestQteFlashDecaysToZero(t *testing.T) {
	w := newBattleWorld(t, 901, weaponBlade, heroBailu)
	w.triggerQTE()
	if math.Abs(w.qteFlash-0.35) > 1e-9 || w.qteFlashAlpha() != 1 {
		t.Fatalf("after QTE trigger qteFlash=%v alpha=%v, want 0.35/1", w.qteFlash, w.qteFlashAlpha())
	}
	w.stepFX(0.20)
	if math.Abs(w.qteFlash-0.15) > 1e-6 || math.Abs(w.qteFlashAlpha()-0.15/0.35) > 1e-6 {
		t.Fatalf("after 0.20s qteFlash=%v alpha=%v, want ~0.15 fade", w.qteFlash, w.qteFlashAlpha())
	}
	w.stepFX(0.20)
	if w.qteFlash != 0 || w.qteFlashAlpha() != 0 {
		t.Fatalf("qteFlash must reach 0 after 0.35s, got %v (alpha %v)", w.qteFlash, w.qteFlashAlpha())
	}

	// Also decays through the normal Step loop once hitstop clears.
	w.triggerQTE()
	for i := 0; i < 40 && w.qteFlash > 0; i++ {
		w.Step(stepInput{})
	}
	if w.qteFlash != 0 {
		t.Fatalf("qteFlash stuck during normal world.Step: %v (hitstop=%d)", w.qteFlash, w.hitstop)
	}
}

func countFriendlyShots(w *world) int {
	n := 0
	for i := range w.projectiles {
		if w.projectiles[i].friendly {
			n++
		}
	}
	return n
}

func countTextPopup(w *world, text string) int {
	n := 0
	for i := range w.popups {
		if w.popups[i].text == text {
			n++
		}
	}
	return n
}

func TestUltimateBulletCutsNeverRefundEnergy(t *testing.T) {
	w := newBattleWorld(t, 902, weaponStaff, heroBailu)
	w.player.energy = 10
	base := w.player.pos.add(vec{150, 0})
	// One star-ring shot (gainEnergy=false, cutBudget=0) overlaps four enemy
	// bullets: it trades itself for one bullet and gives ZERO energy.
	w.addFriendlyProjectile(projectile{
		pos: base, vel: vec{}, radius: 12, damage: 22, life: 2, shape: projStar,
		pierce: -1, gainEnergy: false,
	})
	for i := range 4 {
		w.addProjectile(base.add(vec{float64(i * 3), 0}), vec{0, 0}, 10, 12, 5)
	}
	w.stepProjectiles(stepTime)
	if w.player.energy != 10 {
		t.Fatalf("ult projectile cut refunded energy: got %d, want 10", w.player.energy)
	}
	if countFriendlyShots(w) != 0 {
		t.Fatalf("star shot with cutBudget=0 should trade on first cut, remaining=%d", countFriendlyShots(w))
	}
	enemyBullets := 0
	for i := range w.projectiles {
		if !w.projectiles[i].friendly {
			enemyBullets++
		}
	}
	if enemyBullets != 3 {
		t.Fatalf("remaining enemy bullets = %d, want 3 (one cut)", enemyBullets)
	}
}

func TestSunArrowClearsUpToEightBulletsAndSurvivesUnderBudget(t *testing.T) {
	spawnCluster := func(w *world, center vec, count int) {
		for i := range count {
			off := vec{float64(i%5) * 2.0, float64(i/5) * 2.0}
			w.addProjectile(center.add(off), vec{0, 0}, 10, 12, 5)
		}
	}
	enemyBulletCount := func(w *world) int {
		n := 0
		for i := range w.projectiles {
			if !w.projectiles[i].friendly {
				n++
			}
		}
		return n
	}

	// 5 bullets (< 8): all five cleared, sun arrow SURVIVES with budget left.
	w := newBattleWorld(t, 903, weaponBow, heroBailu)
	w.player.energy = 25
	sunPos := w.player.pos.add(vec{200, 0})
	w.addFriendlyProjectile(projectile{
		pos: sunPos, vel: vec{930, 0}, radius: 40, damage: 58, life: 1.15,
		shape: projSunArrow, pierce: -1, cutBudget: sunArrowCutBudget,
	})
	nextPos := sunPos.add(vec{930 * stepTime, 0})
	spawnCluster(w, nextPos, 5)
	w.stepProjectiles(stepTime)
	if got := enemyBulletCount(w); got != 0 {
		t.Fatalf("sun arrow left %d of 5 clustered enemy bullets, want 0", got)
	}
	if got := countFriendlyShots(w); got != 1 {
		t.Fatalf("sun arrow died after only 5 bullets (<8): friendly shots = %d", got)
	}
	if w.player.energy != 25 {
		t.Fatalf("sun arrow refunded energy on 5 cuts: energy=%d, want 25", w.player.energy)
	}
	if w.projectiles[0].cutBudget != sunArrowCutBudget-5 {
		t.Fatalf("sun arrow remaining cutBudget = %d, want %d", w.projectiles[0].cutBudget, sunArrowCutBudget-5)
	}

	// 10 clustered bullets (> 8): exactly 8 cleared and arrow dissipates on
	// the 8th without touching the remaining 2; energy still unchanged.
	w2 := newBattleWorld(t, 904, weaponBow, heroBailu)
	w2.player.energy = 50
	w2.addFriendlyProjectile(projectile{
		pos: sunPos, vel: vec{930, 0}, radius: 40, damage: 58, life: 1.15,
		shape: projSunArrow, pierce: -1, cutBudget: sunArrowCutBudget,
	})
	spawnCluster(w2, nextPos, 10)
	w2.stepProjectiles(stepTime)
	if got := enemyBulletCount(w2); got != 2 {
		t.Fatalf("sun arrow with 10 overlapping bullets cleared down to %d left, want 2 (cut exactly 8)", got)
	}
	if got := countFriendlyShots(w2); got != 0 {
		t.Fatalf("sun arrow should dissipate after its 8-bullet budget, remaining=%d", got)
	}
	if w2.player.energy != 50 {
		t.Fatalf("sun arrow refunded energy on 8 cuts: energy=%d, want 50", w2.player.energy)
	}
}

func TestBowLightHomingCurvesNearTargetsOnly(t *testing.T) {
	w := newBattleWorld(t, 905, weaponBow, heroBailu)
	w.player.pos = vec{680, 430}
	w.player.prev = w.player.pos
	// Near target slightly below the straight +x line (inside 520 lock range
	// measured from the projectile spawn position).
	near := enemyByID(w, w.addEnemy(kindMist, w.player.pos.add(vec{200, 70})))
	near.action, near.actionTimer = actRest, 999
	w.firePrimary(vec{1, 0})
	if len(w.projectiles) != 1 || !w.projectiles[0].homing {
		t.Fatalf("bow projectile missing or not homing: %+v", w.projectiles)
	}
	w.stepProjectiles(stepTime)
	ang1 := math.Atan2(w.projectiles[0].vel.y, w.projectiles[0].vel.x)
	if ang1 <= 0.005 || ang1 >= math.Atan2(70.0, 200.0) {
		t.Fatalf("bow arrow did not gently turn toward near off-axis target: vel angle=%.5f rad", ang1)
	}

	// Far target behind-left of the keeper while firing right: >520px from
	// the projectile spawn and only gets farther as the arrow flies right.
	w2 := newBattleWorld(t, 906, weaponBow, heroBailu)
	w2.player.pos = vec{680, 430}
	w2.player.prev = w2.player.pos
	farOffset := vec{-480, -170} // world (200, 260), inside the ellipse
	far := enemyByID(w2, w2.addEnemy(kindMist, w2.player.pos.add(farOffset)))
	w2.firePrimary(vec{1, 0})
	prDistFromSpawn := far.pos.sub(w2.projectiles[0].pos).len()
	if prDistFromSpawn <= 520 {
		t.Fatalf("test setup: far enemy dist from projectile spawn = %.2f, want > 520", prDistFromSpawn)
	}
	far.action, far.actionTimer = actRest, 999
	w2.stepProjectiles(stepTime)
	if ang := math.Atan2(w2.projectiles[0].vel.y, w2.projectiles[0].vel.x); math.Abs(ang) > 1e-9 {
		t.Fatalf("far target outside homingRange bent the arrow: angle=%.6f", ang)
	}
}

func TestStoneChaseUsesSlowScale(t *testing.T) {
	w := newBattleWorld(t, 907, weaponBlade, heroBailu)
	w.player.pos = vec{640, 500}
	id := w.addEnemy(kindStone, w.player.pos.add(vec{-400, 0}))
	e := enemyByID(w, id)
	e.action = actChase
	w.applySlow(e, 4.0, 0.45)
	scale := e.moveScale()
	if math.Abs(scale-0.55) > 1e-9 {
		t.Fatalf("slow moveScale = %v, want 0.55", scale)
	}
	before := e.pos
	w.stepStone(e, stepTime)
	moved := e.pos.x - before.x // stone is left of keeper and chases right (+x)
	want := e.speed * scale * stepTime
	if math.Abs(moved-want) > 1e-6 || moved >= e.speed*stepTime-1e-3 {
		t.Fatalf("slowed stone chase moved %.6f, want %.6f (unscaled %.6f)", moved, want, e.speed*stepTime)
	}
}

func TestImpLocksLandingTargetAndBossStunDecays(t *testing.T) {
	w := newBattleWorld(t, 908, weaponBlade, heroBailu)
	e := enemyByID(w, w.addEnemy(kindImp, w.player.pos.add(vec{240, 0})))
	e.cooldown = 0
	w.stepImp(e, stepTime)
	if e.action != actWindup {
		t.Fatalf("imp did not enter windup: %v", e.action)
	}
	locked := e.targetPos
	if locked != w.player.pos {
		t.Fatalf("imp targetPos = %v, want player pos at windup start %v", locked, w.player.pos)
	}
	// Keeper moves before the 0.35s cast completes: the rune must still land
	// on the locked telegraph spot, not teleport to the new player spot.
	w.player.pos = w.player.pos.add(vec{0, -60})
	for i := 0; i < 40 && len(w.hazards) == 0; i++ {
		w.stepImp(e, stepTime)
	}
	if len(w.hazards) != 1 || w.hazards[0].pos != locked {
		t.Fatalf("imp hazard pos = %+v, want locked target %v", w.hazards, locked)
	}
	if math.Abs(w.hazards[0].radius-95) > 1e-9 {
		t.Fatalf("imp hazard radius = %v, want 95", w.hazards[0].radius)
	}

	// Stun must decay even for bosses (decay runs before the Boss branch).
	boss := enemyByID(w, w.addEnemy(kindBoss, w.player.pos.add(vec{-200, -50})))
	boss.stun = 0.05
	w.stepEnemy(boss, stepTime)
	if boss.stun <= 0 || boss.stun >= 0.05 {
		t.Fatalf("boss stun did not decay: got %v, want between 0 and 0.05", boss.stun)
	}
}

func TestBossPhaseShiftImmunityFeedbackIsBoundedAndGivesNoEnergy(t *testing.T) {
	w := newBattleWorld(t, 909, weaponBlade, heroBailu)
	w.player.energy = 12
	id := w.addEnemy(kindBoss, w.player.pos.add(vec{0, -160}))
	boss := enemyByID(w, id)
	boss.hp = boss.maxHP / 2
	boss.action = actPhaseShift
	boss.actionTimer = 0.8

	for range 3 {
		w.hitEnemyWithFeedback(boss, 60, vec{1, 0}, 100, 1, true, true, hitFeedback{crit: true})
	}
	if boss.hp != boss.maxHP/2 || w.player.energy != 12 {
		t.Fatalf("shielded boss took damage or gave energy: hp=%d energy=%d", boss.hp, w.player.energy)
	}
	if got := countTextPopup(w, "护灯免伤"); got != 1 {
		t.Fatalf("phase-shift hits during 0.35s throttle produced %d popups, want 1", got)
	}
	if w.shieldFeedbackCD <= 0 || len(w.shockwaves) == 0 {
		t.Fatalf("shielded hits missing visual feedback: cd=%v shockwaves=%d", w.shieldFeedbackCD, len(w.shockwaves))
	}

	w.stepFX(0.4)
	w.hitEnemyWithFeedback(boss, 60, vec{1, 0}, 100, 1, true, true, hitFeedback{})
	if got := countTextPopup(w, "护灯免伤"); got != 2 {
		t.Fatalf("after throttle window a new hit should show feedback again: got %d, want 2", got)
	}
}
