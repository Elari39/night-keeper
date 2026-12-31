package main

import "math"

type enemyKind int

const (
	kindMist enemyKind = iota
	kindMoth
	kindStone
	kindBoss
	kindCrow
	kindImp
	kindWarden
	kindPaper
	kindPaperlet
	// Batch 3B-1 kinds appended before enemyKindCount (0..8 never shift).
	kindBellPriest
	kindCandlePuppet
	// Batch 3B-2 boss appended before enemyKindCount (0..10 never shift).
	kindXuanming
	// Batch 8 boss appended after existing kinds so save/replay enemy IDs stay stable.
	kindTideWarden
	enemyKindCount // keep last; appended kinds go above this marker
)

type enemyAction int

const (
	actChase enemyAction = iota
	actWindup
	actTelegraph
	actCharge
	actRest
	actPhaseShift
	actBash
	// Appended after existing actions so prior numeric values never shift.
	actFanWindup
	actRingWindup
	actBellChant
	actIgnite
	actSpiralWindup
	actTideWindup
)

const (
	bossMaxHP     = 520
	bossBodyDPS   = 14
	bossChargeDmg = 26
	bossAddCap    = 4
)

// Telegraph/windup durations and recovery intervals live in ONE place so AI,
// telegraph rendering and QTE prediction can never drift apart.
const (
	stoneWindup      = 0.75
	crowWindup       = 0.50
	wardenWindup     = 0.55
	impWindup        = 0.35
	bossChargeWindup = 0.85
	bossFanWindup    = 0.48
	bossRingWindup   = 0.55

	crowAttackCooldown   = 1.0
	wardenAttackCooldown = 1.1
)

type enemy struct {
	id   int
	kind enemyKind

	pos, prev vec
	hp, maxHP int

	radius       float64
	speed        float64
	chargeSpeed  float64
	damage       int
	shotDamage   int
	chargeDamage int

	action      enemyAction
	actionTimer float64
	windupDur   float64 // duration this windup started with (>0 lets render arcs match scaled boss windups)
	// cooldown is the action/skill cooldown (and mist/paper bump pause).
	// touchCD is separate for lamp imps so casting never suppresses body
	// contact and body contact never rewrites spell cooldown.
	cooldown    float64
	touchCD     float64
	stun        float64
	flash       float64
	flashMax    float64 // duration of the current flash for alpha decay curve
	hitSquash   float64 // local squash-and-recover timer (pure visual, no RNG)
	chargeTime  float64
	guardBreak  float64
	bellShieldT float64 // remaining bell-membrane damage reduction seconds (25%)
	elite       uint8   // eliteNone / eliteSwift / eliteFury / eliteGlow

	slowT        float64
	slowDur      float64
	slowStrength float64

	phase            int
	lastUltSparkCast int // last ultCastSeq that refunded energy via 续焰 on this enemy
	dir              vec
	targetPos        vec // locked hazard/landing position captured at windup start
	chargeHit        bool
	ringOffset       float64 // angle offset fixed when actRingWindup starts
	fanCD            float64
	chargeCD         float64
	ringCD           float64
	summonCD         float64
	tideCD           float64

	spiralSecondTimer float64 // countdown for pending offset second spiral wave (>0 draws ray telegraph)
	spiralSecondAngle float64 // locked angle for that pending second wave
	knockDir          vec
	knockLeft         float64
	knockTime         float64
}

type pendingSpawn struct {
	kind  enemyKind
	pos   vec
	timer float64
	elite uint8
}

// windupTotal returns the duration this windup actually started with (scaled
// on Ascension A5, otherwise defaultDur). Keeps render progress arcs exact.
func (e *enemy) windupTotal(defaultDur float64) float64 {
	if e.windupDur > 0 {
		return e.windupDur
	}
	return defaultDur
}

// moveScale is the enemy's current speed multiplier from the perfect-dodge
// slow field. It affects locomotion only, never windups or charge excursions.
func (e *enemy) moveScale() float64 {
	if e.slowT <= 0 || e.slowDur <= 0 {
		return 1
	}
	frac := max(0, min(1, e.slowT/e.slowDur))
	return max(0.1, 1-e.slowStrength*frac)
}

func (e *enemy) cancelAttack() {
	e.dir = vec{}
	e.chargeHit = false
}

