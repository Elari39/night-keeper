package main

import "math"

type heroKind int

const (
	heroXingli heroKind = iota
	heroFeiyue
	heroBailu
	heroQingzhi
	heroCount
)

type heroDef struct {
	name, title, trait, desc string
	maxHPBonus               int
	energyMul                float64
	moveMul                  float64
	dashMul                  float64
	damageTakenMul           float64
	primaryDmgMul            float64
	primaryCadenceMul        float64
}

var heroDefs = [heroCount]heroDef{
	{
		name: "星璃", title: "蓝蝶提灯人", trait: "聚灯",
		desc:      "靛蓝短发，月冠提灯与星纹披风。\n被动：灯能获取 +10%。",
		energyMul: 1.10, moveMul: 1, dashMul: 1, damageTakenMul: 1, primaryDmgMul: 1, primaryCadenceMul: 1,
	},
	{
		name: "绯月", title: "赤羽夜行者", trait: "疾行",
		desc:      "黑发红瞳，赤围巾短刃与轻甲。\n被动：移速 +12%，闪步冷却 -15%。",
		energyMul: 1, moveMul: 1.12, dashMul: 0.85, damageTakenMul: 1, primaryDmgMul: 1, primaryCadenceMul: 1,
	},
	{
		name: "白露", title: "守月灯官", trait: "守月",
		desc:       "银发金冠，月白长衣与青灰斗篷。\n被动：生命 +20，承伤 -10%。",
		maxHPBonus: 20, energyMul: 1, moveMul: 1, dashMul: 1, damageTakenMul: 0.90, primaryDmgMul: 1, primaryCadenceMul: 1,
	},
	{
		name: "青栀", title: "青灯术士", trait: "锐意",
		desc:      "墨绿盘发，白花发饰与星仪法球。\n被动：主武伤害 +12%，出手间隔 -8%。",
		energyMul: 1, moveMul: 1, dashMul: 1, damageTakenMul: 1, primaryDmgMul: 1.12, primaryCadenceMul: 0.92,
	},
}

type weaponClass int

const (
	classSword weaponClass = iota
	classBow
	classCaster
)

func (c weaponClass) String() string {
	switch c {
	case classSword:
		return "剑士"
	case classBow:
		return "弓手"
	default:
		return "术士"
	}
}

type weaponKind int

const (
	weaponBlade weaponKind = iota
	weaponGreatsword
	weaponBow
	weaponCrossbow
	weaponStaff
	weaponChakram
	weaponCount
)

type weaponDef struct {
	name, tagline, primary, ultimate string
	class                            weaponClass
	interval                         float64 // ranged attack total period (seconds)
	windup                           float64 // ranged windup before firePrimary
	autoAim                          float64 // J-key auto-aim search radius (pixels)
	moveFactor                       float64 // movement speed multiplier while attackTimer > 0
	ultName                          string
}

var weaponDefs = [weaponCount]weaponDef{
	{
		name: "残月刀", class: classSword, tagline: "轻灵三连，弧光追月",
		primary:  "近身三段弧斩 12 / 12 / 20，末段击退并打断。",
		ultimate: "灯爆：身周范围爆发，击退、打断并清除范围内敌方弹幕。",
		interval: 0.30, windup: 0, autoAim: 190, moveFactor: 0.75, ultName: "灯爆",
	},
	{
		name: "镇岳大剑", class: classSword, tagline: "重锋压阵，一击定潮",
		primary:  "两段重斩 24 / 32，范围更大、击退更强，挥动时移速降低。",
		ultimate: "灯爆：更强的重击击退，粉碎包围。",
		interval: 0.30, windup: 0, autoAim: 190, moveFactor: 0.55, ultName: "灯爆",
	},
	{
		name: "风铃弓", class: classBow, tagline: "风过铃响，箭随灯至",
		primary:  "按住连射轻追踪箭矢，每箭 11 伤害，出手轻快。",
		ultimate: "贯日箭：穿透箭，沿途最多清 8 颗敌弹。",
		interval: 0.28, windup: 0.07, autoAim: 640, moveFactor: 1, ultName: "贯日箭",
	},
	{
		name: "逐星弩", class: classBow, tagline: "一矢贯星，重弩破阵",
		primary:  "重型弩矢 30 伤害，穿透两名敌人（共至多命中 3 名）并击退。",
		ultimate: "贯日箭：更宽贯穿箭，沿途最多清 8 颗敌弹。",
		interval: 0.75, windup: 0.12, autoAim: 640, moveFactor: 1, ultName: "贯日箭",
	},
	{
		name: "星火杖", class: classCaster, tagline: "星火寻敌，灯环照夜",
		primary:  "自动寻敌星火，命中后造成小范围溅射。",
		ultimate: "星环：向八方释放八枚星弹，覆盖整片战圈。",
		interval: 0.55, windup: 0.14, autoAim: 580, moveFactor: 1, ultName: "星环",
	},
	{
		name: "月轮", class: classCaster, tagline: "月轮回旋，去返皆刃",
		primary:  "抛出回旋月轮，去程与返程各命中一次，同屏最多两枚。",
		ultimate: "星环：八向星弹封住群魇的退路。",
		interval: 0.65, windup: 0.08, autoAim: 520, moveFactor: 1, ultName: "星环",
	},
}

