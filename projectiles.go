package main

import "math"

type projectileShape int

const (
	projEnemyOrb projectileShape = iota
	projArrow
	projBolt
	projOrb
	projChakram
	projSunArrow
	projStar
	// projSwordWave is appended after projStar so legacy shape IDs never shift.
	// 剑澜刀波 uses a crescent blade wave silhouette instead of a bow arrow.
	projSwordWave
)

// projectile is shared by enemy bullets and the keeper's weapons. Friendly
// shots use hitEnemies to avoid hitting one target twice per pass; returning
// chakrams clear that list at the turn so they can hit again on the way back.
// A projectile only ever marks a handful of targets, so a slice scanned
// linearly beats a map in both allocations and speed.
type projectile struct {
	id             int
	pos, prev, vel vec
	radius         float64
	damage         int
	life           float64
	age            float64
	friendly       bool
	evolved        bool
	source         damageSource
	shape          projectileShape
	pierce         int // extra enemy bodies pierced after the first hit (-1 = unlimited; crossbow 2 hits up to 3 enemies)
	// cutBudget controls how many enemy bullets this friendly shot can erase:
	//   0  -> ordinary trade: cuts one bullet and expires (damage 1-for-1).
	//  >0  -> cuts up to cutBudget bullets, then expires (sun arrow = 8).
	//  <0  -> keeps flying while erasing bullets without a per-bullet count limit.
	// Energy is never granted on cuts unless gainEnergy is true.
	cutBudget    int
	hitEnemies   []int
	knock, stun  float64
	interrupt    bool
	splashRadius float64
	splashFrac   float64
	gainEnergy   bool
	homing       bool
	homingRange  float64 // 0 uses the default staff search radius (900)
	turnRate     float64
	outTimer     float64
	returning    bool
	crit         bool
	// primary marks direct main-weapon shots (not ultimates or rune procs), so
	// on-crit / high-HP rune hooks only fire for real primary hits. noProc marks
	// mechanic-generated shots that must never chain-proc or refund kill energy.
	primary bool
	noProc  bool
	// ultCast tags ultimate hits with the cast serial for 续焰 (0 = non-ult).
	ultCast int
}

// addFriendlyProjectile appends a friendly shot to the world's slice. It does
// not return a pointer into w.projectiles, which a later append can reallocate.
func (w *world) addFriendlyProjectile(p projectile) {
	w.nextProjID++
	p.id = w.nextProjID
	p.friendly = true
	p.prev = p.pos
	// Reserve enough capacity for every plausible target in one pass (live
	// enemy count including boss adds and paperlets stays well under 64), so
	// piercing projectiles never grow hitEnemies inside stepProjectiles.
	if p.hitEnemies == nil {
		p.hitEnemies = make([]int, 0, 64)
	}
	w.projectiles = append(w.projectiles, p)
}

// hasHit reports whether this projectile already damaged the enemy with the
// given id during its current pass.
func (pr *projectile) hasHit(enemyID int) bool {
	for _, id := range pr.hitEnemies {
		if id == enemyID {
			return true
		}
	}
	return false
}

// markHit records an enemy id as damaged during the current pass.
func (pr *projectile) markHit(enemyID int) {
	pr.hitEnemies = append(pr.hitEnemies, enemyID)
}

func turnToward(v, desired vec, maxAngle float64) vec {
	speed := v.len()
	if speed < 1e-9 || desired.len() < 1e-9 || maxAngle <= 0 {
		return v
	}
	a := math.Atan2(v.y, v.x)
	b := math.Atan2(desired.y, desired.x)
	d := math.Mod(b-a+3*math.Pi, 2*math.Pi) - math.Pi
	d = max(-maxAngle, min(maxAngle, d))
	ang := a + d
	return vec{math.Cos(ang) * speed, math.Sin(ang) * speed}
}

