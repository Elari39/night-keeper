package main

import (
	"fmt"
	"math"
)

// draftContext tells ChooseUpgrade how to return from stateUpgrade, so rune
// drafts are no longer hardwired to advance the stage.
type draftContext uint8

const (
	draftContextNone  draftContext = iota
	draftAdvanceStage              // standard post-stage draft -> advanceStage()
	draftResumeBattle              // mid-battle draft -> return to live stateBattle on same wave
)

// upgradePreview computes before -> after copy directly from deriveCombatStats
// so hero passives, caps (slow strength caps, crit cap) and exact multipliers
// never drift from real combat math (replaces hand-written Pow in render.go).
func (w *world) upgradePreview(kind upgradeKind) string {
	if kind < 0 || kind >= upgradeCount {
		return ""
	}
	cur := computeStatsWithMeta(w.loadout.hero, w.levels, w.metaBonuses)
	nextLevels := w.levels
	nextLevels[kind] = min(maxUpgradeLevel, nextLevels[kind]+1)
	nxt := computeStatsWithMeta(w.loadout.hero, nextLevels, w.metaBonuses)
	switch kind {
	case upHealth:
		return fmt.Sprintf("生命上限 %d → %d", cur.maxHP, nxt.maxHP)
	case upEdge:
		return fmt.Sprintf("主武伤害 ×%.2f → ×%.2f", cur.primaryDamageMul, nxt.primaryDamageMul)
	case upCadence:
		return fmt.Sprintf("出手间隔 ×%.2f → ×%.2f", cur.primaryCadenceMul, nxt.primaryCadenceMul)
	case upRange:
		return fmt.Sprintf("主武范围 ×%.2f → ×%.2f", cur.primaryRangeMul, nxt.primaryRangeMul)
	case upCrit:
		return fmt.Sprintf("暴击率 %d%% → %d%%", int(math.Round(cur.critChance*100)), int(math.Round(nxt.critChance*100)))
	case upEnergy:
		return fmt.Sprintf("灯能获取 ×%.2f → ×%.2f", cur.energyMul, nxt.energyMul)
	case upUltDamage:
		return fmt.Sprintf("绝技伤害 ×%.2f → ×%.2f", cur.ultDamageMul, nxt.ultDamageMul)
	case upUltSize:
		return fmt.Sprintf("绝技体积 ×%.2f → ×%.2f", cur.ultSizeMul, nxt.ultSizeMul)
	case upArmor:
		return fmt.Sprintf("承受伤害 ×%.2f → ×%.2f", cur.damageTakenMul, nxt.damageTakenMul)
	case upDash:
		return fmt.Sprintf("闪步冷却 ×%.2f → ×%.2f", cur.dashCDMul, nxt.dashCDMul)
	case upMove:
		return fmt.Sprintf("移动速度 ×%.2f → ×%.2f", cur.moveMul, nxt.moveMul)
	case upSlow:
		// Show real (possibly capped) slow strength and duration instead of
		// unreachable hand-typed 45+8*lv numbers.
		return fmt.Sprintf("迟滞 %ds/%d%% → %ds/%d%%",
			int(math.Round(cur.slowDuration)), int(math.Round(cur.slowStrength*100)),
			int(math.Round(nxt.slowDuration)), int(math.Round(nxt.slowStrength*100)))
	case upQte:
		return fmt.Sprintf("完美闪避 %.2f→%.2f秒", cur.qteWindow, nxt.qteWindow)
	case upLeech:
		return fmt.Sprintf("击杀回复 %d → %d", cur.killHeal, nxt.killHeal)
	}

	// Mechanic runes do not change combatStats; preview their per-level tables.
	// For an unowned rune (lv == 0) show the concrete Lv.1 values it grants rather
	// than a meaningless "0 → X" damage/DoT delta.
	lv := levelIndex4(w.levels[kind])
	nl := min(maxUpgradeLevel, lv+1)
	if lv == 0 {
		switch kind {
		case upAfterimage:
			return fmt.Sprintf("爆破伤害 %d · 范围130", afterimageBaseDamage[1])
		case upTimeEcho:
			return fmt.Sprintf("扩散半径 %d · 迟滞60%%", int(timeEchoRadiusTable[1]))
		case upReverseQi:
			return fmt.Sprintf("闪步CD -%.1fs\n回灯能 %d", reverseQiDashRefund[1], reverseQiEnergy[1])
		case upCutWave:
			return fmt.Sprintf("剑气伤害 %d · 穿透", cutWaveBaseDamage[1])
		case upBladeQuake:
			return fmt.Sprintf("%d颗斩弹触发震波\n震波伤害 %d", quakeCutThreshold[1], quakeBaseDamage[1])
		case upUltSpark:
			return fmt.Sprintf("每次绝技回能上限 %d", ultRefundBudgetTable[1])
		case upEmberField:
			return fmt.Sprintf("每秒灼烧 %d · 持续4s", emberTickBaseDamage[1]*2)
		case upPierceCrit:
			return fmt.Sprintf("高血增伤 %d%% · 暴击破盾", 15)
		case upStarSplash:
			return fmt.Sprintf("主武暴击散射 %d 枚星火", starSplashCountTable[1])
		case upThunderCharge:
			return fmt.Sprintf("蓄锐上限 %d 层 · 消耗必暴", 1)
		}
	}
	switch kind {
	case upAfterimage:
		return fmt.Sprintf("爆破伤害 %d → %d", afterimageBaseDamage[lv], afterimageBaseDamage[nl])
	case upTimeEcho:
		return fmt.Sprintf("扩散半径 %d → %d", int(timeEchoRadiusTable[lv]), int(timeEchoRadiusTable[nl]))
	case upReverseQi:
		return fmt.Sprintf("闪步CD -%.1f→%.1fs\n回灯能 %d→%d", reverseQiDashRefund[lv], reverseQiDashRefund[nl], reverseQiEnergy[lv], reverseQiEnergy[nl])
	case upCutWave:
		return fmt.Sprintf("剑气伤害 %d → %d", cutWaveBaseDamage[lv], cutWaveBaseDamage[nl])
	case upBladeQuake:
		return fmt.Sprintf("%d→%d颗斩弹触发\n震波伤害 %d→%d", quakeCutThreshold[lv], quakeCutThreshold[nl], quakeBaseDamage[lv], quakeBaseDamage[nl])
	case upUltSpark:
		return fmt.Sprintf("单次回能上限 %d → %d", ultRefundBudgetTable[lv], ultRefundBudgetTable[nl])
	case upEmberField:
		return fmt.Sprintf("每秒灼烧 %d → %d", emberTickBaseDamage[lv]*2, emberTickBaseDamage[nl]*2)
	case upPierceCrit:
		return fmt.Sprintf("高血增伤 %d%% → %d%%", lv*15, nl*15)
	case upStarSplash:
		return fmt.Sprintf("散射星火 %d → %d 枚", starSplashCountTable[lv], starSplashCountTable[nl])
	case upThunderCharge:
		return fmt.Sprintf("蓄锐层数上限 %d → %d", lv, nl)
	default:
		return ""
	}
}
