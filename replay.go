package main

import (
	"maps"
	"math"
	"math/rand/v2"
	"slices"
)

// maxReplaySteps keeps a long-running practice session bounded while leaving
// enough room for a full ordinary run or a substantial endless session.
const maxReplaySteps = 60 * 60 * 45

// battleReplay stores one fixed-step battle attempt. The start snapshot is
// taken immediately after the first wave is scheduled, so replaying it uses
// the exact random-stream positions and transient rune state of the original
// attempt. It is deliberately session-only and never changes profile schema.
type battleReplay struct {
	start     *world
	inputs    []stepInput
	digests   []uint64
	truncated bool
}

func (r *battleReplay) available() bool {
	return r != nil && r.start != nil && len(r.inputs) > 0
}

func (r *battleReplay) duration() float64 {
	if r == nil {
		return 0
	}
	return float64(len(r.inputs)) * stepTime
}

func cloneReplayPCG(src *rand.PCG, seed1, seed2 uint64) *rand.PCG {
	if src == nil {
		return rand.NewPCG(seed1, seed2)
	}
	data, err := src.MarshalBinary()
	if err != nil {
		return rand.NewPCG(seed1, seed2)
	}
	dst := rand.NewPCG(0, 0)
	if err := dst.UnmarshalBinary(data); err != nil {
		return rand.NewPCG(seed1, seed2)
	}
	return dst
}

func cloneReplayMap(src map[int]struct{}) map[int]struct{} {
	if src == nil {
		return nil
	}
	return maps.Clone(src)
}

// cloneWorldForReplay makes a value-safe world copy. The normal simulation
// keeps pointer-free entities, but projectile hit lists, player hit sets and
// the four random sources need explicit copies to avoid sharing mutable state.
func cloneWorldForReplay(src *world) *world {
	if src == nil {
		return nil
	}
	dst := *src

	dst.rngSource = cloneReplayPCG(src.rngSource, src.seed, src.seed^0xa0761d6478bd642f)
	dst.draftRngSource = cloneReplayPCG(src.draftRngSource, src.seed^0x632be5ab, src.seed^0x85157af5)
	dst.fxRngSource = cloneReplayPCG(src.fxRngSource, src.seed^0x2545f491, src.seed^0x9e3779b9)
	dst.combatRngSource = cloneReplayPCG(src.combatRngSource, src.seed^0x9e3779b97f4a7c15, src.seed^0xd1b54a32d192ed03)
	dst.rng = rand.New(dst.rngSource)
	dst.draftRng = rand.New(dst.draftRngSource)
	dst.fxRng = rand.New(dst.fxRngSource)
	dst.combatRng = rand.New(dst.combatRngSource)

	dst.loadout.skills = slices.Clone(src.loadout.skills)
	dst.player.attackHitEnemies = cloneReplayMap(src.player.attackHitEnemies)
	dst.player.attackHitProjs = cloneReplayMap(src.player.attackHitProjs)

	dst.spawnQueue = slices.Clone(src.spawnQueue)
	dst.pending = slices.Clone(src.pending)
	dst.enemies = slices.Clone(src.enemies)
	dst.projectiles = slices.Clone(src.projectiles)
	for i := range dst.projectiles {
		dst.projectiles[i].hitEnemies = slices.Clone(src.projectiles[i].hitEnemies)
	}
	dst.hazards = slices.Clone(src.hazards)
	dst.pickups = slices.Clone(src.pickups)
	dst.projDead = slices.Clone(src.projDead)
	dst.choices = slices.Clone(src.choices)
	dst.stageSummaries = slices.Clone(src.stageSummaries)
	dst.events = slices.Clone(src.events)

	dst.particles = slices.Clone(src.particles)
	dst.popups = slices.Clone(src.popups)
	dst.shockwaves = slices.Clone(src.shockwaves)
	dst.trails = slices.Clone(src.trails)
	dst.impacts = slices.Clone(src.impacts)
	dst.arcGhosts = slices.Clone(src.arcGhosts)
	dst.bursts = slices.Clone(src.bursts)

	for i := range dst.mech.pendingShots {
		dst.mech.pendingShots[i].hitEnemies = slices.Clone(src.mech.pendingShots[i].hitEnemies)
	}
	return &dst
}

func replayMix(hash, value uint64) uint64 {
	hash ^= value + 0x9e3779b97f4a7c15 + (hash << 6) + (hash >> 2)
	return hash * 0x100000001b3
}

