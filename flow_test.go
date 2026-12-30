package main

import (
	"math"
	"slices"
	"testing"
)

type composition struct {
	mist, moth, stone, crow, imp, warden, paper, paperlet, bellPriest, candlePuppet, boss int
}

func countKinds(seq []enemyKind) composition {
	var c composition
	for _, k := range seq {
		switch k {
		case kindMist:
			c.mist++
		case kindMoth:
			c.moth++
		case kindStone:
			c.stone++
		case kindCrow:
			c.crow++
		case kindImp:
			c.imp++
		case kindWarden:
			c.warden++
		case kindPaper:
			c.paper++
		case kindPaperlet:
			c.paperlet++
		case kindBellPriest:
			c.bellPriest++
		case kindCandlePuppet:
			c.candlePuppet++
		default:
			if isBossKind(k) {
				c.boss++
			}
		}
	}
	return c
}

func TestStageTables(t *testing.T) {
	want := [][]composition{
		{
			{mist: 4},
			{mist: 2, moth: 2},
			{mist: 3, moth: 2, stone: 1},
		},
		{
			{mist: 2, moth: 2, stone: 1, imp: 1},
			{mist: 2, moth: 2, stone: 1, crow: 2},
			{mist: 2, moth: 2, stone: 2, warden: 1, paper: 2},
		},
		{
			{mist: 2, moth: 2, crow: 2, candlePuppet: 1},
			{stone: 2, warden: 1, paper: 1, bellPriest: 1, candlePuppet: 1},
			{boss: 1},
		},
		{
			{mist: 2, crow: 2, bellPriest: 1, paper: 2},
			{stone: 2, candlePuppet: 2, bellPriest: 1, imp: 2, moth: 2},
			{boss: 1},
		},
		{
			{crow: 2, imp: 2, paper: 2, bellPriest: 1},
			{stone: 2, warden: 1, candlePuppet: 2, moth: 2, bellPriest: 1},
			{boss: 1},
		},
	}
	if len(stageDefs) != len(want) {
		t.Fatalf("stage count = %d, want %d", len(stageDefs), len(want))
	}
	seenBackgrounds := map[string]bool{}
	for si, st := range stageDefs {
		if st.bg == "" || seenBackgrounds[st.bg] {
			t.Errorf("stage %d has missing or duplicate background %q", si, st.bg)
		}
		seenBackgrounds[st.bg] = true
		if st.label == "" || st.name == "" || st.tagline == "" {
			t.Errorf("stage %d has empty presentation text: %+v", si, st)
		}
		if len(st.waves) != 3 {
			t.Fatalf("stage %d has %d waves, want 3", si, len(st.waves))
		}
		for wi, wd := range st.waves {
			order := waveOrder(wd)
			got := countKinds(order)
			if got != want[si][wi] {
				t.Errorf("stage %d wave %d = %+v, want %+v", si, wi, got, want[si][wi])
			}
			total := 0
			for _, g := range wd.groups {
				total += g.count
			}
			if len(order) != total {
				t.Errorf("stage %d wave %d order length = %d, want %d", si, wi, len(order), total)
			}
			if (got.boss > 0) != wd.boss {
				t.Errorf("stage %d wave %d boss flag/group mismatch", si, wi)
			}
			if wd.boss && !isBossKind(wd.groups[len(wd.groups)-1].kind) {
				t.Errorf("stage %d wave %d boss flag without a boss group: %+v", si, wi, wd.groups)
			}
		}
	}
	if waveLabel(stageDefs[2].waves[2], 2) != "终阵 · 吞光魇" {
		t.Errorf("boss wave label = %q", waveLabel(stageDefs[2].waves[2], 2))
	}
	if waveLabel(stageDefs[3].waves[2], 2) != "终阵 · 玄冥灯主" {
		t.Errorf("stage 4 boss wave label = %q", waveLabel(stageDefs[3].waves[2], 2))
	}
	if waveLabel(stageDefs[0].waves[1], 1) != "第二阵" {
		t.Errorf("normal wave label = %q", waveLabel(stageDefs[0].waves[1], 1))
	}
	if ordinal(1) != "一" || ordinal(2) != "二" || ordinal(3) != "三" {
		t.Errorf("ordinal labels changed: %q %q %q", ordinal(1), ordinal(2), ordinal(3))
	}
}

