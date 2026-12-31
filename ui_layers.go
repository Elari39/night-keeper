package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
)

func joinStartingNames(skills []upgradeKind) string {
	names := make([]string, 0, len(skills))
	for _, k := range skills {
		if k >= 0 && k < upgradeCount {
			names = append(names, upgradeDefs[k].name)
		}
	}
	if len(names) == 0 {
		return "无"
	}
	return strings.Join(names, " · ")
}

func drawLayerRibbonHeader(pt *ui.Painter, bm *ui.Bitmap, r boxRect, alpha float32) {
	if bm == nil {
		return
	}
	pt.Clip(ur(r.x, r.y, r.w, r.h), 5, func() {
		pt.ImageRegion(bm, ui.Rect{}, ur(r.x, r.y, r.w, r.h), ui.ImageOptions{Tint: ui.RGBA(255, 175, 130, alpha*.65)})
		pt.FillGradient(ur(r.x, r.y, r.w, r.h*0.45), ui.LinearGradient{
			Angle: 0, From: uiInkRaised.Alpha(.72), To: uiInkRaised.Alpha(0),
		}, 0)
		pt.FillGradient(ur(r.x, r.y+r.h*0.45, r.w, r.h*0.55), ui.LinearGradient{
			Angle: 180, From: uiInkRaised.Alpha(0), To: uiInkRaised.Alpha(.96),
		}, 0)
	})
}

func stageBossName(st *stageDef) string {
	for _, wave := range st.waves {
		if wave.boss {
			for _, group := range wave.groups {
				if spec := enemySpecFor(group.kind); spec.isBoss {
					return spec.name
				}
			}
		}
	}
	return ""
}

