package main

import (
	"bytes"
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// Tests for Batch 1B: input buffering, deny feedback, letterbox mouse guard,
// per-weapon auto-aim and retreat facing, Boss telegraph/QTE prediction,
// crow/warden recovery cooldowns, arena charge clamp, reduced-flash and layer
// readability helpers.

func TestInputBufferSurvivesHitstopAndCooldownWindow(t *testing.T) {
	// 1. Dash pressed on first of 4 hitstop steps fires on the first live step.
	w := newBattleWorld(t, 920, weaponBlade, heroBailu)
	w.beginHitstop(4)
	w.Step(stepInput{dashPressed: true})
	if w.player.dashTimer != 0 || w.hitstop != 3 || w.dashBuf <= 0 {
		t.Fatalf("dash should wait during hitstop with buffer held: timer=%v hitstop=%d buf=%v",
			w.player.dashTimer, w.hitstop, w.dashBuf)
	}
	for i := 0; i < 4 && w.player.dashTimer == 0; i++ {
		w.Step(stepInput{})
	}
	if w.player.dashTimer <= 0 || w.player.dashCooldown <= 0 || w.dashBuf != 0 {
		t.Fatalf("buffered dash did not start on first post-hitstop step: timer=%v cd=%v buf=%v",
			w.player.dashTimer, w.player.dashCooldown, w.dashBuf)
	}
	if w.dashDenyFX != 0 {
		t.Fatalf("successful buffered dash triggered deny FX: %v", w.dashDenyFX)
	}

	// 2. Press just before dash cooldown finishes (0.10s < 0.12s buffer) succeeds.
	w2 := newBattleWorld(t, 921, weaponBlade, heroBailu)
	w2.player.dashCooldown = 0.10
	w2.Step(stepInput{dashPressed: true})
	for i := 0; i < 10 && w2.player.dashTimer == 0; i++ {
		w2.Step(stepInput{})
	}
	if w2.player.dashTimer <= 0 || w2.dashDenyFX != 0 {
		t.Fatalf("pre-cooldown dash press was not buffered to cooldown end: timer=%v deny=%v",
			w2.player.dashTimer, w2.dashDenyFX)
	}

	// 3. Press too early (cooldown 0.40s > 0.12s buffer) expires and signals deny.
	w3 := newBattleWorld(t, 922, weaponBlade, heroBailu)
	w3.player.dashCooldown = 0.40
	w3.Step(stepInput{dashPressed: true})
	for i := 0; i < 12 && w3.dashBuf > 0; i++ {
		w3.Step(stepInput{})
	}
	if w3.dashBuf != 0 || w3.dashDenyFX <= 0 || w3.player.dashTimer != 0 {
		t.Fatalf("expired dash buffer should deny without dashing: buf=%v deny=%v timer=%v",
			w3.dashBuf, w3.dashDenyFX, w3.player.dashTimer)
	}

	// 4. Burst buffered during hitstop fires once hitstop clears; low energy denies.
	w4 := newBattleWorld(t, 923, weaponBlade, heroBailu)
	w4.player.energy = energyMax
	w4.beginHitstop(3)
	w4.Step(stepInput{burstPressed: true})
	if w4.player.energy != energyMax {
		t.Fatal("burst should not fire inside hitstop")
	}
	for i := 0; i < 6 && w4.player.energy == energyMax; i++ {
		w4.Step(stepInput{})
	}
	if w4.player.energy != 0 || w4.burstBuf != 0 {
		t.Fatalf("buffered burst did not fire after hitstop: energy=%d buf=%v", w4.player.energy, w4.burstBuf)
	}

	w5 := newBattleWorld(t, 924, weaponBlade, heroBailu)
	w5.player.energy = 30
	w5.Step(stepInput{burstPressed: true})
	for i := 0; i < 12 && w5.burstBuf > 0; i++ {
		w5.Step(stepInput{})
	}
	if w5.player.energy != 30 || w5.burstDenyFX <= 0 {
		t.Fatalf("low-energy burst denial missing: energy=%d deny=%v", w5.player.energy, w5.burstDenyFX)
	}

	// 5. Pause clears pending buffers so resuming never auto-dashes.
	w5.dashBuf = 0.1
	w5.TogglePause()
	if w5.dashBuf != 0 || w5.burstBuf != 0 {
		t.Fatal("pausing left buffered inputs")
	}
}

func TestLetterboxMouseNeverAttacksOrBursts(t *testing.T) {
	// 1000x720 window: content is 1000x562.5 centred at y=78.75 -> top 0..78
	// and bottom 642..720 are letterbox bars outside the logical canvas.
	h := newHarness(t, 925, 1000, 720)
	h.startWithSpace()
	h.quietBattle()
	w := h.g.w
	w.player.energy = energyMax
	w.player.pos = vec{400, 450}
	w.player.prev = w.player.pos

	// Left-click top bar must not switch aim to mouse or start an attack.
	h.tt.Move(500, 20)
	h.tick()
	h.tt.PressButton(0, 500, 20)
	h.tick()
	h.tt.ReleaseButton(0, 500, 20)
	h.tick()
	if h.g.aim != aimKeyboard || w.player.attackTimer != 0 {
		t.Fatalf("letterbox left click affected attack/aim: aim=%v attackTimer=%v", h.g.aim, w.player.attackTimer)
	}

	// Right-click top bar must NOT spend the full lantern energy.
	h.tt.PressButton(1, 500, 20)
	h.tick()
	h.tt.ReleaseButton(1, 500, 20)
	h.tick()
	if w.player.energy != energyMax || w.burstDenyFX != 0 {
		t.Fatalf("letterbox right click spent energy or showed deny: energy=%d deny=%v", w.player.energy, w.burstDenyFX)
	}

	// Clicking inside the logical canvas with right button still casts 灯爆.
	mx, my := h.viewPoint(500, 360)
	h.tt.PressButton(1, mx, my)
	h.tick()
	h.tt.ReleaseButton(1, mx, my)
	if w.player.energy != 0 {
		t.Fatalf("in-canvas right click did not cast ultimate: energy=%d", w.player.energy)
	}
}

func TestKeyboardAutoAimRangeByWeaponAndRetreatFacing(t *testing.T) {
	h := newHarness(t, 926, 1280, 720)
	h.key(ui.KeySpace) // Title -> Setup
	h.g.w.loadout.weapon = weaponBow
	h.key(ui.KeySpace) // Setup -> Intro
	h.key(ui.KeySpace) // Intro -> Battle
	h.quietBattle()
	w := h.g.w
	resetRuneLevels(w)
	// Enemy 380px to the right: well beyond old 190px J auto-aim, inside 640px.
	stone := h.addRestingStone(380, -10)
	w.player.pos = vec{300, 400}
	w.player.prev = w.player.pos
	stone.pos = w.player.pos.add(vec{380, -10})
	stone.prev = stone.pos

	h.tt.KeyDown(ui.KeyJ)
	for i := 0; i < 90 && stone.hp == stone.maxHP; i++ {
		h.tick()
	}
	h.tt.KeyUp(ui.KeyJ)
	if stone.hp >= stone.maxHP {
		t.Fatalf("bow J auto-aim did not hit enemy 380px away: hp=%d/%d", stone.hp, stone.maxHP)
	}

	// Retreat while attacking toward the opposite direction keeps facing on target.
	w2 := newBattleWorld(t, 927, weaponBow, heroBailu)
	w2.player.pos = vec{640, 420}
	w2.player.prev = w2.player.pos
	startX := w2.player.pos.x
	for i := 0; i < 20; i++ {
		w2.Step(stepInput{move: vec{-1, 0}, attackHeld: true, attackDir: vec{1, 0}})
	}
	if w2.player.pos.x >= startX {
		t.Fatalf("player did not retreat left: %v -> %v", startX, w2.player.pos.x)
	}
	if w2.player.facing.x < 0.9 {
		t.Fatalf("retreat overwrote attack facing: facing=%+v, want +x", w2.player.facing)
	}
}

func TestBossFanLocksDirectionAndTelegraphQTE(t *testing.T) {
	w := newBattleWorld(t, 928, weaponBlade, heroBailu)
	w.player.pos = vec{640, 430}
	id := w.addEnemy(kindBoss, vec{640, 220}) // above keeper
	boss := enemyByID(w, id)
	boss.action = actChase
	boss.fanCD = 0
	boss.chargeCD, boss.ringCD, boss.summonCD = 999, 999, 999

	w.stepBoss(boss, stepTime)
	if boss.action != actFanWindup || math.Abs(boss.actionTimer-bossFanWindup) > 1e-9 {
		t.Fatalf("fan windup did not start cleanly: action=%v timer=%v", boss.action, boss.actionTimer)
	}
	lockedDir := boss.dir.norm()
	if lockedDir.y < 0.99 {
		t.Fatalf("initial fan dir = %+v, want roughly (0,+1) toward keeper below", lockedDir)
	}
	// Keeper sidesteps during windup: fan must still fire along lockedDir.
	w.player.pos = vec{840, 430}
	for i := 0; i < 40 && boss.action == actFanWindup; i++ {
		w.stepBoss(boss, stepTime)
	}
	if len(w.projectiles) != 5 {
		t.Fatalf("phase 1 fan count = %d, want 5", len(w.projectiles))
	}
	// Middle ray (index 2 of 5) is along lockedDir, not toward moved keeper.
	mid := w.projectiles[2].vel.norm()
	if mid.dot(lockedDir) < 0.999 {
		t.Fatalf("fan re-aimed after windup lock: mid dir=%+v locked=%+v", mid, lockedDir)
	}

	// QTE prediction: place keeper on the locked ray close enough that a volley
	// fired in 0.02s hits within the 0.26s window; far away in time or off-cone -> false.
	w2 := newBattleWorld(t, 929, weaponBlade, heroBailu)
	w2.player.pos = vec{640, 290}
	w2.player.prev = w2.player.pos
	b2 := enemyByID(w2, w2.addEnemy(kindBoss, vec{640, 220}))
	b2.action = actFanWindup
	b2.dir = vec{0, 1}
	b2.actionTimer = 0.02
	if _, ok := w2.qteThreatTime(w2.stats().qteWindow); !ok {
		t.Fatalf("late fan windup aimed at close keeper should register as QTE threat")
	}
	b2.actionTimer = 0.40 // fires well after the QTE window ends
	if _, ok := w2.qteThreatTime(w2.stats().qteWindow); ok {
		t.Fatal("fan windup firing after QTE window should not be a current QTE threat")
	}
	b2.actionTimer = 0.02
	b2.dir = vec{1, 0} // shoots right; keeper is below at (640,290), outside cone
	if _, ok := w2.qteThreatTime(w2.stats().qteWindow); ok {
		t.Fatal("fan windup aimed away from keeper should not register as QTE threat")
	}

	// Ring windup: player positioned exactly on one ring ray at close range.
	w3 := newBattleWorld(t, 930, weaponBlade, heroBailu)
	b3 := enemyByID(w3, w3.addEnemy(kindBoss, vec{640, 360}))
	w3.player.pos = vec{700, 360} // on +x ray (ringOffset = 0), ~17px past muzzle
	w3.player.prev = w3.player.pos
	b3.action = actRingWindup
	b3.ringOffset = 0
	b3.actionTimer = 0.04
	if _, ok := w3.qteThreatTime(w3.stats().qteWindow); !ok {
		t.Fatal("ring windup aimed onto close keeper should register as QTE threat")
	}
	b3.actionTimer = 0.40
	if _, ok := w3.qteThreatTime(w3.stats().qteWindow); ok {
		t.Fatal("ring windup firing after QTE window should not register now")
	}
}

func TestDashTriggersRealQTEOnBossFanWindupAndFlashFades(t *testing.T) {
	w := newBattleWorld(t, 940, weaponBlade, heroBailu)
	w.player.pos = vec{640, 290}
	w.player.prev = w.player.pos
	b := enemyByID(w, w.addEnemy(kindBoss, vec{640, 220}))
	b.action = actFanWindup
	b.dir = vec{0, 1}
	b.actionTimer = 0.02 // fires shortly, ray reaches close keeper within 0.26s

	// Press Space on the real fixed-step simulation: this should count as a
	// perfect dodge and trigger 迟滞 + qteFlash, which then decays to zero.
	w.Step(stepInput{dashPressed: true})
	if w.stageQtes != 1 || !w.player.dashSpent || w.qteFlash <= 0 {
		t.Fatalf("dash on imminent boss fan did not trigger QTE: qtes=%d spent=%v flash=%v",
			w.stageQtes, w.player.dashSpent, w.qteFlash)
	}
	for i := 0; i < 60 && w.qteFlash > 0; i++ {
		w.Step(stepInput{})
	}
	if w.qteFlash != 0 {
		t.Fatalf("qteFlash persisted after real QTE: %v", w.qteFlash)
	}
}

func TestCrowAndWardenCooldownAfterRest(t *testing.T) {
	// Crow: after rest completes it gets a 1.0s attack cooldown and circles
	// during it instead of immediately entering another telegraph.
	w := newBattleWorld(t, 931, weaponBlade, heroBailu)
	w.player.pos = vec{640, 420}
	e := enemyByID(w, w.addEnemy(kindCrow, vec{640, 190})) // 230px above keeper (<=500, not touching)
	e.action = actRest
	e.actionTimer = stepTime * 0.5
	e.cooldown = 0
	w.stepEnemy(e, stepTime)
	if e.action != actChase || e.cooldown < 0.98 {
		t.Fatalf("crow rest end = action %v cooldown %v, want chase with ~1.0s cooldown", e.action, e.cooldown)
	}
	for i := 0; i < 20; i++ {
		w.stepEnemy(e, stepTime)
	}
	if e.action == actTelegraph {
		t.Fatalf("crow started telegraph immediately after rest despite cooldown=%v", e.cooldown)
	}

	// Warden close to keeper: same guarantee with ~1.1s cooldown.
	w2 := newBattleWorld(t, 932, weaponBlade, heroBailu)
	w2.player.pos = vec{640, 420}
	e2 := enemyByID(w2, w2.addEnemy(kindWarden, vec{640, 340})) // 80px away (<=100)
	e2.action = actRest
	e2.actionTimer = stepTime * 0.5
	e2.cooldown = 0
	w2.stepEnemy(e2, stepTime)
	if e2.action != actChase || e2.cooldown < 1.08 {
		t.Fatalf("warden rest end = action %v cooldown %v, want chase with ~1.1s cooldown", e2.action, e2.cooldown)
	}
	telegraphTick := -1
	for i := 0; i < 90; i++ {
		w2.stepEnemy(e2, stepTime)
		if e2.action == actTelegraph {
			telegraphTick = i
			break
		}
	}
	if telegraphTick < 50 {
		t.Fatalf("warden telegraphed too early after rest at tick %d (want >=50 ~1s cooldown)", telegraphTick)
	}
}

func TestArenaRayDistanceAndReadabilityHelpers(t *testing.T) {
	if d := arenaRayDistance(vec{640, 400}, vec{1, 0}); math.Abs(d-arenaRX) > 1e-6 {
		t.Fatalf("ray +x from centre = %v, want %v", d, arenaRX)
	}
	if d := arenaRayDistance(vec{640, 400}, vec{0, 1}); math.Abs(d-arenaRY) > 1e-6 {
		t.Fatalf("ray +y from centre = %v, want %v", d, arenaRY)
	}
	if d := arenaRayDistance(vec{640 + arenaRX/2, 400}, vec{1, 0}); math.Abs(d-arenaRX/2) > 1e-6 {
		t.Fatalf("ray +x from half-radius = %v, want %v", d, arenaRX/2)
	}

	w := newWorld(933)
	if popupMinY(w) != 118 {
		t.Fatalf("non-boss popupMinY = %v, want 118", popupMinY(w))
	}
	id := w.addEnemy(kindBoss, vec{640, 300})
	if popupMinY(w) != 158 {
		t.Fatalf("boss alive popupMinY = %v, want 158", popupMinY(w))
	}
	enemyByID(w, id).hp = 0
	if popupMinY(w) != 118 {
		t.Fatalf("dead boss popupMinY = %v, want 118", popupMinY(w))
	}
}

func TestReducedFlashingDisablesKeeperStrobeAndFreezesSpawnClock(t *testing.T) {
	g := newNightGame(mustArt(t), false, 934)
	g.w.state = stateBattle
	g.w.player.pos = vec{640, 400}
	g.w.player.prev = vec{640, 400}

	// int(hurtFlash*24): 0.1875*24 = 4.5 -> int 4 (even: normal mode hides sprite);
	// 3.5/24*24 = 3.5 -> int 3 (odd: normal mode draws sprite). Both >0 so tint is same.
	const hBlinkOff, hShow = 0.1875, 3.5 / 24
	g.w.player.hurtFlash = hShow
	g.ui.reduced = false
	normalShow := renderEffectCanvas(t, func(p *ui.Painter) { g.drawKeeper(p, 1) })

	g.w.player.hurtFlash = hBlinkOff
	g.ui.reduced = false
	normalBlink := renderEffectCanvas(t, func(p *ui.Painter) { g.drawKeeper(p, 1) })
	if bytes.Equal(normalShow.Pix, normalBlink.Pix) {
		t.Fatal("test setup invalid: normal mode did not blink between odd/even hurtFlash phases")
	}

	g.ui.reduced = true
	reducedOnBlinkFrame := renderEffectCanvas(t, func(p *ui.Painter) { g.drawKeeper(p, 1) })
	g.w.player.hurtFlash = hShow
	reducedOnVisibleFrame := renderEffectCanvas(t, func(p *ui.Painter) { g.drawKeeper(p, 1) })
	if !bytes.Equal(reducedOnBlinkFrame.Pix, reducedOnVisibleFrame.Pix) {
		t.Fatal("reduced-flashing mode changed the hurt sprite between blink phases")
	}
	// The reduced-effects background differs from the standard light pool.
	// Sample the opaque sprite core to verify a visible keeper in both modes.
	const cx, cy = 635, 375
	if reducedOnBlinkFrame.RGBAAt(cx, cy) != normalShow.RGBAAt(cx, cy) ||
		reducedOnBlinkFrame.RGBAAt(cx, cy) == normalBlink.RGBAAt(cx, cy) {
		t.Fatal("reduced-flashing mode did not retain the keeper on a blink-phase frame")
	}

	// Spawn circles freeze ambient rotation/pulse in reduced mode and while
	// the simulation clock is held (pause / hitstop).
	g.w.pending = []pendingSpawn{{kind: kindImp, pos: vec{400, 300}, timer: 0.4}}
	g.w.stageTime = 5.0
	g.ui.reduced = true
	g.steps = 10
	s1 := renderEffectCanvas(t, func(p *ui.Painter) { g.drawPending(p) })
	g.steps = 9999
	s2 := renderEffectCanvas(t, func(p *ui.Painter) { g.drawPending(p) })
	if !bytes.Equal(s1.Pix, s2.Pix) {
		t.Fatal("reduced-mode spawn telegraph changed pixels with wall/game steps")
	}
	g.ui.reduced = false
	g.w.stageTime = 5.0 // stageTime held still (paused)
	p1 := renderEffectCanvas(t, func(p *ui.Painter) { g.drawPending(p) })
	g.steps = 12345
	p2 := renderEffectCanvas(t, func(p *ui.Painter) { g.drawPending(p) })
	if !bytes.Equal(p1.Pix, p2.Pix) {
		t.Fatal("paused spawn telegraph kept animating via g.steps")
	}
}

func TestBossTelegraphRenderingProducesPixelsAndPauseHoverSyncs(t *testing.T) {
	g := newNightGame(mustArt(t), false, 935)
	g.w.state = stateBattle
	g.w.player.pos = vec{640, 420}
	g.w.player.prev = g.w.player.pos
	id := g.w.addEnemy(kindBoss, vec{640, 240})
	boss := enemyByID(g.w, id)
	boss.action = actFanWindup
	boss.dir = vec{0, 1}
	boss.actionTimer = 0.3
	img := renderEffectCanvas(t, func(p *ui.Painter) { g.drawTelegraphs(p) })
	if len(changedBoundsNonEmpty(img)) == 0 {
		t.Fatal("fan telegraph rendered no pixels")
	}

	// Hovering a pause row updates pauseFocus so Enter runs that row.
	h := newHarness(t, 936, 1280, 720)
	h.startWithSpace()
	h.quietBattle()
	h.key(ui.KeyEscape)
	if !h.g.w.paused {
		t.Fatal("Esc did not pause")
	}
	rows := pauseRows()
	// Row 3 is 静音开关 (index 3).
	r := rows[3]
	h.tt.Move(float32(r.x+r.w/2), float32(r.y+r.h/2))
	h.tick()
	if h.g.pauseFocus != 3 {
		t.Fatalf("hover on pause row 3 set pauseFocus=%d, want 3", h.g.pauseFocus)
	}
	beforeMute := h.g.muted
	h.key(ui.KeyEnter)
	if h.g.muted == beforeMute || h.g.w.paused != true {
		t.Fatalf("Enter after hover did not run hovered mute row: muted %v->%v paused=%v",
			beforeMute, h.g.muted, h.g.w.paused)
	}
}

func changedBoundsNonEmpty(img *image.RGBA) []int {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y).A != 0 {
				return []int{x, y}
			}
		}
	}
	return nil
}
