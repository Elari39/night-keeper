package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// render_stage5.go paints the stage 5 floor cue. The actual dangerous circles
// are drawn by drawHazards, while these low-contrast fissure bands explain why
// the next pulse is rotating around the arena and remain visible in low effects.

func (g *nightGame) drawRiftTide(pt *ui.Painter) {
	if !g.w.stageHasRiftTide() {
		return
	}
	angle := g.w.riftAngle
	width := 760.0
	for i := range 2 {
		off := float64(i*2-1) * 24
		v := vec{math.Cos(angle), math.Sin(angle)}
		perp := vec{-v.y, v.x}
		start := vec{arenaCX, arenaCY}.add(perp.scale(off)).sub(v.scale(width / 2))
		end := start.add(v.scale(width))
		seg(pt, float32(start.x), float32(start.y), float32(end.x), float32(end.y), 11, ui.RGBA(86, 204, 222, 0.055))
		seg(pt, float32(start.x), float32(start.y), float32(end.x), float32(end.y), 1.5, ui.RGBA(132, 238, 238, 0.20))
	}
	progress := clamp01(1 - g.w.riftCooldown/riftPulseInterval)
	strokeCircle(pt, arenaCX, arenaCY, 150+10*progress, 1.4, ui.RGBA(105, 224, 232, float32(0.12+0.08*progress)))
	labelMid(pt, arenaCX, arenaCY-188, ui.Span{
		Text: "潮汐裂隙 · 预警圈会沿潮线出现", Size: 12, Weight: 600,
		Color: ui.RGBA(156, 238, 236, 0.52), Font: fontSans,
	})
}
