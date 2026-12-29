package main

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

// ui_challenge.go renders the batch 4C Ascension (A0-A5) and daily/custom seed
// challenge modal on Setup, plus keyboard-only seed code editing (Mygo Input has
// no text-stream API, so we capture discrete A-Z / 0-9 / Backspace keys).

const defaultCustomSeedCode = "NIGHT"

var seedCaptureKeys = [36]ui.Key{
	ui.KeyA, ui.KeyB, ui.KeyC, ui.KeyD, ui.KeyE, ui.KeyF, ui.KeyG, ui.KeyH, ui.KeyI, ui.KeyJ,
	ui.KeyK, ui.KeyL, ui.KeyM, ui.KeyN, ui.KeyO, ui.KeyP, ui.KeyQ, ui.KeyR, ui.KeyS, ui.KeyT,
	ui.KeyU, ui.KeyV, ui.KeyW, ui.KeyX, ui.KeyY, ui.KeyZ,
	ui.Key0, ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6, ui.Key7, ui.Key8, ui.Key9,
}

var seedCaptureLabels = [36]string{
	"A", "B", "C", "D", "E", "F", "G", "H", "I", "J",
	"K", "L", "M", "N", "O", "P", "Q", "R", "S", "T",
	"U", "V", "W", "X", "Y", "Z",
	"0", "1", "2", "3", "4", "5", "6", "7", "8", "9",
}

func (g *nightGame) ascensionProgress() ascensionProgress {
	if g.prof == nil {
		// Without a bound profile (pure view/unit tests), do not lock tiers.
		return ascensionProgress{unlocked: maxAscensionLevel, last: clampAscension(g.selectedAscension)}
	}
	return g.prof.ascensionProgressSnapshot()
}

func (g *nightGame) openChallenge() {
	if g.w.state != stateSetup {
		return
	}
	g.settingsOpen = false
	g.recordsOpen = false
	g.runeGridOpen = false
	g.talentsOpen = false
	g.challengeOpen = true
	g.seedEditing = false
	g.seedEditBackup = g.customSeedInput
	g.noticeText = ""
	// Clamp selected tier to currently unlocked tier.
	prog := g.ascensionProgress()
	if g.selectedAscension > clampAscension(prog.unlocked) {
		g.selectedAscension = clampAscension(prog.unlocked)
	}
	g.snd.uiClick(g.muted)
}

func (g *nightGame) closeChallenge() {
	g.challengeOpen = false
	g.seedEditing = false
	g.snd.uiClick(g.muted)
}

func (g *nightGame) beginSeedEdit() {
	g.setupMode = runModeCustom
	g.seedEditBackup = g.customSeedInput
	g.seedEditing = true
	g.snd.uiClick(g.muted)
}

func (g *nightGame) finishSeedEdit(apply bool) {
	if apply {
		g.customSeedInput = normalizeSeedInput(g.customSeedInput)
		if g.customSeedInput == "" {
			g.customSeedInput = defaultCustomSeedCode
		}
		g.setupMode = runModeCustom
	} else {
		g.customSeedInput = g.seedEditBackup
	}
	g.seedEditing = false
	g.snd.uiClick(g.muted)
}

func (g *nightGame) selectChallengeAscension(a int) {
	a = clampAscension(a)
	prog := g.ascensionProgress()
	if a > clampAscension(prog.unlocked) {
		g.noticeText = fmt.Sprintf("通关进阶 %s 后解锁 %s", ascensionName(max(0, a-1)), ascensionName(a))
		g.noticeUntil = g.steps + 180
		g.snd.uiClick(g.muted)
		return
	}
	g.selectedAscension = a
	g.setupMode = runModeNormal
	g.snd.uiClick(g.muted)
}

func (g *nightGame) setChallengeMode(m int) {
	switch m {
	case runModeDaily, runModeCustom:
		g.setupMode = m
	default:
		g.setupMode = runModeNormal
	}
	g.snd.uiClick(g.muted)
}

