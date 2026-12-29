package main

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

// harness drives the real game.View adapter through Mygo's headless UI
// tester. One tick is slightly longer than a 60 Hz frame, so each tick runs
// exactly one fixed game step.
type harness struct {
	t      *testing.T
	tt     *ui.Tester
	g      *nightGame
	width  int
	height int
}

func newHarness(t *testing.T, seed uint64, width, height int) *harness {
	t.Helper()
	art := mustArt(t)
	g := newNightGame(art, false, seed)
	g.skipDraw = true
	tt := ui.NewTester(func(c *ui.Context) {
		game.View(c, g).Size(float32(width), float32(height))
	}, width, height)
	tt.Frame()
	return &harness{t: t, tt: tt, g: g, width: width, height: height}
}

func (h *harness) tick() {
	h.t.Helper()
	h.tt.Advance(17 * time.Millisecond)
	h.tt.Frame()
}

func (h *harness) ticks(n int) {
	h.t.Helper()
	for range n {
		h.tick()
	}
}

func (h *harness) key(key ui.Key) {
	h.t.Helper()
	h.tt.Key(0, key)
	h.tick()
}

// viewPoint maps a logical 1280×720 point to the tester's window, including
// any letterbox border.
func (h *harness) viewPoint(lx, ly float64) (float32, float32) {
	h.t.Helper()
	box := fitRect(float64(h.width), float64(h.height))
	return float32(box.x + lx*box.w/canvasW), float32(box.y + ly*box.h/canvasH)
}

// quietBattle removes the scheduled wave and leaves the battle state live so
// a test can place its own handful of enemies.
func (h *harness) quietBattle() {
	w := h.g.w
	w.pending = nil
	w.spawnQueue = nil
	w.enemies = nil
	w.projectiles = nil
	w.waveBreak = 1e9
}

func (h *harness) addRestingStone(dx, dy float64) *enemy {
	w := h.g.w
	pos := w.player.pos.add(vec{dx, dy})
	id := w.addEnemy(kindStone, pos)
	for i := range w.enemies {
		if w.enemies[i].id == id {
			w.enemies[i].action = actRest
			w.enemies[i].actionTimer = 999
			return &w.enemies[i]
		}
	}
	h.t.Fatalf("added stone %d not found", id)
	return nil
}

func (h *harness) startWithSpace() {
	h.t.Helper()
	h.key(ui.KeySpace)
	if h.g.w.state != stateSetup {
		h.t.Fatalf("Space on title: state = %v, want setup", h.g.w.state)
	}
	h.key(ui.KeySpace)
	if h.g.w.state != stateIntro {
		h.t.Fatalf("Space on setup: state = %v, want intro", h.g.w.state)
	}
	h.key(ui.KeySpace)
	if h.g.w.state != stateBattle {
		h.t.Fatalf("Space on intro: state = %v, want battle", h.g.w.state)
	}
}

func TestViewTitleIntroAndMouseAttack(t *testing.T) {
	h := newHarness(t, 1, 1280, 720)
	if h.g.w.state != stateTitle {
		t.Fatalf("initial state = %v", h.g.w.state)
	}
	// A click, rather than a key, opens the loadout screen. Space starts the
	// run from there, and a click on the intro card enters the first fight.
	h.tt.ClickAt(640, 360)
	h.tick()
	if h.g.w.state != stateSetup {
		t.Fatalf("title click: state = %v, want setup", h.g.w.state)
	}
	h.key(ui.KeySpace)
	if h.g.w.state != stateIntro {
		t.Fatalf("Space on setup: state = %v, want intro", h.g.w.state)
	}
	h.tt.ClickAt(640, 360)
	h.tick()
	if h.g.w.state != stateBattle {
		t.Fatalf("intro click: state = %v, want battle", h.g.w.state)
	}
	h.quietBattle()
	// This test checks pointer wiring; reset rune levels so the combo damage
	// numbers do not depend on the starting-rune balance.
	resetRuneLevels(h.g.w)
	stone := h.addRestingStone(80, 0)

	// Move the mouse to the right of the keeper and hold the left button.
	mx, my := h.viewPoint(h.g.w.player.pos.x+130, h.g.w.player.pos.y)
	h.tt.Move(mx, my)
	h.tick()
	h.tt.PressButton(0, mx, my)
	reached := false
	for i := 0; i < 120; i++ {
		h.tick()
		if stone.hp == 110-44 {
			reached = true
			break
		}
	}
	h.tt.ReleaseButton(0, mx, my)
	h.tick()
	if !reached {
		t.Fatalf("held mouse attack: stone hp = %d, want 66 after one three-hit combo", stone.hp)
	}
	if h.g.aim != aimMouse {
		t.Fatalf("held left button should use mouse aim, got %v", h.g.aim)
	}
	if want := gainedEnergy(h.g.w, energyPerEnemyHit) * 3; h.g.w.player.energy != want {
		t.Fatalf("energy after three hits = %v, want %d", h.g.w.player.energy, want)
	}
	if h.g.w.player.facing.x <= 0.9 {
		t.Fatalf("mouse was to the right but facing = %v", h.g.w.player.facing)
	}
}

