package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// mixColor linearly interpolates straight-alpha sRGB colors.
func mixColor(a, b ui.Color, k float64) ui.Color {
	k = clamp01(k)
	l := func(x, y uint8) uint8 {
		return uint8(math.Round(float64(x) + (float64(y)-float64(x))*k))
	}
	aAlpha := float32(a.A) / 255
	bAlpha := float32(b.A) / 255
	return ui.RGBA(l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), aAlpha+(bAlpha-aAlpha)*float32(k))
}

// buttonOffsetY is the single vertical motion shared by a button's shell and
// every inner label, icon and key badge so they never detach on hover/press.
func buttonOffsetY(hover, pressed float64, disabled bool) float64 {
	if disabled {
		return 0
	}
	return -1.5*clamp01(hover) + 2.0*clamp01(pressed)
}

func effHoverFocus(hover, focus float64) float64 {
	return clamp01(max(hover, focus*0.85))
}

func drawFocusRingRect(pt *ui.Painter, r boxRect, radius float32, focus float64) {
	if focus <= 0.01 {
		return
	}
	pt.Stroke(ur(r.x-3, r.y-3, r.w+6, r.h+6), uiLampHot.Alpha(float32(0.92*clamp01(focus))), min(radius, 7)+3, 2)
}

// labelMid paints text horizontally centered on cx and line-box centered on cy.
func labelMid(pt *ui.Painter, cx, cy float64, s ui.Span) {
	s = styleSpan(s)
	w, h := pt.MeasureText(0, s)
	pt.RichText(float32(cx-float64(w)/2), float32(cy-float64(h)/2), 0, s)
}

// textLeftMid paints left-aligned text vertically centered on cy.
func textLeftMid(pt *ui.Painter, x, cy float64, s ui.Span, shadow bool) {
	s = styleSpan(s)
	if shadow {
		s.Shadow = ui.NewTextShadow(0, 2, 4, ui.RGBA(2, 5, 14, 0.80))
	}
	_, th := pt.MeasureText(0, s)
	pt.RichText(float32(x), float32(cy-float64(th)/2), 0, s)
}

// textRightMid paints right-aligned text vertically centered on cy.
func textRightMid(pt *ui.Painter, right, cy float64, s ui.Span) {
	s = styleSpan(s)
	w, th := pt.MeasureText(0, s)
	pt.RichText(float32(right-float64(w)), float32(cy-float64(th)/2), 0, s)
}

// drawBitmapAlpha draws a bitmap stretched into dst with multiplied alpha.
func drawBitmapAlpha(pt *ui.Painter, bm *ui.Bitmap, dst boxRect, alpha float32) {
	if bm == nil || alpha <= 0 {
		return
	}
	pt.ImageRegion(bm, ui.Rect{}, ur(dst.x, dst.y, dst.w, dst.h), ui.ImageOptions{
		Tint: ui.RGBA(255, 255, 255, float32(clamp01(float64(alpha)))),
	})
}

// keyBadgeWidth measures the dark shortcut capsule used on buttons.
func keyBadgeWidth(pt *ui.Painter, keyBadge string) float64 {
	if keyBadge == "" {
		return 0
	}
	s := ui.Span{Text: keyBadge, Size: 13, Weight: 700, Font: fontSans}
	w, _ := pt.MeasureText(0, s)
	return math.Max(36, math.Ceil(float64(w))+20)
}

func drawKeyBadge(pt *ui.Painter, right, cy float64, keyBadge string, lightStyle bool) {
	w := keyBadgeWidth(pt, keyBadge)
	if w <= 0 {
		return
	}
	h := 26.0
	x := right - w
	y := cy - h/2
	bg := uiInkDeep.Alpha(.65)
	border := uiLampHot.Alpha(0.42)
	if !lightStyle {
		bg = uiInkDeep.Alpha(.85)
		border = uiInkLine.Alpha(0.45)
	}
	pt.Fill(ur(x, y, w, h), bg, 7)
	pt.Stroke(ur(x, y, w, h), border, 7, 1)
	labelMid(pt, x+w/2, cy, ui.Span{Text: keyBadge, Size: 13, Weight: 700, Color: uiPaper, Font: fontSans})
}

