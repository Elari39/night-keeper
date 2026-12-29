package main

import (
	"math"
	"slices"
	"testing"
)

func testHasPopup(w *world, text string) bool {
	for i := range w.popups {
		if w.popups[i].text == text {
			return true
		}
	}
	return false
}

func testChakramCount(w *world) int {
	n := 0
	for i := range w.projectiles {
		if w.projectiles[i].friendly && w.projectiles[i].shape == projChakram {
			n++
		}
	}
	return n
}

// restingStoneID adds a stone dummy that never starts its own charge and
// returns its enemy id. Ids stay valid even if later appends grow w.enemies.
func restingStoneID(t *testing.T, w *world, off vec) int {
	t.Helper()
	id := w.addEnemy(kindStone, w.player.pos.add(off))
	e := enemyByID(w, id)
	if e == nil {
		t.Fatalf("restingStoneID: enemy %d not found", id)
	}
	e.action = actRest
	e.actionTimer = 999
	e.dir = vec{}
	return id
}

func TestWeaponPrimariesDealDamage(t *testing.T) {
	cases := []struct {
		weapon  weaponKind
		offset  vec
		wantDmg int
		wantEv  soundEvent
	}{
		{weaponBlade, vec{80, 0}, 12, evSlash1},
		{weaponGreatsword, vec{80, 0}, 24, evSlash3},
		{weaponBow, vec{150, 0}, 11, evBow},
		{weaponCrossbow, vec{180, 0}, 30, evCrossbow},
		{weaponStaff, vec{160, 0}, 18, evCast},
		{weaponChakram, vec{90, 0}, 12, evChakram},
	}
	if len(cases) != int(weaponCount) {
		t.Fatalf("primary weapon cases = %d, want one per weapon (%d)", len(cases), weaponCount)
	}
	for i, tc := range cases {
		t.Run(weaponDefs[tc.weapon].name, func(t *testing.T) {
			w := newBattleWorld(t, uint64(100+i), tc.weapon, heroBailu)
			if got := w.currentWeaponClass(); got != weaponDefs[tc.weapon].class {
				t.Fatalf("loadout weapon %v reports class %v, want %v", tc.weapon, got, weaponDefs[tc.weapon].class)
			}
			stone := restingStone(t, w, tc.offset)
			before := stone.hp
			w.startAttack(vec{1, 0})
			hit := false
			for range 300 {
				if !w.Step(stepInput{}) {
					t.Fatalf("battle ended before the primary hit (state=%v)", w.state)
				}
				if stone.hp < before {
					hit = true
					break
				}
			}
			if !hit {
				t.Fatalf("primary attack never damaged the stone at %v (projectiles=%d)", tc.offset, len(w.projectiles))
			}
			if got := before - stone.hp; got != tc.wantDmg {
				t.Fatalf("first-hit damage = %d, want %d", got, tc.wantDmg)
			}
			if !slices.Contains(w.events, tc.wantEv) {
				t.Fatalf("primary attack emitted no expected cue %v (events=%v)", tc.wantEv, w.events)
			}
			if want := gainedEnergy(w, energyPerEnemyHit); w.player.energy != want {
				t.Fatalf("energy after first hit = %d, want %d", w.player.energy, want)
			}
		})
	}
}

func TestGreatswordTwoHitCombo(t *testing.T) {
	w := newBattleWorld(t, 120, weaponGreatsword, heroBailu)
	stone := restingStone(t, w, vec{95, 0})
	const twoHits = 24 + 32
	for i := 0; i < 300 && stone.hp > 110-twoHits; i++ {
		if !w.Step(stepInput{attackHeld: true, attackDir: vec{1, 0}}) {
			t.Fatalf("battle ended during the greatsword combo (state=%v)", w.state)
		}
	}
	if want := 110 - twoHits; stone.hp != want {
		t.Fatalf("greatsword combo left the stone at %d hp, want %d (two hits of 24 + 32)", stone.hp, want)
	}
	if want := 2 * gainedEnergy(w, energyPerEnemyHit); w.player.energy != want {
		t.Fatalf("energy after two greatsword hits = %d, want %d", w.player.energy, want)
	}
	if !slices.Contains(w.events, evSlash3) || !slices.Contains(w.events, evHeavyHit) {
		t.Fatalf("greatsword combo missing sound cues: %v", w.events)
	}
	if stone.knockLeft <= 0 || stone.stun <= 0 {
		t.Fatalf("greatsword finisher did not stagger the stone: knock=%v stun=%v", stone.knockLeft, stone.stun)
	}
}

func TestChakramReturnsAndHitsTwice(t *testing.T) {
	w := newBattleWorld(t, 130, weaponChakram, heroBailu)
	stone := restingStone(t, w, vec{90, 0})
	w.startAttack(vec{1, 0})
	last := stone.hp
	hits := 0
	sawReturning := false
	for range 240 {
		if !w.Step(stepInput{}) {
			t.Fatalf("battle ended during the chakram flight (state=%v)", w.state)
		}
		if stone.hp < last {
			if dmg := last - stone.hp; dmg != 12 {
				t.Fatalf("chakram hit for %d, want 12 per pass", dmg)
			}
			hits++
			last = stone.hp
		}
		for i := range w.projectiles {
			if w.projectiles[i].friendly && w.projectiles[i].shape == projChakram && w.projectiles[i].returning {
				sawReturning = true
			}
		}
		if hits >= 2 && testChakramCount(w) == 0 {
			break
		}
	}
	if hits != 2 {
		t.Fatalf("chakram registered %d hits on the stationary stone, want 2 (outbound + return)", hits)
	}
	if !sawReturning {
		t.Fatal("chakram never switched to its returning leg")
	}
	if stone.hp != 110-24 {
		t.Fatalf("stone hp after two chakram passes = %d, want 86", stone.hp)
	}
	if n := testChakramCount(w); n != 0 {
		t.Fatalf("chakram remained airborne after returning to the keeper: %d", n)
	}
	if want := 2 * gainedEnergy(w, energyPerEnemyHit); w.player.energy != want {
		t.Fatalf("energy after two chakram hits = %d, want %d", w.player.energy, want)
	}
	if !slices.Contains(w.events, evChakram) {
		t.Fatal("chakram throw emitted no evChakram cue")
	}
}

