package main

import "strconv"

type spawnGroup struct {
	kind  enemyKind
	count int
}

type waveDef struct {
	groups []spawnGroup
	boss   bool
}

type stageDef struct {
	label   string
	name    string
	tagline string
	bg      string
	waves   []waveDef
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
		tagline: "雾锁长桥，刺蛾盘桓。别让弹幕封住退路。",
		waves: []waveDef{
			{groups: []spawnGroup{{kindMist, 2}, {kindMoth, 2}, {kindStone, 1}, {kindImp, 1}}},
			{groups: []spawnGroup{{kindMist, 2}, {kindMoth, 2}, {kindStone, 1}, {kindCrow, 2}}},
			{groups: []spawnGroup{{kindMist, 2}, {kindMoth, 2}, {kindStone, 2}, {kindWarden, 1}, {kindPaper, 2}}},
		},
	},
	{
		label: "第三关", name: "星陨灯台", bg: "bg_stage3.png",
		tagline: "蚀月临空，魇物吞光。斩断这最后一夜。",
		waves: []waveDef{
			{groups: []spawnGroup{{kindMist, 2}, {kindMoth, 2}, {kindCrow, 2}, {kindCandlePuppet, 1}}},
			{groups: []spawnGroup{{kindStone, 2}, {kindWarden, 1}, {kindPaper, 1}, {kindBellPriest, 1}, {kindCandlePuppet, 1}}},
			{boss: true, groups: []spawnGroup{{kindBoss, 1}}},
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