// stageScaling returns whole-number percentages so half values (for example
// 110 * 115% = 126.5) round consistently instead of drifting on binary floats.
var stageScalingTable = [...][2]int{
	{100, 100}, // stage index 0
	{115, 110}, // stage index 1
	{130, 120}, // stage index 2
	{145, 130}, // stage index 3 (永夜灯冢)
	{165, 145}, // stage index 4 (潮门天阙)
}

func stageScaling(stage int) (hpPercent, dmgPercent int) {
	if stage < 0 {
		stage = 0
	}
	if stage < len(stageScalingTable) {
		return stageScalingTable[stage][0], stageScalingTable[stage][1]
	}
	// Beyond the table continue gently upward (never drop back to 100% like
	// the old default case did for a hypothetical stage index 3).
	extra := stage - (len(stageScalingTable) - 1)
	last := stageScalingTable[len(stageScalingTable)-1]
	return last[0] + 15*extra, last[1] + 10*extra
}

func endlessEnemyScale(wave int) (hpMul, dmgMul float64) {
	if wave <= 1 {
		return 1, 1
	}
	step := float64(wave - 1)
	return 1 + 0.05*step, 1 + 0.025*step
}

func (w *world) addEnemy(kind enemyKind, pos vec) int {
	if !validEnemyKind(kind) {
		kind = kindMist
	}
	spec := enemySpecFor(kind)
	if validEnemyKind(kind) {
		w.seenEnemyMask |= 1 << uint(kind)
	}
	hpPercent, dmgPercent := stageScaling(w.stage)
	pos = w.clampArenaP(pos)
	id := w.nextEnemyID
	w.nextEnemyID++
	e := enemy{id: id, kind: kind, pos: pos, prev: pos, phase: 1}
	scaleHP := func(base int) int { return max(1, (base*hpPercent+50)/100) }
	scaleDmg := func(base int) int { return max(1, (base*dmgPercent+50)/100) }
	if spec.isBoss {
		// Bosses define their own absolute HP/damage (never double-scaled by stage).
		e.maxHP = spec.hp
		e.damage = spec.damage
		e.shotDamage = spec.shotDamage
	} else {
		e.maxHP = scaleHP(spec.hp)
		if spec.damage > 0 {
			e.damage = scaleDmg(spec.damage)
		}
		if spec.shotDamage > 0 {
			e.shotDamage = scaleDmg(spec.shotDamage)
		}
	}
	if spec.isBoss {
		if w.runMods.bossHPAdd != 0 {
			e.maxHP = max(1, int(math.Round(float64(e.maxHP)*(1+w.runMods.bossHPAdd))))
		}
	} else if w.runMods.enemyHPAdd != 0 {
		e.maxHP = max(1, int(math.Round(float64(e.maxHP)*(1+w.runMods.enemyHPAdd))))
	}
	if spec.isBoss {
		e.chargeDamage = spec.chargeDamage
	} else if spec.useDamageAsCharge {
		e.chargeDamage = e.damage
	}
	if w.arcadeMode == arcadeEndless {
		hpMul, dmgMul := endlessEnemyScale(w.endlessWave)
		e.maxHP = max(1, int(math.Round(float64(e.maxHP)*hpMul)))
		if e.damage > 0 {
			e.damage = max(1, int(math.Round(float64(e.damage)*dmgMul)))
		}
		if e.shotDamage > 0 {
			e.shotDamage = max(1, int(math.Round(float64(e.shotDamage)*dmgMul)))
		}
		if e.chargeDamage > 0 {
			e.chargeDamage = max(1, int(math.Round(float64(e.chargeDamage)*dmgMul)))
		}
	}
	e.radius = spec.radius
	e.speed = spec.speed
	if w.runMods.enemyMoveAdd != 0 {
		e.speed = spec.speed * (1 + w.runMods.enemyMoveAdd)
	}
	e.chargeSpeed = spec.chargeSpeed
	e.chargeTime = spec.chargeTime
	e.cooldown = spec.baseCooldown
	if spec.isBoss {
		e.fanCD = fanInterval(1)
		e.chargeCD = chargeInterval(1)
		e.summonCD = 6.0
	}
	e.hp = e.maxHP
	w.enemies = append(w.enemies, e)
	return id
}

func (w *world) spawnEnemyNow(kind enemyKind, pos vec) {
	w.spawnEnemyNowWithElite(kind, pos, eliteNone)
}

