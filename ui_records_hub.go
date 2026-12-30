package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// ui_records_hub.go renders the Achievements (Tab 0), Recent Runs (Tab 1) and
// Mastery (Tab 2) tabs of the 灯录 Hub and owns the tab/page/selection helpers.

const (
	recordsTabAchievements = 0
	recordsTabRecent       = 1
	recordsTabMastery      = 2
	recordsTabCodex        = 3
)

func (g *nightGame) recordsRecentCount() int {
	if g.prof == nil {
		return 0
	}
	return g.prof.recentRunsCount()
}

func (g *nightGame) recordsInteractiveTarget(t uiTarget) bool {
	switch t.kind {
	case targetRecordsClose, targetRecordsPrevPage, targetRecordsNextPage,
		targetRecordsTab, targetRunSelect, targetCodexCat, targetCodexSelect, targetRunReuse:
		return true
	default:
		return false
	}
}

func (g *nightGame) setRecordsTab(tab int) {
	if tab < 0 || tab >= recordsTabCount || g.recordsTab == tab {
		return
	}
	g.recordsTab = tab
	g.recordsPage = 0
	if tab == recordsTabRecent {
		g.runSel = 0
	}
	if tab == recordsTabCodex {
		g.codexSel = 0
	}
	g.snd.uiClick(g.muted)
}

func (g *nightGame) cycleRecordsTab(dir int) {
	next := ((g.recordsTab+dir)%recordsTabCount + recordsTabCount) % recordsTabCount
	g.setRecordsTab(next)
}

func (g *nightGame) setCodexCategory(cat int) {
	if cat < 0 || cat >= 3 {
		return
	}
	if g.codexCat == cat {
		return
	}
	g.codexCat = cat
	g.recordsPage = 0
	g.codexSel = 0
	g.snd.uiClick(g.muted)
}

func (g *nightGame) cycleCodexCategory(dir int) {
	g.setCodexCategory(((g.codexCat+dir)%3 + 3) % 3)
}

func (g *nightGame) selectRunIndex(idx int) {
	n := g.recordsRecentCount()
	if n == 0 {
		g.runSel = 0
		g.recordsPage = 0
		return
	}
	idx = max(0, min(n-1, idx))
	g.runSel = idx
	g.recordsPage = idx / runListPageSize
}

func (g *nightGame) selectCodexIndex(idx int) {
	n := g.codexItemCount()
	if n == 0 {
		g.codexSel = 0
		g.recordsPage = 0
		return
	}
	idx = max(0, min(n-1, idx))
	g.codexSel = idx
	g.recordsPage = idx / codexPageSize
}

func (g *nightGame) moveRecordsListSelection(delta int) {
	switch g.recordsTab {
	case recordsTabRecent:
		before := g.runSel
		g.selectRunIndex(g.runSel + delta)
		if g.runSel != before {
			g.snd.uiClick(g.muted)
		}
	case recordsTabCodex:
		before := g.codexSel
		g.selectCodexIndex(g.codexSel + delta)
		if g.codexSel != before {
			g.snd.uiClick(g.muted)
		}
	}
}

func pagedCountOf(total, perPage int) int {
	if total <= 0 || perPage <= 0 {
		return 0
	}
	return (total + perPage - 1) / perPage
}

// recordsPageCount returns the current tab's page count (method used by
// targetAtRecordsLogical, turnRecordsPage and drawRecordsScreen).
func (g *nightGame) recordsPageCount() int {
	switch g.recordsTab {
	case recordsTabAchievements:
		return pagedCountOf(len(achievementDefs), recordsPageSize)
	case recordsTabRecent:
		return pagedCountOf(g.recordsRecentCount(), runListPageSize)
	case recordsTabMastery:
		return pagedCountOf(masterySlotCount, recordsPageSize)
	case recordsTabCodex:
		return pagedCountOf(g.codexItemCount(), codexPageSize)
	default:
		return 0
	}
}

func (g *nightGame) turnRecordsPage(dir int) {
	pages := g.recordsPageCount()
	if pages <= 1 {
		return
	}
	g.recordsPage = ((g.recordsPage+dir)%pages + pages) % pages
	// Keep list selection on the visible page for list-based tabs.
	if g.recordsTab == recordsTabRecent {
		g.runSel = min(g.recordsRecentCount()-1, g.recordsPage*runListPageSize)
	}
	if g.recordsTab == recordsTabCodex {
		g.codexSel = min(g.codexItemCount()-1, g.recordsPage*codexPageSize)
	}
	g.snd.uiClick(g.muted)
}

