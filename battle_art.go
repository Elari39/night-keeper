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

// drawTaperedArcRibbon paints a crescent blade ribbon with sharp tips and a
// luminous belly using overlapping two-point round-cap segments (seg). Each
// segment stays on Painter's 2-point GPU path (no CPU mask rasterisation, no
// heap allocation) while the sinusoidal width profile gives a real blade shape
// instead of a constant-width wire arc. The outer cutting edge stays at rOuter.
func drawTaperedArcRibbon(pt *ui.Painter, cx, cy, rOuter, start, end, maxBand float64, body, edge ui.Color, opacity float32, reduced, fullRing bool) {
	span := end - start
	if math.Abs(span) < 0.02 || rOuter <= 0 {
		return
	}
	n := 26
	if reduced || maxBand < 9 {
		n = 16
	}
	dt := span / float64(n)
	profile := func(t float64) float64 {
		p := math.Sin(math.Pi * math.Pow(t, 0.82))
		if fullRing {
			return 0.55 + 0.45*p
		}
		return max(0.03, p)
	}
	// Pass 1: soft outer halo (skipped under reduced effects).
	if !reduced {
		haloCol := body.Alpha(0.20 * opacity)
		for i := range n {
			tm := (float64(i) + 0.5) / float64(n)
			w := maxBand*profile(tm)*1.55 + 8
			rc := rOuter - maxBand*profile(tm)*0.5 - 2
			a0 := start + span*float64(i)/float64(n) - dt*0.08
			a1 := start + span*float64(i+1)/float64(n) + dt*0.08
			seg(pt,
				float32(cx+rc*math.Cos(a0)), float32(cy+rc*math.Sin(a0)),
				float32(cx+rc*math.Cos(a1)), float32(cy+rc*math.Sin(a1)),
				float32(w), haloCol)
		}
	}
	// Pass 2: saturated body band with sharp tapered tips.
	bodyCol := body.Alpha(0.92 * opacity)
	for i := range n {
		tm := (float64(i) + 0.5) / float64(n)
		w := max(1.4, maxBand*profile(tm))
		rc := rOuter - w*0.5
		a0 := start + span*float64(i)/float64(n) - dt*0.10
		a1 := start + span*float64(i+1)/float64(n) + dt*0.10
		seg(pt,
			float32(cx+rc*math.Cos(a0)), float32(cy+rc*math.Sin(a0)),
			float32(cx+rc*math.Cos(a1)), float32(cy+rc*math.Sin(a1)),
			float32(w), bodyCol)
	}
	// Pass 3: bright cutting-edge bevel hugging the outer rim to the lead tip.
	edgeCol := edge.Alpha(0.96 * opacity)
	for i := range n {
		tm := (float64(i) + 0.5) / float64(n)
		w := max(1.2, maxBand*profile(tm))
		rc := rOuter - w*0.18
		a0 := start + span*float64(i)/float64(n) - dt*0.10
		a1 := start + span*float64(i+1)/float64(n) + dt*0.10
		seg(pt,
			float32(cx+rc*math.Cos(a0)), float32(cy+rc*math.Sin(a0)),
			float32(cx+rc*math.Cos(a1)), float32(cy+rc*math.Sin(a1)),
			float32(max(1.8, w*0.34)), edgeCol)
	}
}

