package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAscensionTableModifiersAndProtectiveFloors(t *testing.T) {
	if ascensionModsFor(0) != (ascensionMods{}) {
		t.Fatalf("A0 ascensionMods must be all-zero neutral: %+v", ascensionModsFor(0))
	}
	if ascensionModsFor(-3) != ascensionModsFor(0) || ascensionModsFor(99) != ascensionModsFor(5) {
		t.Fatal("ascensionModsFor must clamp out-of-range input to 0..5")
	}
	for a := 1; a <= maxAscensionLevel; a++ {
		prev, cur := ascensionModsFor(a-1), ascensionModsFor(a)
		if cur.enemyHPAdd < prev.enemyHPAdd || cur.shotSpeedAdd < prev.shotSpeedAdd || cur.shardMul < prev.shardMul {
			t.Fatalf("Ascension difficulty/shards should be non-decreasing at A%d: %+v -> %+v", a, prev, cur)
		}
		if cur.shardMul <= 1.0 {
			t.Fatalf("A%d shard multiplier should reward higher difficulty: %v", a, cur.shardMul)
		}
	}

	// QTE window floor 0.18s under any reduction, and灵犀 rune applies on top before floor.
	lv0 := [upgradeCount]int{}
	sFloor := computeStatsWithMeta(heroXingli, lv0, metaBonuses{qteWindowSub: 10})
	if math.Abs(sFloor.qteWindow-minQteWindow) > 1e-9 {
		t.Fatalf("qteWindow floor = %v, want %v", sFloor.qteWindow, minQteWindow)
	}
	lvQte := [upgradeCount]int{}
	lvQte[upQte] = 3
	sQte := computeStatsWithMeta(heroXingli, lvQte, metaBonuses{qteWindowSub: 0.03})
	wantQte := dashDuration + dashTailInvuln + 0.09 - 0.03
	if math.Abs(sQte.qteWindow-wantQte) > 1e-9 {
		t.Fatalf("upQte + qteWindowSub = %v, want %v", sQte.qteWindow, wantQte)
	}
	if got := computeStatsWithMeta(heroQingzhi, lvQte, metaBonuses{}); got != computeStatsFor(heroQingzhi, lvQte) {
		t.Fatal("zero metaBonuses must remain bit-identical to computeStatsFor")
	}

	// Boss windup floor enforcement helper.
	w := newWorld(11)
	w.runMods = buildRunModifiers(runModeAscension, 5, 0, 0)
	if got := w.bossWindupDuration(bossFanWindup, 0.40); got < 0.40 || math.Abs(got-0.48*0.9) > 1e-9 {
		t.Fatalf("A5 boss fan windup = %v, want 0.432", got)
	}
	if got := w.bossWindupDuration(0.2, 0.45); got != 0.45 {
		t.Fatalf("floor must prevent instant windup: got %v want 0.45", got)
	}

	// Live Gloommaw A5 windups never instant and expose windupDur.
	wA5 := newBattleWorld(t, 12, weaponBlade, heroXingli)
	wA5.runMode, wA5.ascension = runModeAscension, 5
	wA5.runMods = buildRunModifiers(wA5.runMode, wA5.ascension, 0, 0)
	wA5.runMods.applyToMeta(&wA5.metaBonuses)
	bossID := wA5.addEnemy(kindBoss, wA5.player.pos.add(vec{-200, 0}))
	boss := mustEnemy(t, wA5, bossID)
	boss.chargeCD, boss.fanCD, boss.ringCD, boss.summonCD = 0, 999, 999, 999
	wA5.stepBoss(boss, stepTime)
	if boss.action != actTelegraph || boss.actionTimer < 0.70 || boss.windupDur != boss.actionTimer {
		t.Fatalf("A5 charge windup = %v timer=%v windupDur=%v, want >=0.70", boss.action, boss.actionTimer, boss.windupDur)
	}

	// resetRun folds qteWindowSub and RetryStage preserves run modifier snapshot.
	wA5.ascension, wA5.runMode = 3, runModeAscension
	wA5.loadout.skills = []upgradeKind{upEdge, upEnergy, upDash, upHealth}
	wA5.ReturnToSetup()
	if !wA5.StartRun() {
		t.Fatal("StartRun failed for A3 run")
	}
	wantBaseQte := dashDuration + dashTailInvuln - 0.02 // A3 qteWindowSub = 0.02
	if math.Abs(wA5.stats().qteWindow-wantBaseQte) > 1e-9 {
		t.Fatalf("A3 run qteWindow = %v, want %v", wA5.stats().qteWindow, wantBaseQte)
	}
	// Mutating ascension mid-run must NOT affect stats until next resetRun, and RetryStage keeps snapshot.
	wA5.ascension = 0
	wA5.RetryStage() // state is Intro so RetryStage no-op; force battle defeat-like retry check below
	wA5.state = stateBattle
	wA5.paused = false
	wA5.RetryStage()
	if math.Abs(wA5.stats().qteWindow-wantBaseQte) > 1e-9 {
		t.Fatalf("RetryStage changed run stats snapshot: qteWindow=%v", wA5.stats().qteWindow)
	}
}

