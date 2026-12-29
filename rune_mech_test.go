package main

import (
	"math"
	"slices"
	"testing"
)

func mustEnemy(t *testing.T, w *world, id int) *enemy {
	t.Helper()
	e := enemyByID(w, id)
	if e == nil {
		t.Fatalf("enemy id %d not found in world slice", id)
	}
	return e
}

func makeIdle(e *enemy) {
	if e == nil {
		return
	}
	e.action = actRest
	e.actionTimer = 1e9
	e.cooldown = 1e9
	e.touchCD = 1e9
	e.knockLeft = 0
	e.knockTime = 0
	e.dir = vec{}
}

func TestAfterimageBlastDelayRadiusAndNoProcEconomy(t *testing.T) {
	w := newBattleWorld(t, 7001, weaponBlade, heroBailu)
	w.levels[upAfterimage] = 1
	w.levels[upLeech] = 1 // would heal 3 on normal kill; must NOT heal on noProc proc kill
	w.player.maxHP = w.stats().maxHP
	w.player.hp = 50
	w.player.invuln = 10
	makeIdle(restingStone(t, w, vec{0, -300}))

	nearID := w.addEnemy(kindMist, w.player.pos.add(vec{80, 0}))
	farID := w.addEnemy(kindMist, w.player.pos.add(vec{260, 0}))
	makeIdle(restingStone(t, w, vec{0, -300})) // add all enemies BEFORE taking pointers
	makeIdle(mustEnemy(t, w, nearID))
	makeIdle(mustEnemy(t, w, farID))
	mustEnemy(t, w, nearID).maxHP, mustEnemy(t, w, nearID).hp = 200, 200
	mustEnemy(t, w, farID).maxHP, mustEnemy(t, w, farID).hp = 200, 200

	w.triggerQTE()
	if w.mech.afterimageN != 1 || mustEnemy(t, w, nearID).hp != 200 {
		t.Fatalf("afterimage should exist and not explode immediately: n=%d nearHP=%d", w.mech.afterimageN, mustEnemy(t, w, nearID).hp)
	}
	w.paused = true
	w.Step(stepInput{})
	w.paused = false
	if w.mech.afterimages[0].timer != afterimageFuse {
		t.Fatalf("paused afterimage timer moved: %v", w.mech.afterimages[0].timer)
	}

	mustEnemy(t, w, nearID).hp = 10
	for i := 0; i < 100; i++ {
		w.Step(stepInput{})
	}
	if w.mech.afterimageN != 0 {
		t.Fatalf("afterimage never exploded and cleaned up: n=%d", w.mech.afterimageN)
	}
	nearAfter := enemyByID(w, nearID)
	if (nearAfter != nil && nearAfter.hp != 0) || w.kills != 1 {
		t.Fatalf("afterimage blast should kill weakened near enemy once: hp=%v kills=%d", nearAfter, w.kills)
	}
	if mustEnemy(t, w, farID).hp != 200 {
		t.Fatalf("far enemy outside blast radius took damage: hp=%d", mustEnemy(t, w, farID).hp)
	}
	if w.player.energy != 0 || w.player.hp != 50 {
		t.Fatalf("noProc afterimage kill refunded energy or leech: energy=%d hp=%d", w.player.energy, w.player.hp)
	}
}

