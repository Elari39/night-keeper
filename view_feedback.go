package main

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// -----------------------------------------------------------------------------
// Camera shake decoupled from simulation hitstop (view layer only)
// -----------------------------------------------------------------------------

// stepViewFX advances the continuous presentation clock and the exponential
// shake envelope once per fixed view update. It NEVER mutates w.shake or any
// simulation field, so w.Step hitstop freezes of slashes/impacts stay intact
// while the camera keeps oscillating through the freeze frames.
func (g *nightGame) stepViewFX(inBattle, calm bool) {
	const dt = stepTime
	w := g.w
	g.viewFXTicks++
	if calm {
		// Pause or full-screen modal overlay: freeze phase and quiet the camera fast.
		g.shakeAmp *= math.Exp(-32 * dt)
		g.shakePeak *= math.Exp(-32 * dt)
		if g.shakeAmp < 0.05 {
			g.shakeAmp = 0
		}
		if g.shakePeak < 0.05 {
			g.shakePeak = 0
		}
		g.lastWShake = w.shake
		return
	}
	g.fxClock += min(dt, 0.05)
	if inBattle && w.shake > g.lastWShake+0.05 {
		// Rising edge from a new impact: snap envelope up to the emitted shake.
		g.shakeAmp = max(g.shakeAmp, w.shake)
		g.shakePeak = max(g.shakePeak, w.shake)
	}
	// Exponential envelope: exp(-20t) halves every ~35ms, reaching ~5% in 150ms.
	g.shakeAmp *= math.Exp(-20 * dt)
	g.shakePeak *= math.Exp(-8 * dt)
	if g.shakeAmp < 0.05 {
		g.shakeAmp = 0
	}
	if g.shakePeak < 0.05 {
		g.shakePeak = 0
	}
	g.lastWShake = w.shake
}

// cameraShakeOffset computes the view-only translation for the 1.0x arena layer.
// Waveforms use angular frequencies 94/141/113/153 rad/s (~15–24 Hz), all safely
// below the 30 Hz Nyquist limit at 60 Hz sampling so no alias jitter appears.
// Total offset (including directional kick) is clamped by event tier and scaled
// together with ShakeScale. ReducedFlash and ReducedMotion both disable shake.
func (g *nightGame) cameraShakeOffset() (dx, dy float64) {
	w := g.w
	if g.ui.reduced || g.ui.motionReduced || g.prefs.ShakeScale <= 0 || w.paused ||
		g.settingsOpen || g.recordsOpen || g.combatStatsOpen {
		return 0, 0
	}
	amp, peak := g.shakeAmp, g.shakePeak
	if g.viewFXTicks == 0 {
		// Direct-render fixtures (snapshots/benchmarks) that never stepped Update
		// still honour w.shake deterministically via a fixed clock phase.
		if w.shake > amp {
			amp, peak = w.shake, max(peak, w.shake)
		}
	}
	kx, ky := w.kick.x, w.kick.y
	kickLen := math.Hypot(kx, ky)
	if amp <= 0.05 && kickLen <= 0.05 {
		return 0, 0
	}
	t := g.fxClock
	if g.viewFXTicks == 0 {
		t = w.runTime * 0.55
	}
	sx := 0.62*math.Sin(t*94.0+0.9) + 0.38*math.Sin(t*141.0+1.7)
	sy := 0.62*math.Sin(t*113.0+0.6) + 0.38*math.Sin(t*153.0+3.1)
	scale := g.prefs.ShakeScale
	dx = (sx*amp + kx) * scale
	dy = (sy*amp*0.78 + ky) * scale

	refPeak := peak
	if g.viewFXTicks == 0 {
		refPeak = max(amp, w.shake)
	}
	maxOff := 4.0 // T1 ordinary hits
	if refPeak >= 12 {
		maxOff = 10.0 // ultimates, phase shifts, boss kills
	} else if refPeak >= 4.8 {
		maxOff = 6.0 // heavy blows, crossbow pierce, boss body hits
	}
	maxOff *= scale
	if l := math.Hypot(dx, dy); l > maxOff && l > 1e-9 {
		s := maxOff / l
		dx *= s
		dy *= s
	}
	return dx, dy
}

