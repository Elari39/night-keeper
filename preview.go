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
	draftEndlessWave               // endless checkpoint draft -> start the next wave
)

// upgradePreview computes before -> after copy directly from computeStatsWithMeta
// so hero passives, meta snapshot, caps and exact multipliers never drift from
// real combat math.
func (w *world) upgradePreview(kind upgradeKind) string {
	if kind < 0 || kind >= upgradeCount {
		return ""
	}
	lv := levelIndex4(w.levels[kind])
	nl := min(maxUpgradeLevel, lv+1)
	return formatUpgradeDelta(w.loadout.hero, w.levels, w.metaBonuses, w.encounter, kind, lv, nl, lv == 0)
}

// formatUpgradeDelta is the shared delta formatter used by both live draft
// cards (w.upgradePreview) and the codex rune detail panel. For numeric runes it
// explicitly derives stats at lv and nl from levels so callers can query any
// level pair without relying on w.levels[kind].
func formatUpgradeDelta(hero heroKind, levels [upgradeCount]int, meta metaBonuses, encounter encounterKind, kind upgradeKind, lv, nl int, newGrant bool) string {
	if kind < 0 || kind >= upgradeCount {
		return ""
	}
	if kind < upAfterimage {
		baseLvls := levels
		baseLvls[kind] = lv
		nextLvls := levels
		nextLvls[kind] = nl
		cur := computeStatsWithMeta(hero, baseLvls, meta)
		nxt := computeStatsWithMeta(hero, nextLvls, meta)
		encounter.applyToStats(&cur)
		encounter.applyToStats(&nxt)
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
			return fmt.Sprintf("迟滞 %ds/%d%% → %ds/%d%%",
				int(math.Round(cur.slowDuration)), int(math.Round(cur.slowStrength*100)),
				int(math.Round(nxt.slowDuration)), int(math.Round(nxt.slowStrength*100)))
		case upQte:
			return fmt.Sprintf("完美闪避 %.2f→%.2f秒", cur.qteWindow, nxt.qteWindow)
		case upLeech:
			return fmt.Sprintf("击杀回复 %d → %d", cur.killHeal, nxt.killHeal)
		}
	}

	// Mechanic runes: explicit per-level tables.
	lv = max(1, levelIndex4(lv))
	nl = max(lv+1, min(maxUpgradeLevel, levelIndex4(nl)))
	if newGrant {
		lv = 1
	}
	if newGrant {
		switch kind {
		case upAfterimage:
			return fmt.Sprintf("爆破伤害 %d · 范围130", afterimageBaseDamage[1])
		case upTimeEcho:
			return fmt.Sprintf("扩散半径 %d · 迟滞60%%", int(timeEchoRadiusTable[1]))
		case upReverseQi:
			return fmt.Sprintf("闪步CD -%.1fs · 回灯能 %d", reverseQiDashRefund[1], reverseQiEnergy[1])
		case upCutWave:
			return fmt.Sprintf("剑气伤害 %d · 穿透", cutWaveBaseDamage[1])
		case upBladeQuake:
			return fmt.Sprintf("%d颗斩弹触发震波 · 伤害 %d", quakeCutThreshold[1], quakeBaseDamage[1])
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
		return fmt.Sprintf("闪步CD -%.1f→%.1fs · 回灯能 %d→%d", reverseQiDashRefund[lv], reverseQiDashRefund[nl], reverseQiEnergy[lv], reverseQiEnergy[nl])
	case upCutWave:
		return fmt.Sprintf("剑气伤害 %d → %d", cutWaveBaseDamage[lv], cutWaveBaseDamage[nl])
	case upBladeQuake:
		return fmt.Sprintf("%d→%d颗斩弹触发 · 震波伤害 %d→%d", quakeCutThreshold[lv], quakeCutThreshold[nl], quakeBaseDamage[lv], quakeBaseDamage[nl])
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

// codexRuneLevelLines returns Lv.1 / Lv.2 / Lv.3 single-line previews under the
// given hero (so hero primaryDmgMul scaling is shown accurately) using the exact
// same formatUpgradeDelta implementation as live draft cards.
func codexRuneLevelLines(hero heroKind, kind upgradeKind) [3]string {
	var out [3]string
	for lv := 1; lv <= maxUpgradeLevel; lv++ {
		var lvls [upgradeCount]int
		lvls[kind] = lv - 1
		out[lv-1] = formatUpgradeDelta(hero, lvls, metaBonuses{}, encounterNone, kind, lv-1, lv, lv == 1)
	}
	return out
}
