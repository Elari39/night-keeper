package main

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUIMotionEntranceAndReducedMotion(t *testing.T) {
	var m uiMotion
	if got := m.enter(0, 12); got != 1 {
		t.Fatalf("unready motion enter = %v, want settled 1", got)
	}

	w := newWorld(7)
	m.reset(w, false)
	if got := m.enter(0, 12); got != 0 {
		t.Fatalf("entrance at age 0 = %v, want 0", got)
	}
	m.age = 6
	if got := m.enter(0, 12); got <= 0 || got >= 1 {
		t.Fatalf("mid-entrance = %v, want a value strictly between 0 and 1", got)
	}
	if got := m.enter(12, 12); got != 0 {
		t.Fatalf("entrance before its delay = %v, want 0", got)
	}
	m.age = 12
	if got := m.enter(0, 12); got != 1 {
		t.Fatalf("completed entrance = %v, want 1", got)
	}

	// Reduced flashing resolves entrances immediately, even at frame zero.
	m.reduced = true
	m.age = 0
	if got := m.enter(6, 18); got != 1 {
		t.Fatalf("reduced-motion entrance = %v, want settled 1", got)
	}
}

func TestUIMotionHoverPressAndScreenReset(t *testing.T) {
	w := newWorld(11)
	var m uiMotion
	m.reset(w, false)
	target := uiTarget{kind: targetTitleCTA}
	m.target = target
	m.advance(w, false, true)
	if m.hover != target || m.press != target {
		t.Fatalf("hover/press was not registered: hover=%+v press=%+v", m.hover, m.press)
	}
	if math.Abs(m.hoverT-1.0/6.0) > 1e-9 {
		t.Fatalf("first hover step = %v, want %v", m.hoverT, 1.0/6.0)
	}
	if math.Abs(m.pressT-0.75) > 1e-9 {
		t.Fatalf("first press decay = %v, want 0.75", m.pressT)
	}
	for range 12 {
		m.target = target
		m.advance(w, false, false)
	}
	if m.hoverT != 1 {
		t.Fatalf("hover did not settle at 1: %v", m.hoverT)
	}
	if m.press != (uiTarget{}) || m.pressT != 0 {
		t.Fatalf("press feedback did not expire: target=%+v amount=%v", m.press, m.pressT)
	}

	// Moving away fades hover out instead of popping it.
	m.target = uiTarget{}
	m.advance(w, false, false)
	if m.hoverT <= 0 || m.hoverT >= 1 {
		t.Fatalf("first hover fade step = %v, want a value between 0 and 1", m.hoverT)
	}
	for range 6 {
		m.advance(w, false, false)
	}
	if m.hoverT != 0 {
		t.Fatalf("hover did not fade out: %v", m.hoverT)
	}

	// A new screen starts its entrance clock and interaction state over.
	w.state = stateSetup
	m.target = target
	m.advance(w, false, false)
	if m.age != 0 || m.target != (uiTarget{}) || m.hoverT != 0 {
		t.Fatalf("screen reset leaked state: age=%d target=%+v hoverT=%v", m.age, m.target, m.hoverT)
	}
}

func TestUIMotionHPTrailAndEnergyLag(t *testing.T) {
	w := newWorld(13)
	w.player.hp = 100
	w.player.energy = 0
	w.state = stateBattle
	var m uiMotion
	m.reset(w, false)

	w.player.hp = 60
	w.player.energy = energyMax
	m.advance(w, false, false)
	if m.hpShown >= 100 || m.hpShown <= 60 {
		t.Fatalf("shown life did not ease toward 60: %v", m.hpShown)
	}
	if m.hpTrail <= m.hpShown || m.hpTrail > 100 {
		t.Fatalf("trailing life = %v, want above shown %v and at most 100", m.hpTrail, m.hpShown)
	}
	if m.energy <= 0 || m.energy >= float64(energyMax) {
		t.Fatalf("shown energy did not ease toward full: %v", m.energy)
	}

	for range 160 {
		m.advance(w, false, false)
	}
	if math.Abs(m.hpShown-60) > 0.01 {
		t.Fatalf("settled shown life = %v, want 60", m.hpShown)
	}
	if math.Abs(m.hpTrail-60) > 0.01 {
		t.Fatalf("settled trailing life = %v, want 60", m.hpTrail)
	}
	if math.Abs(m.energy-float64(energyMax)) > 0.01 {
		t.Fatalf("settled shown energy = %v, want %d", m.energy, energyMax)
	}
	if m.energyUp < 1 {
		t.Fatalf("energy highlight = %v, want settled at 1", m.energyUp)
	}
}

