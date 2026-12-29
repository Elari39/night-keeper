package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

var encounterNames = [encounterCount]string{
	encounterFestival: "灯祭",
	encounterMarket:   "夜市",
	encounterMerchant: "残灯商人",
	encounterPact:     "烬火契",
}

var encounterStories = [encounterCount]string{
	encounterFestival: "河灯逆流而上，照亮脚下的旧路。",
	encounterMarket:   "摊主摇了摇竹筒，里面只剩两张符。",
	encounterMerchant: "「借一缕灯火，我替你补全这道印。」",
	encounterPact:     "火舌卷上兵刃，也攀上了你的手腕。",
}

var encounterEffects = [encounterCount]string{
	encounterFestival: fmt.Sprintf("入场灯能 %d   ·   闪步冷却 +%.0f%%", festivalEnergy, festivalDashPenalty*100),
	encounterPact:     fmt.Sprintf("主武伤害 +%.0f%%   ·   受到伤害 +%.0f%%", pactDamageBonus*100, pactRisk*100),
}

func (w *world) offerText() string {
	o := w.offer
	switch o.kind {
	case encounterFestival, encounterPact:
		return "下一关   ·   " + encounterEffects[o.kind]
	case encounterMarket:
		return fmt.Sprintf("付出 %d 灯命，换取 %d 张重骰符，本次选印即可使用", o.cost(), marketTokens)
	case encounterMerchant:
		if o.rune == upgradeCount {
			return "没有可强化的已持有灯印"
		}
		lv := w.levels[o.rune]
		return fmt.Sprintf("付出 %d 灯命，强化「%s」 Lv.%d → Lv.%d，仍可正常选印", o.cost(), upgradeDefs[o.rune].name, lv, lv+1)
	}
	return ""
}

func (w *world) activeEncounterText() string {
	if effect := encounterEffects[w.encounter]; effect != "" {
		return encounterNames[w.encounter] + "   ·   " + effect
	}
	return ""
}

func (w *world) clearBuildLabel() string {
	res := resonanceLabel(w.stats().resonances)
	if w.offer.kind == encounterNone {
		return res
	}
	items := leveledChipItems(w.levels)
	names := make([]string, len(items))
	for i, it := range items {
		names[i] = it.text
	}
	return strings.Join(names, "   ") + "     /     " + res
}

func (g *nightGame) drawEncounter(pt *ui.Painter) {
	w := g.w
	o := w.offer
	r := encounterRect()
	hover, _ := g.ui.hoverOf(uiTarget{kind: targetEncounter})
	accent := uiSpirit
	key, status := "E  参与", "默认跳过"
	if !w.canAcceptEncounter() {
		key, status, accent = "无法参与", "灯命不足", uiPaperFade
		if o.kind == encounterMerchant && o.rune == upgradeCount {
			status = "无可用灯印"
		}
	} else if o.accepted {
		key, status, accent = "E  取消", "已选 · 确认后生效", uiLamp
	}
	drawPanel(pt, r, 14, panelHollow, accent, hover)
	if o.accepted {
		pt.Fill(ur(r.x, r.y, r.w, r.h), accent.Alpha(0.07), 14)
		pt.Stroke(ur(r.x, r.y, r.w, r.h), accent.Alpha(0.92), 14, 1.6)
	}
	drawTagChip(pt, r.x+18, r.y+12, 56, 24, "奇遇", 14, accent)
	textLeftMid(pt, r.x+88, r.y+24, ui.Span{Text: encounterNames[o.kind], Size: 19, Weight: 800, Color: accent, Font: fontSerif}, false)
	textLeftMid(pt, r.x+188, r.y+24, ui.Span{Text: encounterStories[o.kind], Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
	textLeftMid(pt, r.x+18, r.y+56, ui.Span{Text: w.offerText(), Size: 15, Weight: 600, Color: uiPaper, Font: fontSans}, false)
	drawTagChip(pt, r.x+r.w-119, r.y+11, 96, 28, key, 15, accent)
	labelMid(pt, r.x+r.w-71, r.y+56, ui.Span{Text: status, Size: 13, Weight: 600, Color: accent, Font: fontSans})
}
