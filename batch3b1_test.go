package main

import (
	"math"
	"testing"
)

func TestB3NewEnemyEnumsSpecsAndArtBound(t *testing.T) {
	if kindPaperlet != 8 || kindBellPriest != 9 || kindCandlePuppet != 10 || kindXuanming != 11 || kindTideWarden != 12 || int(enemyKindCount) != 13 {
		t.Fatalf("enemyKind IDs shifted or miscounted: priest=%d puppet=%d count=%d", kindBellPriest, kindCandlePuppet, enemyKindCount)
	}
	if actBellChant <= actRingWindup || actIgnite != actBellChant+1 {
		t.Fatalf("enemyAction IDs not appended cleanly: %v %v", actBellChant, actIgnite)
	}
	for _, k := range []enemyKind{kindBellPriest, kindCandlePuppet} {
		spec := enemySpecFor(k)
		if spec.name == "" || spec.desc == "" || !spec.eliteEligible || spec.isBoss || !spec.lightKnock {
			t.Fatalf("new enemy spec incomplete for %v: %+v", k, *spec)
		}
	}
	art := mustArt(t)
	if art.bellPriest == nil || art.candlePuppet == nil {
		t.Fatal("bellpriest / candlepuppet sprites were not decoded into artSet")
	}
	if art.bitmapForKind(kindBellPriest) != art.bellPriest || art.bitmapForKind(kindCandlePuppet) != art.candlePuppet {
		t.Fatal("bitmapForKind did not map new kinds to their own bitmaps")
	}
}

