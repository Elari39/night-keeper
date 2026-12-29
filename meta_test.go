package main

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTalentHardCapBudgetAndMetaBonusesExact(t *testing.T) {
	sum := talentMaxBudgetSum()
	if sum > metaMaxPercentBudget || math.Abs(sum-12.0) > 1e-9 {
		t.Fatalf("talent max percentage budget sum = %v, must be <= 12.0", sum)
	}
	full := metaBonusesFor([5]int{2, 2, 2, 2, 2})
	want := metaBonuses{dmgAdd: 0.03, cadenceSub: 0.02, critAdd: 0.02, moveAdd: 0.02, hpFracAdd: 0.03}
	if math.Abs(full.dmgAdd-want.dmgAdd) > 1e-12 || math.Abs(full.cadenceSub-want.cadenceSub) > 1e-12 ||
		math.Abs(full.critAdd-want.critAdd) > 1e-12 || math.Abs(full.moveAdd-want.moveAdd) > 1e-12 ||
		math.Abs(full.hpFracAdd-want.hpFracAdd) > 1e-12 {
		t.Fatalf("max metaBonuses = %+v, want %+v", full, want)
	}
	// Out-of-range clamped safely to neutral on negatives and capped on overflow.
	if got := metaBonusesFor([5]int{-3, -1, -5, -2, -9}); got != (metaBonuses{}) {
		t.Fatalf("negative levels gave bonus: %+v", got)
	}
	if got := metaBonusesFor([5]int{99, 99, 99, 99, 99}); got != full {
		t.Fatalf("over-max levels exceeded caps: %+v", got)
	}
	// Zero meta is bit-identical to pure computeStatsFor across level sets.
	for _, hero := range []heroKind{heroXingli, heroFeiyue, heroBailu, heroQingzhi} {
		for _, lv := range [][4]int{{0, 0, 0, 0}, {1, 2, 3, 0}, {3, 3, 3, 3}, {2, 1, 0, 3}} {
			var lvls [upgradeCount]int
			lvls[upEdge] = lv[0]
			lvls[upSlow] = lv[1]
			lvls[upCrit] = lv[2]
			lvls[upHealth] = lv[3]
			if got, want := computeStatsWithMeta(hero, lvls, metaBonuses{}), computeStatsFor(hero, lvls); got != want {
				t.Fatalf("zero meta drifted stats: %+v vs %+v", got, want)
			}
		}
	}
}

func TestMetaBonusesCacheKeyAndRunStartSnapshotSemantics(t *testing.T) {
	w := newWorld(1)
	w.levels[upEdge] = 2
	w.levels[upCrit] = 2
	base := w.stats()
	w.metaBonuses = metaBonusesFor([5]int{2, 2, 2, 2, 2})
	if w.stats() == base {
		t.Fatal("stats() served stale cache after metaBonuses changed (meta missing from statsCacheKey)")
	}
	if w.stats().primaryDamageMul <= base.primaryDamageMul || w.stats().critChance <= base.critChance {
		t.Fatal("meta bonuses not reflected in derived stats")
	}

	// Snapshot lifecycle: nextMetaBonuses only takes effect on resetRun.
	s := newWorld(2)
	s.EnterSetup()
	s.nextMetaBonuses = metaBonusesFor([5]int{2, 0, 0, 0, 0})
	if !s.StartRun() {
		t.Fatal("StartRun failed")
	}
	runMul := s.stats().primaryDamageMul
	runMaxHP := s.player.maxHP
	s.nextMetaBonuses = metaBonusesFor([5]int{0, 2, 2, 2, 2}) // changed mid-run
	if s.stats().primaryDamageMul != runMul || s.player.maxHP != runMaxHP {
		t.Fatal("changing nextMetaBonuses mid-run altered active run snapshot")
	}
	s.paused = true
	s.RetryStage()
	if s.metaBonuses.dmgAdd != 0.03 || s.stats().primaryDamageMul != runMul {
		t.Fatal("RetryStage must keep the current run's meta snapshot")
	}
	// Brand-new run adopts latest nextMetaBonuses.
	s.NewRun()
	if s.metaBonuses.dmgAdd != 0 || s.metaBonuses.critAdd != 0.02 {
		t.Fatalf("new run did not adopt latest staged meta snapshot: %+v", s.metaBonuses)
	}
}

