package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"io/fs"
	"math"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

// measureOnPainter runs fn with a real rasterizing Painter on a 1280×720
// headless tester so font metrics match production text measurement.
func measureOnPainter(t *testing.T, fn func(pt *ui.Painter)) {
	t.Helper()
	done := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(canvasW, canvasH).Draw(func(pt *ui.Painter, _ ui.Rect) {
			if !done {
				done = true
				fn(pt)
			}
		})
	}, 1280, 720)
	tt.Frame()
	if !done {
		t.Fatal("painter draw callback did not run")
	}
}

func TestEmbeddedFontWeightsRenderBolderInk(t *testing.T) {
	ensureUIFonts()
	if fontSans == "" || fontSerif == "" {
		t.Fatalf("font families must be non-empty, got %q / %q", fontSans, fontSerif)
	}
	fams := map[string]bool{}
	for _, f := range ui.FontFamilies() {
		fams[f.Name] = true
	}
	if fontSans == "NK Sans" && !fams["NK Sans"] {
		t.Fatal("embedded NK Sans was not listed in ui.FontFamilies()")
	}
	if fontSerif == "NK Serif" && !fams["NK Serif"] {
		t.Fatal("embedded NK Serif was not listed in ui.FontFamilies()")
	}

	// Bold 800 must rasterise more ink than regular 400 (proves weight matching
	// works for CJK glyphs, whose advance widths barely change across weights).
	countFor := func(weight int) int {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(360, 90).Background(ui.RGB(255, 255, 255)).Draw(func(pt *ui.Painter, _ ui.Rect) {
				pt.RichText(10, 12, 0, ui.Span{Text: "夜行灯守", Font: fontSans, Size: 40, Weight: weight, Color: ui.RGB(0, 0, 0)})
			})
		}, 360, 90)
		tt.Frame()
		img := tt.Image()
		b := img.Bounds()
		dark := 0
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				c := img.RGBAAt(x, y)
				if c.R < 128 {
					dark++
				}
			}
		}
		return dark
	}
	regularInk := countFor(400)
	boldInk := countFor(800)
	if regularInk <= 100 {
		t.Fatalf("regular text rendered too few dark pixels: %d", regularInk)
	}
	if boldInk <= regularInk+regularInk/10 {
		t.Fatalf("weight 800 did not render noticeably bolder than 400: regular=%d bold=%d", regularInk, boldInk)
	}

	// Symbol and CJK glyph coverage via real measurement.
	measureOnPainter(t, func(pt *ui.Painter) {
		for _, s := range []string{"→", "×", "·", "–", "…", "》", "」", "』", "夜行灯守", "退", "魇"} {
			w, _ := pt.MeasureText(0, ui.Span{Text: s, Size: 16, Font: fontSans})
			if w <= 0 {
				t.Errorf("symbol %q measured zero width", s)
			}
		}
	})
}

func TestUIArtLoadedAndSized(t *testing.T) {
	art := mustArt(t)
	check := func(name string, bm *ui.Bitmap, tw, th int) {
		if bm == nil {
			t.Fatalf("%s is nil", name)
		}
		w, h := bm.Size()
		if w != tw || h != th {
			t.Errorf("%s size = %dx%d, want %dx%d", name, w, h, tw, th)
		}
	}
	check("uiTitleBg", art.uiTitleBg, 1536, 864)
	check("uiCrest", art.uiCrest, 256, 256)
	check("uiBannerDawn", art.uiBannerDawn, 1200, 240)
	check("uiBannerRibbon", art.uiBannerRibbon, 1500, 300)
}

