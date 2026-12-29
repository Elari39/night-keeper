package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// ui_codex.go renders Tab 3 (图鉴) of the 灯录 Hub: three sub-categories
// (妖物 / 灯器 / 灯印) sharing a paginated 6-row left list and a large detail card.
// Avatars reuse runtime bitmaps/vector glyphs — zero extra AI art cost.

func (g *nightGame) codexItemCount() int {
	switch g.codexCat {
	case 0:
		return int(enemyKindCount)
	case 1:
		return int(weaponCount)
	default:
		return int(upgradeCount)
	}
}

func (g *nightGame) drawCodexTab(pt *ui.Painter) {
	catNames := [3]string{"妖物", "灯器", "灯印"}
	for i := 0; i < 3; i++ {
		r := recordsCodexCatRect(i)
		active := g.codexCat == i
		t := uiTarget{kind: targetCodexCat, index: int16(i)}
		hv, _ := g.ui.hoverOf(t)
		if active {
			drawPanel(pt, r, 8, panelRaised, uiSpirit, 0.7)
		} else {
			drawPanel(pt, r, 8, panelHollow, uiPaperFade, effHoverFocus(hv, 0))
		}
		col := uiPaperDim
		if active {
			col = uiSpirit
		}
		labelMid(pt, r.x+r.w/2, r.y+r.h/2, ui.Span{Text: catNames[i], Size: 13, Weight: 700, Color: col, Font: fontSans})
	}
	textRightMid(pt, 1094, 160, ui.Span{Text: "A/D 切分类 · ↑↓ 选条目", Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans})

	total := g.codexItemCount()
	if total == 0 {
		return
	}
	// Clamp selection onto visible page without allocating.
	if g.codexSel < 0 || g.codexSel >= total {
		g.codexSel = max(0, min(total-1, g.codexSel))
	}
	g.recordsPage = g.codexSel / codexPageSize

	start, end := pagedBounds(total, g.recordsPage, codexPageSize)
	for slot, idx := 0, start; idx < end; slot, idx = slot+1, idx+1 {
		r := codexListRowRect(slot)
		sel := idx == g.codexSel
		t := uiTarget{kind: targetCodexSelect, index: int16(idx)}
		hv, _ := g.ui.hoverOf(t)
		acc := uiSpirit
		drawPanel(pt, r, 10, panelHollow, acc, effHoverFocus(hv, selectionFocus(sel)))

		switch g.codexCat {
		case 0:
			kind := enemyKind(idx)
			spec := enemySpecFor(kind)
			g.drawEnemyListIcon(pt, r, kind)
			textLeftMid(pt, r.x+56, r.y+20, ui.Span{Text: spec.name, Size: 15, Weight: 700, Color: uiPaper, Font: fontSans}, false)
			textLeftMid(pt, r.x+56, r.y+40, ui.Span{Text: enemyListSubtitle(kind), Size: 11, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
		case 1:
			wk := weaponKind(idx)
			wd := weaponDefs[wk]
			drawWeaponGlyph(pt, r.x+30, r.y+28, 30, wk, uiSpirit)
			textLeftMid(pt, r.x+56, r.y+20, ui.Span{Text: wd.name, Size: 15, Weight: 700, Color: uiPaper, Font: fontSans}, false)
			textLeftMid(pt, r.x+56, r.y+40, ui.Span{Text: wd.class.String() + " · " + wd.tagline, Size: 11, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
		default:
			rk := upgradeKind(idx)
			acc2 := runeTone(rk)
			drawRuneGlyph(pt, r.x+30, r.y+28, 30, rk, acc2)
			textLeftMid(pt, r.x+56, r.y+20, ui.Span{Text: upgradeDefs[rk].name, Size: 15, Weight: 700, Color: uiPaper, Font: fontSans}, false)
			textLeftMid(pt, r.x+56, r.y+40, ui.Span{Text: fitText(pt, upgradeDefs[rk].short, 11, 500, 220), Size: 11, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
		}
	}

	switch g.codexCat {
	case 0:
		g.drawEnemyCodexDetail(pt, enemyKind(g.codexSel))
	case 1:
		g.drawWeaponCodexDetail(pt, weaponKind(g.codexSel))
	default:
		g.drawRuneCodexDetail(pt, upgradeKind(g.codexSel))
	}
}

func (g *nightGame) drawEnemyListIcon(pt *ui.Painter, r boxRect, kind enemyKind) {
	// Reuse runtime enemy bitmap in list rows for instant visual recognition.
	acc := uiGoldSoft
	if enemySpecFor(kind).isBoss {
		acc = cGold
	}
	fillCircle(pt, r.x+30, r.y+28, 22, ui.RGBA(10, 18, 34, 0.9))
	strokeCircle(pt, r.x+30, r.y+28, 22, 1.2, acc.Alpha(0.45))
	e := enemy{kind: kind}
	bm := g.enemyBitmap(&e)
	if bm != nil {
		pt.ImageRegion(bm, ui.Rect{}, ur(r.x+10, r.y+8, 40, 40), ui.ImageOptions{})
	}
}

func enemyListSubtitle(kind enemyKind) string {
	spec := enemySpecFor(kind)
	if spec.isBoss {
		return "首领 · 生命 " + fmt.Sprintf("%d", spec.hp)
	}
	return fmt.Sprintf("基础生命 %d · 移速 %d", spec.hp, int(spec.speed))
}

func (g *nightGame) drawEnemyCodexDetail(pt *ui.Painter, kind enemyKind) {
	r := codexDetailRect()
	spec := enemySpecFor(kind)
	drawPanel(pt, r, 14, panelHollow, cGold, 0)

	encountered := (g.w.seenEnemyMask & (1 << uint(kind))) != 0
	if g.prof != nil {
		_, mask := g.prof.recordsHubSnapshot()
		encountered = encountered || (mask&(1<<uint(kind))) != 0
	}

	// Portrait frame: reuse runtime bitmap.
	px, py := r.x+80, r.y+92
	pt.Fill(ur(px-60, py-64, 120, 128), ui.RGBA(9, 15, 30, 0.75), 14)
	pt.Stroke(ur(px-60, py-64, 120, 128), cGold.Alpha(0.3), 14, 1.2)
	g.ensureEnemySprites()
	var bm = g.enemyBitmap(&enemy{kind: kind})
	if bm != nil {
		opts := ui.ImageOptions{}
		if !encountered {
			// Silhouette tint for unencountered enemies (still visible outline).
			opts.Tint = ui.RGBA(34, 44, 68, 0.92)
		}
		pt.ImageRegion(bm, ui.Rect{}, ur(px-52, py-56, 104, 104), opts)
	}

	tag := "已遭遇"
	tagCol := uiJade
	if !encountered {
		tag = "尚未遭遇"
		tagCol = uiPaperFade
	}
	textLeftMid(pt, r.x+158, r.y+36, ui.Span{Text: spec.name, Size: 24, Weight: 800, Color: uiPaper, Font: fontSerif}, false)
	drawTagChip(pt, r.x+158, r.y+64, 96, 26, tag, 12, tagCol)
	if spec.isBoss {
		drawTagChip(pt, r.x+264, r.y+64, 74, 26, "首领", 12, cGold)
	}

	if !encountered {
		labelMid(pt, r.x+r.w/2, r.y+190, ui.Span{Text: "在守夜中遭遇该妖物后，解锁完整数值与机制档案", Size: 14, Weight: 600, Color: uiPaperDim, Font: fontSans})
		labelMid(pt, r.x+r.w/2, r.y+222, ui.Span{Text: "（每次出生/波次遭遇自动记录进本地灯录，跨局保留）", Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans})
		return
	}

	// Stats row.
	statStr := fmt.Sprintf("生命 %d    移速 %d    碰撞伤害 %d    弹体/爆伤 %d", spec.hp, int(spec.speed), spec.damage, spec.shotDamage)
	pt.Fill(ur(r.x+158, r.y+104, r.w-178, 42), ui.RGBA(16, 26, 48, 0.85), 8)
	labelMid(pt, r.x+158+(r.w-178)/2, r.y+125, ui.Span{Text: statStr, Size: 13, Weight: 600, Color: uiPaper, Font: fontSans})

	textLeftMid(pt, r.x+22, r.y+176, ui.Span{Text: "行为与应对", Size: 14, Weight: 700, Color: cGold, Font: fontSans}, false)
	lines := wrapCJK(pt, spec.desc, 14, 500, r.w-44)
	for i := 0; i < len(lines) && i < 4; i++ {
		textLeftMid(pt, r.x+22, r.y+206+float64(i)*25, ui.Span{Text: lines[i], Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
	}
	seg(pt, float32(r.x+22), float32(r.y+314), float32(r.x+r.w-22), float32(r.y+314), 1, ui.RGBA(203, 213, 232, 0.14))
	eliteNote := "金边精英（迅/巨/辉）可随机出现于特定波次；精英死亡掉落灯露。"
	if spec.isBoss {
		eliteNote = "首领不受精英修饰影响，生命值为固定基准值不吃关卡缩放。"
	} else if !spec.eliteEligible {
		eliteNote = "该衍生小妖不作为精英词条载体。"
	}
	textLeftMid(pt, r.x+22, r.y+338, ui.Span{Text: fitText(pt, eliteNote, 12, 500, r.w-44), Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans}, false)
}

func (g *nightGame) drawWeaponCodexDetail(pt *ui.Painter, wk weaponKind) {
	r := codexDetailRect()
	wd := weaponDefs[wk]
	drawPanel(pt, r, 14, panelHollow, uiSpirit, 0)

	pt.Fill(ur(r.x+20, r.y+20, 96, 96), ui.RGBA(10, 20, 38, 0.8), 16)
	strokeCircle(pt, r.x+68, r.y+68, 38, 1.4, uiSpirit.Alpha(0.4))
	drawWeaponGlyph(pt, r.x+68, r.y+68, 54, wk, uiSpirit)

	textLeftMid(pt, r.x+134, r.y+36, ui.Span{Text: wd.name, Size: 24, Weight: 800, Color: uiPaper, Font: fontSerif}, false)
	drawTagChip(pt, r.x+134, r.y+64, 78, 26, wd.class.String(), 12, uiSpirit)
	textLeftMid(pt, r.x+224, r.y+77, ui.Span{Text: fitText(pt, wd.tagline, 13, 600, 290), Size: 13, Weight: 600, Color: uiGoldSoft, Font: fontSans}, false)

	// Derived weapon numbers from weaponDef table.
	statLine := fmt.Sprintf("出手周期 %.2fs · 前摇 %.2fs · 自动索敌 %d · 挥动移速系数 ×%.2f",
		wd.interval, wd.windup, int(wd.autoAim), wd.moveFactor)
	pt.Fill(ur(r.x+22, r.y+132, r.w-44, 38), ui.RGBA(16, 26, 48, 0.85), 8)
	labelMid(pt, r.x+r.w/2, r.y+151, ui.Span{Text: statLine, Size: 13, Weight: 600, Color: uiPaper, Font: fontSans})

	textLeftMid(pt, r.x+22, r.y+194, ui.Span{Text: "主武", Size: 14, Weight: 800, Color: uiSpirit, Font: fontSans}, false)
	lines1 := wrapCJK(pt, wd.primary, 14, 500, r.w-76)
	for i := 0; i < len(lines1) && i < 3; i++ {
		textLeftMid(pt, r.x+68, r.y+194+float64(i)*24, ui.Span{Text: lines1[i], Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
	}

	textLeftMid(pt, r.x+22, r.y+282, ui.Span{Text: "绝技", Size: 14, Weight: 800, Color: cGold, Font: fontSans}, false)
	lines2 := wrapCJK(pt, wd.ultimate, 14, 500, r.w-96)
	for i := 0; i < len(lines2) && i < 3; i++ {
		textLeftMid(pt, r.x+68, r.y+282+float64(i)*24, ui.Span{Text: lines2[i], Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
	}
	recipe := evolutionRecipes[wk]
	textLeftMid(pt, r.x+22, r.y+338, ui.Span{Text: "第二关起   ·   " + recipe.pair() + "   →   " + recipe.name, Size: 14, Weight: 700, Color: uiLamp, Font: fontSans}, false)
	textLeftMid(pt, r.x+22, r.y+362, ui.Span{Text: evolutionEffects[wk], Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
}

func (g *nightGame) drawRuneCodexDetail(pt *ui.Painter, kind upgradeKind) {
	r := codexDetailRect()
	acc := runeTone(kind)
	def := upgradeDefs[kind]
	drawPanel(pt, r, 14, panelHollow, acc, 0)

	glow(pt, r.x+66, r.y+62, 48, acc, 0.2)
	fillCircle(pt, r.x+66, r.y+62, 38, acc.Alpha(0.12))
	strokeCircle(pt, r.x+66, r.y+62, 38, 1.5, acc.Alpha(0.5))
	drawRuneGlyph(pt, r.x+66, r.y+62, 54, kind, acc)

	textLeftMid(pt, r.x+120, r.y+34, ui.Span{Text: def.name, Size: 24, Weight: 800, Color: uiPaper, Font: fontSerif}, false)
	textLeftMid(pt, r.x+120, r.y+64, ui.Span{Text: fitText(pt, def.short, 14, 700, 260), Size: 14, Weight: 700, Color: acc, Font: fontSans}, false)
	drawTagChip(pt, r.x+r.w-124, r.y+20, 102, 28, fmt.Sprintf("上限 Lv.%d", maxUpgradeLevel), 12, acc)

	// Clean description box with 2 wrapped lines.
	descBox := ur(r.x+18, r.y+108, r.w-36, 62)
	pt.Fill(descBox, ui.RGBA(14, 23, 44, 0.92), 8)
	dLines := wrapCJK(pt, def.desc, 13, 500, r.w-48)
	for i := 0; i < len(dLines) && i < 2; i++ {
		textLeftMid(pt, r.x+30, r.y+128+float64(i)*22, ui.Span{Text: dLines[i], Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
	}

	hero := g.w.loadout.hero
	levels := codexRuneLevelLines(hero, kind)
	textLeftMid(pt, r.x+22, r.y+190, ui.Span{Text: fmt.Sprintf("各级数值（按当前英雄 %s 派生预览）", heroDefs[hero].name), Size: 13, Weight: 700, Color: cGoldSoft, Font: fontSans}, false)
	for lv := 0; lv < maxUpgradeLevel; lv++ {
		y := r.y + 226 + float64(lv)*40
		pt.Fill(ur(r.x+22, y-14, r.w-44, 32), acc.Alpha(0.07), 8)
		textLeftMid(pt, r.x+34, y+2, ui.Span{Text: fmt.Sprintf("Lv.%d", lv+1), Size: 13, Weight: 800, Color: acc, Font: fontSans}, false)
		text := strings.ReplaceAll(levels[lv], "\n", " ")
		textLeftMid(pt, r.x+96, y+2, ui.Span{Text: fitText(pt, text, 13, 600, r.w-126), Size: 13, Weight: 600, Color: uiPaper, Font: fontSans}, false)
	}
	textLeftMid(pt, r.x+22, r.y+364, ui.Span{Text: "机制类灯印不改动基础派生数值，实战中由机制钩子与延迟队列触发。", Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans}, false)
}
