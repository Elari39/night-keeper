package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// setupSlotCount is the number of starting runes carried into a run.
const setupSlotCount = 4

func heroAccent(h heroKind) ui.Color {
	switch h {
	case heroFeiyue:
		return ui.RGBA(235, 91, 116, 0.96) // 绯红，与战斗 accent 一致
	case heroBailu:
		return ui.RGBA(240, 212, 150, 0.96) // 月白暖金（守月+暖灯）
	case heroQingzhi:
		return ui.RGBA(110, 214, 172, 0.96) // 翠青玉绿，B 远低于 G 区别于灵青
	default:
		return ui.RGBA(146, 168, 250, 0.96) // 星蓝紫（蓝蝶提灯人，远离灵青绿调）
	}
}

func weaponAccent(kind weaponKind) ui.Color {
	switch kind.class() {
	case classBow:
		return ui.RGBA(142, 228, 192, 0.96)
	case classCaster:
		return ui.RGBA(236, 160, 228, 0.96)
	default:
		return ui.RGBA(255, 212, 136, 0.96)
	}
}

func ultimateName(kind weaponKind) string { return weaponDefFor(kind).ultName }

func heroTabRects() [heroCount]ui.Rect {
	var out [heroCount]ui.Rect
	for i := range out {
		out[i] = ui.Rect{X: 38 + float32(i)*90, Y: 536, W: 82, H: 92}
	}
	return out
}

// weaponCardRects maps global weapon index i to its card slot on its page
// (6 cards per page in 3×2). For weaponCount <= 6 this equals the exact legacy
// positions; if a 7th+ weapon is added later, page navigation reveals them
// without overflowing the detail box at y=390.
func weaponCardRects() [weaponCount]ui.Rect {
	var out [weaponCount]ui.Rect
	for i := range out {
		local := i % weaponPageSize
		col := local % 3
		row := local / 3
		out[i] = ui.Rect{
			X: 428 + float32(col)*146,
			Y: 144 + float32(row)*122,
			W: 136, H: 114,
		}
	}
	return out
}

func (g *nightGame) weaponOnPage(i int) bool {
	return i >= 0 && i < int(weaponCount) && i/weaponPageSize == g.setupWeaponPage
}

func setupSlotRects() [setupSlotCount]ui.Rect {
	var out [setupSlotCount]ui.Rect
	for i := range out {
		out[i] = ui.Rect{X: 900, Y: 144 + float32(i)*76, W: 336, H: 66}
	}
	return out
}

// drawSetup presents the complete pre-run loadout in three fixed panels so the
// player can compare heroes, weapons and four starting runes without submenus.

