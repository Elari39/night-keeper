package main

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

// Rune overview modal on the Setup screen: shows all runes paginated at 15 per
// page (5x3) so 24 runes never overflow, and players never blind-cycle slots.

const runeGridPageSize = 15

func runeGridPageCount() int {
	total := int(upgradeCount)
	if total <= 0 {
		return 1
	}
	return (total + runeGridPageSize - 1) / runeGridPageSize
}

func (g *nightGame) turnRuneGridPage(dir int) {
	pages := runeGridPageCount()
	if pages <= 1 {
		return
	}
	g.runeGridPage = ((g.runeGridPage+dir)%pages + pages) % pages
	g.snd.uiClick(g.muted)
}

func (g *nightGame) targetAtRuneGrid(x, y float64) uiTarget {
	inRect := func(r boxRect) bool { return r.contains(x, y) }
	if inRect(runeGridCloseRect()) {
		return uiTarget{kind: targetRuneGridClose}
	}
	if runeGridPageCount() > 1 {
		if inRect(runeGridPrevRect()) {
			return uiTarget{kind: targetRuneGridPrev}
		}
		if inRect(runeGridNextRect()) {
			return uiTarget{kind: targetRuneGridNext}
		}
	}
	start, end := pagedBounds(int(upgradeCount), g.runeGridPage, runeGridPageSize)
	for slot := 0; slot < end-start; slot++ {
		if inRect(runeGridItemRect(slot)) {
			return uiTarget{kind: targetRuneGridPick, index: int16(start + slot)}
		}
	}
	return uiTarget{}
}

// pickRuneFromGrid places kind into the selected slot. If kind is already held
// in another slot, the two slots are SWAPPED so the 4 starting runes always
// remain four distinct valid entries (and auto-advance moves to the next slot).
func (g *nightGame) pickRuneFromGrid(rawKind int) {
	if !g.runeGridOpen || g.w.state != stateSetup {
		return
	}
	if rawKind < 0 || rawKind >= int(upgradeCount) {
		return
	}
	w := g.w
	sk := w.loadout.skills
	if len(sk) != setupSlotCount || g.setupSlot < 0 || g.setupSlot >= setupSlotCount {
		return
	}
	kind := upgradeKind(rawKind)
	swapped := false
	for j, other := range sk {
		if j != g.setupSlot && other == kind {
			sk[j] = sk[g.setupSlot]
			sk[g.setupSlot] = kind
			swapped = true
			break
		}
	}
	if !swapped {
		w.SetSetupSkill(g.setupSlot, kind)
	}
	g.snd.uiClick(g.muted)
	g.setupSlot = (g.setupSlot + 1) % setupSlotCount
}

func (g *nightGame) updateRuneGridInput(in *game.Input, focused bool, leftClick bool, clickedTarget uiTarget) {
	if !focused {
		return
	}
	if in.Pressed(ui.KeyEscape) || in.Pressed(ui.KeyG) || in.Pressed(ui.KeyEnter) {
		g.runeGridOpen = false
		g.snd.uiClick(g.muted)
		return
	}
	switch {
	case in.Pressed(ui.Key1):
		g.setupSlot = 0
	case in.Pressed(ui.Key2):
		g.setupSlot = 1
	case in.Pressed(ui.Key3):
		g.setupSlot = 2
	case in.Pressed(ui.Key4):
		g.setupSlot = 3
	case in.Pressed(ui.KeyLeft), in.Pressed(ui.KeyA):
		g.turnRuneGridPage(-1)
	case in.Pressed(ui.KeyRight), in.Pressed(ui.KeyD):
		g.turnRuneGridPage(1)
	}
	if leftClick && g.hasPointer {
		g.dispatchTarget(clickedTarget)
	}
}

