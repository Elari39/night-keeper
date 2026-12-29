package main

import (
	"math"
	"slices"
	"testing"
)

func TestDefaultLoadoutIsValidAndCoversDefinitions(t *testing.T) {
	l := defaultLoadout()
	if !l.valid() {
		t.Fatalf("default loadout is invalid: %+v", l)
	}
	if l.hero != heroXingli || l.weapon != weaponBlade {
		t.Fatalf("default hero/weapon = %v/%v, want 星璃/残月刀", l.hero, l.weapon)
	}
	if len(l.skills) != setupSlotCount {
		t.Fatalf("default runes = %v, want %d", l.skills, setupSlotCount)
	}
	seen := map[upgradeKind]bool{}
	for _, kind := range l.skills {
		if kind < 0 || kind >= upgradeCount {
			t.Fatalf("default rune %v is out of range", kind)
		}
		if seen[kind] {
			t.Fatalf("default runes contain duplicate %v: %v", kind, l.skills)
		}
		seen[kind] = true
	}
	for _, want := range []upgradeKind{upEdge, upEnergy, upDash, upHealth} {
		if !l.hasSkill(want) {
			t.Errorf("default runes %v are missing %v", l.skills, want)
		}
		if !seen[want] {
			t.Errorf("rune %v not recorded in the default set", want)
		}
	}
	if l.hasSkill(upCrit) || l.hasSkill(upSlow) {
		t.Errorf("default runes should not include advanced runes: %v", l.skills)
	}

	if heroCount != 4 || weaponCount != 6 || upgradeCount != 24 || setupSlotCount != 4 || maxUpgradeLevel != 3 {
		t.Fatalf("definition counts changed: heroes=%d weapons=%d runes=%d slots=%d maxLevel=%d",
			heroCount, weaponCount, upgradeCount, setupSlotCount, maxUpgradeLevel)
	}
	// Legacy rune IDs 0..13 must never shift (saved loadouts persist int IDs).
	legacyIDs := []upgradeKind{upEdge, upCadence, upRange, upCrit, upEnergy, upUltDamage, upUltSize, upHealth, upArmor, upDash, upMove, upSlow, upQte, upLeech}
	for i, k := range legacyIDs {
		if int(k) != i {
			t.Fatalf("legacy rune %d moved to ID %d", i, k)
		}
	}
	for i := range int(upgradeCount) {
		def := upgradeDefs[i]
		if def.name == "" || def.short == "" || def.desc == "" {
			t.Errorf("rune %d has empty presentation text: %+v", i, def)
		}
	}
	runeNames := map[string]bool{}
	for i := range int(upgradeCount) {
		if name := upgradeDefs[i].name; runeNames[name] {
			t.Errorf("duplicate rune name %q", name)
		} else {
			runeNames[name] = true
		}
	}
	for _, want := range []string{"锋刃", "疾式", "广域", "会心", "聚灯", "灯煌", "燎原", "铁骨", "守夜", "轻羽", "踏影", "凝时", "灵犀", "回春"} {
		if !runeNames[want] {
			t.Errorf("rune %q is missing from upgradeDefs", want)
		}
	}

	for i := range int(heroCount) {
		def := heroDefs[i]
		if def.name == "" || def.title == "" || def.trait == "" || def.desc == "" {
			t.Errorf("hero %d has empty presentation text: %+v", i, def)
		}
	}
	wantHeroes := []string{"星璃", "绯月", "白露", "青栀"}
	for i, want := range wantHeroes {
		if got := heroDefs[i].name; got != want {
			t.Errorf("hero %d = %q, want %q", i, got, want)
		}
	}

	wantWeaponNames := []string{"残月刀", "镇岳大剑", "风铃弓", "逐星弩", "星火杖", "月轮"}
	wantWeaponClasses := []weaponClass{classSword, classSword, classBow, classBow, classCaster, classCaster}
	if len(wantWeaponNames) != int(weaponCount) {
		t.Fatalf("weapon expectations cover %d of %d weapons", len(wantWeaponNames), weaponCount)
	}
	for i := range int(weaponCount) {
		def := weaponDefs[i]
		if def.name != wantWeaponNames[i] {
			t.Errorf("weapon %d = %q, want %q", i, def.name, wantWeaponNames[i])
		}
		if def.tagline == "" || def.primary == "" || def.ultimate == "" {
			t.Errorf("weapon %d (%s) has empty text: %+v", i, def.name, def)
		}
		if def.class != wantWeaponClasses[i] || weaponKind(i).class() != wantWeaponClasses[i] {
			t.Errorf("weapon %d (%s) class = %v, want %v", i, def.name, weaponKind(i).class(), wantWeaponClasses[i])
		}
	}

	// Every hero and weapon can be paired with the default four runes.
	base := defaultLoadout()
	for i := range int(heroCount) {
		l := base
		l.hero = heroKind(i)
		if !l.valid() {
			t.Errorf("hero %d rejected by loadout.valid()", i)
		}
	}
	for i := range int(weaponCount) {
		l := base
		l.weapon = weaponKind(i)
		if !l.valid() {
			t.Errorf("weapon %d rejected by loadout.valid()", i)
		}
	}

	invalid := []struct {
		name   string
		mutate func(*loadout)
	}{
		{"unknown hero", func(l *loadout) { l.hero = heroCount }},
		{"negative hero", func(l *loadout) { l.hero = -1 }},
		{"unknown weapon", func(l *loadout) { l.weapon = weaponCount }},
		{"negative weapon", func(l *loadout) { l.weapon = -1 }},
		{"nil runes", func(l *loadout) { l.skills = nil }},
		{"three runes", func(l *loadout) { l.skills = l.skills[:3] }},
		{"five runes", func(l *loadout) {
			l.skills = []upgradeKind{upEdge, upCadence, upRange, upCrit, upEnergy}
		}},
		{"duplicate runes", func(l *loadout) { l.skills[3] = l.skills[0] }},
		{"out-of-range rune", func(l *loadout) { l.skills[2] = upgradeCount }},
		{"negative rune", func(l *loadout) { l.skills[2] = -1 }},
	}
	for _, tc := range invalid {
		l := defaultLoadout()
		tc.mutate(&l)
		if l.valid() {
			t.Errorf("%s: loadout.valid() = true for %+v", tc.name, l)
		}
	}
}

