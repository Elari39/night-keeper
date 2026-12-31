package main

import (
	"bytes"
	"image/png"
	"math"
	"os"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestBatchDTideWardenIndependentArt locks the independent 384px Tide Warden boss
// sprite binding, white-silhouette cache, no multiply tint, crown visibility
// rules and foot-baseline alignment on the shadow center.
func TestBatchDTideWardenIndependentArt(t *testing.T) {
	art := mustArt(t)
	g := newNightGame(art, false, 121)

	if art.tideWarden == nil {
		t.Fatal("art.tideWarden is nil")
	}
	if w, h := art.tideWarden.Size(); w != 384 || h != 384 {
		t.Fatalf("tide_warden bitmap size = %dx%d, want 384x384", w, h)
	}
	if art.bitmapForKind(kindTideWarden) != art.tideWarden || art.bitmapForKind(kindXuanming) != art.xuanming {
		t.Fatal("bitmapForKind did not bind tide warden and xuanming to their own bitmaps")
	}
	bossBitmaps := []struct {
		name string
		bm   *ui.Bitmap
	}{{"gloommaw", art.bitmapForKind(kindBoss)}, {"xuanming", art.bitmapForKind(kindXuanming)}, {"tide_warden", art.bitmapForKind(kindTideWarden)}}
	for i := 0; i < len(bossBitmaps); i++ {
		for j := i + 1; j < len(bossBitmaps); j++ {
			if bossBitmaps[i].bm == bossBitmaps[j].bm {
				t.Fatalf("boss bitmaps shared between %s and %s", bossBitmaps[i].name, bossBitmaps[j].name)
			}
		}
	}
	// Embedded source PNG files are genuinely distinct images (not recoloured copies).
	twPNG, err := assetsFS.ReadFile("assets/px/tide_warden.png")
	if err != nil {
		t.Fatal(err)
	}
	xmPNG, err := assetsFS.ReadFile("assets/px/xuanming.png")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(twPNG, xmPNG) {
		t.Fatal("tide_warden.png is byte-identical to xuanming.png")
	}

	if enemySpriteFile(kindTideWarden) != "tide_warden.png" || enemySpriteFile(kindXuanming) != "xuanming.png" {
		t.Fatalf("enemySpriteFile mismatch: %s / %s", enemySpriteFile(kindTideWarden), enemySpriteFile(kindXuanming))
	}
	if art.enemyWhite[kindTideWarden] == nil || art.enemyWhite[kindTideWarden] == art.enemyWhite[kindXuanming] {
		t.Fatal("tide warden white-silhouette cache missing or shared with xuanming")
	}
	if g.enemyBitmap(&enemy{kind: kindTideWarden}) != art.tideWarden {
		t.Fatal("enemyBitmap (codex / practice / battle accessor) does not return tideWarden")
	}

	// No blue multiply tint and no generic pink phase-two tint on Tide Warden.
	if tint := enemyBaseTint(&enemy{kind: kindTideWarden, phase: 1}); tint != (ui.Color{}) {
		t.Fatalf("phase 1 tide warden has non-zero multiply tint: %v", tint)
	}
	if tint := enemyBaseTint(&enemy{kind: kindTideWarden, phase: 2}); tint != (ui.Color{}) {
		t.Fatalf("phase 2 tide warden has non-zero multiply tint: %v", tint)
	}
	// Guard against enemyBaseTint breaking normal boss phase tinting.
	if tint := enemyBaseTint(&enemy{kind: kindXuanming, phase: 2}); tint == (ui.Color{}) {
		t.Fatal("xuanming lost its phase-2 tint")
	}

	// Crown tactical telegraph only for phase 2 or tide-burst windup.
	cases := []struct {
		e    *enemy
		want bool
	}{
		{nil, false},
		{&enemy{kind: kindXuanming, phase: 2}, false},
		{&enemy{kind: kindTideWarden, phase: 1, action: actChase}, false},
		{&enemy{kind: kindTideWarden, phase: 1, action: actTideWindup}, true},
		{&enemy{kind: kindTideWarden, phase: 2, action: actChase}, true},
	}
	for i, tc := range cases {
		if got := tideWardenCrownVisible(tc.e); got != tc.want {
			t.Fatalf("case %d tideWardenCrownVisible = %v, want %v", i, got, tc.want)
		}
	}

	// PNG geometry + foot anchor alignment (footV maps solid foot baseline to shadowY).
	im, err := png.Decode(bytes.NewReader(twPNG))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]int{{0, 0}, {383, 0}, {0, 383}, {383, 383}} {
		if _, _, _, a := im.At(c[0], c[1]).RGBA(); a != 0 {
			t.Fatalf("tide_warden corner (%d,%d) alpha != 0", c[0], c[1])
		}
	}
	footRow := 0
	b := im.Bounds()
	for y := 0; y < b.Dy(); y++ {
		cnt := 0
		for x := 0; x < b.Dx(); x++ {
			if _, _, _, a := im.At(x, y).RGBA(); a>>8 >= 150 {
				cnt++
			}
		}
		if cnt >= 4 {
			footRow = y
		}
	}
	measuredFootV := float64(footRow+1) / 384.0
	if math.Abs(measuredFootV-enemyFootV(kindTideWarden)) > 0.004 {
		t.Fatalf("enemyFootV(%v) differs from measured PNG foot row %v vs %v", enemyFootV(kindTideWarden), measuredFootV, footRow)
	}
	// drawEnemy computes rectF.y = shadowY - footV*size + bob (bob=0 in reduced):
	// the solid foot row therefore lands on shadowY = pos.y + radius*0.82.
	atY, radius := 360.0, 50.0
	shadowY := atY + radius*0.82
	size := enemySpriteSize(&enemy{kind: kindTideWarden})
	footLineY := (shadowY - enemyFootV(kindTideWarden)*size) + measuredFootV*size
	if math.Abs(footLineY-shadowY) > 0.5 {
		t.Fatalf("tide warden foot line %.2f not on shadow center %.2f", footLineY, shadowY)
	}
}