func TestProfileV2V1ToCurrentGoldenFileMigrations(t *testing.T) {
	// Build a genuine v2 payload (omit meta / eliteKills / maxTalentLevel keys).
	v2 := defaultProfile()
	v2.Version = 2
	v2.Settings.Muted = true
	v2.Settings.MasterVolume = 0.6
	v2.Settings.Binds = [7]int{1, 2, 3, 4, 5, 6, 7}
	v2.HasLoadout = true
	v2.Loadout = profileLoadout{Hero: int(heroBailu), Weapon: int(weaponCrossbow), Skills: []int{1, 4, 9, 12}}
	v2.Stats.Runs, v2.Stats.Wins, v2.Stats.BestTime = 12, 3, 150
	v2.Stats.MaxedRune = true
	v2.Stats.TotalKills = 300
	v2.Stats.TotalQtes = 40

	raw, err := json.Marshal(v2)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	delete(m, "meta")
	m["version"] = float64(2)
	if stMap, ok := m["stats"].(map[string]any); ok {
		delete(stMap, "eliteKills")
		delete(stMap, "maxTalentLevel")
	}
	v2Bytes, _ := json.Marshal(m)

	dir := t.TempDir()
	path := filepath.Join(dir, "v2.json")
	if err := os.WriteFile(path, v2Bytes, 0o644); err != nil {
		t.Fatal(err)
	}
	ld := loadProfile(path)
	if !ld.Migrated || ld.WriteProtected || ld.Err != nil {
		t.Fatalf("v2 load expected clean migration, got %+v", ld)
	}
	p := ld.Profile
	if p.Version != profileVersion || p.Settings.Muted != true || p.Settings.MasterVolume != 0.6 || p.Settings.Binds != v2.Settings.Binds {
		t.Fatalf("v2 settings lost in v2->v3 migration: %+v", p.Settings)
	}
	if p.Stats.Runs != 12 || p.Stats.Wins != 3 || p.Stats.TotalKills != 300 || p.Stats.MaxedRune != true ||
		p.Loadout.Weapon != int(weaponCrossbow) {
		t.Fatalf("v2 stats/loadout lost: %+v", p.Stats)
	}
	if p.Meta.CosmeticUnlocked&1 == 0 || !slices.Contains(p.Meta.LitAchievements, "first-victory") ||
		!slices.Contains(p.Meta.LitAchievements, "rune-master") {
		t.Fatalf("migration should preserve earned badges in LitAchievements and unlock cosmetic bit0: %+v", p.Meta)
	}
	if p.Meta.Shards != 0 {
		t.Fatalf("historical migration backfill must not hand out shard windfall: shards=%d", p.Meta.Shards)
	}
	if !validProfile(p) {
		t.Fatalf("migrated v3 profile failed validProfile: %+v", p.Meta)
	}

	// newProfileStore persists v3 once atomically; second load equals memory and not Migrated.
	s := newProfileStore(path)
	if s.lastError() != nil || !profilesEqual(s.snapshot(), p) {
		t.Fatalf("persisted v3 differs from migrated memory: err=%v", s.lastError())
	}
	ld2 := loadProfile(path)
	if ld2.Migrated || ld2.Profile.Version != profileVersion {
		t.Fatalf("second load should already be v3 without re-migrating: %+v", ld2)
	}

	// v1 -> v2 -> v3 chain via file: ReducedMotion inherits old ReducedFlash and settings survive.
	p1path := filepath.Join(dir, "v1.json")
	v1json := `{"version":1,"settings":{"muted":true,"reducedFlash":true},"stats":{"runs":2,"wins":0,"totalKills":5}}` + "\n"
	_ = os.WriteFile(p1path, []byte(v1json), 0o644)
	s1 := newProfileStore(p1path)
	p1 := s1.snapshot()
	if p1.Version != profileVersion || !p1.Settings.Muted || !p1.Settings.ReducedFlash || !p1.Settings.ReducedMotion ||
		p1.Stats.TotalKills != 5 || !validProfile(p1) {
		t.Fatalf("v1->v2->v3 chain migration broken: %+v", p1)
	}

	// Future schema (v4) stays write-protected: original bytes never overwritten.
	futurePath := filepath.Join(dir, "future.json")
	futureBytes, _ := json.Marshal(map[string]any{"version": profileVersion + 1, "futureData": "keep me"})
	_ = os.WriteFile(futurePath, futureBytes, 0o644)
	sf := newProfileStore(futurePath)
	sf.addShards(50)
	sf.setLoadout(loadoutToProfileLoadout(defaultLoadout()))
	settleTestRun(sf, runRecord{Victory: true, StageReached: 4, TotalSeconds: 100}, 0)
	afterBytes, _ := os.ReadFile(futurePath)
	if string(afterBytes) != string(futureBytes) {
		t.Fatal("write-protected future-version file was overwritten on disk")
	}
}

