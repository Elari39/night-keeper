package main

import "math"

type hazard struct {
	pos      vec
	radius   float64
	fuse     float64
	maxFuse  float64
	damage   int
	sourceID int // 0 = unlinked ground rune; >0 = linked enemy id (e.g. 阴烛傀引燃)
}

func (w *world) spawnHazard(pos vec, radius, fuse float64, damage int) {
	w.spawnHazardFrom(pos, radius, fuse, damage, 0)
}

func (w *world) spawnHazardFrom(pos vec, radius, fuse float64, damage int, sourceID int) {
	w.hazards = append(w.hazards, hazard{
		pos: pos, radius: radius, fuse: fuse, maxFuse: fuse, damage: damage, sourceID: sourceID,
	})
	w.addShockwave(pos, radius, fuse, fxViolet)
}

// Hazard sourceID encoding: hazard.sourceID == 0 means UNLINKED ground rune;
// a hazard linked to enemy id E stores sourceID == E+1. Enemy IDs legitimately
// start at 0, so storing raw E would collide enemy 0 with the unlinked sentinel
// (which previously made an enemy-0 puppet's ignition uncancellable).

// cancelHazardsFromEnemy removes un-exploded hazards linked to enemyID so
// interrupting a telegraph never leaves phantom explosions or QTE cues.
func (w *world) cancelHazardsFromEnemy(enemyID int) {
	if enemyID < 0 || len(w.hazards) == 0 {
		return
	}
	want := enemyID + 1
	n := 0
	for i := range w.hazards {
		if w.hazards[i].sourceID == want {
			continue
		}
		w.hazards[n] = w.hazards[i]
		n++
	}
	clear(w.hazards[n:])
	w.hazards = w.hazards[:n]
}

// shortenHazardsFromEnemy clamps remaining fuse of hazards linked to enemyID
// (used by 阴烛傀 dying mid-ignite for its single short martyrdom blast).
func (w *world) shortenHazardsFromEnemy(enemyID int, fuse float64) {
	if enemyID < 0 {
		return
	}
	want := enemyID + 1
	for i := range w.hazards {
		if w.hazards[i].sourceID == want {
			w.hazards[i].fuse = min(w.hazards[i].fuse, fuse)
			w.hazards[i].maxFuse = min(w.hazards[i].maxFuse, fuse)
		}
	}
}

func (w *world) stepHazards(dt float64) {
	n := 0
	for i := range w.hazards {
		h := w.hazards[i]
		h.fuse -= dt
		if h.fuse > 0 {
			w.hazards[n] = h
			n++
			continue
		}
		w.addShockwave(h.pos, h.radius, 0.28, fxViolet)
		w.addParticles(h.pos, fxViolet, 18, 260, 4.2)
		w.addSparks(h.pos, vec{1, 0}, fxGold, 10, 520, math.Pi, 24)
		w.emitPositionalEvent(evWarnBlast, h.pos)
		w.shake = max(w.shake, 8)
		if h.pos.sub(w.player.pos).len() <= h.radius+playerRadius {
			w.hurtPlayer(h.damage, h.pos)
		}
		if w.state != stateBattle {
			clear(w.hazards[n:])
			w.hazards = w.hazards[:n]
			return
		}
	}
	clear(w.hazards[n:])
	w.hazards = w.hazards[:n]
}

// segmentCircleFirst reports the first fraction t in [0,1] where the segment
// from->to is inside the circle. It returns false when the segment misses.
func segmentCircleFirst(from, to, center vec, radius float64) (float64, bool) {
	d := to.sub(from)
	f := from.sub(center)
	c := f.dot(f) - radius*radius
	if c <= 0 {
		return 0, true
	}
	a := d.dot(d)
	if a < 1e-12 {
		return 0, false
	}
	b := f.dot(d)
	disc := b*b - a*c
	if disc < 0 {
		return 0, false
	}
	t := (-b - math.Sqrt(disc)) / a
	if t >= 0 && t <= 1 {
		return t, true
	}
	return 0, false
}

