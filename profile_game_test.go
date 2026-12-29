package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

// attachTestProfile binds a temp-file profile store to the harness game so the
// real player profile is never touched by tests.
func attachTestProfile(t *testing.T, h *harness) (*profileStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "profile.json")
	store := newProfileStore(path)
	h.g.attachProfile(store)
	h.tick()
	return store, path
}

func TestProfileRestoresPreferencesAndPersistsChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.json")
	seed := newProfileStore(path)
	seed.setSettings(profileSettings{Muted: true, ReducedFlash: true})
	saved := defaultLoadout()
	saved.hero = heroQingzhi
	saved.weapon = weaponStaff
	saved.skills = []upgradeKind{upHealth, upEnergy, upDash, upEdge}
	if !saved.valid() {
		t.Fatal("seed loadout is invalid")
	}
	seed.setLoadout(loadoutToProfileLoadout(saved))

	h := newHarness(t, 11, 1280, 720)
	h.g.attachProfile(seed)
	h.tick()
	if !h.g.muted || !h.g.ui.reduced {
		t.Fatalf("attached prefs: muted=%v reduced=%v, want true/true", h.g.muted, h.g.ui.reduced)
	}
	got := h.g.w.loadout
	if got.hero != saved.hero || got.weapon != saved.weapon || !slices.Equal(got.skills, saved.skills) {
		t.Fatalf("attached loadout = %+v, want %+v", got, saved)
	}

	// M and F toggle the session preferences on the title screen and must sync.
	h.key(ui.KeyM)
	h.key(ui.KeyF)
	if h.g.muted || h.g.ui.reduced {
		t.Fatalf("after M/F: muted=%v reduced=%v, want false/false", h.g.muted, h.g.ui.reduced)
	}
	if s := seed.snapshot().Settings; s.Muted || s.ReducedFlash {
		t.Fatalf("store settings after M/F = %+v, want both false", s)
	}

	// Changing the hero and first rune slot on the setup screen persists too.
	h.key(ui.KeySpace)
	if h.g.w.state != stateSetup {
		t.Fatalf("Space on title: state = %v, want setup", h.g.w.state)
	}
	wantHero := (saved.hero + 1) % heroCount
	h.key(ui.KeyD)
	if h.g.w.loadout.hero != wantHero {
		t.Fatalf("D in setup: hero = %v, want %v", h.g.w.loadout.hero, wantHero)
	}
	h.key(ui.Key1)
	h.key(ui.KeyS)
	if slices.Equal(h.g.w.loadout.skills, saved.skills) {
		t.Fatal("S on slot 0 did not change the rune loadout")
	}
	wantLoadout := h.g.w.loadout
	if s := seed.snapshot().Loadout; s.Hero != int(wantHero) || s.Weapon != int(saved.weapon) || !slices.Equal(s.Skills, upgradeKindsToInts(wantLoadout.skills)) {
		t.Fatalf("store loadout after setup edits = %+v, want %+v", s, wantLoadout)
	}

	// A fresh store loads exactly what the game last wrote.
	loaded := loadProfile(path)
	if loaded.Err != nil || !loaded.Existed {
		t.Fatalf("loadProfile: err=%v existed=%v", loaded.Err, loaded.Existed)
	}
	if s := loaded.Profile.Settings; s.Muted || s.ReducedFlash {
		t.Fatalf("reloaded settings = %+v, want both false", s)
	}
	if s := loaded.Profile.Loadout; s.Hero != int(wantHero) || !slices.Equal(s.Skills, upgradeKindsToInts(wantLoadout.skills)) {
		t.Fatalf("reloaded loadout = %+v, want hero=%v skills=%v", s, wantHero, wantLoadout.skills)
	}
}

func upgradeKindsToInts(kinds []upgradeKind) []int {
	out := make([]int, len(kinds))
	for i, k := range kinds {
		out[i] = int(k)
	}
	return out
}