func TestChakramCapsTwoActiveProjectiles(t *testing.T) {
	w := newBattleWorld(t, 131, weaponChakram, heroBailu)
	// A dummy keeps the arena populated so a world with no enemies left does
	// not clean up in-flight projectiles. It sits out of the chakram's path.
	restingStone(t, w, vec{0, -250})
	w.startAttack(vec{1, 0})
	if !w.Step(stepInput{}) {
		t.Fatal("battle ended before the first chakram was thrown")
	}
	for range 30 {
		w.Step(stepInput{})
	}
	if n := testChakramCount(w); n != 1 {
		t.Fatalf("after one throw: active chakrams = %d, want 1", n)
	}
	// A second throw is allowed while the first is still in flight.
	w.cancelPlayerAttack(&w.player)
	w.startAttack(vec{1, 0})
	for i := 0; i < 30 && testChakramCount(w) < 2; i++ {
		w.Step(stepInput{})
	}
	if n := testChakramCount(w); n != 2 {
		t.Fatalf("after two throws: active chakrams = %d, want 2", n)
	}
	// A third throw is silently skipped while two chakrams are active: let
	// the windup pass and watch the live count never exceed two.
	maxActive := 2
	w.cancelPlayerAttack(&w.player)
	w.startAttack(vec{1, 0})
	for i := 0; i < 12; i++ {
		w.Step(stepInput{})
		if n := testChakramCount(w); n > maxActive {
			maxActive = n
		}
	}
	if maxActive != 2 {
		t.Fatalf("a third chakram was thrown while two were active: peak = %d, want the cap of 2", maxActive)
	}
	if n := testChakramCount(w); n > 2 {
		t.Fatalf("active chakrams = %d, want at most 2", n)
	}
}

func TestUltimatesFirePerWeaponClass(t *testing.T) {
	for i := range weaponDefs {
		def := weaponDefs[i]
		kind := weaponKind(i)
		t.Run(def.name, func(t *testing.T) {
			w := newBattleWorld(t, uint64(140+i), kind, heroBailu)

			// Below full charge nothing is consumed and nothing fires.
			w.player.energy = energyMax - 1
			w.tryUltimate(vec{1, 0})
			if w.player.energy != energyMax-1 || len(w.projectiles) != 0 || len(w.bursts) != 0 {
				t.Fatalf("ult fired below full charge: energy=%d projectiles=%d bursts=%d",
					w.player.energy, len(w.projectiles), len(w.bursts))
			}
			if w.loadout.weapon != kind {
				t.Fatalf("world weapon = %v, want %v", w.loadout.weapon, kind)
			}
			w.player.energy = energyMax

			switch w.currentWeaponClass() {
			case classSword:
				stone := restingStone(t, w, vec{110, 0})
				w.tryUltimate(vec{1, 0})
				if w.player.energy != 0 {
					t.Fatalf("sword ult did not consume the full meter: energy=%d", w.player.energy)
				}
				if stone.hp != 110-42 {
					t.Fatalf("sword ult damage = %d, want 42", 110-stone.hp)
				}
				wantKnock := 160.0
				if kind == weaponGreatsword {
					wantKnock = 230
				}
				if stone.knockLeft != wantKnock || math.Abs(stone.stun-0.8) > 1e-9 {
					t.Fatalf("sword ult knock/stun = %v/%v, want %v/0.8", stone.knockLeft, stone.stun, wantKnock)
				}
				if len(w.bursts) == 0 || w.bursts[0].radius != 210 {
					t.Fatalf("sword ult nova = %+v, want one 210-radius nova", w.bursts)
				}
				if !slices.Contains(w.events, evBurst) || !slices.Contains(w.events, evHeavyHit) {
					t.Fatalf("sword ult cues missing: %v", w.events)
				}
				if !testHasPopup(w, "灯爆！") {
					t.Fatalf("sword ult banner popup missing: %+v", w.popups)
				}

			case classBow:
				nearID := restingStoneID(t, w, vec{180, 0})
				farID := restingStoneID(t, w, vec{300, 0})
				near := enemyByID(w, nearID)
				far := enemyByID(w, farID)
				w.tryUltimate(vec{1, 0})
				if w.player.energy != 0 {
					t.Fatalf("bow ult did not consume the full meter: energy=%d", w.player.energy)
				}
				arrow := 0
				for j := range w.projectiles {
					if w.projectiles[j].friendly && w.projectiles[j].shape == projSunArrow {
						arrow++
						if w.projectiles[j].pierce != -1 {
							t.Fatalf("sun arrow pierce = %d, want unlimited", w.projectiles[j].pierce)
						}
					}
				}
				if arrow != 1 {
					t.Fatalf("bow ult spawned %d sun arrows, want 1", arrow)
				}
				for i := 0; i < 90 && (near.hp == 110 || far.hp == 110); i++ {
					if !w.Step(stepInput{}) {
						t.Fatalf("battle ended during the sun arrow flight (state=%v)", w.state)
					}
				}
				for name, e := range map[string]*enemy{"near": near, "far": far} {
					if e.hp != 110-58 {
						t.Fatalf("sun arrow on %s stone: hp=%d, want %d (58 piercing damage)", name, e.hp, 110-58)
					}
				}
				if w.player.energy != 0 {
					t.Fatalf("sun arrow refunded energy: energy=%d, want 0", w.player.energy)
				}
				if !slices.Contains(w.events, evBurst) {
					t.Fatalf("bow ult cue missing: %v", w.events)
				}

			case classCaster:
				stone := restingStone(t, w, vec{80, 0})
				w.tryUltimate(vec{1, 0})
				if w.player.energy != 0 {
					t.Fatalf("caster ult did not consume the full meter: energy=%d", w.player.energy)
				}
				stars := 0
				for j := range w.projectiles {
					if w.projectiles[j].friendly && w.projectiles[j].shape == projStar {
						stars++
					}
				}
				if stars != 8 {
					t.Fatalf("caster ult spawned %d star projectiles, want 8", stars)
				}
				for i := 0; i < 90 && stone.hp == 110; i++ {
					if !w.Step(stepInput{}) {
						t.Fatalf("battle ended during the star ring flight (state=%v)", w.state)
					}
				}
				dmg := 110 - stone.hp
				if dmg <= 0 || dmg%22 != 0 {
					t.Fatalf("star ring damage on the stone = %d, want one or more 22-damage stars", dmg)
				}
				if w.player.energy != 0 {
					t.Fatalf("star ring refunded energy: energy=%d, want 0", w.player.energy)
				}
				if len(w.bursts) == 0 || !slices.Contains(w.events, evBurst) {
					t.Fatalf("caster ult feedback missing: bursts=%d events=%v", len(w.bursts), w.events)
				}
				if !testHasPopup(w, "星环！") {
					t.Fatalf("caster ult banner popup missing: %+v", w.popups)
				}
			}
		})
	}
}

