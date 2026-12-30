package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func newReplayTestBattle(t *testing.T, seed uint64) *world {
	t.Helper()
	w := newWorld(seed)
	w.EnterSetup()
	if !w.StartRun() {
		t.Fatal("StartRun failed")
	}
	w.BeginBattle()
	return w
}

func replayTestInput(frame int) stepInput {
	move := vec{}
	if frame%120 < 60 {
		move.x = 1
	} else {
		move.y = -1
	}
	return stepInput{
		move:         move,
		attackHeld:   frame%3 == 0,
		attackDir:    vec{0.7, -0.7}.norm(),
		dashPressed:  frame%90 == 20,
		burstPressed: frame%180 == 100,
	}
}

func TestReplayWorldCloneReproducesFixedStepState(t *testing.T) {
	a := newReplayTestBattle(t, 6101)
	b := cloneWorldForReplay(a)
	for frame := range 360 {
		input := replayTestInput(frame)
		aliveA := a.Step(input)
		aliveB := b.Step(input)
		if aliveA != aliveB {
			t.Fatalf("frame %d live mismatch: %v vs %v", frame, aliveA, aliveB)
		}
		if got, want := replayDigest(b), replayDigest(a); got != want {
			t.Fatalf("frame %d digest mismatch: got %x want %x", frame, got, want)
		}
		if !aliveA {
			break
		}
	}
}

func TestReplayPlaybackRestoresOriginalWorldAndValidatesEveryStep(t *testing.T) {
	g := newNightGame(nil, false, 6102)
	g.w.NewRun()
	g.beginBattle()
	original := g.w

	for frame := range 240 {
		input := replayTestInput(frame)
		alive := original.Step(input)
		g.captureReplayStep(input)
		if !alive {
			break
		}
	}
	if !g.replayAvailable() {
		t.Fatal("battle input was not captured")
	}
	wantDigest := replayDigest(original)
	if !g.startReplay() || !g.replayActive {
		t.Fatal("startReplay did not enter playback")
	}
	for g.replayActive && !g.replayPaused && g.replayCursor < len(g.replayCapture.inputs) {
		g.stepReplay()
	}
	if g.replayMismatch >= 0 {
		t.Fatalf("replay diverged at frame %d", g.replayMismatch)
	}
	if got := replayDigest(g.w); got != wantDigest {
		t.Fatalf("playback final digest = %x, want %x", got, wantDigest)
	}
	if g.w == original {
		t.Fatal("playback reused the original world pointer")
	}
	g.stopReplay()
	if g.replayActive || g.w != original {
		t.Fatal("stopReplay did not restore original world")
	}
}

func TestReplayCaptureResetsForRetry(t *testing.T) {
	g := newNightGame(nil, false, 6103)
	g.w.NewRun()
	g.beginBattle()
	old := g.replayCapture
	g.w.TogglePause()
	g.retryStage()
	if g.replayCapture == nil || g.replayCapture == old {
		t.Fatal("retry did not create a fresh replay capture")
	}
	if len(g.replayCapture.inputs) != 0 || g.replayCapture.start.stageTime != 0 {
		t.Fatalf("retry replay capture carried old frames: inputs=%d stageTime=%v", len(g.replayCapture.inputs), g.replayCapture.start.stageTime)
	}
}

func TestReplayPauseShortcutAndExit(t *testing.T) {
	h := newHarness(t, 6105, 1280, 720)
	h.startWithSpace()
	h.quietBattle()
	h.tick()
	h.key(ui.KeyP)
	h.key(ui.KeyV)
	if !h.g.replayActive {
		t.Fatal("V from pause did not start replay")
	}
	h.key(ui.KeyP)
	h.key(ui.KeyEscape)
	if h.g.replayActive || h.g.w.state != stateBattle || !h.g.w.paused {
		t.Fatalf("Esc did not restore paused battle: active=%v state=%v paused=%v", h.g.replayActive, h.g.w.state, h.g.w.paused)
	}
}

func TestBatch6RenderSnapshots(t *testing.T) {
	if testing.Short() {
		t.Skip("batch 6 snapshots skipped in -short")
	}
	g := newNightGame(mustArt(t), false, 6104)
	g.w.NewRun()
	g.beginBattle()
	for frame := range 24 {
		input := replayTestInput(frame)
		g.w.Step(input)
		g.captureReplayStep(input)
	}
	if !g.startReplay() {
		t.Fatal("snapshot replay did not start")
	}
	g.replayPaused = true
	g.ui.settle(g.w)
	saveGameFrame(t, g, "replay_overlay.png")
}
