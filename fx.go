package main

import (
	"math"
	"strconv"
)

// popupNums pre-formats 0..999 and "-0".."-999" once at startup so combat
// damage, hurt and heal popups never allocate strings per hit.
var popupNums = func() struct{ pos, neg [1000]string } {
	var t struct{ pos, neg [1000]string }
	for i := 0; i < 1000; i++ {
		t.pos[i] = strconv.Itoa(i)
		t.neg[i] = "-" + strconv.Itoa(i)
	}
	return t
}()

func popupPosText(n int) string {
	if n >= 0 && n < 1000 {
		return popupNums.pos[n]
	}
	return strconv.Itoa(n)
}

func popupNegText(n int) string {
	if n >= 0 && n < 1000 {
		return popupNums.neg[n]
	}
	return "-" + strconv.Itoa(n)
}

type fxColor uint8

const (
	fxGold fxColor = iota
	fxCream
	fxCyan
	fxRed
	fxViolet
	fxWhite
	fxMist
)

type popupColor uint8

const (
	popGold popupColor = iota
	popRed
	popCyan
	popCream
	popViolet
)

// popupStyle controls the typographic weight and burst shape of a floating
// number. It is presentation-only; no combat value depends on it.
type popupStyle uint8

const (
	popupPlain popupStyle = iota
	popupCrit
	popupKill
)

type particleShape uint8

const (
	partDot particleShape = iota
	partSpark
	partEmber
)

type particle struct {
	pos, vel      vec
	life, maxLife float64
	size          float64
	color         fxColor
	gravity       float64
	shape         particleShape
	length        float64
	drag          float64
}

type popup struct {
	pos           vec
	text          string
	life, maxLife float64
	color         popupColor
	style         popupStyle
}

type shockwave struct {
	pos               vec
	radius, maxRadius float64
	life, maxLife     float64
	color             fxColor
}

type trailFX struct {
	pos, dir      vec
	life, maxLife float64
}

// impactFX is a short-lived world-space strike flash: an elongated core
// aligned with the blow, a perpendicular cross flare and flying rays.
type impactFX struct {
	pos, dir  vec
	age, life float64
	size      float64
	color     fxColor
	heavy     bool
}

// arcGhost is a fading afterimage of a crescent slash, emitted when the
// active frames begin so the swing lingers after the player recovers.
type arcGhost struct {
	pos, dir  vec
	step      int
	age, life float64
}

// burstFX is the multi-ring lantern nova: a warm floor glow, rotating rays
// and staggered rings behind the actual damage shockwave.
type burstFX struct {
	pos    vec
	radius float64
	age    float64
	life   float64
	color  fxColor
}

const (
	maxParticles  = 440
	maxPopups     = 28
	maxShockwaves = 20
	maxTrails     = 64
	maxImpacts    = 28
	maxArcGhosts  = 16
	maxBurstFX    = 4
)

func (w *world) addPopup(pos vec, text string, color popupColor) {
	w.addPopupStyled(pos, text, color, popupPlain)
}

// popupPriority ranks what matters most in a full popup pool: player damage
// (red -N) outranks crits/kills, which outrank ordinary damage numbers and
// heals. Higher priority popups are evicted last when the cap is reached.
func popupPriority(pu popup) int {
	if pu.color == popRed {
		return 3
	}
	if pu.style == popupCrit || pu.style == popupKill {
		return 2
	}
	return 1
}

func (w *world) addPopupStyled(pos vec, text string, color popupColor, style popupStyle) {
	life := 0.72
	if style == popupCrit || style == popupKill {
		life = 0.92
	}
	np := popup{pos: pos, text: text, life: life, maxLife: life, color: color, style: style}
	if len(w.popups) < maxPopups {
		w.popups = append(w.popups, np)
		return
	}
	// Find the oldest popup of the lowest priority tier (min index wins ties)
	// and evict that one in place, never allocating.
	evict := 0
	worst := popupPriority(w.popups[0])
	for i := 1; i < len(w.popups); i++ {
		if pr := popupPriority(w.popups[i]); pr < worst {
			worst = pr
			evict = i
		}
	}
	copy(w.popups[evict:], w.popups[evict+1:])
	w.popups[len(w.popups)-1] = np
}

// showBanner records the full duration so the HUD can contract, hold and fade
// without guessing a timeline from the remaining time alone.
func (w *world) showBanner(text string, seconds float64) {
	w.banner = text
	w.bannerTime = seconds
	w.bannerMax = seconds
}

