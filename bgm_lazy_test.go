package main

import (
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
)

// tinyTestSound builds a 50 ms stereo PCM sound (6.4 KB) in microseconds so
// music-engine state-machine tests never synthesize megabytes of soundtrack
// in -short or -race. Real PCM quality is checked once in non-short juice tests.
func tinyTestSound() *audio.Sound {
	return audio.NewSound(bgmRate, 2, make([]float32, 2*int(bgmRate)/20))
}

func fakeMusicBuilders(blockBoss <-chan struct{}, onTrack func(bgmStation)) (func(bgmStation) *audio.Sound, func() *audio.Sound) {
	track := func(st bgmStation) *audio.Sound {
		if st == bgmBoss && blockBoss != nil {
			<-blockBoss
		}
		if onTrack != nil {
			onTrack(st)
		}
		return tinyTestSound()
	}
	war := func() *audio.Sound {
		if blockBoss != nil {
			<-blockBoss
		}
		return tinyTestSound()
	}
	return track, war
}

func waitMusicBuild(t *testing.T, m *musicEngine, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		m.poll()
		if ready() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("timed out waiting for background soundtrack synthesis")
}

func TestMusicEngineLazilyBuildsBossTrack(t *testing.T) {
	var mu sync.Mutex
	calls := [bgmStationCount]int{}
	trackFn, warFn := fakeMusicBuilders(nil, func(st bgmStation) {
		mu.Lock()
		calls[st]++
		mu.Unlock()
	})
	m := newMusicEngineWithBuilders(trackFn, warFn)
	defer m.stop()
	waitMusicBuild(t, m, func() bool {
		return m.tracks[bgmTitle] != nil && m.tracks[bgmBattle] != nil
	})
	if m.tracks[bgmBoss] != nil || m.war != nil {
		t.Fatal("boss soundtrack was built before it was requested")
	}
	// Requesting the boss station while its track is still missing must keep
	// whatever is playing (nothing here) and schedule the background build.
	m.apply(musicCue{station: bgmBoss, gain: 1}, false)
	if !m.bossRequested.Load() {
		t.Fatal("apply(boss cue) did not request the lazy boss build")
	}
	if m.started {
		t.Fatal("boss music started before the theme and war layer were ready")
	}
	waitMusicBuild(t, m, func() bool {
		return m.tracks[bgmBoss] != nil && m.war != nil
	})
	// Further applies never rebuild boss theme.
	for i := 0; i < 5; i++ {
		m.requestBossBuild()
	}
	mu.Lock()
	defer mu.Unlock()
	if calls[bgmBoss] != 1 || calls[bgmTitle] != 1 || calls[bgmBattle] != 1 {
		t.Fatalf("unexpected builder call counts: %v", calls)
	}
}

func TestMusicEngineMuteAndDuckingApplyWhileTrackBuilding(t *testing.T) {
	release := make(chan struct{})
	trackFn, warFn := fakeMusicBuilders(release, nil)
	m := newMusicEngineWithBuilders(trackFn, warFn)
	defer func() {
		if release != nil {
			close(release)
		}
		m.stop()
	}()
	waitMusicBuild(t, m, func() bool {
		return m.tracks[bgmTitle] != nil && m.tracks[bgmBattle] != nil
	})
	m.apply(musicCue{station: bgmTitle, gain: 1}, false)
	if !m.started || m.station != bgmTitle {
		t.Fatalf("title music did not start once ready: started=%v station=%v", m.started, m.station)
	}
	// Switch to unbuilt boss cue: previous track keeps playing while boss builds.
	m.apply(musicCue{station: bgmBoss, gain: 1}, false)
	if m.station != bgmTitle || m.current == nil {
		t.Fatalf("unbuilt boss cue stopped previous track: station=%v", m.station)
	}
	// Muting DURING the boss synthesis window must apply volume 0 to current.
	m.apply(musicCue{station: bgmBoss, gain: 1}, true)
	if m.lastGain != 0 {
		t.Fatalf("mute during boss build was ignored (early return before SetVolume): lastGain=%v", m.lastGain)
	}
	// Pausing/unfocused ducking must also apply while target track is missing.
	m.apply(musicCue{station: bgmBoss, gain: 0.32}, false)
	if m.lastGain != 0.32 {
		t.Fatalf("ducking during boss build was ignored: lastGain=%v", m.lastGain)
	}
	// Once built, starting directly into a muted boss wave still starts at 0.
	m.apply(musicCue{station: bgmBoss, gain: 1}, true)
	if m.station != bgmTitle {
		// Still building: station unchanged.
		t.Fatalf("boss track marked ready before release channel closed")
	}
	close(release)
	release = nil
	waitMusicBuild(t, m, func() bool {
		return m.tracks[bgmBoss] != nil && m.war != nil
	})
	m.apply(musicCue{station: bgmBoss, gain: 1}, true)
	if m.station != bgmBoss || m.current == nil || m.warPlayer == nil || m.lastGain != 0 {
		t.Fatalf("muted boss start state wrong: station=%v lastGain=%v", m.station, m.lastGain)
	}
}

func TestMusicEngineDoesNotBuildBossWhileMuted(t *testing.T) {
	var mu sync.Mutex
	bossBuilds := 0
	trackFn, warFn := fakeMusicBuilders(nil, func(st bgmStation) {
		if st == bgmBoss {
			mu.Lock()
			bossBuilds++
			mu.Unlock()
		}
	})
	m := newMusicEngineWithBuilders(trackFn, warFn)
	defer m.stop()
	waitMusicBuild(t, m, func() bool {
		return m.tracks[bgmTitle] != nil && m.tracks[bgmBattle] != nil
	})
	for i := 0; i < 10; i++ {
		m.apply(musicCue{station: bgmBoss, gain: 1}, true)
	}
	mu.Lock()
	got := bossBuilds
	mu.Unlock()
	if got != 0 || m.bossRequested.Load() {
		t.Fatalf("muted boss apply triggered %d boss syntheses", got)
	}
	// Unmuting on the boss wave triggers it immediately on the next apply.
	m.apply(musicCue{station: bgmBoss, gain: 1}, false)
	if !m.bossRequested.Load() {
		t.Fatal("unmuting on boss wave did not request boss build")
	}
}
