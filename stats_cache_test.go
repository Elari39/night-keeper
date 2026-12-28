package main

import "testing"

// TestStatsCacheMatchesCompute walks every hero, weapon and a spread of rune
// level combinations and checks the cached accessor against the uncached
// derivation, then verifies cache hits and direct-mutation invalidation.
func TestStatsCacheMatchesCompute(t *testing.T) {
	w := newWorld(7)
	for hero := heroKind(0); hero < heroCount; hero++ {
		for weapon := weaponKind(0); weapon < weaponCount; weapon++ {
			w.loadout.hero = hero
			w.loadout.weapon = weapon
			for trial := 0; trial < maxUpgradeLevel+1; trial++ {
				for k := 0; k < int(upgradeCount); k++ {
					level := (trial + k + int(hero) + int(weapon)) % (maxUpgradeLevel + 1)
					if trial == maxUpgradeLevel && k%3 == 0 {
						level = maxUpgradeLevel
					}
					w.levels[k] = level
				}
				got := w.stats()
				want := w.computeStats()
				if got != want {
					t.Fatalf("hero=%d weapon=%d levels=%v: stats()=%+v, computeStats()=%+v", hero, weapon, w.levels, got, want)
				}
			}
		}
	}

	// A cache hit must return the stored value without recomputing. Writing a
	// sentinel into the cache exposes any accidental recomputation.
	w.loadout.hero = heroBailu
	w.loadout.weapon = weaponBlade
	w.levels = [upgradeCount]int{}
	base := w.stats()
	w.statsValue.maxHP = -12345
	if got := w.stats(); got.maxHP != -12345 {
		t.Fatalf("stats() recomputed with unchanged key: maxHP=%d, want cached sentinel", got.maxHP)
	}

	// Direct mutation of any cache-key field must invalidate the cache. These
	// writes bypass all gameplay setters, as some tests and loadout edits do.
	w.levels[upHealth] = maxUpgradeLevel
	if got, want := w.stats(), w.computeStats(); got != want || got.maxHP <= base.maxHP {
		t.Fatalf("levels change not observed: stats()=%+v, computeStats()=%+v", got, want)
	}
	w.statsValue.maxHP = -12345
	w.loadout.hero = heroXingli
	if got, want := w.stats(), w.computeStats(); got != want || got.maxHP == -12345 {
		t.Fatalf("hero change not observed: stats()=%+v, computeStats()=%+v", got, want)
	}
	w.statsValue.maxHP = -12345
	w.loadout.weapon = weaponStaff
	if got, want := w.stats(), w.computeStats(); got != want || got.maxHP == -12345 {
		t.Fatalf("weapon change not observed: stats()=%+v, computeStats()=%+v", got, want)
	}
}
