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

	// Attempt-ledger cursors: how much of the CURRENT attempt's stageKills,
	// stageQtes and stageTime has already been folded into lifetime totals.
	segCommittedKills int
	segCommittedQtes  int
	segCommittedTime  float64
	runDefeats        int // real stateDefeat entries in the current run
	lastSaveRetryStep float64
}

func newNightGame(art *artSet, withSound bool, seed uint64) *nightGame {
	ensureUIFonts()
	g := &nightGame{
		w:            newWorld(seed),
		art:          art,
		canvas:       ui.NewCanvas(int(canvasW), int(canvasH)),
		aim:          aimKeyboard,
		frozen:       true,
		upgradeFocus: -1,
	}
	if withSound {
		g.snd = newSounds()
	}
	return g
}

func (g *nightGame) view(c *ui.Context) {
	e := game.View(c, g).Fill().Background(ui.Hex("#070b16")).Label("夜行灯守")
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
		box := fitRect(vw, vh)
		lx := (float64(px) - box.x) / box.w * canvasW
		ly := (float64(py) - box.y) / box.h * canvasH
		if lx >= 0 && lx < canvasW && ly >= 0 && ly < canvasH &&
			g.targetAtLogical(lx, ly).kind != targetNone {
			cur = ui.CursorPointer
		}
	}
	e.Cursor(cur)
}

func (g *nightGame) updatePointer(in *game.Input) {
	vw, vh := in.Size()
	x, y, over := in.Pointer()
	box := fitRect(float64(vw), float64(vh))
	if box.w <= 0 || box.h <= 0 {
		g.hasPointer = false
		return
	}
	lx := (float64(x) - box.x) / box.w * canvasW
	ly := (float64(y) - box.y) / box.h * canvasH
	inside := lx >= 0 && lx < canvasW && ly >= 0 && ly < canvasH
	// InputPointerDown updates x,y without setting inside in Mygo's game
	// plugin; honour click/press positions so clicking without a prior mouse
	// move still hits buttons, while letterbox clicks stay outside.
	active := over || in.PointerPressed(0) || in.PointerDown(0) || in.PointerReleased(0)
	if inside && active {
		g.pointer = vec{lx, ly}
		g.hasPointer = true
		return
	}
	g.hasPointer = false
}

