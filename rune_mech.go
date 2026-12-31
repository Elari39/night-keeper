package main

import "math"

// rune_mech.go implements the batch 3A mechanic runes and signature hero
// passives. All dynamic combat state lives in world.mech (fixed-size value
// arrays, never heap-growing per step) and is deliberately excluded from
// statsCacheKey: only static rune levels / hero / weapon enter combatStats().
//
// Pointer-safety contract:
//   - world.projectiles is NEVER appended to or compacted inside gainEnergy,
//     hitEnemyWithFeedback, killEnemyWithOptions, triggerQTE or tryUltimate.
//     Every mechanic projectile goes into mech.pendingShots (fixed [16] array)
//     and is flushed in Step AFTER stepProjectiles finishes compaction.
//   - damageEnemiesInRadius never holds an *enemy pointer across a nested hit
//     call and bounds its loop by the enemy count captured at tick start.

const (
	afterimageFuse          = 1.2
	afterimageRadius        = 130.0
	timeEchoDurationScale   = 0.6
	cutWaveSpeed            = 560.0
	quakeRadius             = 170.0
	ultRefundPerEnemy       = 4
	emberFieldDuration      = 4.0
	emberFieldTickInterval  = 0.5
	emberFieldBaseRadius    = 135.0
	maxEmberFields          = 3
	maxAfterimages          = 6
	maxPendingShots         = 16
	maxPendingQuakesPerStep = 4

	feiyueEmpowerDuration = 2.2
	feiyueEmpowerMul      = 1.6

	qingzhiMaxStacks  = 3
	qingzhiStackMul   = 0.08
	qingzhiStackTimer = 3.0

	xingliEnergyPerBolt = 40
	bailuClearRadius    = 260.0
	bailuShieldInvuln   = 1.2
)

var (
	afterimageBaseDamage = [4]int{0, 24, 34, 46}
	timeEchoRadiusTable  = [4]float64{0, 140, 170, 200}
	reverseQiDashRefund  = [4]float64{0, 0.7, 1.0, 1.3}
	reverseQiEnergy      = [4]int{0, 4, 6, 8}
	cutWaveBaseDamage    = [4]int{0, 16, 24, 32}
	quakeCutThreshold    = [4]int{0, 5, 4, 3}
	quakeBaseDamage      = [4]int{0, 20, 30, 42}
	ultRefundBudgetTable = [4]int{0, 8, 12, 16}
	emberTickBaseDamage  = [4]int{0, 7, 10, 14}
	starSplashCountTable = [4]int{0, 2, 3, 4}
	starSplashBaseDamage = [4]int{0, 10, 14, 18}
)

type afterimage struct {
	pos    vec
	timer  float64
	damage int
}

type emberField struct {
	pos    vec
	radius float64
	life   float64
	tickT  float64
	damage int
}

type runeMechState struct {
	pendingShots [maxPendingShots]projectile
	pendingShotN int

	afterimages [maxAfterimages]afterimage
	afterimageN int

	emberFields [maxEmberFields]emberField
	emberN      int

	pendingQuakes int

	xingliEnergyAcc int
	feiyueEmpowerT  float64

	bailuUsed         bool
	bailuClearPending bool

	qingzhiStacks int
	qingzhiTimer  float64

	thunderStacks int

	primaryCount int
	critCount    int
	dodgeReady   bool
	hasteTime    float64

	swingMul       float64
	swingForceCrit bool
	swingCuts      int
	swingWaveFired bool

	bladeCutCount int
	ultRefundLeft int
	splashSeq     uint64
}

func pierceCritHighHPMul(lv int) float64 {
	return 1 + 0.15*float64(lv)
}

func levelIndex4(lv int) int {
	return max(0, min(maxUpgradeLevel, lv))
}

func scaledProcDamage(base int, s combatStats) int {
	return max(1, int(math.Round(float64(base)*s.primaryDamageMul)))
}

// rollPrimaryDamage rolls a main-weapon hit. combatRng is consumed exactly once
// iff s.critChance > 0 (identical to rollDamage), so forced crits from 惊霆/绯月
// never shift the random stream for later rolls.
func (w *world) rollPrimaryDamage(base, mul float64, forceCrit bool) (int, bool) {
	s := w.stats()
	dmg := base * mul
	if w.inLampTide() {
		dmg *= lampTideDmgBonus
	}
	crit := false
	if s.critChance > 0 {
		crit = w.combatRng.Float64() < s.critChance
	}
	if forceCrit {
		crit = true
	}
	if crit {
		dmg *= 1.5
	}
	w.lastRollCrit = crit
	return max(1, int(math.Round(dmg))), crit
}

