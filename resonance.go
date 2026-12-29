package main

// Only distinct runes count. A tag already seen on a different rune becomes
// active, independently of the run's fixed draft focus and of either rank.
func resonancesFor(levels [upgradeCount]int) runeTag {
	var seen, active runeTag
	for i, lv := range levels {
		if lv > 0 {
			tags := runeTagsFor(upgradeKind(i))
			active |= seen & tags
			seen |= tags
		}
	}
	return active
}

func (w *world) newResonances(kind upgradeKind) runeTag {
	if kind < 0 || kind >= upgradeCount || w.levels[kind] > 0 {
		return 0
	}
	after := w.levels
	after[kind] = 1
	return resonancesFor(after) &^ w.stats().resonances
}

const (
	resPrimaryPeriod  = 4
	resPrimaryBonus   = 0.30
	resCritPeriod     = 6
	resDodgeBonus     = 0.40
	resCutRefund      = 0.4
	resUltHeal        = 6
	resGuardReduction = 0.50
	resHasteDuration  = 1.5
	resHasteBonus     = 0.20
)

// Each melee swing or emitted ranged shot advances these counters once.
// Hit count, active frames, secondary projectiles and RNG are irrelevant.
func (w *world) consumeResonanceAttack() (float64, bool) {
	active := w.stats().resonances
	m := &w.mech
	mul, crit := 1.0, false
	if active&tagPrimary != 0 {
		m.primaryCount = (m.primaryCount + 1) % resPrimaryPeriod
		if m.primaryCount == 0 {
			mul *= 1 + resPrimaryBonus
		}
	}
	if active&tagCrit != 0 {
		m.critCount = (m.critCount + 1) % resCritPeriod
		crit = m.critCount == 0
	}
	if m.dodgeReady {
		mul *= 1 + resDodgeBonus
		m.dodgeReady = false
	}
	return mul, crit
}

// Only a primary attack may refund dash cooldown. A sword swing can cut
// multiple bullets across many ticks, but receives this refund just once.
func (w *world) refundDashOnCut() {
	if w.stats().resonances&tagCut != 0 {
		w.player.dashCooldown = max(0, w.player.dashCooldown-resCutRefund)
	}
}
