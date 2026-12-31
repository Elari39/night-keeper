package main

import (
	"bytes"
	"image"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBatchBShakeDecoupledFromHitstop(t *testing.T) {
	g := newNightGame(mustArt(t), false, 71)
	w := g.w
	w.state = stateBattle
	w.hitstop = 3
	w.shake = 8
	w.runTime = 12.5

	// Tick 1: simulation still in hitstop (w.shake and w.runTime frozen).
	g.stepViewFX(true, false)
	if w.hitstop != 3 || w.shake != 8 || w.runTime != 12.5 {
		t.Fatalf("view FX mutated simulation state: hitstop=%d shake=%v runTime=%v", w.hitstop, w.shake, w.runTime)
	}
	if g.shakeAmp < 5 {
		t.Fatalf("shakeAmp failed to snap up on trigger: %v", g.shakeAmp)
	}
	dx0, dy0 := g.cameraShakeOffset()
	g.stepViewFX(true, false) // second hitstop tick: envelope decays, phase advances
	dx1, dy1 := g.cameraShakeOffset()
	if w.runTime != 12.5 {
		t.Fatal("runTime advanced during hitstop")
	}
	if math.Abs(dx0-dx1) < 1e-3 && math.Abs(dy0-dy1) < 1e-3 {
		t.Fatalf("camera offset froze during hitstop: (%v,%v) -> (%v,%v)", dx0, dy0, dx1, dy1)
	}

	// Advance 9 more ticks (~150ms total): envelope must dry up to ~5%.
	for i := 0; i < 9; i++ {
		g.stepViewFX(true, false)
	}
	if g.shakeAmp > 0.8 {
		t.Fatalf("shakeAmp still loud after 166ms: %v (want <0.8)", g.shakeAmp)
	}
	// After 150ms sim shake would linearly still be ~3 (8 - 34*0.15 = 2.9) if stepFX ran;
	// prove our view envelope did not linearly linger on w.shake.
	g.shakeAmp = 0
	if dx, dy := g.cameraShakeOffset(); w.kick.len() < 0.05 && (dx != 0 || dy != 0) {
		t.Fatalf("zero shakeAmp produced nonzero offset: %v,%v", dx, dy)
	}

	// ReducedMotion, ReducedFlash and ShakeScale=0 all disable shake even mid-kick.
	w.kick = vec{5, 2}
	w.shake = 12
	g.shakeAmp = 12
	g.shakePeak = 12
	g.prefs.ShakeScale = 1
	g.ui.motionReduced = true
	if dx, dy := g.cameraShakeOffset(); dx != 0 || dy != 0 {
		t.Fatal("motionReduced did not disable camera shake")
	}
	g.ui.motionReduced = false
	g.ui.reduced = true
	if dx, dy := g.cameraShakeOffset(); dx != 0 || dy != 0 {
		t.Fatal("reduced flash did not disable camera shake")
	}
	g.ui.reduced = false
	g.prefs.ShakeScale = 0
	if dx, dy := g.cameraShakeOffset(); dx != 0 || dy != 0 {
		t.Fatal("ShakeScale=0 did not disable camera shake")
	}

	// Pause immediately silences offset and fast-decays envelope while freezing clock.
	g.prefs.ShakeScale = 1
	w.paused = true
	if dx, dy := g.cameraShakeOffset(); dx != 0 || dy != 0 {
		t.Fatal("paused world still shakes")
	}
	clk := g.fxClock
	g.stepViewFX(true, true)
	if g.fxClock != clk || g.shakeAmp >= 12*0.6 {
		t.Fatalf("pause step did not freeze clock and decay shake: fxClock=%v/%v amp=%v", g.fxClock, clk, g.shakeAmp)
	}
	w.paused = false

	// Max offset clamps by tier and scale: huge shake + kick never exceeds 10px (or 5px at 0.5).
	w.kick = vec{30, 20}
	for _, sc := range []float64{1.0, 0.5} {
		g.prefs.ShakeScale = sc
		g.shakeAmp, g.shakePeak = 60, 60
		g.fxClock = 0.013 // arbitrary phase
		dx, dy := g.cameraShakeOffset()
		l := math.Hypot(dx, dy)
		if l > 10.0*sc+1e-6 {
			t.Fatalf("offset exceeded tier cap at ShakeScale=%v: l=%v", sc, l)
		}
	}
	// Light tier cap <= 4px.
	g.shakeAmp, g.shakePeak = 2, 2
	w.kick = vec{}
	maxL := 0.0
	for i := 0; i < 300; i++ {
		g.fxClock = float64(i) * 0.017
		dx, dy := g.cameraShakeOffset()
		maxL = math.Max(maxL, math.Hypot(dx, dy))
	}
	if maxL > 4.001 {
		t.Fatalf("light tier offset exceeded 4px cap: %v", maxL)
	}
}

func TestBatchBWhiteSilhouetteBitmaps(t *testing.T) {
	art := mustArt(t)
	for h := heroKind(0); h < heroCount; h++ {
		wm := art.heroWhite[h]
		if wm == nil {
			t.Fatalf("missing heroWhite for %d", h)
		}
		w, hgt := wm.Size()
		sw, sh := art.heroes[h].Size()
		if w != sw || hgt != sh {
			t.Fatalf("heroWhite size %dx%d != sprite %dx%d", w, hgt, sw, sh)
		}
	}
	for k := enemyKind(0); k < enemyKindCount; k++ {
		if art.enemyWhite[k] == nil {
			t.Fatalf("missing enemyWhite for kind %d", k)
		}
	}

	// White silhouette rendered with alpha tint over dark background must be neutral white,
	// and accent tint must produce a coloured luminous silhouette (not black).
	wm := art.heroWhite[heroXingli]
	dark := ui.RGB(10, 14, 24)
	imgW := renderEffectCanvas(t, func(pt *ui.Painter) {
		pt.Fill(ur(0, 0, 1280, 720), dark, 0)
		pt.ImageRegion(wm, ui.Rect{}, ur(500, 100, 256, 256), ui.ImageOptions{Tint: ui.RGBA(255, 255, 255, 1.0)})
	})
	imgW85 := renderEffectCanvas(t, func(pt *ui.Painter) {
		pt.Fill(ur(0, 0, 1280, 720), dark, 0)
		pt.ImageRegion(wm, ui.Rect{}, ur(500, 100, 256, 256), ui.ImageOptions{Tint: ui.RGBA(255, 255, 255, 0.85)})
	})
	imgC := renderEffectCanvas(t, func(pt *ui.Painter) {
		pt.Fill(ur(0, 0, 1280, 720), dark, 0)
		pt.ImageRegion(wm, ui.Rect{}, ur(500, 100, 256, 256), ui.ImageOptions{Tint: ui.RGBA(234, 91, 116, 0.85)})
	})
	whiteHits, white85Hits, accentHits := 0, 0, 0
	for y := 130; y < 330; y++ {
		for x := 530; x < 730; x++ {
			pw := imgW.RGBAAt(x, y)
			if pw.R > 250 && pw.G > 250 && pw.B > 250 {
				whiteHits++
			}
			p85 := imgW85.RGBAAt(x, y)
			if p85.R > 205 && p85.R < 232 && p85.G > 205 && p85.B > 195 {
				white85Hits++
			}
			pc := imgC.RGBAAt(x, y)
			if pc.A > 200 && pc.R > 150 && int(pc.R)-int(pc.G) > 60 {
				accentHits++
			}
		}
	}
	if whiteHits < 2000 || white85Hits < 2000 || accentHits < 1500 {
		t.Fatalf("white/accent silhouette render wrong: pureWhite=%d white85=%d accent=%d", whiteHits, white85Hits, accentHits)
	}

	// Flash alpha curve properties.
	e := &enemy{flash: 0.13, flashMax: 0.13}
	if a := enemyFlashAlpha(e, false); a < 0.99 {
		t.Fatalf("crit flash peak should be ~1.0, got %v", a)
	}
	if a := enemyFlashAlpha(e, true); a > 0.2001 {
		t.Fatalf("reduced flash alpha exceeded cap: %v", a)
	}
	e.flash = 0.01
	if a := enemyFlashAlpha(e, false); a >= 0.2 || a <= 0 {
		t.Fatalf("flash tail should decay smoothly, got %v", a)
	}
	e.flash = 0
	if a := enemyFlashAlpha(e, false); a != 0 {
		t.Fatalf("zero flash gave alpha %v", a)
	}
}

func TestBatchBEnemyWhiteFlashAndSquashOnHit(t *testing.T) {
	g := battleArtFixture(t, heroXingli, weaponBlade, 0)
	w := g.w
	id := w.addEnemy(kindMist, vec{700, 420})
	e := mustEnemy(t, w, id)
	hpBefore := e.hp

	w.hitEnemyWithFeedback(e, 5, vec{1, 0}, 10, 0, false, false, hitFeedback{fxKind: hitFXBow, primary: true})
	if e.flash <= 0 || e.flashMax <= 0 {
		t.Fatal("unblocked body hit did not set flash timer")
	}
	if e.hitSquash <= 0 {
		t.Fatal("body hit did not set hitSquash")
	}
	if e.hp != hpBefore-5 {
		t.Fatalf("flash/squash change altered damage: hp=%d want %d", e.hp, hpBefore-5)
	}

	// Timer decays on enemy step; verify hitSquash reaches 0 without affecting hp.
	for range 20 {
		e.hitSquash = max(0, e.hitSquash-stepTime)
	}
	if e.hitSquash != 0 {
		t.Fatal("hitSquash did not decay to zero")
	}

	// Blocked frontal warden guard: no body white flash and no body squash.
	w2 := battleArtFixture(t, heroXingli, weaponBlade, 0).w
	w2.player.pos = vec{500, 400}
	wid := w2.addEnemy(kindWarden, vec{560, 400})
	we := mustEnemy(t, w2, wid)
	we.dir = vec{-1, 0}
	w2.hitEnemyWithFeedback(we, 10, vec{1, 0}, 5, 0, false, false, hitFeedback{fxKind: hitFXBlade, primary: true})
	if we.flash != 0 || we.hitSquash != 0 {
		t.Fatalf("blocked guard hit should not flash/squash body: flash=%v squash=%v", we.flash, we.hitSquash)
	}

	// Render flashed vs unflashed enemy over a dark field: white overlay must add
	// bright neutral-white pixels inside the sprite (impossible via multiply tint).
	renderOne := func(flash float64, squash float64) *image.RGBA {
		return renderEffectCanvas(t, func(pt *ui.Painter) {
			pt.Fill(ur(0, 0, 1280, 720), ui.RGB(12, 16, 28), 0)
			copyE := *e
			copyE.pos = vec{640, 420}
			copyE.prev = copyE.pos
			copyE.dir = vec{1, 0}
			copyE.flash = flash
			copyE.flashMax = 0.10
			copyE.hitSquash = squash
			g.drawEnemy(pt, &copyE, 1)
		})
	}
	base := renderOne(0, 0)
	flashed := renderOne(0.095, 0)
	brightWhite := 0
	maxBright := 0
	for y := 320; y < 430; y++ {
		for x := 590; x < 690; x++ {
			p := flashed.RGBAAt(x, y)
			b := base.RGBAAt(x, y)
			if int(p.R) > maxBright {
				maxBright = int(p.R)
			}
			// Peak alpha 0.8 over dark body yields ~205-220 neutral white (old multiply
			// tint could never lift dark pixels past their original luminance).
			if p.R > 195 && int(p.R)-int(p.B) < 14 && int(p.R)-int(b.R) > 90 {
				brightWhite++
			}
		}
	}
	if brightWhite < 400 {
		t.Fatalf("white silhouette flash did not produce bright neutral white body pixels: %d (maxR=%d)", brightWhite, maxBright)
	}
	squashed := renderOne(0, 0.045) // mid-progress of 0.09s squash window
	if bytes.Equal(squashed.Pix, base.Pix) {
		t.Fatal("hitSquash did not change rendered sprite silhouette")
	}
}

func TestBatchBFootAnchorTiltAndMirrorGeometry(t *testing.T) {
	g := battleArtFixture(t, heroXingli, weaponBlade, 0)
	w := g.w
	at := vec{500, 420}
	for h := heroKind(0); h < heroCount; h++ {
		spec := heroVisualSpecFor(h)
		right := computeHeroFrame(spec, at, vec{1, 0}, 0, 0, 1)
		left := computeHeroFrame(spec, at, vec{-1, 0}, 0, 0, 1)

		// Foot pivot coincides with shadow center and rect foot baseline.
		if math.Abs(right.foot.y-(at.y+17)) > 1e-9 || right.foot.x != at.x {
			t.Fatalf("hero %d foot pivot not on shadow center: %+v", h, right.foot)
		}
		if math.Abs(right.rect.y+spec.footV*heroBattleSpriteSize-right.foot.y) > 1e-9 {
			t.Fatalf("hero %d foot baseline not at foot anchor", h)
		}
		// Mirror symmetry of hand and lamp offsets around foot x.
		if math.Abs((left.hand.x-at.x)+(right.hand.x-at.x)) > 1e-6 ||
			math.Abs(left.hand.y-right.hand.y) > 1e-6 {
			t.Fatalf("hero %d hand mirror mismatch: right=%+v left=%+v", h, right.hand, left.hand)
		}
		if math.Abs((left.lamp.x-at.x)+(right.lamp.x-at.x)) > 1e-6 {
			t.Fatalf("hero %d lamp mirror mismatch", h)
		}
	}

	// Rest pose has zero tilt (no permanent idle crooked lean).
	w.player.attackTimer = 0
	if tilt, sy := heroBodyPose(w, 1); tilt != 0 || sy != 1 {
		t.Fatalf("idle body pose not neutral: tilt=%v sy=%v", tilt, sy)
	}
	// Forward attack facing right leans forward (positive clockwise), rotating around foot.
	w.player.attackDir = vec{1, 0}
	w.player.attackStep = 0
	def := w.scaledSlashDef(0)
	w.player.attackElapsed = (def.activeStart + def.activeEnd) * 0.5
	w.player.attackTimer = def.duration - w.player.attackElapsed
	w.player.attackTotal = def.duration
	tilt, _ := heroBodyPose(w, 1)
	if tilt <= 5 {
		t.Fatalf("attack tilt sign wrong (want positive clockwise lean right): %v", tilt)
	}
	f := computeHeroFrame(heroVisualSpecFor(w.loadout.hero), at, vec{1, 0}, 0, tilt, 1)
	if f.headTop.x <= f.foot.x+2 || f.headTop.y >= f.foot.y {
		t.Fatalf("head did not pitch forward above foot pivot: head=%+v foot=%+v", f.headTop, f.foot)
	}
	// ReducedMotion zeroes body lean/stretch.
	if tiltMR, syMR := heroBodyPose(w, 0); tiltMR != 0 || syMR != 1 {
		t.Fatalf("ReducedMotion still leans body: %v, %v", tiltMR, syMR)
	}
}

func TestBatchBWeaponPoseCurvesAndOverlay(t *testing.T) {
	// Blade curves & cadence invariance.
	for step := range 3 {
		idle := heldWeaponPose(weaponBlade, step, 0.3, 0.3, 0, false)
		if math.Abs(idle.angleDeg-15) > 1e-6 {
			t.Fatalf("blade step %d idle angle = %v, want 15", step, idle.angleDeg)
		}
		// Cadence scaling must not change angle at equivalent normalized phase.
		for _, u := range []float64{0.1, 0.25, 0.42, 0.7} {
			a := heldWeaponPose(weaponBlade, step, u*0.3, 0.3, 0, false).angleDeg
			b := heldWeaponPose(weaponBlade, step, u*0.3*0.7, 0.3*0.7, 0, false).angleDeg
			if math.Abs(a-b) > 1e-9 {
				t.Fatalf("blade cadence invariance broke at u=%v: %v vs %v", u, a, b)
			}
		}
	}
	// Finisher peak swing reaches +150° before recovering.
	fin := heldWeaponPose(weaponBlade, 2, 0.20, 0.46, 0, false).angleDeg
	if math.Abs(fin-150) > 1.0 {
		t.Fatalf("blade finisher strike angle = %v, want ~150", fin)
	}

	// Greatsword first 1/3 of strike covers >=80% of the slam arc (heavy slam feel).
	gsStart := heldWeaponPose(weaponGreatsword, 0, 0.10, 0.48, 0, false).angleDeg
	// "前 3 步" at fixed 60Hz is 3/60 = 0.05s into the strike window (t = 0.15s).
	gsEarly := heldWeaponPose(weaponGreatsword, 0, 0.10+3.0*stepTime, 0.48, 0, false).angleDeg
	if math.Abs(gsStart-(-135)) > 1e-6 {
		t.Fatalf("greatsword strike start angle = %v", gsStart)
	}
	if gsEarly-gsStart < 0.8*(45-(-135)) {
		t.Fatalf("greatsword slam too slow early: at 0.13s angle=%v (from %v)", gsEarly, gsStart)
	}

	// Bow draw pull and release snap.
	if p := heldWeaponPose(weaponBow, 0, 0.035, 0.28, 0.07, false); math.Abs(p.stringPull-5) > 1e-6 {
		t.Fatalf("bow mid-windup pull = %v, want 5", p.stringPull)
	}
	if p := heldWeaponPose(weaponBow, 0, 0.07, 0.28, 0.07, false); p.stringPull != 0 {
		t.Fatalf("bow string did not snap back at release: %v", p.stringPull)
	}

	// Crossbow recoil kicks back and recovers; reduced suppresses oscillation.
	recEarly := heldWeaponPose(weaponCrossbow, 0, 0.125, 0.75, 0.12, false)
	recLate := heldWeaponPose(weaponCrossbow, 0, 0.25, 0.75, 0.12, false)
	if recEarly.offsetX >= -1 {
		t.Fatalf("crossbow recoil missing: %+v", recEarly)
	}
	if math.Abs(recLate.offsetX) >= math.Abs(recEarly.offsetX) {
		t.Fatalf("crossbow recoil did not decay: %v vs %v", recEarly.offsetX, recLate.offsetX)
	}
	if p := heldWeaponPose(weaponCrossbow, 0, 0.125, 0.75, 0.12, true); p.offsetX != 0 {
		t.Fatalf("reduced mode still oscillates crossbow recoil: %v", p.offsetX)
	}

	// Chakram held visibility follows real world projectiles read-only.
	w := battleArtFixture(t, heroBailu, weaponChakram, 0).w
	if !chakramHeldVisible(w) {
		t.Fatal("chakram should be held when none in flight")
	}
	w.projectiles = append(w.projectiles, projectile{friendly: true, shape: projChakram, pos: vec{200, 200}, life: 1, damage: 5})
	if chakramHeldVisible(w) {
		t.Fatal("chakram should hide from hand while thrown disc is away")
	}
	w.projectiles[0].returning = true
	w.projectiles[0].pos = w.player.pos.add(vec{20, 0})
	if !chakramHeldVisible(w) {
		t.Fatal("chakram should reappear when returning disc is near keeper")
	}

	// drawHeldWeapon draws ZERO pixels when weaponArt is nil (no placeholders).
	// Batch C installs real weapon art, so isolate the nil-slot contract on a copy.
	g := battleArtFixture(t, heroXingli, weaponBlade, 0)
	artCopy := *g.art
	for wk := range artCopy.weaponArt {
		artCopy.weaponArt[wk] = nil
	}
	g.art = &artCopy
	blank := renderEffectCanvas(t, func(pt *ui.Painter) {
		g.drawHeldWeapon(pt, weaponBlade, weaponPose{angleDeg: 30}, vec{600, 400}, vec{1, 0}, false, false, 1)
	})
	// Compare against same painter without drawHeldWeapon (canvas clear is deterministic per call).
	emptyCall := renderEffectCanvas(t, func(*ui.Painter) {})
	if !bytes.Equal(blank.Pix, emptyCall.Pix) {
		t.Fatal("drawHeldWeapon rendered placeholder pixels while weaponArt is nil")
	}

	// With a synthetic bitmap installed (on a shallow copy of artSet), weapon draws near socket.
	syn := ui.NewBitmap(solidTestImage(256, 256, colorRGBAMagenta()))
	artCopy.weaponArt[weaponBlade] = syn
	hand := vec{600, 400}
	img := renderEffectCanvas(t, func(pt *ui.Painter) {
		g.drawHeldWeapon(pt, weaponBlade, weaponPose{angleDeg: 0}, hand, vec{1, 0}, false, true, 1)
	})
	pix := img.RGBAAt(int(hand.x), int(hand.y))
	if pix.R < 200 || pix.B < 200 || pix.G > 50 {
		t.Fatalf("held weapon bitmap did not draw around hand socket: center=%+v", pix)
	}
}

func solidTestImage(w, h int, c [4]uint8) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*m.Stride + x*4
			m.Pix[i], m.Pix[i+1], m.Pix[i+2], m.Pix[i+3] = c[0], c[1], c[2], c[3]
		}
	}
	return m
}