func TestCloneAndEqualityDeepCoverMetaSlicesAndPresets(t *testing.T) {
	p := defaultProfile()
	p.Meta.LitAchievements = []string{"first-victory"}
	p.Meta.PresetFilled[0] = true
	c := cloneProfile(p)
	if !profilesEqual(c, p) {
		t.Fatal("fresh deep clone not equal")
	}
	c.Meta.Presets[0].Skills[0] = 23
	if p.Meta.Presets[0].Skills[0] == 23 || profilesEqual(c, p) {
		t.Fatal("mutating cloned preset slice leaked into original or profilesEqual missed difference")
	}
	c2 := cloneProfile(p)
	c2.Meta.LitAchievements[0] = "no-hit"
	if p.Meta.LitAchievements[0] != "first-victory" || profilesEqual(c2, p) {
		t.Fatal("LitAchievements slice aliasing or equality missed")
	}
}

func TestPersistentAchievementsNeverUnlightAndShardRewardOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p.json")
	s := newProfileStore(path)
	// Victory with ClearSeconds 600 (> 8 min) lights ONLY first-victory (no swift).
	got := settleTestRun(s, runRecord{Victory: true, StageReached: 4, TotalSeconds: 600}, 1)
	if len(got) != 1 || got[0].ID != "first-victory" {
		t.Fatalf("first victory should light only first-victory: %v", got)
	}
	if s.litCount() != 1 || !s.isAchievementLit("first-victory") {
		t.Fatal("lit bitmap not recorded in memory")
	}
	// Shards = victory bonus (4) + achievement first-light bonus (2) = 6.
	wantShards := victoryShardBonus + achievementShardBonus
	if sh := s.metaSnapshot().Shards; sh != wantShards {
		t.Fatalf("shards after first victory = %d, want %d", sh, wantShards)
	}

	// Force stats regression: badge must stay lit and never re-award shards.
	s.mutate(func(p *profile) { p.Stats.Wins = 0 })
	if !s.isAchievementLit("first-victory") || s.litCount() != 1 {
		t.Fatal("persisted achievement went dark after stats regression")
	}
	if defs := settleTestRun(s, runRecord{StageReached: 1, TotalSeconds: 1}, 0); len(defs) != 0 {
		t.Fatalf("already-lit badge announced again: %v", defs)
	}
	if sh := s.metaSnapshot().Shards; sh != wantShards {
		t.Fatalf("shards changed on non-new unlock: %d want %d", sh, wantShards)
	}

	// Reload from disk preserves lit bitmap and badge stays lit at Wins=0.
	re := newProfileStore(path)
	if !re.isAchievementLit("first-victory") || re.litCount() != 1 || re.metaSnapshot().Shards != wantShards {
		t.Fatal("lit bitmap or shards did not persist across reload")
	}
}

