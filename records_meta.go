package main

import (
	"math"
	"slices"
)

// records_meta.go holds schema v4 run history, per-loadout mastery, codex
// encounter tracking and pre-provisioned 4C Ascension / daily-challenge fields
// on profileMeta (so 4C needs no further schema bump). All types here use only
// comparable scalars except RecentRuns slice (handled via slices.Equal/Clone).

const (
	maxRecentRuns    = 20
	masterySlotCount = 24 // heroCount(4) * weaponCount(6)
	runListPageSize  = 5
	codexPageSize    = 6

	// runMode values stored in runRecord.Mode and world.runMode.
	runModeNormal    = 0
	runModeAscension = 1
	runModeDaily     = 2
	runModeCustom    = 3

	maxAscensionLevel = 5
)

type runRecord struct {
	Hero         int     `json:"hero"`
	Weapon       int     `json:"weapon"`
	StageReached int     `json:"stageReached"` // 1-based deepest stage index + 1
	Victory      bool    `json:"victory"`
	Abandoned    bool    `json:"abandoned"` // ended via abandon/exit rather than victory
	Defeats      int     `json:"defeats"`   // real stateDefeat entries during the whole run
	Kills        int     `json:"kills"`     // total run kills across attempts (w.kills)
	Qtes         int     `json:"qtes"`      // total run QTEs across attempts (w.runQtes)
	ClearSeconds float64 `json:"clearSeconds"`
	TotalSeconds float64 `json:"totalSeconds"`
	Mode         int     `json:"mode"`      // runModeNormal/Ascension/Daily/Custom
	Ascension    int     `json:"ascension"` // 0..5
	SeedText     string  `json:"seedText"`
}

type masteryEntry struct {
	Runs               int     `json:"runs"`
	Wins               int     `json:"wins"`
	BestClearSeconds   float64 `json:"bestClearSeconds"`   // A0 normal best (0 = none)
	BestAscensionClear float64 `json:"bestAscensionClear"` // best A1+ clear seconds (0 = none)
	BestAscensionLevel int     `json:"bestAscensionLevel"` // ascension level of BestAscensionClear
}

func validFiniteNonNeg(f float64) bool {
	return f >= 0 && !math.IsNaN(f) && !math.IsInf(f, 0)
}

func cloneRecordsMeta(m profileMeta) profileMeta {
	m.RecentRuns = slices.Clone(m.RecentRuns)
	return m
}

func recordsMetaEqual(a, b profileMeta) bool {
	return slices.Equal(a.RecentRuns, b.RecentRuns) &&
		a.Mastery == b.Mastery &&
		a.EnemyCodexMask == b.EnemyCodexMask &&
		a.DailyFirstWinDate == b.DailyFirstWinDate &&
		a.AscensionUnlocked == b.AscensionUnlocked &&
		a.AscensionBestTime == b.AscensionBestTime &&
		a.AscensionWins == b.AscensionWins &&
		a.LastAscension == b.LastAscension
}

func validRunRecord(r runRecord) bool {
	if r.Hero < 0 || r.Hero >= int(heroCount) || r.Weapon < 0 || r.Weapon >= int(weaponCount) {
		return false
	}
	if r.StageReached < 0 || r.StageReached > len(stageDefs) || r.Defeats < 0 || r.Kills < 0 || r.Qtes < 0 {
		return false
	}
	if !validFiniteNonNeg(r.ClearSeconds) || !validFiniteNonNeg(r.TotalSeconds) {
		return false
	}
	if r.Mode < 0 || r.Mode > runModeCustom || r.Ascension < 0 || r.Ascension > maxAscensionLevel || len(r.SeedText) > 32 {
		return false
	}
	return true
}

