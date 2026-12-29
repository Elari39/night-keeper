package main

// Recipes only depend on ownership. Rank and which rune was acquired first
// never matter, and no upgrade is consumed when the weapon evolves.
type evolutionRecipe struct {
	name          string
	first, second upgradeKind
}

var evolutionRecipes = [weaponCount]evolutionRecipe{
	weaponBlade:      {"满月", upEdge, upRange},
	weaponGreatsword: {"崩山", upArmor, upEdge},
	weaponBow:        {"穿云", upCadence, upCrit},
	weaponCrossbow:   {"破阵", upRange, upPierceCrit},
	weaponStaff:      {"燎天", upEnergy, upUltSize},
	weaponChakram:    {"回澜", upDash, upMove},
}

const (
	mountainReach      = 60
	cloudPierce        = 1
	boltCutBudget      = 3
	boltRadiusBonus    = 0.50
	infernoRadiusBonus = 0.80
	infernoSplash      = 0.80
	returnBonus        = 0.50
)

func (r evolutionRecipe) ready(levels *[upgradeCount]int) bool {
	return levels[r.first] > 0 && levels[r.second] > 0
}

func (w *world) evolved() bool {
	return w.stage > 0 && evolutionRecipes[w.loadout.weapon].ready(&w.levels)
}

// Snapshot the evolution at launch. Changing a loadout or gaining a rune
// cannot modify a projectile already in flight. No extra crit rolls or procs.
func (w *world) addPrimaryShot(p projectile) {
	p.evolved = w.evolved()
	if p.evolved {
		switch p.shape {
		case projArrow:
			p.pierce = cloudPierce
		case projBolt:
			p.cutBudget = boltCutBudget
			p.radius *= 1 + boltRadiusBonus
		case projOrb:
			p.splashRadius *= 1 + infernoRadiusBonus
			p.splashFrac = infernoSplash
		}
	}
	w.addFriendlyProjectile(p)
}