func (w *world) addParticles(pos vec, color fxColor, n int, speed, baseSize float64) {
	for range n {
		if len(w.particles) >= maxParticles {
			return
		}
		ang := w.fxRng.Float64() * 2 * math.Pi
		spd := speed * (0.35 + w.fxRng.Float64()*0.65)
		life := 0.26 + w.fxRng.Float64()*0.34
		w.particles = append(w.particles, particle{
			pos: pos, vel: vec{math.Cos(ang) * spd, math.Sin(ang) * spd},
			life: life, maxLife: life, size: baseSize * (0.6 + w.fxRng.Float64()*0.8), color: color,
		})
	}
}

func (w *world) addDirectedParticles(pos, dir vec, color fxColor, n int, speed, spread, baseSize float64) {
	base := math.Atan2(dir.y, dir.x)
	for range n {
		if len(w.particles) >= maxParticles {
			return
		}
		ang := base + (w.fxRng.Float64()*2-1)*spread
		spd := speed * (0.45 + w.fxRng.Float64()*0.6)
		life := 0.2 + w.fxRng.Float64()*0.26
		w.particles = append(w.particles, particle{
			pos: pos, vel: vec{math.Cos(ang) * spd, math.Sin(ang) * spd},
			life: life, maxLife: life, size: baseSize * (0.6 + w.fxRng.Float64()*0.8), color: color,
		})
	}
}

// addSparks throws thin glowing streaks in a spread around dir.
func (w *world) addSparks(pos, dir vec, color fxColor, n int, speed, spread, length float64) {
	base := math.Atan2(dir.y, dir.x)
	for range n {
		if len(w.particles) >= maxParticles {
			return
		}
		ang := base + (w.fxRng.Float64()*2-1)*spread
		spd := speed * (0.45 + w.fxRng.Float64()*0.75)
		life := 0.16 + w.fxRng.Float64()*0.18
		w.particles = append(w.particles, particle{
			pos: pos, vel: vec{math.Cos(ang) * spd, math.Sin(ang) * spd},
			life: life, maxLife: life, color: color, shape: partSpark,
			size: 1.8 + w.fxRng.Float64()*1.1, length: length * (0.55 + w.fxRng.Float64()*0.8),
			drag: 4.6, gravity: 90,
		})
	}
}

// addEmbers adds slow, rising light flecks after a heavy blow or a kill.
func (w *world) addEmbers(pos vec, color fxColor, n int, speed, baseSize float64) {
	for range n {
		if len(w.particles) >= maxParticles {
			return
		}
		ang := w.fxRng.Float64() * 2 * math.Pi
		spd := speed * (0.25 + w.fxRng.Float64()*0.75)
		life := 0.5 + w.fxRng.Float64()*0.55
		w.particles = append(w.particles, particle{
			pos: pos, vel: vec{math.Cos(ang) * spd, math.Sin(ang)*spd - 24},
			life: life, maxLife: life, color: color, shape: partEmber,
			size: baseSize * (0.55 + w.fxRng.Float64()*0.7), drag: 1.5, gravity: -18,
		})
	}
}

func (w *world) addShockwave(pos vec, maxRadius, life float64, color fxColor) {
	if len(w.shockwaves) >= maxShockwaves {
		copy(w.shockwaves, w.shockwaves[1:])
		w.shockwaves = w.shockwaves[:maxShockwaves-1]
	}
	w.shockwaves = append(w.shockwaves, shockwave{
		pos: pos, radius: 10, maxRadius: maxRadius, life: life, maxLife: life, color: color,
	})
}

func (w *world) addTrail(pos, dir vec) {
	if len(w.trails) >= maxTrails {
		copy(w.trails, w.trails[1:])
		w.trails = w.trails[:maxTrails-1]
	}
	w.trails = append(w.trails, trailFX{pos: pos, dir: dir, life: 0.22, maxLife: 0.22})
}

func (w *world) addImpact(pos, dir vec, heavy bool, color fxColor) {
	if dir = dir.norm(); dir.len() < 1e-9 {
		dir = vec{1, 0}
	}
	if len(w.impacts) >= maxImpacts {
		copy(w.impacts, w.impacts[1:])
		w.impacts = w.impacts[:maxImpacts-1]
	}
	size, life := 19.0, 0.16
	if heavy {
		size, life = 32.0, 0.24
	}
	w.impacts = append(w.impacts, impactFX{pos: pos, dir: dir, life: life, size: size, color: color, heavy: heavy})
}

