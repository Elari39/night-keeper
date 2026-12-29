package main

import (
	"fmt"
	"math"
	"slices"
	"testing"
)

func TestRunHitsAndDodgesIncludeRetriedAttempts(t *testing.T) {
	w := newBattleWorld(t, 71, weaponBlade, heroBailu)
	w.triggerQTE()
	if !w.hurtPlayer(999, vec{}) || w.player.hp != 1 || w.hurtPlayer(999, vec{}) || w.runHits != 1 || w.stageHits != 1 {
		t.Fatal("moon shield must count once, invulnerability must not count")
	}
	w.player.invuln = 0
	w.hurtPlayer(999, vec{})
	if w.state != stateDefeat || w.runHits != 2 {
		t.Fatal("fatal hit missing from run")
	}
	w.RetryStage()
	if w.runHits != 2 || w.runQtes != 1 || w.stageHits != 0 || w.stageQtes != 0 {
		t.Fatal("retry did not separate run totals from attempt totals")
	}
	w.hurtPlayer(1, vec{})
	w.triggerQTE()
	w.TogglePause()
	w.RetryStage()
	if w.runHits != 3 || w.runQtes != 2 || w.stageHits != 0 || w.stageQtes != 0 {
		t.Fatal("manual retry lost hits or dodges")
	}
	w.NewRun()
	if w.runHits != 0 || w.runQtes != 0 {
		t.Fatal("new run inherited the previous run's totals")
	}
}

func TestStageHealMatchesDisplayedPercentage(t *testing.T) {
	for _, percent := range []int{30, 40} {
		w := newWorld(72)
		if percent == 40 {
			w.runMode, w.affixPos = runModeDaily, 3
		}
		w.NewRun()
		w.BeginBattle()
		w.player.hp = 1
		want := 1 + (w.player.maxHP*percent+99)/100
		w.finishStage()
		for _, state := range []gameState{stateStageClear, stateUpgrade} {
			if w.state != state || w.player.hp != want || stageHealLabel(w) != fmt.Sprintf("过关回复 %d%%", percent) {
				t.Fatalf("state %v: hp %d (want %d), label %q", w.state, w.player.hp, want, stageHealLabel(w))
			}
			w.ContinueStageClear()
		}
	}
}

// combatWorld builds a live battle arena with no queued spawns. A very distant
// wave break keeps progress() from declaring a clear while a test drives the
// battle by hand.
func combatWorld(stage int) *world {
	w := newWorld(7)
	w.NewRun()
	resetRuneLevels(w)
	w.BeginBattle()
	w.stage = stage
	w.clearBattlefield()
	w.prepareStage(true)
	w.state = stateBattle
	w.waveBreak = 1e9
	w.attempts = 1
	return w
}

func TestSlashComboDamageArcAndEnergy(t *testing.T) {
	runCombo := func(t *testing.T, w *world) {
		t.Helper()
		in := stepInput{attackHeld: true, attackDir: vec{1, 0}}
		ended := false
		thirdStagger := false
		for i := 0; i < 140; i++ {
			w.Step(in)
			for j := range w.enemies {
				e := &w.enemies[j]
				if e.kind == kindStone && e.maxHP-e.hp == 44 && e.stun > 0 && e.knockLeft > 0 {
					thirdStagger = true
				}
			}
			if i > 10 && w.player.attackStep == 2 && w.player.attackTimer == 0 && w.player.comboTimer > 0 {
				ended = true
				break
			}
		}
		if !ended {
			t.Fatal("three-hit combo did not finish")
		}
		if len(w.enemies) == 1 && w.enemies[0].maxHP-w.enemies[0].hp == 44 && !thirdStagger {
			t.Fatal("third hit did not stagger or knock back the target")
		}
	}

	t.Run("hits a target in front once per swing", func(t *testing.T) {
		w := combatWorld(0)
		w.addEnemy(kindStone, w.player.pos.add(vec{80, 0}))
		e := &w.enemies[0]
		e.action = actRest
		e.actionTimer = 999
		runCombo(t, w)
		if e.hp != 66 {
			t.Fatalf("dummy hp after combo = %d, want 66 (12+12+20)", e.hp)
		}
		if want := gainedEnergy(w, energyPerEnemyHit) * 3; w.player.energy != want {
			t.Fatalf("energy after three hits = %d, want %d", w.player.energy, want)
		}
		if w.kills != 0 {
			t.Fatalf("dummy should still be alive, kills=%d", w.kills)
		}
	})

	for _, tc := range []struct {
		name string
		off  vec
	}{
		{"behind the keeper", vec{-80, 0}},
		{"out of reach in front", vec{220, 0}},
		{"off the swing arc", vec{0, 100}},
	} {
		t.Run("misses target "+tc.name, func(t *testing.T) {
			w := combatWorld(0)
			w.addEnemy(kindStone, w.player.pos.add(tc.off))
			e := &w.enemies[0]
			e.action = actRest
			e.actionTimer = 999
			runCombo(t, w)
			if e.hp != e.maxHP {
				t.Fatalf("out-of-arc dummy took damage: hp=%d/%d", e.hp, e.maxHP)
			}
			if w.player.energy != 0 {
				t.Fatalf("misses granted energy: %d", w.player.energy)
			}
		})
	}
}

