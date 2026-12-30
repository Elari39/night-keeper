package main

import (
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
)

// The interface uses two materials throughout: cool ink-glass for structure
// and warm lamplight for anything the player can act on. Threat red and spirit
// violet are reserved for the battlefield so they never read as decoration.
var (
	uiInk       = ui.RGB(7, 12, 27)
	uiInkDeep   = ui.RGB(4, 8, 20)
	uiInkRaised = ui.RGB(13, 21, 42)
	uiInkLine   = ui.RGB(92, 111, 148)
	uiPaper     = ui.RGB(255, 246, 228)
	uiPaperDim  = ui.RGB(199, 207, 222)
	uiPaperFade = ui.RGB(150, 164, 190)
	uiLamp      = ui.RGB(255, 215, 132)
	uiLampHot   = ui.RGB(255, 232, 181)
	uiGoldSoft  = ui.RGB(238, 183, 111)
	uiEmber     = ui.RGB(232, 165, 98)
	uiSpirit    = ui.RGB(139, 232, 230)
	uiDanger    = ui.RGB(255, 151, 142)
	uiJade      = ui.RGB(154, 220, 180)
	uiVermilion = ui.RGB(182, 58, 52)
)

type panelTone int

const (
	panelGlass panelTone = iota
	panelRaised
	panelHollow
	panelAlert
)

// drawPanel paints the shared ink-glass shell at its exact rect. Lift controls
// lamplight rim, border glow and soft shadow strength, never geometry: callers
// that move a card wrap shell and contents in one shared slideY.
func drawPanel(pt *ui.Painter, r boxRect, radius float32, tone panelTone, accent ui.Color, lift float64) {
	lift = clamp01(lift)
	y := r.y
	rr := ur(r.x, y, r.w, r.h)

	bg := ui.RGBA(8, 14, 31, 0.90)
	edge := ui.RGBA(120, 142, 181, 0.26)
	glint := accent
	switch tone {
	case panelRaised:
		bg = ui.RGBA(13, 22, 43, 0.95)
		edge = ui.RGBA(152, 172, 205, 0.32)
	case panelHollow:
		bg = ui.RGBA(6, 11, 25, 0.68)
		edge = ui.RGBA(110, 128, 164, 0.20)
	case panelAlert:
		bg = ui.RGBA(22, 14, 29, 0.95)
		edge = ui.RGBA(255, 151, 142, 0.40)
	}
	// Layered translucent shadow instead of per-frame Gaussian blur keeps HUD
	// drawing cheap on both software and GPU rasterisers.
	pt.Fill(ur(r.x-2, y+4, r.w+4, r.h+2), ui.RGBA(1, 4, 12, float32(0.16+0.06*lift)), radius+2)
	pt.Fill(ur(r.x+1, y+6, r.w, r.h), ui.RGBA(1, 4, 12, float32(0.26+0.10*lift)), radius)
	pt.Fill(rr, bg, radius)
	if r.h > 16 {
		pt.FillGradient(ur(r.x+2, y+2, r.w-4, min(r.h-4, 68)), ui.LinearGradient{
			Angle: 180, From: glint.Alpha(float32(0.085 + 0.055*lift)), To: glint.Alpha(0),
		}, max(0, radius-1))
	}
	if edge.A > 0 || lift > 0 {
		if lift > 0 {
			edge = edge.Alpha(float32(min(1, float64(edge.A)+0.25*lift)))
			if accent.A > 0 {
				edge = ui.RGBA(
					uint8(float32(accent.R)*float32(lift)+float32(edge.R)*(1-float32(lift))),
					uint8(float32(accent.G)*float32(lift)+float32(edge.G)*(1-float32(lift))),
					uint8(float32(accent.B)*float32(lift)+float32(edge.B)*(1-float32(lift))),
					float32(min(1, float64(edge.A)+0.32*lift)),
				)
			}
		}
		pt.Stroke(rr, edge, radius, 1.25)
	}
	if radius >= 8 && r.w > 24 {
		pt.Line(float32(r.x+float64(radius)+5), float32(y+1.5), float32(r.x+r.w-float64(radius)-5), float32(y+1.5), 1,
			ui.RGBA(255, 247, 230, float32(0.07+0.10*lift)))
	}
}

