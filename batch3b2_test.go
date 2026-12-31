package main

import (
	"math"
	"testing"
)

func TestArenaEllipseParameterizedPerStageAndLegacyDefault(t *testing.T) {
	probe := vec{arenaCX + 530, arenaCY}
	for st := 0; st < 3; st++ {
		w := newWorld(10)
		w.stage = st
		rx, ry := w.arenaRadii()
		if rx != 540 || ry != 275 {
			t.Fatalf("stage %d radii = %v,%v, want default 540,275 (geometry must not change)", st, rx, ry)
		}
		if w.clampArenaP(probe) != clampArena(probe) || w.insideArenaP(probe) != insideArena(probe) {
			t.Fatalf("stage %d clamp/inside differs from legacy default ellipse", st)
		}
	}

	w4 := newWorld(11)
	w4.stage = 3
	rx, ry := w4.arenaRadii()
	if rx != 500 || ry != 250 {
		t.Fatalf("stage 4 radii = %v,%v, want 500,250", rx, ry)
	}
	// A point at x=+530 is inside legacy 540 ellipse but outside stage 4's 500.
	if insideArena(probe) != true || w4.insideArenaP(probe) {
		t.Fatal("expected probe inside default ellipse but outside stage 4 ellipse")
	}
	cl := w4.clampArenaP(probe)
	if math.Abs(cl.x-arenaCX-500) > 1e-6 || !w4.insideArenaP(cl) {
		t.Fatalf("stage 4 clamp should pull point to rx=500 edge: got %+v", cl)
	}
	// Rightward ray distance from centre: 540 on stages 0..2, 500 on stage 4.
	w0 := newWorld(12)
	w0.stage = 0
	if d := w0.arenaRayDist(vec{arenaCX, arenaCY}, vec{1, 0}); math.Abs(d-540) > 1e-6 {
		t.Fatalf("stage 0 right ray = %v, want 540", d)
	}
	if d := w4.arenaRayDist(vec{arenaCX, arenaCY}, vec{1, 0}); math.Abs(d-500) > 1e-6 {
		t.Fatalf("stage 4 right ray = %v, want 500", d)
	}
	if sp := w4.arenaSpawnP(0, 20); math.Abs(sp.x-(arenaCX+480)) > 1e-6 {
		t.Fatalf("stage 4 arenaSpawnP = %+v, want x=%v", sp, arenaCX+480)
	}
}

func TestStage4DefinitionsScalingAndExtrapolationContinues(t *testing.T) {
	if len(stageDefs) != 5 || len(stageScalingTable) != 5 {
		t.Fatalf("expected 5 stages and 5 explicit scaling rows: stages=%d table=%d", len(stageDefs), len(stageScalingTable))
	}
	st := stageDefs[3]
	if st.name != "永夜灯冢" || !st.lampTide || st.bg != "bg_stage4.png" || !st.waves[2].boss {
		t.Fatalf("stage 4 definition incomplete: %+v", st)
	}
	if waveBossName(st.waves[2]) != "玄冥灯主" || waveLabel(st.waves[2], 2) != "终阵 · 玄冥灯主" {
		t.Fatalf("stage 4 boss label wrong: %q / %q", waveBossName(st.waves[2]), waveLabel(st.waves[2], 2))
	}
	if hp, dmg := stageScaling(3); hp != 145 || dmg != 130 {
		t.Fatalf("stageScaling(3) = %d,%d, want 145,130", hp, dmg)
	}
	if hp, dmg := stageScaling(4); hp != 165 || dmg != 145 {
		t.Fatalf("stageScaling(4) = %d,%d, want 165,145", hp, dmg)
	}
	// Beyond-table extrapolation must continue upward from the LAST table row
	// (regression: hardcoded 130 base used to stall/drop after appending row 4).
	if hp, dmg := stageScaling(5); hp != 180 || dmg != 155 {
		t.Fatalf("stageScaling(5) = %d,%d, want 180,155 (165+15 / 145+10)", hp, dmg)
	}
	if swiftVictorySeconds != 8*60 {
		t.Fatalf("swiftVictorySeconds = %v, want 480s (8 min for 4 stages)", swiftVictorySeconds)
	}
	art := mustArt(t)
	if len(art.bg) != 5 || art.bg[3] == nil || art.bg[4] == nil || art.bgForStage(4) == nil {
		t.Fatal("stage 4/5 backgrounds not loaded into artSet")
	}
	if art.xuanming == nil || art.bitmapForKind(kindXuanming) != art.xuanming {
		t.Fatal("xuanming boss sprite not bound in artSet / bitmapForKind")
	}
	if art.tideWarden == nil || art.bitmapForKind(kindTideWarden) != art.tideWarden || art.bitmapForKind(kindTideWarden) == art.xuanming {
		t.Fatal("tide warden must bind its own independent sprite, not xuanming fallback")
	}
}