func TestSlashComboResetsAfterGrace(t *testing.T) {
	w := combatWorld(0)
	w.Step(stepInput{attackHeld: true, attackDir: vec{1, 0}})
	for i := 0; i < 80 && w.player.attackTimer > 0; i++ {
		w.Step(stepInput{})
	}
	if w.player.attackStep != 0 || w.player.attackTimer != 0 || w.player.comboIndex != 1 {
		t.Fatalf("after first swing: step=%d timer=%v combo=%d", w.player.attackStep, w.player.attackTimer, w.player.comboIndex)
	}
	for range 20 {
		w.Step(stepInput{})
	}
	if w.player.comboIndex != 1 {
		t.Fatalf("combo reset too early: combo=%d (grace should still be running)", w.player.comboIndex)
	}
	for range 20 {
		w.Step(stepInput{})
	}
	if w.player.comboIndex != 0 {
		t.Fatalf("combo did not reset after grace: combo=%d", w.player.comboIndex)
	}
}

func TestDashIFramesDistanceAndCooldown(t *testing.T) {
	w := combatWorld(0)
	start := w.player.pos
	w.Step(stepInput{move: vec{1, 0}, dashPressed: true})
	if w.player.dashTimer <= 0 || w.player.dashCooldown <= 0 || w.player.dashInvuln <= 0 {
		t.Fatalf("dash did not start: timer=%v cooldown=%v invuln=%v",
			w.player.dashTimer, w.player.dashCooldown, w.player.dashInvuln)
	}
	if w.hurtPlayer(10, w.player.pos) || w.player.hp != 100 {
		t.Fatal("player was damageable during the dash")
	}
	for range 8 {
		w.Step(stepInput{move: vec{1, 0}})
	}
	if w.hurtPlayer(10, w.player.pos) {
		t.Fatal("player was damageable between dash movement and dash tail")
	}
	for range 2 {
		w.Step(stepInput{move: vec{1, 0}})
	}
	if w.player.dashTimer != 0 {
		t.Fatalf("dash movement did not finish by tick 11: timer=%v", w.player.dashTimer)
	}
	dashEnd := w.player.pos
	if moved := dashEnd.x - start.x; moved < 170 || moved > 176 {
		t.Fatalf("dash moved %v px, want about 170", moved)
	}
	if w.hurtPlayer(10, w.player.pos) {
		t.Fatal("player was damageable during the dash tail i-frames")
	}
	for range 6 {
		w.Step(stepInput{})
	}
	if !w.hurtPlayer(10, w.player.pos) || w.player.hp != 90 {
		t.Fatalf("hurt after dash i-frames: hp=%d invuln=%v dashInvuln=%v", w.player.hp, w.player.invuln, w.player.dashInvuln)
	}
	if w.hurtPlayer(10, w.player.pos) || w.player.hp != 90 {
		t.Fatal("hurt i-frames did not block an immediate second hit")
	}
	w.Step(stepInput{move: vec{0, 1}, dashPressed: true})
	if w.player.dashTimer != 0 {
		t.Fatal("dash started again while still on cooldown")
	}
	for range 110 {
		w.Step(stepInput{})
	}
	w.Step(stepInput{move: vec{0, 1}, dashPressed: true})
	if w.player.dashTimer <= 0 {
		t.Fatal("dash did not become available again after its cooldown")
	}

	w2 := combatWorld(0)
	w2.levels[upDash] = maxUpgradeLevel
	w2.Step(stepInput{dashPressed: true})
	if want := baseDashCooldown * 0.59; math.Abs(w2.player.dashCooldown-want) > 1e-9 {
		t.Fatalf("upgraded dash cooldown = %v, want %v", w2.player.dashCooldown, want)
	}
}

