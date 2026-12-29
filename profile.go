package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// profileVersion is the on-disk schema version. A file written by a newer
// build is treated as unreadable and quarantined instead of being overwritten
// silently with defaults.
const profileVersion = 4

// swiftVictorySeconds is the target time for the "疾风守夜" achievement.
const swiftVictorySeconds = 8 * 60

// runeMasterLevel is the rune level required by the "灯印满盈" achievement.
// It is intentionally decoupled from maxUpgradeLevel so raising the rune cap
// to Lv.3 never makes an existing Lv.2 achievement harder or unearned.
const runeMasterLevel = 2

// profileSettings stores presentation/audio preferences that survive restarts.
// All fields are comparable value types (fixed array Binds) so profileSettings
// remains comparable with ==. Binds stores ui.Key uint16 codes as ints (0 = use
// built-in default binding) so profile.go stays free of any Mygo import.
type profileSettings struct {
	Muted        bool `json:"muted"`
	ReducedFlash bool `json:"reducedFlash"`

	// Added in schema v2 (v1->v2 migration fills these defaults explicitly).
	MasterVolume  float64 `json:"masterVolume"`  // 0..1 (0 is valid: silent)
	BGMVolume     float64 `json:"bgmVolume"`     // 0..1 multiplier over track base volume
	SFXVolume     float64 `json:"sfxVolume"`     // 0..1 multiplier over SFX volume
	ReducedMotion bool    `json:"reducedMotion"` // stops menu entrance/motion (independent of flash)
	ShakeScale    float64 `json:"shakeScale"`    // 0..1 camera shake multiplier
	HighContrast  bool    `json:"highContrast"`  // stronger telegraph/hazard outlines
	Colorblind    bool    `json:"colorblind"`    // extra shape/outline encoding
	LargeText     bool    `json:"largeText"`     // larger small HUD text
	Fullscreen    bool    `json:"fullscreen"`    // remember fullscreen state
	WindowW       int     `json:"windowW"`       // content width (0 = default 1280)
	WindowH       int     `json:"windowH"`       // content height (0 = default 720)
	Binds         [7]int  `json:"binds"`         // custom ui.Key codes for 7 actions (0 = default)
	TutorialDone  bool    `json:"tutorialDone"`  // first-run micro guide completed or skipped (additive v2 bool)
}

// Key binding action indices (order matches profileSettings.Binds).
const (
	bindAttack = iota
	bindDash
	bindBurst
	bindMoveUp
	bindMoveDown
	bindMoveLeft
	bindMoveRight
	bindActionCount
)

func defaultProfileSettings() profileSettings {
	return profileSettings{
		MasterVolume: 1.0,
		BGMVolume:    1.0,
		SFXVolume:    1.0,
		ShakeScale:   1.0,
		WindowW:      1280,
		WindowH:      720,
	}
}

func validProfileSettings(s profileSettings) bool {
	vals := [4]float64{s.MasterVolume, s.BGMVolume, s.SFXVolume, s.ShakeScale}
	for _, v := range vals {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
			return false
		}
	}
	if s.WindowW != 0 && (s.WindowW < 960 || s.WindowW > 7680) {
		return false
	}
	if s.WindowH != 0 && (s.WindowH < 540 || s.WindowH > 4320) {
		return false
	}
	for _, b := range s.Binds {
		if b < 0 || b >= 65536 { // ui.Key is uint16; 0 means default
			return false
		}
	}
	return true
}

// profileLoadout is the serialisable form of loadout. Hero, weapon and runes
// are stored as small integers; validProfileLoadout rejects anything the game
// could not have produced itself.
type profileLoadout struct {
	Hero   int   `json:"hero"`
	Weapon int   `json:"weapon"`
	Skills []int `json:"skills"`
}

// profileStats is the lifetime ledger shown on the 灯录 screen. Achievements
// are derived from these numbers instead of being persisted separately, so the
// two can never disagree.
type profileStats struct {
	Runs           int     `json:"runs"`
	Wins           int     `json:"wins"`
	BestStage      int     `json:"bestStage"` // deepest stage reached, 0..len(stageDefs)
	BestTime       float64 `json:"bestTime"`  // fastest victory in seconds; 0 = none yet
	TotalKills     int     `json:"totalKills"`
	TotalQtes      int     `json:"totalQtes"`
	TotalSeconds   float64 `json:"totalSeconds"`
	NoHitStages    int     `json:"noHitStages"`
	WinsAfterRetry int     `json:"winsAfterRetry"` // victories after at least one real defeat (manual R restarts do not count)
	MaxedRune      bool    `json:"maxedRune"`      // any run raised a rune to runeMasterLevel (Lv.2), never cleared
	Defeats        int     `json:"defeats"`        // times the keeper actually reached stateDefeat (omitted in v1 saves -> 0)
	EliteKills     int     `json:"eliteKills"`     // lifetime elite kills (segment-ledger deduplicated, schema v3)
	MaxTalentLevel int     `json:"maxTalentLevel"` // highest talent level ever reached (0..maxTalentLevel, schema v3)
}

