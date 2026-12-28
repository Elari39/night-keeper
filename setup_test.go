package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSetupKeyboardCyclesHeroesWeaponsAndRunes(t *testing.T) {
	h := newHarness(t, 21, 1280, 720)
	h.key(ui.KeyEnter)
	w := h.g.w
	if w.state != stateSetup {
		t.Fatalf("Enter on title: state = %v, want setup", w.state)
	}
	if w.loadout.hero != heroXingli || w.loadout.weapon != weaponBlade || !w.setupValid() {
		t.Fatalf("fresh setup loadout = %+v, want the valid default", w.loadout)
	}

	// A / D cycle all four heroes and wrap in both directions.
	h.key(ui.KeyA)
	if w.loadout.hero != heroQingzhi {
		t.Fatalf("A from 星璃: hero = %v, want 青栀 (wrapping back)", w.loadout.hero)
	}
	h.key(ui.KeyD)
	if w.loadout.hero != heroXingli {
		t.Fatalf("D from 青栀: hero = %v, want 星璃", w.loadout.hero)
	}
	h.key(ui.KeyD)
	if w.loadout.hero != heroFeiyue {
		t.Fatalf("D from 星璃: hero = %v, want 绯月", w.loadout.hero)
	}
	if w.state != stateSetup {
		t.Fatalf("cycling heroes left setup: state = %v", w.state)
	}

	// Q wraps back past the first weapon; E walks forward again.
	h.key(ui.KeyQ)
	if w.loadout.weapon != weaponChakram {
		t.Fatalf("Q from 残月刀: weapon = %v, want 月轮 (wrapping back)", w.loadout.weapon)
	}
	h.key(ui.KeyE)
	if w.loadout.weapon != weaponBlade {
		t.Fatalf("E from 月轮: weapon = %v, want 残月刀", w.loadout.weapon)
	}
	h.key(ui.KeyE)
	if w.loadout.weapon != weaponGreatsword {
		t.Fatalf("E from 残月刀: weapon = %v, want 镇岳大剑", w.loadout.weapon)
	}
	if w.loadout.hero != heroFeiyue || w.loadout.weapon != weaponGreatsword {
		t.Fatalf("hero/weapon selections interfered: %+v", w.loadout)
	}

	// Number keys pick the rune slot; S/W cycle just that slot without
	// duplicating another rune or touching the other three.
	for _, tc := range []struct {
		key  ui.Key
		slot int
	}{{ui.Key1, 0}, {ui.Key3, 2}, {ui.Key4, 3}, {ui.Key2, 1}} {
		h.key(tc.key)
		if h.g.setupSlot != tc.slot {
			t.Fatalf("%v: setupSlot = %d, want %d", tc.key, h.g.setupSlot, tc.slot)
		}
	}
	before := slices.Clone(w.loadout.skills)
	h.key(ui.KeyS)
	if w.loadout.skills[1] == before[1] {
		t.Fatalf("S on slot 2 did not change the rune: %v", w.loadout.skills)
	}
	if !w.setupValid() {
		t.Fatalf("S produced an invalid loadout: %v", w.loadout.skills)
	}
	for i := range setupSlotCount {
		if i != 1 && w.loadout.skills[i] != before[i] {
			t.Fatalf("S on slot 2 changed another slot: %v -> %v", before, w.loadout.skills)
		}
	}
	if w.loadout.skills[1] != upUltDamage {
		t.Fatalf("S from 聚灯: slot 2 = %v, want 灯煌 (skipping carried runes)", w.loadout.skills[1])
	}
	h.key(ui.KeyW)
	if w.loadout.skills[1] != before[1] {
		t.Fatalf("W from 灯煌: slot 2 = %v, want 聚灯", w.loadout.skills[1])
	}

	if h.g.setupSlot != 1 {
		t.Fatalf("setup slot was not preserved: %d", h.g.setupSlot)
	}
	h.key(ui.Key1)
	h.key(ui.KeyS)
	if w.loadout.skills[0] != upCadence {
		t.Fatalf("S from 锋刃: slot 1 = %v, want 疾式", w.loadout.skills[0])
	}
	if !w.setupValid() {
		t.Fatalf("slot-1 cycle produced an invalid loadout: %v", w.loadout.skills)
	}
	h.key(ui.KeyW)
	if w.loadout.skills[0] != upEdge {
		t.Fatalf("W from 疾式: slot 1 = %v, want 锋刃", w.loadout.skills[0])
	}

	// Enter confirms the loadout and starts the run with it.
	chosen := w.loadout
	skills := slices.Clone(chosen.skills)
	h.key(ui.KeyEnter)
	if w.state != stateIntro {
		t.Fatalf("Enter on setup: state = %v, want intro", w.state)
	}
	if w.loadout.hero != chosen.hero || w.loadout.weapon != chosen.weapon || !slices.Equal(w.loadout.skills, skills) {
		t.Fatalf("started run changed the loadout: %+v -> %+v", chosen, w.loadout)
	}
	if w.loadout.hero != heroFeiyue || w.loadout.weapon != weaponGreatsword {
		t.Fatalf("started run did not use the chosen hero/weapon: %+v", w.loadout)
	}
	for _, kind := range skills {
		if w.levels[kind] != 1 {
			t.Fatalf("started run did not grant chosen rune %v at level 1: levels=%v", kind, w.levels)
		}
	}
	for kind, lvl := range w.levels {
		if lvl != 0 && !slices.Contains(skills, upgradeKind(kind)) {
			t.Fatalf("started run granted unchosen rune %v at level %d: levels=%v", upgradeKind(kind), lvl, w.levels)
		}
	}
	if w.player.maxHP != w.stats().maxHP || w.player.hp != w.player.maxHP || w.stage != 0 {
		t.Fatalf("started run state: hp=%d/%d statsMax=%d levels=%v stage=%d",
			w.player.hp, w.player.maxHP, w.stats().maxHP, w.levels, w.stage)
	}

	// Esc backs out of setup to the title; Enter reopens setup with the same
	// loadout still selected.
	h2 := newHarness(t, 22, 1280, 720)
	h2.key(ui.KeySpace)
	h2.key(ui.KeyD)
	h2.key(ui.KeyE)
	keep := h2.g.w.loadout
	keepSkills := slices.Clone(keep.skills)
	h2.key(ui.KeyEscape)
	if h2.g.w.state != stateTitle {
		t.Fatalf("Esc on setup: state = %v, want title", h2.g.w.state)
	}
	h2.key(ui.KeyEnter)
	if h2.g.w.state != stateSetup {
		t.Fatalf("Enter on title after Esc: state = %v, want setup", h2.g.w.state)
	}
	if h2.g.w.loadout.hero != keep.hero || h2.g.w.loadout.weapon != keep.weapon || !slices.Equal(h2.g.w.loadout.skills, keepSkills) {
		t.Fatalf("reopened setup lost the loadout: %+v -> %+v", keep, h2.g.w.loadout)
	}
}