func TestSlashCutsProjectilesInTheArc(t *testing.T) {
	w := combatWorld(0)
	base := w.player.pos
	w.addEnemy(kindStone, base.add(vec{-350, 0}))
	w.enemies[0].action = actRest
	w.enemies[0].actionTimer = 999
	w.addProjectile(base.add(vec{60, 0}), vec{}, 10, 12, 5)
	w.addProjectile(base.add(vec{240, 0}), vec{}, 10, 12, 5)
	for range 10 {
		w.Step(stepInput{attackHeld: true, attackDir: vec{1, 0}})
	}
	if len(w.projectiles) != 1 {
		t.Fatalf("projectiles after slash = %d, want only the far one", len(w.projectiles))
	}
	if w.projectiles[0].pos.sub(base).len() < 100 {
		t.Fatalf("near projectile should have been cut, remaining=%+v", w.projectiles[0])
	}
	if want := gainedEnergy(w, energyPerCut); w.player.energy != want {
		t.Fatalf("energy after cutting one projectile = %d, want %d", w.player.energy, want)
	}
	if !slices.Contains(w.events, evCut) {
		t.Error("cutting a projectile did not emit evCut")
	}
}

func TestBurstRequiresFullEnergyAreaDamageAndKnockback(t *testing.T) {
	w := combatWorld(0)
	base := w.player.pos
	stoneID := w.addEnemy(kindStone, base.add(vec{110, 0}))
	farMistID := w.addEnemy(kindMist, base.add(vec{400, 0}))
	nearMistID := w.addEnemy(kindMist, base.add(vec{-60, 0}))
	bossID := w.addEnemy(kindBoss, base.add(vec{0, -140}))
	w.addProjectile(base.add(vec{50, 0}), vec{}, 10, 12, 5)
	w.addProjectile(base.add(vec{-300, 0}), vec{}, 10, 12, 5)

	w.Step(stepInput{burstPressed: true})
	if w.player.energy != 0 || len(w.enemies) != 4 || len(w.projectiles) != 2 {
		t.Fatalf("burst fired without full energy: energy=%d enemies=%d projectiles=%d",
			w.player.energy, len(w.enemies), len(w.projectiles))
	}
	if enemyByID(w, stoneID).hp != 110 || w.kills != 0 {
		t.Fatal("burst without full energy damaged enemies")
	}
	stoneBefore := enemyByID(w, stoneID).action
	if stoneBefore != actTelegraph {
		t.Fatalf("stone dummy setup: action=%v, want telegraph", stoneBefore)
	}

	w.player.energy = energyMax
	w.Step(stepInput{burstPressed: true})
	if want := gainedEnergy(w, energyPerKill); w.player.energy != want {
		// The burst spends the full meter; the one mistling it kills then
		// contributes its normal kill energy immediately afterwards.
		t.Fatalf("energy after burst = %d, want %d (kill refund only)", w.player.energy, want)
	}
	if w.player.invuln < burstInvuln-1e-9 {
		t.Fatalf("burst invulnerability = %v, want at least %v", w.player.invuln, burstInvuln)
	}
	stone := enemyByID(w, stoneID)
	if stone == nil || stone.hp != 110-42 {
		t.Fatalf("near stone hp = %v, want %d", stone, 110-42)
	}
	if stone.stun <= 0 || stone.action != actRest || stone.knockLeft <= 0 || stone.knockLeft >= 160 {
		t.Fatalf("near stone should be interrupted, stunned and knocked: action=%v stun=%v knock=%v",
			stone.action, stone.stun, stone.knockLeft)
	}
	if enemyByID(w, nearMistID) != nil {
		t.Fatal("mistling within burst radius should have been defeated")
	}
	far := enemyByID(w, farMistID)
	if far == nil || far.hp != far.maxHP {
		t.Fatalf("far mistling should be untouched: %+v", far)
	}
	boss := enemyByID(w, bossID)
	if boss == nil || boss.hp != bossMaxHP-42 || boss.phase != 1 || boss.stun != 0 || boss.knockLeft != 0 {
		t.Fatalf("boss should take burst damage without knockback or stun: %+v", boss)
	}
	if len(w.projectiles) != 1 || w.projectiles[0].pos.x >= w.player.pos.x {
		t.Fatalf("projectiles after burst = %+v, want only the far one", w.projectiles)
	}
	if w.kills != 1 {
		t.Fatalf("kills after burst = %d, want 1", w.kills)
	}
	if len(w.shockwaves) == 0 {
		t.Fatal("burst did not spawn a shockwave")
	}
	foundWave := false
	for _, sw := range w.shockwaves {
		if math.Abs(sw.maxRadius-w.burstRadius()) < 1e-9 {
			foundWave = true
		}
	}
	if !foundWave {
		t.Fatalf("no shockwave with burst radius %v in %+v", w.burstRadius(), w.shockwaves)
	}
	if !slices.Contains(w.events, evBurst) {
		t.Error("burst did not emit evBurst")
	}
	if w.hurtPlayer(10, w.player.pos) {
		t.Fatal("burst i-frames did not block immediate damage")
	}
}