// profile is the complete persisted state.
type profile struct {
	Version    int             `json:"version"`
	Settings   profileSettings `json:"settings"`
	Loadout    profileLoadout  `json:"loadout"`
	HasLoadout bool            `json:"hasLoadout"`
	Stats      profileStats    `json:"stats"`
	Meta       profileMeta     `json:"meta"`
}

// achievementDef describes one derived badge on the 灯录 screen. Progress is
// Current(st) out of Goal; the badge lights up once progress reaches the goal.
type achievementDef struct {
	ID      string
	Name    string
	Desc    string
	Glyph   string
	Goal    int
	Current func(st profileStats) int
}

var achievementDefs = []achievementDef{
	{ID: "first-victory", Name: "初灯长明", Desc: "首次完成四关守夜", Glyph: "灯", Goal: 1,
		Current: func(st profileStats) int { return st.Wins }},
	{ID: "no-hit", Name: "清风两袖", Desc: "无伤通过任意一关", Glyph: "净", Goal: 1,
		Current: func(st profileStats) int { return st.NoHitStages }},
	{ID: "hundred-kills", Name: "百鬼夜行", Desc: "累计击败 100 只夜魇", Glyph: "斩", Goal: 100,
		Current: func(st profileStats) int { return st.TotalKills }},
	{ID: "qte-adept", Name: "踏影无痕", Desc: "累计完美闪避 25 次", Glyph: "影", Goal: 25,
		Current: func(st profileStats) int { return st.TotalQtes }},
	{ID: "rune-master", Name: "灯印满盈", Desc: "单局将任意灯印升至 2 级", Glyph: "印", Goal: 1,
		Current: func(st profileStats) int {
			if st.MaxedRune {
				return 1
			}
			return 0
		}},
	{ID: "swift-victory", Name: "疾风守夜", Desc: "8 分钟内完成一次守夜", Glyph: "风", Goal: 1,
		Current: func(st profileStats) int {
			if st.BestTime > 0 && st.BestTime <= swiftVictorySeconds {
				return 1
			}
			return 0
		}},
	{ID: "never-give-up", Name: "百折不回", Desc: "失败重试后通关（手动重开不计）", Glyph: "毅", Goal: 1,
		Current: func(st profileStats) int { return st.WinsAfterRetry }},
	// Appended in batch 4A (existing 7 badge IDs/order unchanged).
	{ID: "elite-hunter", Name: "百魇猎手", Desc: "累计击败 20 只精英妖物", Glyph: "猎", Goal: 20,
		Current: func(st profileStats) int { return st.EliteKills }},
	{ID: "talent-apex", Name: "灯芯圆满", Desc: "将任意一项灯芯天赋升至 2 级（满级）", Glyph: "芯", Goal: 2,
		Current: func(st profileStats) int { return st.MaxTalentLevel }},
}

func defaultProfile() profile {
	d := defaultLoadout()
	return profile{
		Version:    profileVersion,
		Settings:   defaultProfileSettings(),
		Loadout:    loadoutToProfileLoadout(d),
		HasLoadout: false,
		Meta:       defaultProfileMeta(),
	}
}

func loadoutToProfileLoadout(l loadout) profileLoadout {
	skills := make([]int, len(l.skills))
	for i, k := range l.skills {
		skills[i] = int(k)
	}
	return profileLoadout{Hero: int(l.hero), Weapon: int(l.weapon), Skills: skills}
}

func (pl profileLoadout) toLoadout() loadout {
	skills := make([]upgradeKind, len(pl.Skills))
	for i, k := range pl.Skills {
		skills[i] = upgradeKind(k)
	}
	return loadout{hero: heroKind(pl.Hero), weapon: weaponKind(pl.Weapon), skills: skills}
}