// TestBatchDVisualReviewSheets renders Batch D review frames into
// NIGHTKEEPER_SNAPSHOT_DIR (never touches docs/preview directly).
func TestBatchDVisualReviewSheets(t *testing.T) {
	if os.Getenv("NIGHTKEEPER_SNAPSHOT_DIR") == "" {
		t.Skip("set NIGHTKEEPER_SNAPSHOT_DIR to render Batch D review sheets")
	}

	// 1. Three bosses on Stage 5 floor via production drawActors + codex/practice icon sizes.
	g := battleArtFixture(t, heroBailu, weaponBlade, 4)
	w := g.w
	w.clearBattlefield()
	kinds := []enemyKind{kindBoss, kindXuanming, kindTideWarden}
	for i, k := range kinds {
		id := w.addEnemy(k, vec{310 + float64(i)*330, 365})
		e := enemyByID(w, id)
		e.phase = 1
		e.action = actChase
	}
	img := renderEffectCanvas(t, func(pt *ui.Painter) {
		g.drawBackground(pt, g.art.bgForStage(4))
		g.drawArenaRim(pt)
		g.drawActorShadows(pt, 1)
		g.drawActors(pt, 1, false)
		for i, k := range kinds {
			cx := 310 + float64(i)*330
			labelMid(pt, cx, 525, ui.Span{Text: enemySpecFor(k).name, Size: 20, Weight: 800, Color: uiPaper, Font: fontSerif})
			// Codex detail 104px and practice card 64px icon previews below label.
			bm := g.enemyBitmap(&enemy{kind: k})
			pt.ImageRegion(bm, ui.Rect{}, ur(cx-82, 552, 104, 104), ui.ImageOptions{})
			pt.ImageRegion(bm, ui.Rect{}, ur(cx+14, 572, 64, 64), ui.ImageOptions{})
		}
	})
	writeFramePNG(t, img, "fx_d_three_boss_lineup.png")

	// 2. Phase 1 idle (clean, no crown arc) vs Phase 2 / tide windup (crown arc tactical cue).
	g2 := battleArtFixture(t, heroXingli, weaponBlade, 4)
	w2 := g2.w
	w2.clearBattlefield()
	idA := w2.addEnemy(kindTideWarden, vec{420, 400})
	idB := w2.addEnemy(kindTideWarden, vec{860, 400})
	eA, eB := enemyByID(w2, idA), enemyByID(w2, idB)
	eA.phase, eA.action = 1, actChase
	eB.phase, eB.action = 2, actChase
	img2 := renderEffectCanvas(t, func(pt *ui.Painter) {
		g2.drawBackground(pt, g2.art.bgForStage(4))
		g2.drawArenaRim(pt)
		g2.drawActorShadows(pt, 1)
		g2.drawActors(pt, 1, false)
		labelMid(pt, 420, 535, ui.Span{Text: "一阶段常态 · 立绘自带背环", Size: 18, Weight: 700, Color: uiPaper, Font: fontSans})
		labelMid(pt, 860, 535, ui.Span{Text: "二阶段/蓄力 · 战术星弧提示", Size: 18, Weight: 700, Color: uiPaper, Font: fontSans})
	})
	writeFramePNG(t, img2, "fx_d_tide_warden_phase_compare.png")

	// 3. Phase-1 full battle HUD on stage 5 (production frame) + white-flash silhouette check.
	sg := battleArtFixture(t, heroQingzhi, weaponStaff, 4)
	sg.w.loadout.hero = heroBailu
	sg.w.loadout.weapon = weaponGreatsword
	sg.w.NewRun()
	sg.w.stage = 4
	sg.w.wave = 2
	sg.w.state = stateBattle
	sg.w.clearBattlefield()
	sg.w.waveBreak = 1e9
	sg.w.player.pos = vec{640, 520}
	sg.w.player.prev = sg.w.player.pos
	sg.w.player.hp, sg.w.player.maxHP = 130, 145
	sg.w.player.energy = 76
	twID := sg.w.addEnemy(kindTideWarden, vec{640, 285})
	tw := enemyByID(sg.w, twID)
	tw.phase, tw.hp = 1, tw.maxHP*86/100
	tw.action = actChase
	sg.w.seenEnemyMask |= uint64(1) << uint(kindTideWarden)
	sg.ui.settle(sg.w)
	saveGameFrame(t, sg, "fx_d_stage5_tide_phase1_hud.png")

	// White-flash pair on dark arena: left normal, right peak white silhouette (no flashA tint).
	fg := battleArtFixture(t, heroXingli, weaponBlade, 4)
	fg.w.clearBattlefield()
	idN := fg.w.addEnemy(kindTideWarden, vec{440, 400})
	idF := fg.w.addEnemy(kindTideWarden, vec{840, 400})
	eN, eF := enemyByID(fg.w, idN), enemyByID(fg.w, idF)
	eN.phase, eN.action = 1, actChase
	eF.phase, eF.action = 1, actChase
	eF.flash, eF.flashMax, eF.hitSquash = 0.13, 0.13, 0
	fg.w.player.pos = vec{640, 560}
	fg.w.player.prev = fg.w.player.pos
	imgF := renderEffectCanvas(t, func(pt *ui.Painter) {
		fg.drawBackground(pt, fg.art.bgForStage(4))
		fg.drawArenaRim(pt)
		fg.drawActorShadows(pt, 1)
		fg.drawActors(pt, 1, false)
		labelMid(pt, 440, 545, ui.Span{Text: "常态立绘（无乘法蓝染）", Size: 18, Weight: 700, Color: uiPaper, Font: fontSans})
		labelMid(pt, 840, 545, ui.Span{Text: "命中白闪（潮门独立白剪影）", Size: 18, Weight: 700, Color: uiPaper, Font: fontSans})
	})
	pureWhite := 0
	for y := 260; y < 450; y++ {
		for x := 740; x < 940; x++ {
			c := imgF.RGBAAt(x, y)
			if c.R > 242 && c.G > 242 && c.B > 242 {
				pureWhite++
			}
		}
	}
	if pureWhite < 1500 {
		t.Fatalf("tide warden white flash lacks dense pure-white silhouette coverage: %d px", pureWhite)
	}
	writeFramePNG(t, imgF, "fx_d_tide_warden_flash_pair.png")

	// 4. Codex unlocked detail for Tide Warden.
	cg := newNightGame(mustArt(t), false, 42)
	st := newProfileStore(t.TempDir() + "/tide_codex.json")
	st.mutate(func(p *profile) {
		p.Meta.EnemyCodexMask = uint64(1) << uint(kindTideWarden)
	})
	cg.attachProfile(st)
	cg.w.seenEnemyMask |= uint64(1) << uint(kindTideWarden)
	cg.ui.settle(cg.w)
	cg.openRecords(false)
	cg.setRecordsTab(recordsTabCodex)
	cg.codexCat = 0
	cg.selectCodexIndex(int(kindTideWarden))
	cg.ui.settle(cg.w)
	saveGameFrame(t, cg, "fx_d_tide_warden_codex.png")
}
