package main

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
)

func approxDuration(d time.Duration, seconds float64) bool {
	return math.Abs(d.Seconds()-seconds) < 0.01
}

func TestBGMStationsAreStereoLoopableAndClipped(t *testing.T) {
	if testing.Short() {
		t.Skip("real multi-megabyte BGM PCM synthesis skipped in -short; engine state machine uses fake builders")
	}
	cases := []struct {
		st   bgmStation
		bpm  float64
		bars int
	}{
		{bgmTitle, bgmTitleBPM, bgmTitleBars},
		{bgmBattle, bgmBattleBPM, bgmBattleBars},
		{bgmBoss, bgmBossBPM, bgmBossBars},
	}
	for _, tc := range cases {
		t.Run(tc.st.String(), func(t *testing.T) {
			pcm := buildBGMPCM(tc.st)
			wantFrames := int(math.Round(float64(tc.bars*4) * 60 / tc.bpm * bgmRate))
			if len(pcm) != wantFrames*2 {
				t.Fatalf("stereo PCM samples = %d, want %d (frames=%d)", len(pcm), wantFrames*2, wantFrames)
			}
			// Check stereo duration from the SAME pcm slice (avoids the old
			// second buildBGM synthesis of title just to read Duration()).
			if snd := audio.NewSound(bgmRate, 2, pcm); !approxDuration(snd.Duration(), float64(tc.bars*4)*60/tc.bpm) {
				t.Fatalf("%s sound duration = %v", tc.st, snd.Duration())
			}
			var sumSq float64
			peak, peakL, peakR := 0.0, 0.0, 0.0
			diffLR, adjacent := 0.0, 0.0
			for i := 0; i < len(pcm); i += 2 {
				l, r := float64(pcm[i]), float64(pcm[i+1])
				if math.IsNaN(l) || math.IsNaN(r) || math.IsInf(l, 0) || math.IsInf(r, 0) {
					t.Fatalf("non-finite sample at frame %d", i/2)
				}
				if a := math.Abs(l); a > peakL {
					peakL = a
				}
				if a := math.Abs(r); a > peakR {
					peakR = a
				}
				peak = max(peak, peakL, peakR)
				sumSq += l*l + r*r
				diffLR += math.Abs(l - r)
				if i >= 2 {
					adjacent += math.Abs(l-float64(pcm[i-2])) + math.Abs(r-float64(pcm[i-1]))
				}
			}
			rms := math.Sqrt(sumSq / float64(len(pcm)))
			if peak <= 0.15 || peak > 0.970001 {
				t.Fatalf("peak = %.4f, want in (0.15, 0.97]", peak)
			}
			if peakL < 0.1 || peakR < 0.1 {
				t.Fatalf("one channel is nearly silent: L=%.4f R=%.4f", peakL, peakR)
			}
			if rms < 0.06 || rms > 0.25 {
				t.Fatalf("RMS = %.4f, want in [0.06, 0.25]", rms)
			}
			if diffLR/float64(len(pcm)/2) < 0.002 {
				t.Fatalf("stereo image looks collapsed: mean |L-R| = %.6f", diffLR/float64(len(pcm)/2))
			}
			// The loop is painted circularly, so the wrap-around jump should be
			// ordinary waveform motion, not a seam click.
			seam := math.Abs(float64(pcm[0])-float64(pcm[len(pcm)-2])) +
				math.Abs(float64(pcm[1])-float64(pcm[len(pcm)-1]))
			avgStep := adjacent / float64(wantFrames-1)
			if seam > max(0.35, avgStep*12) {
				t.Fatalf("loop seam jump %.4f looks like a click (avg step %.4f)", seam, avgStep)
			}
		})
	}

	war := buildBossWarDrums()
	if !approxDuration(war.Duration(), bgmBossBars*4*60/bgmBossBPM) {
		t.Fatalf("boss war drums duration = %v; channels or frame count are wrong", war.Duration())
	}
}

