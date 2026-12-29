package main

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestProfileMissingFileYieldsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nightkeeper", "profile.json")
	res := loadProfile(path)
	if res.Existed || res.Quarantined || res.Err != nil {
		t.Fatalf("missing file: %+v", res)
	}
	if res.Profile.Version != profileVersion || res.Profile.HasLoadout || res.Profile.Stats != (profileStats{}) {
		t.Fatalf("missing file should yield clean defaults, got %+v", res.Profile)
	}
	s := newProfileStore(path)
	if p := s.snapshot(); p.Stats != (profileStats{}) || p.Settings != defaultProfileSettings() {
		t.Fatalf("new store snapshot = %+v", p)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("loading a missing profile must not create it, stat err = %v", err)
	}
}

func TestProfileCorruptOrInvalidFileIsQuarantined(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"garbage", "{not json"},
		{"empty", ""},
		{"bad hero", `{"version":1,"hasLoadout":true,"loadout":{"hero":99,"weapon":0,"skills":[0,1,2,3]}}`},
		{"bad weapon", `{"version":1,"hasLoadout":true,"loadout":{"hero":0,"weapon":-1,"skills":[0,1,2,3]}}`},
		{"duplicate rune", `{"version":1,"hasLoadout":true,"loadout":{"hero":0,"weapon":0,"skills":[0,0,2,3]}}`},
		{"short runes", `{"version":1,"hasLoadout":true,"loadout":{"hero":0,"weapon":0,"skills":[0,1,2]}}`},
		{"rune out of range", `{"version":1,"hasLoadout":true,"loadout":{"hero":0,"weapon":0,"skills":[0,1,2,99]}}`},
		{"negative kills", `{"version":1,"stats":{"totalKills":-3}}`},
		{"negative time", `{"version":1,"stats":{"bestTime":-1}}`},
		{"stage too deep", `{"version":1,"stats":{"bestStage":99}}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "profile.json")
			if err := os.WriteFile(path, []byte(tc.body), 0o644); err != nil {
				t.Fatal(err)
			}
			res := loadProfile(path)
			if !res.Quarantined {
				t.Fatalf("want quarantine, got %+v", res)
			}
			if res.Profile.Stats != (profileStats{}) || res.Profile.Version != profileVersion {
				t.Fatalf("quarantined load should return defaults, got %+v", res.Profile)
			}
			if _, err := os.Stat(path); !os.IsNotExist(err) {
				t.Fatalf("original corrupt profile still present: %v", err)
			}
			backups, err := filepath.Glob(path + profileCorruptSuffix + "-*")
			if err != nil || len(backups) != 1 {
				t.Fatalf("expected exactly one timestamped corrupt backup, got %v (err=%v)", backups, err)
			}
			saved, err := os.ReadFile(backups[0])
			if err != nil {
				t.Fatalf("corrupt copy missing: %v", err)
			}
			if string(saved) != tc.body {
				t.Fatalf("corrupt copy changed: %q", saved)
			}

			// A store loaded from the quarantined path starts clean and
			// writes a fresh valid file on the next change.
			s := newProfileStore(path)
			s.setSettings(profileSettings{Muted: true})
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("fresh profile not written: %v", err)
			}
			again := loadProfile(path)
			if again.Quarantined || !again.Existed || again.Err != nil || !again.Profile.Settings.Muted {
				t.Fatalf("reloaded profile = %+v", again)
			}
		})
	}
}

func TestProfileFutureVersionIsProtectedNotQuarantined(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.json")
	original := `{"version":99,"settings":{"muted":true},"stats":{},"customFutureField":123}`
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	res := loadProfile(path)
	if !res.WriteProtected || res.Quarantined || res.Err == nil {
		t.Fatalf("future version should be write-protected without quarantine: %+v", res)
	}
	s := newProfileStore(path)
	// Multiple session changes (settings, loadout, run stats) must never
	// overwrite the newer-version file on disk.
	s.setSettings(profileSettings{Muted: false, ReducedFlash: true})
	s.setLoadout(loadoutToProfileLoadout(defaultLoadout()))
	s.recordRunStart()
	s.recordRunProgress(runSegment{Kills: 12, Qtes: 2, Seconds: 30, Stage: 2})
	if s.lastError() == nil {
		t.Fatal("expected protected-store write attempts to report an error")
	}
	if _, _, dirty, protected := s.statusInfo(); !dirty || !protected || s.hasPendingWrite() {
		t.Fatalf("protected store should keep dirty session changes but never auto-write: dirty=%v protected=%v auto=%v", dirty, protected, s.hasPendingWrite())
	}
	if p := s.snapshot(); p.Settings.ReducedFlash != true || p.Stats.Runs != 1 || p.Stats.TotalKills != 12 {
		t.Fatalf("session memory should still play with changes: %+v", p)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("original profile disappeared: %v", err)
	}
	if string(after) != original {
		t.Fatalf("protected original was overwritten:\n got %s\nwant %s", after, original)
	}
	if backups, _ := filepath.Glob(path + profileCorruptSuffix + "*"); len(backups) != 0 {
		t.Fatalf("future-version file must not be renamed aside: %v", backups)
	}
}

func TestProfileQuarantineKeepsPreviousBackups(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.json")
	for i, body := range []string{"{first broken", "{second broken"} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		res := loadProfile(path)
		if !res.Quarantined || res.WriteProtected || res.Err != nil {
			t.Fatalf("quarantine %d failed: %+v", i, res)
		}
	}
	backups, err := filepath.Glob(path + profileCorruptSuffix + "-*")
	if err != nil || len(backups) != 2 {
		t.Fatalf("want 2 preserved backups (never deleting older ones), got %v (err=%v)", backups, err)
	}
	seen := map[string]bool{}
	for _, b := range backups {
		data, err := os.ReadFile(b)
		if err != nil {
			t.Fatal(err)
		}
		seen[string(data)] = true
	}
	if !seen["{first broken"] || !seen["{second broken"] {
		t.Fatalf("backup contents wrong: %v", seen)
	}
}

func TestProfileWriteFailureRetriesIdenticalCommit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.json")
	s := newProfileStore(path)
	failuresLeft := 2
	attempts := 0
	s.writeAtomic = func(p string, prof profile) error {
		attempts++
		if failuresLeft > 0 {
			failuresLeft--
			return errors.New("injected disk failure")
		}
		return writeProfileAtomic(p, prof)
	}

	want := profileSettings{Muted: true, ReducedFlash: true}
	// Three IDENTICAL commits: the first two fail on disk and must NOT be
	// swallowed by an equality check; the third retries and succeeds.
	s.setSettings(want)
	s.setSettings(want)
	if s.lastError() == nil || !s.hasPendingWrite() {
		t.Fatalf("after failed writes store should report dirty error: err=%v", s.lastError())
	}
	s.setSettings(want)
	if s.lastError() != nil || s.hasPendingWrite() {
		t.Fatalf("after recovery store should be clean: err=%v", s.lastError())
	}
	if attempts != 3 {
		t.Fatalf("write attempts = %d, want 3 (no equality short-circuit while dirty)", attempts)
	}
	if loaded := loadProfile(path); loaded.Err != nil || loaded.Profile.Settings != want {
		t.Fatalf("reloaded after recovery = %+v", loaded)
	}
}

func TestProfileMutateIsAtomicUnderConcurrency(t *testing.T) {
	s := newProfileStore("") // memory-only store
	var wg sync.WaitGroup
	const goroutines = 8
	const perG = 60
	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range perG {
				s.mutate(func(p *profile) {
					p.Stats.TotalKills++
					p.Stats.TotalSeconds += 1
				})
			}
		}()
	}
	wg.Wait()
	if st := s.statsSnapshot(); st.TotalKills != goroutines*perG || st.TotalSeconds != goroutines*perG {
		t.Fatalf("lost concurrent updates: %+v, want %d", st, goroutines*perG)
	}
}

func TestProfileRoundTripAndAtomicReplace(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.json")
	s := newProfileStore(path)
	loadout := profileLoadout{Hero: int(heroBailu), Weapon: int(weaponCrossbow), Skills: []int{int(upCrit), int(upRange), int(upMove), int(upLeech)}}
	s.setSettings(profileSettings{Muted: true, ReducedFlash: true})
	s.setLoadout(loadout)
	s.recordRunStart()
	s.settleStage(runSegment{Stage: 1}, true, 0)
	settleTestRun(s, runRecord{Victory: true, StageReached: 3, TotalSeconds: 123.5, Kills: 77, Qtes: 5, Defeats: 1}, 2)
	if err := s.lastError(); err != nil {
		t.Fatalf("store error: %v", err)
	}

	// No temp files left behind and exactly one active profile file.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "profile.json" {
		t.Fatalf("unexpected files after atomic save: %v", entries)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var onDisk profile
	if err := json.Unmarshal(raw, &onDisk); err != nil {
		t.Fatalf("saved file is not valid JSON: %v", err)
	}
	if onDisk.Version != profileVersion || !onDisk.Settings.Muted || !onDisk.Settings.ReducedFlash ||
		!onDisk.HasLoadout || onDisk.Stats.Wins != 1 || onDisk.Stats.BestStage != 3 ||
		onDisk.Stats.TotalKills != 77 || onDisk.Stats.WinsAfterRetry != 1 || !onDisk.Stats.MaxedRune {
		t.Fatalf("on-disk profile = %+v", onDisk)
	}

	reloaded := newProfileStore(path)
	got := reloaded.snapshot()
	want := s.snapshot()
	if !profilesEqual(got, want) {
		t.Fatalf("reloaded profile differs:\n got %+v\nwant %+v", got, want)
	}
	if !slices.Equal(got.Loadout.Skills, loadout.Skills) {
		t.Fatalf("skills = %v, want %v", got.Loadout.Skills, loadout.Skills)
	}

	// Overwriting with a smaller payload must replace, not corrupt, the file.
	reloaded.setLoadout(profileLoadout{Hero: int(heroQingzhi), Weapon: int(weaponStaff), Skills: []int{0, 1, 2, 3}})
	third := newProfileStore(path)
	if third.snapshot().Loadout.Hero != int(heroQingzhi) {
		t.Fatalf("overwrite did not replace loadout: %+v", third.snapshot().Loadout)
	}
	if third.snapshot().Stats.Wins != 1 {
		t.Fatalf("stats lost on loadout overwrite: %+v", third.snapshot().Stats)
	}
}

func TestProfileV1ToV2MigrationPreservesAndPersists(t *testing.T) {
	for _, tc := range []struct {
		name           string
		muted, reduced bool
	}{
		{"reduced user", true, true},
		{"default user", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "profile.json")
			v1 := `{"version":1,"settings":{"muted":` + boolStr(tc.muted) + `,"reducedFlash":` + boolStr(tc.reduced) + `},"hasLoadout":true,"loadout":{"hero":2,"weapon":4,"skills":[3,2,10,13]},"stats":{"runs":4,"wins":1,"totalKills":88}}` + "\n"
			if err := os.WriteFile(path, []byte(v1), 0o644); err != nil {
				t.Fatal(err)
			}
			s := newProfileStore(path)
			p := s.snapshot()
			if p.Version != profileVersion || p.Settings.Muted != tc.muted || p.Settings.ReducedFlash != tc.reduced {
				t.Fatalf("v1 preferences lost in migration to v%d: %+v", p.Version, p.Settings)
			}
			if p.Meta.CosmeticUnlocked < 1 || !validProfileMeta(p.Meta) {
				t.Fatalf("migrated v3 Meta invalid: %+v", p.Meta)
			}
			if p.Settings.ReducedMotion != tc.reduced || p.Settings.MasterVolume != 1 || p.Settings.BGMVolume != 1 ||
				p.Settings.SFXVolume != 1 || p.Settings.ShakeScale != 1 || p.Settings.WindowW != 1280 || p.Settings.WindowH != 720 {
				t.Fatalf("v2 defaults wrong after migration: %+v", p.Settings)
			}
			if p.Stats.Runs != 4 || p.Stats.Wins != 1 || p.Stats.TotalKills != 88 ||
				p.Loadout.Hero != 2 || p.Loadout.Weapon != 4 {
				t.Fatalf("v1 stats/loadout lost: %+v", p)
			}
			if !p.HasLoadout || s.lastError() != nil {
				t.Fatalf("migration store error: err=%v hasLoadout=%v", s.lastError(), p.HasLoadout)
			}
			// File on disk is now current schema (rewritten once at load via v1->v2->v3).
			again := newProfileStore(path)
			if !profilesEqual(again.snapshot(), p) {
				t.Fatalf("persisted v2 differs from migrated memory:\n got %+v\nwant %+v", again.snapshot(), p)
			}
		})
	}
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func TestProfileInvalidSettingsRejected(t *testing.T) {
	s := newProfileStore("")
	bad := defaultProfile()
	bad.Settings.MasterVolume = -0.1
	if err := s.commit(bad); err == nil {
		t.Fatal("negative volume accepted")
	}
	bad = defaultProfile()
	bad.Settings.BGMVolume = 1.5
	if err := s.commit(bad); err == nil {
		t.Fatal("volume > 1 accepted")
	}
	bad = defaultProfile()
	bad.Settings.ShakeScale = math.NaN()
	if err := s.commit(bad); err == nil {
		t.Fatal("NaN shakeScale accepted")
	}
	bad = defaultProfile()
	bad.Settings.Binds[0] = 70000
	if err := s.commit(bad); err == nil {
		t.Fatal("out-of-range key code accepted")
	}
	// Zero volume (muted slider) and zero shake ARE valid explicit settings.
	okP := defaultProfile()
	okP.Settings.MasterVolume = 0
	okP.Settings.ShakeScale = 0
	if err := s.commit(okP); err != nil {
		t.Fatalf("zero volume/shake should be valid: %v", err)
	}
}

func TestProfileInvalidValuesRejectedAndUnaffected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.json")
	s := newProfileStore(path)
	s.setSettings(profileSettings{Muted: true})
	s.setLoadout(profileLoadout{Hero: 99, Weapon: 0, Skills: []int{0, 1, 2, 3}})
	s.setLoadout(profileLoadout{Hero: 0, Weapon: 0, Skills: []int{0, 0, 1, 2}})
	if p := s.snapshot(); p.HasLoadout || p.Loadout.Hero != int(defaultLoadout().hero) || p.Stats != (profileStats{}) {
		t.Fatalf("invalid loadouts should be ignored, got %+v", p)
	}
	// An invalid profile handed to commit directly is refused.
	bad := defaultProfile()
	bad.Stats.TotalKills = -1
	if err := s.commit(bad); err == nil {
		t.Fatal("commit accepted negative kills")
	}
	if p := s.snapshot(); p.Stats.TotalKills != 0 {
		t.Fatalf("rejected commit mutated store: %+v", p.Stats)
	}
}

func TestProfileWriteFailureKeepsSessionState(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "as-directory")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	s := newProfileStore(path)
	// Loading a directory fails with a non-ENOENT read error, which enables
	// write protection so a directory (or unreadable file) is never clobbered.
	s.recordRunStart()
	if s.lastError() == nil || !s.writeProtected {
		t.Fatalf("loading a directory should write-protect the store: err=%v protected=%v", s.lastError(), s.writeProtected)
	}
	if p := s.snapshot(); p.Stats.Runs != 1 {
		t.Fatalf("in-memory progress lost after write failure: %+v", p.Stats)
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Fatalf("original directory path disturbed: info=%v err=%v", info, err)
	}
}

// These ledger fixtures have no prior commits, so the entire run is the tail.
func settleTestRun(s *profileStore, rec runRecord, maxLevel int) []achievementDef {
	if rec.Victory {
		rec.ClearSeconds = rec.TotalSeconds
	}
	defs, _, _ := s.settleRun(runOutcome{
		Record: rec, MaxLevel: maxLevel,
		Tail: runSegment{Stage: rec.StageReached, Seconds: rec.TotalSeconds, Kills: rec.Kills, Qtes: rec.Qtes},
	})
	return defs
}

func TestProfileRunLedgerAndAchievements(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.json")
	s := newProfileStore(path)
	ids := func(defs []achievementDef) []string {
		out := make([]string, len(defs))
		for i, d := range defs {
			out[i] = d.ID
		}
		return out
	}

	s.recordRunStart()
	s.recordRunStart()
	if got := s.snapshot().Stats.Runs; got != 2 {
		t.Fatalf("Runs = %d, want 2", got)
	}
	if got := ids(s.settleStage(runSegment{Stage: 1}, true, 0)); !slices.Equal(got, []string{"no-hit"}) {
		t.Fatalf("first flawless stage unlocked %v", got)
	}
	if got := ids(s.settleStage(runSegment{Stage: 2}, false, 0)); len(got) != 0 {
		t.Fatalf("second stage unlocked %v", got)
	}
	if got := ids(s.settleStage(runSegment{Stage: 1}, true, 0)); len(got) != 0 {
		t.Fatalf("repeat flawless stage unlocked again: %v", got)
	}
	st := s.snapshot().Stats
	if st.BestStage != 2 || st.NoHitStages != 2 {
		t.Fatalf("stage ledger = %+v", st)
	}

	first := ids(settleTestRun(s, runRecord{Victory: true, StageReached: 3, TotalSeconds: 300, Kills: 60, Qtes: 10, Defeats: 1}, 2))
	wantFirst := []string{"first-victory", "rune-master", "swift-victory", "never-give-up"}
	if !slices.Equal(first, wantFirst) {
		t.Fatalf("first victory unlocked %v, want %v", first, wantFirst)
	}
	st = s.snapshot().Stats
	if st.Wins != 1 || st.BestTime != 300 || st.WinsAfterRetry != 1 || !st.MaxedRune ||
		st.TotalKills != 60 || st.TotalQtes != 10 || st.TotalSeconds != 300 || st.BestStage != 3 {
		t.Fatalf("stats after first victory = %+v", st)
	}

	// Slower second victory still adds kills/qtes and reaches the 100/25
	// milestones, but does not replace the best time.
	// Retries > 0 with Defeats == 0 (manual pause R restarts only) must NOT
	// increment WinsAfterRetry or re-unlock 百折不回.
	second := ids(settleTestRun(s, runRecord{Victory: true, StageReached: 3, TotalSeconds: 420, Kills: 40, Qtes: 15}, 1))
	wantSecond := []string{"hundred-kills", "qte-adept"}
	if !slices.Equal(second, wantSecond) {
		t.Fatalf("second victory unlocked %v, want %v", second, wantSecond)
	}
	st = s.snapshot().Stats
	if st.Wins != 2 || st.BestTime != 300 || st.WinsAfterRetry != 1 ||
		st.TotalKills != 100 || st.TotalQtes != 25 || st.TotalSeconds != 720 {
		t.Fatalf("stats after second victory = %+v", st)
	}

	// A defeat folds kills/time in without touching wins or best time.
	if got := ids(settleTestRun(s, runRecord{StageReached: 2, TotalSeconds: 100, Kills: 5, Qtes: 2}, 1)); len(got) != 0 {
		t.Fatalf("defeat unlocked %v", got)
	}
	st = s.snapshot().Stats
	if st.Wins != 2 || st.BestTime != 300 || st.BestStage != 3 || st.TotalKills != 105 ||
		st.TotalQtes != 27 || st.TotalSeconds != 820 || st.WinsAfterRetry != 1 {
		t.Fatalf("stats after defeat = %+v", st)
	}

	// Faster third victory with retries updates best time and retry wins.
	if got := ids(settleTestRun(s, runRecord{Victory: true, StageReached: 3, TotalSeconds: 240, Kills: 10, Qtes: 1, Defeats: 2}, 1)); len(got) != 0 {
		t.Fatalf("third victory unlocked %v", got)
	}
	st = s.snapshot().Stats
	if st.Wins != 3 || st.BestTime != 240 || st.WinsAfterRetry != 2 || st.TotalKills != 115 {
		t.Fatalf("stats after third victory = %+v", st)
	}
	// 7 legacy badges lit so far; the 2 batch-4A badges (elite-hunter, talent-apex)
	// require their own stats and light once those goals are met through real methods.
	if n := unlockedAchievementCount(st); n != len(achievementDefs)-2 {
		t.Fatalf("unlocked count before 4A goals = %d, want %d", n, len(achievementDefs)-2)
	}
	if got := s.recordRunProgress(runSegment{Kills: 20, Elites: 20}); len(got) != 1 || got[0].ID != "elite-hunter" {
		t.Fatalf("elite-hunter should light from 20 elite kills: %v", got)
	}
	s.addShards(30)
	if _, why := s.upgradeTalent(0); why != "" {
		t.Fatalf("first talent upgrade failed: %q", why)
	}
	if defs, why := s.upgradeTalent(0); why != "" || len(defs) != 1 || defs[0].ID != "talent-apex" {
		t.Fatalf("talent-apex should light after two upgrades to Lv2: defs=%v why=%q", defs, why)
	}
	st = s.snapshot().Stats
	if n := unlockedAchievementCount(st); n != len(achievementDefs) || s.litCount() != len(achievementDefs) {
		t.Fatalf("unlocked count = %d / litCount %d, want all %d", n, s.litCount(), len(achievementDefs))
	}

	// Every achievement definition has a unique id and non-empty copy.
	seen := map[string]bool{}
	for _, def := range achievementDefs {
		if def.ID == "" || seen[def.ID] || def.Name == "" || def.Desc == "" || def.Glyph == "" || def.Goal <= 0 {
			t.Fatalf("bad achievement definition: %+v", def)
		}
		seen[def.ID] = true
	}
}

func TestProfileDefaultLoadoutIsValid(t *testing.T) {
	p := defaultProfile()
	if !validProfile(p) {
		t.Fatalf("default profile is invalid: %+v", p)
	}
	if p.HasLoadout {
		t.Fatal("default profile must not claim a saved loadout")
	}
	if !validProfileLoadout(loadoutToProfileLoadout(defaultLoadout())) {
		t.Fatalf("default loadout not serialisable: %+v", defaultLoadout())
	}
	back := loadoutToProfileLoadout(defaultLoadout()).toLoadout()
	want := defaultLoadout()
	if back.hero != want.hero || back.weapon != want.weapon || !slices.Equal(back.skills, want.skills) {
		t.Fatalf("loadout round trip = %+v, want %+v", back, want)
	}
}

func TestDefaultProfilePathOverride(t *testing.T) {
	custom := filepath.Join(t.TempDir(), "custom", "save.json")
	t.Setenv("NIGHTKEEPER_PROFILE", custom)
	if got := defaultProfilePath(); got != custom {
		t.Fatalf("override path = %q, want %q", got, custom)
	}
	t.Setenv("NIGHTKEEPER_PROFILE", "")
	got := defaultProfilePath()
	if got != "" && !strings.HasSuffix(filepath.ToSlash(got), "nightkeeper/profile.json") {
		t.Fatalf("default path = %q", got)
	}
}
