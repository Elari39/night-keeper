package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// render_stage4.go draws the stage 4 「灯潮明晦」 warm safe zone on the ground
// layer and 玄冥灯主's two-wave spiral telegraphs in the telegraph pass.
// Wave 1 (gold-amber rays with outward progress fill + countdown arc) and
// wave 2 (violet-pink rays with end crossbar ticks + contracting implosion ring)
// are distinct by both shape and hue, and never flicker in reduced-flash mode.

func (g *nightGame) drawTideZone(pt *ui.Painter) {
	w := g.w
	if !w.stageHasLampTide() {
		return
	}
	pos := w.tidePos
	glow(pt, pos.x, pos.y, lampTideRadius*1.25, cGold, 0.14)
	fillCircle(pt, pos.x, pos.y, lampTideRadius, ui.RGBA(255, 196, 92, 0.10))
	strokeCircle(pt, pos.x, pos.y, lampTideRadius, 3, ui.RGBA(255, 210, 120, 0.78))
	strokeCircle(pt, pos.x, pos.y, lampTideRadius-9, 1.4, ui.RGBA(255, 214, 140, 0.34))
	if g.prefs.HighContrast || g.prefs.Colorblind {
		strokeCircle(pt, pos.x, pos.y, lampTideRadius+5, 2, uiPaper.Alpha(0.80))
	}
	labelMid(pt, pos.x, pos.y-lampTideRadius+20, ui.Span{
		Text: "暖灯域 · 回能增伤", Size: 13, Weight: 700, Color: ui.RGB(255, 222, 150), Font: fontSans,
	})
}

func (g *nightGame) drawSpiralTelegraphs(pt *ui.Painter) {
	w := g.w
	if w.state != stateBattle {
		return
	}
	const outerLen = 170.0
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}

		// Wave 1: locked ringOffset rays with growing fill during 0.62s windup.
		if e.action == actSpiralWindup {
			spiralWindup := xuanmingSpiralWindup
			if e.windupDur > 0 {
				spiralWindup = e.windupDur
			}
			progress := clamp01(1 - e.actionTimer/spiralWindup)
			ringR := e.radius + 95
			strokeCircle(pt, e.pos.x, e.pos.y, ringR, 2.2, ui.RGBA(255, 196, 112, float32(0.45+0.30*progress)))
			strokeArc(pt, e.pos.x, e.pos.y, ringR, -math.Pi/2, -math.Pi/2+2*math.Pi*progress, 3.6, uiLamp.Alpha(0.90))
			for k := 0; k < xuanmingSpiralCount; k++ {
				ang := e.ringOffset + float64(k)*2*math.Pi/float64(xuanmingSpiralCount)
				v := vec{math.Cos(ang), math.Sin(ang)}
				a := e.pos.add(v.scale(e.radius * 0.5))
				b := a.add(v.scale(outerLen))
				seg(pt, float32(a.x), float32(a.y), float32(b.x), float32(b.y), 3, ui.RGBA(255, 196, 112, float32(0.52+0.32*progress)))
				fb := a.add(v.scale(outerLen * progress))
				seg(pt, float32(a.x), float32(a.y), float32(fb.x), float32(fb.y), 5.5, ui.RGBA(255, 170, 90, float32(0.24+0.16*progress)))
			}
		}

		// Wave 2: offset 18° rays shown for the FULL 0.45s countdown before spawn,
		// with end crossbar ticks (non-color encoding) and a contracting inner ring.
		if e.spiralSecondTimer > 0 && e.action != actPhaseShift {
			frac := clamp01(e.spiralSecondTimer / xuanmingSpiralGap) // 1 -> 0 as launch nears
			col := ui.RGBA(226, 138, 246, 0.82)
			for k := 0; k < xuanmingSpiralCount; k++ {
				ang := e.spiralSecondAngle + float64(k)*2*math.Pi/float64(xuanmingSpiralCount)
				v := vec{math.Cos(ang), math.Sin(ang)}
				perp := vec{-v.y, v.x}
				a := e.pos.add(v.scale(e.radius * 0.5))
				b := a.add(v.scale(outerLen * 0.92))
				seg(pt, float32(a.x), float32(a.y), float32(b.x), float32(b.y), 3.6, col)
				t1 := b.sub(perp.scale(7))
				t2 := b.add(perp.scale(7))
				seg(pt, float32(t1.x), float32(t1.y), float32(t2.x), float32(t2.y), 3.2, uiLamp.Alpha(0.88))
			}
			// Contracting ring converges onto the boss body as fuse reaches 0.
			contractR := e.radius + 14 + 96*frac
			strokeCircle(pt, e.pos.x, e.pos.y, contractR, 3, col.Alpha(float32(0.55+0.35*(1-frac))))
			if g.prefs.HighContrast || g.prefs.Colorblind {
				strokeCircle(pt, e.pos.x, e.pos.y, contractR+4, 1.6, uiPaper.Alpha(0.75))
			}
		}
	}
}
