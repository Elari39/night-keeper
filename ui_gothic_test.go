package main

import (
	"fmt"
	"image"
	"image/png"
	"math"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestKeeperArtAndStageText(t *testing.T) {
	art := mustArt(t)
	if w, h := art.uiXingli.Size(); w != 640 || h != 640 {
		t.Fatalf("portrait size %dx%d", w, h)
	}
	openPNG := func(path string) image.Image {
		t.Helper()
		f, err := assetsFS.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		im, err := png.Decode(f)
		if err != nil {
			t.Fatal(err)
		}
		return im
	}

	// Batch C unified smooth cel-shaded sprites (Q2: anti-aliased alpha, >64 colors).
	for h := heroKind(0); h < heroCount; h++ {
		slug := heroAssetSlug(h)
		sprite := openPNG("assets/px/hero_" + slug + ".png")
		b := sprite.Bounds()
		if b.Dx() != 256 || b.Dy() != 256 {
			t.Fatalf("hero %s battle sprite bounds %v", slug, b)
		}
		colors := map[[3]uint32]bool{}
		partial := 0
		for y := range b.Dy() {
			for x := range b.Dx() {
				r, g, bb, a := sprite.At(x, y).RGBA()
				if a == 0 {
					continue
				}
				if x < 10 || y < 10 || x >= 246 || y >= 246 {
					t.Fatalf("hero %s sprite margin violated at (%d,%d) alpha=%d", slug, x, y, a)
				}
				if a < 65535 {
					partial++
				}
				colors[[3]uint32{r, g, bb}] = true
			}
		}
		if partial < 1000 {
			t.Errorf("hero %s lacks smooth anti-aliased alpha edge (partial=%d)", slug, partial)
		}
		if len(colors) < 500 {
			t.Errorf("hero %s sprite palette too small for smooth cel shading: %d colors", slug, len(colors))
		}
		// Foot baseline UV and portrait UV must sit inside solid artwork rows.
		spec := heroVisualSpecFor(h)
		if spec.footV < 0.85 || spec.footV > 0.95 || spec.handSocket.x <= 0.5 || spec.handSocket.x >= 0.95 {
			t.Errorf("hero %s implausible visual spec: %+v", slug, spec)
		}

		uiIm := openPNG("assets/ui/ui_" + slug + ".png")
		if ub := uiIm.Bounds(); ub.Dx() != 640 || ub.Dy() != 640 {
			t.Fatalf("hero %s ui portrait bounds %v", slug, ub)
		}
		avIm := openPNG("assets/ui/avatar_" + slug + ".png")
		if ab := avIm.Bounds(); ab.Dx() != 192 || ab.Dy() != 192 {
			t.Fatalf("hero %s avatar bounds %v", slug, ab)
		}
		// Avatar center (head/face region) must be opaque.
		_, _, _, avA := avIm.At(96, 96).RGBA()
		if avA < 65000 {
			t.Errorf("hero %s avatar center not opaque: alpha=%d", slug, avA)
		}
	}

	// Six held weapon sprites on 256 canvas: transparent corners, populated center grip,
	// no stray opaque pixels jammed against the canvas edge.
	for wk := weaponKind(0); wk < weaponCount; wk++ {
		wname := weaponAssetSlug(wk)
		wim := openPNG("assets/px/weapon_" + wname + ".png")
		wb := wim.Bounds()
		if wb.Dx() != 256 || wb.Dy() != 256 {
			t.Fatalf("weapon %s bounds %v", wname, wb)
		}
		for _, c := range [][2]int{{0, 0}, {255, 0}, {0, 255}, {255, 255}} {
			if _, _, _, a := wim.At(c[0], c[1]).RGBA(); a != 0 {
				t.Fatalf("weapon %s corner (%d,%d) not transparent", wname, c[0], c[1])
			}
		}
		if wk == weaponChakram {
			// Chakram is an open ring centered on its grip: center is hollow, rim is solid.
			solidRim := 0
			for k := range 16 {
				a := float64(k) * 2 * math.Pi / 16
				x := int(math.Round(128 + 58*math.Cos(a)))
				y := int(math.Round(128 + 58*math.Sin(a)))
				if _, _, _, pa := wim.At(x, y).RGBA(); pa > 60000 {
					solidRim++
				}
			}
			if solidRim < 8 {
				t.Errorf("weapon chakram rim around center grip too sparse: %d/16 solid samples", solidRim)
			}
		} else if _, _, _, a := wim.At(128, 128).RGBA(); a < 60000 {
			t.Errorf("weapon %s grip at canvas center (128,128) is not solid (alpha=%d)", wname, a)
		}
	}

	for i, want := range []string{"", "", "吞光魇", "玄冥灯主", "潮门遗将"} {
		if got := stageBossName(&stageDefs[i]); got != want {
			t.Errorf("stage %d boss = %q, want %q", i+1, got, want)
		}
	}
}

func TestCaptionSafeLayout(t *testing.T) {
	g := newNightGame(mustArt(t), false, 41)
	for _, wh := range [][2]int{{960, 540}, {1280, 720}, {1920, 1080}, {1080, 800}, {1400, 600}, {1024, 600}} {
		g.viewW, g.viewH = float64(wh[0]), float64(wh[1])
		g.caption = ui.TitleBar{Height: 32, Bottom: 32, Right: 138}
		v := g.viewport(g.viewW, g.viewH)
		life, stage, energy := v.hudPanels()
		if life.x < v.left || life.x+life.w > stage.x || stage.x+stage.w > energy.x || energy.x+energy.w > canvasW-v.right || energy.w < 280 {
			t.Fatalf("%v unsafe HUD: %+v %+v %+v", wh, life, stage, energy)
		}
		for _, r := range []boxRect{titleReducedRect(), titleSettingsRect(), g.setupHeader(setupReducedRect()), g.setupHeader(setupCTARect()), g.setupHeader(setupTalentsBtnRect()), practiceCloseRect(), settingsCloseRect(), talentsCloseRect(), challengeCloseRect(), runeGridCloseRect(), recordsCloseRect()} {
			if r.y < v.top || r.h < 32 {
				t.Errorf("%v caption (%.1f) obstructs control %+v", wh, v.top, r)
			}
			px := v.box.x + (r.x+r.w/2)*v.box.w/canvasW
			py := v.box.y + (r.y+r.h/2)*v.box.h/canvasH
			if p, ok := v.logical(px, py); !ok || !r.contains(p.x, p.y) {
				t.Errorf("%v missed control %+v", wh, r)
			}
		}
		if _, ok := v.logical(g.viewW-10, 18); ok {
			t.Errorf("%v accepted caption button", wh)
		}
		if _, ok := v.logical(g.viewW/2, 18); ok {
			t.Errorf("%v accepted drag strip", wh)
		}
		g.caption = ui.TitleBar{}
		if v := g.viewport(g.viewW, g.viewH); v.top != 0 || v.left != 0 || v.right != 0 {
			t.Errorf("fullscreen caption = %+v", v)
		}
	}
}

func TestWindowChromeInput(t *testing.T) {
	g := newNightGame(mustArt(t), false, 55)
	g.skipDraw = true
	tt := ui.NewTester(g.view, 960, 540)
	tt.SetTitleBar(ui.TitleBar{Height: 32, Bottom: 32, Right: 138})
	h := harness{t: t, g: g, tt: tt, width: 960, height: 540}
	h.ticks(3)
	if g.caption.Right != 138 || g.viewW != 960 || g.viewH != 540 {
		t.Fatalf("view=%vx%v caption=%+v", g.viewW, g.viewH, g.caption)
	}
	tt.ClickAt(900, 16)
	h.tick()
	tt.Press(360, 18)
	h.tick()
	tt.Move(440, 140)
	h.tick()
	tt.Release(440, 140)
	h.tick()
	if g.w.state != stateTitle {
		t.Fatal("caption click or drag entered setup")
	}
	tt.ClickAt(h.viewPoint(240, 467))
	h.tick()
	if g.w.state != stateSetup {
		t.Fatal("title CTA failed after caption drag")
	}
	cta := g.setupHeader(setupCTARect())
	x, y := h.viewPoint(cta.x+cta.w/2, cta.y+cta.h/2)
	tt.Move(x, y)
	h.ticks(2)
	if tt.Cursor() != ui.CursorPointer || g.targetAtPointer().kind != targetSetupCTA {
		t.Fatalf("wrong cursor or hover target %+v", g.targetAtPointer())
	}
	tt.ClickAt(x, y)
	h.tick()
	if g.w.state != stateIntro {
		t.Fatal("setup CTA failed at 960x540")
	}
	h.key(ui.KeySpace)
	h.quietBattle()
	g.w.player.energy = energyMax
	tt.PressButton(1, 914, 16)
	h.tick()
	tt.ReleaseButton(1, 914, 16)
	h.tick()
	tt.Press(932, 20)
	h.tick()
	tt.Move(510, 262)
	h.ticks(2)
	tt.Release(510, 262)
	h.tick()
	if g.aim == aimMouse || g.w.player.energy != energyMax {
		t.Fatal("caption used attack or ultimate")
	}
	tt.SetTitleBar(ui.TitleBar{})
	h.ticks(2)
	tt.Move(478, 14)
	h.tick()
	if !g.hasPointer || g.caption.Height != 0 {
		t.Fatal("invisible drag strip still active in fullscreen")
	}
}

func TestMaximizeKeepsRestoredSize(t *testing.T) {
	g := newNightGame(mustArt(t), false, 54)
	g.attachProfile(newProfileStore(filepath.Join(t.TempDir(), "profile.json")))
	maximized := false
	g.queryMaximized = func() bool { return maximized }
	g.viewContentW, g.viewContentH, g.steps = 1032, 601, 90
	g.syncProfile()
	maximized = true
	g.viewContentW, g.viewContentH, g.steps = 1680, 996, 180
	g.syncProfile()
	if cfg := g.prof.settings(); cfg.WindowW != 1032 || cfg.WindowH != 601 {
		t.Fatalf("maximized size leaked into profile: %dx%d", cfg.WindowW, cfg.WindowH)
	}
}

func TestCaptionSnapshots(t *testing.T) {
	for _, tc := range []struct {
		w, h  int
		scale float32
	}{{960, 540, 1}, {1280, 720, 1.5}, {1024, 768, 1.25}, {1600, 640, 1}, {1920, 1080, 1}} {
		g := newNightGame(mustArt(t), false, 63)
		g.ui.reduced = true
		tt := ui.NewTester(g.view, tc.w, tc.h)
		tt.SetTitleBar(ui.TitleBar{Height: 32, Bottom: 32, Right: 138})
		tt.SetScale(tc.scale)
		save := func(state string) {
			t.Helper()
			g.ui.settle(g.w)
			tt.Frame()
			img := tt.Image()
			x, y := img.Bounds().Dx(), img.Bounds().Dy()
			if x != int(math.Round(float64(tc.w)*float64(tc.scale))) || y != int(math.Round(float64(tc.h)*float64(tc.scale))) {
				t.Fatalf("DPI %g: unexpected frame %dx%d", tc.scale, x, y)
			}
			for _, px := range []int{x / 4, x / 2, x - 35} {
				if c := img.RGBAAt(px, 4); c.A != 255 || (c.R > 240 && c.G > 240 && c.B > 240) {
					t.Fatalf("blank window top at %d: %v", px, c)
				}
			}
			writeFramePNG(t, img, fmt.Sprintf("caption_%s_%d_%d.png", state, tc.w, int(tc.scale*100)))
		}
		save("title")
		if tc.w == 960 {
			g.openPractice(arcadeBossRush)
			save("rush")
			g.closePractice()
		}
		g.w.EnterSetup()
		save("setup")
		g.w.StartRun()
		g.w.BeginBattle()
		g.w.player.energy = energyMax
		g.prefs.LargeText = true
		g.prefs.HighContrast = true
		g.prefs.Colorblind = true
		save("battle")
	}
}
