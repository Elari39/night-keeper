package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// recordsTileAccents color the eight lifetime-stat tiles on the 灯录 screen.
var recordsTileAccents = [8]ui.Color{cGold, uiJade, uiSpirit, uiLamp, uiGoldSoft, uiSpirit, uiJade, cGold}

// recordsAchievementAccents color-code the seven badges by theme.
var recordsAchievementAccents = [7]ui.Color{cGold, uiJade, uiLamp, uiSpirit, uiGoldSoft, uiSpirit, uiGoldSoft}

// drawRecordsScreen paints the 灯录 (records) overlay opened from the title
// screen: headline counters, the lifetime ledger and seven derived badges.
func (g *nightGame) drawRecordsScreen(pt *ui.Painter) {
	var st profileStats
	if g.prof != nil {
		st = g.prof.statsSnapshot()
	}
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(4, 8, 21, 0.86), 0)
	glow(pt, 640, 24, 420, uiLamp, 0.10)
	drawPanel(pt, recordsPanelRect(), 18, panelRaised, cGold, 0)

	// Header with title, subtitle, unlock tally and return button.
	subtitle := "守夜人的战绩与印记 · 随每次守夜自动记录"
	subColor := uiPaperDim
	if hint := g.saveWarningHint(); hint != "" {
		subtitle = hint
		subColor = uiDanger
	}
	textLeft(pt, 186, 58, ui.Span{Text: "灯录", Size: 38, Weight: 800, Color: uiPaper, Font: fontSerif, LetterSpacing: 6}, true)
	textLeftMid(pt, 314, 86, ui.Span{Text: subtitle, Size: 15, Weight: 500, Color: subColor, Font: fontSans}, false)
	unlocked := g.litCountView(st)
	textRightMid(pt, 922, 78, ui.Span{Text: fmt.Sprintf("印记 %d / %d", unlocked, len(achievementDefs)), Size: 16, Weight: 700, Color: cGold, Font: fontSans})
	closeHover, closePressed := g.ui.hoverOf(uiTarget{kind: targetRecordsClose})
	drawSecondaryButton(pt, recordsCloseRect(), "返回", "Esc", closeHover, closePressed, 0, cGold)

	// Lifetime ledger: two rows of four stat tiles.
	stageValue := "—"
	if st.BestStage > 0 {
		stageValue = fmt.Sprintf("%d/%d", st.BestStage, len(stageDefs))
	}
	values := [8]string{
		fmt.Sprintf("%d", st.Runs),
		fmt.Sprintf("%d", st.Wins),
		stageValue,
		formatProfileTime(st.BestTime),
		fmt.Sprintf("%d", st.TotalKills),
		fmt.Sprintf("%d", st.TotalQtes),
		fmt.Sprintf("%d", st.NoHitStages),
		formatProfileTime(st.TotalSeconds),
	}
	captions := [8]string{"守夜次数", "通关次数", "最深抵达", "最快通关", "累计击杀", "完美闪避", "无伤关卡", "累计守夜"}
	for i := 0; i < 8; i++ {
		col, row := i%4, i/4
		x := 186 + float64(col)*228
		y := 122 + float64(row)*76
		drawStatTile(pt, x, y, 216, 66, values[i], captions[i], recordsTileAccents[i], 0)
	}

	// Badge section header and paginated cards (8 per page -> 2x4 slots fit
	// above the pager/footer band; 7 current badges render on one page).
	textLeftMid(pt, 186, 282, ui.Span{Text: "夜行印记", Size: 18, Weight: 700, Color: uiPaper, Font: fontSans, LetterSpacing: 2}, false)
	textRightMid(pt, 1094, 282, ui.Span{Text: fmt.Sprintf("已点亮 %d / %d", unlocked, len(achievementDefs)), Size: 14, Weight: 600, Color: cGold, Font: fontSans})
	start, end := pagedBounds(len(achievementDefs), g.recordsPage, recordsPageSize)
	for slot, idx := 0, start; idx < end; slot, idx = slot+1, idx+1 {
		drawAchievementCardState(pt, achievementCardRect(slot), achievementDefs[idx], st, idx, g.achievementLitView(achievementDefs[idx], st))
	}

	backWord := "标题"
	if g.recordsReturnToPause {
		backWord = "暂停"
	}
	if pages := g.recordsPageCount(); pages > 1 {
		g.drawRecordsPageButton(pt, recordsPrevPageRect(), "‹", uiTarget{kind: targetRecordsPrevPage})
		g.drawRecordsPageButton(pt, recordsNextPageRect(), "›", uiTarget{kind: targetRecordsNextPage})
		curPage := min(pages, max(1, start/recordsPageSize+1))
		labelMid(pt, 640, 602, ui.Span{
			Text: fmt.Sprintf("%d / %d", curPage, pages), Size: 13, Weight: 700, Color: cGold, Font: fontSans,
		})
		labelMid(pt, 640, 644, ui.Span{
			Text: "←/→ 翻页 · Esc / L / Enter 或点击其他处返回" + backWord, Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans,
		})
		return
	}

	labelMid(pt, 640, 628, ui.Span{Text: "Enter / Esc / L 或点击任意处返回" + backWord, Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans})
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
	textLeftMid(pt, r.x+66, r.y+43, ui.Span{Text: def.Desc, Size: 13, Weight: 500, Color: descCol, Font: fontSans}, false)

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