func TestTimeEchoSpreadsSlowOnlyToNearbyAndNoProcSkips(t *testing.T) {
	w := newBattleWorld(t, 7002, weaponBlade, heroBailu)
	w.levels[upTimeEcho] = 1
	srcID := w.addEnemy(kindMist, w.player.pos.add(vec{-200, -150}))
	srcPos := mustEnemy(t, w, srcID).pos
	nearID := w.addEnemy(kindMist, srcPos.add(vec{90, 0}))
	farID := w.addEnemy(kindMist, srcPos.add(vec{280, 0}))
	for _, id := range []int{srcID, nearID, farID} {
		makeIdle(mustEnemy(t, w, id))
		mustEnemy(t, w, id).maxHP, mustEnemy(t, w, id).hp = 500, 500
	}
	w.applySlow(mustEnemy(t, w, srcID), 3.0, 0.45)
	w.hitEnemy(mustEnemy(t, w, srcID), 999, vec{1, 0}, 0, 0, false, false)
	if enemyByID(w, srcID) != nil && enemyByID(w, srcID).hp != 0 {
		t.Fatal("src enemy should be dead")
	}
	if nearSlow := mustEnemy(t, w, nearID).slowT; math.Abs(nearSlow-2.4) > 1e-6 {
		t.Fatalf("余凝 spread slowT = %v, want 2.4s (60%% of 4s base slow)", nearSlow)
	}
	if mustEnemy(t, w, farID).slowT != 0 {
		t.Fatalf("余凝 spread beyond radius to far enemy: slowT=%v", mustEnemy(t, w, farID).slowT)
	}

	src2Pos := vec{w.player.pos.x + 220, w.player.pos.y}
	src2ID := w.addEnemy(kindMist, src2Pos)
	near2ID := w.addEnemy(kindMist, src2Pos.add(vec{60, 0}))
	makeIdle(mustEnemy(t, w, src2ID))
	makeIdle(mustEnemy(t, w, near2ID))
	w.applySlow(mustEnemy(t, w, src2ID), 3.0, 0.45)
	w.hitEnemyWithFeedback(mustEnemy(t, w, src2ID), 999, vec{1, 0}, 0, 0, false, false, hitFeedback{noProc: true})
	if near2Slow := mustEnemy(t, w, near2ID).slowT; near2Slow != 0 {
		t.Fatalf("noProc kill spread 余凝: near2 slowT=%v", near2Slow)
	}
}

func TestReverseQiRefundsDashCooldownAndEnergy(t *testing.T) {
	w := newBattleWorld(t, 7003, weaponBlade, heroBailu)
	w.levels[upReverseQi] = 2
	w.player.dashCooldown = 2.0
	w.player.energy = 10
	w.triggerQTE()
	if math.Abs(w.player.dashCooldown-1.0) > 1e-9 || w.player.energy != 16 {
		t.Fatalf("Lv2 回汐: dashCD=%v energy=%d, want 1.0 and 16", w.player.dashCooldown, w.player.energy)
	}
	w.player.dashCooldown = 0.4
	w.triggerQTE()
	if w.player.dashCooldown != 0 || w.player.energy != 22 {
		t.Fatalf("回汐 should clamp dashCD at 0: cd=%v energy=%d", w.player.dashCooldown, w.player.energy)
	}
}

func TestCutWaveAtMostOnePerSwingAndWaveCutsGiveNoEnergy(t *testing.T) {
	w := newBattleWorld(t, 7004, weaponBlade, heroBailu)
	w.levels[upCutWave] = 1
	makeIdle(restingStone(t, w, vec{0, -260}))

	// 3 bullets inside melee slash arc, plus 2 farther along +x beyond melee
	// reach so only the sword wave can reach and cut them.
	w.addProjectile(w.player.pos.add(vec{50, -8}), vec{}, 8, 5, 10)
	w.addProjectile(w.player.pos.add(vec{60, 0}), vec{}, 8, 5, 10)
	w.addProjectile(w.player.pos.add(vec{70, 8}), vec{}, 8, 5, 10)
	w.addProjectile(w.player.pos.add(vec{170, 0}), vec{}, 8, 5, 10)
	w.addProjectile(w.player.pos.add(vec{230, 0}), vec{}, 8, 5, 10)

	w.startAttack(vec{1, 0})
	waveIDs := map[int]bool{}
	for i := 0; i < 50; i++ {
		w.Step(stepInput{})
		for _, pr := range w.projectiles {
			if pr.friendly && pr.noProc {
				waveIDs[pr.id] = true
				if pr.gainEnergy || pr.primary {
					t.Fatal("cut wave projectile must have gainEnergy=false primary=false")
				}
			}
		}
	}
	if len(waveIDs) != 1 {
		t.Fatalf("expected exactly 1 sword wave from cutting multiple bullets, got %d", len(waveIDs))
	}
	// Melee cut 3 bullets at energyPerCut each; the wave cut the other 2 for 0.
	wantEnergy := 3 * gainedEnergy(w, energyPerCut)
	if w.player.energy != wantEnergy {
		t.Fatalf("energy after cuts = %d, want %d (wave cuts must not refund energy)", w.player.energy, wantEnergy)
	}

	// Second swing with zero enemy bullets must emit no sword wave.
	w.cancelPlayerAttack(&w.player)
	before := w.mech.swingWaveFired
	_ = before
	w.startAttack(vec{1, 0})
	newWaveSeen := false
	for i := 0; i < 30; i++ {
		w.Step(stepInput{})
		for _, pr := range w.projectiles {
			if pr.friendly && pr.noProc {
				newWaveSeen = true
			}
		}
	}
	if newWaveSeen {
		t.Fatal("sword wave fired on a swing that cut no bullets")
	}
}

