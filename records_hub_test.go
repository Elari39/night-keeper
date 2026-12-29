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

func TestV3ToV4MigrationPreservesMetaAndDefaultsNewFields(t *testing.T) {
	p := defaultProfile()
	p.Version = 3
	p.Meta.Shards = 42
	p.Meta.TalentLevels = [5]int{1, 1, 0, 0, 0}
	p.Meta.LitAchievements = []string{"first-victory"}
	raw, _ := json.Marshal(p)
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	m["version"] = float64(3)
	mm := m["meta"].(map[string]any)
	for _, k := range []string{"recentRuns", "mastery", "enemyCodexMask", "dailyFirstWinDate", "ascensionUnlocked", "ascensionBestTime", "ascensionWins", "lastAscension"} {
		delete(mm, k)
	}
	b, _ := json.Marshal(m)
	path := filepath.Join(t.TempDir(), "v3.json")
	_ = os.WriteFile(path, b, 0o644)

	ld := loadProfile(path)
	if !ld.Migrated || ld.Profile.Version != profileVersion || !validProfile(ld.Profile) {
		t.Fatalf("v3 -> current migration failed: %+v", ld)
	}
	got := ld.Profile.Meta
	if got.Shards != 42 || got.TalentLevels != p.Meta.TalentLevels || !slices.Equal(got.LitAchievements, p.Meta.LitAchievements) {
		t.Fatalf("v3 meta fields lost in v3->v4 migration: %+v", got)
	}
	if len(got.RecentRuns) != 0 || got.EnemyCodexMask != 0 || got.AscensionUnlocked != 0 {
		t.Fatalf("v4 new fields should default cleanly: %+v", got)
	}
	s := newProfileStore(path)
	if s.lastError() != nil || s.snapshot().Version != profileVersion || !profilesEqual(s.snapshot(), ld.Profile) {
		t.Fatalf("v4 persisted reload mismatch: err=%v", s.lastError())
	}
}

// Populate only the history and mastery portions of the ledger in isolation.
func (s *profileStore) recordRunSummary(rec runRecord) {
	s.mutate(func(p *profile) { p.Meta.applyRunSummary(rec) })
}

func TestRunHistoryRecordsOncePerRunWithRealDefeatsAndCapsAt20(t *testing.T) {
	h := newHarness(t, 61, 1280, 720)
	store, _ := attachTestProfile(t, h)
	w := h.g.w

	h.startWithSpace()
	h.quietBattle()
	// Real defeat #1 happens inside Step (so stateBattle->stateDefeat edge is seen) then R retry.
	dieOnNextTouch(h)
	if w.state != stateDefeat || h.g.runDefeats != 1 {
		t.Fatalf("expected defeat 1: state=%v runDefeats=%d", w.state, h.g.runDefeats)
	}
	h.key(ui.KeyR)
	h.quietBattle()
	// Real defeat #2 then R retry.
	dieOnNextTouch(h)
	if w.state != stateDefeat || h.g.runDefeats != 2 {
		t.Fatalf("expected runDefeats 2, got %d (state=%v)", h.g.runDefeats, w.state)
	}
	h.key(ui.KeyR)
	h.quietBattle()
	// Final victory.
	w.stage = len(stageDefs) - 1
	clearViaTransition(h)
	h.key(ui.KeySpace)
	if w.state != stateVictory {
		t.Fatalf("expected victory, got %v", w.state)
	}
	m := store.metaSnapshot()
	if len(m.RecentRuns) != 1 {
		t.Fatalf("a run with 2 defeats then victory must produce ONE run record, got %d: %+v", len(m.RecentRuns), m.RecentRuns)
	}
	rec := m.RecentRuns[0]
	if !rec.Victory || rec.Abandoned || rec.Defeats != 2 {
		t.Fatalf("run record flags/defeats wrong: %+v (want Victory, Defeats=2)", rec)
	}
	ci := rec.Hero*int(weaponCount) + rec.Weapon
	if m.Mastery[ci].Runs != 1 || m.Mastery[ci].Wins != 1 {
		t.Fatalf("mastery updated incorrectly: %+v", m.Mastery[ci])
	}

	// Second run abandoned from pause via T: prepends 1 record.
	h.key(ui.KeyT) // Victory -> Title
	h.startWithSpace()
	h.key(ui.KeyEscape)
	h.key(ui.KeyT)
	if w.state != stateTitle {
		t.Fatalf("expected title after abandon, got %v", w.state)
	}
	m = store.metaSnapshot()
	if len(m.RecentRuns) != 2 || !m.RecentRuns[0].Abandoned || m.RecentRuns[0].Victory {
		t.Fatalf("abandon run history wrong: len=%d first=%+v", len(m.RecentRuns), m.RecentRuns[0])
	}
	// First run record still intact at index 1.
	if m.RecentRuns[1].Defeats != 2 || !m.RecentRuns[1].Victory {
		t.Fatalf("older run record altered: %+v", m.RecentRuns[1])
	}

	// 20-cap ordering test on fresh store (newest first, cap 20).
	s := newProfileStore("")
	for i := 0; i < 25; i++ {
		s.recordRunSummary(runRecord{
			Hero: 0, Weapon: 1, StageReached: 4, Victory: true,
			Kills: 1000 + i, ClearSeconds: 100, TotalSeconds: 100, Mode: runModeNormal,
		})
	}
	ms := s.metaSnapshot()
	if len(ms.RecentRuns) != maxRecentRuns || ms.RecentRuns[0].Kills != 1024 || ms.RecentRuns[19].Kills != 1024-19 {
		t.Fatalf("RecentRuns cap/order wrong: len=%d headKills=%d tailKills=%d", len(ms.RecentRuns), ms.RecentRuns[0].Kills, ms.RecentRuns[len(ms.RecentRuns)-1].Kills)
	}
	// Mastery lifetime counts still total all 25 runs even though list capped at 20.
	if ms.Mastery[1].Runs != 25 || ms.Mastery[1].Wins != 25 {
		t.Fatalf("mastery should count all 25 runs despite 20-list cap: %+v", ms.Mastery[1])
	}
}

