package main

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

// renderEffectCanvas isolates one painter routine on a transparent 1280×720
// surface so presentation-only layers can be compared without the rest of the
// scene contributing pixels.
func renderEffectCanvas(t *testing.T, paint func(*ui.Painter)) *image.RGBA {
	t.Helper()
	canvas := ui.NewCanvas(int(canvasW), int(canvasH))
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(float32(canvasW), float32(canvasH)).Draw(func(p *ui.Painter, r ui.Rect) {
			canvas.Draw(p, func(cp *ui.Painter) { paint(cp) })
			p.ImageRegion(canvas.Bitmap(), ui.Rect{}, r, ui.ImageOptions{})
		})
	}, int(canvasW), int(canvasH))
	tt.Frame()
	return tt.Image()
}

func changedBounds(img, blank image.Image) (minX, minY, maxX, maxY int) {
	b := img.Bounds()
	minX, minY, maxX, maxY = b.Max.X, b.Max.Y, -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r1, g1, b1, a1 := img.At(x, y).RGBA()
			r2, g2, b2, a2 := blank.At(x, y).RGBA()
			if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	return minX, minY, maxX, maxY
}

func TestReducedMotionSuppressesBattleFlashes(t *testing.T) {
	g := &nightGame{w: newWorld(71)}
	g.w.state = stateBattle
	g.w.qteFlash = 0.35
	g.w.player.pos = vec{520, 430}
	g.w.player.prev = vec{470, 436}
	g.w.enemies = append(g.w.enemies, enemy{
		kind: kindBoss, hp: bossMaxHP / 2, maxHP: bossMaxHP, phase: 2,
		action: actPhaseShift, actionTimer: 0.5,
	})

	blank := renderEffectCanvas(t, func(*ui.Painter) {})
	g.ui.reduced = true
	reduced := renderEffectCanvas(t, func(p *ui.Painter) {
		g.drawQteFlash(p)
		g.drawQteSpeedLines(p, 1)
		g.drawBossPhaseSweep(p)
	})
	if !bytes.Equal(reduced.Pix, blank.Pix) {
		t.Fatal("reduced mode still paints the QTE wash, speed lines or boss sweep")
	}

	g.ui.reduced = false
	normal := renderEffectCanvas(t, func(p *ui.Painter) {
		g.drawQteFlash(p)
		g.drawQteSpeedLines(p, 1)
		g.drawBossPhaseSweep(p)
	})
	if bytes.Equal(normal.Pix, blank.Pix) {
		t.Fatal("normal mode painted none of the QTE flash, speed lines or boss sweep")
	}
}

func TestBattleBannerReducedStartsAtFullWidth(t *testing.T) {
	g := &nightGame{w: newWorld(72)}
	g.w.showBanner("完美闪避 · 迟滞", 1.8)

	blank := renderEffectCanvas(t, func(*ui.Painter) {})
	normal := renderEffectCanvas(t, func(p *ui.Painter) { g.drawBattleBanner(p, 132) })
	g.ui.reduced = true
	reduced := renderEffectCanvas(t, func(p *ui.Painter) { g.drawBattleBanner(p, 132) })

	nMinX, _, nMaxX, _ := changedBounds(normal, blank)
	rMinX, _, rMaxX, _ := changedBounds(reduced, blank)
	normalW := nMaxX - nMinX + 1
	reducedW := rMaxX - rMinX + 1
	if normalW <= 0 || reducedW < 180 {
		t.Fatalf("banner at age zero: normal width=%d reduced width=%d, want reduced fully expanded", normalW, reducedW)
	}
	if reducedW <= normalW+60 {
		t.Fatalf("reduced banner did not start settled: normal=%d reduced=%d", normalW, reducedW)
	}
}

func TestBossGaugePhaseTwoMarkerAvoidsLabel(t *testing.T) {
	blank := renderEffectCanvas(t, func(*ui.Painter) {})
	boss := &enemy{kind: kindBoss, hp: bossMaxHP / 2, maxHP: bossMaxHP, phase: 1}
	phase1 := renderEffectCanvas(t, func(p *ui.Painter) { drawBossGauge(p, boss) })
	boss.phase = 2
	phase2 := renderEffectCanvas(t, func(p *ui.Painter) { drawBossGauge(p, boss) })

	// The phase-two marker hangs beneath the trough as a bead. The old
	// full-height stripe ran through the label, so the bead position is the
	// regression guard: clear in phase one, painted in phase two.
	const beadX, beadY = 640, 142
	br, bg, bb, ba := blank.At(beadX, beadY).RGBA()
	r1, g1, b1, a1 := phase1.At(beadX, beadY).RGBA()
	if r1 == br && g1 == bg && b1 == bb && a1 == ba {
		// Expected: untouched by the phase-one gauge.
	} else {
		t.Fatal("phase-one gauge painted the phase-two bead zone below the trough")
	}
	r2, g2, b2, a2 := phase2.At(beadX, beadY).RGBA()
	if r2 == br && g2 == bg && b2 == bb && a2 == ba {
		t.Fatal("phase-two gauge left the half-health bead zone untouched")
	}
}