func (k weaponKind) class() weaponClass {
	if k < 0 || k >= weaponCount {
		return classSword
	}
	return weaponDefs[k].class
}

type upgradeKind int

const (
	upEdge upgradeKind = iota
	upCadence
	upRange
	upCrit
	upEnergy
	upUltDamage
	upUltSize
	upHealth
	upArmor
	upDash
	upMove
	upSlow
	upQte
	upLeech
	upgradeCount
)

const (
	maxUpgradeLevel = 2
	baseMaxHP       = 100
	energyMax       = 100
)

type upgradeDef struct {
	name  string
	short string
	desc  string
}

// upgradeDefs is indexed by upgradeKind. Every rune works for all three
// weapon classes; combatStats() turns the levels into concrete numbers.
var upgradeDefs = [upgradeCount]upgradeDef{
	upEdge:      {name: "锋刃", short: "主武伤害 +25%", desc: "主武伤害 ×1.25 / 级\n每级乘算"},
	upCadence:   {name: "疾式", short: "主武出手间隔 -15%", desc: "主武出手/连射间隔 ×0.85 / 级"},
	upRange:     {name: "广域", short: "主武范围 +15%", desc: "主武范围 +15% / 级\n射程、弧长与弹体同步"},
	upCrit:      {name: "会心", short: "暴击率 +12%", desc: "暴击率 +12% / 级\n暴击伤害为 1.5 倍"},
	upEnergy:    {name: "聚灯", short: "灯能获取 +20%", desc: "灯能获取 +20% / 级\n命中、击杀均可充能"},
	upUltDamage: {name: "灯煌", short: "绝技伤害 +25%", desc: "当前职业绝技伤害 ×1.25 / 级"},
	upUltSize:   {name: "燎原", short: "绝技体积 +15%", desc: "绝技范围与弹体体积\n+15% / 级"},
	upHealth:    {name: "铁骨", short: "生命上限 +25", desc: "最大生命 +25 / 级\n并立刻回复 25 生命"},
	upArmor:     {name: "守夜", short: "承受伤害 -12%", desc: "受到伤害 ×0.88 / 级"},
	upDash:      {name: "轻羽", short: "闪步冷却 -18%", desc: "闪步冷却 ×0.82 / 级"},
	upMove:      {name: "踏影", short: "移动速度 +10%", desc: "移动速度 ×1.10 / 级"},
	upSlow:      {name: "凝时", short: "迟滞更强更久", desc: "迟滞时长 +1 秒 / 级\n减速幅度 +8 个百分点 / 级"},
	upQte:       {name: "灵犀", short: "完美闪避窗口 +0.03 秒", desc: "完美闪避窗口与闪步无敌\n各 +0.03 秒 / 级"},
	upLeech:     {name: "回春", short: "击杀回复生命", desc: "每次击杀回复 3 / 级生命"},
}

type loadout struct {
	hero   heroKind
	weapon weaponKind
	skills []upgradeKind
}

func defaultLoadout() loadout {
	return loadout{
		hero:   heroXingli,
		weapon: weaponBlade,
		skills: []upgradeKind{upEdge, upEnergy, upDash, upHealth},
	}
}

func (l loadout) valid() bool {
	if l.hero < 0 || l.hero >= heroCount || l.weapon < 0 || l.weapon >= weaponCount {
		return false
	}
	if len(l.skills) != 4 {
		return false
	}
	seen := [upgradeCount]bool{}
	for _, k := range l.skills {
		if k < 0 || k >= upgradeCount || seen[k] {
			return false
		}
		seen[k] = true
	}
	return true
}