func (g *nightGame) drawIntroLayer(pt *ui.Painter) {
	w := g.w
	st := &stageDefs[w.stage]
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(3, 6, 16, 0.66), 0)

	slideY(pt, (1-g.ui.enter(0, 16))*12, func() {
		panel := introPanelRect()
		drawPanel(pt, panel, 26, panelRaised, cGold, 0)
		drawLayerRibbonHeader(pt, g.art.uiBannerRibbon, boxRect{x: panel.x + 16, y: panel.y + 10, w: panel.w - 32, h: 160}, 0.44)
		// Soft central scrim guarantees title contrast over decorative ribbon.
		pt.Fill(ur(320, 102, 640, 108), uiInkDeep.Alpha(.32), 24)

		cx := float32(640)

		textLeft(pt, 284, 80, ui.Span{Text: fmt.Sprintf("%s / 共%d关", st.label, len(stageDefs)), Size: 14, Weight: 700, Color: cGold, LetterSpacing: 1, Font: fontSans}, false)
		if w.route != routeNone {
			drawTagChip(pt, 900, 78, 96, 28, routeName(w.route), 15, cGold)
		}
		drawChapterMark(pt, cx, 98, "入 夜", 14, cGold.Alpha(0.88))
		labelShadow(pt, cx, 124, ui.Span{Text: st.name, Size: 48, Weight: 800, Color: uiPaper, LetterSpacing: 4, Font: fontSerif})
		labelMid(pt, 640, 206, ui.Span{Text: st.tagline, Size: 16, Weight: 500, Color: uiPaperDim, Font: fontSans})
		if w.runMode != runModeNormal || w.ascension > 0 {
			modeLine := challengeModeLabel(w.runMode, w.ascension, w.seedLabel)
			if w.runMode == runModeDaily || w.runMode == runModeCustom {
				pi, ni := max(0, min(3, w.affixPos)), max(0, min(3, w.affixNeg))
				posName, negName := positiveAffixes[pi].Name, negativeAffixes[ni].Name
				modeLine = fmt.Sprintf("%s · 正·%s / 负·%s（固定 A0 难度）", modeLine, posName, negName)
			} else {
				modeLine = fmt.Sprintf("%s · %s", modeLine, ascensionSummaryText(w.ascension))
			}
			labelMid(pt, 640, 228, ui.Span{Text: fitText(pt, modeLine, 12, 700, 680), Size: 12, Weight: 700, Color: uiLamp, Font: fontSans})
		}
		seg(pt, 292, 244, 988, 244, 1, ui.RGBA(203, 213, 232, 0.18))

		textLeft(pt, 292, 258, ui.Span{Text: "今夜目标", Size: 13, Weight: 700, Color: cGold, LetterSpacing: 1, Font: fontSans}, false)
		objective := fmt.Sprintf("清退%s阵妖物，点亮下一盏灯", ordinal(len(st.waves)))
		if name := stageBossName(st); name != "" {
			objective = "击败" + name + "，斩断这一夜"
		}
		textLeft(pt, 292, 280, ui.Span{Text: objective, Size: 22, Weight: 700, Color: uiPaper, Font: fontSerif}, false)

		hero := heroDefs[w.loadout.hero]
		ha := heroAccent(w.loadout.hero)
		wa := weaponAccent(w.loadout.weapon)
		leftChip := boxRect{x: 292, y: 318, w: 344, h: 34}
		rightChip := boxRect{x: 650, y: 318, w: 338, h: 34}
		drawPanel(pt, leftChip, 10, panelHollow, ha, 0)
		pt.Stroke(ur(leftChip.x, leftChip.y, leftChip.w, leftChip.h), ha.Alpha(0.32), 10, 1)
		textLeftMid(pt, leftChip.x+16, leftChip.y+17, ui.Span{
			Text: "守夜人  " + hero.name + " · " + hero.title, Size: 14, Weight: 600, Color: uiPaper, Font: fontSans,
		}, false)
		drawPanel(pt, rightChip, 10, panelHollow, wa, 0)
		pt.Stroke(ur(rightChip.x, rightChip.y, rightChip.w, rightChip.h), wa.Alpha(0.32), 10, 1)
		drawWeaponGlyph(pt, rightChip.x+22, rightChip.y+17, 24, w.loadout.weapon, wa)
		textLeftMid(pt, rightChip.x+44, rightChip.y+17, ui.Span{
			Text: "灯器  " + w.weaponLabel() + " · " + w.loadout.weapon.class().String(), Size: 14, Weight: 600, Color: uiPaper, Font: fontSans,
		}, false)
		if effect := w.activeEncounterText(); effect != "" {
			textRightMid(pt, 988, 293, ui.Span{Text: effect, Size: 14, Weight: 700, Color: uiSpirit, Font: fontSans})
		}

		drawKeycapRow(pt, 640, 376, 696, [][2]string{
			{g.movementKeys() + " / 方向键", "移动"},
			{g.attackHint(), "主武"},
			{g.bindLabel(bindDash), "闪步"},
			{g.burstHint(), "绝技"},
			{"Esc / P", "暂停"},
		}, 13, cGold)

		labelMid(pt, 640, 426, ui.Span{Text: resonanceLabel(w.stats().resonances), Size: 15, Weight: 700, Color: cGold, Font: fontSans})
		drawRuneChipFlowInBand(pt, 640, 444, 510, 696, leveledChipItems(w.levels), 14, 28, 6, "尚未配置开局灯印")
		hint := "灯能蓄满可施绝技 · 完美闪避触发迟滞 · 暂停可查共鸣效果"
		if w.route != routeNone {
			hint = routeName(w.route) + "   ·   " + routeHint(w.route, st)
		}
		labelMid(pt, 640, 528, ui.Span{Text: hint, Size: 15, Weight: 600, Color: uiPaperDim, Font: fontSans})

		cta := introCTARect()
		hov, prs := g.ui.hoverOf(uiTarget{kind: targetIntroCTA})
		drawPrimaryButton(pt, cta, "入夜 · 开始战斗", "Enter", hov, prs, 0, false, g.art.uiCrest, g.ambientTime(), g.ui.reduced)
		label(pt, cx, 626, ui.Span{Text: "点击按钮或内容区空白处入场 · 失焦自动暂停", Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans})
	})
}

