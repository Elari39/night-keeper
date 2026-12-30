package main

import (
	"fmt"
	"math"
	"testing"
)

// fightBot is a deliberately simple headless player used only to smoke-test
// balance. It orbits its nearest target, slashes in reach, dashes out of
// projectiles and charges, and fires a full lantern burst when something is in
// range. It does not see the future and does not use the mouse adapter.
type fightBot struct {
	strafeSign     float64
	flipCD         int
	priority       []upgradeKind
	useBurst       bool
	useDash        bool
	hero           heroKind
	weapon         weaponKind // zero value weaponBlade preserves legacy default
	route          stageRoute // routeNone keeps the default choice
	skills         []upgradeKind
	takeEncounters bool
}

func (b *fightBot) choose(w *world) {
	best, bestRank := -1, len(b.priority)
	for i, kind := range w.choices {
		for rank, wanted := range b.priority {
			if kind == wanted && rank < bestRank {
				best, bestRank = i, rank
			}
		}
	}
	if best < 0 && len(w.choices) > 0 {
		best = 0
	}
	w.ChooseUpgrade(best)
}

func (b *fightBot) input(w *world) stepInput {
	p := &w.player
	var in stepInput
	if b.strafeSign == 0 {
		b.strafeSign = 1
	}
	var target *enemy
	bestDistance := math.Inf(1)
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 || (enemySpecFor(e.kind).isBoss && e.action == actPhaseShift) {
			continue
		}
		d := e.pos.sub(p.pos).len() - e.radius
		if enemySpecFor(e.kind).isBoss {
			d -= 18
		}
		if e.kind == kindBellPriest {
			d -= 55 // priority-kill support priest to strip team shields
		}
		if d < bestDistance {
			bestDistance, target = d, e
		}
	}
	if target == nil {
		return in
	}

	// Incoming projectiles: step away from their closest approach, and dash
	// out when the impact is imminent.
	dodge := vec{}
	var dashDir vec
	urgent := false
	for i := range w.projectiles {
		pr := &w.projectiles[i]
		speed2 := pr.vel.dot(pr.vel)
		if speed2 < 1 {
			continue
		}
		t := p.pos.sub(pr.pos).dot(pr.vel) / speed2
		if t <= 0 || t > 0.45 {
			continue
		}
		closest := pr.pos.add(pr.vel.scale(t))
		off := p.pos.sub(closest)
		d := off.len()
		safe := pr.radius + playerRadius + 16
		if d >= safe {
			continue
		}
		offDir := off.norm()
		if d < 1e-6 {
			offDir = vec{-pr.vel.y, pr.vel.x}.norm().scale(b.strafeSign)
		}
		weight := (safe - d) / safe
		dodge = dodge.add(offDir.scale(1.2 + 2.2*weight))
		if t < 0.16 && b.useDash && p.dashCooldown <= 0 && !urgent {
			urgent, dashDir = true, offDir
		}
	}

	// Ground hazards (imp runes, candle-puppet ignition circles): step outside
	// the true blast radius before fuse runs out.
	for i := range w.hazards {
		h := &w.hazards[i]
		if h.fuse > 0.75 {
			continue
		}
		rel := p.pos.sub(h.pos)
		d := rel.len()
		safe := h.radius + playerRadius + 14
		if d < safe {
			away := rel.norm()
			if away.len() < 1e-6 {
				away = vec{1, 0}
			}
			dodge = dodge.add(away.scale(3.2))
			if h.fuse < 0.28 && b.useDash && p.dashCooldown <= 0 && !urgent {
				urgent, dashDir = true, away
			}
		}
	}

	// Ground charges and the boss phase-change windup.
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}
		if e.kind == kindStone || enemySpecFor(e.kind).isBoss {
			switch e.action {
			case actCharge:
				rel := p.pos.sub(e.pos)
				along := rel.dot(e.dir)
				side := rel.sub(e.dir.scale(along))
				if along > -e.radius && along < 220 && side.len() < e.radius+playerRadius+22 {
					sideDir := side.norm()
					if side.len() < 1e-6 {
						sideDir = vec{-e.dir.y, e.dir.x}
					}
					dodge = dodge.add(sideDir.scale(4))
					if b.useDash && along < 170 && p.dashCooldown <= 0 && !urgent {
						urgent, dashDir = true, sideDir
					}
				}
			case actTelegraph:
				// Keep some distance from a charging beast so the orbit can
				// swing clear when its direction locks.
				if gap := e.radius + playerRadius + 42 - p.pos.sub(e.pos).len(); gap > 0 && gap < 40 {
					dodge = dodge.add(p.pos.sub(e.pos).norm().scale(0.8))
				}
			}
		}
	}

	toTarget := target.pos.sub(p.pos)
	dist := toTarget.len()
	dirTo := vec{1, 0}
	if dist > 1e-6 {
		dirTo = toTarget.scale(1 / dist)
	}
	tangent := vec{-dirTo.y, dirTo.x}.scale(b.strafeSign)
	q := math.Pow((p.pos.x-arenaCX)/arenaRX, 2) + math.Pow((p.pos.y-arenaCY)/arenaRY, 2)
	if b.flipCD > 0 {
		b.flipCD--
	}
	if q > 0.50 && b.flipCD <= 0 {
		inward := vec{arenaCX, arenaCY}.sub(p.pos).norm()
		if tangent.dot(inward) < 0 {
			b.strafeSign *= -1
			b.flipCD = 35
			tangent = tangent.scale(-1)
		}
	}

	orbit := 96.0
	switch w.loadout.weapon {
	case weaponBow:
		orbit = 280
	case weaponCrossbow:
		orbit = 320
	case weaponStaff:
		orbit = 260
	case weaponChakram:
		orbit = 230
	}
	if w.currentWeaponClass() == classSword {
		switch target.kind {
		case kindBoss:
			orbit = 112
		case kindMoth:
			orbit = 90
		case kindStone:
			orbit = 104
		}
	}
	radial := math.Max(-1, math.Min(1, (dist-orbit)/55))
	move := dirTo.scale(radial).add(tangent.scale(0.9))
	if target.kind == kindStone && target.action == actChase && dist < 180 {
		move = move.add(dirTo.scale(-0.35))
	}
	if q > 0.62 {
		inward := vec{arenaCX, arenaCY}.sub(p.pos).norm()
		move = move.add(inward.scale(1.4))
	}
	move = move.add(dodge.scale(2.0))
	if l := move.len(); l > 1 {
		move = move.scale(1 / l)
	}

	// Swing whenever the current target is within reach. Hold off when a
	// charging enemy is the target, so the dodge keeps priority.
	dangerousTarget := false
	if target.kind == kindStone || enemySpecFor(target.kind).isBoss || (target.kind == kindCandlePuppet && target.action == actIgnite) {
		switch target.action {
		case actIgnite:
			if target.kind == kindCandlePuppet {
				dangerousTarget = true
			}
		case actTelegraph, actCharge, actPhaseShift:
			dangerousTarget = true
		}
	}

	if w.currentWeaponClass() == classSword {
		if dist <= 100+target.radius && !dangerousTarget {
			in.attackHeld = true
			in.attackDir = dirTo
		}
	} else if dist <= autoAimRange(w.loadout.weapon) {
		in.attackHeld = true
		in.attackDir = dirTo
	}

	if b.useBurst && p.energy >= energyMax {
		radius := w.burstRadius()
		for i := range w.enemies {
			e := &w.enemies[i]
			if e.hp <= 0 || (enemySpecFor(e.kind).isBoss && e.action == actPhaseShift) {
				continue
			}
			if e.pos.sub(p.pos).len() <= radius+e.radius-4 {
				in.burstPressed = true
				break
			}
		}
	}

	if urgent && b.useDash && p.dashCooldown <= 0 && dashDir.len() > 0 {
		move = dashDir.norm()
		in.dashPressed = true
	}
	in.move = move
	return in
}