func TestBladeQuakeThresholdAndNoProcKill(t *testing.T) {
	w := newBattleWorld(t, 7005, weaponBlade, heroBailu)
	w.levels[upBladeQuake] = 1 // threshold 5
	w.levels[upLeech] = 1
	w.player.maxHP = w.stats().maxHP
	w.player.hp = 50
	w.player.invuln = 10
	makeIdle(restingStone(t, w, vec{0, -260}))
	// Victim sits perpendicular (-y) outside the +x slash arc, inside quake radius 170.
	victim := enemyByID(w, w.addEnemy(kindMist, w.player.pos.add(vec{0, -120})))
	victim.maxHP, victim.hp = 100, 10
	makeIdle(victim)

	for i := 0; i < 5; i++ {
		w.addProjectile(w.player.pos.add(vec{52 + float64(i)*6, 0}), vec{}, 8, 5, 10)
	}
	w.startAttack(vec{1, 0})
	for i := 0; i < 40; i++ {
		w.Step(stepInput{})
	}
	if victim.hp != 0 {
		t.Fatalf("blade quake did not kill weakened victim: hp=%d", victim.hp)
	}
	if w.mech.bladeCutCount != 0 || w.mech.pendingQuakes != 0 {
		t.Fatalf("blade quake counter not reset after trigger: count=%d pending=%d", w.mech.bladeCutCount, w.mech.pendingQuakes)
	}
	if w.player.energy != 5*gainedEnergy(w, energyPerCut) {
		t.Fatalf("quake kill refunded energy: got %d, want %d (cuts only)", w.player.energy, 5*gainedEnergy(w, energyPerCut))
	}
	if w.player.hp != 50 {
		t.Fatalf("noProc quake kill triggered 回春 leech: hp=%d", w.player.hp)
	}
}

func TestUltSparkOncePerEnemyAndPerCastBudgetSwordAndBow(t *testing.T) {
	// Sword AoE ultimate hitting 8 surviving enemies: budget Lv3 = 16 -> only 4 enemies refund 4 each.
	w := newBattleWorld(t, 7006, weaponBlade, heroBailu)
	w.levels[upUltSpark] = 3
	for i := 0; i < 8; i++ {
		a := float64(i) * 2 * math.Pi / 8
		e := enemyByID(w, w.addEnemy(kindMist, w.player.pos.add(vec{math.Cos(a) * 80, math.Sin(a) * 80})))
		e.maxHP, e.hp = 500, 500
		makeIdle(e)
	}
	w.player.energy = energyMax
	w.tryUltimate(vec{1, 0})
	if w.player.energy != 16 || w.mech.ultRefundLeft != 0 {
		t.Fatalf("sword ult 续焰 energy = %d refundLeft=%d, want 16/0 (capped)", w.player.energy, w.mech.ultRefundLeft)
	}

	// Bow sun arrow pierces 2 enemies: refunds 4 per enemy = 8 total and stops.
	b := newBattleWorld(t, 7007, weaponBow, heroBailu)
	b.levels[upUltSpark] = 3
	e1ID := b.addEnemy(kindMist, b.player.pos.add(vec{140, 0}))
	e2ID := b.addEnemy(kindMist, b.player.pos.add(vec{250, 0}))
	for _, id := range []int{e1ID, e2ID} {
		e := mustEnemy(t, b, id)
		e.maxHP, e.hp = 500, 500
		makeIdle(e)
	}
	b.player.energy = energyMax
	b.tryUltimate(vec{1, 0})
	for i := 0; i < 80; i++ {
		b.Step(stepInput{})
	}
	if b.player.energy != 8 {
		t.Fatalf("bow ult 续焰 energy = %d, want 8 for 2 distinct pierced enemies (and no cut refund)", b.player.energy)
	}
}

