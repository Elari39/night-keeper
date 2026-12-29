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
	cur := computeStatsFor(w.loadout.hero, w.levels)
	nextLevels := w.levels
	nextLevels[kind] = min(maxUpgradeLevel, nextLevels[kind]+1)
	nxt := computeStatsFor(w.loadout.hero, nextLevels)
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
	default:
		return ""
	}
}