func TestPopupStylesLifecycleAndCap(t *testing.T) {
	w := newWorld(73)
	w.addPopup(vec{}, "12", popCream)
	if got := w.popups[len(w.popups)-1]; got.style != popupPlain || got.maxLife != 0.72 {
		t.Fatalf("plain popup = style %v life %v, want plain / 0.72", got.style, got.maxLife)
	}
	w.addPopupStyled(vec{}, "38", popGold, popupCrit)
	if got := w.popups[len(w.popups)-1]; got.style != popupCrit || got.maxLife != 0.92 {
		t.Fatalf("crit popup = style %v life %v, want crit / 0.92", got.style, got.maxLife)
	}
	w.addPopupStyled(vec{}, "击破", popCream, popupKill)
	if got := w.popups[len(w.popups)-1]; got.style != popupKill || got.maxLife != 0.92 {
		t.Fatalf("kill popup = style %v life %v, want kill / 0.92", got.style, got.maxLife)
	}

	for i := range maxPopups + 5 {
		w.addPopup(vec{}, fmt.Sprint(i), popGold)
	}
	if len(w.popups) != maxPopups {
		t.Fatalf("popup count = %d, want capped at %d", len(w.popups), maxPopups)
	}
	// Priority eviction: crit ("38") and kill ("击破") survive the flood of
	// plain numbers, while oldest plain numbers ("12", "0".."6") are evicted.
	if w.popups[0].text != "38" || w.popups[0].style != popupCrit ||
		w.popups[1].text != "击破" || w.popups[len(w.popups)-1].text != fmt.Sprint(maxPopups+4) {
		t.Fatalf("popup priority cap kept wrong entries: [0]=%q [1]=%q last=%q",
			w.popups[0].text, w.popups[1].text, w.popups[len(w.popups)-1].text)
	}

	// Player damage (red -N) is top priority and survives even when every
	// other slot is flooded with damage numbers.
	w2 := newWorld(74)
	w2.addPopup(vec{100, 100}, "-18", popRed)
	for i := range maxPopups * 3 {
		w2.addPopup(vec{}, fmt.Sprint(i), popGold)
	}
	foundHurt := false
	for _, pu := range w2.popups {
		if pu.text == "-18" {
			foundHurt = true
		}
	}
	if !foundHurt {
		t.Fatal("player damage popup was evicted by ordinary damage popups")
	}
}

func TestBattleFrameScalesTo960x540(t *testing.T) {
	if testing.Short() {
		t.Skip("scaled battle render skipped in -short")
	}
	g := newNightGame(mustArt(t), false, 74)
	w := g.w
	w.NewRun()
	w.stage = 0
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.showBanner("完美闪避 · 迟滞", 2.4)
	w.bannerTime = 1.9
	pl := &w.player
	pl.pos = vec{520, 470}
	pl.prev = pl.pos
	pl.energy = 80
	w.addEnemy(kindStone, vec{704, 350})
	w.addEnemy(kindMist, vec{424, 406})
	g.steps = 100
	g.ui.settle(w)

	img := renderGameFrameAt(t, g, 960, 540)
	if b := img.Bounds(); b.Dx() != 960 || b.Dy() != 540 {
		t.Fatalf("960×540 frame bounds = %v, want 960×540", b)
	}
	// Scaling a real battle frame must leave a detailed, fully opaque picture
	// rather than a blank canvas or padded strip.
	seen := map[uint32]struct{}{}
	for y := 0; y < 540; y += 12 {
		for x := 0; x < 960; x += 12 {
			c := img.RGBAAt(x, y)
			if c.A == 0 {
				t.Fatalf("transparent pixel in scaled frame at %d,%d", x, y)
			}
			seen[uint32(c.R)<<24|uint32(c.G)<<16|uint32(c.B)<<8|uint32(c.A)] = struct{}{}
		}
	}
	if len(seen) < 96 {
		t.Fatalf("scaled frame only sampled %d colours, expected a detailed battle scene", len(seen))
	}
	box := fitRect(960, 540)
	if math.Abs(box.x) > 1e-9 || math.Abs(box.y) > 1e-9 || math.Abs(box.w-960) > 1e-9 || math.Abs(box.h-540) > 1e-9 {
		t.Fatalf("16:9 fitRect(960,540) = %+v, want exact fill", box)
	}
	letterbox := fitRect(1000, 540)
	if math.Abs(letterbox.x-20) > 1e-9 || math.Abs(letterbox.y) > 1e-9 || math.Abs(letterbox.w-960) > 1e-9 || math.Abs(letterbox.h-540) > 1e-9 {
		t.Fatalf("fitRect(1000,540) = %+v, want 20px side bars with 960×540 content", letterbox)
	}
}

// BenchmarkBattleFrameDraw measures the complete software path (drawFrame plus
// canvas readback and scaling in Mygo's tester) with every short-lived effect
// list at capacity, so growth beyond the caps or an unexpectedly heavy layer is
// visible as a step change in allocations and frame time.
func BenchmarkBattleFrameDraw(b *testing.B) {
	g := newNightGame(mustArt(b), false, 75)
	w := g.w
	w.NewRun()
	w.stage = 0
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.showBanner("完美闪避 · 迟滞", 2.4)
	w.bannerTime = 1.35
	pl := &w.player
	pl.pos = vec{520, 470}
	pl.prev = pl.pos
	pl.energy = 80
	w.addEnemy(kindStone, vec{704, 350})
	w.addEnemy(kindMist, vec{424, 406})
	for range maxPopups {
		w.addPopupStyled(vec{610, 380}, "38", popGold, popupCrit)
	}
	w.addShockwave(pl.pos, 120, 0.3, fxCyan)
	w.addTrail(pl.pos, vec{0, -1})
	w.addImpact(pl.pos, vec{1, 0}, true, fxCream)
	w.addArcGhost(pl.pos, vec{0, 1}, 2)
	w.addBurstFX(pl.pos, 180, 0.4, fxGold)
	w.addSparks(pl.pos, vec{0, -1}, fxGold, 300, 160, math.Pi, 12)
	g.steps = 100
	g.ui.settle(w)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = renderGameFrameAt(b, g, int(canvasW), int(canvasH))
	}
}