func TestViewKeyboardAimDashAndSpaceConfirm(t *testing.T) {
	h := newHarness(t, 2, 1280, 720)
	h.startWithSpace()
	h.quietBattle()
	// The pointer stays on the right; J must still use keyboard aim and pick
	// the enemy on the left.
	h.tt.Move(900, 520)
	h.tick()
	left := h.addRestingStone(-80, 0)

	h.tt.KeyDown(ui.KeyJ)
	hit := false
	for i := 0; i < 40; i++ {
		h.tick()
		if left.hp < 110 {
			hit = true
			break
		}
	}
	h.tt.KeyUp(ui.KeyJ)
	h.tick()
	if !hit {
		t.Fatalf("J did not hit the enemy on the left (hp = %d)", left.hp)
	}
	if want := gainedEnergy(h.g.w, energyPerEnemyHit); h.g.w.player.energy != want {
		t.Fatalf("one slash should add %d energy, got %v", want, h.g.w.player.energy)
	}
	if h.g.aim != aimKeyboard {
		t.Fatalf("J should switch to keyboard aim, got %v", h.g.aim)
	}
	if h.g.w.player.facing.x >= -0.9 {
		t.Fatalf("keyboard aim should face the left enemy, facing = %v", h.g.w.player.facing)
	}

	// D moves right and Space dashes in that direction.
	h.quietBattle()
	h.tt.KeyDown(ui.KeyD)
	startX := h.g.w.player.pos.x
	beforeDash := h.g.w.player.pos.x
	h.ticks(2)
	if h.g.w.player.pos.x <= startX {
		t.Fatalf("D did not move right: %v -> %v", startX, h.g.w.player.pos.x)
	}
	h.key(ui.KeySpace)
	if h.g.w.player.dashCooldown <= 0 {
		t.Fatalf("Space did not start a dash: cooldown = %v", h.g.w.player.dashCooldown)
	}
	h.tt.KeyUp(ui.KeyD)
	h.tick()
	if h.g.w.player.pos.x <= beforeDash {
		t.Fatalf("dash did not carry right: %v -> %v", beforeDash, h.g.w.player.pos.x)
	}
}

