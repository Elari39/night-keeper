package main

import "math"

// boss_xuanming.go implements 玄冥灯主 (bossVariant = bossVariantXuanming), the
// stage 4 final boss. It runs its own state machine so 吞光魇's stepBoss stays
// bit-identical, and follows the project's strict telegraph rules:
//   - every attack starts from idle chase/rest at most one action per frame;
//   - fan and charge lock their direction when windup begins;
//   - spiral wave 1 has a 0.62s ray telegraph at locked ringOffset; wave 2 is
//     offset by half spacing (18°) and its rays are drawn for a full 0.45s
//     countdown BEFORE any wave-2 bullet is spawned (never instant);
//   - phase-shift shield cancels pending wave 2 and never fires during immunity;
//   - QTE prediction (qte.go) models both wave 1 and pending wave 2 with the
//     exact same speed/origin/radius as fireXuanmingRingWave.

const (
	xuanmingChargeWindup = 0.95
	xuanmingFanWindup    = 0.56
	xuanmingSpiralWindup = 0.62
	xuanmingSpiralGap    = 0.45
	xuanmingSpiralCount  = 10
	xuanmingRingSpeed    = 155.0
	xuanmingSpiralCD     = 7.6
	xuanmingSummonCD     = 12.5
)

// fireXuanmingRingWave emits the 10-way ring volley at exact angles/speed/origin
// mirrored by qteThreatTime's actSpiralWindup / spiralSecondTimer predictions.
func (w *world) fireXuanmingRingWave(e *enemy, offset float64) {
	for i := 0; i < xuanmingSpiralCount; i++ {
		ang := offset + float64(i)*2*math.Pi/float64(xuanmingSpiralCount)
		v := vec{math.Cos(ang), math.Sin(ang)}
		w.addProjectileFrom(e.source(attackSpiral), e.pos.add(v.scale(e.radius*0.5)), v.scale(xuanmingRingSpeed), 11, e.shotDamage, 6.0)
	}
	w.addShockwave(e.pos, 150, 0.36, fxViolet)
}

func (w *world) stepBossXuanming(e *enemy, dt float64) {
	if e.action == actPhaseShift {
		e.actionTimer -= dt
		e.spiralSecondTimer = 0
		if e.actionTimer <= 0 {
			e.action = actChase
			e.actionTimer = 0
		}
		return
	}

	// Pending wave-2 timer: runs in background while telegraph rays are drawn
	// by render.go whenever spiralSecondTimer > 0. Never fires when dead (e.hp<=0
	// skips stepEnemy) and never advances in actPhaseShift above.
	if e.spiralSecondTimer > 0 {
		e.spiralSecondTimer -= dt
		if e.spiralSecondTimer <= 0 {
			e.spiralSecondTimer = 0
			w.fireXuanmingRingWave(e, e.spiralSecondAngle)
		}
	}

	e.fanCD = max(0, e.fanCD-dt)
	e.chargeCD = max(0, e.chargeCD-dt)
	e.summonCD = max(0, e.summonCD-dt)
	if e.phase >= 2 {
		e.ringCD = max(0, e.ringCD-dt)
	}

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
			// Brief unlinked landing ember rune with visible ground warning.
			w.spawnHazardFrom(e.source(attackEmbers), e.pos, 80, 0.55, 14, 0)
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
	case actSpiralWindup:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			w.fireXuanmingRingWave(e, e.ringOffset)
			e.spiralSecondAngle = e.ringOffset + math.Pi/float64(xuanmingSpiralCount) // half of 36° spacing = 18°
			e.spiralSecondTimer = xuanmingSpiralGap
			e.ringCD = xuanmingSpiralCD
			e.action = actChase
			e.actionTimer = 0
		}
		return
	case actChase:
	default:
		e.action = actChase
		e.actionTimer = 0
	}

	// Idle chase: start at most one readable telegraphed action per frame.
	if e.chargeCD <= 0 {
		e.action = actTelegraph
		e.actionTimer = w.bossWindupDuration(xuanmingChargeWindup, 0.70)
		e.windupDur = e.actionTimer
		e.dir = aimAt(e.pos, w.player.pos, vec{-1, 0})
		e.chargeCD = chargeInterval(e.phase)
		e.chargeHit = false
		w.emitPositionalEvent(evWarnCharge, e.pos)
		return
	}
	if e.phase >= 2 && e.ringCD <= 0 {
		e.action = actSpiralWindup
		e.actionTimer = w.bossWindupDuration(xuanmingSpiralWindup, 0.45)
		e.windupDur = e.actionTimer
		e.ringOffset = w.rng.Float64() * 2 * math.Pi
		w.emitPositionalEvent(evWarnCharge, e.pos)
		return
	}
	if e.fanCD <= 0 {
		e.action = actFanWindup
		e.actionTimer = w.bossWindupDuration(xuanmingFanWindup, 0.40)
		e.windupDur = e.actionTimer
		e.dir = aimAt(e.pos, w.player.pos, vec{-1, 0})
		w.emitPositionalEvent(evWarnCharge, e.pos)
		return
	}
	if e.summonCD <= 0 {
		if adds := w.bossAddCount(); adds < bossAddCap {
			need := min(2, bossAddCap-adds)
			pool := [...]enemyKind{kindMist, kindImp, kindCrow}
			for i := 0; i < need; i++ {
				angle := w.rng.Float64() * 2 * math.Pi
				pos := w.clampArenaP(e.pos.add(vec{math.Cos(angle) * 120, math.Sin(angle) * 120}))
				kind := pool[w.rng.IntN(len(pool))]
				w.pending = append(w.pending, pendingSpawn{kind: kind, pos: pos, timer: 0.75})
			}
			w.addShockwave(e.pos, 140, 0.45, fxViolet)
			w.emitPositionalEvent(evWarnCharge, e.pos)
		}
		e.summonCD = xuanmingSummonCD
		return
	}
	e.pos = w.clampArenaP(e.pos.add(aimAt(e.pos, w.player.pos, vec{1, 0}).scale(e.speed * e.moveScale() * dt)))
}
