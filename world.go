package main

import (
	"math"
	"math/rand/v2"
)

const (
	stepTime = 1.0 / 60.0

	canvasW = 1280.0
	canvasH = 720.0

	arenaCX = 640.0
	arenaCY = 400.0
	arenaRX = 540.0
	arenaRY = 275.0

	playerRadius     = 18.0
	playerSpeed      = 240.0
	dashDuration     = 0.18
	dashDistance     = 170.0
	dashTailInvuln   = 0.08
	baseDashCooldown = 1.8
	comboGrace       = 0.45
	hurtInvuln       = 0.75
	burstInvuln      = 0.5

	stageClearHealFrac = 0.30
	// inputBufferSeconds is how long an edge press of dash/burst stays buffered
	// across hitstop or the last instants of a cooldown before being rejected.
	inputBufferSeconds = 0.12
	energyPerEnemyHit  = 7
	energyPerKill      = 5
	energyPerCut       = 4
)

var playerSpawn = vec{x: 640, y: 520}

type vec struct{ x, y float64 }

func (a vec) add(b vec) vec       { return vec{a.x + b.x, a.y + b.y} }
func (a vec) sub(b vec) vec       { return vec{a.x - b.x, a.y - b.y} }
func (a vec) scale(s float64) vec { return vec{a.x * s, a.y * s} }
func (a vec) len() float64        { return math.Hypot(a.x, a.y) }
func (a vec) norm() vec {
	if l := a.len(); l > 1e-9 {
		return vec{a.x / l, a.y / l}
	}
	return vec{}
}
func (a vec) dot(b vec) float64 { return a.x*b.x + a.y*b.y }

func lerpVec(a, b vec, t float64) vec {
	return vec{a.x + (b.x-a.x)*t, a.y + (b.y-a.y)*t}
}

func aimAt(from, to, fallback vec) vec {
	if d := to.sub(from).norm(); d.len() > 0 {
		return d
	}
	if f := fallback.norm(); f.len() > 0 {
		return f
	}
	return vec{1, 0}
}

func clampArenaEllipse(p vec, rx, ry float64) vec {
	dx := (p.x - arenaCX) / rx
	dy := (p.y - arenaCY) / ry
	q := dx*dx + dy*dy
	if q <= 1 {
		return p
	}
	k := 1 / math.Sqrt(q)
	return vec{arenaCX + (p.x-arenaCX)*k, arenaCY + (p.y-arenaCY)*k}
}

func arenaSpawnEllipse(angle, inset, rx, ry float64) vec {
	return vec{
		arenaCX + (rx-inset)*math.Cos(angle),
		arenaCY + (ry-inset)*math.Sin(angle),
	}
}

func insideArenaEllipse(p vec, rx, ry float64) bool {
	dx := (p.x - arenaCX) / rx
	dy := (p.y - arenaCY) / ry
	return dx*dx+dy*dy <= 1
}

func arenaRayDistanceEllipse(origin, dir vec, rx, ry float64) float64 {
	d := dir.norm()
	if d.len() < 1e-9 {
		return 0
	}
	ox, oy := (origin.x-arenaCX)/rx, (origin.y-arenaCY)/ry
	ux, uy := d.x/rx, d.y/ry
	a := ux*ux + uy*uy
	if a < 1e-18 {
		return 0
	}
	b := 2 * (ox*ux + oy*uy)
	c := ox*ox + oy*oy - 1
	disc := b*b - 4*a*c
	if disc < 0 {
		return 0
	}
	t := (-b + math.Sqrt(disc)) / (2 * a)
	if t < 0 {
		return 0
	}
	return t
}

// Package-level helpers keep the default arena geometry (540x275) for pure
// unit tests and legacy callers; live simulation uses the per-stage methods on
// world below so stage 4's ellipse bounds collision, spawns, bullets and lanes.
func clampArena(p vec) vec { return clampArenaEllipse(p, arenaRX, arenaRY) }

func arenaSpawn(angle, inset float64) vec { return arenaSpawnEllipse(angle, inset, arenaRX, arenaRY) }

func insideArena(p vec) bool { return insideArenaEllipse(p, arenaRX, arenaRY) }

func arenaRayDistance(origin, dir vec) float64 {
	return arenaRayDistanceEllipse(origin, dir, arenaRX, arenaRY)
}

// arenaRadii returns the active stage's ellipse radii (default 540x275 for
// stages 0..2 and out-of-range test stages).
func (w *world) arenaRadii() (rx, ry float64) {
	rx, ry = arenaRX, arenaRY
	if w != nil && w.stage >= 0 && w.stage < len(stageDefs) {
		st := stageDefs[w.stage]
		if st.rx > 0 {
			rx = st.rx
		}
		if st.ry > 0 {
			ry = st.ry
		}
	}
	return rx, ry
}

func (w *world) clampArenaP(p vec) vec {
	rx, ry := w.arenaRadii()
	return clampArenaEllipse(p, rx, ry)
}

func (w *world) arenaSpawnP(angle, inset float64) vec {
	rx, ry := w.arenaRadii()
	return arenaSpawnEllipse(angle, inset, rx, ry)
}

func (w *world) insideArenaP(p vec) bool {
	rx, ry := w.arenaRadii()
	return insideArenaEllipse(p, rx, ry)
}

func (w *world) arenaRayDist(origin, dir vec) float64 {
	rx, ry := w.arenaRadii()
	return arenaRayDistanceEllipse(origin, dir, rx, ry)
}

type gameState int

const (
	stateTitle gameState = iota
	stateSetup
	stateIntro
	stateBattle
	stateStageClear
	stateUpgrade
	stateVictory
	stateDefeat
)

// arcadeMode identifies session-only practice activities. These modes reuse
// the deterministic battle simulation, but never enter the normal run ledger
// or award persistent rewards.
type arcadeMode uint8

const (
	arcadeNone arcadeMode = iota
	arcadeTraining
	arcadeBossRush
	arcadeEndless
)

type soundEvent int

