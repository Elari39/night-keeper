package main

import "math"

// boss_tide_warden.go implements the fifth-stage 潮门遗将. Its distinctive
// attack is a three-circle tidal burst. The circles are created at windup start
// with a shared fuse, which keeps the warning, QTE prediction and replay state
// on the existing hazard path.

const (
	tideWardenChargeWindup = 0.88
	tideWardenFanWindup    = 0.52
	tideWardenBurstWindup  = 0.72
	tideWardenBurstFuse    = 0.84
	tideWardenBurstCD      = 6.6
	tideWardenSummonCD     = 10.5
)

func tideWardenBurstPositions(center vec) [3]vec {
	return [3]vec{
		center.add(vec{-84, 0}),
		center,
		center.add(vec{84, 0}),
	}
}

func (w *world) fireTideWardenPulse(e *enemy) {
	const count = 8
	for i := range count {
		angle := float64(i)*2*math.Pi/count + 0.22
		v := vec{math.Cos(angle), math.Sin(angle)}
		w.addProjectileFrom(e.source(attackRing), e.pos.add(v.scale(e.radius*0.5)), v.scale(165), 11, e.shotDamage+2, 6.0)
	}
	w.addShockwave(e.pos, 160, 0.42, fxCyan)
}

func (w *world) startTideWardenBurst(e *enemy) {
	e.action = actTideWindup
	e.actionTimer = w.bossWindupDuration(tideWardenBurstWindup, 0.48)
	e.windupDur = e.actionTimer
	e.targetPos = w.clampArenaP(w.player.pos)
	fuse := max(0.05, e.actionTimer+tideWardenBurstFuse-tideWardenBurstWindup)
	for _, pos := range tideWardenBurstPositions(e.targetPos) {
		w.spawnHazardFrom(e.source(attackLightning), w.clampArenaP(pos), riftPulseRadius,
			fuse, e.shotDamage+4, 0)
	}
	w.emitPositionalEvent(evWarnCharge, e.targetPos)
}

func (w *world) stepBossTideWarden(e *enemy, dt float64) {
	if e.action == actPhaseShift {
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actChase
			e.actionTimer = 0
		}
		return
	}

	e.fanCD = max(0, e.fanCD-dt)
	e.chargeCD = max(0, e.chargeCD-dt)
	e.tideCD = max(0, e.tideCD-dt)
	e.summonCD = max(0, e.summonCD-dt)

	switch e.action {
	case actTelegraph:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actCharge
			e.actionTimer = e.chargeTime
			e.chargeHit = false
		}
		return
	case actCharge:
		hitEdge := w.moveEnemyBy(e, e.dir, e.chargeSpeed*dt)
		e.actionTimer -= dt
		if e.actionTimer <= 0 || hitEdge {
			e.action = actRest
			e.actionTimer = 1.0
			e.chargeHit = false
			e.dir = vec{}
			w.spawnHazardFrom(e.source(attackEmbers), e.pos, 86, 0.58, e.shotDamage, 0)
		}
		return
	case actRest:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actChase
			e.actionTimer = 0
		}
		return
	case actFanWindup:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			w.fireBossFan(e)
			e.fanCD = fanInterval(e.phase)
			e.action = actChase
			e.actionTimer = 0
		}
		return
	case actTideWindup:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			w.fireTideWardenPulse(e)
			e.tideCD = tideWardenBurstCD
			e.action = actChase
			e.actionTimer = 0
		}
		return
	case actChase:
	default:
		e.action = actChase
		e.actionTimer = 0
	}

	if e.chargeCD <= 0 {
		e.action = actTelegraph
		e.actionTimer = w.bossWindupDuration(tideWardenChargeWindup, 0.68)
		e.windupDur = e.actionTimer
		e.dir = aimAt(e.pos, w.player.pos, vec{-1, 0})
		e.chargeCD = chargeInterval(e.phase)
		e.chargeHit = false
		w.emitPositionalEvent(evWarnCharge, e.pos)
		return
	}
	if e.phase >= 2 && e.tideCD <= 0 {
		w.startTideWardenBurst(e)
		return
	}
	if e.fanCD <= 0 {
		e.action = actFanWindup
		e.actionTimer = w.bossWindupDuration(tideWardenFanWindup, 0.40)
		e.windupDur = e.actionTimer
		e.dir = aimAt(e.pos, w.player.pos, vec{-1, 0})
		e.fanCD = fanInterval(e.phase)
		w.emitPositionalEvent(evWarnCharge, e.pos)
		return
	}
	if e.phase >= 2 && e.summonCD <= 0 {
		if adds := w.bossAddCount(); adds < bossAddCap {
			need := min(2, bossAddCap-adds)
			pool := [...]enemyKind{kindCrow, kindImp, kindCandlePuppet}
			for i := range need {
				angle := w.rng.Float64() * 2 * math.Pi
				pos := w.clampArenaP(e.pos.add(vec{math.Cos(angle) * 130, math.Sin(angle) * 130}))
				w.pending = append(w.pending, pendingSpawn{kind: pool[(i+e.id)%len(pool)], pos: pos, timer: 0.72})
			}
			w.addShockwave(e.pos, 150, 0.45, fxCyan)
		}
		e.summonCD = tideWardenSummonCD
		return
	}
	e.pos = w.clampArenaP(e.pos.add(aimAt(e.pos, w.player.pos, vec{1, 0}).scale(e.speed * e.moveScale() * dt)))
}