func TestNewRunBeginBattleAndSpawnBatches(t *testing.T) {
	w := newWorld(1)
	if w.state != stateTitle {
		t.Fatalf("new world state = %v, want title", w.state)
	}
	w.NewRun()
	if w.state != stateIntro || w.stage != 0 || w.player.hp != 125 || w.player.maxHP != 125 {
		t.Fatalf("NewRun state=%v stage=%d hp=%d/%d", w.state, w.stage, w.player.hp, w.player.maxHP)
	}
	for _, kind := range w.loadout.skills {
		if w.levels[kind] != 1 {
			t.Fatalf("NewRun did not grant starting rune %v at level 1: levels=%v", kind, w.levels)
		}
	}
	w.BeginBattle()
	if w.state != stateBattle || w.wave != 0 || w.attempts != 1 {
		t.Fatalf("BeginBattle state=%v wave=%d attempts=%d", w.state, w.wave, w.attempts)
	}
	if len(w.spawnQueue) != 4 || w.spawnQueue[0] != kindMist {
		t.Fatalf("stage 1 wave 1 queue = %v", w.spawnQueue)
	}
	if w.Step(stepInput{}) != true {
		t.Fatal("first battle step should report live")
	}
	if len(w.spawnQueue) != 1 || len(w.pending) != 3 {
		t.Fatalf("first spawn batch queue=%d pending=%d, want 1/3", len(w.spawnQueue), len(w.pending))
	}
	// Advance just the spawner so the two staggered batches can be inspected
	// without depending on how far the enemies then walk.
	for range 45 {
		w.stepSpawns(stepTime)
	}
	if len(w.enemies) != 3 || len(w.pending) != 1 || len(w.spawnQueue) != 0 {
		t.Fatalf("after first batch enemies=%d pending=%d queue=%d, want 3/1/0",
			len(w.enemies), len(w.pending), len(w.spawnQueue))
	}
	for range 45 {
		w.stepSpawns(stepTime)
	}
	if len(w.enemies) != 4 || len(w.pending) != 0 {
		t.Fatalf("after second batch enemies=%d pending=%d, want 4/0", len(w.enemies), len(w.pending))
	}

	for i := range w.enemies {
		w.hitEnemy(&w.enemies[i], 999, vec{1, 0}, 0, 0, false, false)
	}
	w.hitstop = 0 // these kills bypass Step, so drop the cosmetic hitstop
	w.Step(stepInput{})
	if w.wave != 0 || math.Abs(w.waveBreak-1.0) > 1e-9 {
		t.Fatalf("clearing wave 1: wave=%d waveBreak=%v", w.wave, w.waveBreak)
	}
	for i := 0; i < 90 && w.wave == 0; i++ {
		w.Step(stepInput{})
	}
	if w.wave != 1 {
		t.Fatalf("wave did not advance: wave=%d", w.wave)
	}
	if got, want := w.spawnQueue, waveOrder(stageDefs[0].waves[1]); !slices.Equal(got, want) {
		t.Fatalf("wave 2 queue = %v, want %v", got, want)
	}
	if len(w.enemies) != 0 || len(w.pending) != 0 {
		t.Fatalf("wave 2 started with enemies=%d pending=%d", len(w.enemies), len(w.pending))
	}
}

