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
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(3, 7, 18, 0.88), 0)
	panel := practicePanelRect()
	drawPanel(pt, panel, 24, panelRaised, cGold, 0)
	glow(pt, 640, 70, 340, cGold, 0.08)
	textLeft(pt, 166, 64, ui.Span{Text: "训练场 · Boss 连战 · 无尽守夜", Size: 30, Weight: 800, Color: uiPaper, LetterSpacing: 2, Font: fontSerif}, true)
	textLeftMid(pt, 166, 104, ui.Span{
		Text: "使用当前整备进入无奖励练习 · 训练靶自动刷新 · 连战挑战两位首领 · 无尽模式逐波增强并定期提供灯印强化",
		Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans,
	}, false)
	ch, cp := g.ui.hoverOf(uiTarget{kind: targetPracticeClose})
	drawSecondaryButton(pt, practiceCloseRect(), "返回", "Esc", ch, cp, 0, cGold)

	modeNames := [3]string{"训练场", "Boss 连战", "无尽守夜"}
	modeSubs := [3]string{"自选敌人 · 无限刷新", "吞光魇 → 玄冥灯主", "逐波增强 · 每三波择印"}
	for i := range modeNames {
		r := practiceModeRect(i)
		t := uiTarget{kind: targetPracticeMode, index: int16(i)}
		hv, _ := g.ui.hoverOf(t)
		selected := (i == 0 && g.practiceMode == arcadeTraining) || (i == 1 && g.practiceMode == arcadeBossRush)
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
		labelMid(pt, r.x+r.w/2, r.y+22, ui.Span{Text: modeNames[i], Size: 18, Weight: 800, Color: uiPaper, Font: fontSans})
		labelMid(pt, r.x+r.w/2, r.y+43, ui.Span{Text: modeSubs[i], Size: 12, Weight: 500, Color: acc, Font: fontSans})
	}

	if g.practiceMode == arcadeTraining {
		labelMid(pt, 640, 220, ui.Span{Text: "选择训练目标", Size: 16, Weight: 700, Color: cGold, Font: fontSans})
		for i, kind := range practiceEnemyKinds {
			r := practiceEnemyRect(i)
			t := uiTarget{kind: targetPracticeEnemy, index: int16(i)}
			hv, _ := g.ui.hoverOf(t)
			selected := kind == g.practiceEnemy
			acc := practiceAccent(kind)
			drawPanel(pt, r, 12, panelHollow, acc, effHoverFocus(hv, boolToFloat(selected)))
			fillCircle(pt, r.x+34, r.y+50, 21, acc.Alpha(0.12))
			strokeCircle(pt, r.x+34, r.y+50, 21, 1.4, acc.Alpha(0.60))
			glyph := "妖"
			if enemySpecFor(kind).isBoss {
				glyph = "主"
			}
			labelMid(pt, r.x+34, r.y+50, ui.Span{Text: glyph, Size: 18, Weight: 800, Color: acc, Font: fontSerif})
			textLeftMid(pt, r.x+68, r.y+35, ui.Span{Text: enemySpecFor(kind).name, Size: 17, Weight: 800, Color: uiPaper, Font: fontSans}, false)
			sub := "普通目标"
			if enemySpecFor(kind).isBoss {
				sub = fmt.Sprintf("首领 · %d HP", enemySpecFor(kind).hp)
			} else {
				sub = fmt.Sprintf("敌人 · %d HP", enemySpecFor(kind).hp)
			}
			textLeftMid(pt, r.x+68, r.y+64, ui.Span{Text: sub, Size: 12, Weight: 500, Color: acc, Font: fontSans}, false)
		}
	} else if g.practiceMode == arcadeBossRush {
		labelMid(pt, 640, 280, ui.Span{Text: "首领会在每轮结束后自动回复灯命，保留当前灯印和绝技节奏", Size: 17, Weight: 600, Color: uiPaper, Font: fontSans})
		labelMid(pt, 640, 326, ui.Span{Text: "第一轮 · 吞光魇", Size: 22, Weight: 800, Color: ui.RGB(225, 130, 236), Font: fontSerif})
		labelMid(pt, 640, 370, ui.Span{Text: "↓", Size: 28, Weight: 800, Color: cGold, Font: fontSans})
		labelMid(pt, 640, 414, ui.Span{Text: "第二轮 · 玄冥灯主", Size: 22, Weight: 800, Color: cGold, Font: fontSerif})
		labelMid(pt, 640, 466, ui.Span{Text: "不计入普通最佳时间、每日首胜或局外奖励", Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans})
	} else {
		labelMid(pt, 640, 280, ui.Span{Text: "在永夜灯冢连续守住越来越密的妖潮，第五波起每五波交替出现首领", Size: 17, Weight: 600, Color: uiPaper, Font: fontSans})
		labelMid(pt, 640, 332, ui.Span{Text: "每三波可选择一次灯印强化，波次之间回复少量灯命", Size: 20, Weight: 800, Color: uiSpirit, Font: fontSerif})
		labelMid(pt, 640, 388, ui.Span{Text: "敌人生命与伤害随波次上升 · 不计入普通最佳时间、每日首胜或局外奖励", Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans})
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