func TestRecordsOverlayInputAndPointer(t *testing.T) {
	h := newHarness(t, 5, 1280, 720)
	_, _ = attachTestProfile(t, h)
	if h.g.recordsOpen {
		t.Fatal("records overlay should start closed")
	}

	// L opens the ledger and Space only dismisses it instead of starting a run.
	h.key(ui.KeyL)
	if !h.g.recordsOpen || h.g.w.state != stateTitle {
		t.Fatalf("L on title: open=%v state=%v, want open title", h.g.recordsOpen, h.g.w.state)
	}
	h.key(ui.KeySpace)
	if h.g.recordsOpen || h.g.w.state != stateTitle {
		t.Fatalf("Space in records: open=%v state=%v, want closed title", h.g.recordsOpen, h.g.w.state)
	}
	h.key(ui.KeyL)
	h.key(ui.KeyEscape)
	if h.g.recordsOpen {
		t.Fatal("Esc did not close the records overlay")
	}

	// Clicking the title button opens the overlay without starting setup.
	btn := titleRecordsRect()
	mx, my := h.viewPoint(btn.x+btn.w/2, btn.y+btn.h/2)
	h.tt.Move(mx, my)
	h.tick()
	if h.g.ui.target.kind != targetTitleRecords {
		t.Fatalf("hover on records button: target = %v", h.g.ui.target.kind)
	}
	h.tt.ClickAt(mx, my)
	h.tick()
	if !h.g.recordsOpen || h.g.w.state != stateTitle {
		t.Fatalf("click records button: open=%v state=%v", h.g.recordsOpen, h.g.w.state)
	}

	// The overlay's return button closes it, and the next title click enters setup.
	closeBtn := recordsCloseRect()
	cx, cy := h.viewPoint(closeBtn.x+closeBtn.w/2, closeBtn.y+closeBtn.h/2)
	h.tt.Move(cx, cy)
	h.tick()
	if h.g.ui.target.kind != targetRecordsClose {
		t.Fatalf("hover on records close: target = %v", h.g.ui.target.kind)
	}
	h.tt.ClickAt(cx, cy)
	h.tick()
	if h.g.recordsOpen || h.g.w.state != stateTitle {
		t.Fatalf("click records close: open=%v state=%v", h.g.recordsOpen, h.g.w.state)
	}

	// Drawing the overlay and the title with its record tally must not panic.
	h.g.skipDraw = false
	h.key(ui.KeyL)
	h.tt.Frame()
	h.key(ui.KeyEscape)
	h.tt.Frame()
	if h.g.recordsOpen || h.g.w.state != stateTitle {
		t.Fatalf("draw smoke: open=%v state=%v", h.g.recordsOpen, h.g.w.state)
	}
	h.g.skipDraw = true

	h.tt.ClickAt(640, 360)
	h.tick()
	if h.g.w.state != stateSetup {
		t.Fatalf("title click after closing records: state=%v, want setup", h.g.w.state)
	}
}

func TestIdleProfileSyncDoesNotWriteOrAllocate(t *testing.T) {
	h := newHarness(t, 31, 1280, 720)
	store, path := attachTestProfile(t, h)

	// A fresh profile sits on the title screen untouched: no file should be
	// created and HasLoadout must stay false.
	h.ticks(10)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("idle startup must not create a profile file: err=%v", err)
	}
	if store.snapshot().HasLoadout {
		t.Fatal("idle startup must not flip HasLoadout to true")
	}
	if allocs := testing.AllocsPerRun(50, func() { h.g.syncProfile() }); allocs != 0 {
		t.Fatalf("idle syncProfile allocations = %v, want 0", allocs)
	}

	// Editing the loadout in setup writes once and marks HasLoadout=true.
	h.key(ui.KeySpace)
	if h.g.w.state != stateSetup {
		t.Fatalf("Space on title: state=%v, want setup", h.g.w.state)
	}
	h.key(ui.KeyD)
	loaded := loadProfile(path)
	if loaded.Err != nil || !loaded.Existed || !loaded.Profile.HasLoadout ||
		loaded.Profile.Loadout.Hero != int(h.g.w.loadout.hero) {
		t.Fatalf("after setup edit profile = %+v (err=%v)", loaded.Profile, loaded.Err)
	}
}

// dieOnNextTouch forces a real enemy-contact death that happens inside Step,
// so nightGame.recordRunTransitions observes the stateBattle -> stateDefeat edge.
func dieOnNextTouch(h *harness) {
	t := h.t
	t.Helper()
	w := h.g.w
	w.player.hp = 1
	w.player.invuln = 0
	w.player.dashTimer = 0
	w.player.dashInvuln = 0
	w.addEnemy(kindMist, w.player.pos.add(vec{8, 0}))
	for i := 0; i < 120 && w.state == stateBattle; i++ {
		h.tick()
	}
	if w.state != stateDefeat {
		t.Fatalf("expected death in battle: state=%v hp=%d", w.state, w.player.hp)
	}
}

