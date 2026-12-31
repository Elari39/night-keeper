package main

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/egoist/mygo/ui"
)

// renderGameFrame runs the real 1280×720 canvas through Mygo's test renderer
// and returns the scaled RGBA frame.
func renderGameFrame(t testing.TB, g *nightGame) *image.RGBA {
	t.Helper()
	return renderGameFrameAt(t, g, int(canvasW), int(canvasH))
}

// renderGameFrameAt renders the logical canvas at one size and scales it into
// the requested output rectangle, matching the in-game letterbox path.
func renderGameFrameAt(t testing.TB, g *nightGame, width, height int) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(float32(width), float32(height)).Draw(func(p *ui.Painter, r ui.Rect) {
			g.canvas.Draw(p, func(cp *ui.Painter) { g.drawFrame(cp, 1) })
			box := fitRect(float64(r.W), float64(r.H))
			dst := ui.Rect{
				X: r.X + float32(box.x), Y: r.Y + float32(box.y),
				W: float32(box.w), H: float32(box.h),
			}
			p.ImageRegion(g.canvas.Bitmap(), ui.Rect{}, dst, ui.ImageOptions{})
		})
	}, width, height)
	tt.Frame()
	return tt.Image()
}

func saveGameFrame(t *testing.T, g *nightGame, name string) {
	t.Helper()
	if !g.ui.ready {
		g.ui.settle(g.w)
	}
	img := renderGameFrame(t, g)
	if img.Bounds().Dx() != int(canvasW) || img.Bounds().Dy() != int(canvasH) {
		t.Fatalf("snapshot %s size = %v, want %dx%d", name, img.Bounds(), int(canvasW), int(canvasH))
	}
	writeFramePNG(t, img, name)
	if os.Getenv("NIGHTKEEPER_SNAPSHOT_DIR") != "" {
		switch name {
		case "setup_default.png", "setup.png", "rune_grid_page2.png", "stage_clear.png", "upgrade_lv3_reroll.png",
			"evolved_intro.png", "evolved_battle.png", "evolved_heavy.png", "pause_resonance.png", "defeat.png", "defeat_max_chips.png", "victory.png", "codex_weapon_detail.png", "practice_overlay.png", "combat_stats_overlay.png", "records_detail_reuse.png", "endless_overlay.png", "endless_boss_hud.png", "endless_pause.png", "replay_overlay.png":
			writeFramePNG(t, renderGameFrameAt(t, g, 960, 540), "small_"+name)
		}
	}
}

func writeFramePNG(t *testing.T, img *image.RGBA, name string) {
	t.Helper()
	// Keep generated frames in the test's temporary directory. The screenshots
	// shipped under docs/preview/ are curated delivery assets and must not be
	// overwritten by a test run; set NIGHTKEEPER_SNAPSHOT_DIR to inspect a fresh
	// set without touching the checked-in assets.
	dir := t.TempDir()
	if out := os.Getenv("NIGHTKEEPER_SNAPSHOT_DIR"); out != "" {
		if err := os.MkdirAll(out, 0o755); err != nil {
			t.Fatalf("snapshot dir %s: %v", out, err)
		}
		dir = out
	}
	path := filepath.Join(dir, name)
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, img); err != nil {
		f.Close()
		t.Fatalf("encode %s: %v", path, err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close %s: %v", path, err)
	}
}

// impShotPreview adds a few ambient bullets to a boss telegraph snapshot so
// visual layering (telegraphs above bullets, bullet cores above particles) is
// visible in the review PNG without affecting tests that run without snapshots.
func (w *world) addTelegraphSnapshotExtras() {
	for i := range 5 {
		off := vec{float64(-180 + i*90), float64(-40 + (i%2)*90)}
		w.addProjectile(w.player.pos.add(off), aimAt(w.player.pos.add(off), w.player.pos, vec{1, 0}).scale(110), 10, 12, 4)
	}
	w.addSparks(w.player.pos, vec{1, -0.4}, fxGold, 24, 320, 1.4, 20)
}

// Embedded bitmaps in artSet are immutable once decoded, and tests in this
// package do not call t.Parallel(). Caching one decode via sync.Once avoids
// decoding all 19 PNGs (and font assets) ~30 times across harness tests, which
// alone used to cost ~10 seconds of wall time.
var (
	testArtOnce sync.Once
	testArtVal  *artSet
	testArtErr  error
)

func mustArt(t testing.TB) *artSet {
	t.Helper()
	testArtOnce.Do(func() {
		testArtVal, testArtErr = loadArt()
	})
	if testArtErr != nil {
		t.Fatalf("loadArt: %v", testArtErr)
	}
	return testArtVal
}