func TestOverhaulRectsAndHitTargets(t *testing.T) {
	boxes := []struct {
		name string
		r    boxRect
	}{
		{"title CTA", titleCTARect()},
		{"title reduced", titleReducedRect()},
		{"setup CTA", setupCTARect()},
		{"setup reduced", setupReducedRect()},
		{"intro CTA", introCTARect()},
		{"stage clear CTA", stageClearCTARect()},
		{"encounter", encounterRect()},
		{"warm route", stageRouteRect(routeWarm)},
		{"hunt route", stageRouteRect(routeHunt)},
		{"defeat retry", defeatRetryRect()},
		{"defeat title", defeatTitleRect()},
		{"victory primary", victoryPrimaryRect()},
		{"victory title", victoryTitleRect()},
		{"pause replay", pauseReplayRect()},
	}
	for _, b := range boxes {
		if b.r.w <= 0 || b.r.h <= 0 || b.r.x < 0 || b.r.y < 0 || b.r.x+b.r.w > canvasW || b.r.y+b.r.h > canvasH {
			t.Errorf("%s out of canvas: %+v", b.name, b.r)
		}
	}
	overlap := func(a, b boxRect) bool {
		return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
	}
	for _, pair := range [][2]boxRect{
		{titleCTARect(), titleReducedRect()},
		{setupReducedRect(), setupCTARect()},
		{defeatRetryRect(), defeatTitleRect()},
		{victoryPrimaryRect(), victoryTitleRect()},
		{stageRouteRect(routeWarm), stageRouteRect(routeHunt)},
		{encounterRect(), stageRouteRect(routeWarm)},
		{encounterRect(), stageRouteRect(routeHunt)},
		{encounterRect(), stageClearCTARect()},
		{stageRouteRect(routeWarm), stageClearCTARect()},
		{stageRouteRect(routeHunt), stageClearCTARect()},
		{pauseReplayRect(), pauseCombatStatsRect()},
		{pauseReplayRect(), pauseSettingsRect()},
		{pauseCombatStatsRect(), pauseSettingsRect()},
	} {
		if overlap(pair[0], pair[1]) {
			t.Errorf("mutually exclusive buttons overlap: %+v and %+v", pair[0], pair[1])
		}
	}
	if gap := setupCTARect().x - (setupReducedRect().x + setupReducedRect().w); gap < 16 {
		t.Errorf("setup F toggle and CTA gap = %.1f, want >= 16", gap)
	}
	if defeatTitleRect().contains(640, 360) {
		t.Fatal("defeat secondary title button covers legacy (640,360) quick-retry coordinate")
	}

	g := &nightGame{w: newWorld(99)}
	g.hasPointer = true
	inside := func(name string, r boxRect, want uiTarget) {
		t.Helper()
		g.pointer = vec{r.x + r.w/2, r.y + r.h/2}
		if got := g.targetAtPointer(); got != want {
			t.Errorf("%s center target = %+v, want %+v", name, got, want)
		}
	}

	g.w.state = stateTitle
	inside("title CTA", titleCTARect(), uiTarget{kind: targetTitleCTA})
	inside("title reduced", titleReducedRect(), uiTarget{kind: targetTitleReduced})

	g.w.state = stateSetup
	inside("setup CTA", setupCTARect(), uiTarget{kind: targetSetupCTA})
	inside("setup reduced", setupReducedRect(), uiTarget{kind: targetSetupReduced})

	g.w.state = stateIntro
	inside("intro CTA", introCTARect(), uiTarget{kind: targetIntroCTA})

	g.w.state = stateStageClear
	g.w.offer = g.w.rollEncounter()
	inside("encounter", encounterRect(), uiTarget{kind: targetEncounter})
	inside("stage clear CTA", stageClearCTARect(), uiTarget{kind: targetStageClearCTA})
	for _, route := range []stageRoute{routeWarm, routeHunt} {
		inside("route", stageRouteRect(route), uiTarget{kind: targetStageRoute, index: int16(route)})
	}
	g.w.stage = len(stageDefs) - 1
	inside("final stage has no routes", stageRouteRect(routeHunt), uiTarget{})
	inside("final stage has no encounter", encounterRect(), uiTarget{})

	g.w.state = stateDefeat
	inside("defeat retry", defeatRetryRect(), uiTarget{kind: targetDefeatRetry})
	inside("defeat title", defeatTitleRect(), uiTarget{kind: targetDefeatTitle})

	g.w.state = stateVictory
	inside("victory primary", victoryPrimaryRect(), uiTarget{kind: targetVictoryPrimary})
	inside("victory title", victoryTitleRect(), uiTarget{kind: targetVictoryTitle})

	g.w.state = stateBattle
	g.w.paused = true
	inside("pause replay", pauseReplayRect(), uiTarget{kind: targetPauseReplay})
}

func TestTogglePillsExactClick(t *testing.T) {
	h := newHarness(t, 51, 1280, 720)
	rt := titleReducedRect()
	h.tt.ClickAt(float32(rt.x+rt.w/2), float32(rt.y+rt.h/2))
	h.tick()
	if !h.g.ui.reduced || h.g.w.state != stateTitle {
		t.Fatalf("title F pill click: reduced=%v state=%v, want reduced=true on title", h.g.ui.reduced, h.g.w.state)
	}
	h.tt.ClickAt(float32(rt.x+rt.w/2), float32(rt.y+rt.h/2))
	h.tick()
	if h.g.ui.reduced || h.g.w.state != stateTitle {
		t.Fatalf("second title F pill click: reduced=%v state=%v", h.g.ui.reduced, h.g.w.state)
	}

	h.key(ui.KeyEnter)
	if h.g.w.state != stateSetup {
		t.Fatalf("Enter on title did not reach setup: %v", h.g.w.state)
	}
	sr := setupReducedRect()
	h.tt.ClickAt(float32(sr.x+sr.w/2), float32(sr.y+sr.h/2))
	h.tick()
	if !h.g.ui.reduced || h.g.w.state != stateSetup {
		t.Fatalf("setup F pill click: reduced=%v state=%v, want reduced=true and still setup", h.g.ui.reduced, h.g.w.state)
	}
	h.key(ui.KeyF)
	if h.g.ui.reduced || h.g.w.state != stateSetup {
		t.Fatalf("keyboard F after F pill: reduced=%v state=%v", h.g.ui.reduced, h.g.w.state)
	}
}

