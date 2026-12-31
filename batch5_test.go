package main

import "testing"

func TestEndlessNightStartsScalesAndUsesLastArena(t *testing.T) {
	w := newWorld(801)
	if !w.BeginEndless() {
		t.Fatal("BeginEndless rejected from title")
	}
	if w.arcadeMode != arcadeEndless || w.stage != len(stageDefs)-1 || w.endlessWave != 1 {
		t.Fatalf("endless start mode=%v stage=%d wave=%d", w.arcadeMode, w.stage, w.endlessWave)
	}
	if len(w.spawnQueue) != 6 || endlessBossWave(w.endlessWave) {
		t.Fatalf("wave one queue=%d boss=%v", len(w.spawnQueue), endlessBossWave(w.endlessWave))
	}
	w.clearBattlefield()
	w.startEndlessWave()
	w.addEnemy(kindMist, playerSpawn)
	low := w.enemies[0].maxHP
	w.clearBattlefield()
	w.endlessWave = 10
	w.startEndlessWave()
	w.addEnemy(kindMist, playerSpawn)
	high := w.enemies[0].maxHP
	if high <= low {
		t.Fatalf("endless scaling did not increase hp: wave1=%d wave10=%d", low, high)
	}
}

func TestEndlessNightOffersDraftEveryThirdWave(t *testing.T) {
	w := newWorld(802)
	if !w.BeginEndless() {
		t.Fatal("BeginEndless rejected from title")
	}
	w.endlessWave = 3
	w.clearBattlefield()
	w.prepareStage(false)
	w.stageTime = 12.5
	w.stageKills = 9
	w.state = stateBattle
	w.advanceEndlessWave()
	if w.state != stateUpgrade || w.draftCtx != draftEndlessWave || w.endlessWave != 4 {
		t.Fatalf("checkpoint state=%v ctx=%v wave=%d choices=%d", w.state, w.draftCtx, w.endlessWave, len(w.choices))
	}
	if len(w.choices) == 0 {
		t.Fatal("checkpoint draft has no choices")
	}
	if w.stageTime != 0 || w.stageKills != 0 {
		t.Fatalf("endless round counters leaked: time=%v kills=%d", w.stageTime, w.stageKills)
	}
	w.ChooseUpgrade(0)
	if w.state != stateBattle || w.draftCtx != draftContextNone || len(w.spawnQueue) == 0 {
		t.Fatalf("after endless draft state=%v ctx=%v queue=%d", w.state, w.draftCtx, len(w.spawnQueue))
	}
}

func TestEndlessModeDoesNotSettleProfile(t *testing.T) {
	g := newNightGame(mustArt(t), false, 807)
	g.attachProfile(newProfileStore(""))
	if !g.w.BeginEndless() {
		t.Fatal("endless did not start")
	}
	g.onRunEnded(true)
	if got := g.prof.statsSnapshot(); got.Runs != 0 || got.Wins != 0 {
		t.Fatalf("endless changed profile stats: %+v", got)
	}
}

func TestEndlessBossWavesAlternateAndRetryRestarts(t *testing.T) {
	w := newWorld(803)
	if !w.BeginEndless() {
		t.Fatal("BeginEndless rejected from title")
	}
	w.endlessWave = 5
	w.clearBattlefield()
	w.startEndlessWave()
	if len(w.spawnQueue) != 1 || w.spawnQueue[0] != kindBoss {
		t.Fatalf("fifth wave queue=%v", w.spawnQueue)
	}
	w.state = stateBattle
	w.bossDefeated = true
	if !w.finishArcadeRound() || w.endlessWave != 6 || w.state != stateBattle {
		t.Fatalf("boss wave transition state=%v wave=%d", w.state, w.endlessWave)
	}
	w.endlessWave = 10
	w.clearBattlefield()
	w.startEndlessWave()
	if len(w.spawnQueue) != 1 || w.spawnQueue[0] != kindXuanming {
		t.Fatalf("tenth wave queue=%v", w.spawnQueue)
	}
	w.state = stateDefeat
	w.RetryStage()
	if w.endlessWave != 1 || w.state != stateBattle || len(w.spawnQueue) == 0 {
		t.Fatalf("endless retry state=%v wave=%d queue=%d", w.state, w.endlessWave, len(w.spawnQueue))
	}
}

func TestEndlessTitleShortcutHitTarget(t *testing.T) {
	g := &nightGame{w: newWorld(804), hasPointer: true}
	r := titleEndlessRect()
	g.pointer = vec{r.x + r.w/2, r.y + r.h/2}
	if got := g.targetAtPointer(); got.kind != targetTitleEndless {
		t.Fatalf("endless title target=%+v", got)
	}
}

func TestBatch5RenderSnapshots(t *testing.T) {
	if testing.Short() {
		t.Skip("batch 5 snapshots skipped in -short")
	}
	art := mustArt(t)

	g := newNightGame(art, false, 805)
	g.practiceOpen = true
	g.practiceMode = arcadeEndless
	g.ui.settle(g.w)
	saveGameFrame(t, g, "endless_overlay.png")

	g = newNightGame(art, false, 806)
	if !g.w.BeginEndless() {
		t.Fatal("BeginEndless rejected for snapshot")
	}
	g.w.endlessWave = 5
	g.w.clearBattlefield()
	g.w.startEndlessWave()
	g.w.spawnQueue = nil
	g.w.addEnemy(endlessBossKind(g.w.endlessWave), vec{arenaCX, 265})
	g.w.bannerTime = .95
	g.ui.settle(g.w)
	saveGameFrame(t, g, "endless_boss_hud.png")
	g.w.TogglePause()
	g.ui.settle(g.w)
	saveGameFrame(t, g, "endless_pause.png")
}