// drawHairline is the quiet divider used inside panels.
func drawHairline(pt *ui.Painter, x, y, w float64, col ui.Color) {
	pt.Line(float32(x), float32(y), float32(x+w), float32(y), 1, col)
	pt.Fill(ur(x+w/2-18, y-0.5, 36, 1), cGold.Alpha(0.36), 0)
}

func drawDiamond(pt *ui.Painter, cx, cy, r float64, col ui.Color) {
	p := &ui.Path{}
	p.MoveTo(float32(cx), float32(cy-r)).
		LineTo(float32(cx+r*0.68), float32(cy)).
		LineTo(float32(cx), float32(cy+r)).
		LineTo(float32(cx-r*0.68), float32(cy)).
		Close()
	pt.FillPath(p, col)
}

// drawKnot draws the small knotted-lamp mark used as a chapter ornament.
func drawKnot(pt *ui.Painter, cx, cy, size float64, col ui.Color) {
	r := size / 2
	pt.StrokePolyline([][2]float32{
		{float32(cx - r), float32(cy + r*0.45)},
		{float32(cx - r*0.45), float32(cy - r*0.45)},
		{float32(cx + r*0.45), float32(cy + r*0.45)},
		{float32(cx + r), float32(cy - r*0.45)},
	}, 2, col)
	pt.StrokePolyline([][2]float32{
		{float32(cx - r*0.55), float32(cy - r*0.45)},
		{float32(cx), float32(cy + r*0.15)},
		{float32(cx + r*0.55), float32(cy - r*0.45)},
	}, 2, col)
	fillCircle(pt, cx, cy+r*0.72, max(1.5, size*0.1), col)
}

// drawChapterMark draws a centered chapter title flanked by knots and rules.
func drawChapterMark(pt *ui.Painter, cx, y float32, text string, size float32, col ui.Color) {
	span := styleSpan(ui.Span{Text: text, Size: size, Weight: 700, Color: col, LetterSpacing: 3})
	w, _ := pt.MeasureText(0, span)
	label(pt, cx, y, span)
	gap := w/2 + 22
	drawKnot(pt, float64(cx-gap-18), float64(y)+float64(size)*0.62, 17, col.Alpha(0.72))
	drawKnot(pt, float64(cx+gap+18), float64(y)+float64(size)*0.62, 17, col.Alpha(0.72))
	if gap+44 < cx {
		pt.Line(cx-gap-48, y+size*0.72, cx-gap-92, y+size*0.72, 1, col.Alpha(0.22))
		pt.Line(cx+gap+48, y+size*0.72, cx+gap+92, y+size*0.72, 1, col.Alpha(0.22))
	}
}

// keycapWidth reports the full width of a keycap including its inner padding.
func keycapWidth(pt *ui.Painter, key string, size float32) float64 {
	span := styleSpan(ui.Span{Text: key, Size: size, Weight: 700, Color: uiPaper})
	w, _ := pt.MeasureText(0, span)
	return float64(w) + 18
}

func keycapHeight(pt *ui.Painter, key string, size float32) float64 {
	span := styleSpan(ui.Span{Text: key, Size: size, Weight: 700})
	_, th := pt.MeasureText(0, span)
	return math.Max(float64(size)+10, float64(th)+8)
}

