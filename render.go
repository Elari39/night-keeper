package main

import (
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

type boxRect struct{ x, y, w, h float64 }

func (b boxRect) contains(x, y float64) bool {
	return x >= b.x && x < b.x+b.w && y >= b.y && y < b.y+b.h
}

// Canonical UI tokens live in ui_theme.go; these legacy aliases point to the
// exact same colors so battle effects and UI never drift apart.
var (
	cCream    = uiPaper
	cMuted    = uiPaperDim
	cGold     = uiLamp
	cGoldSoft = uiGoldSoft
	cCyan     = uiSpirit
	cRose     = uiDanger
	cViolet   = ui.RGB(180, 148, 255)
	cWhite    = ui.RGB(255, 255, 255)
	cInk      = uiInk
)

func ur(x, y, w, h float64) ui.Rect {
	return ui.Rect{X: float32(x), Y: float32(y), W: float32(w), H: float32(h)}
}

func clamp01(v float64) float64 { return max(0, min(1, v)) }

// seg draws a true straight segment of any angle with round caps. Mygo's
// Painter.Line only fills an axis-aligned bounding bar, so diagonal strokes
// must go through StrokePolyline.
func seg(pt *ui.Painter, x0, y0, x1, y1, w float32, c ui.Color) {
	if x0 == x1 || y0 == y1 {
		// Axis-aligned fast path: one plain rect fill, no path buffer.
		pt.Line(x0, y0, x1, y1, w, c)
		return
	}
	bp := segPointPool.Get().(*[2][2]float32)
	bp[0] = [2]float32{x0, y0}
	bp[1] = [2]float32{x1, y1}
	pt.StrokePolyline(bp[:], w, c)
	segPointPool.Put(bp)
}

// segPointPool reuses the two-point polyline of a diagonal segment. Mygo's
// StrokePolyline copies points into its own path buffer before returning, so
// the pooled slice is never retained by the painter.
var segPointPool = sync.Pool{New: func() any { return new([2][2]float32) }}

func label(pt *ui.Painter, x, y float32, s ui.Span) {
	s = styleSpan(s)
	w, _ := pt.MeasureText(0, s)
	pt.RichText(x-w/2, y, 0, s)
}

func labelShadow(pt *ui.Painter, x, y float32, s ui.Span) {
	s = styleSpan(s)
	s.Shadow = ui.NewTextShadow(0, 2, 4, ui.RGBA(2, 5, 14, 0.80))
	label(pt, x, y, s)
}

func fillCircle(pt *ui.Painter, cx, cy, radius float64, c ui.Color) {
	pt.Fill(ur(cx-radius, cy-radius, radius*2, radius*2), c, float32(radius))
}

func glow(pt *ui.Painter, cx, cy, radius float64, c ui.Color, alpha float32) {
	a := float32(clamp01(float64(alpha)))
	if a <= 0 {
		return
	}
	sp := glowStopPool.Get().(*[]ui.GradientStop)
	stops := *sp
	stops[0] = ui.GradientStop{Color: c.Alpha(a), At: 0}
	stops[1] = ui.GradientStop{Color: c.Alpha(a * 0.32), At: 0.55}
	stops[2] = ui.GradientStop{Color: c.Alpha(0)}
	pt.FillRadialGradient(
		ur(cx-radius, cy-radius, radius*2, radius*2),
		ui.RadialGradient{
			Stops:  stops,
			Radius: float32(radius),
		},
		0,
	)
	glowStopPool.Put(sp)
}

// glowStopPool reuses the three gradient stops of a radial glow. Mygo's
// radial painter copies stops into the scene's stop table synchronously.
var glowStopPool = sync.Pool{New: func() any {
	stops := make([]ui.GradientStop, 3)
	return &stops
}}

func drawBar(pt *ui.Painter, x, y, w, h, ratio float64, fill, track, border ui.Color, radius float32) {
	r := ur(x, y, w, h)
	pt.Fill(r, track, radius)
	ratio = clamp01(ratio)
	if ratio > 0 {
		pt.Fill(ur(x, y, max(1, w*ratio), h), fill, radius)
	}
	if border.A > 0 {
		pt.Stroke(r, border, radius, 1)
	}
}

const circleSegments = 72

// Precomputed 72-gon cos/sin values at the exact same angle expression as the
// original loop (2*Pi*i/72). Multiplication/addition in float64 then cast to
// float32 yields bit-identical points to strokeEllipse with rx==ry==radius,
// while eliminating 146 trig calls per circle per frame.
var unitCircleTrig = func() (trig [2][circleSegments + 1]float64) {
	for i := range circleSegments + 1 {
		a := 2 * math.Pi * float64(i) / circleSegments
		trig[0][i] = math.Cos(a)
		trig[1][i] = math.Sin(a)
	}
	return trig
}()

func strokeEllipse(pt *ui.Painter, cx, cy, rx, ry float64, width float32, c ui.Color) {
	bp := ellipsePointPool.Get().(*[][2]float32)
	pts := *bp
	fillEllipsePoints(pts, cx, cy, rx, ry)
	pt.StrokePolyline(pts, width, c)
	ellipsePointPool.Put(bp)
}

func fillEllipsePoints(pts [][2]float32, cx, cy, rx, ry float64) {
	cs, sn := unitCircleTrig[0], unitCircleTrig[1]
	for i := range circleSegments + 1 {
		pts[i] = [2]float32{float32(cx + rx*cs[i]), float32(cy + ry*sn[i])}
	}
}

func fillCirclePoints(pts [][2]float32, cx, cy, radius float64) {
	fillEllipsePoints(pts, cx, cy, radius, radius)
}

var ellipsePointPool = sync.Pool{New: func() any {
	pts := make([][2]float32, circleSegments+1)
	return &pts
}}

func strokeCircle(pt *ui.Painter, cx, cy, radius float64, width float32, c ui.Color) {
	bp := ellipsePointPool.Get().(*[][2]float32)
	pts := *bp
	fillCirclePoints(pts, cx, cy, radius)
	pt.StrokePolyline(pts, width, c)
	ellipsePointPool.Put(bp)
}

const arcSegments = 18

var arcPointPool = sync.Pool{New: func() any {
	pts := make([][2]float32, arcSegments+1)
	return &pts
}}

// withArcPoints fills a pooled circular-arc polyline and hands it to paint.
// The slice is valid only for the duration of the callback: paint is expected
// to stroke immediately, which copies the points inside Mygo.
func withArcPoints(cx, cy, radius, from, to float64, paint func(pts [][2]float32)) {
	bp := arcPointPool.Get().(*[][2]float32)
	pts := *bp
	for i := range arcSegments + 1 {
		a := from + (to-from)*float64(i)/arcSegments
		pts[i] = [2]float32{float32(cx + radius*math.Cos(a)), float32(cy + radius*math.Sin(a))}
	}
	paint(pts)
	arcPointPool.Put(bp)
}

// strokeArc strokes one circular arc using a pooled polyline.
func strokeArc(pt *ui.Painter, cx, cy, radius, from, to float64, width float32, c ui.Color) {
	withArcPoints(cx, cy, radius, from, to, func(pts [][2]float32) {
		pt.StrokePolyline(pts, width, c)
	})
}

func fxUI(c fxColor) ui.Color {
	switch c {
	case fxGold:
		return cGold
	case fxCream:
		return cCream
	case fxCyan:
		return cCyan
	case fxRed:
		return cRose
	case fxViolet:
		return cViolet
	case fxMist:
		return ui.RGB(112, 170, 190)
	case fxJade:
		return ui.RGB(142, 228, 192) // #8EE4C0 wind-bell jade (distinct from spirit cyan)
	case fxEmberCopper:
		return ui.RGB(235, 142, 82) // #EB8E52 molten copper
	case fxMoonSilver:
		return ui.RGB(190, 214, 255) // #BED6FF moonlight silver-blue
	case fxBronze:
		return ui.RGB(214, 166, 94) // antique bronze for shields / bell membranes
	default:
		return cWhite
	}
}

func popUI(c popupColor) ui.Color {
	switch c {
	case popRed:
		return cRose
	case popCyan:
		return cCyan
	case popCream:
		return cCream
	case popViolet:
		return cViolet
	default:
		return cGold
	}
}

func formatTime(sec float64) string {
	s := max(0, int(sec))
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

func upgradeSummary(levels [upgradeCount]int) string {
	parts := make([]string, 0, upgradeCount)
	for i := range upgradeKind(upgradeCount) {
		if levels[i] > 0 {
			parts = append(parts, fmt.Sprintf("%s ×%d", upgradeDefs[i].name, levels[i]))
		}
	}
	if len(parts) == 0 {
		return "无"
	}
	return strings.Join(parts, " · ")
}

func (g *nightGame) drawFrame(pt *ui.Painter, alpha float64) {
	w := g.w
	switch w.state {
	case stateTitle:
		g.drawTitleScreen(pt)
	case stateSetup:
		g.drawSetupScreen(pt)
	case stateIntro:
		g.drawScene(pt, 1)
		g.drawIntroLayer(pt)
	case stateBattle:
		g.drawScene(pt, alpha)
		if w.player.hurtFlash > 0 && !g.ui.reduced {
			g.drawHurtVignette(pt, clamp01(w.player.hurtFlash/0.25)*0.82)
		}
		g.drawHUDModern(pt)
		if w.paused {
			g.drawPauseLayer(pt)
		}
	case stateStageClear:
		g.drawScene(pt, 1)
		g.drawStageClearLayer(pt)
	case stateUpgrade:
		g.drawScene(pt, 1)
		g.drawUpgradeLayer(pt)
	case stateVictory:
		g.drawScene(pt, 1)
		g.drawVictoryLayer(pt)
	case stateDefeat:
		g.drawScene(pt, 1)
		g.drawDefeatLayer(pt)
	}
	if g.recordsOpen {
		g.drawRecordsScreen(pt)
	}
	if g.runeGridOpen {
		g.drawRuneGridScreen(pt)
	}
	if g.talentsOpen {
		g.drawTalentsScreen(pt)
	}
	if g.challengeOpen {
		g.drawChallengeScreen(pt)
	}
	if g.practiceOpen {
		g.drawPracticeScreen(pt)
	}
	if g.combatStatsOpen {
		g.drawCombatStatsScreen(pt)
	}
	if g.replayActive {
		g.drawReplayOverlay(pt)
	}
	if g.settingsOpen {
		g.drawSettingsScreen(pt)
	}
}

// drawHurtVignette adds an edge-only red pulse on top of the arena; the centre
// stays clear so damage never hides incoming attacks.
func (g *nightGame) drawHurtVignette(pt *ui.Painter, k float64) {
	a := float32(clamp01(k))
	if a <= 0 {
		return
	}
	edge := ui.RGBA(206, 44, 62, 0.30*a)
	clearCol := ui.RGBA(206, 44, 62, 0)
	pt.FillGradient(ur(0, 0, canvasW, 150), ui.LinearGradient{Angle: 180, From: edge, To: clearCol}, 0)
	pt.FillGradient(ur(0, canvasH-170, canvasW, 170), ui.LinearGradient{Angle: 180, From: clearCol, To: edge}, 0)
	pt.FillGradient(ur(0, 0, 160, canvasH), ui.LinearGradient{Angle: 90, From: edge, To: clearCol}, 0)
	pt.FillGradient(ur(canvasW-160, 0, 160, canvasH), ui.LinearGradient{Angle: 90, From: clearCol, To: edge}, 0)
}

func (g *nightGame) drawBackground(pt *ui.Painter, bm *ui.Bitmap) {
	g.drawBackgroundOffset(pt, bm, 0, 0)
}

// drawBackgroundOffset applies 0.25x camera parallax to the painted backdrop on
// an over-scanned margin (never exposes empty screen edges) while the vignette
// gradients stay anchored to screen space.
func (g *nightGame) drawBackgroundOffset(pt *ui.Painter, bm *ui.Bitmap, bdx, bdy float64) {
	full := ur(0, 0, canvasW, canvasH)
	imgRect := full
	if bdx != 0 || bdy != 0 {
		imgRect = ur(-16+bdx, -16+bdy, canvasW+32, canvasH+32)
	}
	pt.ImageRegion(bm, ui.Rect{}, imgRect, ui.ImageOptions{})
	pt.FillGradient(full, ui.LinearGradient{
		Angle: 180, From: ui.RGBA(4, 8, 22, 0.48), To: ui.RGBA(4, 8, 22, 0.10),
	}, 0)
	pt.FillGradient(ur(0, canvasH-170, canvasW, 170), ui.LinearGradient{
		Angle: 180, From: ui.RGBA(3, 6, 16, 0), To: ui.RGBA(3, 6, 16, 0.66),
	}, 0)
}

// ambientTime freezes looping shimmer under reduced flashing while leaving
// event-driven effects (shockwaves, rings, damage numbers) running.
func (g *nightGame) ambientTime() float64 {
	if g.ui.reduced || g.ui.motionReduced {
		return 0.37
	}
	return g.steps / 60
}

func (g *nightGame) battlePulse(rate, phase float64) float64 {
	if g.ui.reduced || g.ui.motionReduced {
		return 0.5
	}
	return 0.5 + 0.5*math.Sin(g.steps*rate+phase)
}

// drawMotes draws slow fireflies around the edge of the arena. They are
// computed from the deterministic step counter, never from the world RNG.
func (g *nightGame) drawMotes(pt *ui.Painter) {
	arenaRX, arenaRY := g.w.arenaRadii()
	t := g.ambientTime()
	for layer := range 2 {
		count := 7
		lf := float64(layer)
		for i := range count {
			fi := float64(i) + lf*31
			angle := t*(0.12+0.03*lf) + fi*1.73
			rx := arenaRX*(0.56+0.30*lf) + 20*math.Sin(t*0.41+fi*1.1)
			ry := arenaRY*(0.52+0.29*lf) + 16*math.Cos(t*0.37+fi*0.7)
			x := arenaCX + rx*math.Cos(angle)
			y := arenaCY - 8 + ry*math.Sin(angle)
			blink := g.battlePulse(1.5+0.6*lf, fi*2.3)
			col := cGold
			if i%3 == 0 {
				col = cCyan
			}
			size := 1.05 + 0.65*lf + 0.55*blink
			alpha := float32((0.15 + 0.12*lf) * (0.55 + 0.45*blink))
			if layer == 1 {
				glow(pt, x, y, 12+4*blink, col, alpha*1.25)
			}
			fillCircle(pt, x, y, size, col.Alpha(min(0.65, alpha+0.16)))
		}
	}
}

type renderActor struct {
	footY float64
	index int
	hero  bool
}

func (g *nightGame) drawScene(pt *ui.Painter, alpha float64) {
	w := g.w
	dx, dy := g.cameraShakeOffset()
	g.drawBackgroundOffset(pt, g.art.bgForStage(w.stage), dx*0.25, dy*0.25)
	draw := func(painter *ui.Painter) {
		g.drawArenaDepth(painter)
		g.drawArenaRim(painter)
		// Reduced flashing doubles as a low-effects mode for decorative layers.
		// Hazards and telegraphs remain below and are always painted so danger
		// information is never removed by an accessibility preference.
		if !g.ui.reduced {
			g.drawMotes(painter)
			g.drawGroundWaves(painter)
			g.drawShockwaves(painter)
			g.drawTrails(painter)
		}
		g.drawBursts(painter)
		g.drawPending(painter)
		g.drawTideZone(painter)
		g.drawRiftTide(painter)
		g.drawMechZones(painter)
		// Transition overlays dim the arena; the keeper is not part of the
		// reward or victory tableaux and would otherwise peek between cards.
		keepKeeper := w.state != stateUpgrade && w.state != stateVictory && w.state != stateStageClear
		if keepKeeper && !g.ui.reduced {
			g.drawArcGhosts(painter)
		}
		g.drawActorShadows(painter, alpha)
		g.drawActors(painter, alpha, keepKeeper)
		if keepKeeper {
			g.drawMechPlayerBadges(painter)
		}
		g.drawProjectiles(painter, alpha)
		if keepKeeper {
			g.drawSlashArc(painter, alpha)
		}
		if !g.ui.reduced {
			g.drawParticles(painter)
			g.drawImpacts(painter)
		}
		// Redraw hostile bullet cores above sparks/novas so a bright explosion
		// never hides an enemy bullet; telegraphs still sit above these cores.
		g.drawEnemyProjectileCores(painter, alpha)
		// Warnings sit above ground texture and all ambient/particle layers so
		// a busy nova can never dim the shape or timing of an incoming attack.
		g.drawHazards(painter)
		g.drawTelegraphs(painter)
		g.drawB3Overlays(painter, alpha)
		g.drawSpiralTelegraphs(painter)
		g.drawBossPhaseSweep(painter)
		if !g.ui.reduced {
			g.drawQteSpeedLines(painter, alpha)
		}
		g.drawPopups(painter)
		if !g.ui.reduced {
			g.drawQteFlash(painter)
		}
	}
	if dx != 0 || dy != 0 {
		pt.Transform(ui.Translation(float32(dx), float32(dy)), 0, 0, func() { draw(pt) })
		return
	}
	draw(pt)
}

func (g *nightGame) drawArenaRim(pt *ui.Painter) {
	arenaRX, arenaRY := g.w.arenaRadii()
	lights := arenaLightingFor(g.w.stage)
	// Broken arcs replace the old full ellipse so the boundary reads as a
	// painted frame instead of another closed range indicator.
	segments := []struct {
		a0, a1 float64
		warm   bool
	}{
		{0.04, 0.58, true}, {0.74, 1.38, true}, {1.55, 2.18, false},
		{2.36, 3.04, true}, {3.22, 3.86, false}, {4.04, 4.72, true},
		{4.90, 5.48, false}, {5.64, 6.22, true},
	}
	for i, s := range segments {
		col := lights.lamp
		alpha := float32(0.20)
		if !s.warm {
			col = lights.cool
			alpha = 0.12
		}
		withEllipseArcPoints(arenaCX, arenaCY, arenaRX, arenaRY, s.a0, s.a1, 14, func(pts [][2]float32) {
			pt.StrokePolyline(pts, 9, col.Alpha(alpha*0.22))
			pt.StrokePolyline(pts, 2, col.Alpha(alpha))
			end := pts[len(pts)-1]
			fillCircle(pt, float64(end[0]), float64(end[1]), 2.2+float64(i%2)*0.5, col.Alpha(alpha*1.4))
		})
	}
	withEllipseArcPoints(arenaCX, arenaCY, arenaRX-18, arenaRY-12, 0.30, 2.72, 22, func(pts [][2]float32) {
		pt.StrokePolyline(pts, 1, lights.cool.Alpha(0.10))
	})
}

var ellipseArcPool = sync.Pool{New: func() any {
	pts := make([][2]float32, 0, 25)
	return &pts
}}

// withEllipseArcPoints fills a pooled elliptical-arc polyline and hands it to
// paint; the slice is only valid during the callback.
func withEllipseArcPoints(cx, cy, rx, ry, from, to float64, steps int, paint func(pts [][2]float32)) {
	if steps < 2 {
		steps = 2
	}
	bp := ellipseArcPool.Get().(*[][2]float32)
	pts := (*bp)[:0]
	for i := 0; i <= steps; i++ {
		a := from + (to-from)*float64(i)/float64(steps)
		pts = append(pts, [2]float32{
			float32(cx + rx*math.Cos(a)),
			float32(cy + ry*math.Sin(a)),
		})
	}
	paint(pts)
	*bp = pts[:0]
	ellipseArcPool.Put(bp)
}

func (g *nightGame) drawTelegraphs(pt *ui.Painter) {
	w := g.w
	pulse := g.battlePulse(0.42, 0)
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}
		if isBossKind(e.kind) && e.action == actFanWindup {
			// Locked-direction fan preview: the exact 5/7 lanes drawn here are
			// the exact rays fireBossFan launches along e.dir at windup end.
			d := e.dir.norm()
			if d.len() < 1e-6 {
				d = vec{0, -1}
			}
			base := math.Atan2(d.y, d.x)
			const halfSpread = 35 * math.Pi / 180
			const reach = 250.0
			origin := e.pos.add(d.scale(e.radius * 0.65))
			fanWindup := bossFanWindup
			if e.kind == kindXuanming {
				fanWindup = xuanmingFanWindup
			}
			if e.windupDur > 0 {
				fanWindup = e.windupDur
			}
			progress := clamp01(1 - e.actionTimer/fanWindup)
			dirs := bossFanDirections(d, e.phase)
			count := 5
			if e.phase >= 2 {
				count = 7
			}
			glow(pt, e.pos.x+d.x*40, e.pos.y+d.y*40, 74, ui.RGB(255, 132, 96), float32(0.14+0.12*progress))
			for i := 0; i < count; i++ {
				v := dirs[i]
				end := origin.add(v.scale(reach))
				fillEnd := origin.add(v.scale(reach * progress))
				seg(pt, float32(origin.x), float32(origin.y), float32(end.x), float32(end.y),
					9, ui.RGBA(255, 120, 96, float32(0.07+0.08*progress)))
				seg(pt, float32(origin.x), float32(origin.y), float32(end.x), float32(end.y),
					1.5, ui.RGBA(255, 174, 128, 0.46))
				if progress > 0.01 {
					seg(pt, float32(origin.x), float32(origin.y), float32(fillEnd.x), float32(fillEnd.y),
						5, ui.RGBA(255, 148, 108, float32(0.18+0.14*progress)))
				}
			}
			strokeArc(pt, origin.x, origin.y, reach, base-halfSpread, base+halfSpread, 3.2,
				ui.RGBA(255, 158, 112, float32(0.62+0.20*progress)))
			seg(pt, float32(origin.x), float32(origin.y), float32(origin.x+math.Cos(base-halfSpread)*reach),
				float32(origin.y+math.Sin(base-halfSpread)*reach), 2.4, ui.RGBA(255, 168, 120, 0.72))
			seg(pt, float32(origin.x), float32(origin.y), float32(origin.x+math.Cos(base+halfSpread)*reach),
				float32(origin.y+math.Sin(base+halfSpread)*reach), 2.4, ui.RGBA(255, 168, 120, 0.72))
			continue
		}
		if isBossKind(e.kind) && e.action == actRingWindup {
			// Ten fixed rays matching e.ringOffset (no rotation during windup):
			// clear gaps between rays are visible from the moment it starts.
			progress := clamp01(1 - e.actionTimer/e.windupTotal(bossRingWindup))
			outerR := e.radius + 104.0
			strokeCircle(pt, e.pos.x, e.pos.y, outerR, 2.4, ui.RGBA(255, 146, 196, float32(0.48+0.24*progress)))
			strokeCircle(pt, e.pos.x, e.pos.y, e.radius+12+(outerR-e.radius-12)*(1-progress), 1.8,
				ui.RGBA(255, 204, 170, float32(0.36+0.32*progress)))
			glow(pt, e.pos.x, e.pos.y, 108, ui.RGB(236, 124, 196), float32(0.12+0.10*progress))
			for i := range 10 {
				ang := e.ringOffset + float64(i)*2*math.Pi/10
				v := vec{math.Cos(ang), math.Sin(ang)}
				a := e.pos.add(v.scale(e.radius * 0.85))
				b := e.pos.add(v.scale(outerR))
				seg(pt, float32(a.x), float32(a.y), float32(b.x), float32(b.y), 2.4,
					ui.RGBA(255, 162, 204, float32(0.46+0.28*progress)))
				if progress > 0.01 {
					fillB := a.add(v.scale((outerR - e.radius*0.85) * progress))
					seg(pt, float32(a.x), float32(a.y), float32(fillB.x), float32(fillB.y), 5,
						ui.RGBA(255, 120, 170, 0.26))
				}
				fillCircle(pt, b.x, b.y, 2.8, ui.RGBA(255, 214, 228, 0.72))
			}
			continue
		}
		if e.kind == kindTideWarden && e.action == actTideWindup {
			// The three live hazards in drawHazards already own the clamped positions
			// and actual fuse. Only the caster-to-target tether belongs here.
			seg(pt, float32(e.pos.x), float32(e.pos.y), float32(e.targetPos.x), float32(e.targetPos.y), 2.2, ui.RGBA(120, 228, 238, 0.40))
			continue
		}
		if e.kind == kindWarden && e.action == actTelegraph && e.dir.len() > 1e-6 {
			base := math.Atan2(e.dir.y, e.dir.x)
			reach := 110 + e.radius
			progress := clamp01(1 - e.actionTimer/wardenWindup)
			col := ui.RGBA(255, 122, 104, float32(0.30+0.22*pulse))
			lp := vec{e.pos.x + math.Cos(base-math.Pi/3)*reach, e.pos.y + math.Sin(base-math.Pi/3)*reach}
			rp := vec{e.pos.x + math.Cos(base+math.Pi/3)*reach, e.pos.y + math.Sin(base+math.Pi/3)*reach}
			// A soft sector band grows from one boundary: fill is distinct
			// from the full sector outline and from the active hit area.
			if progress > 0.01 {
				fillEnd := base - math.Pi/3 + (2*math.Pi/3)*progress
				fillCol := ui.RGBA(255, 154, 112, float32(0.13+0.07*progress))
				withArcPoints(e.pos.x, e.pos.y, reach*0.84, base-math.Pi/3, fillEnd, func(pts [][2]float32) {
					pt.StrokePolyline(pts, 18, fillCol)
					pt.StrokePolyline(pts, 4, ui.RGBA(255, 196, 152, 0.38))
				})
			}
			seg(pt, float32(e.pos.x), float32(e.pos.y), float32(lp.x), float32(lp.y), 3, col)
			seg(pt, float32(e.pos.x), float32(e.pos.y), float32(rp.x), float32(rp.y), 3, col)
			strokeArc(pt, e.pos.x, e.pos.y, reach, base-math.Pi/3, base+math.Pi/3, 4, ui.RGBA(255, 146, 108, 0.72))
			strokeArc(pt, e.pos.x, e.pos.y, reach-7, base-math.Pi/3, base+math.Pi/3, 1.5, ui.RGBA(255, 218, 170, 0.34))
			for _, sign := range []float64{-1, 1} {
				tipAngle := base + sign*math.Pi/3
				tip := vec{e.pos.x + math.Cos(tipAngle)*reach, e.pos.y + math.Sin(tipAngle)*reach}
				fillCircle(pt, tip.x, tip.y, 3.5, ui.RGBA(255, 206, 158, 0.75))
			}
			glow(pt, e.pos.x+e.dir.x*70, e.pos.y+e.dir.y*70, 46, cRose, float32(0.08+0.07*pulse))
			continue
		}
		if !enemySpecFor(e.kind).chargeThreat || e.action != actTelegraph {
			continue
		}
		if e.dir.len() < 1e-6 {
			continue
		}
		// Truncate the lane to the arena boundary: moveEnemyBy stops a charge
		// at the edge too, so the drawn arrow tip must match the real endpoint.
		length := min(e.chargeSpeed*e.chargeTime, w.arenaRayDist(e.pos, e.dir))
		thickness := 24.0
		duration := stoneWindup
		if enemySpecFor(e.kind).isBoss {
			thickness = 34
			duration = bossChargeWindup
			if e.kind == kindXuanming {
				duration = xuanmingChargeWindup
			}
		} else if e.kind == kindCrow {
			thickness = 18
			duration = crowWindup
		}
		end := e.pos.add(e.dir.scale(length))
		if isBossKind(e.kind) && e.windupDur > 0 {
			duration = e.windupDur
		}
		progress := clamp01(1 - e.actionTimer/duration)
		perp := vec{-e.dir.y, e.dir.x}
		seg(pt, float32(e.pos.x), float32(e.pos.y), float32(end.x), float32(end.y),
			float32(thickness), ui.RGBA(255, 96, 86, float32(0.11+0.04*pulse)))
		// Parallel borders and quarter ticks turn the lane into a measured
		// runway; the filled inner band shows charge progress without moving
		// the destination arrow.
		for _, sign := range []float64{-1, 1} {
			off := perp.scale(sign * thickness * 0.50)
			a := e.pos.add(off)
			b := end.add(off)
			seg(pt, float32(a.x), float32(a.y), float32(b.x), float32(b.y), 1.5, ui.RGBA(255, 168, 132, 0.40))
		}
		for tick := 1; tick <= 4; tick++ {
			mid := e.pos.add(e.dir.scale(length * float64(tick) / 5))
			a := mid.add(perp.scale(-thickness * 0.50))
			b := mid.add(perp.scale(thickness * 0.50))
			seg(pt, float32(a.x), float32(a.y), float32(b.x), float32(b.y), 1.3, ui.RGBA(255, 194, 152, 0.28))
		}
		if progress > 0.01 {
			fillEnd := e.pos.add(e.dir.scale(length * progress))
			seg(pt, float32(e.pos.x), float32(e.pos.y), float32(fillEnd.x), float32(fillEnd.y),
				float32(thickness*0.62), ui.RGBA(255, 134, 100, float32(0.20+0.06*pulse)))
		}
		seg(pt, float32(e.pos.x), float32(e.pos.y), float32(end.x), float32(end.y),
			float32(thickness*0.26), ui.RGBA(255, 190, 148, float32(0.62+0.14*pulse)))
		base := math.Atan2(e.dir.y, e.dir.x)
		for _, sign := range []float64{-1, 1} {
			a := base + math.Pi + sign*0.48
			tip := end.add(vec{math.Cos(a), math.Sin(a)}.scale(28))
			seg(pt, float32(end.x), float32(end.y), float32(tip.x), float32(tip.y), 4.5, ui.RGBA(255, 212, 166, 0.85))
		}
		strokeCircle(pt, e.pos.x, e.pos.y, e.radius*1.25, 2, ui.RGBA(255, 138, 112, float32(0.34+0.12*pulse)))
	}
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp > 0 && e.kind == kindImp && e.action == actWindup {
			progress := clamp01(1 - e.actionTimer/impWindup)
			// Caster aura marks WHO is casting; the 95px circle on targetPos
			// marks WHERE the 0.9s rune will land once windup completes.
			glow(pt, e.pos.x, e.pos.y-10, 52, ui.RGB(255, 134, 86), float32(0.18+0.06*pulse))
			strokeCircle(pt, e.pos.x, e.pos.y, e.radius*0.85, 1.6, ui.RGBA(255, 160, 110, 0.45))

			tx, ty, r := e.targetPos.x, e.targetPos.y, 95.0
			glow(pt, tx, ty, r*0.95, ui.RGB(255, 118, 84), float32(0.07+0.09*progress))
			strokeCircle(pt, tx, ty, r, 2.4, ui.RGBA(255, 132, 102, float32(0.52+0.20*pulse)))
			strokeCircle(pt, tx, ty, r*(1-0.72*progress), 1.8, ui.RGBA(255, 198, 142, float32(0.45+0.30*progress)))
			if progress > 0.01 {
				strokeArc(pt, tx, ty, r-6, -math.Pi/2, -math.Pi/2+2*math.Pi*progress, 4, ui.RGBA(255, 214, 160, 0.88))
			}
			twinkle := g.ambientTime()*0.9 + float64(i)*0.8
			for k := range 4 {
				a := twinkle + float64(k)*math.Pi/2
				x := tx + math.Cos(a)*(r-12)
				y := ty + math.Sin(a)*(r-12)
				fillCircle(pt, x, y, 2.4, ui.RGBA(255, 196, 136, 0.68))
			}
		}
	}
}

