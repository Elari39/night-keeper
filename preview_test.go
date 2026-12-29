package main

import (
	"math"
	"slices"
	"strings"
	"testing"
)

func TestFXParticlesNeverPerturbGameplayOrDraftRNG(t *testing.T) {
	makePair := func(seed uint64) (*world, *world) {
		a := newBattleWorld(t, seed, weaponBlade, heroBailu)
		b := newBattleWorld(t, seed, weaponBlade, heroBailu)
		return a, b
	}
	a, b := makePair(4242)
	// Flood B with visual particles (including filling past the 440 particle
	// cap so addParticles returns early and consumes different amounts of RNG
	// than before), then run identical gameplay actions on both.
	b.addSparks(b.player.pos, vec{1, 0}, fxGold, 2000, 300, 3, 12)
	for i := 0; i < 50; i++ {
		b.addParticles(b.player.pos, fxViolet, 60, 200, 3)
	}
	if len(b.particles) != maxParticles {
		t.Fatalf("test setup should saturate particles: len=%d cap=%d", len(b.particles), maxParticles)
	}
	da := a.pickUpgrades()
	db := b.pickUpgrades()
	if !slices.Equal(da, db) {
		t.Fatalf("particle spam changed rune draft: %v vs %v", da, db)
	}
	// Wave spawn angle from gameplay rng must match.
	a.startWave(1)
	b.startWave(1)
	if math.Abs(a.spawnAngle-b.spawnAngle) > 1e-12 {
		t.Fatalf("particle spam changed spawnAngle: %v vs %v", a.spawnAngle, b.spawnAngle)
	}
	// Boss summon pool and ring offset must also match.
	bossA := enemyByID(a, a.addEnemy(kindBoss, vec{640, 240}))
	bossB := enemyByID(b, b.addEnemy(kindBoss, vec{640, 240}))
	bossA.phase, bossB.phase = 2, 2
	bossA.action, bossB.action = actChase, actChase
	bossA.ringCD, bossB.ringCD = 0, 0
	bossA.summonCD, bossB.summonCD = 999, 999
	bossA.fanCD, bossB.fanCD = 999, 999
	bossA.chargeCD, bossB.chargeCD = 999, 999
	a.stepBoss(bossA, stepTime)
	b.stepBoss(bossB, stepTime)
	if math.Abs(bossA.ringOffset-bossB.ringOffset) > 1e-12 {
		t.Fatalf("particle spam changed ringOffset: %v vs %v", bossA.ringOffset, bossB.ringOffset)
	}
}

func TestUpgradePreviewUsesDerivedStats(t *testing.T) {
	w := newWorld(555)
	w.loadout.hero = heroQingzhi // non-1.0 hero damage multiplier must show in real numbers
	w.levels[upEdge] = 1
	w.levels[upSlow] = 1
	pEdge := w.upgradePreview(upEdge)
	if !strings.Contains(pEdge, "1.40") {
		t.Fatalf("upEdge preview should reflect hero passive (1.12*1.25^2=1.75 at lv1->2? at lv1->2 cur=1.40): %s", pEdge)
	}
	// At Lv1 青栀 edge: cur = 1.12*1.25 = 1.40, next = 1.12*1.45 = 1.624 -> ×1.62.
	if pEdge != "主武伤害 ×1.40 → ×1.62" {
		t.Fatalf("unexpected upEdge preview: %q", pEdge)
	}
	// upSlow at Lv1 -> Lv2 reflects real duration/strength (5s/53% -> 6s/61%).
	pSlow := w.upgradePreview(upSlow)
	if !strings.Contains(pSlow, "53%") || !strings.Contains(pSlow, "61%") {
		t.Fatalf("upSlow preview does not show derived percentages: %q", pSlow)
	}
}

func TestDraftResumeBattleContextDoesNotAdvanceStage(t *testing.T) {
	w := newBattleWorld(t, 556, weaponBlade, heroBailu)
	w.addEnemy(kindMist, w.player.pos.add(vec{200, 0}))
	w.stage = 1
	w.wave = 1
	w.choices = []upgradeKind{upEdge}
	w.state = stateUpgrade
	w.draftCtx = draftResumeBattle
	beforeEnemy := len(w.enemies)
	beforeHP := w.player.hp

	w.ChooseUpgrade(0)
	if w.state != stateBattle || w.stage != 1 || w.wave != 1 || len(w.enemies) != beforeEnemy || len(w.choices) != 0 {
		t.Fatalf("in-wave draft advanced/cleared battle: state=%v stage=%d wave=%d enemies=%d choices=%v",
			w.state, w.stage, w.wave, len(w.enemies), w.choices)
	}
	if w.levels[upEdge] != 1 || w.draftCtx != draftContextNone || w.player.hp != beforeHP {
		t.Fatalf("rune application wrong in resume draft: levels=%v ctx=%v", w.levels, w.draftCtx)
	}

	// Normal post-stage draft still advances to next stage intro.
	w2 := newWorld(557)
	w2.EnterSetup()
	if !w2.StartRun() {
		t.Fatal("StartRun failed")
	}
	w2.BeginBattle()
	w2.finishStage()
	w2.ContinueStageClear()
	if w2.state != stateUpgrade || w2.draftCtx != draftAdvanceStage {
		t.Fatalf("ContinueStageClear should open advance draft: state=%v ctx=%v", w2.state, w2.draftCtx)
	}
	w2.ChooseUpgrade(0)
	if w2.state != stateIntro || w2.stage != 1 {
		t.Fatalf("advance draft did not advance stage: state=%v stage=%d", w2.state, w2.stage)
	}
}

func TestOrdinalAndStageScalingGeneralizeBeyondThree(t *testing.T) {
	for i, want := range []string{"第一阵", "第二阵", "第三阵", "第四阵", "第五阵"} {
		if got := waveLabel(waveDef{}, i); got != want {
			t.Errorf("waveLabel(%d) = %q, want %q", i, got, want)
		}
	}
	if waveLabel(waveDef{boss: true, groups: []spawnGroup{{kind: kindBoss}}}, 2) != "终阵 · 吞光魇" {
		t.Fatalf("boss waveLabel drifted")
	}
	// Stage index 3 beyond table must NOT fall back to 100% HP (harder than index 2).
	hp2, _ := stageScaling(2)
	hp3, dmg3 := stageScaling(3)
	if hp3 <= hp2 || dmg3 < 120 {
		t.Fatalf("stageScaling(3) fell back or weakened: hp=%d dmg=%d", hp3, dmg3)
	}
}
