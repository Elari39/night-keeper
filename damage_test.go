package main

import (
	"strings"
	"testing"
)

func TestFatalSourceContactAndGuard(t *testing.T) {
	for _, tc := range []struct {
		kind   enemyKind
		action enemyAction
		want   attackKind
	}{
		{kindMist, actChase, attackTouch}, {kindCrow, actCharge, attackCharge},
		{kindStone, actCharge, attackCharge}, {kindWarden, actBash, attackBash},
		{kindBoss, actChase, attackTouch}, {kindXuanming, actCharge, attackCharge},
	} {
		w := newBattleWorld(t, 19, weaponBlade, heroXingli)
		w.wave = 1
		w.player.hp = 1
		e := enemyByID(w, w.addEnemy(tc.kind, w.player.pos))
		e.action, e.dir, e.cooldown = tc.action, vec{1, 0}, 0
		w.enemyTouch(e)
		if w.state != stateDefeat || w.fatal.source != e.source(tc.want) || w.fatal.wave != 1 || w.fatal.hpBefore != 1 || !strings.Contains(w.fatal.label(), enemySpecFor(tc.kind).name) {
			t.Fatalf("contact %d: %+v", tc.kind, w.fatal)
		}
	}
	w := newBattleWorld(t, 20, weaponBlade, heroBailu)
	w.player.hp = 1
	w.player.dashInvuln = 0.1
	w.hurtPlayer(100, vec{})
	w.player.dashInvuln = 0
	w.hurtPlayer(100, vec{})
	if w.state != stateBattle || !w.mech.bailuUsed || w.fatal != (fatalHit{}) {
		t.Fatal("moon shield or invulnerability produced a false recap")
	}
	w.player.invuln = 0
	w.levels[upArmor] = 1
	w.hurtPlayer(20, vec{})
	if w.fatal.damage != 16 || w.fatal.hpBefore != 1 {
		t.Fatalf("wrong mitigated damage %+v", w.fatal)
	}
	w.hurtPlayer(500, vec{})
	if w.fatal.damage != 16 {
		t.Fatal("defeat overwritten")
	}
	w.RetryStage()
	if w.fatal != (fatalHit{}) {
		t.Fatal("retry did not clear fatal hit")
	}
}

func TestFatalSourcesOutliveCasters(t *testing.T) {
	for _, tc := range []struct {
		kind   enemyKind
		attack attackKind
	}{
		{kindMoth, attackMothShot}, {kindBellPriest, attackBellFan},
		{kindBoss, attackBossFan}, {kindXuanming, attackBossFan},
		{kindBoss, attackRing}, {kindXuanming, attackSpiral},
		{kindImp, attackLightning}, {kindCandlePuppet, attackIgnition},
		{kindCandlePuppet, attackMartyr}, {kindXuanming, attackEmbers},
	} {
		w := newBattleWorld(t, 21, weaponBlade, heroXingli)
		w.player.hp = 1
		e := enemyByID(w, w.addEnemy(tc.kind, w.player.pos))
		if tc.kind == kindMoth {
			applyEliteStats(e, eliteFury)
		}
		want := e.source(tc.attack)
		switch tc.attack {
		case attackMothShot:
			w.fireMothShot(e)
		case attackBellFan:
			w.completeBellChant(e)
		case attackBossFan:
			w.fireBossFan(e)
		case attackRing:
			w.fireBossRing(e)
		case attackSpiral:
			w.fireXuanmingRingWave(e, 0)
		case attackLightning:
			e.action, e.actionTimer, e.targetPos = actWindup, 0, w.player.pos
			w.stepImp(e, stepTime)
		case attackIgnition, attackMartyr:
			e.cooldown = 0
			w.stepCandlePuppet(e, stepTime)
			if tc.attack == attackMartyr {
				w.killEnemy(e)
			}
		case attackEmbers:
			e.action, e.actionTimer = actCharge, 0
			w.stepBossXuanming(e, stepTime)
		}
		clear(w.enemies)
		w.enemies = w.enemies[:0]
		if len(w.projectiles) > 0 {
			w.projectiles[0].pos = w.player.pos
			w.stepProjectiles(stepTime)
		} else {
			w.stepHazards(2)
		}
		if w.state != stateDefeat || w.fatal.source != want || w.fatal.damage <= 0 || attackAdvice[tc.attack].tip == "" {
			t.Errorf("source %v, got %+v", want, w.fatal)
		}
		if tc.kind == kindMoth && !strings.HasPrefix(w.fatal.label(), "巨力刺蛾") {
			t.Errorf("missing elite: %s", w.fatal.label())
		}
	}
}