const (
	evSlash1 soundEvent = iota
	evSlash2
	evSlash3
	evHit
	evHeavyHit
	evCut
	evKill
	evDash
	evHurt
	evBurst
	evReady
	evStageClear
	evChoose
	evBossPhase
	evVictory
	evDefeat
	evQte
	evSlow
	evBow
	evCrossbow
	evCast
	evChakram
	// Inserted BEFORE evMenu so evMenu remains the upper array bound for
	// [evMenu + 1] buffers across audio and tests.
	evWarnCharge // enemy heavy telegraph start (positional stereo pan)
	evWarnBlast  // hazard rune explosion (positional stereo pan)
	evCrit       // critical strike impact (reuses synthesized PCM via pitch/volume)
	evMenu
)

// emitPositionalEvent appends a world sound event and accumulates its stereo
// pan relative to the keeper so the audio layer can SetPan enemy warnings.
func (w *world) emitPositionalEvent(ev soundEvent, pos vec) {
	w.events = append(w.events, ev)
	pan := (pos.x - w.player.pos.x) / 520.0
	w.eventPanSum += min(0.85, max(-0.85, pan))
	w.eventPanN++
}

func (w *world) eventPanAverage() float64 {
	if w.eventPanN <= 0 {
		return 0
	}
	return w.eventPanSum / float64(w.eventPanN)
}

type stepInput struct {
	move         vec
	attackHeld   bool
	attackDir    vec
	dashPressed  bool
	burstPressed bool
}

type player struct {
	pos, prev, facing vec
	hp, maxHP         int

	attackTimer   float64
	attackElapsed float64
	attackTotal   float64
	attackStep    int
	attackDir     vec
	attackFired   bool
	comboTimer    float64
	comboIndex    int

	attackHitEnemies map[int]struct{}
	attackHitProjs   map[int]struct{}

	dashTimer      float64
	dashCooldown   float64
	dashInvuln     float64
	dashDir        vec
	dashTrailTimer float64
	dashSpent      bool

	invuln    float64
	hurtFlash float64
	energy    int
}

func freshPlayer(hero heroKind) player {
	hp := baseMaxHP + heroDefs[hero].maxHPBonus
	return player{
		pos: playerSpawn, prev: playerSpawn, facing: vec{0, -1},
		hp: hp, maxHP: hp,
	}
}

type stageSummary struct {
	stage int
	route stageRoute
	time  float64
	kills int
	qtes  int
	hits  int
}

type world struct {
	// Random streams separated by concern so cosmetic particle saturation or
	// re-drawing never perturbs wave angles, boss summons, crits or draft cards.
	rng       *rand.Rand // gameplay waves/summons/patterns
	draftRng  *rand.Rand // rune draft / rerolls only
	fxRng     *rand.Rand // visual particles only
	combatRng *rand.Rand // damage/crit rolls
	// Keep the PCG sources alongside their Rand wrappers so a live battle can
	// be cloned for deterministic replay without perturbing any stream.
	rngSource       *rand.PCG
	draftRngSource  *rand.PCG
	fxRngSource     *rand.PCG
	combatRngSource *rand.PCG
	seed            uint64
	loadout         loadout

	statsKey   statsCacheKey
	statsValue combatStats
	statsValid bool

	state     gameState
	paused    bool
	stage     int
	wave      int
	route     stageRoute
	nextRoute stageRoute     // tentative on clear, locked during the draft
	offer     encounterOffer // tentative until the route is confirmed
	encounter encounterKind  // locked for the draft and all attempts of its stage

	waveBreak     float64
	spawnQueue    []enemyKind
	pending       []pendingSpawn
	spawnCooldown float64
	spawnAngle    float64

	player      player
	enemies     []enemy
	projectiles []projectile
	hazards     []hazard
	pickups     []pickup
	nextEnemyID int
	nextProjID  int

	// projDead is scratch storage for stepProjectiles, reused each frame.
	projDead []bool

	choices  []upgradeKind
	levels   [upgradeCount]int
	draftCtx draftContext

	// draftFocus biases the rune draft toward the starting loadout's dominant
	// tag (with a guaranteed focus card). Reroll charges are per-draft / per-run
	// and deliberately live outside mech so clearBattlefield never wipes them.
	draftFocus        runeTag
	freeRerolls       int
	rerollTokens      int
	rerollDropsEarned int

	// 灯潮明晦 stage-4 drifting warm safe zone (position-driven, outside statsCache).
	tidePos       vec
	tideTime      float64
	tideEnergyAcc float64

	// 潮门天阙 stage-5 periodic tidal-rift hazards. These are runtime-only
	// fields and deliberately stay out of statsCacheKey and profile schema.
	riftTime     float64
	riftCooldown float64
	riftAngle    float64

	// metaBonuses is the active run's meta snapshot (set from nextMetaBonuses in
	// resetRun so RetryStage keeps the run's snapshot while a new run picks up
	// current talents). nextMetaBonuses is staged continuously by syncProfile.
	metaBonuses     metaBonuses
	nextMetaBonuses metaBonuses

	// ultCastSeq increments on every successful ultimate cast and tags ult
	// hits for 续焰 (never reset by clearBattlefield while enemies also clear).
	ultCastSeq int

	// mech holds dynamic rune/hero mechanic state (fixed-size arrays, no heap
	// growth) reset per stage attempt in clearBattlefield. Never part of stats().
	mech runeMechState

	runTime         float64
	stageTime       float64
	kills           int
	stageKills      int
	runQtes         int // total perfect dodges across whole run (never reset on RetryStage)
	runHits         int // all accepted hits, including failed and restarted attempts
	fatal           fatalHit
	seenEnemyMask   uint64       // enemyKind bitmask encountered during this run
	runMode         int          // 0 normal, 1 ascension, 2 daily, 3 custom (4B stores, 4C populates)
	ascension       int          // active ascension level 0..5 (0 for normal/daily/custom)
	seedLabel       string       // human-readable challenge seed code ("" on plain runs)
	affixPos        int          // challenge positive affix index 0..3 (used when runMode is Daily/Custom)
	affixNeg        int          // challenge negative affix index 0..3
	runMods         runModifiers // combined ascension/affix snapshot (zero value neutral)
	stageEliteKills int
	stageQtes       int
	stageHits       int
	retries         int
	attempts        int
	lastSlowDur     float64
	lastSlowAmount  float64
	stageSummaries  []stageSummary

	// Session-only activities. They deliberately stay outside runMode so old
	// profile validation and challenge records remain unchanged.
	arcadeMode     arcadeMode
	trainingEnemy  enemyKind
	trainingRounds int
	bossRushIndex  int
	endlessWave    int
	events         []soundEvent

	particles  []particle
	popups     []popup
	shockwaves []shockwave
	trails     []trailFX
	impacts    []impactFX
	arcGhosts  []arcGhost
	bursts     []burstFX

	banner           string
	bannerTime       float64
	bannerMax        float64
	qteFlash         float64
	shieldFeedbackCD float64 // throttles Boss phase-shift immunity visual feedback
	shake            float64
	hitstop          int
	kick             vec
	kickTime         float64

	bossDefeated bool
	bossStarted  bool

	// Fixed-step edge input buffers (seconds remaining) and deny highlights.
	dashBuf      float64
	burstBuf     float64
	dashDenyFX   float64
	burstDenyFX  float64
	healPopupAcc int
	healPopupT   float64
	eventPanSum  float64
	eventPanN    int

	// lastRollCrit only tags the next visual feedback with a critical hit. It is
	// written by rollDamage after the combat RNG has already been consumed.
	lastRollCrit bool
}

