package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRouteChoiceViewAndSettlement(t *testing.T) {
	for _, width := range []int{960, 1280} {
		h := newHarness(t, 212, width, 720)
		store, _ := attachTestProfile(t, h)
		h.startWithSpace()
		w := h.g.w
		clearViaTransition(h)
		if w.nextRoute != routeWarm || w.route != routeNone {
			t.Fatal("first clear should suggest warm route")
		}
		h.key(ui.KeyRight)
		if w.nextRoute != routeHunt {
			t.Fatal("right did not select hunt")
		}
		h.key(ui.KeyA)
		if w.nextRoute != routeWarm {
			t.Fatal("A did not switch back to warm")
		}
		click := func(r boxRect) {
			h.tt.ClickAt(h.viewPoint(r.x+r.w/2, r.y+r.h/2))
			h.tick()
		}
		click(stageRouteRect(routeHunt))
		if w.state != stateStageClear || w.nextRoute != routeHunt || w.rerollTokens != 0 {
			t.Fatal("click should only preview the selected route")
		}
		click(stageClearCTARect())
		if w.state != stateUpgrade || w.rerollTokens != 1 || w.freeRerolls != 1 || w.selectRoute(routeWarm) {
			t.Fatal("route or reroll reward was not locked on confirmation")
		}
		h.key(ui.KeyR)
		if w.freeRerolls != 0 || w.rerollTokens != 1 || w.nextRoute != routeHunt {
			t.Fatal("reroll spent the hunt token before the free reroll or changed route")
		}
		h.key(ui.Key1)
		h.key(ui.KeyEnter)
		if w.state != stateBattle || w.route != routeHunt || w.nextRoute != routeNone {
			t.Fatal("draft did not transfer the route to the next stage")
		}
		w.stepSpawns(1)
		var extra *enemy
		for i := range w.enemies {
			if w.enemies[i].elite == eliteSwift {
				extra = &w.enemies[i]
			}
		}
		if extra == nil || extra.kind != kindMist {
			t.Fatal("extra hunt elite did not spawn")
		}
		before := store.metaSnapshot().Shards
		w.killEnemy(extra)
		h.key(ui.KeyEscape)
		h.key(ui.KeyR)
		if w.route != routeHunt || w.rerollTokens != 1 || store.statsSnapshot().EliteKills != 1 || store.metaSnapshot().Shards != before+eliteShardReward {
			t.Fatal("manual retry lost the route, repeated its bonus or missed elite settlement")
		}
		dieOnNextTouch(h)
		h.key(ui.KeyR)
		if w.route != routeHunt || w.rerollTokens != 1 || store.statsSnapshot().EliteKills != 1 {
			t.Fatal("death retry duplicated the route reward or lost the route")
		}
		clearViaTransition(h)
		if w.nextRoute != routeWarm || w.stageSummaries[1].route != routeHunt {
			t.Fatal("clear must retain history and default to warm again")
		}
		h.key(ui.Key2)
		h.key(ui.Key1)
		h.key(ui.KeySpace)
		h.key(ui.Key1)
		if w.route != routeWarm || w.rerollTokens != 1 {
			t.Fatal("switching routes before confirming paid a spurious hunt token")
		}
	}
}

func TestRouteWarmHealingBoundaries(t *testing.T) {
	w := newWorld(15)
	w.NewRun()
	w.BeginBattle()
	w.finishStage()
	w.ContinueStageClear()
	w.choices = []upgradeKind{upHealth}
	w.ChooseUpgrade(0)
	w.BeginBattle()
	p := &w.player
	p.hp = 42
	for wave, want := range []int{57, 72} {
		w.clearBattlefield()
		w.wave = wave
		w.progress()
		w.progress()
		if p.hp != want || w.healPopupAcc != 15 || w.waveBreak <= 0 {
			t.Fatalf("wave %d: healed to %d, want %d once", wave, p.hp, want)
		}
	}
	w.clearBattlefield()
	w.wave = 2
	w.progress()
	if w.state != stateStageClear || p.hp != 117 {
		t.Fatalf("final wave must grant only the usual clear recovery: %d", p.hp)
	}
	for _, route := range []stageRoute{routeNone, routeHunt, routeWarm} {
		w.route = route
		p.hp = p.maxHP - 1
		w.onWaveBreak()
		want := p.maxHP - 1
		if route == routeWarm {
			want++
		}
		if p.hp != want {
			t.Fatalf("route %d: hp=%d want %d", route, p.hp, want)
		}
	}
}