func TestPerfectDodgeSlowFieldSlowsNearbyThenExpires(t *testing.T) {
	w := newBattleWorld(t, 160, weaponBlade, heroFeiyue)
	nearID := w.addEnemy(kindMist, w.player.pos.add(vec{-250, 0}))
	farID := w.addEnemy(kindMist, w.player.pos.add(vec{450, 0}))
	bossID := w.addEnemy(kindBoss, w.player.pos.add(vec{260, 0}))
	near := enemyByID(w, nearID)
	far := enemyByID(w, farID)
	boss := enemyByID(w, bossID)
	if near == nil || far == nil || boss == nil {
		t.Fatal("failed to place the slow-field dummies")
	}
	// Keep the dummies inert so only the slow field affects their motion.
	near.cooldown = 1e9
	far.cooldown = 1e9
	boss.action = actPhaseShift
	boss.actionTimer = 1e9

	s := w.stats()
	w.spawnHazard(w.player.pos, 60, 0.2, 10)
	if !w.Step(stepInput{dashPressed: true}) {
		t.Fatalf("battle ended on the perfect-dodge step (state=%v)", w.state)
	}
	if w.stageQtes != 1 || !w.player.dashSpent {
		t.Fatalf("perfect dodge not registered: qtes=%d dashSpent=%v", w.stageQtes, w.player.dashSpent)
	}
	if !slices.Contains(w.events, evQte) || !slices.Contains(w.events, evSlow) {
		t.Fatalf("perfect dodge cues missing: %v", w.events)
	}
	if w.lastSlowDur != s.slowDuration || w.lastSlowAmount != s.slowStrength {
		t.Fatalf("last slow snapshot = %v/%v, want %v/%v", w.lastSlowDur, w.lastSlowAmount, s.slowDuration, s.slowStrength)
	}
	if w.banner != "完美闪避 · 迟滞" || w.qteFlash <= 0 {
		t.Fatalf("perfect dodge banner/flash missing: %q flash=%v", w.banner, w.qteFlash)
	}

	// The first Step already ticked the enemies once, so the nearby slow is one
	// frame short of its full duration while the far mist is untouched.
	wantT := s.slowDuration - stepTime
	if math.Abs(near.slowT-wantT) > 1e-9 || near.slowDur != s.slowDuration || near.slowStrength != s.slowStrength {
		t.Fatalf("near mist slow = %v/%v/%v, want %v/%v/%v",
			near.slowT, near.slowDur, near.slowStrength, wantT, s.slowDuration, s.slowStrength)
	}
	if math.Abs(boss.slowT-wantT) > 1e-9 || boss.slowDur != s.slowDuration || boss.slowStrength != s.bossSlowStrength {
		t.Fatalf("boss slow = %v/%v/%v, want %v/%v/%v",
			boss.slowT, boss.slowDur, boss.slowStrength, wantT, s.slowDuration, s.bossSlowStrength)
	}
	if far.slowT != 0 || far.slowDur != 0 || far.slowStrength != 0 || far.moveScale() != 1 {
		t.Fatalf("mist outside the field was slowed: %v/%v/%v scale=%v", far.slowT, far.slowDur, far.slowStrength, far.moveScale())
	}
	wantNearScale := 1 - s.slowStrength*(wantT/s.slowDuration)
	wantBossScale := 1 - s.bossSlowStrength*(wantT/s.slowDuration)
	if math.Abs(near.moveScale()-wantNearScale) > 1e-9 || math.Abs(boss.moveScale()-wantBossScale) > 1e-9 {
		t.Fatalf("slow scaling = %v/%v, want %v/%v", near.moveScale(), boss.moveScale(), wantNearScale, wantBossScale)
	}
	if near.moveScale() >= 1 || boss.moveScale() >= 1 {
		t.Fatalf("slowed enemies are not slower: near=%v boss=%v", near.moveScale(), boss.moveScale())
	}

	// Advance simulated battle time (runTime ignores hitstop frames) to 3.5s
	// after the dodge: the field is still active but almost recovered.
	startRun := w.runTime
	advanceRun := func(target float64) {
		t.Helper()
		for w.runTime < target {
			if !w.Step(stepInput{}) {
				t.Fatalf("battle ended while waiting for the slow field (state=%v)", w.state)
			}
		}
	}
	advanceRun(startRun + 3.5)
	if near.slowT <= 0 || near.slowDur != s.slowDuration || near.slowStrength != s.slowStrength {
		t.Fatalf("near mist slow ended early: %v/%v/%v", near.slowT, near.slowDur, near.slowStrength)
	}
	if boss.slowT <= 0 || boss.slowDur != s.slowDuration || boss.slowStrength != s.bossSlowStrength {
		t.Fatalf("boss slow ended early: %v/%v/%v", boss.slowT, boss.slowDur, boss.slowStrength)
	}
	if near.moveScale() >= 1 || boss.moveScale() >= 1 {
		t.Fatalf("slow easing back to normal overshot: near=%v boss=%v", near.moveScale(), boss.moveScale())
	}

	// Four seconds after the dodge the slow has fully expired and cleaned up.
	advanceRun(startRun + 4.1)
	for name, e := range map[string]*enemy{"near mist": near, "boss": boss} {
		if e.slowT != 0 || e.slowDur != 0 || e.slowStrength != 0 || e.moveScale() != 1 {
			t.Fatalf("%s slow did not expire cleanly: %v/%v/%v scale=%v",
				name, e.slowT, e.slowDur, e.slowStrength, e.moveScale())
		}
	}
	if far.slowT != 0 || far.moveScale() != 1 {
		t.Fatalf("far mist was affected during the wait: %v scale=%v", far.slowT, far.moveScale())
	}

	// A dash with no incoming threat is still a dash, but not a perfect dodge.
	w2 := newBattleWorld(t, 161, weaponBlade, heroFeiyue)
	mist := enemyByID(w2, w2.addEnemy(kindMist, w2.player.pos.add(vec{-120, 0})))
	mist.cooldown = 1e9
	w2.Step(stepInput{dashPressed: true})
	if w2.stageQtes != 0 || w2.player.dashSpent {
		t.Fatalf("dash without a threat counted as perfect: qtes=%d spent=%v", w2.stageQtes, w2.player.dashSpent)
	}
	if w2.player.dashTimer <= 0 || mist.slowT != 0 {
		t.Fatalf("plain dash did not start or slowed an enemy: timer=%v slow=%v", w2.player.dashTimer, mist.slowT)
	}
}