func (g *nightGame) drawHazards(pt *ui.Painter) {
	w := g.w
	spinTime := g.ambientTime()
	for i := range w.hazards {
		h := &w.hazards[i]
		k := clamp01(1 - h.fuse/max(0.01, h.maxFuse))
		pulse := g.battlePulse(0.6, float64(i))
		if h.source.enemy == uint8(kindTideWarden) && h.source.attack == attackLightning {
			g.drawTideWarning(pt, h, k)
			continue
		}
		// The inner disc closes in as the fuse runs out so danger reads at a glance.
		strokeCircle(pt, h.pos.x, h.pos.y, h.radius, 3, ui.RGBA(255, 117, 104, float32(0.48+0.18*pulse)))
		if g.prefs.HighContrast {
			strokeCircle(pt, h.pos.x, h.pos.y, h.radius+8, 2, ui.RGBA(255, 240, 214, 0.65))
		}
		if g.prefs.Colorblind {
			// Shape cue in addition to colour: center crosshair inside danger zone.
			cross := h.radius * 0.28
			seg(pt, float32(h.pos.x-cross), float32(h.pos.y), float32(h.pos.x+cross), float32(h.pos.y), 2.4, ui.RGBA(255, 236, 200, 0.78))
			seg(pt, float32(h.pos.x), float32(h.pos.y-cross), float32(h.pos.x), float32(h.pos.y+cross), 2.4, ui.RGBA(255, 236, 200, 0.78))
		}
		strokeCircle(pt, h.pos.x, h.pos.y, h.radius+5, 1.2, ui.RGBA(255, 180, 126, 0.28))
		strokeCircle(pt, h.pos.x, h.pos.y, h.radius*(1-0.85*k), 2, ui.RGBA(255, 200, 142, float32(0.62+0.18*pulse)))
		strokeCircle(pt, h.pos.x, h.pos.y, max(2, h.radius*0.12), 1.5, ui.RGBA(255, 224, 172, float32(0.55*k)))
		glow(pt, h.pos.x, h.pos.y, h.radius*0.9, ui.RGB(255, 112, 84), float32(0.08+0.18*k))
		for j := range 6 {
			a := spinTime*1.8 + float64(j)*math.Pi/3
			x := h.pos.x + math.Cos(a)*h.radius*0.82
			y := h.pos.y + math.Sin(a)*h.radius*0.82
			fillCircle(pt, x, y, 3.4, ui.RGBA(255, 200, 138, float32(0.62+0.20*pulse)))
		}
	}
}