func TestStageClearUpgradeAndVictoryFlow(t *testing.T) {
	w := newWorld(11)
	w.EnterSetup()
	if !w.StartRun() {
		t.Fatal("StartRun rejected the default loadout")
	}
	w.BeginBattle()
	w.wave = 2
	w.clearBattlefield()
	w.wave = 2
	w.player.hp = 40
	w.kills = 7
	w.runTime = 12.5
	w.stageTime = 3.25
	w.stageKills = 5
	w.stageQtes = 2
	w.stageHits = 1

	if w.Step(stepInput{}) {
		t.Fatal("the final wave clear should end the live step")
	}
	if w.state != stateStageClear {
		t.Fatalf("clearing last wave state = %v, want stage clear", w.state)
	}
	if w.player.hp != 78 {
		t.Fatalf("stage-clear heal hp = %d, want 78 (40 + ceil(125*0.30))", w.player.hp)
	}
	if w.kills != 7 || w.runTime <= 12.5 {
		t.Fatalf("run bookkeeping changed unexpectedly: kills=%d time=%v", w.kills, w.runTime)
	}
	if len(w.choices) != 0 {
		t.Fatalf("upgrade choices offered before the clear panel was confirmed: %v", w.choices)
	}
	if len(w.stageSummaries) != 1 {
		t.Fatalf("stage summaries = %+v, want one entry", w.stageSummaries)
	}
	sum := w.stageSummaries[0]
	if sum.stage != 0 || sum.kills != 5 || sum.qtes != 2 || sum.hits != 1 || math.Abs(sum.time-(w.stageTime)) > 1e-9 {
		t.Fatalf("stage summary = %+v, want stage 0 with the recorded counters", sum)
	}
	if !slices.Contains(w.events, evStageClear) {
		t.Error("finishing a stage did not emit evStageClear")
	}

	// The clear panel waits for a confirmation, and upgrade picks are ignored
	// until then.
	beforeStages, beforeLevels := w.stage, w.levels
	w.ChooseUpgrade(0)
	if w.stage != beforeStages || w.levels != beforeLevels || w.state != stateStageClear {
		t.Fatal("an upgrade was accepted on the stage-clear panel")
	}
	w.ContinueStageClear()
	if w.state != stateUpgrade {
		t.Fatalf("confirming the clear panel: state = %v, want upgrade", w.state)
	}
	if len(w.choices) != 3 {
		t.Fatalf("upgrade choices = %v, want up to three", w.choices)
	}
	seenChoices := map[upgradeKind]bool{}
	for _, kind := range w.choices {
		if kind < 0 || kind >= upgradeCount || w.levels[kind] >= maxUpgradeLevel {
			t.Fatalf("invalid upgrade choice %v (level %d)", kind, w.levels[kind])
		}
		if seenChoices[kind] {
			t.Fatalf("duplicate upgrade choice %v in %v", kind, w.choices)
		}
		seenChoices[kind] = true
	}

	w.ChooseUpgrade(-1)
	w.ChooseUpgrade(len(w.choices))
	if w.stage != beforeStages || w.levels != beforeLevels || w.state != stateUpgrade {
		t.Fatal("out-of-range upgrade choice must be ignored")
	}

	w.choices = []upgradeKind{upHealth, upCrit, upEdge}
	w.ChooseUpgrade(0)
	if w.levels[upHealth] != 2 || w.player.maxHP != 150 || w.player.hp != 103 {
		t.Fatalf("health upgrade: level=%d maxHP=%d hp=%d, want 2 and 103/150", w.levels[upHealth], w.player.maxHP, w.player.hp)
	}
	if w.state != stateIntro || w.stage != 1 || len(w.choices) != 0 || len(w.enemies) != 0 {
		t.Fatalf("after upgrade: state=%v stage=%d choices=%v enemies=%d", w.state, w.stage, w.choices, len(w.enemies))
	}
	if !slices.Contains(w.events, evChoose) {
		t.Error("upgrade pick did not emit its sound event")
	}

	w.BeginBattle()
	if w.state != stateBattle || w.stage != 1 || w.attempts != 2 || w.player.hp != 103 {
		t.Fatalf("stage 2 begin: state=%v stage=%d attempts=%d hp=%d", w.state, w.stage, w.attempts, w.player.hp)
	}
	if got, want := w.spawnQueue, waveOrder(stageDefs[1].waves[0]); !slices.Equal(got, want) {
		t.Fatalf("stage 2 wave 1 queue = %v, want %v", got, want)
	}

	w.player.hp = 20
	w.finishStage()
	if w.state != stateStageClear || w.stage != 1 {
		t.Fatalf("stage 2 clear: state=%v stage=%d", w.state, w.stage)
	}
	if w.player.hp != 65 {
		t.Fatalf("stage 2 clear heal hp = %d, want 65 (20 + ceil(150*0.30))", w.player.hp)
	}
	w.ContinueStageClear()
	if w.state != stateUpgrade {
		t.Fatalf("stage 2 clear confirm: state = %v, want upgrade", w.state)
	}
	w.choices = []upgradeKind{upHealth, upCrit, upEdge}
	w.ChooseUpgrade(1)
	if w.levels[upCrit] != 1 || w.stage != 2 || w.state != stateIntro {
		t.Fatalf("crit choice: levels=%v stage=%d state=%v, want crit at level 1", w.levels, w.stage, w.state)
	}
	w.BeginBattle()
	if w.state != stateBattle || w.stage != 2 || w.attempts != 3 {
		t.Fatalf("stage 3 begin: state=%v stage=%d attempts=%d", w.state, w.stage, w.attempts)
	}

	w.clearBattlefield()
	w.wave = 2
	w.player.hp = 50
	w.finishStage()
	if w.state != stateStageClear || w.stage != 2 {
		t.Fatalf("final clear must stop on the clear panel: state=%v stage=%d", w.state, w.stage)
	}
	if w.player.hp != 95 {
		t.Fatalf("final clear heal hp = %d, want 95 (50 + ceil(150*0.30))", w.player.hp)
	}
	if len(w.stageSummaries) != 3 {
		t.Fatalf("stage summaries after three clears = %d, want 3", len(w.stageSummaries))
	}
	if w.Step(stepInput{}) {
		t.Error("stage-clear state must not keep simulating")
	}
	// Stage index 2 is an intermediate stage -> draft -> stage index 3 (4th).
	w.ContinueStageClear()
	if w.state != stateUpgrade {
		t.Fatalf("stage 3 clear confirm should open draft, got %v", w.state)
	}
	w.choices = []upgradeKind{upMove, upCrit, upEdge}
	w.ChooseUpgrade(0)
	if w.stage != 3 || w.state != stateIntro {
		t.Fatalf("advance to stage 4: stage=%d state=%v", w.stage, w.state)
	}
	w.BeginBattle()
	w.clearBattlefield()
	w.wave = 2
	w.player.hp = 50
	w.finishStage()
	if w.state != stateStageClear || w.stage != 3 || len(w.stageSummaries) != 4 {
		t.Fatalf("stage 4 clear: state=%v stage=%d summaries=%d", w.state, w.stage, len(w.stageSummaries))
	}
	maxHPBeforeStage5 := w.player.maxHP
	wantStage4HP := min(maxHPBeforeStage5, 50+int(math.Ceil(float64(maxHPBeforeStage5)*stageClearHealFrac)))
	if w.player.hp != wantStage4HP {
		t.Fatalf("stage 4 clear heal = %d, want %d", w.player.hp, wantStage4HP)
	}
	w.ContinueStageClear()
	if w.state != stateUpgrade {
		t.Fatalf("stage 4 clear confirm should open draft, got %v", w.state)
	}
	w.choices = []upgradeKind{upMove, upCrit, upEdge}
	w.ChooseUpgrade(0)
	if w.stage != 4 || w.state != stateIntro {
		t.Fatalf("advance to stage 5: stage=%d state=%v", w.stage, w.state)
	}
	w.BeginBattle()
	w.clearBattlefield()
	w.wave = 2
	w.player.hp = 50
	w.finishStage()
	if w.state != stateStageClear || w.stage != 4 || len(w.stageSummaries) != 5 {
		t.Fatalf("stage 5 clear: state=%v stage=%d summaries=%d", w.state, w.stage, len(w.stageSummaries))
	}
	w.ContinueStageClear()
	if w.state != stateVictory {
		t.Fatalf("confirming the final clear: state = %v, want victory", w.state)
	}
	if !slices.Contains(w.events, evVictory) {
		t.Error("victory did not emit evVictory")
	}
	if w.Step(stepInput{}) {
		t.Error("victory state must not keep simulating")
	}
	w.ReturnToSetup()
	if w.state != stateSetup || w.stage != 0 || w.levels != ([upgradeCount]int{}) || len(w.stageSummaries) != 0 {
		t.Fatalf("returning to setup did not reset the run: state=%v stage=%d levels=%v summaries=%d",
			w.state, w.stage, w.levels, len(w.stageSummaries))
	}
	if !w.loadout.hasSkill(upHealth) {
		t.Fatal("returning to setup discarded the chosen loadout")
	}
}