// clearViaTransition finishes the current stage inside a real Update tick.
func clearViaTransition(h *harness) {
	h.t.Helper()
	w := h.g.w
	w.bossDefeated = true
	w.hitstop = 0
	h.tick()
	if w.state != stateStageClear {
		h.t.Fatalf("expected StageClear: state=%v", w.state)
	}
}

func TestEliteRewardsOnEveryExitAndAtomicSettlement(t *testing.T) {
	h := newHarness(t, 194, 1280, 720)
	s, path := attachTestProfile(t, h)
	w := h.g.w
	s.mutate(func(p *profile) {
		p.Settings.TutorialDone = true
		p.Stats.EliteKills, p.Stats.TotalKills = 19, 19
	})
	h.g.attachProfile(s)
	h.startWithSpace()
	killElite := func() {
		h.quietBattle()
		id := w.addEliteEnemy(kindMist, vec{500, 310}, eliteSwift)
		w.killEnemy(enemyByID(w, id))
	}
	writes := 0
	s.writeAtomic = func(path string, p profile) error {
		writes++
		return writeProfileAtomic(path, p)
	}
	check := func(elites, shards, runs, wins int) {
		t.Helper()
		p := newProfileStore(path).snapshot()
		if writes != 1 || p.Stats.EliteKills != elites || p.Stats.TotalKills != elites ||
			p.Meta.Shards != shards || len(p.Meta.RecentRuns) != runs || p.Stats.Wins != wins {
			t.Fatalf("writes=%d, stats=%+v, shards=%d, history=%d", writes, p.Stats, p.Meta.Shards, len(p.Meta.RecentRuns))
		}
		writes = 0
	}
	killElite()
	h.key(ui.KeyEscape)
	h.key(ui.KeyT)
	shards := eliteShardReward + achievementShardBonus
	check(20, shards, 1, 0)
	if !s.isAchievementLit("elite-hunter") || h.g.toastTitle != "百魇猎手" {
		t.Fatal("pause abandon failed to award the elite achievement")
	}
	h.startWithSpace()
	writes = 0
	killElite()
	dieOnNextTouch(h)
	shards += eliteShardReward
	check(21, shards, 1, 0)
	h.key(ui.KeyR)
	if writes != 0 {
		t.Fatal("retry after death re-committed the failed attempt")
	}
	killElite()
	h.key(ui.KeyEscape)
	h.key(ui.KeyR)
	shards += eliteShardReward
	check(22, shards, 1, 0)
	w.stage = len(stageDefs) - 1
	killElite()
	w.stageHits = 1
	w.stageTime = 600
	clearViaTransition(h)
	shards += eliteShardReward + stageClearShardReward
	check(23, shards, 1, 0)
	h.key(ui.KeyEnter)
	shards += victoryShardBonus + 2*achievementShardBonus // first win and victory after death
	check(23, shards, 2, 1)
	h.g.onRunEnded(true)
	m := s.metaSnapshot()
	if writes != 0 || m.Shards != shards || m.AscensionWins[0] != 1 || m.RecentRuns[0].Defeats != 1 {
		t.Fatalf("duplicate or partial end-of-run settlement: %+v", m)
	}
}

