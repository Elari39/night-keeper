package main

// specs.go is the single data registry for enemy kinds and behaviour class
// markers that used to be duplicated across addEnemy, killEnemy, interrupt
// tables, QTE lists, HUD filters and sprite sizing. Pure logic only (no Mygo
// imports). Gameplay AI state machines remain readable functions; config holds
// their parameters and classification flags so adding an enemy starts from one
// table entry plus its AI/draw hooks instead of hunting 10 switches.

type hpBarTone uint8

const (
	hpBarRose hpBarTone = iota
	hpBarSpirit
	hpBarAmber
)

type interruptMode uint8

const (
	intNone       interruptMode = iota
	intWindup                   // moth / imp: actWindup -> chase with short cooldown
	intChargeLane               // stone / crow: telegraph or charge -> rest (spec.interruptRest)
	intBash                     // warden: telegraph or bash -> rest + guardBreak
)

const bossVariantGloommaw = 0

type enemySpec struct {
	name        string
	hp          int
	radius      float64
	speed       float64
	chargeSpeed float64
	chargeTime  float64
	damage      int
	shotDamage  int
	// chargeDamage sets a boss's absolute charge damage; regular chargers
	// use useDamageAsCharge (scaled damage) or explicit chargeDamage below.
	chargeDamage      int
	useDamageAsCharge bool
	baseCooldown      float64
	spawnInset        float64

	spriteSize    float64
	killFX        fxColor
	barTone       hpBarTone
	pendingRadius float64

	isBoss      bool
	bossVariant int

	chargeThreat   bool // telegraph/charge segment used in QTE & lane preview (stone, crow, boss)
	holdGround     bool // holds ground during telegraph/charge
	holdGroundBash bool // holds ground during telegraph/bash (warden)
	lightKnock     bool // normal knockback works without interrupt
	hasGuard       bool // warden-style frontal guard
	interruptMode  interruptMode
	interruptRest  float64

	splits    bool
	splitKind enemyKind
	splitMax  int
}

// enemySpecs is read-only after package init; lookups return pointers into
// this static table (zero heap copy per call). Keyed by constant so future
// insertions never misalign rows.
var enemySpecs = [enemyKindCount]enemySpec{
	kindMist: {
		name: "雾团", hp: 30, radius: 20, speed: 105, damage: 10,
		spriteSize: 96, killFX: fxMist, barTone: hpBarRose, pendingRadius: 34,
	},
	kindMoth: {
		name: "刺蛾", hp: 24, radius: 22, speed: 90, shotDamage: 12, baseCooldown: 1.2,
		spriteSize: 102, killFX: fxViolet, barTone: hpBarRose, pendingRadius: 34,
		lightKnock: true, interruptMode: intWindup,
	},
	kindStone: {
		name: "石甲兽", hp: 110, radius: 30, speed: 60, chargeSpeed: 360, chargeTime: 0.6,
		damage: 22, useDamageAsCharge: true,
		spriteSize: 124, killFX: fxGold, barTone: hpBarRose, pendingRadius: 34,
		chargeThreat: true, holdGround: true, interruptMode: intChargeLane, interruptRest: 0.8,
	},
	kindBoss: {
		name: "吞光魇", hp: bossMaxHP, radius: 46, speed: 70, chargeSpeed: 360, chargeTime: 0.6,
		damage: bossBodyDPS, shotDamage: 12, chargeDamage: bossChargeDmg,
		spriteSize: 212, killFX: fxGold, barTone: hpBarRose, pendingRadius: 72,
		isBoss: true, bossVariant: bossVariantGloommaw,
		chargeThreat: true, holdGround: true, spawnInset: 36,
	},
	kindCrow: {
		name: "夜枭", hp: 24, radius: 21, speed: 150, chargeSpeed: 520, chargeTime: 0.45,
		damage: 14, baseCooldown: 0.9,
		spriteSize: 104, killFX: fxMist, barTone: hpBarRose, pendingRadius: 32,
		chargeThreat: true, holdGround: true, lightKnock: true,
		interruptMode: intChargeLane, interruptRest: 0.65,
	},
	kindImp: {
		name: "灯魇", hp: 36, radius: 22, speed: 95, damage: 8, shotDamage: 18, baseCooldown: 1.4,
		spriteSize: 96, killFX: fxViolet, barTone: hpBarAmber, pendingRadius: 34,
		lightKnock: true, interruptMode: intWindup,
	},
	kindWarden: {
		name: "盾卫", hp: 140, radius: 31, speed: 52, damage: 18, baseCooldown: 0.8,
		spriteSize: 126, killFX: fxGold, barTone: hpBarSpirit, pendingRadius: 42,
		holdGroundBash: true, hasGuard: true, interruptMode: intBash, interruptRest: 0.75,
	},
	kindPaper: {
		name: "纸傀", hp: 26, radius: 19, speed: 145, damage: 9, baseCooldown: 0.6,
		spriteSize: 98, killFX: fxGold, barTone: hpBarRose, pendingRadius: 34,
		lightKnock: true, splits: true, splitKind: kindPaperlet, splitMax: 2,
	},
	kindPaperlet: {
		name: "纸片妖", hp: 10, radius: 12, speed: 160, damage: 6, baseCooldown: 0.6,
		spriteSize: 58, killFX: fxGold, barTone: hpBarRose, pendingRadius: 34,
		lightKnock: true,
	},
}

func validEnemyKind(kind enemyKind) bool {
	return kind >= 0 && kind < enemyKindCount
}

func enemySpecFor(kind enemyKind) *enemySpec {
	if !validEnemyKind(kind) {
		return &enemySpecs[kindMist]
	}
	return &enemySpecs[kind]
}

// isBossKind reports boss-family membership without touching instance state.
func isBossKind(kind enemyKind) bool { return enemySpecFor(kind).isBoss }

// applyEnemyInterrupt resolves spec-driven interrupt rules (moved out of
// hitEnemyWithFeedback's inline switch). Returns true if an action was broken.
func (w *world) applyEnemyInterrupt(e *enemy) bool {
	spec := enemySpecFor(e.kind)
	switch spec.interruptMode {
	case intWindup:
		if e.action == actWindup {
			e.action = actChase
			e.actionTimer = 0
			e.cooldown = max(e.cooldown, 0.8)
			return true
		}
	case intChargeLane:
		if e.action == actTelegraph || e.action == actCharge {
			e.cancelAttack()
			e.action = actRest
			e.actionTimer = spec.interruptRest
			return true
		}
	case intBash:
		if e.action == actTelegraph || e.action == actBash {
			e.cancelAttack()
			e.action = actRest
			e.actionTimer = spec.interruptRest
			e.dir = vec{}
			e.guardBreak = max(e.guardBreak, 1.2+e.stun)
			return true
		}
	}
	return false
}

// weaponDef helpers in loadout.go share one lookup helper as well.
func weaponDefFor(kind weaponKind) *weaponDef {
	if kind < 0 || kind >= weaponCount {
		return &weaponDefs[weaponBlade]
	}
	return &weaponDefs[kind]
}
