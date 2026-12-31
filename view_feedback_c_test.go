package main

import (
	"bytes"
	"image"
	"image/draw"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestBatchCSmoothAssetsAndMascotContract locks the Q2 smooth cel-shaded asset
// tiers, portrait/avatar accessors, two-line passive descriptions, hero accent
// separation and the fixed Xingli title-screen mascot rule.
func TestBatchCSmoothAssetsAndMascotContract(t *testing.T) {
	art := mustArt(t)

	seenPortrait := map[*ui.Bitmap]bool{}
	seenAvatar := map[*ui.Bitmap]bool{}
	seenAccent := map[[3]uint8]bool{}
	for h := heroKind(0); h < heroCount; h++ {
		g := newNightGame(art, false, 91)
		p := g.heroPortrait(h)
		av := g.heroAvatar(h)
		if p == nil || av == nil || p != art.uiHeroes[h] || av != art.avatars[h] {
			t.Fatalf("hero %d portrait/avatar accessor did not resolve dedicated tiers", h)
		}
		if pw, ph := p.Size(); pw != 640 || ph != 640 {
			t.Fatalf("hero %d ui portrait size = %dx%d, want 640x640", h, pw, ph)
		}
		if aw, ah := av.Size(); aw != 192 || ah != 192 {
			t.Fatalf("hero %d avatar size = %dx%d, want 192x192", h, aw, ah)
		}
		if seenPortrait[p] || seenAvatar[av] {
			t.Fatalf("hero %d shares portrait or avatar bitmap with another hero", h)
		}
		seenPortrait[p], seenAvatar[av] = true, true

		ha := heroAccent(h)
		key := [3]uint8{ha.R, ha.G, ha.B}
		if seenAccent[key] {
			t.Fatalf("hero %d accent collides with another hero: %v", h, ha)
		}
		seenAccent[key] = true

		def := heroDefs[h]
		if strings.Contains(def.desc, "外观") {
			t.Errorf("hero %d desc still contains appearance prefix: %q", h, def.desc)
		}
		if !strings.Contains(def.desc, "\n") {
			t.Errorf("hero %d desc lacks explicit two-line break: %q", h, def.desc)
		}
	}
	if art.uiHeroes[heroXingli] != art.uiXingli {
		t.Fatal("uiHeroes[xingli] must reference the shared uiXingli master")
	}
	for wk := weaponKind(0); wk < weaponCount; wk++ {
		bm := art.weaponArt[wk]
		if bm == nil {
			t.Fatalf("weaponArt[%d] is nil after Batch C install", wk)
		}
		if w, h := bm.Size(); w != 256 || h != 256 {
			t.Fatalf("weaponArt[%d] size = %dx%d, want 256x256", wk, w, h)
		}
	}

	// Title screen mascot must be fixed Xingli regardless of selected hero/weapon.
	frames := make([]*image.RGBA, 0, 2)
	for _, hk := range []heroKind{heroFeiyue, heroQingzhi} {
		g2 := newNightGame(art, false, 42)
		g2.steps = 42
		g2.w.loadout.hero = hk
		g2.w.loadout.weapon = weaponCrossbow
		g2.ui.settle(g2.w)
		frames = append(frames, renderGameFrame(t, g2))
	}
	if !bytes.Equal(frames[0].Pix, frames[1].Pix) {
		t.Fatal("title screen mascot changed when loadout hero/weapon changed")
	}
}

// TestBatchCHeldWeaponCombosAndHide verifies all 24 hero×weapon pairs render real
// weapon pixels anchored around the palm socket (both facings) and never draw
// when hidden/thrown.
func TestBatchCHeldWeaponCombosAndHide(t *testing.T) {
	for h := heroKind(0); h < heroCount; h++ {
		for wk := weaponKind(0); wk < weaponCount; wk++ {
			g := battleArtFixture(t, h, wk, 1)
			realArt := g.art
			artNoWeapon := *realArt
			artNoWeapon.weaponArt[wk] = nil

			for _, dir := range []vec{{1, 0}, {-1, 0}} {
				w := g.w
				w.player.pos = vec{640, 420}
				w.player.prev = w.player.pos
				w.player.facing = dir
				w.player.attackDir = dir
				w.player.attackTimer = 0
				w.player.attackElapsed = 0

				g.art = &artNoWeapon
				bodyOnly := renderEffectCanvas(t, func(pt *ui.Painter) {
					pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGB(24, 28, 44), 0)
					g.drawKeeper(pt, 1)
				})
				g.art = realArt
				full := renderEffectCanvas(t, func(pt *ui.Painter) {
					pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGB(24, 28, 44), 0)
					g.drawKeeper(pt, 1)
				})

				spec := heroVisualSpecFor(h)
				f := computeHeroFrame(spec, w.player.pos, dir, 0, 0, 1)
				minX, minY, maxX, maxY := changedBounds(full, bodyOnly)
				if maxX < 0 {
					t.Fatalf("hero %d weapon %d dir %v drew zero pixels", h, wk, dir)
				}
				cx, cy := float64(minX+maxX)*0.5, float64(minY+maxY)*0.5
				_, dispSpan := heldWeaponSpanSpec(wk)
				limit := dispSpan*0.75 + 14
				if math.Hypot(cx-f.hand.x, cy-f.hand.y) > limit {
					t.Fatalf("hero %d weapon %d dir %v diff center (%.1f,%.1f) too far from hand (%.1f,%.1f)",
						h, wk, dir, cx, cy, f.hand.x, f.hand.y)
				}

				// hideHeld must suppress the weapon completely.
				hidden := renderEffectCanvas(t, func(pt *ui.Painter) {
					pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGB(24, 28, 44), 0)
					g.drawHeldWeapon(pt, wk, weaponPose{}, f.hand, dir, true, true, 1)
				})
				blank := renderEffectCanvas(t, func(pt *ui.Painter) {
					pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGB(24, 28, 44), 0)
				})
				if !bytes.Equal(hidden.Pix, blank.Pix) {
					t.Fatalf("weapon %d drew pixels while hideHeld=true", wk)
				}
			}
		}
	}
}

