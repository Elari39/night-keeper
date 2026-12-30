package main

// uiMotion holds presentation-only state for the menu layer. Fixed-step
// update drives it, keeping animation timing deterministic and independent of
// gameplay RNG, damage, waves or hit detection.
type uiMotion struct {
	ready         bool
	reduced       bool // Low-effects mode persisted as ReducedFlash (also freezes ambient micro-shimmer)
	motionReduced bool // ReducedMotion (stops entrance/motion animations)
	mode          gameState
	pausedMode    bool
	age           int // fixed steps since the current screen or pause layer opened

	target    uiTarget
	hover     uiTarget
	hoverT    float64
	press     uiTarget
	pressT    float64
	lastClick bool

	hpShown  float64
	hpTrail  float64
	energy   float64
	energyUp float64
	ageFlash float64
}

type uiTarget struct {
	kind  uint8
	index int16
}

const (
	targetNone uint8 = iota
	targetTitleCTA
	targetSetupHero
	targetSetupWeapon
	targetSetupSlot
	targetSetupArrowLeft
	targetSetupArrowRight
	targetSetupCTA
	targetPauseContinue
	targetPauseRetry
	targetPauseTitle
	targetPauseMute
	targetPauseReduced
	targetUpgradeCard
	// Appended after existing targets so targetPauseContinue..targetPauseReduced
	// contiguity and all prior numeric values stay unchanged.
	targetTitleReduced
	targetSetupReduced
	targetIntroCTA
	targetStageClearCTA
	targetDefeatRetry
	targetDefeatTitle
	targetVictoryPrimary
	targetVictoryTitle
	// 灯录 overlay on the title screen.
	targetTitleRecords
	targetRecordsClose
	// Appended targets (pagination and scalable containers).
	targetRecordsPrevPage
	targetRecordsNextPage
	targetSetupWeaponPrev
	targetSetupWeaponNext
	// Settings overlay controls.
	targetSettingsOpen
	targetSettingsClose
	targetSettingsReset
	targetSettingsRow
	targetSettingsMinus
	targetSettingsPlus
	targetSettingsBind
	// Tutorial skip and rune overview modal targets.
	targetTutorialSkip
	targetSetupRuneGridOpen
	targetRuneGridClose
	targetRuneGridPick
	// Batch 3A draft reroll and rune overview pagination targets.
	targetUpgradeReroll
	targetRuneGridPrev
	targetRuneGridNext
	// Batch 4A talents, cosmetics, presets and unlock-all targets.
	targetTalentsOpen
	targetTalentsClose
	targetTalentUpgrade
	targetCosmeticNode
	targetPresetSave
	targetPresetLoad
	targetToggleUnlockAll
	// Batch 4B records Hub tab/list/codex interactive targets.
	targetRecordsTab
	targetRunSelect
	targetCodexCat
	targetCodexSelect
	// Batch 4C Ascension & seed challenge modal targets.
	targetChallengeOpen
	targetChallengeClose
	targetAscensionSelect
	targetChallengeMode
	targetSeedInput
	targetSeedRandom
	targetSeedToday
	targetSeedClear
	targetChallengeApply
	targetChallengeStart
	targetStageRoute
	targetEncounter
	// Batch 4 training ground, boss rush, combat sheet and run-loadout reuse.
	targetTitleTraining
	targetTitleBossRush
	targetTitleEndless
	targetPracticeClose
	targetPracticeMode
	targetPracticeEnemy
	targetPracticeStart
	targetCombatStatsOpen
	targetCombatStatsClose
	targetRunReuse
	// Fixed-step battle replay controls.
	targetPauseReplay
)

func (m *uiMotion) reset(w *world, nowPaused bool) {
	m.ready = true
	m.mode = w.state
	m.pausedMode = nowPaused
	m.age = 0
	m.target = uiTarget{}
	m.hover = uiTarget{}
	m.hoverT = 0
	m.press = uiTarget{}
	m.pressT = 0
	m.hpShown = float64(w.player.hp)
	m.hpTrail = float64(w.player.hp)
	m.energy = float64(w.player.energy)
	m.energyUp = clamp01(float64(w.player.energy) / energyMax)
}