// -----------------------------------------------------------------------------
// Hero visual anchors and foot-pivot body geometry
// -----------------------------------------------------------------------------

// heroVisualSpec stores measured normalized anchors on the battle sprite canvas
// (u, v in 0..1 of the square canvas, in the UNFLIPPED source orientation).
// Batch B values were measured on current 256px sprites; Batch C re-measures on
// final smooth artwork before use.
type heroVisualSpec struct {
	footV      float64 // normalized foot baseline row (feet land here)
	headTop    float64 // normalized topmost crown/hair ornament row
	handSocket vec     // normalized (u, v) front weapon-hand palm center
	lampPos    vec     // normalized (u, v) identity lamp / star core center
}

// Measured on final Batch C smooth 640 masters (footV = solid sole baseline
// 588/640 = 0.91875; UV anchors verified via 2x labelled measurement cards).
var heroVisualSpecs = [heroCount]heroVisualSpec{
	heroXingli:  {footV: 0.91875, headTop: 0.0813, handSocket: vec{0.776, 0.520}, lampPos: vec{0.425, 0.650}},
	heroFeiyue:  {footV: 0.91875, headTop: 0.0813, handSocket: vec{0.712, 0.558}, lampPos: vec{0.370, 0.624}},
	heroBailu:   {footV: 0.91875, headTop: 0.0828, handSocket: vec{0.678, 0.432}, lampPos: vec{0.280, 0.647}},
	heroQingzhi: {footV: 0.91875, headTop: 0.0813, handSocket: vec{0.738, 0.452}, lampPos: vec{0.573, 0.572}},
}

func heroVisualSpecFor(h heroKind) heroVisualSpec {
	if h < 0 || h >= heroCount {
		return heroVisualSpecs[0]
	}
	return heroVisualSpecs[h]
}

const heroBattleSpriteSize = 106.0

// heroFrame is the computed foot-anchored frame shared by the body sprite,
// dash afterimages, lamp glow and held weapon so they never drift apart.
type heroFrame struct {
	foot    vec     // foot pivot on the ground shadow center (world/screen)
	rect    boxRect // sprite destination rect including bob (before foot transform)
	tiltDeg float64 // clockwise tilt around foot
	scaleY  float64 // vertical squash around foot (1 = none)
	flip    bool    // facing left (FlipX on body)
	hand    vec     // front hand palm in screen space after tilt/scale
	lamp    vec     // lamp core in screen space after tilt/scale
	headTop vec     // topmost ornament point in screen space after tilt/scale
}

// computeHeroFrame maps normalized sprite anchors into screen coordinates by
// applying the exact same transform stack used to draw the body sprite:
// inner foot-pivot rotation(tilt) then outer foot-pivot scaleY(1, scaleY).
func computeHeroFrame(spec heroVisualSpec, at vec, look vec, bobY, tiltDeg, scaleY float64) heroFrame {
	if scaleY <= 0 {
		scaleY = 1
	}
	foot := vec{at.x, at.y + 17.0} // shadow center and depth-sort footY (at.y+17)
	s := heroBattleSpriteSize
	rect := boxRect{x: foot.x - s*0.5, y: foot.y - spec.footV*s + bobY, w: s, h: s}
	f := heroFrame{foot: foot, rect: rect, tiltDeg: tiltDeg, scaleY: scaleY, flip: look.x < -0.1}
	if f.flip {
		look = vec{-look.x, look.y}
	}

	// localOffset returns unflipped canvas UV offset from foot in sprite pixels,
	// mirrored horizontally when facing left, then rotated and scaled around foot.
	localOffset := func(u, v float64) vec {
		lx := (u - 0.5) * s
		if f.flip {
			lx = -lx
		}
		ly := (v-spec.footV)*s + bobY
		rad := tiltDeg * math.Pi / 180
		sn, cs := math.Sincos(rad)
		rx := lx*cs - ly*sn
		ry := lx*sn + ly*cs
		return vec{foot.x + rx, foot.y + ry*scaleY}
	}
	f.hand = localOffset(spec.handSocket.x, spec.handSocket.y)
	f.lamp = localOffset(spec.lampPos.x, spec.lampPos.y)
	f.headTop = localOffset(0.5, spec.headTop)
	return f
}