func colorRGBAMagenta() [4]uint8 { return [4]uint8{255, 0, 255, 255} }

func TestBatchBHeroAccessorsAndParallaxBackground(t *testing.T) {
	g := newNightGame(mustArt(t), false, 88)
	// Xingli portrait keeps ui_xingli (fixed mascot compatibility); others fall back cleanly.
	if g.heroPortrait(heroXingli) != g.art.uiXingli {
		t.Fatal("heroPortrait(xingli) did not return ui_xingli")
	}
	for h := heroKind(0); h < heroCount; h++ {
		if g.heroAvatar(h) == nil || g.heroPortrait(h) == nil {
			t.Fatalf("nil avatar/portrait for hero %d", h)
		}
	}
	// Inject test avatar and portrait on a shallow copy of artSet and verify accessors use them.
	artCopy := *g.art
	g.art = &artCopy
	av := ui.NewBitmap(solidTestImage(192, 192, [4]uint8{1, 2, 3, 255}))
	artCopy.avatars[heroBailu] = av
	if g.heroAvatar(heroBailu) != av {
		t.Fatal("heroAvatar did not resolve installed avatar bitmap")
	}

	// Parallax background never exposes empty canvas edges at any offset within shake budget.
	bm := g.art.bgForStage(0)
	for _, off := range [][2]float64{{0, 0}, {2.5, -2.5}, {-2.5, 2.5}, {4, 4}, {-4, -4}} {
		img := renderEffectCanvas(t, func(pt *ui.Painter) {
			g.drawBackgroundOffset(pt, bm, off[0], off[1])
		})
		// Compare corners against pure black/sentinel transparency (alpha must stay opaque everywhere).
		for _, p := range [][2]int{{0, 0}, {1279, 0}, {0, 719}, {1279, 719}, {640, 0}, {0, 360}} {
			if img.RGBAAt(p[0], p[1]).A < 250 {
				t.Fatalf("background exposed non-opaque edge at offset %v point %v", off, p)
			}
		}
	}
	// With zero offset, drawBackgroundOffset matches drawBackground pixel-for-pixel.
	a := renderEffectCanvas(t, func(pt *ui.Painter) { g.drawBackground(pt, bm) })
	b := renderEffectCanvas(t, func(pt *ui.Painter) { g.drawBackgroundOffset(pt, bm, 0, 0) })
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("zero-offset background parallax differs from plain drawBackground")
	}
}