func (g *nightGame) drawPauseLayer(pt *ui.Painter) {
	w := g.w
	st := &stageDefs[w.stage]
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(2, 5, 14, 0.74), 0)

	slideY(pt, (1-g.ui.enter(0, 14))*10, func() {
		drawPauseRunes(pt, w)
		panel := boxRect{x: 356, y: 66, w: 568, h: 564}
		glow(pt, 640, 336, 330, cGold, 0.05)
		drawPanel(pt, panel, 24, panelRaised, cGold, 0)

		cx := float32(640)
		drawChapterMark(pt, cx, 84, "夜 行 暂 歇", 14, cGold.Alpha(0.85))
		labelShadow(pt, cx, 104, ui.Span{Text: "暂 停", Size: 36, Weight: 800, Color: uiPaper, LetterSpacing: 8, Font: fontSerif})
		pauseHint := w.activeEncounterText()
		if pauseHint == "" {
			pauseHint = "夜还长，先歇一口气。"
		}
		label(pt, cx, 151, ui.Span{Text: fitText(pt, pauseHint, 15, 500, 510), Size: 15, Weight: 500, Color: uiPaperDim, Font: fontSans})
		pauseLocation := st.label + " · " + st.name
		switch w.arcadeMode {
		case arcadeTraining:
			pauseLocation = "训练场 · " + enemySpecFor(w.trainingEnemy).name
		case arcadeBossRush:
			pauseLocation = fmtBossRushBanner(w.bossRushIndex, bossRushKinds[w.bossRushIndex])
		case arcadeEndless:
			pauseLocation = fmt.Sprintf("无尽守夜 · 第 %d 波", w.endlessWave)
		}
		label(pt, cx, 177, ui.Span{
			Text: fmt.Sprintf("%s · 用时 %s · 灯命 %d/%d", pauseLocation, formatTime(w.stageTime), w.player.hp, w.player.maxHP),
			Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans,
		})
		drawHairline(pt, 396, 257, 488, uiBrass.Alpha(.58))
	})

	rows := pauseRows()
	keys := []string{"Esc / P", "R", "T", "M", "F"}
	actions := []string{"继续夜行", retryLabel(w), "返回标题", "静音开关", "低特效"}
	subtitles := []string{"返回战场", "生命回满 · 保留灯印", "结束本轮 · 清空灯印"}
	for i, row := range rows {
		target := pauseRowTarget(i)
		hover, pressed := g.ui.hoverOf(target)
		focus := 0.0
		if g.pauseFocusVisible && g.pauseFocus == i {
			focus = 1.0
		}
		eh := effHoverFocus(hover, focus)
		dy := buttonOffsetY(eh, pressed, false)
		tone := panelGlass
		if eh > 0.2 {
			tone = panelRaised
		}
		slideY(pt, dy, func() {
			drawFocusRingRect(pt, row, 12, focus)
			drawPanel(pt, row, 12, tone, cGold, eh)
			rr := ur(row.x, row.y, row.w, row.h)
			if eh > 0 {
				pt.Stroke(rr, cGold.Alpha(float32(0.22+0.46*eh)), 7, 1.4)
				pt.Fill(ur(row.x+1, row.y+10, 3, row.h-20), cGold.Alpha(float32(0.35+0.55*eh)), 2)
			}
			kx := row.x + 14
			kw := drawKeycap(pt, kx, row.y+11, keys[i], 13, cGold, float32(0.86+0.14*eh))
			textLeftMid(pt, kx+kw+14, row.y+23, ui.Span{
				Text: actions[i], Size: 18, Weight: 700, Color: uiPaper.Alpha(float32(0.90 + 0.10*eh)), Font: fontSans,
			}, false)

			switch i {
			case 3:
				drawSwitchRowRight(pt, row, g.muted, "静音", "有声")
			case 4:
				drawSwitchRowRight(pt, row, g.ui.reduced, "开启", "关闭")
			default:
				textRightMid(pt, row.x+row.w-20, row.y+23, ui.Span{
					Text: subtitles[i], Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans,
				})
			}
		})
	}
	psHover, psPressed := g.ui.hoverOf(uiTarget{kind: targetSettingsOpen})
	drawSecondaryButton(pt, pauseSettingsRect(), "设置", "O", psHover, psPressed, 0, cGold)
	csHover, csPressed := g.ui.hoverOf(uiTarget{kind: targetCombatStatsOpen})
	drawSecondaryButton(pt, pauseCombatStatsRect(), "属性", "I", csHover, csPressed, 0, uiSpirit)
	rpHover, rpPressed := g.ui.hoverOf(uiTarget{kind: targetPauseReplay})
	drawSecondaryButton(pt, pauseReplayRect(), "回放", "V", rpHover, rpPressed, 0, uiSpirit)

	label(pt, 640, 548, ui.Span{Text: "↑/↓ 或 W/S 选择 · Enter 执行当前项 · I 查看战斗属性", Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans})
	bottomHint := "Esc/P 继续 · V 回放 · M 静音 · F 减闪 · L 灯录 · O 设置"
	bottomColor := uiPaperFade
	if hint := g.saveWarningHint(); hint != "" {
		bottomHint = hint
		bottomColor = uiDanger
	}
	label(pt, 640, 572, ui.Span{Text: bottomHint, Size: 13, Weight: 500, Color: bottomColor, Font: fontSans})
}

func retryLabel(w *world) string {
	switch w.arcadeMode {
	case arcadeTraining:
		return "重新训练"
	case arcadeBossRush:
		return "重试本轮"
	case arcadeEndless:
		return "从首波重试"
	}
	return "重试本关"
}

func stageHealLabel(w *world) string {
	if w.draftCtx == draftEndlessWave {
		return fmt.Sprintf("波间回复 %.0f%%", endlessHealFraction*100)
	}
	if w.draftCtx == draftResumeBattle {
		return "战斗中强化"
	}
	return fmt.Sprintf("过关回复 %.0f%%", w.stageHealFraction()*100)
}

