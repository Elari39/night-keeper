package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDraftFocusTagTieBreakAndWeights(t *testing.T) {
	if got := draftFocusTag([]upgradeKind{upEdge, upRange, upQte, upHealth}); got != tagPrimary {
		t.Fatalf("dominant tag = %v, want tagPrimary", got)
	}
	// Default loadout has 4 distinct single-tag runes -> tie breaks to lowest bit (tagPrimary).
	if got := draftFocusTag(defaultLoadout().skills); got != tagPrimary {
		t.Fatalf("default loadout focus = %v, want tagPrimary", got)
	}
	w := newWorld(11)
	w.NewRun()
	w.draftFocus = tagPrimary
	wOwned := w.draftWeightFor(upEdge) // level 1 (starting rune)
	wNew := w.draftWeightFor(upAfterimage)
	_ = wNew
	if wOwned <= 100 {
		t.Fatalf("owned rune weight = %d, want > base", wOwned)
	}
}

func TestDraftFocusPreviewAndReroll(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tag    runeTag
		count  int
		skills []upgradeKind
	}{
		{"主武", tagPrimary, 1, defaultLoadout().skills},
		{"暴击", tagCrit, 3, []upgradeKind{upCrit, upThunderCharge, upPierceCrit, upMove}},
		{"闪避", tagQTE, 3, []upgradeKind{upQte, upAfterimage, upReverseQi, upHealth}},
		{"斩弹", tagCut, 2, []upgradeKind{upCutWave, upBladeQuake, upHealth, upMove}},
		{"绝技", tagUlt, 3, []upgradeKind{upEnergy, upUltDamage, upEmberField, upHealth}},
		{"生存", tagSurvival, 3, []upgradeKind{upHealth, upLeech, upArmor, upMove}},
		{"机动", tagMobility, 3, []upgradeKind{upDash, upMove, upReverseQi, upEnergy}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, control := newWorld(122), newWorld(122)
			for _, v := range []*world{w, control} {
				v.loadout.skills = slices.Clone(tc.skills)
				v.NewRun()
				v.BeginBattle()
				v.finishStage()
			}
			if tag, n := draftFocusFor(w.loadout.skills); tag != tc.tag || n != tc.count || w.draftFocus != tag {
				t.Fatalf("setup focus = %v (%d), run focus = %v", tag, n, w.draftFocus)
			}
			if got := setupFocusLabel(w.loadout); !strings.Contains(got, tc.name+"流") {
				t.Fatalf("setup preview = %q", got)
			}
			w.ContinueStageClear()
			control.ContinueStageClear()
			for round := range 2 {
				if round == 1 && (!w.RerollDraft() || !control.RerollDraft()) {
					t.Fatal("free reroll failed")
				}
				label := draftFocusLabel(w)
				if !strings.Contains(label, tc.name+"流") || !strings.Contains(label, "至少") ||
					!slices.ContainsFunc(w.choices, w.matchesDraftFocus) {
					t.Fatalf("round %d: %q choices %v", round, label, w.choices)
				}
				if !slices.Equal(w.choices, control.choices) {
					t.Fatalf("preview changed choices: %v vs %v", w.choices, control.choices)
				}
			}
			if w.draftRng.Uint64() != control.draftRng.Uint64() {
				t.Fatal("preview consumed draft randomness")
			}
		})
	}
}

func TestDraftFocusFollowsGridAndPreset(t *testing.T) {
	if got := runeTagLabel(runeTagsFor(upReverseQi)); got != "闪避 · 机动" {
		t.Fatalf("dual tag label = %q", got)
	}
	h := newHarness(t, 43, 1280, 720)
	s, _ := attachTestProfile(t, h)
	h.key(ui.KeyEnter)
	g := h.g
	g.dispatchTarget(uiTarget{kind: targetSetupRuneGridOpen})
	g.pickRuneFromGrid(int(upReverseQi))
	if got := setupFocusLabel(g.w.loadout); !strings.Contains(got, "机动流") || !strings.Contains(got, "2 / 4") {
		t.Fatalf("after grid selection: %q", got)
	}
	h.key(ui.KeyEscape)
	l := defaultLoadout()
	l.skills = []upgradeKind{upHealth, upLeech, upArmor, upMove}
	if !s.savePreset(0, l) {
		t.Fatal("could not save preset")
	}
	g.openTalents()
	g.handleTalentsTarget(uiTarget{kind: targetPresetLoad, index: 0})
	if got := setupFocusLabel(g.w.loadout); !strings.Contains(got, "生存流") || !strings.Contains(got, "3 / 4") {
		t.Fatalf("after preset load: %q", got)
	}
}