func TestHurtInvulnerabilityAndDefeat(t *testing.T) {
	w := combatWorld(0)
	if !w.hurtPlayer(10, w.player.pos) || w.player.hp != 90 {
		t.Fatalf("first hurt: hp=%d", w.player.hp)
	}
	if w.hurtPlayer(5, w.player.pos) || w.player.hp != 90 {
		t.Fatal("hurts during i-frames should be ignored")
	}
	// The hurt reaction starts a brief hitstop, then invulnerability ticks down.
	for range 48 {
		w.Step(stepInput{})
	}
	if w.player.invuln > 0 {
		t.Fatalf("hurt invulnerability should have expired: %v", w.player.invuln)
	}
	if !w.hurtPlayer(15, w.player.pos) || w.player.hp != 75 {
		t.Fatalf("hurt after i-frames: hp=%d", w.player.hp)
	}
	w.player.invuln, w.player.dashInvuln, w.player.dashTimer = 0, 0, 0
	w.player.hp = 5
	if !w.hurtPlayer(9, w.player.pos) {
		t.Fatal("lethal hurt was rejected")
	}
	if w.player.hp != 0 || w.state != stateDefeat || w.paused {
		t.Fatalf("lethal hit: hp=%d state=%v paused=%v", w.player.hp, w.state, w.paused)
	}
	if w.Step(stepInput{}) {
		t.Fatal("defeat state must not keep simulating")
	}
	if w.hurtPlayer(10, w.player.pos) {
		t.Fatal("dead keeper accepted another hit")
	}
}

func TestMistChasesAndContacts(t *testing.T) {
	w := combatWorld(0)
	w.addEnemy(kindMist, w.player.pos.add(vec{220, 0}))
	startX := w.enemies[0].pos.x
	for range 10 {
		w.Step(stepInput{})
	}
	moved := startX - w.enemies[0].pos.x
	if math.Abs(moved-17.5) > 0.4 {
		t.Fatalf("mist moved %v px toward player in 10 ticks, want 17.5", moved)
	}
	if w.player.hp != 100 {
		t.Fatalf("distant mist hurt player: hp=%d", w.player.hp)
	}

	w2 := combatWorld(0)
	w2.addEnemy(kindMist, w2.player.pos.add(vec{34, 0}))
	w2.Step(stepInput{})
	if w2.player.hp != 90 {
		t.Fatalf("mist contact hp = %d, want 90", w2.player.hp)
	}
	e := &w2.enemies[0]
	if e.cooldown <= 0 || e.stun <= 0 || e.knockLeft <= 0 {
		t.Fatalf("mist contact reaction: cooldown=%v stun=%v knock=%v", e.cooldown, e.stun, e.knockLeft)
	}
	if w2.player.invuln <= 0 {
		t.Fatal("mist contact did not trigger player i-frames")
	}
}