func TestPerfectDodgeWindowFollowsUpQte(t *testing.T) {
	// A hazard fuse of 0.28s sits between the base window (0.26s) and one
	// level of upQte (0.29s).
	w := newBattleWorld(t, 162, weaponBlade, heroFeiyue)
	w.spawnHazard(w.player.pos, 60, 0.28, 10)
	w.Step(stepInput{dashPressed: true})
	if w.stageQtes != 0 {
		t.Fatalf("base 0.26s window accepted a 0.28s fuse: qtes=%d", w.stageQtes)
	}

	w2 := newBattleWorld(t, 163, weaponBlade, heroFeiyue, upEdge, upQte, upDash, upHealth)
	if got := w2.stats().qteWindow; math.Abs(got-(dashDuration+dashTailInvuln+0.03)) > 1e-9 {
		t.Fatalf("upQte window = %v, want %v", got, dashDuration+dashTailInvuln+0.03)
	}
	w2.spawnHazard(w2.player.pos, 60, 0.28, 10)
	w2.Step(stepInput{dashPressed: true})
	if w2.stageQtes != 1 || !w2.player.dashSpent {
		t.Fatalf("upQte window did not turn the 0.28s fuse into a perfect dodge: qtes=%d spent=%v", w2.stageQtes, w2.player.dashSpent)
	}
}

func TestApplySlowRefreshNeverWeakens(t *testing.T) {
	w := newWorld(170)
	var e enemy
	w.applySlow(&e, 0, 0.5)
	w.applySlow(&e, 2, 0)
	if e.slowT != 0 {
		t.Fatalf("zero duration/strength applied a slow: %+v", e)
	}
	w.applySlow(&e, 2, 0.2)
	if e.slowT != 2 || e.slowDur != 2 || e.slowStrength != 0.2 {
		t.Fatalf("initial slow = %v/%v/%v, want 2/2/0.2", e.slowT, e.slowDur, e.slowStrength)
	}
	// A shorter but stronger refresh keeps the longer duration and the
	// stronger amount.
	w.applySlow(&e, 1, 0.5)
	if e.slowT != 2 || e.slowDur != 2 || e.slowStrength != 0.5 {
		t.Fatalf("stronger/shorter refresh = %v/%v/%v, want 2/2/0.5", e.slowT, e.slowDur, e.slowStrength)
	}
	// A longer but weaker refresh extends the duration and keeps the strength.
	w.applySlow(&e, 3, 0.1)
	if e.slowT != 3 || e.slowDur != 3 || e.slowStrength != 0.5 {
		t.Fatalf("longer/weaker refresh = %v/%v/%v, want 3/3/0.5", e.slowT, e.slowDur, e.slowStrength)
	}
	w.applySlow(&e, 3, 0.7)
	if e.slowT != 3 || e.slowDur != 3 || e.slowStrength != 0.7 {
		t.Fatalf("stronger refresh = %v/%v/%v, want 3/3/0.7", e.slowT, e.slowDur, e.slowStrength)
	}
	if got := e.moveScale(); math.Abs(got-0.3) > 1e-9 {
		t.Fatalf("fresh strong slow moveScale = %v, want 0.3", got)
	}
	e.slowT = 1.5
	if got := e.moveScale(); math.Abs(got-0.65) > 1e-9 {
		t.Fatalf("half-recovered slow moveScale = %v, want 0.65", got)
	}
	// The floor keeps an enemy moving at ten percent even under a full slow.
	e.slowT, e.slowDur, e.slowStrength = 1, 1, 1
	if got := e.moveScale(); got != 0.1 {
		t.Fatalf("full slow moveScale = %v, want the 0.1 floor", got)
	}
	e.slowT = 0
	if got := e.moveScale(); got != 1 {
		t.Fatalf("expired slow moveScale = %v, want 1", got)
	}
}