func TestLetterboxNeverTriggersQuickContinue(t *testing.T) {
	h := newHarness(t, 56, 1000, 540) // 20px left/right letterbox bars.
	barX, barY := float32(8), float32(270)
	clickContent := func(lx, ly float64) {
		t.Helper()
		x, y := h.viewPoint(lx, ly)
		h.tt.ClickAt(x, y)
		h.tick()
	}
	clickBar := func() {
		t.Helper()
		h.tt.ClickAt(barX, barY)
		h.tick()
	}

	clickBar()
	if h.g.w.state != stateTitle {
		t.Fatal("letterbox click advanced title")
	}
	clickContent(640, 200)
	if h.g.w.state != stateSetup {
		t.Fatalf("content click did not advance title: %v", h.g.w.state)
	}
	h.key(ui.KeyEnter) // setup -> intro
	if h.g.w.state != stateIntro {
		t.Fatalf("Enter on setup state = %v, want intro", h.g.w.state)
	}
	clickBar()
	if h.g.w.state != stateIntro {
		t.Fatal("letterbox click skipped intro")
	}
	clickContent(640, 300)
	if h.g.w.state != stateBattle {
		t.Fatalf("content click on intro did not start battle: %v", h.g.w.state)
	}

	w := h.g.w
	h.quietBattle()
	w.finishStage()
	if w.state != stateStageClear {
		t.Fatalf("finishStage state = %v", w.state)
	}
	clickBar()
	if w.state != stateStageClear {
		t.Fatal("letterbox click skipped stage clear")
	}
	clickContent(640, 200)
	if w.state != stateUpgrade {
		t.Fatalf("stage clear content click did not reach upgrade: %v", w.state)
	}
	clickContent(640, 210) // above upgrade cards
	if w.state != stateUpgrade {
		t.Fatal("upgrade blank click inside content picked a card")
	}
	clickBar()
	if w.state != stateUpgrade {
		t.Fatal("upgrade letterbox click changed state")
	}

	w.state = stateVictory
	clickBar()
	if w.state != stateVictory {
		t.Fatal("letterbox click closed victory")
	}
	clickContent(640, 260) // inside content away from bottom buttons
	if w.state != stateSetup {
		t.Fatalf("victory content blank click did not return to setup: %v", w.state)
	}

	w.state = stateDefeat
	w.player.hp = 0
	clickBar()
	if w.state != stateDefeat {
		t.Fatal("letterbox click retried defeat")
	}
}

func TestDefeatButtonsExactActions(t *testing.T) {
	h := newHarness(t, 57, 1280, 720)
	w := h.g.w
	w.NewRun()
	w.BeginBattle()
	w.state = stateDefeat
	w.player.hp = 0
	h.tick()

	tr := defeatTitleRect()
	h.tt.ClickAt(float32(tr.x+tr.w/2), float32(tr.y+tr.h/2))
	h.tick()
	if w.state != stateTitle {
		t.Fatalf("defeat secondary 返回标题 click -> state %v, want title", w.state)
	}

	// Re-enter defeat and retry via primary button.
	w.NewRun()
	w.BeginBattle()
	w.state = stateDefeat
	w.player.hp = 10
	h.tick()
	rr := defeatRetryRect()
	h.tt.ClickAt(float32(rr.x+rr.w/2), float32(rr.y+rr.h/2))
	h.tick()
	if w.state != stateBattle || w.player.hp != w.player.maxHP {
		t.Fatalf("defeat primary retry click -> state=%v hp=%d", w.state, w.player.hp)
	}

	// Space remains inert on defeat (preserved keyboard contract).
	w.state = stateDefeat
	w.player.hp = 0
	h.key(ui.KeySpace)
	if w.state != stateDefeat {
		t.Fatalf("Space on defeat changed state to %v (expected unchanged)", w.state)
	}
}

func TestGhostPressSuppressedOnTransition(t *testing.T) {
	h := newHarness(t, 58, 1280, 720)
	cta := titleCTARect()
	h.tt.ClickAt(float32(cta.x+cta.w/2), float32(cta.y+cta.h/2))
	h.tick()
	if h.g.w.state != stateSetup {
		t.Fatalf("title CTA click state = %v, want setup", h.g.w.state)
	}
	if h.g.ui.press.kind != targetNone || h.g.ui.pressT != 0 {
		t.Fatalf("ghost press leaked onto new screen: press=%+v pressT=%v", h.g.ui.press, h.g.ui.pressT)
	}
}