// drawKeycap paints a raised keyboard key and returns its total width.
func drawKeycap(pt *ui.Painter, x, y float64, key string, size float32, accent ui.Color, alpha float32) float64 {
	a := clamp01(float64(alpha))
	if a <= 0 {
		return 0
	}
	span := styleSpan(ui.Span{Text: key, Size: size, Weight: 700, Color: uiPaper.Alpha(float32(a))})
	tw, th := pt.MeasureText(0, span)
	w := float64(tw) + 18
	h := math.Max(float64(size)+10, float64(th)+8)
	r := ur(x, y, w, h)
	pt.Fill(ur(x, y+2, w, h), ui.RGBA(2, 5, 13, float32(0.55*a)), 6)
	pt.Fill(r, ui.RGBA(27, 38, 63, float32(0.94*a)), 6)
	pt.Stroke(r, ui.RGBA(196, 208, 228, float32(0.36*a)), 6, 1)
	pt.Line(float32(x+6), float32(y+1.5), float32(x+w-6), float32(y+1.5), 1, ui.RGBA(255, 255, 255, float32(0.16*a)))
	pt.RichText(float32(x)+9, float32(y+(h-float64(th))/2-1), 0, span)
	if accent.A > 0 {
		pt.Fill(ur(x+w/2-6, y+h-1.5, 12, 1.5), accent.Alpha(float32(0.55*a)), 1)
	}
	return w
}

// drawKeycapRow lays out a row of key/action pairs and centers it on cx.
// When maxWidth is positive, pairs are moved onto another line instead of
// squeezing the text. It returns the y coordinate below the last line.
func drawKeycapRow(pt *ui.Painter, cx, y, maxWidth float64, pairs [][2]string, size float32, accent ui.Color) float64 {
	if len(pairs) == 0 {
		return y + float64(size) + 10
	}
	keyW := func(p [2]string) float64 { return keycapWidth(pt, p[0], size) }
	actW := func(p [2]string) float64 {
		w, _ := pt.MeasureText(0, styleSpan(ui.Span{Text: p[1], Size: size, Weight: 500, Color: uiPaper}))
		return float64(w)
	}
	const gapPair, gapKey = 24.0, 8.0
	rowH := float64(size) + 22
	line := 0
	for i := 0; i < len(pairs); {
		// Measure one row and find its center before painting it.
		total := 0.0
		end := i
		for ; end < len(pairs); end++ {
			w := keyW(pairs[end]) + gapKey + actW(pairs[end])
			if end > i {
				w += gapPair
			}
			if maxWidth > 0 && end > i && total+w > maxWidth {
				break
			}
			total += w
		}
		x := cx - total/2
		for j := i; j < end; j++ {
			pair := pairs[j]
			kw := drawKeycap(pt, x, y+float64(line)*rowH, pair[0], size, accent, 1)
			keyH := keycapHeight(pt, pair[0], size)
			act := styleSpan(ui.Span{Text: pair[1], Size: size, Weight: 500, Color: uiPaper.Alpha(0.90)})
			_, th := pt.MeasureText(0, act)
			pt.RichText(float32(x+kw+gapKey), float32(y+float64(line)*rowH+(keyH-float64(th))/2-1), 0, act)
			x += kw + gapKey + actW(pair) + gapPair
		}
		i = end
		line++
	}
	return y + float64(line)*rowH
}

// drawChoiceBadge paints a numbered choice tag (1, 2, 3 or a shortcut).
func drawChoiceBadge(pt *ui.Painter, x, y float64, labelText string, size float32, col ui.Color, active float64) {
	k := clamp01(active)
	w := float64(size) + 18
	h := float64(size) + 12
	r := ur(x, y, w, h)
	pt.Fill(r, col.Alpha(float32(0.10+0.16*k)), 8)
	pt.Stroke(r, col.Alpha(float32(0.45+0.45*k)), 8, 1.25)
	span := styleSpan(ui.Span{Text: labelText, Size: size, Weight: 800, Color: col.Alpha(float32(0.85 + 0.15*k))})
	_, th := pt.MeasureText(0, span)
	label(pt, float32(x+w/2), float32(y+(h-float64(th))/2)-1, span)
}