type botResult struct {
	state      gameState
	stage      int
	wave       int
	hp         int
	maxHP      int
	time       float64
	kills      int
	hits       int
	casts      int
	levels     [upgradeCount]int
	entered    bool
	evolved    bool
	encounters int
}

func (r botResult) won() bool { return r.state == stateVictory }

func (r botResult) String() string {
	return fmt.Sprintf("state=%d stage=%d wave=%d hp=%d/%d t=%.1fs kills=%d levels=%v",
		r.state, r.stage, r.wave, r.hp, r.maxHP, r.time, r.kills, r.levels)
}

func runFightBot(seed uint64, b *fightBot) botResult {
	return runChallengeFightBot(seed, runModeNormal, 0, 0, 0, b)
}

// Compare both paths with the same inputs to the bot policy. It never retries
// or spends rerolls, so the results measure survival, not human win rates.
func TestFightBotRouteMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("full route matrix")
	}
	for _, a := range []int{0, 3} {
		mode, level := normalizeRunModeForAscension(runModeNormal, a)
		for _, path := range []stageRoute{routeWarm, routeHunt} {
			var total, wins, hits, casts int
			var elapsed float64
			for hero := range heroKind(heroCount) {
				for weapon := range weaponKind(weaponCount) {
					for _, seed := range []uint64{11, 37} {
						b := &fightBot{hero: hero, weapon: weapon, route: path, useBurst: true, useDash: true,
							priority: []upgradeKind{upHealth, upEdge, upUltDamage, upDash}}
						r := runChallengeFightBot(seed, mode, level, 0, 0, b)
						if !r.entered || (!r.won() && r.state != stateDefeat) || !(r.time > 0) {
							t.Fatalf("A%d route=%d hero=%d weapon=%d seed=%d stalled: %v", a, path, hero, weapon, seed, r)
						}
						total++
						if r.won() {
							wins++
							elapsed += r.time
						}
						hits += r.hits
						casts += r.casts
						t.Logf("A%d %s %s %s seed=%d won=%t time=%.1f hits=%d casts=%d", a, routeName(path), heroDefs[hero].name, weaponDefs[weapon].name, seed, r.won(), r.time, r.hits, r.casts)
					}
				}
			}
			if wins == 0 {
				t.Errorf("A%d route %d: no wins across any loadout", a, path)
			}
			t.Logf("ROUTES A%d %s wins=%d/%d avgWin=%.1fs avgHits=%.1f avgCasts=%.1f", a, routeName(path), wins, total, elapsed/float64(max(1, wins)), float64(hits)/float64(total), float64(casts)/float64(total))
		}
	}
}