// Measure the actual label including tracking, keeping shortcut badges clear.
func drawButtonText(pt *ui.Painter, x, cy float64, text string, width float64, size float32, weight int, ink ui.Color) {
	span := ui.Span{Text: text, Size: size, Weight: weight, Color: ink, Font: fontSans, LetterSpacing: 1}
	for {
		w, _ := pt.MeasureText(0, styleSpan(span))
		if float64(w) <= width {
			break
		}
		if span.Size <= 13 {
			span.LetterSpacing = 0
			span.Text = fitText(pt, text, span.Size, weight, width)
			break
		}
		span.Size--
	}
	textLeftMid(pt, x, cy, span, false)
}

// drawPrimaryButton paints the garnet and gold primary action. Hit testing uses the
// static rect r; hover and press only apply a small shared offset via slideY.
func drawPrimaryButton(pt *ui.Painter, r boxRect, text, keyBadge string, hover, pressed, focus float64, disabled bool, crest *ui.Bitmap, t float64, reduced bool) {
	hover = clamp01(hover)
	pressed = clamp01(pressed)
	focus = clamp01(focus)
	eh := effHoverFocus(hover, focus)
	dy := buttonOffsetY(hover, pressed, disabled)
	radius := float32(5)
	cy := r.y + r.h/2

	slideY(pt, dy, func() {
		drawFocusRingRect(pt, r, radius, focus)
		aMul := 1.0
		if disabled {
			aMul = 0.52
		}

		// Drop shadow and restrained warm halo.
		pt.Fill(ur(r.x+3, r.y+7, r.w, r.h), uiInkDeep.Alpha(float32((0.42+0.12*eh)*aMul)), radius)
		if !disabled {
			breathe := 0.0
			if !reduced {
				breathe = 0.5 + 0.5*math.Sin(t*2.2)
			}
			glow(pt, r.x+r.w*0.25, cy, 98+22*eh, uiRuby, float32(0.09+0.15*eh+0.025*breathe))
		}

		from := mixColor(ui.RGB(137, 40, 64), ui.RGB(187, 54, 76), eh)
		to := mixColor(ui.RGB(75, 14, 37), ui.RGB(118, 22, 50), eh)
		if disabled {
			from, to = ui.RGB(66, 53, 62), ui.RGB(44, 35, 49)
		}
		body := ur(r.x, r.y, r.w, r.h)
		pt.FillGradient(body, ui.LinearGradient{Angle: 180, From: from, To: to}, radius)
		pt.Stroke(body, uiLampHot.Alpha(float32((.82+.18*eh)*aMul)), radius, 1.4)
		pt.Stroke(ur(r.x+4, r.y+4, r.w-8, r.h-8), uiLamp.Alpha(float32((.36+.24*eh)*aMul)), 2, 1)
		drawInlays(pt, r, uiLampHot.Alpha(float32(.82*aMul)))

		// Leading crest icon or diamond fallback.
		textLeftX := r.x + 20
		if crest != nil && !disabled {
			fillCircle(pt, r.x+25, cy, 15.5, ui.RGBA(26, 21, 28, 0.92))
			strokeCircle(pt, r.x+25, cy, 15.5, 1, ui.RGBA(255, 226, 164, 0.42))
			drawBitmapAlpha(pt, crest, boxRect{x: r.x + 13, y: cy - 12, w: 24, h: 24}, 1)
			textLeftX = r.x + 48
		} else if !disabled {
			drawDiamond(pt, r.x+27+eh*2, cy, 7, uiInkDeep.Alpha(.85))
			drawDiamond(pt, r.x+27+eh*2, cy, 3, ui.RGB(255, 226, 164))
			textLeftX = r.x + 44
		} else {
			drawDiamond(pt, r.x+24, cy, 5, ui.RGBA(50, 44, 48, 0.6))
			textLeftX = r.x + 38
		}

		badgeRight := r.x + r.w - 13
		kw := keyBadgeWidth(pt, keyBadge)
		textMaxW := (badgeRight - kw) - textLeftX
		if kw > 0 {
			textMaxW -= 12
		} else {
			textMaxW -= 2
		}
		ink := uiPaper.Alpha(float32(aMul))
		size := float32(23)
		if r.h < 56 {
			size = 19
		}
		drawButtonText(pt, textLeftX, cy, text, textMaxW, size, 800, ink)

		if kw > 0 {
			drawKeyBadge(pt, badgeRight, cy, keyBadge, true)
		}
	})
}