func TestSetupRejectsIncompleteRuneLoadout(t *testing.T) {
	h := newHarness(t, 23, 1280, 720)
	h.key(ui.KeySpace)
	w := h.g.w
	if w.state != stateSetup {
		t.Fatalf("Space on title: state = %v, want setup", w.state)
	}
	if !w.ToggleSetupSkill(upEdge) {
		t.Fatal("could not remove upEdge to make the loadout incomplete")
	}
	if w.setupValid() || len(w.loadout.skills) != setupSlotCount-1 {
		t.Fatalf("three runes should be invalid: %v", w.loadout.skills)
	}

	// Neither Enter nor Space starts a run with three runes, and rune cycling
	// cannot silently repair an incomplete selection.
	h.key(ui.KeyEnter)
	if w.state != stateSetup {
		t.Fatalf("Enter started an incomplete loadout: state = %v", w.state)
	}
	h.key(ui.KeySpace)
	if w.state != stateSetup {
		t.Fatalf("Space started an incomplete loadout: state = %v", w.state)
	}
	before := slices.Clone(w.loadout.skills)
	h.key(ui.KeyS)
	h.key(ui.KeyW)
	if !slices.Equal(before, w.loadout.skills) {
		t.Fatalf("rune cycling mutated an incomplete loadout: %v -> %v", before, w.loadout.skills)
	}

	// Toggling a fourth distinct rune back in re-enables the start.
	if !w.ToggleSetupSkill(upCrit) {
		t.Fatal("could not add upCrit back")
	}
	if !w.setupValid() {
		t.Fatalf("four distinct runes should be valid: %v", w.loadout.skills)
	}
	h.key(ui.KeyEnter)
	if w.state != stateIntro {
		t.Fatalf("Enter after repairing the loadout: state = %v, want intro", w.state)
	}
	if !w.loadout.hasSkill(upCrit) || len(w.loadout.skills) != setupSlotCount {
		t.Fatalf("started run lost the repaired loadout: %v", w.loadout.skills)
	}
}

