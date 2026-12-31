package main

import (
	"math"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

type aimSource int

const (
	aimKeyboard aimSource = iota
	aimMouse
)

// nightGame adapts the pure world to Mygo's fixed-step game view. It owns all
// IO concerns: keyboard and mouse edge presses, focus auto-pausing, vector
// frame drawing, and synthesized sound playback.
type nightGame struct {
	w      *world
	art    *artSet
	canvas *ui.Canvas
	snd    *sounds

	muted bool
	aim   aimSource

	pointer    vec
	hasPointer bool
	steps      float64
	frozen     bool
	skipDraw   bool // tests drive the real loop without rasterising frames

	viewW, viewH      float64
	caption           ui.TitleBar
	outsidePress      bool
	cursorInit        bool
	setupSlot         int // selected rune slot on the loadout screen
	upgradeFocus      int // keyboard focus on upgrade cards (-1 = none)
	pauseFocus        int // keyboard focus on pause rows
	pauseFocusVisible bool
	ui                uiMotion

	prof         *profileStore // local 灯录/设置 store; nil in tests without one
	recordsOpen  bool          // 灯录 overlay on the title screen
	toastTitle   string
	toastDesc    string
	toastAt      float64
	noticeText   string
	noticeUntil  float64
	enemySprites [enemyKindCount]*ui.Bitmap
	actorBuf     []renderActor

	// View-layer camera shake clock and exponential envelope (decoupled from
	// simulation hitstop freezes and stepFX linear decay; never touches w.shake).
	fxClock     float64
	shakeAmp    float64
	shakePeak   float64
	lastWShake  float64
	viewFXTicks uint64

	// Overlay origin & pagination state for scalable lists/containers.
	recordsReturnToPause bool
	recordsPage          int
	setupWeaponPage      int

	// Settings overlay, v2 preferences, fullscreen hooks and window size cache.
	settingsOpen          bool
	settingsReturnToPause bool
	runeGridOpen          bool
	runeGridPage          int
	talentsOpen           bool
	cosmeticTone          int
	// Batch 4C Ascension / challenge selection and modal state (Setup only).
	challengeOpen     bool
	seedEditing       bool
	setupMode         int    // runModeNormal (incl. Ascension), runModeDaily, runModeCustom
	selectedAscension int    // 0..5 when setupMode == runModeNormal
	customSeedInput   string // max 16 chars A-Z / 0-9
	seedEditBackup    string // snapshot before entering seedEditing (Esc restores)
	dailyDateOverride string // test hook for deterministic daily date; empty = system local date
	runDailyDate      string // local date used to generate this run's daily seed
	nextNormalSeed    uint64 // independent of challenge starts and in-run random streams
	runBonusNote      string // end-of-run challenge bonus/unlock note

	// First-run non-blocking tutorial state (pure view progress + Settings flag).
	tutorialActive     bool
	tutorialStep       int
	tutorialStepTime   float64
	tutorialMoved      float64
	tutorialPrevPos    vec
	tutorialSawDashCut bool
	bindCapture        int
	prefs              profileSettings
	fullscreen         bool
	onToggleFullscreen func()
	queryFullscreen    func() bool
	queryMaximized     func() bool
	viewContentW       float64
	viewContentH       float64
	lastWindowSaveStep float64

	// Attempt progress already included in lifetime totals and rewards.
	segCommittedKills     int
	segCommittedQtes      int
	segCommittedTime      float64
	segCommittedElite     int
	segCommittedEnemyMask uint64
	stageShardsMask       uint8
	runSettled            bool
	recordsTab            int
	runSel                int
	codexCat              int
	codexSel              int
	runDefeats            int // real stateDefeat entries in the current run
	lastSaveRetryStep     float64

	// Batch 4 practice / boss-rush modal and pause-time combat sheet.
	practiceOpen    bool
	practiceMode    arcadeMode
	practiceEnemy   enemyKind
	combatStatsOpen bool

	// Session-only fixed-step battle replay. The original world pointer is
	// restored when playback exits, so watching a replay never settles a run or
	// changes profile progress.
	replayCapture     *battleReplay
	replayReturnWorld *world
	replayActive      bool
	replayPaused      bool
	replayCursor      int
	replayMismatch    int
}

func newNightGame(art *artSet, withSound bool, seed uint64) *nightGame {
	ensureUIFonts()
	g := &nightGame{
		w:              newWorld(seed),
		nextNormalSeed: seed,
		art:            art,
		canvas:         ui.NewCanvas(int(canvasW), int(canvasH)),
		aim:            aimKeyboard,
		frozen:         true,
		upgradeFocus:   -1,
		prefs:          defaultProfileSettings(),
		bindCapture:    -1,
		practiceMode:   arcadeTraining,
		practiceEnemy:  kindMist,
	}
	if withSound {
		g.snd = newSounds()
	}
	return g
}

func (g *nightGame) view(c *ui.Context) {
	g.caption = c.TitleBar()
	e := game.View(c, g).Fill().Background(ui.Hex(windowInk)).Label("夜行灯守")
	// A transparent sibling lets Mygo handle non-client dragging and double
	// clicks without resizing or moving the focusable game view underneath.
	if bar := g.caption; bar.Height > 0 {
		ui.Box(c).Absolute().Top(0).Left(bar.Left).Right(bar.Right).Height(bar.Height).DragWindow()
	}
	// First build creates node state; one explicit invalidation lets the second
	// build read PointerPosition and register pointer tracking.
	if !g.cursorInit {
		g.cursorInit = true
		c.Invalidate()
	}
	vw, vh := g.viewW, g.viewH
	if vw <= 0 || vh <= 0 {
		vw, vh = canvasW, canvasH
	}
	cur := ui.CursorDefault
	if px, py, over := e.PointerPosition(); over {
		pos, inside := g.viewport(vw, vh).logical(float64(px), float64(py))
		if inside && g.targetAtLogical(pos.x, pos.y).kind != targetNone {
			cur = ui.CursorPointer
		}
	}
	e.Cursor(cur)
}

func (g *nightGame) updatePointer(in *game.Input) {
	vw, vh := in.Size()
	g.viewContentW, g.viewContentH = float64(vw), float64(vh)
	x, y, over := in.Pointer()
	pos, inside := g.viewport(float64(vw), float64(vh)).logical(float64(x), float64(y))
	// A press can arrive before the first move. Conversely, a drag started
	// outside the game must never turn into an attack when it moves inside.
	if in.PointerPressed(0) {
		g.outsidePress = !inside
	} else if !in.PointerDown(0) {
		g.outsidePress = false
	}
	active := over || in.PointerPressed(0) || in.PointerDown(0) || in.PointerReleased(0) || in.PointerPressed(1)
	g.hasPointer = inside && active && !g.outsidePress
	if g.hasPointer {
		g.pointer = pos
	}
}

func (g *nightGame) readBattleInput(in *game.Input) stepInput {
	var move vec
	if in.Down(g.bindKey(bindMoveLeft)) || in.Down(ui.KeyLeft) {
		move.x--
	}
	if in.Down(g.bindKey(bindMoveRight)) || in.Down(ui.KeyRight) {
		move.x++
	}
	if in.Down(g.bindKey(bindMoveUp)) || in.Down(ui.KeyUp) {
		move.y--
	}
	if in.Down(g.bindKey(bindMoveDown)) || in.Down(ui.KeyDown) {
		move.y++
	}
	if move.len() > 1 {
		move = move.norm()
	}

	jHeld := in.Down(g.bindKey(bindAttack))
	// Letterbox clicks outside the 16:9 logical canvas must never trigger a
	// weapon, switch mouse aim or spend a full-charge ultimate.
	mouseHeld := g.hasPointer && in.PointerDown(0)
	attackHeld := jHeld || mouseHeld
	if mouseHeld {
		g.aim = aimMouse
	} else if jHeld || in.Pressed(g.bindKey(bindAttack)) {
		g.aim = aimKeyboard
	}

	dir := g.w.player.facing
	if g.aim == aimMouse && g.hasPointer {
		if d := g.pointer.sub(g.w.player.pos); d.len() > 1e-6 {
			dir = d.norm()
		}
	} else if at, ok := g.w.nearestEnemy(g.w.player.pos, autoAimRange(g.w.loadout.weapon)); ok {
		dir = aimAt(g.w.player.pos, at, dir)
	}
	if dir.len() < 1e-9 {
		dir = vec{0, -1}
	}
	return stepInput{
		move:         move,
		attackHeld:   attackHeld,
		attackDir:    dir,
		dashPressed:  in.Pressed(g.bindKey(bindDash)),
		burstPressed: in.Pressed(g.bindKey(bindBurst)) || (g.hasPointer && in.PointerPressed(1)),
	}
}

func (g *nightGame) cycleSetupHero(dir int) {
	n := int(heroCount)
	before := g.w.loadout.hero
	g.w.loadout.hero = heroKind(((int(g.w.loadout.hero)+dir)%n + n) % n)
	if g.w.loadout.hero != before {
		g.snd.uiClick(g.muted)
	}
}

func (g *nightGame) cycleSetupWeapon(dir int) {
	n := int(weaponCount)
	before := g.w.loadout.weapon
	g.w.loadout.weapon = weaponKind(((int(g.w.loadout.weapon)+dir)%n + n) % n)
	g.setupWeaponPage = int(g.w.loadout.weapon) / weaponPageSize
	if g.w.loadout.weapon != before {
		g.snd.uiClick(g.muted)
	}
}

// cycleSetupSkill walks to the next rune that is not already carried in one of
// the other three slots, so the four starting runes always stay distinct.
func (g *nightGame) cycleSetupSkill(slot, dir int) {
	if slot < 0 || slot >= len(g.w.loadout.skills) {
		return
	}
	cur := int(g.w.loadout.skills[slot])
	for step := 1; step <= int(upgradeCount); step++ {
		cand := ((cur+dir*step)%int(upgradeCount) + int(upgradeCount)) % int(upgradeCount)
		if g.w.SetSetupSkill(slot, upgradeKind(cand)) {
			g.snd.uiClick(g.muted)
			return
		}
	}
}

func (g *nightGame) handleSetupTarget(target uiTarget) {
	if target.kind == targetNone {
		return
	}
	switch target.kind {
	case targetSetupHero:
		idx := int(target.index)
		if idx >= 0 && idx < int(heroCount) {
			if g.w.loadout.hero != heroKind(idx) {
				g.w.loadout.hero = heroKind(idx)
				g.snd.uiClick(g.muted)
			}
		}
	case targetSetupWeapon:
		idx := int(target.index)
		if idx >= 0 && idx < int(weaponCount) {
			if g.w.loadout.weapon != weaponKind(idx) {
				g.w.loadout.weapon = weaponKind(idx)
				g.snd.uiClick(g.muted)
			}
		}
	case targetSetupWeaponPrev:
		g.turnWeaponPage(-1)
	case targetSetupWeaponNext:
		g.turnWeaponPage(1)
	case targetSetupArrowLeft:
		idx := int(target.index)
		if idx >= 0 && idx < setupSlotCount {
			g.setupSlot = idx
			g.cycleSetupSkill(idx, -1)
		}
	case targetSetupArrowRight:
		idx := int(target.index)
		if idx >= 0 && idx < setupSlotCount {
			g.setupSlot = idx
			g.cycleSetupSkill(idx, 1)
		}
	case targetSetupSlot:
		idx := int(target.index)
		if idx >= 0 && idx < setupSlotCount {
			if g.setupSlot != idx {
				g.setupSlot = idx
				g.snd.uiClick(g.muted)
			} else {
				g.setupSlot = idx
			}
		}
	case targetSetupCTA:
		if g.startRunFromSetup() {
			g.aim = aimKeyboard
			g.snd.uiConfirm(g.muted)
		}
	case targetSetupReduced:
		g.ui.reduced = !g.ui.reduced
		g.snd.uiClick(g.muted)
	}
}

func (g *nightGame) runPauseAction(i int, w *world) {
	switch i {
	case 0:
		w.TogglePause()
		g.snd.uiClick(g.muted)
	case 1:
		g.retryStage()
		g.snd.uiClick(g.muted)
	case 2:
		g.abandonRunToTitle()
		g.snd.uiClick(g.muted)
	case 3:
		g.muted = !g.muted
		g.snd.uiClick(g.muted)
	case 4:
		g.ui.reduced = !g.ui.reduced
		g.snd.uiClick(g.muted)
	}
}

func (g *nightGame) Update(in *game.Input) {
	w := g.w
	g.steps++
	g.frozen = true
	prevState, prevPaused := w.state, w.paused
	prevRecordsOpen := g.recordsOpen
	prevSettingsOpen := g.settingsOpen
	prevRuneGridOpen := g.runeGridOpen
	prevTalentsOpen := g.talentsOpen
	prevChallengeOpen := g.challengeOpen
	prevPracticeOpen := g.practiceOpen
	prevCombatStatsOpen := g.combatStatsOpen
	prevPointer, hadPointer := g.pointer, g.hasPointer
	g.updatePointer(in)
	if in.Pressed(ui.KeyF11) {
		g.requestToggleFullscreen()
	}
	if g.replayActive {
		g.updateReplayInput(in, in.Focused())
		g.finishReplayPresentation()
		g.stepViewFX(w.state == stateBattle, w.paused || g.replayPaused || g.settingsOpen || g.recordsOpen)
		return
	}
	if !g.settingsOpen && !g.runeGridOpen && !g.talentsOpen && !g.challengeOpen && !g.practiceOpen && !g.combatStatsOpen && in.Pressed(ui.KeyM) {
		g.muted = !g.muted
		if !g.muted {
			g.snd.uiClick(g.muted)
		}
	}
	if w.state == stateBattle && !w.paused && !in.Focused() {
		w.TogglePause()
	}

	focused := in.Focused()
	confirm := in.Pressed(ui.KeyEnter) || in.Pressed(ui.KeySpace)
	leftClick := in.PointerPressed(0)
	g.ui.target = g.targetAtPointer()
	clickedTarget := g.ui.target
	// Reduced flashing is a view preference persisted to profileSettings;
	// it can be toggled from title, setup or the pause layer (never mid-fight).
	// Keyboard M and F are handled ONLY here, never again inside pause branch.
	if focused && !g.recordsOpen && !g.settingsOpen && !g.runeGridOpen && !g.talentsOpen && !g.challengeOpen && !g.practiceOpen && !g.combatStatsOpen && in.Pressed(ui.KeyF) &&
		(w.state == stateTitle || w.state == stateSetup || (w.state == stateBattle && w.paused)) {
		g.ui.reduced = !g.ui.reduced
		g.snd.uiClick(g.muted)
	}

	if g.practiceOpen {
		g.updatePracticeInput(in, focused, leftClick, clickedTarget)
	} else if g.combatStatsOpen {
		g.updateCombatStatsInput(in, focused, leftClick, clickedTarget)
	} else if g.challengeOpen {
		// Modal Ascension / seed challenge overlay on Setup: intercepts all keys first.
		g.updateChallengeInput(in, focused, leftClick, clickedTarget)
	} else if g.talentsOpen {
		// Modal talents/presets overlay on Setup: intercepts keys before hotkeys.
		g.updateTalentsInput(in, focused, leftClick, clickedTarget)
	} else if g.runeGridOpen {
		// Modal rune overview on Setup: intercepts keys before slot cycling.
		g.updateRuneGridInput(in, focused, leftClick, clickedTarget)
	} else if g.settingsOpen {
		// Modal settings (or rebind capture): intercepts keys before game hotkeys.
		g.updateSettingsInput(in, focused, leftClick, clickedTarget)
	} else if g.recordsOpen {
		// Cross-cutting 灯录 Hub overlay (成就 / 最近对局 / 专精 / 图鉴).
		// Preserves legacy contracts: Esc / L / Enter / Space closes to origin;
		// clicking non-interactive areas closes the overlay.
		if focused {
			switch {
			case in.Pressed(ui.KeyEscape), in.Pressed(ui.KeyL), confirm:
				g.closeRecords()
			case in.Pressed(ui.Key1):
				g.setRecordsTab(0)
			case in.Pressed(ui.Key2):
				g.setRecordsTab(1)
			case in.Pressed(ui.Key3):
				g.setRecordsTab(2)
			case in.Pressed(ui.Key4):
				g.setRecordsTab(3)
			case in.Pressed(ui.KeyQ):
				g.cycleRecordsTab(-1)
			case in.Pressed(ui.KeyE):
				g.cycleRecordsTab(1)
			case g.recordsTab == recordsTabCodex && in.Pressed(ui.KeyA):
				g.cycleCodexCategory(-1)
			case g.recordsTab == recordsTabCodex && in.Pressed(ui.KeyD):
				g.cycleCodexCategory(1)
			case (g.recordsTab == recordsTabRecent || g.recordsTab == recordsTabCodex) && (in.Pressed(ui.KeyUp) || in.Pressed(ui.KeyW)):
				g.moveRecordsListSelection(-1)
			case (g.recordsTab == recordsTabRecent || g.recordsTab == recordsTabCodex) && (in.Pressed(ui.KeyDown) || in.Pressed(ui.KeyS)):
				g.moveRecordsListSelection(1)
			case g.recordsPageCount() > 1 && in.Pressed(ui.KeyLeft):
				g.turnRecordsPage(-1)
			case g.recordsPageCount() > 1 && in.Pressed(ui.KeyRight):
				g.turnRecordsPage(1)
			case leftClick && g.hasPointer:
				if g.recordsInteractiveTarget(clickedTarget) {
					g.dispatchTarget(clickedTarget)
				} else {
					g.closeRecords()
				}
			}
		}
	} else if focused {
		switch w.state {
		case stateTitle:
			switch {
			case in.Pressed(ui.KeyY):
				g.openPractice(arcadeTraining)
			case in.Pressed(ui.KeyH):
				g.openPractice(arcadeBossRush)
			case in.Pressed(ui.KeyZ):
				g.openPractice(arcadeEndless)
			case in.Pressed(ui.KeyL):
				g.openRecords(false)
			case in.Pressed(ui.KeyO):
				g.openSettings(false)
			case confirm:
				w.EnterSetup()
				g.aim = aimKeyboard
				g.snd.uiConfirm(g.muted)
			case leftClick && g.hasPointer:
				g.dispatchTarget(g.effectiveClickTarget(clickedTarget))
			}
		case stateSetup:
			switch {
			case in.Pressed(ui.KeyEnter), in.Pressed(ui.KeySpace):
				if g.startRunFromSetup() {
					g.aim = aimKeyboard
					g.snd.uiConfirm(g.muted)
				}
			case in.Pressed(ui.KeyEscape), in.Pressed(ui.KeyT):
				w.ToTitle()
				g.snd.uiClick(g.muted)
			case in.Pressed(ui.KeyA), in.Pressed(ui.KeyLeft):
				g.cycleSetupHero(-1)
			case in.Pressed(ui.KeyD), in.Pressed(ui.KeyRight):
				g.cycleSetupHero(1)
			case in.Pressed(ui.KeyQ):
				g.cycleSetupWeapon(-1)
			case in.Pressed(ui.KeyE):
				g.cycleSetupWeapon(1)
			case in.Pressed(ui.Key1):
				g.setupSlot = 0
			case in.Pressed(ui.Key2):
				g.setupSlot = 1
			case in.Pressed(ui.Key3):
				g.setupSlot = 2
			case in.Pressed(ui.Key4):
				g.setupSlot = 3
			case in.Pressed(ui.KeyW), in.Pressed(ui.KeyUp):
				g.cycleSetupSkill(g.setupSlot, -1)
			case in.Pressed(ui.KeyS), in.Pressed(ui.KeyDown):
				g.cycleSetupSkill(g.setupSlot, 1)
			case in.Pressed(ui.KeyV):
				g.openChallenge()
			case in.Pressed(ui.KeyG):
				g.dispatchTarget(uiTarget{kind: targetSetupRuneGridOpen})
			case in.Pressed(ui.KeyB):
				g.openTalents()
			case leftClick && g.hasPointer:
				g.dispatchTarget(g.effectiveClickTarget(clickedTarget))
			}
		case stateIntro:
			if confirm {
				g.dispatchTarget(uiTarget{kind: targetIntroCTA})
			} else if leftClick && g.hasPointer {
				g.dispatchTarget(g.effectiveClickTarget(clickedTarget))
			}
		case stateStageClear:
			switch {
			case in.Pressed(ui.KeyV):
				g.startReplay()
			case w.canPickRoute() && in.Pressed(ui.KeyE):
				g.dispatchTarget(uiTarget{kind: targetEncounter})
			case w.canPickRoute() && (in.Pressed(ui.KeyLeft) || in.Pressed(ui.KeyA) || in.Pressed(ui.Key1)):
				g.dispatchTarget(uiTarget{kind: targetStageRoute, index: int16(routeWarm)})
			case w.canPickRoute() && (in.Pressed(ui.KeyRight) || in.Pressed(ui.KeyD) || in.Pressed(ui.Key2)):
				g.dispatchTarget(uiTarget{kind: targetStageRoute, index: int16(routeHunt)})
			case confirm:
				g.dispatchTarget(uiTarget{kind: targetStageClearCTA})
			case leftClick && g.hasPointer:
				g.dispatchTarget(g.effectiveClickTarget(clickedTarget))
			}
		case stateBattle:
			if w.paused {
				// A parked mouse must not override keyboard navigation or the
				// default Continue action when reopening the menu.
				moved := g.hasPointer && (!hadPointer || g.pointer != prevPointer)
				if t := g.ui.target.kind; (moved || leftClick) && t >= targetPauseContinue && t <= targetPauseReduced {
					g.pauseFocus = int(t - targetPauseContinue)
					g.pauseFocusVisible = false
				}
				switch {
				case in.Pressed(ui.KeyEscape), in.Pressed(ui.KeyP):
					w.TogglePause()
				case in.Pressed(ui.KeyL):
					g.openRecords(true)
				case in.Pressed(ui.KeyO):
					g.openSettings(true)
				case in.Pressed(ui.KeyI):
					g.openCombatStats()
				case in.Pressed(ui.KeyV):
					g.startReplay()
				case in.Pressed(ui.KeyR):
					g.retryStage()
				case in.Pressed(ui.KeyT):
					g.abandonRunToTitle()
				case in.Pressed(ui.KeyUp), in.Pressed(ui.KeyW):
					g.pauseFocus = (g.pauseFocus + 4) % 5
					g.pauseFocusVisible = true
					g.snd.uiClick(g.muted)
				case in.Pressed(ui.KeyDown), in.Pressed(ui.KeyS):
					g.pauseFocus = (g.pauseFocus + 1) % 5
					g.pauseFocusVisible = true
					g.snd.uiClick(g.muted)
				case in.Pressed(ui.KeyEnter):
					g.runPauseAction(g.pauseFocus, w)
				case leftClick && g.hasPointer:
					g.dispatchTarget(g.effectiveClickTarget(clickedTarget))
				}
			} else {
				if in.Pressed(ui.KeyEscape) || in.Pressed(ui.KeyP) {
					w.TogglePause()
				} else {
					if leftClick && g.hasPointer && clickedTarget.kind == targetTutorialSkip {
						g.dispatchTarget(clickedTarget)
					}
					g.ensureReplayCapture()
					prevDashDeny, prevBurstDeny := w.dashDenyFX, w.burstDenyFX
					battleInput := g.readBattleInput(in)
					g.frozen = !w.Step(battleInput)
					g.captureReplayStep(battleInput)
					g.stepTutorial()
					if w.dashDenyFX > prevDashDeny || w.burstDenyFX > prevBurstDeny {
						g.snd.uiClick(g.muted)
					}
				}
			}
		case stateUpgrade:
			choice := -1
			n := len(w.choices)
			switch {
			case in.Pressed(ui.Key1):
				choice = 0
			case in.Pressed(ui.Key2):
				choice = 1
			case in.Pressed(ui.Key3):
				choice = 2
			case in.Pressed(ui.KeyR):
				// Handled locally; keep choice < 0 so we never also pick a card.
				choice = -2
				g.doRerollDraft()
			case n > 0 && (in.Pressed(ui.KeyLeft) || in.Pressed(ui.KeyA)):
				if g.upgradeFocus < 0 {
					g.upgradeFocus = n - 1
				} else {
					g.upgradeFocus = (g.upgradeFocus - 1 + n) % n
				}
				g.snd.uiClick(g.muted)
			case n > 0 && (in.Pressed(ui.KeyRight) || in.Pressed(ui.KeyD)):
				if g.upgradeFocus < 0 {
					g.upgradeFocus = 0
				} else {
					g.upgradeFocus = (g.upgradeFocus + 1) % n
				}
				g.snd.uiClick(g.muted)
			case n > 0 && confirm && g.upgradeFocus >= 0 && g.upgradeFocus < n:
				choice = g.upgradeFocus
			case n > 0 && confirm:
				g.noticeText = "请先按 1–3 直接选印，或按 ←/→ 选牌后再按 Enter 确认"
				g.noticeUntil = g.steps + 120
				g.snd.uiClick(g.muted)
			}
			if choice >= 0 {
				w.ChooseUpgrade(choice)
				g.aim = aimKeyboard
			} else if choice == -1 && leftClick && g.hasPointer {
				g.dispatchTarget(g.effectiveClickTarget(clickedTarget))
			}
		case stateVictory:
			switch {
			case in.Pressed(ui.KeyV):
				g.startReplay()
			case in.Pressed(ui.KeyT):
				w.ToTitle()
			case confirm:
				w.ReturnToSetup()
				g.aim = aimKeyboard
				g.snd.uiConfirm(g.muted)
			case leftClick && g.hasPointer:
				g.dispatchTarget(g.effectiveClickTarget(clickedTarget))
			}
		case stateDefeat:
			switch {
			case in.Pressed(ui.KeyV):
				g.startReplay()
			case in.Pressed(ui.KeyR), in.Pressed(ui.KeyEnter):
				g.retryStage()
				g.aim = aimKeyboard
			case in.Pressed(ui.KeyT):
				g.abandonRunToTitle()
			case leftClick && g.hasPointer:
				g.dispatchTarget(g.effectiveClickTarget(clickedTarget))
			}
		}
	}

	// Observe the final state after keyboard, pointer and focus-loss actions.
	if w.state == stateBattle && w.paused && (prevState != stateBattle || !prevPaused) {
		g.pauseFocus = 0
		g.pauseFocusVisible = true
	}
	if w.state == stateUpgrade && prevState != stateUpgrade {
		g.upgradeFocus = -1
		g.noticeText = ""
		g.noticeUntil = 0
	}
	g.recordRunTransitions(prevState)
	g.syncProfile()

	g.ui.target = g.targetAtPointer()
	// Suppress press feedback for the element that happens to sit under the
	// cursor on a newly opened screen (cross-screen ghost press).
	sameSurface := w.state == prevState && w.paused == prevPaused && g.recordsOpen == prevRecordsOpen &&
		g.settingsOpen == prevSettingsOpen && g.runeGridOpen == prevRuneGridOpen && g.talentsOpen == prevTalentsOpen && g.challengeOpen == prevChallengeOpen &&
		g.practiceOpen == prevPracticeOpen && g.combatStatsOpen == prevCombatStatsOpen
	clicked := clickedTarget.kind != targetNone && sameSurface
	g.ui.motionReduced = g.prefs.ReducedMotion
	g.ui.advance(w, w.state == stateBattle && w.paused, clicked)
	g.stepViewFX(w.state != stateTitle && w.state != stateSetup,
		w.paused || g.settingsOpen || g.recordsOpen || g.talentsOpen || g.runeGridOpen || g.challengeOpen || g.combatStatsOpen || g.practiceOpen)

	if g.snd != nil {
		g.snd.setEventPan(w.eventPanAverage())
		g.snd.setVolumeScale(g.prefs.SFXVolume * g.prefs.MasterVolume)
		g.snd.music.setVolumeScale(g.prefs.BGMVolume * g.prefs.MasterVolume)
		g.snd.play(w.events, g.muted)
		g.snd.music.apply(musicCueFor(w, focused), g.muted)
	}
	w.events = w.events[:0]
}

// Draw paints vectors directly into the window painter under a uniform
// letterbox scale transform so text and hairlines rasterise at native screen
// resolution. g.canvas is kept for snapshot/benchmark helpers.
func (g *nightGame) Draw(p *ui.Painter, r ui.Rect, alpha float64) {
	g.viewW, g.viewH = float64(r.W), float64(r.H)
	if g.skipDraw {
		return
	}
	a := float64(1)
	if !g.frozen && g.w.state == stateBattle && !g.w.paused {
		a = alpha
	}
	v := g.viewport(g.viewW, g.viewH)
	box := v.box
	// Only decoration extends into the margins. The arena, widgets and all
	// click targets stay in the same letterboxed rectangle as the simulation.
	if g.caption.Height > 0 && (box.x > 0.5 || box.y > 0.5) && g.art != nil {
		bg := g.art.uiTitleBg
		if g.w.state != stateTitle && g.w.state != stateSetup {
			bg = g.art.bgForStage(g.w.stage)
		}
		if bg != nil {
			cover := max(g.viewW/canvasW, g.viewH/canvasH)
			bw, bh := canvasW*cover, canvasH*cover
			p.ImageRegion(bg, ui.Rect{}, ur(float64(r.X)+(g.viewW-bw)/2, float64(r.Y)+(g.viewH-bh)/2, bw, bh), ui.ImageOptions{})
			p.Fill(r, uiInkDeep.Alpha(0.75), 0)
		}
	}
	k := float32(box.w / canvasW)
	t := ui.Scaling(k, k).Then(ui.Translation(float32(float64(r.X)+box.x), float32(float64(r.Y)+box.y)))
	p.Transform(t, 0, 0, func() {
		p.Clip(ur(0, 0, canvasW, canvasH), 0, func() {
			g.drawFrame(p, math.Max(0, math.Min(1, a)))
			g.drawAchievementToast(p)
		})
	})
}