func TestMothWindupFiresAimedProjectile(t *testing.T) {
	w := combatWorld(0)
	w.addEnemy(kindMoth, w.player.pos.add(vec{300, 0}))
	e := &w.enemies[0]
	e.cooldown = 0
	w.stepMoth(e, stepTime)
	if e.action != actWindup || math.Abs(e.actionTimer-0.35) > 1e-9 || len(w.projectiles) != 0 {
		t.Fatalf("moth windup: action=%v timer=%v projectiles=%d", e.action, e.actionTimer, len(w.projectiles))
	}
	for i := 0; i < 25 && len(w.projectiles) == 0; i++ {
		w.stepMoth(e, stepTime)
	}
	if len(w.projectiles) != 1 {
		t.Fatalf("moth shot count = %d, want 1", len(w.projectiles))
	}
	pr := w.projectiles[0]
	if math.Abs(pr.vel.len()-190) > 1e-6 || pr.vel.x >= 0 || math.Abs(pr.vel.y) > 1e-6 {
		t.Fatalf("moth shot velocity = %+v, want 190 px/s straight at the player", pr.vel)
	}
	if pr.damage != 12 || math.Abs(pr.life-6.0) > 1e-9 {
		t.Fatalf("moth shot damage=%d life=%v, want 12/6", pr.damage, pr.life)
	}
	if math.Abs(e.cooldown-2.0) > 1e-9 || e.action != actChase {
		t.Fatalf("moth after firing: action=%v cooldown=%v", e.action, e.cooldown)
	}
	for range 10 {
		w.stepMoth(e, stepTime)
	}
	if len(w.projectiles) != 1 {
		t.Fatalf("moth fired again before cooldown: projectiles=%d", len(w.projectiles))
	}

	w2 := combatWorld(0)
	w2.addEnemy(kindMoth, w2.player.pos.add(vec{260, 0}))
	e2 := &w2.enemies[0]
	e2.action, e2.actionTimer, e2.cooldown = actWindup, 0.2, 0
	w2.hitEnemy(e2, 12, vec{1, 0}, 10, 0.25, true, true)
	if e2.hp != 12 || e2.action != actChase || e2.cooldown < 0.8 || e2.stun <= 0 {
		t.Fatalf("interrupted moth: hp=%d action=%v cooldown=%v stun=%v", e2.hp, e2.action, e2.cooldown, e2.stun)
	}
}

func TestStoneTelegraphChargeAndInterrupt(t *testing.T) {
	w := combatWorld(0)
	w.addEnemy(kindStone, w.player.pos.add(vec{220, 0}))
	e := &w.enemies[0]
	startX := e.pos.x
	w.Step(stepInput{})
	if e.action != actTelegraph || math.Abs(e.actionTimer-0.75) > 1e-9 {
		t.Fatalf("stone approach: action=%v timer=%v, want telegraph 0.75", e.action, e.actionTimer)
	}
	if e.pos.x != startX {
		t.Fatalf("stone moved while starting its telegraph: %v -> %v", startX, e.pos.x)
	}
	hit := false
	for range 180 {
		w.Step(stepInput{})
		if w.player.hp < 100 {
			hit = true
			break
		}
	}
	if !hit {
		t.Fatal("stone charge never connected")
	}
	if w.player.hp != 78 {
		t.Fatalf("stone charge damage = %d, hp=%d", 100-w.player.hp, w.player.hp)
	}
	if e.action != actCharge || !e.chargeHit {
		t.Fatalf("at contact: action=%v chargeHit=%v, want charge/true", e.action, e.chargeHit)
	}
	for range 12 {
		w.Step(stepInput{})
	}
	if w.player.hp != 78 {
		t.Fatalf("stone charge hit more than once: hp=%d", w.player.hp)
	}
	if e.action != actRest {
		t.Fatalf("stone action after charge = %v, want rest", e.action)
	}

	w2 := combatWorld(0)
	w2.addEnemy(kindStone, w2.player.pos.add(vec{200, 0}))
	e2 := &w2.enemies[0]
	w2.stepStone(e2, stepTime)
	if e2.action != actTelegraph {
		t.Fatalf("stone setup action = %v", e2.action)
	}
	w2.hitEnemy(e2, 12, vec{1, 0}, 10, 0.10, false, true)
	if e2.hp != 98 || e2.action != actTelegraph || e2.chargeHit {
		t.Fatalf("non-interrupt hit changed telegraph: hp=%d action=%v hit=%v", e2.hp, e2.action, e2.chargeHit)
	}
	w2.hitEnemy(e2, 15, vec{1, 0}, 80, 0.25, true, false)
	if e2.hp != 83 || e2.action != actRest || e2.chargeHit || e2.dir != (vec{}) || e2.stun <= 0 {
		t.Fatalf("interrupted stone: hp=%d action=%v chargeHit=%v dir=%+v stun=%v",
			e2.hp, e2.action, e2.chargeHit, e2.dir, e2.stun)
	}
}