func TestBellPriestKitingChantShieldsAndInterrupt(t *testing.T) {
	w := newBattleWorld(t, 8101, weaponBlade, heroBailu)
	pID := w.addEnemy(kindBellPriest, w.player.pos.add(vec{300, 0}))
	p := mustEnemy(t, w, pID)
	// Kiting: at distance 150 priest backs away; at 500 it approaches.
	p.pos = w.player.pos.add(vec{150, 0})
	d0 := math.Abs(p.pos.x - w.player.pos.x)
	w.stepBellPriest(p, stepTime)
	if math.Abs(p.pos.x-w.player.pos.x) <= d0 {
		t.Fatal("priest should back away when player is close (<250)")
	}
	p.pos = w.player.pos.add(vec{500, 0})
	d1 := math.Abs(p.pos.x - w.player.pos.x)
	w.stepBellPriest(p, stepTime)
	if math.Abs(p.pos.x-w.player.pos.x) >= d1 {
		t.Fatal("priest should approach when player is far (>380)")
	}

	// Start chant via real stepEnemy so cooldown and events run through production path.
	p.action = actChase
	p.cooldown = 0
	p.pos = w.player.pos.add(vec{300, 0})
	w.eventPanN = 0
	w.stepEnemy(p, stepTime)
	if p.action != actBellChant || math.Abs(p.actionTimer-bellChantWindup) > 1e-9 {
		t.Fatalf("priest should enter 0.95s chant: action=%v timer=%v", p.action, p.actionTimer)
	}
	if w.eventPanN == 0 {
		t.Fatal("chant start should emit positional warn sound event")
	}

	// Allies layout: near minion gets shield, far minion no, boss no, priest self no.
	nearAllyID := w.addEnemy(kindStone, p.pos.add(vec{100, 0}))
	farAllyID := w.addEnemy(kindStone, p.pos.add(vec{300, 0}))
	bossID := w.addEnemy(kindBoss, p.pos.add(vec{60, 0}))
	// Re-fetch priest pointer after slice appends!
	p = mustEnemy(t, w, pID)
	// Re-place to guarantee distances measured from priest's current spot.
	mustEnemy(t, w, nearAllyID).pos = p.pos.add(vec{100, 0})
	mustEnemy(t, w, farAllyID).pos = p.pos.add(vec{320, 0})
	mustEnemy(t, w, bossID).pos = p.pos.add(vec{60, 0})
	for _, id := range []int{nearAllyID, farAllyID} {
		makeIdle(mustEnemy(t, w, id))
	}

	// First verify interruption prevents any shielding.
	if !w.applyEnemyInterrupt(p) {
		t.Fatal("chant should be interruptible")
	}
	if p.action != actChase || p.cooldown < 1.6 {
		t.Fatalf("interrupted chant should return to chase with >=1.6s cooldown: action=%v cd=%v", p.action, p.cooldown)
	}
	for i := 0; i < 70; i++ {
		w.stepBellPriest(mustEnemy(t, w, pID), stepTime)
	}
	if mustEnemy(t, w, nearAllyID).bellShieldT != 0 {
		t.Fatal("interrupted chant still granted bell shield")
	}

	// Now complete an uninterrupted chant.
	p = mustEnemy(t, w, pID)
	p.action = actBellChant
	p.actionTimer = stepTime * 0.5
	projsBefore := len(w.projectiles)
	w.stepBellPriest(p, stepTime)
	if mustEnemy(t, w, nearAllyID).bellShieldT <= 0 {
		t.Fatal("completed chant did not shield nearby minion")
	}
	if mustEnemy(t, w, farAllyID).bellShieldT != 0 || mustEnemy(t, w, bossID).bellShieldT != 0 {
		t.Fatal("chant shielded out-of-range ally or boss (bosses must not get bell shield)")
	}
	if mustEnemy(t, w, pID).bellShieldT != 0 {
		t.Fatal("chant shielded priest himself")
	}
	if p.action != actChase || p.cooldown < bellChantCooldown-0.01 {
		t.Fatalf("post-chant state/cd wrong: action=%v cd=%v", p.action, p.cooldown)
	}
	if got := len(w.projectiles) - projsBefore; got != 3 {
		t.Fatalf("chant should fire 3 slow bolts, got %d", got)
	}
	for i := projsBefore; i < len(w.projectiles); i++ {
		if w.projectiles[i].friendly || math.Abs(w.projectiles[i].vel.len()-bellBoltSpeed) > 1.0 {
			t.Fatalf("bell bolt should be slow enemy projectile: %+v", w.projectiles[i])
		}
	}

	// Bell membrane reduces damage by 25% (ceil), and 破影 bypassGuard pierces it.
	shielded := mustEnemy(t, w, nearAllyID)
	hpBefore := shielded.hp
	w.hitEnemyWithFeedback(shielded, 40, vec{1, 0}, 0, 0, false, false, hitFeedback{})
	// Damage multiplier also depends on damageTaken? Enemy hitEnemyWithFeedback doesn't multiply by player damageTaken — enemy takes raw dmg.
	// Expected reduction: ceil(40 * 0.75) = 30.
	wantLoss := int(math.Ceil(40 * bellShieldDamageMul))
	if loss := hpBefore - mustEnemy(t, w, nearAllyID).hp; loss != wantLoss {
		t.Fatalf("bell shield damage loss = %d, want %d (25%% reduction)", loss, wantLoss)
	}
	hpMid := mustEnemy(t, w, nearAllyID).hp
	w.hitEnemyWithFeedback(mustEnemy(t, w, nearAllyID), 40, vec{1, 0}, 0, 0, false, false, hitFeedback{bypassGuard: true})
	if loss := hpMid - mustEnemy(t, w, nearAllyID).hp; loss != 40 {
		t.Fatalf("bypassGuard should ignore bell membrane: loss=%d want 40", loss)
	}
}

