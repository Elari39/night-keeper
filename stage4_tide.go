package main

import "math"

// stage4_tide.go implements the stage 4 environmental mechanic 「灯潮明晦」:
// a slowly drifting warm-gold safe lantern zone over the lamp-tomb floor.
// Standing inside grants +15% main-weapon damage (applied in rollPrimaryDamage,
// outside statsCacheKey) and trickles ~4 lantern energy/second via gainEnergy.
// Standing OUTSIDE never deals damage or applies slow — pure positional bonus.

const (
	lampTideRadius       = 145.0
	lampTideOrbitRX      = 195.0
	lampTideOrbitRY      = 108.0
	lampTidePeriod       = 26.0 // seconds for one full drift loop
	lampTideDmgBonus     = 1.15
	lampTideEnergyPerSec = 4.0
)

func (w *world) stageHasLampTide() bool {
	return w.stage >= 0 && w.stage < len(stageDefs) && stageDefs[w.stage].lampTide
}

func (w *world) resetLampTide() {
	w.tideTime = 0
	w.tideEnergyAcc = 0
	// Initial position is right of player spawn so the warm zone is visible at once.
	w.tidePos = w.computeTidePos(0)
}

func (w *world) computeTidePos(t float64) vec {
	// Smooth closed Lissajous-like loop (start angle -0.75 rad to sit near arena right-centre).
	ang := -0.75 + 2*math.Pi*(t/lampTidePeriod)
	cx, cy := arenaCX, arenaCY
	if w.stage >= 0 && w.stage < len(stageDefs) {
		// Stage 4 has lampTide; keep loop centred slightly below geometric centre.
		cy += 14
	}
	return vec{
		cx + lampTideOrbitRX*math.Cos(ang),
		cy + lampTideOrbitRY*math.Sin(ang),
	}
}

func (w *world) inLampTide() bool {
	if !w.stageHasLampTide() {
		return false
	}
	return w.player.pos.sub(w.tidePos).len() <= lampTideRadius
}

// stepLampTide runs on the live simulation path in Step (paused / hitstop never
// advance it). Adds fractional energy through gainEnergy (safe deferred queue).
func (w *world) stepLampTide(dt float64) {
	if !w.stageHasLampTide() {
		return
	}
	w.tideTime += dt
	w.tidePos = w.computeTidePos(w.tideTime)
	w.tideEnergyAcc += lampTideEnergyPerSec * dt
	// Only gain trickle energy when the keeper actually stands inside the warm zone.
	if !w.inLampTide() {
		// Keep fractional accumulator small outside zone so re-entry doesn't burst.
		if w.tideEnergyAcc > 0.99 {
			w.tideEnergyAcc = 0.5
		}
		return
	}
	if w.tideEnergyAcc >= 1 {
		whole := int(w.tideEnergyAcc)
		w.tideEnergyAcc -= float64(whole)
		w.gainEnergy(whole)
	}
}