// TestBatchCSetupPortraitWeaponAndDesc verifies the setup column draws the
// selected weapon on the portrait hand within the portrait frame and that all
// four two-line passive descriptions wrap within the 2-line cap.
func TestBatchCSetupPortraitWeaponAndDesc(t *testing.T) {
	for h := heroKind(0); h < heroCount; h++ {
		g := newNightGame(mustArt(t), false, 33)
		w := g.w
		w.EnterSetup()
		w.loadout.hero = h
		w.loadout.weapon = weaponStaff
		g.ui.settle(w)

		realArt := g.art
		artNoWeapon := *realArt
		for i := range artNoWeapon.weaponArt {
			artNoWeapon.weaponArt[i] = nil
		}
		g.art = &artNoWeapon
		without := renderEffectCanvas(t, func(pt *ui.Painter) {
			pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGB(20, 22, 34), 0)
			g.drawSetupHeroColumn(pt, boxRect{x: 40, y: 96, w: 340, h: 560}, 0)
		})
		g.art = realArt
		with := renderEffectCanvas(t, func(pt *ui.Painter) {
			pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGB(20, 22, 34), 0)
			g.drawSetupHeroColumn(pt, boxRect{x: 40, y: 96, w: 340, h: 560}, 0)
		})
		minX, minY, maxX, maxY := changedBounds(with, without)
		if maxX < 0 {
			t.Fatalf("hero %d setup portrait held weapon produced no pixel change", h)
		}
		// Long weapons may extend past the 188px portrait box into open arch space,
		// but must never touch the header rule (y=133), name label (y=343) or panel edges (52..376).
		if minX < 54 || maxX > 374 || minY < 136 || maxY > 338 {
			t.Fatalf("hero %d setup weapon diff escaped safe portrait band: (%d,%d)-(%d,%d)", h, minX, minY, maxX, maxY)
		}

		ptLines := 0
		renderEffectCanvas(t, func(pt *ui.Painter) {
			ptLines = len(wrapCJK(pt, heroDefs[h].desc, 15, 500, 326))
		})
		if ptLines < 1 || ptLines > 2 {
			t.Errorf("hero %d desc wraps to %d lines (want 1..2): %q", h, ptLines, heroDefs[h].desc)
		}
	}
}