func TestLampTideBonusTrickleFreezeAndNeverPunishesOutside(t *testing.T) {
	w := newBattleWorld(t, 8401, weaponBlade, heroBailu)
	// Stage 0 has no tide -> inLampTide always false even at tidePos.
	w.player.pos = w.tidePos
	if w.inLampTide() {
		t.Fatal("lamp tide active on non-lampTide stage")
	}

	w.stage = 3
	w.clearBattlefield()
	w.state = stateBattle
	w.resetLampTide()
	p := &w.player
	p.pos = w.tidePos
	if !w.inLampTide() {
		t.Fatal("player at tidePos should be inside warm zone")
	}
	// Damage inside +15% (20 * 1.15 = 23) vs outside (20).
	dmgIn, _ := w.rollPrimaryDamage(20, 1, false)
	outsidePos := w.tidePos.add(vec{340, 0})
	p.pos = outsidePos
	if w.inLampTide() {
		t.Fatal("player at +340 should be outside radius 145 zone")
	}
	dmgOut, _ := w.rollPrimaryDamage(20, 1, false)
	if dmgIn != 23 || dmgOut != 20 {
		t.Fatalf("lamp tide primary damage in/out = %d/%d, want 23/20", dmgIn, dmgOut)
	}

	// Energy trickle inside over ~1s (~4 energy at energyMul 1), no HP loss outside.
	p.energy = 0
	p.hp = 80
	for i := 0; i < 60; i++ {
		p.pos = w.tidePos // stand inside moving zone
		w.stepLampTide(stepTime)
	}
	if p.energy < 3 || p.energy > 7 {
		t.Fatalf("lamp tide trickle after ~1s = %d energy, want roughly 3..7", p.energy)
	}
	// Standing outside for 3s never drops HP.
	p.pos = outsidePos
	hpBefore := p.hp
	for i := 0; i < 180; i++ {
		w.stepLampTide(stepTime)
	}
	if p.hp != hpBefore {
		t.Fatalf("standing outside lamp tide must not deal damage: hp %d -> %d", hpBefore, p.hp)
	}

	// Pause and hitstop must freeze tide drift.
	w.state = stateBattle
	tBefore := w.tideTime
	w.paused = true
	w.Step(stepInput{})
	w.paused = false
	if w.tideTime != tBefore {
		t.Fatal("pause advanced lamp tide timer")
	}
	w.hitstop = 5
	w.Step(stepInput{})
	if w.tideTime != tBefore {
		t.Fatal("hitstop advanced lamp tide timer")
	}

	// Tide stays inside stage 4 ellipse and moves smoothly.
	prevPos := w.tidePos
	maxStep := 0.0
	for i := 0; i < 600; i++ {
		w.stepLampTide(stepTime)
		if !w.insideArenaP(w.tidePos) {
			t.Fatalf("tide drifted outside stage 4 arena at step %d: %+v", i, w.tidePos)
		}
		maxStep = max(maxStep, w.tidePos.sub(prevPos).len())
		prevPos = w.tidePos
	}
	if maxStep <= 0.01 || maxStep > 5.0 {
		t.Fatalf("tide movement should be smooth continuous motion, max step = %v", maxStep)
	}
}

