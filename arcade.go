package main

import "math"

// practiceEnemyKinds is the curated training roster. Paperlets are omitted
// because they are a death split rather than a standalone lesson target.
var practiceEnemyKinds = [...]enemyKind{
	kindMist, kindMoth, kindStone, kindCrow,
	kindImp, kindWarden, kindBoss, kindXuanming,
}

var bossRushKinds = [...]enemyKind{kindBoss, kindXuanming}

func validPracticeEnemy(kind enemyKind) bool {
	if !validEnemyKind(kind) || kind == kindPaperlet {
		return false
	}
	for _, candidate := range practiceEnemyKinds {
		if candidate == kind {
			return true
		}
	}
	return false
}

// BeginTraining starts a session-only target practice fight with the current
// loadout. Training does not increment profile run counters or grant rewards.
func (w *world) BeginTraining(kind enemyKind) bool {
	if w.state != stateTitle && w.state != stateSetup || !validPracticeEnemy(kind) {
		return false
	}
	if !w.loadout.valid() {
		w.loadout = defaultLoadout()
	}
	w.runMode = runModeNormal
	w.arcadeMode = arcadeTraining
	w.trainingEnemy = kind
	w.resetRun()
	w.arcadeMode = arcadeTraining
	w.trainingEnemy = kind
	w.stage = 0
	w.route = routeNone
	w.nextRoute = routeNone
	w.grantStartingRunes()
	w.prepareStage(true)
	w.attempts = 1
	w.state = stateBattle
	w.startTrainingTarget()
	return true
}

// BeginBossRush starts a two-boss session using the existing boss simulations
// and arena backgrounds. The first round is 吞光魇, followed by 玄冥灯主.
func (w *world) BeginBossRush() bool {
	if w.state != stateTitle && w.state != stateSetup {
		return false
	}
	if !w.loadout.valid() {
		w.loadout = defaultLoadout()
	}
	w.runMode = runModeNormal
	w.arcadeMode = arcadeBossRush
	w.resetRun()
	w.arcadeMode = arcadeBossRush
	w.bossRushIndex = 0
	w.grantStartingRunes()
	w.stage = 2
	w.prepareStage(true)
	w.attempts = 1
	w.state = stateBattle
	w.startBossRushRound()
	return true
}

func (w *world) startTrainingTarget() {
	w.resetArcadeRoundCounters()
	w.wave = 0
	w.waveBreak = 0
	w.spawnQueue = []enemyKind{w.trainingEnemy}
	w.pending = w.pending[:0]
	w.spawnCooldown = 0
	w.spawnAngle = w.rng.Float64() * 2 * math.Pi
	w.bossDefeated = false
	w.bossStarted = false
	w.showBanner("训练靶 · "+enemySpecFor(w.trainingEnemy).name, 1.5)
}

func (w *world) startBossRushRound() {
	if w.bossRushIndex < 0 || w.bossRushIndex >= len(bossRushKinds) {
		return
	}
	w.stage = 2 + w.bossRushIndex
	w.resetArcadeRoundCounters()
	w.wave = 0
	w.waveBreak = 0
	w.spawnQueue = []enemyKind{bossRushKinds[w.bossRushIndex]}
	w.pending = w.pending[:0]
	w.spawnCooldown = 0
	w.spawnAngle = w.rng.Float64() * 2 * math.Pi
	w.bossDefeated = false
	w.bossStarted = false
	w.showBanner(fmtBossRushBanner(w.bossRushIndex, bossRushKinds[w.bossRushIndex]), 1.8)
}

func (w *world) resetArcadeRoundCounters() {
	w.stageTime = 0
	w.stageKills = 0
	w.stageEliteKills = 0
	w.stageQtes = 0
	w.stageHits = 0
	w.bossDefeated = false
	w.bossStarted = false
}

func fmtBossRushBanner(index int, kind enemyKind) string {
	return "Boss 连战 · " + ordinal(index+1) + " / " + ordinal(len(bossRushKinds)) + " · " + enemySpecFor(kind).name
}

// finishArcadeRound handles both a training target falling and a boss-rush
// round ending. It returns the same live/dead signal as world.Step.
func (w *world) finishArcadeRound() bool {
	switch w.arcadeMode {
	case arcadeTraining:
		w.trainingRounds++
		w.clearBattlefield()
		w.prepareStage(true)
		w.startTrainingTarget()
		return true
	case arcadeBossRush:
		if w.bossRushIndex+1 < len(bossRushKinds) {
			w.bossRushIndex++
			w.clearBattlefield()
			w.startBossRushRound()
			w.prepareStage(true)
			return true
		}
		w.state = stateVictory
		w.paused = false
		w.events = append(w.events, evVictory)
		return false
	default:
		return false
	}
}