func replayMixInt(hash uint64, value int) uint64 {
	return replayMix(hash, uint64(int64(value)))
}

func replayMixBool(hash uint64, value bool) uint64 {
	if value {
		return replayMix(hash, 1)
	}
	return replayMix(hash, 0)
}

func replayMixFloat(hash uint64, value float64) uint64 {
	return replayMix(hash, math.Float64bits(value))
}

func replayMixVec(hash uint64, value vec) uint64 {
	hash = replayMixFloat(hash, value.x)
	return replayMixFloat(hash, value.y)
}

func replayMixProjectile(hash uint64, pr projectile) uint64 {
	hash = replayMixInt(hash, pr.id)
	hash = replayMixVec(hash, pr.pos)
	hash = replayMixVec(hash, pr.prev)
	hash = replayMixVec(hash, pr.vel)
	hash = replayMixFloat(hash, pr.radius)
	hash = replayMixInt(hash, pr.damage)
	hash = replayMixFloat(hash, pr.life)
	hash = replayMixFloat(hash, pr.age)
	hash = replayMixBool(hash, pr.friendly)
	hash = replayMixInt(hash, int(pr.shape))
	hash = replayMixInt(hash, pr.pierce)
	hash = replayMixInt(hash, len(pr.hitEnemies))
	for _, id := range pr.hitEnemies {
		hash = replayMixInt(hash, id)
	}
	return hash
}

func replayMixEnemy(hash uint64, e enemy) uint64 {
	hash = replayMixInt(hash, e.id)
	hash = replayMixInt(hash, int(e.kind))
	hash = replayMixVec(hash, e.pos)
	hash = replayMixVec(hash, e.prev)
	hash = replayMixInt(hash, e.hp)
	hash = replayMixInt(hash, e.maxHP)
	hash = replayMixFloat(hash, e.speed)
	hash = replayMixFloat(hash, e.chargeSpeed)
	hash = replayMixInt(hash, e.damage)
	hash = replayMixInt(hash, e.shotDamage)
	hash = replayMixInt(hash, e.chargeDamage)
	hash = replayMixInt(hash, int(e.action))
	hash = replayMixFloat(hash, e.actionTimer)
	hash = replayMixFloat(hash, e.windupDur)
	hash = replayMixFloat(hash, e.cooldown)
	hash = replayMixFloat(hash, e.touchCD)
	hash = replayMixFloat(hash, e.stun)
	hash = replayMixFloat(hash, e.chargeTime)
	hash = replayMixFloat(hash, e.guardBreak)
	hash = replayMixFloat(hash, e.bellShieldT)
	hash = replayMixInt(hash, int(e.elite))
	hash = replayMixFloat(hash, e.slowT)
	hash = replayMixFloat(hash, e.slowDur)
	hash = replayMixFloat(hash, e.slowStrength)
	hash = replayMixInt(hash, e.phase)
	hash = replayMixInt(hash, e.lastUltSparkCast)
	hash = replayMixVec(hash, e.dir)
	hash = replayMixVec(hash, e.targetPos)
	hash = replayMixBool(hash, e.chargeHit)
	hash = replayMixFloat(hash, e.ringOffset)
	hash = replayMixFloat(hash, e.fanCD)
	hash = replayMixFloat(hash, e.chargeCD)
	hash = replayMixFloat(hash, e.ringCD)
	hash = replayMixFloat(hash, e.summonCD)
	hash = replayMixFloat(hash, e.spiralSecondTimer)
	hash = replayMixFloat(hash, e.spiralSecondAngle)
	hash = replayMixVec(hash, e.knockDir)
	hash = replayMixFloat(hash, e.knockLeft)
	hash = replayMixFloat(hash, e.knockTime)
	return hash
}