func TestViewPauseRetryFocusAndDefeat(t *testing.T) {
	h := newHarness(t, 3, 1280, 720)
	h.startWithSpace()
	h.quietBattle()
	stone := h.addRestingStone(300, 0)
	w := h.g.w
	w.player.hp = 40
	w.levels[upEdge] = 1
	h.ticks(3)

	// Esc pauses and freezes both simulation timers and entity positions.
	h.key(ui.KeyEscape)
	if !w.paused || w.state != stateBattle {
		t.Fatalf("Esc: paused=%v state=%v", w.paused, w.state)
	}
	if !h.g.frozen {
		t.Fatal("paused battle should freeze interpolation")
	}
	stonePos, runTime := stone.pos, w.runTime
	h.ticks(20)
	if stone.pos != stonePos || w.runTime != runTime {
		t.Fatalf("world advanced while paused: pos %v -> %v, time %v -> %v", stonePos, stone.pos, runTime, w.runTime)
	}
	// M toggles mute even while paused.
	h.key(ui.KeyM)
	if !h.g.muted {
		t.Fatal("M did not mute")
	}
	h.key(ui.KeyM)
	if h.g.muted {
		t.Fatal("second M did not unmute")
	}

	// R in the pause menu restarts the stage, keeping upgrades and restoring HP.
	retries := w.retries
	h.key(ui.KeyR)
	if w.state != stateBattle || w.paused {
		t.Fatalf("R retry: state=%v paused=%v", w.state, w.paused)
	}
	if w.player.hp != w.player.maxHP {
		t.Fatalf("retry HP = %d, want full %d", w.player.hp, w.player.maxHP)
	}
	if w.levels[upEdge] != 1 {
		t.Fatalf("retry lost upgrades: %v", w.levels)
	}
	if w.retries != retries+1 || w.attempts < 2 {
		t.Fatalf("retry counters: retries=%d attempts=%d", w.retries, w.attempts)
	}
	if w.wave != 0 || len(w.spawnQueue) != 4 || len(w.enemies) != 0 {
		t.Fatalf("retry reset wave: wave=%d queue=%v enemies=%d", w.wave, w.spawnQueue, len(w.enemies))
	}

	// Losing keyboard focus auto-pauses an active battle. Refocusing and Esc resumes.
	h.tt.SetFocused(false)
	h.tick()
	h.tick()
	if !w.paused {
		t.Fatal("focus loss did not auto-pause")
	}
	frozenAt := w.runTime
	h.ticks(10)
	if w.runTime != frozenAt {
		t.Fatal("auto-paused world advanced")
	}
	h.tt.SetFocused(true)
	h.tick()
	if !w.paused {
		t.Fatal("regaining focus should leave the game paused until the player resumes")
	}
	h.key(ui.KeyEscape)
	if w.paused {
		t.Fatal("Esc did not resume")
	}
	h.ticks(2)
	if w.runTime <= frozenAt {
		t.Fatal("resumed world did not advance")
	}

	// Death and R retry.
	if w.player.invuln > 0 || w.player.dashTimer > 0 {
		h.ticks(60)
	}
	if !w.hurtPlayer(999, w.player.pos) || w.state != stateDefeat {
		t.Fatalf("hurtPlayer: state=%v hp=%d", w.state, w.player.hp)
	}
	h.tick()
	if w.state != stateDefeat {
		t.Fatalf("state without input = %v, want defeat", w.state)
	}
	h.key(ui.KeyR)
	if w.state != stateBattle || w.player.hp != w.player.maxHP || w.levels[upEdge] != 1 {
		t.Fatalf("defeat R: state=%v hp=%d upgrades=%v", w.state, w.player.hp, w.levels)
	}

	// Death and a left click retry too.
	dead := false
	for i := 0; i < 80 && !dead; i++ {
		h.tick()
		if w.player.invuln <= 0 && w.player.dashTimer <= 0 {
			dead = w.hurtPlayer(999, w.player.pos)
		}
	}
	if !dead || w.state != stateDefeat {
		t.Fatalf("could not produce second defeat: state=%v", w.state)
	}
	h.tt.ClickAt(640, 360)
	h.tick()
	if w.state != stateBattle || w.player.hp != w.player.maxHP {
		t.Fatalf("defeat click: state=%v hp=%d", w.state, w.player.hp)
	}

	// T from the pause menu returns to a clean title, without leaking upgrades.
	h.key(ui.KeyEscape)
	h.key(ui.KeyT)
	if w.state != stateTitle {
		t.Fatalf("T did not return to title: %v", w.state)
	}
	h.key(ui.KeySpace)
	if w.state != stateSetup {
		t.Fatalf("Space on title: state = %v, want setup", w.state)
	}
	h.key(ui.KeySpace)
	if w.state != stateIntro || w.stage != 0 || w.levels[upEdge] != 1 || w.retries != 0 {
		t.Fatalf("new run after title: state=%v stage=%d levels=%v retries=%d, want starting runes at level 1", w.state, w.stage, w.levels, w.retries)
	}
}