// heroBodyDrawMatrix applies the outer scaleY around foot (used inside tilt).
func drawHeroSpriteBody(pt *ui.Painter, bm *ui.Bitmap, f heroFrame, opts ui.ImageOptions) {
	if bm == nil {
		return
	}
	drawInner := func() {
		pt.ImageRegion(bm, ui.Rect{}, ur(f.rect.x, f.rect.y, f.rect.w, f.rect.h), opts)
	}
	drawTilted := func() {
		if math.Abs(f.tiltDeg) < 0.01 {
			drawInner()
			return
		}
		pt.Transform(ui.Rotation(float32(f.tiltDeg)), float32(f.foot.x), float32(f.foot.y), drawInner)
	}
	if math.Abs(f.scaleY-1) < 0.001 {
		drawTilted()
		return
	}
	pt.Transform(ui.Scaling(1, float32(f.scaleY)), float32(f.foot.x), float32(f.foot.y), drawTilted)
}

// heroBodyPose computes attack lean and greatsword crouch from simulation
// attack state without advancing or mutating any world value.
// motionScale = 0 under ReducedMotion (no big lunges/leans), 1 normally.
func heroBodyPose(w *world, motionScale float64) (tiltDeg, scaleY float64) {
	scaleY = 1
	if motionScale <= 0 {
		return 0, 1
	}
	p := &w.player
	if p.attackTimer <= 0 || p.attackTotal <= 0 {
		return 0, 1
	}
	weapon := w.loadout.weapon
	if weapon.class() == classSword {
		def := w.scaledSlashDef(p.attackStep)
		dur := max(0.05, def.duration)
		a0, a1 := def.activeStart, def.activeEnd
		if a0 <= 0.001 {
			a0 = dur * 0.17
		}
		if a1 <= a0 {
			a1 = min(dur, a0+dur*0.4)
		}
		curve := 0.0
		switch {
		case p.attackElapsed < a0:
			// Windup pulls into stance (0.35 -> 1.0 as it approaches active start).
			u := clamp01(p.attackElapsed / a0)
			curve = 0.35 + 0.65*u*u
		case p.attackElapsed <= a1:
			curve = 1
		default:
			// Recovery eases back to neutral.
			u := clamp01((p.attackElapsed - a1) / max(0.03, dur-a1))
			curve = (1 - u) * (1 - u)
		}
		mag := 10.0
		if weapon == weaponGreatsword {
			mag = 14.0
			// Heavy windup crouch (scaleY 0.98 around the foot pivot).
			if p.attackElapsed < a0 {
				scaleY = 1 - 0.02*clamp01(p.attackElapsed/a0)*motionScale
			}
		}
		// Forward lean direction follows horizontal attackDir.x (plan: drop minus).
		return p.attackDir.x * mag * curve * motionScale, scaleY
	}
	// Ranged weapons: subtle lean only, peaking around windup release.
	windup := weaponWindup(weapon) * w.stats().primaryCadenceMul
	dur := max(windup+0.05, p.attackTotal)
	curve := 0.0
	if p.attackElapsed < windup && windup > 0.001 {
		curve = 0.5 * clamp01(p.attackElapsed/windup)
	} else {
		u := clamp01((p.attackElapsed - windup) / max(0.03, dur-windup))
		curve = (1 - u) * (1 - u)
	}
	mag := 4.0
	if weapon == weaponStaff || weapon == weaponChakram {
		mag = 5.0
	}
	return p.attackDir.x * mag * curve * motionScale, 1
}