// Exercise the opt-in paths separately so the route matrix keeps its baseline.
func TestFightBotEvolutionMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("full evolution and encounter matrix")
	}
	for _, a := range []int{0, 3} {
		mode, level := normalizeRunModeForAscension(runModeNormal, a)
		for _, path := range []stageRoute{routeWarm, routeHunt} {
			var wins, total, evolved, deals int
			var elapsed float64
			for hero := range heroKind(heroCount) {
				for weapon := range weaponKind(weaponCount) {
					recipe := evolutionRecipes[weapon]
					b := &fightBot{hero: hero, weapon: weapon, route: path, useBurst: true, useDash: true, takeEncounters: true,
						skills:   []upgradeKind{recipe.first, recipe.second, upHealth, upUltDamage},
						priority: []upgradeKind{upHealth, upEdge, upUltDamage, upDash}}
					seed := uint64(119 + int(hero)*int(weaponCount) + int(weapon))
					r := runChallengeFightBot(seed, mode, level, 0, 0, b)
					if !r.entered || (!r.won() && r.state != stateDefeat) || (r.stage > 0 && !r.evolved) || r.encounters > r.stage {
						t.Fatalf("A%d %s %s %s stalled or skipped evolution: %v", a, routeName(path), heroDefs[hero].name, recipe.name, r)
					}
					total++
					if r.evolved {
						evolved++
					}
					deals += r.encounters
					if r.won() {
						wins++
						elapsed += r.time
					}
				}
			}
			if wins == 0 || deals == 0 {
				t.Fatalf("A%d %s: no wins or no encounters", a, routeName(path))
			}
			t.Logf("EVOLUTION A%d %s wins=%d/%d avgWin=%.1fs evolved=%d encounters=%d", a, routeName(path), wins, total, elapsed/float64(wins), evolved, deals)
		}
	}
}

// balanceTactic describes one deterministic Bot policy for balance regression.
type balanceTactic struct {
	name     string
	priority []upgradeKind
	useBurst bool
	useDash  bool
}

var defaultBalanceTactics = []balanceTactic{
	{"full", []upgradeKind{upHealth, upEdge, upUltDamage, upDash}, true, true},
	{"aggressive", []upgradeKind{upEdge, upUltDamage, upHealth, upDash}, true, true},
	{"noBurst", []upgradeKind{upHealth, upEdge, upDash, upSlow}, false, true},
}

// runBalanceTactic runs `seeds` deterministic games with assertions on state
// machine termination. stageFails is sized from len(stageDefs), not a literal 3.
func runBalanceTactic(t *testing.T, tactic balanceTactic, seeds uint64) (wins, total int, avgWin float64) {
	t.Helper()
	var sumTime float64
	stageFails := make([]int, len(stageDefs))
	for seed := uint64(1); seed <= seeds; seed++ {
		b := &fightBot{
			priority: tactic.priority, useBurst: tactic.useBurst, useDash: tactic.useDash,
			hero: heroXingli, weapon: weaponBlade,
		}
		r := runFightBot(seed, b)
		total++
		if !r.entered || (r.state != stateVictory && r.state != stateDefeat) {
			t.Fatalf("%s seed=%d did not reach a terminal battle outcome: %v", tactic.name, seed, r)
		}
		if r.won() {
			wins++
			sumTime += r.time
		} else if r.stage >= 0 && r.stage < len(stageFails) {
			stageFails[r.stage]++
		}
		t.Logf("%-10s seed=%2d %v", tactic.name, seed, r)
	}
	if wins > 0 {
		avgWin = sumTime / float64(wins)
	}
	t.Logf("BALANCE %-10s wins=%d/%d avgWin=%.1fs stageFails=%v", tactic.name, wins, total, avgWin, stageFails)
	return wins, total, avgWin
}

