package main

import (
	"fmt"
	"math"
	"slices"
)

// meta.go implements batch 4A pure meta-progression logic (no Mygo imports):
// capped permanent talents (total bonus budget <= 12% hard cap), lamp-shard
// economy rules, schema v3 profileMeta (with deep-copy/equality/validation),
// persistent achievement lighting that never turns off, cosmetic-only lantern
// tones and 4 loadout presets. All profileStore mutations go through a single
// lock and commitLocked (so invalid results are rejected and failed operations
// never touch disk or dirty flags).

const (
	maxTalentLevel        = 2
	talentCount           = 5
	talentCostLv1         = 10
	talentCostLv2         = 20
	cosmeticCount         = 3
	cosmeticUnlockCost    = 15
	maxShardsCap          = 99999
	stageClearShardReward = 2
	victoryShardBonus     = 4
	eliteShardReward      = 1
	achievementShardBonus = 2

	// metaMaxPercentBudget is the promised hard ceiling on summed percentage
	// magnitudes of all max-level talents (3+2+2+2+3 = 12%).
	metaMaxPercentBudget = 12.0

	// legacyAlwaysUnlocked: every hero/weapon/rune shipped so far stays unlocked
	// forever; future horizontal unlock content only applies to IDs beyond these
	// legacy counts (and Meta.UnlockAll bypasses all future locks immediately).
	legacyHeroCount   = 4
	legacyWeaponCount = 6
	legacyRuneCount   = 24
)

const (
	talentEdge     int = iota // 锋魂: primary damage +1.5% / level (max +3%)
	talentCadence             // 疾风: primary interval -1% / level (max -2%)
	talentCrit                // 灵会: crit chance +1% / level (max +2%)
	talentMove                // 踏月: move speed +1% / level (max +2%)
	talentVitality            // 灯命: max HP +1.5% / level (max +3%)
)

type talentDef struct {
	name, unit string
	perPct     float64 // percentage magnitude per level (positive)
	maxPct     float64 // max percentage magnitude at Lv2
}

var talentDefs = [talentCount]talentDef{
	talentEdge:     {name: "锋魂", unit: "主武伤害", perPct: 1.5, maxPct: 3.0},
	talentCadence:  {name: "疾风", unit: "出手间隔", perPct: 1.0, maxPct: 2.0},
	talentCrit:     {name: "灵会", unit: "暴击率", perPct: 1.0, maxPct: 2.0},
	talentMove:     {name: "踏月", unit: "移动速度", perPct: 1.0, maxPct: 2.0},
	talentVitality: {name: "灯命", unit: "生命上限", perPct: 1.5, maxPct: 3.0},
}

func talentUpgradeCost(lv int) int {
	switch lv {
	case 0:
		return talentCostLv1
	case 1:
		return talentCostLv2
	default:
		return 0
	}
}

// talentMaxBudgetSum sums all max-level percentage magnitudes (must be <= 12%).
func talentMaxBudgetSum() float64 {
	sum := 0.0
	for _, t := range talentDefs {
		sum += t.maxPct
	}
	return sum
}

// metaBonuses holds additive fractional deltas so the ZERO VALUE is strictly
// neutral (no bonus). Because it is all float64 it is comparable and enters
// statsCacheKey cleanly.
type metaBonuses struct {
	dmgAdd     float64 // primaryDamageMul fractional add (max 0.03)
	cadenceSub float64 // primaryCadenceMul fractional reduction (max 0.02)
	critAdd    float64 // critChance additive fraction (max 0.02)
	moveAdd    float64 // moveMul fractional add (max 0.02)
	hpFracAdd  float64 // maxHP fractional add (max 0.03)
	// Run-mode / affix additions (all zero-neutral, also cached in statsCacheKey):
	energyAdd    float64 // energyMul fractional delta (affix 聚灵/灯涩)
	dashCDAdd    float64 // dashCDMul fractional delta (affix 轻身 -0.10)
	hpFlatAdd    float64 // flat maxHP delta (affix 厚灯 +30)
	qteWindowSub float64 // QTE window seconds reduction (Ascension A3+, floored at 0.18s)
}

func metaBonusesFor(lvls [5]int) metaBonuses {
	clampLv := func(i int) float64 { return float64(max(0, min(maxTalentLevel, lvls[i]))) }
	return metaBonuses{
		dmgAdd:     0.015 * clampLv(talentEdge),
		cadenceSub: 0.01 * clampLv(talentCadence),
		critAdd:    0.01 * clampLv(talentCrit),
		moveAdd:    0.01 * clampLv(talentMove),
		hpFracAdd:  0.015 * clampLv(talentVitality),
	}
}