// drawStatTile paints a small metric block: a large value, a quiet caption and
// an optional hot accent edge.
func drawStatTile(pt *ui.Painter, x, y, w, h float64, value, caption string, accent ui.Color, emphasis float64) {
	r := boxRect{x: x, y: y, w: w, h: h}
	drawPanel(pt, r, 12, panelHollow, accent, 0)
	if emphasis > 0 {
		pt.FillGradient(ur(x+1, y+1, w-2, 3), ui.LinearGradient{
			Angle: 90, From: accent.Alpha(0), To: accent.Alpha(float32(0.72 * emphasis)),
		}, 2)
	}
	label(pt, float32(x+w/2), float32(y+9), ui.Span{Text: value, Size: 26, Weight: 800, Color: uiPaper, Font: fontSans})
	label(pt, float32(x+w/2), float32(y+h-26), ui.Span{Text: caption, Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans})
}

// runeAccent maps a rune to a small semantic family without assigning every
// rune a different saturated hue.
func runeTone(kind upgradeKind) ui.Color {
	switch kind {
	case upEdge, upCrit, upUltDamage, upUltSize:
		return ui.RGB(255, 190, 136)
	case upCadence, upDash, upMove, upQte:
		return ui.RGB(143, 222, 229)
	case upRange, upSlow, upEnergy:
		return ui.RGB(178, 184, 255)
	case upHealth, upArmor, upLeech:
		return ui.RGB(164, 218, 169)
	case upAfterimage, upTimeEcho, upReverseQi, upThunderCharge:
		return ui.RGB(143, 222, 229)
	case upCutWave, upBladeQuake:
		return ui.RGB(255, 206, 120)
	case upUltSpark, upEmberField:
		return ui.RGB(255, 172, 112)
	case upPierceCrit, upStarSplash:
		return ui.RGB(255, 172, 168)
	default:
		return uiLamp
	}
}

