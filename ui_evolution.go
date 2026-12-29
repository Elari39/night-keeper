package main

import "fmt"

var evolutionEffects = [weaponCount]string{
	weaponBlade:      "第三斩环扫一周，可斩身后敌弹",
	weaponGreatsword: fmt.Sprintf("第二斩基础距离 +%d，穿透正面格挡", mountainReach),
	weaponBow:        fmt.Sprintf("追踪箭可贯穿，最多命中 %d 名敌人", cloudPierce+1),
	weaponCrossbow:   fmt.Sprintf("弩矢加宽 %.0f%%，可斩 %d 颗敌弹", boltRadiusBonus*100, boltCutBudget),
	weaponStaff:      fmt.Sprintf("溅射半径 +%.0f%%，溅射伤害为主击 %.0f%%", infernoRadiusBonus*100, infernoSplash*100),
	weaponChakram:    fmt.Sprintf("月轮返程半径和伤害 +%.0f%%", returnBonus*100),
}

func (r evolutionRecipe) pair() string {
	return upgradeDefs[r.first].name + " + " + upgradeDefs[r.second].name
}

func (l loadout) evolutionHint() string {
	r := evolutionRecipes[l.weapon]
	status := "第二关起"
	if l.hasSkill(r.first) && l.hasSkill(r.second) {
		status = "已凑齐 · 第二关起"
	}
	return r.pair() + "   ·   " + status + "进化为「" + r.name + "」"
}

// The draft is still on the cleared stage. Both the current pair and any
// newly completed pair must be previewed for the destination stage.
func (w *world) draftEvolutionLabel(kind upgradeKind) string {
	r := evolutionRecipes[w.loadout.weapon]
	if (w.draftCtx == draftResumeBattle && w.stage == 0) ||
		(kind != r.first && kind != r.second) || w.levels[kind] > 0 {
		return ""
	}
	if w.levels[r.first] > 0 || w.levels[r.second] > 0 {
		return "选择并进化 · " + r.name
	}
	return "选择此印 · " + r.name + "配方 1/2"
}

func (w *world) weaponLabel() string {
	k := w.loadout.weapon
	if w.evolved() {
		return weaponDefs[k].name + "·" + evolutionRecipes[k].name
	}
	return weaponDefs[k].name
}