func TestCandlePuppetIgniteHazardQTEInterruptAndMartyr(t *testing.T) {
	// 1. Natural ignite & hazard threat prediction & interrupt removes hazard.
	w := newBattleWorld(t, 8201, weaponBlade, heroBailu)
	pupID := w.addEnemy(kindCandlePuppet, w.player.pos.add(vec{70, 0}))
	pup := mustEnemy(t, w, pupID)
	pup.cooldown = 0
	w.stepCandlePuppet(pup, stepTime)
	if pup.action != actIgnite || len(w.hazards) != 1 {
		t.Fatalf("puppet did not ignite: action=%v hazards=%d", pup.action, len(w.hazards))
	}
	h := w.hazards[0]
	_ = pupID
	if h.sourceID != pupID+1 || h.sourceID == 0 || h.radius != candleBlastRadius || math.Abs(h.fuse-candleIgniteFuse) > 1e-9 || h.damage != pup.shotDamage {
		t.Fatalf("linked hazard fields wrong: %+v", h)
	}
	// Touch during ignite deals NO contact damage.
	hp0 := w.player.hp
	w.enemyTouch(mustEnemy(t, w, pupID))
	if w.player.hp != hp0 {
		t.Fatal("puppet dealt touch damage while igniting")
	}
	// QTE prediction picks up hazard once fuse falls within window.
	w.hazards[0].fuse = 0.20
	if !w.qteThreatWithin(0.26) {
		t.Fatal("qteThreatWithin should see burning ignition hazard at fuse 0.2s")
	}
	// Interrupt removes linked hazard and prevents blast.
	w.hitEnemyWithFeedback(mustEnemy(t, w, pupID), 5, vec{1, 0}, 0, 0, true, false, hitFeedback{})
	if len(w.hazards) != 0 || w.qteThreatWithin(0.26) {
		t.Fatal("interrupting ignite left phantom hazard / QTE threat")
	}

	// 2. Natural full blast hits stationary keeper once through Step and cleans up.
	w2 := newBattleWorld(t, 8202, weaponBlade, heroBailu)
	p2ID := w2.addEnemy(kindCandlePuppet, w2.player.pos.add(vec{60, 0}))
	p2 := mustEnemy(t, w2, p2ID)
	p2.cooldown = 0
	makeIdle(p2)
	p2.cooldown = 0
	w2.stepCandlePuppet(p2, stepTime)
	if len(w2.hazards) != 1 {
		t.Fatal("setup: ignition hazard missing")
	}
	hpBefore := w2.player.hp
	hitsBefore := w2.stageHits
	steps := 0
	for steps = 0; steps < 90 && len(w2.hazards) > 0; steps++ {
		w2.Step(stepInput{}) // keeper stays inside circle (invuln from start wears off or set 0)
		if steps > 5 {
			w2.player.invuln = 0
			w2.player.dashInvuln = 0
			w2.player.dashTimer = 0
		}
	}
	wantBlastDmg := max(1, int(math.Round(float64(p2.shotDamage)*w2.stats().damageTakenMul)))
	if len(w2.hazards) != 0 {
		t.Fatal("ignition hazard never exploded after 90 steps")
	}
	if hpBefore-w2.player.hp != wantBlastDmg || w2.stageHits-hitsBefore != 1 {
		t.Fatalf("blast should deal exact blast damage once: loss=%d want %d, hits delta=%d", hpBefore-w2.player.hp, wantBlastDmg, w2.stageHits-hitsBefore)
	}

	// 3. Dying mid-ignite shortens fuse to 0.28s and explodes exactly once.
	w3 := newBattleWorld(t, 8203, weaponBlade, heroBailu)
	p3ID := w3.addEnemy(kindCandlePuppet, w3.player.pos.add(vec{50, 0}))
	p3 := mustEnemy(t, w3, p3ID)
	p3.cooldown = 0
	w3.stepCandlePuppet(p3, stepTime)
	mustEnemy(t, w3, p3ID).hp = 10 // re-fetch after stepSpawns/add
	w3.hitEnemy(mustEnemy(t, w3, p3ID), 50, vec{1, 0}, 0, 0, false, false)
	if e := enemyByID(w3, p3ID); e != nil && e.hp > 0 {
		t.Fatalf("weakened puppet should die to 50 damage: hp=%d", e.hp)
	}
	if len(w3.hazards) != 1 || w3.hazards[0].fuse > candleMartyrFuse || math.Abs(w3.hazards[0].maxFuse-candleMartyrFuse) > 1e-9 {
		t.Fatalf("martyr fuse not shortened to 0.28s: %+v", w3.hazards)
	}
	// Place keeper inside blast circle and verify exactly 1 explosion hit over 40 steps.
	w3.player.pos = w3.hazards[0].pos
	w3.player.prev = w3.player.pos
	hits3 := w3.stageHits
	for i := 0; i < 40; i++ {
		if w3.state != stateBattle {
			break
		}
		w3.player.invuln = 0
		w3.Step(stepInput{})
	}
	if len(w3.hazards) != 0 || w3.stageHits-hits3 != 1 {
		t.Fatalf("martyrdom should explode once: leftHazards=%d stageHitsDelta=%d", len(w3.hazards), w3.stageHits-hits3)
	}

	// 3b. Regression: enemy ID 0 is a VALID enemy id (first spawned enemy) and
	// its ignition hazard must still be cancelled by interrupt and counted by hasHazardFrom.
	w0 := newBattleWorld(t, 8205, weaponBlade, heroBailu)
	w0.nextEnemyID = 0
	w0.clearBattlefield()
	zid := w0.addEnemy(kindCandlePuppet, w0.player.pos.add(vec{60, 0}))
	if zid != 0 {
		t.Fatalf("expected forced first enemy ID 0, got %d", zid)
	}
	ze := mustEnemy(t, w0, zid)
	ze.cooldown = 0
	w0.stepCandlePuppet(ze, stepTime)
	if !w0.hasHazardFrom(0) {
		t.Fatal("hasHazardFrom(0) failed for enemy id 0 linked hazard")
	}
	w0.cancelHazardsFromEnemy(0)
	if len(w0.hazards) != 0 || w0.hasHazardFrom(0) {
		t.Fatal("enemy ID 0 ignition hazard was not cancelled by cancelHazardsFromEnemy(0)")
	}
	// Unlinked imp hazard (sourceID=0) must NOT be removed when cancelling enemy 0.
	w0.spawnHazard(w0.player.pos.add(vec{100, 0}), 60, 0.9, 10)
	w0.cancelHazardsFromEnemy(0)
	if len(w0.hazards) != 1 {
		t.Fatal("cancelHazardsFromEnemy(0) removed unrelated unlinked hazard")
	}

	// 4. Non-igniting puppet death does not spawn a hazard.
	w4 := newBattleWorld(t, 8204, weaponBlade, heroBailu)
	p4ID := w4.addEnemy(kindCandlePuppet, w4.player.pos.add(vec{60, 0}))
	w4.killEnemy(mustEnemy(t, w4, p4ID))
	if len(w4.hazards) != 0 {
		t.Fatal("puppet died outside ignite but left a hazard")
	}
}