func (g *nightGame) drawQteFlash(pt *ui.Painter) {
	if g.ui.reduced {
		return
	}
	a := g.w.qteFlashAlpha()
	if a <= 0 {
		return
	}
	edge := ui.RGBA(92, 236, 234, float32(0.20*a))
	clearCol := ui.RGBA(92, 236, 234, 0)
	pt.FillGradient(ur(0, 0, canvasW, 170), ui.LinearGradient{Angle: 180, From: edge, To: clearCol}, 0)
	pt.FillGradient(ur(0, canvasH-190, canvasW, 190), ui.LinearGradient{Angle: 180, From: clearCol, To: edge}, 0)
	pt.FillGradient(ur(0, 0, 180, canvasH), ui.LinearGradient{Angle: 90, From: edge, To: clearCol}, 0)
	pt.FillGradient(ur(canvasW-180, 0, 180, canvasH), ui.LinearGradient{Angle: 90, From: clearCol, To: edge}, 0)
}

// drawBossPhaseSweep is the readable announcement that the boss crossed its
// half-health threshold. It is a single top-to-bottom light pass beneath the
// boss gauge, not a screen flicker, and is skipped entirely in reduced mode.
func (g *nightGame) drawBossPhaseSweep(pt *ui.Painter) {
	if g.ui.reduced {
		return
	}
	for i := range g.w.enemies {
		e := &g.w.enemies[i]
		if !enemySpecFor(e.kind).isBoss || e.action != actPhaseShift || e.actionTimer <= 0 {
			continue
		}
		remaining := clamp01(e.actionTimer / 1.0)
		progress := 1 - remaining
		y := 138 + 78*progress
		fade := math.Sin(progress * math.Pi)
		if fade <= 0.01 {
			continue
		}
		x0, x1 := 384.0, 896.0
		seg(pt, float32(x0), float32(y), float32(x1), float32(y), 18, ui.RGBA(223, 152, 255, float32(0.08*fade)))
		seg(pt, float32(x0+60), float32(y), float32(x1-60), float32(y), 4, ui.RGBA(237, 196, 255, float32(0.36*fade)))
		seg(pt, float32(x0+150), float32(y-3), float32(x1-150), float32(y-3), 1.4, ui.RGBA(255, 246, 226, float32(0.50*fade)))
		for _, side := range []float64{x0, x1} {
			fillCircle(pt, side, y, 2.6, ui.RGBA(241, 204, 255, float32(0.65*fade)))
		}
	}
}

// drawQteSpeedLines are localised to the keeper's dodge: short radial strokes
// fade outward over the same 0.35s window as the QTE trigger. The arena stays
// visible (no full-screen freeze), and reduced flashing skips the effect.
func (g *nightGame) drawQteSpeedLines(pt *ui.Painter, alpha float64) {
	if g.ui.reduced {
		return
	}
	a := clamp01(g.w.qteFlashAlpha())
	if a <= 0.01 {
		return
	}
	at := lerpVec(g.w.player.prev, g.w.player.pos, alpha)
	progress := 1 - a
	const rayCount = 12
	for i := range rayCount {
		angle := float64(i)*2*math.Pi/rayCount + 0.19 + float64(i%2)*0.08
		inner := 58 + 46*progress + float64(i%3)*6
		length := 34 + float64((i*5)%4)*9
		ca, sa := math.Cos(angle), math.Sin(angle)
		x0 := at.x + ca*inner
		y0 := at.y - 6 + sa*inner*0.82
		x1 := at.x + ca*(inner+length)
		y1 := at.y - 6 + sa*(inner+length)*0.82
		width := float32(2.6 - 1.1*progress)
		seg(pt, float32(x0), float32(y0), float32(x1), float32(y1), width, ui.RGBA(164, 244, 240, float32((0.34+0.16*float64(i%2))*a)))
		if i%3 == 0 {
			seg(pt, float32(x1-7), float32(y1), float32(x1+3), float32(y1+2), width, ui.RGBA(240, 255, 248, float32(0.46*a)))
		}
	}
	// A broken halo separates the keeper from the streaks and reads as a
	// deliberate, timed effect rather than an ambient aura.
	for k := range 3 {
		start := float64(k)*2*math.Pi/3 + 0.36 + 0.22*progress
		strokeArc(pt, at.x, at.y-4, 46+18*progress, start, start+1.25, 2.4, ui.RGBA(183, 247, 240, float32(0.48*a)))
	}
}