func (g *nightGame) randomizeCustomSeed() {
	entropy := uint64(time.Now().UnixNano()) ^ (uint64(g.steps) * 0x9e3779b97f4a7c15)
	code := encodeCrockford8(entropy & 0xffffffffff)
	g.customSeedInput = code
	g.setupMode = runModeCustom
	g.snd.uiClick(g.muted)
}

func (g *nightGame) fillTodaySeed() {
	code, _ := dailySeedCode(g.localDateStr())
	g.customSeedInput = code
	g.setupMode = runModeCustom
	g.snd.uiClick(g.muted)
}

// startRunFromSetup applies the selected Ascension or seed-challenge config onto
// world BEFORE calling world.StartRun() (whose NewRun/resetRun builds runMods and
// the run's metaBonuses snapshot and reseeds RNG streams from w.seed).
func (g *nightGame) startRunFromSetup() bool {
	w := g.w
	if w.state != stateSetup || !w.setupValid() {
		return false
	}
	g.challengeOpen = false
	g.seedEditing = false
	g.runDailyDate = ""

	switch g.setupMode {
	case runModeDaily:
		g.runDailyDate = g.localDateStr()
		code, seed := dailySeedCode(g.runDailyDate)
		w.runMode, w.ascension = runModeDaily, 0
		w.seedLabel = code
		w.seed = seed
		w.affixPos, w.affixNeg = pickDailyAffixes(seed)
	case runModeCustom:
		code := normalizeSeedInput(g.customSeedInput)
		if code == "" {
			code = defaultCustomSeedCode
			g.customSeedInput = code
		}
		seed := seedFromCode(code)
		w.runMode, w.ascension = runModeCustom, 0
		w.seedLabel = code
		w.seed = seed
		w.affixPos, w.affixNeg = pickDailyAffixes(seed)
	default:
		a := clampAscension(g.selectedAscension)
		if capA := g.ascensionProgress().unlocked; a > clampAscension(capA) {
			a = clampAscension(capA)
		}
		g.selectedAscension = a
		w.seed = g.nextNormalSeed
		w.runMode, w.ascension = normalizeRunModeForAscension(runModeNormal, a)
		w.seedLabel = ""
		w.affixPos, w.affixNeg = 0, 0
	}
	if !w.StartRun() {
		return false
	}
	if w.runMode == runModeNormal || w.runMode == runModeAscension {
		// An odd increment visits every uint64 once. The first run still uses
		// the injected seed, and no gameplay RNG draw is needed for the next.
		g.nextNormalSeed += 0x9e3779b97f4a7c15
		if g.prof != nil {
			g.prof.setLastAscension(w.ascension)
		}
	}
	g.runBonusNote = ""
	return true
}

func (g *nightGame) handleChallengeTarget(t uiTarget) {
	if !g.challengeOpen {
		return
	}
	switch t.kind {
	case targetChallengeClose:
		g.closeChallenge()
	case targetAscensionSelect:
		g.selectChallengeAscension(int(t.index))
	case targetChallengeMode:
		switch int(t.index) {
		case 1:
			g.setChallengeMode(runModeDaily)
		case 2:
			g.setChallengeMode(runModeCustom)
		default:
			g.setChallengeMode(runModeNormal)
		}
	case targetSeedInput:
		if g.seedEditing {
			g.finishSeedEdit(true)
		} else {
			g.beginSeedEdit()
		}
	case targetSeedRandom:
		g.randomizeCustomSeed()
	case targetSeedToday:
		g.fillTodaySeed()
	case targetSeedClear:
		g.customSeedInput = ""
		g.setupMode = runModeCustom
		g.snd.uiClick(g.muted)
	case targetChallengeApply:
		if g.seedEditing {
			g.finishSeedEdit(true)
		}
		g.closeChallenge()
	case targetChallengeStart:
		if g.seedEditing {
			g.finishSeedEdit(true)
		}
		g.closeChallenge()
		g.startRunFromSetup()
	}
}

