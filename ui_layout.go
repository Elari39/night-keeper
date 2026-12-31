package main

import "github.com/egoist/mygo/ui"

const windowInk = "#100c16"

// View dimensions and caption metrics are DIPs. Only the intersection of
// native chrome with the game area consumes logical canvas space.
type gameViewport struct {
	box              boxRect
	top, left, right float64
}

func (g *nightGame) viewport(vw, vh float64) gameViewport {
	b := fitRect(vw, vh)
	v := gameViewport{box: b}
	bar := g.caption
	if bar.Height > 0 {
		k := canvasW / b.w
		v.top = max(0, float64(max(bar.Height, bar.Bottom))-b.y) * k
		if v.top > 0 {
			v.left = max(0, float64(bar.Left)-b.x) * k
			v.right = max(0, float64(bar.Right)-b.x) * k
		}
	}
	return v
}

func (v gameViewport) logical(x, y float64) (vec, bool) {
	b := v.box
	p := vec{(x - b.x) * canvasW / b.w, (y - b.y) * canvasH / b.h}
	return p, p.x >= 0 && p.x < canvasW && p.y >= v.top && p.y < canvasH
}

// Preserve the loadout columns. Only the toolbar compacts in a small window.
func (g *nightGame) setupHeader(r boxRect) boxRect {
	top := g.viewport(g.viewW, g.viewH).top
	if top > 0 {
		r.y = max(r.y, top+5)
		r.h = min(r.h, 89-r.y)
	}
	return r
}

// fitRect returns where the 16:9 logical canvas sits inside a view.
func fitRect(vw, vh float64) boxRect {
	if vw <= 0 || vh <= 0 {
		return boxRect{w: canvasW, h: canvasH}
	}
	k := min(vw/canvasW, vh/canvasH)
	w, h := canvasW*k, canvasH*k
	return boxRect{x: (vw - w) / 2, y: (vh - h) / 2, w: w, h: h}
}

// Shared clickable rectangles: every draw function and targetAtLogical reads
// the same helpers so painted buttons and hit targets never drift apart.

func upgradeCardRects() [3]boxRect {
	return [3]boxRect{
		{x: 102, y: 238, w: 340, h: 380},
		{x: 470, y: 238, w: 340, h: 380},
		{x: 838, y: 238, w: 340, h: 380},
	}
}

func titleCTARect() boxRect { return boxRect{x: 94, y: 435, w: 342, h: 68} }

func titleReducedRect() boxRect { return boxRect{x: 840, y: 51, w: 194, h: 42} }

func titleRecordsRect() boxRect { return boxRect{x: 452, y: 435, w: 216, h: 68} }

func titleTrainingRect() boxRect { return boxRect{x: 94, y: 523, w: 182, h: 45} }
func titleBossRushRect() boxRect { return boxRect{x: 290, y: 523, w: 182, h: 45} }
func titleEndlessRect() boxRect  { return boxRect{x: 486, y: 523, w: 182, h: 45} }

func recordsPanelRect() boxRect {
	return boxRect{x: 140, y: 36, w: 1000, h: 648}
}

func recordsCloseRect() boxRect {
	return boxRect{x: 944, y: 56, w: 150, h: 44}
}

func setupCTARect() boxRect { return boxRect{x: 1024, y: 24, w: 228, h: 56} }

func setupReducedRect() boxRect { return boxRect{x: 788, y: 28, w: 210, h: 48} }

func setupArrowRects() (left, right [setupSlotCount]ui.Rect) {
	slots := setupSlotRects()
	for i, r := range slots {
		y := r.Y + (r.H-44)/2
		left[i] = ui.Rect{X: r.X + r.W - 104, Y: y, W: 44, H: 44}
		right[i] = ui.Rect{X: r.X + r.W - 54, Y: y, W: 44, H: 44}
	}
	return left, right
}