func TestXuanmingSpecTwoWaveSpiralTelegraphAndQTEPrediction(t *testing.T) {
	w := newBattleWorld(t, 8501, weaponBlade, heroBailu)
	w.stage = 3
	w.clearBattlefield()
	w.state = stateBattle
	xid := w.addEliteEnemy(kindXuanming, vec{640, 250}, eliteFury)
	x := mustEnemy(t, w, xid)
	if x.elite != eliteNone || x.maxHP != 820 {
		t.Fatalf("Xuanming should be non-elite boss with absolute HP 820: elite=%v hp=%d", x.elite, x.maxHP)
	}
	if x.phase != 1 {
		t.Fatalf("boss initial phase = %d", x.phase)
	}

	// Phase 2 force spiral from idle chase with other CDs pinned high.
	x.phase = 2
	x.action = actChase
	x.chargeCD, x.fanCD, x.summonCD, x.ringCD = 99, 99, 99, 0
	w.player.pos = vec{640, 560} // safely off all rays for setup? rays ring around 360°, use step check only
	w.player.invuln = 100
	projsBefore := len(w.projectiles)
	w.stepBossXuanming(x, stepTime)
	if x.action != actSpiralWindup || len(w.projectiles) != projsBefore {
		t.Fatalf("spiral should start with 0.62s telegraph and ZERO bullets at start: action=%v newProjs=%d", x.action, len(w.projectiles)-projsBefore)
	}
	lockedOffset := x.ringOffset
	// Advance through entire 0.62s windup: no bullets before completion.
	for i := 0; i < 45 && x.action == actSpiralWindup; i++ {
		w.stepBossXuanming(x, stepTime)
		if x.action == actSpiralWindup && len(w.projectiles) != projsBefore {
			t.Fatalf("wave 1 fired early during windup at tick %d (count=%d)", i, len(w.projectiles))
		}
	}
	wave1Count := len(w.projectiles) - projsBefore
	if wave1Count != 10 || x.action != actChase || x.spiralSecondTimer <= 0 {
		t.Fatalf("wave 1 completion mismatch: wave1=%d action=%v secondTimer=%v", wave1Count, x.action, x.spiralSecondTimer)
	}
	// Angle offset between wave 1 and wave 2 must be exactly half spacing (pi/10 = 18°).
	wantAngle2 := lockedOffset + math.Pi/10
	if math.Abs(x.spiralSecondAngle-wantAngle2) > 1e-9 {
		t.Fatalf("spiral wave 2 angle offset wrong: got %v want %v (+18°)", x.spiralSecondAngle, wantAngle2)
	}

	// Advance 0.2s (< 0.45s gap): wave 2 must NOT have spawned yet.
	projsAfterW1 := len(w.projectiles)
	for i := 0; i < 12; i++ {
		w.stepBossXuanming(x, stepTime)
	}
	if len(w.projectiles) != projsAfterW1 {
		t.Fatalf("wave 2 spawned during its 0.45s telegraph window! count=%d", len(w.projectiles))
	}

	// QTE prediction for wave 2: far future fuse must NOT trigger early QTE.
	w.projectiles = nil
	// Place boss away, point player along one wave-2 ray near spawn origin.
	x.action = actChase               // ensure not in charge branch
	x.spiralSecondAngle = math.Pi / 2 // straight down
	dir := vec{0, 1}
	origin := x.pos.add(dir.scale(x.radius * 0.5))
	w.player.pos = origin.add(dir.scale(20)) // 20px along ray from spawn origin
	x.spiralSecondTimer = 0.40               // > QTE window 0.26: won't even fire within window
	if w.qteThreatWithin(w.stats().qteWindow) {
		t.Fatal("wave 2 QTE fired early when bullet cannot spawn within window")
	}
	x.spiralSecondTimer = 0.06 // fires in 0.06s, reaches player within remaining ~0.2s flight
	if !w.qteThreatWithin(w.stats().qteWindow) {
		t.Fatal("wave 2 QTE failed to predict incoming offset ray bullet")
	}

	// Let remaining wave-2 fuse elapse -> exactly 10 more projectiles, timer cleared.
	w.player.pos = vec{640, 680} // move player clear
	x.spiralSecondTimer = 0.02
	for i := 0; i < 4; i++ {
		w.stepBossXuanming(x, stepTime)
	}
	if len(w.projectiles) != 10 || x.spiralSecondTimer != 0 {
		t.Fatalf("wave 2 volley count/timer wrong: projs=%d (want 10 new) timer=%v", len(w.projectiles), x.spiralSecondTimer)
	}

	// Phase shift cancels any pending wave 2 immediately.
	x.spiralSecondTimer = 0.4
	w.enterBossPhaseTwo(x) // sets phase 2 (already 2) -> fine, or direct phase action below
	x.action = actPhaseShift
	x.actionTimer = 0.5
	w.stepBossXuanming(x, stepTime)
	if x.spiralSecondTimer != 0 {
		t.Fatal("phase shift did not clear pending spiralSecondTimer")
	}
}

