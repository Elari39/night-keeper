package main

// draft.go implements tag-weighted rune drafting, dominant-tag guarantee and
// bounded rerolls. Draft randomness uses ONLY world.draftRng so wave/spawn RNG
// and combat crit RNG are never perturbed by draft screens or rerolls.

type runeTag uint8

const (
	tagPrimary runeTag = 1 << iota
	tagCrit
	tagQTE
	tagCut
	tagUlt
	tagSurvival
	tagMobility
	tagBitCount = 7
)

var runeTagTable = [upgradeCount]runeTag{
	upEdge:      tagPrimary,
	upCadence:   tagPrimary,
	upRange:     tagPrimary,
	upCrit:      tagCrit,
	upEnergy:    tagUlt,
	upUltDamage: tagUlt,
	upUltSize:   tagUlt,
	upHealth:    tagSurvival,
	upArmor:     tagSurvival,
	upDash:      tagMobility,
	upMove:      tagMobility,
	upSlow:      tagQTE,
	upQte:       tagQTE,
	upLeech:     tagSurvival,

	upAfterimage:    tagQTE,
	upTimeEcho:      tagQTE,
	upReverseQi:     tagQTE | tagMobility,
	upCutWave:       tagCut | tagPrimary,
	upBladeQuake:    tagCut,
	upUltSpark:      tagUlt,
	upEmberField:    tagUlt,
	upPierceCrit:    tagCrit | tagPrimary,
	upStarSplash:    tagCrit | tagPrimary,
	upThunderCharge: tagQTE | tagCrit,
}

func runeTagsFor(kind upgradeKind) runeTag {
	if kind < 0 || kind >= upgradeCount {
		return 0
	}
	return runeTagTable[kind]
}

// draftFocusTag picks the most frequent tag among starting runes. Ties break by
// lowest tag bit value so the result is deterministic and reproducible.
func draftFocusTag(skills []upgradeKind) runeTag {
	tag, _ := draftFocusFor(skills)
	return tag
}

// draftFocusFor is shared by the live setup preview and the run-start snapshot.
// A dual-tag rune contributes one vote to each of its tags.
func draftFocusFor(skills []upgradeKind) (runeTag, int) {
	var counts [tagBitCount]int
	for _, k := range skills {
		tags := runeTagsFor(k)
		for b := range tagBitCount {
			if tags&(runeTag(1)<<b) != 0 {
				counts[b]++
			}
		}
	}
	var best runeTag
	bestCount := 0
	for b, count := range counts {
		if count > bestCount {
			bestCount = count
			best = 1 << b
		}
	}
	return best, bestCount
}

func (w *world) matchesDraftFocus(kind upgradeKind) bool {
	return runeTagsFor(kind)&w.draftFocus != 0
}

func (w *world) hasDraftFocusCandidate() bool {
	for i, lv := range w.levels {
		if lv < maxUpgradeLevel && w.matchesDraftFocus(upgradeKind(i)) {
			return true
		}
	}
	return false
}

// draftWeightFor gives modest tilts so builds converge without starving the
// wider rune pool (all non-maxed runes keep a healthy base weight).
func (w *world) draftWeightFor(kind upgradeKind) int {
	if kind < 0 || kind >= upgradeCount || w.levels[kind] >= maxUpgradeLevel {
		return 0
	}
	wt := 100
	if w.levels[kind] > 0 {
		wt += 60 // owned but not maxed: encourage finishing rune levels
	} else {
		wt += 20 // new rune: still attractive to try
	}
	if w.matchesDraftFocus(kind) {
		wt += 40 // dominant starting tag affinity
	}
	return wt
}

// pickWeightedCandidate picks one index from a non-empty pool of candidates
// with positive weights via roulette on draftRng, without heap allocation.
func (w *world) pickWeightedIndex(weights []int) int {
	total := 0
	for _, wt := range weights {
		if wt > 0 {
			total += wt
		}
	}
	if total <= 0 || len(weights) == 0 {
		return 0
	}
	r := w.draftRng.IntN(total)
	for i, wt := range weights {
		if wt <= 0 {
			continue
		}
		if r < wt {
			return i
		}
		r -= wt
	}
	return len(weights) - 1
}

// pickUpgrades draws up to three distinct non-maxed runes using tag/ownership
// weights, then guarantees at least one card matching draftFocus whenever any
// non-maxed rune with that tag exists and the initial draw missed it.
func (w *world) pickUpgrades() []upgradeKind {
	return w.pickUpgradesWeighted()
}

func (w *world) pickUpgradesWeighted() []upgradeKind {
	var cands [upgradeCount]upgradeKind
	var weights [upgradeCount]int
	n := 0
	for kind := upgradeKind(0); kind < upgradeCount; kind++ {
		wt := w.draftWeightFor(kind)
		if wt > 0 {
			cands[n] = kind
			weights[n] = wt
			n++
		}
	}
	want := min(3, n)
	out := make([]upgradeKind, 0, want)
	for len(out) < want {
		idx := w.pickWeightedIndex(weights[:n])
		out = append(out, cands[idx])
		// Remove chosen candidate from pool by swap-with-last on live prefix:
		// simplest in-place disable is setting weight 0, which keeps indices stable.
		weights[idx] = 0
	}

	// Dominant-tag guarantee.
	if w.draftFocus != 0 && len(out) > 0 {
		hasFocus := false
		for _, k := range out {
			if w.matchesDraftFocus(k) {
				hasFocus = true
				break
			}
		}
		if !hasFocus {
			// Fixed-size local arrays keep this helper heap-allocation free.
			var fcBuf [upgradeCount]upgradeKind
			var fwBuf [upgradeCount]int
			fcN := 0
			for i := 0; i < n; i++ {
				k := cands[i]
				if weights[i] <= 0 || !w.matchesDraftFocus(k) {
					continue
				}
				already := false
				for _, o := range out {
					if o == k {
						already = true
						break
					}
				}
				if !already {
					fcBuf[fcN] = k
					fwBuf[fcN] = w.draftWeightFor(k)
					fcN++
				}
			}
			if fcN > 0 {
				pick := fcBuf[w.pickWeightedIndex(fwBuf[:fcN])]
				slot := w.draftRng.IntN(len(out))
				out[slot] = pick
			}
		}
	}
	return out
}

func sameRuneSet(a, b []upgradeKind) bool {
	if len(a) != len(b) {
		return false
	}
	for _, x := range a {
		found := false
		for _, y := range b {
			if x == y {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// RerollDraft redraws the three choices in stateUpgrade, spending the free
// stage reroll first and then elite-dropped reroll tokens. It avoids repeating
// the exact previous 3-card set (best-effort within 8 draws so it always
// terminates) and preserves draftCtx.
func (w *world) RerollDraft() bool {
	if w.state != stateUpgrade || len(w.choices) == 0 {
		return false
	}
	if w.freeRerolls > 0 {
		w.freeRerolls--
	} else if w.rerollTokens > 0 {
		w.rerollTokens--
	} else {
		return false
	}
	prev := append([]upgradeKind(nil), w.choices...)
	var next []upgradeKind
	for attempt := 0; attempt < 8; attempt++ {
		next = w.pickUpgradesWeighted()
		if !sameRuneSet(next, prev) {
			break
		}
	}
	w.choices = next
	return true
}
