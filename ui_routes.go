package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

func routeName(route stageRoute) string {
	switch route {
	case routeWarm:
		return "暖灯道"
	case routeHunt:
		return "猎夜道"
	}
	return ""
}

func routeHint(route stageRoute, st *stageDef) string {
	switch route {
	case routeWarm:
		return fmt.Sprintf("前两阵结束时各回复 %.0f%% 最大灯命", warmHealFraction*100)
	case routeHunt:
		return fmt.Sprintf("首阵追加迅捷%s · 次阵追加巨力%s",
			enemySpecFor(st.huntFoes[0]).name, enemySpecFor(st.huntFoes[1]).name)
	}
	return ""
}

func routeHistory(summaries []stageSummary) string {
	var names []string
	for _, s := range summaries {
		if name := routeName(s.route); name != "" {
			names = append(names, name)
		}
	}
	return strings.Join(names, " → ")
}

func (g *nightGame) drawRouteChoices(pt *ui.Painter) {
	w := g.w
	next := &stageDefs[w.stage+1]
	labelMid(pt, 640, 436, ui.Span{
		Text: "前往" + next.name + "   ·   ← / → 选择路线", Size: 15, Weight: 700, Color: uiPaper, Font: fontSans,
	})
	for _, route := range []stageRoute{routeWarm, routeHunt} {
		r := stageRouteRect(route)
		h, _ := g.ui.hoverOf(uiTarget{kind: targetStageRoute, index: int16(route)})
		selected := route == w.nextRoute
		accent, glyph, reward := uiJade, upHealth, "阵间恢复"
		if route == routeHunt {
			accent, glyph, reward = uiLamp, upBladeQuake, "精英 · 重骰符 ×1"
		}
		tone := panelHollow
		if selected {
			tone = panelRaised
		}
		drawPanel(pt, r, 14, tone, accent, h)
		if selected {
			pt.Fill(ur(r.x, r.y, r.w, r.h), accent.Alpha(0.07), 14)
			pt.Stroke(ur(r.x, r.y, r.w, r.h), accent.Alpha(0.94), 14, 1.8)
			drawTagChip(pt, r.x+r.w-68, r.y+11, 54, 24, "已选", 13, accent)
		}
		drawRuneGlyph(pt, r.x+30, r.y+26, 28, glyph, accent)
		textLeftMid(pt, r.x+54, r.y+25, ui.Span{Text: fmt.Sprintf("%d  %s", route, routeName(route)), Size: 19, Weight: 800, Color: accent, Font: fontSerif}, false)
		textLeftMid(pt, r.x+154, r.y+26, ui.Span{Text: reward, Size: 14, Weight: 600, Color: uiPaper, Font: fontSans}, false)
		textLeftMid(pt, r.x+18, r.y+62, ui.Span{Text: routeHint(route, next), Size: 15, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
	}
}