func TestRouteHuntSpawnsAndSeedIsolation(t *testing.T) {
	warm, hunt := newWorld(77), newWorld(77)
	for _, w := range []*world{warm, hunt} {
		w.runMode, w.affixNeg = runModeCustom, 3 // 无援
		w.NewRun()
		w.BeginBattle()
		w.rerollDropsEarned = maxRerollDropsPerRun
	}
	for stage := 1; stage < len(stageDefs); stage++ {
		for _, w := range []*world{warm, hunt} {
			w.finishStage()
			if w.selectRoute(routeNone) || w.selectRoute(9) {
				t.Fatal("invalid route accepted")
			}
			if w == hunt {
				w.selectRoute(routeHunt)
				for k := range upgradeKind(upgradeCount) {
					w.newResonances(k)
				}
			}
			w.ContinueStageClear()
			w.ContinueStageClear()
		}
		if !slices.Equal(warm.choices, hunt.choices) || warm.freeRerolls != 0 || hunt.freeRerolls != 0 ||
			warm.rerollTokens != 0 || hunt.rerollTokens != stage || hunt.rerollDropsEarned != maxRerollDropsPerRun {
			t.Fatalf("stage %d: token or RNG mismatch", stage)
		}
		for _, w := range []*world{warm, hunt} {
			w.ChooseUpgrade(0)
			w.BeginBattle()
		}
		for wave := range stageDefs[stage].waves {
			if wave > 0 {
				for _, w := range []*world{warm, hunt} {
					w.clearBattlefield()
					w.startWave(wave)
				}
			}
			base := len(warm.pending)
			if hunt.spawnAngle != warm.spawnAngle || !slices.Equal(hunt.spawnQueue, warm.spawnQueue) ||
				len(hunt.pending) < base || !slices.Equal(warm.pending, hunt.pending[:base]) {
				t.Fatal("hunt altered normal wave schedule or RNG")
			}
			if wave < 2 {
				if len(hunt.pending) != base+1 {
					t.Fatalf("missing extra elite on stage %d wave %d", stage, wave)
				}
				e := hunt.pending[base]
				if e.elite != [2]uint8{eliteSwift, eliteFury}[wave] || e.kind != stageDefs[stage].huntFoes[wave] || !hunt.insideArenaP(e.pos) || e.timer <= 0 {
					t.Fatalf("unexpected hunt spawn: %+v", e)
				}
			} else if len(hunt.pending) != base {
				t.Fatal("hunt affected final wave")
			}
		}
	}
	hunt.finishStage()
	if hunt.selectRoute(routeHunt) || hunt.canPickRoute() {
		t.Fatal("offered route on final stage")
	}
	hunt.ContinueStageClear()
	if hunt.state != stateVictory || hunt.rerollTokens != 4 || routeHistory(hunt.stageSummaries) != "猎夜道 → 猎夜道 → 猎夜道 → 猎夜道" {
		t.Fatal("incorrect route history or final stage payout")
	}
	hunt.NewRun()
	if hunt.route != routeNone || hunt.nextRoute != routeNone || hunt.rerollTokens != 0 || len(hunt.stageSummaries) != 0 {
		t.Fatal("route state leaked across runs")
	}
}

func TestRouteHuntWithNoFreeRerollOrNoDraft(t *testing.T) {
	for _, maxed := range []bool{false, true} {
		w := newWorld(61)
		w.runMode, w.affixNeg = runModeDaily, 3
		w.NewRun()
		w.BeginBattle()
		if maxed {
			for k := range w.levels {
				w.levels[k] = maxUpgradeLevel
			}
		}
		w.finishStage()
		w.selectRoute(routeHunt)
		w.ContinueStageClear()
		if !maxed {
			if !w.RerollDraft() || w.rerollTokens != 0 || w.RerollDraft() {
				t.Fatal("无援 must allow spending exactly one hunt token")
			}
			w.ChooseUpgrade(0)
		}
		if w.state != stateIntro || w.stage != 1 || w.route != routeHunt {
			t.Fatal("route lost during draft transition")
		}
	}
}