func (l loadout) hasSkill(kind upgradeKind) bool {
	for _, k := range l.skills {
		if k == kind {
			return true
		}
	}
	return false
}

// combatStats is the single source of truth for the keeper's derived numbers.
// Hero passives and rune levels are combined here, never inside individual
// attacks, so previews and combat cannot drift apart.
type combatStats struct {
	maxHP             int
	primaryDamageMul  float64
	primaryCadenceMul float64
	primaryRangeMul   float64
	critChance        float64
	energyMul         float64
	ultDamageMul      float64
	ultSizeMul        float64
	damageTakenMul    float64
	dashCDMul         float64
	moveMul           float64
	qteWindow         float64
	slowDuration      float64
	slowStrength      float64
	bossSlowStrength  float64
	killHeal          int
}

// statsCacheKey captures every input combatStats depends on. Rune levels are a
// fixed-size value so comparing keys needs no allocation and stale entries can
// never be served after a test or gameplay code edits w.levels directly.
type statsCacheKey struct {
	levels [upgradeCount]int
	hero   heroKind
	weapon weaponKind
}

// stats returns the cached derived numbers, recomputing only when the hero,
// weapon or any rune level changed. It is called from every hit resolution and
// each simulation step, so avoiding the repeated math.Pow work matters.
func (w *world) stats() combatStats {
	key := statsCacheKey{levels: w.levels, hero: w.loadout.hero, weapon: w.loadout.weapon}
	if w.statsValid && w.statsKey == key {
		return w.statsValue
	}
	w.statsKey = key
	w.statsValue = w.computeStats()
	w.statsValid = true
	return w.statsValue
}

// computeStats is the uncached derivation behind stats().
func (w *world) computeStats() combatStats {
	return computeStatsFor(w.loadout.hero, w.levels)
}

// computeStatsFor derives combatStats purely from hero + rune levels so both
// live combat and before->after preview share the exact same formula.
func computeStatsFor(hero heroKind, lvls [upgradeCount]int) combatStats {
	h := heroDefs[hero]
	s := combatStats{
		maxHP:             baseMaxHP + h.maxHPBonus,
		primaryDamageMul:  h.primaryDmgMul,
		primaryCadenceMul: h.primaryCadenceMul,
		primaryRangeMul:   1,
		energyMul:         h.energyMul,
		ultDamageMul:      1,
		ultSizeMul:        1,
		damageTakenMul:    h.damageTakenMul,
		dashCDMul:         h.dashMul,
		moveMul:           h.moveMul,
		qteWindow:         dashDuration + dashTailInvuln,
		slowDuration:      baseSlowDuration,
		slowStrength:      baseSlowStrength,
		bossSlowStrength:  baseBossSlowStrength,
	}
	levels := func(k upgradeKind) float64 { return float64(lvls[k]) }
	s.maxHP += 25 * lvls[upHealth]
	s.primaryDamageMul *= math.Pow(1.25, levels(upEdge))
	s.primaryCadenceMul *= math.Pow(0.85, levels(upCadence))
	s.primaryRangeMul *= math.Pow(1.15, levels(upRange))
	s.critChance = math.Min(1, 0.12*levels(upCrit))
	s.energyMul *= math.Pow(1.20, levels(upEnergy))
	s.ultDamageMul *= math.Pow(1.25, levels(upUltDamage))
	s.ultSizeMul *= math.Pow(1.15, levels(upUltSize))
	s.damageTakenMul *= math.Pow(0.88, levels(upArmor))
	s.dashCDMul *= math.Pow(0.82, levels(upDash))
	s.moveMul *= math.Pow(1.10, levels(upMove))
	s.qteWindow += 0.03 * levels(upQte)
	s.slowDuration += 1.0 * levels(upSlow)
	s.slowStrength = math.Min(0.80, s.slowStrength+0.08*levels(upSlow))
	s.bossSlowStrength = math.Min(0.50, s.bossSlowStrength+0.045*levels(upSlow))
	s.killHeal = 3 * lvls[upLeech]
	return s
}

func (w *world) currentWeaponClass() weaponClass {
	return w.loadout.weapon.class()
}

const (
	qteRadius            = 340.0
	baseSlowDuration     = 4.0
	baseSlowStrength     = 0.45
	baseBossSlowStrength = 0.25
)