func TestBossPhaseShiftFanRingAndSummonCap(t *testing.T) {
	w := combatWorld(2)
	w.addEnemy(kindBoss, w.player.pos.add(vec{0, -180}))
	e := &w.enemies[0]
	w.hitEnemy(e, 260, vec{0, 1}, 0, 0, false, true)
	if e.hp != 260 || e.phase != 2 || e.action != actPhaseShift || math.Abs(e.actionTimer-1.0) > 1e-9 {
		t.Fatalf("phase transition: hp=%d phase=%d action=%v timer=%v", e.hp, e.phase, e.action, e.actionTimer)
	}
	if !slices.Contains(w.events, evBossPhase) {
		t.Error("phase transition did not emit evBossPhase")
	}
	hpBefore := e.hp
	w.hitEnemy(e, 100, vec{0, 1}, 0, 0, false, true)
	if e.hp != hpBefore {
		t.Fatalf("boss took damage during phase shift: %d -> %d", hpBefore, e.hp)
	}
	for i := 0; i < 80 && e.action == actPhaseShift; i++ {
		w.stepBoss(e, stepTime)
	}
	if e.action != actChase {
		t.Fatalf("phase shift did not finish into chase: action=%v timer=%v", e.action, e.actionTimer)
	}

	// Ring volley now has an explicit telegraph (actRingWindup) before any
	// projectile spawns, and ringCD starts when the volley fires.
	e.action = actChase
	e.fanCD, e.chargeCD, e.summonCD = 999, 999, 999
	e.ringCD = 0
	w.projectiles, w.pending = nil, nil
	w.stepBoss(e, stepTime)
	if e.action != actRingWindup || len(w.projectiles) != 0 || len(w.pending) != 0 {
		t.Fatalf("ring telegraph start: action=%v proj=%d pending=%d, want ringWindup/0/0",
			e.action, len(w.projectiles), len(w.pending))
	}
	for i := 0; i < 60 && e.action == actRingWindup; i++ {
		w.stepBoss(e, stepTime)
	}
	if e.action != actChase || len(w.projectiles) != 10 || math.Abs(e.ringCD-8.0) > 1e-9 {
		t.Fatalf("ring after telegraph = action=%v proj=%d ringCD=%v, want chase/10/8.0",
			e.action, len(w.projectiles), e.ringCD)
	}

	// Summons run in clean chase with their own CD and cap of 4 adds.
	w.projectiles, w.pending = nil, nil
	e.action = actChase
	e.fanCD, e.chargeCD, e.ringCD = 999, 999, 999
	e.summonCD = 0
	w.stepBoss(e, stepTime)
	if len(w.pending) != 2 || math.Abs(e.summonCD-12.0) > 1e-9 {
		t.Fatalf("phase 2 summon pending = %d summonCD=%v, want 2 and 12.0", len(w.pending), e.summonCD)
	}
	e.summonCD = 0
	w.stepBoss(e, stepTime)
	if len(w.pending) != 4 {
		t.Fatalf("second summon should bring pending adds to cap 4, got %d", len(w.pending))
	}
	e.summonCD = 0
	w.stepBoss(e, stepTime)
	if len(w.pending) != 4 {
		t.Fatalf("summon cap 4 was exceeded: pending=%d", len(w.pending))
	}

	w2 := combatWorld(0)
	w2.addEnemy(kindBoss, w2.player.pos.add(vec{0, -150}))
	b2 := &w2.enemies[0]
	w2.fireBossFan(b2)
	if len(w2.projectiles) != 5 {
		t.Fatalf("phase 1 fan projectiles = %d, want 5", len(w2.projectiles))
	}
	for _, pr := range w2.projectiles {
		if math.Abs(pr.vel.len()-175) > 1e-6 {
			t.Fatalf("fan projectile speed = %v, want 175", pr.vel.len())
		}
	}
	b2.phase = 2
	w2.projectiles = nil
	w2.fireBossFan(b2)
	if len(w2.projectiles) != 7 {
		t.Fatalf("phase 2 fan projectiles = %d, want 7", len(w2.projectiles))
	}
}