func validProfileLoadout(pl profileLoadout) bool {
	if pl.Hero < 0 || pl.Hero >= int(heroCount) || pl.Weapon < 0 || pl.Weapon >= int(weaponCount) {
		return false
	}
	if len(pl.Skills) != setupSlotCount {
		return false
	}
	seen := [upgradeCount]bool{}
	for _, s := range pl.Skills {
		if s < 0 || s >= int(upgradeCount) || seen[s] {
			return false
		}
		seen[s] = true
	}
	return true
}

func validProfileStats(st profileStats) bool {
	if st.Runs < 0 || st.Wins < 0 || st.TotalKills < 0 || st.TotalQtes < 0 ||
		st.NoHitStages < 0 || st.WinsAfterRetry < 0 || st.Defeats < 0 ||
		st.EliteKills < 0 || st.MaxTalentLevel < 0 || st.MaxTalentLevel > maxTalentLevel {
		return false
	}
	if st.BestStage < 0 || st.BestStage > len(stageDefs) {
		return false
	}
	if math.IsNaN(st.BestTime) || math.IsInf(st.BestTime, 0) || st.BestTime < 0 {
		return false
	}
	if math.IsNaN(st.TotalSeconds) || math.IsInf(st.TotalSeconds, 0) || st.TotalSeconds < 0 {
		return false
	}
	return true
}

func validProfile(p profile) bool {
	if p.Version != profileVersion || !validProfileStats(p.Stats) || !validProfileSettings(p.Settings) {
		return false
	}
	if p.HasLoadout && !validProfileLoadout(p.Loadout) {
		return false
	}
	if !validProfileMeta(p.Meta) {
		return false
	}
	return true
}

func cloneProfile(p profile) profile {
	p.Loadout.Skills = append([]int(nil), p.Loadout.Skills...)
	p.Meta = cloneMetaProfile(p.Meta)
	return p
}

func profilesEqual(a, b profile) bool {
	return a.Version == b.Version &&
		a.Settings == b.Settings &&
		a.HasLoadout == b.HasLoadout &&
		a.Loadout.Hero == b.Loadout.Hero &&
		a.Loadout.Weapon == b.Loadout.Weapon &&
		slices.Equal(a.Loadout.Skills, b.Loadout.Skills) &&
		a.Stats == b.Stats &&
		metaProfileEqual(a.Meta, b.Meta)
}

func unlockedSet(st profileStats) map[string]bool {
	out := make(map[string]bool, len(achievementDefs))
	for _, def := range achievementDefs {
		out[def.ID] = def.Current(st) >= def.Goal
	}
	return out
}

func newlyUnlocked(before map[string]bool, after profileStats) []achievementDef {
	var out []achievementDef
	for _, def := range achievementDefs {
		if !before[def.ID] && def.Current(after) >= def.Goal {
			out = append(out, def)
		}
	}
	return out
}

func achievementUnlocked(def achievementDef, st profileStats) bool {
	return def.Current(st) >= def.Goal
}

func unlockedAchievementCount(st profileStats) int {
	n := 0
	for _, def := range achievementDefs {
		if achievementUnlocked(def, st) {
			n++
		}
	}
	return n
}

// profileLoad reports what happened while reading the profile file. When
// WriteProtected is true, the store may play and keep session state in memory,
// but must never write defaults over the existing file on disk.
type profileLoad struct {
	Profile        profile
	Existed        bool
	Quarantined    bool
	WriteProtected bool
	Migrated       bool // file was older version and migrated in memory to profileVersion
	Err            error
}

// migrateProfileV1ToV2 upgrades a valid v1 payload to schema v2. Existing
// Muted and ReducedFlash values are kept; v1 ReducedFlash used to also stop
// motion, so ReducedMotion starts equal to old ReducedFlash to preserve the
// user's previous experience (they can now toggle them independently).
func migrateProfileV1ToV2(old profile) profile {
	s := defaultProfileSettings()
	s.Muted = old.Settings.Muted
	s.ReducedFlash = old.Settings.ReducedFlash
	s.ReducedMotion = old.Settings.ReducedFlash
	old.Version = 2
	old.Settings = s
	return old
}

// profileCorruptSuffix marks a file that could not be parsed or failed
// validation. Backups are written beside the profile with a unique timestamp
// suffix so earlier backups are never deleted.
const profileCorruptSuffix = ".corrupt"