// drawBladeCrescent follows the combat sector. The inner strokes converge
// toward its tip so a heavy swing reads as a thicker blade even in silhouette.
// step differentiates blade combo rhythm: 0 light cut, 1 echo cut, 2 finisher.
func drawBladeCrescent(pt *ui.Painter, at vec, def slashDef, step int, start, end, travel float64, opacity float32, reduced bool) {
	reach := def.reach
	main, tip := ui.RGB(250, 196, 96), ui.RGB(255, 246, 214) // moon-gold blade
	maxBand := reach * 0.20
	if def.heavy {
		main, tip = ui.RGB(244, 142, 78), ui.RGB(255, 228, 170) // heavy copper-gold
		maxBand = reach * 0.32
	} else if step == 2 {
		// Blade finisher: wider band and moon-shard accents without changing hitstop.
		maxBand = reach * 0.27
		main = ui.RGB(255, 206, 112)
	}
	fullCircle := def.halfArc >= math.Pi-0.05
	lead := start + (end-start)*travel
	if !reduced {
		strokeArc(pt, at.x, at.y, reach, start, end, 2.4, main.Alpha(0.18*opacity))
	}
	if math.Abs(lead-start) < 0.025 {
		return
	}
	drawTaperedArcRibbon(pt, at.x, at.y, reach*0.995, start, lead, maxBand, main, tip, opacity, reduced, fullCircle && lead >= end-0.02)

	if !def.heavy && step == 1 {
		// Second cut carries an inner parallel echo edge so 1-2-3 reads in sequence.
		strokeArc(pt, at.x, at.y, reach*0.87, start+(lead-start)*0.10, lead, 3, main.Alpha(0.58*opacity))
	}
	if def.heavy {
		// Heavy blade pressure lines hugging the leading edge.
		strokeArc(pt, at.x, at.y, reach*0.89, start+(lead-start)*0.25, lead, 3.2, ui.RGB(255, 190, 124).Alpha(0.62*opacity))
		strokeArc(pt, at.x, at.y, reach*0.80, start+(lead-start)*0.38, lead, 2.0, ui.RGB(255, 168, 96).Alpha(0.38*opacity))
	}
	if !fullCircle {
		if !reduced {
			atTip := skillPoint(at, lead, reach*0.96)
			glow(pt, atTip.x, atTip.y, 26, main, 0.42*opacity)
		}
	} else if step == 2 {
		// Full Moon evolution: silver-gold outer halo ring around the 360° sweep.
		strokeCircle(pt, at.x, at.y, reach*1.01, 2.6, ui.RGB(236, 242, 255).Alpha(0.72*opacity))
		strokeCircle(pt, at.x, at.y, reach*0.93, 1.8, main.Alpha(0.48*opacity))
	}
	if !def.heavy && step == 2 && lead-start > 0.2 {
		// Five outward moon-shard ticks along the finisher rim.
		span := lead - start
		for i := 0; i < 5; i++ {
			a := start + span*(0.22+0.15*float64(i))
			p0 := skillPoint(at, a, reach*1.025)
			p1 := skillPoint(at, a, reach*1.085)
			skillSegment(pt, p0, p1, 3, tip.Alpha(0.88*opacity))
		}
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
		switch b.style {
		case burstStarRing:
			drawStarRingSeal(pt, b.pos, b.radius, k, fade, g.ui.reduced)
		case burstQTE:
			drawCasterSeal(pt, b.pos, b.radius, k, fade, g.ui.reduced)
		default:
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

// drawStarRingSeal is the Star Ring ultimate's eight-way seal: the interlaced
// double-square geometry is preserved, while cyan gives way to star-violet and
// warm lantern gold so QTE spirit cyan remains a tactical-only colour.
func drawStarRingSeal(pt *ui.Painter, at vec, radius, age float64, fade float32, reduced bool) {
	r := radius * (0.42 + 0.42*math.Sqrt(age))
	violet := ui.RGB(176, 124, 255) // saturated star violet (never washes to white)
	gold := ui.RGB(255, 198, 98)    // warm gold
	phase := math.Pi / 8
	if !reduced {
		phase += 0.24 * age
		glow(pt, at.x, at.y, r*1.05, violet, 0.40*fade)
		glow(pt, at.x, at.y, r*0.52, gold, 0.22*fade)
	}
	// Concentric violet outer ring + warm gold inner ring frame the star seal.
	strokeCircle(pt, at.x, at.y, r, 3.2, violet.Alpha(0.30*fade))
	strokeCircle(pt, at.x, at.y, r, 1.8, violet.Alpha(0.85*fade))
	strokeCircle(pt, at.x, at.y, r*0.58, 1.8, gold.Alpha(0.78*fade))

	// Eight-point violet star ring (16 alternating outer/inner vertices drawn
	// with 2-point seg calls so translucent strokes never hit CPU masks).
	for i := range 16 {
		a0 := phase + float64(i)*math.Pi/8
		a1 := phase + float64(i+1)*math.Pi/8
		r0, r1 := r*0.96, r*0.58
		if i%2 == 1 {
			r0, r1 = r*0.58, r*0.96
		}
		p0 := skillPoint(at, a0, r0)
		p1 := skillPoint(at, a1, r1)
		skillSegment(pt, p0, p1, 3.2, violet.Alpha(0.90*fade))
	}
	// Inner counter-rotating gold four-point compass star + eight gold tip beads.
	if !reduced {
		gPhase := -phase * 0.7
		for i := range 8 {
			a0 := gPhase + float64(i)*math.Pi/4
			a1 := gPhase + float64(i+1)*math.Pi/4
			r0, r1 := r*0.56, r*0.30
			if i%2 == 1 {
				r0, r1 = r*0.30, r*0.56
			}
			skillSegment(pt, skillPoint(at, a0, r0), skillPoint(at, a1, r1), 2.2, gold.Alpha(0.88*fade))
			tip := skillPoint(at, phase+float64(i)*math.Pi/4, r)
			fillCircle(pt, tip.x, tip.y, 3.1, gold.Alpha(0.92*fade))
		}
	} else {
		for i := range 4 {
			a := phase + float64(i)*math.Pi/2
			skillSegment(pt, skillPoint(at, a, r*0.24), skillPoint(at, a, r*0.56), 2.4, gold.Alpha(0.85*fade))
		}
	}
	fillCircle(pt, at.x, at.y, r*0.13, gold.Alpha(0.55*fade))
	fillCircle(pt, at.x, at.y, r*0.06+2, ui.RGB(255, 232, 170).Alpha(0.95*fade))
}

// drawStarShot renders three distinct star roles:
//   - ultCast != 0: Star Ring ultimate (violet-gold, rotating 8-point star);
//   - homing: Xingli's passive Starling (blue-violet + gold star with a pair of
//     short butterfly-wing light petals — echoes "蓝蝶提灯人");
//   - otherwise: 溅星 rune proc (compact warm-gold star, subordinate to ultimates).
func (g *nightGame) drawStarShot(pt *ui.Painter, pr *projectile, at vec, direction float64) {
	angle := direction
	col := cGold
	innerCol := cCream
	isStarling := false
	switch {
	case pr.ultCast != 0:
		col = ui.RGB(201, 174, 255)
		innerCol = ui.RGB(255, 220, 140)
		if !g.ui.reduced {
			angle += pr.age * 3.5
		}
	case pr.homing:
		col = ui.RGB(150, 180, 255)
		innerCol = ui.RGB(255, 212, 120)
		isStarling = true
		if !g.ui.reduced {
			angle += pr.age * 2.4
		}
	}
	r := pr.radius
	if isStarling {
		g.drawStarlingWings(pt, at, direction, pr.age)
		r *= 0.82 // compact star core leaves room for the butterfly wings to read
	}
	if !g.ui.reduced {
		glow(pt, at.x, at.y, r*2.5, col, 0.40)
	}
	var points [9][2]float32
	for i := range points {
		d := r * 0.34
		if i%2 == 0 {
			d = r * 1.03
			if i%4 == 0 {
				d = r * 1.28
			}
		}
		p := skillPoint(at, angle+float64(i)*math.Pi/4, d)
		points[i] = [2]float32{float32(p.x), float32(p.y)}
	}
	fillCircle(pt, at.x, at.y, r*0.46, skillBacking.Alpha(0.92))
	pt.StrokePolyline(points[:], 5, skillBacking.Alpha(0.88))
	pt.StrokePolyline(points[:], 2.4, col)
	fillCircle(pt, at.x, at.y, r*0.34, innerCol.Alpha(0.85))
	fillCircle(pt, at.x, at.y, 2.3, cCream)
}

// drawStarlingWings paints a symmetric pair of short butterfly-wing petals
// flanking the flight axis of a Starling bolt. Pure stroke geometry (pooled
// arc helper, no bitmap allocations) so it stays crisp at 106px battle scale.
func (g *nightGame) drawStarlingWings(pt *ui.Painter, at vec, heading, age float64) {
	wingFill := ui.RGB(126, 176, 255) // luminous butterfly blue
	wingVein := ui.RGB(214, 234, 255) // pale ice-blue wing vein
	goldTip := ui.RGB(255, 210, 118)  // warm gold tip accent (蓝蝶 + 灯金)
	flutter := 0.0
	if !g.ui.reduced {
		flutter = math.Sin(age*19.0) * 0.18
	}
	for _, side := range [2]float64{-1, 1} {
		root := skillPoint(at, heading+side*math.Pi/2, 3.0)
		// Forewing petal: broad rounded lobe swept slightly outward/back.
		foreA := heading + side*(math.Pi/2+0.46+flutter)
		foreTip := skillPoint(root, foreA, 16.5)
		drawPetalSegment(pt, root, foreTip, 10.5, wingFill.Alpha(0.82), wingVein.Alpha(0.78))
		// Hindwing petal: shorter, rounder lobe tucked below/behind forewing.
		hindA := heading + side*(math.Pi/2-0.52+flutter*0.6)
		hindTip := skillPoint(root, hindA, 11.5)
		drawPetalSegment(pt, root, hindTip, 8.0, wingFill.Alpha(0.74), wingVein.Alpha(0.62))
		fillCircle(pt, foreTip.x, foreTip.y, 2.1, goldTip.Alpha(0.95))
	}
}

// drawPetalSegment fills a rounded petal/lobe from root to tip using five
// overlapping round-cap seg capsules with an almond width profile. Uses only
// two-point GPU line segments (no Path allocations, no CPU stroke masks).
func drawPetalSegment(pt *ui.Painter, root, tip vec, maxW float32, fill, vein ui.Color) {
	d := tip.sub(root)
	l := d.len()
	if l < 0.5 {
		return
	}
	u := d.scale(1 / l)
	ang := math.Atan2(u.y, u.x)
	prev := root
	for i := 1; i <= 5; i++ {
		t := float64(i) / 5
		p := skillPoint(root, ang, l*t)
		midT := (float64(i-1)/5 + t) * 0.5
		w := float32(math.Sin(math.Pi*math.Pow(midT, 0.75))) * maxW
		seg(pt, float32(prev.x), float32(prev.y), float32(p.x), float32(p.y), max(1.6, w), fill)
		prev = p
	}
	// Delicate central wing vein along the petal spine.
	v0 := root.add(u.scale(l * 0.18))
	v1 := root.add(u.scale(l * 0.82))
	seg(pt, float32(v0.x), float32(v0.y), float32(v1.x), float32(v1.y), 1.4, vein)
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
