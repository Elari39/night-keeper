package main

// game_dispatch.go centralises uiTarget activation, overlay-return bookkeeping
// and bounded pagination so game.go's Update never maintains a parallel set of
// hand-written Rect.contains branches beside targetAtLogical.

const (
	weaponPageSize  = 6
	recordsPageSize = 8
)

func weaponPages(total int) int {
	if total <= 0 {
		return 1
	}
	return (total + weaponPageSize - 1) / weaponPageSize
}

func recordsPageCount(total int) int {
	if total <= 0 {
		return 0
	}
	return (total + recordsPageSize - 1) / recordsPageSize
}

// pagedBounds returns [start, end) indices for a clamped page of perPage items.
func pagedBounds(total, page, perPage int) (int, int) {
	if total <= 0 || perPage <= 0 {
		return 0, 0
	}
	pages := (total + perPage - 1) / perPage
	if page < 0 {
		page = 0
	}
	if page >= pages {
		page = pages - 1
	}
	start := page * perPage
	end := min(total, start+perPage)
	return start, end
}

func (g *nightGame) openRecords(fromPause bool) {
	g.practiceOpen = false
	g.combatStatsOpen = false
	g.runeGridOpen = false
	g.talentsOpen = false
	g.settingsOpen = false
	g.recordsOpen = true
	g.recordsReturnToPause = fromPause
	g.recordsTab = 0
	g.recordsPage = 0
	g.runSel = 0
	g.codexCat = 0
	g.codexSel = 0
	g.snd.uiClick(g.muted)
}

func (g *nightGame) closeRecords() {
	g.recordsOpen = false
	g.recordsReturnToPause = false
	g.snd.uiClick(g.muted)
}

func (g *nightGame) turnWeaponPage(dir int) {
	pages := weaponPages(int(weaponCount))
	if pages <= 1 {
		return
	}
	g.setupWeaponPage = ((g.setupWeaponPage+dir)%pages + pages) % pages
	g.snd.uiClick(g.muted)
}

// effectiveClickTarget maps a blank in-canvas click to the surface's established
// quick-continue target (Title/Intro/StageClear/Victory/Defeat). Setup, Upgrade,
// Pause and unpaused Battle keep blank clicks inert. Behaviour is identical to
// the previous per-state branches, expressed in one place.
func (g *nightGame) effectiveClickTarget(t uiTarget) uiTarget {
	if g.recordsOpen || t.kind != targetNone {
		return t
	}
	switch g.w.state {
	case stateTitle:
		return uiTarget{kind: targetTitleCTA}
	case stateIntro:
		return uiTarget{kind: targetIntroCTA}
	case stateStageClear:
		return uiTarget{kind: targetStageClearCTA}
	case stateVictory:
		return uiTarget{kind: targetVictoryPrimary}
	case stateDefeat:
		return uiTarget{kind: targetDefeatRetry}
	}
	return uiTarget{}
}