// loadProfile reads path. A missing file yields defaults without error. A
// corrupt or invalid current-version file is atomically moved aside to a
// timestamped .corrupt-* backup and defaults are returned so the game starts.
// Unreadable files, failed renames and profiles written by a NEWER version set
// WriteProtected instead, so subsequent saves can never overwrite them.
func loadProfile(path string) profileLoad {
	def := defaultProfile()
	if path == "" {
		return profileLoad{Profile: def}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return profileLoad{Profile: def}
		}
		return profileLoad{Profile: def, Existed: true, WriteProtected: true, Err: fmt.Errorf("读取灯录失败: %w", err)}
	}
	var p profile
	if err := json.Unmarshal(data, &p); err != nil {
		return quarantineProfile(path, def)
	}
	if p.Version > profileVersion {
		return profileLoad{
			Profile:        def,
			Existed:        true,
			WriteProtected: true,
			Err:            fmt.Errorf("灯录版本 %d 高于当前支持的 %d，已保护原文件不被覆盖", p.Version, profileVersion),
		}
	}
	if p.Version < profileVersion {
		migrated, ok := migrateProfileToCurrent(p)
		if !ok || !validProfile(migrated) {
			return quarantineProfile(path, def)
		}
		return profileLoad{Profile: migrated, Existed: true, Migrated: true}
	}
	if !validProfile(p) {
		return quarantineProfile(path, def)
	}
	return profileLoad{Profile: p, Existed: true}
}

func quarantineProfile(path string, def profile) profileLoad {
	_, err := renameToUniqueBackup(path)
	if err != nil {
		// The original is still at path: keep write protection so the defaults
		// used for this session never replace it.
		return profileLoad{Profile: def, Existed: true, WriteProtected: true, Err: err}
	}
	return profileLoad{Profile: def, Existed: true, Quarantined: true}
}

func renameToUniqueBackup(path string) (string, error) {
	base := path + profileCorruptSuffix
	stamp := time.Now().Format("20060102-150405")
	corrupt := base + "-" + stamp
	for i := 1; ; i++ {
		_, err := os.Stat(corrupt)
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("检查灯录备份文件失败: %w", err)
		}
		corrupt = fmt.Sprintf("%s-%s-%d", base, stamp, i)
	}
	if err := os.Rename(path, corrupt); err != nil {
		return "", fmt.Errorf("隔离损坏的灯录失败: %w", err)
	}
	return corrupt, nil
}

// writeProfileAtomic writes JSON through a synced temp file in the same
// directory and renames it over the destination, so a crash never leaves a
// half-written profile behind.
func writeProfileAtomic(path string, p profile) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建灯录目录失败: %w", err)
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return fmt.Errorf("编码灯录失败: %w", err)
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(dir, ".profile-*.tmp")
	if err != nil {
		return fmt.Errorf("创建灯录临时文件失败: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("写入灯录失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("同步灯录失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("关闭灯录失败: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("替换灯录失败: %w", err)
	}
	cleanup = false
	return nil
}

var errInvalidProfile = errors.New("灯录数据无效")

var errProfileWriteProtected = errors.New("灯录受防覆盖保护，本次改动仅保留在当前会话")

// profileStore owns the in-memory profile and serialises writes to disk.
// A store with an empty path keeps everything in memory, which is what tests
// and headless runs use. `persisted` tracks the last snapshot known to be on
// disk; `dirty` stays true until a write succeeds so identical later commits
// still retry failed writes. `writeAtomic` is injectable for fault tests.
type profileStore struct {
	mu             sync.Mutex
	path           string
	p              profile
	persisted      profile
	dirty          bool
	writeProtected bool
	lastErr        error
	loadNotice     string
	writeAtomic    func(string, profile) error
}

func newProfileStore(path string) *profileStore {
	res := loadProfile(path)
	p := cloneProfile(res.Profile)
	s := &profileStore{
		path:           path,
		p:              p,
		persisted:      cloneProfile(p),
		writeProtected: res.WriteProtected,
	}
	if res.Quarantined {
		s.loadNotice = "原灯录已损坏，已另存为 .corrupt 备份并重新记录"
	} else if res.Err != nil {
		s.loadNotice = res.Err.Error()
		s.lastErr = res.Err
	}
	if res.Migrated && s.path != "" && !s.writeProtected {
		// Persist migrated schema immediately once (atomic write), so future
		// runs load v2 directly and a crash mid-session never loses migration.
		s.dirty = true
		_ = s.retrySave()
	}
	return s
}

// snapshot returns a deep copy safe for callers to mutate. Prefer statsSnapshot
// or settings on frame paths where Loadout.Skills does not need copying.
func (s *profileStore) snapshot() profile {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneProfile(s.p)
}

func (s *profileStore) statsSnapshot() profileStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.p.Stats
}

