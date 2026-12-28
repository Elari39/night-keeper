package main

import (
	"math"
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

func TestProfileRecordsVictoryAbandonAndDefeat(t *testing.T) {
	h := newHarness(t, 21, 1280, 720)
	store, _ := attachTestProfile(t, h)
	w := h.g.w
	stats := func() profileStats { return store.snapshot().Stats }

	if got := stats().Runs; got != 0 {
		t.Fatalf("Runs before starting = %d, want 0", got)
	}
	h.startWithSpace()
	h.quietBattle()
	if got := stats().Runs; got != 1 {
		t.Fatalf("Runs after entering the first run = %d, want 1", got)
	}

	// Stage 0: flawless clear records the stage and unlocks 清风两袖.
	w.stage = 0
	w.stageTime, w.stageKills, w.stageQtes, w.stageHits = 10, 5, 2, 0
	w.bossDefeated = true
	h.tick()
	if w.state != stateStageClear {
		t.Fatalf("stage 0 bossDefeated: state=%v, want stage clear", w.state)
	}
	if s := stats(); s.BestStage != 1 || s.NoHitStages != 1 || s.Wins != 0 || s.TotalQtes != 0 {
		t.Fatalf("after stage 0: %+v", s)
	}
	if h.g.toastTitle != "清风两袖" || h.g.toastAt != h.g.steps {
		t.Fatalf("toast after stage 0 = %q at %v (steps %v)", h.g.toastTitle, h.g.toastAt, h.g.steps)
	}

	// Confirm the stage clear and pick the first draft card to reach stage 1.
	h.key(ui.KeySpace)
	if w.state != stateUpgrade {
		t.Fatalf("confirm stage 0 clear: state=%v, want upgrade", w.state)
	}
	h.key(ui.Key1)
	if w.state != stateIntro || w.stage != 1 {
		t.Fatalf("choose upgrade: state=%v stage=%d, want intro stage 1", w.state, w.stage)
	}
	h.key(ui.KeySpace)
	h.quietBattle()

	// Stage 1: taking a hit keeps NoHitStages at 1.
	w.stageTime, w.stageKills, w.stageQtes, w.stageHits = 8, 7, 1, 1
	w.bossDefeated = true
	h.tick()
	if s := stats(); s.BestStage != 2 || s.NoHitStages != 1 {
		t.Fatalf("after stage 1: %+v", s)
	}
	h.key(ui.KeySpace)
	if w.state != stateUpgrade {
		t.Fatalf("confirm stage 1 clear: state=%v, want upgrade", w.state)
	}
	h.key(ui.Key1)
	if w.state != stateIntro || w.stage != 2 {
		t.Fatalf("choose second upgrade: state=%v stage=%d, want intro stage 2", w.state, w.stage)
	}
	h.key(ui.KeySpace)
	h.quietBattle()

	// Final stage clear does not end the run until the player confirms.
	w.stageTime, w.stageKills, w.stageQtes, w.stageHits = 5, 3, 4, 0
	w.bossDefeated = true
	w.levels[upEdge] = 2
	w.runTime = 300
	w.retries = 1
	w.kills = 15
	h.tick()
	if w.state != stateStageClear {
		t.Fatalf("final stage clear: state=%v", w.state)
	}
	if s := stats(); s.BestStage != 3 || s.NoHitStages != 2 || s.Wins != 0 || s.TotalKills != 0 || s.TotalQtes != 0 || s.MaxedRune {
		t.Fatalf("final clear before confirm should not finish the run: %+v", s)
	}
	before := h.g.toastAt

	// Confirming the final clear records the victory and flashes all new badges.
	h.key(ui.KeySpace)
	if w.state != stateVictory {
		t.Fatalf("confirm final clear: state=%v, want victory", w.state)
	}
	s := stats()
	if s.Runs != 1 || s.Wins != 1 || s.BestStage != 3 || s.NoHitStages != 2 {
		t.Fatalf("victory counters: %+v", s)
	}
	if math.Abs(s.BestTime-300) > 0.05 || math.Abs(s.TotalSeconds-300) > 0.05 {
		t.Fatalf("victory times: best=%v total=%v, want ~300", s.BestTime, s.TotalSeconds)
	}
	if s.TotalKills != 15 || s.TotalQtes != 7 || !s.MaxedRune || s.WinsAfterRetry != 1 {
		t.Fatalf("victory totals: %+v", s)
	}
	unlocked := unlockedAchievementCount(s)
	if unlocked != 5 {
		t.Fatalf("unlocked after victory = %d, want 5 (%+v)", unlocked, unlockedSet(s))
	}
	if h.g.toastTitle != "初灯长明 等 4 项印记" || h.g.toastAt != h.g.steps || h.g.toastAt == before {
		t.Fatalf("victory toast = %q at %v (before %v steps %v)", h.g.toastTitle, h.g.toastAt, before, h.g.steps)
	}
	// Further ticks on the same screen must not record the run twice.
	h.ticks(3)
	if after := stats(); after.Runs != 1 || after.Wins != 1 || after.TotalKills != 15 || after.TotalSeconds != s.TotalSeconds {
		t.Fatalf("victory screen ticks changed stats: %+v", after)
	}

	// Second run: abandon from the pause menu mid-stage-2; partial stage data
	// (summaries plus the live stage counters) is folded in exactly once.
	h.key(ui.KeyT)
	if w.state != stateTitle {
		t.Fatalf("T on victory: state=%v, want title", w.state)
	}
	h.startWithSpace()
	h.quietBattle()
	if got := stats().Runs; got != 2 {
		t.Fatalf("Runs after second run start = %d, want 2", got)
	}
	w.stage = 1
	w.stageQtes = 3
	w.stageKills = 4
	w.stageHits = 1
	w.kills = 4
	w.runTime = 12
	w.stageSummaries = []stageSummary{{stage: 0, time: 6, kills: 2, qtes: 1, hits: 0}}
	h.key(ui.KeyEscape)
	if !w.paused {
		t.Fatal("Esc did not pause the battle")
	}
	h.key(ui.KeyT)
	if w.state != stateTitle || w.paused {
		t.Fatalf("T in pause menu: state=%v paused=%v, want clean title", w.state, w.paused)
	}
	s = stats()
	if s.Runs != 2 || s.Wins != 1 || s.BestStage != 3 || s.NoHitStages != 2 || !s.MaxedRune || s.WinsAfterRetry != 1 {
		t.Fatalf("after abandon: %+v", s)
	}
	if s.TotalKills != 19 || s.TotalQtes != 11 {
		t.Fatalf("after abandon totals: kills=%d qtes=%d, want 19/11", s.TotalKills, s.TotalQtes)
	}
	if math.Abs(s.BestTime-300) > 0.05 || math.Abs(s.TotalSeconds-312) > 0.05 {
		t.Fatalf("after abandon times: best=%v total=%v, want 300/~312", s.BestTime, s.TotalSeconds)
	}
	if unlockedAchievementCount(s) != 5 {
		t.Fatalf("abandon unlocked %d, want still 5 (%+v)", unlockedAchievementCount(s), unlockedSet(s))
	}
	h.ticks(2)
	if after := stats(); after.Runs != 2 || after.TotalKills != 19 || after.TotalQtes != 11 {
		t.Fatalf("title ticks after abandon changed stats: %+v", after)
	}

	// Third run: die during a tick, confirm the defeat is recorded once, and R
	// retries without counting a new run.
	h.startWithSpace()
	h.quietBattle()
	if got := stats().Runs; got != 3 {
		t.Fatalf("Runs after third run start = %d, want 3", got)
	}
	w.player.hp = 1
	w.player.invuln = 0
	w.player.dashTimer = 0
	w.player.dashInvuln = 0
	w.kills = 2
	w.stageQtes = 2
	w.runTime = 7
	w.stage = 0
	w.addEnemy(kindMist, w.player.pos.add(vec{26, 0}))
	dead := false
	for i := 0; i < 400; i++ {
		h.tick()
		if w.state == stateDefeat {
			dead = true
			break
		}
	}
	if !dead {
		t.Fatalf("could not die during battle ticks: hp=%d state=%v enemies=%d", w.player.hp, w.state, len(w.enemies))
	}
	s = stats()
	if s.Runs != 3 || s.Wins != 1 || s.TotalKills != 21 || s.TotalQtes != 13 {
		t.Fatalf("after defeat: %+v", s)
	}
	if math.Abs(s.TotalSeconds-319) > 5 {
		t.Fatalf("TotalSeconds after defeat = %v, want about 319", s.TotalSeconds)
	}
	h.ticks(2)
	if after := stats(); after.Runs != 3 || after.TotalKills != 21 || after.TotalQtes != 13 {
		t.Fatalf("defeat ticks changed stats: %+v", after)
	}
	h.key(ui.KeyR)
	if w.state != stateBattle {
		t.Fatalf("R on defeat: state=%v, want battle", w.state)
	}
	h.ticks(2)
	if after := stats(); after.Runs != 3 || after.Wins != 1 || after.TotalKills != 21 {
		t.Fatalf("retry changed run counters: %+v", after)
	}
}