func TestMusicCueFollowsGameFlow(t *testing.T) {
	w := newWorld(5)
	if cue := musicCueFor(w, true); cue.station != bgmTitle || cue.gain != 1 || cue.drums {
		t.Fatalf("title cue = %+v", cue)
	}
	w.EnterSetup()
	if cue := musicCueFor(w, true); cue.station != bgmTitle || cue.gain != 1 || cue.drums {
		t.Fatalf("setup cue = %+v, want the title theme", cue)
	}

	if !w.StartRun() {
		t.Fatal("StartRun rejected the default loadout")
	}
	if cue := musicCueFor(w, true); cue.station != bgmBattle || cue.gain != 1 {
		t.Fatalf("intro cue = %+v", cue)
	}
	w.BeginBattle()
	if cue := musicCueFor(w, true); cue.station != bgmBattle {
		t.Fatalf("battle cue = %+v", cue)
	}

	// The last wave of the final stage uses the boss theme, with war drums
	// joining only while a living phase-two boss is on the field.
	w.clearBattlefield()
	w.stage = len(stageDefs) - 1
	w.wave = w.waveCount() - 1
	w.enemies = append(w.enemies, enemy{kind: kindBoss, hp: 300, maxHP: 520, phase: 1, radius: 48})
	if cue := musicCueFor(w, true); cue.station != bgmBoss || cue.drums {
		t.Fatalf("phase-one boss cue = %+v", cue)
	}
	w.enemies[0].phase = 2
	if cue := musicCueFor(w, true); cue.station != bgmBoss || !cue.drums {
		t.Fatalf("phase-two boss cue = %+v", cue)
	}
	w.enemies[0].hp = 0
	if cue := musicCueFor(w, true); cue.drums {
		t.Fatalf("dead boss kept war drums on: %+v", cue)
	}
	w.enemies[0].hp = 80
	w.paused = true
	if cue := musicCueFor(w, true); cue.station != bgmBoss || cue.gain > 0.32+1e-9 {
		t.Fatalf("paused boss cue = %+v, want gain<=0.32", cue)
	}
	w.paused = false
	if cue := musicCueFor(w, false); cue.gain > 0.32+1e-9 {
		t.Fatalf("unfocused cue gain = %v, want <=0.32", cue.gain)
	}

	w.state = stateUpgrade
	if cue := musicCueFor(w, true); cue.station != bgmBattle || math.Abs(cue.gain-0.72) > 1e-9 || cue.drums {
		t.Fatalf("upgrade cue = %+v", cue)
	}
	w.state = stateIntro
	if cue := musicCueFor(w, true); cue.station != bgmBattle || cue.gain != 1 {
		t.Fatalf("intro after upgrade cue = %+v", cue)
	}
	// Aftermath states keep the current boss/battle bed ducked in place (no
	// hard cut back to title loop and no war drums over fanfares).
	w.state = stateStageClear
	if cue := musicCueFor(w, true); cue.station != bgmBoss || cue.gain > 0.5 || cue.drums {
		t.Fatalf("stage-clear cue = %+v, want ducked boss bed without drums", cue)
	}
	for _, st := range []gameState{stateVictory, stateDefeat} {
		w.state = st
		if cue := musicCueFor(w, true); cue.station != bgmBoss || cue.gain >= 0.5 || cue.gain <= 0 || cue.drums {
			t.Fatalf("state %v cue = %+v, want softly ducked bed", st, cue)
		}
	}
	w.state = stateTitle
	if cue := musicCueFor(w, true); cue.station != bgmTitle || cue.gain != 1 {
		t.Fatalf("return to title cue = %+v, want title theme at full gain", cue)
	}
}