func TestPauseKeyboardNavigationAndMFToggles(t *testing.T) {
	h := newHarness(t, 59, 1280, 720)
	h.startWithSpace()
	h.quietBattle()
	h.key(ui.KeyP)
	if !h.g.w.paused {
		t.Fatal("P did not pause")
	}
	h.key(ui.KeyEnter)
	if h.g.w.paused {
		t.Fatal("Enter on default continue row did not resume")
	}

	h.key(ui.KeyP)
	if !h.g.w.paused {
		t.Fatal("P did not re-pause")
	}
	for i := 0; i < 3; i++ {
		h.key(ui.KeyDown)
	}
	if h.g.pauseFocus != 3 || !h.g.pauseFocusVisible {
		t.Fatalf("pause focus after 3 downs = %d visible=%v, want 3", h.g.pauseFocus, h.g.pauseFocusVisible)
	}
	h.key(ui.KeyEnter)
	if !h.g.muted || !h.g.w.paused {
		t.Fatalf("Enter on mute row: muted=%v paused=%v, want muted=true and still paused", h.g.muted, h.g.w.paused)
	}
	h.key(ui.KeyM)
	if h.g.muted {
		t.Fatal("M toggled mute twice (global + pause branch both firing)")
	}
	h.key(ui.KeyF)
	if !h.g.ui.reduced {
		t.Fatal("F did not toggle reduced mode on pause")
	}
	h.key(ui.KeyF)
	if h.g.ui.reduced {
		t.Fatal("F toggled reduced mode twice")
	}
	h.key(ui.KeyEscape)
	if h.g.w.paused {
		t.Fatal("Esc did not resume from pause")
	}
}

func TestPauseReopensOnContinueWithParkedPointer(t *testing.T) {
	h := newHarness(t, 60, 960, 540)
	h.startWithSpace()
	h.quietBattle()
	h.key(ui.KeyP)
	r := pauseRows()[2]
	h.tt.Move(h.viewPoint(r.x+r.w/2, r.y+r.h/2))
	h.tick()
	if h.g.pauseFocus != 2 {
		t.Fatal("moving the pointer did not focus Return to Title")
	}
	h.key(ui.KeyEscape)
	h.key(ui.KeyP)
	h.tick()
	if h.g.pauseFocus != 0 || !h.g.pauseFocusVisible {
		t.Fatal("reopening pause did not select Continue")
	}
	h.key(ui.KeyDown)
	h.tick()
	if h.g.pauseFocus != 1 {
		t.Fatal("stationary pointer overrode the keyboard")
	}
	h.key(ui.KeyEscape)
	h.tt.SetFocused(false)
	h.tick()
	h.tt.SetFocused(true)
	h.tick()
	if !h.g.w.paused || h.g.pauseFocus != 0 || !h.g.pauseFocusVisible {
		t.Fatal("automatic pause did not select Continue")
	}
	h.key(ui.KeyEnter)
	if h.g.w.paused || h.g.w.state != stateBattle {
		t.Fatal("Enter did not resume battle")
	}
}

func TestUpgradeFocusResetsOnEveryStage(t *testing.T) {
	h := newHarness(t, 62, 1280, 720)
	h.startWithSpace()
	for stage := range len(stageDefs) - 1 {
		h.quietBattle()
		clearViaTransition(h)
		h.g.noticeText = "old notice"
		h.key(ui.KeyEnter)
		if h.g.w.state != stateUpgrade || h.g.upgradeFocus != -1 || h.g.noticeText != "" {
			t.Fatalf("stage %d inherited focus %d or notice %q", stage, h.g.upgradeFocus, h.g.noticeText)
		}
		h.key(ui.KeySpace)
		if h.g.w.state != stateUpgrade {
			t.Fatalf("stage %d confirmed without choosing a card", stage)
		}
		h.key(ui.KeyRight)
		h.key(ui.KeyEnter)
		h.key(ui.KeyEnter)
		if h.g.w.state != stateBattle || h.g.w.stage != stage+1 {
			t.Fatalf("did not enter stage %d", stage+1)
		}
	}
}

func TestUpgradeKeyboardFocusAndSelect(t *testing.T) {
	h := newHarness(t, 61, 1280, 720)
	h.startWithSpace()
	h.quietBattle()
	w := h.g.w
	w.finishStage()
	h.key(ui.KeyEnter)
	if w.state != stateUpgrade || len(w.choices) != 3 {
		t.Fatalf("stage clear Enter -> state=%v choices=%d, want upgrade with 3 choices", w.state, len(w.choices))
	}
	if h.g.upgradeFocus != -1 {
		t.Fatalf("initial upgradeFocus = %d, want -1", h.g.upgradeFocus)
	}
	h.key(ui.KeySpace)
	if w.state != stateUpgrade {
		t.Fatal("Space without keyboard focus should not pick a card")
	}
	h.key(ui.KeyRight)
	h.key(ui.KeyRight)
	if h.g.upgradeFocus != 1 {
		t.Fatalf("upgradeFocus after two rights = %d, want 1", h.g.upgradeFocus)
	}
	picked := w.choices[1]
	before := w.levels[picked]
	h.key(ui.KeyEnter)
	if w.levels[picked] != before+1 || w.state != stateIntro {
		t.Fatalf("Enter on focused card: levels=%v state=%v", w.levels[picked], w.state)
	}
}

