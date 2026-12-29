package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// recordsTileAccents color the eight lifetime-stat chips on the 灯录 screen.
var recordsTileAccents = [8]ui.Color{cGold, uiJade, uiSpirit, uiLamp, uiGoldSoft, uiSpirit, uiJade, cGold}

// recordsAchievementAccents color-code badges by theme (indexed modulo length).
var recordsAchievementAccents = [7]ui.Color{cGold, uiJade, uiLamp, uiSpirit, uiGoldSoft, uiSpirit, uiGoldSoft}

// drawRecordsScreen paints the 灯录 Hub overlay shell (header, 4 tabs, active tab
// body, pagination and footer). Closing contract stays in game.go: Esc / L /
// Enter / Space or clicking a non-interactive area returns to origin.
func (g *nightGame) drawRecordsScreen(pt *ui.Painter) {
	var st profileStats
	if g.prof != nil {
		st = g.prof.statsSnapshot()
	}
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(4, 8, 21, 0.86), 0)
	glow(pt, 640, 24, 420, uiLamp, 0.10)
	drawPanel(pt, recordsPanelRect(), 18, panelRaised, cGold, 0)

	subtitle := "守夜人的战绩、印记、专精与图鉴 · 自动随每次守夜记录"
	subColor := uiPaperDim
	if hint := g.saveWarningHint(); hint != "" {
		subtitle = hint
		subColor = uiDanger
	}
	textLeft(pt, 186, 56, ui.Span{Text: "灯录", Size: 36, Weight: 800, Color: uiPaper, Font: fontSerif, LetterSpacing: 6}, true)
	textLeftMid(pt, 300, 88, ui.Span{Text: subtitle, Size: 14, Weight: 500, Color: subColor, Font: fontSans}, false)
	unlocked := g.litCountView(st)
	textRightMid(pt, 922, 78, ui.Span{Text: fmt.Sprintf("印记 %d / %d", unlocked, len(achievementDefs)), Size: 15, Weight: 700, Color: cGold, Font: fontSans})
	closeHover, closePressed := g.ui.hoverOf(uiTarget{kind: targetRecordsClose})
	drawSecondaryButton(pt, recordsCloseRect(), "返回", "Esc", closeHover, closePressed, 0, cGold)

	// 4-tab bar (mouse or 1-4 / Q-E).
	names := [recordsTabCount]string{"印记成就", "最近对局", "灯器专精", "夜行图鉴"}
	for i := 0; i < recordsTabCount; i++ {
		r := recordsTabRect(i)
		t := uiTarget{kind: targetRecordsTab, index: int16(i)}
		hv, _ := g.ui.hoverOf(t)
		active := g.recordsTab == i
		if active {
			drawPanel(pt, r, 9, panelRaised, cGold, 0.8)
			pt.Fill(ur(r.x+10, r.y+r.h-4, r.w-20, 3), cGold.Alpha(0.9), 1.5)
		} else {
			drawPanel(pt, r, 9, panelHollow, uiPaperFade, effHoverFocus(hv, 0))
		}
		col := uiPaperDim
		if active {
			col = cGold
		}
		labelMid(pt, r.x+r.w/2, r.y+r.h/2+0.5, ui.Span{Text: names[i], Size: 15, Weight: 700, Color: col, Font: fontSans})
	}

	switch g.recordsTab {
	case recordsTabAchievements:
		g.drawRecordsAchievementsTab(pt, st, unlocked)
	case recordsTabRecent:
		g.drawRecordsRecentTab(pt)
	case recordsTabMastery:
		g.drawRecordsMasteryTab(pt)
	case recordsTabCodex:
		g.drawCodexTab(pt)
	}

	backWord := "标题"
	if g.recordsReturnToPause {
		backWord = "暂停"
	}
	if pages := g.recordsPageCount(); pages > 1 {
		g.drawRecordsPageButton(pt, recordsPrevPageRect(), "‹", uiTarget{kind: targetRecordsPrevPage})
		g.drawRecordsPageButton(pt, recordsNextPageRect(), "›", uiTarget{kind: targetRecordsNextPage})
		labelMid(pt, 640, 602, ui.Span{
			Text: fmt.Sprintf("%d / %d", min(pages, max(1, g.recordsPage+1)), pages), Size: 13, Weight: 700, Color: cGold, Font: fontSans,
		})
		labelMid(pt, 640, 642, ui.Span{
			Text: fitText(pt, "1–4 页签 · ←/→ 翻页 · Esc / L / Enter 或点击空白处返回"+backWord, 12, 500, 760), Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans,
		})
		return
	}
	labelMid(pt, 640, 628, ui.Span{
		Text: fitText(pt, "1–4 或 Q/E 切换页签 · Esc / L / Enter / Space 或点击空白处返回"+backWord, 12, 500, 780), Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans,
	})
}