func (w *world) stepSpawns(dt float64) {
	if w.waveBreak > 0 {
		return
	}
	if w.spawnCooldown > 0 {
		w.spawnCooldown = max(0, w.spawnCooldown-dt)
	}
	if w.spawnCooldown <= 0 && len(w.spawnQueue) > 0 {
		if enemySpecFor(w.spawnQueue[0]).isBoss {
			kind := w.spawnQueue[0]
			inset := enemySpecFor(kind).spawnInset
			if inset <= 0 {
				inset = 36
			}
			w.spawnQueue = w.spawnQueue[1:]
			w.pending = append(w.pending, pendingSpawn{
				kind: kind, pos: w.arenaSpawnP(-math.Pi/2, inset), timer: 0.95,
			})
			w.spawnCooldown = 0.8
		} else {
			n := min(3, len(w.spawnQueue))
			for range n {
				kind := w.spawnQueue[0]
				w.spawnQueue = w.spawnQueue[1:]
				pos := w.arenaSpawnP(w.spawnAngle, 28)
				w.spawnAngle += 2.399963229728653
				w.pending = append(w.pending, pendingSpawn{kind: kind, pos: pos, timer: 0.65})
			}
			w.spawnCooldown = 0.65
		}
	}

	n := 0
	for i := range w.pending {
		ps := w.pending[i]
		ps.timer -= dt
		if ps.timer > 0 {
			w.pending[n] = ps
			n++
			continue
		}
		w.spawnEnemyNowWithElite(ps.kind, ps.pos, ps.elite)
	}
	clear(w.pending[n:])
	w.pending = w.pending[:n]
}

func (w *world) stepEnemies(dt float64) {
	for i := range w.enemies {
		if w.state != stateBattle {
			break
		}
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}
		w.stepEnemy(e, dt)
		if e.hp <= 0 {
			continue
		}
		w.enemyTouch(e)
	}
	if w.state == stateBattle {
		w.separateEnemies()
	}
	w.compactEnemies()
}

func (w *world) compactEnemies() {
	n := 0
	for i := range w.enemies {
		if w.enemies[i].hp > 0 {
			w.enemies[n] = w.enemies[i]
			n++
		}
	}
	clear(w.enemies[n:])
	w.enemies = w.enemies[:n]
}

func (w *world) separateEnemies() {
	for i := range w.enemies {
		a := &w.enemies[i]
		if a.hp <= 0 || enemySpecFor(a.kind).isBoss || w.enemyHoldsGround(a) {
			continue
		}
		for j := i + 1; j < len(w.enemies); j++ {
			b := &w.enemies[j]
			if b.hp <= 0 || enemySpecFor(b.kind).isBoss || w.enemyHoldsGround(b) {
				continue
			}
			d := b.pos.sub(a.pos)
			minDist := a.radius + b.radius - 6
			// Most pairs are not touching; a squared-distance reject avoids a
			// square root for every neighbour on the field.
			if minDist <= 0 || d.x*d.x+d.y*d.y >= minDist*minDist {
				continue
			}
			dist := d.len()
			if dist < 1e-6 {
				d = vec{1, 0}
				dist = 1
			} else {
				d = d.scale(1 / dist)
			}
			push := (minDist - dist) * 0.35
			a.pos = w.clampArenaP(a.pos.sub(d.scale(push)))
			b.pos = w.clampArenaP(b.pos.add(d.scale(push)))
		}
	}
}

func (w *world) enemyHoldsGround(e *enemy) bool {
	if e.stun > 0 {
		return true
	}
	if e.action == actBellChant || e.action == actIgnite {
		return true
	}
	spec := enemySpecFor(e.kind)
	if spec.holdGround {
		return e.action == actTelegraph || e.action == actCharge
	}
	if spec.holdGroundBash {
		return e.action == actTelegraph || e.action == actBash
	}
	return false
}

