package main

import (
	"math"
	"testing"
)

// benchBattleWorld builds a busy deterministic battle scene for simulation
// benchmarks: several sturdy enemies in the keeper's reach, a spread of
// friendly shots mid-flight and a few hostile orbs. It deliberately avoids
// repeating StartRun so the whole setup happens outside the timed region.
func benchBattleWorld(seed uint64) *world {
	w := newWorld(seed)
	w.EnterSetup()
	w.loadout = defaultLoadout()
	if !w.StartRun() {
		panic("benchBattleWorld: StartRun rejected the default loadout")
	}
	w.BeginBattle()
	w.clearBattlefield()
	w.stage = 0
	w.wave = 2
	w.waveBreak = 1e9
	w.player.pos = vec{560, 480}
	w.player.prev = w.player.pos
	w.player.hp = 1 << 30
	w.player.maxHP = w.player.hp
	w.player.energy = 100
	for _, off := range []vec{{70, -26}, {86, 24}, {40, 66}, {-52, 58}, {30, -70}} {
		id := w.addEnemy(kindMist, w.player.pos.add(off))
		if e := enemyByID(w, id); e != nil {
			e.hp = 1 << 24
			e.action = actRest
			e.actionTimer = 999
		}
	}
	for i := range 12 {
		ang := float64(i) * 0.52
		pos := vec{300 + 40*float64(i), 300 + 200*float64(i%3)}
		vel := vec{40 * math.Cos(ang), 40 * math.Sin(ang)}
		if i%2 == 0 {
			w.addFriendlyProjectile(projectile{
				pos: pos, vel: vel, radius: 18, damage: 12, life: 2.0,
				shape: projStar, pierce: -1,
			})
		} else {
			w.projectiles = append(w.projectiles, projectile{
				pos: pos, vel: vel, radius: 10, damage: 8, life: 2.0, shape: projEnemyOrb,
			})
		}
	}
	return w
}

// BenchmarkBattleStep times WARM consecutive 60 Hz simulation steps on a
// populated battlefield. Unlike the old benchmark (which rebuilt a whole world
// every 1 step and measured cold slice growth), each timed window runs 120
// continuous steps on one world; world rebuild happens outside StopTimer every
// 120 steps so construction cost is amortized below noise.
func BenchmarkBattleStep(b *testing.B) {
	in := stepInput{move: vec{0.15, 0}, attackHeld: true, attackDir: vec{1, -0.2}}
	const chunk = 120
	b.ReportAllocs()
	for done := 0; done < b.N; {
		b.StopTimer()
		w := benchBattleWorld(41)
		// Keep the keeper alive across chunks so steps exercise combat, and
		// benchBattleWorld's waveBreak keeps the wave from advancing.
		w.player.hp, w.player.maxHP = 1<<30, 1<<30
		// Pre-grow hit/FX buffers once outside the timed window.
		for j := 0; j < 10; j++ {
			w.Step(in)
		}
		b.StartTimer()
		for j := 0; j < chunk && done < b.N; j++ {
			w.Step(in)
			w.events = w.events[:0]
			done++
		}
	}
}

// BenchmarkStepProjectiles isolates projectile movement, bullet cancellation
// and multi-hit collision work in warm slices (projectile lists are restored
// from a preallocated template outside the timer every 20 steps).
func BenchmarkStepProjectiles(b *testing.B) {
	b.ReportAllocs()
	const nProj = 48
	base := make([]projectile, nProj)
	for i := range base {
		ang := float64(i) * 0.37
		friendly := i%2 == 0
		shape := projEnemyOrb
		if friendly {
			shape = projStar
		}
		base[i] = projectile{
			id: i + 1, pos: vec{640 + math.Cos(ang)*80, 400 + math.Sin(ang)*60},
			vel:    vec{math.Cos(ang) * 60, math.Sin(ang) * 60},
			radius: 12, damage: 12, life: 30, friendly: friendly,
			shape: shape, pierce: -1,
		}
	}
	w := benchBattleWorld(97)
	// High-HP dummies so hits occur without killing targets during a window.
	// Fixed-length backing array kept separate from the shrinking live slice
	// header, so restores between timed chunks never allocate or alias `base`.
	projBuf := make([]projectile, nProj, nProj)
	for i := range projBuf {
		projBuf[i].hitEnemies = make([]int, 0, 64)
	}
	w.projectiles = projBuf
	for i := 0; i < 10; i++ {
		w.stepProjectiles(stepTime)
		w.events = w.events[:0]
	}
	const chunk = 20
	for done := 0; done < b.N; {
		b.StopTimer()
		// Restore base struct values (positions/life/pierce) into our own
		// backing array while preserving each slot's preallocated hit slice.
		for i := range base {
			hits := projBuf[i].hitEnemies[:0]
			projBuf[i] = base[i]
			projBuf[i].hitEnemies = hits
		}
		w.projectiles = projBuf
		b.StartTimer()
		for j := 0; j < chunk && done < b.N; j++ {
			w.stepProjectiles(stepTime)
			w.events = w.events[:0]
			done++
		}
	}
}