func TestEmberFieldTicksLifetimeAndThreeFieldCap(t *testing.T) {
	w := newBattleWorld(t, 7008, weaponBlade, heroBailu)
	w.levels[upEmberField] = 1
	w.player.energy = energyMax
	w.tryUltimate(vec{1, 0})
	// Spawn dummy after cast so initial ult nova does not touch it.
	dummy := enemyByID(w, w.addEnemy(kindStone, w.player.pos))
	dummy.maxHP, dummy.hp = 500, 500
	makeIdle(dummy)
	for i := 0; i < 8; i++ {
		w.stepMech(0.5)
	}
	// 8 ticks of Lv1 damage 7 (primaryDamageMul=1) = 56 total damage.
	if dummy.hp != 500-56 {
		t.Fatalf("ember field 8 ticks damage = %d, want 56", 500-dummy.hp)
	}
	if w.mech.emberN != 0 {
		t.Fatalf("ember field did not expire after 4s: emberN=%d", w.mech.emberN)
	}

	for i := 0; i < 5; i++ {
		w.player.energy = energyMax
		w.tryUltimate(vec{1, 0})
	}
	if w.mech.emberN != maxEmberFields {
		t.Fatalf("ember field count = %d, want cap %d", w.mech.emberN, maxEmberFields)
	}
}

func TestPierceCritHighHPBonusBypassGuardAndBossPhaseShieldStays(t *testing.T) {
	w := newBattleWorld(t, 7009, weaponBlade, heroBailu)
	w.levels[upPierceCrit] = 1

	warden := enemyByID(w, w.addEnemy(kindWarden, w.player.pos.add(vec{0, -80})))
	warden.action = actRest
	warden.actionTimer = 99
	warden.dir = w.player.pos.sub(warden.pos).norm() // facing keeper
	hp0 := warden.hp
	w.hitEnemyWithFeedback(warden, 40, vec{0, -1}, 0, 0, false, false, hitFeedback{})
	frontLoss := hp0 - warden.hp
	hpMid := warden.hp
	w.hitEnemyWithFeedback(warden, 40, vec{0, -1}, 0, 0, false, false, hitFeedback{crit: true, primary: true, bypassGuard: true})
	afterBypassLoss := hpMid - warden.hp
	if frontLoss != 14 || afterBypassLoss != 40 {
		t.Fatalf("warden guard: front=%d (want 14), bypass after=%d (want 40)", frontLoss, afterBypassLoss)
	}

	boss := enemyByID(w, w.addEnemy(kindBoss, w.player.pos.add(vec{180, -80})))
	boss.action = actPhaseShift
	boss.actionTimer = 5
	bhp := boss.hp
	w.hitEnemyWithFeedback(boss, 100, vec{1, 0}, 0, 0, false, false, hitFeedback{crit: true, primary: true, bypassGuard: true})
	if boss.hp != bhp {
		t.Fatal("bypassGuard must NEVER pierce boss actPhaseShift immunity")
	}

	// High-HP bonus in melee slash: full-HP target takes round(12*1.15)=14, half-HP target takes 12.
	m := newBattleWorld(t, 7010, weaponBlade, heroBailu)
	m.levels[upPierceCrit] = 1
	fullID := m.addEnemy(kindMist, m.player.pos.add(vec{70, -18}))
	halfID := m.addEnemy(kindMist, m.player.pos.add(vec{70, 18}))
	for _, id := range []int{fullID, halfID} {
		e := mustEnemy(t, m, id)
		e.maxHP = 100
		makeIdle(e)
	}
	mustEnemy(t, m, fullID).hp = 100
	mustEnemy(t, m, halfID).hp = 50
	m.startAttack(vec{1, 0})
	for i := 0; i < 16; i++ {
		m.Step(stepInput{})
	}
	if gotFull := mustEnemy(t, m, fullID).hp; gotFull != 100-14 {
		t.Fatalf("破影 high-HP full target hp=%d (want 86)", gotFull)
	}
	if gotHalf := mustEnemy(t, m, halfID).hp; gotHalf != 50-12 {
		t.Fatalf("破影 half-HP target hp=%d (want 38)", gotHalf)
	}
}

