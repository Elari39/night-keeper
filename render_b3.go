package main

import (
	"github.com/egoist/mygo/ui"
)

// render_b3.go draws batch 3B-1 vector overlays: priest chant telegraph & link
// lines, bell-membrane rings, candle-puppet linked blast circles (drawn from
// w.hazards so they stay visible during the martyr fuse after puppet death),
// elite gold rims/badges and lamp-dew pickups. All styles respect reduced flash
// and high-contrast / colorblind preferences.

func (g *nightGame) drawB3Overlays(pt *ui.Painter, alpha float64) {
	w := g.w
	if w.state != stateBattle {
		return
	}

	// Lamp-dew pickups on the ground.
	for i := range w.pickups {
		p := &w.pickups[i]
		glow(pt, p.pos.x, p.pos.y, 20, uiJade, 0.30)
		fillCircle(pt, p.pos.x, p.pos.y, 8, ui.RGBA(28, 52, 38, 0.95))
		strokeCircle(pt, p.pos.x, p.pos.y, 8, 1.8, uiJade.Alpha(0.95))
		fillCircle(pt, p.pos.x-2, p.pos.y-2, 2.8, cCream)
	}

	// Priest chant telegraph circle + link lines to allies who will receive 铃膜.
	bronze := ui.RGB(236, 186, 96)
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 || e.action != actBellChant {
			continue
		}
		strokeCircle(pt, e.pos.x, e.pos.y, bellLinkRange, 2.4, bronze.Alpha(0.55))
		fillCircle(pt, e.pos.x, e.pos.y, bellLinkRange, ui.RGBA(236, 186, 96, 0.06))
		frac := clamp01(e.actionTimer / bellChantWindup)
		if frac > 0 {
			strokeArc(pt, e.pos.x, e.pos.y, bellLinkRange, -1.5707963, -1.5707963+6.2831853*frac, 3, bronze)
		}
		if g.prefs.HighContrast || g.prefs.Colorblind {
			strokeCircle(pt, e.pos.x, e.pos.y, bellLinkRange-5, 1.8, uiPaper.Alpha(0.65))
		}
		n := len(w.enemies)
		for j := 0; j < n; j++ {
			o := &w.enemies[j]
			if o.hp <= 0 || o.id == e.id || enemySpecFor(o.kind).isBoss {
				continue
			}
			if o.pos.sub(e.pos).len() > bellLinkRange+o.radius {
				continue
			}
			seg(pt, float32(e.pos.x), float32(e.pos.y), float32(o.pos.x), float32(o.pos.y), 2.2, bronze.Alpha(0.52))
		}
	}

	// Linked ignition hazards (including 0.28s martyr fuse after puppet death):
	// drawn directly from w.hazards at exact h.pos/h.radius so circle == blast.
	for i := range w.hazards {
		h := &w.hazards[i]
		if h.sourceID == 0 {
			continue
		}
		prog := 1 - clamp01(h.fuse/max(h.maxFuse, 0.01))
		fillCircle(pt, h.pos.x, h.pos.y, h.radius, ui.RGBA(255, 92, 42, float32(0.10+0.14*prog)))
		strokeCircle(pt, h.pos.x, h.pos.y, h.radius, 3, ui.RGBA(255, 112, 58, 0.92))
		innerR := h.radius * (1 - 0.55*prog)
		strokeCircle(pt, h.pos.x, h.pos.y, innerR, 2, uiLamp.Alpha(0.72))
		if g.prefs.HighContrast || g.prefs.Colorblind {
			strokeCircle(pt, h.pos.x, h.pos.y, h.radius+5, 2, uiPaper.Alpha(0.85))
		}
	}

	// Bell membranes and elite vector gold emblems above/beside enemies.
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}
		at := lerpVec(e.prev, e.pos, alpha)
		if e.bellShieldT > 0 {
			r := e.radius + 9
			fillCircle(pt, at.x, at.y, r, ui.RGBA(236, 186, 96, 0.06))
			strokeCircle(pt, at.x, at.y, r, 2.4, bronze.Alpha(0.78))
		}
		if e.elite != eliteNone && !enemySpecFor(e.kind).isBoss {
			r := e.radius + 5
			strokeCircle(pt, at.x, at.y, r, 2.2, cGold.Alpha(0.78))
			// Vector diamond emblem + 1-char tag above enemy so type never
			// relies on hue alone (colorblind-safe by construction).
			bx, by := at.x, at.y-e.radius-20
			pt.Fill(ur(bx-13, by-11, 26, 22), ui.RGBA(18, 22, 36, 0.88), 5)
			pt.Stroke(ur(bx-13, by-11, 26, 22), cGold.Alpha(0.85), 5, 1.4)
			tag := "迅"
			switch e.elite {
			case eliteFury:
				tag = "巨"
			case eliteGlow:
				tag = "辉"
			}
			labelMid(pt, bx, by+1, ui.Span{Text: tag, Size: 12, Weight: 800, Color: cGold, Font: fontSans})
		}
	}
}