func (g *nightGame) drawRuneGridScreen(pt *ui.Painter) {
	w := g.w
	panel := runeGridPanelRect()
	drawOverlayFrame(pt, panel)

	textLeft(pt, 166, 62, ui.Span{Text: "灯印总览 · 直选四印", Size: 30, Weight: 800, Color: uiPaper, LetterSpacing: 3, Font: fontSerif}, true)
	pages := runeGridPageCount()
	textLeftMid(pt, 510, 83, ui.Span{Text: w.loadout.evolutionHint(), Size: 15, Weight: 700, Color: uiSpirit, Font: fontSans}, false)
	textLeftMid(pt, 166, 124, ui.Span{
		Text: fmt.Sprintf("点击卡片填入当前选中的第 %d 槽（已携带自动互换） · 共 %d 枚灯印分 %d 页", g.setupSlot+1, upgradeCount, pages),
		Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans,
	}, false)
	textRightMid(pt, 1114, 124, ui.Span{
		Text: setupFocusLabel(w.loadout), Size: 14, Weight: 700, Color: cGoldSoft, Font: fontSans,
	})

	ch := uiTarget{kind: targetRuneGridClose}
	chv, chp := g.ui.hoverOf(ch)
	drawSecondaryButton(pt, runeGridCloseRect(), "完成", "Esc", chv, chp, 0, cGold)

	start, end := pagedBounds(int(upgradeCount), g.runeGridPage, runeGridPageSize)
	for slot, idx := 0, start; idx < end; slot, idx = slot+1, idx+1 {
		kind := upgradeKind(idx)
		def := upgradeDefs[kind]
		r := runeGridItemRect(slot)
		acc := runeTone(kind)
		carriedIn := slices.Index(w.loadout.skills, kind)
		t := uiTarget{kind: targetRuneGridPick, index: int16(idx)}
		hv, _ := g.ui.hoverOf(t)
		drawPanel(pt, r, 7, panelHollow, acc, effHoverFocus(hv, boolToFloat(carriedIn >= 0)*.6))
		if carriedIn >= 0 {
			pt.Stroke(ur(r.x, r.y, r.w, r.h), cGold.Alpha(0.9), 7, 1.4)
			if carriedIn == g.setupSlot {
				drawInlays(pt, r, uiLampHot)
			}
		}

		// Icon medallion and name.
		fillCircle(pt, r.x+32, r.y+32, 21, acc.Alpha(0.12))
		strokeCircle(pt, r.x+32, r.y+32, 21, 1.2, acc.Alpha(.42))
		drawRuneGlyph(pt, r.x+32, r.y+32, 34, kind, acc)
		textLeftMid(pt, r.x+62, r.y+22, ui.Span{Text: def.name, Size: 18, Weight: 800, Color: uiPaper, Font: fontSans}, false)

		if carriedIn >= 0 {
			drawTagChip(pt, r.x+r.w-58, r.y+11, 46, 22, fmt.Sprintf("槽 %d", carriedIn+1), 12, cGold)
		}
		textLeftMid(pt, r.x+62, r.y+44, ui.Span{
			Text: runeTagLabel(runeTagsFor(kind)), Size: 13, Weight: 600, Color: acc, Font: fontSans,
		}, false)
		seg(pt, float32(r.x+14), float32(r.y+60), float32(r.x+r.w-14), float32(r.y+60), 1, acc.Alpha(0.20))

		lines := wrapCJK(pt, def.short, 13, 500, r.w-28)
		for i := 0; i < len(lines) && i < 2; i++ {
			textLeftMid(pt, r.x+14, r.y+80+float64(i)*21, ui.Span{
				Text: lines[i], Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans,
			}, false)
		}
	}

	if pages > 1 {
		g.drawRecordsPageButton(pt, runeGridPrevRect(), "‹", uiTarget{kind: targetRuneGridPrev})
		g.drawRecordsPageButton(pt, runeGridNextRect(), "›", uiTarget{kind: targetRuneGridNext})
		labelMid(pt, 640, 607, ui.Span{
			Text: fmt.Sprintf("%d / %d     ·     %s", min(g.runeGridPage+1, pages), pages, resonanceLabel(setupResonances(w.loadout))), Size: 14, Weight: 700, Color: cGold, Font: fontSans,
		})
	}

	labelMid(pt, 640, 645, ui.Span{
		Text: "←/→（A/D）翻页 · 1–4 选目标槽 · Esc / G / Enter 或「完成」返回整备 · 四枚开局灯印互不重复",
		Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans,
	})
}
