package main

import (
	"math"
	"strings"
	"testing"
)

func TestEvolutionRecipesAndProgress(t *testing.T) {
	for k := weaponKind(0); k < weaponCount; k++ {
		r := evolutionRecipes[k]
		if r.name == "" || r.first == r.second || evolutionEffects[k] == "" {
			t.Fatalf("invalid recipe for %d", k)
		}
		w := newBattleWorld(t, 316, k, heroXingli)
		w.levels[r.first] = maxUpgradeLevel
		w.stage = 1
		if w.evolved() || w.draftEvolutionLabel(r.second) != "选择并进化 · "+r.name {
			t.Errorf("rank or draft mismatch for %s", r.name)
		}
		w.stage = 0
		w.levels[r.second] = 1
		if w.evolved() {
			t.Error("premature evolution")
		}
		w.levels[r.second] = 0
		w.finishStage()
		w.ContinueStageClear()
		w.choices = []upgradeKind{r.second}
		w.ChooseUpgrade(0)
		w.BeginBattle()
		if !w.evolved() || !strings.Contains(w.weaponLabel(), r.name) || w.draftEvolutionLabel(r.second) != "" {
			t.Fatalf("missing or duplicate evolution for %s", r.name)
		}
		w.TogglePause()
		w.RetryStage()
		if !w.evolved() {
			t.Fatal("lost evolution on retry")
		}
		w.NewRun()
		if w.evolved() {
			t.Fatal("carried evolution to new run")
		}
	}
}

func evolvedWorld(t *testing.T, k weaponKind) *world {
	t.Helper()
	w := newBattleWorld(t, 314, k, heroXingli)
	r := evolutionRecipes[k]
	w.levels[r.first], w.levels[r.second] = 1, 1
	w.stage = 1
	return w
}

func TestEvolvedMeleeFinisher(t *testing.T) {
	w := evolvedWorld(t, weaponBlade)
	e := restingStone(t, w, vec{-68, 0})
	w.addProjectile(e.pos, vec{}, 6, 10, 1)
	for i := range 3 {
		w.startAttack(vec{1, 0})
		w.resolveSlash()
		if i < 2 && (e.hp != e.maxHP || len(w.projectiles) != 1) {
			t.Fatal("early sweep")
		}
	}
	if e.hp >= e.maxHP || len(w.projectiles) != 0 {
		t.Fatal("full moon did not hit and cut behind keeper")
	}
	hp := e.hp
	w.resolveSlash()
	if e.hp != hp {
		t.Fatal("double-counted finisher")
	}
	w = evolvedWorld(t, weaponGreatsword)
	e = enemyByID(w, w.addEnemy(kindWarden, w.player.pos.add(vec{195, 0})))
	e.dir = vec{-1, 0}
	w.player.comboIndex = 1
	w.startAttack(vec{1, 0})
	w.resolveSlash()
	if e.maxHP-e.hp != 40 {
		t.Fatalf("evolved heavy reach/guard damage=%d", e.maxHP-e.hp)
	}
}

func TestEvolvedRangedHits(t *testing.T) {
	dir := vec{1, 0}
	w := evolvedWorld(t, weaponBow)
	w.firePrimary(dir)
	for range 3 {
		restingStone(t, w, vec{30, 0})
	}
	w.stepProjectiles(stepTime)
	for i, e := range w.enemies {
		if (e.hp < e.maxHP) != (i < 2) {
			t.Fatalf("piercing arrow hit wrong target %d", i)
		}
	}
	if len(w.projectiles) != 0 {
		t.Fatal("arrow survived second target")
	}

	w = evolvedWorld(t, weaponCrossbow)
	w.firePrimary(dir)
	if w.projectiles[0].radius <= 11*math.Sqrt(w.stats().primaryRangeMul) {
		t.Fatal("bolt did not widen")
	}
	for range 4 {
		w.addProjectile(w.projectiles[0].pos, vec{}, 6, 10, 1)
	}
	w.stepProjectiles(stepTime)
	if len(w.projectiles) != 1 || w.projectiles[0].friendly || w.player.energy != 3*energyPerCut {
		t.Fatal("bolt cut budget or refund mismatch")
	}

	w = evolvedWorld(t, weaponStaff)
	w.firePrimary(dir)
	restingStone(t, w, vec{30, 0})
	other := restingStone(t, w, vec{136, 0})
	w.stepProjectiles(stepTime)
	if other.maxHP-other.hp != 14 {
		t.Fatalf("staff splash hit for %d", other.maxHP-other.hp)
	}

	w = evolvedWorld(t, weaponChakram)
	w.firePrimary(dir)
	disc := &w.projectiles[0]
	disc.outTimer = stepTime * 1.5
	e := restingStone(t, w, vec{65, 0})
	w.stepProjectiles(stepTime)
	if e.maxHP-e.hp != 12 || disc.radius != 24 {
		t.Fatal("outbound disc changed")
	}
	w.stepProjectiles(stepTime)
	w.stepProjectiles(stepTime)
	if e.maxHP-e.hp != 30 || disc.radius != 36 || disc.damage != 18 {
		t.Fatalf("disc return repeated or missed hp=%d radius=%.1f dmg=%d", e.hp, disc.radius, disc.damage)
	}
}

func TestEvolutionLeavesUltimateAndProcShotsAlone(t *testing.T) {
	for k := weaponBow; k < weaponCount; k++ {
		w := evolvedWorld(t, k)
		w.player.energy = energyMax
		w.tryUltimate(vec{1, 0})
		w.queueStarSplash(w.player.pos, 1)
		w.flushPendingShots()
		for _, p := range w.projectiles {
			if p.evolved || p.primary {
				t.Errorf("non-primary evolved for weapon %d", k)
			}
		}
	}
}
