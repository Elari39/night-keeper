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
	// Weapon-specific palettes appended after fxMist so legacy IDs never shift.
	// fxCyan (spirit cyan) stays reserved for QTE / slow / bullet-cut / absorb cues.
	fxJade        // 风铃木碧青（风铃弓专用）
	fxEmberCopper // 赤铜熔金（重剑与重击暖铜强调）
	fxMoonSilver  // 月华银蓝（月轮回程与月光星芒）
	fxBronze      // 古铜金属色（格挡盾面与铃膜涟漪）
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
	partShard // 旋转碎片（碎盾、岩屑、纸屑、重击金属片）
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
	rot, spin     float64
	tier          uint8
}

// impactKind selects the burst geometry drawn for an impactFX. The zero value
// stays the standard directional cross flare so legacy callers are unchanged.
type impactKind uint8

const (
	impactNormal impactKind = iota
	impactHeavy
	impactCrit
	impactCleave
	impactGuard
	impactShatter
	impactBell
)

// hitFXKind identifies which weapon or mechanic produced a hit so body-hit
// sparks/impacts and projectile tail FX speak one palette instead of stacking.
type hitFXKind uint8

const (
	hitFXGeneric hitFXKind = iota
	hitFXBlade
	hitFXBladeFinisher
	hitFXGreatsword
	hitFXBow
	hitFXCrossbow
	hitFXStaff
	hitFXChakramOut
	hitFXChakramReturn
	hitFXSunArrow
	hitFXStarRing
	hitFXSwordWave
	hitFXStarSplash
	hitFXStarling
	hitFXUltBurst
	hitFXRuneAoE
)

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
	// ground marks a player ground shockwave rendered as a broken perspective
	// ellipse below actors. Default false keeps full circles (hazards, QTE, shields).
	ground bool
	tier   uint8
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
	variant   impactKind
	tier      uint8
}

// arcGhost is a fading afterimage of a crescent slash, emitted when the
// active frames begin so the swing lingers after the player recovers.
type arcGhost struct {
	pos, dir  vec
	step      int
	age, life float64
}

type burstStyle uint8

const (
	// burstSword is the sword rose-window lantern seal (default for gold bursts).
	burstSword burstStyle = iota
	// burstStarRing is the caster eight-way star-ring ultimate seal (violet + gold).
	burstStarRing
	// burstQTE keeps the legacy cyan interlaced star seal used by perfect-dodge bursts.
	burstQTE
)