// TestBatchCVisualReviewSheets renders Batch C contact sheets into
// NIGHTKEEPER_SNAPSHOT_DIR for ViewImage manual review (never docs/preview).
func TestBatchCVisualReviewSheets(t *testing.T) {
	if os.Getenv("NIGHTKEEPER_SNAPSHOT_DIR") == "" {
		t.Skip("set NIGHTKEEPER_SNAPSHOT_DIR to render Batch C review sheets")
	}

	// 1. 4 heroes × 6 weapons idle battle matrix on dark cells.
	g := battleArtFixture(t, heroXingli, weaponBlade, 1)
	heroes := []heroKind{heroXingli, heroFeiyue, heroBailu, heroQingzhi}
	weapons := []weaponKind{weaponBlade, weaponGreatsword, weaponBow, weaponCrossbow, weaponStaff, weaponChakram}
	const cellW, cellH = 205.0, 170.0
	mat := renderEffectCanvas(t, func(pt *ui.Painter) {
		pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGB(36, 40, 56), 0)
		for row, h := range heroes {
			for col, wk := range weapons {
				x0 := float64(col) * cellW
				y0 := float64(row)*cellH + 12
				pt.Fill(ur(x0+6, y0, cellW-12, cellH-12), ui.RGBA(24, 28, 44, 0.88), 8)
				g.w.loadout.hero = h
				g.w.loadout.weapon = wk
				g.w.player.pos = vec{x0 + cellW*0.5, y0 + 96}
				g.w.player.prev = g.w.player.pos
				g.w.player.facing = vec{1, 0}
				g.w.player.attackDir = vec{1, 0}
				g.w.player.attackTimer = 0
				drawFootShadow(pt, g.w.player.pos.x, g.w.player.pos.y+17, 38, 0.6)
				g.drawKeeper(pt, 1)
				labelMid(pt, x0+cellW*0.5, y0+cellH-14, ui.Span{
					Text: heroDefs[h].name + "·" + weaponDefs[wk].name, Size: 12, Weight: 600, Color: uiPaper, Font: fontSans,
				})
			}
		}
	})
	writeFramePNG(t, mat, "fx_c_hero_weapon_matrix.png")

	// 2. Six weapons: idle right / active right (with slash arc) / active left (mirror).
	swing := renderEffectCanvas(t, func(pt *ui.Painter) {
		pt.Fill(ur(0, 0, canvasW, canvasH), ui.RGB(32, 36, 52), 0)
		colW := 205.0
		for col, wk := range weapons {
			g.w.loadout.weapon = wk
			g.w.loadout.hero = []heroKind{heroXingli, heroBailu, heroFeiyue, heroQingzhi, heroXingli, heroFeiyue}[col]
			windup := weaponWindup(wk)
			for row := range 3 {
				x := float64(col)*colW + colW*0.5
				y := 140 + float64(row)*196
				dir := vec{1, 0}
				p := &g.w.player
				p.pos, p.prev, p.facing = vec{x, y}, vec{x, y}, dir
				p.attackDir = dir
				p.attackStep = 0
				p.attackTotal = 0.32
				p.attackTimer = 0
				p.attackElapsed = 0
				if row >= 1 {
					switch wk {
					case weaponBlade:
						p.attackStep = row - 1 // row1: step0, row2: step1
						def := g.w.scaledSlashDef(p.attackStep)
						p.attackElapsed = (def.activeStart + def.activeEnd) * 0.5
						p.attackTotal = def.duration
						p.attackTimer = def.duration - p.attackElapsed
					case weaponGreatsword:
						p.attackStep = 0
						def := g.w.scaledSlashDef(0)
						p.attackElapsed = def.activeStart + 0.03
						p.attackTotal = def.duration
						p.attackTimer = def.duration - p.attackElapsed
					case weaponBow, weaponCrossbow:
						p.attackElapsed = windup + 0.03
						p.attackTotal = windup + 0.18
						p.attackTimer = p.attackTotal - p.attackElapsed
					case weaponStaff, weaponChakram:
						p.attackElapsed = windup * 0.75
						p.attackTotal = windup + 0.15
						p.attackTimer = p.attackTotal - p.attackElapsed
					}
				}
				if row == 2 {
					dir = vec{-1, 0}
					p.facing, p.attackDir = dir, dir
				}
				labelMid(pt, x, y-98, ui.Span{Text: weaponDefs[wk].name, Size: 13, Weight: 700, Color: cGold, Font: fontSans})
				drawFootShadow(pt, x, y+17, 38, 0.6)
				g.drawKeeper(pt, 1)
				if wk == weaponBlade || wk == weaponGreatsword {
					g.drawSlashArc(pt, 1)
				}
			}
		}
	})
	writeFramePNG(t, swing, "fx_c_weapon_swing_and_mirror.png")

	// 3. Setup screen left column + HUD avatar for all four heroes with distinct weapons.
	setupSheet := image.NewRGBA(image.Rect(0, 0, 4*390, 720))
	hudSetupPairs := [][2]int{{int(heroXingli), int(weaponBlade)}, {int(heroFeiyue), int(weaponBow)}, {int(heroBailu), int(weaponGreatsword)}, {int(heroQingzhi), int(weaponCrossbow)}}
	for i, pair := range hudSetupPairs {
		sg := newNightGame(mustArt(t), false, 55)
		sg.w.EnterSetup()
		sg.w.loadout.hero = heroKind(pair[0])
		sg.w.loadout.weapon = weaponKind(pair[1])
		sg.w.loadout.skills = []upgradeKind{upEdge, upCrit, upSlow, upMove}
		sg.steps = 80
		sg.ui.settle(sg.w)
		setupFull := renderGameFrame(t, sg)
		draw.Draw(setupSheet, image.Rect(i*390, 0, (i+1)*390, 590), setupFull, image.Pt(20, 80), draw.Src)

		// HUD top-left avatar panel from a battle frame with the same hero.
		bg := battleArtFixture(t, heroKind(pair[0]), weaponKind(pair[1]), 1)
		hudFull := renderGameFrame(t, bg)
		draw.Draw(setupSheet, image.Rect(i*390+6, 604, i*390+390, 710), hudFull, image.Pt(0, 0), draw.Src)
	}
	writeFramePNG(t, setupSheet, "fx_c_setup_columns_and_hud.png")
}