func TestBossDeathEntersStageClearThenVictory(t *testing.T) {
	lastStage := len(stageDefs) - 1
	w := combatWorld(lastStage)
	w.addEnemy(kindBoss, w.player.pos.add(vec{0, -150}))
	e := &w.enemies[0]
	w.fireBossRing(e)
	w.hitEnemy(e, 1000, vec{0, 1}, 0, 0, false, true)
	if !w.bossDefeated || w.kills != 1 || e.hp != 0 {
		t.Fatalf("boss death: defeated=%v kills=%d hp=%d", w.bossDefeated, w.kills, e.hp)
	}
	// The killing blow leaves a short hitstop before the stage-clear panel;
	// victory only follows once that panel is confirmed.
	for range 8 {
		if w.state == stateStageClear {
			break
		}
		w.Step(stepInput{})
	}
	if w.state != stateStageClear {
		t.Fatalf("state after boss death = %v, want stage clear", w.state)
	}
	if len(w.enemies) != 0 || len(w.projectiles) != 0 {
		t.Fatalf("stage clear left enemies=%d projectiles=%d", len(w.enemies), len(w.projectiles))
	}
	if len(w.stageSummaries) != 1 || w.stageSummaries[0].stage != lastStage || w.stageSummaries[0].kills != 1 {
		t.Fatalf("boss clear summary = %+v, want final stage with one kill", w.stageSummaries)
	}
	w.ContinueStageClear()
	if w.state != stateVictory || !slices.Contains(w.events, evVictory) {
		t.Fatalf("state after confirming the final clear = %v, want victory", w.state)
	}
}