func TestViewPointerFeedbackAndNewControls(t *testing.T) {
	h := newHarness(t, 31, 1280, 720)
	cta := titleCTARect()
	cx, cy := cta.x+cta.w/2, cta.y+cta.h/2

	h.tt.Move(float32(cx), float32(cy))
	h.tick()
	h.tick()
	if h.g.ui.target.kind != targetTitleCTA {
		t.Fatalf("pointer over title CTA target = %+v, want title CTA", h.g.ui.target)
	}
	if h.g.ui.hoverT <= 0 {
		t.Fatalf("title CTA hover feedback did not start: %v", h.g.ui.hoverT)
	}

	// F toggles reduced flashing on title and setup, but never in a live fight.
	if h.g.ui.reduced {
		t.Fatal("reduced flashing should be off by default")
	}
	h.key(ui.KeyF)
	if !h.g.ui.reduced || h.g.w.state != stateTitle {
		t.Fatalf("F on title: reduced=%v state=%v", h.g.ui.reduced, h.g.w.state)
	}
	h.key(ui.KeyF)
	if h.g.ui.reduced {
		t.Fatal("second F on title did not turn reduced flashing off")
	}

	h.tt.ClickAt(float32(cx), float32(cy))
	h.tick()
	if h.g.w.state != stateSetup {
		t.Fatalf("title CTA click: state=%v, want setup", h.g.w.state)
	}
	h.key(ui.KeyF)
	if !h.g.ui.reduced {
		t.Fatal("F on setup did not enable reduced flashing")
	}
	h.key(ui.KeyF)
	if h.g.ui.reduced {
		t.Fatal("second F on setup did not disable reduced flashing")
	}

	h.key(ui.KeySpace) // setup -> stage intro
	h.key(ui.KeySpace) // intro -> live battle
	if h.g.w.state != stateBattle {
		t.Fatalf("Space through setup and intro: state=%v", h.g.w.state)
	}
	h.quietBattle()
	h.key(ui.KeyF)
	if h.g.ui.reduced {
		t.Fatal("F changed reduced flashing during a live battle")
	}

	h.key(ui.KeyP)
	if !h.g.w.paused {
		t.Fatal("P did not pause the battle")
	}
	rows := pauseRows()
	mute := rows[3]
	mx, my := mute.x+mute.w/2, mute.y+mute.h/2
	h.tt.Move(float32(mx), float32(my))
	h.tick()
	h.tick()
	if h.g.ui.target.kind != targetPauseMute {
		t.Fatalf("pointer over pause mute target = %+v", h.g.ui.target)
	}
	h.tt.ClickAt(float32(mx), float32(my))
	h.tick()
	if !h.g.muted || !h.g.w.paused {
		t.Fatalf("pause mute row: muted=%v paused=%v", h.g.muted, h.g.w.paused)
	}

	reduced := rows[4]
	rx, ry := reduced.x+reduced.w/2, reduced.y+reduced.h/2
	h.tt.ClickAt(float32(rx), float32(ry))
	h.tick()
	if !h.g.ui.reduced || !h.g.w.paused {
		t.Fatalf("pause reduced row: reduced=%v paused=%v", h.g.ui.reduced, h.g.w.paused)
	}

	cont := rows[0]
	h.tt.ClickAt(float32(cont.x+cont.w/2), float32(cont.y+cont.h/2))
	h.tick()
	if h.g.w.paused {
		t.Fatal("pause continue row did not resume the battle")
	}
}

func TestNewUILayoutRegionsAndHitTargets(t *testing.T) {
	onCanvas := func(name string, r boxRect) {
		t.Helper()
		if r.w <= 0 || r.h <= 0 || r.x < 0 || r.y < 0 || r.x+r.w > canvasW || r.y+r.h > canvasH {
			t.Errorf("%s is empty or outside the canvas: %+v", name, r)
		}
	}
	onCanvas("title CTA", titleCTARect())
	onCanvas("setup CTA", setupCTARect())
	rows := pauseRows()
	for i, row := range rows {
		onCanvas("pause row", row)
		if i > 0 && row.y < rows[i-1].y+rows[i-1].h {
			t.Errorf("pause row %d overlaps the previous row", i)
		}
	}
	cards := upgradeCardRects()
	for i, card := range cards {
		onCanvas("upgrade card", card)
		for j := range i {
			other := cards[j]
			if card.x < other.x+other.w && other.x < card.x+card.w &&
				card.y < other.y+other.h && other.y < card.y+card.h {
				t.Errorf("upgrade cards %d and %d overlap", i, j)
			}
		}
	}

	g := &nightGame{w: newWorld(17)}
	g.hasPointer = true
	inside := func(r boxRect, want uiTarget) {
		t.Helper()
		g.pointer = vec{r.x + r.w/2, r.y + r.h/2}
		if got := g.targetAtPointer(); got != want {
			t.Errorf("pointer %+v target = %+v, want %+v", g.pointer, got, want)
		}
	}

	g.w.state = stateTitle
	inside(titleCTARect(), uiTarget{kind: targetTitleCTA})
	g.w.state = stateSetup
	inside(setupCTARect(), uiTarget{kind: targetSetupCTA})
	g.w.state = stateBattle
	g.w.paused = true
	for i, row := range rows {
		inside(row, pauseRowTarget(i))
	}
	g.w.paused = false
	g.w.state = stateUpgrade
	g.w.choices = []upgradeKind{upEdge, upCrit, upMove}
	for i, card := range cards {
		inside(card, uiTarget{kind: targetUpgradeCard, index: int16(i)})
	}
}