func TestSetSetupSkillReplacesSlotsWithoutDuplicates(t *testing.T) {
	w := newWorld(31)
	if w.SetSetupSkill(0, upCrit) {
		t.Fatal("SetSetupSkill accepted a change on the title screen")
	}
	w.EnterSetup()
	if !w.setupValid() {
		t.Fatal("default loadout should be valid in setup")
	}
	orig := slices.Clone(w.loadout.skills)

	if !w.SetSetupSkill(2, upCrit) {
		t.Fatalf("replacing slot 2 (%v) with upCrit was rejected", orig[2])
	}
	if w.loadout.skills[2] != upCrit {
		t.Fatalf("slot 2 = %v, want upCrit", w.loadout.skills[2])
	}
	if !w.setupValid() {
		t.Fatalf("loadout invalid after a legal replacement: %v", w.loadout.skills)
	}
	for i, kind := range w.loadout.skills {
		if i != 2 && kind == upCrit {
			t.Fatalf("upCrit duplicated in slot %d: %v", i, w.loadout.skills)
		}
	}

	// Re-selecting the same rune, or picking one already in another slot, must
	// fail without changing anything.
	before := slices.Clone(w.loadout.skills)
	if w.SetSetupSkill(2, upCrit) {
		t.Error("SetSetupSkill accepted the rune already in the slot")
	}
	for slot := range setupSlotCount {
		other := w.loadout.skills[(slot+1)%setupSlotCount]
		if w.SetSetupSkill(slot, other) {
			t.Errorf("slot %d accepted duplicate rune %v", slot, other)
		}
	}
	for _, slot := range []int{-1, setupSlotCount, 99} {
		if w.SetSetupSkill(slot, upEdge) {
			t.Errorf("invalid slot %d accepted a rune", slot)
		}
	}
	for _, kind := range []upgradeKind{-1, upgradeCount, upgradeKind(99)} {
		if w.SetSetupSkill(0, kind) {
			t.Errorf("invalid rune %v accepted in slot 0", kind)
		}
	}
	if !slices.Equal(before, w.loadout.skills) {
		t.Fatalf("failed SetSetupSkill calls mutated the runes: %v -> %v", before, w.loadout.skills)
	}

	// Every one of the fourteen runes can occupy slot 0 when the other three
	// slots do not already hold it, and is rejected as a duplicate otherwise.
	for kind := range upgradeKind(upgradeCount) {
		w.loadout.skills = []upgradeKind{upHealth, upEdge, upEnergy, upDash}
		wantOK := kind != upHealth && kind != upEdge && kind != upEnergy && kind != upDash
		got := w.SetSetupSkill(0, kind)
		if got != wantOK {
			t.Errorf("SetSetupSkill(0, %v) = %v, want %v", kind, got, wantOK)
		}
		if got {
			if w.loadout.skills[0] != kind {
				t.Errorf("slot 0 = %v after SetSetupSkill(0, %v)", w.loadout.skills[0], kind)
			}
			if !w.setupValid() {
				t.Errorf("%v produced an invalid loadout: %v", kind, w.loadout.skills)
			}
		}
	}

	// Once a run starts, the loadout is frozen until the player returns to
	// setup (retries keep the rune levels, not the draft screen).
	w.loadout.skills = append([]upgradeKind(nil), orig...)
	if !w.StartRun() {
		t.Fatal("StartRun rejected the restored default loadout")
	}
	before = slices.Clone(w.loadout.skills)
	if w.SetSetupSkill(0, upCrit) {
		t.Error("SetSetupSkill accepted a change on the intro screen")
	}
	if !slices.Equal(before, w.loadout.skills) {
		t.Fatalf("intro state mutated runes: %v -> %v", before, w.loadout.skills)
	}
}

