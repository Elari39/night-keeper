package main

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"
)

// challenge.go is pure logic (no Mygo imports): Ascension A0-A5 table, the
// 8-affix pool (4 positive / 4 negative), Crockford/FNV-1a seed codes and the
// atomic profile mutations for Ascension unlocks/records and daily first win.
// All schema v4 fields used here were pre-provisioned in batch 4B, so profileVersion
// stays 4.

const (
	minQteWindow            = 0.18
	maxSeedCodeLen          = 16
	dailyFirstWinShardBonus = 6
	crockfordAlphabet       = "0123456789ABCDEFGHJKMNPQRSTVWXYZ" // 32 chars, no I/L/O/U
)

type ascensionMods struct {
	enemyHPAdd      float64 // non-boss HP fractional add
	shotSpeedAdd    float64 // enemy bullet speed fractional add
	eliteHPAdd      float64 // extra elite HP fractional add (A3+ elite reinforcement)
	bossHPAdd       float64 // boss HP fractional add
	bossWindupScale float64 // boss telegraph duration scale (0 = 1.0 neutral)
	qteWindowSub    float64 // seconds subtracted from player QTE window
	shardMul        float64 // stage-clear and victory shard multiplier (0 = 1.0 neutral)
}

// ascensionTable is indexed by A0..A5. A0 must stay all-zero (neutral).
var ascensionTable = [6]ascensionMods{
	{},                                 // A0: normal night watch
	{enemyHPAdd: 0.10, shardMul: 1.15}, // A1
	{enemyHPAdd: 0.20, shotSpeedAdd: 0.08, shardMul: 1.30},                                                                               // A2
	{enemyHPAdd: 0.30, shotSpeedAdd: 0.12, eliteHPAdd: 0.20, qteWindowSub: 0.02, shardMul: 1.45},                                         // A3
	{enemyHPAdd: 0.40, shotSpeedAdd: 0.16, eliteHPAdd: 0.20, qteWindowSub: 0.03, shardMul: 1.60},                                         // A4
	{enemyHPAdd: 0.50, shotSpeedAdd: 0.20, eliteHPAdd: 0.20, bossHPAdd: 0.20, bossWindupScale: 0.90, qteWindowSub: 0.03, shardMul: 1.80}, // A5
}

func clampAscension(a int) int { return max(0, min(maxAscensionLevel, a)) }

func ascensionModsFor(a int) ascensionMods { return ascensionTable[clampAscension(a)] }

func ascensionName(a int) string { return fmt.Sprintf("A%d", clampAscension(a)) }

// runModifiers combines Ascension difficulty and challenge affixes into one
// snapshot stored on world. Zero value is completely neutral for normal runs.
type runModifiers struct {
	enemyHPAdd        float64
	bossHPAdd         float64
	enemyShotSpeedAdd float64
	enemyMoveAdd      float64
	eliteHPAdd        float64
	bossWindupScale   float64
	qteWindowSub      float64
	shardMul          float64
	stageClearHealAdd float64
	noFreeReroll      bool

	// Player-side fields folded into the run's metaBonuses snapshot at resetRun.
	pEnergyAdd float64
	pMoveAdd   float64
	pDashCDAdd float64
	pDamageAdd float64
	pHPFlatAdd float64
}

type affixDef struct {
	ID       string
	Name     string
	Desc     string
	Positive bool
}

var positiveAffixes = [4]affixDef{
	{ID: "juling", Name: "聚灵", Desc: "灯能获取 +20%", Positive: true},
	{ID: "qingshen", Name: "轻身", Desc: "移速 +10%、闪步冷却 -10%", Positive: true},
	{ID: "pojia", Name: "破甲", Desc: "主武伤害 +15%", Positive: true},
	{ID: "houdeng", Name: "厚灯", Desc: "生命上限 +30，过关多回 10% 生命", Positive: true},
}

var negativeAffixes = [4]affixDef{
	{ID: "wuzhong", Name: "雾重", Desc: "妖物移速 +12%", Positive: false},
	{ID: "danji", Name: "弹疾", Desc: "妖物弹速 +15%", Positive: false},
	{ID: "dengse", Name: "灯涩", Desc: "灯能获取 -20%", Positive: false},
	{ID: "wuyuan", Name: "无援", Desc: "选印免费重骰为 0（重骰符可用）", Positive: false},
}

// normalizeRunModeForAscension canonicalizes mode/ascension pairs:
// normal A0 -> (runModeNormal, 0); ascension A1..A5 -> (runModeAscension, 1..5);
// daily/custom challenges are mutually exclusive with Ascension and fixed at A0.
func normalizeRunModeForAscension(mode, ascension int) (int, int) {
	switch mode {
	case runModeDaily, runModeCustom:
		return mode, 0
	}
	if ascension <= 0 {
		return runModeNormal, 0
	}
	return runModeAscension, clampAscension(ascension)
}