// TestBatchCSlashCrescentHugsBlade locks the geometric contract between the
// held weapon blade and drawSlashArc: no windup trail, needle tail at the past
// blade tip, thick leading lip wrapping the current blade tip (zero detachment
// gap), nothing shooting ahead of the blade, and left/right mirror symmetry.
func TestBatchCSlashCrescentHugsBlade(t *testing.T) {
	// Pure radius profile contract.
	const tipDist = 45.0
	if rIn, rOut := swingRibbonRadii(0, tipDist, 22); math.Abs(rIn-tipDist) > 1e-9 || math.Abs(rOut-tipDist) > 1e-9 {
		t.Fatalf("tail radii not collapsed on past tip: rIn=%v rOut=%v tip=%v", rIn, rOut, tipDist)
	}
	if rIn, rOut := swingRibbonRadii(1, tipDist, 22); !(rIn < tipDist && tipDist < rOut) {
		t.Fatalf("leading lip does not straddle steel tip: rIn=%v rOut=%v tip=%v", rIn, rOut, tipDist)
	}
	// Strike start inverse consistency with heldWeaponPose baseT.
	for _, wk := range []weaponKind{weaponBlade, weaponGreatsword} {
		for _, total := range []float64{0.30, 0.48, 0.42} {
			e0 := heldWeaponStrikeStartElapsed(wk, 0, total)
			if math.Abs(e0) < 1e-9 {
				t.Fatal("strike start elapsed is zero")
			}
			// Verify pose at e0 matches strike-start angle (blade -90, GS -135).
			p := heldWeaponPose(wk, 0, e0, total, 0, false)
			if math.Abs(p.angleDeg-wantAngleStart(wk)) > 1e-6 {
				t.Fatalf("strike start inverse mismatch weapon=%v e0=%v angle=%v want %v", wk, e0, p.angleDeg, wantAngleStart(wk))
			}
		}
	}

	blankCanvas := renderEffectCanvas(t, func(*ui.Painter) {})

	// Render-only crescent checks across steps and facings.
	for _, wk := range []weaponKind{weaponBlade, weaponGreatsword} {
		maxStep := 3
		if wk == weaponGreatsword {
			maxStep = 2
		}
		for step := 0; step < maxStep; step++ {
			for _, aimX := range []float64{1, -1} {
				g := battleArtFixture(t, heroXingli, wk, 1)
				w := g.w
				p := &w.player
				p.pos = vec{640, 400}
				p.prev = p.pos
				p.facing = vec{aimX, 0}
				p.attackDir = vec{aimX, 0}
				p.attackStep = step

				def := w.scaledSlashDef(step)
				// 1) Windup draws nothing.
				p.attackElapsed = 0.02
				p.attackTotal = def.duration
				p.attackTimer = def.duration - p.attackElapsed
				windupImg := renderEffectCanvas(t, func(pt *ui.Painter) { g.drawSlashArc(pt, 1) })
				if _, _, maxX, _ := changedBounds(windupImg, blankCanvas); maxX >= 0 {
					t.Fatalf("weapon %d step %d drew slash trail during windup", wk, step)
				}

				// 2) Active strike: blade tip sits inside the leading crescent lip.
				p.attackElapsed = (def.activeStart + def.activeEnd) * 0.5
				p.attackTotal = def.duration
				p.attackTimer = def.duration - p.attackElapsed
				at := p.pos
				look := p.attackDir
				windup := weaponWindup(wk) * w.stats().primaryCadenceMul
				curPose := heldWeaponPose(wk, step, p.attackElapsed, p.attackTotal, windup, false)
				lead := weaponScreenAngle(curPose, look)
				tipD := heldWeaponTipDist(wk, 1)
				geom := g.keeperFrameFor(at, look)
				tipX := geom.hand.x + math.Cos(lead)*tipD
				tipY := geom.hand.y + math.Sin(lead)*tipD

				slashImg := renderEffectCanvas(t, func(pt *ui.Painter) { g.drawSlashArc(pt, 1) })
				differsAt := func(x, y int) bool {
					return slashImg.RGBAAt(x, y) != blankCanvas.RGBAAt(x, y)
				}
				touch := 0
				for dy := -5; dy <= 5; dy++ {
					for dx := -5; dx <= 5; dx++ {
						if math.Hypot(float64(dx), float64(dy)) > 5 {
							continue
						}
						if differsAt(int(math.Round(tipX))+dx, int(math.Round(tipY))+dy) {
							touch++
						}
					}
				}
				if touch < 20 {
					t.Fatalf("slash detached from blade tip at (%.1f,%.1f) weapon=%d step=%d aimX=%v touch=%d", tipX, tipY, wk, step, aimX, touch)
				}

				// 3) Nothing shoots ahead of the blade along sweep direction.
				dAng := lead - tailOf(g, wk, step, strikeStartFor(wk, step, p.attackTotal), p.attackElapsed, windup, look)
				sign := 1.0
				if dAng < 0 {
					sign = -1
				}
				aheadA := lead + sign*0.30
				ax := geom.hand.x + math.Cos(aheadA)*tipD
				ay := geom.hand.y + math.Sin(aheadA)*tipD
				if differsAt(int(math.Round(ax)), int(math.Round(ay))) {
					t.Fatalf("slash overshoots ahead of blade weapon=%d step=%d aimX=%v", wk, step, aimX)
				}
			}
		}
	}

	// Left/right mirror symmetry of drawSlashArc around player x.
	for _, wk := range []weaponKind{weaponBlade, weaponGreatsword} {
		g := battleArtFixture(t, heroXingli, wk, 1)
		def := g.w.scaledSlashDef(0)
		renderSide := func(aimX float64) *image.RGBA {
			g.w.player.pos = vec{640, 400}
			g.w.player.prev = g.w.player.pos
			g.w.player.facing = vec{aimX, 0}
			g.w.player.attackDir = vec{aimX, 0}
			g.w.player.attackStep = 0
			g.w.player.attackElapsed = 0.12
			g.w.player.attackTotal = def.duration
			g.w.player.attackTimer = def.duration - 0.12
			return renderEffectCanvas(t, func(pt *ui.Painter) { g.drawSlashArc(pt, 1) })
		}
		rightImg := renderSide(1)
		leftImg := renderSide(-1)
		mismatch := 0
		for y := 200; y < 600; y += 2 {
			for x := 400; x < 880; x += 2 {
				mx := 1280 - x
				a := rightImg.RGBAAt(x, y)
				b := leftImg.RGBAAt(mx, y)
				if absInt(int(a.A)-int(b.A)) > 30 {
					mismatch++
				}
			}
		}
		if mismatch > 40 {
			t.Fatalf("slash trail not mirror-symmetric left/right: mismatch=%d (weapon=%d)", mismatch, wk)
		}
	}
}

