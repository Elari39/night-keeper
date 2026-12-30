package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTrainingGroundRefreshesTargets(t *testing.T) {
	w := newWorld(701)
	if !w.BeginTraining(kindStone) {
		t.Fatal("BeginTraining rejected a valid target")
	}
	if w.state != stateBattle || w.arcadeMode != arcadeTraining || w.trainingEnemy != kindStone {
		t.Fatalf("training state = %v mode=%v target=%v", w.state, w.arcadeMode, w.trainingEnemy)
	}
	if len(w.spawnQueue) != 1 || w.spawnQueue[0] != kindStone {
		t.Fatalf("training queue = %v, want one stone target", w.spawnQueue)
	}
	for range 120 {
		w.stepSpawns(stepTime)
		if len(w.enemies) > 0 {
			break
		}
	}
	if len(w.enemies) != 1 {
		t.Fatalf("training target did not spawn: enemies=%d pending=%d queue=%d", len(w.enemies), len(w.pending), len(w.spawnQueue))
	}
	w.killEnemy(&w.enemies[0])
	w.hitstop = 0
	if !w.Step(stepInput{}) {
		t.Fatal("training should remain live after a target falls")
	}
	if w.trainingRounds != 1 || len(w.spawnQueue) != 1 || w.spawnQueue[0] != kindStone {
		t.Fatalf("training refresh rounds=%d queue=%v", w.trainingRounds, w.spawnQueue)
	}
}

func TestBossRushAdvancesAndEndsWithoutNormalStageClear(t *testing.T) {
	w := newWorld(702)
	if !w.BeginBossRush() {
		t.Fatal("BeginBossRush rejected from title")
	}
	if w.arcadeMode != arcadeBossRush || w.stage != 2 || w.bossRushIndex != 0 {
		t.Fatalf("first boss rush round mode=%v stage=%d index=%d", w.arcadeMode, w.stage, w.bossRushIndex)
	}
	if !w.finishArcadeRound() {
		t.Fatal("first boss rush round should advance to the second boss")
	}
	if w.state != stateBattle || w.stage != 3 || w.bossRushIndex != 1 || w.spawnQueue[0] != kindXuanming {
		t.Fatalf("second boss rush round state=%v stage=%d index=%d queue=%v", w.state, w.stage, w.bossRushIndex, w.spawnQueue)
	}
	if w.finishArcadeRound() || w.state != stateVictory {
		t.Fatalf("final boss rush round should end in victory: live=%v state=%v", w.finishArcadeRound(), w.state)
	}
	if w.stageSummaries != nil {
		t.Fatalf("boss rush should not create normal stage summaries: %+v", w.stageSummaries)
	}
}

func TestArcadeModeDoesNotSettleProfile(t *testing.T) {
	g := newNightGame(mustArt(t), false, 703)
	g.attachProfile(newProfileStore(""))
	if !g.w.BeginTraining(kindMist) {
		t.Fatal("training did not start")
	}
	g.onRunEnded(true)
	if got := g.prof.statsSnapshot(); got.Runs != 0 || got.Wins != 0 {
		t.Fatalf("arcade mode changed profile stats: %+v", got)
	}
}

func TestRunRecordKeepsBuildAndStageTimeline(t *testing.T) {
	g := newNightGame(mustArt(t), false, 704)
	g.w.EnterSetup()
	if !g.w.StartRun() {
		t.Fatal("StartRun rejected default loadout")
	}
	g.w.stageSummaries = []stageSummary{
		{stage: 0, route: routeNone, time: 12.5},
		{stage: 1, route: routeHunt, time: 23.25},
	}
	g.w.attempts = 3
	rec := g.buildCurrentRunRecord(true)
	if !rec.HasLoadout || rec.Skills[0] != int(g.w.loadout.skills[0]) || rec.RuneLevels[g.w.loadout.skills[0]] != 1 {
		t.Fatalf("record loadout fields missing: %+v", rec)
	}
	if rec.StageCount != 2 || rec.StageTimes[1] != 23.25 || rec.StageRoutes[1] != routeHunt || rec.Attempts != 3 {
		t.Fatalf("record stage detail missing: %+v", rec)
	}
	if _, ok := rec.loadoutValue(); !ok {
		t.Fatal("saved run record loadout did not round-trip")
	}
}

func TestPracticeAndCombatStatsHitTargets(t *testing.T) {
	g := &nightGame{w: newWorld(705)}
	g.hasPointer = true
	g.w.state = stateTitle
	g.practiceOpen = true
	g.pointer = vec{practiceStartRect().x + practiceStartRect().w/2, practiceStartRect().y + practiceStartRect().h/2}
	if got := g.targetAtPointer(); got.kind != targetPracticeStart {
		t.Fatalf("practice start target = %+v", got)
	}
	g.practiceOpen = false
	g.w.state = stateBattle
	g.w.paused = true
	g.pointer = vec{pauseCombatStatsRect().x + pauseCombatStatsRect().w/2, pauseCombatStatsRect().y + pauseCombatStatsRect().h/2}
	if got := g.targetAtPointer(); got.kind != targetCombatStatsOpen {
		t.Fatalf("combat stats target = %+v", got)
	}
	g.combatStatsOpen = true
	g.pointer = vec{combatStatsCloseRect().x + combatStatsCloseRect().w/2, combatStatsCloseRect().y + combatStatsCloseRect().h/2}
	if got := g.targetAtPointer(); got.kind != targetCombatStatsClose {
		t.Fatalf("combat stats close target = %+v", got)
	}
	_ = ui.KeyI
}

func TestBatch4RenderSnapshots(t *testing.T) {
	if testing.Short() {
		t.Skip("batch 4 snapshots skipped in -short")
	}
	art := mustArt(t)

	g := newNightGame(art, false, 706)
	g.practiceOpen = true
	g.practiceMode = arcadeTraining
	g.practiceEnemy = kindXuanming
	g.ui.settle(g.w)
	saveGameFrame(t, g, "practice_overlay.png")

	g = newNightGame(art, false, 707)
	g.w.BeginTraining(kindStone)
	g.w.TogglePause()
	g.combatStatsOpen = true
	g.ui.settle(g.w)
	saveGameFrame(t, g, "combat_stats_overlay.png")

	g = newNightGame(art, false, 708)
	g.prof = newProfileStore("")
	rec := runRecord{
		Hero: 0, Weapon: 0, StageReached: len(stageDefs), Victory: true,
		Kills: 42, Qtes: 9, ClearSeconds: 123.4, TotalSeconds: 130.2,
		HasLoadout: true, Skills: [setupSlotCount]int{0, 1, 2, 3},
		RuneLevels: [upgradeCount]int{2, 1, 1, 1}, StageCount: 4,
		StageTimes:  [maxRecordedStages]float64{20, 24, 31, 48},
		StageRoutes: [maxRecordedStages]stageRoute{routeNone, routeWarm, routeHunt, routeWarm}, Attempts: 5,
	}
	g.prof.mutate(func(p *profile) { p.Meta.RecentRuns = []runRecord{rec} })
	g.recordsOpen = true
	g.recordsTab = recordsTabRecent
	g.runSel = 0
	g.ui.settle(g.w)
	saveGameFrame(t, g, "records_detail_reuse.png")
}