func buildRunModifiers(mode, ascension, posIdx, negIdx int) runModifiers {
	mode, ascension = normalizeRunModeForAscension(mode, ascension)
	r := runModifiers{}
	if mode == runModeNormal || mode == runModeAscension {
		am := ascensionModsFor(ascension)
		r.enemyHPAdd = am.enemyHPAdd
		r.bossHPAdd = am.bossHPAdd
		r.enemyShotSpeedAdd = am.shotSpeedAdd
		r.eliteHPAdd = am.eliteHPAdd
		r.bossWindupScale = am.bossWindupScale
		r.qteWindowSub = am.qteWindowSub
		r.shardMul = am.shardMul
		return r
	}
	// Seed challenge: fixed A0 base + exactly 1 positive + 1 negative affix.
	if posIdx >= 0 && posIdx < len(positiveAffixes) {
		switch posIdx {
		case 0: // 聚灵
			r.pEnergyAdd += 0.20
		case 1: // 轻身
			r.pMoveAdd += 0.10
			r.pDashCDAdd += -0.10
		case 2: // 破甲
			r.pDamageAdd += 0.15
		case 3: // 厚灯
			r.pHPFlatAdd += 30
			r.stageClearHealAdd += 0.10
		}
	}
	if negIdx >= 0 && negIdx < len(negativeAffixes) {
		switch negIdx {
		case 0: // 雾重
			r.enemyMoveAdd += 0.12
		case 1: // 弹疾
			r.enemyShotSpeedAdd += 0.15
		case 2: // 灯涩
			r.pEnergyAdd += -0.20
		case 3: // 无援
			r.noFreeReroll = true
		}
	}
	return r
}

func (r runModifiers) applyToMeta(m *metaBonuses) {
	m.qteWindowSub += r.qteWindowSub
	m.energyAdd += r.pEnergyAdd
	m.moveAdd += r.pMoveAdd
	m.dashCDAdd += r.pDashCDAdd
	m.dmgAdd += r.pDamageAdd
	m.hpFlatAdd += r.pHPFlatAdd
}

func (w *world) enemyShotSpeedMul() float64 { return 1 + w.runMods.enemyShotSpeedAdd }

// bossWindupDuration scales a boss telegraph duration with an explicit floor so
// a boss NEVER becomes instantaneous. Neutral A0 returns base bit-identically.
func (w *world) bossWindupDuration(base, floorSec float64) float64 {
	s := w.runMods.bossWindupScale
	if s <= 0 || s == 1 {
		return base
	}
	return math.Max(floorSec, base*max(0.75, s))
}

func scaledShardAmount(base int, mul float64) int {
	if base <= 0 || mul <= 0 || mul == 1 {
		return base
	}
	return max(1, int(math.Round(float64(base)*mul)))
}

// pickDailyAffixes deterministically picks 1 positive (0..3) and 1 negative (0..3)
// affix from a dedicated local PCG stream (never touches w.rng / draftRng).
func pickDailyAffixes(seed uint64) (posIdx, negIdx int) {
	r := rand.New(rand.NewPCG(seed^0x517cc1b727220a95, seed^0x6eed0e9da4d94a4f))
	return r.IntN(len(positiveAffixes)), r.IntN(len(negativeAffixes))
}

func fnv1a64String(s string) uint64 {
	const offset uint64 = 14695981039346656037
	const prime uint64 = 1099511628211
	h := offset
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= prime
	}
	return h
}

// normalizeSeedInput uppercases ASCII and keeps only A-Z / 0-9, capped at
// maxSeedCodeLen runes so keyboard-only entry stays bounded.
func normalizeSeedInput(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	b := make([]byte, 0, min(len(s), maxSeedCodeLen))
	for i := 0; i < len(s) && len(b) < maxSeedCodeLen; i++ {
		c := s[i]
		if (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') {
			b = append(b, c)
		}
	}
	return string(b)
}

// seedFromCode maps any custom code (or Crockford daily code) to a uint64 seed
// via FNV-1a 64 over the normalized uppercase code.
func seedFromCode(code string) uint64 {
	n := normalizeSeedInput(code)
	if n == "" {
		n = "NK_DEFAULT_SEED"
	}
	return fnv1a64String("NK_SEED_V1|" + n)
}

func encodeCrockford8(v uint64) string {
	var b [8]byte
	for i := 7; i >= 0; i-- {
		b[i] = crockfordAlphabet[v&0x1f]
		v >>= 5
	}
	return string(b[:])
}