func (g *nightGame) updateChallengeInput(in *game.Input, focused bool, leftClick bool, clickedTarget uiTarget) {
	if !focused {
		return
	}
	if g.seedEditing {
		if in.Pressed(ui.KeyEscape) {
			g.finishSeedEdit(false)
			return
		}
		if in.Pressed(ui.KeyEnter) || in.Pressed(ui.KeySpace) {
			g.finishSeedEdit(true)
			return
		}
		if in.Pressed(ui.KeyBackspace) {
			if len(g.customSeedInput) > 0 {
				g.customSeedInput = g.customSeedInput[:len(g.customSeedInput)-1]
				g.snd.uiClick(g.muted)
			}
			return
		}
		for i, k := range seedCaptureKeys {
			if in.Pressed(k) {
				if len(g.customSeedInput) < maxSeedCodeLen {
					g.customSeedInput += seedCaptureLabels[i]
					g.snd.uiClick(g.muted)
				} else {
					g.noticeText = "种子码最多 16 位字符"
					g.noticeUntil = g.steps + 120
				}
				break
			}
		}
		if leftClick && g.hasPointer {
			g.handleChallengeTarget(clickedTarget)
		}
		return
	}

	// Not editing seed text: navigation and shortcut keys.
	if in.Pressed(ui.KeyEscape) {
		g.closeChallenge()
		return
	}
	tierKeys := [6]ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6}
	for i, k := range tierKeys {
		if in.Pressed(k) {
			g.selectChallengeAscension(i)
			break
		}
	}
	switch {
	case in.Pressed(ui.KeyEnter):
		g.closeChallenge()
	case in.Pressed(ui.KeySpace):
		g.closeChallenge()
		g.startRunFromSetup()
	case in.Pressed(ui.KeyUp):
		g.selectChallengeAscension(max(0, g.selectedAscension-1))
	case in.Pressed(ui.KeyDown):
		maxA := clampAscension(g.ascensionProgress().unlocked)
		g.selectChallengeAscension(min(maxA, g.selectedAscension+1))
	case in.Pressed(ui.KeyN):
		g.setChallengeMode(runModeNormal)
	case in.Pressed(ui.KeyD):
		g.setChallengeMode(runModeDaily)
	case in.Pressed(ui.KeyC):
		g.beginSeedEdit()
	case in.Pressed(ui.KeyR):
		g.randomizeCustomSeed()
	}
	if leftClick && g.hasPointer {
		g.handleChallengeTarget(clickedTarget)
	}
}

// setupChallengeSummary is the compact label on Setup's left-column entry button.
func (g *nightGame) setupChallengeSummary() string {
	switch g.setupMode {
	case runModeDaily:
		code, _ := dailySeedCode(g.localDateStr())
		return fmt.Sprintf("每日挑战 · 码 %s", code)
	case runModeCustom:
		code := normalizeSeedInput(g.customSeedInput)
		if code == "" {
			code = defaultCustomSeedCode
		}
		return fmt.Sprintf("自定义种子 · %s", code)
	default:
		a := clampAscension(g.selectedAscension)
		if a == 0 {
			return "难度 · 普通守夜 A0"
		}
		return fmt.Sprintf("难度 · 进阶 %s", ascensionName(a))
	}
}

func ascensionTone(a int) ui.Color {
	switch clampAscension(a) {
	case 0:
		return uiJade
	case 1:
		return cGold
	case 2:
		return uiGoldSoft
	case 3:
		return uiLamp
	case 4:
		return ui.RGB(246, 166, 128)
	default:
		return ui.RGB(238, 128, 168)
	}
}