func TestSetupMouseClicksHeroesWeaponsRunesAndArrows(t *testing.T) {
	const width, height = 1000, 900 // 16:9 content letterboxed inside a taller view.
	h := newHarness(t, 24, width, height)
	w := h.g.w
	clickLogical := func(x, y float64) {
		t.Helper()
		vx, vy := h.viewPoint(x, y)
		h.tt.ClickAt(vx, vy)
		h.tick()
	}

	clickLogical(640, 360) // Title -> setup.
	if w.state != stateSetup {
		t.Fatalf("title click: state = %v, want setup", w.state)
	}

	heroes := heroTabRects()
	hero := heroes[2]
	clickLogical(float64(hero.X+hero.W/2), float64(hero.Y+hero.H/2))
	if w.loadout.hero != heroBailu {
		t.Fatalf("hero tab 3 click: hero = %v, want 白露 (through the letterbox)", w.loadout.hero)
	}

	weapons := weaponCardRects()
	card := weapons[4]
	clickLogical(float64(card.X+card.W/2), float64(card.Y+card.H/2))
	if w.loadout.weapon != weaponStaff {
		t.Fatalf("weapon card 5 click: weapon = %v, want 星火杖", w.loadout.weapon)
	}

	// Clicking the body of slot 4 only selects it.
	slots := setupSlotRects()
	slot := slots[3]
	clickLogical(float64(slot.X+slot.W/2), float64(slot.Y+slot.H/2))
	if h.g.setupSlot != 3 {
		t.Fatalf("slot body click: setupSlot = %d, want 3", h.g.setupSlot)
	}
	if !slices.Equal(w.loadout.skills, defaultLoadout().skills) {
		t.Fatalf("slot body click changed the runes: %v", w.loadout.skills)
	}

	// The left arrow selects the slot and walks backwards to the next rune the
	// other three slots do not carry (铁骨 -> 燎原, skipping 聚灯/轻羽/锋刃).
	before := slices.Clone(w.loadout.skills)
	left, right := setupArrowRects()
	clickLogical(float64(left[3].X+left[3].W/2), float64(left[3].Y+left[3].H/2))
	if h.g.setupSlot != 3 {
		t.Fatalf("left arrow click: setupSlot = %d, want 3", h.g.setupSlot)
	}
	if w.loadout.skills[3] != upUltSize {
		t.Fatalf("left arrow on slot 4: rune = %v, want 燎原", w.loadout.skills[3])
	}
	if !w.setupValid() {
		t.Fatalf("arrow cycle produced an invalid loadout: %v", w.loadout.skills)
	}
	for i := range setupSlotCount {
		if i != 3 && w.loadout.skills[i] != before[i] {
			t.Fatalf("left arrow changed another slot: %v -> %v", before, w.loadout.skills)
		}
	}

	// The right arrow walks forward again back to 铁骨.
	clickLogical(float64(right[3].X+right[3].W/2), float64(right[3].Y+right[3].H/2))
	if w.loadout.skills[3] != before[3] {
		t.Fatalf("right arrow on slot 4: rune = %v, want %v", w.loadout.skills[3], before[3])
	}
	if !w.setupValid() || h.g.setupSlot != 3 {
		t.Fatalf("right arrow result: slot=%d runes=%v", h.g.setupSlot, w.loadout.skills)
	}

	// Further clicks keep switching the draft without starting the run.
	other := heroes[3]
	clickLogical(float64(other.X+other.W/2), float64(other.Y+other.H/2))
	if w.loadout.hero != heroQingzhi {
		t.Fatalf("hero tab 4 click: hero = %v, want 青栀", w.loadout.hero)
	}
	heavy := weapons[1]
	clickLogical(float64(heavy.X+heavy.W/2), float64(heavy.Y+heavy.H/2))
	if w.loadout.weapon != weaponGreatsword {
		t.Fatalf("weapon card 2 click: weapon = %v, want 镇岳大剑", w.loadout.weapon)
	}
	if w.state != stateSetup {
		t.Fatalf("setup clicks left the state: %v", w.state)
	}

	// A click in the letterbox bar and a click in an empty gap do nothing.
	skills := slices.Clone(w.loadout.skills)
	heroBefore, weaponBefore, slotBefore := w.loadout.hero, w.loadout.weapon, h.g.setupSlot
	h.tt.ClickAt(width/2, 40)
	h.tick()
	clickLogical(569, 360) // gutter between the first two weapon columns
	clickLogical(715, 360) // gutter between the last two weapon columns
	if w.loadout.hero != heroBefore || w.loadout.weapon != weaponBefore || h.g.setupSlot != slotBefore ||
		!slices.Equal(w.loadout.skills, skills) || w.state != stateSetup {
		t.Fatalf("empty clicks changed setup: state=%v hero=%v weapon=%v slot=%d skills=%v",
			w.state, w.loadout.hero, w.loadout.weapon, h.g.setupSlot, w.loadout.skills)
	}
}