func (g *nightGame) drawRecordsAchievementsTab(pt *ui.Painter, st profileStats, unlocked int) {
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
	// Single row of 8 compact stat chips leaves clean air above original cards.
	const cw, gap = 108.0, 6.6
	for i := 0; i < 8; i++ {
		x := 186 + float64(i)*(cw+gap)
		r := boxRect{x: x, y: 152, w: cw, h: 50}
		drawPanel(pt, r, 10, panelHollow, recordsTileAccents[i], 0)
		labelMid(pt, x+cw/2, r.y+19, ui.Span{Text: values[i], Size: 20, Weight: 800, Color: uiPaper, Font: fontSans})
		labelMid(pt, x+cw/2, r.y+39, ui.Span{Text: captions[i], Size: 11, Weight: 500, Color: uiPaperDim, Font: fontSans})
	}
	// Secondary summary line: elite kills and shard balance.
	shards := 0
	if g.prof != nil {
		shards = g.prof.metaSnapshot().Shards
	}
	labelMid(pt, 640, 232, ui.Span{
		Text: fmt.Sprintf("精英击败 %d · 当前灯屑 %d · 已点亮印记持久保存不灭灯", st.EliteKills, shards), Size: 14, Weight: 600, Color: cGoldSoft, Font: fontSans,
	})
	labelMid(pt, 640, 266, ui.Span{
		Text: "提示：下方仅展示当前页印记；全部徽章详情与进度长期自动统计", Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans,
	})

	textLeftMid(pt, 186, 290, ui.Span{Text: "夜行印记", Size: 16, Weight: 700, Color: uiPaper, Font: fontSans, LetterSpacing: 2}, false)
	textRightMid(pt, 1094, 290, ui.Span{Text: fmt.Sprintf("已点亮 %d / %d", unlocked, len(achievementDefs)), Size: 13, Weight: 600, Color: cGold, Font: fontSans})

	start, end := pagedBounds(len(achievementDefs), g.recordsPage, recordsPageSize)
	for slot, idx := 0, start; idx < end; slot, idx = slot+1, idx+1 {
		drawAchievementCardState(pt, achievementCardRect(slot), achievementDefs[idx], st, idx, g.achievementLitView(achievementDefs[idx], st))
	}
}

func (g *nightGame) drawRecordsRecentTab(pt *ui.Painter) {
	textLeftMid(pt, 186, 160, ui.Span{Text: "最近对局（最多 20 局 · 同一轮多次失败后通关只记 1 条并记败次）", Size: 13, Weight: 600, Color: cGoldSoft, Font: fontSans}, false)

	n := g.recordsRecentCount()
	if n == 0 {
		labelMid(pt, 400, 340, ui.Span{Text: "暂无守夜对局记录", Size: 20, Weight: 700, Color: uiPaperDim, Font: fontSans})
		labelMid(pt, 400, 376, ui.Span{Text: "完成一轮守夜（通关或结束回标题）后自动记入此处", Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans})
		drawPanel(pt, codexDetailRect(), 14, panelHollow, uiGoldSoft, 0)
		labelMid(pt, 820, 370, ui.Span{Text: "对局详情将显示在这里", Size: 15, Weight: 600, Color: uiPaperFade, Font: fontSans})
		return
	}
	g.selectRunIndexClampedOnly()
	start, end := pagedBounds(n, g.recordsPage, runListPageSize)
	for slot, idx := 0, start; idx < end; slot, idx = slot+1, idx+1 {
		rec := g.prof.recentRunAt(idx)
		r := codexListRowRect(slot)
		sel := idx == g.runSel
		t := uiTarget{kind: targetRunSelect, index: int16(idx)}
		hv, _ := g.ui.hoverOf(t)
		acc := cGold
		if rec.Victory {
			acc = uiJade
		} else if rec.Defeats > 0 {
			acc = uiDanger
		} else {
			acc = uiPaperFade
		}
		drawPanel(pt, r, 10, panelHollow, acc, effHoverFocus(hv, selectionFocus(sel)))

		tag := "中途放弃"
		tagCol := uiPaperFade
		if rec.Victory {
			tag = "通关"
			tagCol = uiJade
		} else if rec.Defeats > 0 {
			tag = fmt.Sprintf("折戟×%d", rec.Defeats)
			tagCol = uiDanger
		}
		drawTagChip(pt, r.x+r.w-80, r.y+13, 68, 28, tag, 12, tagCol)
		textLeftMid(pt, r.x+14, r.y+20, ui.Span{
			Text: fitText(pt, heroDefs[rec.Hero].name+" · "+weaponDefs[rec.Weapon].name, 14, 700, 230), Size: 14, Weight: 700, Color: uiPaper, Font: fontSans,
		}, false)
		textLeftMid(pt, r.x+14, r.y+41, ui.Span{
			Text: fmt.Sprintf("第%d关 · %s · 败%d次", max(1, rec.StageReached), formatProfileTime(rec.ClearSeconds), rec.Defeats), Size: 12, Weight: 500, Color: uiPaperDim, Font: fontSans,
		}, false)
	}

	// Right detail panel for selected run.
	g.drawRunDetailCard(pt, g.prof.recentRunAt(g.runSel))
}

