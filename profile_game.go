package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

// achievementToastSteps is how many fixed steps (about 4 seconds at 60 Hz) a
// newly unlocked achievement stays on screen.
const achievementToastSteps = 240

// attachProfile binds a store to the game and applies saved preferences and
// loadout. main wires the real user profile; tests attach their own temp store
// so a run never touches the player's files.
func (g *nightGame) attachProfile(s *profileStore) {
	g.prof = s
	if s == nil {
		return
	}
	p := s.snapshot()
	g.muted = p.Settings.Muted
	g.ui.reduced = p.Settings.ReducedFlash
	if p.HasLoadout && validProfileLoadout(p.Loadout) {
		g.w.loadout = p.Loadout.toLoadout()
	}
}

// syncProfile persists the current settings and setup loadout. The store skips
// disk writes when nothing changed, so calling it every Update is cheap.
func (g *nightGame) syncProfile() {
	if g.prof == nil {
		return
	}
	g.prof.setSettings(profileSettings{Muted: g.muted, ReducedFlash: g.ui.reduced})
	if g.w.loadout.valid() {
		g.prof.setLoadout(loadoutToProfileLoadout(g.w.loadout))
	}
}

// abandonRunToTitle ends the active run (from the pause menu) and folds its
// kills, time and perfect dodges into the profile before the world resets.
func (g *nightGame) abandonRunToTitle() {
	g.onRunEnded(false)
	g.w.ToTitle()
}

// recordRunTransitions folds state changes that finish or advance a run into
// the profile. It must run after input handling but before the world is reset
// by anything other than abandonRunToTitle.
func (g *nightGame) recordRunTransitions(prev gameState) {
	w := g.w
	switch {
	case w.state == stateIntro && prev == stateSetup:
		if g.prof != nil {
			g.prof.recordRunStart()
		}
	case w.state == stateStageClear && prev != stateStageClear:
		if g.prof == nil || len(w.stageSummaries) == 0 {
			return
		}
		last := w.stageSummaries[len(w.stageSummaries)-1]
		g.announceAchievements(g.prof.recordStageClear(last.stage, last.hits == 0))
	case w.state == stateVictory && prev != stateVictory:
		g.onRunEnded(true)
	case w.state == stateDefeat && prev != stateDefeat:
		g.onRunEnded(false)
	}
}

func (g *nightGame) maxRuneLevel() int {
	highest := 0
	for _, lvl := range g.w.levels {
		if lvl > highest {
			highest = lvl
		}
	}
	return highest
}

// onRunEnded records a finished or abandoned run. It reads world fields before
// the world is reset; victory runs already have every stage in stageSummaries,
// while a defeat or pause-abandon still carries the current stage's counters.
func (g *nightGame) onRunEnded(victory bool) {
	if g.prof == nil {
		return
	}
	w := g.w
	qtes := 0
	for _, s := range w.stageSummaries {
		qtes += s.qtes
	}
	if w.state == stateBattle || w.state == stateDefeat {
		qtes += w.stageQtes
	}
	g.announceAchievements(g.prof.recordRunEnd(runOutcome{
		Victory:  victory,
		Stage:    w.stage + 1,
		Seconds:  w.runTime,
		Kills:    w.kills,
		Qtes:     qtes,
		Retries:  w.retries,
		MaxLevel: g.maxRuneLevel(),
	}))
}

// announceAchievements flashes a toast for the first newly unlocked badge and
// notes how many others lit up at the same moment.
func (g *nightGame) announceAchievements(defs []achievementDef) {
	if len(defs) == 0 {
		return
	}
	first := defs[0]
	g.toastTitle = first.Name
	g.toastDesc = first.Desc
	if len(defs) > 1 {
		g.toastTitle = fmt.Sprintf("%s 等 %d 项印记", first.Name, len(defs))
	}
	g.toastAt = g.steps
}

// drawAchievementToast paints the transient "新印记点亮" banner at the top of
// the canvas. It fades in over ten steps and out over the last twenty-four.
func (g *nightGame) drawAchievementToast(pt *ui.Painter) {
	if g.toastTitle == "" {
		return
	}
	elapsed := g.steps - g.toastAt
	if elapsed < 0 || elapsed >= achievementToastSteps {
		return
	}
	enter := clamp01(float64(elapsed) / 10)
	leave := clamp01(float64(achievementToastSteps-elapsed) / 24)
	a := float32(enter * leave)
	if a <= 0 {
		return
	}
	const toastW = 480.0
	r := boxRect{x: (canvasW - toastW) / 2, y: 26 - (1-enter)*10, w: toastW, h: 82}
	drawPanel(pt, r, 16, panelRaised, uiLamp, 0)
	cy := r.y + r.h/2
	gx := r.x + 44
	glow(pt, gx, cy, 30, uiLamp, 0.22*a)
	pt.Fill(ur(gx-20, cy-20, 40, 40), ui.RGBA(255, 215, 132, 0.10), 20)
	strokeCircle(pt, gx, cy, 20, 1.4, cGold.Alpha(0.75*a))
	labelMid(pt, gx, cy, ui.Span{Text: "印", Size: 20, Weight: 800, Color: cGold.Alpha(a), Font: fontSerif})
	textLeftMid(pt, r.x+78, r.y+22, ui.Span{Text: "新印记点亮", Size: 12, Weight: 700, Color: cGold.Alpha(a), Font: fontSans, LetterSpacing: 2}, false)
	textLeftMid(pt, r.x+78, r.y+44, ui.Span{Text: g.toastTitle, Size: 19, Weight: 800, Color: uiPaper.Alpha(a), Font: fontSerif}, false)
	textLeftMid(pt, r.x+78, r.y+66, ui.Span{Text: g.toastDesc, Size: 13, Weight: 500, Color: uiPaperDim.Alpha(a), Font: fontSans}, false)
}