func (g *nightGame) drawPending(pt *ui.Painter) {
	w := g.w
	// Use the simulation clock (which freezes on pause/hitstop) instead of
	// g.steps, and freeze ambient motion altogether in reduced flashing.
	t := w.stageTime
	if g.ui.reduced {
		t = 0.37
	}
	for _, ps := range w.pending {
		spec := enemySpecFor(ps.kind)
		radius := spec.pendingRadius
		if radius <= 0 {
			radius = 34
		}
		life := 0.65
		col := cViolet
		switch ps.kind {
		case kindImp:
			col = ui.RGB(255, 164, 104)
		case kindPaper, kindPaperlet:
			col = ui.RGB(244, 224, 178)
		case kindWarden:
			col = ui.RGB(126, 218, 208)
		case kindCrow:
			col = cCyan
		}
		if spec.isBoss {
			life = 0.95
			col = cGold
		}
		prog := 1 - clamp01(ps.timer/life)
		pulse := 0.5 + 0.5*math.Sin(t*7+float64(ps.pos.x)*0.03)
		glow(pt, ps.pos.x, ps.pos.y, radius*1.5, col, float32(0.16+0.18*prog))
		glow(pt, ps.pos.x, ps.pos.y, radius*0.65, cViolet, float32(0.28+0.20*pulse))
		strokeCircle(pt, ps.pos.x, ps.pos.y, radius*(0.75+0.32*prog), 2.5, col.Alpha(float32(0.40+0.35*prog)))
		strokeCircle(pt, ps.pos.x, ps.pos.y, radius*(1.2-0.25*prog), 1, cCream.Alpha(float32(0.14+0.20*prog)))
		for k := range 6 {
			a := t*1.8 + float64(k)*math.Pi/3
			r0 := radius * (0.4 + 0.25*prog)
			r1 := radius * (0.58 + 0.25*prog)
			seg(pt,
				float32(ps.pos.x+math.Cos(a)*r0), float32(ps.pos.y+math.Sin(a)*r0),
				float32(ps.pos.x+math.Cos(a)*r1), float32(ps.pos.y+math.Sin(a)*r1),
				3, col.Alpha(float32(0.35+0.35*prog)),
			)
		}
		fillCircle(pt, ps.pos.x, ps.pos.y, 4+5*prog, cCream.Alpha(float32(0.45+0.45*prog)))
	}
}

func enemySpriteSize(e *enemy) float64 {
	size := enemySpecFor(e.kind).spriteSize
	if e.elite == eliteFury {
		size *= 1.15
	}
	return size
}

// enemyBaseTint returns the multiply tint applied to the base enemy bitmap
// (zero Color = untinted in Mygo). Tide Warden owns dedicated silver-blue armour
// artwork, so neither the legacy blue fallback tint nor generic boss pink phase
// tint may multiply-darken it.
func enemyBaseTint(e *enemy) ui.Color {
	if e == nil {
		return ui.Color{}
	}
	if e.kind == kindStone && e.action == actCharge {
		return ui.RGBA(255, 206, 186, 1)
	}
	if e.kind == kindTideWarden {
		return ui.Color{}
	}
	if isBossKind(e.kind) && e.phase >= 2 {
		return ui.RGBA(255, 222, 255, 1)
	}
	return ui.Color{}
}

// ensureEnemySprites lazily binds each enemySpec's sprite slot once per game
// view, so adding a kind only needs one entry in the table below.
func (g *nightGame) ensureEnemySprites() {
	for k := enemyKind(0); k < enemyKindCount; k++ {
		if g.enemySprites[k] == nil && g.art != nil {
			g.enemySprites[k] = g.art.bitmapForKind(k)
		}
	}
}

func (g *nightGame) enemyBitmap(e *enemy) *ui.Bitmap {
	g.ensureEnemySprites()
	if int(e.kind) >= 0 && int(e.kind) < int(enemyKindCount) && g.enemySprites[e.kind] != nil {
		return g.enemySprites[e.kind]
	}
	return g.art.mist
}

// bitmapForKind is the single art binding point for enemy sprites.
func (a *artSet) bitmapForKind(k enemyKind) *ui.Bitmap {
	switch k {
	case kindMist:
		return a.mist
	case kindMoth:
		return a.moth
	case kindStone:
		return a.stone
	case kindCrow:
		return a.crow
	case kindImp:
		return a.imp
	case kindWarden:
		return a.warden
	case kindPaper, kindPaperlet:
		return a.paper
	case kindBellPriest:
		return a.bellPriest
	case kindCandlePuppet:
		return a.candlePuppet
	case kindXuanming:
		return a.xuanming
	case kindTideWarden:
		if a.tideWarden != nil {
			return a.tideWarden
		}
		return a.xuanming // defensive fallback only if optional slot ever nil
	default:
		return a.boss
	}
}

func drawFootShadow(pt *ui.Painter, x, y, rx, alpha float64) {
	pt.Transform(ui.Scaling(1, 0.36), float32(x), float32(y), func() {
		glow(pt, x, y, rx, ui.RGB(2, 5, 14), float32(alpha))
		fillCircle(pt, x, y, rx*0.56, ui.RGBA(2, 5, 14, float32(alpha*0.36)))
	})
}

// drawActorShadows is a separate ground pass so shadows stay attached to the
// floor even when bodies are drawn above or below each other.
func (g *nightGame) drawActorShadows(pt *ui.Painter, alpha float64) {
	w := g.w
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}
		at := lerpVec(e.prev, e.pos, alpha)
		drawFootShadow(pt, at.x, at.y+e.radius*0.82, e.radius*1.8, 0.56)
	}
	if w.state != stateUpgrade && w.state != stateVictory && w.state != stateStageClear {
		at := lerpVec(w.player.prev, w.player.pos, alpha)
		drawFootShadow(pt, at.x, at.y+17, 42, 0.58)
	}
}

// drawActors depth-sorts by foot position on alternating frames/hitstop frames
// (alpha interpolates between prev and pos), so a closing enemy occludes the
// keeper and a keeper who advances overlaps enemies naturally.
func (g *nightGame) drawActors(pt *ui.Painter, alpha float64, keepKeeper bool) {
	w := g.w
	// Reuse game-level backing slice across frames (zero make per draw) and
	// run a stable insertion sort (stable for equal footY via strict '>').
	actors := g.actorBuf[:0]
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}
		at := lerpVec(e.prev, e.pos, alpha)
		actors = append(actors, renderActor{footY: at.y + e.radius*0.82, index: i})
	}
	if keepKeeper {
		at := lerpVec(w.player.prev, w.player.pos, alpha)
		actors = append(actors, renderActor{footY: at.y + 17, index: -1, hero: true})
	}
	insertionSortActors(actors)
	g.actorBuf = actors
	for _, a := range actors {
		if a.hero {
			g.drawKeeper(pt, alpha)
		} else {
			g.drawEnemy(pt, &w.enemies[a.index], alpha)
		}
	}
}

// insertionSortActors sorts by footY ascending, preserving original slice
// order on ties (identical to sort.SliceStable for these values).
func insertionSortActors(actors []renderActor) {
	for i := 1; i < len(actors); i++ {
		key := actors[i]
		j := i - 1
		for ; j >= 0 && actors[j].footY > key.footY; j-- {
			actors[j+1] = actors[j]
		}
		actors[j+1] = key
	}
}

func (g *nightGame) drawEnemy(pt *ui.Painter, e *enemy, alpha float64) {
	w := g.w
	t := g.ambientTime()
	{
		at := lerpVec(e.prev, e.pos, alpha)
		size := enemySpriteSize(e)

		bob := 0.0
		scaleY := 1.0
		switch e.kind {
		case kindMist:
			bob = math.Sin(t*4.1+float64(e.id)*1.3) * 2.4
			scaleY = 1 + 0.035*math.Sin(t*5.0+float64(e.id))
		case kindMoth:
			bob = math.Sin(t*5.3+float64(e.id)*1.7) * 5.0
			scaleY = 1 + 0.055*math.Sin(t*8.0+float64(e.id)*1.7)
		case kindStone:
			bob = math.Sin(t*2.2+float64(e.id)) * 1.2
		case kindCrow:
			bob = math.Sin(t*7.0+float64(e.id)) * 3.0
			scaleY = 1 + 0.05*math.Sin(t*11+float64(e.id))
		case kindImp:
			bob = math.Sin(t*6.0+float64(e.id)) * 2.0
		case kindWarden:
			bob = math.Sin(t*1.8+float64(e.id)) * 0.8
		case kindPaper, kindPaperlet:
			bob = math.Sin(t*6.0+float64(e.id)*1.2) * 3.5
		case kindBoss, kindXuanming, kindTideWarden:
			bob = math.Sin(t*1.8) * 4.0
			scaleY = 1 + 0.02*math.Sin(t*2.7)
			aura := cViolet
			if e.phase >= 2 {
				aura = ui.RGB(232, 125, 218)
			}
			if e.kind == kindTideWarden {
				// Independent halberd warlord art: cold silver-blue aura (never QTE
				// spirit cyan), grounded heavy armour bob, and crown halo shown only
				// for phase 2 or tide-burst windup as a tactical telegraph.
				bob = math.Sin(t*1.8) * 1.5
				scaleY = 1 + 0.012*math.Sin(t*2.7)
				aura = ui.RGB(156, 196, 240)
				if tideWardenCrownVisible(e) {
					g.drawTideCrown(pt, at, e.phase)
				}
			}
			if e.action == actPhaseShift {
				aura = cCyan
			}
			glow(pt, at.x, at.y-4, 185, aura, 0.20)
			strokeCircle(pt, at.x, at.y+8, 78+6*math.Sin(t*3.0), 2, aura.Alpha(0.28))
		}
		if g.ui.reduced {
			bob = 0
			scaleY = 1
		}

		if e.kind == kindStone && e.action == actTelegraph {
			glow(pt, at.x, at.y, 80, ui.RGB(255, 112, 96), float32(0.14+0.12*math.Sin(t*14)))
		}
		if e.kind == kindMoth && e.action == actWindup {
			dir := aimAt(e.pos, w.player.pos, vec{1, 0})
			glow(pt, at.x+dir.x*14, at.y+dir.y*10, 36, cViolet, float32(0.24+0.18*math.Sin(t*18)))
		}
		if (e.kind == kindStone || isBossKind(e.kind) || e.kind == kindCrow) && e.action == actCharge {
			seg(pt, float32(at.x-e.dir.x*46), float32(at.y-e.dir.y*46), float32(at.x), float32(at.y),
				26, ui.RGBA(255, 124, 100, 0.20))
		}
		if e.kind == kindWarden && e.action == actTelegraph {
			// Warm amber aura (was cyan, which clashed with QTE spirit cyan).
			glow(pt, at.x, at.y, 68, ui.RGB(238, 192, 108), float32(0.12+0.10*math.Sin(t*10)))
		}
		if e.kind == kindImp && e.action == actWindup {
			glow(pt, at.x, at.y-8, 54, ui.RGB(255, 156, 90), float32(0.20+0.16*math.Sin(t*20)))
		}

		// Base tint carries only intentional state tints (charge, generic boss
		// phase); Tide Warden never receives multiply tint. e.flash uses white silhouette.
		tint := enemyBaseTint(e)
		flipX := w.player.pos.x < at.x
		opts := ui.ImageOptions{FlipX: flipX, Tint: tint}
		shadowY := at.y + e.radius*0.82 // matches drawActorShadows and depth-sort footY
		rectF := boxRect{x: at.x - size/2, y: shadowY - enemyHoverLift(e) - enemyFootV(e.kind)*size + bob, w: size, h: size}
		rect := ur(rectF.x, rectF.y, rectF.w, rectF.h)

		// Local squash-and-recover around the foot/shadow line (pure visual spring).
		sqX := 1.0
		sqY := scaleY
		if e.hitSquash > 0 {
			prog := 1 - clamp01(e.hitSquash/0.09)
			s := math.Sin(math.Pi * prog)
			ampX, ampY := 0.06, 0.04
			if enemySpecFor(e.kind).isBoss {
				ampX, ampY = 0.03, 0.02
			}
			if g.ui.reduced {
				ampX *= 0.5
				ampY *= 0.5
			}
			sqX -= ampX * s
			sqY += ampY * s
		}
		bm := g.enemyBitmap(e)
		wm := g.enemyWhiteBitmap(e)
		flashA := enemyFlashAlpha(e, g.ui.reduced)
		paintBody := func() {
			pt.ImageRegion(bm, ui.Rect{}, rect, opts)
			if wm != nil && flashA > 0 {
				pt.ImageRegion(wm, ui.Rect{}, rect, ui.ImageOptions{
					FlipX: flipX,
					Tint:  ui.RGBA(255, 255, 255, float32(flashA)),
				})
			}
		}
		if math.Abs(sqX-1) > 0.001 || math.Abs(sqY-1) > 0.001 {
			pt.Transform(ui.Scaling(float32(sqX), float32(sqY)), float32(at.x), float32(shadowY), paintBody)
		} else {
			paintBody()
		}
		if e.flash > 0 && !g.ui.reduced {
			glow(pt, at.x, rectF.y+size*0.42, size*0.44, ui.RGB(255, 248, 232), float32(0.10+0.16*flashA))
		}
		if e.stun > 0 && !enemySpecFor(e.kind).isBoss {
			for k := range 3 {
				a := t*5.0 + float64(k)*2*math.Pi/3
				x := at.x + math.Cos(a)*17
				y := rectF.y + size*0.05 + math.Sin(a)*3.5
				fillCircle(pt, x, y, 3.2, cCyan.Alpha(0.9))
			}
		}
		if e.slowT > 0 {
			// Frost arcs hug the feet, while a small six-spoke snow mark sits
			// beside the head so slow reads even in crowded groups.
			phase := g.ambientTime() * 1.5
			for k := range 2 {
				a0 := phase + float64(k)*math.Pi + 0.25
				withArcPoints(at.x, at.y+e.radius*0.78, e.radius*1.38, a0, a0+math.Pi*0.55, func(pts [][2]float32) {
					pt.StrokePolyline(pts, 3.2, ui.RGBA(112, 232, 236, 0.68))
					pt.StrokePolyline(pts, 8, ui.RGBA(112, 232, 236, 0.10))
				})
			}
			mx := at.x + size*0.26
			my := rectF.y + size*0.22
			glow(pt, mx, my, 15, cCyan, 0.36)
			spin := phase * 0.45
			for k := range 3 {
				a := spin + float64(k)*math.Pi/3
				seg(pt, float32(mx-math.Cos(a)*7), float32(my-math.Sin(a)*7),
					float32(mx+math.Cos(a)*7), float32(my+math.Sin(a)*7), 2.0, ui.RGBA(196, 246, 244, 0.88))
			}
			fillCircle(pt, mx, my, 2.0, ui.RGBA(230, 252, 248, 0.92))
		}
		if e.hp < e.maxHP && !enemySpecFor(e.kind).isBoss {
			const bw, bh = 58.0, 7.0
			x0 := at.x - bw/2
			// Keep small enemy bars out from under the top HUD glass panels.
			y0 := max(106.0, rectF.y-8)
			ratio := float64(e.hp) / float64(e.maxHP)
			bar := cRose.Alpha(0.95)
			switch enemySpecFor(e.kind).barTone {
			case hpBarSpirit:
				bar = ui.RGB(126, 218, 208).Alpha(0.95)
			case hpBarAmber:
				bar = ui.RGB(255, 176, 108).Alpha(0.95)
			}
			drawBar(pt, x0, y0, bw, bh, ratio, bar, ui.RGBA(4, 8, 20, 0.88), ui.RGBA(255, 246, 228, 0.32), 3.5)
		}
	}
}

