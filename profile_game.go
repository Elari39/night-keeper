package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// achievementToastSteps is how many fixed steps (about 4 seconds at 60 Hz) a
// newly unlocked achievement stays on screen.
const achievementToastSteps = 240

// saveRetryIntervalSteps throttles automatic retries after a failed save.
const saveRetryIntervalSteps = 120 // 2 seconds at 60 Hz

// attachProfile binds a store to the game and applies saved preferences and
// loadout. main wires the real user profile; tests attach their own temp store
// so a run never touches the player's files.
func (g *nightGame) attachProfile(s *profileStore) {
	g.prof = s
	g.segCommittedKills = 0
	g.segCommittedQtes = 0
	g.segCommittedTime = 0
	g.runDefeats = 0
	g.segCommittedElite = 0
	g.segCommittedEnemyMask = 0
	g.stageShardsMask = 0
	g.runSettled = false
	if s == nil {
		return
	}
	p := s.snapshot()
	g.cosmeticTone = p.Meta.CosmeticSelected
	g.selectedAscension = clampAscension(min(p.Meta.LastAscension, p.Meta.AscensionUnlocked))
	g.w.nextMetaBonuses = metaBonusesFor(p.Meta.TalentLevels)
	g.applyLiveSettings(p.Settings)
	if p.HasLoadout && validProfileLoadout(p.Loadout) {
		g.w.loadout = p.Loadout.toLoadout()
	}
}