// burstFX is the multi-ring lantern nova: a warm floor glow, rotating rays
// and staggered rings behind the actual damage shockwave. style decouples the
// geometric seal family from its palette so recolouring never swaps silhouettes.
type burstFX struct {
	pos    vec
	radius float64
	age    float64
	life   float64
	color  fxColor
	style  burstStyle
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

// Tier conventions for saturated FX pools (same priority tier design as popups):
// 0 = decorative dust/embers, 1 = ordinary hit sparks/impacts, 2 = heavy crits /
// guard / hazard rings, 3 = ultimates, player hurt and boss milestones.
// Eviction picks the oldest entry of the lowest tier <= incoming tier and shifts
// the tail left from that slot, always appending the new item at the end so
// callers inspecting the tail and length caps observe identical behaviour.

// pushParticle inserts or tier-evicts a single particle with zero heap allocation.
func (w *world) pushParticle(p particle) {
	if len(w.particles) < maxParticles {
		w.particles = append(w.particles, p)
		return
	}
	// Prefer evicting the oldest lowest-tier particle; track by life ratio proxy
	// (lowest remaining life) without allocating a side slice.
	bestIdx, bestTier, bestLife := -1, uint8(255), math.MaxFloat64
	for i := range w.particles {
		pa := &w.particles[i]
		if pa.tier > p.tier {
			continue
		}
		if pa.tier < bestTier || (pa.tier == bestTier && pa.life < bestLife) {
			bestIdx, bestTier, bestLife = i, pa.tier, pa.life
		}
	}
	if bestIdx < 0 {
		return // pool full of strictly higher-priority effects
	}
	copy(w.particles[bestIdx:], w.particles[bestIdx+1:])
	w.particles[maxParticles-1] = p
}

func (w *world) addParticles(pos vec, color fxColor, n int, speed, baseSize float64) {
	w.addParticlesTier(pos, color, n, speed, baseSize, 1)
}

func (w *world) addParticlesTier(pos vec, color fxColor, n int, speed, baseSize float64, tier uint8) {
	for range n {
		ang := w.fxRng.Float64() * 2 * math.Pi
		spd := speed * (0.35 + w.fxRng.Float64()*0.65)
		life := 0.24 + w.fxRng.Float64()*0.3
		w.pushParticle(particle{
			pos: pos, vel: vec{math.Cos(ang) * spd, math.Sin(ang) * spd},
			life: life, maxLife: life, size: baseSize * (0.6 + w.fxRng.Float64()*0.8), color: color, tier: tier,
		})
	}
}

func (w *world) addDirectedParticles(pos, dir vec, color fxColor, n int, speed, spread, baseSize float64) {
	w.addDirectedParticlesTier(pos, dir, color, n, speed, spread, baseSize, 1)
}

func (w *world) addDirectedParticlesTier(pos, dir vec, color fxColor, n int, speed, spread, baseSize float64, tier uint8) {
	base := math.Atan2(dir.y, dir.x)
	for range n {
		ang := base + (w.fxRng.Float64()*2-1)*spread
		spd := speed * (0.45 + w.fxRng.Float64()*0.6)
		life := 0.2 + w.fxRng.Float64()*0.26
		w.pushParticle(particle{
			pos: pos, vel: vec{math.Cos(ang) * spd, math.Sin(ang) * spd},
			life: life, maxLife: life, size: baseSize * (0.6 + w.fxRng.Float64()*0.8), color: color, tier: tier,
		})
	}
}

// addSparks throws thin glowing streaks in a spread around dir.
func (w *world) addSparks(pos, dir vec, color fxColor, n int, speed, spread, length float64) {
	w.addSparksTier(pos, dir, color, n, speed, spread, length, 1)
}

func (w *world) addSparksTier(pos, dir vec, color fxColor, n int, speed, spread, length float64, tier uint8) {
	base := math.Atan2(dir.y, dir.x)
	for range n {
		ang := base + (w.fxRng.Float64()*2-1)*spread
		spd := speed * (0.45 + w.fxRng.Float64()*0.75)
		life := 0.15 + w.fxRng.Float64()*0.17
		w.pushParticle(particle{
			pos: pos, vel: vec{math.Cos(ang) * spd, math.Sin(ang) * spd},
			life: life, maxLife: life, color: color, shape: partSpark,
			size: 1.8 + w.fxRng.Float64()*1.1, length: length * (0.55 + w.fxRng.Float64()*0.8),
			drag: 4.6, gravity: 90, tier: tier,
		})
	}
}

// addEmbers adds slow, rising light flecks after a heavy blow or a kill.
func (w *world) addEmbers(pos vec, color fxColor, n int, speed, baseSize float64) {
	w.addEmbersTier(pos, color, n, speed, baseSize, 0)
}

func (w *world) addEmbersTier(pos vec, color fxColor, n int, speed, baseSize float64, tier uint8) {
	for range n {
		ang := w.fxRng.Float64() * 2 * math.Pi
		spd := speed * (0.25 + w.fxRng.Float64()*0.75)
		life := 0.45 + w.fxRng.Float64()*0.45
		w.pushParticle(particle{
			pos: pos, vel: vec{math.Cos(ang) * spd, math.Sin(ang)*spd - 24},
			life: life, maxLife: life, color: color, shape: partEmber,
			size: baseSize * (0.55 + w.fxRng.Float64()*0.7), drag: 1.5, gravity: -18, tier: tier,
		})
	}
}

// addShards throws small tumbling fragments (shield splinters, rock chips, paper).
func (w *world) addShards(pos, dir vec, color fxColor, n int, speed, spread float64, tier uint8) {
	base := math.Atan2(dir.y, dir.x)
	for range n {
		ang := base + (w.fxRng.Float64()*2-1)*spread
		spd := speed * (0.45 + w.fxRng.Float64()*0.65)
		life := 0.26 + w.fxRng.Float64()*0.24
		spin := (w.fxRng.Float64()*2 - 1) * 16
		w.pushParticle(particle{
			pos: pos, vel: vec{math.Cos(ang) * spd, math.Sin(ang) * spd},
			life: life, maxLife: life, color: color, shape: partShard,
			size: 3.2 + w.fxRng.Float64()*2.4, drag: 2.6, gravity: 240,
			rot: w.fxRng.Float64() * math.Pi, spin: spin, tier: tier,
		})
	}
}

func (w *world) addShockwave(pos vec, maxRadius, life float64, color fxColor) {
	// Default full-circle shockwaves (hazards, QTE, shield rings) get tier 2 so
	// ordinary tier-1 ground hit waves can never evict tactical circles.
	w.pushShockwave(shockwave{
		pos: pos, radius: 10, maxRadius: maxRadius, life: life, maxLife: life, color: color, tier: 2,
	})
}

// addPlayerWave emits a player ground perspective wave (broken ellipse) with an
// explicit pool priority so small hits never displace ultimates or QTE rings.
func (w *world) addPlayerWave(pos vec, maxRadius, life float64, color fxColor, ground bool, tier uint8) {
	w.pushShockwave(shockwave{
		pos: pos, radius: 10, maxRadius: maxRadius, life: life, maxLife: life, color: color, ground: ground, tier: tier,
	})
}

func (w *world) pushShockwave(sw shockwave) {
	if len(w.shockwaves) < maxShockwaves {
		w.shockwaves = append(w.shockwaves, sw)
		return
	}
	bestIdx := -1
	for i := range w.shockwaves {
		cand := &w.shockwaves[i]
		if cand.tier <= sw.tier && (bestIdx < 0 || cand.tier < w.shockwaves[bestIdx].tier) {
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return
	}
	copy(w.shockwaves[bestIdx:], w.shockwaves[bestIdx+1:])
	w.shockwaves[maxShockwaves-1] = sw
}

func (w *world) addTrail(pos, dir vec) {
	if len(w.trails) >= maxTrails {
		copy(w.trails, w.trails[1:])
		w.trails = w.trails[:maxTrails-1]
	}
	w.trails = append(w.trails, trailFX{pos: pos, dir: dir, life: 0.22, maxLife: 0.22})
}

func (w *world) addImpact(pos, dir vec, heavy bool, color fxColor) {
	variant, tier := impactNormal, uint8(1)
	if heavy {
		variant, tier = impactHeavy, 2
	}
	w.addImpactStyled(pos, dir, 0, 0, heavy, color, variant, tier)
}

// addImpactStyled adds an impact with explicit shape variant and pool tier.
// Zero size/life fall back to legacy heavy/light dimensions (19/0.16, 32/0.24).
func (w *world) addImpactStyled(pos, dir vec, size, life float64, heavy bool, color fxColor, variant impactKind, tier uint8) {
	if dir = dir.norm(); dir.len() < 1e-9 {
		dir = vec{1, 0}
	}
	if size <= 0 || life <= 0 {
		size, life = 19.0, 0.16
		if heavy {
			size, life = 32.0, 0.24
		}
	}
	im := impactFX{pos: pos, dir: dir, life: life, size: size, color: color, heavy: heavy, variant: variant, tier: tier}
	if len(w.impacts) < maxImpacts {
		w.impacts = append(w.impacts, im)
		return
	}
	bestIdx := -1
	for i := range w.impacts {
		cand := &w.impacts[i]
		if cand.tier <= im.tier && (bestIdx < 0 || cand.tier < w.impacts[bestIdx].tier) {
			bestIdx = i
		}
	}
	if bestIdx < 0 {
		return
	}
	copy(w.impacts[bestIdx:], w.impacts[bestIdx+1:])
	w.impacts[maxImpacts-1] = im
}

func (w *world) addArcGhost(pos, dir vec, step int) {
	if dir = dir.norm(); dir.len() < 1e-9 {
		dir = vec{1, 0}
	}
	if len(w.arcGhosts) >= maxArcGhosts {
		copy(w.arcGhosts, w.arcGhosts[1:])
		w.arcGhosts = w.arcGhosts[:maxArcGhosts-1]
	}
	life := 0.3
	if step == 2 {
		life = 0.38 // blade finisher afterimage lingers slightly longer (still well under 1.5s cap test)
	}
	w.arcGhosts = append(w.arcGhosts, arcGhost{pos: pos, dir: dir, step: step, age: 0, life: life})
}

func (w *world) addBurstFX(pos vec, radius, life float64, color fxColor) {
	// Legacy inference preserved for callers/tests that only pass fxColor (QTE's
	// cyan burst keeps its cyan interlaced seal; gold bursts stay lantern seals).
	st := burstSword
	if color == fxCyan {
		st = burstQTE
	}
	w.addBurstFXStyle(pos, radius, life, color, st)
}

func (w *world) addBurstFXStyle(pos vec, radius, life float64, color fxColor, st burstStyle) {
	if len(w.bursts) >= maxBurstFX {
		copy(w.bursts, w.bursts[1:])
		w.bursts = w.bursts[:maxBurstFX-1]
	}
	w.bursts = append(w.bursts, burstFX{pos: pos, radius: radius, life: life, color: color, style: st})
}

// rotVec rotates a vector by angle radians in screen space (pure math).
func rotVec(v vec, angle float64) vec {
	s, c := math.Sincos(angle)
	return vec{x: v.x*c - v.y*s, y: v.x*s + v.y*c}
}

// emitBodyHitFX is the single presentation entry for body hits. It places sparks
// and bursts at the struck surface (never buried inside the enemy's origin) and
// uses one weapon palette per hit so base and projectile FX no longer stack.
// It never changes hitstop, damage, energy or combat RNG.
func (w *world) emitBodyHitFX(e *enemy, dir vec, fb hitFeedback, isBoss, blocked, bellReduced bool) {
	d := dir.norm()
	if d.len() < 1e-9 {
		d = vec{1, 0}
	}
	contact := e.pos.sub(d.scale(e.radius * 0.65))

	if blocked {
		// Shield deflection: bronze shield arc at the shield face plus two streams
		// of sparks glancing off tangentially; no camera kick and no body embers.
		w.addImpactStyled(contact, d, 34, 0.18, false, fxBronze, impactGuard, 2)
		w.addSparksTier(contact, rotVec(d, 1.05), fxGold, 4, 420, 0.45, 18, 2)
		w.addSparksTier(contact, rotVec(d, -1.05), fxGold, 4, 420, 0.45, 18, 2)
		return
	}

	if bellReduced && fb.fxKind != hitFXGeneric {
		// Bell membrane absorbed 25%: one bronze membrane ripple plus a small
		// weapon-tinted trace acknowledges the reduction without stacking a
		// second full-size body nova, ground wave or camera kick on top.
		w.addImpactStyled(contact, d, 28, 0.22, false, fxBronze, impactBell, 1)
		w.addSparksTier(contact, d, fxBronze, 4, 320, 0.95, 14, 1)
		w.addSparksTier(contact, d, fxGold, 2, 280, 0.8, 12, 1)
		return
	}

	if fb.splashSub {
		// Splash collateral gets a small coloured trace without a second big nova.
		col := fxViolet
		if fb.fxKind == hitFXBlade || fb.fxKind == hitFXGreatsword {
			col = fxGold
		}
		w.addSparksTier(contact, d, col, 3, 250, 0.85, 13, 0)
		return
	}

	// 破影 / 崩山 piercing frontal warden guard: golden shield splinters fly.
	spec := enemySpecFor(e.kind)
	if spec.hasGuard && fb.bypassGuard {
		if w.player.pos.sub(e.pos).norm().dot(e.dir) > 0.35 {
			w.addImpactStyled(contact, d, 38, 0.24, false, fxGold, impactShatter, 2)
			w.addShards(contact, d, fxGold, 6, 330, 1.2, 2)
		}
	}

	fxKind := fb.fxKind
	if fxKind == hitFXGeneric && feedbackIsProc(fb) {
		// Off-screen / AoE rune procs (震锋, 残灯, DoT) never tug the camera or stack big novas.
		w.addSparksTier(contact, d, fxGold, 3, 300, 0.9, 14, 0)
		w.addDirectedParticlesTier(contact, d, fxGold, 2, 150, 0.8, 2.6, 0)
		return
	}

	switch fxKind {
	case hitFXBlade:
		if fb.crit {
			w.critBurstFX(contact, d, 2)
			return
		}
		w.addImpactStyled(contact, d, 24, 0.16, false, fxGold, impactCleave, 1)
		w.addSparksTier(contact, d, fxGold, 5, 440, 0.95, 20, 1)
		w.addDirectedParticlesTier(contact, d, fxGold, 2, 170, 0.6, 2.6, 1)
		w.addKick(d, 1.9)
	case hitFXBladeFinisher:
		if fb.crit {
			w.critBurstFX(contact, d, 3)
			w.addPlayerWave(contact, 66, 0.20, fxGold, true, 2)
			w.addKick(d, 1.9) // keep legacy blade finisher kick (<2 test contract)
			return
		}
		// Visual finisher emphasis WITHOUT heavy=true so legacy blade tests stay green.
		w.addImpactStyled(contact, d, 36, 0.22, false, fxGold, impactCleave, 2)
		w.addSparksTier(contact, d, fxGold, 8, 490, 1.12, 24, 2)
		w.addEmbersTier(contact, fxGold, 2, 95, 2.8, 0)
		w.addPlayerWave(contact, 66, 0.20, fxGold, true, 2)
		w.addKick(d, 1.9)
	case hitFXGreatsword:
		if fb.crit {
			w.critBurstFX(contact, d, 3)
		} else {
			w.addImpactStyled(contact, d, 33, 0.24, true, fxEmberCopper, impactHeavy, 2)
			w.addSparksTier(contact, d, fxGold, 8, 500, 0.95, 25, 2)
			w.addEmbersTier(contact, fxEmberCopper, 3, 95, 3.2, 0)
		}
		w.addPlayerWave(contact, 84, 0.26, fxEmberCopper, true, 2)
		w.addShards(contact, d, fxBronze, 4, 260, 1.1, 1)
		w.addKick(d, 2.6)
	case hitFXBow:
		if fb.crit {
			w.critBurstFX(contact, d, 1)
			return
		}
		w.addImpactStyled(contact, d, 16, 0.12, false, fxJade, impactNormal, 1)
		w.addSparksTier(contact, d, fxJade, 4, 430, 0.75, 15, 1)
		w.addDirectedParticlesTier(contact, d, fxJade, 2, 180, 0.5, 2.2, 1)
	case hitFXCrossbow:
		if fb.crit {
			w.critBurstFX(contact, d, 2)
		} else {
			w.addImpactStyled(contact, d, 28, 0.20, true, fxGold, impactHeavy, 2)
			w.addSparksTier(contact, d, fxGold, 7, 460, 0.85, 22, 2)
		}
		w.addPlayerWave(contact, 48, 0.18, fxGold, true, 2)
		w.addKick(d, 1.2)
	case hitFXStaff:
		if fb.crit {
			w.critBurstFX(contact, d, 1)
		} else {
			w.addImpactStyled(contact, d, 17, 0.14, false, fxViolet, impactNormal, 1)
			w.addSparksTier(contact, d, fxViolet, 4, 350, 0.9, 14, 1)
			w.addSparksTier(contact, d, fxGold, 2, 320, 1.0, 13, 1)
		}
	case hitFXChakramOut, hitFXChakramReturn:
		col := fxGold
		if fxKind == hitFXChakramReturn {
			col = fxMoonSilver
		}
		if fb.crit {
			w.critBurstFX(contact, d, 1)
		} else {
			w.addImpactStyled(contact, d, 17, 0.13, false, col, impactCleave, 1)
			w.addSparksTier(contact, d, col, 4, 380, 0.8, 16, 1)
		}
	case hitFXSunArrow:
		// Piercing sun arrow keeps a bold gold impact on each pierced body but no duplicate stacking.
		w.addSparksTier(contact, d, fxCream, 8, 600, 1.1, 26, 2)
		w.addImpactStyled(contact, d, 32, 0.24, true, fxGold, impactHeavy, 2)
		w.addEmbersTier(contact, fxGold, 4, 110, 3.2, 0)
		w.addPlayerWave(contact, 62, 0.20, fxGold, true, 2)
		w.addKick(d, 1.6)
	case hitFXStarRing:
		if fb.crit {
			w.critBurstFX(contact, d, 2)
		} else {
			w.addImpactStyled(contact, d, 22, 0.18, false, fxViolet, impactNormal, 1)
			w.addSparksTier(contact, d, fxViolet, 4, 420, 0.95, 18, 1)
			w.addSparksTier(contact, d, fxGold, 2, 400, 1.1, 16, 1)
		}
	case hitFXSwordWave:
		w.addImpactStyled(contact, d, 20, 0.15, false, fxGold, impactCleave, 1)
		w.addSparksTier(contact, d, fxGold, 5, 440, 0.85, 20, 1)
		w.addKick(d, 0.9)
	case hitFXStarSplash:
		w.addSparksTier(contact, d, fxGold, 3, 290, 0.9, 13, 0)
	case hitFXStarling:
		// 星璃被动星芒：月光蓝金星屑，带一对小蝶翼形切光（绘制层在 impactNormal 之外的轻蓝星）
		w.addImpactStyled(contact, d, 21, 0.17, false, fxMoonSilver, impactNormal, 1)
		w.addSparksTier(contact, d, fxMoonSilver, 4, 380, 0.95, 16, 1)
		w.addSparksTier(contact, d, fxGold, 2, 340, 1.1, 14, 1)
	case hitFXUltBurst:
		w.addImpactStyled(contact, d, 32, 0.24, true, fxGold, impactHeavy, 3)
		w.addSparksTier(contact, d, fxCream, 7, 540, 0.95, 26, 2)
		w.addEmbersTier(contact, fxGold, 3, 105, 3.2, 0)
	default:
		// Generic direct calls (tests / non-weapon hooks): one clean impact, no duplicate stacks.
		sparkCol := fxGold
		if isBoss {
			sparkCol = fxCream
		}
		if fb.crit {
			w.addImpactStyled(contact, d, 32, 0.22, true, sparkCol, impactCrit, 2)
			w.addSparksTier(contact, d, sparkCol, 9, 540, 1.0, 24, 2)
		} else {
			w.addImpact(e.pos, d, false, sparkCol)
			w.addSparksTier(e.pos, d, sparkCol, 5, 440, 1.0, 21, 1)
			w.addDirectedParticlesTier(e.pos, d, sparkCol, 3, 170, 0.7, 3, 1)
		}
		w.addEmbersTier(contact, sparkCol, 2, 85, 2.8, 0)
		if !fb.noProc {
			w.addKick(d, 1.4)
		}
	}
}

func feedbackIsProc(fb hitFeedback) bool { return fb.noProc && !fb.primary }

func (w *world) critBurstFX(contact, d vec, tier uint8) {
	w.addImpactStyled(contact, d, 34, 0.22, true, fxGold, impactCrit, max(tier, 2))
	w.addSparksTier(contact, d, fxGold, 10, 560, 1.05, 26, 2)
	w.addShards(contact, d, fxGold, 6, 320, 1.3, 1)
	w.addEmbersTier(contact, fxCream, 4, 110, 3.0, 1)
	if tier >= 2 {
		w.addPlayerWave(contact, 58, 0.22, fxGold, true, 2)
	}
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
		if pt.spin != 0 {
			pt.rot += pt.spin * dt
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
