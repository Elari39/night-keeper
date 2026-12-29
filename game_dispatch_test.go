package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestPauseRecordsOverlayReturnsToPauseAndFreezesWorld(t *testing.T) {
	h := newHarness(t, 77, 1280, 720)
	_, _ = attachTestProfile(t, h)
	h.startWithSpace()
	h.quietBattle()
	w := h.g.w
	w.stageKills = 3
	runTimeAtPause := w.runTime

	h.key(ui.KeyEscape)
	if !w.paused {
		t.Fatal("Esc did not pause")
	}
	runTimeAtPause = w.runTime
	h.key(ui.KeyL)
	if !h.g.recordsOpen || !h.g.recordsReturnToPause || w.state != stateBattle || !w.paused {
		t.Fatalf("L on pause should open records from pause: open=%v fromPause=%v state=%v paused=%v",
			h.g.recordsOpen, h.g.recordsReturnToPause, w.state, w.paused)
	}
	// While records are open from pause, Enter/Esc close ONLY the overlay
	// (must not toggle pause off, retry or abandon the run).
	h.ticks(5)
	if w.runTime != runTimeAtPause || w.stageKills != 3 {
		t.Fatal("world advanced while records overlay was open over pause")
	}
	h.key(ui.KeyEnter)
	if h.g.recordsOpen || !w.paused || w.state != stateBattle || w.stageKills != 3 {
		t.Fatalf("closing pause-records should leave battle paused: open=%v paused=%v state=%v",
			h.g.recordsOpen, w.paused, w.state)
	}
	// Reopen and click on a non-pager area (closes and returns to pause).
	h.key(ui.KeyL)
	h.tt.ClickAt(640, 300)
	h.tick()
	if h.g.recordsOpen || !w.paused || w.state != stateBattle {
		t.Fatalf("click close on pause-records should return to pause: open=%v paused=%v", h.g.recordsOpen, w.paused)
	}
	// Esc resumes normally once records is closed.
	h.key(ui.KeyEscape)
	if w.paused {
		t.Fatal("Esc after closing pause-records did not resume")
	}

	// Draw smoke over paused battle with records open (pause again first).
	h.key(ui.KeyEscape)
	if !w.paused {
		t.Fatal("Esc did not re-pause battle")
	}
	h.key(ui.KeyL)
	if !h.g.recordsOpen {
		t.Fatal("L on re-paused battle did not open records")
	}
	h.g.skipDraw = false
	h.tt.Frame()
	if !h.g.recordsOpen {
		t.Fatal("frame draw closed records")
	}
	h.g.skipDraw = true
}

func TestDispatchTargetNeverLeaksAcrossScreens(t *testing.T) {
	g := &nightGame{w: newWorld(78)}
	w := g.w
	w.state = stateTitle
	// A Setup button target dispatched while on Title must be ignored.
	g.dispatchTarget(uiTarget{kind: targetSetupCTA})
	if w.state != stateTitle {
		t.Fatalf("setup CTA leaked from Title: state=%v", w.state)
	}
	g.dispatchTarget(uiTarget{kind: targetTitleCTA})
	if w.state != stateSetup {
		t.Fatalf("title CTA dispatch failed: state=%v", w.state)
	}
	g.dispatchTarget(uiTarget{kind: targetUpgradeCard, index: 0})
	if w.state != stateSetup {
		t.Fatalf("upgrade card target leaked into Setup: state=%v", w.state)
	}

	// Defeat and Upgrade blank-click contracts preserved via effectiveClickTarget.
	w.state = stateDefeat
	if got := g.effectiveClickTarget(uiTarget{}); got.kind != targetDefeatRetry {
		t.Fatalf("defeat blank target = %v, want retry", got)
	}
	w.state = stateUpgrade
	if got := g.effectiveClickTarget(uiTarget{}); got.kind != targetNone {
		t.Fatalf("upgrade blank click must stay targetNone, got %v", got)
	}
	w.state = stateBattle
	if got := g.effectiveClickTarget(uiTarget{}); got.kind != targetNone {
		t.Fatalf("battle blank click must stay targetNone, got %v", got)
	}
}

func TestPagingBoundsAndContainerRects(t *testing.T) {
	cases := []struct{ total, page, per, wantS, wantE int }{
		{0, 0, 8, 0, 0},
		{7, 0, 8, 0, 7},
		{20, 0, 8, 0, 8},
		{20, 2, 8, 16, 20},
		{20, 99, 8, 16, 20},
		{20, -3, 8, 0, 8},
		{9, 1, 8, 8, 9},
	}
	for _, tc := range cases {
		s, e := pagedBounds(tc.total, tc.page, tc.per)
		if s != tc.wantS || e != tc.wantE {
			t.Errorf("pagedBounds(%d,%d,%d) = (%d,%d), want (%d,%d)", tc.total, tc.page, tc.per, s, e, tc.wantS, tc.wantE)
		}
	}
	if weaponPages(6) != 1 || weaponPages(7) != 2 || weaponPages(13) != 3 {
		t.Fatal("weaponPages miscounts")
	}
	if recordsPageCount(7) != 1 || recordsPageCount(9) != 2 || recordsPageCount(0) != 0 {
		t.Fatal("recordsPageCount miscounts")
	}

	overlap := func(a, b boxRect) bool {
		return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
	}
	panel := recordsPanelRect()
	var cards []boxRect
	for i := 0; i < recordsPageSize; i++ {
		r := achievementCardRect(i)
		if r.x < panel.x || r.y < panel.y || r.x+r.w > panel.x+panel.w || r.y+r.h > panel.y+panel.h {
			t.Fatalf("achievement slot %d outside records panel: %+v", i, r)
		}
		for _, prev := range cards {
			if overlap(r, prev) {
				t.Fatalf("achievement cards overlap: %+v and %+v", r, prev)
			}
		}
		for _, fixed := range []boxRect{recordsPrevPageRect(), recordsNextPageRect(), recordsCloseRect()} {
			if overlap(r, fixed) {
				t.Fatalf("achievement card %d overlaps pager/close: %+v", i, r)
			}
		}
		cards = append(cards, r)
	}
	if overlap(setupWeaponPrevRect(), setupWeaponNextRect()) {
		t.Fatal("weapon pager buttons overlap")
	}
	for i, r := range weaponCardRects() {
		br := boxRect{float64(r.X), float64(r.Y), float64(r.W), float64(r.H)}
		if overlap(setupWeaponPrevRect(), br) || overlap(setupWeaponNextRect(), br) {
			t.Fatalf("weapon pager overlaps weapon card %d", i)
		}
	}
	if !overlap(setupReducedRect(), setupCTARect()) && overlap(setupWeaponPrevRect(), setupReducedRect()) {
		t.Fatal("weapon pager overlaps reduced switch")
	}
}

func TestPauseRecordsLKeyDoesNotAlsoTriggerFOrPauseToggles(t *testing.T) {
	h := newHarness(t, 80, 1280, 720)
	h.startWithSpace()
	h.quietBattle()
	h.key(ui.KeyP) // pause
	h.key(ui.KeyL)
	if !h.g.recordsOpen {
		t.Fatal("L in pause did not open records")
	}
	// F while records open over pause must NOT toggle reduced behind overlay.
	beforeReduced := h.g.ui.reduced
	h.key(ui.KeyF)
	if h.g.ui.reduced != beforeReduced {
		t.Fatal("F toggled reduced flashing while records overlay open")
	}
}