// replayDigest covers the observable simulation state that matters for a
// replay. It intentionally excludes presentation-only particles and popups,
// while including enemies, projectiles, hazards, pickups, player resources and
// wave counters so a random-stream or input divergence stops immediately.
func replayDigest(w *world) uint64 {
	if w == nil {
		return 0
	}
	hash := uint64(0xcbf29ce484222325)
	hash = replayMixInt(hash, int(w.state))
	hash = replayMixBool(hash, w.paused)
	hash = replayMixInt(hash, w.stage)
	hash = replayMixInt(hash, w.wave)
	hash = replayMixInt(hash, int(w.route))
	hash = replayMixInt(hash, int(w.encounter))
	hash = replayMixFloat(hash, w.waveBreak)
	hash = replayMixFloat(hash, w.spawnCooldown)
	hash = replayMixFloat(hash, w.spawnAngle)
	hash = replayMixVec(hash, w.player.pos)
	hash = replayMixVec(hash, w.player.prev)
	hash = replayMixVec(hash, w.player.facing)
	hash = replayMixInt(hash, w.player.hp)
	hash = replayMixInt(hash, w.player.maxHP)
	hash = replayMixFloat(hash, w.player.attackTimer)
	hash = replayMixFloat(hash, w.player.attackElapsed)
	hash = replayMixInt(hash, w.player.attackStep)
	hash = replayMixInt(hash, w.player.comboIndex)
	hash = replayMixFloat(hash, w.player.dashTimer)
	hash = replayMixFloat(hash, w.player.dashCooldown)
	hash = replayMixFloat(hash, w.player.dashInvuln)
	hash = replayMixFloat(hash, w.player.invuln)
	hash = replayMixInt(hash, w.player.energy)
	hash = replayMixFloat(hash, w.runTime)
	hash = replayMixFloat(hash, w.stageTime)
	hash = replayMixInt(hash, w.kills)
	hash = replayMixInt(hash, w.stageKills)
	hash = replayMixInt(hash, w.runQtes)
	hash = replayMixInt(hash, w.runHits)
	hash = replayMixInt(hash, w.nextEnemyID)
	hash = replayMixInt(hash, w.nextProjID)
	hash = replayMixInt(hash, len(w.spawnQueue))
	for _, kind := range w.spawnQueue {
		hash = replayMixInt(hash, int(kind))
	}
	hash = replayMixInt(hash, len(w.pending))
	for _, spawn := range w.pending {
		hash = replayMixInt(hash, int(spawn.kind))
		hash = replayMixVec(hash, spawn.pos)
		hash = replayMixFloat(hash, spawn.timer)
		hash = replayMixInt(hash, int(spawn.elite))
	}
	hash = replayMixInt(hash, len(w.enemies))
	for _, enemy := range w.enemies {
		hash = replayMixEnemy(hash, enemy)
	}
	hash = replayMixInt(hash, len(w.projectiles))
	for _, projectile := range w.projectiles {
		hash = replayMixProjectile(hash, projectile)
	}
	hash = replayMixInt(hash, len(w.hazards))
	for _, hazard := range w.hazards {
		hash = replayMixVec(hash, hazard.pos)
		hash = replayMixFloat(hash, hazard.radius)
		hash = replayMixFloat(hash, hazard.fuse)
		hash = replayMixFloat(hash, hazard.maxFuse)
		hash = replayMixInt(hash, hazard.damage)
		hash = replayMixInt(hash, int(hazard.source.attack))
		hash = replayMixInt(hash, hazard.sourceID)
	}
	hash = replayMixInt(hash, len(w.pickups))
	for _, pickup := range w.pickups {
		hash = replayMixVec(hash, pickup.pos)
		hash = replayMixInt(hash, int(pickup.kind))
		hash = replayMixFloat(hash, pickup.life)
	}
	return hash
}

func (g *nightGame) resetReplayCapture() {
	if g.replayActive || g.w == nil || g.w.state != stateBattle {
		return
	}
	capacity := min(maxReplaySteps, 60*60*8)
	g.replayCapture = &battleReplay{
		start:   cloneWorldForReplay(g.w),
		inputs:  make([]stepInput, 0, capacity),
		digests: make([]uint64, 0, capacity),
	}
}

func (g *nightGame) ensureReplayCapture() {
	if g.replayCapture == nil && !g.replayActive && g.w != nil && g.w.state == stateBattle {
		g.resetReplayCapture()
	}
}

func (g *nightGame) captureReplayStep(in stepInput) {
	if g.replayActive || g.replayCapture == nil {
		return
	}
	if len(g.replayCapture.inputs) >= maxReplaySteps {
		g.replayCapture.truncated = true
		return
	}
	g.replayCapture.inputs = append(g.replayCapture.inputs, in)
	g.replayCapture.digests = append(g.replayCapture.digests, replayDigest(g.w))
}

func (g *nightGame) replayAvailable() bool {
	return g.replayCapture.available()
}