// dailySeedCode derives an 8-char Crockford code from local date string
// ("2006-01-02") under rule version NK_DAILY_V1, and the full seed hashed from it.
func dailySeedCode(dateStr string) (code string, seed uint64) {
	raw := fnv1a64String("NK_DAILY_V1|" + strings.TrimSpace(dateStr))
	code = encodeCrockford8(raw & 0xffffffffff) // low 40 bits -> exactly 8 chars
	return code, seedFromCode(code)
}

// ascensionSummaryText gives a short one-line description of an Ascension tier.
func ascensionSummaryText(a int) string {
	switch clampAscension(a) {
	case 0:
		return "标准守夜 · 灯屑 ×1.0"
	case 1:
		return "妖物生命 +10% · 灯屑 ×1.15"
	case 2:
		return "妖物生命 +20%、弹速 +8% · 灯屑 ×1.3"
	case 3:
		return "敌血+30% 弹速+12% · 精英强化 窗-0.02s · 屑×1.45"
	case 4:
		return "敌血+40% 弹速+16% · 精英强化 窗-0.03s · 屑×1.6"
	default:
		return "敌血+50% 弹速+20% Boss血+20% 预警-10% 窗-0.03s 屑×1.8"
	}
}

// challengeModeLabel returns the human label for a run mode + ascension pair.
func challengeModeLabel(mode, ascension int, seedLabel string) string {
	mode, ascension = normalizeRunModeForAscension(mode, ascension)
	switch mode {
	case runModeAscension:
		return fmt.Sprintf("进阶 %s", ascensionName(ascension))
	case runModeDaily:
		return "每日挑战 " + seedLabel
	case runModeCustom:
		return "自定义种子 " + seedLabel
	default:
		return "普通守夜 A0"
	}
}

// --- Profile atomic helpers (use pre-provisioned schema v4 Meta fields) ---

func (s *profileStore) setLastAscension(a int) {
	if s == nil {
		return
	}
	a = clampAscension(a)
	s.mutateIf(func(p *profile) bool {
		if a > p.Meta.AscensionUnlocked {
			a = p.Meta.AscensionUnlocked
		}
		if p.Meta.LastAscension == a {
			return false
		}
		p.Meta.LastAscension = a
		return true
	})
}

// recordChallengeOutcome records per-tier Ascension wins/best times, unlocks the
// next tier when clearing the highest unlocked one, and grants the once-per-day
// first-win shard bonus for Daily challenges. Returns (dailyBonusShards, newUnlockLevel).
func (s *profileStore) recordChallengeOutcome(mode, ascension int, victory bool, clearSeconds float64, dateStr string) (int, int) {
	if s == nil {
		return 0, 0
	}
	mode, ascension = normalizeRunModeForAscension(mode, ascension)
	dailyBonus, newUnlock := 0, 0
	s.mutateIf(func(p *profile) bool {
		// Reset outer outputs on every invocation in case mutateIf internals change.
		dailyBonus, newUnlock = 0, 0
		if !victory {
			return false
		}
		changed := false
		m := &p.Meta
		if mode == runModeNormal || mode == runModeAscension {
			m.AscensionWins[ascension]++
			changed = true
			if clearSeconds > 0 && !math.IsNaN(clearSeconds) && !math.IsInf(clearSeconds, 0) &&
				(m.AscensionBestTime[ascension] == 0 || clearSeconds < m.AscensionBestTime[ascension]) {
				m.AscensionBestTime[ascension] = clearSeconds
			}
			if ascension >= m.AscensionUnlocked && m.AscensionUnlocked < maxAscensionLevel {
				m.AscensionUnlocked++
				newUnlock = m.AscensionUnlocked
			}
		}
		if mode == runModeDaily && dateStr != "" && len(dateStr) <= 16 && m.DailyFirstWinDate != dateStr {
			m.DailyFirstWinDate = dateStr
			m.Shards = addShardsClamped(m.Shards, dailyFirstWinShardBonus)
			dailyBonus = dailyFirstWinShardBonus
			changed = true
		}
		if !changed {
			dailyBonus, newUnlock = 0, 0
			return false
		}
		return true
	})
	return dailyBonus, newUnlock
}

func (g *nightGame) localDateStr() string {
	if g.dailyDateOverride != "" {
		return g.dailyDateOverride
	}
	return time.Now().Format("2006-01-02")
}

// ascensionProgress is a zero-allocation value snapshot for Setup / modal draws.
type ascensionProgress struct {
	unlocked  int
	last      int
	bestTime  [6]float64
	wins      [6]int
	dailyDate string
}

func (s *profileStore) ascensionProgressSnapshot() ascensionProgress {
	if s == nil {
		return ascensionProgress{unlocked: maxAscensionLevel}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	m := s.p.Meta
	return ascensionProgress{
		unlocked:  m.AscensionUnlocked,
		last:      m.LastAscension,
		bestTime:  m.AscensionBestTime,
		wins:      m.AscensionWins,
		dailyDate: m.DailyFirstWinDate,
	}
}
