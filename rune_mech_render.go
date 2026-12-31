package main

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// rune_mech_render.go draws persistent rune mechanic zones (温灯 fields and 残灯
// afterimages) plus small stack/ready badges above the keeper. All indicators
// are timer-driven arcs rather than flashing overlays, so reduced-flash and
// reduced-motion modes stay calm by construction.

func (g *nightGame) drawMechZones(pt *ui.Painter) {
	w := g.w
	m := &w.mech

	// 温灯 burning lantern fields.
	for i := 0; i < m.emberN; i++ {
		f := m.emberFields[i]
		fillCircle(pt, f.pos.x, f.pos.y, f.radius, ui.RGBA(255, 164, 68, 0.09))
		strokeCircle(pt, f.pos.x, f.pos.y, f.radius, 2.2, ui.RGBA(255, 196, 96, 0.42))
		strokeCircle(pt, f.pos.x, f.pos.y, f.radius*0.82, 1.2, ui.RGBA(255, 196, 96, 0.20))
		frac := clamp01(f.life / emberFieldDuration)
		if frac > 0.01 {
			strokeArc(pt, f.pos.x, f.pos.y, f.radius, -math.Pi/2, -math.Pi/2+2*math.Pi*frac, 3, uiLamp.Alpha(0.70))
		}
	}

	// 残灯 afterimages with blast radius outline and fuse countdown arc.
	for i := 0; i < m.afterimageN; i++ {
		a := m.afterimages[i]
		strokeCircle(pt, a.pos.x, a.pos.y, afterimageRadius, 1.4, ui.RGBA(255, 204, 112, 0.22))
		fillCircle(pt, a.pos.x, a.pos.y, 24, ui.RGBA(28, 22, 16, 0.78))
		strokeCircle(pt, a.pos.x, a.pos.y, 24, 1.6, cGold.Alpha(0.65))
		drawRuneGlyph(pt, a.pos.x, a.pos.y, 32, upAfterimage, uiLamp)
		frac := clamp01(a.timer / afterimageFuse)
		if frac > 0.01 {
			strokeArc(pt, a.pos.x, a.pos.y, 29, -math.Pi/2, -math.Pi/2+2*math.Pi*frac, 3, cGold)
		}
	}
}

func (g *nightGame) drawMechPlayerBadges(pt *ui.Painter) {
	w := g.w
	m := &w.mech
	p := &w.player
	if w.state != stateBattle || p.hp <= 0 {
		return
	}
	// Anchor badges and 月护 halo to the measured crown position of the new
	// foot-aligned body frame so they float above the head rather than on the face.
	spec := heroVisualSpecFor(w.loadout.hero)
	motionScale := 1.0
	if g.ui.motionReduced {
		motionScale = 0
	} else if g.ui.reduced {
		motionScale = 0.5
	}
	tiltDeg, scaleY := heroBodyPose(w, motionScale)
	bob := 0.0
	if !g.ui.reduced && !g.ui.motionReduced && (p.pos.sub(p.prev).len() > 0.02 || p.dashTimer > 0) {
		bob = math.Sin(g.ambientTime()*12) * 1.5
	}
	geom := computeHeroFrame(spec, p.pos, p.facing, bob, tiltDeg, scaleY)
	x, y := geom.headTop.x, geom.headTop.y-11
	// 白露月护 ready halo arc above keeper's head (hugs crown anchor).
	if w.loadout.hero == heroBailu && !m.bailuUsed {
		strokeArc(pt, geom.headTop.x, geom.headTop.y+22, 26, -math.Pi/2-0.78, -math.Pi/2+0.78, 2.5, cGold.Alpha(0.8))
	}
	lines := 0
	drawBadge := func(text string, col ui.Color) {
		s := ui.Span{Text: text, Size: 13, Weight: 700, Color: col, Font: fontSans}
		ty := y - float64(lines)*17
		if lines > 0 {
			// Subtle dark backing on stacked lines keeps text legible if it nears HUD edge.
			tw, th := pt.MeasureText(0, s)
			pt.Fill(ur(x-float64(tw)/2-4, ty-float64(th)/2-1, float64(tw)+8, float64(th)+2), uiInkDeep.Alpha(0.58), 4)
		}
		labelMid(pt, x, ty, s)
		lines++
	}
	if m.thunderStacks > 0 {
		drawBadge(fmt.Sprintf("蓄锐×%d", m.thunderStacks), uiSpirit)
	}
	if m.qingzhiStacks > 0 {
		drawBadge(fmt.Sprintf("锐意×%d", m.qingzhiStacks), uiJade)
	}
	if m.feiyueEmpowerT > 0 {
		drawBadge("刃醒", cGold)
	}
}