func (g *nightGame) drawProjectiles(pt *ui.Painter, alpha float64) {
	w := g.w
	for i := range w.projectiles {
		pr := &w.projectiles[i]
		at := lerpVec(pr.prev, pr.pos, alpha)
		if !pr.friendly {
			prev := lerpVec(pr.prev, pr.pos, max(0, alpha-0.08))
			pulse := g.battlePulse(7.0, float64(pr.id)*0.9)
			seg(pt, float32(prev.x), float32(prev.y), float32(at.x), float32(at.y), float32(pr.radius*1.25), ui.RGBA(176, 132, 255, 0.22))
			glow(pt, at.x, at.y, pr.radius*3.2, cViolet, 0.32)
			// A dark seat and a hot rose-to-cream rim keep round bullets
			// identifiable against gold fire, cyan frost and bright particle
			// clusters alike. The rim pulse freezes in reduced flashing.
			fillCircle(pt, at.x, at.y, pr.radius*1.48, ui.RGBA(12, 7, 28, 0.66))
			strokeCircle(pt, at.x, at.y, pr.radius*(1.30+0.10*pulse), 2.2, ui.RGBA(255, 186, 226, 0.82))
			strokeCircle(pt, at.x, at.y, pr.radius*1.78, 1.1, ui.RGBA(177, 132, 255, 0.42))
			fillCircle(pt, at.x, at.y, pr.radius*0.72, ui.RGB(225, 194, 255))
			fillCircle(pt, at.x, at.y, pr.radius*0.34, cCream)
			// Two small notches read as an enemy sigil without adding text.
			seg(pt, float32(at.x-pr.radius*0.52), float32(at.y-pr.radius*0.52),
				float32(at.x-pr.radius*0.85), float32(at.y-pr.radius*0.85), 1.8, ui.RGBA(255, 207, 232, 0.72))
			seg(pt, float32(at.x+pr.radius*0.52), float32(at.y+pr.radius*0.52),
				float32(at.x+pr.radius*0.85), float32(at.y+pr.radius*0.85), 1.8, ui.RGBA(255, 207, 232, 0.72))
			continue
		}
		ang := math.Atan2(pr.vel.y, pr.vel.x)
		if pr.evolved {
			// Evolved marker uses four broken corner arcs instead of a closed circle
			// so it never rounds off star or crescent silhouettes.
			for k := 0; k < 4; k++ {
				a := float64(k)*math.Pi/2 + math.Pi/4
				strokeArc(pt, at.x, at.y, pr.radius+4, a-0.16, a+0.16, 2, cGold.Alpha(0.78))
			}
		}
		switch pr.shape {
		case projSunArrow:
			drawDirectionalTrail(pt, at, pr.vel, 92, cGold, g.ui.reduced)
			g.drawSunArrow(pt, at, ang, pr.radius)
		case projArrow:
			// 风铃弓 arrows use wind-bell jade (#8EE4C0), never QTE spirit cyan.
			col := ui.RGB(142, 228, 192)
			drawDirectionalTrail(pt, at, pr.vel, 56, col, g.ui.reduced)
			if !g.ui.reduced {
				glow(pt, at.x, at.y, pr.radius*2.4, col, 0.30)
			}
			length := float32(28 + pr.radius*0.85)
			tipX := length * 0.42
			neckX := length * 0.10
			barbY := length * 0.24
			tailX := -length
			tipCol := ui.RGB(206, 252, 226)
			pt.Transform(ui.Rotation(float32(ang*180/math.Pi)), float32(at.x), float32(at.y), func() {
				// Dark outline silhouette so the jade arrow reads over bright floor rings.
				seg(pt, tailX, 0, tipX, 0, 8.2, skillBacking.Alpha(0.85))
				seg(pt, tipX, 0, neckX, -barbY, 8.4, skillBacking.Alpha(0.85))
				seg(pt, tipX, 0, neckX, barbY, 8.4, skillBacking.Alpha(0.85))
				// Jade shaft + broad jade arrowhead (cream kept only as a hairline tip).
				seg(pt, tailX, 0, tipX, 0, 4.2, col)
				seg(pt, tipX, 0, neckX, -barbY, 5.2, col)
				seg(pt, tipX, 0, neckX, barbY, 5.2, col)
				seg(pt, tipX, 0, neckX*0.6, 0, 2.4, tipCol.Alpha(0.92))
				// Wind-bell fletching feathers near the tail (three fanned barbs).
				for f := range 2 {
					s := float32(1 - 2*f)
					seg(pt, tailX+2, 0, tailX+12, s*7.5, 3.4, col.Alpha(0.95))
					seg(pt, tailX+5, 0, tailX+15, s*5.5, 2.4, tipCol.Alpha(0.85))
				}
				fillCircle(pt, float64(tipX), 0, 2.6, tipCol)
			})
		case projBolt:
			col := ui.RGB(255, 184, 86) // copper-molten gold
			wMul := float32(1.0)
			if pr.evolved {
				wMul = 1.28 // 破阵 evolution: visibly wider heavy bolt
			}
			drawDirectionalTrail(pt, at, pr.vel, 78, col, g.ui.reduced)
			if !g.ui.reduced {
				glow(pt, at.x, at.y, float64(28*wMul), col, 0.38)
			}
			vaneCol := ui.RGB(218, 124, 62) // warm copper vanes (replaces spirit cyan)
			tipX := float32(23) * wMul
			neckX := float32(6) * wMul
			barbY := float32(12.5) * wMul
			tailX := float32(-24) * wMul
			pt.Transform(ui.Rotation(float32(ang*180/math.Pi)), float32(at.x), float32(at.y), func() {
				seg(pt, tailX, 0, tipX, 0, 12*wMul, skillBacking.Alpha(0.88))
				seg(pt, tipX, 0, neckX, -barbY, 11*wMul, skillBacking.Alpha(0.88))
				seg(pt, tipX, 0, neckX, barbY, 11*wMul, skillBacking.Alpha(0.88))
				// Heavy copper vanes flare wide at the tail so crossbow reads apart from bow.
				seg(pt, tailX+3, 0, tailX-8*wMul, -float32(11)*wMul, 5.2*wMul, vaneCol)
				seg(pt, tailX+3, 0, tailX-8*wMul, float32(11)*wMul, 5.2*wMul, vaneCol)
				seg(pt, tailX+2, 0, tailX+10*wMul, -float32(9)*wMul, 4.2*wMul, vaneCol.Alpha(0.85))
				seg(pt, tailX+2, 0, tailX+10*wMul, float32(9)*wMul, 4.2*wMul, vaneCol.Alpha(0.85))
				// Chunky bolt shaft and broad copper-gold broadhead.
				seg(pt, tailX, 0, tipX, 0, 7.2*wMul, col)
				seg(pt, tipX, 0, neckX, -barbY, 8.2*wMul, col)
				seg(pt, tipX, 0, neckX, barbY, 8.2*wMul, col)
				seg(pt, tailX+4, 0, tipX-float32(2), 0, 2.8*wMul, ui.RGB(255, 232, 164))
				fillCircle(pt, float64(tipX), 0, float64(3.4*wMul), ui.RGB(255, 240, 196))
			})
		case projOrb:
			// 星火杖星火：固定的「紫罗兰外晕 + 暖金星核」四角星弹，不再因追踪变金圆球。
			g.drawStaffOrb(pt, pr, at)
		case projChakram:
			// Real high-speed spin (no longer just pointing along velocity).
			spin := pr.age * 16.0
			if g.ui.reduced {
				spin = -math.Pi / 2
			}
			col := ui.RGB(242, 212, 143) // outbound moon-gold
			rimCol := ui.RGB(226, 234, 255)
			if pr.returning {
				col = ui.RGB(226, 234, 255) // return moon-silver (never spirit cyan)
				rimCol = ui.RGB(255, 226, 156)
			}
			drawDirectionalTrail(pt, at, pr.vel, 42, col, g.ui.reduced)
			fade := clamp01(pr.life/0.22 + 0.35)
			if !g.ui.reduced {
				glow(pt, at.x, at.y, pr.radius*2.0, col, float32(0.28*fade))
			}
			pt.Transform(ui.Rotation(float32(spin*180/math.Pi)), float32(at.x), float32(at.y), func() {
				withArcPoints(0, 0, pr.radius, 0.35, math.Pi*1.65, func(pts [][2]float32) {
					pt.StrokePolyline(pts, 10, ui.RGBA(4, 9, 22, float32(0.64*fade)))
					pt.StrokePolyline(pts, 5, col.Alpha(float32(fade)))
				})
				// Three spinning rim notches make high-speed rotation legible.
				for k := 0; k < 3; k++ {
					a := 0.55 + float64(k)*2*math.Pi/3
					p0 := skillPoint(vec{}, a, pr.radius*0.78)
					p1 := skillPoint(vec{}, a, pr.radius*1.02)
					seg(pt, float32(p0.x), float32(p0.y), float32(p1.x), float32(p1.y), 3, rimCol.Alpha(float32(0.88*fade)))
				}
				strokeArc(pt, 0, 0, pr.radius*0.84, 0.35, math.Pi*1.65, 4, rimCol.Alpha(float32(0.42*fade)))
				strokeArc(pt, 0, 0, pr.radius*1.20, -0.4, 1.2, 1.8, rimCol.Alpha(float32(0.52*fade)))
				fillCircle(pt, 0, 0, 3.4, cCream.Alpha(float32(fade)))
			})
		case projSwordWave:
			// 剑澜刀波：弯月刀气弧 + 金色拖尾（不再是弓矢外形）。
			drawDirectionalTrail(pt, at, pr.vel, 44, cGold, g.ui.reduced)
			rWave := max(38.0, pr.radius*2.8)
			center := skillPoint(at, ang+math.Pi, rWave*0.82)
			drawTaperedArcRibbon(pt, center.x, center.y, rWave, ang-0.94, ang+0.94, 10.5, cGold, ui.RGB(255, 245, 206), 1, g.ui.reduced, false)
		case projStar:
			g.drawStarShot(pt, pr, at, ang)
		default:
			glow(pt, at.x, at.y, pr.radius*2.6, cGold, 0.34)
			fillCircle(pt, at.x, at.y, pr.radius*0.90, ui.RGBA(4, 9, 22, 0.7))
			strokeCircle(pt, at.x, at.y, pr.radius*0.84, 1.8, cGold.Alpha(0.85))
			fillCircle(pt, at.x, at.y, pr.radius*0.5, cCream)
		}
	}
}