func validRecordsMeta(m profileMeta) bool {
	if len(m.RecentRuns) > maxRecentRuns {
		return false
	}
	for _, r := range m.RecentRuns {
		if !validRunRecord(r) {
			return false
		}
	}
	for _, e := range m.Mastery {
		if e.Runs < 0 || e.Wins < 0 || e.Wins > e.Runs {
			return false
		}
		if !validFiniteNonNeg(e.BestClearSeconds) || !validFiniteNonNeg(e.BestAscensionClear) ||
			e.BestAscensionLevel < 0 || e.BestAscensionLevel > maxAscensionLevel {
			return false
		}
	}
	if len(m.DailyFirstWinDate) > 16 {
		return false
	}
	if m.AscensionUnlocked < 0 || m.AscensionUnlocked > maxAscensionLevel ||
		m.LastAscension < 0 || m.LastAscension > maxAscensionLevel {
		return false
	}
	for i := 0; i < 6; i++ {
		if !validFiniteNonNeg(m.AscensionBestTime[i]) || m.AscensionWins[i] < 0 {
			return false
		}
	}
	return true
}

// migrateProfileV3ToV4 preserves every v3 field and defaults all new v4 fields
// to their valid zero values (RecentRuns nil = empty, Mastery zeroed fixed array).
func migrateProfileV3ToV4(old profile) profile {
	old.Version = 4
	return old
}

func (g *nightGame) buildCurrentRunRecord(victory bool) runRecord {
	w := g.w
	mode := w.runMode
	return runRecord{
		Hero:         int(w.loadout.hero),
		Weapon:       int(w.loadout.weapon),
		StageReached: min(w.stage+1, len(stageDefs)),
		Victory:      victory,
		Abandoned:    !victory,
		Defeats:      g.runDefeats,
		Kills:        w.kills,
		Qtes:         w.runQtes,
		ClearSeconds: w.clearBattleSeconds(),
		TotalSeconds: max(0, w.runTime),
		Mode:         mode,
		Ascension:    w.ascension,
		SeedText:     w.seedLabel,
	}
}

// recordRunSummary prepends one runRecord (capped at maxRecentRuns, newest first)
// and updates lifetime Mastery for that hero/weapon pair. Best times are only
// updated on victories in normal A0 (BestClearSeconds) or Ascension A1+
// (BestAscensionClear / BestAscensionLevel); seed-challenge modes never overwrite
// either best time so affix speedruns cannot pollute normal records.
func (s *profileStore) recordRunSummary(rec runRecord) {
	if s == nil || !validRunRecord(rec) {
		return
	}
	s.mutate(func(p *profile) {
		m := &p.Meta
		next := make([]runRecord, 0, min(maxRecentRuns, len(m.RecentRuns)+1))
		next = append(next, rec)
		keep := min(len(m.RecentRuns), maxRecentRuns-1)
		next = append(next, m.RecentRuns[:keep]...)
		m.RecentRuns = next

		idx := rec.Hero*int(weaponCount) + rec.Weapon
		if idx >= 0 && idx < len(m.Mastery) {
			e := &m.Mastery[idx]
			e.Runs++
			if rec.Victory {
				e.Wins++
			}
			if rec.Victory && rec.ClearSeconds > 0 {
				switch rec.Mode {
				case runModeNormal:
					if e.BestClearSeconds == 0 || rec.ClearSeconds < e.BestClearSeconds {
						e.BestClearSeconds = rec.ClearSeconds
					}
				case runModeAscension:
					if e.BestAscensionClear == 0 || rec.ClearSeconds < e.BestAscensionClear {
						e.BestAscensionClear = rec.ClearSeconds
						e.BestAscensionLevel = rec.Ascension
					}
				}
			}
		}
	})
}

func (s *profileStore) recentRunsCount() int {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.p.Meta.RecentRuns)
}

func (s *profileStore) recentRunAt(i int) runRecord {
	if s == nil {
		return runRecord{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if i < 0 || i >= len(s.p.Meta.RecentRuns) {
		return runRecord{}
	}
	return s.p.Meta.RecentRuns[i]
}

func (s *profileStore) recordsHubSnapshot() ([24]masteryEntry, uint64) {
	if s == nil {
		return [24]masteryEntry{}, 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.p.Meta.Mastery, s.p.Meta.EnemyCodexMask
}