func (g *nightGame) drawUpgradeLayer(pt *ui.Painter) {
	w := g.w
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(3, 6, 16, 0.78), 0)
	glow(pt, 640, 300, 460, cGold, 0.06)
	drawBitmapAlpha(pt, g.art.uiBannerRibbon, boxRect{x: 290, y: 18, w: 700, h: 138}, 0.34)
	pt.Fill(ur(360, 44, 560, 108), ui.RGBA(5, 10, 24, 0.42), 28)

	cx := float32(640)
	chapter := stageDefs[w.stage].label + " · 阵线已清"
	switch w.draftCtx {
	case draftEndlessWave:
		chapter = fmt.Sprintf("无尽守夜 · 第 %d 波已清", w.endlessWave-1)
	case draftResumeBattle:
		chapter = "战斗中强化"
	}
	label(pt, cx, 34, ui.Span{Text: chapter, Size: 14, Weight: 700, Color: cGold, LetterSpacing: 2, Font: fontSans})
	labelShadow(pt, cx, 56, ui.Span{Text: "择一枚灯印，继续夜行", Size: 38, Weight: 800, Color: uiPaper, LetterSpacing: 3, Font: fontSerif})
	label(pt, cx, 118, ui.Span{
		Text: "按 1–3 直接选印，←/→（A/D）选牌后 Enter 确认，或点击牌面 · R 重骰", Size: 15, Weight: 500, Color: uiPaperDim, Font: fontSans,
	})
	healPill := boxRect{x: 420, y: 148, w: 440, h: 34}
	drawPanel(pt, healPill, 17, panelGlass, uiJade, 0)
	labelMid(pt, 640, 165, ui.Span{
		Text: fmt.Sprintf("%s   ·   当前灯命 %d / %d", stageHealLabel(w), w.player.hp, w.player.maxHP), Size: 15, Weight: 600, Color: uiJade, Font: fontSans,
	})

	// Reroll button on the right of the heal pill (no overlap with cards below).
	rr := upgradeRerollRect()
	rt := uiTarget{kind: targetUpgradeReroll}
	rhv, rpv := g.ui.hoverOf(rt)
	rerollDisabled := w.freeRerolls <= 0 && w.rerollTokens <= 0
	rerollLabel := "重骰已用完"
	rerollKey := "R"
	if w.freeRerolls > 0 {
		rerollLabel = fmt.Sprintf("重骰·免费×%d", w.freeRerolls)
		if w.rerollTokens > 0 {
			rerollLabel = fmt.Sprintf("免费×%d · 符×%d", w.freeRerolls, w.rerollTokens)
		}
	} else if w.rerollTokens > 0 {
		rerollLabel = fmt.Sprintf("重骰·符×%d", w.rerollTokens)
	}
	rerollAccent := cGold
	if rerollDisabled {
		rerollAccent = uiPaperFade
	}
	drawSecondaryButton(pt, rr, rerollLabel, rerollKey, rhv, rpv, 0, rerollAccent)
	drawDraftFocus(pt, w)

	cards := upgradeCardRects()
	for i, card := range cards {
		if i >= len(w.choices) {
			break
		}
		kind := w.choices[i]
		def := upgradeDefs[kind]
		acc := runeTone(kind)
		level := w.levels[kind]
		target := uiTarget{kind: targetUpgradeCard, index: int16(i)}
		hover, pressed := g.ui.hoverOf(target)
		focus := 0.0
		if g.upgradeFocus == i {
			focus = 1
		}
		eh := effHoverFocus(hover, focus)
		dy := buttonOffsetY(eh, pressed, false)
		slideY(pt, dy, func() {
			drawFocusRingRect(pt, card, 22, focus)
			drawPanel(pt, card, 22, panelRaised, acc, eh)
			pt.FillGradient(ur(card.x+2, card.y+2, card.w-4, 108), ui.LinearGradient{
				Angle: 180, From: acc.Alpha(float32(0.13 + 0.07*eh)), To: acc.Alpha(0),
			}, 6)
			pt.Stroke(ur(card.x, card.y, card.w, card.h), acc.Alpha(float32(0.50+0.38*eh)), 7, float32(1.5+0.8*eh))
			if eh > 0 {
				glow(pt, card.x+card.w/2, card.y+88, 112, acc, float32(0.12*eh))
			}

			drawChoiceBadge(pt, card.x+20, card.y+16, fmt.Sprintf("%d", i+1), 14, acc, 0.55+0.35*eh)
			lvText := "新灯印 · Lv.1"
			if level > 0 {
				lvText = fmt.Sprintf("Lv.%d → Lv.%d", level, min(maxUpgradeLevel, level+1))
			}
			textLeftMid(pt, card.x+64, card.y+29, ui.Span{Text: lvText, Size: 14, Weight: 700, Color: cGoldSoft, Font: fontSans}, false)
			if w.matchesDraftFocus(kind) {
				drawTagChip(pt, card.x+174, card.y+16, 56, 26, "契合", 14, cGold)
			}
			// maxUpgradeLevel (3) level pips: current rank filled, next rank outlined in spirit cyan.
			for pip := range maxUpgradeLevel {
				px := card.x + 246 + float64(pip)*28
				py := card.y + 26.0
				pr := ur(px, py, 20, 6)
				switch {
				case pip < level:
					pt.Fill(pr, acc.Alpha(0.92), 3)
				case pip == level && level < maxUpgradeLevel:
					pt.Fill(pr, uiSpirit.Alpha(0.26), 3)
					pt.Stroke(pr, uiSpirit.Alpha(0.92), 3, 1.6)
				default:
					pt.Fill(pr, ui.RGBA(255, 255, 255, 0.12), 3)
				}
			}

			ccx := card.x + card.w/2
			cy := card.y + 88
			glow(pt, ccx, cy, 56, acc, 0.20)
			strokeCircle(pt, ccx, cy, 38, 1, acc.Alpha(0.28))
			fillCircle(pt, ccx, cy, 34, acc.Alpha(0.11))
			strokeCircle(pt, ccx, cy, 34, 1.4, acc.Alpha(0.42))
			drawRuneGlyph(pt, ccx, cy, 54, kind, acc)
			drawStar(pt, ccx-55, cy, 6, acc.Alpha(.68))
			drawStar(pt, ccx+55, cy, 6, acc.Alpha(.68))

			labelShadow(pt, float32(ccx), float32(card.y+130), ui.Span{
				Text: def.name, Size: 32, Weight: 800, Color: uiPaper, LetterSpacing: 3, Font: fontSerif,
			})
			label(pt, float32(ccx), float32(card.y+180), ui.Span{
				Text: fitText(pt, def.short, 18, 700, 296), Size: 18, Weight: 700, Color: acc, Font: fontSans,
			})
			seg(pt, float32(card.x+28), float32(card.y+212), float32(card.x+card.w-28), float32(card.y+212), 1, acc.Alpha(0.22))

			// Before -> after preview box, wrapped cleanly without clipping.
			pbox := boxRect{x: card.x + 22, y: card.y + 222, w: 296, h: 64}
			pt.Fill(ur(pbox.x, pbox.y, pbox.w, pbox.h), acc.Alpha(0.075), 12)
			pt.Stroke(ur(pbox.x, pbox.y, pbox.w, pbox.h), acc.Alpha(0.22), 12, 1)
			previewText := w.upgradePreview(kind)
			pLines := wrapCJK(pt, previewText, 15, 700, 272)
			if len(pLines) <= 1 {
				label(pt, float32(ccx), float32(card.y+244), ui.Span{
					Text: previewText, Size: 15, Weight: 700, Color: uiSpirit, Font: fontSans,
				})
			} else {
				for j := 0; j < 2 && j < len(pLines); j++ {
					label(pt, float32(ccx), float32(card.y+232+float64(j)*22), ui.Span{
						Text: pLines[j], Size: 15, Weight: 700, Color: uiSpirit, Font: fontSans,
					})
				}
			}

			drawResonancePreview(pt, w, kind, ccx, card.y+309)

			action := ur(card.x+20, card.y+334, card.w-40, 32)
			pt.Fill(action, acc.Alpha(float32(0.09+0.15*eh)), 9)
			pt.Stroke(action, acc.Alpha(float32(0.28+0.42*eh)), 9, 1.2)
			actionLabel, actionColor := "选择此印  →", acc
			if evolution := w.draftEvolutionLabel(kind); evolution != "" {
				actionLabel, actionColor = evolution, uiLamp
			}
			labelMid(pt, ccx, card.y+350, ui.Span{
				Text: actionLabel, Size: 16, Weight: 700, Color: actionColor.Alpha(float32(0.88 + 0.12*eh)), Font: fontSans,
			})
		})
	}

	nextIndex := min(w.stage+1, len(stageDefs)-1)
	nextLabel := "下一关：" + stageDefs[nextIndex].label + " · " + stageDefs[nextIndex].name
	if w.draftCtx == draftEndlessWave {
		nextLabel = fmt.Sprintf("无尽守夜 · 选印后进入第 %d 波", w.endlessWave)
	} else if w.draftCtx == draftResumeBattle {
		nextLabel = "强化生效后将立即返回当前战斗"
	} else if w.stage+1 >= len(stageDefs) {
		nextLabel = "关卡已尽：择印后查阅本轮结算"
	} else if w.nextRoute != routeNone {
		nextLabel += "  ·  " + routeName(w.nextRoute)
	}
	label(pt, cx, 636, ui.Span{Text: nextLabel, Size: 17, Weight: 700, Color: cGoldSoft, Font: fontSans})
	recipe := evolutionRecipes[w.loadout.weapon]
	evolution := recipe.pair() + " → " + recipe.name
	if recipe.ready(&w.levels) {
		evolution = "已凑齐 · " + recipe.name
	}
	labelMid(pt, 241, 153, ui.Span{Text: evolution, Size: 15, Weight: 700, Color: uiLamp, Font: fontSans})
	labelMid(pt, 241, 177, ui.Span{Text: evolutionEffects[w.loadout.weapon], Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans})
	footText := resonanceLabel(w.stats().resonances) + "   ·   同印升级不重复计数"
	footColor := uiPaperFade
	if g.noticeText != "" && g.steps < g.noticeUntil {
		footText = g.noticeText
		footColor = uiLamp
	}
	label(pt, cx, 666, ui.Span{Text: footText, Size: 13, Weight: 500, Color: footColor, Font: fontSans})
}