func TestAffixEffectsAndSeedCodeHelpers(t *testing.T) {
	// Positive and negative affixes apply cleanly and net energy factor stays bounded.
	m := buildRunModifiers(runModeDaily, 5, 0, 2) // 聚灵 (+20% energy) + 灯涩 (-20% energy)
	if m.qteWindowSub != 0 || m.enemyHPAdd != 0 {
		t.Fatalf("seed challenges must force A0 base difficulty, got %+v", m)
	}
	mb := metaBonuses{}
	m.applyToMeta(&mb)
	s := computeStatsWithMeta(heroXingli, [upgradeCount]int{}, mb)
	baseEnergy := computeStatsFor(heroXingli, [upgradeCount]int{}).energyMul // Xingli passive is 1.1
	if math.Abs(s.energyMul-baseEnergy) > 1e-9 {
		t.Fatalf("聚灵 +20%% and 灯涩 -20%% net energyMul = %v, want base %v", s.energyMul, baseEnergy)
	}
	// 厚灯 +30 HP + extra heal; 无援 blocks free reroll; 弹疾 boosts bullet speed.
	m2 := buildRunModifiers(runModeCustom, 0, 3, 1)
	if math.Abs(m2.stageClearHealAdd-0.10) > 1e-9 || m2.enemyShotSpeedAdd != 0.15 {
		t.Fatalf("厚灯/弹疾 runModifiers wrong: %+v", m2)
	}
	mNoReroll := buildRunModifiers(runModeCustom, 0, 2, 3)
	if !mNoReroll.noFreeReroll {
		t.Fatal("无援 must set noFreeReroll")
	}
	w := newBattleWorld(t, 77, weaponBlade, heroXingli)
	w.runMode, w.ascension, w.affixPos, w.affixNeg = runModeCustom, 0, 3, 3
	w.ReturnToSetup()
	if !w.StartRun() {
		t.Fatal("StartRun failed for 无援 challenge world")
	}
	w.state = stateStageClear
	w.ContinueStageClear()
	if w.freeRerolls != 0 {
		t.Fatalf("无援 challenge should grant 0 free rerolls, got %d", w.freeRerolls)
	}
	w2 := newBattleWorld(t, 78, weaponBlade, heroXingli)
	w2.runMode, w2.ascension, w2.affixPos, w2.affixNeg = runModeCustom, 0, 3, 3
	w2.ReturnToSetup()
	if !w2.StartRun() {
		t.Fatal("StartRun failed for 厚灯 challenge world")
	}
	wantHPNoAffix := computeStatsFor(w2.loadout.hero, w2.levels).maxHP
	if w2.player.maxHP != wantHPNoAffix+30 {
		t.Fatalf("厚灯 expected +30 flat maxHP above base %d, got %d", wantHPNoAffix, w2.player.maxHP)
	}
	// 弹疾 bullet speed scaling in addProjectile (explicitly build 弹疾 negIdx=1 snapshot).
	w.runMods = buildRunModifiers(runModeCustom, 0, 3, 1)
	w.addProjectile(w.player.pos, vec{200, 0}, 10, 10, 3)
	prLast := w.projectiles[len(w.projectiles)-1]
	if math.Abs(prLast.vel.x-200*1.15) > 1e-9 {
		t.Fatalf("弹疾 bullet speed = %v, want %v", prLast.vel.x, 200*1.15)
	}

	// normalizeSeedInput + seedFromCode normalization.
	if got := normalizeSeedInput("ab-c!12xyz7890123456789"); got != "ABC12XYZ78901234" {
		t.Fatalf("normalizeSeedInput = %q, want ABC12XYZ78901234", got)
	}
	if seedFromCode("abc") != seedFromCode("ABC") || seedFromCode("A B C") != seedFromCode("ABC") {
		t.Fatal("seedFromCode must be case-insensitive and strip separators")
	}
	if seedFromCode("AAAA") == seedFromCode("AAAB") {
		t.Fatal("distinct codes should produce distinct FNV-1a seeds")
	}
}

// Isolate the challenge bonus from ordinary victory and achievement rewards.
func (s *profileStore) recordChallengeOutcome(mode, ascension int, victory bool, clearSeconds float64, dateStr string) (bonus, unlock int) {
	s.mutate(func(p *profile) {
		bonus, unlock = p.Meta.applyChallengeOutcome(runRecord{Mode: mode, Ascension: ascension, Victory: victory, ClearSeconds: clearSeconds}, dateStr)
	})
	return bonus, unlock
}