func (g *nightGame) selectRunIndexClampedOnly() {
	n := g.recordsRecentCount()
	if n == 0 {
		g.runSel, g.recordsPage = 0, 0
		return
	}
	if g.runSel < 0 || g.runSel >= n {
		g.runSel = max(0, min(n-1, g.runSel))
	}
	g.recordsPage = g.runSel / runListPageSize
}

func (g *nightGame) reuseSelectedRunLoadout() {
	if !g.recordsOpen || g.recordsTab != recordsTabRecent || g.recordsReturnToPause {
		return
	}
	if g.prof == nil {
		return
	}
	rec := g.prof.recentRunAt(g.runSel)
	l, ok := rec.loadoutValue()
	if !ok {
		g.noticeText = "这条旧记录没有保存配装，无法复用"
		g.noticeUntil = g.steps + 180
		return
	}
	g.closeRecords()
	g.w.ToTitle()
	g.w.loadout = l
	g.w.EnterSetup()
	g.setupSlot = 0
	g.setupWeaponPage = int(l.weapon) / weaponPageSize
	g.snd.uiConfirm(g.muted)
}

func (g *nightGame) drawRunDetailCard(pt *ui.Painter, rec runRecord) {
	r := codexDetailRect()
	acc := uiJade
	if !rec.Victory {
		acc = uiDanger
	}
	drawPanel(pt, r, 14, panelHollow, acc, 0)
	textLeftMid(pt, r.x+22, r.y+32, ui.Span{Text: heroDefs[rec.Hero].name + " · " + weaponDefs[rec.Weapon].name, Size: 22, Weight: 800, Color: uiPaper, Font: fontSerif}, false)
	resultText := "中途主动结束"
	if rec.Victory {
		resultText = "完成守夜 · 通关"
	} else if rec.Defeats > 0 {
		resultText = fmt.Sprintf("经历 %d 次阵亡后终止本轮", rec.Defeats)
	}
	drawTagChip(pt, r.x+r.w-168, r.y+20, 146, 28, resultText, 12, acc)

	modeText := "普通守夜"
	switch rec.Mode {
	case runModeAscension:
		modeText = fmt.Sprintf("进阶守夜 A%d", rec.Ascension)
	case runModeDaily:
		modeText = "每日种子挑战"
	case runModeCustom:
		modeText = "自定义种子挑战"
	}
	textLeftMid(pt, r.x+22, r.y+62, ui.Span{
		Text: fmt.Sprintf("%s  ·  最深抵达第 %d / %d 关", modeText, rec.StageReached, len(stageDefs)), Size: 14, Weight: 600, Color: cGoldSoft, Font: fontSans,
	}, false)
	if rec.SeedText != "" {
		textLeftMid(pt, r.x+22, r.y+86, ui.Span{Text: "种子码：" + rec.SeedText, Size: 13, Weight: 600, Color: uiSpirit, Font: fontSans}, false)
	}

	tiles := [6][2]string{
		{fmt.Sprintf("%d", rec.Kills), "本轮总击杀"},
		{fmt.Sprintf("%d", rec.Qtes), "完美闪避"},
		{fmt.Sprintf("%d", rec.Defeats), "真实失败次数"},
		{formatProfileTime(rec.ClearSeconds), "成功关用时和"},
		{formatProfileTime(rec.TotalSeconds), "战斗总用时"},
		{fmt.Sprintf("%d", rec.StageReached), "抵达关数"},
	}
	for i, t := range tiles {
		col, row := i%3, i/3
		x := r.x + 22 + float64(col)*168
		y := r.y + 112 + float64(row)*96
		drawStatTile(pt, x, y, 156, 78, t[0], t[1], acc, 0.4)
	}
	if rec.StageCount > 0 {
		parts := make([]string, 0, rec.StageCount)
		for i := 0; i < rec.StageCount && i < maxRecordedStages; i++ {
			part := fmt.Sprintf("%d %s", i+1, formatProfileTime(rec.StageTimes[i]))
			if rec.StageRoutes[i] != routeNone {
				part += "·" + routeName(rec.StageRoutes[i])
			}
			parts = append(parts, part)
		}
		textLeftMid(pt, r.x+22, r.y+306, ui.Span{
			Text: fitText(pt, "关卡用时  "+strings.Join(parts, "   "), 12, 600, 500), Size: 12, Weight: 600, Color: uiPaperDim, Font: fontSans,
		}, false)
	}
	_, ok := rec.loadoutValue()
	rr := recordsReuseRect()
	rh, rp := g.ui.hoverOf(uiTarget{kind: targetRunReuse})
	reuseDisabled := !ok || g.recordsReturnToPause
	reuseText := "复用这套配装"
	if g.recordsReturnToPause {
		reuseText = "返回标题后可复用"
	} else if !ok {
		reuseText = "旧记录无配装"
	}
	drawMiniButton(pt, rr, reuseText, uiSpirit, reuseDisabled, rh, rp)
}

