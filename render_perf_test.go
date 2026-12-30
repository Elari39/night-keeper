package main

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
)

func busyRenderGame(b *testing.B) *nightGame {
	b.Helper()
	art, err := loadArt()
	if err != nil {
		b.Fatal(err)
	}
	g := newNightGame(art, false, 7201)
	g.w = benchBattleWorld(7201)
	g.w.banner = ""
	g.w.bannerTime = 0
	for i := range 6 {
		id := g.w.addEnemy(kindMist, vec{430 + float64(i%3)*150, 300 + float64(i/3)*90})
		e := enemyByID(g.w, id)
		e.action = actRest
		e.actionTimer = 999
	}
	stoneID := g.w.addEnemy(kindStone, vec{810, 330})
	stone := enemyByID(g.w, stoneID)
	stone.action = actTelegraph
	stone.actionTimer = 0.35
	stone.dir = vec{-0.8, 0.6}.norm()
	bossID := g.w.addEnemy(kindBoss, vec{860, 240})
	boss := enemyByID(g.w, bossID)
	boss.action = actFanWindup
	boss.actionTimer = 0.28
	boss.dir = vec{-0.9, 0.4}.norm()
	g.w.addProjectile(vec{710, 430}, vec{-90, -20}, 10, 12, 4)
	g.w.addProjectile(vec{880, 470}, vec{-120, -30}, 10, 12, 4)
	for i := 0; i < maxParticles/2; i++ {
		g.w.addParticles(vec{640, 410}, fxGold, 1, 220, 2.8)
	}
	for i := range 8 {
		g.w.addPopup(vec{470 + float64(i)*58, 430}, "12", popGold)
	}
	g.ui.settle(g.w)
	return g
}

func benchmarkRenderLayer(b *testing.B, reduced bool, draw func(*nightGame, *ui.Painter)) {
	b.Helper()
	g := busyRenderGame(b)
	g.ui.reduced = reduced
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(float32(canvasW), float32(canvasH)).Draw(func(p *ui.Painter, _ ui.Rect) {
			draw(g, p)
		})
	}, int(canvasW), int(canvasH))
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		tt.Frame()
	}
}

func BenchmarkRenderLayers(b *testing.B) {
	benchmarks := []struct {
		name string
		draw func(*nightGame, *ui.Painter)
	}{
		{"Background", func(g *nightGame, p *ui.Painter) { g.drawBackground(p, g.art.bgForStage(g.w.stage)) }},
		{"Particles", func(g *nightGame, p *ui.Painter) { g.drawParticles(p) }},
		{"Actors", func(g *nightGame, p *ui.Painter) { g.drawActors(p, 1, true) }},
		{"Telegraphs", func(g *nightGame, p *ui.Painter) { g.drawTelegraphs(p) }},
		{"HUD", func(g *nightGame, p *ui.Painter) { g.drawHUDModern(p) }},
		{"Scene", func(g *nightGame, p *ui.Painter) { g.drawScene(p, 1) }},
	}
	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			benchmarkRenderLayer(b, false, benchmark.draw)
		})
	}
}

func BenchmarkRenderSceneReducedEffects(b *testing.B) {
	benchmarkRenderLayer(b, true, func(g *nightGame, p *ui.Painter) { g.drawScene(p, 1) })
}

func countImageDifferencesInRect(a, b image.Image, minX, minY, maxX, maxY int) int {
	count := 0
	for y := minY; y < maxY; y++ {
		for x := minX; x < maxX; x++ {
			if a.At(x, y) != b.At(x, y) {
				count++
			}
		}
	}
	return count
}

func TestReducedEffectsKeepDangerTelegraphs(t *testing.T) {
	art := mustArt(t)
	g := newNightGame(art, false, 7202)
	w := g.w
	w.state = stateBattle
	w.clearBattlefield()
	w.stage = 0
	id := w.addEnemy(kindStone, vec{780, 340})
	stone := enemyByID(w, id)
	stone.action = actTelegraph
	stone.actionTimer = 0.35
	stone.dir = vec{-0.8, 0.6}.norm()
	g.ui.reduced = true
	reduced := renderEffectCanvas(t, func(p *ui.Painter) { g.drawTelegraphs(p) })
	if got := countImageDifferencesInRect(reduced, image.NewRGBA(reduced.Bounds()), 600, 180, 960, 520); got < 100 {
		t.Fatalf("reduced-effects telegraph rendered too few pixels: %d", got)
	}
}