func (g *nightGame) drawStageClearLayer(pt *ui.Painter) {
	w := g.w
	st := &stageDefs[w.stage]
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(3, 6, 16, 0.70), 0)

	slideY(pt, (1-g.ui.enter(0, 16))*12, func() {
		panel := stageClearPanelRect()
		glow(pt, 640, 260, 360, cGold, 0.08)
		drawPanel(pt, panel, 26, panelRaised, cGold, 0)
		drawLayerRibbonHeader(pt, g.art.uiBannerRibbon, boxRect{x: panel.x + 18, y: panel.y + 8, w: panel.w - 36, h: 166}, 0.42)
		pt.Fill(ur(310, 98, 660, 104), uiInkDeep.Alpha(.32), 24)

		cx := float32(640)
		drawChapterMark(pt, cx, 76, st.label+" · "+st.name, 15, cGold)
		labelShadow(pt, cx, 98, ui.Span{Text: "灯火未熄", Size: 44, Weight: 800, Color: uiPaper, LetterSpacing: 6, Font: fontSerif})

		sum := stageSummary{stage: w.stage, time: w.stageTime, kills: w.stageKills, qtes: w.stageQtes, hits: w.stageHits}
		if n := len(w.stageSummaries); n > 0 && w.stageSummaries[n-1].stage == w.stage {
			sum = w.stageSummaries[n-1]
		}
		const tileW, tileH, gap = 176.0, 80.0, 14.0
		tileX := 640 - (tileW*4+gap*3)/2
		tiles := [][2]string{
			{fmt.Sprintf("%d", sum.kills), "清退妖物"},
			{formatTime(sum.time), "阵线用时"},
			{fmt.Sprintf("%d", sum.qtes), "完美闪避"},
			{fmt.Sprintf("%d", sum.hits), "承伤次数"},
		}
		for i, tile := range tiles {
			drawStatTile(pt, tileX+float64(i)*(tileW+gap), 174, tileW, tileH, tile[0], tile[1], cGold, 0.55)
		}

		drawTagChip(pt, 267, 268, 150, 32, stageHealLabel(w), 14, uiJade)
		textLeftMid(pt, 432, 284, ui.Span{
			Text: fmt.Sprintf("当前灯命 %d / %d   ·   入场次数 %d", w.player.hp, w.player.maxHP, w.attempts), Size: 15, Weight: 500, Color: uiPaper, Font: fontSans,
		}, false)

		if w.route != routeNone {
			textRightMid(pt, 1012, 284, ui.Span{Text: routeName(w.route) + " · 已过关", Size: 15, Weight: 600, Color: cGoldSoft, Font: fontSans})
		}
		if w.canPickRoute() && w.offer.kind != encounterNone {
			g.drawEncounter(pt)
		} else {
			drawRuneChipFlowInBand(pt, 640, 308, 386, 746, leveledChipItems(w.levels), 14, 28, 6, "本轮尚未择印强化")
		}
		labelMid(pt, 640, 405, ui.Span{Text: fitText(pt, w.clearBuildLabel(), 14, 700, 742), Size: 14, Weight: 700, Color: cGold, Font: fontSans})
		seg(pt, 274, 418, 1006, 418, 1, ui.RGBA(203, 213, 232, 0.16))
		ctaText := "继续 · 查阅灯录"
		if w.canPickRoute() {
			g.drawRouteChoices(pt)
			ctaText = "确认路线 · 选印"
			if w.offer.accepted {
				ctaText = "确认奇遇与路线"
			}
		} else {
			labelMid(pt, 640, 482, ui.Span{Text: "最后一盏灯已点明 · 继续查看本轮完整灯录", Size: 17, Weight: 600, Color: uiPaperDim, Font: fontSans})
		}

		cta := stageClearCTARect()
		hov, prs := g.ui.hoverOf(uiTarget{kind: targetStageClearCTA})
		drawPrimaryButton(pt, cta, ctaText, "Enter / Space", hov, prs, 0, false, g.art.uiCrest, g.ambientTime(), g.ui.reduced)
		label(pt, cx, 638, ui.Span{Text: "点击按钮或内容区空白处继续", Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans})
	})
}

