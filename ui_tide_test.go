package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTideWarningUsesLiveHazards(t *testing.T) {
	g := newNightGame(mustArt(t), false, 4831)
	w := g.w
	w.NewRun()
	w.stage = len(stageDefs) - 1
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = len(w.currentStage().waves) - 1
	w.player.pos = w.clampArenaP(vec{arenaCX + 470, arenaCY + 90})
	w.player.prev = w.player.pos
	boss := mustEnemy(t, w, w.addEnemy(kindTideWarden, vec{650, 285}))
	w.startTideWardenBurst(boss)
	if len(w.hazards) != 3 {
		t.Fatalf("burst created %d hazards", len(w.hazards))
	}
	last := w.hazards[2]
	if last.pos == tideWardenBurstPositions(boss.targetPos)[2] {
		t.Fatal("test requires an edge-clamped target")
	}
	g.ui.reduced = true
	g.prefs.Colorblind = true
	g.prefs.HighContrast = true
	g.prefs.LargeText = true
	blank := renderEffectCanvas(t, func(*ui.Painter) {})
	img := renderEffectCanvas(t, func(p *ui.Painter) { g.drawHazards(p); g.drawTelegraphs(p) })
	for _, h := range w.hazards {
		x, y := int(h.pos.x), int(h.pos.y)
		if img.RGBAAt(x, y) == blank.RGBAAt(x, y) {
			t.Errorf("no cross at live hazard %v", h.pos)
		}
		if img.RGBAAt(x, y+int(h.radius)) == blank.RGBAAt(x, y+int(h.radius)) {
			t.Errorf("no visible warning at radius %v", h.radius)
		}
	}
	// Include the entire region where the former, unclamped third circle appeared.
	if countImageDifferencesInRect(img, blank, int(last.pos.x+last.radius+16), int(last.pos.y-80), 1280, int(last.pos.y+80)) != 0 {
		t.Error("spurious warning beyond the clamped edge")
	}
	g.ui.settle(w)
	saveGameFrame(t, g, "tide_edge_accessible.png")
}

func TestArcadeLabelsTrackRealProgress(t *testing.T) {
	g := newNightGame(mustArt(t), false, 725)
	w := g.w
	if !w.BeginEndless() {
		t.Fatal("could not start endless")
	}
	w.endlessWave = 3
	w.player.hp = 50
	w.advanceEndlessWave()
	if w.state != stateUpgrade || w.endlessWave != 4 || stageHealLabel(w) != "波间回复 8%" || retryLabel(w) != "从首波重试" {
		t.Fatal("endless upgrade must use wave progress")
	}
	g.ui.settle(w)
	saveGameFrame(t, g, "endless_upgrade.png")
}
