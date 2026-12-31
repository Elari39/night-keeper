package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

func hudWeaponSpan(w *world) ui.Span {
	size := float32(16)
	if w.evolved() {
		size = 14
	}
	return ui.Span{Text: heroDefs[w.loadout.hero].name + " · " + w.weaponLabel(), Size: size, Weight: 700, Color: cGold, Font: fontSans}
}

// Fit the three readouts between the system buttons, keeping the original
// vertical budget for boss and spawn warnings. Left and center retain enough
// room for long weapon/route labels even at the minimum window size.
func (v gameViewport) hudPanels() (life, stage, energy boxRect) {
	life = boxRect{x: 24 + v.left, y: 14, w: 360, h: 86}
	end := canvasW - 24 - v.right
	gap := max(14, (end-life.x-3*360)/2)
	stage = boxRect{x: life.x + life.w + gap, y: 14, w: 360, h: 86}
	energy = boxRect{x: stage.x + stage.w + gap, y: 14, w: end - stage.x - stage.w - gap, h: 86}
	return
}

// drawHUDModern is the battle readout. Three aligned top panels end at y=100,
// clear of the arena top (y=125) and boss spawn circle. Event banners sit in
// the quiet lower-center band above bottom capsules so they never cover the
// boss spawn telegraph, boss gauge, or boss phase sweep.
func (g *nightGame) drawHUDModern(pt *ui.Painter) {
	w := g.w
	pl := &w.player
	st := &stageDefs[w.stage]
	t := g.ambientTime()

	// ---- Life and loadout, top left -------------------------------------
	left, center, right := g.viewport(g.viewW, g.viewH).hudPanels()
	pt.Transform(ui.Translation(float32(left.x-24), 0), 0, 0, func() {
		left.x = 24
		drawPanel(pt, left, 7, panelGlass, cGold, 0)
		drawStar(pt, 67, 25, 5, cGold)
		hero := w.loadout.hero
		ha := heroAccent(hero)
		glow(pt, 66, 57, 40, ha, 0.16)
		fillCircle(pt, 66, 57, 28, uiInkDeep.Alpha(.9))
		pt.Clip(ur(38, 29, 56, 56), 28, func() {
			pt.ImageRegion(g.art.heroes[hero], ui.Rect{}, ur(36, 27, 60, 60), ui.ImageOptions{})
		})
		strokeCircle(pt, 66, 57, 28, 1.6, ha.Alpha(0.68))

		textLeft(pt, 104, 20, hudWeaponSpan(w), false)
		textRight(pt, 366, 21, ui.Span{Text: fmt.Sprintf("灯命 %d/%d", pl.hp, pl.maxHP), Size: 15, Weight: 700, Color: cPaper(), Font: fontSans})

		ratio := clamp01(g.ui.hpShown / float64(max(1, pl.maxHP)))
		trail := clamp01(g.ui.hpTrail / float64(max(1, pl.maxHP)))
		hpX, hpY, hpW, hpH := 104.0, 58.0, 262.0, 13.0
		pt.Fill(ur(hpX, hpY, hpW, hpH), ui.RGBA(255, 255, 255, 0.08), 6)
		if trail > ratio {
			pt.Fill(ur(hpX, hpY, max(2, hpW*trail), hpH), ui.RGBA(255, 238, 205, 0.38), 6)
		}
		if ratio > 0 {
			pt.Fill(ur(hpX, hpY, max(2, hpW*ratio), hpH), hpFillColor(pl.hp, pl.maxHP, t, g.ui.reduced), 6)
		}
		pt.Fill(ur(hpX+3, hpY+2, max(0, hpW*ratio-6), 2), ui.RGBA(255, 255, 255, 0.17), 1)
		for _, f := range []float64{0.25, 0.5, 0.75} {
			x := float32(hpX + hpW*f)
			seg(pt, x, float32(hpY+2), x, float32(hpY+hpH-2), 1, ui.RGBA(5, 9, 22, 0.42))
		}
		pt.Stroke(ur(hpX, hpY, hpW, hpH), ui.RGBA(255, 230, 190, 0.22), 6, 1)
		drawResonanceHUD(pt, w)
	})

	// ---- Stage, wave and progress, top center ----------------------------
	var boss *enemy
	pt.Transform(ui.Translation(float32(center.x-460), 0), 0, 0, func() {
		center.x = 460
		drawPanel(pt, center, 7, panelGlass, cGold, 0)
		drawStar(pt, 482, 33, 7, uiLamp)
		drawStar(pt, 798, 33, 7, uiLamp)
		stageText := st.label + " · " + st.name
		if w.arcadeMode == arcadeTraining {
			stageText = "训练场 · " + enemySpecFor(w.trainingEnemy).name
		} else if w.arcadeMode == arcadeBossRush {
			idx := max(0, min(len(bossRushKinds)-1, w.bossRushIndex))
			stageText = fmt.Sprintf("Boss 连战 · %d/%d · %s", idx+1, len(bossRushKinds), enemySpecFor(bossRushKinds[idx]).name)
		} else if w.arcadeMode == arcadeEndless {
			stageText = fmt.Sprintf("无尽守夜 · 第 %d 波", w.endlessWave)
		}
		if w.route != routeNone {
			stageText += " · " + routeName(w.route)
		}
		label(pt, 640, 20, ui.Span{Text: fitText(pt, stageText, 18, 700, 280), Size: 18, Weight: 700, Color: cCream, Font: fontSans})
		waveText := ""
		switch w.arcadeMode {
		case arcadeTraining:
			waveText = fmt.Sprintf("已击破 %d 次", w.trainingRounds)
		case arcadeBossRush:
			waveText = "击退当前首领"
		case arcadeEndless:
			waveText = "每三波择印 · 每五波首领"
			if endlessBossWave(w.endlessWave) {
				waveText = "首领波 · " + enemySpecFor(endlessBossKind(w.endlessWave)).name
			}
		default:
			wd := st.waves[w.wave]
			waveText = waveLabel(wd, w.wave) + " · 共" + ordinal(len(st.waves)) + "阵"
		}
		alive := 0
		for i := range w.enemies {
			if w.enemies[i].hp > 0 {
				alive++
				if enemySpecFor(w.enemies[i].kind).isBoss && boss == nil {
					boss = &w.enemies[i]
				}
			}
		}
		if boss != nil && w.arcadeMode == arcadeNone {
			waveText = "终阵 · " + enemySpecFor(boss.kind).name
		}
		label(pt, 640, 47, ui.Span{Text: waveText, Size: 14, Weight: 600, Color: cGoldSoft, Font: fontSans})
		textLeftMid(pt, 476, 56, ui.Span{Text: fmt.Sprintf("妖物 %d", alive), Size: 13, Weight: 600, Color: uiPaperFade, Font: fontSans}, false)
		textRightMid(pt, 804, 56, ui.Span{Text: formatTime(w.stageTime), Size: 13, Weight: 600, Color: uiPaperFade, Font: fontSans})

		if w.arcadeMode == arcadeTraining {
			labelMid(pt, 640, 81, ui.Span{Text: "无限刷新", Size: 12, Weight: 600, Color: uiSpirit, Font: fontSans})
			return
		}
		count, current := len(st.waves), w.wave
		switch w.arcadeMode {
		case arcadeBossRush:
			count, current = len(bossRushKinds), w.bossRushIndex
		case arcadeEndless:
			count, current = 5, (w.endlessWave-1)%5
		}
		startX := 640 - float64(count-1)*9
		for i := range count {
			x := startX + float64(i)*18
			switch {
			case i < current:
				fillCircle(pt, x, 80, 3.6, cGoldSoft.Alpha(.88))
			case i == current:
				fillCircle(pt, x, 80, 4.4, cCream)
				strokeCircle(pt, x, 80, 6.8, 1.3, cGold.Alpha(.62))
			default:
				fillCircle(pt, x, 80, 3.4, uiPaper.Alpha(.20))
			}
		}
	})
	if boss != nil {
		drawBossGauge(pt, boss)
	}

	// ---- Lantern charge, top right ---------------------------------------

	fullEnergy := pl.energy >= energyMax
	eAccent := uiSpirit
	if fullEnergy {
		eAccent = cGold
	}
	drawPanel(pt, right, 18, panelGlass, eAccent, 0)
	if w.burstDenyFX > 0 {
		a := float32(0.85)
		if !g.ui.reduced {
			a = float32(0.45 + 0.5*min(1, w.burstDenyFX/0.32))
		}
		pt.Stroke(ur(right.x-2, right.y-2, right.w+4, right.h+4), uiDanger.Alpha(a), 9, 2.4)
	}
	energyRatio := clamp01(g.ui.energy / float64(energyMax))
	energyGhost := clamp01(g.ui.energyUp)
	ex, ey := right.x+28, 56.0
	glow(pt, ex, ey, 32, eAccent, float32(0.12+0.06*energyRatio))
	fillCircle(pt, ex, ey, 20, eAccent.Alpha(0.10))
	strokeCircle(pt, ex, ey, 20, 1.4, eAccent.Alpha(0.58))
	drawRuneGlyph(pt, ex, ey, 30, upEnergy, eAccent)
	ultName := ultimateName(w.loadout.weapon)
	rightEdge := right.x + right.w - 16
	textX := right.x + 56
	if fullEnergy {
		hint := g.burstHint()
		drawKeyBadge(pt, rightEdge, 33, hint, true)
		width := rightEdge - keyBadgeWidth(pt, hint) - textX - 6
		drawButtonText(pt, textX, 33, ultName+" · 已就绪", width, 16, 800, cGold)
		glow(pt, right.x+right.w/2, 67, 95, cGold, .07)
	} else {
		textLeftMid(pt, textX, 33, ui.Span{Text: ultName + "能量", Size: 15, Weight: 700, Color: cGold, Font: fontSans}, false)
		textRightMid(pt, rightEdge, 33, ui.Span{Text: fmt.Sprintf("%d / %d", pl.energy, energyMax), Size: 15, Weight: 600, Color: uiPaperDim, Font: fontSans})
	}
	enX, enY, enW, enH := right.x+56, 54.0, right.w-72, 13.0
	pt.Fill(ur(enX, enY, enW, enH), ui.RGBA(255, 255, 255, 0.08), 6)
	if energyGhost > energyRatio {
		pt.Fill(ur(enX, enY, max(2, enW*energyGhost), enH), uiSpirit.Alpha(0.24), 6)
	}
	if energyRatio > 0 {
		pt.Fill(ur(enX, enY, max(2, enW*energyRatio), enH), eAccent.Alpha(0.95), 6)
	}
	pt.Fill(ur(enX+3, enY+2, max(0, enW*energyRatio-6), 2), ui.RGBA(255, 255, 255, 0.20), 1)
	pt.Stroke(ur(enX, enY, enW, enH), ui.RGBA(255, 230, 190, 0.22), 6, 1)
	if w.burstDenyFX > 0 {
		labelMid(pt, enX+enW/2, 84, ui.Span{Text: "灯能未满 · 主武命中/斩弹可充能", Size: 12, Weight: 600, Color: uiDanger, Font: fontSans})
	}

	if w.stageHasRiftTide() {
		g.drawRiftMeter(pt)
	}
	if g.replayActive {
		// The replay controls occupy the regular key legend area.
		return
	}
	// ---- Quiet bottom legend capsules; center stays open for the keeper ----
	hint := boxRect{x: 24, y: 680, w: 552, h: 32}
	drawPanel(pt, hint, 16, panelGlass, cGold, 0)
	legendSize := float32(13)
	if g.prefs.LargeText {
		legendSize = 15
	}
	legendText := g.bindLabel(bindAttack) + "/左键 主武  " + g.bindLabel(bindDash) + " 闪步  " +
		g.bindLabel(bindBurst) + "/右键 绝技  Esc/P 暂停"
	labelMid(pt, hint.x+hint.w/2, hint.y+hint.h/2, ui.Span{
		Text: fitText(pt, legendText, legendSize, 500, hint.w-22),
		Size: legendSize, Weight: 500, Color: uiPaperDim, Font: fontSans,
	})

	dash := boxRect{x: 1016, y: 680, w: 240, h: 32}
	dashAccent := uiSpirit
	if pl.dashCooldown > 0 {
		dashAccent = uiInkLine
	}
	drawPanel(pt, dash, 16, panelGlass, dashAccent, 0)
	if w.dashDenyFX > 0 {
		pt.Stroke(ur(dash.x-2, dash.y-2, dash.w+4, dash.h+4), uiDanger.Alpha(0.8), 18, 2)
	}
	textLeftMid(pt, 1032, 696, ui.Span{Text: "闪步", Size: 15, Weight: 700, Color: uiPaper, Font: fontSans}, false)
	ringX, ringY, ringR := 1094.0, 696.0, 11.0
	drawProgress := 1.0
	if pl.dashCooldown > 0 {
		drawProgress = clamp01(1 - pl.dashCooldown/max(0.01, w.dashCooldown()))
	}
	fillCircle(pt, ringX, ringY, ringR+2.5, ui.RGBA(4, 8, 20, 0.6))
	strokeCircle(pt, ringX, ringY, ringR, 2.2, ui.RGBA(255, 255, 255, 0.13))
	if drawProgress > 0.005 {
		strokeArc(pt, ringX, ringY, ringR, -math.Pi/2, -math.Pi/2+2*math.Pi*drawProgress, 3.0, uiSpirit.Alpha(0.92))
	}
	fillCircle(pt, ringX, ringY, 2.6, ringAccentFor(!g.ui.reduced, pl.dashCooldown <= 0, uiSpirit, t))
	if w.dashDenyFX > 0 {
		textRightMid(pt, 1238, 696, ui.Span{Text: "冷却中", Size: 14, Weight: 700, Color: uiDanger, Font: fontSans})
	} else if pl.dashCooldown > 0 {
		textRightMid(pt, 1238, 696, ui.Span{Text: fmt.Sprintf("%.1fs", pl.dashCooldown), Size: 14, Weight: 600, Color: uiPaperDim, Font: fontSans})
	} else {
		textRightMid(pt, 1238, 696, ui.Span{Text: "就绪", Size: 14, Weight: 700, Color: uiSpirit, Font: fontSans})
	}
	if g.muted {
		muted := boxRect{x: 908, y: 680, w: 96, h: 32}
		drawPanel(pt, muted, 16, panelAlert, uiDanger, 0)
		labelMid(pt, 956, 696, ui.Span{Text: "已静音", Size: 14, Weight: 700, Color: uiDanger, Font: fontSans})
	}

	g.drawBattleBanner(pt, 628.0)
	g.drawTutorialCard(pt)
}