func TestStarSplashOnlyOnPrimaryCritAndNeverChains(t *testing.T) {
	w := newBattleWorld(t, 7011, weaponBlade, heroBailu)
	w.levels[upStarSplash] = 2 // 3 stars
	a := enemyByID(w, w.addEnemy(kindMist, w.player.pos.add(vec{140, 0})))
	b := enemyByID(w, w.addEnemy(kindMist, a.pos.add(vec{45, 0})))
	makeIdle(a)
	makeIdle(b)

	// Non-crit primary and crit non-primary must not trigger 溅星.
	w.hitEnemyWithFeedback(a, 5, vec{1, 0}, 0, 0, false, false, hitFeedback{primary: true})
	w.hitEnemyWithFeedback(a, 5, vec{1, 0}, 0, 0, false, false, hitFeedback{crit: true, primary: false, ultCast: 1})
	if w.mech.pendingShotN != 0 {
		t.Fatalf("溅星 triggered on non-qualifying hit: pending=%d", w.mech.pendingShotN)
	}

	// Qualifying primary crit queues stars into mech queue, NOT w.projectiles.
	w.hitEnemyWithFeedback(a, 5, vec{1, 0}, 0, 0, false, false, hitFeedback{crit: true, primary: true})
	if w.mech.pendingShotN != 3 || len(w.projectiles) != 0 {
		t.Fatalf("primary crit should queue 3 deferred stars without appending projectiles: pending=%d projs=%d", w.mech.pendingShotN, len(w.projectiles))
	}
	w.flushPendingShots()
	if len(w.projectiles) != 3 {
		t.Fatalf("flushPendingShots spawned %d projectiles, want 3", len(w.projectiles))
	}
	for _, pr := range w.projectiles {
		if !pr.noProc || pr.primary || pr.gainEnergy {
			t.Fatalf("splash star flags wrong: %+v", pr)
		}
	}
	// Mechanic (noProc) crit hits never re-trigger splash or qingzhi stacks.
	w.hitEnemyWithFeedback(b, 5, vec{1, 0}, 0, 0, false, false, hitFeedback{crit: true, primary: false, noProc: true})
	if w.mech.pendingShotN != 0 {
		t.Fatal("mechanic noProc hit re-triggered 溅星")
	}
}

func TestThunderChargeStacksCapForcedCritAndUnchangedRNGDrawCount(t *testing.T) {
	w := newBattleWorld(t, 7012, weaponBow, heroBailu)
	w.levels[upThunderCharge] = 2
	for i := 0; i < 4; i++ {
		w.triggerQTE()
	}
	if w.mech.thunderStacks != 2 {
		t.Fatalf("thunder stacks = %d, want cap Lv2 = 2", w.mech.thunderStacks)
	}

	a := newBattleWorld(t, 7777, weaponBow, heroBailu)
	b := newBattleWorld(t, 7777, weaponBow, heroBailu)
	a.levels[upCrit] = 2 // critChance 0.24 (>0 so combatRng is drawn)
	b.levels[upCrit] = 2
	a.mech.thunderStacks = 2
	a.resetCombatRng()
	b.resetCombatRng()
	a.firePrimary(vec{1, 0})
	b.firePrimary(vec{1, 0})

	aShot := a.projectiles[len(a.projectiles)-1]
	if !aShot.crit || a.mech.thunderStacks != 0 {
		t.Fatalf("thunder shot should force crit and consume stacks: crit=%v stacks=%d", aShot.crit, a.mech.thunderStacks)
	}
	// Expected: base 11 * primaryDamageMul(1) * shotMul(1+0.2*2=1.4) * 1.5 crit = 23.1 -> 23.
	if aShot.damage != 23 {
		t.Fatalf("thunder shot damage = %d, want 23", aShot.damage)
	}
	for i := 0; i < 8; i++ {
		if ra, rb := a.combatRng.Float64(), b.combatRng.Float64(); ra != rb {
			t.Fatalf("combatRng stream diverged after forced crit at draw %d: %v vs %v", i, ra, rb)
		}
	}
}