// drawDirectionalTrail paints a tapered three-layer tail opposite velocity.
// Its length is an explicit visual pixel budget rather than one sub-step lerp,
// so fast arrows and bolts always have a readable wake.
func drawDirectionalTrail(pt *ui.Painter, at, vel vec, length float64, col ui.Color, reduced bool) {
	l := vel.len()
	if l < 1e-6 {
		return
	}
	d := vel.scale(1 / l)
	if reduced {
		length *= 0.5
	}
	// One monotonic comet wake from head (t=0) to tail (t=1): width and alpha both
	// taper cleanly. A dark backing pass drawn first keeps the wake legible over
	// bright mist, lanterns and floor patterns without using spirit cyan.
	n := 8
	if reduced {
		n = 5
	}
	for s := range n {
		t0 := float64(s) / float64(n)
		t1 := float64(s+1) / float64(n)
		p0 := at.sub(d.scale(length * t0))
		p1 := at.sub(d.scale(length * t1))
		tm := (t0 + t1) * 0.5
		w := float32(7.2 * (1 - tm*0.88))
		a := float32(0.48 * (1 - tm*0.86))
		seg(pt, float32(p0.x), float32(p0.y), float32(p1.x), float32(p1.y), max(1.4, w+4.5), skillBacking.Alpha(a*1.15))
	}
	for s := range n {
		t0 := float64(s) / float64(n)
		t1 := float64(s+1) / float64(n)
		p0 := at.sub(d.scale(length * t0))
		p1 := at.sub(d.scale(length * t1))
		tm := (t0 + t1) * 0.5
		w := float32(6.2 * (1 - tm*0.92))
		a := float32(0.64 * (1 - tm*0.85))
		seg(pt, float32(p0.x), float32(p0.y), float32(p1.x), float32(p1.y), max(0.9, w), col.Alpha(a))
	}
}

// drawStaffOrb renders the Staff's homing starfire: violet outer glow, dark seat,
// rotating four-point star flare, warm gold heart and a string of trailing sparks.
func (g *nightGame) drawStaffOrb(pt *ui.Painter, pr *projectile, at vec) {
	vr := max(pr.radius*1.38, 13.0)
	violet := ui.RGB(164, 108, 255)
	gold := ui.RGB(255, 204, 106)
	dir := vec{1, 0}
	if l := pr.vel.len(); l > 1e-6 {
		dir = pr.vel.scale(1 / l)
	}
	if !g.ui.reduced {
		// Trailing violet-gold star beads shrink toward the tail.
		for i := 0; i < 3; i++ {
			f := float64(i)
			p := at.sub(dir.scale(vr*1.1 + f*vr*0.95))
			rad := vr * (0.42 - 0.10*f)
			fillCircle(pt, p.x, p.y, rad, violet.Alpha(float32(0.38-0.09*f)))
			fillCircle(pt, p.x, p.y, rad*0.5, gold.Alpha(float32(0.72-0.16*f)))
		}
		glow(pt, at.x, at.y, vr*2.5, violet, 0.48)
	}
	ang := pr.age * 4.2
	if g.ui.reduced {
		ang = math.Pi / 4
	}
	fillCircle(pt, at.x, at.y, vr*0.72, skillBacking.Alpha(0.85))
	// Four-point star flare outline (8 alternating outer/inner vertices via seg).
	var ring [9][2]float32
	for i := range 8 {
		rad := vr * 1.45
		if i%2 == 1 {
			rad = vr * 0.52
		}
		p := skillPoint(at, ang+float64(i)*math.Pi/4, rad)
		ring[i] = [2]float32{float32(p.x), float32(p.y)}
	}
	ring[8] = ring[0]
	for i := range 8 {
		p0, p1 := ring[i], ring[i+1]
		seg(pt, p0[0], p0[1], p1[0], p1[1], 5.2, violet.Alpha(0.95))
		seg(pt, p0[0], p0[1], p1[0], p1[1], 2.0, ui.RGB(214, 184, 255).Alpha(0.92))
	}
	fillCircle(pt, at.x, at.y, vr*0.56, violet)
	fillCircle(pt, at.x, at.y, vr*0.40, gold)
	fillCircle(pt, at.x, at.y, vr*0.20, ui.RGB(255, 244, 206))
}

func (g *nightGame) drawTrails(pt *ui.Painter) {
	w := g.w
	hero := w.loadout.hero
	spec := heroVisualSpecFor(hero)
	wm := g.heroWhiteBitmap(hero)
	if wm == nil {
		return
	}
	accent := keeperLighting[hero].accent
	s := heroBattleSpriteSize
	for _, tr := range w.trails {
		k := clamp01(tr.life / tr.maxLife)
		// White silhouette x hero accent: bright luminous afterimage instead of a
		// dark multiply-tinted sprite, sharing body size and foot anchor.
		rect := ur(tr.pos.x-s*0.5, tr.pos.y+17-spec.footV*s, s, s)
		glow(pt, tr.pos.x, tr.pos.y, s*0.42, accent, float32(0.12*k))
		pt.ImageRegion(wm, ui.Rect{}, rect, ui.ImageOptions{
			FlipX: tr.dir.x < -0.1,
			Tint:  accent.Alpha(float32(0.62 * k)),
		})
	}
}

// keeperFrameFor computes the shared foot-pivot hero frame (body sprite, hand
// socket, lamp core) used identically by drawKeeper and drawSlashArc.
func (g *nightGame) keeperFrameFor(at, look vec) heroFrame {
	w := g.w
	pl := &w.player
	motionScale := 1.0
	if g.ui.motionReduced {
		motionScale = 0 // ReducedMotion: no body lunge / large lean stretch
	} else if g.ui.reduced {
		motionScale = 0.5
	}
	tiltDeg, bodyScaleY := heroBodyPose(w, motionScale)
	bob := 0.0
	if !g.ui.reduced && !g.ui.motionReduced && (pl.pos.sub(pl.prev).len() > 0.02 || pl.dashTimer > 0) {
		bob = math.Sin(g.ambientTime()*12) * 1.5 // bounded ±1.5px breathing/step bounce
	}
	// Foot pivot sits on the ground shadow center (at.y+17); no horizontal body lunge
	// so feet and shadow never slide apart.
	return computeHeroFrame(heroVisualSpecFor(w.loadout.hero), at, look, bob, tiltDeg, bodyScaleY)
}

func (g *nightGame) drawKeeper(pt *ui.Painter, alpha float64) {
	w := g.w
	pl := &w.player
	at := lerpVec(pl.prev, pl.pos, alpha)
	t := g.ambientTime()
	pulse := g.battlePulse(3.4, 0)

	look := pl.facing
	if pl.attackTimer > 0 {
		look = pl.attackDir
	}
	flip := look.x < -0.1
	light := keeperLighting[w.loadout.hero]
	geom := g.keeperFrameFor(at, look)
	_, toneB := lanternGlowPalette(g.cosmeticTone)
	// Back-layer accent rim glow and lamp flame glow on the measured lantern core
	// (kept subtle so the smooth cel-shaded costume details stay crisp).
	glow(pt, at.x, at.y+6, 54, light.accent, float32(0.11+0.03*pulse))
	glow(pt, geom.lamp.x, geom.lamp.y, 30, toneB, float32(0.16+0.05*pulse))
	glow(pt, geom.lamp.x, geom.lamp.y, 15, light.lamp, float32(0.15+0.04*pulse))
	if pl.energy >= energyMax {
		glow(pt, at.x, at.y, 112, cCyan, float32(0.10+0.08*pulse))
		strokeCircle(pt, at.x, at.y+6, 56+3*pulse, 2, cGold.Alpha(float32(0.36+0.28*pulse)))
		for k := range 4 {
			a := t*2.2 + float64(k)*math.Pi/2
			x := at.x + math.Cos(a)*63
			y := at.y + 6 + math.Sin(a)*63
			glow(pt, x, y, 13, cGold, 0.46)
		}
	}

	// Blink only during the brief hurt flash, and NEVER in reduced-flashing
	// mode (photosensitive players get the steady warm-red tint instead).
	// The longer post-hit and lantern-burst i-frames keep the keeper readable.
	blink := !g.ui.reduced && pl.hurtFlash > 0 && int(pl.hurtFlash*24)%2 == 0
	if !blink {
		opts := ui.ImageOptions{FlipX: flip}
		if pl.dashTimer > 0 {
			opts.Tint = light.dashTint
		} else if pl.hurtFlash > 0 {
			opts.Tint = ui.RGBA(255, 166, 150, 1)
		}
		// Rotation + scale happen around the foot pivot inside drawHeroSpriteBody.
		drawHeroSpriteBody(pt, g.art.heroes[w.loadout.hero], geom, opts)

		// Front-hand weapon layer (above body, below drawSlashArc so slash
		// ribbons sweep over the blade edge while the hilt stays in the palm).
		windup := weaponWindup(w.loadout.weapon) * w.stats().primaryCadenceMul
		reducedPose := g.ui.reduced || g.ui.motionReduced
		pose := heldWeaponPose(w.loadout.weapon, pl.attackStep, pl.attackElapsed, pl.attackTotal, windup, reducedPose)
		hideHeld := w.loadout.weapon == weaponChakram && !chakramHeldVisible(w)
		g.drawHeldWeapon(pt, w.loadout.weapon, pose, geom.hand, look, hideHeld, reducedPose, 1)
	}
}

func (g *nightGame) drawSlashArc(pt *ui.Painter, alpha float64) {
	w := g.w
	pl := &w.player
	weapon := w.loadout.weapon
	if w.currentWeaponClass() != classSword || pl.attackTimer <= 0 || pl.attackTotal <= 0 {
		return
	}
	def := w.currentSlashDef()
	// Windup stays clean (blade lifts into stance); trail only traces strike motion.
	strikeStart := heldWeaponStrikeStartElapsed(weapon, pl.attackStep, pl.attackTotal)
	igniteAt := strikeStart
	if pl.attackElapsed < igniteAt {
		return
	}
	at := lerpVec(pl.prev, pl.pos, alpha)
	look := pl.attackDir
	if look.len() < 1e-6 {
		look = pl.facing
	}
	windup := weaponWindup(weapon) * w.stats().primaryCadenceMul
	reducedPose := g.ui.reduced || g.ui.motionReduced
	curPose := heldWeaponPose(weapon, pl.attackStep, pl.attackElapsed, pl.attackTotal, windup, reducedPose)
	// Tail follows the weapon axis over the last `lag` seconds, clamped to strike
	// start so windup never folds back into the trail. Always starts from blade tip.
	lag := 0.115
	if def.heavy {
		lag = 0.145
	}
	pastElapsed := max(strikeStart, pl.attackElapsed-lag)
	pastPose := heldWeaponPose(weapon, pl.attackStep, pastElapsed, pl.attackTotal, windup, reducedPose)
	lead := weaponScreenAngle(curPose, look)
	tail := weaponScreenAngle(pastPose, look)

	// Exact steel tip distance from palm along weapon axis (shared with drawHeldWeapon).
	tipDist := heldWeaponTipDist(weapon, 1)
	geom := g.keeperFrameFor(at, look)
	pivot := geom.hand
	pivot.x += curPose.offsetX * math.Cos(lead)
	pivot.y += curPose.offsetX * math.Sin(lead)

	opacity := 1.0
	if ramp := (pl.attackElapsed - igniteAt) / 0.022; ramp < 1 {
		opacity = max(0, ramp)
	}
	if fadeStart := def.activeEnd + 0.01; pl.attackElapsed > fadeStart {
		opacity = min(opacity, max(0, 1-(pl.attackElapsed-fadeStart)/max(0.05, def.duration-fadeStart)))
	}
	if opacity <= 0.01 {
		return
	}
	drawBladeCrescent(pt, at, pivot, def, pl.attackStep, tail, lead, tipDist, float32(opacity), g.ui.reduced)
}

// drawShockwaves paints full-circle rings only (hazards, QTE, shield memos).
// Player ground shockwaves use broken perspective ellipses in drawGroundWaves.
func (g *nightGame) drawShockwaves(pt *ui.Painter) {
	for _, sw := range g.w.shockwaves {
		if sw.ground {
			continue
		}
		k := clamp01(sw.life / sw.maxLife)
		col := fxUI(sw.color)
		if sw.maxRadius > 120 {
			glow(pt, sw.pos.x, sw.pos.y, sw.maxRadius*0.8, col, float32(0.08*k))
		}
		strokeCircle(pt, sw.pos.x, sw.pos.y, sw.radius, 3.5, col.Alpha(float32(0.65*k)))
		strokeCircle(pt, sw.pos.x, sw.pos.y, sw.radius*0.92, 8, col.Alpha(float32(0.12*k)))
	}
}