func (w *world) stepEnemy(e *enemy, dt float64) {
	e.prev = e.pos
	if e.cooldown > 0 {
		e.cooldown = max(0, e.cooldown-dt)
	}
	if e.touchCD > 0 {
		e.touchCD = max(0, e.touchCD-dt)
	}
	if e.flash > 0 {
		e.flash = max(0, e.flash-dt)
	}
	if e.hitSquash > 0 {
		e.hitSquash = max(0, e.hitSquash-dt)
	}
	if e.guardBreak > 0 {
		e.guardBreak = max(0, e.guardBreak-dt)
	}
	if e.bellShieldT > 0 {
		e.bellShieldT = max(0, e.bellShieldT-dt)
	}
	if e.slowT > 0 {
		e.slowT = max(0, e.slowT-dt)
		if e.slowT == 0 {
			e.slowDur = 0
			e.slowStrength = 0
		}
	}
	// Decay stun before the boss early-return so a future debuff on a boss can
	// never latch stun on forever.
	if e.stun > 0 {
		e.stun = max(0, e.stun-dt)
		w.applyKnock(e, dt)
		return
	}
	if enemySpecFor(e.kind).isBoss {
		if e.kind == kindXuanming {
			w.stepBossXuanming(e, dt)
		} else if e.kind == kindTideWarden {
			w.stepBossTideWarden(e, dt)
		} else {
			w.stepBoss(e, dt)
		}
		return
	}
	w.applyKnock(e, dt)
	switch e.kind {
	case kindMist:
		w.stepMist(e, dt)
	case kindMoth:
		w.stepMoth(e, dt)
	case kindStone:
		w.stepStone(e, dt)
	case kindCrow:
		w.stepCrow(e, dt)
	case kindImp:
		w.stepImp(e, dt)
	case kindWarden:
		w.stepWarden(e, dt)
	case kindPaper, kindPaperlet:
		w.stepPaper(e, dt)
	case kindBellPriest:
		w.stepBellPriest(e, dt)
	case kindCandlePuppet:
		w.stepCandlePuppet(e, dt)
	}
}

func (w *world) applyKnock(e *enemy, dt float64) {
	if e.knockTime <= 0 || e.knockLeft <= 0 {
		return
	}
	step := e.knockLeft / e.knockTime * dt
	step = min(step, e.knockLeft)
	e.pos = w.clampArenaP(e.pos.add(e.knockDir.scale(step)))
	e.knockLeft -= step
	e.knockTime = max(0, e.knockTime-dt)
}

func (w *world) moveEnemyBy(e *enemy, dir vec, dist float64) (hitEdge bool) {
	next := e.pos.add(dir.scale(dist))
	clamped := w.clampArenaP(next)
	hitEdge = next.sub(clamped).len() > 1e-7
	e.pos = clamped
	return hitEdge
}

func (w *world) stepMist(e *enemy, dt float64) {
	if e.cooldown > 0 {
		return
	}
	toPlayer := w.player.pos.sub(e.pos)
	d := toPlayer.len()
	if d <= e.radius+playerRadius-2 {
		return
	}
	e.pos = w.clampArenaP(e.pos.add(aimAt(e.pos, w.player.pos, vec{1, 0}).scale(e.speed * e.moveScale() * dt)))
}

func (w *world) stepMoth(e *enemy, dt float64) {
	if e.action == actWindup {
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actChase
			e.actionTimer = 0
			w.fireMothShot(e)
			e.cooldown = 2.0
		}
		return
	}
	if e.action == actRest {
		e.action = actChase
		e.actionTimer = 0
	}
	if e.cooldown <= 0 {
		e.action = actWindup
		e.actionTimer = 0.35
		return
	}
	toPlayer := w.player.pos.sub(e.pos)
	d := toPlayer.len()
	var move vec
	switch {
	case d < 220:
		if d > 1e-9 {
			move = toPlayer.scale(-1 / d)
		} else {
			move = vec{1, 0}
		}
	case d > 340:
		move = aimAt(e.pos, w.player.pos, vec{1, 0})
	default:
		move = vec{-toPlayer.y, toPlayer.x}
		if l := move.len(); l > 1e-9 {
			move = move.scale(0.7 / l)
		}
		if e.id%2 == 0 {
			move = move.scale(-1)
		}
	}
	e.pos = w.clampArenaP(e.pos.add(move.scale(e.speed * e.moveScale() * dt)))
}

func (w *world) stepStone(e *enemy, dt float64) {
	switch e.action {
	case actChase:
		if w.player.pos.sub(e.pos).len() <= 320 {
			e.action = actTelegraph
			e.actionTimer = stoneWindup
			w.emitPositionalEvent(evWarnCharge, e.pos)
			e.dir = aimAt(e.pos, w.player.pos, vec{1, 0})
			e.chargeHit = false
			return
		}
		e.pos = w.clampArenaP(e.pos.add(aimAt(e.pos, w.player.pos, vec{1, 0}).scale(e.speed * e.moveScale() * dt)))
	case actTelegraph:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actCharge
			e.actionTimer = e.chargeTime
			e.chargeHit = false
		}
	case actCharge:
		hitEdge := w.moveEnemyBy(e, e.dir, e.chargeSpeed*dt)
		e.actionTimer -= dt
		if e.actionTimer <= 0 || hitEdge {
			e.action = actRest
			e.actionTimer = 1.1
			e.chargeHit = false
			e.dir = vec{}
		}
	case actRest:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actChase
			e.actionTimer = 0
		}
	default:
		e.action = actChase
	}
}