func TestLampShardLedgerAndPerRunStageRewardDedupeAndPacing(t *testing.T) {
	h := newHarness(t, 91, 1280, 720)
	store, _ := attachTestProfile(t, h)
	w := h.g.w

	h.startWithSpace() // Setup -> Intro -> Runs=1
	h.quietBattle()
	w.stageKills, w.stageQtes, w.stageTime = 0, 0, 1.0
	w.stageHits = 1 // non-flawless so no no-hit badge noise
	sh0 := store.metaSnapshot().Shards
	clearViaTransition(h)
	sh1 := store.metaSnapshot().Shards
	if sh1-sh0 != stageClearShardReward {
		t.Fatalf("first stage clear shard gain = %d, want %d", sh1-sh0, stageClearShardReward)
	}
	if h.g.stageShardsMask&1 == 0 {
		t.Fatal("stage 0 reward mask bit not set")
	}

	// Force an illegal same-stage re-clear (test-only): stage shard must NOT pay again.
	w.state = stateBattle
	w.stageKills, w.stageQtes, w.stageTime = 0, 0, 0
	w.stageHits = 1
	shBeforeDup := store.metaSnapshot().Shards
	clearViaTransition(h)
	if got := store.metaSnapshot().Shards - shBeforeDup; got != 0 {
		t.Fatalf("duplicate clear of same stage in one run paid extra shards: +%d", got)
	}

	// Elite kills flow through segment ledger into Stats.EliteKills and shards.
	w.state = stateBattle
	w.stageKills = 3
	w.stageEliteKills = 3
	w.stageTime = 4.0
	eliteBefore := store.statsSnapshot().EliteKills
	shBeforeE := store.metaSnapshot().Shards
	g := h.g
	annBefore := g.commitCurrentSegment(false)
	_ = annBefore
	if delta := store.statsSnapshot().EliteKills - eliteBefore; delta != 3 {
		t.Fatalf("elite kills ledger delta = %d, want 3", delta)
	}
	if got := store.metaSnapshot().Shards - shBeforeE; got != 3*eliteShardReward {
		t.Fatalf("elite shard reward = %d, want %d", got, 3*eliteShardReward)
	}
	// Committing again with no new activity yields zero additional elites/shards.
	g.commitCurrentSegment(false)
	if store.statsSnapshot().EliteKills != eliteBefore+3 || store.metaSnapshot().Shards != shBeforeE+3*eliteShardReward {
		t.Fatal("elite segment committed twice")
	}

	// New run resets per-run stage shard mask so new runs can earn stage rewards.
	// Drive through real UI frames so Setup->Intro edge is observed by Update.
	w.ToTitle()
	h.tick()
	w.EnterSetup()
	h.tick()
	h.key(ui.KeySpace)
	if w.state != stateIntro || g.stageShardsMask != 0 {
		t.Fatalf("new run via UI Space failed to start or reset mask: state=%v mask=%x", w.state, g.stageShardsMask)
	}

	// Economy pacing model: with 60% win rate, typical win run = 4 stage bonuses
	// (4*2=8) + victory (4) + ~5 elites (5) = 17 shards; typical loss run clears
	// ~2 stages (4) + ~3 elites (3) = 7 shards. Mean 13.0 shards/run -> full
	// 150-shard talent set takes 150/13 = 11.54 runs (target window 10..14 runs).
	totalFullCost := 0
	for i := 0; i < talentCount; i++ {
		for lv := 0; lv < maxTalentLevel; lv++ {
			totalFullCost += talentUpgradeCost(lv)
		}
	}
	winRun := 4*stageClearShardReward + victoryShardBonus + 5*eliteShardReward
	lossRun := 2*stageClearShardReward + 3*eliteShardReward
	avgPerRun := 0.6*float64(winRun) + 0.4*float64(lossRun)
	runsToMax := float64(totalFullCost) / avgPerRun
	if runsToMax < 10 || runsToMax > 14 {
		t.Fatalf("economy pacing model runs to full talents = %.2f, want within 10..14", runsToMax)
	}
}