func (g *nightGame) drawRecordsPageButton(pt *ui.Painter, r boxRect, glyph string, target uiTarget) {
	hv, _ := g.ui.hoverOf(target)
	drawPanel(pt, r, 8, panelHollow, cGold, hv)
	labelMid(pt, r.x+r.w/2, r.y+r.h/2+1, ui.Span{
		Text: glyph, Size: 18, Weight: 700, Color: cGold, Font: fontSans,
	})
}

func drawAchievementCard(pt *ui.Painter, r boxRect, def achievementDef, st profileStats, index int) {
	drawAchievementCardState(pt, r, def, st, index, achievementUnlocked(def, st))
}

func (g *nightGame) litCountView(st profileStats) int {
	if g.prof != nil {
		return g.prof.litCount()
	}
	return unlockedAchievementCount(st)
}

func (g *nightGame) achievementLitView(def achievementDef, st profileStats) bool {
	if g.prof != nil {
		return g.prof.isAchievementLit(def.ID)
	}
	return achievementUnlocked(def, st)
}

func drawAchievementCardState(pt *ui.Painter, r boxRect, def achievementDef, st profileStats, index int, done bool) {
	accent := ui.RGB(128, 140, 166)
	if done {
		accent = recordsAchievementAccents[index%len(recordsAchievementAccents)]
	}
	drawPanel(pt, r, 12, panelHollow, accent, 0)

	cx, cy := r.x+34, r.y+r.h/2
	if done {
		glow(pt, cx, cy, 24, accent, 0.24)
		pt.Fill(ur(cx-19, cy-19, 38, 38), ui.RGBA(255, 246, 228, 0.06), 19)
		strokeCircle(pt, cx, cy, 19, 1.6, accent.Alpha(0.85))
		labelMid(pt, cx, cy, ui.Span{Text: def.Glyph, Size: 18, Weight: 800, Color: accent, Font: fontSerif})
	} else {
		pt.Fill(ur(cx-19, cy-19, 38, 38), ui.RGBA(16, 26, 48, 0.85), 19)
		strokeCircle(pt, cx, cy, 19, 1.2, ui.RGBA(120, 136, 166, 0.38))
		labelMid(pt, cx, cy, ui.Span{Text: def.Glyph, Size: 18, Weight: 800, Color: uiPaperFade.Alpha(0.62), Font: fontSerif})
	}

	nameCol := uiPaperDim
	descCol := uiPaperFade
	if done {
		nameCol = uiPaper
		descCol = uiPaperDim
	}
	textLeftMid(pt, r.x+66, r.y+20, ui.Span{Text: def.Name, Size: 18, Weight: 700, Color: nameCol, Font: fontSans, LetterSpacing: 1}, false)
	textLeftMid(pt, r.x+66, r.y+43, ui.Span{Text: fitText(pt, def.Desc, 13, 500, r.w-170), Size: 13, Weight: 500, Color: descCol, Font: fontSans}, false)

	if done {
		drawTagChip(pt, r.x+r.w-84, r.y+16, 66, 30, "已达成", 13, accent)
	} else {
		textRightMid(pt, r.x+r.w-18, r.y+31, ui.Span{Text: achievementProgressText(def, st), Size: 13, Weight: 600, Color: uiPaperFade, Font: fontSans})
	}
}

// achievementProgressText renders the right-hand status of a locked badge.
func achievementProgressText(def achievementDef, st profileStats) string {
	if def.ID == "swift-victory" {
		if st.BestTime > 0 {
			return "最佳 " + formatProfileTime(st.BestTime)
		}
		return "尚未通关"
	}
	cur := def.Current(st)
	if cur > def.Goal {
		cur = def.Goal
	}
	return fmt.Sprintf("%d / %d", cur, def.Goal)
}

// formatProfileTime renders seconds as mm:ss (or h:mm:ss), with an em dash for
// "no result yet".
func formatProfileTime(sec float64) string {
	if sec <= 0 || math.IsNaN(sec) || math.IsInf(sec, 0) {
		return "—"
	}
	total := int(math.Round(sec))
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}