// -----------------------------------------------------------------------------
// Held weapon pose curves and bitmap renderer (draws nothing until weaponArt set)
// -----------------------------------------------------------------------------

type weaponPose struct {
	angleDeg   float64 // offset relative to aim direction (deg, clockwise)
	offsetX    float64 // local forward offset along aim (negative = recoil)
	offsetY    float64 // local perpendicular offset
	stringPull float64 // bow draw distance in logical px
	chargeGlow float64 // 0..1 charge aura strength (steady when reduced)
	hide       bool    // weapon currently thrown (chakram in flight)
}

func smoothStep01(t float64) float64 {
	t = clamp01(t)
	return t * t * (3 - 2*t)
}

func easeOutCubic01(t float64) float64 {
	t = clamp01(t)
	u := 1 - t
	return 1 - u*u*u
}

func lerpDeg(a, b, t float64) float64 { return a + (b-a)*t }

// heldWeaponPose implements the six-weapon pose curves from the plan using
// scaled timing (elapsed/total/windup in simulation seconds). Pure function.
func heldWeaponPose(weapon weaponKind, step int, elapsed, total, windup float64, reduced bool) weaponPose {
	pose := weaponPose{}
	segLerp := func(t, t0, t1, a, b float64) float64 {
		if t <= t0 {
			return a
		}
		if t >= t1 {
			return b
		}
		u := smoothStep01((t - t0) / max(1e-4, t1-t0))
		return lerpDeg(a, b, u)
	}
	switch weapon {
	case weaponBlade:
		if step < 0 {
			step = 0
		}
		def := slashDefs[step%len(slashDefs)]
		// Map elapsed back to base slash seconds so cadence scaling stays exact.
		// Strike windows run activeStart..activeEnd (0.05..0.16) so the blade lands
		// on the edge of the combat sector (halfArc = 65 deg) exactly with hit frames.
		baseT := elapsed * (def.duration / max(0.05, total))
		pose.angleDeg = 15
		switch step % 3 {
		case 0:
			if baseT < 0.05 {
				pose.angleDeg = segLerp(baseT, 0, 0.05, 15, -90)
			} else if baseT < 0.16 {
				pose.angleDeg = segLerp(baseT, 0.05, 0.16, -90, 65)
			} else {
				pose.angleDeg = segLerp(baseT, 0.16, def.duration, 65, 15)
			}
		case 1:
			if baseT < 0.05 {
				pose.angleDeg = segLerp(baseT, 0, 0.05, 15, 85)
			} else if baseT < 0.16 {
				pose.angleDeg = segLerp(baseT, 0.05, 0.16, 85, -65)
			} else {
				pose.angleDeg = segLerp(baseT, 0.16, def.duration, -65, 15)
			}
		default:
			if baseT < 0.08 {
				pose.angleDeg = segLerp(baseT, 0, 0.08, 15, -120)
			} else if baseT < 0.20 {
				pose.angleDeg = segLerp(baseT, 0.08, 0.20, -120, 150)
			} else {
				pose.angleDeg = segLerp(baseT, 0.20, def.duration, 150, 15)
			}
		}
	case weaponGreatsword:
		if step < 0 {
			step = 0
		}
		def := greatswordSlashDefs[step%len(greatswordSlashDefs)]
		baseT := elapsed * (def.duration / max(0.05, total))
		pose.angleDeg = 32
		if step%2 == 0 {
			if baseT < 0.10 {
				pose.angleDeg = segLerp(baseT, 0, 0.10, 32, -135)
			} else if baseT < 0.19 {
				// Heavy slam: first part covers most of the arc quickly.
				u := easeOutCubic01((baseT - 0.10) / 0.09)
				pose.angleDeg = lerpDeg(-135, 45, u)
			} else {
				pose.angleDeg = segLerp(baseT, 0.19, def.duration, 45, 32)
			}
		} else {
			if baseT < 0.14 {
				pose.angleDeg = segLerp(baseT, 0, 0.14, 32, -150)
			} else if baseT < 0.26 {
				u := easeOutCubic01((baseT - 0.14) / 0.12)
				pose.angleDeg = lerpDeg(-150, 70, u)
			} else {
				pose.angleDeg = segLerp(baseT, 0.26, def.duration, 70, 32)
			}
		}
	case weaponBow:
		pose.angleDeg = 0
		if elapsed < windup && windup > 0 {
			pose.stringPull = 10 * clamp01(elapsed/windup)
		} else {
			// String snaps back on release; brief wind-feather shimmer tracked via chargeGlow.
			tSince := elapsed - windup
			if tSince < 0.12 {
				pose.chargeGlow = 1 - clamp01(tSince/0.12)
			}
		}
	case weaponCrossbow:
		if elapsed < windup && windup > 0 {
			u := clamp01(elapsed / windup)
			pose.angleDeg = lerpDeg(-6, 0, u)
			pose.chargeGlow = u
		} else {
			pose.angleDeg = 0
			tSince := elapsed - windup
			if tSince >= 0 && tSince < 0.14 && !reduced {
				// Damped recoil on weapon only (never pushes body or camera).
				pose.offsetX = -5 * math.Exp(-18*tSince) * math.Cos(26*tSince)
			}
		}
	case weaponStaff:
		pose.angleDeg = 10
		if elapsed < windup && windup > 0 {
			pose.chargeGlow = clamp01(elapsed / windup)
		} else {
			tSince := elapsed - windup
			if tSince < 0.14 {
				pose.chargeGlow = max(0, 1-tSince/0.14) * 0.5
				if !reduced {
					pose.offsetX = -3 * math.Exp(-20*tSince) * math.Cos(24*tSince)
				}
			}
		}
	case weaponChakram:
		pose.angleDeg = 0
		if elapsed < windup && windup > 0 {
			pose.angleDeg = lerpDeg(0, 25, smoothStep01(elapsed/windup))
			pose.chargeGlow = clamp01(elapsed / windup)
		}
	}
	return pose
}