func TestHeroXingliNetEnergyStarBoltIgnoresOverflow(t *testing.T) {
	w := newBattleWorld(t, 7013, weaponBlade, heroXingli)
	// gainEnergy(10) at hero energyMul 1.10 -> round(11) = 11 nominal; at energy 98 only 2 lands on meter.
	w.player.energy = 98
	w.gainEnergy(10)
	if w.mech.xingliEnergyAcc != 2 || w.mech.pendingShotN != 0 {
		t.Fatalf("星璃 must count NET energy (2, not 11): acc=%d pending=%d", w.mech.xingliEnergyAcc, w.mech.pendingShotN)
	}
	w.player.energy = 0
	for i := 0; i < 4; i++ {
		w.gainEnergy(10) // +11 net each -> +44 total -> acc 2+44=46 -> fires 1 bolt, leaves 6
	}
	if w.mech.xingliEnergyAcc != 6 || w.mech.pendingShotN != 1 {
		t.Fatalf("星璃 acc after 4 gains = %d pending=%d, want 6 and 1", w.mech.xingliEnergyAcc, w.mech.pendingShotN)
	}
	w.flushPendingShots()
	if len(w.projectiles) != 1 || !w.projectiles[0].homing || w.projectiles[0].gainEnergy || !w.projectiles[0].noProc {
		t.Fatalf("星璃 bolt flags wrong: %+v", w.projectiles)
	}
}

func TestHeroFeiyueDashEmpowerNextPrimaryAndExpiry(t *testing.T) {
	w := newBattleWorld(t, 7014, weaponBlade, heroFeiyue)
	w.Step(stepInput{dashPressed: true, move: vec{1, 0}})
	if w.mech.feiyueEmpowerT <= 0 {
		t.Fatal("绯月 dash did not grant empower window")
	}
	// End dash for this unit check and place a high-HP dummy in front.
	w.player.dashTimer = 0
	dummy := enemyByID(w, w.addEnemy(kindStone, w.player.pos.add(vec{60, 0})))
	dummy.maxHP, dummy.hp = 500, 500
	makeIdle(dummy)
	w.startAttack(vec{1, 0})
	for i := 0; i < 14; i++ {
		w.Step(stepInput{})
	}
	// 12 base * 1.6 empower * 1.5 forced crit = 28.8 -> 29.
	if 500-dummy.hp != 29 || w.mech.feiyueEmpowerT != 0 {
		t.Fatalf("绯月 empowered slash loss = %d (want 29), empowerT=%v (want 0 consumed)", 500-dummy.hp, w.mech.feiyueEmpowerT)
	}

	w2 := newBattleWorld(t, 7015, weaponBlade, heroFeiyue)
	w2.mech.feiyueEmpowerT = 1.0
	w2.stepMech(1.1)
	if w2.mech.feiyueEmpowerT != 0 {
		t.Fatal("绯月 empower window did not expire")
	}
}

func TestHeroBailuMoonShieldAllSourcesOncePerAttempt(t *testing.T) {
	// Source 1: projectile hit inside stepProjectiles (must not corrupt indices or friendly bullets).
	w := newBattleWorld(t, 7016, weaponBlade, heroBailu)
	w.player.hp = 5
	w.player.energy = 0
	w.addProjectile(w.player.pos, vec{}, 10, 30, 5)
	w.addProjectile(w.player.pos.add(vec{60, 0}), vec{}, 10, 30, 5)
	w.addFriendlyProjectile(projectile{pos: w.player.pos.add(vec{40, 0}), vel: vec{100, 0}, radius: 8, damage: 10, life: 3, gainEnergy: true})
	w.stepProjectiles(stepTime)
	if w.player.hp != 1 || w.state != stateBattle || !w.mech.bailuUsed {
		t.Fatalf("bullet-triggered 月护: hp=%d state=%v used=%v", w.player.hp, w.state, w.mech.bailuUsed)
	}
	if len(w.projectiles) != 1 || !w.projectiles[0].friendly {
		t.Fatalf("月护 should clear only nearby ENEMY bullets: left=%d", len(w.projectiles))
	}
	if w.player.energy != 0 || slices.Contains(w.events, evDefeat) {
		t.Fatalf("月护 clear refunded energy or emitted defeat: energy=%d events=%v", w.player.energy, w.events)
	}

	// Source 2: hazard via full Step (compact path after stepHazards).
	w2 := newBattleWorld(t, 7017, weaponBlade, heroBailu)
	w2.player.hp = 5
	w2.spawnHazard(w2.player.pos, 50, stepTime*0.5, 40)
	w2.addProjectile(w2.player.pos.add(vec{50, 0}), vec{}, 10, 30, 5)
	w2.Step(stepInput{})
	if w2.player.hp != 1 || w2.state != stateBattle {
		t.Fatalf("hazard-triggered 月护: hp=%d state=%v", w2.player.hp, w2.state)
	}
	for _, pr := range w2.projectiles {
		if !pr.friendly {
			t.Fatal("月护 hazard path left nearby enemy bullet behind")
		}
	}

	// Once per attempt: a second lethal hit kills. RetryStage resets 月护.
	w2.player.invuln = 0
	w2.hurtPlayer(999, w2.player.pos)
	if w2.state != stateDefeat {
		t.Fatalf("second lethal hit should defeat after 月护 used: state=%v", w2.state)
	}
	w2.RetryStage()
	if w2.mech.bailuUsed || w2.player.hp != w2.player.maxHP || w2.state != stateBattle {
		t.Fatalf("RetryStage did not reset 月护: used=%v hp=%d state=%v", w2.mech.bailuUsed, w2.player.hp, w2.state)
	}
}