func (s *profileStore) settings() profileSettings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.p.Settings
}

func (s *profileStore) loadoutMatches(l loadout) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	pl := s.p.Loadout
	if pl.Hero != int(l.hero) || pl.Weapon != int(l.weapon) || len(pl.Skills) != len(l.skills) {
		return false
	}
	for i, k := range l.skills {
		if pl.Skills[i] != int(k) {
			return false
		}
	}
	return true
}

func (s *profileStore) lastError() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastErr
}

// statusInfo returns the current persistent-state health for non-intrusive UI
// warnings without allocating a deep copy.
func (s *profileStore) statusInfo() (err error, loadNotice string, dirty, protected bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastErr, s.loadNotice, s.dirty, s.writeProtected
}

// hasPendingWrite reports whether unsaved in-memory state should be retried.
func (s *profileStore) hasPendingWrite() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dirty && s.path != "" && !s.writeProtected
}

func (s *profileStore) commit(p profile) error {
	p = cloneProfile(p)
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.commitLocked(p)
}

func (s *profileStore) commitLocked(p profile) error {
	p.Version = profileVersion
	if !validProfile(p) {
		return errInvalidProfile
	}
	s.p = p
	if s.path == "" {
		s.dirty = false
		s.lastErr = nil
		return nil
	}
	if s.writeProtected {
		s.dirty = true
		s.lastErr = errProfileWriteProtected
		return s.lastErr
	}
	if !s.dirty && profilesEqual(s.persisted, p) {
		return nil
	}
	writeFn := s.writeAtomic
	if writeFn == nil {
		writeFn = writeProfileAtomic
	}
	if err := writeFn(s.path, p); err != nil {
		s.dirty = true
		s.lastErr = err
		return err
	}
	s.persisted = cloneProfile(p)
	s.dirty = false
	s.lastErr = nil
	return nil
}

// retrySave re-attempts an unsaved in-memory snapshot (for the timed retry in
// Update). It never writes when clean, in-memory-only or write-protected.
func (s *profileStore) retrySave() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hasPendingWriteLocked() {
		return s.lastErr
	}
	return s.commitLocked(cloneProfile(s.p))
}

func (s *profileStore) hasPendingWriteLocked() bool {
	return s.dirty && s.path != "" && !s.writeProtected
}

// mutate applies fn to a copy of the profile and commits it under ONE lock
// acquisition, so concurrent updates cannot be lost between clone and commit
// and fn never runs outside the store's serialisation boundary.
func (s *profileStore) mutate(fn func(p *profile)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := cloneProfile(s.p)
	fn(&p)
	// Central invariant: persistent LitAchievements always reflect current
	// stats plus previously lit IDs, even when callers use generic mutate.
	_ = syncLitAchievements(&p)
	_ = s.commitLocked(p)
}

func (s *profileStore) setSettings(v profileSettings) {
	s.mutate(func(p *profile) { p.Settings = v })
}

func (s *profileStore) setLoadout(pl profileLoadout) {
	if !validProfileLoadout(pl) {
		return
	}
	s.mutate(func(p *profile) {
		p.Loadout = profileLoadout{Hero: pl.Hero, Weapon: pl.Weapon, Skills: append([]int(nil), pl.Skills...)}
		p.HasLoadout = true
	})
}

func (s *profileStore) recordRunStart() {
	s.mutate(func(p *profile) { p.Stats.Runs++ })
}

// runSegment is one not-yet-committed slice of active play (an attempt that was
// just cleared, died, manually restarted or abandoned). Committing segments by
// delta rather than passing cumulative run totals prevents retry inflation.
type runSegment struct {
	Seconds   float64
	Kills     int
	Qtes      int
	EnemyMask uint64
	Stage     int // 1-based deepest stage represented by this segment (0 = don't touch BestStage)
	Defeats   int // real stateDefeat entries represented by this segment (0 or 1)
	Elites    int // elite kills in this segment (+Stats.EliteKills and +lamp shards, schema v3)
}

