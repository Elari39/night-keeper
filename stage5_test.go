package main

import (
	"math"
	"testing"
)

func TestStage5DefinitionAndRuntimeEnvironment(t *testing.T) {
	if len(stageDefs) != 5 {
		t.Fatalf("stage count = %d, want 5", len(stageDefs))
	}
	st := stageDefs[4]
	if st.name != "潮门天阙" || !st.riftTide || st.rx != 480 || st.ry != 235 || !st.waves[2].boss {
		t.Fatalf("stage 5 definition incomplete: %+v", st)
	}
	if waveBossName(st.waves[2]) != "潮门遗将" || waveLabel(st.waves[2], 2) != "终阵 · 潮门遗将" {
		t.Fatalf("stage 5 boss label wrong: %q / %q", waveBossName(st.waves[2]), waveLabel(st.waves[2], 2))
	}
	spec := enemySpecFor(kindTideWarden)
	if !spec.isBoss || spec.bossVariant != bossVariantTideWarden || spec.hp != 1080 || spec.desc == "" {
		t.Fatalf("stage 5 boss spec incomplete: %+v", *spec)
	}
	w := newWorld(9101)
	w.stage = 4
	w.clearBattlefield()
	w.state = stateBattle
	if !w.stageHasRiftTide() || w.stageHasLampTide() {
		t.Fatal("stage 5 environment flags are not isolated")
	}
	if rx, ry := w.arenaRadii(); rx != 480 || ry != 235 {
		t.Fatalf("stage 5 arena radii = %v,%v, want 480,235", rx, ry)
	}
	for i := 0; i < 140; i++ {
		w.stepTideRift(stepTime)
	}
	if len(w.hazards) != 3 {
		t.Fatalf("first tidal-rift pulse hazards = %d, want 3", len(w.hazards))
	}
	for _, h := range w.hazards {
		if h.source.attack != attackLightning || h.source.enemy != uint8(kindTideWarden) || h.sourceID != 0 || !w.insideArenaP(h.pos) {
			t.Fatalf("invalid rift hazard: %+v", h)
		}
	}
	angleBefore, cooldownBefore := w.riftAngle, w.riftCooldown
	w.paused = true
	w.Step(stepInput{})
	w.paused = false
	if w.riftAngle != angleBefore || w.riftCooldown != cooldownBefore {
		t.Fatal("paused Step advanced tidal-rift state")
	}
}

func TestTideWardenBurstTelegraphAndPulse(t *testing.T) {
	w := newBattleWorld(t, 9102, weaponBlade, heroBailu)
	w.stage = 4
	w.clearBattlefield()
	w.state = stateBattle
	id := w.addEnemy(kindTideWarden, vec{640, 250})
	e := mustEnemy(t, w, id)
	e.phase = 2
	e.action = actChase
	e.chargeCD, e.fanCD, e.summonCD, e.tideCD = 99, 99, 99, 0
	w.player.pos = vec{640, 520}
	w.player.invuln = 100
	w.stepBossTideWarden(e, stepTime)
	if e.action != actTideWindup || len(w.hazards) != 3 || len(w.projectiles) != 0 {
		t.Fatalf("tide burst should start with three hazards and no bullets: action=%v hazards=%d projectiles=%d", e.action, len(w.hazards), len(w.projectiles))
	}
	for _, h := range w.hazards {
		if h.source.attack != attackLightning || h.maxFuse <= 0 {
			t.Fatalf("burst hazard source/fuse mismatch: %+v", h)
		}
	}
	w.player.pos = w.hazards[1].pos
	w.hazards[1].fuse = 0.1
	if !w.qteThreatWithin(w.stats().qteWindow) {
		t.Fatal("tidal burst hazard was not included in QTE prediction")
	}
	for i := 0; i < 60 && e.action == actTideWindup; i++ {
		w.stepBossTideWarden(e, stepTime)
	}
	if e.action != actChase || len(w.projectiles) != 8 || e.tideCD <= 0 {
		t.Fatalf("tide burst completion mismatch: action=%v projectiles=%d cooldown=%v", e.action, len(w.projectiles), e.tideCD)
	}
	if math.Abs(e.pos.x-640) > 400 || math.Abs(e.pos.y-250) > 250 {
		t.Fatalf("boss moved outside expected arena area: %+v", e.pos)
	}
}