func TestToggleSetupSkillLimitsAndRemoval(t *testing.T) {
	w := newWorld(32)
	if w.ToggleSetupSkill(upCrit) {
		t.Fatal("ToggleSetupSkill accepted a change on the title screen")
	}
	w.EnterSetup()
	if w.ToggleSetupSkill(upCrit) {
		t.Fatal("a fifth rune was accepted")
	}
	if len(w.loadout.skills) != setupSlotCount {
		t.Fatalf("fifth rune changed the count: %v", w.loadout.skills)
	}

	if !w.ToggleSetupSkill(upEdge) {
		t.Fatal("removing upEdge failed")
	}
	if len(w.loadout.skills) != setupSlotCount-1 || w.loadout.valid() || w.setupValid() {
		t.Fatalf("after removing a rune: len=%d valid=%v setupValid=%v", len(w.loadout.skills), w.loadout.valid(), w.setupValid())
	}
	// A three-rune loadout is incomplete, so slot replacement is refused
	// until the fourth rune is restored.
	before := slices.Clone(w.loadout.skills)
	if w.SetSetupSkill(0, upCrit) {
		t.Error("SetSetupSkill repaired/accepted a three-rune loadout")
	}
	if !slices.Equal(before, w.loadout.skills) {
		t.Fatalf("incomplete loadout was mutated: %v -> %v", before, w.loadout.skills)
	}
	if w.ToggleSetupSkill(upCrit) == false {
		t.Fatal("adding upCrit back failed")
	}
	if len(w.loadout.skills) != setupSlotCount || !w.loadout.valid() || !w.setupValid() {
		t.Fatalf("restored loadout is invalid: %v", w.loadout.skills)
	}

	// Toggling again removes the same rune, and another rune can replace it.
	if !w.ToggleSetupSkill(upCrit) {
		t.Fatal("second toggle of upCrit should remove it")
	}
	if w.loadout.hasSkill(upCrit) || len(w.loadout.skills) != setupSlotCount-1 {
		t.Fatalf("upCrit still present after removal: %v", w.loadout.skills)
	}
	if !w.ToggleSetupSkill(upSlow) {
		t.Fatal("adding upSlow to the freed slot failed")
	}
	if !w.loadout.hasSkill(upSlow) || len(w.loadout.skills) != setupSlotCount || !w.setupValid() {
		t.Fatalf("upSlow was not added cleanly: %v", w.loadout.skills)
	}
	for _, kind := range []upgradeKind{-1, upgradeCount} {
		if w.ToggleSetupSkill(kind) {
			t.Errorf("ToggleSetupSkill(%v) accepted an invalid rune", kind)
		}
	}

	other := newWorld(33)
	if other.ToggleSetupSkill(upCrit) {
		t.Fatal("ToggleSetupSkill accepted a change outside setup")
	}
	if len(other.loadout.skills) != setupSlotCount {
		t.Fatalf("non-setup toggle mutated runes: %v", other.loadout.skills)
	}
}