func newWorld(seed uint64) *world {
	l := defaultLoadout()
	w := &world{
		seed:    seed,
		loadout: l,
		state:   stateTitle,
		player:  freshPlayer(l.hero),
		events:  make([]soundEvent, 0, 24),
	}
	w.resetRNGStreams()
	return w
}

func (w *world) resetCombatRng() {
	w.combatRngSource = rand.NewPCG(w.seed^0x9e3779b97f4a7c15, w.seed^0xd1b54a32d192ed03)
	w.combatRng = rand.New(w.combatRngSource)
}

// resetRNGStreams seeds all independent random streams deterministically for
// a brand-new run. RetryStage intentionally does NOT call this (it keeps the
// ongoing stream state within a run), while NewRun/resetRun do.
func (w *world) resetRNGStreams() {
	w.rngSource = rand.NewPCG(w.seed, w.seed^0xa0761d6478bd642f)
	w.draftRngSource = rand.NewPCG(w.seed^0x632be5ab, w.seed^0x85157af5)
	w.fxRngSource = rand.NewPCG(w.seed^0x2545f491, w.seed^0x9e3779b9)
	w.rng = rand.New(w.rngSource)
	w.draftRng = rand.New(w.draftRngSource)
	w.fxRng = rand.New(w.fxRngSource)
	w.resetCombatRng()
}

func (w *world) currentStage() *stageDef { return &stageDefs[w.stage] }

func (w *world) waveCount() int { return len(stageDefs[w.stage].waves) }

func (w *world) clearBattlefield() {
	// Truncate instead of dropping the backing arrays so starting another
	// stage or retrying a battle reuses the capacity already paid for.
	clear(w.enemies)
	w.enemies = w.enemies[:0]
	clear(w.projectiles)
	w.projectiles = w.projectiles[:0]
	clear(w.hazards)
	w.hazards = w.hazards[:0]
	clear(w.pickups)
	w.pickups = w.pickups[:0]
	w.pending = w.pending[:0]
	w.spawnQueue = w.spawnQueue[:0]
	clear(w.particles)
	w.particles = w.particles[:0]
	clear(w.popups)
	w.popups = w.popups[:0]
	w.shockwaves = w.shockwaves[:0]
	w.trails = w.trails[:0]
	w.impacts = w.impacts[:0]
	w.arcGhosts = w.arcGhosts[:0]
	w.bursts = w.bursts[:0]
	w.waveBreak = 0
	w.spawnCooldown = 0
	w.banner = ""
	w.bannerTime = 0
	w.bannerMax = 0
	w.qteFlash = 0
	w.shieldFeedbackCD = 0
	w.shake = 0
	w.hitstop = 0
	w.kick = vec{}
	w.kickTime = 0
	w.bossDefeated = false
	w.bossStarted = false
	w.dashBuf = 0
	w.burstBuf = 0
	w.dashDenyFX = 0
	w.burstDenyFX = 0
	w.healPopupAcc = 0
	w.healPopupT = 0
	w.riftTime = 0
	w.riftCooldown = 0
	w.riftAngle = -0.45
	// Transient rune/hero mechanic zones, timers, stacks and deferred shots
	// never carry across stages, retries or wave transitions that clear the field.
	w.mech = runeMechState{swingMul: 1}
	w.fatal = fatalHit{}
	w.resetLampTide()
	w.resetRiftTide()
}

// resetRun clears every trace of the previous run, including rune levels.
// The loadout itself is kept so retries and "再战" remember it.
func (w *world) resetRun() {
	w.clearBattlefield()
	// Snapshot run-start meta talents once per new run (never in RetryStage, so
	// mid-run talent changes never leak into an ongoing run's retries).
	w.metaBonuses = w.nextMetaBonuses
	// Batch 4C: fold run-mode / affix modifiers into this run's stats snapshot
	// (computed once here so RetryStage keeps the exact same modifier snapshot).
	w.runMods = buildRunModifiers(w.runMode, w.ascension, w.affixPos, w.affixNeg)
	w.runMods.applyToMeta(&w.metaBonuses)
	w.player = freshPlayer(w.loadout.hero)
	w.levels = [upgradeCount]int{}
	w.choices = nil
	w.stage = 0
	w.wave = 0
	w.route, w.nextRoute = routeNone, routeNone
	w.offer, w.encounter = encounterOffer{}, encounterNone
	w.runTime = 0
	w.stageTime = 0
	w.kills = 0
	w.runQtes = 0
	w.runHits = 0
	w.seenEnemyMask = 0
	w.stageKills = 0
	w.stageEliteKills = 0
	w.stageQtes = 0
	w.stageHits = 0
	w.retries = 0
	w.attempts = 0
	w.lastSlowDur = 0
	w.lastSlowAmount = 0
	w.stageSummaries = nil
	w.trainingRounds = 0
	w.bossRushIndex = 0
	w.endlessWave = 0
	w.paused = false
	w.draftCtx = draftContextNone
	w.draftFocus = draftFocusTag(w.loadout.skills)
	w.freeRerolls = 0
	w.rerollTokens = 0
	w.rerollDropsEarned = 0
	w.ultCastSeq = 0
	w.nextEnemyID = 0
	w.nextProjID = 0
	w.resetRNGStreams()
}