func TestSetupRectsAreOnCanvasAndSeparate(t *testing.T) {
	onCanvas := func(name string, r ui.Rect) {
		t.Helper()
		if r.W <= 0 || r.H <= 0 || r.X < 0 || r.Y < 0 || r.X+r.W > canvasW || r.Y+r.H > canvasH {
			t.Errorf("%s rect is empty or outside the canvas: %+v", name, r)
		}
	}
	heroes := heroTabRects()
	if len(heroes) != int(heroCount) {
		t.Fatalf("heroTabRects returned %d rects, want %d", len(heroes), heroCount)
	}
	for i, r := range heroes {
		onCanvas("hero", r)
		if i > 0 && r.X < heroes[i-1].X+heroes[i-1].W {
			t.Errorf("hero tab %d overlaps hero tab %d", i, i-1)
		}
	}
	weapons := weaponCardRects()
	if len(weapons) != int(weaponCount) {
		t.Fatalf("weaponCardRects returned %d rects, want %d", len(weapons), weaponCount)
	}
	for i, r := range weapons {
		onCanvas("weapon", r)
		for j := range i {
			o := weapons[j]
			if r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H {
				t.Errorf("weapon cards %d and %d overlap", i, j)
			}
		}
	}
	slots := setupSlotRects()
	if len(slots) != setupSlotCount {
		t.Fatalf("setupSlotRects returned %d rects, want %d", len(slots), setupSlotCount)
	}
	left, right := setupArrowRects()
	for i, r := range slots {
		onCanvas("slot", r)
		if i > 0 && r.Y < slots[i-1].Y+slots[i-1].H {
			t.Errorf("slot %d overlaps slot %d", i, i-1)
		}
		for name, arrow := range map[string]ui.Rect{"left": left[i], "right": right[i]} {
			onCanvas(name+" arrow", arrow)
			if arrow.X < r.X || arrow.Y < r.Y || arrow.X+arrow.W > r.X+r.W || arrow.Y+arrow.H > r.Y+r.H {
				t.Errorf("%s arrow %d escapes its slot rect %+v: %+v", name, i, r, arrow)
			}
		}
		if left[i].X+left[i].W > right[i].X {
			t.Errorf("arrows %d overlap: left=%+v right=%+v", i, left[i], right[i])
		}
		// The arrows occupy only the right edge, leaving the rune name and
		// text clickable as the slot body.
		if left[i].X < r.X+r.W/2 {
			t.Errorf("slot %d arrows cover more than the right edge: slot=%+v left=%+v", i, r, left[i])
		}
	}
}
