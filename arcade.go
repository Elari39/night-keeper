package main

import (
	"fmt"
	"math"
)

const endlessHealFraction = 0.08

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

// BeginEndless starts the session-only endless night activity on the fourth
// arena. It reuses the normal combat simulation while keeping all results out
// of the persistent run ledger.
func (w *world) BeginEndless() bool {
	if w.state != stateTitle && w.state != stateSetup {
		return false
	}
	if !w.loadout.valid() {
		w.loadout = defaultLoadout()
	}
	w.runMode = runModeNormal
	w.arcadeMode = arcadeEndless
	w.resetRun()
	w.arcadeMode = arcadeEndless
	w.stage = len(stageDefs) - 1
	w.endlessWave = 1
	w.grantStartingRunes()
	w.prepareStage(true)
	w.attempts = 1
	w.state = stateBattle
	w.startEndlessWave()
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

func endlessBossWave(wave int) bool { return wave > 0 && wave%5 == 0 }

func endlessBossKind(wave int) enemyKind {
	if (wave/5)%2 == 1 {
		return kindBoss
	}
	return kindXuanming
}

func (w *world) startEndlessWave() {
	if w.arcadeMode != arcadeEndless {
		return
	}
	if w.endlessWave <= 0 {
		w.endlessWave = 1
	}
	w.stage = len(stageDefs) - 1
	w.resetArcadeRoundCounters()
	w.wave = w.endlessWave - 1
	w.waveBreak = 0
	w.spawnQueue = w.endlessWaveOrder(w.endlessWave)
	w.pending = w.pending[:0]
	w.spawnCooldown = 0
	w.spawnAngle = w.rng.Float64() * 2 * math.Pi
	w.scheduleEndlessElites()
	w.showBanner(fmtEndlessBanner(w.endlessWave), 1.8)
}

func fmtEndlessBanner(wave int) string {
	if endlessBossWave(wave) {
		return fmt.Sprintf("无尽守夜 · 第 %d 波 · %s", wave, enemySpecFor(endlessBossKind(wave)).name)
	}
	return fmt.Sprintf("无尽守夜 · 第 %d 波", wave)
}

func (w *world) endlessEnemyPool(wave int) []enemyKind {
	pool := []enemyKind{kindMist, kindMoth}
	if wave >= 2 {
		pool = append(pool, kindStone, kindCrow)
	}
	if wave >= 3 {
		pool = append(pool, kindImp)
	}
	if wave >= 4 {
		pool = append(pool, kindWarden, kindPaper)
	}
	if wave >= 7 {
		pool = append(pool, kindBellPriest, kindCandlePuppet)
	}
	return pool
}

func (w *world) endlessWaveOrder(wave int) []enemyKind {
	if endlessBossWave(wave) {
		return []enemyKind{endlessBossKind(wave)}
	}
	pool := w.endlessEnemyPool(wave)
	count := min(18, 4+wave*2)
	out := make([]enemyKind, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, pool[(i+w.rng.IntN(len(pool)))%len(pool)])
	}
	return out
}

func (w *world) endlessEliteCount(wave int) int {
	if endlessBossWave(wave) {
		return 0
	}
	return min(3, (wave-1)/3)
}

func (w *world) scheduleEndlessElites() {
	count := w.endlessEliteCount(w.endlessWave)
	if count <= 0 {
		return
	}
	pool := w.endlessEnemyPool(w.endlessWave)
	angle := w.spawnAngle + 1.7
	mods := [...]uint8{eliteSwift, eliteFury, eliteGlow}
	for i := 0; i < count; i++ {
		w.pending = append(w.pending, pendingSpawn{
			kind: pool[(i+w.endlessWave)%len(pool)],
			pos:  w.arenaSpawnP(angle, 46), timer: 0.9, elite: mods[i%len(mods)],
		})
		angle += 1.37
	}
}

func (w *world) advanceEndlessWave() {
	if w.arcadeMode != arcadeEndless {
		return
	}
	completed := w.endlessWave
	w.endlessWave++
	w.clearBattlefield()
	w.prepareStage(false)
	w.resetArcadeRoundCounters()
	w.healInBattle(int(math.Ceil(float64(w.player.maxHP) * endlessHealFraction)))
	if completed > 0 && completed%3 == 0 {
		w.choices = w.pickUpgrades()
		if len(w.choices) > 0 {
			w.freeRerolls = 1
			w.draftCtx = draftEndlessWave
			w.paused = false
			w.state = stateUpgrade
			w.showBanner(fmt.Sprintf("第 %d 波守住了 · 请选择灯印强化", completed), 1.8)
			return
		}
	}
	w.choices = nil
	w.freeRerolls = 0
	w.draftCtx = draftContextNone
	w.state = stateBattle
	w.startEndlessWave()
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
	case arcadeEndless:
		w.advanceEndlessWave()
		return w.state == stateBattle || w.state == stateUpgrade
	default:
		return false
	}
}