func TestPickUpgradesGuaranteeFocusAndRespectsMaxLevel(t *testing.T) {
	for seed := uint64(0); seed < 80; seed++ {
		w := newWorld(seed)
		w.NewRun()
		w.draftFocus = tagCut // matches upCutWave and upBladeQuake
		got := w.pickUpgrades()
		if len(got) != 3 {
			t.Fatalf("seed %d choices = %v, want 3", seed, got)
		}
		seen := map[upgradeKind]bool{}
		hasFocus := false
		for _, k := range got {
			if seen[k] || k < 0 || k >= upgradeCount || w.levels[k] >= maxUpgradeLevel {
				t.Fatalf("invalid/duplicate/maxed choice %v in %v", k, got)
			}
			seen[k] = true
			if runeTagsFor(k)&tagCut != 0 {
				hasFocus = true
			}
		}
		if !hasFocus {
			t.Fatalf("seed %d missing guaranteed tagCut card: %v", seed, got)
		}
	}

	// Even when all focus runes are maxed, draft never panics or duplicates.
	w := newWorld(99)
	w.NewRun()
	w.draftFocus = tagCut
	w.levels[upCutWave] = maxUpgradeLevel
	w.levels[upBladeQuake] = maxUpgradeLevel
	if got := draftFocusLabel(w); !strings.Contains(got, "均已满级") || strings.Contains(got, "至少") {
		t.Fatalf("maxed focus still promises a match: %q", got)
	}
	got := w.pickUpgrades()
	if len(got) != 3 || slices.Contains(got, upCutWave) || slices.Contains(got, upBladeQuake) {
		t.Fatalf("maxed focus runes leaked into choices: %v", got)
	}
}

func TestRerollDraftCostsOrderAvoidsOldSetAndKeepsCtx(t *testing.T) {
	w := newWorld(42)
	w.NewRun()
	w.state = stateUpgrade
	w.draftCtx = draftAdvanceStage
	w.choices = []upgradeKind{upEdge, upCrit, upDash}
	w.freeRerolls = 1
	w.rerollTokens = 2

	prev := slices.Clone(w.choices)
	if !w.RerollDraft() {
		t.Fatal("reroll with free charge failed")
	}
	if w.freeRerolls != 0 || w.rerollTokens != 2 || w.draftCtx != draftAdvanceStage {
		t.Fatalf("free reroll accounting wrong: free=%d tokens=%d ctx=%v", w.freeRerolls, w.rerollTokens, w.draftCtx)
	}
	if len(w.choices) != 3 || sameRuneSet(w.choices, prev) {
		t.Fatalf("reroll kept identical card set: %v", w.choices)
	}

	// Next rerolls consume tokens until exhausted.
	for wantTokens := 1; wantTokens >= 0; wantTokens-- {
		if !w.RerollDraft() {
			t.Fatalf("token reroll failed with %d expected remaining", wantTokens+1)
		}
		if w.rerollTokens != wantTokens {
			t.Fatalf("rerollTokens = %d, want %d", w.rerollTokens, wantTokens)
		}
	}
	before := slices.Clone(w.choices)
	if w.RerollDraft() || !slices.Equal(w.choices, before) {
		t.Fatal("reroll succeeded with zero free and zero tokens")
	}

	// Outside stateUpgrade never consumes.
	w.state = stateBattle
	w.freeRerolls = 1
	if w.RerollDraft() || w.freeRerolls != 1 {
		t.Fatal("RerollDraft ran outside stateUpgrade")
	}
}

func TestContinueStageClearGrantsOneFreeRerollAndRKeyUI(t *testing.T) {
	h := newHarness(t, 77, 1280, 720)
	w := h.g.w
	w.NewRun()
	w.stage = 0
	w.state = stateStageClear
	w.ContinueStageClear()
	if w.state != stateUpgrade || w.freeRerolls != 1 {
		t.Fatalf("ContinueStageClear state=%v freeRerolls=%d, want stateUpgrade/1", w.state, w.freeRerolls)
	}
	h.tick()
	beforeChoices := slices.Clone(w.choices)
	h.key(ui.KeyR)
	if w.freeRerolls != 0 {
		t.Fatalf("R key did not consume free reroll: free=%d", w.freeRerolls)
	}
	if slices.Equal(w.choices, beforeChoices) && len(beforeChoices) > 1 {
		// Deterministic seed 77 must produce a different set.
		t.Fatalf("R key reroll produced identical set for seed 77: %v", w.choices)
	}

	// Clicking reroll button spends elite token and resets focus.
	w.rerollTokens = 1
	h.g.upgradeFocus = 1
	r := upgradeRerollRect()
	mx, my := h.viewPoint(r.x+r.w/2, r.y+r.h/2)
	h.tt.ClickAt(mx, my)
	h.tick()
	if w.rerollTokens != 0 || h.g.upgradeFocus != -1 {
		t.Fatalf("reroll button click tokens=%d focus=%d, want 0/-1", w.rerollTokens, h.g.upgradeFocus)
	}
	// Third reroll with no charges shows notice and keeps stateUpgrade.
	h.key(ui.KeyR)
	if w.state != stateUpgrade || h.g.noticeText == "" {
		t.Fatalf("exhausted reroll feedback missing: state=%v notice=%q", w.state, h.g.noticeText)
	}
}