// computeStatsWithMeta layers a run's meta snapshot on top of hero + rune levels.
// With metaBonuses{} it is bit-identical to computeStatsFor.
func computeStatsWithMeta(hero heroKind, lvls [upgradeCount]int, meta metaBonuses) combatStats {
	s := computeStatsFor(hero, lvls)
	if meta.hpFracAdd != 0 {
		s.maxHP = max(1, int(math.Round(float64(s.maxHP)*(1+meta.hpFracAdd))))
	}
	if meta.dmgAdd != 0 {
		s.primaryDamageMul *= 1 + meta.dmgAdd
	}
	if meta.cadenceSub != 0 {
		s.primaryCadenceMul *= 1 - meta.cadenceSub
	}
	if meta.critAdd != 0 {
		s.critChance = math.Min(1, s.critChance+meta.critAdd)
	}
	if meta.moveAdd != 0 {
		s.moveMul *= 1 + meta.moveAdd
	}
	if meta.energyAdd != 0 {
		s.energyMul *= math.Max(0.25, 1+meta.energyAdd)
	}
	if meta.dashCDAdd != 0 {
		s.dashCDMul *= math.Max(0.2, 1+meta.dashCDAdd)
	}
	if meta.hpFlatAdd != 0 {
		s.maxHP = max(1, s.maxHP+int(math.Round(meta.hpFlatAdd)))
	}
	if meta.qteWindowSub != 0 {
		s.qteWindow = math.Max(minQteWindow, s.qteWindow-meta.qteWindowSub)
	}
	return s
}

// profileMeta is the persisted meta-progression block introduced in schema v3.
// Slices inside it require cloneMetaProfile / metaProfileEqual (never ==).
type profileMeta struct {
	Shards           int               `json:"shards"`
	TalentLevels     [5]int            `json:"talentLevels"`
	LitAchievements  []string          `json:"litAchievements"`
	CosmeticUnlocked int               `json:"cosmeticUnlocked"`
	CosmeticSelected int               `json:"cosmeticSelected"`
	Presets          [4]profileLoadout `json:"presets"`
	PresetFilled     [4]bool           `json:"presetFilled"`
	UnlockAll        bool              `json:"unlockAll"`

	// Schema v4 additions (records hub, codex, and pre-provisioned 4C fields):
	RecentRuns        []runRecord      `json:"recentRuns"`
	Mastery           [24]masteryEntry `json:"mastery"` // indexed by hero*weaponCount + weapon
	EnemyCodexMask    uint64           `json:"enemyCodexMask"`
	DailyFirstWinDate string           `json:"dailyFirstWinDate"` // yyyy-mm-dd, "" = none
	AscensionUnlocked int              `json:"ascensionUnlocked"`
	AscensionBestTime [6]float64       `json:"ascensionBestTime"` // index by ascension 0..5
	AscensionWins     [6]int           `json:"ascensionWins"`
	LastAscension     int              `json:"lastAscension"`
}

func defaultProfileMeta() profileMeta {
	pl := loadoutToProfileLoadout(defaultLoadout())
	var presets [4]profileLoadout
	for i := 0; i < len(presets); i++ {
		presets[i] = profileLoadout{Hero: pl.Hero, Weapon: pl.Weapon, Skills: append([]int(nil), pl.Skills...)}
	}
	return profileMeta{
		CosmeticUnlocked: 1, // bit0 warm gold always unlocked
		CosmeticSelected: 0,
		Presets:          presets,
	}
}

func cloneMetaProfile(m profileMeta) profileMeta {
	m = cloneRecordsMeta(m)
	m.LitAchievements = slices.Clone(m.LitAchievements)
	for i := 0; i < len(m.Presets); i++ {
		m.Presets[i].Skills = append([]int(nil), m.Presets[i].Skills...)
	}
	return m
}

func metaProfileEqual(a, b profileMeta) bool {
	if a.Shards != b.Shards || a.TalentLevels != b.TalentLevels ||
		a.CosmeticUnlocked != b.CosmeticUnlocked || a.CosmeticSelected != b.CosmeticSelected ||
		a.PresetFilled != b.PresetFilled || a.UnlockAll != b.UnlockAll ||
		!slices.Equal(a.LitAchievements, b.LitAchievements) ||
		!recordsMetaEqual(a, b) {
		return false
	}
	for i := 0; i < len(a.Presets); i++ {
		if a.Presets[i].Hero != b.Presets[i].Hero || a.Presets[i].Weapon != b.Presets[i].Weapon ||
			!slices.Equal(a.Presets[i].Skills, b.Presets[i].Skills) {
			return false
		}
	}
	return true
}

