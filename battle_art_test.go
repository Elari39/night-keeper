package main

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"
)

func battleArtFixture(t *testing.T, hero heroKind, weapon weaponKind, stage int) *nightGame {
	t.Helper()
	g := newNightGame(mustArt(t), false, 7325)
	w := g.w
	w.loadout.hero, w.loadout.weapon = hero, weapon
	w.NewRun()
	w.state = stateBattle
	w.clearBattlefield()
	w.stage = stage
	w.waveBreak = 1e9
	w.banner = ""
	w.bannerTime = 0
	w.player.pos = vec{600, 400}
	w.player.prev = w.player.pos
	w.player.facing = vec{1, 0}
	g.prefs.ShakeScale = 0
	g.ui.settle(w)
	return g
}

func TestBattleArtSnapshots(t *testing.T) {
	if testing.Short() {
		t.Skip("snapshot render skipped in -short")
	}
	for _, tc := range []struct {
		name     string
		hero     heroKind
		weapon   weaponKind
		stage    int
		reduced  bool
		ultimate bool
	}{
		{"blade_crescent", heroXingli, weaponBlade, 0, false, false},
		{"greatsword_crescent", heroBailu, weaponGreatsword, 2, false, false},
		{"greatsword_reduced", heroBailu, weaponGreatsword, 2, true, false},
		{"sword_seal_danger", heroXingli, weaponBlade, 4, false, true},
		{"sun_arrow", heroFeiyue, weaponBow, 1, false, true},
		{"star_seal", heroQingzhi, weaponStaff, 3, false, true},
		{"star_seal_reduced", heroQingzhi, weaponStaff, 3, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := battleArtFixture(t, tc.hero, tc.weapon, tc.stage)
			g.ui.reduced = tc.reduced
			w := g.w
			w.addEnemy(kindMist, vec{335, 445})
			w.addEnemy(kindCrow, vec{790, 300})
			w.addEnemy(kindStone, vec{855, 490})
			if tc.ultimate {
				w.player.energy = energyMax
				w.tryUltimate(vec{1, -0.18})
				w.stepFX(0.12)
				w.stepProjectiles(0.12)
			} else {
				w.startAttack(vec{1, 0})
				def := w.currentSlashDef()
				w.player.attackElapsed = def.activeStart + 0.75*(def.activeEnd-def.activeStart)
				w.player.attackTimer = def.duration - w.player.attackElapsed
			}
			if tc.name == "sword_seal_danger" {
				g.prefs.HighContrast = true
				g.prefs.Colorblind = true
				w.spawnHazard(vec{700, 468}, 73, 0.55, 19)
				w.addProjectile(vec{547, 520}, vec{90, -20}, 10, 12, 4)
			}
			saveGameFrame(t, g, "art_"+tc.name+".png")
		})
	}
	t.Run("xingli_passive", func(t *testing.T) {
		g := battleArtFixture(t, heroXingli, weaponBlade, 4)
		w := g.w
		w.addEnemy(kindStone, vec{900, 360})
		w.onHeroNetEnergyGained(xingliEnergyPerBolt)
		w.flushPendingShots()
		w.stepProjectiles(0.18)
		if len(w.projectiles) != 1 || !w.projectiles[0].homing {
			t.Fatal("snapshot requires an actual homing star")
		}
		saveGameFrame(t, g, "art_xingli_passive.png")
	})
}

func TestBattleArtReducedKeepsSkillSilhouette(t *testing.T) {
	g := battleArtFixture(t, heroQingzhi, weaponStaff, 3)
	w := g.w
	w.player.energy = energyMax
	w.tryUltimate(vec{1, 0})
	w.stepFX(0.12)
	blank := renderEffectCanvas(t, func(*ui.Painter) {})
	standard := renderEffectCanvas(t, g.drawBursts)
	g.ui.reduced = true
	reduced := renderEffectCanvas(t, g.drawBursts)
	if bytes.Equal(standard.Pix, reduced.Pix) || bytes.Equal(reduced.Pix, blank.Pix) {
		t.Fatal("reduced effects should preserve the geometric skill cue and remove its bloom")
	}
	if countImageDifferencesInRect(reduced, blank, 490, 290, 710, 510) >=
		countImageDifferencesInRect(standard, blank, 490, 290, 710, 510) {
		t.Fatal("reduced spell cue should cover fewer pixels")
	}
}
