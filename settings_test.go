package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSettingsOverlayOpenFromTitleAndPauseAndPersist(t *testing.T) {
	h := newHarness(t, 88, 1280, 720)
	store, _ := attachTestProfile(t, h)

	// Title: click the 设置 button -> opens without entering setup.
	sr := titleSettingsRect()
	mx, my := h.viewPoint(sr.x+sr.w/2, sr.y+sr.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	if !h.g.settingsOpen || h.g.w.state != stateTitle || h.g.settingsReturnToPause {
		t.Fatalf("title settings click: open=%v state=%v fromPause=%v",
			h.g.settingsOpen, h.g.w.state, h.g.settingsReturnToPause)
	}

	// Master volume default 1.0: minus -> 0.9.
	m0 := settingsRowMinusRect(0)
	h.tt.ClickAt(float32(m0.x+m0.w/2), float32(m0.y+m0.h/2))
	h.tick()
	if got := h.g.prefs.MasterVolume; got < 0.89 || got > 0.91 {
		t.Fatalf("master volume after minus = %.3f, want ~0.9", got)
	}

	h.dispatchViaRowClick(t, 5, 1) // ReducedMotion on (row 5) via row body
	if !h.g.prefs.ReducedMotion {
		t.Fatal("reduced motion row click did not enable")
	}
	// ReducedMotion alone must not turn on ReducedFlash.
	if h.g.ui.reduced {
		t.Fatal("ReducedMotion also turned on ReducedFlash")
	}
	// ReducedFlash (row 4) toggles on without flipping ReducedMotion off.
	h.dispatchViaRowClick(t, 4, 1)
	if !h.g.ui.reduced || !h.g.prefs.ReducedMotion {
		t.Fatalf("independent flags wrong: flash=%v motion=%v", h.g.ui.reduced, h.g.prefs.ReducedMotion)
	}

	// Close with Esc: returns to title and persists to store/disk.
	h.key(ui.KeyEscape)
	if h.g.settingsOpen || h.g.w.state != stateTitle {
		t.Fatalf("Esc did not close title settings: open=%v state=%v", h.g.settingsOpen, h.g.w.state)
	}
	saved := store.settings()
	if saved.MasterVolume < 0.89 || saved.MasterVolume > 0.91 || !saved.ReducedMotion || !saved.ReducedFlash {
		t.Fatalf("store settings not persisted: %+v", saved)
	}

	// Pause: open settings with O, close with Esc -> still paused (not resumed!).
	h.startWithSpace()
	h.quietBattle()
	h.key(ui.KeyEscape) // pause
	h.key(ui.KeyO)
	if !h.g.settingsOpen || !h.g.settingsReturnToPause || !h.g.w.paused {
		t.Fatalf("O on pause settings: open=%v fromPause=%v paused=%v",
			h.g.settingsOpen, h.g.settingsReturnToPause, h.g.w.paused)
	}
	h.key(ui.KeyEscape)
	if h.g.settingsOpen || !h.g.w.paused || h.g.w.state != stateBattle {
		t.Fatalf("closing pause settings should stay paused: open=%v paused=%v state=%v",
			h.g.settingsOpen, h.g.w.paused, h.g.w.state)
	}
}

func (h *harness) dispatchViaRowClick(t *testing.T, row int, dir int) {
	t.Helper()
	r := settingsRowRect(row)
	mx, my := h.viewPoint(r.x+60, r.y+r.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
}

func TestRebindCaptureSwapReservedKeysAndBattleEffect(t *testing.T) {
	h := newHarness(t, 89, 1280, 720)
	h.startWithSpace()
	h.quietBattle()
	// Pause then open settings via O; start rebind of Attack (index 0).
	h.key(ui.KeyP)
	h.key(ui.KeyO)
	g := h.g
	if !g.settingsOpen {
		t.Fatal("O in pause did not open settings")
	}
	// Click attack keycap (index bindAttack = 0).
	br := settingsBindRect(bindAttack)
	h.tt.ClickAt(float32(br.x+br.w/2), float32(br.y+br.h/2))
	h.tick()
	if g.bindCapture != bindAttack {
		t.Fatalf("click attack keycap set bindCapture=%d, want %d", g.bindCapture, bindAttack)
	}

	// Press reserved M: must NOT bind M, must NOT toggle mute, stays capturing.
	mutedBefore := g.muted
	h.key(ui.KeyM)
	if g.prefs.Binds[bindAttack] != 0 || g.muted != mutedBefore || g.bindCapture != bindAttack {
		t.Fatalf("reserved key M escaped capture or toggled mute: capture=%d muted=%v", g.bindCapture, g.muted)
	}
	if g.noticeText == "" {
		t.Fatal("reserved key notice missing")
	}

	// Bind Attack to Q (Q is not default-used by any of the 7 actions -> Binds[0]=Q).
	h.key(ui.KeyQ)
	if g.bindCapture != -1 || g.bindLabel(bindAttack) != "Q" {
		t.Fatalf("attack rebind to Q failed: capture=%d label=%s", g.bindCapture, g.bindLabel(bindAttack))
	}

	// Bind Dash (bindDash=1) to Q too -> conflict SWAP: Attack gets old Dash
	// key (Space) and Dash gets Q.
	brDash := settingsBindRect(bindDash)
	h.tt.ClickAt(float32(brDash.x+brDash.w/2), float32(brDash.y+brDash.h/2))
	h.tick()
	h.key(ui.KeyQ)
	if g.bindLabel(bindDash) != "Q" || g.bindLabel(bindAttack) != "Space" {
		t.Fatalf("conflict swap failed: attack=%s dash=%s, want attack=Space dash=Q",
			g.bindLabel(bindAttack), g.bindLabel(bindDash))
	}
	// Old hardcoded J must no longer attack.
	w := g.w
	w.paused = false // resume for battle check
	g.settingsOpen = false
	h.quietBattle()
	stone := h.addRestingStone(80, 0)
	h.tt.KeyDown(ui.KeyJ)
	h.ticks(20)
	h.tt.KeyUp(ui.KeyJ)
	if stone.hp != stone.maxHP {
		t.Fatalf("old J key still attacked after rebind: hp=%d", stone.hp)
	}
	// After swap: Attack = Space, Dash = Q. Space must attack (and NOT dash).
	h.tt.KeyDown(ui.KeySpace)
	h.ticks(20)
	h.tt.KeyUp(ui.KeySpace)
	if stone.hp >= stone.maxHP {
		t.Fatalf("swapped Attack=Space did not hit enemy: hp=%d", stone.hp)
	}
	if g.w.player.dashCooldown != 0 {
		t.Fatal("Space should no longer trigger dash after dash rebound to Q")
	}
	// Q now triggers dash, not attack.
	hpAfter := stone.hp
	h.tt.KeyDown(ui.KeyQ)
	h.ticks(3)
	h.tt.KeyUp(ui.KeyQ)
	if w.player.dashCooldown <= 0 {
		t.Fatal("swapped Dash=Q did not start dash")
	}
	if stone.hp != hpAfter {
		t.Fatalf("Dash=Q dealt attack damage: hp %d -> %d", hpAfter, stone.hp)
	}

	// Reset defaults via store/live resets bindings.
	g.resetSettingsDefaults()
	if g.bindLabel(bindAttack) != "J" || g.bindLabel(bindDash) != "Space" {
		t.Fatalf("reset did not restore default keybinds: attack=%s dash=%s",
			g.bindLabel(bindAttack), g.bindLabel(bindDash))
	}
}

func TestFullscreenRequestAndWindowSizePersistence(t *testing.T) {
	h := newHarness(t, 90, 1280, 720)
	store, _ := attachTestProfile(t, h)
	g := h.g
	called := 0
	g.onToggleFullscreen = func() { called++ }

	// F11 calls the window hook instead of mutating g.fullscreen directly;
	// real queryFullscreen drives state sync.
	fakeFS := false
	g.queryFullscreen = func() bool { return fakeFS }
	g.onToggleFullscreen = func() { called++; fakeFS = !fakeFS }
	h.key(ui.KeyF11)
	h.tick()
	if called != 1 || !g.fullscreen {
		t.Fatalf("F11 toggle hook/sync failed: called=%d fullscreen=%v", called, g.fullscreen)
	}
	if !store.settings().Fullscreen {
		t.Fatalf("fullscreen setting not persisted: %+v", store.settings())
	}

	// Exiting fullscreen via settings row 9 click: use fresh harness without
	// query hook so deterministic headless path runs.
	h2 := newHarness(t, 91, 1280, 720)
	store2, _ := attachTestProfile(t, h2)
	h2.key(ui.KeyO)
	row9 := settingsRowRect(9)
	h2.tt.ClickAt(float32(row9.x+60), float32(row9.y+row9.h/2))
	h2.tick()
	if !h2.g.fullscreen || !store2.settings().Fullscreen {
		t.Fatalf("settings fullscreen row toggle failed: fs=%v store=%+v", h2.g.fullscreen, store2.settings())
	}
	// Window content size persistence while not fullscreen (change reported by in.Size()).
	g2 := h2.g
	g2.fullscreen = false // window size memory only updates while windowed
	g2.viewContentW, g2.viewContentH = 1440, 810
	g2.lastWindowSaveStep = g2.steps - 120 // allow immediate settle write
	g2.syncProfile()
	s := store2.settings()
	if s.WindowW != 1440 || s.WindowH != 810 {
		t.Fatalf("window size not persisted: got %dx%d, want 1440x810", s.WindowW, s.WindowH)
	}
}

func TestWindowSizeMemoryAtFractionalDPILimit(t *testing.T) {
	h := newHarness(t, 195, 1280, 720)
	store, _ := attachTestProfile(t, h)
	g := h.g
	g.steps = 120
	g.viewContentW = minWindowContentW - 0.7
	g.viewContentH = minWindowContentH - 0.7
	g.syncProfile()
	got := store.settings()
	if got.WindowW != minWindowContentW || got.WindowH != minWindowContentH {
		t.Fatalf("DPI rounding discarded the minimum size: %dx%d", got.WindowW, got.WindowH)
	}

	g.steps += 120
	g.viewContentW = 1100
	g.viewContentH = 530
	g.syncProfile()
	if got := store.settings(); got.WindowW != minWindowContentW || got.WindowH != minWindowContentH {
		t.Fatalf("saved an undersized window: %dx%d", got.WindowW, got.WindowH)
	}
}

func TestSettingsLayoutRectsAndTargetMapping(t *testing.T) {
	overlap := func(a, b boxRect) bool {
		return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
	}
	panel := settingsPanelRect()
	g := &nightGame{w: newWorld(92), settingsOpen: true}
	checkNoOverlap := func(name string, r boxRect, others []boxRect) {
		if r.x < panel.x || r.y < panel.y || r.x+r.w > panel.x+panel.w || r.y+r.h > panel.y+panel.h {
			t.Errorf("%s outside settings panel: %+v", name, r)
		}
		for _, o := range others {
			if overlap(r, o) {
				t.Errorf("%s overlaps %+v: %+v", name, r, o)
			}
		}
	}

	closeR, resetR := settingsCloseRect(), settingsResetRect()
	checkNoOverlap("close", closeR, []boxRect{resetR})
	checkNoOverlap("reset", resetR, []boxRect{closeR})

	var rows []boxRect
	for row := 0; row < settingsRowCount; row++ {
		r := settingsRowRect(row)
		checkNoOverlap("row", r, append(append([]boxRect{}, rows...), closeR, resetR))
		rows = append(rows, r)
		m := settingsRowMinusRect(row)
		p := settingsRowPlusRect(row)
		if overlap(m, p) {
			t.Errorf("row %d minus and plus overlap", row)
		}
		g.settingsOpen = true
		if got := g.targetAtLogical(p.x+p.w/2, p.y+p.h/2); got.kind != targetSettingsPlus || int(got.index) != row {
			t.Errorf("row %d plus center maps to %+v", row, got)
		}
	}

	binds := []boxRect{}
	for a := 0; a < bindActionCount; a++ {
		br := settingsBindRect(a)
		for _, prev := range binds {
			if overlap(br, prev) {
				t.Fatalf("bind buttons %d overlap %+v", a, prev)
			}
		}
		checkNoOverlap("bind", br, append([]boxRect{closeR, resetR}, rows...))
		if got := g.targetAtLogical(br.x+br.w/2, br.y+br.h/2); got.kind != targetSettingsBind || int(got.index) != a {
			t.Errorf("bind %d center maps to %+v", a, got)
		}
		binds = append(binds, br)
	}
	// Title and pause settings buttons don't overlap their neighbors.
	if overlap(titleSettingsRect(), titleReducedRect()) {
		t.Error("title settings overlaps reduced pill")
	}
	if overlap(pauseSettingsRect(), pauseRows()[0]) || pauseSettingsRect().x+pauseSettingsRect().w > 924 {
		t.Error("pause settings button collides or leaves panel")
	}
	if overlap(pauseReplayRect(), pauseCombatStatsRect()) || overlap(pauseReplayRect(), pauseSettingsRect()) || pauseReplayRect().x < 356 {
		t.Error("pause replay button collides or leaves panel")
	}
}