func (g *nightGame) drawRecordsMasteryTab(pt *ui.Painter) {
	var mastery [24]masteryEntry
	if g.prof != nil {
		mastery, _ = g.prof.recordsHubSnapshot()
	}
	textLeftMid(pt, 186, 160, ui.Span{Text: "分英雄 × 灯器专精（24 组合） · 普通最佳与进阶最佳时间分离", Size: 14, Weight: 700, Color: cGold, Font: fontSans}, false)
	labelMid(pt, 640, 204, ui.Span{
		Text: "种子挑战（每日/自定义）只计场次与胜场，不刷新普通或进阶最佳通关时间", Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans,
	})
	labelMid(pt, 640, 246, ui.Span{
		Text: fmt.Sprintf("组合总数 %d · 每页 8 项 · 使用 ←/→ 或底部按钮翻页", masterySlotCount), Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans,
	})
	textLeftMid(pt, 186, 290, ui.Span{Text: "专精档案", Size: 16, Weight: 700, Color: uiPaper, Font: fontSans, LetterSpacing: 2}, false)

	start, end := pagedBounds(masterySlotCount, g.recordsPage, recordsPageSize)
	for slot, idx := 0, start; idx < end; slot, idx = slot+1, idx+1 {
		h := heroKind(idx / int(weaponCount))
		wk := weaponKind(idx % int(weaponCount))
		e := mastery[idx]
		r := achievementCardRect(slot)
		drawPanel(pt, r, 12, panelHollow, uiGoldSoft, 0)
		fillCircle(pt, r.x+32, r.y+31, 18, uiSpirit.Alpha(0.12))
		drawWeaponGlyph(pt, r.x+32, r.y+31, 26, wk, uiSpirit)
		textLeftMid(pt, r.x+60, r.y+20, ui.Span{
			Text: heroDefs[h].name + " · " + weaponDefs[wk].name, Size: 16, Weight: 700, Color: uiPaper, Font: fontSans,
		}, false)
		textLeftMid(pt, r.x+60, r.y+43, ui.Span{
			Text: fmt.Sprintf("场次 %d · 通关 %d", e.Runs, e.Wins), Size: 12, Weight: 500, Color: uiPaperDim, Font: fontSans,
		}, false)
		bestA := "普通最佳 " + formatProfileTime(e.BestClearSeconds)
		textLeftMid(pt, r.x+236, r.y+20, ui.Span{Text: bestA, Size: 12, Weight: 600, Color: cGoldSoft, Font: fontSans}, false)
		bestAsc := "进阶最佳 —"
		if e.BestAscensionClear > 0 {
			bestAsc = fmt.Sprintf("进阶最佳 %s (A%d)", formatProfileTime(e.BestAscensionClear), e.BestAscensionLevel)
		}
		textLeftMid(pt, r.x+236, r.y+43, ui.Span{Text: bestAsc, Size: 12, Weight: 600, Color: uiSpirit, Font: fontSans}, false)
	}
}

func selectionFocus(sel bool) float64 {
	if sel {
		return 1
	}
	return 0
}