func TestRenderSnapshots(t *testing.T) {
	if testing.Short() {
		t.Skip("snapshot render skipped in -short")
	}
	art := mustArt(t)

	// Title.
	g := newNightGame(art, false, 42)
	g.steps = 42
	saveGameFrame(t, g, "title.png")

	// Default loadout: the starting hero, blade and four basic runes.
	g = newNightGame(art, false, 42)
	setupWorld := g.w
	setupWorld.EnterSetup()
	g.steps = 80
	saveGameFrame(t, g, "setup_default.png")

	// Title call-to-action hover and press response.
	g = newNightGame(art, false, 42)
	g.w.state = stateTitle
	cta := titleCTARect()
	ctaTarget := uiTarget{kind: targetTitleCTA}
	g.ui.settle(g.w)
	g.hasPointer = true
	g.pointer = vec{cta.x + cta.w/2, cta.y + cta.h/2}
	g.ui.target = ctaTarget
	g.ui.hover = ctaTarget
	g.ui.hoverT = 1
	g.ui.press = ctaTarget
	g.ui.pressT = 0.5
	saveGameFrame(t, g, "title_hover.png")

	// Loadout screen: a non-default hero, weapon and four starting runes.
	g = newNightGame(art, false, 42)
	ws := g.w
	ws.EnterSetup()
	ws.loadout.hero = heroBailu
	ws.loadout.weapon = weaponStaff
	ws.loadout.skills = []upgradeKind{upEdge, upPierceCrit, upCrit, upSlow}
	g.setupSlot = 1
	g.steps = 80
	saveGameFrame(t, g, "setup.png")

	// Loadout hover feedback on the second weapon column.
	weapons := weaponCardRects()
	weaponTarget := uiTarget{kind: targetSetupWeapon, index: 1}
	g.ui.settle(g.w)
	g.hasPointer = true
	g.pointer = vec{float64(weapons[1].X + weapons[1].W/2), float64(weapons[1].Y + weapons[1].H/2)}
	g.ui.target = weaponTarget
	g.ui.hover = weaponTarget
	g.ui.hoverT = 1
	saveGameFrame(t, g, "setup_hover.png")

	// Stage intro.
	g = newNightGame(art, false, 42)
	g.w.NewRun()
	g.steps = 20
	saveGameFrame(t, g, "intro_stage1.png")

	// Stage 1, third wave with melee, projectile, telegraph, slash, and FX.
	g = newNightGame(art, false, 42)
	w := g.w
	w.NewRun()
	w.stage = 0
	w.wave = 2
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.showBanner("第三阵 · 石甲兽", 2.2)
	w.bannerTime = 1.25
	pl := &w.player
	pl.pos = vec{495, 452}
	pl.prev = pl.pos
	pl.facing = vec{1, -0.05}
	pl.energy = 63
	pl.attackStep = 2
	pl.attackDir = vec{1, -0.02}.norm()
	pl.attackElapsed = 0.16
	pl.attackTimer = 0.29
	pl.attackTotal = 0.46
	mistA := w.addEnemy(kindMist, vec{606, 438})
	mistB := w.addEnemy(kindMist, vec{718, 302})
	moth := w.addEnemy(kindMoth, vec{838, 402})
	stone := w.addEnemy(kindStone, vec{362, 322})
	w.enemies[mistA].hp = 18
	w.enemies[mistB].hp = 30
	w.enemies[mistB].action = actWindup
	w.enemies[moth].hp = 12
	w.enemies[stone].action = actTelegraph
	w.enemies[stone].actionTimer = 0.3
	w.enemies[stone].dir = aimAt(w.enemies[stone].pos, pl.pos, vec{1, 0})
	w.addProjectile(vec{792, 424}, vec{-58, 4}, 9, 12, 3)
	w.addProjectile(vec{872, 452}, vec{-70, 22}, 9, 12, 3)
	w.pending = append(w.pending, pendingSpawn{kind: kindMist, pos: vec{916, 544}, timer: 0.32})
	w.addPopup(vec{w.enemies[mistA].pos.x, w.enemies[mistA].pos.y - 52}, "20", popGold)
	w.addPopup(vec{w.enemies[moth].pos.x, w.enemies[moth].pos.y - 46}, "12", popCream)
	w.addParticles(vec{590, 452}, fxGold, 12, 190, 3.5)
	w.addShockwave(vec{600, 438}, 42, 0.25, fxGold)
	pl.hurtFlash = 0.14
	w.addArcGhost(vec{495, 452}, pl.attackDir, 2)
	w.arcGhosts[len(w.arcGhosts)-1].age = 0.08
	w.addImpact(vec{606, 438}, vec{1, -0.08}, true, fxGold)
	w.impacts[len(w.impacts)-1].age = 0.055
	w.addImpact(vec{718, 302}, vec{0.82, -0.57}, false, fxGold)
	w.impacts[len(w.impacts)-1].age = 0.05
	w.addSparks(vec{606, 438}, vec{1, -0.04}, fxCream, 9, 540, 0.5, 27)
	w.addSparks(vec{718, 302}, vec{0.82, -0.57}, fxGold, 6, 450, 0.55, 22)
	w.addEmbers(vec{606, 438}, fxCream, 5, 95, 3.5)
	g.steps = 125
	saveGameFrame(t, g, "stage1_battle.png")

	// Bailu with the Starfire staff: lit orbs, a homing star and a charged
	// stone telegraph in the riverside lantern-bridge arena.
	g = newNightGame(art, false, 42)
	w = g.w
	w.EnterSetup()
	w.loadout.hero = heroBailu
	w.loadout.weapon = weaponStaff
	w.loadout.skills = []upgradeKind{upEdge, upCrit, upEnergy, upUltDamage}
	w.StartRun()
	w.stage = 0
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.banner = ""
	w.bannerTime = 0
	pl = &w.player
	pl.pos = vec{512, 470}
	pl.prev = pl.pos
	pl.facing = vec{0.85, -0.22}.norm()
	pl.energy = 76
	pl.attackStep = 0
	pl.attackDir = vec{0.85, -0.22}.norm()
	pl.attackElapsed = 0.12
	pl.attackTimer = 0.2
	pl.attackTotal = 0.34
	stone = w.addEnemy(kindStone, vec{704, 370})
	staffCrow := w.addEnemy(kindCrow, vec{820, 302})
	mistA = w.addEnemy(kindMist, vec{650, 542})
	w.enemies[stone].hp = 42
	w.enemies[stone].action = actTelegraph
	w.enemies[stone].actionTimer = 0.48
	w.enemies[stone].dir = aimAt(w.enemies[stone].pos, pl.pos, vec{-1, 0})
	w.enemies[staffCrow].hp = 26
	w.enemies[mistA].hp = 18
	w.addFriendlyProjectile(projectile{
		pos: vec{600, 438}, prev: vec{600, 438}, vel: vec{250, -66},
		radius: 10, damage: 14, life: 1.2, shape: projOrb,
	})
	w.addFriendlyProjectile(projectile{
		pos: vec{642, 410}, prev: vec{642, 410}, vel: vec{240, -80},
		radius: 10, damage: 14, life: 1.0, shape: projOrb,
	})
	w.addFriendlyProjectile(projectile{
		pos: vec{620, 352}, prev: vec{620, 352}, vel: vec{210, -42},
		radius: 14, damage: 22, life: 0.9, shape: projStar,
	})
	w.addProjectile(vec{874, 402}, vec{-64, 10}, 9, 12, 3)
	w.addShockwave(vec{704, 382}, 48, 0.28, fxGold)
	w.addParticles(vec{646, 434}, fxGold, 14, 190, 3.4)
	w.addImpact(vec{704, 370}, vec{0.85, -0.3}, true, fxGold)
	w.impacts[len(w.impacts)-1].age = 0.055
	w.addPopup(vec{704, 322}, "24", popGold)
	w.addSparks(vec{704, 370}, vec{0.8, -0.3}, fxCream, 8, 480, 0.5, 24)
	g.steps = 130
	saveGameFrame(t, g, "staff_battle.png")

	// Dedicated Chakram (月轮) stage-2 showcase: two discs in outbound/returning flight
	// on the misty wooden walkway with crow/warden pressure and hit FX.
	g = newNightGame(art, false, 42)
	w = g.w
	w.EnterSetup()
	w.loadout.hero = heroFeiyue
	w.loadout.weapon = weaponChakram
	w.loadout.skills = []upgradeKind{upEdge, upRange, upCrit, upDash}
	w.StartRun()
	w.stage = 1
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 1
	w.showBanner("第二阵 · 夜枭与灯魇", 2.0)
	w.bannerTime = 1.4
	pl = &w.player
	pl.pos = vec{560, 466}
	pl.prev = vec{540, 472}
	pl.facing = vec{0.92, -0.38}.norm()
	pl.energy = 64
	pl.attackElapsed = 0.1
	pl.attackTimer = 0.12
	pl.attackTotal = 0.32
	pl.attackDir = vec{0.92, -0.38}.norm()
	crowC := w.addEnemy(kindCrow, vec{790, 310})
	mothC := w.addEnemy(kindMoth, vec{860, 470})
	mistC := w.addEnemy(kindMist, vec{680, 540})
	wardenC := w.addEnemy(kindWarden, vec{420, 330})
	w.enemies[crowC].hp = 34
	w.enemies[mothC].hp = 22
	w.enemies[mistC].hp = 18
	w.enemies[wardenC].action = actTelegraph
	w.enemies[wardenC].actionTimer = 0.4
	w.enemies[wardenC].dir = aimAt(w.enemies[wardenC].pos, pl.pos, vec{1, 1})
	w.enemies[crowC].action = actTelegraph
	w.enemies[crowC].actionTimer = 0.32
	w.enemies[crowC].dir = aimAt(w.enemies[crowC].pos, pl.pos, vec{-1, 0})
	w.addFriendlyProjectile(projectile{
		pos: vec{730, 336}, prev: vec{700, 344}, vel: vec{420, -150}, radius: 24,
		damage: 16, life: 1.4, shape: projChakram, pierce: -1, outTimer: 0.18, gainEnergy: true, knock: 20, stun: 0.08,
	})
	w.addFriendlyProjectile(projectile{
		pos: vec{650, 560}, prev: vec{700, 560}, vel: vec{-520, 0}, radius: 24,
		damage: 16, life: 1.4, shape: projChakram, pierce: -1, outTimer: 0.01, returning: true, gainEnergy: true, knock: 20, stun: 0.08,
	})
	w.addProjectile(vec{820, 360}, vec{-95, 20}, 10, 12, 4)
	w.addProjectile(vec{600, 300}, vec{40, 110}, 10, 12, 4)
	w.addImpact(vec{780, 322}, vec{-0.8, 0.4}, true, fxGold)
	w.impacts[len(w.impacts)-1].age = 0.06
	w.addShockwave(vec{680, 540}, 52, 0.3, fxGold)
	w.addParticles(vec{730, 336}, fxGold, 14, 210, 3.5)
	w.addSparks(vec{730, 336}, vec{-0.5, 0.8}, fxCream, 10, 440, 0.6, 22)
	w.addPopup(vec{790, 262}, "32", popGold)
	w.addPopup(vec{680, 492}, "21", popCream)
	g.steps = 150
	saveGameFrame(t, g, "chakram_battle.png")

	// Perfect dodge: cyan speed streaks, frozen threat rings, slowed enemies
	// carrying the frost marker, and critical / kill popups all at once.
	g = newNightGame(art, false, 42)
	w = g.w
	w.EnterSetup()
	w.loadout.weapon = weaponChakram
	w.loadout.skills = []upgradeKind{upEdge, upCrit, upSlow, upEnergy}
	w.StartRun()
	w.stage = 0
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.showBanner("完美闪避 · 迟滞", 2.6)
	w.bannerTime = 1.9
	pl = &w.player
	pl.pos = vec{560, 476}
	pl.prev = vec{518, 480}
	pl.facing = vec{0.85, -0.25}.norm()
	pl.energy = 78
	w.qteFlash = 0.34
	stone = w.addEnemy(kindStone, vec{704, 352})
	moth = w.addEnemy(kindMoth, vec{432, 388})
	mistA = w.addEnemy(kindMist, vec{842, 430})
	mistB = w.addEnemy(kindMist, vec{652, 562})
	w.enemies[stone].action = actTelegraph
	w.enemies[stone].actionTimer = 0.44
	w.enemies[stone].dir = aimAt(w.enemies[stone].pos, pl.pos, vec{-1, 0})
	w.enemies[mistA].action = actWindup
	w.enemies[mistA].actionTimer = 0.24
	w.enemies[mistA].dir = aimAt(w.enemies[mistA].pos, pl.pos, vec{-1, 0})
	for _, id := range []int{stone, moth, mistA, mistB} {
		w.enemies[id].slowT = 1.4
		w.enemies[id].slowDur = 2.8
		w.enemies[id].slowStrength = 0.42
	}
	w.addPopupStyled(vec{w.enemies[stone].pos.x, w.enemies[stone].pos.y - 64}, "38", popGold, popupCrit)
	w.popups[len(w.popups)-1].life = w.popups[len(w.popups)-1].maxLife - 0.065
	w.addPopupStyled(vec{w.enemies[mistA].pos.x, w.enemies[mistA].pos.y - 52}, "击破", popCream, popupKill)
	w.popups[len(w.popups)-1].life = w.popups[len(w.popups)-1].maxLife - 0.085
	w.addPopup(vec{w.enemies[moth].pos.x, w.enemies[moth].pos.y - 46}, "12", popCream)
	w.addShockwave(pl.pos, 62, 0.3, fxCyan)
	w.addParticles(pl.pos, fxCyan, 12, 170, 3.1)
	g.steps = 132
	saveGameFrame(t, g, "battle_qte.png")
	// The same frozen frame in reduced-flashing mode: no speed lines, no cyan
	// screen wash, no banner slide; slow markers and popup categories remain.
	g.ui.reduced = true
	saveGameFrame(t, g, "battle_qte_reduced.png")

	// Battle HUD at its busiest: low life, low dash cooldown, full lantern
	// charge, muted badge and the trailing-life indicator after a hit.
	g = newNightGame(art, false, 42)
	w = g.w
	w.EnterSetup()
	w.loadout.hero = heroBailu
	w.loadout.weapon = weaponStaff
	w.loadout.skills = []upgradeKind{upEdge, upCrit, upMove, upSlow}
	w.StartRun()
	w.BeginBattle()
	w.clearBattlefield()
	w.pending = nil
	w.spawnQueue = nil
	w.waveBreak = 1e9
	w.banner = ""
	w.bannerTime = 0
	pl = &w.player
	pl.hp = 18
	pl.maxHP = 100
	pl.energy = energyMax
	pl.dashCooldown = 0.7
	g.muted = true
	g.steps = 160
	g.ui.settle(w)
	g.ui.hpShown = 22
	g.ui.hpTrail = 82
	saveGameFrame(t, g, "battle_low_hp.png")

	// Pause layer with clickable action rows over the current battle.
	g.muted = false
	w.TogglePause()
	g.ui.settle(w)
	g.steps = 180
	saveGameFrame(t, g, "pause.png")

	// Stage 2 upgrade choice.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.BeginBattle()
	w.stage = 1
	w.state = stateUpgrade
	w.clearBattlefield()
	w.levels[upEdge] = 1
	w.levels[upDash] = 1
	w.choices = []upgradeKind{upHealth, upCrit, upEdge}
	w.player.hp = 87
	w.player.maxHP = 100
	w.kills = 16
	w.runTime = 143.2
	g.steps = 200
	saveGameFrame(t, g, "upgrade_stage2.png")

	// Stage 3 boss, enraged, with adds, bullets, slash energy ready.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 2
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.bossStarted = true
	w.showBanner("吞光魇 · 魇狂", 2.4)
	w.bannerTime = 1.1
	pl = &w.player
	pl.pos = vec{560, 518}
	pl.prev = pl.pos
	pl.facing = vec{0.45, -0.9}.norm()
	pl.energy = energyMax
	pl.hp = 64
	pl.attackStep = 0
	pl.attackDir = vec{0.45, -0.9}.norm()
	pl.attackElapsed = 0.115
	pl.attackTimer = 0.17
	pl.attackTotal = 0.30
	bossID := w.addEnemy(kindBoss, vec{704, 330})
	addA := w.addEnemy(kindMist, vec{470, 330})
	addB := w.addEnemy(kindMist, vec{792, 390})
	boss := &w.enemies[bossID]
	boss.maxHP = bossMaxHP
	boss.hp = 238
	boss.phase = 2
	boss.action = actTelegraph
	boss.actionTimer = 0.3
	boss.dir = aimAt(boss.pos, pl.pos, vec{0, 1})
	boss.flash = 0.06
	w.enemies[addA].hp = 18
	w.enemies[addB].hp = 30
	w.enemies[addB].action = actWindup
	for _, p := range []vec{{832, 262}, {886, 336}, {744, 530}, {642, 258}, {864, 410}, {500, 300}, {760, 430}} {
		dir := aimAt(p, pl.pos, vec{-1, 0})
		w.addProjectile(p, dir.scale(130), 9, 12, 4)
	}
	w.addPopup(vec{boss.pos.x, boss.pos.y - 78}, "25", popCream)
	w.addParticles(vec{boss.pos.x - 24, boss.pos.y + 8}, fxGold, 14, 220, 4)
	w.addShockwave(boss.pos, 110, 0.35, fxViolet)
	w.addArcGhost(pl.pos, pl.attackDir, 0)
	w.arcGhosts[len(w.arcGhosts)-1].age = 0.09
	w.addImpact(boss.pos.add(vec{-18, 16}), vec{-0.8, 0.55}, true, fxGold)
	w.impacts[len(w.impacts)-1].age = 0.06
	w.addSparks(boss.pos.add(vec{-18, 16}), vec{-0.8, 0.55}, fxCream, 8, 520, 0.55, 26)
	w.addEmbers(boss.pos, fxCream, 6, 100, 3.4)
	w.shake = 4
	g.steps = 240
	saveGameFrame(t, g, "stage3_boss.png")

	// Boss crossing the half-health threshold: phase-two gauge styling, the
	// visible half-health notch, trough fractures and the descending sweep.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 2
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.bossStarted = true
	w.banner = ""
	pl = &w.player
	pl.pos = vec{542, 504}
	pl.prev = pl.pos
	pl.facing = vec{0.55, -0.83}.norm()
	pl.energy = 58
	pl.hp = 72
	bossID = w.addEnemy(kindBoss, vec{706, 330})
	addA = w.addEnemy(kindMist, vec{410, 352})
	addB = w.addEnemy(kindMist, vec{836, 452})
	boss = &w.enemies[bossID]
	boss.maxHP = bossMaxHP
	boss.hp = 262
	boss.phase = 2
	boss.action = actPhaseShift
	boss.actionTimer = 0.48
	boss.dir = aimAt(boss.pos, pl.pos, vec{0, 1})
	boss.flash = 0.04
	w.enemies[addA].slowT = 1.2
	w.enemies[addA].slowDur = 2.4
	w.enemies[addA].slowStrength = 0.35
	for _, p := range []vec{{782, 382}, {650, 428}, {544, 320}} {
		dir := aimAt(p, pl.pos, vec{-1, 0})
		w.addProjectile(p, dir.scale(120), 9, 12, 4)
	}
	w.addShockwave(boss.pos, 130, 0.42, fxViolet)
	w.addParticles(vec{boss.pos.x - 10, boss.pos.y + 8}, fxViolet, 16, 230, 3.8)
	g.steps = 248
	saveGameFrame(t, g, "boss_phase_sweep.png")

	// Stage 3 lantern burst: the nova, rings, sparks and shockwaves emitted by
	// spending a full meter next to the boss and two mistlings.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 2
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.bossStarted = true
	w.showBanner("灯爆 · 星火涤夜", 2.2)
	w.bannerTime = 1.0
	pl = &w.player
	pl.pos = vec{560, 516}
	pl.prev = pl.pos
	pl.facing = vec{0.5, -0.86}.norm()
	pl.energy = energyMax
	pl.hp = 68
	bossID = w.addEnemy(kindBoss, vec{716, 342})
	addA = w.addEnemy(kindMist, vec{648, 452})
	addB = w.addEnemy(kindMist, vec{456, 454})
	boss = &w.enemies[bossID]
	boss.maxHP = bossMaxHP
	boss.hp = 372
	boss.phase = 2
	boss.action = actRest
	boss.actionTimer = 1.2
	w.enemies[addA].hp = 30
	w.enemies[addB].hp = 30
	w.tryUltimate(vec{0.5, -0.86})
	w.stepFX(0.115)
	g.steps = 260
	saveGameFrame(t, g, "stage3_burst.png")

	// Stage 2 third wave: crow, lantern imp, shield warden, paper dolls and
	// paperlets, with a fuse rune on the floor and friendly shots in flight.
	g = newNightGame(art, false, 42)
	w = g.w
	w.EnterSetup()
	w.loadout.weapon = weaponChakram
	w.loadout.skills = []upgradeKind{upEdge, upCrit, upDash, upMove}
	w.StartRun()
	w.stage = 1
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.showBanner("第三阵 · 纸偶与盾卫", 2.2)
	w.bannerTime = 1.1
	pl = &w.player
	pl.pos = vec{520, 500}
	pl.prev = pl.pos
	pl.facing = vec{0.9, -0.35}.norm()
	pl.energy = 64
	crow := w.addEnemy(kindCrow, vec{790, 280})
	w.enemies[crow].action = actTelegraph
	w.enemies[crow].actionTimer = 0.32
	w.enemies[crow].dir = aimAt(w.enemies[crow].pos, pl.pos, vec{-1, 0})
	imp := w.addEnemy(kindImp, vec{852, 432})
	w.enemies[imp].action = actWindup
	w.enemies[imp].actionTimer = 0.18
	w.enemies[imp].dir = aimAt(w.enemies[imp].pos, pl.pos, vec{-1, 0})
	warden := w.addEnemy(kindWarden, vec{724, 386})
	w.enemies[warden].action = actTelegraph
	w.enemies[warden].actionTimer = 0.36
	w.enemies[warden].dir = aimAt(w.enemies[warden].pos, pl.pos, vec{-1, 0})
	paper := w.addEnemy(kindPaper, vec{396, 340})
	w.addEnemy(kindPaperlet, vec{352, 452})
	w.addEnemy(kindPaperlet, vec{430, 470})
	w.enemies[paper].flash = 0.05
	w.addPopup(vec{w.enemies[paper].pos.x, w.enemies[paper].pos.y - 50}, "9", popCream)
	w.spawnHazard(vec{596, 560}, 95, 0.55, 18)
	w.addFriendlyProjectile(projectile{
		pos: vec{622, 452}, prev: vec{622, 452}, vel: vec{90, -42},
		radius: 24, damage: 12, life: 1.4, shape: projChakram, pierce: -1, outTimer: 0.2,
	})
	w.addFriendlyProjectile(projectile{
		pos: vec{498, 420}, prev: vec{498, 420}, vel: vec{-150, 60},
		radius: 14, damage: 22, life: 1.0, shape: projStar, pierce: -1,
	})
	w.addArcGhost(pl.pos, pl.facing, 0)
	w.arcGhosts[len(w.arcGhosts)-1].age = 0.07
	w.addImpact(vec{760, 380}, vec{-0.9, 0.35}, false, fxGold)
	w.impacts[len(w.impacts)-1].age = 0.05
	g.steps = 190
	saveGameFrame(t, g, "stage2_newfoes.png")

	// Stage-clear settlement panel for the second stage.
	g = newNightGame(art, false, 42)
	w = g.w
	w.EnterSetup()
	w.StartRun()
	w.stage = 1
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	pl = &w.player
	pl.pos = vec{560, 516}
	pl.prev = pl.pos
	pl.hp = 64
	w.stageTime = 86.4
	w.stageKills = 14
	w.stageQtes = 3
	w.stageHits = 2
	w.kills = 25
	w.runTime = 150.2
	w.attempts = 2
	w.route = routeWarm
	w.levels[upCadence] = 1
	pl.maxHP = w.stats().maxHP
	w.finishStage()
	if w.state != stateStageClear {
		t.Fatalf("stage-clear snapshot state = %v", w.state)
	}
	g.steps = 220
	w.selectRoute(routeHunt)
	w.toggleEncounter()
	saveGameFrame(t, g, "stage_clear.png")

	// Defeat.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 1
	w.state = stateBattle
	w.wave = 1
	w.route = routeHunt
	w.levels[upEdge] = 2
	w.kills = 19
	w.runTime = 171.6
	w.attempts = 3
	w.retries = 1
	w.player.hp = 9
	w.hurtPlayerFrom(18, w.player.pos, damageSource{enemy: uint8(kindImp), elite: eliteFury, attack: attackLightning})
	g.steps = 300
	saveGameFrame(t, g, "defeat.png")

	// Victory.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = len(stageDefs) - 1
	w.state = stateVictory
	w.stageSummaries = []stageSummary{{}, {stage: 1, route: routeWarm}, {stage: 2, route: routeHunt}, {stage: 3, route: routeHunt}, {stage: 4, route: routeWarm}}
	w.levels[upCadence] = 1
	w.levels[upUltDamage] = 1
	w.levels[upEdge] = 2
	w.levels[upDash] = 1
	w.kills = 89
	w.runQtes, w.runHits = 12, 7
	w.runTime = 311.4
	w.attempts = len(stageDefs) + 1
	w.retries = 1
	g.steps = 360
	saveGameFrame(t, g, "victory.png")

	// UI overhaul review snapshots: hover states, keyboard focus, reduced menus
	// and full 14-rune chip flow stress cases.
	g = newNightGame(art, false, 42)
	g.w.EnterSetup()
	g.ui.settle(g.w)
	g.ui.reduced = true
	g.steps = 123
	saveGameFrame(t, g, "title_reduced.png")

	g = newNightGame(art, false, 42)
	g.w.EnterSetup()
	g.ui.settle(g.w)
	g.ui.reduced = true
	g.steps = 77
	saveGameFrame(t, g, "setup_reduced.png")

	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 0
	w.state = stateUpgrade
	w.choices = []upgradeKind{upHealth, upCrit, upCadence}
	g.upgradeFocus = 1
	g.ui.settle(g.w)
	g.upgradeFocus = 1
	g.steps = 120
	saveGameFrame(t, g, "upgrade_keyboard_focus.png")

	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.BeginBattle()
	w.paused = true
	g.pauseFocus = 3
	g.pauseFocusVisible = true
	g.ui.settle(g.w)
	g.pauseFocus = 3
	g.pauseFocusVisible = true
	saveGameFrame(t, g, "pause_focus_row.png")

	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 2
	w.state = stateBattle
	for i := range w.levels {
		w.levels[i] = (i % 2) + 1
	}
	w.player.hp = 2
	w.hurtPlayerFrom(32, w.player.pos, damageSource{enemy: uint8(kindCandlePuppet), elite: eliteSwift, attack: attackMartyr})
	w.kills = 88
	w.runTime = 405.3
	saveGameFrame(t, g, "defeat_max_chips.png")

	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 2
	w.state = stateVictory
	for i := range w.levels {
		w.levels[i] = maxUpgradeLevel
	}
	w.kills = 142
	w.runTime = 512.8
	w.retries = 2
	saveGameFrame(t, g, "victory_max_chips.png")

	// Batch 3A review snapshots: Lv.3 mechanic rune draft + reroll button,
	// rune overview page 2 (kinds 15..23), and live rune zone/badge visuals.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 1
	w.state = stateUpgrade
	w.draftCtx = draftAdvanceStage
	w.freeRerolls = 1
	w.rerollTokens = 1
	w.nextRoute = routeHunt
	w.levels[upThunderCharge] = 1
	w.choices = []upgradeKind{upThunderCharge, upPierceCrit, upRange}
	g.upgradeFocus = 1
	g.ui.settle(g.w)
	g.upgradeFocus = 1
	g.steps = 120
	saveGameFrame(t, g, "upgrade_lv3_reroll.png")

	g = newNightGame(art, false, 42)
	g.w.EnterSetup()
	g.w.loadout.skills = []upgradeKind{upEdge, upPierceCrit, upCrit, upSlow}
	g.dispatchTarget(uiTarget{kind: targetSetupRuneGridOpen})
	g.dispatchTarget(uiTarget{kind: targetRuneGridNext})
	g.ui.settle(g.w)
	g.steps = 60
	saveGameFrame(t, g, "rune_grid_page2.png")

	g.runeGridOpen = false
	g.w.StartRun()
	g.w.stage, g.w.route = 2, routeHunt
	g.w.encounter, g.w.levels[upRange] = encounterPact, 1
	g.w.levels[upThunderCharge], g.w.levels[upMove] = 1, 1
	g.w.BeginBattle()
	g.w.TogglePause()
	g.pauseFocusVisible = true
	g.ui.settle(g.w)
	saveGameFrame(t, g, "pause_resonance.png")

	g = newNightGame(art, false, 42)
	w = g.w
	w.loadout.weapon = weaponStaff
	w.NewRun()
	w.levels[upUltSize], w.levels[upRange] = 1, 1
	w.stage, w.route, w.encounter = 1, routeWarm, encounterFestival
	g.ui.settle(w)
	saveGameFrame(t, g, "evolved_intro.png")
	w.BeginBattle()
	w.addEnemy(kindStone, vec{640, 248})
	w.firePrimary(vec{0, -1})
	for range 18 {
		w.Step(stepInput{})
	}
	g.ui.settle(w)
	saveGameFrame(t, g, "evolved_battle.png")

	g = newNightGame(art, false, 42)
	w = g.w
	w.loadout.hero, w.loadout.weapon = heroBailu, weaponGreatsword
	w.loadout.skills = []upgradeKind{upArmor, upEdge, upHealth, upRange}
	w.NewRun()
	w.stage, w.route = 1, routeHunt
	w.BeginBattle()
	w.player.comboIndex = 1
	w.startAttack(vec{0, -1})
	w.player.attackElapsed = 0.28
	w.player.attackTimer -= w.player.attackElapsed
	g.ui.settle(w)
	saveGameFrame(t, g, "evolved_heavy.png")

	// Batch 4A talents / cosmetics / presets modal review snapshot.
	g = newNightGame(art, false, 42)
	g.w.EnterSetup()
	{
		st := newProfileStore("")
		st.addShards(85)
		_, _ = st.upgradeTalent(talentEdge) // Lv1 edge
		g.attachProfile(st)
		g.ui.settle(g.w)
		g.openTalents()
		g.ui.settle(g.w)
	}
	g.steps = 90
	saveGameFrame(t, g, "talents_overlay.png")

	// Batch 4B 灯录 Hub tabs and codex review snapshots (seeded temp store).
	g = newNightGame(art, false, 42)
	{
		st := newProfileStore(t.TempDir() + "/hub_snap.json")
		st.mutate(func(p *profile) {
			p.Stats.Runs, p.Stats.Wins, p.Stats.BestStage = 18, 7, len(stageDefs)
			p.Stats.BestTime, p.Stats.TotalKills, p.Stats.TotalQtes = 232, 1420, 186
			p.Stats.NoHitStages, p.Stats.TotalSeconds, p.Stats.EliteKills = 12, 3820, 64
			p.Meta.Shards = 66
			p.Meta.LitAchievements = []string{"first-victory", "no-hit", "hundred-kills", "qte-adept", "rune-master"}
			p.Meta.EnemyCodexMask = (1 << kindMist) | (1 << kindStone) | (1 << kindBellPriest) | (1 << kindCandlePuppet)
			p.Meta.Mastery[0] = masteryEntry{Runs: 9, Wins: 4, BestClearSeconds: 238, BestAscensionClear: 260, BestAscensionLevel: 2}
			p.Meta.Mastery[7] = masteryEntry{Runs: 5, Wins: 2, BestClearSeconds: 249}
			for i := 0; i < 6; i++ {
				p.Meta.RecentRuns = append(p.Meta.RecentRuns, runRecord{
					Hero: i % 4, Weapon: (i * 2) % 6, StageReached: len(stageDefs) - (i % 2), Victory: i%2 == 0,
					Defeats: i % 3, Kills: 40 + i*9, Qtes: 4 + i, ClearSeconds: 180 + float64(i*13), TotalSeconds: 210 + float64(i*20),
					Mode: runModeNormal,
				})
			}
		})
		g.attachProfile(st)
		g.ui.settle(g.w)
		g.openRecords(false)
		g.ui.settle(g.w)
		saveGameFrame(t, g, "records_hub_achievements.png")

		g.setRecordsTab(recordsTabRecent)
		g.ui.settle(g.w)
		saveGameFrame(t, g, "records_hub_recent.png")

		g.setRecordsTab(recordsTabMastery)
		g.ui.settle(g.w)
		saveGameFrame(t, g, "records_hub_mastery.png")

		g.setRecordsTab(recordsTabCodex)
		g.codexCat = 0
		g.selectCodexIndex(int(kindBellPriest))
		g.ui.settle(g.w)
		saveGameFrame(t, g, "codex_enemy_detail.png")

		g.codexCat = 1
		g.selectCodexIndex(int(weaponBlade))
		g.ui.settle(g.w)
		saveGameFrame(t, g, "codex_weapon_detail.png")

		g.codexCat = 2
		g.selectCodexIndex(int(upStarSplash))
		g.ui.settle(g.w)
		saveGameFrame(t, g, "codex_rune_detail.png")
	}

	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.loadout.hero = heroQingzhi
	w.BeginBattle()
	w.levels[upEmberField] = 2
	w.levels[upAfterimage] = 2
	w.levels[upThunderCharge] = 2
	w.mech.thunderStacks = 2
	w.mech.qingzhiStacks = 3
	w.mech.qingzhiTimer = 3.0
	w.addEmberField(w.player.pos.add(vec{-60, 30}), 160, 2)
	w.addAfterimage(w.player.pos.add(vec{150, -40}), 2)
	w.queueXingliBolt()
	w.queueXingliBolt()
	w.flushPendingShots()
	for i := 0; i < 24; i++ {
		w.Step(stepInput{})
	}
	g.ui.settle(g.w)
	saveGameFrame(t, g, "battle_mech_zones.png")

	// Batch 3B-1 review snapshot: priest chant links + bell shields, candle
	// puppet ignition blast circle, elite vector emblems and lamp-dew drops.
	g = newNightGame(art, false, 43)
	w = g.w
	w.NewRun()
	w.loadout.hero = heroBailu
	w.loadout.weapon = weaponBow
	w.stage = 2
	w.wave = 1
	w.state = stateBattle
	w.clearBattlefield()
	w.waveBreak = 1e9
	w.showBanner("灯冢来使 · 铃音与烛火", 1.6)
	w.bannerTime = 1.4
	w.player.pos = vec{640, 450}
	w.player.prev = w.player.pos
	w.player.hp, w.player.maxHP = 102, 120
	w.player.energy = 72

	priestID := w.addEnemy(kindBellPriest, vec{500, 350})
	priestE := enemyByID(w, priestID)
	priestE.action = actBellChant
	priestE.actionTimer = 0.58
	priestE.targetPos = priestE.pos

	s1 := w.addEnemy(kindStone, vec{640, 300})
	s2 := w.addEnemy(kindStone, vec{340, 390})
	w.addEnemy(kindBellPriest, vec{360, 330})
	mustSetBellShield(w, s1, 3.8)
	mustSetBellShield(w, s2, 4.1)

	pupID := w.addEnemy(kindCandlePuppet, vec{840, 430})
	w.spawnHazardFrom(enemyByID(w, pupID).source(attackIgnition), vec{840, 430}, candleBlastRadius, 0.52, 18, pupID+1)
	pupE := enemyByID(w, pupID)
	pupE.action = actIgnite
	pupE.actionTimer = 0.52

	w.addEliteEnemy(kindWarden, vec{930, 330}, eliteFury)
	w.addEliteEnemy(kindCrow, vec{260, 480}, eliteSwift)
	w.addEliteEnemy(kindMist, vec{960, 520}, eliteGlow)
	w.spawnLampDew(vec{540, 520})
	w.spawnLampDew(vec{580, 540})

	g.ui.settle(g.w)
	saveGameFrame(t, g, "battle_b3_newfoes.png")

	// Batch 3B-2 review snapshots: stage 4 lamp-tomb floor with drifting warm
	// tide zone, and Xuanming's phase-2 spiral wave 1 / wave 2 telegraphs.
	g = newNightGame(art, false, 44)
	w = g.w
	w.NewRun()
	w.loadout.hero = heroXingli
	w.loadout.weapon = weaponBow
	w.stage = 3
	w.wave = 1
	w.state = stateBattle
	w.clearBattlefield()
	w.waveBreak = 1e9
	w.resetLampTide()
	w.showBanner("第四关 · 永夜灯冢", 1.6)
	w.bannerTime = 1.4
	w.player.pos = w.tidePos.add(vec{10, 20})
	w.player.prev = w.player.pos
	w.player.maxHP, w.player.hp = 100, 86
	w.player.energy = 58
	w.addEnemy(kindBellPriest, w.player.pos.add(vec{-170, -120}))
	w.addEnemy(kindStone, w.player.pos.add(vec{-110, -90}))
	w.addEnemy(kindCandlePuppet, w.player.pos.add(vec{180, -90}))
	w.addEliteEnemy(kindMist, w.player.pos.add(vec{140, 80}), eliteGlow)
	g.ui.settle(g.w)
	saveGameFrame(t, g, "stage4_tide_battle.png")

	for _, wave2 := range []bool{false, true} {
		g = newNightGame(art, false, 45)
		w = g.w
		w.NewRun()
		w.loadout.hero = heroBailu
		w.loadout.weapon = weaponGreatsword
		w.stage = 3
		w.state = stateBattle
		w.clearBattlefield()
		w.waveBreak = 1e9
		w.resetLampTide()
		w.tideTime = 6.0
		w.tidePos = w.computeTidePos(w.tideTime)
		w.player.pos = vec{640, 505}
		w.player.prev = w.player.pos
		w.player.hp, w.player.maxHP = 112, 145
		xid := w.addEnemy(kindXuanming, vec{640, 270})
		bx := enemyByID(w, xid)
		bx.phase = 2
		bx.hp = bx.maxHP * 2 / 5
		bx.ringOffset = math.Pi / 2 // rays pointing roughly down toward player band
		if wave2 {
			bx.action = actChase
			bx.spiralSecondAngle = bx.ringOffset + math.Pi/xuanmingSpiralCount
			bx.spiralSecondTimer = 0.27
			g.ui.settle(g.w)
			saveGameFrame(t, g, "xuanming_wave2_telegraph.png")
		} else {
			bx.action = actSpiralWindup
			bx.actionTimer = xuanmingSpiralWindup * 0.55
			g.ui.settle(g.w)
			saveGameFrame(t, g, "xuanming_wave1_telegraph.png")
		}
	}

	// Batch 8 review snapshot: stage 5 tide-gate floor with the periodic
	// tidal-rift hazard and Tide Warden's phase-two three-circle telegraph.
	g = newNightGame(art, false, 46)
	w = g.w
	w.NewRun()
	w.loadout.hero = heroBailu
	w.loadout.weapon = weaponGreatsword
	w.stage = 4
	w.wave = len(stageDefs[w.stage].waves) - 1
	w.state = stateBattle
	w.clearBattlefield()
	w.waveBreak = 1e9
	w.resetRiftTide()
	w.riftCooldown = 0.2
	w.player.pos = vec{640, 505}
	w.player.prev = w.player.pos
	w.player.hp, w.player.maxHP = 112, 145
	w.player.energy = 58
	w.addEnemy(kindBellPriest, vec{500, 350})
	tideID := w.addEnemy(kindTideWarden, vec{640, 270})
	tide := enemyByID(w, tideID)
	tide.phase = 2
	tide.hp = tide.maxHP * 2 / 5
	w.startTideWardenBurst(tide)
	elapsed := tide.windupDur * .65
	tide.actionTimer -= elapsed
	for i := range w.hazards {
		w.hazards[i].fuse -= elapsed
	}
	g.ui.settle(g.w)
	saveGameFrame(t, g, "stage5_rift_battle.png")

	// Batch 1B telegraph previews: locked-direction boss fan windup and the
	// fixed-ray phase-two ring windup, rendered from production draw code.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 2
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.bossStarted = true
	w.showBanner("扇面预警 · 方向锁定", 1.6)
	w.bannerTime = 1.2
	pl = &w.player
	pl.pos = vec{640, 470}
	pl.prev = pl.pos
	pl.hp = 96
	bossID = w.addEnemy(kindBoss, vec{640, 250})
	boss = &w.enemies[bossID]
	boss.phase = 1
	boss.action = actFanWindup
	boss.actionTimer = 0.2
	boss.dir = aimAt(boss.pos, pl.pos, vec{0, 1})
	w.addTelegraphSnapshotExtras()
	g.steps = 120
	saveGameFrame(t, g, "boss_fan_telegraph.png")

	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 2
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 2
	w.bossStarted = true
	w.showBanner("魇狂 · 环弹预警", 1.6)
	w.bannerTime = 1.2
	pl = &w.player
	pl.pos = vec{720, 460}
	pl.prev = pl.pos
	pl.hp = 88
	bossID = w.addEnemy(kindBoss, vec{640, 350})
	boss = &w.enemies[bossID]
	boss.phase = 2
	boss.hp = 240
	boss.action = actRingWindup
	boss.actionTimer = 0.24
	boss.ringOffset = 0.19
	w.addTelegraphSnapshotExtras()
	g.steps = 122
	saveGameFrame(t, g, "boss_ring_telegraph.png")

	// Lamp imp windup: target circle (95px) locked on the spot below keeper
	// while keeper has already stepped away from it.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.stage = 1
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 1
	w.bannerTime = 0
	pl = &w.player
	pl.pos = vec{520, 430}
	pl.prev = pl.pos
	impID := w.addEnemy(kindImp, vec{790, 360})
	impE := &w.enemies[impID]
	impE.action = actWindup
	impE.actionTimer = 0.14
	impE.targetPos = vec{560, 430}
	g.steps = 124
	saveGameFrame(t, g, "imp_landing_telegraph.png")

	// Settings overlay (Batch 2C-1): two-column controls and keybind row, plus
	// the key-capture prompt state.
	g = newNightGame(art, false, 42)
	g.w.state = stateTitle
	g.settingsOpen = true
	g.settingsReturnToPause = false
	g.prefs.ReducedMotion = true
	g.prefs.ShakeScale = 0.5
	g.ui.reduced = false
	g.ui.settle(g.w)
	g.ui.reduced = false
	g.steps = 120
	saveGameFrame(t, g, "settings_overlay.png")

	g = newNightGame(art, false, 42)
	g.w.state = stateBattle
	g.w.paused = true
	g.settingsOpen = true
	g.settingsReturnToPause = true
	g.bindCapture = bindDash
	g.ui.settle(g.w)
	g.steps = 130
	saveGameFrame(t, g, "settings_rebind_capture.png")

	// Non-blocking tutorial card in live battle and rune overview grid.
	g = newNightGame(art, false, 42)
	w = g.w
	w.NewRun()
	w.state = stateBattle
	w.clearBattlefield()
	w.wave = 0
	w.pending = []pendingSpawn{{kind: kindMist, pos: vec{520, 330}, timer: 0.4}}
	pl = &w.player
	pl.pos = vec{620, 460}
	pl.prev = pl.pos
	g.tutorialActive = true
	g.tutorialStep = 0
	g.ui.settle(g.w)
	g.steps = 80
	saveGameFrame(t, g, "tutorial_card.png")

	g = newNightGame(art, false, 42)
	g.w.EnterSetup()
	g.runeGridOpen = true
	g.setupSlot = 1
	g.ui.settle(g.w)
	g.steps = 80
	saveGameFrame(t, g, "setup_rune_grid.png")

	// Batch 4C review snapshots: Setup entry button, Ascension modal (A0..A5),
	// custom seed editing state, and Daily challenge with claimed first win.
	chStore := newProfileStore(filepath.Join(t.TempDir(), "challenge_snap.json"))
	chStore.mutate(func(p *profile) {
		p.Meta.AscensionUnlocked = 3
		p.Meta.AscensionBestTime = [6]float64{142, 158, 176, 0, 0, 0}
		p.Meta.AscensionWins = [6]int{4, 2, 1, 0, 0, 0}
	})

	g = newNightGame(art, false, 42)
	g.attachProfile(chStore)
	g.w.EnterSetup()
	g.selectedAscension = 2
	g.setupMode = runModeNormal
	g.steps = 80
	g.ui.settle(g.w)
	saveGameFrame(t, g, "setup_challenge_entry.png")

	g.openChallenge()
	g.selectChallengeAscension(2)
	g.ui.settle(g.w)
	g.steps = 80
	saveGameFrame(t, g, "challenge_modal_ascension.png")

	g.customSeedInput = "LANTERN7"
	g.setChallengeMode(runModeCustom)
	g.beginSeedEdit()
	g.ui.settle(g.w)
	g.steps = 80
	saveGameFrame(t, g, "challenge_modal_seed_editing.png")

	g.finishSeedEdit(true)
	chStore.mutate(func(p *profile) { p.Meta.DailyFirstWinDate = g.localDateStr() })
	g.setChallengeMode(runModeDaily)
	g.ui.settle(g.w)
	g.steps = 80
	saveGameFrame(t, g, "challenge_modal_daily.png")

	g.dailyDateOverride = "2026-05-20"
	g.closeChallenge()
	if !g.startRunFromSetup() {
		t.Fatal("startRunFromSetup failed in daily intro snapshot setup")
	}
	g.ui.settle(g.w)
	g.steps = 80
	saveGameFrame(t, g, "challenge_intro_daily.png")
}

func mustSetBellShield(w *world, id int, dur float64) {
	if e := enemyByID(w, id); e != nil {
		e.bellShieldT = dur
	}
}