func TestStartRunRequiresSetupAndKeepsLoadout(t *testing.T) {
	w := newWorld(34)
	if w.StartRun() {
		t.Fatal("StartRun accepted a run from the title screen")
	}
	w.EnterSetup()
	w.loadout.hero = heroBailu
	w.loadout.weapon = weaponStaff
	w.loadout.skills = []upgradeKind{upCadence, upCrit, upMove, upSlow}
	chosen := w.loadout
	chosenSkills := slices.Clone(chosen.skills)

	if !w.StartRun() {
		t.Fatalf("StartRun rejected a valid loadout: %+v", w.loadout)
	}
	if w.state != stateIntro || w.stage != 0 || w.wave != 0 || w.attempts != 0 || w.retries != 0 {
		t.Fatalf("StartRun state=%v stage=%d wave=%d attempts=%d retries=%d",
			w.state, w.stage, w.wave, w.attempts, w.retries)
	}
	for kind := upgradeKind(0); kind < upgradeCount; kind++ {
		want := 0
		if slices.Contains(chosenSkills, kind) {
			want = 1
		}
		if w.levels[kind] != want {
			t.Fatalf("StartRun rune %v level = %d, want %d (levels=%v)", kind, w.levels[kind], want, w.levels)
		}
	}
	if w.kills != 0 || len(w.stageSummaries) != 0 {
		t.Fatalf("StartRun did not reset the run: kills=%d summaries=%d", w.kills, len(w.stageSummaries))
	}
	if w.player.maxHP != baseMaxHP+heroDefs[heroBailu].maxHPBonus || w.player.hp != w.player.maxHP {
		t.Fatalf("Bailu should start at %d/%d, got %d/%d",
			baseMaxHP+heroDefs[heroBailu].maxHPBonus, baseMaxHP+heroDefs[heroBailu].maxHPBonus, w.player.hp, w.player.maxHP)
	}
	if w.player.maxHP != 120 || w.player.energy != 0 {
		t.Fatalf("StartRun hp/energy = %d/%d, want 120/0", w.player.maxHP, w.player.energy)
	}
	if w.loadout.hero != chosen.hero || w.loadout.weapon != chosen.weapon || !slices.Equal(w.loadout.skills, chosenSkills) {
		t.Fatalf("StartRun changed the loadout: %+v -> %+v", chosen, w.loadout)
	}
	if w.StartRun() {
		t.Error("StartRun accepted a second run from the intro screen")
	}

	w.BeginBattle()
	if w.state != stateBattle || w.attempts != 1 || w.stage != 0 || w.wave != 0 {
		t.Fatalf("BeginBattle: state=%v attempts=%d stage=%d wave=%d", w.state, w.attempts, w.stage, w.wave)
	}
	if got, want := w.spawnQueue, waveOrder(stageDefs[0].waves[0]); !slices.Equal(got, want) {
		t.Fatalf("stage 1 wave 1 queue = %v, want %v", got, want)
	}

	// A few run-only mutations must be discarded when the player returns to
	// setup, while the saved loadout survives.
	w.levels[upEdge] = 2
	w.player.hp = 42
	w.kills = 5
	w.attempts = 4
	w.retries = 2
	w.stageSummaries = append(w.stageSummaries, stageSummary{stage: 0})
	w.ReturnToSetup()
	if w.state != stateSetup {
		t.Fatalf("ReturnToSetup state = %v, want setup", w.state)
	}
	if w.levels != ([upgradeCount]int{}) || w.stage != 0 || w.wave != 0 || w.kills != 0 ||
		w.attempts != 0 || w.retries != 0 || len(w.stageSummaries) != 0 || len(w.enemies) != 0 {
		t.Fatalf("ReturnToSetup did not reset the run: state=%v stage=%d levels=%v kills=%d attempts=%d retries=%d summaries=%d enemies=%d",
			w.state, w.stage, w.levels, w.kills, w.attempts, w.retries, len(w.stageSummaries), len(w.enemies))
	}
	if w.player.hp != 120 || w.player.maxHP != 120 || w.player.energy != 0 {
		t.Fatalf("ReturnToSetup health = %d/%d energy=%d, want 120/120/0", w.player.hp, w.player.maxHP, w.player.energy)
	}
	if w.loadout.hero != chosen.hero || w.loadout.weapon != chosen.weapon || !slices.Equal(w.loadout.skills, chosenSkills) {
		t.Fatalf("ReturnToSetup changed the loadout: %+v", w.loadout)
	}
	if !w.setupValid() {
		t.Fatalf("loadout invalid after ReturnToSetup: %v", w.loadout.skills)
	}
	if w.ToggleSetupSkill(upQte) || w.ToggleSetupSkill(upLeech) {
		t.Error("a full loadout accepted extra runes after ReturnToSetup")
	}
	// The preserved draft is live again: replace a rune and start a new run.
	if !w.SetSetupSkill(0, upQte) {
		t.Fatalf("setup was not editable after ReturnToSetup: %v", w.loadout.skills)
	}
	if !w.StartRun() || w.state != stateIntro || w.stage != 0 || w.attempts != 0 {
		t.Fatalf("second run failed: state=%v stage=%d attempts=%d", w.state, w.stage, w.attempts)
	}
	if w.player.maxHP != 120 || w.player.hp != 120 {
		t.Fatalf("second run health = %d/%d, want 120/120", w.player.hp, w.player.maxHP)
	}
	if w.loadout.skills[0] != upQte {
		t.Fatalf("second run lost the rune edit: %v", w.loadout.skills)
	}
}