// grantStartingRunes applies the four loadout runes at level 1 and refreshes
// the keeper's health so starting runes such as 铁骨 take effect from the very
// first battle. Called only when a new run begins; leaving a run keeps the
// cleared levels from resetRun.
func (w *world) grantStartingRunes() {
	w.levels = w.loadout.startingLevels()
	w.player.maxHP = w.stats().maxHP
	w.player.hp = w.player.maxHP
}

func (l loadout) startingLevels() (levels [upgradeCount]int) {
	for _, kind := range l.skills {
		if kind >= 0 && kind < upgradeCount {
			levels[kind] = 1
		}
	}
	return levels
}

func (w *world) setupValid() bool { return w.loadout.valid() }

// EnterSetup opens the loadout screen, keeping the last chosen loadout.
func (w *world) EnterSetup() {
	if w.state != stateTitle && w.state != stateSetup {
		return
	}
	if !w.loadout.valid() {
		w.loadout = defaultLoadout()
	}
	w.paused = false
	w.choices = nil
	w.state = stateSetup
}

// ToggleSetupSkill adds/removes a rune while respecting the four-rune limit.
// It returns true when the selection changed.
func (w *world) ToggleSetupSkill(kind upgradeKind) bool {
	if w.state != stateSetup || kind < 0 || kind >= upgradeCount {
		return false
	}
	for i, k := range w.loadout.skills {
		if k == kind {
			w.loadout.skills = append(w.loadout.skills[:i], w.loadout.skills[i+1:]...)
			return true
		}
	}
	if len(w.loadout.skills) >= 4 {
		return false
	}
	w.loadout.skills = append(w.loadout.skills, kind)
	return true
}

// SetSetupSkill replaces one rune slot while keeping the four-rune loadout
// distinct. Cycling controls use this so the loadout is never left incomplete.
func (w *world) SetSetupSkill(slot int, kind upgradeKind) bool {
	if w.state != stateSetup || !w.setupValid() || slot < 0 || slot >= len(w.loadout.skills) {
		return false
	}
	if kind < 0 || kind >= upgradeCount {
		return false
	}
	for i, k := range w.loadout.skills {
		if i != slot && k == kind {
			return false
		}
	}
	if w.loadout.skills[slot] == kind {
		return false
	}
	w.loadout.skills[slot] = kind
	return true
}

func (w *world) NewRun() {
	if !w.loadout.valid() {
		w.loadout = defaultLoadout()
	}
	w.arcadeMode = arcadeNone
	w.resetRun()
	w.grantStartingRunes()
	w.state = stateIntro
}

// StartRun begins a run from the loadout screen. A valid loadout requires
// exactly four distinct runes.
func (w *world) StartRun() bool {
	if w.state != stateSetup || !w.setupValid() {
		return false
	}
	w.NewRun()
	return true
}

func (w *world) ReturnToSetup() {
	w.arcadeMode = arcadeNone
	w.resetRun()
	w.state = stateSetup
}

func (w *world) ToTitle() {
	w.arcadeMode = arcadeNone
	w.resetRun()
	w.state = stateTitle
}

// prepareStage places the keeper at the start of a stage and clears transient
// action state. It keeps rune levels and, unless fullHeal is set, current health.
func (w *world) prepareStage(fullHeal bool) {
	p := &w.player
	p.pos = playerSpawn
	p.prev = playerSpawn
	p.facing = vec{0, -1}
	p.attackTimer = 0
	p.attackElapsed = 0
	p.attackTotal = 0
	p.attackStep = 0
	p.attackDir = vec{}
	p.attackFired = false
	p.comboTimer = 0
	p.comboIndex = 0
	p.dashTimer = 0
	p.dashTrailTimer = 0
	p.dashCooldown = 0
	p.dashInvuln = 0
	p.dashDir = vec{}
	p.dashSpent = false
	p.invuln = 0
	p.hurtFlash = 0
	p.energy = 0
	if w.encounter == encounterFestival {
		p.energy = festivalEnergy
	}
	if p.attackHitEnemies != nil {
		clear(p.attackHitEnemies)
	}
	if p.attackHitProjs != nil {
		clear(p.attackHitProjs)
	}
	p.maxHP = w.stats().maxHP
	if fullHeal {
		p.hp = p.maxHP
	}
	p.hp = min(p.hp, p.maxHP)
}

func (w *world) BeginBattle() {
	if w.state != stateIntro {
		return
	}
	w.clearBattlefield()
	w.prepareStage(false)
	w.paused = false
	w.attempts++
	w.stageTime = 0
	w.stageKills = 0
	w.stageEliteKills = 0
	w.stageQtes = 0
	w.stageHits = 0
	w.state = stateBattle
	w.startWave(0)
}

// RetryStage restarts the current stage after a defeat or from the pause menu.
// Runes are kept, current health is restored, and transient battle state resets.
func (w *world) RetryStage() {
	if w.state != stateDefeat && !(w.state == stateBattle && w.paused) {
		return
	}
	w.clearBattlefield()
	w.prepareStage(true)
	w.retries++
	w.attempts++
	w.paused = false
	w.stageTime = 0
	w.stageKills = 0
	w.stageEliteKills = 0
	w.stageQtes = 0
	w.stageHits = 0
	w.state = stateBattle
	if w.arcadeMode == arcadeTraining {
		w.startTrainingTarget()
		w.showBanner("训练靶 · "+enemySpecFor(w.trainingEnemy).name, 1.8)
		return
	}
	if w.arcadeMode == arcadeBossRush {
		w.startBossRushRound()
		w.showBanner("重新点灯 · "+fmtBossRushBanner(w.bossRushIndex, bossRushKinds[w.bossRushIndex]), 1.8)
		return
	}
	if w.arcadeMode == arcadeEndless {
		w.endlessWave = 1
		w.stage = len(stageDefs) - 1
		w.startEndlessWave()
		w.showBanner("重新点灯 · 无尽守夜", 1.8)
		return
	}
	w.startWave(0)
	w.showBanner("重新点灯 · "+waveLabel(stageDefs[w.stage].waves[0], 0), 1.8)
}