func TestFourStageSettlementAndFinalSummary(t *testing.T) {
	w := newWorld(21)
	w.EnterSetup()
	// 白露 base 120 + starting 铁骨 25 = 145 max HP; the 30% clear heal rounds up.
	w.loadout.hero = heroBailu
	w.loadout.weapon = weaponStaff
	if !w.StartRun() {
		t.Fatal("StartRun rejected the default runes")
	}
	w.BeginBattle()
	if w.attempts != 1 || w.player.maxHP != 145 || w.player.hp != 145 {
		t.Fatalf("run start: attempts=%d hp=%d/%d, want 145/145", w.attempts, w.player.hp, w.player.maxHP)
	}

	// Stage 1 is cleared through Step so the real progress() path runs.
	w.wave = 2
	w.clearBattlefield()
	w.wave = 2
	w.stageTime = 7.4
	w.stageKills = 9
	w.stageQtes = 2
	w.stageHits = 1
	w.kills = 9
	w.runTime = 7.4
	w.player.hp = 70
	if w.Step(stepInput{}) {
		t.Fatal("the final wave of stage 1 kept the battle live")
	}
	if w.state != stateStageClear || w.stage != 0 {
		t.Fatalf("stage 1 clear: state=%v stage=%d", w.state, w.stage)
	}
	if w.player.hp != 114 {
		t.Fatalf("stage 1 heal: hp=%d, want 114 (70 + ceil(145*0.30))", w.player.hp)
	}
	if w.attempts != 1 || w.retries != 0 {
		t.Fatalf("stage 1 clear changed attempt counters: attempts=%d retries=%d", w.attempts, w.retries)
	}
	if len(w.stageSummaries) != 1 {
		t.Fatalf("stage 1 summaries = %d, want 1", len(w.stageSummaries))
	}
	wantFirst := stageSummary{stage: 0, time: w.stageTime, kills: 9, qtes: 2, hits: 1}
	if w.stageSummaries[0] != wantFirst {
		t.Fatalf("stage 1 summary = %+v, want %+v", w.stageSummaries[0], wantFirst)
	}

	w.ContinueStageClear()
	if w.state != stateUpgrade || len(w.choices) != 3 {
		t.Fatalf("stage 1 draft: state=%v choices=%v, want upgrade with three cards", w.state, w.choices)
	}
	offered := slices.Clone(w.choices)
	w.choices = []upgradeKind{upCrit, upEdge, upMove}
	w.ChooseUpgrade(0)
	if w.levels[upCrit] != 1 || w.stage != 1 || w.state != stateIntro {
		t.Fatalf("stage 1 pick: levels=%v stage=%d state=%v, want crit at level 1", w.levels, w.stage, w.state)
	}
	if w.player.hp != 114 || w.player.maxHP != 145 {
		t.Fatalf("stage advance changed health: hp=%d/%d, want 114/145", w.player.hp, w.player.maxHP)
	}
	t.Logf("stage 1 offered %v", offered)
	w.BeginBattle()
	if w.state != stateBattle || w.attempts != 2 || w.wave != 0 || w.stageTime != 0 ||
		w.stageKills != 0 || w.stageQtes != 0 || w.stageHits != 0 {
		t.Fatalf("stage 2 begin: state=%v attempts=%d wave=%d counters=%v/%d/%d/%d",
			w.state, w.attempts, w.wave, w.stageTime, w.stageKills, w.stageQtes, w.stageHits)
	}
	if w.player.hp != 114 {
		t.Fatalf("stage 2 begin should not refill health: hp=%d, want 114", w.player.hp)
	}

	w.stageTime = 8.5
	w.stageKills = 11
	w.stageQtes = 3
	w.stageHits = 2
	w.kills = 20
	w.runTime = 15.9
	w.player.hp = 50
	w.finishStage()
	if w.state != stateStageClear || w.stage != 1 || len(w.stageSummaries) != 2 {
		t.Fatalf("stage 2 clear: state=%v stage=%d summaries=%d", w.state, w.stage, len(w.stageSummaries))
	}
	wantSecond := stageSummary{stage: 1, route: routeWarm, time: 8.5, kills: 11, qtes: 3, hits: 2}
	if w.stageSummaries[1] != wantSecond {
		t.Fatalf("stage 2 summary = %+v, want %+v", w.stageSummaries[1], wantSecond)
	}
	if w.player.hp != 94 || w.player.maxHP != 145 {
		t.Fatalf("stage 2 heal: hp=%d/%d, want 94/145 (50 + ceil(145*0.30))", w.player.hp, w.player.maxHP)
	}
	w.ContinueStageClear()
	if w.state != stateUpgrade || len(w.choices) != 3 {
		t.Fatalf("stage 2 draft: state=%v choices=%v", w.state, w.choices)
	}
	w.choices = []upgradeKind{upHealth, upCrit, upEdge}
	w.ChooseUpgrade(0)
	if w.levels[upHealth] != 2 || w.player.maxHP != 170 || w.player.hp != 119 {
		t.Fatalf("health pick: level=%d hp=%d/%d, want 2 and 119/170", w.levels[upHealth], w.player.hp, w.player.maxHP)
	}
	if w.stage != 2 || w.state != stateIntro {
		t.Fatalf("stage 3 intro: stage=%d state=%v", w.stage, w.state)
	}
	w.BeginBattle()
	if w.attempts != 3 || w.stage != 2 || w.player.hp != 119 {
		t.Fatalf("stage 3 begin: attempts=%d stage=%d hp=%d, want hp 119", w.attempts, w.stage, w.player.hp)
	}

	w.clearBattlefield()
	w.wave = 2
	w.stageTime = 9.5
	w.stageKills = 3
	w.stageQtes = 1
	w.stageHits = 1
	w.kills = 23
	w.runTime = 25.4
	w.player.hp = 60
	w.finishStage()
	if w.state != stateStageClear {
		t.Fatalf("stage 3 clear: state = %v, want stage clear", w.state)
	}
	if len(w.stageSummaries) != 3 {
		t.Fatalf("stage 3 summaries = %d, want 3", len(w.stageSummaries))
	}
	wantThird := stageSummary{stage: 2, route: routeWarm, time: 9.5, kills: 3, qtes: 1, hits: 1}
	if w.stageSummaries[2] != wantThird {
		t.Fatalf("stage 3 summary = %+v, want %+v", w.stageSummaries[2], wantThird)
	}
	if w.player.hp != 111 || w.player.maxHP != 170 {
		t.Fatalf("stage 3 heal: hp=%d/%d, want 111/170 (60 + ceil(170*0.30))", w.player.hp, w.player.maxHP)
	}
	// Third clear opens a fourth-stage rune draft, then stage 4 (index 3).
	w.ContinueStageClear()
	if w.state != stateUpgrade || len(w.choices) != 3 {
		t.Fatalf("stage 3 draft expected after non-final clear: state=%v choices=%v", w.state, w.choices)
	}
	w.choices = []upgradeKind{upMove, upCrit, upEdge}
	w.ChooseUpgrade(0)
	if w.stage != 3 || w.state != stateIntro || w.player.hp != 111 || w.player.maxHP != 170 {
		t.Fatalf("stage 4 intro after pick: stage=%d state=%v hp=%d/%d", w.stage, w.state, w.player.hp, w.player.maxHP)
	}
	w.BeginBattle()
	if w.attempts != 4 || w.stage != 3 {
		t.Fatalf("stage 4 begin: attempts=%d stage=%d, want 4/3", w.attempts, w.stage)
	}
	w.clearBattlefield()
	w.wave = 2
	w.stageTime = 10.2
	w.stageKills = 5
	w.stageQtes = 2
	w.stageHits = 0
	w.kills = 28
	w.runTime = 35.6
	w.player.hp = 80
	w.finishStage()
	if w.state != stateStageClear || len(w.stageSummaries) != 4 {
		t.Fatalf("stage 4 clear: state=%v summaries=%d", w.state, len(w.stageSummaries))
	}
	wantFinal := stageSummary{stage: 3, route: routeWarm, time: 10.2, kills: 5, qtes: 2, hits: 0}
	if w.stageSummaries[3] != wantFinal {
		t.Fatalf("stage 4 summary = %+v, want %+v", w.stageSummaries[3], wantFinal)
	}
	if w.player.hp != 131 || w.player.maxHP != 170 {
		t.Fatalf("stage 4 heal: hp=%d/%d, want 131/170 (80 + ceil(170*0.30))", w.player.hp, w.player.maxHP)
	}
	w.ContinueStageClear()
	if w.state != stateUpgrade || len(w.choices) != 3 {
		t.Fatalf("stage 4 clear should open draft: state=%v choices=%v", w.state, w.choices)
	}
	w.choices = []upgradeKind{upMove, upCrit, upEdge}
	w.ChooseUpgrade(0)
	if w.stage != 4 || w.state != stateIntro {
		t.Fatalf("stage 5 intro: stage=%d state=%v", w.stage, w.state)
	}
	w.BeginBattle()
	if w.attempts != 5 || w.stage != 4 {
		t.Fatalf("stage 5 begin: attempts=%d stage=%d, want 5/4", w.attempts, w.stage)
	}
	w.clearBattlefield()
	w.wave = 2
	w.stageTime = 11.4
	w.stageKills = 6
	w.stageQtes = 2
	w.stageHits = 1
	w.kills = 34
	w.runTime = 47.0
	w.player.hp = 80
	w.finishStage()
	if w.state != stateStageClear || len(w.stageSummaries) != 5 {
		t.Fatalf("final stage 5 clear: state=%v summaries=%d", w.state, len(w.stageSummaries))
	}
	wantFinal5 := stageSummary{stage: 4, route: routeWarm, time: 11.4, kills: 6, qtes: 2, hits: 1}
	if w.stageSummaries[4] != wantFinal5 {
		t.Fatalf("stage 5 summary = %+v, want %+v", w.stageSummaries[4], wantFinal5)
	}
	w.ContinueStageClear()
	if w.state != stateVictory || !slices.Contains(w.events, evVictory) {
		t.Fatalf("final confirm: state=%v events=%v, want victory", w.state, w.events)
	}
	if len(w.stageSummaries) != 5 {
		t.Fatalf("final summaries = %+v, want five stages", w.stageSummaries)
	}
	totalTime, totalKills, totalQtes, totalHits := 0.0, 0, 0, 0
	for _, sum := range w.stageSummaries {
		totalTime += sum.time
		totalKills += sum.kills
		totalQtes += sum.qtes
		totalHits += sum.hits
	}
	if totalKills != w.kills || totalKills != 34 || totalQtes != 10 || totalHits != 5 {
		t.Fatalf("final totals: kills=%d/%d qtes=%d hits=%d time=%v", totalKills, w.kills, totalQtes, totalHits, totalTime)
	}
	if w.attempts != 5 || w.retries != 0 {
		t.Fatalf("final counters: attempts=%d retries=%d", w.attempts, w.retries)
	}
	if w.Step(stepInput{}) {
		t.Error("victory must stop battle simulation")
	}

	w.ReturnToSetup()
	if w.state != stateSetup || w.stage != 0 || w.wave != 0 || w.kills != 0 || w.runTime != 0 ||
		w.attempts != 0 || w.retries != 0 || w.levels != ([upgradeCount]int{}) || len(w.stageSummaries) != 0 {
		t.Fatalf("ReturnToSetup reset: state=%v stage=%d wave=%d kills=%d time=%v attempts=%d retries=%d levels=%v summaries=%d",
			w.state, w.stage, w.wave, w.kills, w.runTime, w.attempts, w.retries, w.levels, len(w.stageSummaries))
	}
	if w.player.hp != 120 || w.player.maxHP != 120 {
		t.Fatalf("ReturnToSetup health = %d/%d, want a fresh 120/120", w.player.hp, w.player.maxHP)
	}
	if w.loadout.hero != heroBailu || w.loadout.weapon != weaponStaff || !slices.Equal(w.loadout.skills, defaultLoadout().skills) {
		t.Fatalf("ReturnToSetup lost the loadout: %+v", w.loadout)
	}
	if !w.StartRun() || w.state != stateIntro || w.stage != 0 || w.attempts != 0 {
		t.Fatalf("a second run from setup failed: state=%v stage=%d attempts=%d", w.state, w.stage, w.attempts)
	}
}

