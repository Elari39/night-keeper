package main

// A projectile or ground mark can outlive its caster. Snapshot the three
// identifiers when it is spawned, independently of hazard cancellation IDs.
type attackKind uint8

const (
	attackUnknown attackKind = iota
	attackTouch
	attackCharge
	attackBash
	attackMothShot
	attackBellFan
	attackBossFan
	attackRing
	attackSpiral
	attackLightning
	attackIgnition
	attackMartyr
	attackEmbers
	attackKindCount
)

type damageSource struct {
	enemy  uint8
	elite  uint8
	attack attackKind
}

func (e *enemy) source(attack attackKind) damageSource {
	return damageSource{enemy: uint8(e.kind), elite: e.elite, attack: attack}
}

type fatalHit struct {
	source   damageSource
	damage   int // after mitigation, including overkill, same as the damage popup
	hpBefore int
	wave     int
}