func pauseRows() [5]boxRect {
	out := [5]boxRect{}
	for i := range out {
		out[i] = boxRect{x: 400, y: 266 + float64(i)*54, w: 480, h: 46}
	}
	return out
}

func introPanelRect() boxRect      { return boxRect{x: 250, y: 56, w: 780, h: 608} }
func introCTARect() boxRect        { return boxRect{x: 440, y: 554, w: 400, h: 62} }
func stageClearPanelRect() boxRect { return boxRect{x: 230, y: 50, w: 820, h: 620} }
func stageClearCTARect() boxRect   { return boxRect{x: 440, y: 566, w: 400, h: 62} }
func encounterRect() boxRect       { return boxRect{x: 267, y: 313, w: 746, h: 79} }
func stageRouteRect(route stageRoute) boxRect {
	return boxRect{x: 267 + float64(route-routeWarm)*380, y: 456, w: 366, h: 88}
}
func defeatPanelRect() boxRect    { return boxRect{x: 230, y: 50, w: 820, h: 620} }
func defeatRetryRect() boxRect    { return boxRect{x: 250, y: 540, w: 380, h: 60} }
func defeatTitleRect() boxRect    { return boxRect{x: 650, y: 540, w: 380, h: 60} }
func victoryPanelRect() boxRect   { return boxRect{x: 210, y: 34, w: 860, h: 652} }
func victoryPrimaryRect() boxRect { return boxRect{x: 300, y: 572, w: 410, h: 56} }
func victoryTitleRect() boxRect   { return boxRect{x: 730, y: 572, w: 250, h: 56} }

func (g *nightGame) targetAtPointer() uiTarget {
	if !g.hasPointer {
		return uiTarget{}
	}
	return g.targetAtLogical(g.pointer.x, g.pointer.y)
}

func recordsPrevPageRect() boxRect { return boxRect{x: 472, y: 586, w: 72, h: 32} }
func recordsNextPageRect() boxRect { return boxRect{x: 736, y: 586, w: 72, h: 32} }

func achievementCardRect(slot int) boxRect {
	col, row := slot%2, slot/2
	return boxRect{x: 186 + float64(col)*460, y: 306 + float64(row)*70, w: 448, h: 62}
}

func setupWeaponPrevRect() boxRect { return boxRect{x: 636, y: 104, w: 34, h: 28} }
func setupWeaponNextRect() boxRect { return boxRect{x: 714, y: 104, w: 34, h: 28} }

func titleSettingsRect() boxRect    { return boxRect{x: 1052, y: 51, w: 172, h: 42} }
func pauseSettingsRect() boxRect    { return boxRect{x: 740, y: 211, w: 160, h: 38} }
func pauseCombatStatsRect() boxRect { return boxRect{x: 560, y: 211, w: 160, h: 38} }
func pauseReplayRect() boxRect      { return boxRect{x: 380, y: 211, w: 160, h: 38} }
func settingsPanelRect() boxRect    { return boxRect{x: 160, y: 38, w: 960, h: 644} }
func settingsCloseRect() boxRect    { return boxRect{x: 920, y: 54, w: 160, h: 42} }
func settingsResetRect() boxRect    { return boxRect{x: 210, y: 594, w: 200, h: 46} }

func settingsRowRect(row int) boxRect {
	col := row / 5
	sub := row % 5
	return boxRect{x: 210 + float64(col)*446, y: 140 + float64(sub)*60, w: 412, h: 50}
}

func settingsRowMinusRect(row int) boxRect {
	r := settingsRowRect(row)
	return boxRect{x: r.x + r.w - 106, y: r.y + 8, w: 34, h: 34}
}

func settingsRowPlusRect(row int) boxRect {
	r := settingsRowRect(row)
	return boxRect{x: r.x + r.w - 44, y: r.y + 8, w: 34, h: 34}
}

func settingsBindRect(action int) boxRect {
	return boxRect{x: 210 + float64(action)*122, y: 512, w: 110, h: 46}
}

