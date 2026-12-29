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
	pt.Stroke(ur(r.x-3, r.y-3, r.w+6, r.h+6), uiSpirit.Alpha(float32(0.85*clamp01(focus))), radius+3, 2)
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
	bg := ui.RGBA(30, 27, 34, 0.92)
	border := uiLampHot.Alpha(0.42)
	if !lightStyle {
		bg = ui.RGBA(8, 13, 28, 0.85)
		border = uiInkLine.Alpha(0.45)
	}
	pt.Fill(ur(x, y, w, h), bg, 7)
	pt.Stroke(ur(x, y, w, h), border, 7, 1)
	labelMid(pt, x+w/2, cy, ui.Span{Text: keyBadge, Size: 13, Weight: 700, Color: uiPaper, Font: fontSans})
}

// drawPrimaryButton paints the warm lamplight primary CTA. Hit testing uses the
// static rect r; hover and press only apply a small shared offset via slideY.
func drawPrimaryButton(pt *ui.Painter, r boxRect, text, keyBadge string, hover, pressed, focus float64, disabled bool, crest *ui.Bitmap, t float64, reduced bool) {
	hover = clamp01(hover)
	pressed = clamp01(pressed)
	focus = clamp01(focus)
	eh := effHoverFocus(hover, focus)
	dy := buttonOffsetY(hover, pressed, disabled)
	radius := float32(math.Min(14, r.h*0.28))
	cy := r.y + r.h/2

	slideY(pt, dy, func() {
		drawFocusRingRect(pt, r, radius, focus)
		aMul := 1.0
		if disabled {
			aMul = 0.52
		}

		// Drop shadow and restrained warm halo.
		pt.Fill(ur(r.x+3, r.y+7, r.w, r.h), ui.RGBA(1, 4, 12, float32((0.42+0.12*eh)*aMul)), radius)
		if !disabled {
			breathe := 0.0
			if !reduced {
				breathe = 0.5 + 0.5*math.Sin(t*2.2)
			}
			glow(pt, r.x+r.w*0.25, cy, 98+22*eh, uiLamp, float32(0.07+0.07*eh+0.02*breathe))
		}

		from := mixColor(ui.RGB(210, 154, 88), ui.RGB(238, 186, 114), eh)
		to := mixColor(ui.RGB(246, 210, 144), ui.RGB(255, 239, 188), eh)
		if disabled {
			from = ui.RGB(150, 132, 106)
			to = ui.RGB(172, 152, 120)
		}
		body := ur(r.x, r.y, r.w, r.h)
		pt.Fill(body, to, radius)
		pt.FillGradient(body, ui.LinearGradient{Angle: 90, From: from, To: to}, radius)
		pt.FillGradient(ur(r.x+2, r.y+2, r.w-4, math.Min(28, r.h*0.45)), ui.LinearGradient{
			Angle: 180, From: ui.RGBA(255, 255, 255, float32((0.22+0.10*eh)*aMul)), To: ui.RGBA(255, 255, 255, 0),
		}, radius-1)
		pt.Stroke(body, uiLampHot.Alpha(float32((0.62+0.30*eh)*aMul)), radius, float32(1.4+0.6*eh))

		// Leading crest icon or diamond fallback.
		textLeftX := r.x + 20
		if crest != nil && !disabled {
			fillCircle(pt, r.x+25, cy, 15.5, ui.RGBA(26, 21, 28, 0.92))
			strokeCircle(pt, r.x+25, cy, 15.5, 1, ui.RGBA(255, 226, 164, 0.42))
			drawBitmapAlpha(pt, crest, boxRect{x: r.x + 13, y: cy - 12, w: 24, h: 24}, 1)
			textLeftX = r.x + 48
		} else if !disabled {
			drawDiamond(pt, r.x+27+eh*2, cy, 7, uiRGBAInk(0.85))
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
		textMaxW = math.Max(40, textMaxW)

		textSize := float32(23)
		if r.h < 56 {
			textSize = 21
		}
		ink := ui.RGBA(25, 21, 27, float32(aMul))
		shown := fitText(pt, text, textSize, 800, textMaxW)
		for size := textSize; size > 17; size -= 1 {
			s := ui.Span{Text: text, Size: size, Weight: 800, Color: ink, Font: fontSans}
			w, _ := pt.MeasureText(0, s)
			if float64(w) <= textMaxW {
				shown = text
				textSize = size
				break
			}
			textSize = size
			shown = fitText(pt, text, size, 800, textMaxW)
		}
		textLeftMid(pt, textLeftX, cy, ui.Span{Text: shown, Size: textSize, Weight: 800, Color: ink, Font: fontSans, LetterSpacing: 1}, false)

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
	radius := float32(math.Min(14, r.h*0.26))
	cy := r.y + r.h/2

	slideY(pt, dy, func() {
		drawFocusRingRect(pt, r, radius, focus)
		bg := mixColor(ui.RGBA(13, 22, 43, 0.96), ui.RGBA(24, 36, 64, 0.98), eh)
		body := ur(r.x, r.y, r.w, r.h)
		pt.Fill(ur(r.x+2, r.y+5, r.w, r.h), ui.RGBA(2, 5, 14, 0.38), radius)
		pt.Fill(body, bg, radius)
		pt.Stroke(body, accent.Alpha(float32(0.34+0.46*eh)), radius, float32(1.2+0.4*eh))
		pt.Fill(ur(r.x+1, cy-14, 3, 28), accent.Alpha(float32(0.55+0.40*eh)), 2)

		drawDiamond(pt, r.x+26, cy, 5.5, accent.Alpha(float32(0.85)))

		badgeRight := r.x + r.w - 14
		kw := keyBadgeWidth(pt, keyBadge)
		textLeftX := r.x + 42
		textMaxW := math.Max(40, (badgeRight-kw-12)-textLeftX)
		shown := fitText(pt, text, 20, 700, textMaxW)
		col := mixColor(uiPaperDim, uiPaper, max(eh, 0.35))
		textLeftMid(pt, textLeftX, cy, ui.Span{Text: shown, Size: 20, Weight: 700, Color: col, Font: fontSans, LetterSpacing: 1}, false)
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
		pt.Fill(r, ui.RGBA(8, 14, 29, 0.92), float32(h/2))
		pt.Stroke(r, ui.RGBA(140, 154, 184, 0.45), float32(h/2), 1.2)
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
	radius := float32(r.h / 2)
	cy := r.y + r.h/2

	slideY(pt, dy, func() {
		drawFocusRingRect(pt, r, radius, focus)
		bg := mixColor(ui.RGBA(11, 19, 38, 0.92), ui.RGBA(22, 34, 60, 0.95), eh)
		body := ur(r.x, r.y, r.w, r.h)
		pt.Fill(body, bg, radius)
		border := ui.RGBA(140, 160, 198, 0.30)
		if on {
			border = uiSpirit.Alpha(float32(0.45 + 0.35*eh))
		} else if eh > 0 {
			border = uiLamp.Alpha(float32(0.30 + 0.40*eh))
		}
		pt.Stroke(body, border, radius, 1.2)

		// F keycap aligned vertically with pill center.
		kw := drawKeycap(pt, r.x+10, r.y+9, "F", 12, uiLamp, 1)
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

// runeChipGrid reports chip width, columns and rows for items within maxW.
func runeChipGrid(pt *ui.Painter, items []runeChipItem, size float32, maxW float64) (chipW float64, cols, rows int) {
	if len(items) == 0 {
		return 0, 0, 0
	}
	const iconW, leftPad, rightPad, iconGap, gapX = 20.0, 10.0, 12.0, 6.0, 10.0
	maxText := 24.0
	for _, it := range items {
		w, _ := pt.MeasureText(0, ui.Span{Text: it.text, Size: size, Weight: 600, Font: fontSans})
		if float64(w) > maxText {
			maxText = float64(w)
		}
	}
	chipW = math.Ceil(leftPad + iconW + iconGap + maxText + rightPad)
	chipW = math.Min(chipW, maxW)
	cols = int(math.Floor((maxW + gapX) / (chipW + gapX)))
	if cols < 1 {
		cols = 1
	}
	rows = (len(items) + cols - 1) / cols
	return chipW, cols, rows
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
	chipW, cols, rows := runeChipGrid(pt, items, size, maxW)
	return drawRuneChipFlowMeasured(pt, cx, y, items, size, chipH, gapY, chipW, cols, rows)
}

func drawRuneChipFlowMeasured(pt *ui.Painter, cx, y float64, items []runeChipItem, size float32, chipH, gapY, chipW float64, cols, rows int) float64 {
	const leftPad, iconW, iconGap, gapX = 10.0, 20.0, 6.0, 10.0
	for r := 0; r < rows; r++ {
		start := r * cols
		end := min(start+cols, len(items))
		n := end - start
		rowW := float64(n)*chipW + float64(n-1)*gapX
		x := cx - rowW/2
		ry := y + float64(r)*(chipH+gapY)
		radius := float32(math.Min(8, chipH*0.3))
		for i := start; i < end; i++ {
			it := items[i]
			acc := runeTone(it.kind)
			card := boxRect{x: x, y: ry, w: chipW, h: chipH}
			rr := ur(card.x, card.y, card.w, card.h)
			pt.Fill(rr, ui.RGBA(10, 17, 35, 0.90), radius)
			pt.Stroke(rr, acc.Alpha(0.32), radius, 1)

			icx := card.x + leftPad + iconW/2
			icy := card.y + card.h/2
			fillCircle(pt, icx, icy, iconW/2, acc.Alpha(0.10))
			drawRuneGlyph(pt, icx, icy, chipH*0.78, it.kind, acc)

			textLeftMid(pt, card.x+leftPad+iconW+iconGap, icy, ui.Span{
				Text: it.text, Size: size, Weight: 600, Color: uiPaper, Font: fontSans,
			}, false)
			x += chipW + gapX
		}
	}
	return y + float64(rows)*chipH + float64(rows-1)*gapY
}

// drawRuneChipFlowInBand vertically centers the chip block inside [topY, bottomY]
// while never overflowing below the natural block bottom, and returns bottom y.
func drawRuneChipFlowInBand(pt *ui.Painter, cx, topY, bottomY, maxW float64, items []runeChipItem, size float32, chipH, gapY float64, emptyHint string) float64 {
	if len(items) == 0 {
		return drawRuneChipFlow(pt, cx, topY+math.Max(0, (bottomY-topY-20)/2), maxW, items, size, chipH, gapY, emptyHint)
	}
	chipW, cols, rows := runeChipGrid(pt, items, size, maxW)
	blockH := float64(rows)*chipH + float64(rows-1)*gapY
	startY := topY + math.Max(0, (bottomY-topY-blockH)/2)
	return drawRuneChipFlowMeasured(pt, cx, startY, items, size, chipH, gapY, chipW, cols, rows)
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
	default:
		return ""
	}
}
