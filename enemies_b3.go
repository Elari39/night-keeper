package main

import "math"

// enemies_b3.go implements batch 3B-1 content: 鸣铃祭司 (support bell shields),
// 阴烛傀 (interruptible ignition with real hazard circle + martyrdom fuse),
// vector elite modifiers (迅捷/巨力/辉灯) and lamp-dew / reroll-token drops.

const (
	bellChantWindup     = 0.95
	bellLinkRange       = 240.0
	bellShieldDuration  = 4.5
	bellShieldDamageMul = 0.75 // 25% damage reduction
	bellChantCooldown   = 3.6
	bellBoltSpeed       = 155.0

	candleIgniteFuse         = 0.85
	candleBlastRadius        = 105.0
	candleMartyrFuse         = 0.28
	candleIgniteTriggerRange = 108.0

	maxRerollDropsPerRun       = 2
	maxPickups                 = 12
	pickupLampDew        uint8 = 1
	pickupMagnetRange          = 130.0
	pickupHealAmount           = 12
)

const (
	eliteNone uint8 = iota
	eliteSwift
	eliteFury
	eliteGlow
)

type eliteGroup struct {
	kind  enemyKind
	mod   uint8
	count int
}

type pickup struct {
	pos  vec
	kind uint8
	life float64
}

// waveElites adds extra elite spawns via w.pending magic circles WITHOUT touching
// w.spawnQueue (so existing wave-composition tests and spawn RNG stay untouched).
// Keyed by [stageIndex, waveIndex].
var waveElites = map[[2]int][]eliteGroup{
	{0, 2}: {{kind: kindMist, mod: eliteGlow, count: 1}},
	{1, 1}: {{kind: kindCrow, mod: eliteSwift, count: 1}},
	{1, 2}: {{kind: kindWarden, mod: eliteFury, count: 1}, {kind: kindPaper, mod: eliteGlow, count: 1}},
	{2, 0}: {{kind: kindCrow, mod: eliteSwift, count: 1}},
	{2, 1}: {{kind: kindBellPriest, mod: eliteGlow, count: 1}},
	{3, 0}: {{kind: kindCrow, mod: eliteSwift, count: 1}, {kind: kindMist, mod: eliteGlow, count: 1}},
	{3, 1}: {{kind: kindCandlePuppet, mod: eliteFury, count: 1}, {kind: kindBellPriest, mod: eliteGlow, count: 1}},
}

func (w *world) scheduleWaveElites(waveIndex int) {
	groups := waveElites[[2]int{w.stage, waveIndex}]
	ang := w.spawnAngle + 1.7 // deterministic offset from wave angle; never touches w.rng
	for _, g := range groups {
		for i := 0; i < g.count; i++ {
			pos := w.arenaSpawnP(ang, 46)
			ang += 1.37
			w.pending = append(w.pending, pendingSpawn{
				kind: g.kind, pos: pos, timer: 0.9, elite: g.mod,
			})
		}
	}
	// Keep authored spawns and boss arenas intact, including waves that had
	// no elites. The additional circle uses the next deterministic position.
	st := w.currentStage()
	if w.route == routeHunt && w.stage > 0 && waveIndex >= 0 && waveIndex < len(st.huntFoes) && !st.waves[waveIndex].boss {
		w.pending = append(w.pending, pendingSpawn{
			kind: st.huntFoes[waveIndex], pos: w.arenaSpawnP(ang, 46), timer: 0.9,
			elite: [2]uint8{eliteSwift, eliteFury}[waveIndex],
		})
	}
}

func applyEliteStats(e *enemy, mod uint8) {
	if e == nil || mod == eliteNone || enemySpecFor(e.kind).isBoss {
		return
	}
	e.elite = mod
	hpPct, dmgPct := 100, 100
	moveMul, chargeMul := 1.0, 1.0
	switch mod {
	case eliteSwift:
		hpPct, moveMul, chargeMul = 135, 1.28, 1.20
	case eliteFury:
		hpPct, dmgPct = 185, 130
		e.radius *= 1.15
	case eliteGlow:
		hpPct, moveMul = 155, 1.05
	}
	if hpPct != 100 {
		e.maxHP = max(1, (e.maxHP*hpPct+50)/100)
		e.hp = e.maxHP
	}
	if dmgPct != 100 {
		if e.damage > 0 {
			e.damage = max(1, (e.damage*dmgPct+50)/100)
		}
		if e.shotDamage > 0 {
			e.shotDamage = max(1, (e.shotDamage*dmgPct+50)/100)
		}
		if e.chargeDamage > 0 && !enemySpecFor(e.kind).useDamageAsCharge {
			e.chargeDamage = max(1, (e.chargeDamage*dmgPct+50)/100)
		}
	}
	if enemySpecFor(e.kind).useDamageAsCharge {
		e.chargeDamage = e.damage
	}
	e.speed *= moveMul
	e.chargeSpeed *= chargeMul
}