func (w *world) stepProjectiles(dt float64) {
	// 1. Advance and expire every projectile.
	n := 0
	for i := range w.projectiles {
		pr := w.projectiles[i]
		pr.prev = pr.pos
		pr.age += dt
		pr.life -= dt
		if pr.friendly && pr.homing && !pr.returning {
			searchRange := pr.homingRange
			if searchRange <= 0 {
				searchRange = 900
			}
			if at, ok := w.nearestEnemy(pr.pos, searchRange); ok {
				pr.vel = turnToward(pr.vel, aimAt(pr.pos, at, pr.vel), pr.turnRate*dt)
			}
		}
		if pr.friendly && pr.shape == projChakram {
			if !pr.returning {
				pr.outTimer -= dt
				if pr.outTimer <= 0 {
					pr.returning = true
					if pr.evolved {
						pr.radius *= 1 + returnBonus
						pr.damage = int(math.Round(float64(pr.damage) * (1 + returnBonus)))
					}
					pr.hitEnemies = pr.hitEnemies[:0]
					pr.life = max(pr.life, 1.1)
				}
			} else {
				toPlayer := w.player.pos.sub(pr.pos)
				if toPlayer.len() <= 26 {
					continue
				}
				pr.vel = toPlayer.norm().scale(620)
			}
		}
		pr.pos = pr.pos.add(pr.vel.scale(dt))
		if pr.life <= 0 || !w.insideArenaP(pr.pos) {
			continue
		}
		w.projectiles[n] = pr
		n++
	}
	clear(w.projectiles[n:])
	w.projectiles = w.projectiles[:n]
	if len(w.projectiles) == 0 {
		return
	}

	// Reuse the per-world dead buffer across frames. Each frame needs a fresh
	// all-false prefix of exactly len(w.projectiles).
	if cap(w.projDead) < len(w.projectiles) {
		w.projDead = make([]bool, len(w.projectiles))
	} else {
		w.projDead = w.projDead[:len(w.projectiles)]
		clear(w.projDead)
	}
	dead := w.projDead

	// 2. Primary shots trade 1-for-1 unless evolved bolts have a cut budget.
	// Ultimates (gainEnergy=false) never refund energy.
	for i := range w.projectiles {
		f := &w.projectiles[i]
		if !f.friendly || dead[i] {
			continue
		}
		for j := range w.projectiles {
			e := &w.projectiles[j]
			if e.friendly || dead[j] || dead[i] {
				continue
			}
			if f.pos.sub(e.pos).len() < f.radius+e.radius {
				dead[j] = true
				at := lerpVec(f.pos, e.pos, 0.5)
				if f.gainEnergy {
					w.gainEnergy(energyPerCut)
					if f.primary {
						w.refundDashOnCut()
					}
				}
				w.events = append(w.events, evCut)
				w.addSparks(at, vec{0.3, -1}, fxCyan, 5, 360, 0.8, 16)
				w.addImpact(at, vec{0.2, -1}, false, fxCyan)
				if f.cutBudget == 0 {
					dead[i] = true
					break
				}
				if f.cutBudget > 0 {
					f.cutBudget--
					if f.cutBudget == 0 {
						dead[i] = true
						break
					}
				}
			}
		}
	}

	// 3. Enemy bullets hurt the keeper.
	for i := range w.projectiles {
		pr := &w.projectiles[i]
		if pr.friendly || dead[i] {
			continue
		}
		if pr.pos.sub(w.player.pos).len() < pr.radius+playerRadius {
			if w.hurtPlayerFrom(pr.damage, pr.pos, pr.source) {
				dead[i] = true
				w.addParticles(pr.pos, fxViolet, 4, 130, 3)
			}
		}
		// 白露月护 can trigger inside hurtPlayerFrom. Mark bullets in dead[] WITHOUT
		// shrinking w.projectiles here so `pr` and `dead` indices stay valid.
		if w.mech.bailuClearPending {
			for j := range w.projectiles {
				if !w.projectiles[j].friendly &&
					w.projectiles[j].pos.sub(w.player.pos).len() <= bailuClearRadius+w.projectiles[j].radius {
					dead[j] = true
				}
			}
			w.mech.bailuClearPending = false
			w.addShockwave(w.player.pos, bailuClearRadius, 0.4, fxCream)
		}
		if w.state != stateBattle {
			break
		}
	}

	// 4. Friendly shots hit enemies, pierce, splash or boomerang back.
	if w.state == stateBattle {
		for i := range w.projectiles {
			if dead[i] || !w.projectiles[i].friendly {
				continue
			}
			w.resolveFriendlyProjectile(i, dead)
			if w.state != stateBattle {
				break
			}
		}
	}

	n = 0
	for i := range w.projectiles {
		if !dead[i] {
			w.projectiles[n] = w.projectiles[i]
			n++
		}
	}
	clear(w.projectiles[n:])
	w.projectiles = w.projectiles[:n]
}

