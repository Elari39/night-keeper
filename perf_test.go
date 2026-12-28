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

// BenchmarkBattleStep times one full 60 Hz simulation step (player, enemies,
// projectiles, effects and progression) on a populated battlefield. Setup is
// rebuilt outside the timer for every iteration so all samples start from the
// same deterministic state.
func BenchmarkBattleStep(b *testing.B) {
	in := stepInput{move: vec{0.15, 0}, attackHeld: true, attackDir: vec{1, -0.2}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		w := benchBattleWorld(41)
		b.StartTimer()
		if !w.Step(in) {
			b.Fatalf("step %d left the battle unexpectedly (state %v)", i, w.state)
		}
	}
}

// BenchmarkStepProjectiles isolates projectile movement and collision work,
// including friendly-fire cancellation and multi-hit de-duplication.
func BenchmarkStepProjectiles(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		w := benchBattleWorld(97)
		b.StartTimer()
		w.stepProjectiles(stepTime)
	}
}