func (w *world) addEliteEnemy(kind enemyKind, pos vec, mod uint8) int {
	if mod == eliteNone || enemySpecFor(kind).isBoss {
		return w.addEnemy(kind, pos)
	}
	id := w.addEnemy(kind, pos)
	// Re-fetch pointer AFTER addEnemy append so we never write into a stale slice.
	e := enemyByID(w, id)
	applyEliteStats(e, mod)
	if e != nil && w.runMods.eliteHPAdd != 0 {
		e.maxHP = max(1, int(math.Round(float64(e.maxHP)*(1+w.runMods.eliteHPAdd))))
		e.hp = e.maxHP
	}
	return id
}

func (w *world) spawnEnemyNowWithElite(kind enemyKind, pos vec, mod uint8) {
	if mod != eliteNone && !enemySpecFor(kind).isBoss {
		w.addEliteEnemy(kind, pos, mod)
		return
	}
	w.addEnemy(kind, pos)
	spec := enemySpecFor(kind)
	if !spec.isBoss {
		return
	}
	w.bossStarted = true
	w.showBanner(spec.name+" 现身", 2.2)
	w.shake = max(w.shake, 8)
	w.events = append(w.events, evBossPhase)
	w.addShockwave(pos, 170, 0.55, fxViolet)
	w.addParticles(pos, fxViolet, 18, 220, 5)
}

// stepBellPriest: ranged support caster that kites between 250..380px and casts
// actBellChant (0.95s telegraph with bronze link lines) to grant nearby minion
// allies a 25% damage-reduction bell membrane plus a 3-bolt slow fan volley.
func (w *world) stepBellPriest(e *enemy, dt float64) {
	if e.action == actBellChant {
		e.actionTimer -= dt
		if e.actionTimer <= 0 {
			w.completeBellChant(e)
		}
		return
	}
	toPlayer := w.player.pos.sub(e.pos)
	d := toPlayer.len()
	if e.cooldown <= 0 && d <= 540 {
		e.action = actBellChant
		e.actionTimer = bellChantWindup
		e.targetPos = e.pos
		e.dir = vec{}
		w.emitPositionalEvent(evWarnCharge, e.pos)
		return
	}

	var move vec
	switch {
	case d < 250:
		if d > 1e-6 {
			move = toPlayer.scale(-1 / d)
		}
	case d > 380:
		move = aimAt(e.pos, w.player.pos, vec{1, 0})
	default:
		move = vec{-toPlayer.y, toPlayer.x}
		if l := move.len(); l > 1e-6 {
			move = move.scale(0.45 / l)
		}
		if e.id%2 == 0 {
			move = move.scale(-1)
		}
	}
	if d > 1e-6 {
		e.dir = toPlayer.scale(1 / d)
	}
	e.pos = w.clampArenaP(e.pos.add(move.scale(e.speed * e.moveScale() * dt)))
}

func (w *world) completeBellChant(priest *enemy) {
	n := len(w.enemies)
	for i := 0; i < n; i++ {
		other := &w.enemies[i]
		if other.hp <= 0 || other.id == priest.id {
			continue
		}
		if enemySpecFor(other.kind).isBoss {
			continue
		}
		if other.pos.sub(priest.pos).len() > bellLinkRange+other.radius {
			continue
		}
		other.bellShieldT = max(other.bellShieldT, bellShieldDuration)
	}
	w.addShockwave(priest.pos, bellLinkRange, 0.42, fxGold)
	w.addParticles(priest.pos, fxGold, 10, 150, 3)
	w.events = append(w.events, evSlow)

	// 3 slow aimed bronze bolts (fan ±0.22 rad) — slow enough to dodge or cut.
	toP := w.player.pos.sub(priest.pos)
	base := math.Atan2(toP.y, toP.x)
	if toP.len() < 1e-6 {
		base = -math.Pi / 2
	}
	for _, off := range [...]float64{-0.22, 0, 0.22} {
		dir := vec{math.Cos(base + off), math.Sin(base + off)}
		origin := priest.pos.add(dir.scale(priest.radius * 0.6))
		w.addProjectileFrom(priest.source(attackBellFan), origin, dir.scale(bellBoltSpeed), 9, priest.shotDamage, 4.5)
	}
	priest.action = actChase
	priest.actionTimer = 0
	priest.cooldown = bellChantCooldown
}