// drawSecondaryButton paints the ink-glass companion action (return to title).
func drawSecondaryButton(pt *ui.Painter, r boxRect, text, keyBadge string, hover, pressed, focus float64, accent ui.Color) {
	hover = clamp01(hover)
	pressed = clamp01(pressed)
	focus = clamp01(focus)
	eh := effHoverFocus(hover, focus)
	dy := buttonOffsetY(hover, pressed, false)
	radius := float32(5)
	cy := r.y + r.h/2

	slideY(pt, dy, func() {
		drawFocusRingRect(pt, r, radius, focus)
		bg := mixColor(ui.RGBA(36, 30, 42, .96), ui.RGBA(66, 42, 57, .98), eh)
		body := ur(r.x, r.y, r.w, r.h)
		pt.Fill(ur(r.x+2, r.y+5, r.w, r.h), ui.RGBA(2, 5, 14, 0.38), radius)
		pt.Fill(body, bg, radius)
		pt.Stroke(body, mixColor(uiSilver.Alpha(.48), accent.Alpha(1), eh), radius, float32(1.2+0.4*eh))
		pt.Fill(ur(r.x+1, cy-14, 3, 28), accent.Alpha(float32(0.55+0.40*eh)), 2)

		drawStar(pt, r.x+25, cy, 9+eh*2, accent.Alpha(.95))

		badgeRight := r.x + r.w - 14
		kw := keyBadgeWidth(pt, keyBadge)
		textLeftX := r.x + 42
		textMaxW := math.Max(40, (badgeRight-kw-12)-textLeftX)
		col := mixColor(uiPaperDim, uiPaper, max(eh, 0.35))
		drawButtonText(pt, textLeftX, cy, text, textMaxW, min(20, float32(r.h)*.45), 700, col)
		if kw > 0 {
			drawKeyBadge(pt, badgeRight, cy, keyBadge, false)
		}
	})
}

// drawSwitchTrack paints a compact toggle switch track and knob centered on cy.
func drawSwitchTrack(pt *ui.Painter, x, cy, w, h float64, on bool, accent ui.Color) {
	r := ur(x, cy-h/2, w, h)
	if on {
		pt.Fill(r, accent.Alpha(0.85), float32(h/2))
		pt.Stroke(r, accent.Alpha(0.95), float32(h/2), 1.2)
	} else {
		pt.Fill(r, uiInkDeep.Alpha(.92), float32(h/2))
		pt.Stroke(r, uiSilver.Alpha(.46), float32(h/2), 1.2)
	}
	kr := h/2 - 3.5
	kx := x + h/2
	if on {
		kx = x + w - h/2
	}
	if on {
		fillCircle(pt, kx, cy, kr, uiPaper)
	} else {
		fillCircle(pt, kx, cy, kr, uiPaperFade)
	}
}