func TestUpgradePoolDrawsFromAllFourteenRunes(t *testing.T) {
	seen := [upgradeCount]bool{}
	for seed := uint64(0); seed < 200; seed++ {
		w := newWorld(seed)
		w.NewRun()
		got := w.pickUpgrades()
		if len(got) != 3 {
			t.Fatalf("seed %d: choices = %v, want three distinct kinds", seed, got)
		}
		local := map[upgradeKind]bool{}
		for _, k := range got {
			if k < 0 || k >= upgradeCount {
				t.Fatalf("seed %d: invalid kind %v in %v", seed, k, got)
			}
			if local[k] {
				t.Fatalf("seed %d: duplicate kind %v in %v", seed, k, got)
			}
			local[k] = true
			seen[k] = true
		}
	}
	for kind := range upgradeKind(upgradeCount) {
		if !seen[kind] {
			t.Errorf("rune %v (%s) was never offered from the full pool", kind, upgradeDefs[kind].name)
		}
	}

	// Level-one runes are still offerable; only fully maxed runes are skipped.
	w := newWorld(1)
	w.NewRun()
	w.levels[upHealth] = maxUpgradeLevel
	w.levels[upCrit] = 1
	w.levels[upMove] = 1
	for range 30 {
		got := w.pickUpgrades()
		if len(got) != 3 {
			t.Fatalf("choices with one maxed rune = %v, want 3", got)
		}
		for _, k := range got {
			if k == upHealth {
				t.Fatalf("maxed upHealth was offered again: %v", got)
			}
		}
	}
	// Exactly two runes below the cap: only those two can be drawn.
	w = newWorld(2)
	w.NewRun()
	for kind := range upgradeKind(upgradeCount) {
		if kind != upEdge && kind != upCrit {
			w.levels[kind] = maxUpgradeLevel
		}
	}
	for seed := 0; seed < 20; seed++ {
		got := w.pickUpgrades()
		if len(got) != 2 || !slices.Contains(got, upEdge) || !slices.Contains(got, upCrit) {
			t.Fatalf("choices with two available runes = %v, want [upEdge upCrit] in some order", got)
		}
	}
	// One remaining rune.
	w.levels[upCrit] = maxUpgradeLevel
	if got := w.pickUpgrades(); !slices.Equal(got, []upgradeKind{upEdge}) {
		t.Fatalf("choices with one available rune = %v, want [upEdge]", got)
	}
	// Every rune maxed: the draft is skipped entirely.
	w.levels[upEdge] = maxUpgradeLevel
	if got := w.pickUpgrades(); len(got) != 0 {
		t.Fatalf("choices when all fourteen runes are maxed = %v, want none", got)
	}
}