// syncSnapshots makes renders produced outside the Update loop (snapshot
// tests, preview tools) show each screen in its settled state.
func (m *uiMotion) settle(w *world) {
	m.reset(w, w.paused)
	m.age = 600
	m.hoverT = 0
	m.pressT = 0
	warm := float64(w.player.hp)
	m.hpTrail = warm
	m.hpShown = warm
}

// advance updates animation clocks after input and world progression. When
// the screen or pause layer changed, the new presenter starts from frame zero.
func (m *uiMotion) advance(w *world, nowPaused bool, clicked bool) {
	if !m.ready {
		m.reset(w, nowPaused)
	} else if m.mode != w.state || m.pausedMode != nowPaused {
		m.reset(w, nowPaused)
	} else {
		m.age++
	}

	// Hover/press only affect presentation; the click itself is handled by the
	// usual input branches and never waits for an animation to finish.
	if clicked && m.target.kind != targetNone {
		m.press = m.target
		m.pressT = 1
	}
	if m.hover != m.target {
		if m.target.kind != targetNone {
			m.hover = m.target
			m.hoverT = 0
		} else if m.hoverT <= 0 {
			m.hover = uiTarget{}
		}
	}
	if m.target.kind != targetNone {
		m.hoverT = min(1, m.hoverT+1.0/6.0)
	} else {
		m.hoverT = max(0, m.hoverT-1.5/6.0)
		if m.hoverT == 0 {
			m.hover = uiTarget{}
		}
	}
	m.pressT = max(0, m.pressT-0.25)
	if m.pressT == 0 {
		m.press = uiTarget{}
	}

	hp := float64(w.player.hp)
	if !m.ready || m.hpShown <= 0 {
		m.hpShown = hp
		m.hpTrail = hp
	} else {
		m.hpShown += (hp - m.hpShown) * 0.35
		if m.hpTrail < hp {
			m.hpTrail = hp
		} else if m.hpTrail > hp {
			m.hpTrail = max(hp, m.hpTrail-0.5)
		}
	}
	if m.age == 0 { // reset() already seeded the world values for this screen
		m.hpShown = hp
		m.hpTrail = hp
		m.energy = float64(w.player.energy)
		m.energyUp = clamp01(float64(w.player.energy) / energyMax)
	}
	metric := clamp01(float64(w.player.energy) / energyMax)
	m.energy += (float64(w.player.energy) - m.energy) * 0.24
	m.energyUp = max(metric, m.energyUp-0.012)
	if m.energyUp < metric {
		m.energyUp = metric
	}
	if metric >= 1 && w.state == stateBattle && !nowPaused && w.player.energy <= energyMax {
		m.ageFlash = min(1, m.ageFlash+0.08)
	} else {
		m.ageFlash = max(0, m.ageFlash-0.04)
	}
}

// enter is an ease-out entrance curve in [0,1]. Unready draws (direct
// snapshot rendering) and reduced-motion mode both show the settled layout.
func (m *uiMotion) enter(delay, duration int) float64 {
	if !m.ready || m.reduced || m.motionReduced || duration <= 0 {
		return 1
	}
	return easeOutCubic(float64(m.age-delay) / float64(duration))
}

// fade is a continuous opacity ramp for ambient highlights.
func (m *uiMotion) fade(delay, duration int) float64 {
	return m.enter(delay, duration)
}

// hoverOf returns hovered and pressed amounts for a target.
func (m *uiMotion) hoverOf(target uiTarget) (hover, pressed float64) {
	if m.target == target && m.hover == target {
		hover = m.hoverT
	} else if m.hover == target {
		hover = m.hoverT
	}
	if m.press == target {
		pressed = m.pressT
	}
	return
}