// drawGroundWaves renders player shockwaves as broken perspective ellipses on
// the arena floor beneath actors. The broken outer arc and ground flattening
// distinguish them instantly from closed circular hazard / warning rings.
func (g *nightGame) drawGroundWaves(pt *ui.Painter) {
	for _, sw := range g.w.shockwaves {
		if !sw.ground {
			continue
		}
		k := clamp01(sw.life / sw.maxLife)
		col := fxUI(sw.color)
		r := sw.radius
		ry := r * 0.46
		glow(pt, sw.pos.x, sw.pos.y, r*0.72, col, float32(0.10*k))
		for side := 0; side < 2; side++ {
			a0 := float64(side)*math.Pi + 0.24
			a1 := float64(side+1)*math.Pi - 0.24
			withEllipseArcPoints(sw.pos.x, sw.pos.y, r, ry, a0, a1, 16, func(pts [][2]float32) {
				pt.StrokePolyline(pts, 7, col.Alpha(float32(0.13*k)))
				pt.StrokePolyline(pts, 2.8, col.Alpha(float32(0.72*k)))
			})
		}
		// Thin inner echo ring gives heavy waves a double-pulse feel.
		strokeEllipse(pt, sw.pos.x, sw.pos.y, r*0.82, ry*0.82, 1.2, cCream.Alpha(float32(0.20*k)))
	}
}

// drawArcGhosts leaves a fading crescent after each swing, making the
// three-hit chain read as a continuous ribbon of light.
func (g *nightGame) drawArcGhosts(pt *ui.Painter) {
	w := g.w
	if w.currentWeaponClass() != classSword {
		return
	}
	for i := range w.arcGhosts {
		gh := &w.arcGhosts[i]
		k := clamp01(1 - gh.age/gh.life)
		if k <= 0 {
			continue
		}
		def := w.scaledSlashDef(gh.step)
		base := math.Atan2(gh.dir.y, gh.dir.x)
		sign := 1.0
		if gh.step == 1 {
			sign = -1
		}
		start := base - def.halfArc*sign
		end := base + def.halfArc*sign
		r := def.reach * (0.98 + 0.055*(1-k))
		mainCol, hotCol := cGold, cCream
		wMul := 1.0
		if def.heavy {
			mainCol = ui.RGB(248, 149, 94)
			wMul = 1.25
		} else if gh.step == 2 {
			wMul = 1.45
			mainCol = ui.RGB(250, 206, 116)
		}
		strokeArc(pt, gh.pos.x, gh.pos.y, r, start, end, float32(12+5*(1-k))*float32(wMul), mainCol.Alpha(float32(0.17*k*k)))
		strokeArc(pt, gh.pos.x, gh.pos.y, r*0.93, start, end, 5*float32(wMul), mainCol.Alpha(float32(0.23*k*k)))
		strokeArc(pt, gh.pos.x, gh.pos.y, r*0.995, start, end, 2.4, hotCol.Alpha(float32(0.42*k*k)))
	}
}

// drawImpacts paints impact bursts by variant so crits, heavy blows, blade
// finishers, shield guards and bell membranes never share one generic cross.
func (g *nightGame) drawImpacts(pt *ui.Painter) {
	for i := range g.w.impacts {
		im := &g.w.impacts[i]
		k := clamp01(im.age / im.life)
		fade := float32(1 - k)
		if fade <= 0 {
			continue
		}
		col := fxUI(im.color)
		switch im.variant {
		case impactCrit:
			g.drawCritImpact(pt, im, k, fade)
			continue
		case impactCleave:
			g.drawCleaveImpact(pt, im, k, fade, col)
			continue
		case impactGuard:
			g.drawGuardImpact(pt, im, k, fade)
			continue
		case impactShatter:
			g.drawShatterImpact(pt, im, k, fade)
			continue
		case impactBell:
			g.drawBellImpact(pt, im, k, fade)
			continue
		}
		grow := 0.6 + 0.6*math.Sqrt(k)
		length := im.size * grow

		halo := float32(0.34)
		if im.heavy {
			halo = 0.5
		}
		glow(pt, im.pos.x, im.pos.y, im.size*(1.1+0.9*k), col, halo*fade*fade)
		strokeCircle(pt, im.pos.x, im.pos.y, im.size*(0.25+1.25*k), float32(3.0-1.7*k), col.Alpha(0.5*fade))
		if im.heavy {
			strokeCircle(pt, im.pos.x, im.pos.y, im.size*(0.12+1.75*k), float32(2.0-1.0*k), cCream.Alpha(0.42*fade))
		}

		deg := fxAngleDeg(im.dir) + float32((k-0.35)*11)
		cx, cy := float32(im.pos.x), float32(im.pos.y)
		// Non-gold weapon palettes (jade bow, violet staff, moon-silver starling)
		// keep a saturated colored core so cream/white never washes the tint out.
		coreCol, hotCol := cCream, cWhite
		coreW, hotW := 0.10, 0.055
		if im.color != fxGold {
			coreCol, hotCol = col.Alpha(0.95*fade), ui.RGB(236, 255, 248).Alpha(0.72*fade)
			if im.color == fxViolet {
				hotCol = ui.RGB(228, 204, 255).Alpha(0.78 * fade)
			}
			if im.color == fxMoonSilver {
				hotCol = ui.RGB(232, 240, 255).Alpha(0.80 * fade)
			}
			coreW, hotW = 0.22, 0.11
		}
		pt.Transform(ui.Rotation(deg), cx, cy, func() {
			long := float32(length)
			edge := float32(0.42 + 0.42*k)
			seg(pt, cx-long*1.36*edge, cy, cx+long*1.36*edge, cy, float32(im.size*0.28), col.Alpha(0.56*fade))
			seg(pt, cx-long*edge, cy, cx+long*edge, cy, float32(im.size*coreW)+1.2, coreCol.Alpha(0.92*fade))
			seg(pt, cx-long*0.58*edge, cy, cx+long*0.58*edge, cy, float32(im.size*hotW)+0.8, hotCol.Alpha(0.88*fade))

			plen := float32(length * 0.36)
			if im.heavy {
				plen = float32(length * 0.56)
			}
			seg(pt, cx, cy-plen*edge, cx, cy+plen*edge, float32(im.size*0.12)+1, col.Alpha(0.78*fade))
			seg(pt, cx, cy-plen*0.56*edge, cx, cy+plen*0.56*edge, float32(im.size*0.05)+0.7, coreCol.Alpha(0.8*fade))

			rays := 4
			if im.heavy {
				rays = 8
			}
			for r := range rays {
				a := float64(r)*2*math.Pi/float64(rays) + math.Pi/float64(rays)
				ca, sa := float32(math.Cos(a)), float32(math.Sin(a))
				r0 := float32(length * 0.30)
				r1 := float32(length * (0.92 + 0.22*math.Sin(float64(r)*1.7+0.4)))
				seg(pt, cx+ca*r0, cy+sa*r0, cx+ca*r1, cy+sa*r1, float32(2.8-1.1*k), col.Alpha(0.72*fade))
			}
		})
		fillCircle(pt, im.pos.x, im.pos.y, im.size*(0.14+0.18*float64(fade)), cWhite.Alpha(0.84*fade))
	}
}

// drawTaperedRay strokes three nested line segments to fake a sharp pointed ray
// without allocating a ui.Path per burst.
func drawTaperedRay(pt *ui.Painter, cx, cy, angleDeg, r0, r1, wMax float64, col ui.Color) {
	rad := angleDeg * math.Pi / 180
	cs, sn := math.Cos(rad), math.Sin(rad)
	segLen := r1 - r0
	for s := 0; s < 3; s++ {
		a := r0 + segLen*(float64(s)/3*0.72)
		b := a + segLen*0.5
		w := float32(wMax * (1 - float64(s)*0.30))
		seg(pt, float32(cx+cs*a), float32(cy+sn*a), float32(cx+cs*b), float32(cy+sn*b), w, col)
	}
}

func (g *nightGame) drawCritImpact(pt *ui.Painter, im *impactFX, k float64, fade float32) {
	// Razor-sharp four-point star aligned with the blow + gold diamond core.
	// Palette matches popupCrit (255,228,158) so text and burst read as one event.
	critCol := ui.RGB(255, 228, 158)
	base := fxAngleDeg(im.dir)
	grow := 0.55 + 0.85*math.Sqrt(k)
	length := im.size * 1.55 * grow
	if !g.ui.reduced {
		glow(pt, im.pos.x, im.pos.y, im.size*1.9, critCol, float32(0.42)*fade*fade)
	}
	strokeCircle(pt, im.pos.x, im.pos.y, im.size*(0.4+1.2*k), float32(2.2*(1-k)+0.6), critCol.Alpha(0.5*float32(1-k)))
	deg := float64(base) - 18 + (k * 16) // slight angular snap over its life
	for i := 0; i < 4; i++ {
		a := deg + float64(i)*90
		drawTaperedRay(pt, im.pos.x, im.pos.y, a, length*0.08, length*(1.0-0.12*float64(i%2)), 9, critCol.Alpha(0.85*fade))
		drawTaperedRay(pt, im.pos.x, im.pos.y, a, length*0.05, length*0.78, 3.2, cWhite.Alpha(0.95*fade))
	}
	// Four short diagonal gold ticks for crit uniqueness even in reduced mode.
	for i := 0; i < 4; i++ {
		a := deg + 45 + float64(i)*90
		p0 := skillPoint(im.pos, a*math.Pi/180, length*0.62)
		p1 := skillPoint(im.pos, a*math.Pi/180, length*0.88)
		skillSegment(pt, p0, p1, 3, ui.RGB(255, 208, 110).Alpha(0.85*fade))
	}
	// Inner diamond flare (2-point seg edges, no stroke masks).
	r := float32(im.size * 0.34 * (1 - 0.4*k))
	x, y := float32(im.pos.x), float32(im.pos.y)
	var diamond [4][2]float32
	diamond[0] = [2]float32{x, y - r}
	diamond[1] = [2]float32{x + r, y}
	diamond[2] = [2]float32{x, y + r}
	diamond[3] = [2]float32{x - r, y}
	for i := range 4 {
		p0, p1 := diamond[i], diamond[(i+1)%4]
		seg(pt, p0[0], p0[1], p1[0], p1[1], 2, cCream.Alpha(0.9*fade))
	}
	fillCircle(pt, im.pos.x, im.pos.y, im.size*0.18, cWhite.Alpha(0.95*fade))
}

func (g *nightGame) drawCleaveImpact(pt *ui.Painter, im *impactFX, k float64, fade float32, col ui.Color) {
	// Crossed tapered slash cuts ("X" of two crescent cut lines) oriented along dir,
	// built from 2-point seg capsules so width tapers to razor tips at both ends.
	base := math.Atan2(im.dir.y, im.dir.x)
	grow := 0.75 + 0.45*math.Sqrt(k)
	halfLen := im.size * 1.15 * grow
	maxW := im.size * (0.28 - 0.10*k)
	if !g.ui.reduced {
		glow(pt, im.pos.x, im.pos.y, im.size*(1.15+0.5*k), col, float32(0.32)*fade*fade)
	}
	for side := range 2 {
		s := 1.0 - 2.0*float64(side)
		a := base + s*0.64 // crossed cuts ±37° off the strike direction
		ux, uy := math.Cos(a), math.Sin(a)
		const n = 8
		for i := range n {
			t0 := float64(i) / n
			t1 := float64(i+1) / n
			tm := (t0 + t1) * 0.5
			// Skew peak toward the outer end so each cut sweeps like a blade.
			prof := math.Sin(math.Pi * math.Pow(tm, 0.8))
			w := float32(maxW*prof) + 0.8
			d0 := -halfLen + 2*halfLen*t0
			d1 := -halfLen + 2*halfLen*t1
			seg(pt,
				float32(im.pos.x+ux*d0), float32(im.pos.y+uy*d0),
				float32(im.pos.x+ux*d1), float32(im.pos.y+uy*d1),
				w, col.Alpha(0.92*fade))
			if w > 2.5 {
				seg(pt,
					float32(im.pos.x+ux*d0), float32(im.pos.y+uy*d0),
					float32(im.pos.x+ux*d1), float32(im.pos.y+uy*d1),
					w*0.36, ui.RGB(255, 246, 214).Alpha(0.88*fade))
			}
		}
	}
	fillCircle(pt, im.pos.x, im.pos.y, im.size*(0.13+0.07*(1-k)), cCream.Alpha(0.88*fade))
}

