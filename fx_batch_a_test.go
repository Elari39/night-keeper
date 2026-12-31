package main

import (
	"math"
	"math/rand/v2"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

func newBatchAFXWorld() *world {
	return &world{fxRng: rand.New(rand.NewPCG(7, 11))}
}

// TestFXBatchAZeroHitstopChangeLock pins the "默认零 hitstop 改动版" contract:
// weapon hit FX restyling must never add new global hitstop or camera shake
// pulses beyond the exact legacy crossbow bolt / sun arrow rhythm.
func TestFXBatchAZeroHitstopChangeLock(t *testing.T) {
	cases := []struct {
		shape     projectileShape
		wantStop  int
		wantShake float64
	}{
		{projArrow, 0, 0},
		{projBolt, 2, 5},
		{projOrb, 0, 0},
		{projChakram, 0, 0},
		{projSunArrow, 2, 8},
		{projStar, 0, 0},
		{projSwordWave, 0, 0},
	}
	for _, tc := range cases {
		w := newBatchAFXWorld()
		w.projectileImpactRhythm(tc.shape)
		if w.hitstop != tc.wantStop || math.Abs(w.shake-tc.wantShake) > 1e-9 {
			t.Fatalf("shape %d impact rhythm = (hitstop=%d, shake=%v), want (%d, %v)", tc.shape, w.hitstop, w.shake, tc.wantStop, tc.wantShake)
		}
	}

	// Direct weapon body hits (bow, staff, chakram, starling, star ring, sword wave)
	// must not introduce hitstop inside emitBodyHitFX.
	for _, kind := range []hitFXKind{
		hitFXBow, hitFXStaff, hitFXChakramOut, hitFXChakramReturn,
		hitFXStarRing, hitFXSwordWave, hitFXStarSplash, hitFXStarling, hitFXBladeFinisher,
	} {
		w := newBatchAFXWorld()
		w.player.pos = vec{0, 0}
		e := &enemy{kind: kindMist, pos: vec{100, 0}, hp: 500, maxHP: 500, radius: 22, dir: vec{1, 0}}
		w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: kind, primary: true}, false, false, false)
		if w.hitstop != 0 {
			t.Fatalf("fxKind %d modified hitstop to %d", kind, w.hitstop)
		}
	}
}

