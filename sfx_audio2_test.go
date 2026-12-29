package main

import (
	"math"
	"testing"

	"github.com/egoist/mygo/audio"
)

// Tests for Batch 2C-2a: cross-frame polyphony caps, priority preemption, mute
// stopping active voices, positional pan on warning cues, hazard/telegraph
// emission, music crossfade and ducked aftermath cues.

func newPolyphonyTestSounds() *sounds {
	mono := func() *audio.Sound {
		buf := make([]float32, sfxRate/5) // 0.2 s PCM; long enough for synchronous tests
		for i := range buf {
			buf[i] = 0.2
		}
		return audio.NewSound(sfxRate, 1, buf)
	}
	snd := mono()
	return &sounds{
		slash1: snd, slash2: snd, slash3: snd,
		hit: snd, heavyHit: snd, cut: snd, kill: snd, dash: snd, hurt: snd,
		burst: snd, ready: snd, clear: snd, choose: snd, phase: snd,
		victory: snd, defeat: snd, qte: snd, slow: snd, bow: snd, crossbow: snd,
		cast: snd, chakram: snd, uiTick: snd, warnCharge: snd, warnBlast: snd,
	}
}

func TestSFXPolyphonyCapsAndPriorityPreemption(t *testing.T) {
	s := newPolyphonyTestSounds()
	// Spam ordinary hits over many consecutive play() batches: cross-frame
	// per-type cap must keep active hit voices <= voiceEventCap(evHit) (4).
	for batch := 0; batch < 20; batch++ {
		s.play([]soundEvent{evHit, evHit, evHit, evHit, evHit, evHit}, false)
		if got := s.countActiveEvent(evHit); got > voiceEventCap(evHit) {
			t.Fatalf("cross-frame evHit active count = %d, exceeds cap %d", got, voiceEventCap(evHit))
		}
	}
	// Warning cues use distinct ev IDs: fill remaining pool and verify total
	// active never exceeds maxActiveVoices.
	for batch := 0; batch < 60; batch++ {
		s.play([]soundEvent{evSlash1, evBow, evCast, evCrossbow, evDash}, false)
		if s.activeN > maxActiveVoices {
			t.Fatalf("active voices %d exceeded pool cap %d", s.activeN, maxActiveVoices)
		}
	}

	// Pack pool with priority-1 looping voices so they don't self-expire.
	s.stopAllVoices()
	for i := 0; i < maxActiveVoices; i++ {
		pl := s.hit.NewPlayer().SetLoop(true)
		pl.Play()
		s.active[i] = activeVoice{p: pl, ev: evHit, priority: 1}
		s.activeN++
	}
	// Flood low priority when full -> evictLowestFor returns false so none added.
	s.play(make([]soundEvent, 0), false) // prune keeps looping players
	for k := 0; k < 20; k++ {
		s.play([]soundEvent{evSlow}, false)
	}
	for i := 0; i < s.activeN; i++ {
		if s.active[i].priority > 1 {
			t.Fatal("low priority sound should not enter a full pool of equal/higher priority")
		}
	}
	// Now inject high-priority critical cue (evHurt priority 4) -> preempts low.
	s.play([]soundEvent{evHurt}, false)
	foundCrit := false
	for i := 0; i < s.activeN; i++ {
		if s.active[i].ev == evHurt {
			foundCrit = true
		}
	}
	if !foundCrit || s.activeN != maxActiveVoices {
		t.Fatalf("critical evHurt should preempt a full low-priority pool: found=%v n=%d", foundCrit, s.activeN)
	}
	s.stopAllVoices()
}

func TestSFXMuteStopsRingingLongSoundsAndPanOnlyOnWarnings(t *testing.T) {
	s := newPolyphonyTestSounds()
	s.setEventPan(0.65)
	// Play a long victory fanfare and a positional warning on the right.
	s.play([]soundEvent{evVictory, evWarnCharge}, false)
	if s.activeN < 2 {
		t.Fatalf("expected victory and warnCharge active voices: %d", s.activeN)
	}
	// Capture positions of warning pan vs victory pan before muting.
	victoryPan, warnPan := 99.0, 99.0
	// Grab the created Player pointers first so we can assert they are stopped.
	var vPlayer, wPlayer interface{ Playing() bool }
	for i := 0; i < s.activeN; i++ {
		switch s.active[i].ev {
		case evVictory:
			victoryPan = s.active[i].p.Pan()
			vPlayer = s.active[i].p
		case evWarnCharge:
			warnPan = s.active[i].p.Pan()
			wPlayer = s.active[i].p
		}
	}
	if math.Abs(warnPan-0.65) > 1e-6 {
		t.Fatalf("positional warning pan = %.3f, want 0.65", warnPan)
	}
	if math.Abs(victoryPan) > 1e-6 {
		t.Fatalf("non-positional victory fanfare should stay centered: pan=%.3f", victoryPan)
	}
	// Muting mid-ring (even with empty event list) must stop ALL tracked players.
	s.play(nil, true)
	if s.activeN != 0 || vPlayer.Playing() || wPlayer.Playing() {
		t.Fatalf("muted play left active voices ringing: activeN=%d", s.activeN)
	}
	s.play([]soundEvent{evVictory, evHurt}, false)
	var players []interface{ Playing() bool }
	for i := 0; i < s.activeN; i++ {
		players = append(players, s.active[i].p)
	}
	s.play(nil, true)
	for i, p := range players {
		if p.Playing() {
			t.Fatalf("muted long voice %d is still playing after M", i)
		}
	}
}

