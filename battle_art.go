package main

import (
	"math"
	"sync"

	"github.com/egoist/mygo/ui"
)

var keeperLighting = [heroCount]struct {
	accent, lamp, dashTint ui.Color
}{
	heroXingli:  {ui.RGB(146, 168, 250), ui.RGB(255, 210, 124), ui.RGB(223, 207, 255)},
	heroFeiyue:  {ui.RGB(235, 91, 116), ui.RGB(255, 166, 132), ui.RGB(255, 175, 183)},
	heroBailu:   {ui.RGB(240, 212, 150), ui.RGB(255, 239, 190), ui.RGB(255, 230, 177)},
	heroQingzhi: {ui.RGB(110, 214, 172), ui.RGB(157, 250, 213), ui.RGB(172, 249, 204)},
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
	if math.Abs(span) < 0.02 || rOuter <= 0 || opacity <= 0.01 {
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
// swingRibbonRadii returns inner and outer band radii (measured from the hand
// pivot) at normalized position t in [0,1] from tail to lead.
//   - t=0 (tail): both radii equal tipDist, so the trail begins as a needle point
//     at the EXACT position of the past blade tip (never detached).
//   - t=1 (lead): inner radius 0.86*tipDist lies ON the steel blade just behind its
//     tip and outer radius tipDist+extend forms the glowing cutting edge beyond it,
//     fusing steel and crescent seamlessly along the current blade axis.
func swingRibbonRadii(t, tipDist, extend float64) (rIn, rOut float64) {
	t = clamp01(t)
	rIn = tipDist * (1 - 0.14*smoothStep01(t))
	rOut = tipDist + extend*math.Pow(t, 0.62)
	return rIn, rOut
}

// slashPathPool reuses ui.Path command buffers for the single active melee
// crescent (at most 3 tiny polygons per frame). FillPath flattens synchronously
// into engine-owned buffers, so returning p to the pool immediately is safe and
// steady-state heap allocations stay zero.
var slashPathPool = sync.Pool{New: func() any { return new(ui.Path) }}

// fillSwingBand fills one closed crescent polygon bounded between radial
// fractions inFrac..outFrac of the swing ribbon (inFrac<outFrac). Because rIn(0)
// equals rOut(0), every band pinches to the exact past blade tip at the tail.
func fillSwingBand(pt *ui.Painter, cx, cy, tail, lead, tipDist, extend, inFrac, outFrac float64, col ui.Color, n int) {
	span := lead - tail
	if math.Abs(span) < 0.03 || n < 4 {
		return
	}
	p := slashPathPool.Get().(*ui.Path)
	p.Reset()
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		rIn, rOut := swingRibbonRadii(t, tipDist, extend)
		r := rIn + (rOut-rIn)*outFrac
		a := tail + span*t
		x, y := cx+r*math.Cos(a), cy+r*math.Sin(a)
		if i == 0 {
			p.MoveTo(float32(x), float32(y))
		} else {
			p.LineTo(float32(x), float32(y))
		}
	}
	for i := n; i >= 0; i-- {
		t := float64(i) / float64(n)
		rIn, rOut := swingRibbonRadii(t, tipDist, extend)
		r := rIn + (rOut-rIn)*inFrac
		a := tail + span*t
		p.LineTo(float32(cx+r*math.Cos(a)), float32(cy+r*math.Sin(a)))
	}
	p.Close()
	pt.FillPath(p, col)
	p.Reset()
	slashPathPool.Put(p)
}

// drawBladeCrescent paints the active melee swing trail around the palm pivot
// from tail (blade position at pastElapsed >= strike start) to lead (current
// blade axis angle), anchored to the measured steel tip distance tipDist.
// Layered smooth cel-shaded crescents (no overlapping bristle alpha seams).
func drawBladeCrescent(pt *ui.Painter, bodyAt, pivot vec, def slashDef, step int, tail, lead, tipDist float64, opacity float32, reduced bool) {
	span := lead - tail
	if math.Abs(span) < 0.03 || opacity <= 0.01 || tipDist <= 0 {
		return
	}
	main, tipCol := ui.RGB(250, 196, 96), ui.RGB(255, 246, 214) // moon-gold blade
	extend := 22.0
	if def.heavy {
		main, tipCol = ui.RGB(244, 142, 78), ui.RGB(255, 228, 170) // heavy copper-gold
		extend = 28.0
	} else if step == 2 {
		main = ui.RGB(255, 206, 112)
		extend = 26.0
	}
	n := 36
	if reduced {
		n = 24
	}
	cx, cy := pivot.x, pivot.y
	if !reduced {
		// One uniform low-alpha halo silhouette (inFrac < 0 extends slightly inward
		// and past outer rim, completely covered by body on the interior).
		fillSwingBand(pt, cx, cy, tail, lead, tipDist, extend+5, -0.18, 1, main.Alpha(0.13*opacity), n)
	}
	fillSwingBand(pt, cx, cy, tail, lead, tipDist, extend, 0, 1, main.Alpha(0.94*opacity), n)
	// Inner luminous core band + bright cutting-edge bevel hugging the outer rim.
	fillSwingBand(pt, cx, cy, tail, lead, tipDist, extend, 0.22, 0.62, tipCol.Alpha(0.34*opacity), n)
	fillSwingBand(pt, cx, cy, tail, lead, tipDist, extend, 0.72, 1.0, tipCol.Alpha(0.95*opacity), n)

	if fullCircle := def.halfArc >= math.Pi-0.05; fullCircle && step == 2 {
		// Full Moon evolution: silver-gold outer halo ring around the 360° sweep.
		reach := def.reach
		strokeCircle(pt, bodyAt.x, bodyAt.y, reach*1.01, 2.6, ui.RGB(236, 242, 255).Alpha(0.72*opacity))
		strokeCircle(pt, bodyAt.x, bodyAt.y, reach*0.93, 1.8, main.Alpha(0.48*opacity))
	}
	if !def.heavy && step == 2 {
		// Five outward moon-shard ticks along the finisher ribbon.
		rOuter := tipDist + extend
		for i := 0; i < 5; i++ {
			a := tail + span*(0.25+0.16*float64(i))
			p0 := skillPoint(pivot, a, rOuter*1.02)
			p1 := skillPoint(pivot, a, rOuter*1.12)
			seg(pt, float32(p0.x), float32(p0.y), float32(p1.x), float32(p1.y), 2.4, tipCol.Alpha(0.85*opacity))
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