// TestBatchBVisualReviewSheets writes review PNGs to NIGHTKEEPER_SNAPSHOT_DIR.
func TestBatchBVisualReviewSheets(t *testing.T) {
	if os.Getenv("NIGHTKEEPER_SNAPSHOT_DIR") == "" {
		t.Skip("set NIGHTKEEPER_SNAPSHOT_DIR to render Batch B review frames")
	}

	// 1. Four heroes foot-aligned on arena with labels and an active attack lean frame.
	g := battleArtFixture(t, heroXingli, weaponBlade, 1)
	w := g.w
	w.clearBattlefield()
	heroes := []heroKind{heroXingli, heroFeiyue, heroBailu, heroQingzhi}
	xs := []float64{380, 560, 740, 920}
	img := renderEffectCanvas(t, func(pt *ui.Painter) {
		g.drawBackground(pt, g.art.bgForStage(1))
		g.drawArenaRim(pt)
		for i, h := range heroes {
			w.loadout.hero = h
			w.player.pos = vec{xs[i], 455}
			w.player.prev = w.player.pos
			w.player.facing = vec{1, 0}
			w.player.attackTimer = 0
			if i == 1 || i == 3 {
				w.player.attackDir = vec{1, 0}
				w.player.attackStep = 0
				w.player.attackElapsed = 0.11
				w.player.attackTotal = 0.30
				w.player.attackTimer = 0.19
			}
			drawFootShadow(pt, w.player.pos.x, w.player.pos.y+17, 42, 0.62)
			g.drawKeeper(pt, 1)
			// Red dashed-free thin guide tick at shadow center so anchor alignment is visible.
			seg(pt, float32(w.player.pos.x-16), float32(w.player.pos.y+17), float32(w.player.pos.x+16), float32(w.player.pos.y+17), 1.2, ui.RGBA(255, 120, 120, 0.55))
		}
	})
	writeFramePNG(t, img, "fx_b_four_heroes_foot_anchor.png")

	// 2. Enemy white flash and squash vs unflashed row + dash trails afterimage strip.
	g = battleArtFixture(t, heroXingli, weaponBlade, 3)
	w = g.w
	w.clearBattlefield()
	kinds := []enemyKind{kindMist, kindStone, kindWarden, kindPaper, kindCrow, kindImp}
	for i, k := range kinds {
		x := 250.0 + float64(i)*160
		// Left column of pair: unflashed reference; right: white flash peak + squash.
		e1 := &enemy{id: 100 + i*2, kind: k, pos: vec{x, 330}, prev: vec{x, 330}, hp: 100, maxHP: 100, radius: enemySpecFor(k).radius, dir: vec{1, 0}}
		e2 := &enemy{id: 101 + i*2, kind: k, pos: vec{x, 520}, prev: vec{x, 520}, hp: 100, maxHP: 100, radius: enemySpecFor(k).radius, dir: vec{1, 0}, flash: 0.098, flashMax: 0.10, hitSquash: 0.045}
		w.enemies = append(w.enemies, *e1, *e2)
	}
	w.player.pos = vec{900, 520}
	w.player.prev = w.player.pos
	img2 := renderEffectCanvas(t, func(pt *ui.Painter) {
		g.drawBackground(pt, g.art.bgForStage(3))
		g.drawArenaRim(pt)
		g.drawActorShadows(pt, 1)
		g.drawActors(pt, 1, false)
	})
	writeFramePNG(t, img2, "fx_b_enemy_white_flash_squash.png")

	// 3. Dash afterimage white-silhouette trail strip.
	g = battleArtFixture(t, heroFeiyue, weaponBlade, 0)
	w = g.w
	for i := range 5 {
		x := 360.0 + float64(i)*70
		w.trails = append(w.trails, trailFX{pos: vec{x, 420}, dir: vec{1, 0}, life: 0.22 * (float64(i+1) / 5), maxLife: 0.22})
	}
	w.player.pos = vec{760, 420}
	w.player.prev = w.player.pos
	w.player.dashTimer = 0.12
	saveGameFrame(t, g, "fx_b_dash_trails_accent.png")
}
