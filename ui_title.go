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

// drawTitleScreen is the opening spread: a generated ink-and-lantern backdrop,
// left-aligned serif title block with lantern crest and vermilion seal, warm
// primary button, clickable reduced-flashing toggle, and a single portrait.
func (g *nightGame) drawTitleScreen(pt *ui.Painter) {
	full := ur(0, 0, canvasW, canvasH)
	pt.ImageRegion(g.art.uiTitleBg, ui.Rect{}, full, ui.ImageOptions{})
	// Keep the left typography area dark and calm while letting the moonlit
	// bridge, pagoda and river lanterns shine on the right.
	pt.FillGradient(full, ui.LinearGradient{
		Angle: 90, From: ui.RGBA(4, 8, 21, 0.80), To: ui.RGBA(4, 8, 21, 0.12),
	}, 0)
	pt.FillGradient(full, ui.LinearGradient{
		Angle: 180, From: ui.RGBA(4, 8, 21, 0.30), To: ui.RGBA(4, 8, 21, 0.55),
	}, 0)
	g.drawMotes(pt)

	t := g.ambientTime()
	portraitX, portraitY := 1012.0, 334.0
	// Soft ink backing separates the keeper's silhouette from distant roofs.
	glow(pt, portraitX, portraitY, 218, uiInkDeep, 0.46)
	glow(pt, portraitX, portraitY+10, 330, uiLamp, 0.13)
	glow(pt, portraitX+80, portraitY-50, 180, uiSpirit, 0.06)
	strokeCircle(pt, portraitX, portraitY, 216, 1.2, cGold.Alpha(0.20))
	strokeCircle(pt, portraitX, portraitY, 234, 1, cGold.Alpha(0.09))
	for i := range 3 {
		a := t*0.13 + float64(i)*2.1
		strokeArc(pt, portraitX, portraitY, 216, a, a+0.55, 2.2, cGold.Alpha(0.36))
	}
	// Quiet watermark glyph above and behind the portrait.
	label(pt, float32(portraitX), 128, ui.Span{Text: "夜", Size: 320, Weight: 800, Color: ui.RGBA(255, 240, 214, 0.045), Font: fontSerif})

	keeperSize := 336.0
	bob := math.Sin(t*1.4) * 5
	rightIn := (1 - g.ui.enter(2, 20)) * 18
	pt.Fill(ur(portraitX-132, portraitY+164, 264, 26), ui.RGBA(2, 5, 14, 0.40), 13)
	pt.ImageRegion(g.art.heroes[heroXingli], ui.Rect{},
		ur(portraitX-keeperSize/2, portraitY-keeperSize/2+bob+rightIn, keeperSize, keeperSize), ui.ImageOptions{})
	for i := range 9 {
		a := t*(0.22+0.02*float64(i%3)) + float64(i)*1.17
		rx := 138 + 26*math.Sin(a*0.7+float64(i))
		ry := 166 + 20*math.Cos(a*0.5+float64(i))
		x := portraitX + math.Cos(a)*rx
		y := portraitY + math.Sin(a)*ry
		p := 0.5 + 0.5*math.Sin(t*1.9+float64(i)*1.6)
		col := cGold
		if i%4 == 0 {
			col = cCyan
		}
		glow(pt, x, y, 9+5*p, col, float32(0.14+0.22*p))
		fillCircle(pt, x, y, 1.4+0.9*p, col.Alpha(float32(0.34+0.30*p)))
	}

	// Nameplate card grounds the portrait and carries the meta info line that
	// previously sat flush against the bottom canvas edge.
	nameplate := boxRect{x: portraitX - 158, y: 512, w: 316, h: 62}
	drawPanel(pt, nameplate, 14, panelGlass, cGold, 0)
	labelMid(pt, portraitX, nameplate.y+21, ui.Span{
		Text: "星 璃  ·  蓝 蝶 提 灯 人", Size: 14, Weight: 600, Color: uiPaper, Font: fontSans, LetterSpacing: 1,
	})
	labelMid(pt, portraitX, nameplate.y+43, ui.Span{
		Text: "单机离线 · 失败重试保留灯印", Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans,
	})

	// Left title block.
	intro := g.ui.enter(0, 18)
	slideY(pt, (1-intro)*16, func() {
		drawBitmapAlpha(pt, g.art.uiCrest, boxRect{x: 104, y: 53, w: 38, h: 38}, 1)
		textLeftMid(pt, 150, 72, ui.Span{
			Text: "灯守夜话  ·  NIGHT KEEPER", Size: 15, Weight: 700, Color: cGold, LetterSpacing: 2, Font: fontSans,
		}, false)

		textLeft(pt, 96, 112, ui.Span{
			Text: "夜行灯守", Size: 106, Weight: 800, Color: uiPaper, LetterSpacing: 8, Font: fontSerif,
		}, true)
		// Vermilion seal beside the display title.
		seal := ur(560, 132, 46, 46)
		pt.Fill(seal, uiVermilion.Alpha(0.92), 8)
		pt.Stroke(seal, cGold.Alpha(0.58), 8, 1.3)
		pt.Stroke(ur(564, 136, 38, 38), uiPaper.Alpha(0.32), 5, 1)
		labelMid(pt, 583, 155, ui.Span{Text: "灯", Size: 24, Weight: 800, Color: uiPaper, Font: fontSerif})

		textLeft(pt, 104, 262, ui.Span{
			Text: "提灯破夜，四关斩魇", Size: 32, Weight: 700, Color: uiLamp, Font: fontSerif, LetterSpacing: 2,
		}, true)
		textLeft(pt, 106, 314, ui.Span{
			Text: "四名守夜人 · 六件灯器 · 二十四枚灯印", Size: 18, Weight: 500, Color: uiPaperDim, Font: fontSans,
		}, false)
		seg(pt, 106, 358, 476, 358, 1, cGold.Alpha(0.32))
		drawDiamond(pt, 488, 358, 3.5, cGold.Alpha(0.72))
	})

	featureIn := g.ui.enter(4, 18)
	features := []struct {
		title, sub string
		col        ui.Color
	}{
		{"完美闪避", "穿身而过，令敌人迟滞", uiSpirit},
		{"灯器绝技", "灯能蓄满，一键破阵", uiLamp},
		{"关间择印", "三选一，把流派握在手里", uiJade},
	}
	slideY(pt, (1-featureIn)*10, func() {
		for i, f := range features {
			cy := 386.0 + float64(i)*34
			glow(pt, 112, cy, 13, f.col, 0.32)
			fillCircle(pt, 112, cy, 3.2, f.col)
			textLeftMid(pt, 128, cy, ui.Span{Text: f.title, Size: 17, Weight: 700, Color: uiPaper, Font: fontSans}, false)
			textLeftMid(pt, 218, cy, ui.Span{Text: f.sub, Size: 15, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
		}
	})

	ctaIn := g.ui.enter(7, 16)
	ctaTarget := uiTarget{kind: targetTitleCTA}
	hover, pressed := g.ui.hoverOf(ctaTarget)
	cta := titleCTARect()
	slideY(pt, (1-ctaIn)*10, func() {
		drawPrimaryButton(pt, cta, "进入整备", "Enter", hover, pressed, 0, false, g.art.uiCrest, t, g.ui.reduced)
	})
	labelMid(pt, cta.x+cta.w/2, 602, ui.Span{
		Text: "点击内容区任意处亦可入场", Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans,
	})

	// Secondary action opening the local 灯录 (records and achievements) page.
	recTarget := uiTarget{kind: targetTitleRecords}
	recHover, recPressed := g.ui.hoverOf(recTarget)
	recText := "灯录"
	if g.prof != nil {
		recText = fmt.Sprintf("灯录 %d/%d", unlockedAchievementCount(g.prof.statsSnapshot()), len(achievementDefs))
	}
	slideY(pt, (1-ctaIn)*10, func() {
		drawSecondaryButton(pt, titleRecordsRect(), recText, "L", recHover, recPressed, 0, cGold)
	})

	practiceTarget := uiTarget{kind: targetTitleTraining}
	practiceHover, practicePressed := g.ui.hoverOf(practiceTarget)
	drawMiniButton(pt, titleTrainingRect(), "训练场 · Y", cGold, false, practiceHover, practicePressed)

	rushTarget := uiTarget{kind: targetTitleBossRush}
	rushHover, rushPressed := g.ui.hoverOf(rushTarget)
	drawMiniButton(pt, titleBossRushRect(), "Boss 连战 · H", ui.RGB(225, 130, 236), false, rushHover, rushPressed)

	endlessTarget := uiTarget{kind: targetTitleEndless}
	endlessHover, endlessPressed := g.ui.hoverOf(endlessTarget)
	drawMiniButton(pt, titleEndlessRect(), "无尽守夜 · Z", uiSpirit, false, endlessHover, endlessPressed)

	// Clickable reduced-flashing switch pill in the top-right corner.
	rt := titleReducedRect()
	rHover, rPressed := g.ui.hoverOf(uiTarget{kind: targetTitleReduced})
	drawTogglePill(pt, rt, "减弱闪烁", g.ui.reduced, rHover, rPressed, 0)

	setTarget := uiTarget{kind: targetSettingsOpen}
	sHover, sPressed := g.ui.hoverOf(setTarget)
	drawSecondaryButton(pt, titleSettingsRect(), "设置", "O", sHover, sPressed, 0, cGold)

	// Build version small print in the bottom-right open band (no click target, no layout shift).
	textRightMid(pt, 1170, 596, ui.Span{
		Text: versionDisplayText(), Size: 12, Weight: 600, Color: uiPaperFade, Font: fontSans,
	})

	// Bottom control band with generous safe margin above the canvas edge.
	seg(pt, 104, 628, 1176, 628, 1, ui.RGBA(186, 198, 224, 0.18))
	drawKeycapRow(pt, 640, 640, 1060, [][2]string{
		{g.movementKeys() + " / 方向键", "移动"},
		{g.attackHint(), "灯器攻击"},
		{g.bindLabel(bindDash), "闪步"},
		{g.burstHint(), "灯器绝技"},
		{"Esc / P", "暂停"},
		{"M", "静音"},
	}, 14, cGold)
}

func uiRGBAInk(a float32) ui.Color { return ui.RGB(29, 25, 31).Alpha(a) }