func TestDerivedStats(t *testing.T) {
	w := newWorld(1) // default loadout: hero 星璃, 残月刀, 锋刃/聚灯/轻羽/铁骨.
	base := w.stats()
	approx := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	approx("base energyMul", base.energyMul, 1.10)
	approx("base qteWindow", base.qteWindow, dashDuration+dashTailInvuln)
	approx("base slowDuration", base.slowDuration, baseSlowDuration)
	approx("base slowStrength", base.slowStrength, baseSlowStrength)
	approx("base bossSlowStrength", base.bossSlowStrength, baseBossSlowStrength)
	if base.maxHP != baseMaxHP || base.killHeal != 0 || base.critChance != 0 {
		t.Fatalf("unexpected base stats: %+v", base)
	}

	// 锋刃 multiplies primary damage; crits are off here so rollDamage is exact.
	// Explicit Lv.0..3 curve expectations (independent literals, not math.Pow).
	wantEdgeMul := [4]float64{1.00, 1.25, 1.45, 1.62}
	wantSlash := [][3]int{{12, 12, 20}, {15, 15, 25}, {17, 17, 29}, {19, 19, 32}}
	for level := 0; level <= maxUpgradeLevel; level++ {
		w.levels = [upgradeCount]int{}
		w.levels[upEdge] = level
		s := w.stats()
		approx("upEdge damage mul", s.primaryDamageMul, wantEdgeMul[level])
		for i, def := range slashDefs {
			if got := w.rollDamage(float64(def.damage), s.primaryDamageMul); got != wantSlash[level][i] {
				t.Errorf("slash level %d hit %d = %d, want %d", level, i, got, wantSlash[level][i])
			}
		}
	}
	wantGreatsword := [][2]int{{24, 32}, {30, 40}, {35, 46}, {39, 52}}
	for level := 0; level <= maxUpgradeLevel; level++ {
		w.levels = [upgradeCount]int{}
		w.levels[upEdge] = level
		for i, def := range greatswordSlashDefs {
			if got := w.rollDamage(float64(def.damage), w.stats().primaryDamageMul); got != wantGreatsword[level][i] {
				t.Errorf("greatsword level %d hit %d = %d, want %d", level, i, got, wantGreatsword[level][i])
			}
		}
	}

	// 疾式 scales both melee swing windows and ranged attack intervals.
	wantCadenceMul := [4]float64{1.00, 0.85, 0.74, 0.65}
	for level := 0; level <= maxUpgradeLevel; level++ {
		w.levels = [upgradeCount]int{}
		w.levels[upCadence] = level
		mul := wantCadenceMul[level]
		approx("upCadence mul", w.stats().primaryCadenceMul, mul)
		def := w.scaledSlashDef(0)
		approx("scaled slash duration", def.duration, 0.30*mul)
		approx("scaled slash activeStart", def.activeStart, 0.05*mul)
		approx("scaled slash activeEnd", def.activeEnd, 0.16*mul)
	}
	wantRangeMul := [4]float64{1.00, 1.15, 1.30, 1.45}
	for level := 0; level <= maxUpgradeLevel; level++ {
		w.levels = [upgradeCount]int{}
		w.levels[upRange] = level
		approx("upRange mul", w.stats().primaryRangeMul, wantRangeMul[level])
		w.levels = [upgradeCount]int{}
		w.levels[upCrit] = level
		approx("upCrit chance", w.stats().critChance, 0.12*float64(level))
	}
	wantEnergyMul := [4]float64{1.10, 1.32, 1.496, 1.65}
	wantEnergyHit := [4]int{8, 9, 10, 12}
	for level := 0; level <= maxUpgradeLevel; level++ {
		w.levels = [upgradeCount]int{}
		w.levels[upEnergy] = level
		approx("upEnergy mul", w.stats().energyMul, wantEnergyMul[level])
		if got, want := gainedEnergy(w, energyPerEnemyHit), wantEnergyHit[level]; got != want {
			t.Errorf("energy per hit at level %d = %d, want %d", level, got, want)
		}
	}
	wantUltMul := [4]float64{1.00, 1.25, 1.45, 1.62}
	wantBurst := []int{42, 53, 61, 68}
	wantRadiusMul := [4]float64{1.00, 1.15, 1.30, 1.45}
	for level := 0; level <= maxUpgradeLevel; level++ {
		w.levels = [upgradeCount]int{}
		w.levels[upUltDamage] = level
		approx("upUltDamage mul", w.stats().ultDamageMul, wantUltMul[level])
		if got := w.burstDamage(); got != wantBurst[level] {
			t.Errorf("ultimate damage level %d = %d, want %d", level, got, wantBurst[level])
		}
		w.levels = [upgradeCount]int{}
		w.levels[upUltSize] = level
		approx("upUltSize mul", w.stats().ultSizeMul, wantRadiusMul[level])
		approx("ultimate radius", w.burstRadius(), 210*wantRadiusMul[level])
	}
	wantArmorMul := [4]float64{1.00, 0.88, 0.78, 0.70}
	wantDashMul := [4]float64{1.00, 0.82, 0.69, 0.59}
	wantMoveMul := [4]float64{1.00, 1.10, 1.18, 1.25}
	for level := 0; level <= maxUpgradeLevel; level++ {
		w.levels = [upgradeCount]int{}
		w.levels[upHealth] = level
		if got := w.stats().maxHP; got != baseMaxHP+25*level {
			t.Errorf("max HP level %d = %d, want %d", level, got, baseMaxHP+25*level)
		}
		w.levels = [upgradeCount]int{}
		w.levels[upArmor] = level
		approx("upArmor mul", w.stats().damageTakenMul, wantArmorMul[level])
		w.levels = [upgradeCount]int{}
		w.levels[upDash] = level
		approx("upDash mul", w.stats().dashCDMul, wantDashMul[level])
		approx("dash cooldown", w.dashCooldown(), baseDashCooldown*wantDashMul[level])
		w.levels = [upgradeCount]int{}
		w.levels[upMove] = level
		approx("upMove mul", w.stats().moveMul, wantMoveMul[level])
		w.levels = [upgradeCount]int{}
		w.levels[upSlow] = level
		s := w.stats()
		approx("slow duration", s.slowDuration, baseSlowDuration+float64(level))
		approx("slow strength", s.slowStrength, min(0.80, baseSlowStrength+0.08*float64(level)))
		approx("boss slow strength", s.bossSlowStrength, min(0.50, baseBossSlowStrength+0.045*float64(level)))
		w.levels = [upgradeCount]int{}
		w.levels[upQte] = level
		approx("qte window", w.stats().qteWindow, dashDuration+dashTailInvuln+0.03*float64(level))
		w.levels = [upgradeCount]int{}
		w.levels[upLeech] = level
		if got := w.stats().killHeal; got != 3*level {
			t.Errorf("kill heal level %d = %d, want %d", level, got, 3*level)
		}
	}

	// Every numeric rune (IDs < upAfterimage) moves a derived combatStat; mechanic
	// runes act via rune_mech.go hooks and must provide a non-empty preview.
	for kind := range upgradeKind(upgradeCount) {
		w.levels = [upgradeCount]int{}
		w.levels[kind] = 1
		if kind < upAfterimage {
			if w.stats() == base {
				t.Errorf("numeric rune %d (%s) changed no derived stat", kind, upgradeDefs[kind].name)
			}
		} else if pv := w.upgradePreview(kind); pv == "" || w.stats() != base {
			t.Errorf("mechanic rune %d (%s) preview=%q statsChanged=%v", kind, upgradeDefs[kind].name, pv, w.stats() != base)
		}
	}
}

