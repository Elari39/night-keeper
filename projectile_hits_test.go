package main

import (
	"math"
	"testing"
)

// TestFriendlyProjectileHitListDeduplicates checks that the slice-backed hit
// list stops repeat damage from one projectile pass (direct and splash), and
// that clearing the list (as a returning chakram does) lets a later pass hit
// the same enemies again.
func TestFriendlyProjectileHitListDeduplicates(t *testing.T) {
	w := newBattleWorld(t, 511, weaponBlade, heroBailu)
	// Collect ids first: each add may grow w.enemies and move earlier pointers.
	centerID := restingStone(t, w, vec{60, 0}).id
	leftID := restingStone(t, w, vec{50, 4}).id
	rightID := restingStone(t, w, vec{66, 12}).id
	center, left, right := enemyByID(w, centerID), enemyByID(w, leftID), enemyByID(w, rightID)
	for _, e := range []*enemy{center, left, right} {
		e.hp = 500
		e.maxHP = 500
	}
	w.addFriendlyProjectile(projectile{
		pos: center.pos, vel: vec{}, radius: 18, damage: 12, life: 3,
		shape: projStar, pierce: -1, splashRadius: 40, splashFrac: 0.5,
	})
	if len(w.projectiles) != 1 {
		t.Fatalf("friendly projectile count = %d, want 1", len(w.projectiles))
	}

	w.stepProjectiles(stepTime)
	if len(w.projectiles) != 1 {
		t.Fatalf("piercing projectile expired after first step: %d", len(w.projectiles))
	}
	pr := &w.projectiles[0]
	for _, e := range []*enemy{center, left, right} {
		if e.hp >= 500 {
			t.Fatalf("enemy %d was not hit on projectile's first pass (hp=%d)", e.id, e.hp)
		}
		if !pr.hasHit(e.id) {
			t.Fatalf("hit list = %v, want enemy %d marked", pr.hitEnemies, e.id)
		}
	}
	if want := 3; len(pr.hitEnemies) != want {
		t.Fatalf("hit list = %v, want %d distinct ids", pr.hitEnemies, want)
	}
	hpAfterFirst := [3]int{center.hp, left.hp, right.hp}

	// Same projectile, still overlapping: the hit list must block repeats.
	w.stepProjectiles(stepTime)
	for i, e := range []*enemy{center, left, right} {
		if e.hp != hpAfterFirst[i] {
			t.Fatalf("enemy %d took repeat damage in the same pass: hp=%d, want %d", e.id, e.hp, hpAfterFirst[i])
		}
	}

	// Clearing the list mirrors a returning chakram starting a new pass.
	w.projectiles[0].hitEnemies = w.projectiles[0].hitEnemies[:0]
	w.stepProjectiles(stepTime)
	for _, e := range []*enemy{center, left, right} {
		if e.hp >= hpAfterFirst[0] && e == center ||
			e == left && e.hp >= hpAfterFirst[1] ||
			e == right && e.hp >= hpAfterFirst[2] {
			t.Fatalf("enemy %d was not hit again after the pass reset (hp=%d)", e.id, e.hp)
		}
	}
	if !pr.hasHit(center.id) || len(pr.hitEnemies) != 3 {
		t.Fatalf("hit list after reset pass = %v, want the three enemies marked again", pr.hitEnemies)
	}
}

// TestStepProjectilesSteadyStateAllocFree pins down the hot-path promise: once
// a world has stepped with its current projectile count, repeatedly advancing
// those projectiles must not allocate.
func TestStepProjectilesSteadyStateAllocFree(t *testing.T) {
	w := newBattleWorld(t, 733, weaponBlade, heroBailu)
	w.addFriendlyProjectile(projectile{
		pos: w.player.pos.add(vec{-120, -120}), vel: vec{30, 0},
		radius: 18, damage: 12, life: 10, shape: projStar, pierce: -1,
	})
	w.stepProjectiles(stepTime) // grow the per-world dead buffer once
	if allocs := testing.AllocsPerRun(20, func() { w.stepProjectiles(stepTime) }); allocs != 0 {
		t.Fatalf("steady-state stepProjectiles allocations = %v, want 0", allocs)
	}
}

// TestBusyProjectileCollisionAllocFree checks steady-state stepProjectiles
// under REAL multi-projectile, multi-enemy collision, bullet cancellation and
// damage popups (not a single harmless far-away orb). Enemy HP is kept high
// so targets survive and popups/shockwaves hit their caps (all reused in place).
func TestBusyProjectileCollisionAllocFree(t *testing.T) {
	w := newBattleWorld(t, 734, weaponBow, heroBailu)
	w.player.pos = vec{640, 400}
	w.player.invuln = 1e9 // survive bullets so collisions keep happening
	// Place 16 durable enemies on a ring around the keeper.
	for i := range 16 {
		ang := float64(i) * 2 * 3.1415926535 / 16
		id := w.addEnemy(kindStone, vec{640 + 110*math.Cos(ang), 400 + 110*math.Sin(ang)})
		if e := enemyByID(w, id); e != nil {
			e.hp, e.maxHP = 1<<20, 1<<20
			e.action, e.actionTimer = actRest, 1e6
		}
	}
	// Add stationary fast pierce projectiles inside the ring plus enemy bullets
	// overlapping them: motion + cut + pierce collision + damage numbers run
	// every step, while capped FX lists are already warm and at capacity.
	for i := range 24 {
		ang := float64(i) * 2 * 3.1415926535 / 24
		off := vec{60 * math.Cos(ang), 60 * math.Sin(ang)}
		w.addFriendlyProjectile(projectile{
			pos: w.player.pos.add(off), vel: vec{}, radius: 14, damage: 11,
			life: 60, shape: projStar, pierce: -1, gainEnergy: true,
		})
		w.addProjectile(w.player.pos.add(off.scale(1.3)), vec{}, 10, 12, 60)
	}
	// Warm up 30 steps so FX slices grow to their caps (damage numbers use the
	// precomputed string table, projectile hit lists hold cap 64).
	for i := 0; i < 30; i++ {
		w.stepProjectiles(stepTime)
		w.events = w.events[:0]
	}
	if allocs := testing.AllocsPerRun(40, func() {
		w.stepProjectiles(stepTime)
		w.events = w.events[:0]
	}); allocs != 0 {
		t.Fatalf("busy collision stepProjectiles allocations = %v, want 0", allocs)
	}
}
