package main

import (
	"fmt"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

func (g *nightGame) openPractice(mode arcadeMode) {
	if g.w.state != stateTitle {
		return
	}
	g.recordsOpen = false
	g.settingsOpen = false
	g.runeGridOpen = false
	g.talentsOpen = false
	g.challengeOpen = false
	g.combatStatsOpen = false
	if mode != arcadeBossRush && mode != arcadeEndless {
		mode = arcadeTraining
	}
	g.practiceMode = mode
	if !validPracticeEnemy(g.practiceEnemy) {
		g.practiceEnemy = practiceEnemyKinds[0]
	}
	g.practiceOpen = true
	g.snd.uiClick(g.muted)
}

func (g *nightGame) closePractice() {
	if !g.practiceOpen {
		return
	}
	g.practiceOpen = false
	g.snd.uiClick(g.muted)
}

func (g *nightGame) practiceEnemyIndex() int {
	for i, kind := range practiceEnemyKinds {
		if kind == g.practiceEnemy {
			return i
		}
	}
	return 0
}

func (g *nightGame) targetAtPractice(x, y float64) uiTarget {
	inRect := func(r boxRect) bool { return r.contains(x, y) }
	if inRect(practiceCloseRect()) {
		return uiTarget{kind: targetPracticeClose}
	}
	for i := 0; i < 3; i++ {
		if inRect(practiceModeRect(i)) {
			return uiTarget{kind: targetPracticeMode, index: int16(i)}
		}
	}
	if g.practiceMode == arcadeTraining {
		for i := range practiceEnemyKinds {
			if inRect(practiceEnemyRect(i)) {
				return uiTarget{kind: targetPracticeEnemy, index: int16(i)}
			}
		}
	}
	if inRect(practiceStartRect()) {
		return uiTarget{kind: targetPracticeStart}
	}
	return uiTarget{}
}

func (g *nightGame) handlePracticeTarget(t uiTarget) {
	if !g.practiceOpen {
		return
	}
	switch t.kind {
	case targetPracticeClose:
		g.closePractice()
	case targetPracticeMode:
		if t.index == 0 {
			g.practiceMode = arcadeTraining
		} else if t.index == 1 {
			g.practiceMode = arcadeBossRush
		} else if t.index == 2 {
			g.practiceMode = arcadeEndless
		}
		g.snd.uiClick(g.muted)
	case targetPracticeEnemy:
		idx := int(t.index)
		if idx >= 0 && idx < len(practiceEnemyKinds) {
			g.practiceEnemy = practiceEnemyKinds[idx]
			g.snd.uiClick(g.muted)
		}
	case targetPracticeStart:
		g.startPractice()
	}
}

func (g *nightGame) startPractice() {
	var ok bool
	if g.practiceMode == arcadeBossRush {
		ok = g.w.BeginBossRush()
	} else if g.practiceMode == arcadeEndless {
		ok = g.w.BeginEndless()
	} else {
		ok = g.w.BeginTraining(g.practiceEnemy)
	}
	if !ok {
		return
	}
	g.resetReplayCapture()
	g.practiceOpen = false
	g.aim = aimKeyboard
	g.tutorialActive = false
	g.snd.uiConfirm(g.muted)
}

func (g *nightGame) updatePracticeInput(in *game.Input, focused bool, leftClick bool, clickedTarget uiTarget) {
	if !focused {
		return
	}
	if in.Pressed(ui.KeyEscape) {
		g.closePractice()
		return
	}
	if in.Pressed(ui.Key1) {
		g.practiceMode = arcadeTraining
		g.snd.uiClick(g.muted)
	}
	if in.Pressed(ui.Key2) {
		g.practiceMode = arcadeBossRush
		g.snd.uiClick(g.muted)
	}
	if in.Pressed(ui.Key3) {
		g.practiceMode = arcadeEndless
		g.snd.uiClick(g.muted)
	}
	if g.practiceMode == arcadeTraining {
		if in.Pressed(ui.KeyLeft) || in.Pressed(ui.KeyA) || in.Pressed(ui.KeyUp) || in.Pressed(ui.KeyW) {
			idx := (g.practiceEnemyIndex() + len(practiceEnemyKinds) - 1) % len(practiceEnemyKinds)
			g.practiceEnemy = practiceEnemyKinds[idx]
			g.snd.uiClick(g.muted)
		}
		if in.Pressed(ui.KeyRight) || in.Pressed(ui.KeyD) || in.Pressed(ui.KeyDown) || in.Pressed(ui.KeyS) {
			idx := (g.practiceEnemyIndex() + 1) % len(practiceEnemyKinds)
			g.practiceEnemy = practiceEnemyKinds[idx]
			g.snd.uiClick(g.muted)
		}
	}
	if in.Pressed(ui.KeyEnter) || in.Pressed(ui.KeySpace) {
		g.startPractice()
		return
	}
	if leftClick && g.hasPointer {
		g.handlePracticeTarget(clickedTarget)
	}
}

func practiceAccent(kind enemyKind) ui.Color {
	if enemySpecFor(kind).isBoss {
		return ui.RGB(225, 130, 236)
	}
	if enemySpecFor(kind).barTone == hpBarAmber {
		return cGold
	}
	return uiSpirit
}

func (g *nightGame) drawPracticeScreen(pt *ui.Painter) {
	panel := practicePanelRect()
	drawOverlayFrame(pt, panel)
	textLeftMid(pt, 166, 82, ui.Span{Text: "试炼场", Size: 30, Weight: 800, Color: uiPaper, LetterSpacing: 4, Font: fontSerif}, true)
	textLeftMid(pt, 166, 118, ui.Span{Text: "沿用当前配装  ·  练习不消耗资源，也不计入主线成绩和奖励", Size: 15, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
	ch, cp := g.ui.hoverOf(uiTarget{kind: targetPracticeClose})
	drawSecondaryButton(pt, practiceCloseRect(), "返回", "Esc", ch, cp, 0, cGold)

	modeNames := [3]string{"训练场", "Boss 连战", "无尽守夜"}
	modeSubs := [3]string{"自选敌人 · 无限刷新", "吞光魇 → 玄冥灯主", "逐波增强 · 每三波择印"}
	for i := range modeNames {
		r := practiceModeRect(i)
		t := uiTarget{kind: targetPracticeMode, index: int16(i)}
		hv, _ := g.ui.hoverOf(t)
		selected := g.practiceMode == [3]arcadeMode{arcadeTraining, arcadeBossRush, arcadeEndless}[i]
		acc := cGold
		if i == 1 {
			acc = ui.RGB(225, 130, 236)
		} else if i == 2 {
			acc = uiSpirit
		}
		tone := panelHollow
		if selected {
			tone = panelRaised
		}
		drawPanel(pt, r, 12, tone, acc, effHoverFocus(hv, boolToFloat(selected)))
		if selected {
			drawStar(pt, r.x+20, r.y+r.h/2, 10, cGold)
			drawStar(pt, r.x+r.w-20, r.y+r.h/2, 10, cGold)
		}
		labelMid(pt, r.x+r.w/2, r.y+20, ui.Span{Text: modeNames[i], Size: 18, Weight: 800, Color: uiPaper, Font: fontSans})
		labelMid(pt, r.x+r.w/2, r.y+45, ui.Span{Text: modeSubs[i], Size: 14, Weight: 500, Color: acc, Font: fontSans})
	}

	if g.practiceMode == arcadeTraining {
		drawChapterMark(pt, 640, 226, "选择训练目标", 16, cGold)
		for i, kind := range practiceEnemyKinds {
			r := practiceEnemyRect(i)
			t := uiTarget{kind: targetPracticeEnemy, index: int16(i)}
			hv, _ := g.ui.hoverOf(t)
			selected := kind == g.practiceEnemy
			acc := practiceAccent(kind)
			drawPanel(pt, r, 12, panelHollow, acc, effHoverFocus(hv, boolToFloat(selected)))
			bm := g.enemyBitmap(&enemy{kind: kind})
			drawLancet(pt, r.x+44, r.y+12, 31, r.y+85, acc.Alpha(.63), 1)
			drawBitmapAlpha(pt, bm, boxRect{r.x + 12, r.y + 24, 64, 64}, 1)
			if selected {
				drawStar(pt, r.x+r.w-16, r.y+14, 8, uiLamp)
			}
			textLeftMid(pt, r.x+84, r.y+35, ui.Span{Text: enemySpecFor(kind).name, Size: 17, Weight: 800, Color: uiPaper, Font: fontSans}, false)
			sub := "普通目标"
			if enemySpecFor(kind).isBoss {
				sub = fmt.Sprintf("首领 · %d HP", enemySpecFor(kind).hp)
			} else {
				sub = fmt.Sprintf("敌人 · %d HP", enemySpecFor(kind).hp)
			}
			textLeftMid(pt, r.x+84, r.y+64, ui.Span{Text: sub, Size: 14, Weight: 500, Color: acc, Font: fontSans}, false)
		}
	} else if g.practiceMode == arcadeBossRush {
		drawChapterMark(pt, 640, 235, "双首连战", 16, cGold)
		for i, kind := range bossRushKinds {
			x := 451 + 378*float64(i)
			drawLancet(pt, x, 282, 83, 424, uiBrass, 1.3)
			drawBitmapAlpha(pt, g.enemyBitmap(&enemy{kind: kind}), boxRect{x - 72, 294, 144, 144}, 1)
			labelMid(pt, x, 456, ui.Span{Text: "第" + ordinal(i+1) + "轮  ·  " + enemySpecFor(kind).name, Size: 21, Weight: 800, Color: uiPaper, Font: fontSerif})
		}
		drawKnot(pt, 640, 372, 32, uiLamp)
		labelMid(pt, 640, 514, ui.Span{Text: "连续击败两位首领，轮次之间自动回复灯命", Size: 16, Weight: 600, Color: uiPaperDim, Font: fontSans})
	} else {
		drawChapterMark(pt, 640, 235, stageDefs[len(stageDefs)-1].name, 16, cGold)
		for i, info := range [3][2]string{
			{"每波结束", fmt.Sprintf("回复 %.0f%% 灯命", endlessHealFraction*100)}, {"每三波", "选择一次灯印强化"}, {"每五波", "两位首领交替出现"},
		} {
			x := 320 + 320*float64(i)
			drawLancet(pt, x, 288, 86, 428, uiBrass, 1.2)
			drawRuneGlyph(pt, x, 356, 55, []upgradeKind{upEnergy, upQte, upEdge}[i], uiLamp)
			labelMid(pt, x, 415, ui.Span{Text: info[0], Size: 20, Weight: 800, Color: uiPaper, Font: fontSerif})
			labelMid(pt, x, 458, ui.Span{Text: info[1], Size: 16, Weight: 600, Color: uiLamp, Font: fontSans})
		}
		labelMid(pt, 640, 514, ui.Span{Text: "妖潮越来越密，敌人的生命与伤害也会随波次上升", Size: 16, Weight: 600, Color: uiPaperDim, Font: fontSans})
	}

	start := practiceStartRect()
	hv, hp := g.ui.hoverOf(uiTarget{kind: targetPracticeStart})
	label := "进入训练场"
	if g.practiceMode == arcadeBossRush {
		label = "开始 Boss 连战"
	} else if g.practiceMode == arcadeEndless {
		label = "开始无尽守夜"
	}
	drawPrimaryButton(pt, start, label, "Enter", hv, hp, 0, false, g.art.uiCrest, g.ambientTime(), g.ui.reduced)
	footer := "当前配装 · " + heroDefs[g.w.loadout.hero].name + " · " + weaponDefs[g.w.loadout.weapon].name + " · 1/2/3 切换模式 · Esc 返回"
	labelMid(pt, 640, 650, ui.Span{Text: fitText(pt, footer, 13, 500, 900), Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans})
}

func boolToFloat(v bool) float64 {
	if v {
		return 1
	}
	return 0
}