// drawRuneGlyph provides a distinct line-art emblem for every rune.
func drawRuneGlyph(pt *ui.Painter, cx, cy, size float64, kind upgradeKind, col ui.Color) {
	s := size
	line := func(x1, y1, x2, y2, w float64, c ui.Color) {
		seg(pt, float32(cx+x1*s), float32(cy+y1*s), float32(cx+x2*s), float32(cy+y2*s), float32(w), c)
	}
	arc := func(r, a0, a1 float64, w float64, c ui.Color) {
		strokeArc(pt, cx, cy, r*s, a0, a1, float32(w), c)
	}
	dot := func(x, y, r float64, c ui.Color) { fillCircle(pt, cx+x*s, cy+y*s, r*s, c) }
	cream := uiPaper.Alpha(0.94)
	switch kind {
	case upEdge:
		arc(0.30, -1.05, 1.55, 4.5, col)
		line(-0.24, 0.24, 0.26, -0.26, 4.5, cream)
		line(-0.25, 0.03, -0.05, 0.24, 4, cream)
	case upCadence:
		for i := range 3 {
			y := -0.17 + float64(i)*0.17
			line(-0.28, y, 0.15-float64(i)*0.04, y, 4, col.Alpha(float32(0.60+0.16*float64(i))))
			line(0.10, y-0.09, 0.25, y, 3.5, cream)
			line(0.10, y+0.09, 0.25, y, 3.5, cream)
		}
	case upRange:
		arc(0.12, 0, 2*math.Pi, 3.5, cream)
		arc(0.26, -0.65, 0.65, 3.5, col)
		arc(0.26, math.Pi-0.65, math.Pi+0.65, 3.5, col)
		line(0.08, 0, 0.32, 0, 3.5, cream)
		dot(0.32, 0, 0.035, cream)
	case upCrit:
		for i := range 4 {
			a := float64(i) * math.Pi / 2
			line(math.Cos(a)*0.08, math.Sin(a)*0.08, math.Cos(a)*0.31, math.Sin(a)*0.31, 4, col)
		}
		dot(0, 0, 0.07, cream)
		dot(0.20, -0.20, 0.025, col)
		dot(-0.17, 0.22, 0.025, col)
	case upEnergy:
		pt.StrokePolyline([][2]float32{
			{float32(cx), float32(cy - 0.30*s)},
			{float32(cx + 0.20*s), float32(cy + 0.02*s)},
			{float32(cx + 0.15*s), float32(cy + 0.22*s)},
			{float32(cx), float32(cy + 0.27*s)},
			{float32(cx - 0.16*s), float32(cy + 0.19*s)},
			{float32(cx - 0.20*s), float32(cy + 0.02*s)},
			{float32(cx), float32(cy - 0.30*s)},
		}, 3.5, col)
		dot(0, 0.07, 0.065, cream)
		line(-0.06, 0.08, 0.05, -0.06, 3, cream)
	case upUltDamage:
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			r := 0.30
			if i%2 == 1 {
				r = 0.22
			}
			line(math.Cos(a)*0.11, math.Sin(a)*0.11, math.Cos(a)*r, math.Sin(a)*r, 4, col)
		}
		arc(0.13, 0, 2*math.Pi, 3, cream)
		dot(0, 0, 0.07, cream)
	case upUltSize:
		arc(0.16, 0, 2*math.Pi, 3, cream)
		arc(0.29, 0, 2*math.Pi, 2.5, col.Alpha(0.75))
		for _, d := range [][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			line(d[0]*0.21, d[1]*0.21, d[0]*0.27, d[1]*0.27, 3.5, col)
		}
	case upHealth:
		dot(-0.13, -0.02, 0.14, col)
		dot(0.13, -0.02, 0.14, col)
		pt.StrokePolyline([][2]float32{
			{float32(cx + 0.26*s), float32(cy + 0.01*s)},
			{float32(cx + 0.14*s), float32(cy + 0.16*s)},
			{float32(cx), float32(cy + 0.29*s)},
			{float32(cx - 0.14*s), float32(cy + 0.16*s)},
			{float32(cx - 0.26*s), float32(cy + 0.01*s)},
		}, 4, col)
		line(-0.07, 0, 0.07, 0, 3.5, cream)
		line(0, -0.08, 0, 0.08, 3.5, cream)
	case upArmor:
		pt.StrokePolyline([][2]float32{
			{float32(cx), float32(cy - 0.27*s)},
			{float32(cx + 0.23*s), float32(cy - 0.17*s)},
			{float32(cx + 0.20*s), float32(cy + 0.09*s)},
			{float32(cx), float32(cy + 0.29*s)},
			{float32(cx - 0.20*s), float32(cy + 0.09*s)},
			{float32(cx - 0.23*s), float32(cy - 0.17*s)},
			{float32(cx), float32(cy - 0.27*s)},
		}, 4, col)
		line(0, -0.16, 0, 0.16, 3, cream)
		line(-0.10, 0, 0.10, 0, 3, cream)
	case upDash:
		for i := range 3 {
			dx := -0.23 + float64(i)*0.17
			pt.StrokePolyline([][2]float32{
				{float32(cx + (dx-0.04)*s), float32(cy - 0.19*s)},
				{float32(cx + (dx+0.11)*s), float32(cy)},
				{float32(cx + (dx-0.04)*s), float32(cy + 0.19*s)},
			}, 4, col.Alpha(float32(0.55+0.18*float64(i))))
		}
		dot(0.26, 0, 0.035, cream)
	case upMove:
		line(-0.23, 0.19, 0.12, -0.20, 4, col)
		line(0.12, -0.20, 0.06, -0.02, 3.5, cream)
		line(0.12, -0.20, -0.05, -0.14, 3.5, cream)
		line(-0.25, 0.02, -0.04, -0.08, 3, col.Alpha(0.7))
	case upSlow:
		arc(0.22, 0.6, 5.2, 4, col)
		line(0, -0.17, 0, 0.17, 3, cream)
		line(-0.14, -0.14, 0.14, -0.14, 3, cream)
		line(-0.14, 0.14, 0.14, 0.14, 3, cream)
		dot(0.20, 0, 0.065, cream)
	case upQte:
		arc(0.24, -1.15, 1.15, 4, col)
		arc(0.24, math.Pi-1.15, math.Pi+1.15, 4, col)
		dot(0, 0, 0.085, cream)
		dot(0, 0, 0.14, col.Alpha(0.30))
		line(0.18, -0.22, 0.27, -0.30, 2.5, cream)
	case upLeech:
		pt.StrokePolyline([][2]float32{
			{float32(cx), float32(cy - 0.30*s)},
			{float32(cx + 0.17*s), float32(cy - 0.02*s)},
			{float32(cx + 0.18*s), float32(cy + 0.14*s)},
			{float32(cx), float32(cy + 0.27*s)},
			{float32(cx - 0.18*s), float32(cy + 0.14*s)},
			{float32(cx - 0.17*s), float32(cy - 0.02*s)},
			{float32(cx), float32(cy - 0.30*s)},
		}, 4, col)
		line(-0.06, 0.05, 0.06, 0.05, 3.5, cream)
		line(0, -0.01, 0, 0.11, 3.5, cream)

	// Batch 3A mechanic rune emblems (all distinct line-art silhouettes).
	case upAfterimage:
		arc(0.26, 0.4, 5.8, 3.2, col.Alpha(0.65))
		pt.StrokePolyline([][2]float32{
			{float32(cx), float32(cy - 0.26*s)}, {float32(cx + 0.16*s), float32(cy)},
			{float32(cx), float32(cy + 0.26*s)}, {float32(cx - 0.16*s), float32(cy)}, {float32(cx), float32(cy - 0.26*s)},
		}, 3.5, col)
		dot(0, 0, 0.07, cream)
		dot(0.24, 0.24, 0.045, cream)
	case upTimeEcho:
		arc(0.27, 0, 2*math.Pi, 3, col)
		arc(0.15, 0, 2*math.Pi, 3, cream)
		line(-0.10, -0.08, -0.03, 0, 3, col)
		line(0.10, -0.08, 0.03, 0, 3, col)
		line(-0.10, 0.08, -0.03, 0, 3, col)
		line(0.10, 0.08, 0.03, 0, 3, col)
	case upReverseQi:
		arc(0.26, -2.6, 0.6, 4, col)
		arc(0.16, 0.4, 3.6, 3.5, cream)
		line(0.20, -0.17, 0.29, -0.05, 3.5, cream)
		line(0.12, -0.20, 0.29, -0.05, 3.5, cream)
		dot(0, 0, 0.055, col)
	case upCutWave:
		line(-0.26, 0.22, 0.24, -0.24, 4.5, col)
		line(-0.26, 0.04, 0.12, -0.26, 3, cream)
		line(-0.04, 0.26, 0.28, -0.04, 3, cream)
	case upBladeQuake:
		arc(0.11, 0, 2*math.Pi, 3.5, cream)
		arc(0.21, -2.7, -0.4, 3.2, col)
		arc(0.21, 0.4, 2.7, 3.2, col)
		arc(0.30, -2.4, -0.7, 2.8, col.Alpha(0.7))
		arc(0.30, 0.7, 2.4, 2.8, col.Alpha(0.7))
	case upUltSpark:
		arc(0.27, -0.4, 4.2, 4, col)
		line(0.23, -0.16, 0.28, -0.28, 3.5, col)
		line(0.20, -0.24, 0.28, -0.28, 3.5, col)
		dot(0, 0, 0.10, cream)
	case upEmberField:
		arc(0.29, 0, 2*math.Pi, 2.8, col.Alpha(0.65))
		arc(0.17, 0, 2*math.Pi, 3.5, col)
		dot(0, 0.02, 0.08, cream)
		line(-0.05, -0.12, 0, -0.22, 3, cream)
	case upPierceCrit:
		line(0, -0.30, 0, 0.30, 3.5, col)
		line(-0.20, -0.10, 0.20, -0.10, 3.5, cream)
		pt.StrokePolyline([][2]float32{
			{float32(cx - 0.26*s), float32(cy + 0.18*s)}, {float32(cx - 0.20*s), float32(cy + 0.28*s)}, {float32(cx - 0.12*s), float32(cy + 0.18*s)},
		}, 3, col)
		pt.StrokePolyline([][2]float32{
			{float32(cx + 0.12*s), float32(cy + 0.18*s)}, {float32(cx + 0.20*s), float32(cy + 0.28*s)}, {float32(cx + 0.26*s), float32(cy + 0.18*s)},
		}, 3, col)
	case upStarSplash:
		dot(0, 0, 0.085, cream)
		for i := range 6 {
			a := float64(i) * math.Pi / 3
			dot(math.Cos(a)*0.25, math.Sin(a)*0.25, 0.045, col)
			line(math.Cos(a)*0.12, math.Sin(a)*0.12, math.Cos(a)*0.19, math.Sin(a)*0.19, 2.5, col)
		}
	case upThunderCharge:
		pt.StrokePolyline([][2]float32{
			{float32(cx + 0.08*s), float32(cy - 0.30*s)}, {float32(cx - 0.14*s), float32(cy + 0.02*s)},
			{float32(cx + 0.02*s), float32(cy + 0.02*s)}, {float32(cx - 0.08*s), float32(cy + 0.30*s)},
			{float32(cx + 0.16*s), float32(cy - 0.04*s)}, {float32(cx), float32(cy - 0.04*s)},
		}, 4, col)
	default:
		arc(0.26, 0, 2*math.Pi, 3.5, col)
		dot(0, 0, 0.07, cream)
	}
}