func TestProfileRetryNeverDoubleCountsLifetimeStats(t *testing.T) {
	h := newHarness(t, 22, 1280, 720)
	store, _ := attachTestProfile(t, h)
	w := h.g.w
	stats := func() profileStats { return store.statsSnapshot() }

	h.startWithSpace()
	h.quietBattle()
	if s := stats(); s.Runs != 1 || s.TotalKills != 0 {
		t.Fatalf("start of run stats: %+v", s)
	}

	// Attempt 1 on stage 0 fails after 10 kills, 2 QTEs and >=20s battle time.
	w.stageKills, w.stageQtes, w.stageTime = 10, 2, 20
	h.ticks(3)
	dieOnNextTouch(h)
	s1 := stats()
	seg1Sec := h.g.segCommittedTime
	if s1.TotalKills != 10 || s1.TotalQtes != 2 || s1.Defeats != 1 || s1.Runs != 1 || s1.Wins != 0 ||
		s1.TotalSeconds != seg1Sec {
		t.Fatalf("after first defeat: %+v (seg1Sec=%v)", s1, seg1Sec)
	}

	// R retry must not re-add attempt 1 and is not a defeat.
	h.key(ui.KeyR)
	if w.state != stateBattle || w.stageKills != 0 || w.stageTime != 0 {
		t.Fatalf("R retry state/counters: state=%v kills=%d time=%v", w.state, w.stageKills, w.stageTime)
	}
	h.ticks(5)
	if s := stats(); s.TotalKills != 10 || s.TotalSeconds != s1.TotalSeconds || s.Defeats != 1 {
		t.Fatalf("R on already-recorded defeat changed stats: before=%+v after=%+v", s1, s)
	}

	// Attempt 2 also fails: 8 kills, 1 QTE, >=15s battle time.
	w.stageKills, w.stageQtes, w.stageTime = 8, 1, 15
	dieOnNextTouch(h)
	s2 := stats()
	seg2Sec := h.g.segCommittedTime
	if s2.TotalKills != 18 || s2.TotalQtes != 3 || s2.Defeats != 2 || s2.Runs != 1 ||
		s2.TotalSeconds != s1.TotalSeconds+seg2Sec {
		t.Fatalf("after second defeat (double-count?): got %+v, want kills=18 qtes=3 sec=%v defeats=2",
			s2, s1.TotalSeconds+seg2Sec)
	}

	// Attempt 3 succeeds on stage 0 with 5 kills, 1 QTE.
	h.key(ui.KeyR)
	h.quietBattle()
	w.stageKills, w.stageQtes, w.stageTime = 5, 1, 12
	clearViaTransition(h)
	s3 := stats()
	seg3Sec := h.g.segCommittedTime
	if s3.TotalKills != 23 || s3.TotalQtes != 4 || s3.TotalSeconds != s2.TotalSeconds+seg3Sec ||
		s3.NoHitStages != 1 || s3.Wins != 0 {
		t.Fatalf("stage 0 clear after retries: got %+v, prev=%+v seg3Sec=%v", s3, s2, seg3Sec)
	}

	// Advance to stage 1 and stage 2 and clear them with known counters.
	nextStage := func(kills, qtes int) profileStats {
		t.Helper()
		h.key(ui.KeySpace) // StageClear -> Upgrade
		h.key(ui.Key1)     // Upgrade -> next Intro
		h.key(ui.KeySpace) // Intro -> Battle (resets attempt baseline)
		h.quietBattle()
		before := stats()
		w.stageKills, w.stageQtes, w.stageTime = kills, qtes, 8
		clearViaTransition(h)
		after := stats()
		if after.TotalKills != before.TotalKills+kills || after.TotalQtes != before.TotalQtes+qtes {
			t.Fatalf("stage clear segment delta wrong: before=%+v after=%+v added=(%d,%d)", before, after, kills, qtes)
		}
		return after
	}
	// We are on stage 0's StageClear after attempt 3; nextStage advances to
	// stage 1's Battle, sets 4 kills, and clears stage 1 back to its StageClear.
	nextStage(4, 2)
	h.key(ui.KeySpace) // StageClear -> Upgrade
	h.key(ui.Key1)     // -> Intro stage 2
	h.key(ui.KeySpace) // -> Battle stage 2
	h.quietBattle()
	if w.stage != 2 || w.state != stateBattle {
		t.Fatalf("expected battle on stage index 2, got stage=%d state=%v", w.stage, w.state)
	}
	beforeLastClear := stats()
	w.stageKills, w.stageQtes, w.stageTime = 3, 1, 6
	clearViaTransition(h)
	sLastClear := stats()
	if sLastClear.TotalKills != beforeLastClear.TotalKills+3 || sLastClear.Wins != 0 {
		t.Fatalf("final stage clear before confirm: before=%+v after=%+v", beforeLastClear, sLastClear)
	}

	// Confirm final StageClear -> Victory: only run-level counters change;
	// lifetime kills/qtes/seconds must NOT be added a second time.
	// Advance from stage index 2 clear through one more draft to final stage 3.
	h.key(ui.KeySpace) // StageClear -> Upgrade
	h.key(ui.Key1)     // -> Intro stage 4 (index 3)
	h.key(ui.KeySpace) // -> Battle stage 4 (index 3)
	h.quietBattle()
	if w.stage != 3 || w.state != stateBattle {
		t.Fatalf("expected battle on final stage index 3, got stage=%d state=%v", w.stage, w.state)
	}
	w.stageKills, w.stageQtes, w.stageTime = 4, 0, 5
	clearViaTransition(h)
	sFinalClear := stats()
	h.key(ui.KeySpace)
	if w.state != stateVictory {
		t.Fatalf("final clear confirm: state=%v, want victory", w.state)
	}
	sv := stats()
	var wantBest float64
	for _, sum := range w.stageSummaries {
		wantBest += sum.time
	}
	if sv.Runs != 1 || sv.Wins != 1 || sv.WinsAfterRetry != 1 || sv.Defeats != 2 ||
		sv.TotalKills != sFinalClear.TotalKills || sv.TotalQtes != sFinalClear.TotalQtes ||
		sv.TotalSeconds != sFinalClear.TotalSeconds || sv.BestTime != wantBest {
		t.Fatalf("victory ledger mismatch:\n got %+v\nwant BestTime=%v totals from last clear=%+v", sv, wantBest, sLastClear)
	}
	// Failed-attempt times must NOT be inside BestTime, and BestStage reaches 4.
	if sv.BestStage != 4 || !(sv.BestTime < sv.TotalSeconds-10) {
		t.Fatalf("BestTime should exclude failed attempt durations: BestTime=%v TotalSeconds=%v", sv.BestTime, sv.TotalSeconds)
	}
	h.ticks(5)
	if after := stats(); after != sv {
		t.Fatalf("ticks on Victory screen changed stats: %+v -> %+v", sv, after)
	}
}

