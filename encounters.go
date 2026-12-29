package main

import "math/rand/v2"

// The first three clears reveal three different encounters. Draw the deck
// independently so skipping, toggling or rerolling never affects later offers.
type encounterKind uint8

const (
	encounterNone encounterKind = iota
	encounterFestival
	encounterMarket
	encounterMerchant
	encounterPact
	encounterCount
)

const (
	festivalEnergy      = 50
	festivalDashPenalty = 0.15
	marketTokens        = 2
	marketCost          = 15
	merchantCost        = 20
	pactDamageBonus     = 0.25
	pactRisk            = 0.20
)

type encounterOffer struct {
	kind     encounterKind
	rune     upgradeKind // upgradeCount when no owned rune can be raised
	accepted bool
}

func (w *world) rollEncounter() encounterOffer {
	rng := rand.New(rand.NewPCG(w.seed^0xba32cf94, w.seed^0x5b96cde1))
	deck := [...]encounterKind{encounterFestival, encounterMarket, encounterMerchant, encounterPact}
	for i := len(deck) - 1; i > 0; i-- {
		j := rng.IntN(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}
	offer := encounterOffer{kind: deck[w.stage], rune: upgradeCount}
	if offer.kind == encounterMerchant {
		var owned [upgradeCount]upgradeKind
		n := 0
		for k, lv := range w.levels {
			if lv > 0 && lv < maxUpgradeLevel {
				owned[n] = upgradeKind(k)
				n++
			}
		}
		if n > 0 {
			offer.rune = owned[rng.IntN(n)]
		}
	}
	return offer
}

func (o encounterOffer) cost() int {
	switch o.kind {
	case encounterMarket:
		return marketCost
	case encounterMerchant:
		return merchantCost
	}
	return 0
}

func (w *world) canAcceptEncounter() bool {
	o := w.offer
	if !w.canPickRoute() || o.kind == encounterNone || w.player.hp <= o.cost() {
		return false
	}
	return o.kind != encounterMerchant || (o.rune >= 0 && o.rune < upgradeCount &&
		w.levels[o.rune] > 0 && w.levels[o.rune] < maxUpgradeLevel)
}

func (w *world) toggleEncounter() bool {
	if !w.canAcceptEncounter() {
		return false
	}
	w.offer.accepted = !w.offer.accepted
	return true
}

// Called once on route confirmation, before drawing cards. The new stage's
// modifiers also apply to its draft previews. Retries never settle a trade.
func (w *world) commitEncounter() {
	o := w.offer
	w.encounter = encounterNone
	if o.accepted && w.canAcceptEncounter() {
		w.encounter = o.kind
		w.player.hp -= o.cost()
		switch o.kind {
		case encounterMarket:
			w.rerollTokens += marketTokens
		case encounterMerchant:
			w.grantRune(o.rune)
		}
	}
	w.offer = encounterOffer{}
}

func (k encounterKind) applyToStats(s *combatStats) {
	switch k {
	case encounterFestival:
		s.dashCDMul *= 1 + festivalDashPenalty
	case encounterPact:
		s.primaryDamageMul *= 1 + pactDamageBonus
		s.damageTakenMul *= 1 + pactRisk
	}
}