func (w *world) stepCrow(e *enemy, dt float64) {
	switch e.action {
	case actTelegraph:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actCharge
			e.actionTimer = e.chargeTime
			e.chargeHit = false
		}
	case actCharge:
		hitEdge := w.moveEnemyBy(e, e.dir, e.chargeSpeed*dt)
		e.actionTimer -= dt
		if e.actionTimer <= 0 || hitEdge {
			e.action = actRest
			e.actionTimer = 0.65
			e.chargeHit = false
			e.dir = vec{}
		}
	case actRest:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actChase
			e.actionTimer = 0
			e.cooldown = crowAttackCooldown
		}
	default:
		e.action = actChase
		toPlayer := w.player.pos.sub(e.pos)
		d := toPlayer.len()
		if e.cooldown <= 0 && d <= 500 {
			e.action = actTelegraph
			e.actionTimer = crowWindup
			w.emitPositionalEvent(evWarnCharge, e.pos)
			e.dir = aimAt(e.pos, w.player.pos, vec{1, 0})
			e.chargeHit = false
			return
		}
		var move vec
		switch {
		case d > 360:
			move = aimAt(e.pos, w.player.pos, vec{1, 0})
		case d < 210:
			if d > 1e-9 {
				move = toPlayer.scale(-1 / d)
			}
		default:
			move = vec{-toPlayer.y, toPlayer.x}
			if l := move.len(); l > 1e-9 {
				move = move.scale(0.6 / l)
			}
			if e.id%2 == 0 {
				move = move.scale(-1)
			}
		}
		e.pos = w.clampArenaP(e.pos.add(move.scale(e.speed * e.moveScale() * dt)))
	}
}

func (w *world) stepImp(e *enemy, dt float64) {
	if e.action == actWindup {
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			// Lock the rune to the target captured when the windup began, so
			// the telegraph circle and the actual hazard are identical.
			target := e.targetPos
			w.spawnHazardFrom(e.source(attackLightning), target, 95, 0.9, e.shotDamage, 0)
			e.action = actChase
			e.actionTimer = 0
			e.cooldown = 2.6
			w.addParticles(e.pos, fxViolet, 8, 150, 3)
		}
		return
	}
	if e.cooldown <= 0 {
		e.action = actWindup
		e.actionTimer = impWindup
		e.dir = aimAt(e.pos, w.player.pos, vec{1, 0})
		e.targetPos = w.player.pos
		return
	}
	toPlayer := w.player.pos.sub(e.pos)
	d := toPlayer.len()
	var move vec
	switch {
	case d < 210:
		if d > 1e-9 {
			move = toPlayer.scale(-1 / d)
		}
	case d > 340:
		move = aimAt(e.pos, w.player.pos, vec{1, 0})
	default:
		move = vec{-toPlayer.y, toPlayer.x}
		if l := move.len(); l > 1e-9 {
			move = move.scale(0.55 / l)
		}
		if e.id%2 == 0 {
			move = move.scale(-1)
		}
	}
	e.pos = w.clampArenaP(e.pos.add(move.scale(e.speed * e.moveScale() * dt)))
}

func (w *world) stepWarden(e *enemy, dt float64) {
	switch e.action {
	case actTelegraph:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actBash
			e.actionTimer = 0.18
			e.chargeHit = false
		}
	case actBash:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actRest
			e.actionTimer = 0.55
			e.chargeHit = false
			e.dir = vec{}
		}
	case actRest:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			e.action = actChase
			e.actionTimer = 0
			e.cooldown = wardenAttackCooldown
		}
	default:
		e.action = actChase
		toPlayer := w.player.pos.sub(e.pos)
		e.dir = aimAt(e.pos, w.player.pos, e.dir)
		if toPlayer.len() <= 100 {
			if e.cooldown <= 0 {
				e.action = actTelegraph
				e.actionTimer = wardenWindup
				e.dir = aimAt(e.pos, w.player.pos, vec{1, 0})
				e.chargeHit = false
			}
			return
		}
		e.pos = w.clampArenaP(e.pos.add(aimAt(e.pos, w.player.pos, vec{1, 0}).scale(e.speed * e.moveScale() * dt)))
	}
}