func TestRuneGridPaginationMapsGlobalKindsAndSwaps(t *testing.T) {
	g := newNightGame(mustArt(t), false, 42)
	g.w.EnterSetup()
	g.dispatchTarget(uiTarget{kind: targetSetupRuneGridOpen})
	if !g.runeGridOpen || g.runeGridPage != 0 {
		t.Fatalf("rune grid not open on page 0: open=%v page=%d", g.runeGridOpen, g.runeGridPage)
	}
	if runeGridPageCount() != 2 {
		t.Fatalf("runeGridPageCount = %d, want 2 for 24 runes at 15/page", runeGridPageCount())
	}

	// Page 0: slot 14 maps to global kind 14.
	slot14 := runeGridItemRect(14)
	t0 := g.targetAtRuneGrid(slot14.x+10, slot14.y+10)
	if t0.kind != targetRuneGridPick || int(t0.index) != 14 {
		t.Fatalf("page0 slot14 target = %+v, want pick index 14", t0)
	}

	// Next page via target dispatch: slot 0 maps to global 15, slot 8 to 23, slot 9 empty.
	g.dispatchTarget(uiTarget{kind: targetRuneGridNext})
	if g.runeGridPage != 1 {
		t.Fatalf("turn to page 1 failed: page=%d", g.runeGridPage)
	}
	s0 := runeGridItemRect(0)
	tp0 := g.targetAtRuneGrid(s0.x+10, s0.y+10)
	if tp0.kind != targetRuneGridPick || int(tp0.index) != 15 {
		t.Fatalf("page1 slot0 target = %+v, want pick index 15 (upAfterimage)", tp0)
	}
	s8 := runeGridItemRect(8)
	tp8 := g.targetAtRuneGrid(s8.x+10, s8.y+10)
	if tp8.kind != targetRuneGridPick || int(tp8.index) != int(upThunderCharge) {
		t.Fatalf("page1 slot8 target = %+v, want pick upThunderCharge", tp8)
	}
	s9 := runeGridItemRect(9)
	tp9 := g.targetAtRuneGrid(s9.x+10, s9.y+10)
	if tp9.kind != targetNone {
		t.Fatalf("page1 empty slot 9 should be inert, got %+v", tp9)
	}

	// Click global kind 23 into slot 0, then pick an existing rune from page 0 to verify swap.
	g.setupSlot = 0
	g.dispatchTarget(uiTarget{kind: targetRuneGridPick, index: int16(upThunderCharge)})
	if g.w.loadout.skills[0] != upThunderCharge || g.setupSlot != 1 || !g.w.loadout.valid() {
		t.Fatalf("picking page-2 rune failed: skills=%v slot=%d", g.w.loadout.skills, g.setupSlot)
	}
	g.dispatchTarget(uiTarget{kind: targetRuneGridPrev})
	g.setupSlot = 0
	upEnergySlot := -1
	for s, k := range g.w.loadout.skills {
		if k == upEnergy {
			upEnergySlot = s
		}
	}
	g.pickRuneFromGrid(int(upEnergy))
	if g.w.loadout.skills[0] != upEnergy || g.w.loadout.skills[upEnergySlot] != upThunderCharge || !g.w.loadout.valid() {
		t.Fatalf("swapping page-0 rune into slot 0 failed: skills=%v (upEnergySlot=%d)", g.w.loadout.skills, upEnergySlot)
	}
}

func TestMechanicNewRunePreviewAtLevelZeroShowsGrantedValueNotZeroDelta(t *testing.T) {
	w := newWorld(5)
	w.NewRun()
	for k := upAfterimage; k < upgradeCount; k++ {
		w.levels[k] = 0
		p0 := w.upgradePreview(k)
		if p0 == "" || strings.Contains(p0, "0 →") || strings.Contains(p0, "0→") || strings.Contains(p0, "0颗") {
			t.Errorf("rune %s lv0 preview shows fake zero-base delta: %q", upgradeDefs[k].name, p0)
		}
		w.levels[k] = 1
		p1 := w.upgradePreview(k)
		if !strings.Contains(p1, "→") && !strings.Contains(p1, "→") {
			t.Errorf("rune %s lv1 preview missing upgrade delta: %q", upgradeDefs[k].name, p1)
		}
	}
}

func TestLegacyUpgradePoolStillReachesAll24Runes(t *testing.T) {
	seen := [upgradeCount]bool{}
	for seed := uint64(0); seed < 120; seed++ {
		w := newWorld(seed)
		w.NewRun()
		for _, k := range w.pickUpgrades() {
			if k >= 0 && k < upgradeCount {
				seen[k] = true
			}
		}
	}
	for k, ok := range seen {
		if !ok {
			t.Fatalf("rune %s (id %d) never appeared across 120 seeds", upgradeDefs[k].name, k)
		}
	}
}