// drawAffixTwoLines paints 1 positive and 1 negative affix as two full-width lines.
func drawAffixTwoLines(pt *ui.Painter, x, y, maxW float64, posIdx, negIdx int) {
	posName, negName := "—", "—"
	posDesc, negDesc := "", ""
	if posIdx >= 0 && posIdx < len(positiveAffixes) {
		posName = positiveAffixes[posIdx].Name
		posDesc = positiveAffixes[posIdx].Desc
	}
	if negIdx >= 0 && negIdx < len(negativeAffixes) {
		negName = negativeAffixes[negIdx].Name
		negDesc = negativeAffixes[negIdx].Desc
	}
	drawTagChip(pt, x, y, 72, 22, "正·"+posName, 11, uiJade)
	textLeftMid(pt, x+80, y+11, ui.Span{Text: fitText(pt, posDesc, 12, 500, maxW-84), Size: 12, Weight: 500, Color: uiPaper, Font: fontSans}, false)
	drawTagChip(pt, x, y+26, 72, 22, "负·"+negName, 11, uiDanger)
	textLeftMid(pt, x+80, y+37, ui.Span{Text: fitText(pt, negDesc, 12, 500, maxW-84), Size: 12, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
}

func (g *nightGame) drawChallengeScreen(pt *ui.Painter) {
	prog := g.ascensionProgress()
	unlocked := clampAscension(prog.unlocked)

	pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGBA(3, 7, 18, 0.84), 0)
	panel := challengePanelRect()
	drawPanel(pt, panel, 22, panelRaised, cGold, 0)
	glow(pt, 640, 56, 340, cGold, 0.09)

	textLeft(pt, 166, 56, ui.Span{Text: "进阶难度 · 种子挑战", Size: 30, Weight: 800, Color: uiPaper, LetterSpacing: 2, Font: fontSerif}, true)
	textLeftMid(pt, 166, 116, ui.Span{
		Text: "普通/进阶与种子挑战互斥 · 种子挑战固定 A0 基础 + 1 正 1 负词缀，只记场次胜场，不刷新最佳通关时间",
		Size: 13, Weight: 500, Color: uiPaperDim, Font: fontSans,
	}, false)
	ch, cp := g.ui.hoverOf(uiTarget{kind: targetChallengeClose})
	drawSecondaryButton(pt, challengeCloseRect(), "返回", "Esc", ch, cp, 0, cGold)

	// --- Left: Ascension A0..A5 ---
	textLeft(pt, 166, 142, ui.Span{Text: "进阶难度 A0–A5", Size: 15, Weight: 700, Color: cGold, Font: fontSans}, false)
	textRightMid(pt, 652, 152, ui.Span{Text: fmt.Sprintf("已解锁至 A%d · 1–6 或 ↑↓ 选阶", unlocked), Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans})
	for a := 0; a <= maxAscensionLevel; a++ {
		r := ascensionRowRect(a)
		locked := a > unlocked
		sel := g.setupMode == runModeNormal && g.selectedAscension == a
		acc := ascensionTone(a)
		hv, _ := g.ui.hoverOf(uiTarget{kind: targetAscensionSelect, index: int16(a)})
		tone := panelGlass
		if sel {
			tone = panelRaised
		}
		drawPanel(pt, r, 10, tone, acc, effHoverFocus(hv, selectionFocus(sel)))
		nameCol := uiPaper
		subCol := uiPaperDim
		if locked {
			nameCol = uiPaperFade
			subCol = uiPaperFade
		}
		// Badge
		fillCircle(pt, r.x+28, r.y+27, 18, acc.Alpha(0.14))
		strokeCircle(pt, r.x+28, r.y+27, 18, 1.2, acc.Alpha(0.5))
		labelMid(pt, r.x+28, r.y+27, ui.Span{Text: fmt.Sprintf("A%d", a), Size: 13, Weight: 800, Color: acc, Font: fontSans})

		title := "普通守夜（A0）"
		if a > 0 {
			title = fmt.Sprintf("进阶 %s", ascensionName(a))
		}
		textLeftMid(pt, r.x+54, r.y+18, ui.Span{Text: title, Size: 14, Weight: 700, Color: nameCol, Font: fontSans}, false)
		summary := ascensionSummaryText(a)
		textLeftMid(pt, r.x+54, r.y+38, ui.Span{Text: fitText(pt, summary, 11, 500, 330), Size: 11, Weight: 500, Color: subCol, Font: fontSans}, false)

		// Right side: lock badge or best time + wins.
		if locked {
			drawTagChip(pt, r.x+r.w-86, r.y+15, 70, 24, "未解锁", 11, uiPaperFade)
		} else {
			bt := "最佳 —"
			if prog.bestTime[a] > 0 {
				bt = "最佳 " + formatProfileTime(prog.bestTime[a])
			}
			textRightMid(pt, r.x+r.w-14, r.y+18, ui.Span{Text: bt, Size: 12, Weight: 700, Color: cGold, Font: fontSans})
			textRightMid(pt, r.x+r.w-14, r.y+38, ui.Span{Text: fmt.Sprintf("通关 %d 次", prog.wins[a]), Size: 11, Weight: 500, Color: uiPaperFade, Font: fontSans})
		}
	}

	detail := ascensionDetailRect()
	drawPanel(pt, detail, 12, panelHollow, ascensionTone(g.selectedAscension), 0)
	textLeftMid(pt, detail.x+16, detail.y+22, ui.Span{
		Text: "解锁规则与保护机制", Size: 13, Weight: 700, Color: cGold, Font: fontSans,
	}, false)
	rule1 := fmt.Sprintf("当前已解锁至 A%d · 通关当前最高解锁阶即可解锁下一阶（封顶 A5）。", unlocked)
	rule2 := "下限保护：闪避窗≥0.18s · Boss冲锋≥0.70s/扇形≥0.40s/环弹≥0.45s（绝不瞬发）"
	textLeftMid(pt, detail.x+16, detail.y+46, ui.Span{Text: fitText(pt, rule1, 12, 500, detail.w-32), Size: 12, Weight: 500, Color: uiPaperDim, Font: fontSans}, false)
	textLeftMid(pt, detail.x+16, detail.y+68, ui.Span{Text: fitText(pt, rule2, 12, 500, detail.w-32), Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans}, false)

	// --- Right: Mode cards & custom seed editor ---
	textLeft(pt, 676, 142, ui.Span{Text: "对局模式与种子词缀", Size: 15, Weight: 700, Color: cGold, Font: fontSans}, false)
	textRightMid(pt, 1114, 152, ui.Span{Text: "N 普通/进阶 · D 每日 · C 编辑种子", Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans})

	// Mode 0: Normal / Ascension
	r0 := challengeModeCardRect(0)
	sel0 := g.setupMode == runModeNormal
	drawPanel(pt, r0, 12, panelGlass, cGold, selectionFocus(sel0))
	if sel0 {
		pt.Stroke(ur(r0.x, r0.y, r0.w, r0.h), cGold.Alpha(0.9), 12, 1.6)
	}
	textLeftMid(pt, r0.x+18, r0.y+22, ui.Span{
		Text: challengeModeLabel(runModeNormal, g.selectedAscension, ""), Size: 16, Weight: 800, Color: cGold, Font: fontSans,
	}, false)
	textLeftMid(pt, r0.x+18, r0.y+47, ui.Span{
		Text: fitText(pt, fmt.Sprintf("灯屑结算倍率 ×%s · 计入普通/进阶最佳与专精时间", compactNum(ascensionModsFor(g.selectedAscension).shardMul)), 12, 500, r0.w-36),
		Size: 12, Weight: 500, Color: uiPaperDim, Font: fontSans,
	}, false)
	textLeftMid(pt, r0.x+18, r0.y+65, ui.Span{
		Text: "通关当前最高解锁阶解锁下一阶；普通 A0 最佳仍记入生涯最快通关",
		Size: 11, Weight: 500, Color: uiPaperFade, Font: fontSans,
	}, false)

	// Mode 1: Daily challenge
	dateStr := g.localDateStr()
	dailyCode, dailySeed := dailySeedCode(dateStr)
	dp, dn := pickDailyAffixes(dailySeed)
	r1 := challengeModeCardRect(1)
	sel1 := g.setupMode == runModeDaily
	drawPanel(pt, r1, 12, panelGlass, uiSpirit, selectionFocus(sel1))
	if sel1 {
		pt.Stroke(ur(r1.x, r1.y, r1.w, r1.h), uiSpirit.Alpha(0.9), 12, 1.6)
	}
	textLeftMid(pt, r1.x+18, r1.y+20, ui.Span{Text: "每日种子挑战", Size: 16, Weight: 800, Color: uiSpirit, Font: fontSans}, false)
	dailyClaimed := prog.dailyDate == dateStr && dateStr != ""
	bonusText, bonusCol := "今日首胜 +6 灯屑（未领）", cGold
	if dailyClaimed {
		bonusText, bonusCol = "今日首胜奖励已领取", uiJade
	}
	textRightMid(pt, r1.x+r1.w-16, r1.y+20, ui.Span{Text: bonusText, Size: 12, Weight: 700, Color: bonusCol, Font: fontSans})
	textLeftMid(pt, r1.x+18, r1.y+40, ui.Span{
		Text: fmt.Sprintf("日期 %s · 种子码 %s（固定 A0 + 1正1负）", dateStr, dailyCode), Size: 12, Weight: 600, Color: uiPaperDim, Font: fontSans,
	}, false)
	drawAffixTwoLines(pt, r1.x+18, r1.y+52, r1.w-36, dp, dn)

	// Mode 2: Custom seed challenge
	r2 := challengeModeCardRect(2)
	sel2 := g.setupMode == runModeCustom
	drawPanel(pt, r2, 12, panelGlass, uiLamp, selectionFocus(sel2))
	if sel2 {
		pt.Stroke(ur(r2.x, r2.y, r2.w, r2.h), uiLamp.Alpha(0.9), 12, 1.6)
	}
	custCode := normalizeSeedInput(g.customSeedInput)
	if custCode == "" {
		custCode = defaultCustomSeedCode
	}
	custSeed := seedFromCode(custCode)
	cpIdx, cnIdx := pickDailyAffixes(custSeed)
	textLeftMid(pt, r2.x+18, r2.y+20, ui.Span{Text: "自定义种子挑战", Size: 16, Weight: 800, Color: uiLamp, Font: fontSans}, false)
	textRightMid(pt, r2.x+r2.w-16, r2.y+20, ui.Span{Text: "不刷新最佳时间", Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans})
	textLeftMid(pt, r2.x+18, r2.y+40, ui.Span{
		Text: fitText(pt, fmt.Sprintf("种子码 %s · 词缀随码实时确定，同码同操作可复现", custCode), 12, 600, r2.w-36), Size: 12, Weight: 600, Color: uiPaperDim, Font: fontSans,
	}, false)
	drawAffixTwoLines(pt, r2.x+18, r2.y+52, r2.w-36, cpIdx, cnIdx)

	// Seed input box (editable focus ring).
	inR := seedInputBoxRect()
	ih, _ := g.ui.hoverOf(uiTarget{kind: targetSeedInput})
	boxAcc := uiPaperFade
	if sel2 {
		boxAcc = uiLamp
	}
	if g.seedEditing {
		boxAcc = cGold
	}
	drawPanel(pt, inR, 10, panelHollow, boxAcc, effHoverFocus(ih, 0))
	if g.seedEditing {
		pt.Stroke(ur(inR.x, inR.y, inR.w, inR.h), cGold.Alpha(0.85), 10, 1.6)
		cur := ""
		if int(g.steps/24)%2 == 0 {
			cur = "|"
		}
		txt := g.customSeedInput + cur
		textLeftMid(pt, inR.x+16, inR.y+21, ui.Span{Text: fitText(pt, txt, 16, 700, inR.w-175), Size: 16, Weight: 700, Color: uiPaper, Font: fontSans}, false)
		textRightMid(pt, inR.x+inR.w-14, inR.y+21, ui.Span{Text: fmt.Sprintf("%d/%d Enter完成 Esc取消", len(g.customSeedInput), maxSeedCodeLen), Size: 11, Weight: 500, Color: cGoldSoft, Font: fontSans})
	} else if g.customSeedInput == "" {
		textLeftMid(pt, inR.x+16, inR.y+21, ui.Span{
			Text: fmt.Sprintf("点击或按 C 输入种子码（留空默认 %s）", defaultCustomSeedCode), Size: 12, Weight: 500, Color: uiPaperFade, Font: fontSans,
		}, false)
	} else {
		textLeftMid(pt, inR.x+16, inR.y+21, ui.Span{Text: g.customSeedInput, Size: 16, Weight: 700, Color: uiPaper, Font: fontSans}, false)
		textRightMid(pt, inR.x+inR.w-14, inR.y+21, ui.Span{Text: "点击编辑", Size: 11, Weight: 500, Color: uiPaperFade, Font: fontSans})
	}

	// Seed tool buttons.
	for _, item := range []struct {
		r      boxRect
		text   string
		target uiTarget
		acc    ui.Color
	}{
		{seedRandomBtnRect(), "随机种子 (R)", uiTarget{kind: targetSeedRandom}, cGold},
		{seedTodayBtnRect(), "填入今日种子", uiTarget{kind: targetSeedToday}, uiSpirit},
		{seedClearBtnRect(), "清空输入", uiTarget{kind: targetSeedClear}, uiPaperDim},
	} {
		hv, pr := g.ui.hoverOf(item.target)
		drawMiniButton(pt, item.r, item.text, item.acc, false, hv, pr)
	}

	// Confirm / start buttons.
	ah, ap := g.ui.hoverOf(uiTarget{kind: targetChallengeApply})
	sh, sp := g.ui.hoverOf(uiTarget{kind: targetChallengeStart})
	drawMiniButton(pt, challengeApplyRect(), "确认返回 (Enter)", cGold, false, ah, ap)
	drawMiniButton(pt, challengeStartRect(), "提灯出发 (Space)", uiJade, !g.w.setupValid(), sh, sp)

	footer := "1–6 选进阶阶数 · ↑↓ 调阶 · N 普通/进阶 · D 每日挑战 · C 编辑自定义种子 · R 随机种子 · Enter 确认返回 · Esc 关闭"
	if g.seedEditing {
		footer = "种子输入中：A–Z / 0–9 追加字符，Backspace 删尾（最多 16 位），Enter 完成编辑，Esc 放弃本次修改"
	}
	footerCol := uiPaperFade
	if g.noticeText != "" && g.steps <= g.noticeUntil {
		footer, footerCol = g.noticeText, uiLamp
	}
	labelMid(pt, 640, 664, ui.Span{Text: fitText(pt, footer, 12, 500, 960), Size: 12, Weight: 500, Color: footerCol, Font: fontSans})
}

func formatRunBonusNote(dailyBonus, newUnlock int) string {
	switch {
	case dailyBonus > 0 && newUnlock > 0:
		return fmt.Sprintf("每日首胜奖励 +%d 灯屑已入账 · 新解锁进阶 %s", dailyBonus, ascensionName(newUnlock))
	case dailyBonus > 0:
		return fmt.Sprintf("每日首胜奖励 +%d 灯屑已入账", dailyBonus)
	case newUnlock > 0:
		return fmt.Sprintf("新进阶难度解锁 · %s 可在战前整备「进阶/种子」中选择", ascensionName(newUnlock))
	default:
		return ""
	}
}