func (w *world) stepPaper(e *enemy, dt float64) {
	toPlayer := w.player.pos.sub(e.pos)
	if toPlayer.len() <= e.radius+playerRadius-2 {
		return
	}
	e.pos = w.clampArenaP(e.pos.add(aimAt(e.pos, w.player.pos, vec{1, 0}).scale(e.speed * e.moveScale() * dt)))
}

// spawnPaperlets splits a defeated paper effigy into up to two small scraps.
// A hard cap of six live scraps (including pending ones) prevents runaway
// multiplication when several paper enemies die together.
func (w *world) spawnPaperlets(at vec) {
	alive := 0
	for i := range w.enemies {
		if w.enemies[i].hp > 0 && w.enemies[i].kind == kindPaperlet {
			alive++
		}
	}
	for _, ps := range w.pending {
		if ps.kind == kindPaperlet {
			alive++
		}
	}
	need := min(2, 6-alive)
	if need <= 0 {
		return
	}
	for i := range need {
		off := vec{float64(18 + i*12), float64((i*2 - 1) * 14)}
		pos := w.clampArenaP(at.add(off))
		w.addEnemy(kindPaperlet, pos)
	}
}

func fanInterval(phase int) float64 {
	if phase >= 2 {
		return 1.9
	}
	return 2.6
}

func chargeInterval(phase int) float64 {
	if phase >= 2 {
		return 4.2
	}
	return 6.0
}

// stepBoss runs one explicit action at a time (no stacked fan/ring/charge
// windups): active actions run to completion and return; new attacks, ring
// volleys and summons are only started from actChase with clear telegraphs.
func (w *world) stepBoss(e *enemy, dt float64) {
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
	if e.phase >= 2 {
		e.ringCD = max(0, e.ringCD-dt)
		e.summonCD = max(0, e.summonCD-dt)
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
			// e.dir was locked when the windup started; fire along it.
			w.fireBossFan(e)
			e.fanCD = fanInterval(e.phase)
			e.action = actChase
			e.actionTimer = 0
		}
		return
	case actRingWindup:
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			w.fireBossRing(e)
			e.action = actChase
			e.actionTimer = 0
		}
		return
	case actChase:
	default:
		e.action = actChase
		e.actionTimer = 0
	}

	// Free chase state: start at most one readable action per frame.
	if e.chargeCD <= 0 {
		e.action = actTelegraph
		e.actionTimer = w.bossWindupDuration(bossChargeWindup, 0.70)
		e.windupDur = e.actionTimer
		e.dir = aimAt(e.pos, w.player.pos, vec{-1, 0})
		e.chargeCD = chargeInterval(e.phase)
		e.chargeHit = false
		return
	}
	if e.phase >= 2 && e.ringCD <= 0 {
		e.action = actRingWindup
		e.actionTimer = w.bossWindupDuration(bossRingWindup, 0.45)
		e.windupDur = e.actionTimer
		e.ringOffset = w.rng.Float64() * 2 * math.Pi
		w.emitPositionalEvent(evWarnCharge, e.pos)
		return
	}
	if e.fanCD <= 0 {
		e.action = actFanWindup
		e.actionTimer = w.bossWindupDuration(bossFanWindup, 0.40)
		e.windupDur = e.actionTimer
		e.dir = aimAt(e.pos, w.player.pos, vec{-1, 0})
		w.emitPositionalEvent(evWarnCharge, e.pos)
		return
	}
	if e.phase >= 2 && e.summonCD <= 0 {
		if adds := w.bossAddCount(); adds < bossAddCap {
			need := min(2, bossAddCap-adds)
			for range need {
				angle := w.rng.Float64() * 2 * math.Pi
				pos := w.clampArenaP(e.pos.add(vec{math.Cos(angle) * 120, math.Sin(angle) * 120}))
				pool := [...]enemyKind{kindMist, kindMoth, kindCrow, kindImp, kindPaper}
				kind := pool[w.rng.IntN(len(pool))]
				w.pending = append(w.pending, pendingSpawn{kind: kind, pos: pos, timer: 0.65})
			}
			w.addShockwave(e.pos, 140, 0.45, fxViolet)
		}
		e.summonCD = 12.0
		return
	}
	e.pos = w.clampArenaP(e.pos.add(aimAt(e.pos, w.player.pos, vec{1, 0}).scale(e.speed * e.moveScale() * dt)))
}

