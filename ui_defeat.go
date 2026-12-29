package main

import (
	"fmt"

	"github.com/egoist/mygo/ui"
)

var attackAdvice = [attackKindCount]struct{ name, tip string }{
	attackUnknown:   {"未明攻击", "留意预警，在攻击命中前闪步。"},
	attackTouch:     {"近身碰撞", "沿敌群侧面移动，留出退路，贴身前向空处闪步。"},
	attackCharge:    {"直线冲锋", "等冲锋方向锁定，垂直于预警线闪步，休整时再反击。"},
	attackBash:      {"盾击", "绕开盾卫正面的预警区，从侧后方反击。"},
	attackMothShot:  {"蚀光弹", "横移避开弹道，或用主武迎着来弹将它斩掉。"},
	attackBellFan:   {"铃音三连弹", "拉开距离让三道弹路分开，从间隙穿过。"},
	attackBossFan:   {"扇形弹幕", "朝扇形边缘横移，退远后再从弹幕间隙穿过。"},
	attackRing:      {"错角环弹", "看清放射状预警线，站进相邻两线之间。"},
	attackSpiral:    {"双波螺旋弹", "第一波过后立即看第二组预警线，移向新的空隙。"},
	attackLightning: {"落雷符", "落点锁定后移出光圈，等爆炸结束再折返。"},
	attackIgnition:  {"引燃", "引燃时用重击打断，来不及就立刻撤出爆炸圈。"},
	attackMartyr:    {"殉爆", "引燃中的阴烛傀被击杀后会提前爆炸，击杀后立刻离开光圈。"},
	attackEmbers:    {"落点余烬", "首领冲锋结束后，先避开落点的余烬圈，再靠近反击。"},
}

func (f fatalHit) label() string {
	if f.source.attack == attackUnknown {
		return attackAdvice[attackUnknown].name
	}
	prefix := [...]string{"", "迅捷", "巨力", "辉灯"}[f.source.elite]
	return prefix + enemySpecFor(enemyKind(f.source.enemy)).name + " · " + attackAdvice[f.source.attack].name
}

func drawFatalHit(pt *ui.Painter, f fatalHit) {
	r := boxRect{x: 288, y: 326, w: 704, h: 82}
	drawPanel(pt, r, 14, panelHollow, uiDanger, 0)
	drawTagChip(pt, r.x+16, r.y+12, 84, 26, "致命一击", 14, uiDanger)
	textLeftMid(pt, r.x+114, r.y+25, ui.Span{Text: f.label(), Size: 18, Weight: 700, Color: uiPaper, Font: fontSans}, false)
	textRightMid(pt, r.x+r.w-18, r.y+25, ui.Span{
		Text: fmt.Sprintf("第 %d 阵   ·   命中前 %d 灯命   /   伤害 %d", f.wave+1, f.hpBefore, f.damage),
		Size: 15, Weight: 700, Color: uiDanger, Font: fontSans,
	})
	drawDiamond(pt, r.x+26, r.y+59, 4, uiSpirit)
	textLeftMid(pt, r.x+44, r.y+59, ui.Span{Text: attackAdvice[f.source.attack].tip, Size: 15, Weight: 600, Color: uiPaperDim, Font: fontSans}, false)
}
