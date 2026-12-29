package main

import (
	"encoding/json"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAdditiveTutorialDoneFieldBackwardsCompatible(t *testing.T) {
	// A schema v2 file written BEFORE TutorialDone existed (field omitted)
	// unmarshals cleanly with TutorialDone=false and valid settings.
	s := defaultProfileSettings()
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	delete(decoded, "tutorialDone")
	body, _ := json.Marshal(decoded)
	var back profileSettings
	if err := json.Unmarshal(body, &back); err != nil || back.TutorialDone {
		t.Fatalf("omitted tutorialDone should default false: %+v err=%v", back, err)
	}
	if !validProfileSettings(back) {
		t.Fatal("settings without tutorialDone should still validate")
	}
}

func TestTutorialProgressesByActionsSkipAndPersists(t *testing.T) {
	h := newHarness(t, 101, 1280, 720)
	store, _ := attachTestProfile(t, h)
	w := h.g.w

	// Start first run from setup: tutorial becomes active and non-blocking.
	h.startWithSpace()
	h.quietBattle()
	if !h.g.tutorialActive || h.g.tutorialStep != 0 {
		t.Fatalf("first run did not start tutorial: active=%v step=%d", h.g.tutorialActive, h.g.tutorialStep)
	}
	// World still simulates with tutorial active (non-blocking).
	startX := w.player.pos.x
	h.tt.KeyDown(ui.KeyD)
	h.ticks(30)
	h.tt.KeyUp(ui.KeyD)
	if w.player.pos.x <= startX {
		t.Fatal("player did not move while tutorial active (tutorial must be non-blocking)")
	}
	// Movement >=120px advances step 0 -> step 1.
	if h.g.tutorialStep < 1 {
		t.Fatalf("movement did not advance tutorial step 0: moved=%.1f step=%d", h.g.tutorialMoved, h.g.tutorialStep)
	}

	// Simulate kills advancing step 1 then cut/dash advancing step 2.
	w.stageKills = 2
	h.ticks(2)
	if h.g.tutorialStep < 2 {
		t.Fatalf("kill did not advance tutorial to step 2: step=%d", h.g.tutorialStep)
	}
	w.Step(stepInput{dashPressed: true}) // inside pure step advances dashCooldown
	h.tick()                             // let Update's stepTutorial observe cooldown/events
	// Note w.Step called outside Update plus h.tick may run hitstop-free steps;
	// stepTutorial checks dashCooldown > 0 or timeout, either advances step 2.

	// Skip button rect maps to targetTutorialSkip in unpaused battle.
	skipR := tutorialSkipRect()
	sx, sy := h.viewPoint(skipR.x+skipR.w/2, skipR.y+skipR.h/2)
	h.tt.Move(sx, sy)
	h.tick()
	if h.g.ui.target.kind != targetTutorialSkip {
		t.Fatalf("hover over skip button mapped to %v", h.g.ui.target.kind)
	}
	h.tt.ClickAt(sx, sy)
	h.tick()
	if h.g.tutorialActive || !h.g.prefs.TutorialDone {
		t.Fatalf("click skip did not finish tutorial and mark TutorialDone: active=%v done=%v",
			h.g.tutorialActive, h.g.prefs.TutorialDone)
	}
	if !store.settings().TutorialDone {
		t.Fatal("TutorialDone not persisted to profile store")
	}

	// Second run must NOT show tutorial again.
	h.key(ui.KeyEscape) // pause
	h.key(ui.KeyT)      // abandon to title
	h.startWithSpace()
	if h.g.tutorialActive {
		t.Fatal("tutorial reappeared on a new run after TutorialDone=true")
	}
}

func TestTutorialTimeoutAutoAdvancesSoNeverStuck(t *testing.T) {
	g := newNightGame(mustArt(t), false, 102)
	g.prefs.TutorialDone = false
	g.w.NewRun()
	g.w.BeginBattle()
	g.w.pending = nil
	g.w.spawnQueue = nil
	g.w.enemies = nil
	g.w.waveBreak = 1e9
	g.startTutorialIfNeeded()
	// Drive pure stepTutorial with NO player input: must reach completion
	// within sum of step timeouts (<= 35 seconds of sim time) without getting stuck.
	for i := 0; i < 60*40 && g.tutorialActive; i++ {
		g.w.stageKills = 0 // keep kills at 0 (tests timeout path, not kill shortcut)
		g.tutorialPrevPos = g.w.player.pos
		g.stepTutorial()
	}
	if g.tutorialActive || !g.prefs.TutorialDone {
		t.Fatalf("tutorial did not finish via timeouts: active=%v step=%d t=%v",
			g.tutorialActive, g.tutorialStep, g.tutorialStepTime)
	}
}

func TestRuneOverviewPickSwapsDuplicatesAndKeepsLoadoutValid(t *testing.T) {
	h := newHarness(t, 103, 1280, 720)
	w := h.g.w
	h.key(ui.KeySpace) // Title -> Setup
	if w.state != stateSetup {
		t.Fatalf("expected setup: %v", w.state)
	}
	// Open via G key and via button click both work.
	h.key(ui.KeyG)
	if !h.g.runeGridOpen {
		t.Fatal("G in setup did not open rune overview")
	}

	// Click a card that is ALREADY equipped in another slot: must swap into
	// current setupSlot and keep all 4 skills distinct.
	// Find a rune currently in slot 1 (index 1) and click its card while slot 0 selected.
	h.g.setupSlot = 0
	runeInSlot1 := w.loadout.skills[1]
	cardR := runeGridItemRect(int(runeInSlot1))
	mx, my := h.viewPoint(cardR.x+cardR.w/2, cardR.y+cardR.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	if w.loadout.skills[0] != runeInSlot1 {
		t.Fatalf("clicking equipped rune card did not place it in slot 0: skills=%v want slot0=%v",
			w.loadout.skills, runeInSlot1)
	}
	if !w.loadout.valid() || len(w.loadout.skills) != 4 {
		t.Fatalf("duplicate swap produced invalid loadout: %+v", w.loadout)
	}

	// Programmatically click ALL 14 runes across slots: loadout must ALWAYS stay valid.
	for raw := 0; raw < int(upgradeCount); raw++ {
		h.g.runeGridOpen = true
		h.g.pickRuneFromGrid(raw)
		if !w.loadout.valid() || !w.setupValid() {
			t.Fatalf("after picking rune %d loadout invalid: %+v", raw, w.loadout)
		}
	}

	// Esc closes grid without starting run.
	h.g.runeGridOpen = true
	h.key(ui.KeyEscape)
	if h.g.runeGridOpen || w.state != stateSetup {
		t.Fatalf("Esc in rune grid should close only modal: open=%v state=%v", h.g.runeGridOpen, w.state)
	}

	// Click header button opens too, and close button closes it.
	btn := setupRuneGridBtnRect()
	h.tt.ClickAt(float32(btn.x+btn.w/2), float32(btn.y+btn.h/2))
	h.tick()
	if !h.g.runeGridOpen {
		t.Fatal("header 总览 button click did not open grid")
	}
	cl := runeGridCloseRect()
	h.tt.ClickAt(float32(cl.x+cl.w/2), float32(cl.y+cl.h/2))
	h.tick()
	if h.g.runeGridOpen {
		t.Fatal("完成 close button did not close rune grid")
	}
}

func TestRuneGridAndTutorialRectsBudgets(t *testing.T) {
	overlap := func(a, b boxRect) bool {
		return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
	}
	panel := runeGridPanelRect()
	closeR := runeGridCloseRect()
	var prev []boxRect
	for i := 0; i < runeGridPageSize; i++ {
		r := runeGridItemRect(i)
		if r.x < panel.x || r.y < panel.y || r.x+r.w > panel.x+panel.w || r.y+r.h > panel.y+panel.h {
			t.Fatalf("rune card %d outside panel: %+v", i, r)
		}
		if overlap(r, closeR) {
			t.Fatalf("rune card %d overlaps close button", i)
		}
		for _, p := range prev {
			if overlap(r, p) {
				t.Fatalf("rune cards overlap: %+v and %+v", r, p)
			}
		}
		prev = append(prev, r)
	}
	// Pager buttons stay inside the panel and clear of the card grid & close button.
	if runeGridPageCount() > 1 {
		for _, pr := range []boxRect{runeGridPrevRect(), runeGridNextRect()} {
			if pr.x < panel.x || pr.x+pr.w > panel.x+panel.w || pr.y+pr.h > panel.y+panel.h {
				t.Fatalf("pager rect outside panel: %+v", pr)
			}
			if overlap(pr, closeR) {
				t.Fatalf("pager rect overlaps close button: %+v", pr)
			}
			for _, r := range prev {
				if overlap(pr, r) {
					t.Fatalf("pager rect overlaps rune card: %+v vs %+v", pr, r)
				}
			}
		}
	}

	// Tutorial card and skip never overlap Boss gauge or top HUD panels.
	tc := tutorialCardRect()
	bossBarOuter := boxRect{x: 384 - 3, y: 111, w: 512 + 6, h: 28}
	if overlap(tc, bossBarOuter) || tc.y < 102 || tc.x+tc.w > canvasW {
		t.Fatalf("tutorial card overlaps boss gauge/top HUD or leaves canvas: %+v", tc)
	}
	sk := tutorialSkipRect()
	if sk.x < tc.x || sk.y < tc.y || sk.x+sk.w > tc.x+tc.w || sk.y+sk.h > tc.y+tc.h {
		t.Fatalf("skip button not inside tutorial card: %+v vs %+v", sk, tc)
	}

	// Header button in setup right panel never overlaps slot 0 or reduced pill.
	if overlap(setupRuneGridBtnRect(), boxRect{x: 900, y: 144, w: 336, h: 66}) ||
		overlap(setupRuneGridBtnRect(), setupReducedRect()) {
		t.Fatal("rune overview header button overlaps slot or reduced switch")
	}

	// Tutorial copy for each step wraps cleanly in <=2 lines at 13px on card.
	measureOnPainter(t, func(pt *ui.Painter) {
		g := &nightGame{w: newWorld(1)}
		for s := 0; s < tutorialStepCount; s++ {
			g.tutorialStep = s
			_, body := g.tutorialCopy()
			if n := len(wrapCJK(pt, body, 13, 500, tc.w-28)); n > 2 {
				t.Errorf("tutorial step %d body wraps to %d lines (>2): %q", s, n, body)
			}
		}
		for k := upgradeKind(0); k < upgradeCount; k++ {
			if n := len(wrapCJK(pt, upgradeDefs[k].short, 13, 500, runeGridItemRect(0).w-28)); n > 2 {
				t.Errorf("rune %d short wraps >2 lines in grid card", k)
			}
		}
	})
	_ = ui.KeyG
}