func TestLayoutTextAndChipBudgets(t *testing.T) {
	w := newWorld(63)
	w.NewRun()
	measureOnPainter(t, func(pt *ui.Painter) {
		for _, btn := range []struct {
			r           boxRect
			text, badge string
		}{{setupRuneGridBtnRect(), "总览", "G"}, {pauseSettingsRect(), "设置", "O"}} {
			width, _ := pt.MeasureText(0, ui.Span{Text: btn.text, Size: 20, Weight: 700, LetterSpacing: 1, Font: fontSans})
			if 42+float64(width)+12+keyBadgeWidth(pt, btn.badge)+14 > btn.r.w {
				t.Errorf("%s would collide with badge %s", btn.text, btn.badge)
			}
		}
		for bit := range tagBitCount {
			for _, text := range resonanceLines(1<<bit, 0, true) {
				width, _ := pt.MeasureText(0, ui.Span{Text: text, Size: 13, Weight: 700, Font: fontSans})
				if width > 296 {
					t.Errorf("resonance card label %q too wide (%.1f)", text, width)
				}
			}
			w.draftFocus = 1 << bit
			width, _ := pt.MeasureText(0, ui.Span{Text: draftFocusLabel(w), Size: 15, Weight: 700, Font: fontSans})
			if width > 316 {
				t.Errorf("draft label %q overlaps ornaments (%.1f)", draftFocusLabel(w), width)
			}
		}
		for k := upgradeKind(0); k < upgradeKind(upgradeCount); k++ {
			tags := runeTagLabel(runeTagsFor(k))
			tagWidth, _ := pt.MeasureText(0, ui.Span{Text: tags, Size: 13, Weight: 600, Font: fontSans})
			if tags == "" || float64(tagWidth) > runeGridItemRect(0).w-62-14 {
				t.Errorf("rune %d has missing or oversized tags %q", k, tags)
			}
			pLines := wrapCJK(pt, w.upgradePreview(k), 15, 700, 272)
			if len(pLines) > 2 {
				t.Errorf("rune %d upgradePreview wraps to %d lines (want <=2): %q", k, len(pLines), w.upgradePreview(k))
			}
			dLines := wrapCJK(pt, upgradeDefs[k].desc, 15, 500, 300)
			if len(dLines) > 2 {
				t.Errorf("rune %d desc wraps to %d lines in setup detail (want <=2)", k, len(dLines))
			}
			shortW, _ := pt.MeasureText(0, styleSpan(ui.Span{Text: slotShort(k), Size: 14, Weight: 500}))
			// Minimum slot short width available beside arrows.
			slots := setupSlotRects()
			left, _ := setupArrowRects()
			minSlotW := float64(left[0].X) - float64(slots[0].X+76) - 12
			if float64(shortW) > minSlotW {
				t.Errorf("rune %d slotShort width %.1f exceeds %0.1f budget", k, shortW, minSlotW)
			}
			cardShortW, _ := pt.MeasureText(0, styleSpan(ui.Span{Text: upgradeDefs[k].short, Size: 18, Weight: 700}))
			if float64(cardShortW) > 296 {
				t.Errorf("rune %d card short width %.1f > 296 (would ellipsis on upgrade card)", k, cardShortW)
			}
		}
		for wk := weaponKind(0); wk < weaponCount; wk++ {
			def := weaponDefs[wk]
			if n := len(wrapCJK(pt, def.primary, 15, 500, 328)); n > 2 {
				t.Errorf("weapon %d primary wraps to %d lines (>2)", wk, n)
			}
			if n := len(wrapCJK(pt, def.ultimate, 15, 500, 328)); n > 2 {
				t.Errorf("weapon %d ultimate wraps to %d lines (>2)", wk, n)
			}
		}
		for hk := heroKind(0); hk < heroCount; hk++ {
			if n := len(wrapCJK(pt, heroDefs[hk].desc, 15, 500, 326)); n > 2 {
				t.Errorf("hero %d desc wraps to %d lines (>2)", hk, n)
			}
		}

		// Full max-level rune stress fit in each overlay's allocated chip band
		// (uses the exact fitChipFlowMetrics compaction used by drawing).
		levels := [upgradeCount]int{}
		for i := range levels {
			levels[i] = maxUpgradeLevel
		}
		items := leveledChipItems(levels)
		if len(items) != int(upgradeCount) {
			t.Fatalf("chip items count = %d, want all %d runes", len(items), upgradeCount)
		}
		chipBottom := func(topY, botY, maxW float64) float64 {
			m := fitChipFlowMetrics(pt, items, 14, 28, 6, maxW, botY-topY)
			blockH := chipFlowBlockH(m)
			return topY + math.Max(0, (botY-topY-blockH)/2) + blockH
		}
		scBottom := chipBottom(308, 386, 746)
		if bottom := chipBottom(200, 510, 264); bottom > 510 {
			t.Errorf("pause full chips bottom = %.1f, want <= 510", bottom)
		}
		if bottom := chipBottom(444, 510, 696); bottom > 510 {
			t.Errorf("intro full chips bottom = %.1f, want <= 510", bottom)
		}
		if scBottom > 386 {
			t.Errorf("stage clear full chips bottom = %.1f, want <= 386", scBottom)
		}
		if bottom := chipBottom(414, 492, 704); bottom > 492 {
			t.Errorf("defeat max chips crowd retry text: bottom %.1f", bottom)
		}
		vBottom := chipBottom(446, 520, 796)
		if vBottom > 520 {
			t.Errorf("victory max chips bottom %.1f, want <= 520", vBottom)
		}
	})
}