func TestHeroQingzhiStacksCapExpireAndStayOutOfStatsCache(t *testing.T) {
	w := newBattleWorld(t, 7018, weaponBlade, heroQingzhi)
	baseMul := w.stats().primaryDamageMul
	dummy := enemyByID(w, w.addEnemy(kindMist, w.player.pos.add(vec{60, 0})))
	dummy.maxHP, dummy.hp = 5000, 5000
	makeIdle(dummy)
	for i := 0; i < 5; i++ {
		w.hitEnemyWithFeedback(dummy, 10, vec{1, 0}, 0, 0, false, false, hitFeedback{crit: true, primary: true})
	}
	if w.mech.qingzhiStacks != qingzhiMaxStacks {
		t.Fatalf("qingzhi stacks = %d, want cap 3", w.mech.qingzhiStacks)
	}
	if w.stats().primaryDamageMul != baseMul {
		t.Fatal("qingzhi dynamic stacks leaked into stats() cache")
	}
	mul, _ := w.consumePrimaryBuffs()
	if math.Abs(mul-(1+qingzhiStackMul*3)) > 1e-9 {
		t.Fatalf("qingzhi consume mul = %v, want %v", mul, 1+qingzhiStackMul*3)
	}
	w.stepMech(qingzhiStackTimer + 0.1)
	if w.mech.qingzhiStacks != 0 {
		t.Fatalf("qingzhi stacks did not expire after 3s idle: %d", w.mech.qingzhiStacks)
	}
}

func TestPendingShotsBoundedAndIdleStepZeroAllocs(t *testing.T) {
	w := newBattleWorld(t, 7019, weaponBlade, heroBailu)
	makeIdle(restingStone(t, w, vec{-300, -200}))
	for i := 0; i < 50; i++ {
		w.queueMechanicShot(projectile{pos: w.player.pos, vel: vec{10, 0}, radius: 5, damage: 1, life: 1, shape: projStar, noProc: true})
	}
	if w.mech.pendingShotN != maxPendingShots {
		t.Fatalf("pendingShotN = %d, want bounded cap %d", w.mech.pendingShotN, maxPendingShots)
	}
	w.flushPendingShots()
	if len(w.projectiles) != maxPendingShots || w.mech.pendingShotN != 0 {
		t.Fatalf("flush bounded queue mismatch: projs=%d pending=%d", len(w.projectiles), w.mech.pendingShotN)
	}

	// Idle live step with calm world and no active mechanics must stay allocation-free.
	clean := newBattleWorld(t, 7020, weaponBlade, heroBailu)
	makeIdle(restingStone(t, clean, vec{-260, -200}))
	for i := 0; i < 20; i++ {
		clean.Step(stepInput{})
	}
	clean.events = clean.events[:0]
	allocs := testing.AllocsPerRun(100, func() {
		if !clean.Step(stepInput{}) {
			// Keep world alive if anything unexpected happened.
			clean.state = stateBattle
		}
		clean.events = clean.events[:0]
	})
	if allocs > 0 {
		t.Fatalf("idle live Step with mech allocated %.2f allocs/run, want 0", allocs)
	}
}