// TestFXBatchAWeaponPalettesAndVariants verifies weapon-specific impact geometry
// and palette routing, and that spirit cyan (fxCyan) is never used for weapon hits.
func TestFXBatchAWeaponPalettesAndVariants(t *testing.T) {
	weaponKinds := []hitFXKind{
		hitFXBlade, hitFXBladeFinisher, hitFXGreatsword, hitFXBow, hitFXCrossbow,
		hitFXStaff, hitFXChakramOut, hitFXChakramReturn, hitFXSunArrow,
		hitFXStarRing, hitFXSwordWave, hitFXStarSplash, hitFXStarling, hitFXUltBurst,
	}
	for _, kind := range weaponKinds {
		w := newBatchAFXWorld()
		w.player.pos = vec{0, 0}
		e := &enemy{kind: kindMist, pos: vec{100, 0}, hp: 500, maxHP: 500, radius: 22, dir: vec{1, 0}}
		w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: kind, primary: true}, false, false, false)
		if kind == hitFXStarSplash {
			// 溅星 mini-bolts are light procs: sparks only, never full impact novas.
			if len(w.impacts) != 0 {
				t.Fatalf("star splash proc must not emit full impact novas")
			}
		} else if len(w.impacts) == 0 {
			t.Fatalf("fxKind %d emitted no impact", kind)
		}
		if len(w.particles) == 0 {
			t.Fatalf("fxKind %d emitted no particles", kind)
		}
		for _, im := range w.impacts {
			if im.color == fxCyan {
				t.Fatalf("fxKind %d used spirit-cyan impact", kind)
			}
			// Contact point must sit on the struck surface, not buried at e.pos.
			if im.pos == e.pos {
				t.Fatalf("fxKind %d impact buried at enemy origin", kind)
			}
		}
		for _, p := range w.particles {
			if p.color == fxCyan {
				t.Fatalf("fxKind %d used spirit-cyan particle", kind)
			}
		}
	}

	// Palette spot checks.
	w := newBatchAFXWorld()
	w.player.pos = vec{0, 0}
	e := &enemy{kind: kindMist, pos: vec{100, 0}, hp: 500, maxHP: 500, radius: 22, dir: vec{1, 0}}
	w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: hitFXBow, primary: true}, false, false, false)
	if w.impacts[0].color != fxJade {
		t.Fatalf("bow impact color = %v, want fxJade", w.impacts[0].color)
	}
	w.impacts = nil
	w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: hitFXStarling, primary: true}, false, false, false)
	if w.impacts[0].color != fxMoonSilver {
		t.Fatalf("starling impact color = %v, want fxMoonSilver", w.impacts[0].color)
	}

	// Guard block: bronze shield impact, no heavy flag, no kick, no ground wave.
	w = newBatchAFXWorld()
	w.player.pos = vec{0, 0}
	w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: hitFXBlade, primary: true}, false, true, false)
	if len(w.impacts) != 1 || w.impacts[0].variant != impactGuard || w.impacts[0].color != fxBronze || w.impacts[0].heavy {
		t.Fatalf("guard impact mismatch: %+v", w.impacts)
	}
	if w.kick.len() != 0 || len(w.shockwaves) != 0 {
		t.Fatal("guard block must not add camera kick or ground waves")
	}

	// Bell membrane: single bronze bell ripple, no stacked heavy nova, no kick.
	w = newBatchAFXWorld()
	w.player.pos = vec{0, 0}
	w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: hitFXGreatsword, primary: true}, false, false, true)
	if len(w.impacts) != 1 || w.impacts[0].variant != impactBell || w.impacts[0].color != fxBronze {
		t.Fatalf("bell impact mismatch: %+v", w.impacts)
	}
	if w.kick.len() != 0 || len(w.shockwaves) != 0 {
		t.Fatal("bell membrane hit must not stack kick or ground waves")
	}

	// Guard-break shatter (破影 bypassGuard frontal on warden): impactShatter + partShard.
	w = newBatchAFXWorld()
	w.player.pos = vec{100, 0}
	warden := &enemy{kind: kindWarden, pos: vec{150, 0}, hp: 500, maxHP: 500, radius: 31, dir: vec{-1, 0}}
	w.emitBodyHitFX(warden, vec{1, 0}, hitFeedback{fxKind: hitFXBlade, primary: true, bypassGuard: true}, false, false, false)
	foundShatter, foundShard := false, false
	for _, im := range w.impacts {
		if im.variant == impactShatter {
			foundShatter = true
		}
	}
	for _, p := range w.particles {
		if p.shape == partShard {
			foundShard = true
		}
	}
	if !foundShatter || !foundShard {
		t.Fatalf("guard shatter missing FX: shatter=%v shard=%v", foundShatter, foundShard)
	}

	// Mechanic proc (noProc, non-primary) and splashSub: minimal traces, no impact/kick.
	for _, fb := range []hitFeedback{
		{noProc: true, primary: false},
		{fxKind: hitFXStaff, splashSub: true},
	} {
		w = newBatchAFXWorld()
		w.player.pos = vec{0, 0}
		w.emitBodyHitFX(e, vec{1, 0}, fb, false, false, false)
		if len(w.impacts) != 0 || w.kick.len() != 0 || len(w.particles) == 0 {
			t.Fatalf("proc/splashSub trace too loud: fb=%+v impacts=%d kick=%v parts=%d", fb, len(w.impacts), w.kick, len(w.particles))
		}
	}
}