func TestEncounterEvolutionAndRecapTextBudgets(t *testing.T) {
	w := newWorld(82)
	w.NewRun()
	w.stage = 1
	measureOnPainter(t, func(pt *ui.Painter) {
		check := func(s string, size float32, maxWidth float32) {
			t.Helper()
			width, _ := pt.MeasureText(0, ui.Span{Text: s, Size: size, Weight: 700, Font: fontSans})
			if s == "" || width > maxWidth {
				t.Errorf("text %q width %.1f, budget %.1f", s, width, maxWidth)
			}
		}
		for k := encounterFestival; k < encounterCount; k++ {
			w.offer = encounterOffer{kind: k, rune: upHealth}
			w.encounter = k
			check(w.offerText(), 15, 560)
			check(encounterStories[k], 14, 390)
			if effect := w.activeEncounterText(); effect != "" {
				check(effect, 14, 360)
			}
		}
		for k := weaponKind(0); k < weaponCount; k++ {
			r := evolutionRecipes[k]
			w.loadout.weapon = k
			w.loadout.skills = []upgradeKind{r.first, r.second, upHealth, upUltDamage}
			w.levels = w.loadout.startingLevels()
			check(w.loadout.evolutionHint(), 14, 392)
			check(evolutionEffects[k], 13, 270)
			check(evolutionEffects[k], 15, 328)
			header := hudWeaponSpan(w)
			check(header.Text, header.Size, 152)
			check("灯命 228/228", 15, 102)
		}
		for _, a := range attackAdvice {
			check(a.tip, 15, 640)
			check("巨力鸣铃祭司 · "+a.name, 18, 284)
		}
	})
}

func TestReducedMenuFramesAreStatic(t *testing.T) {
	art := mustArt(t)
	g := newNightGame(art, false, 7)
	g.ui.settle(g.w)
	g.ui.reduced = true

	g.w.state = stateTitle
	g.steps = 10
	t1 := renderGameFrame(t, g)
	g.steps = 999
	t2 := renderGameFrame(t, g)
	if !bytes.Equal(t1.Pix, t2.Pix) {
		t.Fatal("title screen pixels changed across steps in reduced flashing mode")
	}

	g.w.state = stateSetup
	g.w.loadout = defaultLoadout()
	g.ui.settle(g.w)
	g.ui.reduced = true
	g.steps = 10
	s1 := renderGameFrame(t, g)
	g.steps = 999
	s2 := renderGameFrame(t, g)
	if !bytes.Equal(s1.Pix, s2.Pix) {
		t.Fatal("setup screen pixels changed across steps in reduced flashing mode")
	}
}

func TestDirectDrawMultiResolutionAndLetterbox(t *testing.T) {
	art := mustArt(t)
	cases := []struct {
		w, h    int
		barTest bool
		bx, by  int
	}{
		{960, 540, false, 0, 0},
		{1280, 720, false, 0, 0},
		{1920, 1080, false, 0, 0},
		{1000, 540, true, 6, 270},
		{800, 800, true, 400, 40},
	}
	for _, tc := range cases {
		g := newNightGame(art, false, 64)
		g.w.state = stateTitle
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Box(c).Size(float32(tc.w), float32(tc.h)).Background(ui.Hex("#070b16")).Draw(func(p *ui.Painter, r ui.Rect) {
				g.Draw(p, r, 1)
			})
		}, tc.w, tc.h)
		tt.Frame()
		img := tt.Image()
		if b := img.Bounds(); b.Dx() != tc.w || b.Dy() != tc.h {
			t.Fatalf("size %dx%d image bounds = %v", tc.w, tc.h, b)
		}
		center := img.RGBAAt(tc.w/2, tc.h/2)
		if center.A != 255 || (center.R == 7 && center.G == 11 && center.B == 22) {
			t.Fatalf("%dx%d center pixel looks like letterbox: %+v", tc.w, tc.h, center)
		}
		if tc.barTest {
			bar := img.RGBAAt(tc.bx, tc.by)
			if !(math.Abs(float64(bar.R)-7) <= 2 && math.Abs(float64(bar.G)-11) <= 2 && math.Abs(float64(bar.B)-22) <= 2 && bar.A == 255) {
				t.Fatalf("%dx%d letterbox pixel (%d,%d) = %+v, want #070b16 (Clip overflow?)", tc.w, tc.h, tc.bx, tc.by, bar)
			}
		}
	}
}