// TestFightBotBalance is fast (~0.3s of pure logic simulation, no rendering or
// audio synthesis), so it runs in BOTH -short and full suites and asserts real
// regression bounds instead of only printing logs.
func TestFightBotBalance(t *testing.T) {
	for _, tactic := range defaultBalanceTactics {
		wins, total, avgWin := runBalanceTactic(t, tactic, 12)
		// Baseline after P0 fixes is 12/12 wins on all three policies; a 2/3
		// floor catches broken builds without flaking on minor tuning tweaks.
		if wins < (total*2)/3 {
			t.Fatalf("balance regression for %s: won %d/%d, want at least %d", tactic.name, wins, total, (total*2)/3)
		}
		if avgWin < 15 || avgWin > swiftVictorySeconds {
			t.Fatalf("average clear time out of plausible band for %s: %.1fs", tactic.name, avgWin)
		}
	}
}

// TestFightBotAllWeaponsClear exercises all six weapons through the full run
// loop with class-appropriate kiting distance. Pure logic only (~1s).
func TestFightBotAllWeaponsClear(t *testing.T) {
	prio := []upgradeKind{upHealth, upEdge, upUltDamage, upDash}
	for wk := weaponKind(0); wk < weaponCount; wk++ {
		t.Run(weaponDefs[wk].name, func(t *testing.T) {
			wins := 0
			const games = 8
			for seed := uint64(1); seed <= games; seed++ {
				b := &fightBot{
					priority: prio, useBurst: true, useDash: true,
					hero: heroXingli, weapon: wk,
				}
				r := runFightBot(seed, b)
				if r.won() {
					wins++
				}
				t.Logf("%s seed=%d %v", weaponDefs[wk].name, seed, r)
			}
			t.Logf("WEAPON %-6s wins=%d/%d", weaponDefs[wk].name, wins, games)
			if wins < 1 {
				t.Fatalf("bot could not clear a single run with %s in %d games", weaponDefs[wk].name, games)
			}
		})
	}
}

// TestFightBotHeroWeaponSmoke covers every hero/weapon pair in the short
// suite. The longer route and evolution matrices already exercise multiple
// seeds and ascension levels, while this compact matrix catches a broken
// passive, weapon adapter or loadout-specific input path immediately.
func TestFightBotHeroWeaponSmoke(t *testing.T) {
	const seedsPerPair = 2
	heroWins := make([]int, heroCount)
	weaponWins := make([]int, weaponCount)
	total, wins := 0, 0
	for hero := range heroKind(heroCount) {
		for weapon := range weaponKind(weaponCount) {
			for trial := range seedsPerPair {
				seed := uint64(9101 + int(hero)*int(weaponCount)*seedsPerPair + int(weapon)*seedsPerPair + trial)
				b := &fightBot{
					hero: hero, weapon: weapon, useBurst: true, useDash: true,
					priority: []upgradeKind{upHealth, upEdge, upUltDamage, upDash},
				}
				r := runFightBot(seed, b)
				if !r.entered || (r.state != stateVictory && r.state != stateDefeat) || r.time <= 0 {
					t.Fatalf("hero=%s weapon=%s seed=%d did not reach a terminal outcome: %v",
						heroDefs[hero].name, weaponDefs[weapon].name, seed, r)
				}
				total++
				if r.won() {
					wins++
					heroWins[hero]++
					weaponWins[weapon]++
				}
				t.Logf("SMOKE %s %s seed=%d won=%t stage=%d time=%.1f hits=%d",
					heroDefs[hero].name, weaponDefs[weapon].name, seed, r.won(), r.stage, r.time, r.hits)
			}
		}
	}
	for hero, count := range heroWins {
		if count == 0 {
			t.Fatalf("hero %s had no wins across the six weapons", heroDefs[hero].name)
		}
	}
	for weapon, count := range weaponWins {
		if count == 0 {
			t.Fatalf("weapon %s had no wins across the four heroes", weaponDefs[weapon].name)
		}
	}
	t.Logf("HERO_WEAPON_SMOKE wins=%d/%d byHero=%v byWeapon=%v", wins, total, heroWins, weaponWins)
}
