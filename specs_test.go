package main

import "testing"

// Golden equivalence tests: prove 2B-1's spec-driven registry produces the
// exact pre-refactor stats for every enemy kind across all stages and weapons.
func TestEnemySpecMatchesPreRefactorStats(t *testing.T) {
	type want struct {
		hp, dmg, shot, chargeDmg int
		radius, speed            float64
		chargeSpeed, chargeTime  float64
		cd                       float64
		spriteSize               float64
		killFX                   fxColor
		isBoss                   bool
	}
	gold := map[enemyKind]want{
		kindMist:     {30, 10, 0, 0, 20, 105, 0, 0, 0, 96, fxMist, false},
		kindMoth:     {24, 0, 12, 0, 22, 90, 0, 0, 1.2, 102, fxViolet, false},
		kindStone:    {110, 22, 0, 22, 30, 60, 360, 0.6, 0, 124, fxGold, false},
		kindBoss:     {bossMaxHP, bossBodyDPS, 12, bossChargeDmg, 46, 70, 360, 0.6, 0, 212, fxGold, true},
		kindCrow:     {24, 14, 0, 0, 21, 150, 520, 0.45, 0.9, 104, fxMist, false},
		kindImp:      {36, 8, 18, 0, 22, 95, 0, 0, 1.4, 96, fxViolet, false},
		kindWarden:   {140, 18, 0, 0, 31, 52, 0, 0, 0.8, 126, fxGold, false},
		kindPaper:    {26, 9, 0, 0, 19, 145, 0, 0, 0.6, 98, fxGold, false},
		kindPaperlet: {10, 6, 0, 0, 12, 160, 0, 0, 0.6, 58, fxGold, false},
	}
	// Golden baseline covers only the 9 pre-refactor kinds (IDs 0..kindPaperlet);
	// later appended kinds have their own dedicated spec tests.
	legacyKindCount := int(kindPaperlet) + 1
	if len(gold) != legacyKindCount {
		t.Fatalf("golden table has %d kinds, want legacy %d", len(gold), legacyKindCount)
	}
	for stage := 0; stage < 3; stage++ {
		w := newWorld(uint64(500 + stage))
		w.stage = stage
		for kind := enemyKind(0); kind < enemyKind(legacyKindCount); kind++ {
			g := gold[kind]
			spec := enemySpecFor(kind)
			if spec.name == "" || spec.spriteSize != g.spriteSize || spec.killFX != g.killFX || spec.isBoss != g.isBoss {
				t.Fatalf("spec[%d] wrong metadata: %+v", kind, spec)
			}
			id := w.addEnemy(kind, vec{640, 400})
			e := enemyByID(w, id)
			// Compute expected scaling via stageScaling formula directly.
			hpP, dmgP := stageScaling(stage)
			scaleHP := func(b int) int { return max(1, (b*hpP+50)/100) }
			scaleDmg := func(b int) int { return max(1, (b*dmgP+50)/100) }
			wantHP, wantDmg, wantShot := g.hp, g.dmg, g.shot
			if !g.isBoss {
				wantHP = scaleHP(g.hp)
				if g.dmg > 0 {
					wantDmg = scaleDmg(g.dmg)
				}
				if g.shot > 0 {
					wantShot = scaleDmg(g.shot)
				}
			}
			wantCharge := g.chargeDmg
			if kind == kindStone {
				wantCharge = wantDmg
			}
			if e.maxHP != wantHP || e.hp != wantHP || e.damage != wantDmg || e.shotDamage != wantShot ||
				e.chargeDamage != wantCharge || e.radius != g.radius || e.speed != g.speed ||
				e.chargeSpeed != g.chargeSpeed || e.chargeTime != g.chargeTime || e.cooldown != g.cd {
				t.Errorf("stage=%d kind=%v got (hp=%d dmg=%d shot=%d chDmg=%d r=%v sp=%v cs=%v ct=%v cd=%v), want (%d %d %d %d %v %v %v %v %v)",
					stage, kind, e.maxHP, e.damage, e.shotDamage, e.chargeDamage, e.radius, e.speed, e.chargeSpeed, e.chargeTime, e.cooldown,
					wantHP, wantDmg, wantShot, wantCharge, g.radius, g.speed, g.chargeSpeed, g.chargeTime, g.cd)
			}
			w.enemies = w.enemies[:0] // isolate instances per check
		}
	}
}

func TestWeaponSpecMatchesPreRefactorNumbers(t *testing.T) {
	want := [weaponCount]struct {
		interval, windup, autoAim, moveFactor float64
		ultName                               string
	}{
		{0.30, 0, 190, 0.75, "灯爆"},
		{0.30, 0, 190, 0.55, "灯爆"},
		{0.28, 0.07, 640, 1, "贯日箭"},
		{0.75, 0.12, 640, 1, "贯日箭"},
		{0.55, 0.14, 580, 1, "星环"},
		{0.65, 0.08, 520, 1, "星环"},
	}
	w := newWorld(9)
	for k := weaponKind(0); k < weaponCount; k++ {
		w.loadout.weapon = k
		g := want[k]
		if weaponInterval(k) != g.interval || weaponWindup(k) != g.windup ||
			autoAimRange(k) != g.autoAim || w.attackMoveFactor() != g.moveFactor || ultimateName(k) != g.ultName {
			t.Fatalf("weapon %d specs drifted: interval=%v windup=%v aim=%v move=%v ult=%s",
				k, weaponInterval(k), weaponWindup(k), autoAimRange(k), w.attackMoveFactor(), ultimateName(k))
		}
	}
}