// consumePrimaryBuffs computes and commits the per-attack buff snapshot for a
// melee swing (called once in startAttack) or ranged volley (called per shot in
// firePrimary). 惊霆 and 绯月 empowerment are consumed; 青栀 stacks persist until
// their 3s expiry timer runs out.
func (w *world) consumePrimaryBuffs() (mul float64, forceCrit bool) {
	mul, forceCrit = w.consumeResonanceAttack()
	m := &w.mech
	if m.thunderStacks > 0 {
		mul *= 1 + 0.20*float64(m.thunderStacks)
		forceCrit = true
		m.thunderStacks = 0
	}
	if m.feiyueEmpowerT > 0 {
		mul *= feiyueEmpowerMul
		forceCrit = true
		m.feiyueEmpowerT = 0
	}
	if m.qingzhiStacks > 0 {
		mul *= 1 + qingzhiStackMul*float64(m.qingzhiStacks)
	}
	return mul, forceCrit
}

// queueMechanicShot appends a projectile spec into the fixed deferred queue.
// Never touches w.projectiles, so it is safe from inside gainEnergy, hitEnemy
// or projectile resolution. Overflow past 16 queued shots in one tick is dropped.
func (w *world) queueMechanicShot(p projectile) {
	m := &w.mech
	if m.pendingShotN >= len(m.pendingShots) {
		return
	}
	p.hitEnemies = nil
	p.id = 0
	m.pendingShots[m.pendingShotN] = p
	m.pendingShotN++
}

// flushPendingShots must ONLY be called in Step after stepProjectiles has
// finished all loops and compaction (never inside stepProjectiles itself).
func (w *world) flushPendingShots() {
	m := &w.mech
	n := m.pendingShotN
	if n <= 0 {
		return
	}
	m.pendingShotN = 0
	for i := 0; i < n && i < maxPendingShots; i++ {
		p := m.pendingShots[i]
		m.pendingShots[i] = projectile{}
		if p.life <= 0 {
			continue
		}
		w.addFriendlyProjectile(p)
	}
}

func (w *world) queueStarSplash(center vec, lv int) {
	lv = levelIndex4(lv)
	if lv == 0 {
		return
	}
	s := w.stats()
	count := starSplashCountTable[lv]
	dmg := scaledProcDamage(starSplashBaseDamage[lv], s)
	offset := float64(w.mech.splashSeq) * 2.399963229728653 // golden angle, no RNG draw
	w.mech.splashSeq++
	for i := 0; i < count; i++ {
		a := offset + float64(i)*2*math.Pi/float64(count)
		d := vec{math.Cos(a), math.Sin(a)}
		// Spawn outside the primary target's body so the splash doesn't
		// immediately re-hit the same enemy it originated from.
		w.queueMechanicShot(projectile{
			pos: center.add(d.scale(34)), vel: d.scale(330), radius: 9,
			damage: dmg, life: 0.65, shape: projStar,
			gainEnergy: false, primary: false, noProc: true,
		})
	}
}

func (w *world) queueCutWave(lv int) {
	lv = levelIndex4(lv)
	if lv == 0 {
		return
	}
	s := w.stats()
	p := &w.player
	dir := p.attackDir.norm()
	if dir.len() < 1e-6 {
		dir = p.facing.norm()
	}
	if dir.len() < 1e-6 {
		dir = vec{1, 0}
	}
	w.queueMechanicShot(projectile{
		pos: p.pos.add(dir.scale(playerRadius + 12)), vel: dir.scale(cutWaveSpeed), radius: 13,
		damage: scaledProcDamage(cutWaveBaseDamage[lv], s), life: 0.62, shape: projSwordWave,
		pierce: 2, cutBudget: -1, gainEnergy: false, primary: false, noProc: true,
	})
}

func (w *world) recordBladeCut() {
	lv := w.levels[upBladeQuake]
	if lv <= 0 {
		return
	}
	lv = levelIndex4(lv)
	w.mech.bladeCutCount++
	if w.mech.bladeCutCount >= quakeCutThreshold[lv] {
		w.mech.bladeCutCount -= quakeCutThreshold[lv]
		if w.mech.pendingQuakes < 8 {
			w.mech.pendingQuakes++
		}
	}
}