func TestMasteryBestTimesSeparationAndChallengeExclusion(t *testing.T) {
	s := newProfileStore("")
	base := runRecord{Hero: int(heroXingli), Weapon: int(weaponBlade), StageReached: 4, Victory: true, Kills: 10}
	normal := func(sec float64) runRecord {
		r := base
		r.Mode, r.Ascension, r.ClearSeconds, r.TotalSeconds = runModeNormal, 0, sec, sec
		return r
	}
	asc := func(a int, sec float64) runRecord {
		r := base
		r.Mode, r.Ascension, r.ClearSeconds, r.TotalSeconds = runModeAscension, a, sec, sec
		return r
	}
	s.recordRunSummary(normal(200))
	s.recordRunSummary(normal(240))
	s.recordRunSummary(normal(150))
	s.recordRunSummary(asc(2, 210))
	s.recordRunSummary(asc(3, 190))
	s.recordRunSummary(asc(4, 220)) // slower A4 does not beat faster A3 record

	daily := base
	daily.Mode, daily.ClearSeconds, daily.TotalSeconds = runModeDaily, 40, 40
	s.recordRunSummary(daily)
	custom := base
	custom.Mode, custom.ClearSeconds, custom.TotalSeconds = runModeCustom, 30, 30
	s.recordRunSummary(custom)

	e := s.metaSnapshot().Mastery[0]
	if e.BestClearSeconds != 150 {
		t.Fatalf("normal A0 best time = %v, want 150 (daily/custom must not pollute)", e.BestClearSeconds)
	}
	if e.BestAscensionClear != 190 || e.BestAscensionLevel != 3 {
		t.Fatalf("ascension best = %v (A%d), want 190 (A3)", e.BestAscensionClear, e.BestAscensionLevel)
	}
	if e.Runs != 8 || e.Wins != 8 {
		t.Fatalf("mastery run/win counts = %d/%d, want 8/8", e.Runs, e.Wins)
	}

	// Invalid records are rejected and never mutate RecentRuns.
	beforeLen := len(s.metaSnapshot().RecentRuns)
	bad := normal(100)
	bad.Hero = 99
	s.recordRunSummary(bad)
	bad2 := normal(math.NaN())
	s.recordRunSummary(bad2)
	if len(s.metaSnapshot().RecentRuns) != beforeLen {
		t.Fatal("invalid runRecord accepted into RecentRuns")
	}
	// Non-victory record never sets best time on empty mastery.
	s2 := newProfileStore("")
	loss := normal(50)
	loss.Victory = false
	s2.recordRunSummary(loss)
	if s2.metaSnapshot().Mastery[0].BestClearSeconds != 0 {
		t.Fatal("non-victory run set a best clear time")
	}
}