func (w *world) wardenBashHits(e *enemy, at vec) bool {
	d := at.sub(e.pos)
	dist := d.len()
	if dist > 110+e.radius {
		return false
	}
	if e.dir.len() < 1e-9 {
		return false
	}
	if dist < 1e-9 {
		return true
	}
	return e.dir.dot(d.norm()) >= math.Cos(math.Pi/3)
}

// qteThreatWithin reports whether a telegraph, hazard or bullet would hit the
// stationary keeper within window seconds if no dash were taken. The keeper's
// existing non-dash invulnerability is checked by the caller separately.
func (w *world) qteThreatWithin(window float64) bool {
	_, ok := w.qteThreatTime(window)
	return ok
}

func (w *world) qteThreatTime(window float64) (float64, bool) {
	if window <= 0 {
		return 0, false
	}
	best := window
	found := false
	note := func(t float64) {
		if t >= 0 && t <= best {
			if !found || t < best {
				best = t
				found = true
			}
		}
	}
	p := w.player.pos

	// Enemy bullets currently in the air.
	for i := range w.projectiles {
		pr := &w.projectiles[i]
		if pr.friendly {
			continue
		}
		horizon := min(window, pr.life)
		if horizon <= 0 {
			continue
		}
		start := pr.pos
		end := pr.pos.add(pr.vel.scale(horizon))
		if t, ok := segmentCircleFirst(start, end, p, pr.radius+playerRadius); ok {
			note(t * horizon)
		}
	}

	// Delayed ground runes.
	for i := range w.hazards {
		h := &w.hazards[i]
		if h.fuse > 0 && h.fuse <= window && h.pos.sub(p).len() <= h.radius+playerRadius {
			note(h.fuse)
		}
	}

	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 || e.stun > 0 {
			continue
		}
		spec := enemySpecFor(e.kind)
		if spec.chargeThreat &&
			(e.action == actTelegraph || e.action == actCharge) && !e.chargeHit {
			var windup, moveTime float64
			var start vec
			if e.action == actTelegraph {
				windup = max(0, e.actionTimer)
				if windup > window {
					continue
				}
				moveTime = min(e.chargeTime, window-windup)
				start = e.pos
			} else {
				moveTime = min(window, max(0, e.actionTimer))
				start = e.pos
			}
			if moveTime <= 0 || e.dir.len() < 1e-9 {
				continue
			}
			end := start.add(e.dir.scale(e.chargeSpeed * moveTime))
			if t, ok := segmentCircleFirst(start, end, p, e.radius+playerRadius); ok {
				note(windup + t*moveTime)
			}
			continue
		}
		if spec.isBoss {
			// Fan and ring telegraphs have not fired yet: model each bullet as
			// spawning at tFire = actionTimer from now along its locked ray,
			// and only report it if it would hit within the remaining window.
			tFire := max(0, e.actionTimer)
			flightWindow := window - tFire
			if flightWindow > 0 {
				switch e.action {
				case actFanWindup:
					d := e.dir.norm()
					if d.len() < 1e-6 {
						d = aimAt(e.pos, p, vec{-1, 0})
					}
					origin := e.pos.add(d.scale(e.radius * 0.65))
					dirs := bossFanDirections(d, e.phase)
					count := 5
					if e.phase >= 2 {
						count = 7
					}
					for i := 0; i < count; i++ {
						end := origin.add(dirs[i].scale(175 * w.enemyShotSpeedMul() * flightWindow))
						if t, ok := segmentCircleFirst(origin, end, p, 11+playerRadius); ok {
							note(tFire + t*flightWindow)
						}
					}
				case actRingWindup:
					for i := range 10 {
						ang := e.ringOffset + float64(i)*2*math.Pi/10
						v := vec{math.Cos(ang), math.Sin(ang)}
						origin := e.pos.add(v.scale(e.radius * 0.5))
						end := origin.add(v.scale(150 * w.enemyShotSpeedMul() * flightWindow))
						if t, ok := segmentCircleFirst(origin, end, p, 11+playerRadius); ok {
							note(tFire + t*flightWindow)
						}
					}
				case actSpiralWindup:
					for i := 0; i < xuanmingSpiralCount; i++ {
						ang := e.ringOffset + float64(i)*2*math.Pi/float64(xuanmingSpiralCount)
						v := vec{math.Cos(ang), math.Sin(ang)}
						origin := e.pos.add(v.scale(e.radius * 0.5))
						end := origin.add(v.scale(xuanmingRingSpeed * w.enemyShotSpeedMul() * flightWindow))
						if t, ok := segmentCircleFirst(origin, end, p, 11+playerRadius); ok {
							note(tFire + t*flightWindow)
						}
					}
				}
			}
		}
		if spec.hasGuard {
			if e.action == actTelegraph && e.actionTimer <= window && w.wardenBashHits(e, p) {
				note(max(0, e.actionTimer))
			} else if e.action == actBash && !e.chargeHit && w.wardenBashHits(e, p) {
				note(0)
			}
		}
	}

	// Pending offset second-wave spiral rays on bosses: predict independently of
	// the boss's current action state so wave 2 is never missed after `continue`.
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 || e.spiralSecondTimer <= 0 || e.action == actPhaseShift {
			continue
		}
		tFire := e.spiralSecondTimer
		flightWindow := window - tFire
		if flightWindow <= 0 {
			continue
		}
		for k := 0; k < xuanmingSpiralCount; k++ {
			ang := e.spiralSecondAngle + float64(k)*2*math.Pi/float64(xuanmingSpiralCount)
			v := vec{math.Cos(ang), math.Sin(ang)}
			origin := e.pos.add(v.scale(e.radius * 0.5))
			end := origin.add(v.scale(xuanmingRingSpeed * w.enemyShotSpeedMul() * flightWindow))
			if t, ok := segmentCircleFirst(origin, end, p, 11+playerRadius); ok {
				note(tFire + t*flightWindow)
			}
		}
	}
	return best, found
}

