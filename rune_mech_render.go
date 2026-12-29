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
	x, y := p.pos.x, p.pos.y-58
	// 白露月护 ready halo arc above keeper's head.
	if w.loadout.hero == heroBailu && !m.bailuUsed {
		strokeArc(pt, p.pos.x, p.pos.y, playerRadius+11, -math.Pi/2-0.8, -math.Pi/2+0.8, 2.5, cGold.Alpha(0.75))
	}
	lines := 0
	drawBadge := func(text string, col ui.Color) {
		labelMid(pt, x, y-float64(lines)*18, ui.Span{
			Text: text, Size: 13, Weight: 700, Color: col, Font: fontSans,
		})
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