// drawHeldWeapon draws the held weapon sprite around the hand socket with
// FlipY mirroring so the blade back stays upward on both facings. scale=1 is the
// 106px battle sprite; scale=188/heroBattleSpriteSize matches the 188px setup
// portrait frame. It draws nothing when weaponArt is nil or hidden (never a
// placeholder shape).
func (g *nightGame) drawHeldWeapon(pt *ui.Painter, weapon weaponKind, pose weaponPose, hand, aimDir vec, hideHeld bool, reduced bool, scale float64) {
	if pose.hide || hideHeld || g.art == nil || weapon < 0 || weapon >= weaponCount {
		return
	}
	bm := g.art.weaponArt[weapon]
	if bm == nil {
		return
	}
	if scale <= 0 {
		scale = 1
	}
	flipLeft := aimDir.x < -0.1
	rad := weaponScreenAngle(pose, aimDir)
	totalDeg := rad * 180 / math.Pi

	// Rotate local offset (offsetX forward, offsetY perpendicular) by totalDeg.
	sn, cs := math.Sincos(rad)
	wx := hand.x + (pose.offsetX*cs-pose.offsetY*sn)*scale
	wy := hand.y + (pose.offsetX*sn+pose.offsetY*cs)*scale

	// Span on the 256 weapon canvas (measured by process_pixel.py) and desired
	// on-screen span in logical pixels so blade/bow/staff lengths match the plan.
	sz := heldWeaponBoxSize(weapon, scale)
	opts := ui.ImageOptions{FlipY: flipLeft}
	rect := ur(wx-sz*0.5, wy-sz*0.5, sz, sz)
	// Weapon axis angle on screen: when mirrored via relDeg and FlipY, rotate
	// along the mirrored direction so grip points forward from palm.
	pt.Transform(ui.Rotation(float32(totalDeg)), float32(wx), float32(wy), func() {
		pt.ImageRegion(bm, ui.Rect{}, rect, opts)
	})
	// Subtle charge aura on staff star crystal / crossbow muzzle while winding up
	// (only once real weapon art exists; skipped under reduced effects).
	if pose.chargeGlow > 0.05 && !reduced && (weapon == weaponStaff || weapon == weaponCrossbow) {
		reach := sz * 0.30
		if weapon == weaponStaff {
			reach = sz * 0.34
			glow(pt, wx+cs*reach, wy+sn*reach, (12+16*pose.chargeGlow)*scale, cViolet, float32(0.18+0.25*pose.chargeGlow))
			glow(pt, wx+cs*reach, wy+sn*reach, (6+7*pose.chargeGlow)*scale, ui.RGB(255, 217, 138), float32(0.22+0.25*pose.chargeGlow))
		} else {
			glow(pt, wx+cs*reach, wy+sn*reach, (10+8*pose.chargeGlow)*scale, cGold, float32(0.14+0.2*pose.chargeGlow))
		}
	}
}