// drawWeaponGlyph draws refined vector emblems for the six weapons using true
// angled segments (seg) and filled blade shapes.
func drawWeaponGlyph(pt *ui.Painter, cx, cy, size float64, kind weaponKind, col ui.Color) {
	s := size
	w := math.Max(2.2, s*0.068)
	line := func(x1, y1, x2, y2, lw float64, c ui.Color) {
		seg(pt, float32(cx+x1*s), float32(cy+y1*s), float32(cx+x2*s), float32(cy+y2*s), float32(lw), c)
	}
	gold := cGold
	switch kind {
	case weaponBlade:
		// Crescent curved blade sweeping upper-right with tsuba guard and grip.
		pts := make([][2]float32, 0, 12)
		for i := 0; i <= 10; i++ {
			t := float64(i) / 10
			a := -0.35 + t*1.45
			r := 0.34 - 0.05*math.Sin(t*math.Pi)
			pts = append(pts, [2]float32{float32(cx + math.Cos(a)*r*s - 0.06*s), float32(cy + math.Sin(a)*r*s - 0.04*s)})
		}
		pt.StrokePolyline(pts, float32(w+1.5), col)
		line(-0.22, 0.14, 0.16, -0.20, w*0.7, gold.Alpha(0.9))
		line(-0.20, 0.20, 0.14, -0.14, w*1.1, gold)
		line(-0.27, 0.27, -0.14, 0.14, w*1.15, col)
		fillCircle(pt, cx-0.28*s, cy+0.28*s, w*0.62, gold)
	case weaponGreatsword:
		// Broad heavy greatsword pointing up-right, filled blade + fuller ridge.
		p := &ui.Path{}
		p.MoveTo(float32(cx+0.30*s), float32(cy-0.32*s)).
			LineTo(float32(cx+0.06*s), float32(cy-0.28*s)).
			LineTo(float32(cx-0.16*s), float32(cy-0.06*s)).
			LineTo(float32(cx-0.06*s), float32(cy+0.04*s)).
			LineTo(float32(cx+0.16*s), float32(cy-0.17*s)).
			Close()
		pt.FillPath(p, col)
		pt.StrokePath(p, float32(w*0.5), gold.Alpha(0.75))
		line(0.22, -0.24, -0.12, 0.10, w*0.55, uiPaper)
		line(-0.17, -0.02, 0.10, 0.25, w*1.5, gold)
		line(-0.12, 0.12, -0.28, 0.28, w*1.35, col)
		fillCircle(pt, cx-0.29*s, cy+0.29*s, w*0.72, gold)
	case weaponBow:
		// Risen arc bow with string attached to exact limb endpoints and arrow.
		cx0 := cx - 0.10*s
		r := 0.33 * s
		a0, a1 := -0.38*math.Pi, 0.38*math.Pi
		withArcPoints(cx0, cy, r, a0, a1, func(pts [][2]float32) {
			pt.StrokePolyline(pts, float32(w+1.0), col)
			p0, p1 := pts[0], pts[len(pts)-1]
			seg(pt, p0[0], p0[1], p1[0], p1[1], float32(w*0.45), uiPaperDim.Alpha(0.9))
		})
		// Arrow from nock to head on the right.
		line(-0.22, 0.0, 0.32, 0.0, w*0.95, gold)
		line(0.32, 0.0, 0.21, -0.075, w*0.85, gold)
		line(0.32, 0.0, 0.21, 0.075, w*0.85, gold)
		line(-0.22, 0.0, -0.28, -0.055, w*0.8, cCyan.Alpha(0.85))
		line(-0.22, 0.0, -0.28, 0.055, w*0.8, cCyan.Alpha(0.85))
	case weaponCrossbow:
		// Horizontal heavy crossbow stock with wide prod and bolt.
		cx0 := cx - 0.12*s
		r := 0.30 * s
		withArcPoints(cx0, cy, r, math.Pi/2-0.36*math.Pi, math.Pi/2+0.36*math.Pi, func(pts [][2]float32) {
			pt.StrokePolyline(pts, float32(w+1.2), col)
			p0, p1 := pts[0], pts[len(pts)-1]
			seg(pt, p0[0], p0[1], p1[0], p1[1], float32(w*0.5), uiPaperDim.Alpha(0.9))
		})
		// Stock and trigger.
		line(-0.30, 0, 0.22, 0, w*1.7, col)
		line(0.0, 0.03, -0.05, 0.20, w*1.1, gold)
		// Bolt and head.
		line(-0.20, -0.09, 0.33, -0.09, w*0.75, gold)
		line(0.33, -0.09, 0.23, -0.15, w*0.75, gold)
		line(0.33, -0.09, 0.23, -0.03, w*0.75, gold)
	case weaponStaff:
		// Slender staff with lantern-cage crown and glowing star core.
		line(-0.26, 0.28, 0.14, -0.12, w*1.25, col)
		line(-0.26, 0.28, -0.21, 0.23, w*1.5, gold)
		ox, oy := cx+0.17*s, cy-0.15*s
		glow(pt, ox, oy, size*0.28, col, 0.32)
		strokeCircle(pt, ox, oy, size*0.145, float32(w*0.85), gold)
		fillCircle(pt, ox, oy, size*0.085, col)
		fillCircle(pt, ox, oy, size*0.042, uiPaper)
		for i := 0; i < 4; i++ {
			a := float64(i)*math.Pi/2 + math.Pi/4
			line(0.17+math.Cos(a)*0.18, -0.15+math.Sin(a)*0.18, 0.17+math.Cos(a)*0.25, -0.15+math.Sin(a)*0.25, w*0.8, gold)
		}
	default:
		// Chakram: sharp outer ring, inner gold hub and six crescent teeth.
		strokeCircle(pt, cx, cy, size*0.26, float32(w+1.4), col)
		strokeCircle(pt, cx, cy, size*0.14, float32(w*0.65), gold)
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			ca, sa := math.Cos(a), math.Sin(a)
			line(ca*0.23, sa*0.23, ca*0.34-sa*0.05, sa*0.34+ca*0.05, w*0.95, col)
			line(ca*0.34-sa*0.05, sa*0.34+ca*0.05, ca*0.28-sa*0.08, sa*0.28+ca*0.08, w*0.75, gold)
		}
		fillCircle(pt, cx, cy, size*0.045, uiPaper)
	}
}