func (w *world) resolveFriendlyProjectile(index int, dead []bool) {
	pr := &w.projectiles[index]
	for ei := 0; ei < len(w.enemies); ei++ {
		if dead[index] {
			return
		}
		e := &w.enemies[ei]
		if e.hp <= 0 {
			continue
		}
		if pr.hasHit(e.id) {
			continue
		}
		if pr.pos.sub(e.pos).len() >= pr.radius+e.radius {
			continue
		}
		pr.markHit(e.id)
		dir := aimAt(w.player.pos, e.pos, pr.vel.norm())
		center := e.pos
		dmg := pr.damage
		primary := pr.primary
		if primary {
			if lv := w.levels[upPierceCrit]; lv > 0 && e.hp*2 > e.maxHP {
				dmg = max(1, int(math.Round(float64(dmg)*pierceCritHighHPMul(lv))))
			}
		}
		splashRadius := pr.splashRadius
		splashDamage := max(1, int(math.Round(float64(dmg)*pr.splashFrac)))
		fxKind := projectileHitFXKind(pr)
		w.hitEnemyWithFeedback(e, dmg, dir, pr.knock, pr.stun, pr.interrupt, pr.gainEnergy, hitFeedback{
			crit:        pr.crit,
			primary:     primary,
			noProc:      pr.noProc,
			bypassGuard: primary && pr.crit && w.levels[upPierceCrit] > 0,
			ultCast:     pr.ultCast,
			fxKind:      fxKind,
		})
		// Rhythm (hitstop/shake) stays exactly where legacy projectileImpactFX had it,
		// while visual sparks/impacts are unified in hitEnemyWithFeedback.
		w.projectileImpactRhythm(pr.shape)
		if splashRadius > 0 {
			for si := 0; si < len(w.enemies); si++ {
				other := &w.enemies[si]
				if other.hp <= 0 || other.pos.sub(center).len() > splashRadius+other.radius {
					continue
				}
				if pr.hasHit(other.id) {
					continue
				}
				pr.markHit(other.id)
				sdir := aimAt(center, other.pos, dir)
				w.hitEnemyWithFeedback(other, splashDamage, sdir, 40, 0.10, false, false, hitFeedback{
					fxKind: hitFXStaff, splashSub: true, noProc: false,
				})
			}
			// Ground wave uses the real splashRadius (燎天 evolution enlarges both).
			w.addPlayerWave(center, splashRadius, 0.26, fxViolet, true, 2)
		}
		if pr.pierce >= 0 {
			if pr.pierce == 0 {
				dead[index] = true
				return
			}
			pr.pierce--
		}
	}
}

// projectileHitFXKind maps a friendly projectile to its weapon hit palette.
// Star projectiles are separated by role (ultimate star-ring, homing starling
// passive, star-splash rune) so they never share an indistinguishable look.
func projectileHitFXKind(pr *projectile) hitFXKind {
	switch pr.shape {
	case projArrow:
		return hitFXBow
	case projBolt:
		return hitFXCrossbow
	case projOrb:
		return hitFXStaff
	case projChakram:
		if pr.returning {
			return hitFXChakramReturn
		}
		return hitFXChakramOut
	case projSunArrow:
		return hitFXSunArrow
	case projStar:
		if pr.ultCast != 0 {
			return hitFXStarRing
		}
		if pr.homing {
			return hitFXStarling
		}
		return hitFXStarSplash
	case projSwordWave:
		return hitFXSwordWave
	default:
		return hitFXGeneric
	}
}

// projectileImpactRhythm preserves the exact hitstop and shake pulses that used
// to live in projectileImpactFX for crossbow bolts and piercing sun arrows.
// Ordinary bow/staff/chakram hits intentionally keep zero global hitstop.
func (w *world) projectileImpactRhythm(shape projectileShape) {
	switch shape {
	case projSunArrow:
		w.beginHitstop(2)
		w.shake = max(w.shake, 8)
	case projBolt:
		w.beginHitstop(2)
		w.shake = max(w.shake, 5)
	}
}