func TestDailySeedDeterminismAffixPoolAndFirstWinDedup(t *testing.T) {
	code1, seed1 := dailySeedCode("2026-05-01")
	if len(code1) != 8 {
		t.Fatalf("daily code must be 8 chars, got %q", code1)
	}
	for _, ch := range code1 {
		if !stringsContainsRune(crockfordAlphabet, ch) {
			t.Fatalf("daily code char %q outside Crockford alphabet", ch)
		}
	}
	for i := 0; i < 100; i++ {
		c, s := dailySeedCode("2026-05-01")
		if c != code1 || s != seed1 {
			t.Fatal("dailySeedCode not deterministic for same date string")
		}
	}
	// Pure date-string dependence (never mutate process-global time.Local in tests:
	// background audio goroutines call time.Now() which reads time.Local -> data race).
	cSameB, sSameB := dailySeedCode("2026-05-01")
	if cSameB != code1 || sSameB != seed1 {
		t.Fatal("dailySeedCode must be a pure function of the date string only")
	}
	cOtherTZ, sOtherTZ := dailySeedCode("2026-05-02")
	if cOtherTZ == code1 || sOtherTZ == seed1 {
		t.Fatal("different local date string must yield a different daily seed")
	}
	// nightGame.localDateStr uses explicit override hook in tests and YYYY-MM-DD shape in production.
	gDate := &nightGame{dailyDateOverride: "2026-05-01"}
	if gDate.localDateStr() != "2026-05-01" {
		t.Fatal("localDateStr must respect explicit date override")
	}
	gRealDate := &nightGame{}
	if got := gRealDate.localDateStr(); len(got) != 10 || got[4] != '-' || got[7] != '-' {
		t.Fatalf("localDateStr default shape = %q, want YYYY-MM-DD", got)
	}

	// 60 distinct dates -> distinct 8-char codes; affix indices always in 0..3 and cover pool.
	seenCodes := map[string]bool{}
	posSeen, negSeen := [4]bool{}, [4]bool{}
	for day := 0; day < 60; day++ {
		dateStr := fmt.Sprintf("2026-06-%02d", day+1)
		if day >= 30 {
			dateStr = fmt.Sprintf("2026-07-%02d", day-29)
		}
		c, s := dailySeedCode(dateStr)
		seenCodes[c] = true
		p, n := pickDailyAffixes(s)
		if p < 0 || p >= 4 || n < 0 || n >= 4 {
			t.Fatalf("affix indices out of range: pos=%d neg=%d", p, n)
		}
		posSeen[p], negSeen[n] = true, true
	}
	if len(seenCodes) != 60 {
		t.Fatalf("60 dates produced %d distinct codes, want 60", len(seenCodes))
	}
	for i := 0; i < 4; i++ {
		if !posSeen[i] || !negSeen[i] {
			t.Fatalf("affix pool index %d never drawn in 60 days: pos=%v neg=%v", i, posSeen, negSeen)
		}
	}
	// pickDailyAffixes must never perturb world RNG streams.
	wa, wb := newWorld(4242), newWorld(4242)
	for i := 0; i < 10; i++ {
		_, _ = pickDailyAffixes(uint64(i + 7))
	}
	for i := 0; i < 5; i++ {
		if wa.rng.Uint64() != wb.rng.Uint64() {
			t.Fatal("pickDailyAffixes perturbed game RNG stream")
		}
	}

	// Daily first-win shard bonus dedup by date string, atomic mutateIf, persisted.
	s := newProfileStore(filepath.Join(t.TempDir(), "daily.json"))
	sh0 := s.metaSnapshot().Shards
	b1, u1 := s.recordChallengeOutcome(runModeDaily, 0, true, 180, "2026-05-01")
	if b1 != dailyFirstWinShardBonus || u1 != 0 {
		t.Fatalf("first daily win bonus = (%d,%d), want (%d,0)", b1, u1, dailyFirstWinShardBonus)
	}
	sh1 := s.metaSnapshot().Shards
	if sh1 != sh0+dailyFirstWinShardBonus {
		t.Fatalf("shard total after first daily bonus = %d, want %d", sh1, sh0+dailyFirstWinShardBonus)
	}
	b2, _ := s.recordChallengeOutcome(runModeDaily, 0, true, 170, "2026-05-01")
	if b2 != 0 || s.metaSnapshot().Shards != sh1 {
		t.Fatalf("same-day second daily win must not grant bonus again: bonus=%d shards=%d", b2, s.metaSnapshot().Shards)
	}
	// Non-victory never claims daily date.
	bLoss, _ := s.recordChallengeOutcome(runModeDaily, 0, false, 0, "2026-05-02")
	if bLoss != 0 || s.metaSnapshot().DailyFirstWinDate != "2026-05-01" {
		t.Fatal("loss should never claim DailyFirstWinDate")
	}
	bNext, _ := s.recordChallengeOutcome(runModeDaily, 0, true, 175, "2026-05-02")
	if bNext != dailyFirstWinShardBonus || s.metaSnapshot().DailyFirstWinDate != "2026-05-02" {
		t.Fatalf("next day daily first win should grant bonus: got %d date=%s", bNext, s.metaSnapshot().DailyFirstWinDate)
	}
	// Custom mode never claims daily bonus or date.
	bCust, _ := s.recordChallengeOutcome(runModeCustom, 0, true, 90, "2026-05-03")
	if bCust != 0 || s.metaSnapshot().DailyFirstWinDate != "2026-05-02" {
		t.Fatal("custom challenge must not grant daily first-win bonus")
	}
	re := newProfileStore(s.path)
	if re.metaSnapshot().DailyFirstWinDate != "2026-05-02" {
		t.Fatal("DailyFirstWinDate did not persist to disk")
	}
}

func stringsContainsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}