func (w *world) TogglePause() {
	if w.state != stateBattle {
		return
	}
	w.paused = !w.paused
	// Never carry a buffered dash/ult across a pause boundary.
	w.dashBuf = 0
	w.burstBuf = 0
}

func (w *world) startWave(index int) {
	st := &stageDefs[w.stage]
	if index < 0 || index >= len(st.waves) {
		return
	}
	wd := st.waves[index]
	w.wave = index
	w.waveBreak = 0
	w.spawnQueue = waveOrder(wd)
	w.scheduleWaveElites(index)
	w.spawnCooldown = 0
	w.spawnAngle = w.rng.Float64() * 2 * math.Pi
	w.bossStarted = false
	w.showBanner(waveLabel(wd, index), 1.6)
}

func (w *world) grantRune(kind upgradeKind) bool {
	if kind < 0 || kind >= upgradeCount || w.levels[kind] >= maxUpgradeLevel {
		return false
	}
	oldMax := w.player.maxHP
	w.levels[kind]++
	if kind == upHealth {
		newMax := w.stats().maxHP
		increase := newMax - oldMax
		w.player.maxHP = newMax
		w.player.hp = min(newMax, w.player.hp+increase)
	}
	return true
}

func (w *world) ChooseUpgrade(choice int) {
	if w.state != stateUpgrade || choice < 0 || choice >= len(w.choices) || !w.grantRune(w.choices[choice]) {
		return
	}
	w.events = append(w.events, evChoose)
	ctx := w.draftCtx
	w.draftCtx = draftContextNone
	if ctx == draftResumeBattle {
		// Mid-wave bonus draft: return to the SAME live battle without
		// advancing stage or clearing enemies/projectiles.
		w.choices = nil
		w.paused = false
		w.state = stateBattle
		return
	}
	if ctx == draftEndlessWave {
		w.choices = nil
		w.freeRerolls = 0
		w.paused = false
		w.state = stateBattle
		w.startEndlessWave()
		return
	}
	w.advanceStage()
}

// advanceStage enters the intro for the next stage after an upgrade choice.
func (w *world) advanceStage() {
	w.draftCtx = draftContextNone
	if w.stage+1 >= len(stageDefs) {
		return
	}
	w.choices = nil
	w.stage++
	w.route, w.nextRoute = w.nextRoute, routeNone
	w.clearBattlefield()
	w.prepareStage(false)
	w.paused = false
	w.state = stateIntro
}

func (w *world) stageHealFraction() float64 {
	return stageClearHealFrac + w.runMods.stageClearHealAdd
}

// finishStage ends the battle and captures a per-stage summary. Every stage,
// including the final one, stops on the stage-clear screen until confirmed.
func (w *world) finishStage() {
	if w.state != stateBattle {
		return
	}
	w.stageSummaries = append(w.stageSummaries, stageSummary{
		stage: w.stage,
		route: w.route,
		time:  w.stageTime,
		kills: w.stageKills,
		qtes:  w.stageQtes,
		hits:  w.stageHits,
	})
	w.cancelPlayerAttack(&w.player)
	heal := int(math.Ceil(float64(w.player.maxHP) * w.stageHealFraction()))
	w.player.hp = min(w.player.maxHP, w.player.hp+heal)
	w.paused = false
	w.state = stateStageClear
	if w.canPickRoute() {
		w.nextRoute = routeWarm
		w.offer = w.rollEncounter()
	}
	w.clearBattlefield()
	w.events = append(w.events, evStageClear)
}

// ContinueStageClear leaves the stage-pass panel. The final stage goes to the
// run summary; earlier stages open the rune draft (or skip it if all maxed).
func (w *world) ContinueStageClear() {
	if w.state != stateStageClear {
		return
	}
	if w.stage+1 >= len(stageDefs) {
		w.state = stateVictory
		w.paused = false
		w.events = append(w.events, evVictory)
		return
	}
	w.commitEncounter()
	// A hunt pays a token once, before the draft. It is separate from free
	// rerolls and the lifetime cap on glow-elite drops, including under 无援.
	if w.nextRoute == routeHunt {
		w.rerollTokens++
	} else {
		w.nextRoute = routeWarm
	}
	w.choices = w.pickUpgrades()
	if len(w.choices) == 0 {
		w.draftCtx = draftContextNone
		w.advanceStage()
		return
	}
	if w.runMods.noFreeReroll {
		w.freeRerolls = 0
	} else {
		w.freeRerolls = 1
	}
	w.draftCtx = draftAdvanceStage
	w.paused = false
	w.state = stateUpgrade
}

func (w *world) beginHitstop(steps int) {
	w.hitstop = max(w.hitstop, steps)
}

// gainEnergy adds lantern charge after the hero/rune multiplier and fires a
// ready cue when the meter first fills.
func (w *world) gainEnergy(n int) {
	if n <= 0 {
		return
	}
	n = max(1, int(math.Round(float64(n)*w.stats().energyMul)))
	p := &w.player
	before := p.energy
	p.energy = min(energyMax, before+n)
	if before < energyMax && p.energy >= energyMax {
		w.events = append(w.events, evReady)
	}
	// 星璃 tracks NET energy actually added (clamped meter overflow never counts)
	// and only queues star bolts into fixed mech.pendingShots (never w.projectiles).
	w.onHeroNetEnergyGained(p.energy - before)
}

// addKick applies a short directional camera nudge along a blow.
func (w *world) addKick(dir vec, amount float64) {
	if dir = dir.norm(); dir.len() < 1e-9 {
		dir = vec{1, 0}
	}
	w.kick = w.kick.add(dir.scale(amount))
	if l := w.kick.len(); l > 11 {
		w.kick = w.kick.scale(11 / l)
	}
	w.kickTime = 0.22
}