func TestTalentCostsCapFailureNoDiskWriteAndCosmeticAndPresetPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "meta.json")
	s := newProfileStore(path)
	s.addShards(100)

	// Wrap writeAtomic to count real disk commits on FAILED operations.
	origWriter := s.writeAtomic
	if origWriter == nil {
		origWriter = writeProfileAtomic
	}
	diskWrites := 0
	s.writeAtomic = func(p string, pr profile) error {
		diskWrites++
		return origWriter(p, pr)
	}
	// Insufficient shards for talent 1 Lv0->1? We have 100 so first check insufficient on a fresh poor store below.
	// Upgrade talent 0 to Lv1 -> costs 10, leaving 90.
	if _, why := s.upgradeTalent(talentEdge); why != "" {
		t.Fatalf("lv1 upgrade failed: %s", why)
	}
	if got := s.metaSnapshot().Shards; got != 90 {
		t.Fatalf("after lv1 shards = %d, want 90", got)
	}
	if _, why := s.upgradeTalent(talentEdge); why != "" {
		t.Fatalf("lv2 upgrade failed: %s", why)
	}
	shAfterTalents := s.metaSnapshot().Shards
	// 100 - 10 - 20 + 2 first-light shard bonus from talent-apex = 72.
	if shAfterTalents != 72 || s.metaSnapshot().TalentLevels[talentEdge] != 2 {
		t.Fatalf("after lv2 shards/level wrong: %+v (want 72 incl talent-apex bonus)", s.metaSnapshot())
	}
	beforeW := diskWrites
	if _, why := s.upgradeTalent(talentEdge); why == "" {
		t.Fatal("third upgrade beyond Lv2 must be rejected with reason")
	}
	if diskWrites != beforeW {
		t.Fatalf("rejected maxed upgrade performed %d disk writes (want 0)", diskWrites-beforeW)
	}

	// Poor store insufficient shard rejection.
	poor := newProfileStore(filepath.Join(t.TempDir(), "poor.json"))
	poor.addShards(5)
	if _, why := poor.upgradeTalent(talentCrit); why == "" {
		t.Fatal("insufficient shard upgrade must return reason")
	}
	if poor.metaSnapshot().TalentLevels[talentCrit] != 0 || poor.metaSnapshot().Shards != 5 {
		t.Fatal("failed upgrade mutated state")
	}

	// Cosmetics unlock/select: s has 70 shards (>=15) so cosmetic 2 unlocks and costs 15.
	if ok, why := s.buyOrSelectCosmetic(2); !ok || why != "" {
		t.Fatalf("cosmetic 2 unlock with 70 shards failed: ok=%v why=%q", ok, why)
	}
	snap := s.metaSnapshot()
	if snap.CosmeticUnlocked&(1<<2) == 0 {
		t.Fatalf("expected cosmetic 2 unlocked: %+v", snap)
	}
	if snap.Shards != shAfterTalents-cosmeticUnlockCost || snap.CosmeticSelected != 2 {
		t.Fatalf("cosmetic purchase accounting wrong: shards=%d selected=%d", snap.Shards, snap.CosmeticSelected)
	}
	// Selecting default warm gold works; selecting never-unlocked cosmetic 1 without shards fails.
	s2 := newProfileStore(filepath.Join(t.TempDir(), "cos2.json"))
	s2.addShards(10) // less than 15
	if ok, _ := s2.buyOrSelectCosmetic(1); ok {
		t.Fatal("cosmetic 1 unlocked with only 10 shards")
	}
	if ok, why := s2.buyOrSelectCosmetic(0); !ok || why != "" {
		t.Fatal("default warm-gold cosmetic should always be selectable")
	}

	// Presets save/load validation + persistence.
	l := loadout{hero: heroQingzhi, weapon: weaponCrossbow, skills: []upgradeKind{upStarSplash, upThunderCharge, upEmberField, upCrit}}
	if !s.savePreset(2, l) || !s.savePreset(0, defaultLoadout()) {
		t.Fatal("valid preset save rejected")
	}
	if s.savePreset(0, loadout{hero: heroBailu, weapon: weaponBlade, skills: []upgradeKind{upEdge}}) {
		t.Fatal("incomplete preset accepted")
	}
	if s.savePreset(5, l) || s.savePreset(-1, l) {
		t.Fatal("out-of-range preset slot accepted")
	}
	if _, ok := s.loadPreset(1); ok {
		t.Fatal("unfilled preset slot 1 returned ok")
	}
	gotL, ok := s.loadPreset(2)
	if !ok || gotL.hero != l.hero || gotL.weapon != l.weapon || !slices.Equal(gotL.skills, l.skills) {
		t.Fatalf("loaded preset mismatch: %+v", gotL)
	}
	// Persist presets & cosmetics to disk and reload.
	re := newProfileStore(path)
	gotL2, ok2 := re.loadPreset(2)
	if !ok2 || !slices.Equal(gotL2.skills, l.skills) || re.metaSnapshot().CosmeticSelected != 2 {
		t.Fatal("presets / cosmetic selection did not persist across reload")
	}
	// Toggle UnlockAll and persist.
	v := s.toggleUnlockAll()
	if reToggle := newProfileStore(path); reToggle.metaSnapshot().UnlockAll != v {
		t.Fatal("UnlockAll flag did not persist")
	}

	// Palette sanity: tone 0 equals original warm RGB; tones 1 and 2 differ.
	c0a, c0b := lanternGlowPalette(0)
	if c0a.R != 255 || c0a.G != 194 || c0a.B != 110 || c0b.R != 255 {
		t.Fatalf("tone 0 changed default warm glow colour: %+v", c0a)
	}
	c1a, _ := lanternGlowPalette(1)
	c2a, _ := lanternGlowPalette(2)
	if c1a == c0a || c2a == c0a || c1a == c2a {
		t.Fatal("cosmetic lantern palettes not distinct")
	}

	// Legacy unlock guarantees: all 4/6/24 always unlocked even with UnlockAll=false.
	for h := heroKind(0); h < heroCount; h++ {
		if !heroAlwaysUnlocked(h) || !isHeroUnlocked(defaultProfileMeta(), h) {
			t.Fatalf("legacy hero %v locked", h)
		}
	}
	for wk := weaponKind(0); wk < weaponCount; wk++ {
		if !weaponAlwaysUnlocked(wk) || !isWeaponUnlocked(defaultProfileMeta(), wk) {
			t.Fatalf("legacy weapon %v locked", wk)
		}
	}
	for r := upgradeKind(0); r < upgradeCount; r++ {
		if !runeAlwaysUnlocked(r) || !isRuneUnlocked(defaultProfileMeta(), r) {
			t.Fatalf("legacy rune %v locked", r)
		}
	}
}

