package main

import (
	"testing"
	"time"
)

func waitMusicBuild(t *testing.T, m *musicEngine, ready func() bool) {
	t.Helper()
	// The background synthesis is CPU-bound; under -race it can take several
	// times longer than a normal test run, so keep a generous ceiling.
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		m.poll()
		if ready() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("timed out waiting for background soundtrack synthesis")
}

func TestMusicEngineLazilyBuildsBossTrack(t *testing.T) {
	m := newMusicEngine()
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
}
