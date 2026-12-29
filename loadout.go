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
		desc:      "外观：月冠提灯与星纹披风。\n被动：灯能+10%；净获40灯能发射星芒。",
		energyMul: 1.10, moveMul: 1, dashMul: 1, damageTakenMul: 1, primaryDmgMul: 1, primaryCadenceMul: 1,
	},
	{
		name: "绯月", title: "赤羽夜行者", trait: "疾行",
		desc:      "被动：移速+12%、闪步冷却-15%；\n闪步后2.2秒内下次主武强化必暴。",
		energyMul: 1, moveMul: 1.12, dashMul: 0.85, damageTakenMul: 1, primaryDmgMul: 1, primaryCadenceMul: 1,
	},
	{
		name: "白露", title: "守月灯官", trait: "守月",
		desc:       "被动：生命+20、承伤-10%；\n每关一次月护：致命伤留1血并清弹。",
		maxHPBonus: 20, energyMul: 1, moveMul: 1, dashMul: 1, damageTakenMul: 0.90, primaryDmgMul: 1, primaryCadenceMul: 1,
	},
	{
		name: "青栀", title: "青灯术士", trait: "锐意",
		desc:      "被动：主武+12%、间隔-8%；\n主武暴击叠锐意增伤（至多3层）。",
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
	// Batch 3A mechanic runes appended after upLeech so saved rune IDs 0..13
	// never shift. Always insert new runes above upgradeCount.
	upAfterimage
	upTimeEcho
	upReverseQi
	upCutWave
	upBladeQuake
	upUltSpark
	upEmberField
	upPierceCrit
	upStarSplash
	upThunderCharge
	upgradeCount
)

