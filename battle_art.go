package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

var keeperLighting = [heroCount]struct {
	accent, lamp, dashTint ui.Color
	x, y                   float64
}{
	heroXingli:  {ui.RGB(165, 147, 248), ui.RGB(255, 210, 124), ui.RGB(223, 207, 255), 32, 0},
	heroFeiyue:  {ui.RGB(234, 91, 116), ui.RGB(255, 166, 132), ui.RGB(255, 175, 183), 20, -5},
	heroBailu:   {ui.RGB(255, 194, 112), ui.RGB(255, 239, 190), ui.RGB(255, 230, 177), 26, 0},
	heroQingzhi: {ui.RGB(103, 215, 174), ui.RGB(157, 250, 213), ui.RGB(172, 249, 204), 26, -10},
}

var skillBacking = ui.RGB(17, 12, 28)

func skillSegment(pt *ui.Painter, a, b vec, width float32, col ui.Color) {
	seg(pt, float32(a.x), float32(a.y), float32(b.x), float32(b.y), width, col)
}

func skillPoint(center vec, angle, radius float64) vec {
	sin, cos := math.Sincos(angle)
	return center.add(vec{cos * radius, sin * radius})
}

// drawBladeCrescent follows the combat sector. The inner strokes converge
// toward its tip so a heavy swing reads as a thicker blade even in silhouette.
func drawBladeCrescent(pt *ui.Painter, at vec, def slashDef, start, end, travel float64, opacity float32, reduced bool) {
	reach := def.reach
	main, tip := ui.RGB(246, 193, 102), ui.RGB(255, 247, 218)
	thickness := 0.16
	if def.heavy {
		main, tip = ui.RGB(241, 145, 99), ui.RGB(255, 225, 169)
		thickness = 0.28
	}
	lead := start + (end-start)*travel
	if !reduced {
		strokeArc(pt, at.x, at.y, reach, start, end, 3, main.Alpha(0.16*opacity))
	}
	if math.Abs(lead-start) < 0.025 {
		return
	}
	strokeArc(pt, at.x, at.y, reach*0.985, start, lead, 7, skillBacking.Alpha(0.64*opacity))
	if !reduced {
		// A tapered sweep nested inside the reach line. Use a fixed stack
		// buffer like the other polylines in the renderer.
		var ribbon [arcSegments + 1][2]float32
		for i := range ribbon {
			t := float64(i) / arcSegments
			outer := reach * (0.985 - thickness*math.Sin(t*math.Pi))
			p := skillPoint(at, start+(lead-start)*t, outer)
			ribbon[i] = [2]float32{float32(p.x), float32(p.y)}
		}
		pt.StrokePolyline(ribbon[:], 11, main.Alpha(0.21*opacity))
		pt.StrokePolyline(ribbon[:], 3, main.Alpha(0.48*opacity))
		strokeArc(pt, at.x, at.y, reach*0.972, start, lead, 9, main.Alpha(0.42*opacity))
	}
	strokeArc(pt, at.x, at.y, reach*0.985, start, lead, 3, tip.Alpha(0.88*opacity))
	atTip := skillPoint(at, lead, reach*0.985)
	skillSegment(pt, skillPoint(at, lead, reach*(0.76-thickness)), atTip, 3, tip.Alpha(0.78*opacity))
	if !reduced {
		glow(pt, atTip.x, atTip.y, 27, main, 0.45*opacity)
	}
}

func (g *nightGame) drawBursts(pt *ui.Painter) {
	for i := range g.w.bursts {
		b := &g.w.bursts[i]
		k := clamp01(b.age / b.life)
		fade := float32((1 - k) * (1 - 0.5*k))
		if fade <= 0 {
			continue
		}
		if b.color == fxCyan {
			drawCasterSeal(pt, b.pos, b.radius, k, fade, g.ui.reduced)
		} else {
			drawLanternSeal(pt, b.pos, b.radius, k, fade, g.ui.reduced)
		}
	}
}