func TestNightcrowTelegraphChargeDamageAndInterrupt(t *testing.T) {
	const dt = stepTime
	w := newBattleWorld(t, 180, weaponBlade, heroFeiyue)
	e := enemyByID(w, w.addEnemy(kindCrow, w.player.pos.add(vec{200, 0})))
	if e == nil {
		t.Fatal("nightcrow was not added")
	}
	if e.maxHP != 24 || e.damage != 14 || e.chargeSpeed != 520 || e.radius != 21 || math.Abs(e.chargeTime-0.45) > 1e-9 {
		t.Fatalf("nightcrow stats = hp%d dmg%d speed%v radius%v chargeTime%v, want 24/14/520/21/0.45",
			e.maxHP, e.damage, e.chargeSpeed, e.radius, e.chargeTime)
	}

	e.cooldown = 0
	start := e.pos
	w.stepCrow(e, dt)
	if e.action != actTelegraph || math.Abs(e.actionTimer-0.5) > 1e-9 {
		t.Fatalf("crow first move = action %v timer %v, want a 0.5s telegraph", e.action, e.actionTimer)
	}
	if d := e.dir; d.x > -0.999 || math.Abs(d.y) > 1e-9 {
		t.Fatalf("crow telegraph dir = %v, want straight at the keeper (-1,0)", d)
	}
	if e.pos != start {
		t.Fatalf("crow moved during its telegraph: %v -> %v", start, e.pos)
	}
	for i := 0; i < 40 && e.action == actTelegraph; i++ {
		w.stepCrow(e, dt)
	}
	if e.action != actCharge || math.Abs(e.actionTimer-e.chargeTime) > 1e-9 || e.chargeHit {
		t.Fatalf("crow telegraph -> charge = action %v timer %v hit %v", e.action, e.actionTimer, e.chargeHit)
	}

	// The fixed-line charge reaches the stationary keeper and hurts exactly
	// once, even when two contact checks happen during the same charge.
	hpBefore := w.player.hp
	contact := false
	for i := 0; i < 40 && e.action == actCharge; i++ {
		w.stepCrow(e, dt)
		if e.pos.sub(w.player.pos).len() < e.radius+playerRadius {
			contact = true
			w.enemyTouch(e)
			w.enemyTouch(e)
		}
	}
	if !contact {
		t.Fatalf("crow charge never reached the keeper: crow=%v player=%v", e.pos, w.player.pos)
	}
	if hpBefore != 100 || w.player.hp != 100-14 {
		t.Fatalf("crow charge damage: hp %d -> %d, want 100 -> 86 (once, 14 damage)", hpBefore, w.player.hp)
	}
	if w.stageHits != 1 {
		t.Fatalf("crow charge registered stageHits = %d, want 1", w.stageHits)
	}
	if e.action != actRest || math.Abs(e.actionTimer-0.65) > 1e-9 || e.dir.len() != 0 {
		t.Fatalf("crow after charge = action %v timer %v dir %v, want rest 0.65 with cleared dir", e.action, e.actionTimer, e.dir)
	}
	if w.player.hp != 86 {
		t.Fatalf("crow resting contact hurt again: hp=%d", w.player.hp)
	}

	// An interrupting hit during the telegraph cancels the charge and starts
	// the recovery window immediately.
	e.action = actTelegraph
	e.actionTimer = 0.5
	e.dir = vec{-1, 0}
	e.cooldown = 0.9
	e.stun = 0
	e.chargeHit = false
	hp := e.hp
	w.hitEnemy(e, 10, vec{1, 0}, 40, 0.2, true, false)
	if e.hp != hp-10 || e.action != actRest || math.Abs(e.actionTimer-0.65) > 1e-9 {
		t.Fatalf("interrupted crow = hp%d action %v timer %v, want hp%d rest 0.65", e.hp, e.action, e.actionTimer, hp-10)
	}
	if e.dir.len() != 0 || e.chargeHit || math.Abs(e.stun-0.2) > 1e-9 {
		t.Fatalf("interrupted crow kept charge state: dir=%v hit=%v stun=%v", e.dir, e.chargeHit, e.stun)
	}
}

func TestLanternImpWindupSpawnsDelayedHazard(t *testing.T) {
	const dt = stepTime
	w := newBattleWorld(t, 190, weaponBlade, heroFeiyue)
	e := enemyByID(w, w.addEnemy(kindImp, w.player.pos.add(vec{240, 0})))
	if e == nil {
		t.Fatal("lantern imp was not added")
	}
	if e.maxHP != 36 || e.damage != 8 || e.shotDamage != 18 {
		t.Fatalf("lantern imp stats = hp%d dmg%d shot%d, want 36/8/18", e.maxHP, e.damage, e.shotDamage)
	}

	e.cooldown = 0
	w.stepImp(e, dt)
	if e.action != actWindup || math.Abs(e.actionTimer-0.35) > 1e-9 {
		t.Fatalf("imp first move = action %v timer %v, want a 0.35s windup", e.action, e.actionTimer)
	}
	if d := e.dir; d.x > -0.999 || math.Abs(d.y) > 1e-9 {
		t.Fatalf("imp windup dir = %v, want at the keeper (-1,0)", d)
	}
	if len(w.hazards) != 0 {
		t.Fatal("imp spawned its hazard before the windup finished")
	}
	for i := 0; i < 40 && len(w.hazards) == 0; i++ {
		w.stepImp(e, dt)
	}
	if len(w.hazards) != 1 {
		t.Fatalf("imp windup hazards = %d, want exactly 1", len(w.hazards))
	}
	h := w.hazards[0]
	if h.pos != w.player.pos || h.radius != 95 || h.damage != 18 || math.Abs(h.fuse-0.9) > 1e-9 || h.maxFuse != 0.9 {
		t.Fatalf("imp hazard = %+v, want a delayed 95-radius 18-damage rune on the keeper", h)
	}
	if e.action != actChase || e.actionTimer != 0 || math.Abs(e.cooldown-2.6) > 1e-9 {
		t.Fatalf("imp after windup = action %v timer %v cooldown %v, want chase/0/2.6", e.action, e.actionTimer, e.cooldown)
	}

	// The rune hurts a keeper still standing in it only when the fuse expires.
	hpBefore := w.player.hp
	for i := 0; i < 80 && len(w.hazards) > 0; i++ {
		w.stepHazards(dt)
	}
	if len(w.hazards) != 0 {
		t.Fatalf("imp hazard did not expire: %+v", w.hazards)
	}
	if hpBefore != 100 || w.player.hp != 100-18 {
		t.Fatalf("imp hazard damage: hp %d -> %d, want 100 -> 82", hpBefore, w.player.hp)
	}

	// Interrupting the windup cancels the pending rune and puts the imp on a
	// recovery cooldown.
	w2 := newBattleWorld(t, 191, weaponBlade, heroFeiyue)
	e2 := enemyByID(w2, w2.addEnemy(kindImp, w2.player.pos.add(vec{100, 0})))
	e2.action = actWindup
	e2.actionTimer = 0.2
	e2.cooldown = 1.0
	w2.hitEnemy(e2, 5, vec{1, 0}, 30, 0.1, true, false)
	if e2.action != actChase || e2.actionTimer != 0 || e2.cooldown < 0.8 || len(w2.hazards) != 0 {
		t.Fatalf("interrupted imp = action %v timer %v cooldown %v hazards %d, want chase/0/cooldown/hazards0",
			e2.action, e2.actionTimer, e2.cooldown, len(w2.hazards))
	}
	if e2.hp != e2.maxHP-5 || e2.knockLeft != 30 || e2.knockTime != 0.1 {
		t.Fatalf("interrupted imp hit = hp%d knock %v/%v, want hp%d knock 30/0.1", e2.hp, e2.knockLeft, e2.knockTime, e2.maxHP-5)
	}

	// Body contact uses its own touchCD (independent of spell cooldown): a
	// non-winding imp hurts once and knocks away without touching cooldown;
	// windup itself is not a contact hit, and an imp on 2.6s spell cooldown
	// can STILL deal body contact damage.
	w3 := newBattleWorld(t, 192, weaponBlade, heroFeiyue)
	e3 := enemyByID(w3, w3.addEnemy(kindImp, w3.player.pos.add(vec{10, 0})))
	e3.cooldown = 0
	e3.touchCD = 0
	e3.action = actChase
	w3.enemyTouch(e3)
	if w3.player.hp != 100-8 || math.Abs(e3.touchCD-0.8) > 1e-9 || e3.cooldown != 0 || e3.knockLeft != 60 || e3.knockTime != 0.18 {
		t.Fatalf("imp contact = hp%d touchCD %v cooldown %v knock %v/%v, want 92 / 0.8 / 0 / 60/0.18", w3.player.hp, e3.touchCD, e3.cooldown, e3.knockLeft, e3.knockTime)
	}
	w3.player.invuln = 0
	e3.touchCD = 0
	e3.action = actWindup
	w3.enemyTouch(e3)
	if w3.player.hp != 92 {
		t.Fatalf("imp contact hurt during windup: hp=%d", w3.player.hp)
	}
	// Spell cooldown of 2.6s from casting must not make the imp body-harmless.
	e3.action = actChase
	e3.cooldown = 2.6
	e3.touchCD = 0
	w3.player.invuln = 0
	w3.enemyTouch(e3)
	if w3.player.hp != 92-8 || math.Abs(e3.cooldown-2.6) > 1e-9 || math.Abs(e3.touchCD-0.8) > 1e-9 {
		t.Fatalf("imp on spell cooldown contact = hp%d cooldown %v touchCD %v, want 84 / 2.6 / 0.8", w3.player.hp, e3.cooldown, e3.touchCD)
	}
}