func tutorialCardRect() boxRect     { return boxRect{x: 906, y: 108, w: 350, h: 78} }
func tutorialSkipRect() boxRect     { return boxRect{x: 1178, y: 114, w: 68, h: 26} }
func setupRuneGridBtnRect() boxRect { return boxRect{x: 1076, y: 102, w: 160, h: 32} }
func runeGridPanelRect() boxRect    { return boxRect{x: 130, y: 46, w: 1020, h: 628} }
func runeGridCloseRect() boxRect    { return boxRect{x: 950, y: 62, w: 164, h: 42} }

// runeGridItemRect returns the card rect for a PAGE-LOCAL slot (0..14).
func runeGridItemRect(slot int) boxRect {
	col, row := slot%5, slot/5
	return boxRect{x: 166 + float64(col)*194, y: 158 + float64(row)*146, w: 182, h: 130}
}

func runeGridPrevRect() boxRect { return boxRect{x: 166, y: 590, w: 128, h: 34} }
func runeGridNextRect() boxRect { return boxRect{x: 986, y: 590, w: 128, h: 34} }

// upgradeRerollRect sits right of the heal pill (which ends at x=860) and well
// above the upgrade cards (top y=238).
func upgradeRerollRect() boxRect { return boxRect{x: 900, y: 146, w: 284, h: 36} }

// Batch 4 practice / boss-rush layout.
func practicePanelRect() boxRect { return boxRect{x: 120, y: 42, w: 1040, h: 636} }
func practiceCloseRect() boxRect { return boxRect{x: 948, y: 62, w: 166, h: 42} }
func practiceModeRect(i int) boxRect {
	return boxRect{x: 166 + float64(i)*320, y: 144, w: 308, h: 62}
}
func practiceEnemyRect(i int) boxRect {
	col, row := i%4, i/4
	return boxRect{x: 166 + float64(col)*240, y: 270 + float64(row)*118, w: 228, h: 102}
}
func practiceStartRect() boxRect { return boxRect{x: 430, y: 570, w: 420, h: 56} }

// Combat stats sheet shown from the pause menu.
func combatStatsPanelRect() boxRect { return boxRect{x: 170, y: 54, w: 940, h: 612} }
func combatStatsCloseRect() boxRect { return boxRect{x: 918, y: 74, w: 156, h: 40} }

func recordsReuseRect() boxRect { return boxRect{x: 820, y: 508, w: 250, h: 36} }

