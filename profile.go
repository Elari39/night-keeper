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
)

// profileVersion is the on-disk schema version. A file written by a newer
// build is treated as unreadable and quarantined instead of being overwritten
// silently with defaults.
const profileVersion = 1

// swiftVictorySeconds is the target time for the "疾风守夜" achievement.
const swiftVictorySeconds = 6 * 60

// profileSettings stores presentation/audio preferences that survive restarts.
type profileSettings struct {
	Muted        bool `json:"muted"`
	ReducedFlash bool `json:"reducedFlash"`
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
	WinsAfterRetry int     `json:"winsAfterRetry"`
	MaxedRune      bool    `json:"maxedRune"` // any run raised a rune to level 2
}

// profile is the complete persisted state.
type profile struct {
	Version    int             `json:"version"`
	Settings   profileSettings `json:"settings"`
	Loadout    profileLoadout  `json:"loadout"`
	HasLoadout bool            `json:"hasLoadout"`
	Stats      profileStats    `json:"stats"`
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
	{ID: "first-victory", Name: "初灯长明", Desc: "首次完成三关守夜", Glyph: "灯", Goal: 1,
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
	{ID: "swift-victory", Name: "疾风守夜", Desc: "6 分钟内完成一次守夜", Glyph: "风", Goal: 1,
		Current: func(st profileStats) int {
			if st.BestTime > 0 && st.BestTime <= swiftVictorySeconds {
				return 1
			}
			return 0
		}},
	{ID: "never-give-up", Name: "百折不回", Desc: "经历失败重试后完成守夜", Glyph: "毅", Goal: 1,
		Current: func(st profileStats) int { return st.WinsAfterRetry }},
}

func defaultProfile() profile {
	d := defaultLoadout()
	return profile{
		Version:    profileVersion,
		Loadout:    loadoutToProfileLoadout(d),
		HasLoadout: false,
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
		st.NoHitStages < 0 || st.WinsAfterRetry < 0 {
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
	if p.Version != profileVersion || !validProfileStats(p.Stats) {
		return false
	}
	if p.HasLoadout && !validProfileLoadout(p.Loadout) {
		return false
	}
	return true
}

func cloneProfile(p profile) profile {
	p.Loadout.Skills = append([]int(nil), p.Loadout.Skills...)
	return p
}

func profilesEqual(a, b profile) bool {
	return a.Version == b.Version &&
		a.Settings == b.Settings &&
		a.HasLoadout == b.HasLoadout &&
		a.Loadout.Hero == b.Loadout.Hero &&
		a.Loadout.Weapon == b.Loadout.Weapon &&
		slices.Equal(a.Loadout.Skills, b.Loadout.Skills) &&
		a.Stats == b.Stats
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

// profileLoad reports what happened while reading the profile file.
type profileLoad struct {
	Profile     profile
	Existed     bool
	Quarantined bool
	Err         error
}

// profileCorruptSuffix marks a file that could not be parsed or failed
// validation. It is kept beside the profile so a player can inspect or delete
// it, and the next save starts from clean defaults.
const profileCorruptSuffix = ".corrupt"

// loadProfile reads path. A missing file yields defaults without error. A
// corrupt or invalid file is moved aside to path+".corrupt" and defaults are
// returned so the game always starts.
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
		return profileLoad{Profile: def, Err: fmt.Errorf("读取灯录失败: %w", err)}
	}
	var p profile
	if err := json.Unmarshal(data, &p); err != nil || !validProfile(p) {
		qerr := quarantineProfile(path)
		if qerr != nil {
			return profileLoad{Profile: def, Existed: true, Err: qerr}
		}
		return profileLoad{Profile: def, Existed: true, Quarantined: true}
	}
	return profileLoad{Profile: p, Existed: true}
}

func quarantineProfile(path string) error {
	corrupt := path + profileCorruptSuffix
	if err := os.Remove(corrupt); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("隔离损坏的灯录失败: %w", err)
	}
	if err := os.Rename(path, corrupt); err != nil {
		return fmt.Errorf("隔离损坏的灯录失败: %w", err)
	}
	return nil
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

// profileStore owns the in-memory profile and serialises writes to disk.
// A store with an empty path keeps everything in memory, which is what tests
// and headless runs use.
type profileStore struct {
	mu      sync.Mutex
	path    string
	p       profile
	lastErr error
}

func newProfileStore(path string) *profileStore {
	res := loadProfile(path)
	s := &profileStore{path: path, p: cloneProfile(res.Profile)}
	if res.Quarantined {
		// The corrupt copy is the only error worth remembering; the active
		// profile is already back to healthy defaults.
		s.lastErr = nil
	} else {
		s.lastErr = res.Err
	}
	return s
}

// snapshot returns a deep copy safe for callers to mutate.
func (s *profileStore) snapshot() profile {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneProfile(s.p)
}

func (s *profileStore) lastError() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastErr
}

// commit validates and stores p, writing to disk only when it changed. Memory
// is updated even if the disk write fails so the current session keeps its
// progress; the error is retained for diagnostics.
func (s *profileStore) commit(p profile) error {
	p = cloneProfile(p)
	p.Version = profileVersion
	if !validProfile(p) {
		return errInvalidProfile
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if profilesEqual(s.p, p) {
		return nil
	}
	s.p = p
	if s.path == "" {
		return nil
	}
	err := writeProfileAtomic(s.path, p)
	s.lastErr = err
	return err
}

// mutate applies fn to a copy of the profile under the store lock, then
// commits it. fn may mutate the copy and may return a value.
func (s *profileStore) mutate(fn func(p *profile)) {
	s.mu.Lock()
	p := cloneProfile(s.p)
	fn(&p)
	s.mu.Unlock()
	_ = s.commit(p)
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

// recordStageClear updates the run ledger when a stage is cleared and returns
// any achievements that just became true.
func (s *profileStore) recordStageClear(stageIndex int, flawless bool) []achievementDef {
	var unlocked []achievementDef
	s.mutate(func(p *profile) {
		before := unlockedSet(p.Stats)
		st := &p.Stats
		if reached := stageIndex + 1; reached > st.BestStage {
			st.BestStage = min(reached, len(stageDefs))
		}
		if flawless {
			st.NoHitStages++
		}
		unlocked = newlyUnlocked(before, *st)
	})
	return unlocked
}

// runOutcome is the end-of-run summary handed to the profile. Stage is the
// number of the deepest stage reached (1-based).
type runOutcome struct {
	Victory  bool
	Stage    int
	Seconds  float64
	Kills    int
	Qtes     int
	Retries  int
	MaxLevel int
}

// recordRunEnd folds a finished (or abandoned) run into lifetime stats and
// returns any achievements that just became true.
func (s *profileStore) recordRunEnd(o runOutcome) []achievementDef {
	var unlocked []achievementDef
	s.mutate(func(p *profile) {
		before := unlockedSet(p.Stats)
		st := &p.Stats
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
		if o.MaxLevel >= maxUpgradeLevel {
			st.MaxedRune = true
		}
		if o.Victory {
			st.Wins++
			if o.Seconds > 0 && !math.IsNaN(o.Seconds) && !math.IsInf(o.Seconds, 0) &&
				(st.BestTime == 0 || o.Seconds < st.BestTime) {
				st.BestTime = o.Seconds
			}
			if o.Retries > 0 {
				st.WinsAfterRetry++
			}
		}
		unlocked = newlyUnlocked(before, *st)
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