func TestShieldwardenGuardsFrontBreaksGuardAndBashes(t *testing.T) {
	const dt = stepTime
	w := newBattleWorld(t, 200, weaponBlade, heroFeiyue)
	e := enemyByID(w, w.addEnemy(kindWarden, w.player.pos.add(vec{0, -80})))
	if e == nil {
		t.Fatal("shield warden was not added")
	}
	if e.maxHP != 140 || e.damage != 18 || e.radius != 31 {
		t.Fatalf("warden stats = hp%d dmg%d radius%v, want 140/18/31", e.maxHP, e.damage, e.radius)
	}

	// Facing the keeper with its shield up: only 35% (ceil) gets through and a
	// block popup appears.
	e.action = actRest
	e.actionTimer = 999
	e.dir = vec{0, 1}
	w.hitEnemy(e, 40, vec{0, -1}, 0, 0, false, false)
	if want := 140 - 14; e.hp != want {
		t.Fatalf("frontal 40-damage hit left the warden at %d hp, want %d (ceil(40*0.35))", e.hp, want)
	}
	if !testHasPopup(w, "格挡") {
		t.Fatalf("frontal block did not emit the 格挡 popup: %+v", w.popups)
	}
	if e.knockLeft != 0 || e.knockTime != 0 {
		t.Fatalf("shielded warden was knocked back: %v/%v", e.knockLeft, e.knockTime)
	}

	// Facing away from the keeper: the same hit lands in full.
	e.dir = vec{0, -1}
	w.hitEnemy(e, 40, vec{0, 1}, 0, 0, false, false)
	if want := 140 - 14 - 40; e.hp != want {
		t.Fatalf("attack from behind left the warden at %d hp, want %d", e.hp, want)
	}

	// Any stun or interrupt duration breaks the guard; while broken the
	// warden takes full damage and cannot block until the break wears off.
	w2 := newBattleWorld(t, 201, weaponBlade, heroFeiyue)
	e2 := enemyByID(w2, w2.addEnemy(kindWarden, w2.player.pos.add(vec{0, -80})))
	e2.action = actRest
	e2.actionTimer = 999
	e2.dir = vec{0, 1}
	if !w2.wardenGuarding(e2) {
		t.Fatal("fresh warden should be guarding")
	}
	w2.hitEnemy(e2, 10, vec{0, -1}, 0, 0.3, false, false)
	if e2.hp != 140-4 || e2.stun != 0.3 || math.Abs(e2.guardBreak-1.3) > 1e-9 {
		t.Fatalf("guard break state = hp%d stun %v guardBreak %v, want 136 / 0.3 / 1.3", e2.hp, e2.stun, e2.guardBreak)
	}
	if w2.wardenGuarding(e2) {
		t.Fatal("guard still up after a stun broke it")
	}
	w2.hitEnemy(e2, 40, vec{0, -1}, 0, 0, false, false)
	if e2.hp != 136-40 {
		t.Fatalf("broken guard still reduced damage: hp=%d, want 96", e2.hp)
	}

	// The break lasts at least one second plus the triggering stun, then the
	// shield comes back up.
	e2.cooldown = 999
	for i := 0; i < 100 && (e2.guardBreak > 0 || e2.stun > 0); i++ {
		w2.stepEnemy(e2, dt)
	}
	if e2.guardBreak != 0 || e2.stun != 0 {
		t.Fatalf("guard break did not expire: guardBreak=%v stun=%v", e2.guardBreak, e2.stun)
	}
	if !w2.wardenGuarding(e2) {
		t.Fatal("warden did not raise its guard again after the break expired")
	}
	hp := e2.hp
	w2.hitEnemy(e2, 40, vec{0, -1}, 0, 0, false, false)
	if e2.hp != hp-14 {
		t.Fatalf("re-formed guard damage = %d, want 14", hp-e2.hp)
	}

	// The one-shot bash cone hits the keeper once and cannot hit behind.
	w3 := newBattleWorld(t, 202, weaponBlade, heroFeiyue)
	e3 := enemyByID(w3, w3.addEnemy(kindWarden, w3.player.pos.add(vec{0, -70})))
	e3.action = actBash
	e3.actionTimer = 0.18
	e3.dir = vec{0, 1}
	e3.chargeHit = false
	w3.enemyTouch(e3)
	if w3.player.hp != 100-18 || !e3.chargeHit || w3.stageHits != 1 {
		t.Fatalf("warden bash = hp%d chargeHit=%v hits=%d, want 82 / true / 1", w3.player.hp, e3.chargeHit, w3.stageHits)
	}
	w3.enemyTouch(e3)
	if w3.player.hp != 82 || w3.stageHits != 1 {
		t.Fatalf("warden bash hit twice: hp=%d hits=%d", w3.player.hp, w3.stageHits)
	}

	// Cone geometry: 141px reach, ±60° in front of e.dir.
	front := enemy{pos: vec{100, 100}, radius: 31, dir: vec{1, 0}}
	for _, tc := range []struct {
		name string
		at   vec
		want bool
	}{
		{"in front", vec{150, 100}, true},
		{"diagonal inside the cone", vec{200, 150}, true},
		{"perpendicular at the cone edge", vec{100 + 110*math.Cos(math.Pi/3), 100 + 110*math.Sin(math.Pi/3)}, true},
		{"beyond the cone angle", vec{100, 200}, false},
		{"behind", vec{50, 100}, false},
		{"out of reach", vec{100 + 142, 100}, false},
		{"on top of the warden", vec{100, 100}, true},
	} {
		if got := w.wardenBashHits(&front, tc.at); got != tc.want {
			t.Errorf("wardenBashHits(%s at %v) = %v, want %v", tc.name, tc.at, got, tc.want)
		}
	}
	noDir := enemy{pos: vec{100, 100}, radius: 31}
	if w.wardenBashHits(&noDir, vec{120, 100}) {
		t.Error("wardenBashHits returned true without a facing direction")
	}
	if w.wardenBashHits(&front, vec{-500, 100}) || w.wardenBashHits(&front, vec{50, 100}) {
		t.Error("wardenBashHits hit a point far outside the cone")
	}

	// Full AI cycle: chase -> telegraph (facing the keeper) -> bash -> rest with
	// cleared direction -> chase again.
	w4 := newBattleWorld(t, 203, weaponBlade, heroFeiyue)
	e4 := enemyByID(w4, w4.addEnemy(kindWarden, w4.player.pos.add(vec{0, -80})))
	e4.cooldown = 0
	w4.stepWarden(e4, dt)
	if e4.action != actTelegraph || math.Abs(e4.actionTimer-0.55) > 1e-9 || e4.dir.y < 0.999 {
		t.Fatalf("warden first move = action %v timer %v dir %v, want telegraph 0.55 facing the keeper", e4.action, e4.actionTimer, e4.dir)
	}
	for i := 0; i < 40 && e4.action == actTelegraph; i++ {
		w4.stepWarden(e4, dt)
	}
	if e4.action != actBash || math.Abs(e4.actionTimer-0.18) > 1e-9 || e4.chargeHit {
		t.Fatalf("warden telegraph -> bash = action %v timer %v hit %v", e4.action, e4.actionTimer, e4.chargeHit)
	}
	for i := 0; i < 20 && e4.action == actBash; i++ {
		w4.stepWarden(e4, dt)
	}
	if e4.action != actRest || math.Abs(e4.actionTimer-0.55) > 1e-9 || e4.dir.len() != 0 || e4.chargeHit {
		t.Fatalf("warden bash -> rest = action %v timer %v dir %v hit %v", e4.action, e4.actionTimer, e4.dir, e4.chargeHit)
	}
	for i := 0; i < 40 && e4.action == actRest; i++ {
		w4.stepWarden(e4, dt)
	}
	if e4.action != actChase || e4.actionTimer != 0 {
		t.Fatalf("warden rest -> chase = action %v timer %v", e4.action, e4.actionTimer)
	}
}