func wantAngleStart(wk weaponKind) float64 {
	if wk == weaponBlade {
		return -90
	}
	return -135
}

func strikeStartFor(wk weaponKind, step int, total float64) float64 {
	return heldWeaponStrikeStartElapsed(wk, step, total)
}

func tailOf(g *nightGame, wk weaponKind, step int, e0, elapsed, windup float64, look vec) float64 {
	lag := 0.115
	if wk == weaponGreatsword {
		lag = 0.145
	}
	past := heldWeaponPose(wk, step, max(e0, elapsed-lag), g.w.player.attackTotal, windup, false)
	return weaponScreenAngle(past, look)
}

// TestBatchCSlashHelpersZeroAlloc verifies pure pose/anchor helpers allocate nothing.
func TestBatchCSlashHelpersZeroAlloc(t *testing.T) {
	at := vec{640, 400}
	look := vec{0.9, 0.2}
	allocs := testing.AllocsPerRun(200, func() {
		pose := heldWeaponPose(weaponBlade, 1, 0.09, 0.30, 0, false)
		ang := weaponScreenAngle(pose, look)
		tip := heldWeaponTipDist(weaponBlade, 1)
		st := heldWeaponStrikeStartElapsed(weaponBlade, 1, 0.30)
		f := computeHeroFrame(heroVisualSpecFor(heroXingli), at, look, 0, 4, 1)
		_, _ = swingRibbonRadii(0.5, tip, 22)
		_ = f.hand.x + ang + tip + st
	})
	if allocs != 0 {
		t.Fatalf("slash/pose helpers allocate on hot path: %v allocs/op", allocs)
	}
}