func rectContains(outer, inner boxRect) bool {
	return inner.x >= outer.x && inner.y >= outer.y && inner.x+inner.w <= outer.x+outer.w && inner.y+inner.h <= outer.y+outer.h
}

func TestTalentsModalRectsAndEndToEndUIInteractions(t *testing.T) {
	overlap := func(a, b boxRect) bool {
		return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
	}
	panel := talentsPanelRect()
	if panel.x < 0 || panel.y < 0 || panel.x+panel.w > canvasW || panel.y+panel.h > canvasH {
		t.Fatalf("talents panel leaves canvas: %+v", panel)
	}
	if overlap(setupTalentsBtnRect(), setupReducedRect()) || overlap(setupTalentsBtnRect(), setupCTARect()) {
		t.Fatal("setup talents button overlaps top controls")
	}
	// Subtitle must end left of talents button on Setup.
	measureOnPainter(t, func(pt *ui.Painter) {
		w, _ := pt.MeasureText(0, styleSpan(ui.Span{Text: "择定守夜人、灯器与四枚开局灯印，再入长夜", Size: 16, Weight: 500, Font: fontSans}))
		if 190+float64(w)+6 > setupTalentsBtnRect().x {
			t.Fatalf("setup subtitle right edge %.1f crowds talents button at %.1f", 190+float64(w), setupTalentsBtnRect().x)
		}
	})

	closeR := talentsCloseRect()
	pill := talentShardPillRect()
	if overlap(closeR, pill) || !rectContains(panel, closeR) || !rectContains(panel, pill) {
		t.Fatal("talent modal header buttons overlap or leave panel")
	}

	var rows, presets, cosmetics []boxRect
	for i := 0; i < talentCount; i++ {
		r := talentRowRect(i)
		b := talentUpgradeBtnRect(i)
		if !rectContains(r, b) {
			t.Fatalf("talent upgrade button outside row %d", i)
		}
		for _, prev := range rows {
			if overlap(r, prev) {
				t.Fatalf("talent rows overlap: %+v vs %+v", r, prev)
			}
		}
		rows = append(rows, r)
	}
	rowsEnd := rows[len(rows)-1].y + rows[len(rows)-1].h
	for i := 0; i < cosmeticCount; i++ {
		c := talentCosmeticRect(i)
		if c.y < rowsEnd || !rectContains(panel, c) {
			t.Fatalf("cosmetic card %d overlaps talent rows or leaves panel: %+v", i, c)
		}
		for _, prev := range cosmetics {
			if overlap(c, prev) {
				t.Fatalf("cosmetic cards overlap: %+v vs %+v", c, prev)
			}
		}
		cosmetics = append(cosmetics, c)
	}
	for i := 0; i < 4; i++ {
		pr := talentPresetRowRect(i)
		sr := talentPresetSaveRect(i)
		lr := talentPresetLoadRect(i)
		if !rectContains(pr, sr) || !rectContains(pr, lr) || overlap(sr, lr) {
			t.Fatalf("preset %d buttons invalid containment/overlap: row=%+v save=%+v load=%+v", i, pr, sr, lr)
		}
		for _, prev := range presets {
			if overlap(pr, prev) {
				t.Fatalf("preset rows overlap: %+v vs %+v", pr, prev)
			}
		}
		presets = append(presets, pr)
	}
	ua := talentUnlockAllRect()
	for _, pr := range presets {
		if overlap(ua, pr) {
			t.Fatal("unlock-all row overlaps preset rows")
		}
	}
	if overlap(ua, talentCosmeticRect(2)) || ua.y+ua.h >= 640 {
		t.Fatalf("unlock-all row crowds cosmetics or footer: %+v", ua)
	}

	// End-to-end UI flow via harness (B open, click upgrade, 1-5 keys, presets, Esc close).
	h := newHarness(t, 55, 1280, 720)
	store, _ := attachTestProfile(t, h)
	g := h.g
	w := g.w
	w.EnterSetup()
	h.tick()
	store.addShards(80)
	h.key(ui.KeyB)
	if !g.talentsOpen {
		t.Fatal("B key did not open talents modal on Setup")
	}
	// Pressing A or Enter inside modal must NOT change hero or start a run.
	heroBefore := w.loadout.hero
	h.key(ui.KeyA)
	h.key(ui.KeyEnter)
	if w.loadout.hero != heroBefore || w.state != stateSetup || !g.talentsOpen {
		t.Fatal("modal leaked A/Enter keys to underlying Setup screen")
	}
	// Keyboard 1 upgrades first talent (cost 10).
	if h.key(ui.Key1); store.metaSnapshot().TalentLevels[0] != 1 {
		t.Fatalf("key 1 did not upgrade talent 0: %+v", store.metaSnapshot().TalentLevels)
	}
	// Click upgrade button rect for talent 2 (cost 10).
	br := talentUpgradeBtnRect(2)
	mx, my := h.viewPoint(br.x+br.w/2, br.y+br.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	if store.metaSnapshot().TalentLevels[2] != 1 {
		t.Fatalf("clicking upgrade button did not upgrade talent 2: levels=%v", store.metaSnapshot().TalentLevels)
	}
	// Preset save via button click at slot 0, mutate slot, load restores.
	sr := talentPresetSaveRect(0)
	mx, my = h.viewPoint(sr.x+sr.w/2, sr.y+sr.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	savedSkills := slices.Clone(w.loadout.skills)
	w.SetSetupSkill(0, nextRuneDifferent(w.loadout.skills, 0))
	lr := talentPresetLoadRect(0)
	mx, my = h.viewPoint(lr.x+lr.w/2, lr.y+lr.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	if !slices.Equal(w.loadout.skills, savedSkills) {
		t.Fatalf("preset load button did not restore skills: got %v want %v", w.loadout.skills, savedSkills)
	}
	// Esc closes back to Setup (not Title).
	h.key(ui.KeyEscape)
	if g.talentsOpen || w.state != stateSetup {
		t.Fatalf("Esc from talents modal: open=%v state=%v, want closed on Setup", g.talentsOpen, w.state)
	}
}

func nextRuneDifferent(skills []upgradeKind, slot int) upgradeKind {
	for k := upgradeKind(0); k < upgradeCount; k++ {
		used := false
		for j, s := range skills {
			if j != slot && s == k {
				used = true
			}
		}
		if !used {
			return k
		}
	}
	return skills[slot]
}