func TestProfileManualRetryDoesNotUnlockNeverGiveUp(t *testing.T) {
	h := newHarness(t, 25, 1280, 720)
	store, _ := attachTestProfile(t, h)
	w := h.g.w
	h.startWithSpace()
	h.quietBattle()

	// Stage 0 clear (10 kills), then pause and press R to practice the stage
	// (manual restart, never died), then clear and beat stages 2 and 3.
	w.stageKills, w.stageQtes = 10, 2
	clearViaTransition(h)
	h.key(ui.KeySpace) // -> Upgrade
	h.key(ui.Key1)     // -> Intro stage 1
	h.key(ui.KeySpace) // -> Battle stage 1
	h.quietBattle()

	w.stageKills, w.stageQtes = 7, 1
	h.key(ui.KeyEscape)
	if !w.paused {
		t.Fatal("Esc did not pause")
	}
	h.key(ui.KeyR) // manual restart on stage 1 after 7 kills
	if w.state != stateBattle || w.paused || w.stage != 1 {
		t.Fatalf("pause R did not restart current stage: state=%v paused=%v stage=%d", w.state, w.paused, w.stage)
	}
	h.quietBattle()
	if s := store.statsSnapshot(); s.TotalKills != 17 || s.Defeats != 0 {
		t.Fatalf("manual R segment commit: kills=%d defeats=%d, want 17/0", s.TotalKills, s.Defeats)
	}

	// Clear stage 1, stage 2 (boss) and stage 3, then confirm victory on stage 4.
	w.stageKills, w.stageQtes = 6, 0
	clearViaTransition(h)
	h.key(ui.KeySpace)
	h.key(ui.Key1)
	h.key(ui.KeySpace)
	h.quietBattle()
	w.stageKills, w.stageQtes = 3, 0
	clearViaTransition(h)
	h.key(ui.KeySpace) // -> Upgrade for stage 4
	h.key(ui.Key1)     // -> Intro stage 4 (index 3)
	h.key(ui.KeySpace) // -> Battle stage 4
	h.quietBattle()
	w.stageKills, w.stageQtes = 8, 1
	clearViaTransition(h)
	h.key(ui.KeySpace)
	if w.state != stateVictory {
		t.Fatalf("expected victory, got %v", w.state)
	}
	s := store.statsSnapshot()
	if s.Runs != 1 || s.Wins != 1 || s.TotalKills != 34 || s.TotalQtes != 4 ||
		s.WinsAfterRetry != 0 || s.Defeats != 0 {
		t.Fatalf("manual-retry victory stats: %+v", s)
	}
	if unlockedSet(s)["never-give-up"] {
		t.Fatal("never-give-up unlocked without a real defeat")
	}

	// Next run: abandon from pause via T must not create a second run record
	// for the same run nor count manual retries as defeats.
	h.key(ui.KeyT) // Victory -> Title
	h.startWithSpace()
	h.quietBattle()
	w.stageKills = 4
	h.key(ui.KeyEscape)
	h.key(ui.KeyT) // abandon to title
	s = store.statsSnapshot()
	if w.state != stateTitle || s.Runs != 2 || s.Wins != 1 || s.TotalKills != 38 {
		t.Fatalf("abandon run stats: state=%v stats=%+v (want Runs=2 Wins=1 Kills=38)", w.state, s)
	}
}