func TestEliteScalingSpawningDropsAndRerollTokens(t *testing.T) {
	w := newBattleWorld(t, 8301, weaponBlade, heroBailu)
	// Scaling comparisons on a stoneback (stage 0 baseline 110 HP / 22 dmg).
	sID := w.addEliteEnemy(kindStone, w.player.pos.add(vec{-200, -150}), eliteSwift)
	fID := w.addEliteEnemy(kindStone, w.player.pos.add(vec{200, -150}), eliteFury)
	gID := w.addEliteEnemy(kindStone, w.player.pos.add(vec{0, -180}), eliteGlow)
	bID := w.addEliteEnemy(kindBoss, w.player.pos.add(vec{0, 200}), eliteFury)
	for _, id := range []int{sID, fID, gID, bID} {
		makeIdle(mustEnemy(t, w, id))
	}
	swift := mustEnemy(t, w, sID)
	fury := mustEnemy(t, w, fID)
	glow := mustEnemy(t, w, gID)
	boss := mustEnemy(t, w, bID)
	if swift.elite != eliteSwift || swift.maxHP != 149 || swift.speed <= 60 {
		t.Fatalf("swift elite stats wrong: maxHP=%d speed=%v", swift.maxHP, swift.speed)
	}
	if fury.elite != eliteFury || fury.maxHP != 204 || fury.damage != 29 {
		// 110*1.85=203.5 -> (110*185+50)/100 = 204; 22*1.3 -> (22*130+50)/100 = 29.
		t.Fatalf("fury elite stats wrong: maxHP=%d damage=%d", fury.maxHP, fury.damage)
	}
	if enemySpriteSize(fury) <= enemySpriteSize(swift) {
		t.Fatal("fury sprite size should scale larger than swift")
	}
	if glow.maxHP != 171 || glow.elite != eliteGlow {
		t.Fatalf("glow elite stats wrong: maxHP=%d want 171 (110*155+50)/100", glow.maxHP)
	}
	if boss.elite != eliteNone {
		t.Fatal("boss must never receive an elite modifier")
	}

	// Drops & single-run reroll token cap: killing 3 glow elites gives only 2 tokens total.
	w.rerollTokens = 0
	w.rerollDropsEarned = 0
	for i := 0; i < 3; i++ {
		id := w.addEliteEnemy(kindMist, w.player.pos.add(vec{float64(150 + i*50), 150}), eliteGlow)
		e := enemyByID(w, id)
		w.killEnemy(e)
	}
	if w.rerollTokens != maxRerollDropsPerRun || w.rerollDropsEarned != maxRerollDropsPerRun {
		t.Fatalf("glow reroll token drop cap failed: tokens=%d earned=%d", w.rerollTokens, w.rerollDropsEarned)
	}
	if len(w.pickups) != 3 {
		t.Fatalf("3 glow elites should drop 3 lamp dew pickups, got %d", len(w.pickups))
	}
	// Non-glow elite drops dew but no token.
	tkBefore := w.rerollTokens
	swiftID := w.addEliteEnemy(kindMist, w.player.pos.add(vec{-150, 150}), eliteSwift)
	w.killEnemy(enemyByID(w, swiftID))
	if w.rerollTokens != tkBefore {
		t.Fatal("non-glow elite dropped a reroll token")
	}

	// Tokens persist across clearBattlefield and fund RerollDraft when free=0.
	w.rerollTokens = 1
	w.clearBattlefield()
	if w.rerollTokens != 1 {
		t.Fatal("clearBattlefield wiped persistent rerollTokens")
	}
	w.state = stateUpgrade
	w.draftCtx = draftResumeBattle
	w.choices = []upgradeKind{upEdge, upCrit, upDash}
	w.freeRerolls = 0
	if !w.RerollDraft() || w.rerollTokens != 0 || w.draftCtx != draftResumeBattle {
		t.Fatalf("RerollDraft should spend elite token and keep ctx: tokens=%d ctx=%v", w.rerollTokens, w.draftCtx)
	}
}

