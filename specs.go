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

const (
	bossVariantGloommaw   = 0
	bossVariantXuanming   = 1
	bossVariantTideWarden = 2
)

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
	eliteEligible  bool // can carry vector elite modifiers (迅捷/巨力/辉灯)
	interruptMode  interruptMode
	interruptRest  float64

	splits    bool
	splitKind enemyKind
	splitMax  int
	desc      string // codex / bestiary mechanic summary (pure text)
}

// enemySpecs is read-only after package init; lookups return pointers into
// this static table (zero heap copy per call). Keyed by constant so future
// insertions never misalign rows.
var enemySpecs = [enemyKindCount]enemySpec{
	kindMist: {
		name: "雾团", hp: 30, radius: 20, speed: 105, damage: 10,
		spriteSize: 96, killFX: fxMist, barTone: hpBarRose, pendingRadius: 34,
		eliteEligible: true, desc: "贴身追击，接触造成伤害后停顿并弹开。",
	},
	kindMoth: {
		name: "刺蛾", hp: 24, radius: 22, speed: 90, shotDamage: 12, baseCooldown: 1.2,
		spriteSize: 102, killFX: fxViolet, barTone: hpBarRose, pendingRadius: 34,
		lightKnock: true, interruptMode: intWindup, eliteEligible: true,
		desc: "保持距离环绕，蓄力后发射慢速蚀光弹；弹体可用主武斩掉。",
	},
	kindStone: {
		name: "石甲兽", hp: 110, radius: 30, speed: 60, chargeSpeed: 360, chargeTime: 0.6,
		damage: 22, useDamageAsCharge: true,
		spriteSize: 124, killFX: fxGold, barTone: hpBarRose, pendingRadius: 34,
		chargeThreat: true, holdGround: true, interruptMode: intChargeLane, interruptRest: 0.8, eliteEligible: true,
		desc: "预警锁定跑道后直线冲锋，方向不追踪；重击可打断冲锋，休整时可安全输出。",
	},
	kindBoss: {
		name: "吞光魇", hp: bossMaxHP, radius: 46, speed: 70, chargeSpeed: 360, chargeTime: 0.6,
		damage: bossBodyDPS, shotDamage: 12, chargeDamage: bossChargeDmg,
		spriteSize: 212, killFX: fxGold, barTone: hpBarRose, pendingRadius: 72,
		isBoss: true, bossVariant: bossVariantGloommaw,
		chargeThreat: true, holdGround: true, spawnInset: 36,
		desc: "第三关首领。锁定冲锋、扇形弹幕与召唤妖物；半血进入护灯转阶段免伤并开启错角环弹。",
	},
	kindCrow: {
		name: "夜枭", hp: 24, radius: 21, speed: 150, chargeSpeed: 520, chargeTime: 0.45,
		damage: 14, baseCooldown: 0.9,
		spriteSize: 104, killFX: fxMist, barTone: hpBarRose, pendingRadius: 32,
		chargeThreat: true, holdGround: true, lightKnock: true, eliteEligible: true,
		interruptMode: intChargeLane, interruptRest: 0.65,
		desc: "高速环绕并亮线俯冲，冲锋后短暂休整；可抓预警时机触发完美闪避。",
	},
	kindImp: {
		name: "灯魇", hp: 36, radius: 22, speed: 95, damage: 8, shotDamage: 18, baseCooldown: 1.4,
		spriteSize: 96, killFX: fxViolet, barTone: hpBarAmber, pendingRadius: 34,
		lightKnock: true, interruptMode: intWindup, eliteEligible: true,
		desc: "在锁定落点放下延时落雷符文；蓄力可被重击打断，符文爆炸触发完美闪避。",
	},
	kindWarden: {
		name: "盾卫", hp: 140, radius: 31, speed: 52, damage: 18, baseCooldown: 0.8,
		spriteSize: 126, killFX: fxGold, barTone: hpBarAmber, pendingRadius: 42,
		holdGroundBash: true, hasGuard: true, interruptMode: intBash, interruptRest: 0.75, eliteEligible: true,
		desc: "正面盾牌格挡削减伤害至 35%；重击、眩晕或破影暴击可破盾，随后绕背输出。",
	},
	kindPaper: {
		name: "纸傀", hp: 26, radius: 19, speed: 145, damage: 9, baseCooldown: 0.6,
		spriteSize: 98, killFX: fxGold, barTone: hpBarRose, pendingRadius: 34,
		lightKnock: true, splits: true, splitKind: kindPaperlet, splitMax: 2, eliteEligible: true,
		desc: "快速近身缠斗，死亡时分裂成纸屑小妖。",
	},
	kindPaperlet: {
		name: "纸片妖", hp: 10, radius: 12, speed: 160, damage: 6, baseCooldown: 0.6,
		spriteSize: 58, killFX: fxGold, barTone: hpBarRose, pendingRadius: 34,
		lightKnock: true, desc: "纸傀死亡后散出的小型纸屑，数量多但脆弱。",
	},
	kindBellPriest: {
		name: "鸣铃祭司", hp: 64, radius: 23, speed: 68, shotDamage: 10, damage: 10, baseCooldown: 3.4,
		spriteSize: 112, killFX: fxGold, barTone: hpBarAmber, pendingRadius: 38,
		lightKnock: true, interruptMode: intWindup, eliteEligible: true,
		desc: "保持距离游走，蓄力摇铃 0.95 秒为周围队友套上减伤 25% 的铃膜并发慢弹。连线提示受益目标，重击打断咏唱可阻止上膜。",
	},
	kindCandlePuppet: {
		name: "阴烛傀", hp: 48, radius: 21, speed: 126, damage: 12, shotDamage: 18, baseCooldown: 2.2,
		spriteSize: 104, killFX: fxRed, barTone: hpBarAmber, pendingRadius: 36,
		lightKnock: true, interruptMode: intWindup, eliteEligible: true,
		desc: "近身后站定引燃 0.85 秒并在原地引爆火圈；引燃时不再碰撞伤人，重击可打断，引燃中被杀会立即进入短引信殉爆。",
	},
	kindXuanming: {
		name: "玄冥灯主", hp: 820, radius: 48, speed: 76, chargeSpeed: 420, chargeTime: 0.62,
		damage: 16, shotDamage: 14, chargeDamage: 30,
		spriteSize: 236, killFX: fxGold, barTone: hpBarRose, pendingRadius: 80,
		isBoss: true, bossVariant: bossVariantXuanming,
		chargeThreat: true, holdGround: true, spawnInset: 42,
		desc: "第四关首领。锁定冲杀并留下落点余烬、扇形弹幕与援军召唤；半血进入玄冥怒潮，释放错开 18° 的双波螺旋环弹（第二波预警线先亮 0.45s 再发射）。",
	},
	kindTideWarden: {
		name: "潮门遗将", hp: 1080, radius: 50, speed: 82, chargeSpeed: 450, chargeTime: 0.66,
		damage: 18, shotDamage: 16, chargeDamage: 34,
		spriteSize: 248, killFX: fxGold, barTone: hpBarRose, pendingRadius: 82,
		isBoss: true, bossVariant: bossVariantTideWarden,
		chargeThreat: true, holdGround: true, spawnInset: 44,
		desc: "第五关首领。锁定潮汐冲杀与扇形弹幕；半血进入裂潮阶段，连续锁定三处潮汐爆裂圈并在爆裂后释放环形弹。",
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

// applyEnemyInterrupt resolves spec-driven interrupt rules. Returns true if
// an action was broken. Interrupting 阴烛傀 ignite also removes its pending
// linked hazard so a broken telegraph never explodes later.
func (w *world) applyEnemyInterrupt(e *enemy) bool {
	spec := enemySpecFor(e.kind)
	switch spec.interruptMode {
	case intWindup:
		switch e.action {
		case actWindup:
			e.action = actChase
			e.actionTimer = 0
			e.cooldown = max(e.cooldown, 0.8)
			return true
		case actBellChant:
			e.action = actChase
			e.actionTimer = 0
			e.cooldown = max(e.cooldown, 1.6)
			return true
		case actIgnite:
			w.cancelHazardsFromEnemy(e.id)
			e.cancelAttack()
			e.action = actChase
			e.actionTimer = 0
			e.cooldown = max(e.cooldown, 2.0)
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
