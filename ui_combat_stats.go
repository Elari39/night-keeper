package main

import (
	"fmt"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

func (g *nightGame) openCombatStats() {
	if g.w.state != stateBattle || !g.w.paused {
		return
	}
	g.practiceOpen = false
	g.recordsOpen = false
	g.settingsOpen = false
	g.runeGridOpen = false
	g.talentsOpen = false
	g.challengeOpen = false
	g.combatStatsOpen = true
	g.snd.uiClick(g.muted)
}

func (g *nightGame) closeCombatStats() {
	if !g.combatStatsOpen {
		return
	}
	g.combatStatsOpen = false
	g.snd.uiClick(g.muted)
}

func (g *nightGame) updateCombatStatsInput(in *game.Input, focused bool, leftClick bool, clickedTarget uiTarget) {
	if !focused {
		return
	}
	if in.Pressed(ui.KeyEscape) || in.Pressed(ui.KeyI) {
		g.closeCombatStats()
		return
	}
	if leftClick && g.hasPointer && clickedTarget.kind == targetCombatStatsClose {
		g.closeCombatStats()
	}
}

func combatStatValue(name, value string, accent ui.Color) [3]string {
	return [3]string{name, value, ""}
}

func (g *nightGame) drawCombatStatsScreen(pt *ui.Painter) {
	w := g.w
	s := w.stats()
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(2, 5, 14, 0.82), 0)
	panel := combatStatsPanelRect()
	drawPanel(pt, panel, 24, panelRaised, cGold, 0)
	glow(pt, 640, 74, 360, cGold, 0.08)
	textLeft(pt, panel.x+34, panel.y+28, ui.Span{Text: "战斗属性", Size: 30, Weight: 800, Color: uiPaper, LetterSpacing: 2, Font: fontSerif}, true)
	textLeftMid(pt, panel.x+34, panel.y+72, ui.Span{
		Text: "实时读取当前英雄、灯器、灯印、共鸣与奇遇效果 · 数值在下一次攻击或闪步前生效",
		Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans,
	}, false)
	ch, cp := g.ui.hoverOf(uiTarget{kind: targetCombatStatsClose})
	drawSecondaryButton(pt, combatStatsCloseRect(), "返回", "Esc", ch, cp, 0, cGold)

	left := [][3]string{
		{"主武伤害", fmt.Sprintf("×%.2f", s.primaryDamageMul), "普通攻击最终倍率"},
		{"出手间隔", fmt.Sprintf("×%.2f", s.primaryCadenceMul), "越低越快"},
		{"暴击率", fmt.Sprintf("%.1f%%", s.critChance*100), "暴击伤害 ×1.5"},
		{"主武射程", fmt.Sprintf("×%.2f", s.primaryRangeMul), "近战范围 / 弹体半径"},
		{"绝技伤害", fmt.Sprintf("×%.2f", s.ultDamageMul), "灯能蓄满后释放"},
		{"绝技范围", fmt.Sprintf("×%.2f", s.ultSizeMul), "范围型绝技半径"},
	}
	right := [][3]string{
		{"灯命上限", fmt.Sprintf("%d", s.maxHP), "当前生命"},
		{"承伤倍率", fmt.Sprintf("×%.2f", s.damageTakenMul), "越低越耐打"},
		{"移速倍率", fmt.Sprintf("×%.2f", s.moveMul), "基础移动速度"},
		{"闪步冷却", fmt.Sprintf("%.2fs", w.dashCooldown()), "当前冷却完成后可用"},
		{"完美闪避窗", fmt.Sprintf("%.2fs", s.qteWindow), "触发迟滞与相关效果"},
		{"击杀回血", fmt.Sprintf("%d", s.killHeal), "每次普通击杀"},
	}
	for col, rows := range [2][][3]string{left, right} {
		x := panel.x + 34 + float64(col)*454
		textLeftMid(pt, x, panel.y+116, ui.Span{Text: [2]string{"输出与绝技", "生存与机动"}[col], Size: 16, Weight: 700, Color: cGold, Font: fontSans}, false)
		for i, row := range rows {
			r := boxRect{x: x, y: panel.y + 138 + float64(i)*58, w: 418, h: 48}
			drawPanel(pt, r, 10, panelHollow, uiGoldSoft, 0)
			textLeftMid(pt, r.x+14, r.y+16, ui.Span{Text: row[0], Size: 14, Weight: 700, Color: uiPaper, Font: fontSans}, false)
			textRightMid(pt, r.x+r.w-14, r.y+16, ui.Span{Text: row[1], Size: 16, Weight: 800, Color: cGoldSoft, Font: fontSans})
			textLeftMid(pt, r.x+14, r.y+36, ui.Span{Text: row[2], Size: 11, Weight: 500, Color: uiPaperFade, Font: fontSans}, false)
		}
	}

	bottom := boxRect{x: panel.x + 34, y: panel.y + 502, w: panel.w - 68, h: 72}
	drawPanel(pt, bottom, 12, panelHollow, uiSpirit, 0)
	textLeftMid(pt, bottom.x+16, bottom.y+20, ui.Span{Text: "构筑状态", Size: 14, Weight: 700, Color: cGold, Font: fontSans}, false)
	res := resonanceLabel(s.resonances)
	if res == "" {
		res = "暂无共鸣"
	}
	line := fmt.Sprintf("%s · %s · %s", heroDefs[w.loadout.hero].name, w.weaponLabel(), res)
	textLeftMid(pt, bottom.x+16, bottom.y+46, ui.Span{Text: fitText(pt, line, 13, 600, bottom.w-32), Size: 13, Weight: 600, Color: uiPaperDim, Font: fontSans}, false)
	if w.evolved() {
		textRightMid(pt, bottom.x+bottom.w-16, bottom.y+20, ui.Span{Text: "武器已进化", Size: 13, Weight: 700, Color: uiLamp, Font: fontSans})
	}
	labelMid(pt, 640, 650, ui.Span{Text: "暂停期间打开 · Esc / I 返回战场", Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans})
}