func (g *nightGame) targetAtLogical(x, y float64) uiTarget {
	if g.practiceOpen {
		return g.targetAtPractice(x, y)
	}
	if g.combatStatsOpen {
		if combatStatsCloseRect().contains(x, y) {
			return uiTarget{kind: targetCombatStatsClose}
		}
		return uiTarget{}
	}
	if g.challengeOpen {
		return g.targetAtChallenge(x, y)
	}
	inRect := func(r boxRect) bool { return r.contains(x, y) }
	if g.talentsOpen {
		return g.targetAtTalents(x, y)
	}
	if g.settingsOpen {
		return g.targetAtSettings(x, y)
	}
	if g.runeGridOpen {
		return g.targetAtRuneGrid(x, y)
	}
	if g.recordsOpen {
		return g.targetAtRecordsLogical(x, y)
	}
	w := g.w
	switch w.state {
	case stateTitle:
		if inRect(titleReducedRect()) {
			return uiTarget{kind: targetTitleReduced}
		}
		if inRect(titleRecordsRect()) {
			return uiTarget{kind: targetTitleRecords}
		}
		if inRect(titleTrainingRect()) {
			return uiTarget{kind: targetTitleTraining}
		}
		if inRect(titleBossRushRect()) {
			return uiTarget{kind: targetTitleBossRush}
		}
		if inRect(titleEndlessRect()) {
			return uiTarget{kind: targetTitleEndless}
		}
		if inRect(titleCTARect()) {
			return uiTarget{kind: targetTitleCTA}
		}
		if inRect(titleSettingsRect()) {
			return uiTarget{kind: targetSettingsOpen}
		}
	case stateSetup:
		if inRect(g.setupHeader(setupTalentsBtnRect())) {
			return uiTarget{kind: targetTalentsOpen}
		}
		if inRect(setupChallengeBtnRect()) {
			return uiTarget{kind: targetChallengeOpen}
		}
		if inRect(g.setupHeader(setupReducedRect())) {
			return uiTarget{kind: targetSetupReduced}
		}
		if inRect(setupRuneGridBtnRect()) {
			return uiTarget{kind: targetSetupRuneGridOpen}
		}
		if weaponPages(int(weaponCount)) > 1 {
			if inRect(setupWeaponPrevRect()) {
				return uiTarget{kind: targetSetupWeaponPrev}
			}
			if inRect(setupWeaponNextRect()) {
				return uiTarget{kind: targetSetupWeaponNext}
			}
		}
		for i, r := range heroTabRects() {
			if r.Contains(float32(x), float32(y)) {
				return uiTarget{kind: targetSetupHero, index: int16(i)}
			}
		}
		for i, r := range weaponCardRects() {
			if !g.weaponOnPage(i) {
				continue
			}
			if r.Contains(float32(x), float32(y)) {
				return uiTarget{kind: targetSetupWeapon, index: int16(i)}
			}
		}
		left, right := setupArrowRects()
		for i, r := range setupSlotRects() {
			if left[i].Contains(float32(x), float32(y)) {
				return uiTarget{kind: targetSetupArrowLeft, index: int16(i)}
			}
			if right[i].Contains(float32(x), float32(y)) {
				return uiTarget{kind: targetSetupArrowRight, index: int16(i)}
			}
			if r.Contains(float32(x), float32(y)) {
				return uiTarget{kind: targetSetupSlot, index: int16(i)}
			}
		}
		if inRect(g.setupHeader(setupCTARect())) {
			return uiTarget{kind: targetSetupCTA}
		}
	case stateIntro:
		if inRect(introCTARect()) {
			return uiTarget{kind: targetIntroCTA}
		}
	case stateBattle:
		if w.paused {
			if inRect(pauseReplayRect()) {
				return uiTarget{kind: targetPauseReplay}
			}
			if inRect(pauseCombatStatsRect()) {
				return uiTarget{kind: targetCombatStatsOpen}
			}
			if inRect(pauseSettingsRect()) {
				return uiTarget{kind: targetSettingsOpen}
			}
			for i, r := range pauseRows() {
				if inRect(r) {
					return pauseRowTarget(i)
				}
			}
		} else if g.tutorialActive && inRect(tutorialSkipRect()) {
			return uiTarget{kind: targetTutorialSkip}
		}
	case stateStageClear:
		if w.canPickRoute() {
			if w.offer.kind != encounterNone && inRect(encounterRect()) {
				return uiTarget{kind: targetEncounter}
			}
			for _, route := range []stageRoute{routeWarm, routeHunt} {
				if inRect(stageRouteRect(route)) {
					return uiTarget{kind: targetStageRoute, index: int16(route)}
				}
			}
		}
		if inRect(stageClearCTARect()) {
			return uiTarget{kind: targetStageClearCTA}
		}
	case stateUpgrade:
		if inRect(upgradeRerollRect()) {
			return uiTarget{kind: targetUpgradeReroll}
		}
		for i, r := range upgradeCardRects() {
			if i < len(w.choices) && inRect(r) {
				return uiTarget{kind: targetUpgradeCard, index: int16(i)}
			}
		}
	case stateVictory:
		if inRect(victoryPrimaryRect()) {
			return uiTarget{kind: targetVictoryPrimary}
		}
		if inRect(victoryTitleRect()) {
			return uiTarget{kind: targetVictoryTitle}
		}
	case stateDefeat:
		if inRect(defeatRetryRect()) {
			return uiTarget{kind: targetDefeatRetry}
		}
		if inRect(defeatTitleRect()) {
			return uiTarget{kind: targetDefeatTitle}
		}
	}
	return uiTarget{}
}