// drawBossGauge paints the boss trough, its half-health marker and the phase
// label. Geometry stays at the established positions (bead below trough, cracks
// on shoulders) while the central label sits on a dark ink plate for contrast.
func drawBossGauge(pt *ui.Painter, boss *enemy) {
	by, bw, bh := 114.0, 512.0, 22.0
	bx := 640.0 - bw/2
	pt.Fill(ur(bx-3, by-3, bw+6, bh+6), ui.RGBA(5, 9, 22, 0.80), float32((bh+6)/2))
	br := float64(max(0, boss.hp)) / float64(max(1, boss.maxHP))
	fill := ui.RGBA(219, 127, 235, 0.94)
	if boss.phase >= 2 {
		fill = ui.RGBA(255, 126, 142, 0.96)
	}
	drawBar(pt, bx, by, bw, bh, br, fill, ui.RGBA(255, 255, 255, 0.08), ui.RGBA(255, 215, 184, 0.52), float32(bh/2))
	halfX := float32(bx + bw*0.5)
	if boss.phase >= 2 {
		seg(pt, halfX, float32(by-4), halfX, float32(by-1), 2.6, ui.RGBA(255, 238, 205, 0.88))
		seg(pt, halfX, float32(by+bh+1), halfX, float32(by+bh+8), 2.6, ui.RGBA(255, 238, 205, 0.88))
		glow(pt, float64(halfX), by+bh+4, 13, cGold, 0.30)
		fillCircle(pt, float64(halfX), by+bh+5, 2.4, ui.RGBA(255, 241, 214, 0.92))
		cracks := []struct {
			frac, dy float64
			dir      float32
		}{
			{0.075, -2, 1}, {0.115, 2, -1}, {0.885, 1, 1}, {0.925, -2, -1},
		}
		for _, c := range cracks {
			x := float32(bx + bw*c.frac)
			top, bot := float32(by+bh*0.5+c.dy-7), float32(by+bh*0.5+c.dy+6)
			seg(pt, x-2*c.dir, top, x+2*c.dir, top+4, 1.5, ui.RGBA(25, 9, 24, 0.62))
			seg(pt, x+2*c.dir, top+4, x-1*c.dir, bot-2, 1.5, ui.RGBA(25, 9, 24, 0.62))
			seg(pt, x+1.7*c.dir, top, x-1.7*c.dir, top+4, 0.9, ui.RGBA(255, 221, 212, 0.36))
		}
	} else {
		seg(pt, halfX, float32(by-2), halfX, float32(by-1), 1.8, ui.RGBA(255, 228, 190, 0.62))
		seg(pt, halfX, float32(by+bh+1), halfX, float32(by+bh+3), 1.8, ui.RGBA(255, 228, 190, 0.62))
	}
	// Dark central nameplate avoids pink/violet bar fill washing out the text.
	pt.Fill(ur(bx+72, by+1.5, bw-144, bh-3), ui.RGBA(8, 12, 26, 0.92), 8)
	phaseText := "一阶段"
	if boss.phase >= 2 {
		phaseText = "二阶段 · 魇狂"
		if boss.kind == kindXuanming {
			phaseText = "二阶段 · 玄冥怒潮"
		} else if boss.kind == kindTideWarden {
			phaseText = "二阶段 · 裂潮"
		}
	}
	labelMid(pt, 640, by+bh/2, ui.Span{
		Text: fmt.Sprintf("%s · %d/%d · %s", enemySpecFor(boss.kind).name, max(0, boss.hp), boss.maxHP, phaseText),
		Size: 14, Weight: 700, Color: uiPaper, Font: fontSans,
	})
}

