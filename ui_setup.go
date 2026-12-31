package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// equippedElsewhere reports whether the same rune is already carried in a
// different slot. Normal cycling keeps slots distinct; this check still makes
// a programmatically supplied duplicate state explicit instead of silent.
func equippedElsewhere(skills []upgradeKind, slot int, kind upgradeKind) (int, bool) {
	for j, other := range skills {
		if j != slot && other == kind {
			return j, true
		}
	}
	return 0, false
}

// slotShort keeps compact one-line labels on rune slots; the full unabridged
// short text is always shown in the detail card directly below.
func slotShort(kind upgradeKind) string {
	switch kind {
	case upQte:
		return "完美闪避 +0.03s"
	case upCadence:
		return "出手间隔 -15%"
	default:
		return upgradeDefs[kind].short
	}
}

// drawSetupScreen is the single-screen loadout sheet. All three columns share
// static layout rectangles for hit-testing; hover/pressed wrap each card's
// shell and contents in one shared slideY so they never drift apart.
func (g *nightGame) drawSetupScreen(pt *ui.Painter) {
	full := ur(0, 0, canvasW, canvasH)
	pt.ImageRegion(g.art.uiTitleBg, ui.Rect{}, full, ui.ImageOptions{})
	pt.FillGradient(full, ui.LinearGradient{Angle: 180, From: uiInkDeep.Alpha(.66), To: uiInkDeep.Alpha(.92)}, 0)
	g.drawMotes(pt)
	t := g.ambientTime()

	// Header: title on the left, clickable F switch and primary CTA on right.
	headerY := g.setupHeader(setupCTARect())
	mid := headerY.y + headerY.h/2
	drawStar(pt, 50, mid, 16, uiLamp)
	textLeftMid(pt, 76, mid, ui.Span{Text: "整备", Size: 34, Weight: 800, Color: uiPaper, LetterSpacing: 4, Font: fontSerif}, true)
	textLeftMid(pt, 190, mid, ui.Span{Text: "择定守夜人、灯器与四枚开局灯印，再入长夜", Size: 15, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)

	rTarget := uiTarget{kind: targetSetupReduced}
	rHover, rPressed := g.ui.hoverOf(rTarget)
	drawTogglePill(pt, g.setupHeader(setupReducedRect()), "低特效", g.ui.reduced, rHover, rPressed, 0)
	tBtn := uiTarget{kind: targetTalentsOpen}
	tbv, tbp := g.ui.hoverOf(tBtn)
	drawSecondaryButton(pt, g.setupHeader(setupTalentsBtnRect()), "天赋·预设", "B", tbv, tbp, 0, cGold)

	ctaTarget := uiTarget{kind: targetSetupCTA}
	ctaHover, ctaPressed := g.ui.hoverOf(ctaTarget)
	drawPrimaryButton(pt, g.setupHeader(setupCTARect()), "提灯出发", "Enter", ctaHover, ctaPressed, 0, !g.w.setupValid(), g.art.uiCrest, t, g.ui.reduced)

	// Three fixed columns.
	left := boxRect{x: 28, y: 96, w: 372, h: 552}
	center := boxRect{x: 416, y: 96, w: 452, h: 552}
	right := boxRect{x: 884, y: 96, w: 368, h: 552}
	drawPanel(pt, left, 22, panelGlass, cGold, 0)
	drawPanel(pt, center, 22, panelGlass, cGold, 0)
	drawPanel(pt, right, 22, panelGlass, cGold, 0)

	g.drawSetupHeroColumn(pt, left, t)
	g.drawSetupChallengeButton(pt)
	g.drawSetupWeaponColumn(pt, center, t)
	g.drawSetupRuneColumn(pt, right, t)

	// Bottom control legend.
	seg(pt, 40, 660, 1240, 660, 1, ui.RGBA(186, 198, 224, 0.14))
	drawKeycapRow(pt, 640, 670, 1170, [][2]string{
		{"A / D", "守夜人"},
		{"Q / E", "灯器"},
		{"1–4", "选灯印槽"},
		{"W / S", "换灯印"},
		{"Esc", "返回标题"},
		{"V", "进阶/种子"},
	}, 14, cGold)
}

func (g *nightGame) drawSetupHeroColumn(pt *ui.Painter, panel boxRect, t float64) {
	w := g.w
	textLeft(pt, 52, 108, ui.Span{Text: "01  /  守夜人", Size: 15, Weight: 700, Color: cGold, LetterSpacing: 1, Font: fontSans}, false)
	seg(pt, 52, 133, 376, 133, 1, ui.RGBA(255, 215, 132, 0.16))

	hero := w.loadout.hero
	ha := heroAccent(hero)
	// The portrait, including its crown and the full bob range, stays between
	// the header rule and name. Keep all four heroes on the same baseline.
	cx, cy := panel.x+panel.w/2, 235.0
	glow(pt, cx, cy, 88, ha, .16)
	drawLancet(pt, cx, 143, 95, 302, uiLamp.Alpha(.52), 1.1)
	drawLancet(pt, cx, 150, 87, 296, uiBrass.Alpha(.36), 1)
	drawStar(pt, cx, 143, 7, uiLamp)
	for _, side := range []float64{-1, 1} {
		drawStar(pt, cx+side*105, 256, 8, uiLamp.Alpha(.72))
		drawDiamond(pt, cx+side*105, 273, 3, ha.Alpha(.76))
	}
	pt.Fill(ur(cx-69, cy+78, 138, 12), uiInkDeep.Alpha(.72), 6)
	bob := math.Sin(t*1.6) * 3
	portrait := g.heroPortrait(hero)
	px, py := cx-94, cy-94+bob
	pt.ImageRegion(portrait, ui.Rect{}, ur(px, py, 188, 188), ui.ImageOptions{})
	// Held weapon preview anchored to the same measured front-hand UV used in
	// battle, scaled proportionally from the 106px battle sprite to the 188px portrait.
	spec := heroVisualSpecFor(hero)
	weapon := w.loadout.weapon
	windup := weaponWindup(weapon)
	pose := heldWeaponPose(weapon, 0, 0, max(0.3, windup+0.1), windup, true)
	handPos := vec{px + spec.handSocket.x*188, py + spec.handSocket.y*188}
	g.drawHeldWeapon(pt, weapon, pose, handPos, vec{1, 0}, false, true, 188/heroBattleSpriteSize)
	def := heroDefs[hero]
	labelMid(pt, cx, 343, ui.Span{Text: def.name, Size: 30, Weight: 800, Color: uiPaper, LetterSpacing: 4, Font: fontSerif})
	labelMid(pt, cx, 373, ui.Span{Text: def.title + "  ·  " + def.trait, Size: 15, Weight: 700, Color: ha, Font: fontSans})
	for i, line := range wrapCJK(pt, def.desc, 15, 500, 326) {
		if i >= 2 {
			break
		}
		labelMid(pt, cx, 402+float64(i)*22, ui.Span{Text: line, Size: 15, Weight: 500, Color: uiPaperDim, Font: fontSans})
	}
	drawKeycapRow(pt, cx, 450, 320, [][2]string{{"A / D", "切换守夜人"}}, 13, uiLamp)

	tabs := heroTabRects()
	for i, r := range tabs {
		hk := heroKind(i)
		sel := hk == hero
		col := heroAccent(hk)
		target := uiTarget{kind: targetSetupHero, index: int16(i)}
		hover, pressed := g.ui.hoverOf(target)
		br := boxRect{x: float64(r.X), y: float64(r.Y), w: float64(r.W), h: float64(r.H)}
		dy := buttonOffsetY(hover, pressed, false)
		tone := panelGlass
		if sel {
			tone = panelRaised
		}
		slideY(pt, dy, func() {
			drawPanel(pt, br, 11, tone, col, effHoverFocus(hover, 0))
			rr := ur(br.x, br.y, br.w, br.h)
			if sel {
				pt.Stroke(rr, cGold.Alpha(0.88), 7, 1.8)
				pt.Stroke(ur(br.x+3, br.y+3, br.w-6, br.h-6), col.Alpha(0.36), 8, 1)
				pt.Fill(ur(br.x+12, br.y+br.h-3, br.w-24, 2.5), col.Alpha(0.88), 1.2)
				glow(pt, br.x+br.w/2, br.y+33, 36, col, 0.16)
			} else if hover > 0 {
				pt.Stroke(rr, col.Alpha(float32(0.35+0.35*hover)), 11, 1.3)
			}
			size := 50.0
			if sel {
				size = 56
			}
			tcx := br.x + br.w/2
			pt.ImageRegion(g.heroAvatar(hk), ui.Rect{}, ur(tcx-size/2, br.y+32-size/2, size, size), ui.ImageOptions{})
			nameCol := uiPaperDim
			if sel {
				nameCol = uiPaper
			}
			labelMid(pt, tcx, br.y+69, ui.Span{Text: heroDefs[hk].name, Size: 14, Weight: 700, Color: nameCol, Font: fontSans})
		})
	}
}

func (g *nightGame) drawSetupWeaponColumn(pt *ui.Painter, panel boxRect, t float64) {
	w := g.w
	textLeft(pt, 438, 108, ui.Span{Text: "02  /  灯器", Size: 15, Weight: 700, Color: cGold, LetterSpacing: 1, Font: fontSans}, false)
	textRightMid(pt, 852, 116, ui.Span{Text: "Q / E 切换", Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans})

	if wp := weaponPages(int(weaponCount)); wp > 1 {
		pg := min(wp, max(1, g.setupWeaponPage+1))
		for _, item := range []struct {
			r     boxRect
			t     uiTarget
			glyph string
		}{
			{setupWeaponPrevRect(), uiTarget{kind: targetSetupWeaponPrev}, "‹"},
			{setupWeaponNextRect(), uiTarget{kind: targetSetupWeaponNext}, "›"},
		} {
			hv, _ := g.ui.hoverOf(item.t)
			drawPanel(pt, item.r, 7, panelRaised, cGold, effHoverFocus(hv, 0))
			labelMid(pt, item.r.x+item.r.w/2, item.r.y+item.r.h/2+1, ui.Span{
				Text: item.glyph, Size: 18, Weight: 700, Color: cGold, Font: fontSans,
			})
		}
		labelMid(pt, 692, 119, ui.Span{Text: fmt.Sprintf("%d/%d", pg, wp), Size: 12, Weight: 700, Color: uiPaperDim, Font: fontSans})
	}

	cards := weaponCardRects()
	for i, r := range cards {
		if !g.weaponOnPage(i) {
			continue
		}
		wk := weaponKind(i)
		sel := wk == w.loadout.weapon
		col := weaponAccent(wk)
		target := uiTarget{kind: targetSetupWeapon, index: int16(i)}
		hover, pressed := g.ui.hoverOf(target)
		card := boxRect{x: float64(r.X), y: float64(r.Y), w: float64(r.W), h: float64(r.H)}
		dy := buttonOffsetY(hover, pressed, false)
		tone := panelGlass
		if sel {
			tone = panelRaised
		}
		slideY(pt, dy, func() {
			drawPanel(pt, card, 7, tone, col, effHoverFocus(hover, 0))
			rr := ur(card.x, card.y, card.w, card.h)
			if sel {
				pt.Stroke(rr, cGold.Alpha(0.90), 7, 1.8)
				pt.Fill(ur(card.x+16, card.y+card.h-3, card.w-32, 2.5), col.Alpha(0.90), 1.2)
			} else if hover > 0 {
				pt.Stroke(rr, col.Alpha(float32(0.30+0.38*hover)), 12, 1.3)
			}
			cx, cy := card.x+card.w/2, card.y+34
			if sel {
				glow(pt, cx, cy, 40, col, 0.18)
				drawStar(pt, card.x+card.w-14, card.y+14, 7, cGold)
			}
			fillCircle(pt, cx, cy, 21, col.Alpha(0.10))
			strokeCircle(pt, cx, cy, 21, 1.3, col.Alpha(0.52))
			glyphCol := cCream
			if !sel {
				glyphCol = cCream.Alpha(0.88)
			}
			drawWeaponGlyph(pt, cx, cy, 40, wk, glyphCol)
			nameCol := uiPaperDim
			if sel {
				nameCol = uiPaper
			}
			labelMid(pt, cx, card.y+68, ui.Span{Text: weaponDefs[wk].name, Size: 17, Weight: 800, Color: nameCol, Font: fontSans})
			classCol := uiPaperFade
			if sel {
				classCol = col
			}
			labelMid(pt, cx, card.y+91, ui.Span{Text: wk.class().String(), Size: 13, Weight: 600, Color: classCol, Font: fontSans})
		})
	}

	// Selected weapon detail: clear primary/ultimate blocks with tag chips.
	selected := weaponDefs[w.loadout.weapon]
	acc := weaponAccent(w.loadout.weapon)
	detail := boxRect{x: 430, y: 390, w: 424, h: 246}
	drawPanel(pt, detail, 14, panelHollow, acc, 0)
	pt.Fill(ur(detail.x+1, detail.y+14, 3, detail.h-28), acc.Alpha(0.80), 2)
	textLeft(pt, 446, 398, ui.Span{Text: selected.name, Size: 20, Weight: 800, Color: uiPaper, Font: fontSans}, false)
	textRightMid(pt, 768, 410, ui.Span{Text: selected.tagline, Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans})
	drawTagChip(pt, 786, 396, 52, 26, w.loadout.weapon.class().String(), 13, acc)
	textLeft(pt, 446, 428, ui.Span{Text: w.loadout.evolutionHint(), Size: 14, Weight: 700, Color: cGoldSoft, Font: fontSans}, false)
	seg(pt, 446, 454, 838, 454, 1, ui.RGBA(198, 208, 228, 0.18))

	drawTagChip(pt, 446, 462, 46, 24, "主武", 13, acc)
	for i, line := range wrapCJK(pt, selected.primary, 15, 500, 328) {
		if i >= 2 {
			break
		}
		textLeft(pt, 504, 462+float64(i)*22, ui.Span{Text: line, Size: 15, Weight: 500, Color: uiPaper.Alpha(0.94), Font: fontSans}, false)
	}
	drawTagChip(pt, 446, 512, 46, 24, "绝技", 13, acc)
	for i, line := range wrapCJK(pt, selected.ultimate, 15, 500, 328) {
		if i >= 2 {
			break
		}
		textLeft(pt, 504, 514+float64(i)*22, ui.Span{Text: line, Size: 15, Weight: 500, Color: uiPaper.Alpha(0.94), Font: fontSans}, false)
	}
	drawTagChip(pt, 446, 562, 46, 24, evolutionRecipes[w.loadout.weapon].name, 13, cGold)
	textLeftMid(pt, 504, 574, ui.Span{Text: evolutionEffects[w.loadout.weapon], Size: 15, Weight: 600, Color: cGoldSoft, Font: fontSans}, false)
	drawKeycapRow(pt, 642, 600, 392, [][2]string{
		{g.attackHint(), "主武"},
		{g.burstHint(), "绝技"},
		{g.bindLabel(bindDash), "闪步"},
	}, 13, acc)
}

func (g *nightGame) drawSetupRuneColumn(pt *ui.Painter, panel boxRect, t float64) {
	w := g.w
	textLeft(pt, 904, 108, ui.Span{Text: "03  /  灯印", Size: 15, Weight: 700, Color: cGold, LetterSpacing: 1, Font: fontSans}, false)
	textLeftMid(pt, 1000, 118, ui.Span{Text: "W/S", Size: 12, Weight: 600, Color: uiPaperFade, Font: fontSans}, false)
	ovH, ovP := g.ui.hoverOf(uiTarget{kind: targetSetupRuneGridOpen})
	drawSecondaryButton(pt, setupRuneGridBtnRect(), "总览", "G", ovH, ovP, 0, cGold)
	drawDiamond(pt, 924, 626, 4, cGold)
	labelMid(pt, panel.x+panel.w/2, 626, ui.Span{
		Text: setupFocusLabel(w.loadout), Size: 14, Weight: 700, Color: cGoldSoft, Font: fontSans,
	})
	drawDiamond(pt, 1212, 626, 4, cGold)

	slots := setupSlotRects()
	leftArrows, rightArrows := setupArrowRects()
	for i, r := range slots {
		sel := i == g.setupSlot
		target := uiTarget{kind: targetSetupSlot, index: int16(i)}
		hover, pressed := g.ui.hoverOf(target)
		card := boxRect{x: float64(r.X), y: float64(r.Y), w: float64(r.W), h: float64(r.H)}
		dy := buttonOffsetY(hover, pressed, false)
		if i >= len(w.loadout.skills) {
			// ToggleSetupSkill can leave fewer than four runes (only reachable
			// outside the normal controls). Render an empty slot instead of
			// indexing past the slice.
			slideY(pt, dy, func() {
				drawPanel(pt, card, 13, panelHollow, uiPaperFade, 0)
				rr := ur(card.x, card.y, card.w, card.h)
				if sel {
					pt.Stroke(rr, cGold.Alpha(0.55), 13, 1.5)
				}
				pill := ur(card.x+6, card.y+20, 18, 26)
				pt.Fill(pill, cGold.Alpha(0.08), 5)
				labelMid(pt, card.x+15, card.y+33, ui.Span{
					Text: fmt.Sprintf("%d", i+1), Size: 13, Weight: 800, Color: cGold.Alpha(0.70), Font: fontSans,
				})
				textLeftMid(pt, card.x+76, card.y+21, ui.Span{
					Text: "未选择", Size: 17, Weight: 800, Color: uiPaper, Font: fontSans,
				}, false)
				textLeftMid(pt, card.x+76, card.y+45, ui.Span{
					Text: "灯印不足四枚，暂不可提灯出发", Size: 14, Weight: 500, Color: uiPaperFade, Font: fontSans,
				}, false)
			})
			continue
		}
		kind := w.loadout.skills[i]
		acc := runeTone(kind)
		tone := panelGlass
		if sel {
			tone = panelRaised
		}
		_, dup := equippedElsewhere(w.loadout.skills, i, kind)
		leftX := float64(leftArrows[i].X)
		slideY(pt, dy, func() {
			drawPanel(pt, card, 13, tone, acc, effHoverFocus(hover, 0))
			rr := ur(card.x, card.y, card.w, card.h)
			if sel {
				pt.Stroke(rr, cGold.Alpha(0.90), 13, 1.7)
				pt.Fill(ur(card.x+14, card.y+card.h-2.5, card.w-28, 2), acc.Alpha(0.88), 1)
			} else if hover > 0 {
				pt.Stroke(rr, acc.Alpha(float32(0.35+0.32*hover)), 13, 1.2)
			}

			// Left slot ordinal pill badge.
			pill := ur(card.x+6, card.y+20, 18, 26)
			pt.Fill(pill, cGold.Alpha(0.12), 5)
			labelMid(pt, card.x+15, card.y+33, ui.Span{
				Text: fmt.Sprintf("%d", i+1), Size: 13, Weight: 800, Color: cGold, Font: fontSans,
			})
			if dup {
				fillCircle(pt, card.x+25, card.y+15, 3, uiDanger)
			}

			icx, icy := card.x+50, card.y+33
			fillCircle(pt, icx, icy, 18, acc.Alpha(0.11))
			strokeCircle(pt, icx, icy, 18, 1.3, acc.Alpha(0.52))
			drawRuneGlyph(pt, icx, icy, 25, kind, acc)

			tx := card.x + 76
			textLeftMid(pt, tx, card.y+21, ui.Span{
				Text: upgradeDefs[kind].name, Size: 17, Weight: 800, Color: uiPaper, Font: fontSans,
			}, false)
			shortMaxW := max(80, leftX-card.x-76-12)
			shortTxt := fitText(pt, slotShort(kind), 14, 500, shortMaxW)
			textLeftMid(pt, tx, card.y+45, ui.Span{
				Text: shortTxt, Size: 14, Weight: 500, Color: acc, Font: fontSans,
			}, false)
		})
	}

	// Arrow buttons sit on their static hit rectangles, painted last so they
	// stay crisp on top of each slot card.
	for i := range slots {
		acc := uiPaperFade
		if i < len(w.loadout.skills) {
			acc = runeTone(w.loadout.skills[i])
		}
		lTarget := uiTarget{kind: targetSetupArrowLeft, index: int16(i)}
		rTarget := uiTarget{kind: targetSetupArrowRight, index: int16(i)}
		lh, lp := g.ui.hoverOf(lTarget)
		rh, rp := g.ui.hoverOf(rTarget)
		drawSetupArrowButton(pt, leftArrows[i], -1, acc, lh, lp)
		drawSetupArrowButton(pt, rightArrows[i], 1, acc, rh, rp)
	}

	if g.setupSlot < 0 || g.setupSlot >= len(w.loadout.skills) {
		detail := boxRect{x: 900, y: 452, w: 336, h: 156}
		drawPanel(pt, detail, 12, panelHollow, uiPaperFade, 0)
		textLeftMid(pt, 930, 482, ui.Span{
			Text: fmt.Sprintf("第 %d 槽 · 未选择", g.setupSlot+1), Size: 18, Weight: 800, Color: uiPaper, Font: fontSans,
		}, false)
		textLeft(pt, 930, 520, ui.Span{Text: "灯印不足四枚，暂不可提灯出发。", Size: 15, Weight: 500, Color: uiPaperFade, Font: fontSans}, false)
		textLeft(pt, 930, 550, ui.Span{Text: "补齐四枚不同灯印后即可开始守夜。", Size: 15, Weight: 500, Color: uiPaperFade, Font: fontSans}, false)
		return
	}
	kind := w.loadout.skills[g.setupSlot]
	acc := runeTone(kind)
	other, dup := equippedElsewhere(w.loadout.skills, g.setupSlot, kind)
	detail := boxRect{x: 900, y: 452, w: 336, h: 156}
	drawPanel(pt, detail, 12, panelHollow, acc, 0)
	pt.Fill(ur(detail.x+1, detail.y+14, 3, detail.h-28), acc.Alpha(0.80), 2)
	glow(pt, 930, 482, 26, acc, 0.15)
	fillCircle(pt, 930, 482, 19, acc.Alpha(0.12))
	strokeCircle(pt, 930, 482, 19, 1.4, acc.Alpha(0.60))
	drawRuneGlyph(pt, 930, 482, 27, kind, acc)
	textLeftMid(pt, 958, 470, ui.Span{
		Text: fmt.Sprintf("第 %d 槽 · %s", g.setupSlot+1, upgradeDefs[kind].name), Size: 18, Weight: 800, Color: acc, Font: fontSans,
	}, false)
	sub := upgradeDefs[kind].short
	subCol := uiSpirit
	if dup {
		sub = fmt.Sprintf("已装备于第 %d 槽 · 不可重复", other+1)
		subCol = uiDanger
	}
	textLeftMid(pt, 958, 494, ui.Span{
		Text: fitText(pt, sub, 13, 600, 264), Size: 13, Weight: 600, Color: subCol, Font: fontSans,
	}, false)

	for i, line := range wrapCJK(pt, upgradeDefs[kind].desc, 15, 500, 300) {
		if i >= 2 {
			break
		}
		textLeft(pt, 916, 520+float64(i)*22, ui.Span{Text: line, Size: 15, Weight: 500, Color: uiPaper, Font: fontSans}, false)
	}
	active := setupResonances(w.loadout)
	for i, line := range resonanceLines(runeTagsFor(kind), active, false) {
		textLeftMid(pt, 916, 574+float64(i)*20, ui.Span{Text: line, Size: 13, Weight: 600, Color: cGoldSoft, Font: fontSans}, false)
	}
}

func drawSetupArrowButton(pt *ui.Painter, r ui.Rect, dir int, accent ui.Color, hover, pressed float64) {
	x, y := float64(r.X), float64(r.Y)
	w, h := float64(r.W), float64(r.H)
	dy := buttonOffsetY(hover, pressed, false)
	slideY(pt, dy, func() {
		rr := ur(x, y, w, h)
		pt.Fill(rr, mixColor(uiInkRaised, uiWine, .43*hover), 7)
		if hover > 0 {
			pt.FillGradient(rr, ui.LinearGradient{Angle: 90, From: accent.Alpha(float32(0.18 * hover)), To: accent.Alpha(0)}, 7)
		}
		pt.Stroke(rr, accent.Alpha(float32(0.28+0.54*hover)), 7, float32(1.2+0.5*hover))
		cx, cy := x+w/2, y+h/2
		dx := float64(dir) * 2.5
		pts := [][2]float32{
			{float32(cx - dx), float32(cy - 8)},
			{float32(cx + dx), float32(cy)},
			{float32(cx - dx), float32(cy + 8)},
		}
		pt.StrokePolyline(pts, 2.6, accent.Alpha(float32(0.76+0.24*hover)))
	})
}

// drawSetupChallengeButton paints the compact left-column entry into the
// Ascension / seed challenge modal without disturbing hero tabs at y=536.
func (g *nightGame) drawSetupChallengeButton(pt *ui.Painter) {
	r := setupChallengeBtnRect()
	t := uiTarget{kind: targetChallengeOpen}
	hv, pr := g.ui.hoverOf(t)
	dy := buttonOffsetY(hv, pr, false)
	slideY(pt, dy, func() {
		acc := cGold
		if g.setupMode == runModeDaily {
			acc = uiSpirit
		} else if g.setupMode == runModeCustom {
			acc = uiLamp
		} else if g.selectedAscension > 0 {
			acc = ascensionTone(g.selectedAscension)
		}
		drawPanel(pt, r, 8, panelHollow, acc, effHoverFocus(hv, 0))
		textLeftMid(pt, r.x+12, r.y+r.h/2, ui.Span{
			Text: fitText(pt, g.setupChallengeSummary(), 13, 700, r.w-66), Size: 13, Weight: 700, Color: acc, Font: fontSans,
		}, false)
		drawTagChip(pt, r.x+r.w-46, r.y+(r.h-22)/2, 34, 22, "V", 13, acc)
	})
}