// pauseRowTarget names one pause action. The action row order is shared with
// the pause layer renderer.
func pauseRowTarget(i int) uiTarget {
	if i < 0 || i > 4 {
		return uiTarget{}
	}
	return uiTarget{kind: targetPauseContinue + uint8(i)}
}

// Batch 4A setup talent button and talents modal rectangles (shared by draw & hit).
func setupTalentsBtnRect() boxRect { return boxRect{x: 553, y: 28, w: 213, h: 48} }
func talentsPanelRect() boxRect    { return boxRect{x: 96, y: 44, w: 1088, h: 632} }
func talentsCloseRect() boxRect    { return boxRect{x: 1006, y: 60, w: 146, h: 42} }
func talentShardPillRect() boxRect { return boxRect{x: 768, y: 60, w: 224, h: 42} }

func talentRowRect(i int) boxRect { return boxRect{x: 130, y: 176 + float64(i)*64, w: 626, h: 56} }
func talentUpgradeBtnRect(i int) boxRect {
	return boxRect{x: 588, y: 184 + float64(i)*64, w: 156, h: 40}
}
func talentCosmeticRect(i int) boxRect {
	return boxRect{x: 130 + float64(i)*212, y: 540, w: 198, h: 86}
}
func talentPresetRowRect(i int) boxRect {
	return boxRect{x: 788, y: 176 + float64(i)*88, w: 362, h: 78}
}
func talentPresetSaveRect(i int) boxRect {
	return boxRect{x: 972, y: 195 + float64(i)*88, w: 84, h: 40}
}
func talentPresetLoadRect(i int) boxRect {
	return boxRect{x: 1064, y: 195 + float64(i)*88, w: 76, h: 40}
}
func talentUnlockAllRect() boxRect { return boxRect{x: 788, y: 542, w: 362, h: 62} }

// Batch 4B 灯录 Hub and codex layout rectangles.
const recordsTabCount = 4

func recordsTabRect(i int) boxRect {
	return boxRect{x: 186 + float64(i)*230, y: 106, w: 218, h: 32}
}
func recordsCodexCatRect(i int) boxRect {
	return boxRect{x: 186 + float64(i)*118, y: 146, w: 108, h: 28}
}
func codexListRowRect(slot int) boxRect {
	return boxRect{x: 186, y: 182 + float64(slot)*66, w: 344, h: 56}
}
func codexDetailRect() boxRect { return boxRect{x: 546, y: 182, w: 548, h: 386} }

func (g *nightGame) targetAtRecordsLogical(x, y float64) uiTarget {
	inRect := func(r boxRect) bool { return r.contains(x, y) }
	if inRect(recordsCloseRect()) {
		return uiTarget{kind: targetRecordsClose}
	}
	for i := 0; i < recordsTabCount; i++ {
		if inRect(recordsTabRect(i)) {
			return uiTarget{kind: targetRecordsTab, index: int16(i)}
		}
	}
	if g.recordsTab == recordsTabCodex {
		for i := 0; i < 3; i++ {
			if inRect(recordsCodexCatRect(i)) {
				return uiTarget{kind: targetCodexCat, index: int16(i)}
			}
		}
	}
	if g.recordsPageCount() > 1 {
		if inRect(recordsPrevPageRect()) {
			return uiTarget{kind: targetRecordsPrevPage}
		}
		if inRect(recordsNextPageRect()) {
			return uiTarget{kind: targetRecordsNextPage}
		}
	}
	if g.recordsTab == recordsTabRecent && g.recordsRecentCount() > 0 && recordsReuseRect().contains(x, y) {
		return uiTarget{kind: targetRunReuse}
	}
	switch g.recordsTab {
	case recordsTabRecent:
		start, end := pagedBounds(g.recordsRecentCount(), g.recordsPage, runListPageSize)
		for slot := 0; slot < end-start; slot++ {
			if inRect(codexListRowRect(slot)) {
				return uiTarget{kind: targetRunSelect, index: int16(start + slot)}
			}
		}
	case recordsTabCodex:
		start, end := pagedBounds(g.codexItemCount(), g.recordsPage, codexPageSize)
		for slot := 0; slot < end-start; slot++ {
			if inRect(codexListRowRect(slot)) {
				return uiTarget{kind: targetCodexSelect, index: int16(start + slot)}
			}
		}
	}
	return uiTarget{}
}