// syncProfile persists settings and setup loadout ONLY when they differ from
// the store's current values, and periodically retries a failed write. An idle
// frame does zero mutations, zero clones and zero allocations; a fresh profile
// also stays HasLoadout=false until the player actually edits the loadout.
func (g *nightGame) syncProfile() {
	if g.prof == nil {
		return
	}
	if g.queryFullscreen != nil {
		g.fullscreen = g.queryFullscreen()
	}
	// Persist settled non-fullscreen window content size at most once per second
	// when it actually moved (never resizes the window back -> no feedback loop).
	// Content and tracking sizes may round in opposite directions at fractional DPI.
	const windowRoundingTolerance = 1
	if !g.fullscreen && (g.queryMaximized == nil || !g.queryMaximized()) &&
		g.viewContentW >= minWindowContentW-windowRoundingTolerance && g.viewContentH >= minWindowContentH-windowRoundingTolerance &&
		g.steps-g.lastWindowSaveStep >= 60 {
		wInt := max(minWindowContentW, int(math.Round(g.viewContentW)))
		hInt := max(minWindowContentH, int(math.Round(g.viewContentH)))
		if absInt(wInt-g.prefs.WindowW) >= 4 || absInt(hInt-g.prefs.WindowH) >= 4 {
			g.prefs.WindowW = wInt
			g.prefs.WindowH = hInt
			g.lastWindowSaveStep = g.steps
		}
	}
	wantSettings := g.liveSettings()
	if wantSettings != g.prof.settings() {
		g.prof.setSettings(wantSettings)
	}
	if g.w.loadout.valid() && !g.prof.loadoutMatches(g.w.loadout) {
		g.prof.setLoadout(loadoutToProfileLoadout(g.w.loadout))
	}
	// Stage upcoming meta snapshot (applied into w.metaBonuses only on resetRun).
	g.w.nextMetaBonuses, g.cosmeticTone = g.prof.metaPrefsSnapshot()
	if g.prof.hasPendingWrite() && g.steps-g.lastSaveRetryStep >= saveRetryIntervalSteps {
		g.lastSaveRetryStep = g.steps
		_ = g.prof.retrySave()
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (g *nightGame) resetSegmentBaseline() {
	g.segCommittedKills = 0
	g.segCommittedQtes = 0
	g.segCommittedTime = 0
	g.segCommittedElite = 0
	g.segCommittedEnemyMask = 0
}

// currentSegmentDelta returns the part of the live attempt counters that has
// not yet been folded into lifetime totals. Only stage-local counters are used
// (never cumulative w.kills / w.runTime), so a stage retry can never double-count.
func (g *nightGame) currentSegmentDelta() runSegment {
	return runSegment{
		Seconds:   max(0, g.w.stageTime-g.segCommittedTime),
		Kills:     max(0, g.w.stageKills-g.segCommittedKills),
		Qtes:      max(0, g.w.stageQtes-g.segCommittedQtes),
		Stage:     g.w.stage + 1,
		Elites:    max(0, g.w.stageEliteKills-g.segCommittedElite),
		EnemyMask: g.w.seenEnemyMask &^ g.segCommittedEnemyMask,
	}
}

func (g *nightGame) markSegmentCommitted() {
	g.segCommittedKills = g.w.stageKills
	g.segCommittedQtes = g.w.stageQtes
	g.segCommittedTime = g.w.stageTime
	g.segCommittedElite = g.w.stageEliteKills
	g.segCommittedEnemyMask = g.w.seenEnemyMask
}

// commitCurrentSegment folds uncommitted live-attempt kills/qtes/time into the
// profile. Committed pieces are never added again, even if stageSummaries or
// stage counters remain visible on later screens.
func (g *nightGame) commitCurrentSegment(extraDefeat bool) []achievementDef {
	if g.prof == nil {
		return nil
	}
	d := g.currentSegmentDelta()
	if extraDefeat {
		d.Defeats = 1
	}
	if d.Kills == 0 && d.Qtes == 0 && d.Elites == 0 && d.EnemyMask == 0 && d.Seconds <= 0 && d.Defeats == 0 && d.Stage <= g.prof.statsSnapshot().BestStage {
		return nil
	}
	defs := g.prof.recordRunProgress(d)
	g.markSegmentCommitted()
	return defs
}

func (g *nightGame) beginBattle() {
	g.w.BeginBattle()
	g.resetSegmentBaseline()
	g.resetReplayCapture()
}

// retryStage commits the unfinished attempt before RetryStage resets its
// stage-local counters. Manual retries increment w.retries but never count as
// a defeat for 百折不回.
func (g *nightGame) retryStage() {
	if g.w.arcadeMode != arcadeNone {
		g.w.RetryStage()
		g.resetSegmentBaseline()
		g.resetReplayCapture()
		return
	}
	g.announceAchievements(g.commitCurrentSegment(false))
	g.w.RetryStage()
	g.resetSegmentBaseline()
	g.resetReplayCapture()
}

// abandonRunToTitle ends the active run (from pause or the defeat screen) and
// folds only the uncommitted tail into the profile before the world resets.
// Runs is never incremented again; Wins only changes on real victory.
func (g *nightGame) abandonRunToTitle() {
	g.tutorialActive = false
	if g.w.arcadeMode == arcadeNone {
		g.onRunEnded(false)
	}
	g.runDefeats = 0
	g.w.ToTitle()
	g.resetSegmentBaseline()
}

// recordRunTransitions folds state changes that finish or advance a run into
// the profile. It runs after input handling; transitions that reset stage
// counters (retry, BeginBattle, ToTitle) go through the helpers above so their
// segment is committed beforehand.
func (g *nightGame) recordRunTransitions(prev gameState) {
	w := g.w
	if w.arcadeMode != arcadeNone {
		return
	}
	switch {
	case w.state == stateIntro && prev == stateSetup:
		if g.prof != nil {
			g.prof.recordRunStart()
		}
		g.runDefeats = 0
		g.stageShardsMask = 0
		g.runSettled = false
		g.resetSegmentBaseline()
		g.startTutorialIfNeeded()
	case w.state == stateStageClear && prev != stateStageClear:
		if g.prof == nil || len(w.stageSummaries) == 0 {
			return
		}
		last := w.stageSummaries[len(w.stageSummaries)-1]
		reward := 0
		// Per-run first-clear shard reward (R-retry of an already-rewarded stage
		// never farms duplicate lamp shards in the same run).
		if last.stage >= 0 && last.stage < 8 && (g.stageShardsMask&(1<<last.stage)) == 0 {
			g.stageShardsMask |= 1 << last.stage
			reward = scaledShardAmount(stageClearShardReward, w.runMods.shardMul)
		}
		g.announceAchievements(g.prof.settleStage(g.currentSegmentDelta(), last.hits == 0, reward))
		g.markSegmentCommitted()
	case w.state == stateVictory && prev != stateVictory:
		g.onRunEnded(true)
	case w.state == stateDefeat && prev != stateDefeat:
		g.runDefeats++
		// A defeat records this failed attempt's progress once; it does NOT
		// close the run, so a later retry or victory never re-adds it.
		g.announceAchievements(g.commitCurrentSegment(true))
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

// clearBattleSeconds sums the successful stage summary times. BestTime uses
// this instead of w.runTime so failed attempts and manual restarts do not
// inflate a player's fastest clear record (and hitstop is already excluded).
func (w *world) clearBattleSeconds() float64 {
	var total float64
	for _, s := range w.stageSummaries {
		if s.time > 0 {
			total += s.time
		}
	}
	return total
}

// onRunEnded closes the run at Victory or abandon. Only the still-uncommitted
// tail of the live attempt contributes to the lifetime counters. The full
// record is used for history, mastery and victory rewards.
func (g *nightGame) onRunEnded(victory bool) {
	if g.w.arcadeMode != arcadeNone || g.prof == nil || g.runSettled {
		return
	}
	defs, dailyBonus, newUnlock := g.prof.settleRun(runOutcome{
		Record:    g.buildCurrentRunRecord(victory),
		Tail:      g.currentSegmentDelta(),
		ShardMul:  g.w.runMods.shardMul,
		MaxLevel:  g.maxRuneLevel(),
		DailyDate: g.runDailyDate,
	})
	g.runSettled = true
	g.runBonusNote = formatRunBonusNote(dailyBonus, newUnlock)
	g.announceAchievements(defs)
	g.markSegmentCommitted()
}

// saveWarningHint returns a short non-intrusive message when saves are failing
// or write protection is active; empty when healthy.
func (g *nightGame) saveWarningHint() string {
	if g.prof == nil {
		return ""
	}
	err, loadNotice, dirty, protected := g.prof.statusInfo()
	switch {
	case protected:
		return "灯录受保护：本次改动仅在内存，不会覆盖原文件"
	case err != nil && dirty:
		return "灯录暂未写入磁盘（稍后自动重试）"
	case loadNotice != "" && err == nil:
		return loadNotice
	}
	return ""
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
	y := 26.0
	if g.w.state == stateBattle && !g.w.paused {
		y = canvasH - 140
	}
	if !g.ui.reduced && !g.ui.motionReduced {
		y -= (1 - enter) * 10
	}
	r := boxRect{x: (canvasW - toastW) / 2, y: y, w: toastW, h: 82}
	drawPanel(pt, r, 6, panelRaised, uiLamp, 0)
	drawInlays(pt, r, uiLamp.Alpha(.75*a))
	cy := r.y + r.h/2
	gx := r.x + 44
	glow(pt, gx, cy, 30, uiLamp, 0.22*a)
	pt.Fill(ur(gx-20, cy-20, 40, 40), ui.RGBA(255, 215, 132, 0.10), 20)
	strokeCircle(pt, gx, cy, 20, 1.4, cGold.Alpha(0.75*a))
	labelMid(pt, gx, cy, ui.Span{Text: "印", Size: 20, Weight: 800, Color: cGold.Alpha(a), Font: fontSerif})
	textLeftMid(pt, r.x+78, r.y+22, ui.Span{Text: "新印记点亮", Size: 12, Weight: 700, Color: cGold.Alpha(a), Font: fontSans, LetterSpacing: 2}, false)
	textLeftMid(pt, r.x+78, r.y+44, ui.Span{Text: g.toastTitle, Size: 19, Weight: 800, Color: uiPaper.Alpha(a), Font: fontSerif}, false)
	textLeftMid(pt, r.x+78, r.y+66, ui.Span{Text: fitText(pt, g.toastDesc, 13, 500, r.w-102), Size: 13, Weight: 500, Color: uiPaperDim.Alpha(a), Font: fontSans}, false)
}