func TestCombatJuiceEffectsAndCaps(t *testing.T) {
	w := newWorld(9)
	at := vec{x: 200, y: 180}

	// Helpers enforce their respective caps so a busy arena cannot grow the
	// effect lists without bound.
	for range maxImpacts + 5 {
		w.addImpact(at, vec{1, 0}, false, fxGold)
	}
	if len(w.impacts) != maxImpacts {
		t.Fatalf("impacts = %d, want cap %d", len(w.impacts), maxImpacts)
	}
	if w.impacts[len(w.impacts)-1].heavy {
		t.Fatal("light impact flagged heavy")
	}
	w.addImpact(at, vec{0, 1}, true, fxCream)
	last := w.impacts[len(w.impacts)-1]
	if !last.heavy || last.size <= 19 || last.life <= 0.16 {
		t.Fatalf("heavy impact not larger than light: %+v", last)
	}
	for range maxArcGhosts + 4 {
		w.addArcGhost(at, vec{0, 1}, 2)
	}
	if len(w.arcGhosts) != maxArcGhosts {
		t.Fatalf("arc ghosts = %d, want cap %d", len(w.arcGhosts), maxArcGhosts)
	}
	for range maxBurstFX + 3 {
		w.addBurstFX(at, 210, 0.5, fxGold)
	}
	if len(w.bursts) != maxBurstFX {
		t.Fatalf("bursts = %d, want cap %d", len(w.bursts), maxBurstFX)
	}
	for range maxShockwaves + 3 {
		w.addShockwave(at, 90, 0.4, fxGold)
	}
	if len(w.shockwaves) != maxShockwaves {
		t.Fatalf("shockwaves = %d, want cap %d", len(w.shockwaves), maxShockwaves)
	}
	for range maxTrails + 3 {
		w.addTrail(at, vec{0, 1})
	}
	if len(w.trails) != maxTrails {
		t.Fatalf("trails = %d, want cap %d", len(w.trails), maxTrails)
	}
	w.addSparks(at, vec{0, 1}, fxGold, 2000, 300, math.Pi, 22)
	if len(w.particles) != maxParticles {
		t.Fatalf("sparks did not stop at particle cap: %d", len(w.particles))
	}
	hasSpark, hasEmber := false, false
	for _, pa := range w.particles {
		if pa.shape == partSpark {
			hasSpark = true
			if pa.length <= 0 || pa.drag <= 0 {
				t.Fatalf("spark lacks streak data: %+v", pa)
			}
		}
	}
	if !hasSpark {
		t.Fatal("addSparks produced no spark-shaped particles")
	}
	// Make room for embers after the spark cap check.
	w.particles = w.particles[:maxParticles-5]
	w.addEmbers(at, fxCream, 3, 80, 3)
	for _, pa := range w.particles[len(w.particles)-3:] {
		if pa.shape == partEmber {
			hasEmber = true
		}
	}
	if !hasEmber {
		t.Fatal("addEmbers produced no ember-shaped particles")
	}

	for range 90 {
		w.stepFX(stepTime)
	}
	if len(w.impacts) != 0 || len(w.arcGhosts) != 0 || len(w.bursts) != 0 || len(w.particles) != 0 {
		t.Fatalf("short-lived effects outlived 1.5s: impacts=%d ghosts=%d bursts=%d particles=%d",
			len(w.impacts), len(w.arcGhosts), len(w.bursts), len(w.particles))
	}

	// Ready cue is edge-triggered: filling the meter is announced once and
	// additional charge while already full stays silent.
	w.events = w.events[:0]
	w.player.energy = energyMax - energyPerEnemyHit
	w.gainEnergy(energyPerEnemyHit)
	w.gainEnergy(energyPerEnemyHit)
	if w.player.energy != energyMax {
		t.Fatalf("energy = %d, want cap %d", w.player.energy, energyMax)
	}
	readyCount := 0
	for _, ev := range w.events {
		if ev == evReady {
			readyCount++
		}
	}
	if readyCount != 1 {
		t.Fatalf("evReady emitted %d times, want exactly once", readyCount)
	}
	// Kick is a decaying nudge, not a permanent camera offset.
	w.addKick(vec{1, 0}, 4)
	if w.kick.len() < 3 || w.kickTime <= 0 {
		t.Fatalf("addKick did not apply: len=%v time=%v", w.kick.len(), w.kickTime)
	}
	for range 30 {
		w.stepFX(stepTime)
	}
	if w.kick.len() > 0.05 && w.kickTime > 0 {
		t.Fatalf("camera kick did not decay: %v", w.kick.len())
	}
}