func (s *profileStore) recordRunProgress(seg runSegment) []achievementDef {
	var unlocked []achievementDef
	s.mutate(func(p *profile) {
		st := &p.Stats
		if seg.Stage > st.BestStage {
			st.BestStage = min(seg.Stage, len(stageDefs))
		}
		if seg.Defeats > 0 {
			st.Defeats += seg.Defeats
		}
		if seg.Kills > 0 {
			st.TotalKills += seg.Kills
		}
		if seg.Qtes > 0 {
			st.TotalQtes += seg.Qtes
		}
		if seg.Seconds > 0 && !math.IsNaN(seg.Seconds) && !math.IsInf(seg.Seconds, 0) {
			st.TotalSeconds += seg.Seconds
		}
		if seg.Elites > 0 {
			st.EliteKills += seg.Elites
			p.Meta.Shards = addShardsClamped(p.Meta.Shards, seg.Elites*eliteShardReward)
		}
		if seg.EnemyMask != 0 {
			p.Meta.EnemyCodexMask |= seg.EnemyMask
		}
		unlocked = syncLitAchievements(p)
	})
	return unlocked
}

// recordStageClear updates the run ledger when a stage is cleared and returns
// any achievements that just became true.
func (s *profileStore) recordStageClear(stageIndex int, flawless bool) []achievementDef {
	var unlocked []achievementDef
	s.mutate(func(p *profile) {
		st := &p.Stats
		if reached := stageIndex + 1; reached > st.BestStage {
			st.BestStage = min(reached, len(stageDefs))
		}
		if flawless {
			st.NoHitStages++
		}
		unlocked = syncLitAchievements(p)
	})
	return unlocked
}

// runOutcome is the end-of-run summary handed to the profile. Stage is the
// number of the deepest stage reached (1-based). Kills/Qtes/Seconds carry ONLY
// the final still-uncommitted segment delta when the game has already recorded
// earlier segments via recordRunProgress (direct callers without segment
// tracking pass the whole run, which also works). ClearSeconds is the sum of
// successful stage summary times for BestTime (falls back to Seconds).
type runOutcome struct {
	EnemyMask    uint64
	Mode         int // runModeNormal(0) default so legacy callers keep BestTime updates
	Ascension    int
	ShardMul     float64 // 0 means 1.0 (neutral)
	Victory      bool
	Stage        int
	Seconds      float64
	ClearSeconds float64
	Kills        int
	Qtes         int
	Retries      int
	Defeats      int
	MaxLevel     int
}

// recordRunEnd folds the final segment of a finished (or abandoned) run into
// lifetime stats and returns any achievements that just became true. A manual
// pause R restart is NOT a defeat: 百折不回 only counts o.Defeats > 0.
func (s *profileStore) recordRunEnd(o runOutcome) []achievementDef {
	var unlocked []achievementDef
	s.mutate(func(p *profile) {
		st := &p.Stats
		if o.EnemyMask != 0 {
			p.Meta.EnemyCodexMask |= o.EnemyMask
		}
		if reached := o.Stage; reached > st.BestStage {
			st.BestStage = min(reached, len(stageDefs))
		}
		if o.Kills > 0 {
			st.TotalKills += o.Kills
		}
		if o.Qtes > 0 {
			st.TotalQtes += o.Qtes
		}
		if o.Seconds > 0 && !math.IsNaN(o.Seconds) && !math.IsInf(o.Seconds, 0) {
			st.TotalSeconds += o.Seconds
		}
		if o.MaxLevel >= runeMasterLevel {
			st.MaxedRune = true
		}
		if o.Victory {
			st.Wins++
			best := o.ClearSeconds
			if best <= 0 {
				best = o.Seconds
			}
			if o.Mode == runModeNormal && best > 0 && !math.IsNaN(best) && !math.IsInf(best, 0) &&
				(st.BestTime == 0 || best < st.BestTime) {
				st.BestTime = best
			}
			if o.Defeats > 0 {
				st.WinsAfterRetry++
			}
			p.Meta.Shards = addShardsClamped(p.Meta.Shards, scaledShardAmount(victoryShardBonus, o.ShardMul))
		}
		unlocked = syncLitAchievements(p)
	})
	return unlocked
}

// defaultProfilePath resolves where the profile lives. NIGHTKEEPER_PROFILE
// overrides the location for portable copies or tests; otherwise the standard
// per-user config directory is used, under nightkeeper/profile.json.
func defaultProfilePath() string {
	if p := strings.TrimSpace(os.Getenv("NIGHTKEEPER_PROFILE")); p != "" {
		return p
	}
	dir, err := os.UserConfigDir()
	if err != nil || strings.TrimSpace(dir) == "" {
		return ""
	}
	return filepath.Join(dir, "nightkeeper", "profile.json")
}