// stepCandlePuppet: rushes the keeper; within trigger range starts actIgnite
// (0.85s locked blast circle via linked hazard with sourceID == e.id). During
// ignite it holds ground, deals no touch damage, can be broken by interrupt,
// and if killed while igniting its linked hazard drops to 0.28s martyrdom fuse.
func (w *world) stepCandlePuppet(e *enemy, dt float64) {
	if e.action == actIgnite {
		e.actionTimer -= dt
		if e.actionTimer <= 0 || !w.hasHazardFrom(e.id) {
			// Explosion itself is resolved by stepHazards on the linked hazard.
			// Sync exit if stun slowed actionTimer behind the hazard fuse too,
			// and grant brief touch grace so explosion + body touch never stack.
			e.action = actChase
			e.actionTimer = 0
			e.cooldown = max(e.cooldown, enemySpecFor(e.kind).baseCooldown)
			e.touchCD = max(e.touchCD, 0.6)
		}
		return
	}
	toPlayer := w.player.pos.sub(e.pos)
	d := toPlayer.len()
	if e.cooldown <= 0 && d <= candleIgniteTriggerRange {
		e.action = actIgnite
		e.actionTimer = candleIgniteFuse
		e.targetPos = e.pos
		e.dir = vec{}
		// Store sourceID = enemyID + 1 (0 reserved for unlinked hazards).
		w.spawnHazardFrom(e.source(attackIgnition), e.pos, candleBlastRadius, candleIgniteFuse, e.shotDamage, e.id+1)
		w.emitPositionalEvent(evWarnCharge, e.pos)
		return
	}
	move := aimAt(e.pos, w.player.pos, vec{1, 0})
	e.pos = w.clampArenaP(e.pos.add(move.scale(e.speed * e.moveScale() * dt)))
}

func (w *world) hasHazardFrom(enemyID int) bool {
	if enemyID < 0 {
		return false
	}
	want := enemyID + 1
	for i := range w.hazards {
		if w.hazards[i].sourceID == want {
			return true
		}
	}
	return false
}

func (w *world) onPuppetKilled(e *enemy) {
	if e.kind != kindCandlePuppet || e.action != actIgnite {
		return
	}
	w.shortenHazardsFromEnemy(e.id, candleMartyrFuse)
	w.addShockwave(e.pos, candleBlastRadius, candleMartyrFuse, fxRed)
}

func (w *world) spawnLampDew(pos vec) {
	if len(w.pickups) >= maxPickups {
		return
	}
	w.pickups = append(w.pickups, pickup{pos: w.clampArenaP(pos), kind: pickupLampDew, life: 20.0})
}

// stepPickups moves lamp dew magnetically toward the keeper and collects it.
// Copies pickup values by index so gainEnergy/popups never touch stale pointers.
func (w *world) stepPickups(dt float64) {
	if len(w.pickups) == 0 {
		return
	}
	n := 0
	collected := false
	pPos := w.player.pos
	for i := range w.pickups {
		p := w.pickups[i]
		p.life -= dt
		if p.life <= 0 {
			continue
		}
		toP := pPos.sub(p.pos)
		dist := toP.len()
		if dist <= pickupMagnetRange && dist > 1e-6 {
			p.pos = p.pos.add(toP.scale((330 * dt) / dist))
		}
		if dist <= playerRadius+14 {
			collected = true
			if p.kind == pickupLampDew {
				missing := max(0, w.player.maxHP-w.player.hp)
				heal := min(missing, pickupHealAmount)
				if heal > 0 {
					w.player.hp += heal
					w.addPopup(p.pos, popupPosText(heal), popCyan)
				} else {
					w.gainEnergy(3)
					w.addPopup(p.pos, "+灯能", popGold)
				}
			}
			continue
		}
		w.pickups[n] = p
		n++
	}
	clear(w.pickups[n:])
	w.pickups = w.pickups[:n]
	if collected {
		w.events = append(w.events, evSlow)
	}
}