// The sword burst is an illuminated rose window of spokes and pointed petals.
// Its edge remains a broken line so it reads differently from danger circles.
func drawLanternSeal(pt *ui.Painter, at vec, radius, age float64, fade float32, reduced bool) {
	r := radius * (0.58 + 0.42*math.Sqrt(age))
	col := ui.RGB(225, 172, 91)
	if !reduced {
		glow(pt, at.x, at.y, r, col, 0.28*fade)
		glow(pt, at.x, at.y, r*0.32, cCream, 0.39*fade)
		strokeCircle(pt, at.x, at.y, r*0.34, 2.1, col.Alpha(0.48*fade))
		strokeCircle(pt, at.x, at.y, r*0.72, 1.7, col.Alpha(0.32*fade))
	}
	for i := range 8 {
		a := float64(i) * math.Pi / 4
		tip := skillPoint(at, a, r*0.87)
		left := skillPoint(at, a-0.16, r*0.59)
		right := skillPoint(at, a+0.16, r*0.59)
		skillSegment(pt, left, tip, 2, cCream.Alpha(0.67*fade))
		skillSegment(pt, tip, right, 2, cCream.Alpha(0.67*fade))
		if !reduced {
			base := skillPoint(at, a, r*0.34)
			skillSegment(pt, left, base, 1.7, col.Alpha(0.58*fade))
			skillSegment(pt, right, base, 1.7, col.Alpha(0.58*fade))
			strokeArc(pt, at.x, at.y, r, a-0.27, a+0.27, 2.6, col.Alpha(0.72*fade))
			fillCircle(pt, tip.x, tip.y, 2.6, cCream.Alpha(0.85*fade))
		}
	}
}

// The caster burst draws two interlaced squares, matching the eight launch
// directions without suggesting an instant area hit at their outer points.
func drawCasterSeal(pt *ui.Painter, at vec, radius, age float64, fade float32, reduced bool) {
	r := radius * (0.42 + 0.42*math.Sqrt(age))
	phase := math.Pi / 4
	if !reduced {
		phase += 0.26 * age
		glow(pt, at.x, at.y, r, cViolet, 0.36*fade)
		glow(pt, at.x, at.y, r*0.52, cCyan, 0.28*fade)
		strokeCircle(pt, at.x, at.y, r*0.48, 1.7, cCyan.Alpha(0.46*fade))
	}
	for i := range 8 {
		a := phase + float64(i)*math.Pi/4
		p := skillPoint(at, a, r)
		next := skillPoint(at, a+math.Pi/2, r)
		col := cCyan
		if i%2 == 0 {
			col = ui.RGB(206, 185, 255)
		}
		skillSegment(pt, p, next, 2.1, col.Alpha(0.69*fade))
		if !reduced {
			skillSegment(pt, skillPoint(at, a, r*0.45), p, 1.3, col.Alpha(0.48*fade))
			fillCircle(pt, p.x, p.y, 2.7, cCream.Alpha(0.82*fade))
		}
	}
}

func (g *nightGame) drawStarShot(pt *ui.Painter, pr *projectile, at vec, direction float64) {
	angle := direction
	col := cCyan
	if pr.homing {
		col = cGold
	}
	if pr.ultCast != 0 {
		col = cCyan
		if !g.ui.reduced {
			angle += pr.age * 3.5
		}
	}
	r := pr.radius
	if !g.ui.reduced {
		glow(pt, at.x, at.y, r*2.65, col, 0.43)
	}
	var points [9][2]float32
	for i := range points {
		d := r * 0.34
		if i%2 == 0 {
			d = r * 1.03
			if i%4 == 0 {
				d = r * 1.33
			}
		}
		p := skillPoint(at, angle+float64(i)*math.Pi/4, d)
		points[i] = [2]float32{float32(p.x), float32(p.y)}
	}
	fillCircle(pt, at.x, at.y, r*0.48, skillBacking.Alpha(0.94))
	pt.StrokePolyline(points[:], 5, skillBacking.Alpha(0.88))
	pt.StrokePolyline(points[:], 2.4, col)
	fillCircle(pt, at.x, at.y, 2.6, cCream)
}

func (g *nightGame) drawSunArrow(pt *ui.Painter, at vec, angle, radius float64) {
	r := math.Min(1.5, radius/34)
	back, nose := skillPoint(at, angle, -102*r), skillPoint(at, angle, 38*r)
	wing := func(sign float64) vec {
		return skillPoint(skillPoint(at, angle, -10*r), angle+sign*math.Pi/2, 26*r)
	}
	if !g.ui.reduced {
		glow(pt, at.x, at.y, 58*r, cGold, 0.48)
		skillSegment(pt, back, nose, float32(20*r), ui.RGBA(206, 100, 53, 0.32))
	}
	skillSegment(pt, back, nose, 12, skillBacking.Alpha(0.91))
	skillSegment(pt, back, nose, 6, cGold)
	skillSegment(pt, skillPoint(at, angle, -54*r), nose, 2.7, cCream)
	for _, sign := range [2]float64{-1, 1} {
		p := wing(sign)
		skillSegment(pt, p, nose, 8, skillBacking.Alpha(0.91))
		skillSegment(pt, p, nose, 3.7, cCream)
		if !g.ui.reduced {
			q := skillPoint(skillPoint(at, angle, -61*r), angle+sign*math.Pi/2, 15*r)
			skillSegment(pt, q, p, 2, cGold.Alpha(0.79))
		}
	}
	fillCircle(pt, nose.x, nose.y, 3.3, cCream)
}