// Step advances one fixed 60 Hz step. It reports whether the battle is still
// live, which callers use to decide whether to interpolate movement.
func (w *world) Step(in stepInput) bool {
	if w.state != stateBattle || w.paused {
		return false
	}
	// Latch fresh edge presses into fixed-step buffers BEFORE hitstop returns.
	// During hitstop buffers keep ticking down, so a press inside a 1-5 step
	// freeze is still honoured on the first live step rather than lost when
	// the engine clears per-step pressed edges.
	if in.dashPressed {
		w.dashBuf = inputBufferSeconds
	}
	if in.burstPressed {
		w.burstBuf = inputBufferSeconds
	}
	w.eventPanSum = 0
	w.eventPanN = 0
	if w.hitstop > 0 {
		w.hitstop--
		w.dashBuf = max(0, w.dashBuf-stepTime)
		w.burstBuf = max(0, w.burstBuf-stepTime)
		return true
	}
	dt := stepTime
	w.runTime += dt
	w.stageTime += dt

	eff := in
	eff.dashPressed = w.dashBuf > 0
	eff.burstPressed = w.burstBuf > 0
	dashTimerBefore := w.player.dashTimer
	energyBefore := w.player.energy
	w.stepPlayer(eff, dt)

	// Consume buffers on action start; otherwise age them and emit a single
	// throttled denial pulse when an unconsumed buffer expires.
	if eff.dashPressed && dashTimerBefore <= 0 && w.player.dashTimer > 0 {
		w.dashBuf = 0
	}
	if eff.burstPressed && energyBefore >= energyMax && w.player.energy < energyMax {
		w.burstBuf = 0
	}
	if w.dashBuf > 0 {
		w.dashBuf = max(0, w.dashBuf-stepTime)
		if w.dashBuf == 0 {
			w.dashDenyFX = 0.32
		}
	}
	if w.burstBuf > 0 {
		w.burstBuf = max(0, w.burstBuf-stepTime)
		if w.burstBuf == 0 {
			w.burstDenyFX = 0.32
		}
	}
	if w.bossDefeated {
		if w.arcadeMode != arcadeNone {
			return w.finishArcadeRound()
		}
		w.finishStage()
		return false
	}

	w.stepSpawns(dt)
	w.stepEnemies(dt)
	if w.state != stateBattle {
		return false
	}
	if w.bossDefeated {
		if w.arcadeMode != arcadeNone {
			return w.finishArcadeRound()
		}
		w.finishStage()
		return false
	}
	w.stepTideRift(dt)
	w.stepHazards(dt)
	if w.state != stateBattle {
		return false
	}
	// Bailu moon-shield clear triggered by body contact or hazard (not bullets):
	// safe to compact w.projectiles here because no projectile loop is running.
	if w.mech.bailuClearPending {
		w.applyBailuClearCompact()
	}
	if w.noEnemiesLeft() {
		clear(w.projectiles)
		w.projectiles = w.projectiles[:0]
		w.mech.pendingShotN = 0
	}
	w.stepProjectiles(dt)
	if w.state != stateBattle {
		return false
	}
	// Mechanic timers/AoEs advance and deferred shots flush ONLY after
	// stepProjectiles has finished all loops and slice compaction. Pickups are
	// collected here too so any energy gain flushes same tick via stepMech/flush.
	w.stepPickups(dt)
	w.stepLampTide(dt)
	w.stepMech(dt)
	w.flushPendingShots()
	if w.bossDefeated {
		if w.arcadeMode != arcadeNone {
			return w.finishArcadeRound()
		}
		w.finishStage()
		return false
	}
	w.stepFX(dt)
	w.progress()
	return w.state == stateBattle
}

func (w *world) noEnemiesLeft() bool {
	if len(w.spawnQueue) > 0 || len(w.pending) > 0 {
		return false
	}
	for i := range w.enemies {
		if w.enemies[i].hp > 0 {
			return false
		}
	}
	return true
}

func (w *world) progress() {
	if w.waveBreak > 0 {
		w.waveBreak -= stepTime
		if w.waveBreak <= 0 {
			w.waveBreak = 0
			if w.wave+1 < w.waveCount() {
				w.startWave(w.wave + 1)
			}
		}
		return
	}
	if !w.noEnemiesLeft() {
		return
	}
	if w.arcadeMode == arcadeTraining {
		w.trainingRounds++
		w.clearBattlefield()
		w.prepareStage(true)
		w.startTrainingTarget()
		return
	}
	if w.arcadeMode == arcadeEndless {
		w.advanceEndlessWave()
		return
	}
	if w.wave+1 < w.waveCount() {
		w.onWaveBreak()
		w.waveBreak = 1.0
		clear(w.projectiles)
		w.projectiles = w.projectiles[:0]
		w.mech.pendingShotN = 0
		w.showBanner("妖气又起…", 1.0)
		return
	}
	w.finishStage()
}

func (w *world) cancelPlayerAttack(p *player) {
	p.attackTimer = 0
	p.attackElapsed = 0
	p.attackTotal = 0
	p.attackStep = 0
	p.attackFired = false
	p.comboTimer = 0
	p.comboIndex = 0
	if p.attackHitEnemies != nil {
		clear(p.attackHitEnemies)
	}
	if p.attackHitProjs != nil {
		clear(p.attackHitProjs)
	}
}

func (w *world) wardenGuarding(e *enemy) bool {
	return enemySpecFor(e.kind).hasGuard && e.stun <= 0 && e.guardBreak <= 0
}

// hitFeedback carries hit provenance and guard rules for rune/hero mechanics:
// crit drives popup style; primary/noProc gate on-hit procs and kill energy;
// bypassGuard pierces frontal warden guard (never actPhaseShift immunity);
// ultCast tags the originating ultimate cast serial for 续焰.
type hitFeedback struct {
	crit        bool
	primary     bool
	noProc      bool
	bypassGuard bool
	ultCast     int
	// Presentation-only fields below never alter damage, energy, procs, RNG draws
	// or hitstop steps. fxKind selects the weapon palette & impact geometry;
	// splashSub marks secondary splash victims (minimal sparks, no heavy burst).
	fxKind    hitFXKind
	splashSub bool
}

