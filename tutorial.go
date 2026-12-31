package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// tutorial.go implements a non-blocking in-arena onboarding card on the first
// run. It never pauses combat, never spawns scripted hazards and never gates
// progress: each step advances on its real gameplay condition OR a fixed
// timeout, and players can skip at any moment (persisted as TutorialDone).

const tutorialStepCount = 4

func (g *nightGame) startTutorialIfNeeded() {
	if g.prefs.TutorialDone {
		g.tutorialActive = false
		return
	}
	g.tutorialActive = true
	g.tutorialStep = 0
	g.tutorialStepTime = 0
	g.tutorialMoved = 0
	g.tutorialSawDashCut = false
	g.tutorialPrevPos = g.w.player.pos
}

func (g *nightGame) finishTutorial() {
	g.tutorialActive = false
	g.tutorialStepTime = 0
	g.prefs.TutorialDone = true
	g.snd.uiClick(g.muted)
}

func (g *nightGame) advanceTutorialStep() {
	g.tutorialStep++
	g.tutorialStepTime = 0
	g.tutorialMoved = 0
	g.tutorialSawDashCut = false
	g.tutorialPrevPos = g.w.player.pos
	if g.tutorialStep >= tutorialStepCount {
		g.finishTutorial()
	}
}

// stepTutorial runs once per unpaused fixed update while the card is visible.
// Reading w.events here happens BEFORE game.go drains w.events.
func (g *nightGame) stepTutorial() {
	if !g.tutorialActive {
		return
	}
	w := g.w
	if w.state != stateBattle {
		// Entering between-stage panels keeps tutorial for next battle; leaving
		// run via title resets tutorialActive in abandonRunToTitle.
		return
	}
	if w.paused {
		return
	}
	// Reaching stage 2 proves the player already understands the basics.
	if w.stage > 0 {
		g.finishTutorial()
		return
	}

	d := w.player.pos.sub(g.tutorialPrevPos).len()
	g.tutorialPrevPos = w.player.pos
	g.tutorialMoved += d
	g.tutorialStepTime += stepTime
	for _, ev := range w.events {
		if ev == evCut || ev == evDash {
			g.tutorialSawDashCut = true
		}
	}

	switch g.tutorialStep {
	case 0: // Move
		if g.tutorialMoved >= 120 || g.tutorialStepTime >= 6 {
			g.advanceTutorialStep()
		}
	case 1: // Attack / first kill
		if w.stageKills > 0 || g.tutorialStepTime >= 9 {
			g.advanceTutorialStep()
		}
	case 2: // Dash or cut bullets
		if g.tutorialSawDashCut || w.player.dashCooldown > 0 || g.tutorialStepTime >= 10 {
			g.advanceTutorialStep()
		}
	case 3: // Perfect dodge (or timeout after generous window)
		if w.stageQtes > 0 || g.tutorialStepTime >= 10 {
			g.finishTutorial()
		}
	}
}

func (g *nightGame) tutorialCopy() (title, body string) {
	switch g.tutorialStep {
	case 0:
		return "引导 1/4 · 走位", fmt.Sprintf(
			"用 %s 或方向键移动，熟悉场地边界。", g.movementKeys())
	case 1:
		return "引导 2/4 · 主武", fmt.Sprintf(
			"按 %s 或鼠标左键攻击妖物，命中与斩弹会积攒灯能。", g.bindLabel(bindAttack))
	case 2:
		return "引导 3/4 · 闪步斩弹", fmt.Sprintf(
			"按 %s 闪步穿过红线；近战斩击与己方弹能抵消敌方弹幕。", g.bindLabel(bindDash))
	default:
		return "引导 4/4 · 完美闪避", fmt.Sprintf(
			"攻击命中前 %.2f 秒内按 %s 闪避，触发「迟滞」减速。", g.w.stats().qteWindow, g.bindLabel(bindDash))
	}
}

func (g *nightGame) drawTutorialCard(pt *ui.Painter) {
	w := g.w
	if !g.tutorialActive || w.state != stateBattle || w.paused {
		return
	}
	r := tutorialCardRect()
	drawPanel(pt, r, 6, panelGlass, uiSpirit, 0)
	for i := range 4 {
		col := uiInkLine
		if i <= g.tutorialStep {
			col = uiLamp
		}
		drawDiamond(pt, r.x+181+float64(i)*15, r.y+18, 4.5, col)
	}
	title, body := g.tutorialCopy()
	textLeftMid(pt, r.x+14, r.y+18, ui.Span{Text: title, Size: 13, Weight: 700, Color: uiSpirit, Font: fontSans}, false)

	skipT := uiTarget{kind: targetTutorialSkip}
	hv, _ := g.ui.hoverOf(skipT)
	skipR := tutorialSkipRect()
	drawPanel(pt, skipR, 11, panelRaised, uiSpirit, effHoverFocus(hv, 0))
	labelMid(pt, skipR.x+skipR.w/2, skipR.y+skipR.h/2, ui.Span{
		Text: "跳过", Size: 12, Weight: 600, Color: uiPaperDim, Font: fontSans,
	})

	lines := wrapCJK(pt, body, 13, 500, r.w-28)
	for i := 0; i < len(lines) && i < 2; i++ {
		textLeftMid(pt, r.x+14, r.y+43+float64(i)*19, ui.Span{
			Text: lines[i], Size: 13, Weight: 500, Color: uiPaper, Font: fontSans,
		}, false)
	}
}