// dispatchTarget executes one clicked target (after targetAtLogical hit-testing).
// Each branch guards the current world/overlay state so a click can never leak
// across a screen transition. Keyboard shortcuts with distinct semantics stay
// explicit in game.go's Update switch.
func (g *nightGame) dispatchTarget(t uiTarget) {
	w := g.w
	switch t.kind {
	case targetNone:
		return
	case targetTitleCTA:
		if w.state == stateTitle && !g.recordsOpen {
			w.EnterSetup()
			g.aim = aimKeyboard
			g.snd.uiConfirm(g.muted)
		}
	case targetTitleReduced:
		if w.state == stateTitle && !g.recordsOpen {
			g.ui.reduced = !g.ui.reduced
			g.snd.uiClick(g.muted)
		}
	case targetTitleRecords:
		if w.state == stateTitle && !g.recordsOpen {
			g.openRecords(false)
		}
	case targetTitleTraining:
		if w.state == stateTitle && !g.practiceOpen {
			g.openPractice(arcadeTraining)
		}
	case targetTitleBossRush:
		if w.state == stateTitle && !g.practiceOpen {
			g.openPractice(arcadeBossRush)
		}
	case targetTitleEndless:
		if w.state == stateTitle && !g.practiceOpen {
			g.openPractice(arcadeEndless)
		}
	case targetPracticeClose, targetPracticeMode, targetPracticeEnemy, targetPracticeStart:
		g.handlePracticeTarget(t)
	case targetCombatStatsOpen:
		g.openCombatStats()
	case targetCombatStatsClose:
		g.closeCombatStats()
	case targetRecordsClose:
		if g.recordsOpen {
			g.closeRecords()
		}
	case targetRecordsPrevPage:
		if g.recordsOpen {
			g.turnRecordsPage(-1)
		}
	case targetRecordsNextPage:
		if g.recordsOpen {
			g.turnRecordsPage(1)
		}
	case targetRecordsTab:
		if g.recordsOpen {
			g.setRecordsTab(int(t.index))
		}
	case targetRunSelect:
		if g.recordsOpen && g.recordsTab == recordsTabRecent {
			g.selectRunIndex(int(t.index))
			g.snd.uiClick(g.muted)
		}
	case targetRunReuse:
		g.reuseSelectedRunLoadout()
	case targetCodexCat:
		if g.recordsOpen && g.recordsTab == recordsTabCodex {
			g.setCodexCategory(int(t.index))
		}
	case targetCodexSelect:
		if g.recordsOpen && g.recordsTab == recordsTabCodex {
			g.selectCodexIndex(int(t.index))
			g.snd.uiClick(g.muted)
		}
	case targetSetupHero, targetSetupWeapon, targetSetupSlot, targetSetupArrowLeft,
		targetSetupArrowRight, targetSetupCTA, targetSetupReduced:
		g.handleSetupTarget(t)
	case targetSetupWeaponPrev:
		if w.state == stateSetup {
			g.turnWeaponPage(-1)
		}
	case targetSetupWeaponNext:
		if w.state == stateSetup {
			g.turnWeaponPage(1)
		}
	case targetSettingsOpen:
		if !g.settingsOpen && !g.recordsOpen && !g.challengeOpen {
			if w.state == stateTitle {
				g.openSettings(false)
			} else if w.state == stateBattle && w.paused {
				g.openSettings(true)
			}
		}
	case targetSettingsClose, targetSettingsReset, targetSettingsRow,
		targetSettingsMinus, targetSettingsPlus, targetSettingsBind:
		g.handleSettingsTarget(t)
	case targetTutorialSkip:
		if g.tutorialActive {
			g.finishTutorial()
		}
	case targetSetupRuneGridOpen:
		if w.state == stateSetup && !g.settingsOpen && !g.recordsOpen && !g.challengeOpen && !g.talentsOpen {
			g.runeGridPage = 0
			g.runeGridOpen = true
			g.snd.uiClick(g.muted)
		}
	case targetRuneGridClose:
		if g.runeGridOpen {
			g.runeGridOpen = false
			g.snd.uiClick(g.muted)
		}
	case targetRuneGridPrev:
		if g.runeGridOpen {
			g.turnRuneGridPage(-1)
		}
	case targetRuneGridNext:
		if g.runeGridOpen {
			g.turnRuneGridPage(1)
		}
	case targetRuneGridPick:
		g.pickRuneFromGrid(int(t.index))
	case targetIntroCTA:
		if w.state == stateIntro {
			g.beginBattle()
			g.aim = aimKeyboard
			g.snd.uiConfirm(g.muted)
		}
	case targetEncounter:
		if w.toggleEncounter() {
			g.snd.uiClick(g.muted)
		}
	case targetStageRoute:
		if (t.index == int16(routeWarm) || t.index == int16(routeHunt)) && w.selectRoute(stageRoute(t.index)) {
			g.snd.uiClick(g.muted)
		}
	case targetStageClearCTA:
		if w.state == stateStageClear {
			w.ContinueStageClear()
			g.aim = aimKeyboard
			g.snd.uiConfirm(g.muted)
		}
	case targetPauseContinue, targetPauseRetry, targetPauseTitle, targetPauseMute, targetPauseReduced:
		if w.state == stateBattle && w.paused {
			g.runPauseAction(int(t.kind-targetPauseContinue), w)
		}
	case targetPauseReplay:
		if w.state == stateBattle && w.paused {
			g.startReplay()
		}
	case targetUpgradeCard:
		idx := int(t.index)
		if w.state == stateUpgrade && idx >= 0 && idx < len(w.choices) {
			w.ChooseUpgrade(idx)
			g.aim = aimKeyboard
		}
	case targetUpgradeReroll:
		g.doRerollDraft()
	case targetChallengeOpen:
		g.openChallenge()
	case targetChallengeClose, targetAscensionSelect, targetChallengeMode, targetSeedInput, targetSeedRandom, targetSeedToday, targetSeedClear, targetChallengeApply, targetChallengeStart:
		g.handleChallengeTarget(t)
	case targetTalentsOpen:
		g.openTalents()
	case targetTalentsClose, targetTalentUpgrade, targetCosmeticNode, targetPresetSave, targetPresetLoad, targetToggleUnlockAll:
		g.handleTalentsTarget(t)
	case targetVictoryPrimary:
		if w.state == stateVictory {
			w.ReturnToSetup()
			g.aim = aimKeyboard
			g.snd.uiConfirm(g.muted)
		}
	case targetVictoryTitle:
		if w.state == stateVictory {
			w.ToTitle()
		}
	case targetDefeatRetry:
		if w.state == stateDefeat {
			g.retryStage()
			g.aim = aimKeyboard
		}
	case targetDefeatTitle:
		if w.state == stateDefeat {
			g.abandonRunToTitle()
		}
	}
}

// doRerollDraft handles button or R-key reroll on the draft screen, showing
// clear feedback on success or when no reroll charges remain.
func (g *nightGame) doRerollDraft() {
	w := g.w
	if w.state != stateUpgrade {
		return
	}
	if w.RerollDraft() {
		g.upgradeFocus = -1
		g.noticeText = "灯印已重骰 · 剩余次数见右上角按钮"
		g.noticeUntil = g.steps + 150
		g.snd.uiClick(g.muted)
		return
	}
	g.noticeText = "本次选印的重骰次数已用完（辉灯精英可掉落重骰符）"
	g.noticeUntil = g.steps + 150
	g.snd.uiClick(g.muted)
}