func (w *world) hitEnemy(e *enemy, dmg int, dir vec, knock, stun float64, interrupt, gainHitEnergy bool) {
	w.hitEnemyWithFeedback(e, dmg, dir, knock, stun, interrupt, gainHitEnergy, hitFeedback{})
}

func (w *world) hitEnemyWithFeedback(e *enemy, dmg int, dir vec, knock, stun float64, interrupt, gainHitEnergy bool, feedback hitFeedback) {
	if e == nil || e.hp <= 0 {
		return
	}
	isBoss := enemySpecFor(e.kind).isBoss
	if isBoss && e.action == actPhaseShift {
		// Phase-shift shield absorbs damage without granting energy or flash;
		// give bounded shield feedback so hits still feel acknowledged.
		if w.shieldFeedbackCD <= 0 {
			w.shieldFeedbackCD = 0.35
			w.addPopupStyled(vec{e.pos.x, e.pos.y - e.radius - 34}, "护灯免伤", popCyan, popupPlain)
			w.addSparks(e.pos, aimAt(w.player.pos, e.pos, dir), fxCyan, 4, 230, 0.8, 14)
			w.addShockwave(e.pos, e.radius*1.25, 0.22, fxCyan)
		}
		return
	}
	blocked := false
	if !feedback.bypassGuard && w.wardenGuarding(e) {
		// e.dir is the warden's guarded front. A frontal hit is cut to 35%.
		if w.player.pos.sub(e.pos).norm().dot(e.dir) > 0.35 {
			dmg = max(1, int(math.Ceil(float64(dmg)*0.35)))
			blocked = true
			w.addPopup(vec{e.pos.x, e.pos.y - e.radius - 44}, "格挡", popCyan)
		}
	}
	// 鸣铃祭司铃膜: 25% incoming damage reduction; 破影 bypassGuard pierces it.
	bellReduced := e.bellShieldT > 0 && !feedback.bypassGuard
	if bellReduced {
		dmg = max(1, int(math.Ceil(float64(dmg)*bellShieldDamageMul)))
	}
	e.hp -= dmg
	if !blocked {
		// Local white-flash / squash timers only (global hitstop untouched).
		// They live on world timers so hitstop naturally freezes the flash frame.
		fd := 0.10
		if feedback.crit {
			fd = 0.13
		}
		if fd >= e.flash {
			e.flash, e.flashMax = fd, fd
		}
		e.hitSquash = max(e.hitSquash, 0.09)
	}
	if gainHitEnergy {
		w.gainEnergy(energyPerEnemyHit)
	}
	if feedback.ultCast > 0 {
		// 续焰: each enemy refunds at most once per ultimate cast, bounded by
		// the per-cast nominal budget. gainEnergy never touches w.projectiles.
		if w.mech.ultRefundLeft >= ultRefundPerEnemy && w.levels[upUltSpark] > 0 && e.lastUltSparkCast != feedback.ultCast {
			e.lastUltSparkCast = feedback.ultCast
			w.mech.ultRefundLeft -= ultRefundPerEnemy
			w.gainEnergy(ultRefundPerEnemy)
		}
	}
	if feedback.primary && feedback.crit && !feedback.noProc {
		if w.loadout.hero == heroQingzhi {
			w.mech.qingzhiStacks = min(qingzhiMaxStacks, w.mech.qingzhiStacks+1)
			w.mech.qingzhiTimer = qingzhiStackTimer
		}
		if lv := levelIndex4(w.levels[upStarSplash]); lv > 0 {
			// Queued into fixed mech.pendingShots with noProc=true: never chains.
			w.queueStarSplash(e.pos, lv)
		}
	}
	col := popGold
	if isBoss {
		col = popCream
	} else if blocked {
		col = popCyan
	}
	style := popupPlain
	if e.hp <= 0 {
		style = popupKill
	} else if feedback.crit {
		style = popupCrit
	}
	w.addPopupStyled(vec{e.pos.x, e.pos.y - e.radius - 26}, popupPosText(dmg), col, style)
	w.emitBodyHitFX(e, dir, feedback, isBoss, blocked, bellReduced)
	if feedback.crit && !blocked {
		w.events = append(w.events, evCrit)
	} else {
		w.events = append(w.events, evHit)
	}

	if e.hp <= 0 {
		w.killEnemyWithOptions(e, feedback.noProc)
		return
	}

	if isBoss {
		if e.phase == 1 && e.hp*2 <= e.maxHP {
			w.enterBossPhaseTwo(e)
		}
		return
	}

	if stun > 0 {
		e.stun = max(e.stun, stun)
	}
	spec := enemySpecFor(e.kind)
	if spec.hasGuard && (stun > 0 || interrupt) {
		e.guardBreak = max(e.guardBreak, 1.0+e.stun)
	}
	if interrupt {
		w.applyEnemyInterrupt(e)
	}
	if knock > 0 && (interrupt || spec.lightKnock) {
		e.knockDir = aimAt(w.player.pos, e.pos, dir)
		e.knockLeft = knock
		e.knockTime = max(0.10, stun)
	}
}

func (w *world) killEnemy(e *enemy) {
	w.killEnemyWithOptions(e, false)
}