func (w *world) bossAddCount() int {
	n := 0
	for i := range w.enemies {
		if w.enemies[i].hp > 0 && !enemySpecFor(w.enemies[i].kind).isBoss {
			n++
		}
	}
	for _, ps := range w.pending {
		if !enemySpecFor(ps.kind).isBoss {
			n++
		}
	}
	return n
}

func (w *world) enterBossPhaseTwo(e *enemy) {
	e.phase = 2
	e.action = actPhaseShift
	e.actionTimer = 1.0
	e.dir = vec{}
	e.fanCD = 1.2
	e.chargeCD = 2.5
	e.ringCD = 4.0
	e.summonCD = 6.0
	if e.kind == kindTideWarden {
		e.tideCD = 2.5
	}
	e.chargeHit = false
	e.spiralSecondTimer = 0
	w.shake = max(w.shake, 10)
	w.events = append(w.events, evBossPhase)
	w.addShockwave(e.pos, 230, 0.65, fxViolet)
	w.addParticles(e.pos, fxViolet, 24, 300, 5)
	label := "魇狂！"
	if e.kind == kindXuanming {
		label = "玄冥怒潮！"
	} else if e.kind == kindTideWarden {
		label = "裂潮开启！"
	}
	w.addPopup(vec{e.pos.x, e.pos.y - e.radius - 34}, label, popViolet)
}

func (w *world) addProjectileFrom(source damageSource, pos, vel vec, radius float64, damage int, life float64) {
	if w.runMods.enemyShotSpeedAdd != 0 {
		vel = vel.scale(1 + w.runMods.enemyShotSpeedAdd)
	}
	w.nextProjID++
	p := projectile{
		id: w.nextProjID, pos: pos, prev: pos, vel: vel,
		radius: radius, damage: damage, life: life, source: source,
	}
	w.projectiles = append(w.projectiles, p)
}

func (w *world) fireMothShot(e *enemy) {
	dir := aimAt(e.pos, w.player.pos, vec{0, 1})
	origin := e.pos.add(dir.scale(e.radius * 0.6))
	w.addProjectileFrom(e.source(attackMothShot), origin, dir.scale(190), 10, e.shotDamage, 6.0)
	w.addDirectedParticles(origin, dir, fxViolet, 3, 110, 0.5, 3)
}

// bossFanDirections returns the 5 (phase 1) or 7 (phase 2) unit ray directions
// of a fan centred on dir. Returned by value into a stack array (no heap alloc).
func bossFanDirections(dir vec, phase int) [7]vec {
	count := 5
	if phase >= 2 {
		count = 7
	}
	d := dir.norm()
	if d.len() < 1e-6 {
		d = vec{-1, 0}
	}
	base := math.Atan2(d.y, d.x)
	const halfSpread = 35 * math.Pi / 180
	var out [7]vec
	for i := 0; i < count; i++ {
		off := 0.0
		if count > 1 {
			off = (float64(i) - float64(count-1)/2) * (2 * halfSpread / float64(count-1))
		}
		ang := base + off
		out[i] = vec{math.Cos(ang), math.Sin(ang)}
	}
	return out
}

func (w *world) fireBossFan(e *enemy) {
	dir := e.dir.norm()
	if dir.len() < 1e-6 {
		dir = aimAt(e.pos, w.player.pos, vec{-1, 0})
	}
	dirs := bossFanDirections(dir, e.phase)
	count := 5
	if e.phase >= 2 {
		count = 7
	}
	origin := e.pos.add(dir.scale(e.radius * 0.65))
	for i := 0; i < count; i++ {
		w.addProjectileFrom(e.source(attackBossFan), origin, dirs[i].scale(175), 11, e.shotDamage, 6.0)
	}
	w.addDirectedParticles(origin, dir, fxViolet, 6, 150, 0.8, 4)
}

func (w *world) fireBossRing(e *enemy) {
	count := 10
	offset := e.ringOffset
	for i := range count {
		ang := offset + float64(i)*2*math.Pi/float64(count)
		v := vec{math.Cos(ang), math.Sin(ang)}
		w.addProjectileFrom(e.source(attackRing), e.pos.add(v.scale(e.radius*0.5)), v.scale(150), 11, 12, 6.0)
	}
	e.ringCD = 8.0
	w.addShockwave(e.pos, 150, 0.4, fxViolet)
}