// TestFXBatchAPoolTierEvictionAndCaps verifies saturated pools evict low tiers
// first, never evict strictly higher tiers, and always append accepted items at
// the tail while keeping exact cap lengths.
func TestFXBatchAPoolTierEvictionAndCaps(t *testing.T) {
	w := newBatchAFXWorld()
	for range maxParticles {
		w.pushParticle(particle{life: 1, tier: 3, color: fxCream})
	}
	w.pushParticle(particle{life: 1, tier: 0, color: fxRed})
	if len(w.particles) != maxParticles || w.particles[maxParticles-1].color == fxRed {
		t.Fatal("tier-0 particle must not evict a full tier-3 pool")
	}
	for i := range w.particles {
		if i%3 == 0 {
			w.particles[i].tier = 0
		}
	}
	w.pushParticle(particle{life: 1, tier: 1, color: fxJade})
	if len(w.particles) != maxParticles || w.particles[maxParticles-1].color != fxJade {
		t.Fatal("tier-1 particle should replace a tier-0 victim and land at tail")
	}

	w = newBatchAFXWorld()
	for range maxImpacts {
		w.addImpactStyled(vec{}, vec{1, 0}, 20, 0.2, false, fxGold, impactHeavy, 3)
	}
	w.addImpactStyled(vec{}, vec{1, 0}, 20, 0.2, false, fxRed, impactNormal, 1)
	if len(w.impacts) != maxImpacts || w.impacts[maxImpacts-1].color == fxRed {
		t.Fatal("tier-1 impact must not evict tier-3 impacts")
	}
	w.impacts[5].tier = 1
	w.impacts[5].color = fxViolet
	w.addImpactStyled(vec{}, vec{1, 0}, 20, 0.2, false, fxRed, impactNormal, 1)
	if len(w.impacts) != maxImpacts || w.impacts[maxImpacts-1].color != fxRed {
		t.Fatal("tier-1 impact must evict the tier-1 victim and land at tail")
	}

	w = newBatchAFXWorld()
	for range maxShockwaves {
		w.addPlayerWave(vec{}, 50, 0.3, fxGold, true, 3)
	}
	w.addShockwave(vec{}, 50, 0.3, fxCyan) // default tier 2
	if len(w.shockwaves) != maxShockwaves || w.shockwaves[maxShockwaves-1].color == fxCyan {
		t.Fatal("tier-2 shockwave must not evict tier-3 ultimate rings")
	}
	w.addPlayerWave(vec{}, 50, 0.3, fxBronze, true, 3)
	if len(w.shockwaves) != maxShockwaves || w.shockwaves[maxShockwaves-1].color != fxBronze {
		t.Fatal("tier-3 shockwave must append at tail after eviction")
	}
}

// TestFXBatchAHotFXZeroAlloc checks saturated hot-path FX emission and stepping
// perform zero heap allocations.
func TestFXBatchAHotFXZeroAlloc(t *testing.T) {
	w := newBatchAFXWorld()
	w.player.pos = vec{0, 0}
	e := &enemy{kind: kindMist, pos: vec{100, 0}, hp: 100000, maxHP: 100000, radius: 22, dir: vec{1, 0}}
	w.particles = make([]particle, 0, maxParticles)
	w.impacts = make([]impactFX, 0, maxImpacts)
	w.shockwaves = make([]shockwave, 0, maxShockwaves)
	for range maxParticles {
		w.pushParticle(particle{life: 0.5, tier: 1})
	}
	for range maxImpacts {
		w.addImpactStyled(vec{}, vec{1, 0}, 20, 0.2, false, fxGold, impactNormal, 1)
	}
	for range maxShockwaves {
		w.addPlayerWave(vec{}, 50, 0.3, fxGold, true, 1)
	}
	// Warm up once so slices/backing arrays settle.
	w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: hitFXGreatsword, primary: true}, false, false, false)
	w.stepFX(1.0 / 60.0)

	allocs := testing.AllocsPerRun(200, func() {
		w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: hitFXCritTestKind(), primary: true}, false, false, false)
		w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: hitFXBladeFinisher, crit: true, primary: true}, false, false, false)
		w.stepFX(1.0 / 60.0)
		// Keep pools saturated so eviction paths are measured too.
		for range 12 {
			w.pushParticle(particle{life: 0.4, tier: 1})
		}
	})
	if allocs != 0 {
		t.Fatalf("hot FX emit/step allocated %.2f times per run, want 0", allocs)
	}
}

func hitFXCritTestKind() hitFXKind { return hitFXGreatsword }

func BenchmarkEmitBodyHitFXHotPath(b *testing.B) {
	w := newBatchAFXWorld()
	w.player.pos = vec{0, 0}
	e := &enemy{kind: kindMist, pos: vec{100, 0}, hp: 1e9, maxHP: 1e9, radius: 22, dir: vec{1, 0}}
	w.particles = make([]particle, 0, maxParticles)
	w.impacts = make([]impactFX, 0, maxImpacts)
	w.shockwaves = make([]shockwave, 0, maxShockwaves)
	b.ReportAllocs()
	for b.Loop() {
		w.emitBodyHitFX(e, vec{1, 0}, hitFeedback{fxKind: hitFXBlade, primary: true}, false, false, false)
		w.stepFX(1.0 / 60.0)
	}
}