func (g *nightGame) drawDefeatLayer(pt *ui.Painter) {
	w := g.w
	st := &stageDefs[w.stage]
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(8, 4, 12, 0.76), 0)

	slideY(pt, (1-g.ui.enter(0, 16))*12, func() {
		panel := defeatPanelRect()
		glow(pt, 640, 360, 340, uiDanger, 0.05)
		drawPanel(pt, panel, 26, panelAlert, uiDanger, 0)

		cx := float32(640)
		chapter := "灯 火 熄 灭"
		if w.arcadeMode == arcadeTraining {
			chapter = "训 练 暂 止"
		} else if w.arcadeMode == arcadeBossRush {
			chapter = "连 战 暂 止"
		} else if w.arcadeMode == arcadeEndless {
			chapter = "无 尽 暂 止"
		}
		drawChapterMark(pt, cx, 76, chapter, 15, uiDanger)
		labelShadow(pt, cx, 102, ui.Span{Text: "夜行暂止", Size: 50, Weight: 800, Color: uiPaper, LetterSpacing: 6, Font: fontSerif})
		location := fmt.Sprintf("止步于 %s  ·  %s", st.label, st.name)
		if w.arcadeMode == arcadeTraining {
			location = "训练靶：" + enemySpecFor(w.trainingEnemy).name + "  ·  练习不会记录战绩"
		} else if w.arcadeMode == arcadeBossRush {
			location = fmt.Sprintf("Boss 连战第 %d / %d 轮  ·  练习不会记录战绩", w.bossRushIndex+1, len(bossRushKinds))
		} else if w.arcadeMode == arcadeEndless {
			location = fmt.Sprintf("无尽守夜 · 第 %d 波  ·  练习不会记录战绩", w.endlessWave)
		}
		if w.route != routeNone {
			location += "  ·  " + routeName(w.route)
		}
		label(pt, cx, 184, ui.Span{Text: location, Size: 17, Weight: 600, Color: cGoldSoft, Font: fontSans})
		seg(pt, 272, 224, 1008, 224, 1, ui.RGBA(236, 196, 196, 0.16))

		const tileW, tileH, gap = 224.0, 78.0, 16.0
		tileX := 640 - (tileW*3+gap*2)/2
		tiles := [][2]string{
			{fmt.Sprintf("%d", w.kills), "击败妖魔"},
			{formatTime(w.runTime), "战斗用时"},
			{fmt.Sprintf("%d", w.attempts), "入场次数"},
		}
		for i, tile := range tiles {
			drawStatTile(pt, tileX+float64(i)*(tileW+gap), 236, tileW, tileH, tile[0], tile[1], uiDanger, 0.45)
		}

		drawFatalHit(pt, w.fatal)
		drawRuneChipFlowInBand(pt, 640, 414, 492, 704, leveledChipItems(w.levels), 14, 28, 6, "尚未获得关间灯印强化")
		retryHint := "重试回满灯命，保留灯印、路线与奇遇效果"
		if w.arcadeMode != arcadeNone {
			retryHint = retryLabel(w) + "，回满灯命并保留灯印"
		}
		label(pt, cx, 498, ui.Span{
			Text: "开局灯印  " + joinStartingNames(w.loadout.skills) + "     /     " + retryHint, Size: 14, Weight: 500, Color: uiPaperDim, Font: fontSans,
		})

		rt := defeatRetryRect()
		rh, rp := g.ui.hoverOf(uiTarget{kind: targetDefeatRetry})
		drawPrimaryButton(pt, rt, retryLabel(w), "R / Enter", rh, rp, 0, false, g.art.uiCrest, g.ambientTime(), g.ui.reduced)

		tt := defeatTitleRect()
		th, tp := g.ui.hoverOf(uiTarget{kind: targetDefeatTitle})
		drawSecondaryButton(pt, tt, "返回标题", "T", th, tp, 0, uiDanger)

		foot := "点击「" + retryLabel(w) + "」或内容区空白处重试 · 夜还长，灯仍会再亮"
		if g.replayAvailable() {
			foot = "V 查看本关回放 · " + foot
		}
		label(pt, cx, 616, ui.Span{Text: foot, Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans})
	})
}