func TestViewPicksUpgradesWithKeysAndLetterboxedClicks(t *testing.T) {
	h := newHarness(t, 4, 800, 800)
	h.startWithSpace()
	w := h.g.w
	w.player.hp = 50
	w.finishStage()
	if w.state != stateStageClear || len(w.choices) != 0 {
		t.Fatalf("finishStage: state=%v choices=%v, want a clear panel without a draft", w.state, w.choices)
	}
	if w.player.hp != 88 {
		t.Fatalf("stage clear heal = %d, want 88 (50 + ceil(125*0.30))", w.player.hp)
	}
	h.key(ui.KeySpace)
	if w.state != stateUpgrade || len(w.choices) != 3 {
		t.Fatalf("continue stage clear: state=%v choices=%v, want an upgrade with up to three cards", w.state, w.choices)
	}
	first := w.choices[0]
	beforeFirst := w.levels[first]
	h.key(ui.Key1)
	if w.state != stateIntro || w.stage != 1 {
		t.Fatalf("key 1 upgrade: state=%v stage=%d", w.state, w.stage)
	}
	if w.levels[first] != beforeFirst+1 {
		t.Fatalf("key 1 should raise %v from %d to %d, levels=%v", first, beforeFirst, beforeFirst+1, w.levels)
	}

	// Advance to the second stage and its upgrade panel.
	h.key(ui.KeySpace)
	if w.state != stateBattle {
		t.Fatalf("stage 2 intro Space: state=%v", w.state)
	}
	w.finishStage()
	if w.state != stateStageClear || w.stage != 1 {
		t.Fatalf("second finishStage: state=%v stage=%d", w.state, w.stage)
	}
	h.key(ui.KeyEnter)
	if w.state != stateUpgrade || len(w.choices) != 3 {
		t.Fatalf("second upgrade panel: state=%v choices=%v", w.state, w.choices)
	}
	second := w.choices[1]
	beforeLevels := w.levels

	// A click outside both cards does nothing.
	h.tt.ClickAt(5, 5)
	h.tick()
	if w.state != stateUpgrade || w.levels != beforeLevels {
		t.Fatalf("outside click changed upgrade state: state=%v levels=%v", w.state, w.levels)
	}

	// A click inside the middle card, through the 800×800 letterboxed view,
	// picks the second choice.
	rects := upgradeCardRects()
	cx, cy := h.viewPoint(rects[1].x+rects[1].w/2, rects[1].y+rects[1].h/2)
	h.tt.ClickAt(cx, cy)
	h.tick()
	if w.state != stateIntro || w.stage != 2 {
		t.Fatalf("card click: state=%v stage=%d (click at view %.1f,%.1f)", w.state, w.stage, cx, cy)
	}
	if w.levels[second] != beforeLevels[second]+1 {
		t.Fatalf("card click should pick %v: before=%v after=%v", second, beforeLevels, w.levels)
	}
}

func TestViewVictoryAndDefeatKeyboardChoices(t *testing.T) {
	h := newHarness(t, 5, 1280, 720)
	h.startWithSpace()
	w := h.g.w
	w.levels[upEdge] = 1
	w.stage = len(stageDefs) - 1
	w.finishStage()
	if w.state != stateStageClear {
		t.Fatalf("final finishStage: state=%v, want stage clear", w.state)
	}
	h.tick()
	if w.state != stateStageClear {
		t.Fatal("stage-clear panel closed without input")
	}
	h.key(ui.KeyEnter)
	if w.state != stateVictory {
		t.Fatalf("stage-clear Enter: state=%v, want victory", w.state)
	}
	h.tick()
	if w.state != stateVictory {
		t.Fatal("victory closed without input")
	}
	// Victory returns to the loadout screen, keeping the chosen loadout but
	// clearing the run.
	chosen := w.loadout
	h.key(ui.KeyEnter)
	if w.state != stateSetup || w.stage != 0 || w.levels[upEdge] != 0 {
		t.Fatalf("victory Enter should return to setup: state=%v stage=%d levels=%v", w.state, w.stage, w.levels)
	}
	if w.loadout.hero != chosen.hero || w.loadout.weapon != chosen.weapon || !slices.Equal(w.loadout.skills, chosen.skills) {
		t.Fatalf("returning to setup changed the loadout: %+v -> %+v", chosen, w.loadout)
	}

	// Space starts the next run from setup; a second Space enters battle.
	h.key(ui.KeySpace)
	if w.state != stateIntro || w.stage != 0 {
		t.Fatalf("setup Space after victory: state=%v stage=%d", w.state, w.stage)
	}
	h.key(ui.KeySpace)
	if w.state != stateBattle {
		t.Fatalf("intro Space after victory: state=%v", w.state)
	}
	if w.player.invuln > 0 || w.player.dashTimer > 0 {
		h.ticks(60)
	}
	if !w.hurtPlayer(999, w.player.pos) {
		t.Fatal("could not produce defeat")
	}
	h.tick()
	h.key(ui.KeyT)
	if w.state != stateTitle {
		t.Fatalf("defeat T: state=%v", w.state)
	}
}

func TestVersionDisplayTextFormatsBuildMetadata(t *testing.T) {
	orig := version
	t.Cleanup(func() { version = orig })
	cases := map[string]string{
		"":        "dev",
		"dev":     "dev",
		"1.0.0":   "v1.0.0",
		"v1.0.0":  "v1.0.0",
		"V2.1-rc": "V2.1-rc",
	}
	for in, want := range cases {
		version = in
		if got := versionDisplayText(); got != want {
			t.Fatalf("versionDisplayText(%q) = %q, want %q", in, got, want)
		}
	}
}
