package main

import (
	"fmt"
	"math"
	"strconv"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

func compactNum(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// ui_talents.go implements the batch 4A Talents / Cosmetics / Presets modal
// overlay on the Setup screen (opened by top button or B key; Esc closes,
// 1-5 upgrades the matching talent). Pure visual lantern tones never touch
// combatStats or world stats caches.

func lanternGlowPalette(tone int) (ui.Color, ui.Color) {
	switch tone {
	case 1: // 青玉
		return ui.RGB(120, 226, 178), ui.RGB(180, 246, 208)
	case 2: // 绯霞
		return ui.RGB(255, 128, 142), ui.RGB(255, 188, 168)
	default: // 0 暖金 (exact original colours so default rendering is unchanged)
		return ui.RGB(255, 194, 110), ui.RGB(255, 210, 135)
	}
}

func cosmeticName(tone int) string {
	switch tone {
	case 1:
		return "青玉"
	case 2:
		return "绯霞"
	default:
		return "暖金"
	}
}

func talentAccent(i int) ui.Color {
	switch i {
	case talentEdge:
		return cGold
	case talentCadence:
		return uiSpirit
	case talentCrit:
		return ui.RGB(255, 172, 168)
	case talentMove:
		return uiJade
	default:
		return uiLamp
	}
}

func talentRowDesc(i, lv int) string {
	t := talentDefs[i]
	next := min(maxTalentLevel, lv+1)
	sign := "+"
	if i == talentCadence {
		sign = "-"
	}
	current := "0"
	if lv > 0 {
		current = sign + compactNum(t.perPct*float64(lv))
	}
	return fmt.Sprintf("%s %s%% → %s%s%%", t.unit, current, sign, compactNum(t.perPct*float64(next)))
}

func (g *nightGame) openTalents() {
	if g.w.state != stateSetup {
		return
	}
	g.settingsOpen = false
	g.recordsOpen = false
	g.runeGridOpen = false
	g.challengeOpen = false
	g.seedEditing = false
	g.talentsOpen = true
	g.noticeText = ""
	g.snd.uiClick(g.muted)
}

func (g *nightGame) closeTalents() {
	g.talentsOpen = false
	g.snd.uiClick(g.muted)
}

func (g *nightGame) targetAtTalents(x, y float64) uiTarget {
	inRect := func(r boxRect) bool { return r.contains(x, y) }
	if inRect(talentsCloseRect()) {
		return uiTarget{kind: targetTalentsClose}
	}
	for i := 0; i < talentCount; i++ {
		if inRect(talentUpgradeBtnRect(i)) || inRect(talentRowRect(i)) {
			// Whole row click also upgrades for convenience.
			return uiTarget{kind: targetTalentUpgrade, index: int16(i)}
		}
	}
	for i := 0; i < cosmeticCount; i++ {
		if inRect(talentCosmeticRect(i)) {
			return uiTarget{kind: targetCosmeticNode, index: int16(i)}
		}
	}
	for i := 0; i < 4; i++ {
		if inRect(talentPresetSaveRect(i)) {
			return uiTarget{kind: targetPresetSave, index: int16(i)}
		}
		if inRect(talentPresetLoadRect(i)) {
			return uiTarget{kind: targetPresetLoad, index: int16(i)}
		}
	}
	if inRect(talentUnlockAllRect()) {
		return uiTarget{kind: targetToggleUnlockAll}
	}
	return uiTarget{}
}

func (g *nightGame) showTalentsNotice(text string) {
	g.noticeText = text
	g.noticeUntil = g.steps + 200
	g.snd.uiClick(g.muted)
}

func (g *nightGame) handleTalentUpgrade(talentID int) {
	if !g.talentsOpen || g.prof == nil {
		return
	}
	defs, reason := g.prof.upgradeTalent(talentID)
	if reason != "" {
		g.showTalentsNotice(reason)
		return
	}
	g.w.nextMetaBonuses = g.prof.metaBonusesSnapshot()
	g.announceAchievements(defs)
	g.noticeText = ""
	g.snd.uiConfirm(g.muted)
}

func (g *nightGame) handleTalentsTarget(t uiTarget) {
	w := g.w
	switch t.kind {
	case targetTalentsClose:
		if g.talentsOpen {
			g.closeTalents()
		}
	case targetTalentUpgrade:
		g.handleTalentUpgrade(int(t.index))
	case targetCosmeticNode:
		if !g.talentsOpen || g.prof == nil {
			return
		}
		idx := int(t.index)
		ok, reason := g.prof.buyOrSelectCosmetic(idx)
		if !ok {
			g.showTalentsNotice(reason)
			return
		}
		g.cosmeticTone = idx
		g.noticeText = ""
		g.snd.uiConfirm(g.muted)
	case targetPresetSave:
		idx := int(t.index)
		if !g.talentsOpen || g.prof == nil {
			return
		}
		if !w.loadout.valid() {
			g.showTalentsNotice("当前四印未满或不合法，无法保存预设")
			return
		}
		if g.prof.savePreset(idx, w.loadout) {
			g.showTalentsNotice(fmt.Sprintf("已保存到预设 %d（含英雄/灯器/四枚灯印）", idx+1))
			g.snd.uiConfirm(g.muted)
		}
	case targetPresetLoad:
		idx := int(t.index)
		if !g.talentsOpen || g.prof == nil {
			return
		}
		l, ok := g.prof.loadPreset(idx)
		if !ok || !l.valid() {
			g.showTalentsNotice(fmt.Sprintf("预设 %d 尚未保存过配装", idx+1))
			return
		}
		// Apply inside talents modal preview state only (loadout state stays Setup).
		w.loadout = l
		if w.state == stateSetup {
			g.prof.setLoadout(loadoutToProfileLoadout(l))
		}
		g.showTalentsNotice(fmt.Sprintf("已载入预设 %d：%s · %s", idx+1, heroDefs[l.hero].name, weaponDefs[l.weapon].name))
		g.snd.uiConfirm(g.muted)
	case targetToggleUnlockAll:
		if !g.talentsOpen || g.prof == nil {
			return
		}
		next := g.prof.toggleUnlockAll()
		if next {
			g.showTalentsNotice("已开启「全部内容立即开放」（现有英雄/灯器/灯印本就全部开放）")
		} else {
			g.showTalentsNotice("已关闭「全部内容立即开放」（现有内容仍永久开放）")
		}
	}
}

func (g *nightGame) updateTalentsInput(in *game.Input, focused bool, leftClick bool, clickedTarget uiTarget) {
	if !focused {
		return
	}
	if in.Pressed(ui.KeyEscape) {
		g.closeTalents()
		return
	}
	switch {
	case in.Pressed(ui.Key1):
		g.handleTalentUpgrade(0)
	case in.Pressed(ui.Key2):
		g.handleTalentUpgrade(1)
	case in.Pressed(ui.Key3):
		g.handleTalentUpgrade(2)
	case in.Pressed(ui.Key4):
		g.handleTalentUpgrade(3)
	case in.Pressed(ui.Key5):
		g.handleTalentUpgrade(4)
	}
	if leftClick && g.hasPointer {
		g.handleTalentsTarget(clickedTarget)
	}
}

// drawMiniButton paints a compact centered button for dense panel rows where
// drawSecondaryButton's 20px font + diamond + keyBadge chrome would ellipsis.
func drawMiniButton(pt *ui.Painter, r boxRect, text string, accent ui.Color, disabled bool, hover, pressed float64) {
	dy := 0.0
	if !disabled {
		dy = buttonOffsetY(hover, pressed, false)
	}
	slideY(pt, dy, func() {
		radius := float32(math.Min(5, r.h*0.2))
		acc := accent
		bgA := float32(0.92)
		if disabled {
			acc = uiPaperFade
			bgA = 0.7
		}
		body := ur(r.x, r.y, r.w, r.h)
		pt.Fill(ur(r.x, r.y+2, r.w, r.h), ui.RGBA(2, 5, 14, 0.35), radius)
		pt.Fill(body, mixColor(ui.RGBA(34, 26, 41, bgA), uiWine.Alpha(.82), hover), radius)
		if r.h >= 44 && r.w >= 150 {
			drawInlays(pt, r, uiLamp.Alpha(.52))
		}
		bw := float32(1.2)
		if hover > 0.05 && !disabled {
			bw = 1.8
		}
		pt.Stroke(body, acc.Alpha(float32(0.4+0.4*hover)), radius, bw)
		shown := fitText(pt, text, 15, 600, r.w-14)
		labelMid(pt, r.x+r.w/2, r.y+r.h/2+0.5, ui.Span{Text: shown, Size: 15, Weight: 600, Color: mixColor(uiPaperDim, uiPaper, max(hover, 0.5)), Font: fontSans})
	})
}

func (g *nightGame) drawTalentsScreen(pt *ui.Painter) {
	panel := talentsPanelRect()
	drawOverlayFrame(pt, panel)

	var m profileMeta
	if g.prof != nil {
		m = g.prof.metaSnapshot()
	} else {
		m = defaultProfileMeta()
	}
	m.Shards = max(0, m.Shards)

	textLeft(pt, 130, 60, ui.Span{Text: "灯芯天赋 · 预设与灯焰", Size: 30, Weight: 800, Color: uiPaper, LetterSpacing: 2, Font: fontSerif}, true)
	textLeftMid(pt, 130, 124, ui.Span{
		Text: "天赋在本轮出发时生效，满级总加成不超过 12%  ·  全部守夜人、灯器和灯印均已开放",
		Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans,
	}, false)

	// Shard balance pill.
	sp := talentShardPillRect()
	drawPanel(pt, sp, 21, panelGlass, cGold, 0)
	labelMid(pt, sp.x+sp.w/2, sp.y+sp.h/2, ui.Span{
		Text: fmt.Sprintf("灯屑余额  %d", m.Shards), Size: 18, Weight: 800, Color: cGold, Font: fontSans,
	})

	chv, chp := g.ui.hoverOf(uiTarget{kind: targetTalentsClose})
	drawSecondaryButton(pt, talentsCloseRect(), "完成", "Esc", chv, chp, 0, cGold)

	// Left column: 5 capped talents.
	for i := 0; i < talentCount; i++ {
		lv := m.TalentLevels[i]
		row := talentRowRect(i)
		acc := talentAccent(i)
		t := uiTarget{kind: targetTalentUpgrade, index: int16(i)}
		hv, _ := g.ui.hoverOf(t)
		drawPanel(pt, row, 12, panelHollow, acc, effHoverFocus(hv, 0))

		textLeftMid(pt, row.x+16, row.y+18, ui.Span{Text: talentDefs[i].name, Size: 17, Weight: 800, Color: uiPaper, Font: fontSans}, false)
		// 2 level pips.
		for p := 0; p < maxTalentLevel; p++ {
			pr := ur(row.x+80+float64(p)*22, row.y+12, 16, 8)
			if p < lv {
				pt.Fill(pr, acc.Alpha(0.92), 3)
			} else {
				pt.Stroke(pr, acc.Alpha(0.45), 3, 1.4)
			}
		}
		textLeftMid(pt, row.x+132, row.y+18, ui.Span{Text: fmt.Sprintf("Lv.%d/%d", lv, maxTalentLevel), Size: 13, Weight: 700, Color: acc, Font: fontSans}, false)

		desc := talentRowDesc(i, lv)
		if lv >= maxTalentLevel {
			sign := "+"
			if i == talentCadence {
				sign = "-"
			}
			desc = fmt.Sprintf("%s 已满级 %s%s%%", talentDefs[i].unit, sign, compactNum(talentDefs[i].maxPct))
		}
		textLeftMid(pt, row.x+16, row.y+40, ui.Span{Text: desc, Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)

		br := talentUpgradeBtnRect(i)
		bhv, bprs := g.ui.hoverOf(t)
		btnLabel := fmt.Sprintf("升级 · %d 灯屑", talentUpgradeCost(lv))
		if lv >= maxTalentLevel {
			btnLabel = "已满级"
		}
		drawMiniButton(pt, br, btnLabel, acc, lv >= maxTalentLevel, max(hv, bhv), bprs)
	}

	// Bottom-left: cosmetic-only lantern flame palette nodes.
	textLeftMid(pt, 130, 518, ui.Span{Text: "提灯灯焰配色（纯外观节点 · 不改变任何战斗数值）", Size: 13, Weight: 700, Color: cGoldSoft, Font: fontSans}, false)
	for i := 0; i < cosmeticCount; i++ {
		r := talentCosmeticRect(i)
		bit := 1 << i
		unlocked := m.CosmeticUnlocked&bit != 0
		selected := m.CosmeticSelected == i
		c1, _ := lanternGlowPalette(i)
		acc := c1
		if selected {
			acc = cGold
		}
		t := uiTarget{kind: targetCosmeticNode, index: int16(i)}
		hv, _ := g.ui.hoverOf(t)
		drawPanel(pt, r, 7, panelHollow, acc, effHoverFocus(hv, boolToFloat(selected)*.65))
		if selected {
			drawInlays(pt, r, uiLamp.Alpha(.8))
		}
		glow(pt, r.x+32, r.y+36, 26, c1, 0.35)
		fillCircle(pt, r.x+32, r.y+36, 12, c1.Alpha(0.35))
		fillCircle(pt, r.x+32, r.y+36, 6, c1)
		textLeftMid(pt, r.x+54, r.y+26, ui.Span{Text: cosmeticName(i), Size: 16, Weight: 800, Color: uiPaper, Font: fontSans}, false)
		sub := fmt.Sprintf("%d 灯屑解锁", cosmeticUnlockCost)
		if unlocked {
			sub = "已解锁"
		}
		textLeftMid(pt, r.x+54, r.y+46, ui.Span{Text: sub, Size: 12, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
		tag := "点选解锁"
		if selected {
			tag = "当前选用"
		} else if unlocked {
			tag = "点击选用"
		}
		labelMid(pt, r.x+r.w/2, r.y+72, ui.Span{Text: tag, Size: 12, Weight: 600, Color: acc, Font: fontSans})
	}

	// Divider and right column: 4 loadout presets + unlock-all switch.
	seg(pt, 772, 142, 772, 628, 1.2, ui.RGBA(203, 213, 232, 0.16))
	textLeftMid(pt, 788, 154, ui.Span{Text: "配装预设 · 4 槽（存英雄/灯器/四印）", Size: 15, Weight: 700, Color: cGold, Font: fontSans}, false)

	for i := 0; i < 4; i++ {
		r := talentPresetRowRect(i)
		drawPanel(pt, r, 12, panelHollow, uiGoldSoft, 0)
		textLeftMid(pt, r.x+14, r.y+18, ui.Span{Text: fmt.Sprintf("预设 %d", i+1), Size: 14, Weight: 800, Color: uiPaper, Font: fontSans}, false)
		summary1, summary2 := "空槽位", "尚未保存"
		if m.PresetFilled[i] {
			pl := m.Presets[i]
			l := pl.toLoadout()
			if l.valid() {
				summary1 = heroDefs[l.hero].name + "·" + weaponDefs[l.weapon].name
				summary2 = "四枚开局灯印"
			}
		}
		textLeftMid(pt, r.x+14, r.y+42, ui.Span{Text: summary1, Size: 13, Weight: 600, Color: uiPaperDim, Font: fontSans}, false)
		textLeftMid(pt, r.x+14, r.y+61, ui.Span{Text: summary2, Size: 11, Weight: 500, Color: uiPaperFade, Font: fontSans}, false)

		sr := talentPresetSaveRect(i)
		lr := talentPresetLoadRect(i)
		shv, sp2 := g.ui.hoverOf(uiTarget{kind: targetPresetSave, index: int16(i)})
		lhv, lp2 := g.ui.hoverOf(uiTarget{kind: targetPresetLoad, index: int16(i)})
		drawMiniButton(pt, sr, "保存", cGold, false, shv, sp2)
		drawMiniButton(pt, lr, "载入", uiSpirit, !m.PresetFilled[i], lhv, lp2)
	}

	// Unlock-all toggle row (legacy content always unlocked regardless).
	urRect := talentUnlockAllRect()
	drawPanel(pt, urRect, 12, panelHollow, cGold, 0)
	tuText := "全部内容立即开放：关"
	tuCol := uiPaper
	if m.UnlockAll {
		tuText = "全部内容立即开放：开"
		tuCol = cGold
	}
	textLeftMid(pt, urRect.x+16, urRect.y+21, ui.Span{Text: tuText, Size: 15, Weight: 700, Color: tuCol, Font: fontSans}, false)
	textLeftMid(pt, urRect.x+16, urRect.y+43, ui.Span{
		Text: "现有守夜人、灯器与灯印始终开放", Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans,
	}, false)
	drawSwitchTrack(pt, urRect.x+urRect.w-66, urRect.y+urRect.h/2, 44, 22, m.UnlockAll, cGold)

	// Footer / notice line.
	foot := "按 1–5 直接升级对应天赋 · 点击行或按钮均可 · Esc 关闭返回整备"
	fcol := uiPaperFade
	if g.noticeText != "" && g.steps < g.noticeUntil {
		foot = g.noticeText
		fcol = uiLamp
	}
	labelMid(pt, 640, 650, ui.Span{Text: fitText(pt, foot, 13, 500, 1000), Size: 13, Weight: 500, Color: fcol, Font: fontSans})
}