func (g *nightGame) drawVictoryLayer(pt *ui.Painter) {
	w := g.w
	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(3, 6, 17, 0.72), 0)

	t := g.ambientTime()
	// Ambient lights drift behind the card so they never speckle text or buttons.
	for i := range 16 {
		a := float64(i)*math.Pi/8 + t*0.08
		r := 470 + 30*math.Sin(float64(i)*1.7)
		x := 640 + math.Cos(a)*r
		y := 350 + math.Sin(a)*r*0.66
		glow(pt, x, y, 12+4*math.Sin(a*3+t), cGold, 0.13)
	}

	slideY(pt, (1-g.ui.enter(0, 18))*14, func() {
		panel := victoryPanelRect()
		glow(pt, 640, 230, 390, cGold, 0.10)
		drawPanel(pt, panel, 28, panelRaised, cGold, 0)
		// Dawn hero banner blends down into the solid ink panel.
		if g.art.uiBannerDawn != nil {
			brect := ur(220, 44, 840, 168)
			pt.Clip(brect, 4, func() {
				pt.ImageRegion(g.art.uiBannerDawn, ui.Rect{}, brect, ui.ImageOptions{})
				pt.FillGradient(ur(220, 176, 840, 36), ui.LinearGradient{
					Angle: 180, From: uiInkRaised.Alpha(0), To: uiInkRaised,
				}, 0)
			})
		}

		cx := float32(640)
		chapter := ordinal(len(stageDefs)) + " 关 尽 破"
		title := "魇散灯明"
		desc := stageBossName(&stageDefs[len(stageDefs)-1]) + "已伏诛，潮门重明，长夜重新有了灯火。"
		if w.arcadeMode == arcadeBossRush {
			chapter = "双 首 伏 诛"
			title = "连战告捷"
			desc = "两位首领已伏诛。本次试炼不计入主线战绩。"
		}
		drawChapterMark(pt, cx, 210, chapter, 14, cGold)
		labelShadow(pt, cx, 230, ui.Span{Text: title, Size: 44, Weight: 800, Color: cGold, LetterSpacing: 6, Font: fontSerif})
		label(pt, cx, 292, ui.Span{Text: desc, Size: 16, Weight: 500, Color: uiPaper, Font: fontSans})
		seg(pt, 250, 322, 1030, 322, 1, ui.RGBA(203, 213, 232, 0.16))

		const tileW, tileH, gap = 184.0, 76.0, 14.0
		tileX := 640 - (tileW*4+gap*3)/2
		tiles := [][2]string{
			{fmt.Sprintf("%d", w.kills), "击败妖魔"},
			{formatTime(w.runTime), "战斗用时"},
			{fmt.Sprintf("%d", w.runQtes), "完美闪避"},
			{fmt.Sprintf("%d", w.runHits), "承伤次数"},
		}
		for i, tile := range tiles {
			drawStatTile(pt, tileX+float64(i)*(tileW+gap), 332, tileW, tileH, tile[0], tile[1], cGold, 0.75)
		}
		label(pt, cx, 416, ui.Span{
			Text: fmt.Sprintf("守夜人 %s   ·   灯器 %s   ·   重试 %d 次", heroDefs[w.loadout.hero].name, w.weaponLabel(), w.retries),
			Size: 15, Weight: 600, Color: uiPaperDim, Font: fontSans,
		})
		drawRuneChipFlowInBand(pt, 640, 446, 520, 796, leveledChipItems(w.levels), 14, 28, 6, "本轮尚未择印强化")
		summary := "本轮未触发共鸣"
		if active := w.stats().resonances; active != 0 {
			summary = resonanceLabel(active)
		}
		if path := routeHistory(w.stageSummaries); path != "" {
			summary = path + "     /     " + summary
		}
		labelMid(pt, 640, 540, ui.Span{Text: fitText(pt, summary, 14, 600, 790), Size: 14, Weight: 600, Color: uiLamp, Font: fontSans})

		pr := victoryPrimaryRect()
		ph, pp := g.ui.hoverOf(uiTarget{kind: targetVictoryPrimary})
		drawPrimaryButton(pt, pr, "回到整备，再战一轮", "Enter / Space", ph, pp, 0, false, g.art.uiCrest, t, g.ui.reduced)

		tr := victoryTitleRect()
		th, tp := g.ui.hoverOf(uiTarget{kind: targetVictoryTitle})
		drawSecondaryButton(pt, tr, "返回标题", "T", th, tp, 0, cGold)

		// Keep the reward visible even with a full rune band and raised buttons.
		if g.runBonusNote != "" {
			labelMid(pt, 640, 651, ui.Span{Text: fitText(pt, g.runBonusNote, 15, 700, 780), Size: 15, Weight: 700, Color: cGold, Font: fontSans})
		} else if g.replayAvailable() {
			label(pt, cx, 640, ui.Span{Text: "V 查看本关回放 · 灯在人在，夜再长也能走到天亮。", Size: 14, Weight: 600, Color: cGoldSoft, Font: fontSerif})
		} else {
			label(pt, cx, 640, ui.Span{Text: "灯在人在，夜再长也能走到天亮。", Size: 14, Weight: 600, Color: cGoldSoft, Font: fontSerif})
		}
	})
}