func TestPaperSplitsIntoPaperletsAndDealsContactDamage(t *testing.T) {
	const dt = stepTime
	w := newBattleWorld(t, 210, weaponBlade, heroFeiyue)
	paperIDs := make([]int, 0, 4)
	for i := range 4 {
		id := w.addEnemy(kindPaper, w.player.pos.add(vec{float64(100 + i*60), -100}))
		if enemyByID(w, id) == nil {
			t.Fatalf("paper %d was not added", i)
		}
		paperIDs = append(paperIDs, id)
	}
	first := enemyByID(w, paperIDs[0])
	if first.maxHP != 26 || first.damage != 9 || first.radius != 19 || first.speed != 145 {
		t.Fatalf("paper stats = hp%d dmg%d radius%v speed%v, want 26/9/19/145", first.maxHP, first.damage, first.radius, first.speed)
	}

	// Paper charges straight at the keeper at its full speed.
	start := first.pos
	wantDir := w.player.pos.sub(start).norm()
	w.stepPaper(first, dt)
	moved := first.pos.sub(start)
	if math.Abs(moved.len()-first.speed*dt) > 1e-9 {
		t.Fatalf("paper moved %v in one step, want speed*dt = %v", moved.len(), first.speed*dt)
	}
	if moved.norm().dot(wantDir) < 0.999999 {
		t.Fatalf("paper first step direction = %+v, want straight toward the keeper (%v)", moved, wantDir)
	}

	// Killing the four effigies splits each one into up to two scraps, capped
	// at six live scraps in total.
	wantScraps := []int{2, 4, 6, 6}
	for i, id := range paperIDs {
		e := enemyByID(w, id)
		if e == nil {
			t.Fatalf("paper %d vanished before it was killed", i)
		}
		w.hitEnemy(e, 999, vec{1, 0}, 0, 0, false, false)
		if e.hp != 0 {
			t.Fatalf("paper %d survived a lethal hit (hp=%d)", i, e.hp)
		}
		if got := countEnemyKind(w, kindPaperlet); got != wantScraps[i] {
			t.Fatalf("after killing %d paper(s): paperlets = %d, want %d", i+1, got, wantScraps[i])
		}
		if got := countEnemyKind(w, kindPaper); got != 4-i-1 {
			t.Fatalf("after killing %d paper(s): live paper = %d, want %d", i+1, got, 4-i-1)
		}
	}
	if w.kills != 4 || w.stageKills != 4 {
		t.Fatalf("paper kills = %d/%d, want 4/4", w.kills, w.stageKills)
	}

	var scrap *enemy
	for i := range w.enemies {
		if w.enemies[i].hp > 0 && w.enemies[i].kind == kindPaperlet {
			scrap = &w.enemies[i]
			break
		}
	}
	if scrap == nil {
		t.Fatal("no live paperlet after the split")
	}
	if scrap.maxHP != 10 || scrap.hp != 10 || scrap.damage != 6 || scrap.radius != 12 || scrap.speed != 160 || math.Abs(scrap.cooldown-0.6) > 1e-9 {
		t.Fatalf("paperlet stats = hp%d/%d dmg%d radius%v speed%v cooldown%v, want 10/10/6/12/160/0.6",
			scrap.hp, scrap.maxHP, scrap.damage, scrap.radius, scrap.speed, scrap.cooldown)
	}
	// A scrap does not split further.
	w.hitEnemy(scrap, 999, vec{1, 0}, 0, 0, false, false)
	if got := countEnemyKind(w, kindPaperlet); got != 5 {
		t.Fatalf("after killing one scrap: paperlets = %d, want 5", got)
	}

	// Pending scraps count against the cap too.
	w2 := newBattleWorld(t, 211, weaponBlade, heroFeiyue)
	for i := range 4 {
		w2.addEnemy(kindPaperlet, w2.player.pos.add(vec{float64(80 + i*40), -120}))
	}
	w2.pending = append(w2.pending,
		pendingSpawn{kind: kindPaperlet, pos: w2.player.pos.add(vec{-100, -100}), timer: 0.5},
		pendingSpawn{kind: kindPaperlet, pos: w2.player.pos.add(vec{-140, -100}), timer: 0.5},
	)
	w2.spawnPaperlets(w2.player.pos)
	if got := countEnemyKind(w2, kindPaperlet); got != 4 {
		t.Fatalf("spawnPaperlets ignored pending scraps: paperlets = %d, want 4", got)
	}
	w2.pending = w2.pending[:1]
	w2.spawnPaperlets(w2.player.pos)
	if got := countEnemyKind(w2, kindPaperlet); got != 5 {
		t.Fatalf("spawnPaperlets with one pending slot free: paperlets = %d, want 5", got)
	}

	// Contact: a paper and a scrap each hurt once and go on a short cooldown;
	// the hurt invulnerability alone is not what stops the second touch.
	w3 := newBattleWorld(t, 212, weaponBlade, heroFeiyue)
	pc := enemyByID(w3, w3.addEnemy(kindPaper, w3.player.pos.add(vec{10, 0})))
	pc.cooldown = 0
	w3.enemyTouch(pc)
	if w3.player.hp != 100-9 || math.Abs(pc.cooldown-0.7) > 1e-9 || pc.knockLeft != 50 || pc.knockTime != 0.18 {
		t.Fatalf("paper contact = hp%d cooldown %v knock %v/%v, want 91 / 0.7 / 50/0.18", w3.player.hp, pc.cooldown, pc.knockLeft, pc.knockTime)
	}
	w3.player.invuln = 0
	w3.enemyTouch(pc)
	if w3.player.hp != 91 {
		t.Fatalf("paper contact hurt again while on cooldown: hp=%d", w3.player.hp)
	}
	pc.cooldown = 0
	w3.player.invuln = 0
	lp := &enemy{kind: kindPaperlet, hp: 10, radius: 12, damage: 6, cooldown: 0, pos: w3.player.pos.add(vec{-10, 0})}
	before := w3.player.hp
	w3.enemyTouch(lp)
	if want := before - 6; w3.player.hp != want || math.Abs(lp.cooldown-0.7) > 1e-9 || lp.knockLeft != 50 {
		t.Fatalf("paperlet contact = hp%d cooldown %v knock %v, want %d / 0.7 / 50", w3.player.hp, lp.cooldown, lp.knockLeft, want)
	}
}