func easeOutCubic(t float64) float64 {
	t = clamp01(t)
	u := 1 - t
	return 1 - u*u*u
}

// textLeft paints a left-aligned run of text, optionally with the shared soft
// drop shadow used for large titles over illustrated backgrounds.
func textLeft(pt *ui.Painter, x, y float64, s ui.Span, shadow bool) {
	s = styleSpan(s)
	if shadow {
		s.Shadow = ui.NewTextShadow(0, 3, 6, ui.RGBA(2, 5, 14, 0.80))
	}
	pt.RichText(float32(x), float32(y), 0, s)
}

// textRight paints text aligned to a right edge.
func textRight(pt *ui.Painter, right, y float64, s ui.Span) {
	s = styleSpan(s)
	w, _ := pt.MeasureText(0, s)
	pt.RichText(float32(right-float64(w)), float32(y), 0, s)
}

// slideY runs draw shifted vertically; it is used for non-blocking screen
// entrances and naturally becomes a no-op under reduced motion.
func slideY(pt *ui.Painter, dy float64, draw func()) {
	if math.Abs(dy) < 0.01 {
		draw()
		return
	}
	pt.Transform(ui.Translation(0, float32(dy)), 0, 0, draw)
}

// wrapCJK wraps mixed Chinese/Latin copy by measured width. It prefers to
// break at spaces and keeps common closing punctuation attached to its line.
// Uses one rune buffer per call and binary search with local monotonic guard so
// we do O(n log n) string conversions instead of O(n^2) prefix allocations, while
// preserving the exact break decisions of the linear reference. Repeated UI
// copy is served from the bounded shared text-layout cache.
func wrapCJK(pt *ui.Painter, text string, size float32, weight int, maxWidth float64) []string {
	key := makeTextLayoutKey(text, size, weight, maxWidth)
	if lines, ok := cachedWrapCJK(key); ok {
		return lines
	}
	lines := wrapCJKUncached(pt, text, size, weight, maxWidth)
	cacheWrapCJK(key, lines)
	return lines
}