func (w *world) queueXingliBolt() {
	s := w.stats()
	p := &w.player
	dir := p.facing.norm()
	if at, ok := w.nearestEnemy(p.pos, 900); ok {
		dir = aimAt(p.pos, at, dir)
	}
	if dir.len() < 1e-6 {
		dir = vec{1, 0}
	}
	w.queueMechanicShot(projectile{
		pos: p.pos.add(dir.scale(playerRadius + 10)), vel: dir.scale(460), radius: 11,
		damage: scaledProcDamage(26, s), life: 1.6, shape: projStar,
		homing: true, homingRange: 900, turnRate: 4.5,
		gainEnergy: false, primary: false, noProc: true,
	})
}

func (w *world) addAfterimage(pos vec, lv int) {
	lv = levelIndex4(lv)
	if lv == 0 {
		return
	}
	s := w.stats()
	m := &w.mech
	a := afterimage{pos: pos, timer: afterimageFuse, damage: scaledProcDamage(afterimageBaseDamage[lv], s)}
	if m.afterimageN < maxAfterimages {
		m.afterimages[m.afterimageN] = a
		m.afterimageN++
		return
	}
	// Overwrite the oldest slot by shifting left one position (bounded [6]).
	copy(m.afterimages[0:], m.afterimages[1:])
	m.afterimages[maxAfterimages-1] = a
}

func (w *world) addEmberField(pos vec, radius float64, lv int) {
	lv = levelIndex4(lv)
	if lv == 0 {
		return
	}
	s := w.stats()
	f := emberField{
		pos: pos, radius: radius, life: emberFieldDuration, tickT: emberFieldTickInterval,
		damage: scaledProcDamage(emberTickBaseDamage[lv], s),
	}
	m := &w.mech
	if m.emberN < maxEmberFields {
		m.emberFields[m.emberN] = f
		m.emberN++
		return
	}
	copy(m.emberFields[0:], m.emberFields[1:])
	m.emberFields[maxEmberFields-1] = f
}

// triggerRuneQTEHooks runs at the end of triggerQTE for 残灯 / 回汐 / 惊霆.
func (w *world) triggerRuneQTEHooks() {
	p := &w.player
	if lv := levelIndex4(w.levels[upAfterimage]); lv > 0 {
		w.addAfterimage(p.pos, lv)
	}
	if lv := levelIndex4(w.levels[upReverseQi]); lv > 0 {
		p.dashCooldown = max(0, p.dashCooldown-reverseQiDashRefund[lv])
		w.gainEnergy(reverseQiEnergy[lv])
	}
	if lv := levelIndex4(w.levels[upThunderCharge]); lv > 0 {
		w.mech.thunderStacks = min(lv, w.mech.thunderStacks+1)
	}
}

func (w *world) spreadTimeEcho(center vec, excludeID int) {
	lv := levelIndex4(w.levels[upTimeEcho])
	if lv == 0 {
		return
	}
	s := w.stats()
	radius := timeEchoRadiusTable[lv]
	n := len(w.enemies)
	for i := 0; i < n; i++ {
		e := &w.enemies[i]
		if e.hp <= 0 || e.id == excludeID {
			continue
		}
		if e.pos.sub(center).len() > radius+e.radius {
			continue
		}
		strength := s.slowStrength
		if enemySpecFor(e.kind).isBoss {
			strength = s.bossSlowStrength
		}
		w.applySlow(e, s.slowDuration*timeEchoDurationScale, strength)
	}
	w.addShockwave(center, radius, 0.32, fxCyan)
}

// damageEnemiesInRadius applies no-crit damage to enemies inside a circle.
// Safe to call from stepMech (after stepProjectiles compaction). Never holds an
// *enemy pointer across nested calls and bounds by initial enemy count.
func (w *world) damageEnemiesInRadius(center vec, radius float64, dmg int) {
	if dmg <= 0 || radius <= 0 {
		return
	}
	n := len(w.enemies)
	for i := 0; i < n && i < len(w.enemies); i++ {
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}
		pos := e.pos
		r := e.radius
		if pos.sub(center).len() > radius+r {
			continue
		}
		dir := aimAt(center, pos, vec{1, 0})
		w.hitEnemyWithFeedback(e, dmg, dir, 20, 0, false, false, hitFeedback{noProc: true})
	}
}

