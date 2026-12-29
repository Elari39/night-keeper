package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestEncounterDeckAndIndependentStreams(t *testing.T) {
	var seen [encounterCount]bool
	for seed := range uint64(48) {
		a, b := newWorld(seed), newWorld(seed)
		a.NewRun()
		b.NewRun()
		var used [encounterCount]bool
		for stage := range len(stageDefs) {
			for _, w := range []*world{a, b} {
				w.BeginBattle()
				w.finishStage()
			}
			if stage == len(stageDefs)-1 {
				if a.offer.kind != encounterNone || a.toggleEncounter() {
					t.Fatal("final clear offered an encounter")
				}
				a.ContinueStageClear()
				if a.state != stateVictory {
					t.Fatal("final clear did not reach victory")
				}
				break
			}
			o := a.offer
			if o.kind == encounterNone || used[o.kind] || o != b.offer || o.accepted {
				t.Fatalf("seed %d stage %d: unexpected offers %+v %+v", seed, stage, o, b.offer)
			}
			seen[o.kind], used[o.kind] = true, true
			if !a.toggleEncounter() || !a.toggleEncounter() || a.offer != o || a.rollEncounter() != o {
				t.Fatal("preview changed offer or could not be cancelled")
			}
			if o.kind == encounterMerchant && (o.rune >= upgradeCount || a.levels[o.rune] <= 0 || a.levels[o.rune] >= maxUpgradeLevel) {
				t.Fatalf("invalid merchant offer %+v", o)
			}
			a.ContinueStageClear()
			b.ContinueStageClear()
			if !slices.Equal(a.choices, b.choices) || a.rng.Uint64() != b.rng.Uint64() || a.combatRng.Uint64() != b.combatRng.Uint64() || a.fxRng.Uint64() != b.fxRng.Uint64() || a.draftRng.Uint64() != b.draftRng.Uint64() {
				t.Fatalf("seed %d: previews perturbed gameplay", seed)
			}
			a.ChooseUpgrade(0)
			b.ChooseUpgrade(0)
		}
	}
	for k := encounterFestival; k < encounterCount; k++ {
		if !seen[k] {
			t.Errorf("encounter %d never appeared", k)
		}
	}
}

func TestEncounterTradeView(t *testing.T) {
	for _, width := range []int{960, 1280} {
		h := newHarness(t, 71, width, width*9/16)
		h.startWithSpace()
		w := h.g.w
		clearViaTransition(h)
		w.offer = encounterOffer{kind: encounterMarket}
		w.player.hp = marketCost
		click := func() {
			r := encounterRect()
			h.tt.ClickAt(h.viewPoint(r.x+r.w/2, r.y+r.h/2))
			h.tick()
		}
		click()
		h.key(ui.KeyE)
		if w.state != stateStageClear || w.offer.accepted {
			t.Fatal("unaffordable click must not continue or allow lethal payment")
		}
		w.player.hp++
		click()
		if !w.offer.accepted || w.player.hp != marketCost+1 || w.rerollTokens != 0 {
			t.Fatal("click did not preview trade")
		}
		h.key(ui.KeyE)
		if w.offer.accepted {
			t.Fatal("E did not cancel trade")
		}
		h.key(ui.Key2)
		h.key(ui.KeyE)
		h.key(ui.KeyEnter)
		w.ContinueStageClear()
		if w.state != stateUpgrade || w.encounter != encounterMarket || w.player.hp != 1 || w.rerollTokens != marketTokens+1 || w.rerollDropsEarned != 0 || w.stageHits != 0 || w.runHits != 0 || w.toggleEncounter() {
			t.Fatal("hunt and market must each pay once without battle hits or drops")
		}
		h.key(ui.Key1)
		h.key(ui.KeyEnter)
		h.key(ui.KeyEscape)
		h.key(ui.KeyR)
		if w.state != stateBattle || w.rerollTokens != marketTokens+1 || w.player.hp != w.player.maxHP {
			t.Fatal("retry repeated market")
		}
	}
}

func TestEncounterMerchantAndFullRanks(t *testing.T) {
	w := newWorld(82)
	w.NewRun()
	w.BeginBattle()
	w.finishStage()
	w.offer = encounterOffer{kind: encounterMerchant, rune: upHealth}
	before := w.player
	if !w.toggleEncounter() {
		t.Fatal("merchant unavailable")
	}
	w.ContinueStageClear()
	if w.levels[upHealth] != 2 || w.player.hp != before.hp-merchantCost+25 || w.player.maxHP != before.maxHP+25 || len(w.choices) != 3 {
		t.Fatal("merchant failed to apply health increase and retain draft")
	}
	w.ChooseUpgrade(0)
	w.BeginBattle()
	w.finishStage()
	for i := range w.levels {
		w.levels[i] = maxUpgradeLevel
	}
	w.offer = encounterOffer{kind: encounterMerchant, rune: upgradeCount}
	if w.toggleEncounter() || w.offerText() == "" {
		t.Fatal("empty merchant deal")
	}
	w.offer = encounterOffer{kind: encounterMerchant, rune: upEdge, accepted: true}
	hp := w.player.hp
	w.ContinueStageClear()
	if w.state != stateIntro || w.stage != 2 || w.player.hp != hp || w.levels[upEdge] != maxUpgradeLevel {
		t.Fatal("invalid merchant purchase charged or blocked all-maxed advance")
	}
}

func TestEncounterModifierLifetimeAndPreview(t *testing.T) {
	for _, kind := range []encounterKind{encounterFestival, encounterPact} {
		w := newWorld(51)
		w.NewRun()
		w.BeginBattle()
		w.finishStage()
		w.offer = encounterOffer{kind: kind}
		base := w.stats()
		if !w.toggleEncounter() || w.stats() != base {
			t.Fatal("preview mutated stats")
		}
		w.ContinueStageClear()
		got := w.stats()
		if kind == encounterFestival {
			if got.dashCDMul != base.dashCDMul*1.15 || !strings.Contains(w.upgradePreview(upDash), "0.94") {
				t.Errorf("festival mismatch: %v / %s", got, w.upgradePreview(upDash))
			}
		} else if got.primaryDamageMul != base.primaryDamageMul*1.25 || got.damageTakenMul != 1.2 || !strings.Contains(w.upgradePreview(upEdge), "1.56") || !strings.Contains(w.upgradePreview(upArmor), "1.20") {
			t.Fatalf("pact mismatch: %v", got)
		}
		w.choices = []upgradeKind{upCrit}
		w.ChooseUpgrade(0)
		w.BeginBattle()
		for range 2 {
			if w.encounter != kind || (w.player.energy == festivalEnergy) != (kind == encounterFestival) {
				t.Fatal("effect lost on entry/retry")
			}
			w.hurtPlayer(999, vec{})
			w.RetryStage()
		}
		w.finishStage()
		w.ContinueStageClear()
		if w.encounter != encounterNone || w.stats() != computeStatsWithMeta(w.loadout.hero, w.levels, w.metaBonuses) {
			t.Fatal("effect leaked into later draft")
		}
		w.ToTitle()
		if w.encounter != encounterNone || w.offer != (encounterOffer{}) {
			t.Fatal("offer leaked out of run")
		}
	}
}