func TestCustomSeedDeterministicReplayExactAcrossTwoWorlds(t *testing.T) {
	code := "REPLAY42"
	seed := seedFromCode(code)
	p, n := pickDailyAffixes(seed)

	build := func() *world {
		w := newWorld(seed)
		w.EnterSetup()
		w.loadout.hero = heroQingzhi
		w.loadout.weapon = weaponBow
		w.loadout.skills = []upgradeKind{upEdge, upEnergy, upDash, upCrit}
		w.runMode, w.ascension = runModeCustom, 0
		w.seedLabel = code
		w.affixPos, w.affixNeg = p, n
		if !w.StartRun() {
			t.Fatal("StartRun rejected valid custom loadout")
		}
		w.BeginBattle()
		return w
	}
	w1, w2 := build(), build()
	r := rand.New(rand.NewPCG(0x1234, 0x5678))
	inputs := make([]stepInput, 900)
	for i := range inputs {
		ang := r.Float64() * 2 * math.Pi
		in := stepInput{move: vec{math.Cos(ang), math.Sin(ang)}, attackHeld: r.Float64() < 0.85}
		if r.Float64() < 0.03 {
			in.dashPressed = true
		}
		if r.Float64() < 0.02 {
			in.burstPressed = true
		}
		inputs[i] = in
	}

	for i := 0; i < len(inputs); i++ {
		// Identical transition handling on both worlds.
		for _, w := range []*world{w1, w2} {
			switch w.state {
			case stateBattle:
				if w.paused {
					w.paused = false
				}
			case stateStageClear:
				w.ContinueStageClear()
			case stateUpgrade:
				if len(w.choices) > 0 {
					w.ChooseUpgrade(0)
				}
			case stateIntro:
				w.BeginBattle()
			}
		}
		if w1.state == stateBattle {
			w1.Step(inputs[i])
			w2.Step(inputs[i])
		}
		if w1.state != w2.state || w1.stage != w2.stage || w1.wave != w2.wave {
			t.Fatalf("frame %d state diverged: (%v,%d,%d) vs (%v,%d,%d)", i, w1.state, w1.stage, w1.wave, w2.state, w2.stage, w2.wave)
		}
		if w1.player.pos != w2.player.pos || w1.player.hp != w2.player.hp || w1.player.energy != w2.player.energy ||
			w1.kills != w2.kills || w1.runQtes != w2.runQtes || w1.levels != w2.levels ||
			len(w1.enemies) != len(w2.enemies) || len(w1.projectiles) != len(w2.projectiles) {
			t.Fatalf("frame %d state mismatch:\n p1=%+v p2=%+v\n kills %d/%d qtes %d/%d enemies %d/%d projs %d/%d",
				i, w1.player.pos, w2.player.pos, w1.kills, w2.kills, w1.runQtes, w2.runQtes, len(w1.enemies), len(w2.enemies), len(w1.projectiles), len(w2.projectiles))
		}
		for j := range w1.enemies {
			if w1.enemies[j].pos != w2.enemies[j].pos || w1.enemies[j].hp != w2.enemies[j].hp {
				t.Fatalf("frame %d enemy %d diverged", i, j)
			}
		}
		for j := range w1.projectiles {
			if w1.projectiles[j].pos != w2.projectiles[j].pos || w1.projectiles[j].vel != w2.projectiles[j].vel {
				t.Fatalf("frame %d projectile %d diverged", i, j)
			}
		}
	}
	if w1.kills == 0 && w1.player.pos == playerSpawn {
		t.Fatal("replay test was vacuous (no action happened)")
	}
}

func TestNormalSeedsAdvanceOnlyOnSuccessfulOrdinaryStarts(t *testing.T) {
	// Two identical sessions, one with interleaved challenges and retries.
	const seed = 3721
	control := newNightGame(nil, false, seed)
	g := newNightGame(nil, false, seed)
	g.dailyDateOverride = "2026-05-01"
	start := func(game *nightGame, mode, tier int) uint64 {
		t.Helper()
		game.w.ReturnToSetup()
		game.setupMode, game.selectedAscension = mode, tier
		if !game.startRunFromSetup() {
			t.Fatal("start rejected")
		}
		return game.w.seed
	}
	if g.startRunFromSetup() || g.nextNormalSeed != seed {
		t.Fatal("starting outside setup advanced the normal sequence")
	}
	g.w.EnterSetup()
	g.w.loadout.skills = nil
	if g.startRunFromSetup() || g.nextNormalSeed != seed {
		t.Fatal("invalid loadout advanced the normal sequence")
	}
	g.w.loadout = defaultLoadout()
	var seen []uint64
	for i, tier := range []int{0, 0, 2, 2, 0} {
		got := start(g, runModeNormal, tier)
		want := start(control, runModeNormal, tier)
		if got != want || (i == 0 && got != seed) || slices.Contains(seen, got) || g.runDailyDate != "" {
			t.Fatalf("run %d tier %d seed %d, want %d distinct from %v", i, tier, got, want, seen)
		}
		seen = append(seen, got)
		g.w.BeginBattle()
		firstAngle := g.w.spawnAngle
		g.w.TogglePause()
		g.retryStage()
		if g.w.seed != got || g.w.spawnAngle == firstAngle {
			t.Fatal("retry replaced the seed or replayed the first random draw")
		}
		daily := start(g, runModeDaily, 0)
		g.customSeedInput = g.w.seedLabel
		if custom := start(g, runModeCustom, 0); daily != custom || g.runDailyDate != "" {
			t.Fatal("custom daily code changed seed or retained daily rewards")
		}
	}
}