func (g *nightGame) readBattleInput(in *game.Input) stepInput {
	var move vec
	if in.Down(ui.KeyA) || in.Down(ui.KeyLeft) {
		move.x--
	}
	if in.Down(ui.KeyD) || in.Down(ui.KeyRight) {
		move.x++
	}
	if in.Down(ui.KeyW) || in.Down(ui.KeyUp) {
		move.y--
	}
	if in.Down(ui.KeyS) || in.Down(ui.KeyDown) {
		move.y++
	}
	if move.len() > 1 {
		move = move.norm()
	}

	jHeld := in.Down(ui.KeyJ)
	// Letterbox clicks outside the 16:9 logical canvas must never trigger a
	// weapon, switch mouse aim or spend a full-charge ultimate.
	mouseHeld := g.hasPointer && in.PointerDown(0)
	attackHeld := jHeld || mouseHeld
	if mouseHeld {
		g.aim = aimMouse
	} else if jHeld || in.Pressed(ui.KeyJ) {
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
		dashPressed:  in.Pressed(ui.KeySpace),
		burstPressed: in.Pressed(ui.KeyK) || (g.hasPointer && in.PointerPressed(1)),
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
		if g.w.StartRun() {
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
	g.updatePointer(in)
	if in.Pressed(ui.KeyM) {
		g.muted = !g.muted
		if !g.muted {
			g.snd.uiClick(g.muted)
		}
	}
	if w.state == stateBattle && !w.paused && !in.Focused() {
		w.paused = true
	}
	if w.state == stateBattle && w.paused && !(prevState == stateBattle && prevPaused) {
		g.pauseFocus = 0
		g.pauseFocusVisible = false
	}
	if w.state == stateUpgrade && prevState != stateUpgrade {
		g.upgradeFocus = -1
		g.noticeText = ""
	}

	focused := in.Focused()
	confirm := in.Pressed(ui.KeyEnter) || in.Pressed(ui.KeySpace)
	leftClick := in.PointerPressed(0)
	g.ui.target = g.targetAtPointer()
	clickedTarget := g.ui.target
	// Reduced flashing is a view preference persisted to profileSettings;
	// it can be toggled from title, setup or the pause layer (never mid-fight).
	// Keyboard M and F are handled ONLY here, never again inside pause branch.
	if focused && in.Pressed(ui.KeyF) &&
		(w.state == stateTitle || w.state == stateSetup || (w.state == stateBattle && w.paused)) {
		g.ui.reduced = !g.ui.reduced
		g.snd.uiClick(g.muted)
	}

	switch w.state {
	case stateTitle:
		if g.recordsOpen {
			if focused {
				switch {
				case in.Pressed(ui.KeyEscape), in.Pressed(ui.KeyL), confirm:
					g.recordsOpen = false
					g.snd.uiClick(g.muted)
				case leftClick && g.hasPointer:
					g.recordsOpen = false
					g.snd.uiClick(g.muted)
				}
			}
		} else if focused {
			switch {
			case leftClick && clickedTarget.kind == targetTitleReduced:
				g.ui.reduced = !g.ui.reduced
				g.snd.uiClick(g.muted)
			case leftClick && clickedTarget.kind == targetTitleRecords, in.Pressed(ui.KeyL):
				g.recordsOpen = true
				g.snd.uiClick(g.muted)
			case confirm:
				w.EnterSetup()
				g.aim = aimKeyboard
				g.snd.uiConfirm(g.muted)
			case leftClick && g.hasPointer:
				w.EnterSetup()
				g.aim = aimKeyboard
				g.snd.uiConfirm(g.muted)
			}
		}
	case stateSetup:
		if focused {
			switch {
			case in.Pressed(ui.KeyEnter), in.Pressed(ui.KeySpace):
				if w.StartRun() {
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
			case leftClick:
				g.handleSetupTarget(clickedTarget)
			}
		}
	case stateIntro:
		if focused && (confirm || (leftClick && g.hasPointer)) {
			g.beginBattle()
			g.aim = aimKeyboard
			g.snd.uiConfirm(g.muted)
		}
	case stateStageClear:
		if focused && (confirm || (leftClick && g.hasPointer)) {
			w.ContinueStageClear()
			g.aim = aimKeyboard
			g.snd.uiConfirm(g.muted)
		}
	case stateBattle:
		if w.paused {
			// Keep keyboard focus in sync with hovered pause row so Enter
			// always executes the row the player is pointing at.
			if t := g.ui.target.kind; t >= targetPauseContinue && t <= targetPauseReduced {
				g.pauseFocus = int(t - targetPauseContinue)
			}
			if focused {
				switch {
				case in.Pressed(ui.KeyEscape), in.Pressed(ui.KeyP):
					w.TogglePause()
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
				case leftClick && g.hasPointer && clickedTarget.kind >= targetPauseContinue && clickedTarget.kind <= targetPauseReduced:
					g.runPauseAction(int(clickedTarget.kind-targetPauseContinue), w)
				}
			}
		} else if focused {
			if in.Pressed(ui.KeyEscape) || in.Pressed(ui.KeyP) {
				w.TogglePause()
			} else {
				prevDashDeny, prevBurstDeny := w.dashDenyFX, w.burstDenyFX
				g.frozen = !w.Step(g.readBattleInput(in))
				if w.dashDenyFX > prevDashDeny || w.burstDenyFX > prevBurstDeny {
					// Soft, already-throttled wooden tick for an input that
					// expired unused (dash on cooldown / ult short of energy).
					g.snd.uiClick(g.muted)
				}
			}
		}
	case stateUpgrade:
		if focused {
			choice := -1
			n := len(w.choices)
			switch {
			case in.Pressed(ui.Key1):
				choice = 0
			case in.Pressed(ui.Key2):
				choice = 1
			case in.Pressed(ui.Key3):
				choice = 2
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
				// Deliberately keep upgradeFocus=-1 on entry so pressing Enter
				// twice never auto-picks card 0; give clear feedback instead.
				g.noticeText = "请先按 1–3 直接选印，或按 ←/→ 选牌后再按 Enter 确认"
				g.noticeUntil = g.steps + 120
				g.snd.uiClick(g.muted)
			default:
				if leftClick && g.hasPointer {
					for i, r := range upgradeCardRects() {
						if r.contains(g.pointer.x, g.pointer.y) {
							choice = i
							break
						}
					}
				}
			}
			if choice >= 0 {
				w.ChooseUpgrade(choice)
				g.aim = aimKeyboard
			}
		}
	case stateVictory:
		if focused {
			switch {
			case leftClick && g.hasPointer && (clickedTarget.kind == targetVictoryTitle || victoryTitleRect().contains(g.pointer.x, g.pointer.y)):
				w.ToTitle()
			case in.Pressed(ui.KeyT):
				w.ToTitle()
			case confirm:
				w.ReturnToSetup()
				g.aim = aimKeyboard
				g.snd.uiConfirm(g.muted)
			case leftClick && g.hasPointer:
				w.ReturnToSetup()
				g.aim = aimKeyboard
				g.snd.uiConfirm(g.muted)
			}
		}
	case stateDefeat:
		if focused {
			switch {
			case in.Pressed(ui.KeyR), in.Pressed(ui.KeyEnter):
				g.retryStage()
				g.aim = aimKeyboard
			case in.Pressed(ui.KeyT):
				g.abandonRunToTitle()
			case leftClick && g.hasPointer:
				if clickedTarget.kind == targetDefeatTitle || defeatTitleRect().contains(g.pointer.x, g.pointer.y) {
					g.abandonRunToTitle()
				} else {
					g.retryStage()
					g.aim = aimKeyboard
				}
			}
		}
	}

	g.recordRunTransitions(prevState)
	g.syncProfile()

	g.ui.target = g.targetAtPointer()
	// Suppress press feedback for the element that happens to sit under the
	// cursor on a newly opened screen (cross-screen ghost press).
	sameSurface := w.state == prevState && w.paused == prevPaused
	clicked := clickedTarget.kind != targetNone && sameSurface
	g.ui.advance(w, w.state == stateBattle && w.paused, clicked)

	if g.snd != nil {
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
	box := fitRect(float64(r.W), float64(r.H))
	k := float32(box.w / canvasW)
	t := ui.Scaling(k, k).Then(ui.Translation(float32(float64(r.X)+box.x), float32(float64(r.Y)+box.y)))
	p.Transform(t, 0, 0, func() {
		p.Clip(ur(0, 0, canvasW, canvasH), 0, func() {
			g.drawFrame(p, math.Max(0, math.Min(1, a)))
			g.drawAchievementToast(p)
		})
	})
}