func TestGameplayHintsUseCurrentBindings(t *testing.T) {
	g := newNightGame(nil, false, 42)
	if g.movementKeys() != "WASD" || g.attackHint() != "J / 左键" || g.burstHint() != "K / 右键" {
		t.Fatal("incorrect default gameplay hints")
	}
	g.prefs.Binds = [bindActionCount]int{int(ui.KeyQ), int(ui.KeyK), int(ui.KeySpace), int(ui.KeyI), int(ui.KeyN), int(ui.KeyJ), int(ui.KeyU)}
	if g.movementKeys() != "IJNU" || g.attackHint() != "Q / 左键" || g.burstHint() != "Space / 右键" || g.bindLabel(bindDash) != "K" {
		t.Fatal("gameplay hints ignored custom bindings")
	}
}

// Exercise the actual window transform (including text rasterisation at 75%).
// Use a long rebound key, a dual-tag loadout and the extra-heal affix.
func TestDraftScreensAtWindowSizes(t *testing.T) {
	if testing.Short() {
		t.Skip("multi-screen render")
	}
	g := newNightGame(mustArt(t), false, 42)
	w := g.w
	g.steps = 120
	g.prefs.Binds = [bindActionCount]int{int(ui.KeyQ), int(ui.KeyK), int(ui.KeySpace), int(ui.KeyI), int(ui.KeyN), int(ui.KeyJ), int(ui.KeyU)}
	capture := func(name string) {
		t.Helper()
		g.ui.settle(w)
		for _, width := range []int{1280, 960} {
			height := width * 9 / 16
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Size(float32(width), float32(height)).Draw(func(pt *ui.Painter, r ui.Rect) {
					g.Draw(pt, r, 1)
				})
			}, width, height)
			tt.Frame()
			img := tt.Image()
			if b := img.Bounds(); b.Dx() != width || b.Dy() != height || img.RGBAAt(width/2, height/2).A == 0 {
				t.Fatalf("%s at %d: empty or incorrect viewport %v", name, width, b)
			}
			if os.Getenv("NIGHTKEEPER_SNAPSHOT_DIR") != "" {
				writeFramePNG(t, img, fmt.Sprintf("window_%s_%d.png", name, width))
			}
		}
	}
	capture("title")
	w.EnterSetup()
	w.loadout.skills = []upgradeKind{upReverseQi, upSlow, upThunderCharge, upMove}
	capture("setup")
	g.runeGridOpen = true
	capture("grid")
	g.turnRuneGridPage(1)
	capture("grid2")
	g.runeGridOpen = false
	// Select a reproducible daily challenge with 厚灯 and a free reroll.
	g.setupMode = runModeDaily
	for day := 1; day <= 31; day++ {
		date := fmt.Sprintf("2026-05-%02d", day)
		_, seed := dailySeedCode(date)
		if pos, neg := pickDailyAffixes(seed); pos == 3 && neg != 3 {
			g.dailyDateOverride = date
			break
		}
	}
	if g.dailyDateOverride == "" || !g.startRunFromSetup() {
		t.Fatal("could not start the daily challenge fixture")
	}
	capture("intro")
	w.BeginBattle()
	g.tutorialActive, g.tutorialStep = true, 3
	w.player.energy = energyMax
	capture("hud")
	w.TogglePause()
	g.pauseFocusVisible = true
	capture("pause")
	w.TogglePause()
	w.player.hp = 32
	w.stageHits, w.stageQtes, w.stageKills, w.stageTime = 2, 5, 14, 48
	w.finishStage()
	capture("clear")
	w.selectRoute(routeHunt)
	capture("hunt")
	w.ContinueStageClear()
	w.choices = []upgradeKind{upAfterimage, upThunderCharge, upPierceCrit}
	g.upgradeFocus = 1
	capture("draft")
	w.levels[upEdge] = 1
	capture("double")
	w.levels[upEdge] = 0
	w.ChooseUpgrade(2)
	capture("hunt_intro")
	w.BeginBattle()
	w.levels[upHealth], w.levels[upArmor] = 1, 1
	w.player.maxHP = w.stats().maxHP
	g.tutorialActive = false
	w.mech.dodgeReady = true
	w.mech.hasteTime = 1
	capture("hunt_hud")
	w.TogglePause()
	capture("hunt_pause")
	w.TogglePause()
	w.state = stateDefeat
	w.player.hp = 0
	capture("defeat")
	w.state = stateVictory
	w.player.hp = w.player.maxHP
	w.stage = len(stageDefs) - 1
	w.stageSummaries = []stageSummary{{}, {stage: 1, route: routeHunt}, {stage: 2, route: routeWarm}, {stage: 3, route: routeHunt}, {stage: 4, route: routeWarm}}
	w.runHits, w.runQtes, w.kills, w.retries, w.runTime = 12, 18, 97, 1, 311
	g.runBonusNote = formatRunBonusNote(dailyFirstWinShardBonus, 0)
	capture("victory")
}