// triggerQTE applies the perfect-dodge slow field at the keeper's current
// position. It is called once when the dash starts, before the dash moves.
func (w *world) triggerQTE() {
	p := &w.player
	s := w.stats()
	w.stageQtes++
	w.runQtes++
	if s.resonances&tagQTE != 0 {
		w.mech.dodgeReady = true
	}
	w.qteFlash = max(w.qteFlash, 0.35)
	w.lastSlowDur = s.slowDuration
	w.lastSlowAmount = s.slowStrength
	w.showBanner("完美闪避 · 迟滞", 0.9)

	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 || e.pos.sub(p.pos).len() > qteRadius {
			continue
		}
		strength := s.slowStrength
		if enemySpecFor(e.kind).isBoss {
			strength = s.bossSlowStrength
		}
		w.applySlow(e, s.slowDuration, strength)
	}

	w.addShockwave(p.pos, qteRadius, 0.52, fxCyan)
	w.addShockwave(p.pos, qteRadius*0.62, 0.32, fxCream)
	w.addBurstFX(p.pos, qteRadius*0.4, 0.42, fxCyan)
	w.addParticles(p.pos, fxCyan, 18, 260, 4.2)
	w.addSparks(p.pos, vec{1, 0}, fxCyan, 14, 560, math.Pi, 26)
	w.addPopup(vec{p.pos.x, p.pos.y - 64}, "完美闪避！", popCyan)
	w.events = append(w.events, evQte, evSlow)
	w.shake = max(w.shake, 7)
	w.beginHitstop(2)
	w.triggerRuneQTEHooks()
}

func (w *world) applySlow(e *enemy, duration, strength float64) {
	if duration <= 0 || strength <= 0 {
		return
	}
	if e.slowT <= 0 {
		e.slowT = duration
		e.slowDur = duration
		e.slowStrength = strength
		return
	}
	// Refreshing never weakens an active slow: keep the stronger strength and
	// the longer total/remaining duration.
	e.slowT = max(e.slowT, duration)
	e.slowDur = max(e.slowDur, duration)
	e.slowStrength = max(e.slowStrength, strength)
}

func (w *world) qteFlashAlpha() float64 {
	return math.Min(1, w.qteFlash/0.35)
}