func TestFitRectAndUpgradeCards(t *testing.T) {
	cases := []struct {
		vw, vh float64
		want   boxRect
	}{
		{1280, 720, boxRect{0, 0, 1280, 720}},
		{1920, 1080, boxRect{0, 0, 1920, 1080}},
		{800, 1000, boxRect{0, 275, 800, 450}},
		{1920, 600, boxRect{426.6666667, 0, 1066.6666667, 600}},
		{0, 720, boxRect{0, 0, 1280, 720}},
	}
	for _, tc := range cases {
		got := fitRect(tc.vw, tc.vh)
		if math.Abs(got.x-tc.want.x) > 1e-5 || math.Abs(got.y-tc.want.y) > 1e-5 ||
			math.Abs(got.w-tc.want.w) > 1e-5 || math.Abs(got.h-tc.want.h) > 1e-5 {
			t.Errorf("fitRect(%v,%v) = %+v, want %+v", tc.vw, tc.vh, got, tc.want)
		}
		if tc.vw > 0 && tc.vh > 0 {
			if got.x < -1e-6 || got.y < -1e-6 || got.x+got.w > tc.vw+1e-6 || got.y+got.h > tc.vh+1e-6 {
				t.Errorf("fitRect(%v,%v) leaves the view: %+v", tc.vw, tc.vh, got)
			}
		}
	}
	cards := upgradeCardRects()
	for i, a := range cards {
		if a.x < 0 || a.y < 0 || a.x+a.w > canvasW || a.y+a.h > canvasH {
			t.Errorf("card %d is outside the logical canvas: %+v", i, a)
		}
		if !a.contains(a.x+a.w/2, a.y+a.h/2) || a.contains(a.x-1, a.y) {
			t.Errorf("card %d hit-testing is inconsistent", i)
		}
		for j := i + 1; j < len(cards); j++ {
			b := cards[j]
			if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
				t.Errorf("cards %d and %d overlap", i, j)
			}
		}
	}
}