// drawTogglePill is the clickable F shortcut pill on title and setup screens.
func drawTogglePill(pt *ui.Painter, r boxRect, labelText string, on bool, hover, pressed, focus float64) {
	eh := effHoverFocus(hover, focus)
	dy := buttonOffsetY(hover, pressed, false)
	radius := float32(5)
	cy := r.y + r.h/2

	slideY(pt, dy, func() {
		drawFocusRingRect(pt, r, radius, focus)
		bg := mixColor(ui.RGBA(31, 26, 39, .94), ui.RGBA(62, 36, 51, .96), eh)
		body := ur(r.x, r.y, r.w, r.h)
		pt.Fill(body, bg, radius)
		border := uiSilver.Alpha(.4)
		if on {
			border = uiSpirit.Alpha(float32(0.45 + 0.35*eh))
		} else if eh > 0 {
			border = uiLamp.Alpha(float32(0.30 + 0.40*eh))
		}
		pt.Stroke(body, border, radius, 1.2)

		// F keycap aligned vertically with pill center.
		kw := drawKeycap(pt, r.x+10, cy-keycapHeight(pt, "F", 12)/2, "F", 12, uiLamp, 1)
		lx := r.x + 10 + kw + 10
		textLeftMid(pt, lx, cy, ui.Span{Text: labelText, Size: 14, Weight: 600, Color: uiPaper, Font: fontSans}, false)

		// Right switch + state text.
		tw, th := 32.0, 18.0
		tx := r.x + r.w - 10 - tw
		st := "关"
		stCol := uiPaperFade
		if on {
			st = "开"
			stCol = uiSpirit
		}
		textRightMid(pt, tx-8, cy, ui.Span{Text: st, Size: 13, Weight: 700, Color: stCol, Font: fontSans})
		drawSwitchTrack(pt, tx, cy, tw, th, on, uiSpirit)
	})
}

// drawSwitchRowRight paints pause settings status text plus a switch track.
func drawSwitchRowRight(pt *ui.Painter, row boxRect, on bool, onText, offText string) {
	cy := row.y + row.h/2
	tw, th := 36.0, 20.0
	tx := row.x + row.w - 20 - tw
	st := offText
	col := uiPaperDim
	if on {
		st = onText
		col = uiSpirit
	}
	textRightMid(pt, tx-12, cy, ui.Span{Text: st, Size: 14, Weight: 600, Color: col, Font: fontSans})
	drawSwitchTrack(pt, tx, cy, tw, th, on, uiSpirit)
}

// drawTagChip paints a small rounded label tag.
func drawTagChip(pt *ui.Painter, x, y, w, h float64, text string, size float32, col ui.Color) {
	r := ur(x, y, w, h)
	radius := float32(math.Min(7, h/2))
	pt.Fill(r, col.Alpha(0.14), radius)
	pt.Stroke(r, col.Alpha(0.38), radius, 1)
	labelMid(pt, x+w/2, y+h/2, ui.Span{Text: text, Size: size, Weight: 700, Color: col, Font: fontSans})
}

type runeChipItem struct {
	kind upgradeKind
	text string
}

func leveledChipItems(levels [upgradeCount]int) []runeChipItem {
	items := make([]runeChipItem, 0, upgradeCount)
	for k := upgradeKind(0); k < upgradeKind(upgradeCount); k++ {
		lv := levels[k]
		if lv > 0 {
			items = append(items, runeChipItem{kind: k, text: fmt.Sprintf("%s ×%d", upgradeDefs[k].name, lv)})
		}
	}
	return items
}

func startingChipItems(skills []upgradeKind) []runeChipItem {
	items := make([]runeChipItem, 0, len(skills))
	for _, k := range skills {
		if k >= 0 && k < upgradeCount {
			items = append(items, runeChipItem{kind: k, text: upgradeDefs[k].name})
		}
	}
	return items
}

// chipFlowMetrics carries every horizontal and vertical dimension of a rune
// chip block so measurement and drawing always share one source of truth.
type chipFlowMetrics struct {
	size                              float32
	chipH, chipW, gapX, gapY          float64
	iconW, leftPad, rightPad, iconGap float64
	cols, rows                        int
}