func ringAccentFor(animated, ready bool, col ui.Color, t float64) ui.Color {
	if !animated || !ready {
		return col.Alpha(0.95)
	}
	return col.Alpha(float32(0.74 + 0.26*(0.5+0.5*math.Sin(t*5.2))))
}

func (g *nightGame) drawBattleBanner(pt *ui.Painter, bannerY float64) {
	w := g.w
	if w.bannerTime <= 0 || w.banner == "" {
		return
	}
	remaining := w.bannerTime
	total := w.bannerMax
	if total <= 0 || total < remaining {
		total = remaining
	}
	age := max(0, total-remaining)
	ease := clamp01(age / 0.20)
	ease = 1 - math.Pow(1-ease, 3)
	alpha := float32(1)
	if remaining < 0.30 {
		alpha = float32(clamp01(remaining / 0.30))
	}
	spanForMeasure := ui.Span{Text: w.banner, Size: 25, Weight: 800, Font: fontSerif}
	bw, _ := pt.MeasureText(0, spanForMeasure)
	fullW := float64(bw) + 68
	if fullW < 190 {
		fullW = 190
	}
	fullH := 40.0
	panelW, panelH := fullW, fullH
	if !g.ui.reduced && !g.ui.motionReduced {
		panelW = 46 + (fullW-46)*ease
		panelH = 14 + (fullH-14)*ease
		alpha *= 0.42 + 0.58*float32(ease)
	}
	panelX := 640 - panelW/2
	panelY := bannerY + (fullH-panelH)/2
	radius := float32(min(20, panelH/2))
	pt.Fill(ur(panelX, panelY, panelW, panelH), ui.RGBA(6, 11, 26, float32(0.88)*alpha), radius)
	pt.Stroke(ur(panelX, panelY, panelW, panelH), cGold.Alpha(0.40*alpha), radius, 1)
	if panelW > 120 {
		seg(pt, float32(panelX+24), float32(panelY+6), float32(panelX+panelW-24), float32(panelY+6), 1, cGold.Alpha(0.20*alpha))
		seg(pt, float32(panelX+24), float32(panelY+panelH-6), float32(panelX+panelW-24), float32(panelY+panelH-6), 1, cGold.Alpha(0.16*alpha))
		for _, x := range []float64{panelX + 13, panelX + panelW - 13} {
			y := float32(panelY + panelH/2)
			xf := float32(x)
			seg(pt, xf-3, y, xf, y-3, 1.4, cGold.Alpha(0.68*alpha))
			seg(pt, xf, y-3, xf+3, y, 1.4, cGold.Alpha(0.68*alpha))
			seg(pt, xf+3, y, xf, y+3, 1.4, cGold.Alpha(0.68*alpha))
			seg(pt, xf, y+3, xf-3, y, 1.4, cGold.Alpha(0.68*alpha))
		}
	}
	textScale := 1.0
	textAlpha := alpha
	if !g.ui.reduced && !g.ui.motionReduced {
		textScale = 0.88 + 0.12*ease
		textAlpha *= float32(ease)
	}
	span := ui.Span{
		Text: w.banner, Size: float32(25 * textScale), Weight: 800, Color: cGold.Alpha(textAlpha), Font: fontSerif,
		Shadow: ui.NewTextShadow(0, 2, 4, ui.RGBA(2, 5, 14, 0.75*textAlpha)),
	}
	if textAlpha > .01 {
		labelMid(pt, 640, panelY+panelH/2, span)
	}

	if !g.ui.reduced && !g.ui.motionReduced && total > 0.55 {
		start := min(0.24, total*0.28)
		end := max(start+0.01, total-0.34)
		if age >= start && age <= end {
			p := clamp01((age - start) / (end - start))
			env := math.Sin(p * math.Pi)
			x := float32(panelX + panelW*p)
			seg(pt, x, float32(panelY+8), x, float32(panelY+panelH-8), 12, cGold.Alpha(float32(0.08*env)*alpha))
			seg(pt, x, float32(panelY+9), x, float32(panelY+panelH-9), 1.4, cCream.Alpha(float32(0.38*env)*alpha))
		}
	}
}

func cPaper() ui.Color { return cCream }

// hpFillColor keeps the low-life warning red but removes alpha pulsing when
// reduced flashing is on, and otherwise holds a stable warm coral.
func hpFillColor(hp, maxHP int, t float64, reduced bool) ui.Color {
	ratio := float64(hp) / float64(max(1, maxHP))
	if ratio > 0.30 {
		return ui.RGBA(255, 181, 138, 0.96)
	}
	if reduced {
		return uiDanger
	}
	return ui.RGBA(255, 118, 116, float32(0.80+0.20*(0.5+0.5*math.Sin(t*9))))
}