func wrapCJKUncached(pt *ui.Painter, text string, size float32, weight int, maxWidth float64) []string {
	span := styleSpan(ui.Span{Text: text, Size: size, Weight: weight, Color: uiPaper, Font: fontSans})
	measure := func(s string) float64 {
		span.Text = s
		w, _ := pt.MeasureText(0, span)
		return float64(w)
	}
	if measure(text) <= maxWidth {
		return []string{text}
	}
	runes := []rune(text)
	out := make([]string, 0, 4)
	nAll := len(runes)
	lineStart := 0
	for lineStart < nAll {
		// Extract next newline-delimited paragraph bounds without allocating slices.
		lineEnd := lineStart
		for lineEnd < nAll && runes[lineEnd] != '\n' {
			lineEnd++
		}
		p := runes[lineStart:lineEnd]
		start := 0
		for start < len(p) {
			for start < len(p) && p[start] == ' ' {
				start++
			}
			if start >= len(p) {
				break
			}
			// Find the maximal fitting prefix via binary search, then walk
			// forward locally to guard against minor non-monotonic widths.
			lo, hi := start+1, len(p)+1 // [lo, hi) candidates whose prefix might fit
			for lo < hi {
				mid := (lo + hi) / 2
				if measure(string(p[start:mid])) <= maxWidth {
					lo = mid + 1
				} else {
					hi = mid
				}
			}
			end := lo // first non-fitting candidate (or len+1 if all fit)
			if end > len(p)+1 {
				end = len(p) + 1
			}
			// Walk forward from end while one-rune extension fits (local check).
			for end <= len(p) && measure(string(p[start:end])) <= maxWidth {
				end++
			}
			// Also check a couple positions below end in case of tiny dip.
			for end > start+1 && measure(string(p[start:end-1])) > maxWidth {
				end--
			}
			cut := end - 1
			if cut <= start {
				cut = start + 1
			}
			// If the break landed inside a Latin word or number, step back to
			// the previous space when one exists on this line.
			if cut < len(p) && p[cut-1] > ' ' && p[cut] > ' ' &&
				p[cut-1] < 0x2e80 && p[cut] < 0x2e80 {
				for k := cut - 1; k > start; k-- {
					if p[k] == ' ' {
						cut = k
						break
					}
				}
			}
			// Do not strand closing punctuation at the start of the next line.
			for cut < len(p) && strings.ContainsRune("，。；：、！？）》」』%", p[cut]) {
				cut++
			}
			if cut > len(p) {
				cut = len(p)
			}
			trimmed := strings.TrimSpace(string(p[start:cut]))
			if trimmed != "" {
				out = append(out, trimmed)
			}
			start = cut
		}
		lineStart = lineEnd + 1
	}
	if len(out) == 0 {
		return []string{""}
	}
	return out
}