// weaponScreenAngle returns the exact on-screen axis angle (radians, y-down
// clockwise from +X) of the held weapon for pose and aimDir. Shared by
// drawHeldWeapon and drawSlashArc so the slash trail always leads from the blade.
func weaponScreenAngle(pose weaponPose, aimDir vec) float64 {
	if aimDir.len() < 1e-6 {
		aimDir = vec{1, 0}
	}
	aimDeg := math.Atan2(aimDir.y, aimDir.x) * 180 / math.Pi
	relDeg := pose.angleDeg
	if aimDir.x < -0.1 {
		relDeg = -relDeg
	}
	return (aimDeg + relDeg) * math.Pi / 180
}

// heldWeaponSpanPairs: [measured span on 256 canvas (px from batch_c_meta.json), desired on-screen span].
var heldWeaponSpanPairs = [weaponCount][2]float64{
	weaponBlade:      {128, 52},
	weaponGreatsword: {132, 68},
	weaponBow:        {196, 56},
	weaponCrossbow:   {170, 48},
	weaponStaff:      {156, 62},
	weaponChakram:    {156, 30},
}

func heldWeaponSpanSpec(weapon weaponKind) (spanPx, dispSpan float64) {
	if weapon < 0 || weapon >= weaponCount {
		return 176, 52
	}
	return heldWeaponSpanPairs[weapon][0], heldWeaponSpanPairs[weapon][1]
}

func heldWeaponBoxSize(weapon weaponKind, scale float64) float64 {
	if scale <= 0 {
		scale = 1
	}
	spanPx, dispSpan := heldWeaponSpanSpec(weapon)
	sz := dispSpan * 256.0 / max(1, spanPx) * scale
	if sz <= 0 {
		sz = 56
	}
	return sz
}

// heldWeaponTipForwardCanvas: measured blade/tip reach in px from grip (128,128)
// along +X on the 256 weapon canvas (batch_c_meta.json tipForwardPx).
var heldWeaponTipForwardCanvas = [weaponCount]float64{
	weaponBlade:      112,
	weaponGreatsword: 115,
	weaponBow:        0,
	weaponCrossbow:   110,
	weaponStaff:      112,
	weaponChakram:    78,
}

// heldWeaponTipDist returns the on-screen distance from grip center to blade tip
// along the weapon axis for the given pose and scale.
func heldWeaponTipDist(weapon weaponKind, scale float64) float64 {
	if weapon < 0 || weapon >= weaponCount {
		return 45
	}
	return heldWeaponTipForwardCanvas[weapon] * (heldWeaponBoxSize(weapon, scale) / 256.0)
}