func TestCodexEncounterMaskAndSharedRunePreviewSource(t *testing.T) {
	s := newProfileStore(filepath.Join(t.TempDir(), "codex.json"))
	s.recordRunProgress(runSegment{EnemyMask: 1 << uint(kindBellPriest), Seconds: 1})
	s.recordRunProgress(runSegment{EnemyMask: 1 << uint(kindBellPriest), Seconds: 1})
	s.recordRunProgress(runSegment{EnemyMask: 1 << uint(kindCandlePuppet), Seconds: 1})
	wantMask := uint64(1<<uint(kindBellPriest)) | (1 << uint(kindCandlePuppet))
	if got := s.metaSnapshot().EnemyCodexMask; got != wantMask {
		t.Fatalf("codex mask should OR idempotently: got %x want %x", got, wantMask)
	}
	re := newProfileStore(s.path)
	if re.metaSnapshot().EnemyCodexMask != wantMask {
		t.Fatal("EnemyCodexMask did not persist to disk")
	}
	if _, m := re.recordsHubSnapshot(); m != wantMask {
		t.Fatal("recordsHubSnapshot mask mismatch")
	}

	// Codex Lv1 lines match live upgradePreview character-for-character at clean baseline.
	w := newWorld(7)
	w.loadout.hero = heroQingzhi
	w.levels = [upgradeCount]int{}
	w.metaBonuses = metaBonuses{}
	for k := upgradeKind(0); k < upgradeCount; k++ {
		lines := codexRuneLevelLines(heroQingzhi, k)
		if lines[0] == "" || lines[1] == "" || lines[2] == "" {
			t.Fatalf("codex rune %d has empty level line: %v", k, lines)
		}
		if live := w.upgradePreview(k); lines[0] != live {
			t.Fatalf("codex Lv1 preview %q differs from live upgradePreview %q for %s", lines[0], live, upgradeDefs[k].name)
		}
	}
}

