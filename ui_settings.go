package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Settings overlay drawn over title or paused battle. All clickable rects come
// from ui_layout.go so drawing, targetAtSettings and tests never drift.

func (g *nightGame) targetAtSettings(x, y float64) uiTarget {
	inRect := func(r boxRect) bool { return r.contains(x, y) }
	if inRect(settingsCloseRect()) {
		return uiTarget{kind: targetSettingsClose}
	}
	if inRect(settingsResetRect()) {
		return uiTarget{kind: targetSettingsReset}
	}
	for row := 0; row < settingsRowCount; row++ {
		if inRect(settingsRowMinusRect(row)) {
			return uiTarget{kind: targetSettingsMinus, index: int16(row)}
		}
		if inRect(settingsRowPlusRect(row)) {
			return uiTarget{kind: targetSettingsPlus, index: int16(row)}
		}
		if inRect(settingsRowRect(row)) {
			return uiTarget{kind: targetSettingsRow, index: int16(row)}
		}
	}
	for a := 0; a < bindActionCount; a++ {
		if inRect(settingsBindRect(a)) {
			return uiTarget{kind: targetSettingsBind, index: int16(a)}
		}
	}
	return uiTarget{}
}

func onOffText(b bool) string {
	if b {
		return "开"
	}
	return "关"
}

func pctText(v float64) string { return fmt.Sprintf("%d%%", int(v*100+0.5)) }

func (g *nightGame) settingRowLabelValue(row int) (string, string) {
	switch row {
	case 0:
		return "主音量", pctText(g.prefs.MasterVolume)
	case 1:
		return "音乐音量", pctText(g.prefs.BGMVolume)
	case 2:
		return "音效音量", pctText(g.prefs.SFXVolume)
	case 3:
		val := "全量"
		if g.prefs.ShakeScale <= 0.1 {
			val = "关闭"
		} else if g.prefs.ShakeScale < 0.75 {
			val = "半量"
		}
		return "震屏强度", val
	case 4:
		return "减弱闪烁（关闪光）", onOffText(g.ui.reduced)
	case 5:
		return "减少动态（关滑移）", onOffText(g.prefs.ReducedMotion)
	case 6:
		return "色觉辅助轮廓", onOffText(g.prefs.Colorblind)
	case 7:
		return "高对比预警", onOffText(g.prefs.HighContrast)
	case 8:
		return "大号战斗小字", onOffText(g.prefs.LargeText)
	default:
		return "全屏显示（F11）", onOffText(g.fullscreen)
	}
}