func TestStartRunGrantsStartingRunes(t *testing.T) {
	w := newWorld(41)
	w.NewRun()
	defaults := defaultLoadout()
	for _, kind := range defaults.skills {
		if w.levels[kind] != 1 {
			t.Fatalf("NewRun rune %v = level %d, want 1 (levels=%v)", kind, w.levels[kind], w.levels)
		}
	}
	for kind, lvl := range w.levels {
		if lvl != 0 && !slices.Contains(defaults.skills, upgradeKind(kind)) {
			t.Fatalf("NewRun granted unchosen rune %v at level %d", upgradeKind(kind), lvl)
		}
	}
	if w.player.maxHP != baseMaxHP+25 || w.player.hp != baseMaxHP+25 {
		t.Fatalf("default starting runes: hp=%d/%d, want %d (base %d + 铁骨 25)", w.player.hp, w.player.maxHP, baseMaxHP+25, baseMaxHP)
	}
	s := w.stats()
	// 星璃's +10% lantern gain stacks with 聚灯's ×1.20.
	if math.Abs(s.primaryDamageMul-1.25) > 1e-9 || math.Abs(s.energyMul-1.32) > 1e-9 || math.Abs(s.dashCDMul-0.82) > 1e-9 {
		t.Fatalf("starting stats: damage=%v energy=%v dashCD=%v, want 1.25/1.32/0.82",
			s.primaryDamageMul, s.energyMul, s.dashCDMul)
	}

	// Retrying a stage keeps the starting runes at level 1.
	w.BeginBattle()
	w.TogglePause()
	w.RetryStage()
	if w.levels[upEdge] != 1 || w.levels[upHealth] != 1 || w.player.maxHP != baseMaxHP+25 || w.player.hp != baseMaxHP+25 {
		t.Fatalf("retry lost starting runes: levels=%v hp=%d/%d", w.levels, w.player.hp, w.player.maxHP)
	}

	// Picking a starting rune raises it to level 2 and applies immediately.
	w.choices = []upgradeKind{upHealth, upCrit, upEdge}
	w.state = stateUpgrade
	w.ChooseUpgrade(0)
	if w.levels[upHealth] != 2 || w.player.maxHP != baseMaxHP+50 || w.player.hp != baseMaxHP+50 {
		t.Fatalf("upgraded 铁骨: level=%d hp=%d/%d, want level 2 and %d/%d",
			w.levels[upHealth], w.player.hp, w.player.maxHP, baseMaxHP+50, baseMaxHP+50)
	}

	// Changing the loadout in setup grants the new runes instead of the old.
	w.ReturnToSetup()
	w.loadout.skills = []upgradeKind{upCadence, upCrit, upMove, upSlow}
	if !w.StartRun() {
		t.Fatal("StartRun rejected the new loadout")
	}
	for _, kind := range w.loadout.skills {
		if w.levels[kind] != 1 {
			t.Fatalf("new rune %v = level %d, want 1 (levels=%v)", kind, w.levels[kind], w.levels)
		}
	}
	if w.levels[upHealth] != 0 || w.levels[upEdge] != 0 {
		t.Fatalf("old starting runes survived: levels=%v", w.levels)
	}
	if w.player.maxHP != baseMaxHP || w.player.hp != baseMaxHP {
		t.Fatalf("loadout without 铁骨: hp=%d/%d, want %d/%d", w.player.hp, w.player.maxHP, baseMaxHP, baseMaxHP)
	}
}