// fitText trims supplementary copy to one line with an ellipsis using binary
// search instead of removing one rune and re-measuring on every step. Repeated
// UI copy is served from the bounded shared text-layout cache.
func fitText(pt *ui.Painter, text string, size float32, weight int, maxWidth float64) string {
	key := makeTextLayoutKey(text, size, weight, maxWidth)
	if shown, ok := cachedFitText(key); ok {
		return shown
	}
	shown := fitTextUncached(pt, text, size, weight, maxWidth)
	cacheFitText(key, shown)
	return shown
}

func fitTextUncached(pt *ui.Painter, text string, size float32, weight int, maxWidth float64) string {
	span := styleSpan(ui.Span{Text: text, Size: size, Weight: weight, Color: uiPaper, Font: fontSans})
	span.Text = text
	w, _ := pt.MeasureText(0, span)
	if float64(w) <= maxWidth {
		return text
	}
	runes := []rune(text)
	if strings.ContainsRune(text, '\n') {
		// MeasureText measures only the first line of newline-containing text,
		// so prefix fitting is not monotonic across '\n'. Fall back to the exact
		// linear suffix-trim loop for this non-production edge input.
		for len(runes) > 1 {
			runes = runes[:len(runes)-1]
			span.Text = string(runes) + "…"
			w, _ = pt.MeasureText(0, span)
			if float64(w) <= maxWidth {
				return span.Text
			}
		}
		return "…"
	}
	fits := func(n int) bool {
		span.Text = string(runes[:n]) + "…"
		w, _ := pt.MeasureText(0, span)
		return float64(w) <= maxWidth
	}
	lo, hi := 1, len(runes) // search largest n in [1, len-1] fitting
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if fits(mid) {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	n := min(lo, len(runes)-1)
	for n > 1 && !fits(n) {
		n--
	}
	for n < len(runes)-1 && fits(n+1) {
		n++
	}
	if n >= 1 && fits(n) {
		return string(runes[:n]) + "…"
	}
	return "…"
}
