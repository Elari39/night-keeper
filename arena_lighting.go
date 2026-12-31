package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

type arenaLamp struct {
	x, y, span float64 // source coordinates on the 1280x720 logical canvas
	reach      float64 // reflection length toward the foreground, in pixels
	warm       bool
}

type arenaLighting struct {
	haze, lamp, cool ui.Color
	lamps            []arenaLamp
}

// Light sources correspond to visible structures in each painted backdrop.
// Keeping them out of the open floor leaves room for characters and warnings.
var arenaLights = [...]arenaLighting{
	{
		haze: ui.RGB(116, 164, 173), lamp: ui.RGB(255, 192, 111), cool: ui.RGB(108, 164, 171),
		lamps: []arenaLamp{
			{169, 73, 59, 0, true}, {459, 237, 64, 162, true},
			{926, 290, 69, 142, true}, {75, 592, 71, 51, true},
		},
	},
	{
		haze: ui.RGB(143, 164, 208), lamp: ui.RGB(255, 180, 111), cool: ui.RGB(145, 162, 194),
		lamps: []arenaLamp{
			{157, 98, 62, 0, true}, {338, 316, 56, 164, true},
			{944, 316, 62, 172, true}, {1111, 142, 72, 0, true},
		},
	},
	{
		haze: ui.RGB(160, 152, 203), lamp: ui.RGB(255, 205, 142), cool: ui.RGB(133, 194, 187),
		lamps: []arenaLamp{
			{65, 265, 78, 58, true}, {226, 339, 55, 97, false},
			{1030, 342, 56, 101, false}, {1215, 272, 78, 58, true},
		},
	},
	{
		haze: ui.RGB(116, 154, 185), lamp: ui.RGB(240, 176, 105), cool: ui.RGB(131, 156, 176),
		lamps: []arenaLamp{
			{146, 150, 54, 71, true}, {434, 113, 55, 64, true},
			{1076, 173, 60, 83, true}, {80, 532, 76, 64, true},
		},
	},
	{
		haze: ui.RGB(150, 141, 206), lamp: ui.RGB(255, 194, 156), cool: ui.RGB(152, 162, 236),
		lamps: []arenaLamp{
			{876, 148, 88, 136, true}, {86, 532, 75, 82, true},
			{1196, 550, 72, 68, true},
		},
	},
}

func arenaLightingFor(stage int) *arenaLighting {
	if stage < 0 || stage >= len(arenaLights) {
		return &arenaLights[0]
	}
	return &arenaLights[stage]
}

// The light passes sit behind actors. They never add icons, outlines or
// pulsing spots to the walkable floor that might resemble a pickup or hazard.
func (g *nightGame) drawArenaDepth(pt *ui.Painter) {
	lights := arenaLightingFor(g.w.stage)
	t := g.ambientTime()
	for i := range 3 {
		f := float64(i)
		x := 78 + 24*math.Sin(t*0.22+1.6*f)
		y := 268 + 64*f + 6*math.Cos(t*0.19+f)
		pt.Fill(ur(x, y, 1120, 58), lights.haze.Alpha(0.029), 29)
	}
	for i, source := range lights.lamps {
		col := lights.cool
		if source.warm {
			col = lights.lamp
		}
		breath := 0.5 + 0.5*math.Sin(t*1.8+float64(i)*1.4)
		glow(pt, source.x, source.y, source.span, col, float32(0.13+0.05*breath))
		if source.reach > 0 {
			// Broad near the source, feathered before reaching the fighting area.
			glow(pt, source.x, source.y+source.reach*0.49, source.span*0.93, col, float32(0.06+0.02*breath))
		}
	}
}