// --- Batch 4C: Ascension & seed challenge layout rectangles ---

func setupChallengeBtnRect() boxRect { return boxRect{x: 46, y: 489, w: 336, h: 36} }

func challengePanelRect() boxRect { return boxRect{x: 130, y: 40, w: 1020, h: 640} }
func challengeCloseRect() boxRect { return boxRect{x: 962, y: 58, w: 152, h: 42} }
func ascensionRowRect(a int) boxRect {
	a = clampAscension(a)
	return boxRect{x: 166, y: 174 + float64(a)*64, w: 486, h: 54}
}
func ascensionDetailRect() boxRect { return boxRect{x: 166, y: 562, w: 486, h: 86} }
func challengeModeCardRect(i int) boxRect {
	switch i {
	case 1:
		return boxRect{x: 676, y: 262, w: 438, h: 112}
	case 2:
		return boxRect{x: 676, y: 384, w: 438, h: 112}
	default:
		return boxRect{x: 676, y: 172, w: 438, h: 80}
	}
}
func seedInputBoxRect() boxRect   { return boxRect{x: 676, y: 504, w: 438, h: 42} }
func seedRandomBtnRect() boxRect  { return boxRect{x: 676, y: 554, w: 136, h: 36} }
func seedTodayBtnRect() boxRect   { return boxRect{x: 822, y: 554, w: 152, h: 36} }
func seedClearBtnRect() boxRect   { return boxRect{x: 984, y: 554, w: 130, h: 36} }
func challengeApplyRect() boxRect { return boxRect{x: 676, y: 600, w: 252, h: 48} }
func challengeStartRect() boxRect { return boxRect{x: 942, y: 600, w: 172, h: 48} }

func (g *nightGame) targetAtChallenge(x, y float64) uiTarget {
	inRect := func(r boxRect) bool { return r.contains(x, y) }
	if inRect(challengeCloseRect()) {
		return uiTarget{kind: targetChallengeClose}
	}
	for a := 0; a <= maxAscensionLevel; a++ {
		if inRect(ascensionRowRect(a)) {
			return uiTarget{kind: targetAscensionSelect, index: int16(a)}
		}
	}
	for i := 0; i < 3; i++ {
		if inRect(challengeModeCardRect(i)) {
			return uiTarget{kind: targetChallengeMode, index: int16(i)}
		}
	}
	if inRect(seedInputBoxRect()) {
		return uiTarget{kind: targetSeedInput}
	}
	if inRect(seedRandomBtnRect()) {
		return uiTarget{kind: targetSeedRandom}
	}
	if inRect(seedTodayBtnRect()) {
		return uiTarget{kind: targetSeedToday}
	}
	if inRect(seedClearBtnRect()) {
		return uiTarget{kind: targetSeedClear}
	}
	if inRect(challengeApplyRect()) {
		return uiTarget{kind: targetChallengeApply}
	}
	if inRect(challengeStartRect()) {
		return uiTarget{kind: targetChallengeStart}
	}
	return uiTarget{}
}
