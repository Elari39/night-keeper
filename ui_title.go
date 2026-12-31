package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
)

// versionDisplayText formats the injected build version for title-screen display
// ("dev" stays "dev"; "1.0.0" becomes "v1.0.0"; "v1.0.0" stays "v1.0.0").
func versionDisplayText() string {
	v := strings.TrimSpace(version)
	if v == "" || v == "dev" {
		return "dev"
	}
	if strings.HasPrefix(v, "v") || strings.HasPrefix(v, "V") {
		return v
	}
	return "v" + v
}

// The backdrop is kept continuous behind both columns. The moon sits between
// the title and the portrait, with a short, independent row of mode buttons.
func (g *nightGame) drawTitleScreen(pt *ui.Painter) {
	full := ur(0, 0, canvasW, canvasH)
	pt.ImageRegion(g.art.uiTitleBg, ui.Rect{}, full, ui.ImageOptions{})
	pt.FillGradient(ur(0, 0, 862, canvasH), ui.LinearGradient{Angle: 90, From: uiInkDeep.Alpha(.90), To: uiInkDeep.Alpha(0)}, 0)
	pt.FillGradient(ur(0, 440, canvasW, 280), ui.LinearGradient{Angle: 180, From: uiInkDeep.Alpha(0), To: uiInkDeep.Alpha(.97)}, 0)
	pt.FillGradient(ur(0, 0, canvasW, 115), ui.LinearGradient{Angle: 180, From: uiInkDeep.Alpha(.72), To: uiInkDeep.Alpha(0)}, 0)
	g.drawMotes(pt)
	t := g.ambientTime()

	// Brass tracery frames the original, full-resolution keeper. The sprite
	// used on the battlefield comes from the same transparent source.
	const cx = 1020.0
	drawLancet(pt, cx, 110, 183, 531, uiLamp.Alpha(.42), 1)
	drawLancet(pt, cx, 122, 172, 526, uiLampHot.Alpha(.7), 1.4)
	drawLancet(pt, cx, 134, 160, 514, uiLamp.Alpha(.22), 1)
	drawStar(pt, cx, 116, 16, uiLampHot)
	for _, dir := range []float64{-1, 1} {
		x := cx + dir*178
		drawKnot(pt, x, 339, 16, uiLamp)
		seg(pt, float32(x), 354, float32(x), 496, 1, uiLamp.Alpha(.48))
		drawDiamond(pt, x, 505, 6, uiLamp)
	}
	glow(pt, cx, 359, 216, uiInkDeep, .56)
	glow(pt, cx+107, 370, 130, uiEmber, .13)
	pt.Fill(ur(cx-122, 512, 244, 17), uiInkDeep.Alpha(.55), 8)
	bob := 4 * math.Sin(t*1.25)
	pt.ImageRegion(g.art.uiXingli, ui.Rect{}, ur(cx-203, 144+bob+(1-g.ui.enter(0, 20))*14, 406, 406), ui.ImageOptions{})
	for i := range 11 {
		a := float64(i) * 2.4
		x, y := cx+153*math.Cos(a), 358+151*math.Sin(a)+math.Sin(t+a)*9
		drawStar(pt, x, y, 3+1.7*math.Sin(t+a), uiLampHot.Alpha(.68))
	}
	nameplate := boxRect{x: cx - 157, y: 540, w: 314, h: 65}
	drawPanel(pt, nameplate, 6, panelGlass, uiLamp, 0)
	drawInlays(pt, nameplate, uiLamp.Alpha(.72))
	hero := heroDefs[heroXingli]
	labelMid(pt, cx, 561, ui.Span{Text: hero.name, Size: 24, Weight: 800, Color: uiPaper, LetterSpacing: 6, Font: fontSerif})
	labelMid(pt, cx, 588, ui.Span{Text: hero.title + "  ·  " + hero.trait, Size: 14, Weight: 600, Color: uiLamp, LetterSpacing: 2, Font: fontSans})

	slideY(pt, (1-g.ui.enter(0, 18))*12, func() {
		drawBitmapAlpha(pt, g.art.uiCrest, boxRect{x: 85, y: 64, w: 38, h: 38}, 1)
		textLeftMid(pt, 134, 83, ui.Span{Text: "NIGHT KEEPER", Size: 17, Weight: 700, LetterSpacing: 5, Color: uiLamp, Font: fontSerif}, true)
		seg(pt, 348, 83, 555, 83, 1, uiLamp.Alpha(.45))
		drawStar(pt, 568, 83, 8, uiLamp)
		textLeft(pt, 82, 111, ui.Span{Text: "夜行灯守", Size: 112, Weight: 800, Color: uiPaper, LetterSpacing: 9, Font: fontSerif}, true)
		textLeftMid(pt, 94, 285, ui.Span{Text: "提灯破夜，" + ordinal(len(stageDefs)) + "关斩魇", Size: 30, Weight: 700, Color: uiLamp, Font: fontSerif, LetterSpacing: 3}, true)
		textLeftMid(pt, 96, 330, ui.Span{Text: "四名守夜人   ·   六件灯器   ·   二十四枚灯印", Size: 17, Weight: 500, Color: uiPaperDim, LetterSpacing: 1, Font: fontSans}, true)
	})
	for i, name := range []string{"完美闪避", "灯器绝技", "关间择印"} {
		x := 109 + float64(i)*166
		drawRuneGlyph(pt, x, 387, 30, []upgradeKind{upQte, upEnergy, upEdge}[i], uiLamp)
		textLeftMid(pt, x+25, 387, ui.Span{Text: name, Size: 16, Weight: 600, Color: uiPaper, LetterSpacing: 1, Font: fontSans}, true)
	}
	h, p := g.ui.hoverOf(uiTarget{kind: targetTitleCTA})
	drawPrimaryButton(pt, titleCTARect(), "进入整备", "Enter", h, p, 0, false, g.art.uiCrest, t, g.ui.reduced)
	rec := "灯录"
	if g.prof != nil {
		rec = fmt.Sprintf("灯录 %d/%d", unlockedAchievementCount(g.prof.statsSnapshot()), len(achievementDefs))
	}
	h, p = g.ui.hoverOf(uiTarget{kind: targetTitleRecords})
	drawSecondaryButton(pt, titleRecordsRect(), rec, "L", h, p, 0, cGold)
	for _, item := range []struct {
		r      boxRect
		target uiTarget
		name   string
	}{
		{titleTrainingRect(), uiTarget{kind: targetTitleTraining}, "训练场  ·  Y"},
		{titleBossRushRect(), uiTarget{kind: targetTitleBossRush}, "Boss 连战  ·  H"},
		{titleEndlessRect(), uiTarget{kind: targetTitleEndless}, "无尽守夜  ·  Z"},
	} {
		h, p = g.ui.hoverOf(item.target)
		drawMiniButton(pt, item.r, item.name, uiLamp, false, h, p)
	}
	textLeftMid(pt, 96, 601, ui.Span{Text: "点击空白处也可进入整备     ·     单机离线，失败重试保留灯印", Size: 14, Weight: 500, Color: uiPaperFade, Font: fontSans}, false)
	h, p = g.ui.hoverOf(uiTarget{kind: targetTitleReduced})
	drawTogglePill(pt, titleReducedRect(), "低特效", g.ui.reduced, h, p, 0)
	h, p = g.ui.hoverOf(uiTarget{kind: targetSettingsOpen})
	drawSecondaryButton(pt, titleSettingsRect(), "设置", "O", h, p, 0, cGold)
	drawHairline(pt, 56, 633, 1168, uiBrass.Alpha(.70))
	drawKeycapRow(pt, 614, 655, 1080, [][2]string{
		{g.movementKeys() + " / 方向键", "移动"}, {g.attackHint(), "灯器攻击"},
		{g.bindLabel(bindDash), "闪步"}, {g.burstHint(), "灯器绝技"},
		{"Esc / P", "暂停"}, {"M", "静音"},
	}, 14, cGold)
	textRightMid(pt, 1232, 696, ui.Span{Text: versionDisplayText(), Size: 12, Weight: 600, Color: uiPaperFade, Font: fontSans})
}