func (g *nightGame) drawGuardImpact(pt *ui.Painter, im *impactFX, k float64, fade float32) {
	// Bronze shield facet facing the attacker (-im.dir): curved deflection rim plus
	// a hexagonal bronze shield outline and two metallic ricochet glints.
	bronze := ui.RGB(232, 178, 96)
	hiBronze := ui.RGB(255, 226, 158)
	ang := math.Atan2(-im.dir.y, -im.dir.x) // points back toward attacker
	r := im.size * (0.72 + 0.20*k)
	if !g.ui.reduced {
		glow(pt, im.pos.x, im.pos.y, im.size*1.3, bronze, float32(0.22)*fade)
	}
	// Curved bronze wall arc on the attacker's side of the contact point.
	cx := im.pos.x + math.Cos(ang)*im.size*0.25
	cy := im.pos.y + math.Sin(ang)*im.size*0.25
	strokeArc(pt, cx, cy, r, ang-1.05, ang+1.05, 6.5, bronze.Alpha(0.42*fade))
	strokeArc(pt, cx, cy, r, ang-1.05, ang+1.05, 3.4, bronze.Alpha(0.96*fade))
	// Hexagonal shield plate outline rotated to present a flat face to the attacker.
	plateR := im.size * (0.85 + 0.18*k)
	var hex [6][2]float32
	for i := range 6 {
		a := ang + math.Pi/6 + float64(i)*math.Pi/3
		hex[i] = [2]float32{float32(im.pos.x + plateR*math.Cos(a)), float32(im.pos.y + plateR*math.Sin(a))}
	}
	for i := range 6 {
		p0, p1 := hex[i], hex[(i+1)%6]
		seg(pt, p0[0], p0[1], p1[0], p1[1], 2.6, bronze.Alpha(0.86*fade))
	}
	// Metallic ricochet ticks tangent to the shield face.
	perp := ang + math.Pi/2
	for _, s := range [2]float64{-1, 1} {
		p0 := im.pos.add(vec{math.Cos(perp), math.Sin(perp)}.scale(s * im.size * 0.30))
		dirA := perp + s*0.45
		p1 := p0.add(vec{math.Cos(dirA), math.Sin(dirA)}.scale(im.size * 0.55))
		skillSegment(pt, p0, p1, 2.8, hiBronze.Alpha(0.92*fade))
	}
}

func (g *nightGame) drawShatterImpact(pt *ui.Painter, im *impactFX, k float64, fade float32) {
	// Shattered guard ring: expanding broken gold arcs and six outward wedge lines.
	gold := ui.RGB(250, 204, 112)
	r := im.size * (0.35 + 1.35*k)
	for s := 0; s < 6; s++ {
		a0 := float64(s)*math.Pi/3 + 0.12 + k*0.2
		strokeArc(pt, im.pos.x, im.pos.y, r, a0, a0+0.58, 4.2, gold.Alpha(0.90*fade))
		a := float64(s)*math.Pi/3 + 0.5
		p0 := skillPoint(im.pos, a, r*0.85)
		p1 := skillPoint(im.pos, a, r*1.42)
		skillSegment(pt, p0, p1, 3.2, cCream.Alpha(0.88*fade))
	}
	fillCircle(pt, im.pos.x, im.pos.y, im.size*0.18, gold.Alpha(0.9*fade))
}

func (g *nightGame) drawBellImpact(pt *ui.Painter, im *impactFX, k float64, fade float32) {
	// Bell-membrane reduction: warm bronze chime ripple (two concentric rings and
	// three tiny bell-sound ticks), deliberately quieter than real damage bursts.
	bronze := ui.RGB(238, 180, 94)
	r1 := im.size * (0.5 + 0.85*k)
	strokeCircle(pt, im.pos.x, im.pos.y, r1, 3.0, bronze.Alpha(0.85*fade))
	strokeCircle(pt, im.pos.x, im.pos.y, r1*0.66, 2.0, bronze.Alpha(0.62*fade))
	for i := 0; i < 3; i++ {
		a := -math.Pi/2 + (float64(i)-1)*0.55
		p0 := skillPoint(im.pos, a, r1+3)
		p1 := skillPoint(im.pos, a, r1+10)
		skillSegment(pt, p0, p1, 2.4, bronze.Alpha(0.85*fade))
	}
}

func fxAngleDeg(v vec) float32 {
	if v.len() < 1e-9 {
		return 0
	}
	return float32(math.Atan2(v.y, v.x) * 180 / math.Pi)
}

func (g *nightGame) drawParticles(pt *ui.Painter) {
	for _, pa := range g.w.particles {
		k := clamp01(pa.life / pa.maxLife)
		col := fxUI(pa.color)
		switch pa.shape {
		case partSpark:
			sp := pa.vel.len()
			if sp < 1 {
				continue
			}
			tail := pa.pos.sub(pa.vel.scale(pa.length * (0.45 + 0.55*k) / sp))
			seg(pt, float32(tail.x), float32(tail.y), float32(pa.pos.x), float32(pa.pos.y),
				float32(pa.size*k+0.6), col.Alpha(float32(0.92*k)))
			fillCircle(pt, pa.pos.x, pa.pos.y, pa.size*0.62*k+0.3, cWhite.Alpha(float32(0.86*k)))
		case partEmber:
			// Two flat circles instead of a per-ember radial gradient cut fill cost.
			fillCircle(pt, pa.pos.x, pa.pos.y, pa.size*2.0, col.Alpha(float32(0.14*k)))
			fillCircle(pt, pa.pos.x, pa.pos.y, pa.size*(0.4+0.6*k), col.Alpha(float32(0.82*min(1, k*1.5))))
		case partShard:
			// Tumbling triangular shard drawn with three 2-point GPU segments.
			var tri [3][2]float32
			r := pa.size * (0.5 + 0.5*k)
			for v := range 3 {
				a := pa.rot + float64(v)*2*math.Pi/3
				tri[v] = [2]float32{float32(pa.pos.x + r*math.Cos(a)), float32(pa.pos.y + r*math.Sin(a))}
			}
			for v := range 3 {
				p0, p1 := tri[v], tri[(v+1)%3]
				seg(pt, p0[0], p0[1], p1[0], p1[1], 3.0*float32(0.4+0.6*k), col.Alpha(float32(0.88*k)))
				seg(pt, p0[0], p0[1], p1[0], p1[1], 1.1*float32(0.4+0.6*k), cCream.Alpha(float32(0.55*k)))
			}
		default:
			fillCircle(pt, pa.pos.x, pa.pos.y, pa.size*(0.6+0.4*k), col.Alpha(float32(0.90*k)))
		}
	}
}

// drawEnemyProjectileCores redraws just the crisp silhouettes of hostile
// bullets above particle layers (without stacking a second glow halo).
func (g *nightGame) drawEnemyProjectileCores(pt *ui.Painter, alpha float64) {
	for i := range g.w.projectiles {
		pr := &g.w.projectiles[i]
		if pr.friendly {
			continue
		}
		at := lerpVec(pr.prev, pr.pos, alpha)
		fillCircle(pt, at.x, at.y, pr.radius*1.44, ui.RGBA(12, 7, 28, 0.88))
		strokeCircle(pt, at.x, at.y, pr.radius*1.28, 2.2, ui.RGBA(255, 186, 226, 0.92))
		fillCircle(pt, at.x, at.y, pr.radius*0.72, ui.RGB(225, 194, 255))
		fillCircle(pt, at.x, at.y, pr.radius*0.34, cCream)
	}
}

// popupMinY keeps floating numbers clear of the top HUD panels, and below
// the Boss gauge (bottom ~142 with phase-two bead) while a Boss is alive.
func popupMinY(w *world) float64 {
	for i := range w.enemies {
		if enemySpecFor(w.enemies[i].kind).isBoss && w.enemies[i].hp > 0 {
			return 158
		}
	}
	return 118
}

func (g *nightGame) drawPopups(pt *ui.Painter) {
	type placedPopup struct {
		pu popup
		x  float64
		y  float64
	}
	// Stack-backed list keeps per-frame allocations at zero.
	var placedBuf [maxPopups]placedPopup
	placed := placedBuf[:0]
	minY := popupMinY(g.w)
	for _, pu := range g.w.popups {
		px, py := pu.pos.x, pu.pos.y
		// Presentation-only anti-clump and safe-area clamping; world popups
		// and their lifetimes are untouched.
		for _, prev := range placed {
			dx, dy := px-prev.x, py-prev.y
			if math.Abs(dx) < 36 && math.Abs(dy) < 24 {
				if dx >= 0 {
					px = prev.x + 36
				} else {
					px = prev.x - 36
				}
			}
		}
		px = max(64, min(canvasW-64, px))
		py = max(minY, min(604, py))
		placed = append(placed, placedPopup{pu: pu, x: px, y: py})
	}

	for _, item := range placed {
		pu := item.pu
		k := clamp01(pu.life / pu.maxLife)
		age := pu.maxLife - pu.life
		a := float32(min(1, k*2.4))
		size := float32(21)
		burst := 0.10
		popAmount := 0.26
		switch pu.style {
		case popupCrit:
			size, burst, popAmount = 29, 0.16, 0.50
		case popupKill:
			size, burst, popAmount = 28, 0.20, 0.62
		default:
			if pu.color == popGold || pu.color == popViolet {
				size = 24
			}
		}
		pop := 1.0
		if age < burst && !g.ui.reduced {
			q := 1 - age/burst
			pop = 1 + popAmount*q*q
		}
		// Quantise to half-pixel sizes so glyph/stroke caches hit across frames.
		size = float32(math.Round(float64(size)*float64(pop)*2)) / 2
		col := popUI(pu.color)
		if pu.style == popupCrit {
			col = ui.RGB(255, 228, 158)
		} else if pu.style == popupKill {
			col = ui.RGB(255, 244, 218)
		}
		accentPos := pu
		accentPos.pos.x, accentPos.pos.y = item.x, item.y
		if pu.style != popupPlain {
			g.drawPopupAccent(pt, accentPos, age, a)
		}
		span := ui.Span{
			Text: pu.text, Size: size, Weight: 800, Color: col.Alpha(a), Font: fontSans,
			Stroke: ui.NewTextStroke(2.4, ui.RGBA(5, 9, 22, 0.88*a)),
		}
		label(pt, float32(item.x), float32(item.y), span)
	}
}

// drawPopupAccent gives critical and kill numbers a short, distinct burst:
// rays for a crit, an expanding broken double ring and rays for a kill.
func (g *nightGame) drawPopupAccent(pt *ui.Painter, pu popup, age float64, alpha float32) {
	x, y := float32(pu.pos.x), float32(pu.pos.y)
	if alpha <= 0 {
		return
	}
	if pu.style == popupCrit {
		// Four short diagonal ticks sit outside the numeral body.
		exp := clamp01(age / 0.20)
		fade := float32((1 - exp) * (1 - exp))
		inner := float32(20 + 14*exp)
		outer := inner + float32(13+5*(1-exp))
		for i := range 4 {
			angle := math.Pi/4 + float64(i)*math.Pi/2
			ca, sa := float32(math.Cos(angle)), float32(math.Sin(angle))
			seg(pt, x+ca*inner, y+sa*inner, x+ca*outer, y+sa*outer, 3.0, ui.RGBA(255, 222, 144, 0.80*fade))
		}
		var box [5][2]float32
		box[0] = [2]float32{x - 18, y - 17}
		box[1] = [2]float32{x + 18, y - 17}
		box[2] = [2]float32{x + 18, y + 17}
		box[3] = [2]float32{x - 18, y + 17}
		box[4] = box[0]
		pt.StrokePolyline(box[:], 1.4, ui.RGBA(255, 206, 124, 0.36*fade))
		return
	}
	exp := clamp01(age / 0.34)
	fade := float32((1 - exp) * (1 - exp))
	radius := float32(17 + 40*math.Sqrt(exp))
	strokeArc(pt, float64(x), float64(y), float64(radius), 0.22, 1.46, 3.2, ui.RGBA(255, 228, 184, 0.82*fade))
	strokeArc(pt, float64(x), float64(y), float64(radius), math.Pi+0.22, math.Pi+1.46, 3.2, ui.RGBA(255, 228, 184, 0.82*fade))
	strokeArc(pt, float64(x), float64(y), float64(radius+6), 1.62, 2.42, 1.4, ui.RGBA(255, 196, 130, 0.52*fade))
	strokeArc(pt, float64(x), float64(y), float64(radius+6), math.Pi+1.62, math.Pi+2.42, 1.4, ui.RGBA(255, 196, 130, 0.52*fade))
	for i := range 8 {
		angle := float64(i)*math.Pi/4 + 0.14
		ca, sa := float32(math.Cos(angle)), float32(math.Sin(angle))
		r0 := radius + 7
		r1 := radius + 16 + float32(4*(i%2))
		seg(pt, x+ca*r0, y+sa*r0, x+ca*r1, y+sa*r1, 2.4, ui.RGBA(255, 226, 174, 0.64*fade))
	}
}

func drawPixelCorners(pt *ui.Painter, x, y, w, h float64, col ui.Color, size float64) {
	seg(pt, float32(x), float32(y), float32(x+size), float32(y), 3, col)
	seg(pt, float32(x), float32(y), float32(x), float32(y+size), 3, col)
	seg(pt, float32(x+w), float32(y), float32(x+w-size), float32(y), 3, col)
	seg(pt, float32(x+w), float32(y), float32(x+w), float32(y+size), 3, col)
	seg(pt, float32(x), float32(y+h), float32(x+size), float32(y+h), 3, col)
	seg(pt, float32(x), float32(y+h), float32(x), float32(y+h-size), 3, col)
	seg(pt, float32(x+w), float32(y+h), float32(x+w-size), float32(y+h), 3, col)
	seg(pt, float32(x+w), float32(y+h), float32(x+w), float32(y+h-size), 3, col)
}

func boonLine(levels [upgradeCount]int) string {
	if levels == ([upgradeCount]int{}) {
		return "尚未择印"
	}
	return upgradeSummary(levels)
}
