package main

import "math"

// stage5_rift.go implements the stage 5 environment 「潮汐裂隙」. The arena
// periodically marks three deterministic rupture circles around the centre.
// They are ordinary hazards after spawning, so QTE prediction, accessibility
// outlines, replay snapshots and defeat attribution all use the existing path.

const (
	riftPulseInterval = 4.4
	riftPulseFuse     = 0.92
	riftPulseRadius   = 72.0
	riftPulseDamage   = 15
)

func (w *world) stageHasRiftTide() bool {
	return w.stage >= 0 && w.stage < len(stageDefs) && stageDefs[w.stage].riftTide
}

func (w *world) resetRiftTide() {
	w.riftTime = 0
	w.riftCooldown = 2.2
	w.riftAngle = -0.45
}

func (w *world) riftPulsePositions() [3]vec {
	var out [3]vec
	for i := range out {
		angle := w.riftAngle + (float64(i)-1)*0.92
		out[i] = w.clampArenaP(vec{
			arenaCX + 170*math.Cos(angle),
			arenaCY + 108*math.Sin(angle),
		})
	}
	return out
}

// stepTideRift only runs on live fixed steps. It intentionally uses a closed
// deterministic orbit instead of a random draw, so rendering or replay capture
// cannot perturb the combat RNG stream.
func (w *world) stepTideRift(dt float64) {
	if !w.stageHasRiftTide() {
		return
	}
	w.riftTime += dt
	w.riftCooldown = max(0, w.riftCooldown-dt)
	if w.riftCooldown > 0 {
		return
	}
	w.riftCooldown = riftPulseInterval
	w.riftAngle += 1.37
	for _, pos := range w.riftPulsePositions() {
		w.spawnHazardFrom(damageSource{enemy: uint8(kindTideWarden), attack: attackLightning}, pos,
			riftPulseRadius, riftPulseFuse, riftPulseDamage, 0)
		w.emitPositionalEvent(evWarnCharge, pos)
	}
	w.showBanner("潮汐裂隙 · 退开预警圈", 0.95)
}