// TestFXBatchAStarlingWingsAndBurstStyles checks rendering-level invariants:
// starling bolts draw paired butterfly wings (left/right mirror extent wider than
// a plain star), and burst styles decouple palette from seal geometry.
func TestFXBatchAStarlingWingsAndBurstStyles(t *testing.T) {
	g := newNightGame(mustArt(t), false, 41)
	w := g.w
	w.state = stateBattle

	homing := projectile{shape: projStar, homing: true, radius: 11, age: 0.21, vel: vec{300, 0}}
	plain := projectile{shape: projStar, radius: 11, age: 0.21, vel: vec{300, 0}}
	at := vec{640, 360}
	imgWing := renderEffectCanvas(t, func(pt *ui.Painter) {
		g.drawStarShot(pt, &homing, at, 0)
	})
	imgPlain := renderEffectCanvas(t, func(pt *ui.Painter) {
		g.drawStarShot(pt, &plain, at, 0)
	})
	// Compare against a plain star on the same canvas so background color is
	// cancelled out; wings must add pixels on BOTH flanks beyond the star body.
	upperDiff, lowerDiff := 0, 0
	for y := 336; y < 384; y++ {
		for x := 620; x < 660; x++ {
			r1, g1, b1, a1 := imgWing.At(x, y).RGBA()
			r2, g2, b2, a2 := imgPlain.At(x, y).RGBA()
			if r1 == r2 && g1 == g2 && b1 == b2 && a1 == a2 {
				continue
			}
			dx, dy := float64(x)-640, float64(y)-360
			if math.Hypot(dx, dy) > 15 {
				if dy < 0 {
					upperDiff++
				} else {
					lowerDiff++
				}
			}
		}
	}
	if upperDiff < 12 || lowerDiff < 12 {
		t.Fatalf("starling butterfly wings not visible on both flanks: upper=%d lower=%d", upperDiff, lowerDiff)
	}

	// Legacy fxCyan burst inference still maps to QTE seal; fxGold maps to sword seal;
	// explicit star-ring burst style renders violet/gold (blue-violet dominates green).
	w.bursts = nil
	w.addBurstFX(at, 170, 0.5, fxCyan)
	w.addBurstFX(at, 170, 0.5, fxGold)
	if w.bursts[0].style != burstQTE || w.bursts[1].style != burstSword {
		t.Fatalf("legacy burst inference changed: %v, %v", w.bursts[0].style, w.bursts[1].style)
	}
	w.bursts = nil
	w.addBurstFXStyle(at, 170, 0.5, fxViolet, burstStarRing)
	w.stepFX(0.12)
	imgRing := renderEffectCanvas(t, g.drawBursts)
	violetPx, cyanPx := 0, 0
	for y := 260; y < 460; y += 2 {
		for x := 540; x < 740; x += 2 {
			r, gg, b, _ := imgRing.At(x, y).RGBA()
			if b > 0x5000 && r > 0x3000 && b > gg+0x1800 {
				violetPx++
			}
			if gg > 0x6000 && b > 0x6000 && r < gg-0x1800 {
				cyanPx++
			}
		}
	}
	if violetPx < 20 || cyanPx > violetPx/4 {
		t.Fatalf("star ring seal should read violet+gold (violetPx=%d cyanPx=%d)", violetPx, cyanPx)
	}
}