func (g *nightGame) drawSettingsScreen(pt *ui.Painter) {
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(3, 7, 18, 0.84), 0)
	panel := settingsPanelRect()
	drawPanel(pt, panel, 22, panelRaised, cGold, 0)
	glow(pt, panel.x+panel.w/2, panel.y+20, 320, cGold, 0.08)

	textLeft(pt, 210, 54, ui.Span{Text: "设  置", Size: 34, Weight: 800, Color: uiPaper, LetterSpacing: 6, Font: fontSerif}, true)
	textLeft(pt, 332, 70, ui.Span{
		Text: "音量 / 光敏与动态 / 显示 / 键位 · 修改即时生效并自动保存", Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans,
	}, false)
	seg(pt, 210, 126, 1070, 126, 1, ui.RGBA(255, 215, 132, 0.16))

	closeH, closeP := g.ui.hoverOf(uiTarget{kind: targetSettingsClose})
	drawSecondaryButton(pt, settingsCloseRect(), "返回", "Esc", closeH, closeP, 0, cGold)

	// 10 setting rows in 2 columns (5 rows per column).
	for row := 0; row < settingsRowCount; row++ {
		r := settingsRowRect(row)
		cy := r.y + r.h/2
		rowTarget := uiTarget{kind: targetSettingsRow, index: int16(row)}
		hv, _ := g.ui.hoverOf(rowTarget)
		drawPanel(pt, r, 12, panelGlass, cGold, effHoverFocus(hv, 0))
		label, val := g.settingRowLabelValue(row)
		textLeftMid(pt, r.x+16, cy, ui.Span{Text: label, Size: 15, Weight: 700, Color: uiPaper, Font: fontSans}, false)

		minusR := settingsRowMinusRect(row)
		plusR := settingsRowPlusRect(row)
		// For toggles only one state pill is needed on the right; keep -/+ for
		// numeric rows and a clean toggle pill for boolean rows.
		isToggle := row >= 4
		if isToggle {
			on := val == "开"
			bx := minusR.x - 8
			pill := boxRect{x: bx, y: r.y + 9, w: 76, h: 32}
			bg := panelHollow
			acc := uiInkLine
			if on {
				bg = panelRaised
				acc = uiSpirit
			}
			drawPanel(pt, pill, 16, bg, acc, hv*0.6)
			labelMid(pt, pill.x+pill.w/2, pill.y+pill.h/2, ui.Span{
				Text: val, Size: 14, Weight: 800, Color: acc, Font: fontSans,
			})
			continue
		}

		textRightMid(pt, minusR.x-10, cy, ui.Span{Text: val, Size: 15, Weight: 700, Color: cGold, Font: fontSans})
		for _, b := range []struct {
			r   boxRect
			t   uiTarget
			txt string
		}{
			{minusR, uiTarget{kind: targetSettingsMinus, index: int16(row)}, "−"},
			{plusR, uiTarget{kind: targetSettingsPlus, index: int16(row)}, "+"},
		} {
			bh, _ := g.ui.hoverOf(b.t)
			drawPanel(pt, b.r, 8, panelRaised, cGold, effHoverFocus(bh, 0))
			labelMid(pt, b.r.x+b.r.w/2, b.r.y+b.r.h/2, ui.Span{
				Text: b.txt, Size: 18, Weight: 800, Color: cGold, Font: fontSans,
			})
		}
	}

	seg(pt, 210, 446, 1070, 446, 1, ui.RGBA(186, 198, 224, 0.14))
	textLeft(pt, 210, 458, ui.Span{
		Text: "自定义主键（点击键帽后按新键；冲突自动互换；方向键/鼠标左键右键/Esc/P 副键始终可用）",
		Size: 13, Weight: 600, Color: cGoldSoft, Font: fontSans,
	}, false)

	for a := 0; a < bindActionCount; a++ {
		r := settingsBindRect(a)
		t := uiTarget{kind: targetSettingsBind, index: int16(a)}
		hv, _ := g.ui.hoverOf(t)
		capturing := g.bindCapture == a
		acc := cGold
		if capturing {
			acc = uiSpirit
		}
		labelMid(pt, r.x+r.w/2, r.y-14, ui.Span{
			Text: bindActionNames[a], Size: 13, Weight: 700, Color: uiPaperDim, Font: fontSans,
		})
		drawPanel(pt, r, 11, panelRaised, acc, effHoverFocus(hv, 0))
		if capturing {
			pt.Stroke(ur(r.x-2, r.y-2, r.w+4, r.h+4), uiSpirit.Alpha(0.85), 13, 2.2)
		}
		txt := g.bindLabel(a)
		if capturing {
			txt = "按键…"
		}
		labelMid(pt, r.x+r.w/2, r.y+r.h/2, ui.Span{
			Text: txt, Size: 17, Weight: 800, Color: acc, Font: fontSans,
		})
	}

	resetH, resetP := g.ui.hoverOf(uiTarget{kind: targetSettingsReset})
	drawSecondaryButton(pt, settingsResetRect(), "恢复默认", "", resetH, resetP, 0, cGold)

	// Right of reset button: capture prompt or transient feedback.
	msg := "Esc / O 返回设置前页面；点击任意滑条 −/+ 或开关胶囊调整"
	msgColor := uiPaperDim
	if g.bindCapture >= 0 && g.bindCapture < bindActionCount {
		msg = fmt.Sprintf("请按下「%s」的新按键…（按 Esc 取消改键）", bindActionNames[g.bindCapture])
		msgColor = uiSpirit
	} else if g.noticeText != "" && g.steps < g.noticeUntil {
		msg = g.noticeText
		msgColor = uiLamp
	}
	labelMid(pt, 754, 617, ui.Span{Text: fitText(pt, msg, 14, 600, 610), Size: 14, Weight: 600, Color: msgColor, Font: fontSans})
}