func defaultChipFlowMetrics(size float32, chipH, gapY float64) chipFlowMetrics {
	return chipFlowMetrics{
		size: size, chipH: chipH, gapY: gapY, gapX: 10,
		iconW: 20, leftPad: 10, rightPad: 12, iconGap: 6,
	}
}

func measureChipFlowGrid(pt *ui.Painter, items []runeChipItem, m *chipFlowMetrics, maxW float64) {
	if len(items) == 0 {
		m.cols, m.rows, m.chipW = 0, 0, 0
		return
	}
	maxText := 20.0
	for _, it := range items {
		w, _ := pt.MeasureText(0, ui.Span{Text: it.text, Size: m.size, Weight: 600, Font: fontSans})
		if float64(w) > maxText {
			maxText = float64(w)
		}
	}
	m.chipW = math.Ceil(m.leftPad + m.iconW + m.iconGap + maxText + m.rightPad)
	m.chipW = math.Min(m.chipW, maxW)
	m.cols = int(math.Floor((maxW + m.gapX) / (m.chipW + m.gapX)))
	if m.cols < 1 {
		m.cols = 1
	}
	m.rows = (len(items) + m.cols - 1) / m.cols
}

func chipFlowBlockH(m chipFlowMetrics) float64 {
	if m.rows <= 0 {
		return 0
	}
	return float64(m.rows)*m.chipH + float64(m.rows-1)*m.gapY
}

// fitChipFlowMetrics picks default chip metrics when the natural block fits
// inside bandH, and otherwise steps down through compact tiers until the whole
// block fits inside bandH (up to 24 runes in the settlement bands).
func fitChipFlowMetrics(pt *ui.Painter, items []runeChipItem, size float32, chipH, gapY, maxW, bandH float64) chipFlowMetrics {
	m := defaultChipFlowMetrics(size, chipH, gapY)
	measureChipFlowGrid(pt, items, &m, maxW)
	if len(items) == 0 || bandH >= math.MaxFloat64/2 || chipFlowBlockH(m) <= bandH {
		return m
	}
	compactTiers := [...]chipFlowMetrics{
		{size: 12.5, chipH: 24, gapY: 5, gapX: 8, iconW: 17, leftPad: 8, rightPad: 9, iconGap: 5},
		{size: 11.5, chipH: 20, gapY: 4, gapX: 6, iconW: 14, leftPad: 6, rightPad: 6, iconGap: 4},
		{size: 10.5, chipH: 18, gapY: 3, gapX: 5, iconW: 12, leftPad: 5, rightPad: 5, iconGap: 3},
	}
	for _, t := range compactTiers {
		measureChipFlowGrid(pt, items, &t, maxW)
		if chipFlowBlockH(t) <= bandH {
			return t
		}
	}
	return m
}

// runeChipGrid reports chip width, columns and rows for items within maxW using
// the natural (uncompressed) chip metrics for the given font size.
func runeChipGrid(pt *ui.Painter, items []runeChipItem, size float32, maxW float64) (chipW float64, cols, rows int) {
	m := defaultChipFlowMetrics(size, 28, 6)
	measureChipFlowGrid(pt, items, &m, maxW)
	return m.chipW, m.cols, m.rows
}