// TestFXBatchAVisualContactSheets renders review PNGs into NIGHTKEEPER_SNAPSHOT_DIR
// for manual ViewImage inspection. It never writes into docs/preview/.
func TestFXBatchAVisualContactSheets(t *testing.T) {
	out := os.Getenv("NIGHTKEEPER_SNAPSHOT_DIR")
	if out == "" {
		t.Skip("set NIGHTKEEPER_SNAPSHOT_DIR to render FX review sheets")
	}

	// 1. Wind-bell bow (jade arrows + trails + jade body hits on real enemies).
	g := battleArtFixture(t, heroFeiyue, weaponBow, 1)
	w := g.w
	w.player.pos = vec{420, 470}
	w.player.prev = w.player.pos
	g.ui.settle(w)
	idA := w.addEnemy(kindStone, vec{920, 462})
	idB := w.addEnemy(kindMist, vec{1010, 386})
	for _, pos := range []vec{{510, 466}, {620, 470}, {735, 466}, {835, 462}} {
		w.projectiles = append(w.projectiles, projectile{pos: pos, prev: pos.sub(vec{40, 0}), vel: vec{980, 0}, radius: 8, damage: 20, life: 1.2, shape: projArrow, friendly: true})
	}
	w.emitBodyHitFX(mustEnemy(t, w, idA), vec{1, 0}, hitFeedback{fxKind: hitFXBow, primary: true}, false, false, false)
	w.emitBodyHitFX(mustEnemy(t, w, idB), vec{1, 0}, hitFeedback{fxKind: hitFXBow, primary: true, crit: true}, false, false, false)
	w.stepFX(0.028)
	saveGameFrame(t, g, "fx_a_bow_jade.png")

	// 2. Heavy crossbow + sun arrow (copper-gold bolts, heavy impact, sun wave).
	g = battleArtFixture(t, heroFeiyue, weaponCrossbow, 2)
	w = g.w
	w.player.pos = vec{420, 470}
	w.player.prev = w.player.pos
	g.ui.settle(w)
	idC := w.addEnemy(kindStone, vec{930, 468})
	idD := w.addEnemy(kindMist, vec{980, 336})
	for _, pos := range []vec{{530, 468}, {680, 470}, {800, 468}} {
		w.projectiles = append(w.projectiles, projectile{pos: pos, prev: pos.sub(vec{50, 0}), vel: vec{820, 0}, radius: 11, damage: 30, life: 1.2, shape: projBolt, friendly: true})
	}
	w.projectiles = append(w.projectiles, projectile{pos: vec{740, 336}, prev: vec{680, 336}, vel: vec{1150, 0}, radius: 13, damage: 60, life: 1.4, shape: projSunArrow, friendly: true, ultCast: 7})
	w.emitBodyHitFX(mustEnemy(t, w, idC), vec{1, 0}, hitFeedback{fxKind: hitFXCrossbow, primary: true}, false, false, false)
	w.emitBodyHitFX(mustEnemy(t, w, idD), vec{1, 0}, hitFeedback{fxKind: hitFXSunArrow, primary: true}, false, false, false)
	w.stepFX(0.025)
	saveGameFrame(t, g, "fx_a_crossbow_sun.png")

	// 3. Staff starfire orbs + star-ring ultimate seal + violet-gold impact.
	g = battleArtFixture(t, heroQingzhi, weaponStaff, 3)
	w = g.w
	w.player.pos = vec{440, 460}
	w.player.prev = w.player.pos
	g.ui.settle(w)
	idE := w.addEnemy(kindStone, vec{950, 456})
	idF := w.addEnemy(kindCrow, vec{1010, 350})
	for _, pos := range []vec{{540, 440}, {655, 455}, {770, 452}} {
		w.projectiles = append(w.projectiles, projectile{pos: pos, prev: pos.sub(vec{30, 0}), vel: vec{520, 0}, radius: 10, damage: 25, life: 2, shape: projOrb, friendly: true, homing: true})
	}
	w.emitBodyHitFX(mustEnemy(t, w, idE), vec{1, 0}, hitFeedback{fxKind: hitFXStarRing, primary: true}, false, false, false)
	w.emitBodyHitFX(mustEnemy(t, w, idF), vec{1, 0}, hitFeedback{fxKind: hitFXStaff, primary: true}, false, false, false)
	w.addBurstFXStyle(w.player.pos.add(vec{110, -30}), 170, 0.5, fxViolet, burstStarRing)
	w.stepFX(0.12)
	saveGameFrame(t, g, "fx_a_staff_star_ring.png")

	// 4. Starling passive butterfly wings + sword-wave rune blade waves.
	g = battleArtFixture(t, heroXingli, weaponBlade, 4)
	w = g.w
	w.player.pos = vec{430, 430}
	w.player.prev = w.player.pos
	g.ui.settle(w)
	idG := w.addEnemy(kindStone, vec{1000, 420})
	for i, pos := range []vec{{560, 350}, {660, 395}, {765, 340}, {865, 390}} {
		vel := vec{420, 0}
		if i%2 == 1 {
			vel = vec{380, -70}
		}
		w.projectiles = append(w.projectiles, projectile{pos: pos, prev: pos.sub(vel.scale(0.04)), vel: vel, radius: 11, damage: 26, life: 1.6, shape: projStar, friendly: true, homing: true, homingRange: 900, turnRate: 4.5})
	}
	for _, pos := range []vec{{620, 488}, {760, 492}} {
		w.projectiles = append(w.projectiles, projectile{pos: pos, prev: pos.sub(vec{60, 0}), vel: vec{540, 0}, radius: 14, damage: 26, life: 1.2, shape: projSwordWave, friendly: true})
	}
	w.emitBodyHitFX(mustEnemy(t, w, idG), vec{1, 0}, hitFeedback{fxKind: hitFXStarling, primary: true}, false, false, false)
	saveGameFrame(t, g, "fx_a_starling_swordwave.png")

	// 5. Guard block + bell membrane + crit + greatsword heavy impact geometry board.
	g = battleArtFixture(t, heroBailu, weaponGreatsword, 2)
	w = g.w
	w.player.pos = vec{420, 380}
	w.player.facing = vec{1, 0}
	guardE := &enemy{kind: kindWarden, pos: vec{620, 310}, hp: 500, maxHP: 500, radius: 31, dir: vec{-1, 0}}
	bellE := &enemy{kind: kindMist, pos: vec{620, 460}, hp: 500, maxHP: 500, radius: 24, bellShieldT: 2, dir: vec{-1, 0}}
	shatterE := &enemy{kind: kindWarden, pos: vec{810, 310}, hp: 500, maxHP: 500, radius: 31, dir: vec{-1, 0}}
	critE := &enemy{kind: kindStone, pos: vec{810, 460}, hp: 500, maxHP: 500, radius: 26, dir: vec{-1, 0}}
	w.enemies = append(w.enemies, *guardE, *bellE, *shatterE, *critE)
	w.emitBodyHitFX(&w.enemies[0], vec{1, 0}, hitFeedback{fxKind: hitFXGreatsword, primary: true}, false, true, false)
	w.emitBodyHitFX(&w.enemies[1], vec{1, 0}, hitFeedback{fxKind: hitFXGreatsword, primary: true}, false, false, true)
	w.emitBodyHitFX(&w.enemies[2], vec{1, 0}, hitFeedback{fxKind: hitFXGreatsword, primary: true, bypassGuard: true}, false, false, false)
	w.emitBodyHitFX(&w.enemies[3], vec{1, 0}, hitFeedback{fxKind: hitFXGreatsword, primary: true, crit: true}, false, false, false)
	w.stepFX(0.035)
	saveGameFrame(t, g, "fx_a_guard_bell_crit.png")

	// 6. Unobstructed impact-grammar board: all six variants on a dark stage
	// backdrop so geometry and colour tint can be inspected cleanly.
	board := newBatchAFXWorld()
	type slot struct {
		pos     vec
		kind    impactKind
		col     fxColor
		size    float64
		heavy   bool
		life, a float64
	}
	slots := []slot{
		{vec{220, 220}, impactNormal, fxJade, 16, false, 0.16, 0.025},
		{vec{480, 220}, impactCleave, fxGold, 24, false, 0.16, 0.03},
		{vec{760, 220}, impactHeavy, fxEmberCopper, 33, true, 0.24, 0.04},
		{vec{1040, 220}, impactCrit, fxGold, 34, true, 0.22, 0.04},
		{vec{360, 470}, impactGuard, fxBronze, 34, false, 0.18, 0.03},
		{vec{640, 470}, impactShatter, fxGold, 38, false, 0.24, 0.045},
		{vec{920, 470}, impactBell, fxBronze, 28, false, 0.22, 0.04},
	}
	for _, s := range slots {
		board.impacts = append(board.impacts, impactFX{pos: s.pos, dir: vec{1, 0}, age: s.a, life: s.life, size: s.size, color: s.col, heavy: s.heavy, variant: s.kind, tier: 1})
	}
	g.w.impacts = board.impacts
	boardImg := renderEffectCanvas(t, func(pt *ui.Painter) {
		pt.Fill(ui.Rect{X: 0, Y: 0, W: float32(canvasW), H: float32(canvasH)}, ui.RGB(14, 18, 30), 0)
		g.drawImpacts(pt)
	})
	writeFramePNG(t, boardImg, "fx_a_impact_grammar_board.png")
}