func TestRecordsHubTabPagingSelectionAndPreservedCloseContracts(t *testing.T) {
	// Rect budgets first.
	for i := 0; i < recordsTabCount; i++ {
		r := recordsTabRect(i)
		if r.y < 100 || r.y+r.h >= achievementCardRect(0).y {
			t.Fatalf("tab rect %d outside header band: %+v", i, r)
		}
		if overlapBoxes(r, recordsCloseRect()) {
			t.Fatalf("tab rect %d overlaps close button", i)
		}
	}
	for i := 0; i < 3; i++ {
		c := recordsCodexCatRect(i)
		if overlapBoxes(c, recordsTabRect(0)) || overlapBoxes(c, codexListRowRect(0)) {
			t.Fatalf("codex cat rect %d overlaps tabs or list rows: %+v", i, c)
		}
	}
	for s := 0; s < codexPageSize; s++ {
		r := codexListRowRect(s)
		if overlapBoxes(r, codexDetailRect()) || r.y+r.h > recordsPrevPageRect().y {
			t.Fatalf("list row %d overlaps detail or crowds pager: %+v", s, r)
		}
	}
	d := codexDetailRect()
	if d.y+d.h > recordsPrevPageRect().y || d.x < 140 || d.x+d.w > 1140 {
		t.Fatalf("codex detail panel outside content area: %+v", d)
	}

	// UI interactions through real harness.
	h := newHarness(t, 71, 1280, 720)
	store, _ := attachTestProfile(t, h)
	for i := 0; i < 12; i++ {
		store.recordRunSummary(runRecord{Hero: i % 4, Weapon: i % 6, StageReached: 4, Victory: i%2 == 0, Kills: 10 + i, ClearSeconds: 120, TotalSeconds: 130})
	}
	h.key(ui.KeyL) // open records on Title
	g := h.g
	if !g.recordsOpen || g.recordsTab != recordsTabAchievements || g.recordsPageCount() != 2 {
		t.Fatalf("open records hub state wrong: open=%v tab=%d pages=%d", g.recordsOpen, g.recordsTab, g.recordsPageCount())
	}
	// Tab 0 paging with Left/Right.
	h.key(ui.KeyRight)
	if g.recordsPage != 1 {
		t.Fatalf("Right did not turn achievement page to 1: page=%d", g.recordsPage)
	}
	h.key(ui.KeyRight)
	if g.recordsPage != 0 {
		t.Fatalf("Right did not wrap back to page 0: page=%d", g.recordsPage)
	}

	// Number keys 2,3,4 switch tabs.
	h.key(ui.Key2)
	if g.recordsTab != recordsTabRecent {
		t.Fatal("key 2 did not select 最近对局 tab")
	}
	// Click tab 图鉴 button rect: interactive click must NOT close records.
	tr := recordsTabRect(recordsTabCodex)
	mx, my := h.viewPoint(tr.x+tr.w/2, tr.y+tr.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	if !g.recordsOpen || g.recordsTab != recordsTabCodex {
		t.Fatalf("clicking tab button closed records or wrong tab: open=%v tab=%d", g.recordsOpen, g.recordsTab)
	}
	// Codex category via click and A/D keys; selection via click and arrows.
	h.key(ui.KeyD)
	if g.codexCat != 1 {
		t.Fatalf("D did not switch codex category to 灯器: %d", g.codexCat)
	}
	h.key(ui.KeyA)
	if g.codexCat != 0 {
		t.Fatalf("A did not switch codex category back to 妖物: %d", g.codexCat)
	}
	// List selection via keyboard arrows and click.
	h.key(ui.KeyUp)
	if g.codexSel != 0 {
		t.Fatalf("Up at top should clamp to 0: sel=%d", g.codexSel)
	}
	h.key(ui.KeyDown)
	if g.codexSel != 1 {
		t.Fatalf("Down should select index 1: sel=%d", g.codexSel)
	}
	r3 := codexListRowRect(3)
	mx, my = h.viewPoint(r3.x+10, r3.y+r3.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	if !g.recordsOpen || g.codexSel != 3 {
		t.Fatalf("clicking codex row should select index 3 without closing: open=%v sel=%d", g.recordsOpen, g.codexSel)
	}
	// Clicking blank non-interactive header gap still closes (legacy contract).
	bx, by := h.viewPoint(870, 126)
	h.tt.ClickAt(bx, by)
	h.tick()
	if g.recordsOpen {
		t.Fatal("clicking non-interactive blank area should close records")
	}

	// Reopen from pause on a non-zero tab and press L: closes back to pause.
	w := g.w
	w.NewRun()
	w.BeginBattle()
	w.paused = true
	g.openRecords(true)
	g.setRecordsTab(recordsTabCodex)
	h.tick()
	h.key(ui.KeyL)
	if g.recordsOpen || !w.paused || w.state != stateBattle {
		t.Fatalf("closing Hub via L from pause must return to pause: open=%v paused=%v state=%v", g.recordsOpen, w.paused, w.state)
	}

	// Recent runs list paging & selection across pages (12 runs -> 3 pages of 5).
	g.openRecords(false)
	g.setRecordsTab(recordsTabRecent)
	if g.recordsPageCount() != 3 {
		t.Fatalf("12 runs at 5/page should have 3 pages, got %d", g.recordsPageCount())
	}
	h.key(ui.KeyRight)
	if g.recordsPage != 1 || g.runSel != 5 {
		t.Fatalf("turning recent page should move selection to first item of page: page=%d sel=%d", g.recordsPage, g.runSel)
	}
	// Draw smoke on every tab and codex category (no panics, stays open).
	h.g.skipDraw = false
	for tab := 0; tab < recordsTabCount; tab++ {
		g.setRecordsTab(tab)
		for cat := 0; cat < 3; cat++ {
			g.codexCat = cat
			h.tt.Frame()
		}
	}
	if !g.recordsOpen {
		t.Fatal("drawing tabs closed records")
	}
	h.g.skipDraw = true
}

func overlapBoxes(a, b boxRect) bool {
	return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
}