func TestNewEnemiesScaleStatsByStage(t *testing.T) {
	cases := []struct {
		kind enemyKind
		name string
		hp   [3]int
		dmg  [3]int
		shot [3]int
	}{
		{kindCrow, "nightcrow", [3]int{24, 28, 31}, [3]int{14, 15, 17}, [3]int{0, 0, 0}},
		{kindImp, "lanternimp", [3]int{36, 41, 47}, [3]int{8, 9, 10}, [3]int{18, 20, 22}},
		{kindWarden, "shieldwarden", [3]int{140, 161, 182}, [3]int{18, 20, 22}, [3]int{0, 0, 0}},
		{kindPaper, "paper", [3]int{26, 30, 34}, [3]int{9, 10, 11}, [3]int{0, 0, 0}},
		{kindPaperlet, "paperlet", [3]int{10, 12, 13}, [3]int{6, 7, 7}, [3]int{0, 0, 0}},
		{kindBellPriest, "bellpriest", [3]int{64, 74, 83}, [3]int{10, 11, 12}, [3]int{10, 11, 12}},
		{kindCandlePuppet, "candlepuppet", [3]int{48, 55, 62}, [3]int{12, 13, 14}, [3]int{18, 20, 22}},
	}
	for _, tc := range cases {
		for stage := range 3 {
			w := newWorld(uint64(220 + stage))
			w.stage = stage
			id := w.addEnemy(tc.kind, vec{640, 300})
			e := enemyByID(w, id)
			if e == nil {
				t.Fatalf("%s stage %d was not added", tc.name, stage+1)
			}
			if e.maxHP != tc.hp[stage] || e.hp != tc.hp[stage] || e.damage != tc.dmg[stage] || e.shotDamage != tc.shot[stage] {
				t.Errorf("%s stage %d stats = hp %d/%d dmg %d shot %d, want hp %d dmg %d shot %d",
					tc.name, stage+1, e.hp, e.maxHP, e.damage, e.shotDamage, tc.hp[stage], tc.dmg[stage], tc.shot[stage])
			}
		}
	}
}
