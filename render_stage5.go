package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// The decorative tide stays on the floor. Moving the countdown to the HUD
// keeps the instructions readable when a boss occupies the upper arena.
func (g *nightGame) drawRiftTide(pt *ui.Painter) {
	if !g.w.stageHasRiftTide() || g.ui.reduced {
		return
	}
	t := g.ambientTime()
	for i := range 12 {
		a := float64(i) * math.Pi / 6
		x, y := arenaCX+473*math.Cos(a), arenaCY+195*math.Sin(a)
		glow(pt, x, y, 27, uiSpirit, float32(.10+.12*g.battlePulse(1.4, a*3)))
		// These brief reflections stay just inside the engraved rim.
		for j := range 3 {
			u := t*.54 + a*5 + float64(j)*2
			dx := math.Sin(u) * 11
			dy := 7 + float64(j)*4
			width := 4 + 9*(.5+.5*math.Cos(u))
			seg(pt, float32(x+dx-width), float32(y+dy), float32(x+dx+width), float32(y+dy), 1, uiSpirit.Alpha(.18))
		}
	}
}

func (g *nightGame) drawRiftMeter(pt *ui.Painter) {
	// Below the life panel, clear of the boss gauge and the play area.
	r := boxRect{x: 24, y: 111, w: 266, h: 29}
	remaining := max(0, g.w.riftCooldown)
	progress := clamp01(1 - remaining/riftPulseInterval)
	color := uiSpirit
	if remaining <= 1 {
		color = uiLampHot
	}
	drawPanel(pt, r, 5, panelHollow, color, 0)
	size := float32(13)
	if g.prefs.LargeText {
		size = 15
	}
	drawDiamond(pt, 40, 125, 6, color)
	textLeftMid(pt, 52, 125, ui.Span{Text: "潮汐裂隙", Size: size, Weight: 700, Color: color, Font: fontSans}, false)
	pt.Fill(ur(126, 123, 90, 5), uiSilver.Alpha(.27), 2)
	pt.Fill(ur(126, 123, 90*progress, 5), color, 2)
	textRightMid(pt, 276, 125, ui.Span{Text: fmt.Sprintf("%.1fs", math.Ceil(remaining*10)/10), Size: size, Weight: 700, Color: uiPaper, Font: fontSans})
}

// Keep the danger boundary warm like all other hazards. The contracting
// inner circle and four notches are visible even with no color perception.
func (g *nightGame) drawTideWarning(pt *ui.Painter, h *hazard, progress float64) {
	x, y, r := h.pos.x, h.pos.y, h.radius
	hot := ui.RGB(255, 126, 100)
	strokeCircle(pt, x, y, r, 6, uiInkDeep.Alpha(.78))
	strokeCircle(pt, x, y, r, 3, hot.Alpha(.94))
	if g.prefs.HighContrast {
		strokeCircle(pt, x, y, r+6, 2.4, uiPaper)
	}
	if g.prefs.Colorblind {
		d := float32(r * .26)
		seg(pt, float32(x)-d, float32(y), float32(x)+d, float32(y), 2.6, uiPaper)
		seg(pt, float32(x), float32(y)-d, float32(x), float32(y)+d, 2.6, uiPaper)
	}
	for i := range 4 {
		a := float64(i) * math.Pi / 2
		s, c := math.Sincos(a)
		drawDiamond(pt, x+c*r, y+s*r, 5, uiLampHot)
	}
	if !g.ui.reduced {
		glow(pt, x, y, r, hot, float32(.08+.13*progress))
	}
	// Never rely on decorative animation for the time-to-hit signal.
	strokeCircle(pt, x, y, r*(.91-.80*progress), 1.8, uiLampHot.Alpha(.89))
	if progress > .002 {
		strokeArc(pt, x, y, r-5, -math.Pi/2, 2*math.Pi*progress-math.Pi/2, 2.4, uiPaper.Alpha(.87))
	}
}

// tideWardenCrownVisible reports when the tactical tide crown arc appears:
// phase-two (裂潮) or active tide-burst windup only, so phase-one combat never
// stacks a 7-star halo over the boss's own back ring ornament.
func tideWardenCrownVisible(e *enemy) bool {
	if e == nil || e.kind != kindTideWarden {
		return false
	}
	return e.phase >= 2 || e.action == actTideWindup
}

// A broken silver astrolabe marks the tide warden's phase-two / burst windup
// tactical window (cold silver-blue, distinct from QTE spirit cyan and danger red).
func (g *nightGame) drawTideCrown(pt *ui.Painter, at vec, phase int) {
	x, y := at.x, at.y-2
	col := ui.RGB(166, 204, 248)
	if phase >= 2 {
		col = ui.RGB(132, 190, 250)
	}
	for i := range 7 {
		a := math.Pi * (1.0 + float64(i)/6)
		s, c := math.Sincos(a)
		span := .145
		strokeArc(pt, x, y, 96, a-span, a+span, 4, col.Alpha(.33))
		strokeArc(pt, x, y, 101, a-span, a+span, 1.5, uiPaper.Alpha(.63))
		tip := 110.0
		if i%2 == 1 {
			tip = 114
		}
		seg(pt, float32(x+90*c), float32(y+90*s), float32(x+tip*c), float32(y+tip*s), 1.5, col.Alpha(.91))
		drawStar(pt, x+tip*c, y+tip*s, 7, col)
		if !g.ui.reduced {
			glow(pt, x+tip*c, y+tip*s, 16, col, .36)
		}
	}
}