func TestLampDewMagnetHealFullHPEnergyAndCap(t *testing.T) {
	w := newBattleWorld(t, 8302, weaponBlade, heroBailu)
	w.player.maxHP = 120
	w.player.hp = 50
	w.spawnLampDew(w.player.pos.add(vec{70, 0}))
	for i := 0; i < 40 && len(w.pickups) > 0; i++ {
		w.stepPickups(stepTime)
	}
	if w.player.hp != 50+pickupHealAmount || len(w.pickups) != 0 {
		t.Fatalf("lamp dew heal = hp %d, want %d and pickups cleared", w.player.hp, 50+pickupHealAmount)
	}

	// At full HP, dew converts into small lantern energy (+3 at energyMul 1).
	w.player.hp = w.player.maxHP
	w.player.energy = 0
	w.spawnLampDew(w.player.pos) // directly overlapping
	w.stepPickups(stepTime)
	if w.player.energy != 3 || len(w.pickups) != 0 {
		t.Fatalf("full-HP dew energy conversion: energy=%d left=%d, want 3/0", w.player.energy, len(w.pickups))
	}

	// Pickup pool bounded.
	for i := 0; i < 50; i++ {
		w.spawnLampDew(w.player.pos.add(vec{200, 200}))
	}
	if len(w.pickups) > maxPickups {
		t.Fatalf("pickup count %d exceeded cap %d", len(w.pickups), maxPickups)
	}
}

func TestScheduleWaveElitesUsesPendingWithoutTouchingSpawnQueue(t *testing.T) {
	w := newBattleWorld(t, 8303, weaponBlade, heroBailu)
	w.stage = 1
	w.wave = 1
	w.waveBreak = 0
	w.spawnQueue = []enemyKind{kindMist, kindMoth}
	w.pending = nil
	w.scheduleWaveElites(1)
	if len(w.spawnQueue) != 2 {
		t.Fatalf("scheduleWaveElites modified spawnQueue: %v", w.spawnQueue)
	}
	if len(w.pending) != 1 || w.pending[0].elite != eliteSwift || w.pending[0].kind != kindCrow {
		t.Fatalf("elite wave pending entries wrong: %+v", w.pending)
	}
	for i := 0; i < 80 && len(w.pending) > 0; i++ {
		w.stepSpawns(stepTime)
	}
	if len(w.pending) != 0 {
		t.Fatal("elite pending portal never spawned")
	}
	foundSwift := false
	for i := range w.enemies {
		if w.enemies[i].kind == kindCrow && w.enemies[i].elite == eliteSwift && w.enemies[i].hp > 0 {
			foundSwift = true
		}
	}
	if !foundSwift {
		t.Fatal("elite crow not spawned with elite tag via pending pipeline")
	}
}
