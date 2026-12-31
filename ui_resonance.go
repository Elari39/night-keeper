package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// Indexed in the same order as runeTagNames. UI text shares tuning constants
// with the combat hooks and is formatted once, outside the draw loop.
var resonanceEffects = [tagBitCount]string{
	fmt.Sprintf("主武每 %d 击，末击增伤 %.0f%%", resPrimaryPeriod, resPrimaryBonus*100),
	fmt.Sprintf("主武每 %d 击，末击必暴", resCritPeriod),
	fmt.Sprintf("完美闪避后下次主武增伤 %.0f%%", resDodgeBonus*100),
	fmt.Sprintf("主武斩弹减闪步冷却 %.1f 秒", resCutRefund),
	fmt.Sprintf("施放绝技回复 %d 灯命", resUltHeal),
	fmt.Sprintf("每次入场首次受击减伤 %.0f%%", resGuardReduction*100),
	fmt.Sprintf("闪步后移速 +%.0f%%，持续 %.1f 秒", resHasteBonus*100, resHasteDuration),
}

func resonanceLabel(active runeTag) string {
	if active == 0 {
		return "两枚不同灯印拥有相同标签即可共鸣"
	}
	return "已共鸣   " + runeTagLabel(active)
}

func setupResonances(l loadout) runeTag {
	return resonancesFor(l.startingLevels())
}

func resonanceLines(tags, active runeTag, preview bool) []string {
	var lines []string
	for i, name := range runeTagNames {
		if tag := runeTag(1 << i); tags&tag != 0 {
			state := "共鸣 1/2"
			if preview {
				state = "将共鸣"
			} else if tag&active != 0 {
				state = "已共鸣"
			}
			lines = append(lines, name+state+" · "+resonanceEffects[i])
		}
	}
	return lines
}

func drawResonancePreview(pt *ui.Painter, w *world, kind upgradeKind, cx, cy float64) {
	if gained := w.newResonances(kind); gained != 0 {
		lines := resonanceLines(gained, 0, true)
		for i, line := range lines {
			labelMid(pt, cx, cy+float64(2*i-len(lines)+1)*10, ui.Span{
				Text: line, Size: 13, Weight: 700, Color: uiLamp, Font: fontSans,
			})
		}
		return
	}
	text := runeTagLabel(runeTagsFor(kind))
	if note := runeCardNote(kind); note != "" {
		text += "  /  " + note
	}
	labelMid(pt, cx, cy, ui.Span{Text: text, Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans})
}

// Only the next attack and currently live effects need space on the HUD.
func drawResonanceHUD(pt *ui.Painter, w *world) {
	active := w.stats().resonances
	x := 104.0
	hint := func(name string, ready bool, width float64) {
		color := uiPaperDim
		if ready {
			color = uiLamp
		}
		textLeftMid(pt, x, 85, ui.Span{Text: name, Size: 12, Weight: 700, Color: color, Font: fontSans}, false)
		x += width
	}
	if active&tagPrimary != 0 {
		n := w.mech.primaryCount + 1
		hint(fmt.Sprintf("主武 %d/%d", n, resPrimaryPeriod), n == resPrimaryPeriod, 62)
	}
	if active&tagCrit != 0 {
		n := w.mech.critCount + 1
		hint(fmt.Sprintf("必暴 %d/%d", n, resCritPeriod), n == resCritPeriod, 62)
	}
	if w.mech.dodgeReady {
		hint("反击", true, 38)
	}
	if active&tagSurvival != 0 && w.stageHits == 0 {
		hint("护身", true, 38)
	}
	if w.mech.hasteTime > 0 {
		hint("疾行", true, 38)
	}
}

func drawPauseRunes(pt *ui.Painter, w *world) {
	left := boxRect{x: 36, y: 115, w: 292, h: 488}
	right := boxRect{x: 952, y: 115, w: 292, h: 488}
	drawPanel(pt, left, 20, panelRaised, cGold, 0)
	drawPanel(pt, right, 20, panelRaised, uiSpirit, 0)
	labelMid(pt, 182, 148, ui.Span{Text: "灯印共鸣", Size: 22, Weight: 800, Color: cGold, Font: fontSerif})
	labelMid(pt, 182, 180, ui.Span{Text: "同标签两枚不同灯印即可激活", Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans})
	active := w.stats().resonances
	for i, name := range runeTagNames {
		y := 216 + float64(i)*56
		acc, status := uiPaperFade, "未激活"
		if active&(1<<i) != 0 {
			acc, status = cGold, "已共鸣"
		}
		drawDiamond(pt, 61, y, 4, acc)
		textLeftMid(pt, 76, y, ui.Span{Text: name, Size: 16, Weight: 700, Color: acc, Font: fontSans}, false)
		textRightMid(pt, 304, y, ui.Span{Text: status, Size: 13, Weight: 600, Color: acc, Font: fontSans})
		textLeftMid(pt, 76, y+23, ui.Span{Text: resonanceEffects[i], Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
	}
	recipe := evolutionRecipes[w.loadout.weapon]
	heading, detail := "本轮灯印", "第二关起  "+recipe.pair()+" → "+recipe.name
	if w.arcadeMode != arcadeNone {
		detail = "进化配方  " + recipe.pair() + " → " + recipe.name
	}
	if w.evolved() {
		heading, detail = w.weaponLabel(), evolutionEffects[w.loadout.weapon]
	}
	labelMid(pt, 1098, 148, ui.Span{Text: heading, Size: 22, Weight: 800, Color: uiSpirit, Font: fontSerif})
	labelMid(pt, 1098, 180, ui.Span{Text: detail, Size: 13, Weight: 600, Color: uiPaperDim, Font: fontSans})
	items := leveledChipItems(w.levels)
	if len(items) > 7 {
		drawRuneChipFlowInBand(pt, 1098, 200, 510, 264, items, 14, 28, 6, "")
	} else {
		for i, it := range items {
			y := 218.0 + float64(i)*44
			kind := it.kind
			acc := runeTone(kind)
			drawRuneGlyph(pt, 984, y, 30, kind, acc)
			textLeftMid(pt, 1012, y, ui.Span{Text: it.text, Size: 16, Weight: 700, Color: uiPaper, Font: fontSans}, false)
			textRightMid(pt, 1220, y, ui.Span{Text: runeTagLabel(runeTagsFor(kind)), Size: 14, Weight: 600, Color: acc, Font: fontSans})
		}
	}
	seg(pt, 976, 520, 1220, 520, 1, uiInkLine.Alpha(0.5))
	title, note := w.currentStage().name, "过关后可选择下一关路线"
	switch w.arcadeMode {
	case arcadeTraining:
		title, note = "训练场", "击破后自动刷新目标"
	case arcadeBossRush:
		title, note = "首领连战", "轮次之间自动回复灯命"
	case arcadeEndless:
		note = "每三波择印 · 每五波迎战首领"
	default:
		if w.route != routeNone {
			title, note = routeName(w.route), routeHint(w.route, w.currentStage())
		} else if w.stage+1 == len(stageDefs) {
			note = "击败" + stageBossName(w.currentStage()) + "，完成守夜"
		}
	}
	labelMid(pt, 1098, 544, ui.Span{Text: title, Size: 17, Weight: 700, Color: cGoldSoft, Font: fontSans})
	labelMid(pt, 1098, 572, ui.Span{Text: fitText(pt, note, 13, 500, 260), Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans})
}