func TestPointerCursorChangesOnButtons(t *testing.T) {
	art := mustArt(t)
	g := newNightGame(art, false, 65)
	g.skipDraw = true
	tt := ui.NewTester(func(c *ui.Context) {
		g.view(c)
	}, 1280, 720)
	tt.Frame()
	tt.Frame()

	step := func() {
		tt.Advance(17 * time.Millisecond)
		tt.Frame()
	}
	cta := titleCTARect()
	tt.Move(float32(cta.x+cta.w/2), float32(cta.y+cta.h/2))
	step()
	step()
	if got := tt.Cursor(); got != ui.CursorPointer {
		t.Fatalf("cursor over title CTA = %v, want CursorPointer", got)
	}

	tr := titleReducedRect()
	tt.Move(float32(tr.x+tr.w/2), float32(tr.y+tr.h/2))
	step()
	step()
	if got := tt.Cursor(); got != ui.CursorPointer {
		t.Fatalf("cursor over title F switch = %v, want CursorPointer", got)
	}

	tt.Move(640, 220) // non-button title background area
	step()
	step()
	if got := tt.Cursor(); got != ui.CursorDefault {
		t.Fatalf("cursor over non-interactive title area = %v, want CursorDefault", got)
	}

	g.w.EnterSetup()
	g.w.StartRun()
	g.w.BeginBattle()
	tt.Move(700, 300)
	step()
	step()
	if got := tt.Cursor(); got != ui.CursorDefault {
		t.Fatalf("cursor during unpaused battle = %v, want CursorDefault", got)
	}
}

func TestSoundsNilSafetyAndEventBound(t *testing.T) {
	var nilSnd *sounds
	nilSnd.play([]soundEvent{evQte, evBow, evMenu}, false)
	nilSnd.uiClick(false)
	nilSnd.uiConfirm(false)
	// Verify compile-time array bound covers all declared soundEvent constants.
	arr := [evMenu + 1]int{}
	arr[evQte]++
	arr[evSlow]++
	arr[evBow]++
	arr[evCrossbow]++
	arr[evCast]++
	arr[evChakram]++
	arr[evMenu]++
	if arr[evQte] != 1 || arr[evMenu] != 1 {
		t.Fatal(fmt.Sprintf("unexpected event array indexing: %v", arr))
	}
}

// Ensure game.View direct draw path also works through the plugin Draw hook.
func TestNightGameDrawThroughGameView(t *testing.T) {
	art := mustArt(t)
	g := newNightGame(art, false, 66)
	g.w.state = stateTitle
	tt := ui.NewTester(func(c *ui.Context) {
		game.View(c, g).Size(1000, 540).Background(ui.Hex("#070b16"))
	}, 1000, 540)
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	img := tt.Image()
	bar := img.RGBAAt(5, 270)
	if !(math.Abs(float64(bar.R)-7) <= 2 && math.Abs(float64(bar.G)-11) <= 2 && math.Abs(float64(bar.B)-22) <= 2) {
		t.Fatalf("game.View letterbox pixel = %+v, want #070b16", bar)
	}
}

func TestWindowAndExeIconAssets(t *testing.T) {
	png, err := fs.ReadFile(assetsFS, "assets/ui/nightkeeper_icon.png")
	if err != nil {
		t.Fatalf("embedded window icon PNG missing: %v", err)
	}
	im, _, err := image.Decode(bytes.NewReader(png))
	if err != nil || im.Bounds().Dx() != 256 || im.Bounds().Dy() != 256 {
		t.Fatalf("embedded window icon PNG invalid: bounds=%v err=%v", im, err)
	}
	// ICO container header check (multi-resolution, >= 7 entries).
	ico, err := os.ReadFile("assets/nightkeeper.ico")
	if err != nil {
		t.Fatalf("nightkeeper.ico missing on disk: %v", err)
	}
	if len(ico) < 6 || ico[0] != 0 || ico[1] != 0 || ico[2] != 1 || ico[3] != 0 {
		t.Fatal("nightkeeper.ico is not a valid ICO file")
	}
	count := int(ico[4]) | int(ico[5])<<8
	if count < 7 {
		t.Fatalf("ICO image count = %d, want >= 7 sizes", count)
	}
	if runtime.GOOS == "windows" && runtime.GOARCH == "amd64" {
		fi, err := os.Stat("icon_windows_amd64.syso")
		if err != nil || fi.Size() < 10000 {
			t.Fatalf("icon_windows_amd64.syso missing or too small: fi=%v err=%v", fi, err)
		}
	}
}