func validProfileMeta(m profileMeta) bool {
	if m.Shards < 0 || m.Shards > maxShardsCap {
		return false
	}
	for _, lv := range m.TalentLevels {
		if lv < 0 || lv > maxTalentLevel {
			return false
		}
	}
	if m.CosmeticUnlocked < 1 || m.CosmeticUnlocked >= (1<<cosmeticCount) {
		return false
	}
	if m.CosmeticSelected < 0 || m.CosmeticSelected >= cosmeticCount ||
		(m.CosmeticUnlocked&(1<<m.CosmeticSelected)) == 0 {
		return false
	}
	for i := range m.Presets {
		if !validProfileLoadout(m.Presets[i]) {
			return false
		}
	}
	seen := make(map[string]bool, len(m.LitAchievements))
	for _, id := range m.LitAchievements {
		if seen[id] || !knownAchievementID(id) {
			return false
		}
		seen[id] = true
	}
	return validRecordsMeta(m)
}

func knownAchievementID(id string) bool {
	for _, def := range achievementDefs {
		if def.ID == id {
			return true
		}
	}
	return false
}

// syncLitAchievements merges persistent lit IDs with current stat-derived
// qualifications and writes back the canonical ordered list. Once an ID is in
// LitAchievements it NEVER goes dark again even if Current(stats) drops later.
// Returns only FIRST-TIME lit badges and awards their shard bonus once.
func syncLitAchievements(p *profile) []achievementDef {
	var orderedBuf [64]string
	n := 0
	var newly []achievementDef
	for _, def := range achievementDefs {
		already := slices.Contains(p.Meta.LitAchievements, def.ID)
		lit := already || def.Current(p.Stats) >= def.Goal
		if !lit {
			continue
		}
		if n < len(orderedBuf) {
			orderedBuf[n] = def.ID
			n++
		}
		if !already {
			newly = append(newly, def)
			p.Meta.Shards = addShardsClamped(p.Meta.Shards, achievementShardBonus)
		}
	}
	ordered := slices.Clone(orderedBuf[:n])
	if !slices.Equal(p.Meta.LitAchievements, ordered) {
		p.Meta.LitAchievements = ordered
	}
	return newly
}

func addShardsClamped(cur, add int) int {
	if add <= 0 {
		return cur
	}
	next := cur + add
	if next > maxShardsCap || next < 0 {
		return maxShardsCap
	}
	return next
}

// backfillLitAchievementsNoBonus records badges already earned by an older save
// without granting retroactive shard windfall and without firing unlock toasts.
func backfillLitAchievementsNoBonus(p *profile) {
	var buf [64]string
	n := 0
	for _, def := range achievementDefs {
		if slices.Contains(p.Meta.LitAchievements, def.ID) || def.Current(p.Stats) >= def.Goal {
			if n < len(buf) {
				buf[n] = def.ID
				n++
			}
		}
	}
	p.Meta.LitAchievements = slices.Clone(buf[:n])
}

// migrateProfileV2ToV3 upgrades a valid v2 profile to v3, filling meta defaults
// (warm-gold cosmetic unlocked, valid placeholder presets) and preserving every
// already-earned achievement in the persistent bitmap.
func migrateProfileV2ToV3(old profile) profile {
	m := defaultProfileMeta()
	old.Meta = m
	backfillLitAchievementsNoBonus(&old)
	old.Stats.MaxTalentLevel = 0
	old.Version = 3
	return old
}

func migrateProfileToCurrent(p profile) (profile, bool) {
	for p.Version < profileVersion {
		switch p.Version {
		case 1:
			p = migrateProfileV1ToV2(p)
		case 2:
			p = migrateProfileV2ToV3(p)
		case 3:
			p = migrateProfileV3ToV4(p)
		default:
			return p, false
		}
	}
	return p, p.Version == profileVersion
}

// legacyUnlock guards: existing 4 heroes, 6 weapons and 24 runes are ALWAYS
// available regardless of UnlockAll or future horizontal unlock tables.
func heroAlwaysUnlocked(hero heroKind) bool  { return hero >= 0 && hero < legacyHeroCount }
func weaponAlwaysUnlocked(w weaponKind) bool { return w >= 0 && w < legacyWeaponCount }
func runeAlwaysUnlocked(r upgradeKind) bool  { return r >= 0 && r < legacyRuneCount }

func isHeroUnlocked(m profileMeta, hero heroKind) bool {
	return m.UnlockAll || heroAlwaysUnlocked(hero)
}
func isWeaponUnlocked(m profileMeta, w weaponKind) bool {
	return m.UnlockAll || weaponAlwaysUnlocked(w)
}
func isRuneUnlocked(m profileMeta, r upgradeKind) bool {
	return m.UnlockAll || runeAlwaysUnlocked(r)
}