func (w *world) killEnemyWithOptions(e *enemy, noProc bool) {
	wasSlowed := e.slowT > 0
	deathPos := e.pos
	victimID := e.id
	eliteMod := e.elite
	// Run puppet martyrdom-fuse handling BEFORE spawnPaperlets below can append
	// to w.enemies and reallocate the backing array behind pointer e.
	w.onPuppetKilled(e)
	e.hp = 0
	w.kills++
	w.stageKills++
	if !noProc {
		// Mechanic proc kills (noProc=true) never refund kill energy or trigger
		// 回春 healing, preventing self-sustaining chain reactions.
		w.healInBattle(w.stats().killHeal)
		w.gainEnergy(energyPerKill)
	}
	w.events = append(w.events, evKill)
	spec := enemySpecFor(e.kind)
	col := spec.killFX
	w.addParticles(e.pos, col, 14, 260, 5)
	if spec.isBoss {
		w.bossDefeated = true
		w.addParticles(e.pos, fxCyan, 26, 380, 6)
		w.addParticles(e.pos, fxViolet, 20, 320, 6)
		w.addImpactStyled(e.pos, vec{1, 0.2}, 34, 0.26, true, fxGold, impactHeavy, 3)
		w.addImpactStyled(e.pos, vec{-0.2, 1}, 32, 0.26, true, fxCream, impactHeavy, 3)
		w.addBurstFXStyle(e.pos, 290, 0.85, fxGold, burstSword)
		w.addSparks(e.pos, vec{1, 0}, fxCream, 24, 720, math.Pi, 34)
		w.addEmbers(e.pos, fxCream, 18, 150, 4)
		w.addPlayerWave(e.pos, 300, 0.7, fxGold, true, 3)
		w.addPlayerWave(e.pos, 420, 0.9, fxCream, true, 3)
		w.shake = max(w.shake, 22)
		w.beginHitstop(5)
		w.events = append(w.events, evBossPhase)
	} else {
		dir := aimAt(w.player.pos, e.pos, vec{1, 0})
		w.addPlayerWave(e.pos, 64, 0.26, col, true, 2)
		w.addImpact(e.pos, dir, false, fxWhite)
		w.addSparks(e.pos, dir, col, 7, 450, math.Pi, 21)
		w.addEmbers(e.pos, col, 4, 90, 2.9)
		if eliteMod != eliteNone {
			w.addPlayerWave(e.pos, 92, 0.32, fxGold, true, 2)
		}
		if e.kind == kindPaper || e.kind == kindPaperlet {
			w.addShards(e.pos, dir, fxCream, 8, 210, math.Pi, 1)
		}
		w.beginHitstop(2)
		w.shake = max(w.shake, 4)
		if spec.splits {
			w.spawnPaperlets(e.pos)
		}
	}
	// Elite drops (all elites drop lamp dew; 辉灯 also drops reroll tokens up to
	// a per-run cap of 2). Uses local value snapshots only.
	if eliteMod != eliteNone && !spec.isBoss {
		w.stageEliteKills++
		w.spawnLampDew(deathPos)
		if eliteMod == eliteGlow && w.rerollDropsEarned < maxRerollDropsPerRun {
			w.rerollTokens++
			w.rerollDropsEarned++
			w.addPopup(vec{deathPos.x, deathPos.y - 44}, "重骰符+1", popCyan)
		}
	}
	// 余凝 spreads slow on death of slowed non-noProc targets. Uses local
	// deathPos/victimID copies so slice appends cannot invalidate pointers.
	if !noProc && wasSlowed && w.levels[upTimeEcho] > 0 {
		w.spreadTimeEcho(deathPos, victimID)
	}
}

// Aggregate actual healing from all live sources into a single "+N" popup.
func (w *world) healInBattle(amount int) {
	actual := min(w.player.maxHP-w.player.hp, amount)
	if actual <= 0 || w.player.hp <= 0 {
		return
	}
	w.player.hp += actual
	w.healPopupAcc += actual
	if w.healPopupT <= 0 {
		w.healPopupT = 0.5
	}
}

func (w *world) hurtPlayerFrom(dmg int, src vec, source damageSource) bool {
	p := &w.player
	if w.state != stateBattle || p.hp <= 0 {
		return false
	}
	if p.invuln > 0 || p.dashInvuln > 0 || p.dashTimer > 0 {
		return false
	}
	s := w.stats()
	mul := s.damageTakenMul
	if w.stageHits == 0 && s.resonances&tagSurvival != 0 {
		mul *= 1 - resGuardReduction
		w.addPopup(vec{p.pos.x, p.pos.y - 80}, "生存共鸣", popGold)
	}
	dmg = max(1, int(math.Round(float64(dmg)*mul)))
	before := p.hp
	p.hp = max(0, p.hp-dmg)
	w.stageHits++
	w.runHits++
	if p.hp <= 0 && w.loadout.hero == heroBailu && !w.mech.bailuUsed {
		// 白露月护: once per stage attempt survive lethal damage at 1 HP with
		// 1.2s invulnerability and clear nearby enemy bullets (no energy refund).
		// Only set bailuClearPending here; never shrink w.projectiles inside
		// hurtPlayerFrom because callers (stepProjectiles) hold indices into it.
		w.mech.bailuUsed = true
		w.mech.bailuClearPending = true
		p.hp = 1
		p.invuln = bailuShieldInvuln
		p.hurtFlash = 0.25
		w.shake = max(w.shake, 12)
		w.addPopup(vec{p.pos.x, p.pos.y - 60}, "月护", popGold)
		w.addParticles(p.pos, fxGold, 16, 240, 4)
		w.addShockwave(p.pos, bailuClearRadius, 0.45, fxCream)
		w.events = append(w.events, evQte)
		w.beginHitstop(3)
		return true
	}
	p.invuln = hurtInvuln
	p.hurtFlash = 0.25
	w.shake = max(w.shake, 9)
	away := aimAt(src, p.pos, vec{0, 1})
	w.addPopup(vec{p.pos.x, p.pos.y - 52}, popupNegText(dmg), popRed)
	w.addParticles(p.pos, fxRed, 8, 200, 4)
	w.addSparks(p.pos, away, fxRed, 8, 430, 1.1, 19)
	w.addImpact(p.pos, away, false, fxRed)
	w.addShockwave(p.pos, 58, 0.22, fxRed)
	w.addKick(away, 5.0)
	w.events = append(w.events, evHurt)
	if p.hp <= 0 {
		w.fatal = fatalHit{source: source, damage: dmg, hpBefore: before, wave: w.wave}
		w.state = stateDefeat
		w.paused = false
		p.attackTimer = 0
		p.dashTimer = 0
		w.events = append(w.events, evDefeat)
		w.shake = max(w.shake, 16)
		w.hitstop = 0
	} else {
		w.beginHitstop(2)
	}
	return true
}

func (w *world) nearestEnemy(from vec, maxDist float64) (vec, bool) {
	best := maxDist
	var at vec
	found := false
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}
		if d := e.pos.sub(from).len(); d <= best {
			best = d
			at = e.pos
			found = true
		}
	}
	return at, found
}