// stepMech advances mechanic timers/DoTs/quakes on the live simulation path
// (called from Step after stepProjectiles so AoE never runs inside projectile
// pointer loops). Does not flush projectiles itself.
func (w *world) stepMech(dt float64) {
	m := &w.mech
	if m.feiyueEmpowerT > 0 {
		m.feiyueEmpowerT = max(0, m.feiyueEmpowerT-dt)
	}
	if m.qingzhiStacks > 0 {
		m.qingzhiTimer -= dt
		if m.qingzhiTimer <= 0 {
			m.qingzhiStacks = 0
			m.qingzhiTimer = 0
		}
	}

	// 震锋 shockwaves (cap per tick so huge bursts stay bounded).
	processedQuakes := 0
	for m.pendingQuakes > 0 && processedQuakes < maxPendingQuakesPerStep {
		m.pendingQuakes--
		processedQuakes++
		lv := levelIndex4(w.levels[upBladeQuake])
		if lv == 0 {
			continue
		}
		pos := w.player.pos
		w.damageEnemiesInRadius(pos, quakeRadius, scaledProcDamage(quakeBaseDamage[lv], w.stats()))
		w.addPlayerWave(pos, quakeRadius, 0.30, fxCyan, true, 2)
	}
	if processedQuakes > 0 {
		w.events = append(w.events, evHeavyHit)
		w.shake = max(w.shake, 5)
	}

	// 残灯 afterimage countdown & explosions.
	n := 0
	afterExploded := false
	for i := 0; i < m.afterimageN; i++ {
		a := m.afterimages[i]
		a.timer -= dt
		if a.timer <= 0 {
			w.damageEnemiesInRadius(a.pos, afterimageRadius, a.damage)
			w.addShockwave(a.pos, afterimageRadius, 0.36, fxGold)
			w.addParticles(a.pos, fxGold, 14, 220, 4)
			afterExploded = true
			continue
		}
		m.afterimages[n] = a
		n++
	}
	for i := n; i < m.afterimageN; i++ {
		m.afterimages[i] = afterimage{}
	}
	m.afterimageN = n
	if afterExploded {
		w.events = append(w.events, evHeavyHit)
	}

	// 温灯 burning fields: 0.5s ticks over 4s lifetime.
	n = 0
	for i := 0; i < m.emberN; i++ {
		f := m.emberFields[i]
		f.life -= dt
		f.tickT -= dt
		for f.tickT <= 0 {
			f.tickT += emberFieldTickInterval
			w.damageEnemiesInRadius(f.pos, f.radius, f.damage)
		}
		if f.life <= 0.0001 {
			continue
		}
		m.emberFields[n] = f
		n++
	}
	for i := n; i < m.emberN; i++ {
		m.emberFields[i] = emberField{}
	}
	m.emberN = n
}

// applyBailuClearCompact removes nearby enemy projectiles by compacting
// w.projectiles. Only call where NO w.projectiles pointers are live (i.e. in
// Step after stepEnemies / stepHazards, never inside stepProjectiles or hurtPlayerFrom).
func (w *world) applyBailuClearCompact() {
	if !w.mech.bailuClearPending {
		return
	}
	w.mech.bailuClearPending = false
	center := w.player.pos
	n := 0
	for i := range w.projectiles {
		pr := w.projectiles[i]
		if !pr.friendly && pr.pos.sub(center).len() <= bailuClearRadius+pr.radius {
			continue
		}
		w.projectiles[n] = pr
		n++
	}
	clear(w.projectiles[n:])
	w.projectiles = w.projectiles[:n]
}

// onStarlirEnergyGain tracks net energy actually added to the meter (after the
// energyMax clamp) for 星璃's 40-net-energy star bolt passive.
func (w *world) onHeroNetEnergyGained(delta int) {
	if w.loadout.hero != heroXingli || delta <= 0 {
		return
	}
	w.mech.xingliEnergyAcc += delta
	for w.mech.xingliEnergyAcc >= xingliEnergyPerBolt {
		w.mech.xingliEnergyAcc -= xingliEnergyPerBolt
		w.queueXingliBolt()
	}
}
