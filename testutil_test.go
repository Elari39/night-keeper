package main

import (
	"math"
	"testing"
)

// Synthetic hits need no real caster. Production call sites always provide one.
func (w *world) hurtPlayer(dmg int, src vec) bool {
	return w.hurtPlayerFrom(dmg, src, damageSource{})
}

func (w *world) addProjectile(pos, vel vec, radius float64, damage int, life float64) {
	w.addProjectileFrom(damageSource{}, pos, vel, radius, damage, life)
}

func (w *world) spawnHazard(pos vec, radius, fuse float64, damage int) {
	w.spawnHazardFrom(damageSource{}, pos, radius, fuse, damage, 0)
}

// gainedEnergy reports the lantern charge a base gain produces after the
// loadout multipliers have been applied by world.gainEnergy.
func gainedEnergy(w *world, base int) int {
	return max(1, int(math.Round(float64(base)*w.stats().energyMul)))
}

// newBattleWorld places a valid loadout straight into an empty live battle so
// a test can drive individual mechanics. StartRun grants the four loadout
// runes at level 1; the helper then clears levels so mechanics tests start
// from a clean baseline. Passing four explicit runes grants each of them
// level 1 so the test can observe its upgraded effect.
func newBattleWorld(t *testing.T, seed uint64, weapon weaponKind, hero heroKind, skills ...upgradeKind) *world {
	t.Helper()
	w := newWorld(seed)
	w.EnterSetup()
	w.loadout.hero = hero
	w.loadout.weapon = weapon
	switch len(skills) {
	case 0:
	case setupSlotCount:
		w.loadout.skills = append([]upgradeKind(nil), skills...)
	default:
		t.Fatalf("newBattleWorld: %d runes given, want 0 or %d", len(skills), setupSlotCount)
	}
	if !w.StartRun() {
		t.Fatalf("newBattleWorld: StartRun rejected loadout %+v", w.loadout)
	}
	w.BeginBattle()
	w.clearBattlefield()
	w.waveBreak = 1e9
	// Clear the starting-rune levels StartRun applied, then grant only the
	// runes this test explicitly asked to observe.
	resetRuneLevels(w)
	if len(skills) == setupSlotCount {
		for _, kind := range skills {
			w.levels[kind] = 1
		}
	}
	w.player.maxHP = w.stats().maxHP
	w.player.hp = w.player.maxHP
	w.prepareStage(true)
	return w
}

// resetRuneLevels drops every rune level and restores baseline vitals. Tests
// that drive mechanics directly use it so exact damage and health numbers stay
// independent of the starting-rune balance.
func resetRuneLevels(w *world) {
	w.levels = [upgradeCount]int{}
	w.player.maxHP = w.stats().maxHP
	w.player.hp = w.player.maxHP
}

// restingStone adds a stone dummy that never starts its own charge.
func restingStone(t *testing.T, w *world, off vec) *enemy {
	t.Helper()
	id := w.addEnemy(kindStone, w.player.pos.add(off))
	e := enemyByID(w, id)
	if e == nil {
		t.Fatalf("restingStone: enemy %d not found", id)
	}
	e.action = actRest
	e.actionTimer = 999
	e.dir = vec{}
	return e
}

func countEnemyKind(w *world, kind enemyKind) int {
	n := 0
	for i := range w.enemies {
		if w.enemies[i].kind == kind && w.enemies[i].hp > 0 {
			n++
		}
	}
	return n
}