// mutator helper with single lock: fn returns false to abort without commit.
func (s *profileStore) mutateIf(fn func(p *profile) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := cloneProfile(s.p)
	if !fn(&p) {
		return
	}
	_ = syncLitAchievements(&p) // idempotent; explicit sync above already captured newly
	_ = s.commitLocked(p)
}

func (s *profileStore) addShards(n int) {
	if s == nil || n <= 0 {
		return
	}
	s.mutate(func(p *profile) {
		p.Meta.Shards = addShardsClamped(p.Meta.Shards, n)
	})
}

func (s *profileStore) upgradeTalent(talentID int) ([]achievementDef, string) {
	if s == nil {
		return nil, "灯录未加载，无法升级天赋"
	}
	var defs []achievementDef
	var reason string
	s.mutateIf(func(p *profile) bool {
		if talentID < 0 || talentID >= talentCount {
			reason = "未知的天赋项"
			return false
		}
		lv := p.Meta.TalentLevels[talentID]
		if lv >= maxTalentLevel {
			reason = "该天赋已升至满级 Lv.2"
			return false
		}
		cost := talentUpgradeCost(lv)
		if p.Meta.Shards < cost {
			reason = fmt.Sprintf("灯屑不足（需 %d，当前 %d）", cost, p.Meta.Shards)
			return false
		}
		p.Meta.Shards -= cost
		p.Meta.TalentLevels[talentID] = lv + 1
		if p.Meta.TalentLevels[talentID] > p.Stats.MaxTalentLevel {
			p.Stats.MaxTalentLevel = p.Meta.TalentLevels[talentID]
		}
		defs = syncLitAchievements(p)
		return true
	})
	return defs, reason
}

func (s *profileStore) buyOrSelectCosmetic(idx int) (bool, string) {
	if s == nil {
		return false, "灯录未加载"
	}
	var reason string
	ok := false
	s.mutateIf(func(p *profile) bool {
		if idx < 0 || idx >= cosmeticCount {
			reason = "未知的灯焰配色"
			return false
		}
		bit := 1 << idx
		if p.Meta.CosmeticUnlocked&bit != 0 {
			p.Meta.CosmeticSelected = idx
			ok = true
			return true
		}
		cost := cosmeticUnlockCost
		if p.Meta.Shards < cost {
			reason = fmt.Sprintf("灯屑不足（需 %d 灯屑解锁）", cost)
			return false
		}
		p.Meta.Shards -= cost
		p.Meta.CosmeticUnlocked |= bit
		p.Meta.CosmeticSelected = idx
		ok = true
		return true
	})
	return ok, reason
}

func (s *profileStore) savePreset(slot int, l loadout) bool {
	if s == nil || slot < 0 || slot >= 4 || !l.valid() {
		return false
	}
	s.mutate(func(p *profile) {
		p.Meta.Presets[slot] = loadoutToProfileLoadout(l)
		p.Meta.PresetFilled[slot] = true
	})
	return true
}

func (s *profileStore) loadPreset(slot int) (loadout, bool) {
	if s == nil {
		return loadout{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if slot < 0 || slot >= 4 || !s.p.Meta.PresetFilled[slot] {
		return loadout{}, false
	}
	l := s.p.Meta.Presets[slot].toLoadout()
	return l, l.valid()
}

func (s *profileStore) toggleUnlockAll() bool {
	if s == nil {
		return false
	}
	next := false
	s.mutate(func(p *profile) {
		p.Meta.UnlockAll = !p.Meta.UnlockAll
		next = p.Meta.UnlockAll
	})
	return next
}

func (s *profileStore) metaBonusesSnapshot() metaBonuses {
	if s == nil {
		return metaBonuses{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return metaBonusesFor(s.p.Meta.TalentLevels)
}

func (s *profileStore) cosmeticSnapshot() int {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.p.Meta.CosmeticSelected
}

func (s *profileStore) metaSnapshot() profileMeta {
	if s == nil {
		return defaultProfileMeta()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return cloneMetaProfile(s.p.Meta)
}

// isAchievementLit and litCount use tiny linear scans on <=64-entry canonical
// slice so UI frames never allocate maps per draw call.
func (s *profileStore) isAchievementLit(id string) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Contains(s.p.Meta.LitAchievements, id)
}

func (s *profileStore) litCount() int {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.p.Meta.LitAchievements)
}

func (s *profileStore) metaPrefsSnapshot() (metaBonuses, int) {
	if s == nil {
		return metaBonuses{}, 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return metaBonusesFor(s.p.Meta.TalentLevels), s.p.Meta.CosmeticSelected
}