func drawRuneChipFlowWithMetrics(pt *ui.Painter, cx, y float64, items []runeChipItem, m chipFlowMetrics) float64 {
	for r := 0; r < m.rows; r++ {
		start := r * m.cols
		end := min(start+m.cols, len(items))
		n := end - start
		rowW := float64(n)*m.chipW + float64(n-1)*m.gapX
		x := cx - rowW/2
		ry := y + float64(r)*(m.chipH+m.gapY)
		radius := float32(math.Min(8, m.chipH*0.3))
		for i := start; i < end; i++ {
			it := items[i]
			acc := runeTone(it.kind)
			card := boxRect{x: x, y: ry, w: m.chipW, h: m.chipH}
			rr := ur(card.x, card.y, card.w, card.h)
			pt.Fill(rr, uiInkDeep.Alpha(.90), radius)
			pt.Stroke(rr, acc.Alpha(0.32), radius, 1)

			icx := card.x + m.leftPad + m.iconW/2
			icy := card.y + card.h/2
			fillCircle(pt, icx, icy, m.iconW/2, acc.Alpha(0.10))
			drawRuneGlyph(pt, icx, icy, m.chipH*0.78, it.kind, acc)

			textLeftMid(pt, card.x+m.leftPad+m.iconW+m.iconGap, icy, ui.Span{
				Text: it.text, Size: m.size, Weight: 600, Color: uiPaper, Font: fontSans,
			}, false)
			x += m.chipW + m.gapX
		}
	}
	return y + chipFlowBlockH(m)
}

// drawRuneChipFlow lays out all items in centered wrapping rows without
// truncating any rune, and returns the bottom edge y of the last row.
func drawRuneChipFlow(pt *ui.Painter, cx, y, maxW float64, items []runeChipItem, size float32, chipH, gapY float64, emptyHint string) float64 {
	if len(items) == 0 {
		if emptyHint != "" {
			labelMid(pt, cx, y+10, ui.Span{Text: emptyHint, Size: size, Weight: 500, Color: uiPaperFade, Font: fontSans})
		}
		return y + 20
	}
	m := fitChipFlowMetrics(pt, items, size, chipH, gapY, maxW, math.MaxFloat64)
	return drawRuneChipFlowWithMetrics(pt, cx, y, items, m)
}

// drawRuneChipFlowInBand vertically centers the chip block inside [topY, bottomY]
// and compacts metrics when needed so the block never overflows past bottomY.
func drawRuneChipFlowInBand(pt *ui.Painter, cx, topY, bottomY, maxW float64, items []runeChipItem, size float32, chipH, gapY float64, emptyHint string) float64 {
	if len(items) == 0 {
		return drawRuneChipFlow(pt, cx, topY+math.Max(0, (bottomY-topY-20)/2), maxW, items, size, chipH, gapY, emptyHint)
	}
	m := fitChipFlowMetrics(pt, items, size, chipH, gapY, maxW, math.Max(0, bottomY-topY))
	blockH := chipFlowBlockH(m)
	startY := topY + math.Max(0, (bottomY-topY-blockH)/2)
	return drawRuneChipFlowWithMetrics(pt, cx, startY, items, m)
}

// runeCardNote returns only supplementary mechanics not already stated by
// short or upgradePreview, keeping upgrade cards free of triple repetition.
func runeCardNote(kind upgradeKind) string {
	switch kind {
	case upCrit:
		return "暴击伤害为 1.5 倍"
	case upHealth:
		return "选取后立刻回复 25 生命"
	case upEnergy:
		return "命中、击杀均可充能"
	case upRange:
		return "射程、弧长与弹体同步"
	case upQte:
		return "闪步无敌时间同步增加"
	case upAfterimage:
		return "1.2 秒后爆破 · 不返能"
	case upTimeEcho:
		return "刷新不削弱已有迟滞"
	case upReverseQi:
		return "回能受灯能上限约束"
	case upCutWave:
		return "仅近战斩弹触发 · 每次一道"
	case upBladeQuake:
		return "震波不暴击、不返能"
	case upUltSpark:
		return "同一敌人每次施放仅回一次"
	case upEmberField:
		return "持续 4 秒 · 最多同存 3 个"
	case upPierceCrit:
		return "护灯免伤阶段仍不可伤"
	case upStarSplash:
		return "星火不会二次触发溅星"
	case upThunderCharge:
		return "每次挥斩或发射消耗全部蓄锐"
	default:
		return ""
	}
}