const (
	maxUpgradeLevel = 3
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
// short strings are budget-checked at 14px in 144px (setup slot) and at 18px
// in 296px (upgrade card), and wrap to at most 2 lines in the 5x3 rune grid.
var upgradeDefs = [upgradeCount]upgradeDef{
	upEdge:      {name: "锋刃", short: "主武伤害 +25%~62%", desc: "Lv.1~3：×1.25 / ×1.45 / ×1.62\n逐级提升主武伤害"},
	upCadence:   {name: "疾式", short: "主武出手间隔 -15%~35%", desc: "主武出手/连射间隔 Lv.1~3\n分别为 ×0.85 / ×0.74 / ×0.65"},
	upRange:     {name: "广域", short: "主武范围 +15%~45%", desc: "Lv.1~3 范围：+15% / +30% / +45%\n射程、弧长与弹体同步"},
	upCrit:      {name: "会心", short: "暴击率 +12%", desc: "暴击率 +12% / 级\n暴击伤害为 1.5 倍"},
	upEnergy:    {name: "聚灯", short: "灯能获取 +20%~50%", desc: "Lv.1~3 回能：+20% / +36% / +50%\n命中、击杀均可充能"},
	upUltDamage: {name: "灯煌", short: "绝技伤害 +25%~62%", desc: "当前职业绝技伤害 Lv.1~3\n分别为 ×1.25 / ×1.45 / ×1.62"},
	upUltSize:   {name: "燎原", short: "绝技体积 +15%~45%", desc: "绝技范围与弹体体积 Lv.1~3\n分别为 +15% / +30% / +45%"},
	upHealth:    {name: "铁骨", short: "生命上限 +25", desc: "最大生命 +25 / 级\n并立刻回复 25 生命"},
	upArmor:     {name: "守夜", short: "承受伤害 -12%~30%", desc: "受到伤害 Lv.1~3\n分别为 ×0.88 / ×0.78 / ×0.70"},
	upDash:      {name: "轻羽", short: "闪步冷却 -18%~41%", desc: "闪步冷却 Lv.1~3\n分别为 ×0.82 / ×0.69 / ×0.59"},
	upMove:      {name: "踏影", short: "移动速度 +10%~25%", desc: "移动速度 Lv.1~3\n分别为 ×1.10 / ×1.18 / ×1.25"},
	upSlow:      {name: "凝时", short: "迟滞更强更久", desc: "迟滞时长 +1 秒 / 级\n减速幅度 +8 个百分点 / 级"},
	upQte:       {name: "灵犀", short: "完美闪避窗口 +0.03 秒", desc: "完美闪避窗口与闪步无敌\n各 +0.03 秒 / 级"},
	upLeech:     {name: "回春", short: "击杀回复生命", desc: "每次击杀回复 3 / 级生命"},

	upAfterimage:    {name: "残灯", short: "QTE残影延时爆破", desc: "完美闪避原地留下残灯，1.2 秒后爆破\n造成范围伤害（不返能、不连锁触发）"},
	upTimeEcho:      {name: "余凝", short: "迟滞敌死亡扩散减速", desc: "处于迟滞的敌人死亡时扩散迟滞\n给予周围敌人部分持续时间的减速"},
	upReverseQi:     {name: "回汐", short: "QTE减闪步CD回能", desc: "完美闪避减少闪步剩余冷却并回复灯能\n冷却最低减至 0，灯能受上限约束"},
	upCutWave:       {name: "剑澜", short: "斩弹发出剑气", desc: "近战挥斩每斩到敌弹，额外发出一道剑气\n每次挥斩最多一道，剑气清弹不返能"},
	upBladeQuake:    {name: "震锋", short: "累计斩弹触发震波", desc: "近战累计斩弹达到次数后触发震波\n对周围敌人造成伤害（不返能）"},
	upUltSpark:      {name: "续焰", short: "绝技命中回能", desc: "每次绝技命中不同敌人回复少量灯能\n同一敌人每次施放仅回一次，总量有上限"},
	upEmberField:    {name: "温灯", short: "绝技留下灼灯领域", desc: "释放绝技留下持续 4 秒的灼灯领域\n每 0.5 秒灼烧范围内敌人，最多同存 3 个"},
	upPierceCrit:    {name: "破影", short: "高血增伤·暴击破盾", desc: "主武对生命高于一半的敌人增伤\n主武暴击无视正面格挡（护灯免伤仍生效）"},
	upStarSplash:    {name: "溅星", short: "主武暴击散星火", desc: "主武暴击时向四周散射微星火\n微星火不返能，也不会再次触发溅星"},
	upThunderCharge: {name: "惊霆", short: "QTE蓄锐下次必暴", desc: "完美闪避叠加蓄锐（层数上限随等级提升）\n下次主武消耗全部蓄锐：必暴且每层增伤"},
}

// runeCurveValue returns the explicit level 0..maxUpgradeLevel multiplier for
// multiplicative runes (Lv.3 values are tuned rather than compounding forever).
func runeCurveValue(kind upgradeKind, lv int) float64 {
	if lv < 0 {
		lv = 0
	}
	if lv > maxUpgradeLevel {
		lv = maxUpgradeLevel
	}
	switch kind {
	case upEdge:
		return [4]float64{1.00, 1.25, 1.45, 1.62}[lv]
	case upCadence:
		return [4]float64{1.00, 0.85, 0.74, 0.65}[lv]
	case upRange:
		return [4]float64{1.00, 1.15, 1.30, 1.45}[lv]
	case upEnergy:
		return [4]float64{1.00, 1.20, 1.36, 1.50}[lv]
	case upUltDamage:
		return [4]float64{1.00, 1.25, 1.45, 1.62}[lv]
	case upUltSize:
		return [4]float64{1.00, 1.15, 1.30, 1.45}[lv]
	case upArmor:
		return [4]float64{1.00, 0.88, 0.78, 0.70}[lv]
	case upDash:
		return [4]float64{1.00, 0.82, 0.69, 0.59}[lv]
	case upMove:
		return [4]float64{1.00, 1.10, 1.18, 1.25}[lv]
	default:
		return 1
	}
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
	resonances        runeTag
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
	levels    [upgradeCount]int
	hero      heroKind
	weapon    weaponKind
	meta      metaBonuses // run-start meta snapshot (value-comparable)
	encounter encounterKind
}

// stats returns the cached derived numbers, recomputing only when the hero,
// weapon or any rune level changed. It is called from every hit resolution and
// each simulation step, so avoiding the repeated math.Pow work matters.
func (w *world) stats() combatStats {
	key := statsCacheKey{levels: w.levels, hero: w.loadout.hero, weapon: w.loadout.weapon, meta: w.metaBonuses, encounter: w.encounter}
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
	s := computeStatsWithMeta(w.loadout.hero, w.levels, w.metaBonuses)
	w.encounter.applyToStats(&s)
	return s
}

// computeStatsFor derives combatStats purely from hero + rune levels so both
// live combat and before->after preview share the exact same formula.
func computeStatsFor(hero heroKind, lvls [upgradeCount]int) combatStats {
	h := heroDefs[hero]
	s := combatStats{
		resonances:        resonancesFor(lvls),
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
	s.primaryDamageMul *= runeCurveValue(upEdge, lvls[upEdge])
	s.primaryCadenceMul *= runeCurveValue(upCadence, lvls[upCadence])
	s.primaryRangeMul *= runeCurveValue(upRange, lvls[upRange])
	s.critChance = math.Min(1, 0.12*levels(upCrit))
	s.energyMul *= runeCurveValue(upEnergy, lvls[upEnergy])
	s.ultDamageMul *= runeCurveValue(upUltDamage, lvls[upUltDamage])
	s.ultSizeMul *= runeCurveValue(upUltSize, lvls[upUltSize])
	s.damageTakenMul *= runeCurveValue(upArmor, lvls[upArmor])
	s.dashCDMul *= runeCurveValue(upDash, lvls[upDash])
	s.moveMul *= runeCurveValue(upMove, lvls[upMove])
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