func TestXuanmingChargeDirectionLockAndLandingHazardAndBossMusic(t *testing.T) {
	w := newBattleWorld(t, 8502, weaponBlade, heroBailu)
	w.stage = 3
	w.clearBattlefield()
	w.state = stateBattle
	x := mustEnemy(t, w, w.addEnemy(kindXuanming, vec{640, 250}))
	x.action = actChase
	x.phase = 1
	x.chargeCD = 0
	x.fanCD, x.summonCD = 99, 99
	w.player.pos = vec{860, 250} // player to the right
	w.stepBossXuanming(x, stepTime)
	if x.action != actTelegraph || math.Abs(x.actionTimer-xuanmingChargeWindup) > 1e-9 {
		t.Fatalf("expected charge telegraph 0.95s, got action=%v timer=%v", x.action, x.actionTimer)
	}
	lockedDir := x.dir
	// Move player to opposite side during windup: locked direction must NOT follow.
	w.player.pos = vec{420, 250}
	w.player.invuln = 100
	for i := 0; i < 60; i++ {
		w.stepBossXuanming(x, stepTime)
	}
	if math.Abs(x.dir.dot(lockedDir)-1) > 1e-9 {
		t.Fatalf("Xuanming charge direction changed during windup/charge: %v vs locked %v", x.dir, lockedDir)
	}
	// Run rest of charge until actRest and verify landing ground hazard appeared (unlinked sourceID=0).
	hazBefore := len(w.hazards)
	for i := 0; i < 80 && x.action != actRest; i++ {
		w.stepBossXuanming(x, stepTime)
	}
	if x.action != actRest || len(w.hazards) <= hazBefore {
		t.Fatalf("Xuanming charge should end in rest with landing hazard: action=%v hazards=%d->%d", x.action, hazBefore, len(w.hazards))
	}
	for i := range w.hazards {
		if w.hazards[i].sourceID != 0 {
			t.Fatal("boss landing hazard must be unlinked (sourceID 0)")
		}
	}

	// Boss music + phase-2 war drums route via isBoss without per-kind edits.
	w.stage = 3
	w.wave = 2
	x.phase = 2
	x.action = actChase
	x.hp = 300
	if stageMusicStation(w) != bgmBoss {
		t.Fatalf("stage 4 boss wave should map to bgmBoss station")
	}
	cue := musicCueFor(w, true)
	if cue.station != bgmBoss || !cue.drums {
		t.Fatalf("phase-2 Xuanming battle cue = %+v, want bgmBoss with war drums", cue)
	}
}