func TestDailyRewardFollowsSeedDateAcrossMidnight(t *testing.T) {
	h := newHarness(t, 19, 1280, 720)
	s, path := attachTestProfile(t, h)
	g, w := h.g, h.g.w
	g.setupMode = runModeDaily
	const startDate, nextDate = "2026-12-31", "2027-01-01"
	g.dailyDateOverride = startDate
	h.startWithSpace()
	code, _ := dailySeedCode(startDate)
	g.dailyDateOverride = nextDate
	h.key(ui.KeyEscape)
	h.key(ui.KeyR)
	if w.seedLabel != code || g.runDailyDate != startDate {
		t.Fatalf("retry changed challenge: %q %q", w.seedLabel, g.runDailyDate)
	}
	finishSimulatedRun(g, 600)
	m := newProfileStore(path).metaSnapshot()
	if m.DailyFirstWinDate != startDate || m.RecentRuns[0].SeedText != code ||
		m.Shards != victoryShardBonus+dailyFirstWinShardBonus+achievementShardBonus {
		t.Fatalf("wrong first victory date or rewards: %+v", m)
	}
	for _, bonus := range []int{dailyFirstWinShardBonus, 0} {
		h.key(ui.KeyEnter) // Victory -> Setup
		h.key(ui.KeyEnter) // Setup -> Intro
		before := s.metaSnapshot().Shards
		finishSimulatedRun(g, 600)
		m = s.metaSnapshot()
		if m.DailyFirstWinDate != nextDate || m.Shards-before != victoryShardBonus+bonus {
			t.Fatalf("next date = %q, gain = %d, want bonus %d", m.DailyFirstWinDate, m.Shards-before, bonus)
		}
	}
}

func TestAscensionUnlockProgressionAndBestTimeIsolationThroughGameFlow(t *testing.T) {
	h := newHarness(t, 88, 1280, 720)
	store, _ := attachTestProfile(t, h)
	g := h.g
	w := g.w

	// Enter Setup.
	h.key(ui.KeySpace)
	if w.state != stateSetup {
		t.Fatalf("expected Setup, got %v", w.state)
	}
	// Fresh profile only has A0 unlocked; locked A2 selection via modal API is rejected.
	g.selectChallengeAscension(2)
	if g.selectedAscension != 0 {
		t.Fatalf("locked A2 must not be selectable, got selectedAscension=%d", g.selectedAscension)
	}

	// Simulate A0 normal victory via real onRunEnded with stage summaries (total 140s).
	finishSimulatedRun(g, 140)
	m := store.metaSnapshot()
	if m.AscensionUnlocked != 1 {
		t.Fatalf("beating A0 should unlock A1, unlocked=%d", m.AscensionUnlocked)
	}
	if m.AscensionBestTime[0] != 140 || m.AscensionWins[0] != 1 {
		t.Fatalf("A0 best/wins = %v/%d, want 140/1", m.AscensionBestTime[0], m.AscensionWins[0])
	}
	st0 := store.statsSnapshot()
	if st0.BestTime != 140 {
		t.Fatalf("A0 victory BestTime = %v, want 140", st0.BestTime)
	}

	// Return to Setup, select A1 and beat it (slower 155s) -> unlocks A2, BestTime stays 140.
	w.ReturnToSetup()
	g.selectedAscension = 1
	g.setupMode = runModeNormal
	if !g.startRunFromSetup() {
		t.Fatal("startRunFromSetup failed for unlocked A1")
	}
	g.recordRunTransitions(stateSetup)
	if w.runMode != runModeAscension || w.ascension != 1 || w.runMods.shardMul != 1.15 {
		t.Fatalf("A1 run config wrong: mode=%d asc=%d shardMul=%v", w.runMode, w.ascension, w.runMods.shardMul)
	}
	if store.metaSnapshot().LastAscension != 1 {
		t.Fatal("LastAscension should persist selected tier 1")
	}
	finishSimulatedRun(g, 155)
	m = store.metaSnapshot()
	if m.AscensionUnlocked != 2 || m.AscensionBestTime[1] != 155 || m.AscensionBestTime[0] != 140 {
		t.Fatalf("after A1 win: unlocked=%d best=[%v %v]", m.AscensionUnlocked, m.AscensionBestTime[0], m.AscensionBestTime[1])
	}
	if store.statsSnapshot().BestTime != 140 {
		t.Fatalf("Ascension A1 victory polluted normal BestTime: got %v want 140", store.statsSnapshot().BestTime)
	}

	// Stage clear shard multiplier on A2: round(2 * 1.3) = 3 shards instead of 2.
	w.ReturnToSetup()
	g.selectedAscension = 2
	if !g.startRunFromSetup() {
		t.Fatal("startRunFromSetup failed for unlocked A2")
	}
	g.recordRunTransitions(stateSetup)
	// Drive real state transitions via quietBattle + clearViaTransition on harness.
	w.BeginBattle()
	g.beginBattle()
	h.quietBattle()
	// Pre-light 清风两袖 so this flawless clear does not mix its one-time +2 badge
	// shard bonus into the stage-clear shard multiplier assertion below.
	store.mutate(func(p *profile) {
		for _, def := range achievementDefs {
			if def.Name == "清风两袖" && !slices.Contains(p.Meta.LitAchievements, def.ID) {
				p.Meta.LitAchievements = append(p.Meta.LitAchievements, def.ID)
			}
		}
	})
	shBefore := store.metaSnapshot().Shards
	clearViaTransition(h)
	shAfter := store.metaSnapshot().Shards
	if wantGain := scaledShardAmount(stageClearShardReward, 1.3); shAfter-shBefore != wantGain {
		t.Fatalf("A2 stage clear shard gain = %d, want %d (base %d x1.3)", shAfter-shBefore, wantGain, stageClearShardReward)
	}

	// Daily run through startRunFromSetup with overridden date -> full win flow grants victory + daily first win + records runModeDaily.
	w.ReturnToSetup()
	g.dailyDateOverride = "2026-08-08"
	g.setupMode = runModeDaily
	if !g.startRunFromSetup() {
		t.Fatal("daily startRunFromSetup failed")
	}
	g.recordRunTransitions(stateSetup)
	code, seed := dailySeedCode("2026-08-08")
	if w.runMode != runModeDaily || w.ascension != 0 || w.seedLabel != code || w.seed != seed {
		t.Fatalf("daily run world fields wrong: mode=%d asc=%d label=%q seed=%d", w.runMode, w.ascension, w.seedLabel, w.seed)
	}
	ap, an := pickDailyAffixes(seed)
	if w.affixPos != ap || w.affixNeg != an {
		t.Fatalf("daily affixes not applied to world: %d,%d want %d,%d", w.affixPos, w.affixNeg, ap, an)
	}
	shPreDaily := store.metaSnapshot().Shards
	finishSimulatedRun(g, 170)
	m = store.metaSnapshot()
	if m.DailyFirstWinDate != "2026-08-08" {
		t.Fatalf("DailyFirstWinDate not set after daily victory: %q", m.DailyFirstWinDate)
	}
	// Victory shards (base 4 at A0 mul=1) + daily bonus 6 (+ possible first-victory badge +2 if first win — first win already happened above, so just check >= 10).
	if m.Shards < shPreDaily+10 {
		t.Fatalf("daily first win did not grant bonus shards: before=%d after=%d", shPreDaily, m.Shards)
	}
	// Mastery best time must NOT be polluted by daily 170s (A0 best was 140 already, check Mastery BestClearSeconds stays 140).
	mas := store.metaSnapshot().Mastery
	anyBest := false
	for _, e := range mas {
		if e.BestClearSeconds != 0 {
			anyBest = true
			if e.BestClearSeconds != 140 {
				t.Fatalf("daily challenge polluted mastery BestClearSeconds: %v", e.BestClearSeconds)
			}
		}
	}
	if !anyBest {
		t.Fatal("expected normal A0 mastery BestClearSeconds recorded")
	}
	// Recent runs record carries mode/seedLabel/defeats and latest is daily victory.
	if len(m.RecentRuns) == 0 || m.RecentRuns[0].Mode != runModeDaily || m.RecentRuns[0].SeedText != code || !m.RecentRuns[0].Victory {
		t.Fatalf("recent run summary missing daily mode/seed: %+v", m.RecentRuns[0])
	}
}