func (w *world) addArcGhost(pos, dir vec, step int) {
	if dir = dir.norm(); dir.len() < 1e-9 {
		dir = vec{1, 0}
	}
	if len(w.arcGhosts) >= maxArcGhosts {
		copy(w.arcGhosts, w.arcGhosts[1:])
		w.arcGhosts = w.arcGhosts[:maxArcGhosts-1]
	}
	w.arcGhosts = append(w.arcGhosts, arcGhost{pos: pos, dir: dir, step: step, age: 0, life: 0.3})
}

func (w *world) addBurstFX(pos vec, radius, life float64, color fxColor) {
	if len(w.bursts) >= maxBurstFX {
		copy(w.bursts, w.bursts[1:])
		w.bursts = w.bursts[:maxBurstFX-1]
	}
	w.bursts = append(w.bursts, burstFX{pos: pos, radius: radius, life: life, color: color})
}

// stepFX advances purely visual effects and transient announcements.
func (w *world) stepFX(dt float64) {
	w.bannerTime = max(0, w.bannerTime-dt)
	w.qteFlash = max(0, w.qteFlash-dt)
	w.shieldFeedbackCD = max(0, w.shieldFeedbackCD-dt)
	w.dashDenyFX = max(0, w.dashDenyFX-dt)
	w.burstDenyFX = max(0, w.burstDenyFX-dt)
	if w.healPopupT > 0 {
		w.healPopupT -= dt
		if w.healPopupT <= 0 && w.healPopupAcc > 0 {
			w.addPopup(vec{w.player.pos.x, w.player.pos.y - 42}, "+"+popupPosText(w.healPopupAcc), popCyan)
			w.healPopupAcc = 0
			w.healPopupT = 0
		}
	}
	w.shake = max(0, w.shake-34*dt)
	if w.kickTime > 0 {
		w.kick = w.kick.scale(math.Exp(-13 * dt))
		w.kickTime = max(0, w.kickTime-dt)
		if w.kick.len() < 0.05 {
			w.kick = vec{}
		}
	}

	n := 0
	for i := range w.particles {
		pt := &w.particles[i]
		pt.life -= dt
		if pt.life <= 0 {
			continue
		}
		drag := pt.drag
		if drag <= 0 {
			drag = 3.4
		}
		pt.pos = pt.pos.add(pt.vel.scale(dt))
		pt.vel = pt.vel.scale(math.Exp(-drag * dt))
		if pt.gravity != 0 {
			pt.vel.y += pt.gravity * dt
		}
		w.particles[n] = *pt
		n++
	}
	clear(w.particles[n:])
	w.particles = w.particles[:n]

	n = 0
	for i := range w.popups {
		pu := &w.popups[i]
		pu.life -= dt
		if pu.life <= 0 {
			continue
		}
		pu.pos.y -= 38 * dt
		w.popups[n] = *pu
		n++
	}
	clear(w.popups[n:])
	w.popups = w.popups[:n]

	n = 0
	for i := range w.shockwaves {
		sw := &w.shockwaves[i]
		sw.life -= dt
		if sw.life <= 0 {
			continue
		}
		k := 1 - sw.life/sw.maxLife
		sw.radius = 10 + (sw.maxRadius-10)*math.Sqrt(max(0, k))
		w.shockwaves[n] = *sw
		n++
	}
	clear(w.shockwaves[n:])
	w.shockwaves = w.shockwaves[:n]

	n = 0
	for i := range w.trails {
		tr := &w.trails[i]
		tr.life -= dt
		if tr.life <= 0 {
			continue
		}
		w.trails[n] = *tr
		n++
	}
	clear(w.trails[n:])
	w.trails = w.trails[:n]

	n = 0
	for i := range w.impacts {
		im := &w.impacts[i]
		im.age += dt
		if im.age >= im.life {
			continue
		}
		w.impacts[n] = *im
		n++
	}
	clear(w.impacts[n:])
	w.impacts = w.impacts[:n]

	n = 0
	for i := range w.arcGhosts {
		g := &w.arcGhosts[i]
		g.age += dt
		if g.age >= g.life {
			continue
		}
		w.arcGhosts[n] = *g
		n++
	}
	clear(w.arcGhosts[n:])
	w.arcGhosts = w.arcGhosts[:n]

	n = 0
	for i := range w.bursts {
		b := &w.bursts[i]
		b.age += dt
		if b.age >= b.life {
			continue
		}
		w.bursts[n] = *b
		n++
	}
	clear(w.bursts[n:])
	w.bursts = w.bursts[:n]
}