// heldWeaponStrikeStartElapsed maps slashDef.activeStart (base seconds) back to
// cadence-scaled elapsed seconds used by heldWeaponPose. Exact inverse of baseT.
func heldWeaponStrikeStartElapsed(weapon weaponKind, step int, total float64) float64 {
	var baseDur, activeStart float64
	switch weapon {
	case weaponBlade:
		idx := ((step % 3) + 3) % 3
		baseDur, activeStart = slashDefs[idx].duration, slashDefs[idx].activeStart
	case weaponGreatsword:
		idx := ((step % 2) + 2) % 2
		baseDur, activeStart = greatswordSlashDefs[idx].duration, greatswordSlashDefs[idx].activeStart
	default:
		return 0
	}
	if baseDur <= 0 || total <= 0 {
		return activeStart
	}
	return activeStart * (total / baseDur)
}

// chakramHeldVisible reports whether the thrown chakram has returned or is no
// longer in flight so the held disc can reappear (read-only check on world).
func chakramHeldVisible(w *world) bool {
	inFlight := 0
	returningNear := 0
	for i := range w.projectiles {
		pr := &w.projectiles[i]
		if pr.friendly && pr.shape == projChakram && pr.life > 0 {
			inFlight++
			if pr.returning && pr.pos.sub(w.player.pos).len() <= 70 {
				returningNear++
			}
		}
	}
	if inFlight == 0 {
		return true
	}
	// When every remaining chakram is returning close to the keeper, show hand disc.
	return returningNear == inFlight
}

// -----------------------------------------------------------------------------
// Enemy foot anchor helpers (measured solid content bottom per kind)
// -----------------------------------------------------------------------------

// enemyFootV is the normalized content bottom row measured on each enemy PNG.
func enemyFootV(k enemyKind) float64 {
	switch k {
	case kindMist:
		return 0.9766
	case kindMoth:
		return 0.8516
	case kindStone:
		return 0.9336
	case kindCrow:
		return 0.9219
	case kindImp, kindBellPriest, kindCandlePuppet, kindPaper, kindPaperlet, kindWarden, kindXuanming:
		return 0.9453
	case kindTideWarden:
		return 0.9453 // measured on tide_warden.png: bottom solid row 362, (362+1)/384 = 0.94531
	case kindBoss:
		return 0.9766
	default:
		return 0.9453
	}
}

// enemyHoverLift lifts flying/wisp bottoms slightly above their ground shadow
// so flyers hover over the floor instead of standing on it.
func enemyHoverLift(e *enemy) float64 {
	switch e.kind {
	case kindMoth, kindCrow:
		return e.radius * 0.25
	case kindMist:
		return e.radius * 0.15
	default:
		return 0
	}
}

// enemyWhiteBitmap returns the cached white silhouette for an enemy kind.
func (g *nightGame) enemyWhiteBitmap(e *enemy) *ui.Bitmap {
	if g.art == nil || e.kind < 0 || e.kind >= enemyKindCount {
		return nil
	}
	return g.art.enemyWhite[e.kind]
}

// heroWhiteBitmap returns the cached white silhouette for a hero.
func (g *nightGame) heroWhiteBitmap(h heroKind) *ui.Bitmap {
	if g.art == nil || h < 0 || h >= heroCount {
		return nil
	}
	return g.art.heroWhite[h]
}

// enemyFlashAlpha converts the world flash timer into a crisp white-silhouette
// alpha with a short hard-hold head and linear decay tail; reduced-flashing
// clamps the alpha low so repeated hits never strobe.
func enemyFlashAlpha(e *enemy, reduced bool) float64 {
	if e.flash <= 0 {
		return 0
	}
	maxDur := e.flashMax
	if maxDur <= 0.01 {
		maxDur = 0.12 // fallback for manual fixture assignment of e.flash
	}
	frac := clamp01(e.flash / maxDur)
	peak := 0.80
	if maxDur >= 0.125 {
		peak = 1.0
	} else if maxDur >= 0.108 {
		peak = 0.88
	}
	a := peak
	if frac < 0.78 {
		a = peak * (frac / 0.78)
	}
	if reduced {
		a = min(a, 0.20)
	}
	return a
}