func TestPositionalWarningEventsEmittedByAIAndHazards(t *testing.T) {
	w := newBattleWorld(t, 960, weaponBlade, heroBailu)
	w.player.pos = vec{400, 400}
	// Stone to the LEFT of keeper starts charge telegraph -> positional event pan < 0.
	sid := w.addEnemy(kindStone, vec{180, 400})
	st := enemyByID(w, sid)
	st.action = actChase
	st.actionTimer = 0
	w.stepStone(st, stepTime)
	hasChargeWarn := false
	for _, ev := range w.events {
		if ev == evWarnCharge {
			hasChargeWarn = true
		}
	}
	if !hasChargeWarn || w.eventPanAverage() >= 0 {
		t.Fatalf("stone telegraph should emit panned left charge warn: events=%v pan=%.3f", w.events, w.eventPanAverage())
	}

	// Hazard detonation emits evWarnBlast with its own positional offset.
	w2 := newBattleWorld(t, 961, weaponBlade, heroBailu)
	w2.player.pos = vec{600, 400}
	w2.spawnHazard(vec{820, 400}, 95, stepTime*0.5, 0) // right of keeper
	w2.stepHazards(stepTime)
	foundBlast := false
	for _, ev := range w2.events {
		if ev == evWarnBlast {
			foundBlast = true
		}
	}
	if !foundBlast || w2.eventPanAverage() <= 0 {
		t.Fatalf("hazard detonation missing right-panned blast warn: events=%v pan=%.3f", w2.events, w2.eventPanAverage())
	}
}

func TestMusicEngineCrossfadesBoundedAndStopsOldPlayers(t *testing.T) {
	trackFn, warFn := fakeMusicBuilders(nil, nil)
	m := newMusicEngineWithBuilders(trackFn, warFn)
	waitMusicBuild(t, m, func() bool {
		return m.tracks[bgmTitle] != nil && m.tracks[bgmBattle] != nil
	})
	m.apply(musicCue{station: bgmTitle, gain: 1}, false)
	if !m.started || m.station != bgmTitle {
		t.Fatalf("title did not start: %+v", m)
	}
	oldTitle := m.current

	// Switch to battle: old title moves to crossfade-out, new starts fading in.
	m.apply(musicCue{station: bgmBattle, gain: 1}, false)
	if m.station != bgmBattle || m.retireN != 1 || m.current == oldTitle {
		t.Fatalf("crossfade not initiated on station switch: retireN=%d station=%v", m.retireN, m.station)
	}
	if m.current.Volume() >= m.baseVolume[bgmBattle]*0.5 {
		t.Fatalf("new crossfaded track should start quiet, got volume=%.3f", m.current.Volume())
	}
	// Step through crossfade window: old player stops and is removed, new at full.
	for i := 0; i < musicCrossfadeSteps+5; i++ {
		m.apply(musicCue{station: bgmBattle, gain: 1}, false)
	}
	if m.retireN != 0 {
		t.Fatalf("retiring players not cleaned after crossfade: %d", m.retireN)
	}
	if oldTitle.Playing() {
		t.Fatal("old title player still playing after crossfade completed")
	}
	if math.Abs(m.current.Volume()-m.baseVolume[bgmBattle]) > 1e-6 {
		t.Fatalf("new track volume after fade-in = %.3f, want %.3f", m.current.Volume(), m.baseVolume[bgmBattle])
	}

	// Rapid station flips never exceed fixed retiring array and stop() stops all.
	for i := 0; i < 30; i++ {
		st := bgmTitle
		if i%2 == 0 {
			st = bgmBattle
		}
		m.apply(musicCue{station: st, gain: 1}, false)
		if m.retireN > len(m.retiring) {
			t.Fatalf("retiring slice exceeded bound: %d", m.retireN)
		}
	}
	// Collect current + retiring players and verify stop() silences all of them.
	type stopper interface{ Playing() bool }
	all := []stopper{m.current}
	for i := 0; i < m.retireN; i++ {
		all = append(all, m.retiring[i].p)
	}
	m.stop()
	for i, p := range all {
		if p.Playing() {
			t.Fatalf("player %d still playing after musicEngine.stop()", i)
		}
	}
}

func TestMidiHzTableExactAndBenchmarkNewSounds(t *testing.T) {
	for m := 0; m < 128; m++ {
		want := 440 * math.Pow(2, float64(m-69)/12)
		if midiHz(m) != want {
			t.Fatalf("midiHz(%d) table mismatch: got %v want %v", m, midiHz(m), want)
		}
	}
}

func BenchmarkNewSoundsSynth(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		s := newSounds()
		s.stopAllVoices()
		s.music.stop()
	}
}