func (w *world) enemyTouch(e *enemy) {
	p := &w.player
	overlap := e.pos.sub(p.pos).len() < e.radius+playerRadius
	switch e.kind {
	case kindMist:
		if !overlap || e.stun > 0 || e.cooldown > 0 {
			return
		}
		if w.hurtPlayerFrom(e.damage, e.pos, e.source(attackTouch)) {
			e.cooldown = 0.5
			e.stun = max(e.stun, 0.18)
			e.knockDir = aimAt(p.pos, e.pos, vec{1, 0})
			e.knockLeft = 60
			e.knockTime = 0.18
		}
	case kindStone:
		if overlap && e.action == actCharge && !e.chargeHit {
			if w.hurtPlayerFrom(e.chargeDamage, e.pos, e.source(attackCharge)) {
				e.chargeHit = true
			}
		}
	case kindCrow:
		if overlap && e.action == actCharge && !e.chargeHit {
			if w.hurtPlayerFrom(e.damage, e.pos, e.source(attackCharge)) {
				e.chargeHit = true
				e.knockDir = aimAt(p.pos, e.pos, vec{1, 0})
				e.knockLeft = 70
				e.knockTime = 0.18
			}
		}
	case kindWarden:
		if e.action == actBash && !e.chargeHit && w.wardenBashHits(e, p.pos) {
			if w.hurtPlayerFrom(e.damage, e.pos, e.source(attackBash)) {
				e.chargeHit = true
			}
		}
	case kindImp:
		if !overlap || e.stun > 0 || e.touchCD > 0 || e.action == actWindup {
			return
		}
		if w.hurtPlayerFrom(e.damage, e.pos, e.source(attackTouch)) {
			e.touchCD = 0.8
			e.knockDir = aimAt(p.pos, e.pos, vec{1, 0})
			e.knockLeft = 60
			e.knockTime = 0.18
		}
	case kindPaper, kindPaperlet:
		if !overlap || e.stun > 0 || e.cooldown > 0 {
			return
		}
		if w.hurtPlayerFrom(e.damage, e.pos, e.source(attackTouch)) {
			e.cooldown = 0.7
			e.knockDir = aimAt(p.pos, e.pos, vec{1, 0})
			e.knockLeft = 50
			e.knockTime = 0.18
		}
	case kindBellPriest:
		// Chanting priest focuses on ringing its bell; outside chant it still
		// deals body contact damage on an independent touchCD.
		if !overlap || e.stun > 0 || e.touchCD > 0 || e.action == actBellChant {
			return
		}
		if w.hurtPlayerFrom(e.damage, e.pos, e.source(attackTouch)) {
			e.touchCD = 1.0
			e.knockDir = aimAt(p.pos, e.pos, vec{1, 0})
			e.knockLeft = 30
			e.knockTime = 0.15
		}
	case kindCandlePuppet:
		// While igniting (actIgnite), ALL damage comes from the drawn blast
		// circle in w.hazards: stepping outside the circle is guaranteed safe
		// and hugging the puppet cannot deal phantom touch damage.
		if !overlap || e.stun > 0 || e.touchCD > 0 || e.action == actIgnite {
			return
		}
		if w.hurtPlayerFrom(e.damage, e.pos, e.source(attackTouch)) {
			e.touchCD = 0.9
		}
	case kindBoss, kindXuanming, kindTideWarden:
		if e.action == actPhaseShift {
			return
		}
		if e.action == actCharge {
			if overlap && !e.chargeHit {
				if w.hurtPlayerFrom(e.chargeDamage, e.pos, e.source(attackCharge)) {
					e.chargeHit = true
				}
			}
			return
		}
		if overlap && e.cooldown <= 0 {
			if w.hurtPlayerFrom(e.damage, e.pos, e.source(attackTouch)) {
				e.cooldown = 1.0
			}
		}
	}
}

// enemyByID finds a live enemy pointer by stable id in the current slice.
// Lives in production code because elite spawning and mechanics resolve ids
// after slice compaction; callers must re-fetch after any addEnemy/Step.
func enemyByID(w *world, id int) *enemy {
	for i := range w.enemies {
		if w.enemies[i].id == id {
			return &w.enemies[i]
		}
	}
	return nil
}