func finishSimulatedRun(g *nightGame, clearSec float64) {
	w := g.w
	// Build 4 stage summaries summing to clearSec and transition into stateVictory via ContinueStageClear path.
	w.stageSummaries = nil
	for s := 0; s < len(stageDefs); s++ {
		w.stageSummaries = append(w.stageSummaries, stageSummary{stage: s, time: clearSec / float64(len(stageDefs)), kills: 5, qtes: 1, hits: 0})
	}
	w.stage = len(stageDefs) - 1
	w.kills = 20
	w.runTime = clearSec
	w.state = stateVictory
	g.onRunEnded(true)
}

func TestChallengeModalUIKeysClicksSeedEditAndSetupLayout(t *testing.T) {
	// Layout budget assertions (no overlapping rects).
	btn := setupChallengeBtnRect()
	for i := range heroTabRects() {
		r := heroTabRects()[i]
		if overlapBoxes(btn, boxRect{x: float64(r.X), y: float64(r.Y), w: float64(r.W), h: float64(r.H)}) {
			t.Fatalf("setup challenge button overlaps hero tab %d", i)
		}
	}
	if overlapBoxes(btn, setupTalentsBtnRect()) {
		t.Fatal("setup challenge button overlaps talents button")
	}
	pan := challengePanelRect()
	for a := 0; a <= maxAscensionLevel; a++ {
		r := ascensionRowRect(a)
		if r.x < pan.x || r.x+r.w > pan.x+pan.w {
			t.Fatalf("ascension row %d outside panel horizontally", a)
		}
		if a < maxAscensionLevel && overlapBoxes(r, ascensionRowRect(a+1)) {
			t.Fatalf("ascension rows %d and %d overlap", a, a+1)
		}
		if overlapBoxes(r, ascensionDetailRect()) {
			t.Fatalf("ascension row %d overlaps detail box", a)
		}
	}
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 3; j++ {
			if overlapBoxes(challengeModeCardRect(i), challengeModeCardRect(j)) {
				t.Fatalf("mode cards %d and %d overlap", i, j)
			}
		}
		if overlapBoxes(challengeModeCardRect(i), seedInputBoxRect()) {
			t.Fatalf("mode card %d overlaps seed input", i)
		}
	}
	if overlapBoxes(seedInputBoxRect(), seedRandomBtnRect()) || overlapBoxes(seedRandomBtnRect(), seedTodayBtnRect()) ||
		overlapBoxes(seedTodayBtnRect(), seedClearBtnRect()) || overlapBoxes(seedClearBtnRect(), challengeStartRect()) {
		t.Fatal("seed tool / action buttons overlap")
	}
	if overlapBoxes(challengeApplyRect(), challengeStartRect()) {
		t.Fatal("apply and start buttons overlap")
	}
	if overlapBoxes(challengeModeCardRect(0), ascensionDetailRect()) {
		t.Fatal("columns overlap")
	}

	// Interactive harness test.
	h := newHarness(t, 99, 1280, 720)
	store, _ := attachTestProfile(t, h)
	g := h.g
	w := g.w
	h.key(ui.KeySpace) // Title -> Setup
	if w.state != stateSetup {
		t.Fatalf("expected Setup, got %v", w.state)
	}

	// Click Setup entry button -> opens challenge modal, stays in Setup.
	br := setupChallengeBtnRect()
	mx, my := h.viewPoint(br.x+br.w/2, br.y+br.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	if !g.challengeOpen || w.state != stateSetup {
		t.Fatalf("clicking challenge entry failed: open=%v state=%v", g.challengeOpen, w.state)
	}

	// Locked tier via key 3 rejected.
	h.key(ui.Key3)
	if g.selectedAscension != 0 {
		t.Fatalf("locked tier 2 selected via key: %d", g.selectedAscension)
	}
	// Open talents via B while challengeOpen: must NOT open talents or close challenge unexpectedly.
	h.key(ui.KeyB)
	if g.talentsOpen {
		t.Fatal("B opened talents over challenge modal")
	}
	// Rune grid G blocked.
	h.key(ui.KeyG)
	if g.runeGridOpen {
		t.Fatal("G opened rune grid over challenge modal")
	}
	// Hero switch A blocked.
	heroBefore := w.loadout.hero
	h.key(ui.KeyA)
	if w.loadout.hero != heroBefore {
		t.Fatal("A leaked through challenge modal and changed hero")
	}

	// Enter seed edit via C, type AB1M (M must type into seed, NOT mute).
	h.key(ui.KeyC)
	if !g.seedEditing || g.setupMode != runModeCustom {
		t.Fatalf("C did not enter seed edit: editing=%v mode=%d", g.seedEditing, g.setupMode)
	}
	mutedBefore := g.muted
	h.key(ui.KeyA)
	h.key(ui.KeyB)
	h.key(ui.Key1)
	h.key(ui.KeyM)
	if g.customSeedInput != "AB1M" || g.muted != mutedBefore {
		t.Fatalf("seed typing/mute guard failed: input=%q muted=%v (was %v)", g.customSeedInput, g.muted, mutedBefore)
	}
	// Backspace deletes last char.
	h.key(ui.KeyBackspace)
	if g.customSeedInput != "AB1" {
		t.Fatalf("Backspace failed: %q", g.customSeedInput)
	}
	// Esc cancels edit and restores backup, keeps modal open.
	h.key(ui.KeyEscape)
	if g.seedEditing || g.customSeedInput != "" || !g.challengeOpen {
		t.Fatalf("Esc cancel edit wrong: editing=%v input=%q open=%v", g.seedEditing, g.customSeedInput, g.challengeOpen)
	}

	// Commit custom seed via C + keys + Enter.
	h.key(ui.KeyC)
	h.key(ui.KeyS)
	h.key(ui.Key7)
	h.key(ui.KeyEnter)
	if g.seedEditing || g.customSeedInput != "S7" || g.setupMode != runModeCustom || !g.challengeOpen {
		t.Fatalf("Enter commit seed wrong: editing=%v input=%q mode=%d open=%v", g.seedEditing, g.customSeedInput, g.setupMode, g.challengeOpen)
	}
	// D selects Daily mode.
	h.key(ui.KeyD)
	if g.setupMode != runModeDaily {
		t.Fatalf("D did not switch to daily mode: %d", g.setupMode)
	}
	// 1 switches back to Normal A0.
	h.key(ui.Key1)
	if g.setupMode != runModeNormal || g.selectedAscension != 0 {
		t.Fatalf("1 did not switch to Normal A0: mode=%d asc=%d", g.setupMode, g.selectedAscension)
	}

	// Unlock up to A3 in store and select A2 via key 3, then click 提灯出发.
	store.mutate(func(p *profile) { p.Meta.AscensionUnlocked = 3 })
	h.key(ui.Key3)
	if g.selectedAscension != 2 || g.setupMode != runModeNormal {
		t.Fatalf("key 3 after unlock A3 failed: sel=%d mode=%d", g.selectedAscension, g.setupMode)
	}
	sr := challengeStartRect()
	mx, my = h.viewPoint(sr.x+sr.w/2, sr.y+sr.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	if g.challengeOpen || w.state != stateIntro || w.runMode != runModeAscension || w.ascension != 2 {
		t.Fatalf("modal start button failed: open=%v state=%v mode=%d asc=%d", g.challengeOpen, w.state, w.runMode, w.ascension)
	}

	// Custom seed mode mutual exclusion with Ascension: start custom then verify A0 difficulty.
	nextSeed := g.nextNormalSeed
	w.ReturnToSetup()
	g.selectedAscension = 5 // high leftover tier
	g.setupMode = runModeCustom
	g.customSeedInput = "my-seed-9"
	if !g.startRunFromSetup() {
		t.Fatal("custom startRunFromSetup failed")
	}
	if w.runMode != runModeCustom || w.ascension != 0 || w.seedLabel != "MYSEED9" {
		t.Fatalf("custom run must normalize to A0 and normalized seed code: mode=%d asc=%d label=%q", w.runMode, w.ascension, w.seedLabel)
	}
	if w.runMods.enemyHPAdd != 0 {
		t.Fatalf("custom run must not apply Ascension HP bonus: %+v", w.runMods)
	}
	// A custom run must leave the next ordinary seed untouched.
	w.ReturnToSetup()
	g.setupMode = runModeNormal
	g.selectedAscension = 0
	if !g.startRunFromSetup() {
		t.Fatal("normal restart after custom failed")
	}
	if w.seed != nextSeed || w.seedLabel != "" || w.runMode != runModeNormal || w.ascension != 0 {
		t.Fatalf("normal run after custom: seed=%d want=%d label=%q mode=%d", w.seed, nextSeed, w.seedLabel, w.runMode)
	}
}

// runChallengeFightBot drives all modes through the same route and draft loop.
func runChallengeFightBot(seed uint64, mode, ascension, posIdx, negIdx int, b *fightBot) botResult {
	w := newWorld(seed)
	w.loadout.hero = b.hero
	w.loadout.weapon = b.weapon
	if b.skills != nil {
		w.loadout.skills = b.skills
	}
	w.runMode, w.ascension = mode, ascension
	w.affixPos, w.affixNeg = posIdx, negIdx
	w.NewRun()
	const maxSteps = 60 * 60 * 12
	entered := false
	encounters := 0
fight:
	for steps := 0; steps < maxSteps; steps++ {
		switch w.state {
		case stateIntro:
			w.BeginBattle()
			entered = true
		case stateStageClear:
			if b.route != routeNone {
				w.selectRoute(b.route)
			}
			if b.takeEncounters && w.toggleEncounter() {
				encounters++
			}
			w.ContinueStageClear()
		case stateUpgrade:
			b.choose(w)
		case stateBattle:
			w.Step(b.input(w))
		default:
			break fight
		}
	}
	return botResult{state: w.state, stage: w.stage, wave: w.wave, hp: w.player.hp, maxHP: w.player.maxHP, time: w.runTime, kills: w.kills, levels: w.levels, entered: entered, hits: w.runHits, casts: w.ultCastSeq, evolved: w.evolved(), encounters: encounters}
}

func TestChallengeBotAscensionAndAffixRunsReachTerminalOutcomes(t *testing.T) {
	baseBot := func() *fightBot {
		return &fightBot{
			priority: []upgradeKind{upEdge, upCadence, upCrit, upDash, upEnergy, upHealth, upArmor},
			useBurst: true, useDash: true, hero: heroXingli, weapon: weaponBlade,
		}
	}
	// A1 should remain comfortably clearable by the standard Bot policy (sanity floor: at least 2/4 wins).
	a1Wins := 0
	for i := 0; i < 4; i++ {
		r := runChallengeFightBot(uint64(9100+i), runModeAscension, 1, 0, 0, baseBot())
		if r.state != stateVictory && r.state != stateDefeat {
			t.Fatalf("A%d bot run did not terminate: %+v", 1, r)
		}
		if r.state == stateVictory {
			a1Wins++
		}
	}
	t.Logf("A1 standard bot wins: %d/4", a1Wins)
	if a1Wins < 2 {
		t.Fatalf("A1 unexpectedly punishing for baseline bot: %d/4 wins (expected >=2/4)", a1Wins)
	}

	// A3/A5 higher tiers must also terminate cleanly (no infinite loops/NaN freezes under scaled windups/bullets).
	for _, a := range []int{3, 5} {
		r := runChallengeFightBot(9200+uint64(a), runModeAscension, a, 0, 0, baseBot())
		if !r.entered || (r.state != stateVictory && r.state != stateDefeat) {
			t.Fatalf("A%d bot run failed to reach terminal outcome: %+v", a, r)
		}
		t.Logf("A%d bot probe: state=%v stage=%d time=%.1fs kills=%d", a, r.state, r.stage, r.time, r.kills)
	}

	// Every positive+negative affix pair must run to a terminal outcome with Bot at A0.
	for pi := 0; pi < 4; pi++ {
		for ni := 0; ni < 4; ni++ {
			r := runChallengeFightBot(uint64(9300+pi*10+ni), runModeCustom, 0, pi, ni, baseBot())
			if !r.entered || (r.state != stateVictory && r.state != stateDefeat) {
				t.Fatalf("affix pair (%d,%d) bot run failed to terminate: %+v", pi, ni, r)
			}
		}
	}
}