func TestSwingAndBurstEmitNewFeedback(t *testing.T) {
	w := newWorld(3)
	w.NewRun()
	resetRuneLevels(w)
	w.BeginBattle()
	w.clearBattlefield()
	w.state = stateBattle
	w.player.pos = vec{640, 520}
	w.player.prev = w.player.pos
	w.addEnemy(kindMist, vec{640, 455})
	w.startAttack(vec{0, -1})
	if len(w.arcGhosts) != 0 {
		t.Fatal("swing emitted an arc ghost before active frames")
	}
	for range 40 {
		if len(w.impacts) > 0 {
			break
		}
		// Keep the target stationary while letting the swing reach active frames.
		prevEnemy := w.enemies[0].pos
		w.stepPlayer(stepInput{}, stepTime)
		w.enemies[0].pos = prevEnemy
	}
	if len(w.arcGhosts) == 0 {
		t.Fatal("swing emitted no arc ghost during active frames")
	}
	if len(w.impacts) == 0 || w.impacts[0].life <= 0 {
		t.Fatal("landed slash emitted no impact flash")
	}
	if w.hitstop < 1 || w.kick.len() == 0 {
		t.Fatalf("landed slash lacked hitstop (%d) or kick (%v)", w.hitstop, w.kick.len())
	}
	sparks := 0
	for _, pa := range w.particles {
		if pa.shape == partSpark {
			sparks++
		}
	}
	if sparks == 0 {
		t.Fatal("landed slash emitted no sparks")
	}
	foundSlash := false
	for _, ev := range w.events {
		if ev == evSlash1 {
			foundSlash = true
		}
	}
	if !foundSlash {
		t.Fatal("first swing did not emit evSlash1")
	}

	// The blade's third swing is the interruptive finisher: it keeps the
	// regular hitstop and impact of the blade moveset while adding a longer
	// stun and a stronger knockback.
	w2 := newWorld(4)
	w2.NewRun()
	resetRuneLevels(w2)
	w2.BeginBattle()
	w2.clearBattlefield()
	w2.state = stateBattle
	w2.player.pos = vec{640, 520}
	w2.player.prev = w2.player.pos
	w2.addEnemy(kindStone, vec{640, 450})
	w2.player.attackStep = 2
	w2.player.attackDir = vec{0, -1}
	w2.player.attackHitEnemies = map[int]struct{}{}
	w2.player.attackHitProjs = map[int]struct{}{}
	w2.resolveSlash()
	if w2.hitstop != 1 {
		t.Fatalf("blade third-hit hitstop = %d, want 1 (regular blade hitstop)", w2.hitstop)
	}
	if len(w2.enemies) != 1 || w2.enemies[0].hp != 90 {
		t.Fatalf("blade third hit damage = %+v, want 20 on a 110 hp stone", w2.enemies)
	}
	if math.Abs(w2.enemies[0].stun-0.25) > 1e-9 || w2.enemies[0].knockLeft != 80 {
		t.Fatalf("blade third hit stun/knock = %v/%v, want 0.25/80", w2.enemies[0].stun, w2.enemies[0].knockLeft)
	}
	heavyImpact := false
	for _, im := range w2.impacts {
		if im.heavy {
			heavyImpact = true
		}
	}
	if heavyImpact || w2.kick.len() >= 2 {
		t.Fatalf("blade third hit used greatsword heavy feedback: heavyImpact=%v kick=%v", heavyImpact, w2.kick)
	}
	if !slices.Contains(w2.events, evHit) {
		t.Fatalf("blade third hit events missing: %v", w2.events)
	}
	if slices.Contains(w2.events, evHeavyHit) {
		t.Fatal("blade third swing should not emit evHeavyHit")
	}

	// The greatsword is the heavy moveset: both swings use heavy impact and
	// the longer hitstop, and the second swing finishes with the interrupt.
	w4 := newWorld(6)
	w4.NewRun()
	resetRuneLevels(w4)
	w4.BeginBattle()
	w4.clearBattlefield()
	w4.state = stateBattle
	w4.loadout.weapon = weaponGreatsword
	w4.player.pos = vec{640, 520}
	w4.player.prev = w4.player.pos
	w4.addEnemy(kindStone, vec{640, 450})
	w4.player.attackStep = 1
	w4.player.attackDir = vec{0, -1}
	w4.player.attackHitEnemies = map[int]struct{}{}
	w4.player.attackHitProjs = map[int]struct{}{}
	w4.resolveSlash()
	if w4.hitstop < 3 {
		t.Fatalf("greatsword second-hit hitstop = %d, want >=3", w4.hitstop)
	}
	if len(w4.enemies) != 1 || w4.enemies[0].hp != 110-32 {
		t.Fatalf("greatsword second hit damage = %+v, want 32 on a 110 hp stone", w4.enemies)
	}
	if wantKnock := 150.0 * 1.25; w4.enemies[0].knockLeft != wantKnock || math.Abs(w4.enemies[0].stun-0.45) > 1e-9 {
		t.Fatalf("greatsword second hit knock/stun = %v/%v, want %v/0.45", w4.enemies[0].knockLeft, w4.enemies[0].stun, wantKnock)
	}
	heavyImpact = false
	for _, im := range w4.impacts {
		if im.heavy {
			heavyImpact = true
		}
	}
	if !heavyImpact || !slices.Contains(w4.events, evHeavyHit) || !slices.Contains(w4.events, evHit) {
		t.Fatalf("greatsword second hit feedback missing: heavyImpact=%v events=%v", heavyImpact, w4.events)
	}

	// Lantern burst emits its own nova and extra sparks.
	w3 := newWorld(5)
	w3.NewRun()
	resetRuneLevels(w3)
	w3.BeginBattle()
	w3.clearBattlefield()
	w3.state = stateBattle
	w3.player.pos = vec{640, 520}
	w3.player.prev = w3.player.pos
	w3.player.energy = energyMax
	w3.addEnemy(kindMist, vec{640, 470})
	w3.particles = nil
	w3.tryUltimate(vec{0, -1})
	if len(w3.bursts) != 1 || w3.bursts[0].radius < 209 {
		t.Fatalf("burst nova missing or too small: %+v", w3.bursts)
	}
	if w3.hitstop < 4 {
		t.Fatalf("burst hitstop = %d, want >=4", w3.hitstop)
	}
	// Burst starts from zero charge and the one defeated mistling refunds its
	// kill bonus (burst hits themselves do not charge the meter).
	if want := gainedEnergy(w3, energyPerKill); w3.player.energy != want {
		t.Fatalf("energy after burst kill = %d, want %d", w3.player.energy, want)
	}
	burstSparks := 0
	for _, pa := range w3.particles {
		if pa.shape == partSpark {
			burstSparks++
		}
	}
	if burstSparks < 16 {
		t.Fatalf("burst sparks = %d, want >=16", burstSparks)
	}
	hasBurst, hasHeavy := false, false
	for _, ev := range w3.events {
		if ev == evBurst {
			hasBurst = true
		}
		if ev == evHeavyHit {
			hasHeavy = true
		}
	}
	if !hasBurst || !hasHeavy {
		t.Fatalf("burst events missing: burst=%v heavy=%v", hasBurst, hasHeavy)
	}
}
