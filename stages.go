package main

import (
	"math"
	"strconv"
)

type stageRoute uint8

const (
	routeNone stageRoute = iota // opening stage only
	routeWarm
	routeHunt
)

const warmHealFraction = 0.10

func (w *world) canPickRoute() bool {
	return w.state == stateStageClear && w.stage+1 < len(stageDefs)
}

// Selection is reversible until ContinueStageClear commits the choice.
func (w *world) selectRoute(route stageRoute) bool {
	if !w.canPickRoute() || (route != routeWarm && route != routeHunt) {
		return false
	}
	w.nextRoute = route
	return true
}

func (w *world) onWaveBreak() {
	if w.route == routeWarm {
		w.healInBattle(int(math.Ceil(float64(w.player.maxHP) * warmHealFraction)))
	}
}

type spawnGroup struct {
	kind  enemyKind
	count int
}

type waveDef struct {
	groups []spawnGroup
	boss   bool
}

type stageDef struct {
	label    string
	name     string
	tagline  string
	bg       string
	rx, ry   float64      // arena ellipse radii (0 -> default 540/275)
	lampTide bool         // stage 4 environmental warm lamp-tide safe zone
	riftTide bool         // stage 5 periodic tidal-rift hazard pattern
	huntFoes [2]enemyKind // additional swift/fury elites for the first two waves
	waves    []waveDef
}

var stageDefs = []stageDef{
	{
		label: "第一关", name: "苔灯古渡", bg: "bg_stage1.png",
		tagline: "青苔石渡，水灯初上。先拿雾团试试刀。",
		waves: []waveDef{
			{groups: []spawnGroup{{kindMist, 4}}},
			{groups: []spawnGroup{{kindMist, 2}, {kindMoth, 2}}},
			{groups: []spawnGroup{{kindMist, 3}, {kindMoth, 2}, {kindStone, 1}}},
		},
	},
	{
		label: "第二关", name: "雾桥栈道", bg: "bg_stage2.png",
		huntFoes: [2]enemyKind{kindMist, kindStone},
		tagline:  "雾锁长桥，刺蛾盘桓。别让弹幕封住退路。",
		waves: []waveDef{
			{groups: []spawnGroup{{kindMist, 2}, {kindMoth, 2}, {kindStone, 1}, {kindImp, 1}}},
			{groups: []spawnGroup{{kindMist, 2}, {kindMoth, 2}, {kindStone, 1}, {kindCrow, 2}}},
			{groups: []spawnGroup{{kindMist, 2}, {kindMoth, 2}, {kindStone, 2}, {kindWarden, 1}, {kindPaper, 2}}},
		},
	},
	{
		label: "第三关", name: "星陨灯台", bg: "bg_stage3.png",
		huntFoes: [2]enemyKind{kindMoth, kindWarden},
		tagline:  "蚀月临空，魇物吞光。击退吞光魇，守住星陨灯台。",
		waves: []waveDef{
			{groups: []spawnGroup{{kindMist, 2}, {kindMoth, 2}, {kindCrow, 2}, {kindCandlePuppet, 1}}},
			{groups: []spawnGroup{{kindStone, 2}, {kindWarden, 1}, {kindPaper, 1}, {kindBellPriest, 1}, {kindCandlePuppet, 1}}},
			{boss: true, groups: []spawnGroup{{kindBoss, 1}}},
		},
	},
	{
		label: "第四关", name: "永夜灯冢", bg: "bg_stage4.png", rx: 500, ry: 250, lampTide: true,
		huntFoes: [2]enemyKind{kindCrow, kindStone},
		tagline:  "灯冢残焰，明晦有时。追随移动暖灯，斩杀玄冥灯主。",
		waves: []waveDef{
			{groups: []spawnGroup{{kindMist, 2}, {kindCrow, 2}, {kindBellPriest, 1}, {kindPaper, 2}}},
			{groups: []spawnGroup{{kindStone, 2}, {kindCandlePuppet, 2}, {kindBellPriest, 1}, {kindImp, 2}, {kindMoth, 2}}},
			{boss: true, groups: []spawnGroup{{kindXuanming, 1}}},
		},
	},
	{
		label: "第五关", name: "潮门天阙", bg: "bg_stage5.png", rx: 480, ry: 235, riftTide: true,
		huntFoes: [2]enemyKind{kindBellPriest, kindCandlePuppet},
		tagline:  "潮声越过天门，裂隙反复吞吐。踏着预警间隙，终结潮门遗将。",
		waves: []waveDef{
			{groups: []spawnGroup{{kindCrow, 2}, {kindImp, 2}, {kindPaper, 2}, {kindBellPriest, 1}}},
			{groups: []spawnGroup{{kindStone, 2}, {kindWarden, 1}, {kindCandlePuppet, 2}, {kindMoth, 2}, {kindBellPriest, 1}}},
			{boss: true, groups: []spawnGroup{{kindTideWarden, 1}}},
		},
	},
}

func waveOrder(wd waveDef) []enemyKind {
	left := make([]int, len(wd.groups))
	total := 0
	for i, g := range wd.groups {
		left[i] = g.count
		total += g.count
	}
	out := make([]enemyKind, 0, total)
	for len(out) < total {
		for i, g := range wd.groups {
			if left[i] > 0 {
				out = append(out, g.kind)
				left[i]--
			}
		}
	}
	return out
}

func waveBossName(wd waveDef) string {
	for _, g := range wd.groups {
		if isBossKind(g.kind) {
			return enemySpecFor(g.kind).name
		}
	}
	return enemySpecFor(kindBoss).name
}

func waveLabel(wd waveDef, index int) string {
	if wd.boss {
		return "终阵 · " + waveBossName(wd)
	}
	return "第" + ordinal(index+1) + "阵"
}

func ordinal(n int) string {
	digits := [...]string{"零", "一", "二", "三", "四", "五", "六", "七", "八", "九", "十"}
	if n >= 0 && n <= 10 {
		return digits[n]
	}
	return strconv.Itoa(n)
}