func TestRetryFromPauseAndDefeatKeepsUpgrades(t *testing.T) {
	w := newWorld(3)
	w.NewRun()
	resetRuneLevels(w)
	w.BeginBattle()
	w.levels[upEdge] = 2
	w.stage = 1
	w.wave = 2
	w.player.hp = 37
	w.player.energy = 88
	w.kills = 5
	w.runTime = 10
	w.TogglePause()
	if !w.paused {
		t.Fatal("TogglePause did not pause a live battle")
	}
	if w.Step(stepInput{}) {
		t.Fatal("paused battle should not advance")
	}
	if w.runTime != 10 {
		t.Fatalf("paused battle advanced runTime to %v", w.runTime)
	}
	w.RetryStage()
	if w.state != stateBattle || w.paused || w.stage != 1 || w.wave != 0 {
		t.Fatalf("retry from pause: state=%v paused=%v stage=%d wave=%d", w.state, w.paused, w.stage, w.wave)
	}
	if w.player.hp != 100 || w.player.energy != 0 || w.levels[upEdge] != 2 {
		t.Fatalf("retry resources: hp=%d energy=%d levels=%v", w.player.hp, w.player.energy, w.levels)
	}
	if w.retries != 1 || w.attempts != 2 || w.kills != 5 || w.runTime != 10 {
		t.Fatalf("retry bookkeeping: retries=%d attempts=%d kills=%d runTime=%v", w.retries, w.attempts, w.kills, w.runTime)
	}
	if got, want := w.spawnQueue, waveOrder(stageDefs[1].waves[0]); !slices.Equal(got, want) {
		t.Fatalf("retry spawn queue = %v, want %v", got, want)
	}
	if len(w.enemies) != 0 || len(w.pending) != 0 || len(w.projectiles) != 0 {
		t.Fatalf("retry left battlefield pieces: enemies=%d pending=%d projectiles=%d",
			len(w.enemies), len(w.pending), len(w.projectiles))
	}
	w.RetryStage()
	if w.attempts != 2 || w.retries != 1 {
		t.Fatal("RetryStage should be ignored during an unpaused battle")
	}

	w.player.invuln, w.player.dashInvuln, w.player.dashTimer = 0, 0, 0
	w.player.hp = 5
	if !w.hurtPlayer(99, w.player.pos) || w.state != stateDefeat {
		t.Fatal("failed to enter defeat state")
	}
	w.RetryStage()
	if w.state != stateBattle || w.player.hp != 100 || w.retries != 2 || w.attempts != 3 || w.levels[upEdge] != 2 {
		t.Fatalf("retry after defeat: state=%v hp=%d retries=%d attempts=%d levels=%v",
			w.state, w.player.hp, w.retries, w.attempts, w.levels)
	}
	w.ToTitle()
	if w.state != stateTitle || w.stage != 0 || w.levels != ([upgradeCount]int{}) || w.kills != 0 ||
		w.runTime != 0 || w.retries != 0 || w.attempts != 0 || w.player.hp != 100 {
		t.Fatalf("ToTitle did not reset the run: state=%v stage=%d levels=%v kills=%d time=%v retries=%d attempts=%d hp=%d",
			w.state, w.stage, w.levels, w.kills, w.runTime, w.retries, w.attempts, w.player.hp)
	}
}

func TestEnemyStatsByStage(t *testing.T) {
	type stats struct{ hp, dmg, shot int }
	want := []struct {
		mist, moth, stone stats
	}{
		{stats{30, 10, 0}, stats{24, 0, 12}, stats{110, 22, 0}},
		{stats{35, 11, 0}, stats{28, 0, 13}, stats{127, 24, 0}},
		{stats{39, 12, 0}, stats{31, 0, 14}, stats{143, 26, 0}},
	}
	for stage := 0; stage < 3; stage++ {
		w := combatWorld(stage)
		mistID := w.addEnemy(kindMist, w.player.pos.add(vec{100, 0}))
		mothID := w.addEnemy(kindMoth, w.player.pos.add(vec{100, 100}))
		stoneID := w.addEnemy(kindStone, w.player.pos.add(vec{-100, 0}))
		bossID := w.addEnemy(kindBoss, w.player.pos.add(vec{0, -100}))
		mist, moth, stone, boss := enemyByID(w, mistID), enemyByID(w, mothID), enemyByID(w, stoneID), enemyByID(w, bossID)
		if mist.hp != want[stage].mist.hp || mist.damage != want[stage].mist.dmg {
			t.Errorf("stage %d mist hp/dmg = %d/%d, want %+v", stage, mist.hp, mist.damage, want[stage].mist)
		}
		if moth.hp != want[stage].moth.hp || moth.shotDamage != want[stage].moth.shot {
			t.Errorf("stage %d moth hp/shot = %d/%d, want %+v", stage, moth.hp, moth.shotDamage, want[stage].moth)
		}
		if stone.hp != want[stage].stone.hp || stone.chargeDamage != want[stage].stone.dmg {
			t.Errorf("stage %d stone hp/charge = %d/%d, want %+v", stage, stone.hp, stone.chargeDamage, want[stage].stone)
		}
		if boss.hp != bossMaxHP || boss.chargeDamage != bossChargeDmg || boss.damage != bossBodyDPS {
			t.Errorf("stage %d boss stats changed: hp=%d body=%d charge=%d", stage, boss.hp, boss.damage, boss.chargeDamage)
		}
	}
}
