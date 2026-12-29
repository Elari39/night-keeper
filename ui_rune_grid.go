package main

import (
	"fmt"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

// Rune overview modal on the Setup screen: shows all 14 runes in a 5x3 grid
// (15 slots for 14 runes) so players never blind-cycle 4 slots with arrows.

func (g *nightGame) targetAtRuneGrid(x, y float64) uiTarget {
	inRect := func(r boxRect) bool { return r.contains(x, y) }
	if inRect(runeGridCloseRect()) {
		return uiTarget{kind: targetRuneGridClose}
	}
	for idx := 0; idx < int(upgradeCount) && idx < 15; idx++ {
		if inRect(runeGridItemRect(idx)) {
			return uiTarget{kind: targetRuneGridPick, index: int16(idx)}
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
	}
	if leftClick && g.hasPointer {
		g.dispatchTarget(clickedTarget)
	}
}

func (g *nightGame) drawRuneGridScreen(pt *ui.Painter) {
	w := g.w
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(3, 7, 18, 0.82), 0)
	panel := runeGridPanelRect()
	drawPanel(pt, panel, 22, panelRaised, cGold, 0)
	glow(pt, panel.x+panel.w/2, panel.y+24, 300, cGold, 0.08)

	textLeft(pt, 166, 62, ui.Span{Text: "灯印总览 · 直选四印", Size: 30, Weight: 800, Color: uiPaper, LetterSpacing: 3, Font: fontSerif}, true)
	textLeft(pt, 166, 106, ui.Span{
		Text: fmt.Sprintf("点击卡片填入当前选中的第 %d 槽（若已携带则自动互换位置，绝不重复）", g.setupSlot+1),
		Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans,
	}, false)

	ch := uiTarget{kind: targetRuneGridClose}
	chv, chp := g.ui.hoverOf(ch)
	drawSecondaryButton(pt, runeGridCloseRect(), "完成", "Esc", chv, chp, 0, cGold)

	for idx := 0; idx < int(upgradeCount); idx++ {
		kind := upgradeKind(idx)
		def := upgradeDefs[kind]
		r := runeGridItemRect(idx)
		acc := runeTone(kind)
		carriedIn := -1
		for s, sk := range w.loadout.skills {
			if sk == kind {
				carriedIn = s
				break
			}
		}
		t := uiTarget{kind: targetRuneGridPick, index: int16(idx)}
		hv, _ := g.ui.hoverOf(t)
		drawPanel(pt, r, 14, panelHollow, acc, effHoverFocus(hv, 0))
		if carriedIn >= 0 {
			pt.Stroke(ur(r.x, r.y, r.w, r.h), cGold.Alpha(0.55), 14, 1.4)
		}

		// Icon medallion and name.
		fillCircle(pt, r.x+32, r.y+32, 21, acc.Alpha(0.12))
		drawRuneGlyph(pt, r.x+32, r.y+32, 34, kind, acc)
		textLeftMid(pt, r.x+62, r.y+22, ui.Span{Text: def.name, Size: 18, Weight: 800, Color: uiPaper, Font: fontSans}, false)

		tag := "未装备"
		tagCol := uiPaperFade
		if carriedIn >= 0 {
			tag = fmt.Sprintf("在 %d 槽", carriedIn+1)
			tagCol = cGold
		}
		textLeftMid(pt, r.x+62, r.y+43, ui.Span{Text: tag, Size: 12, Weight: 600, Color: tagCol, Font: fontSans}, false)
		seg(pt, float32(r.x+14), float32(r.y+60), float32(r.x+r.w-14), float32(r.y+60), 1, acc.Alpha(0.20))

		lines := wrapCJK(pt, def.short, 13, 500, r.w-28)
		for i := 0; i < len(lines) && i < 2; i++ {
			textLeftMid(pt, r.x+14, r.y+80+float64(i)*21, ui.Span{
				Text: lines[i], Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans,
			}, false)
		}
	}

	labelMid(pt, 640, 618, ui.Span{
		Text: "快捷键：1–4 选目标槽 · Esc / G / Enter 或点击「完成」返回整备 · 四枚开局灯印必须互不重复",
		Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans,
	})
}
