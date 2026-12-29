package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Keep the display order aligned with the draft tie-break priority.
var runeTagNames = [tagBitCount]string{"主武", "暴击", "闪避", "斩弹", "绝技", "生存", "机动"}

func runeTagLabel(tags runeTag) string {
	var names [tagBitCount]string
	n := 0
	for bit, name := range runeTagNames {
		if tags&(1<<bit) != 0 {
			names[n] = name
			n++
		}
	}
	return strings.Join(names[:n], " · ")
}

func setupFocusLabel(l loadout) string {
	if !l.valid() {
		return "选四枚不同灯印，确定构筑方向"
	}
	tag, count := draftFocusFor(l.skills)
	return fmt.Sprintf("构筑方向  %s流   ·   %d / %d 枚契合", runeTagLabel(tag), count, len(l.skills))
}

func draftFocusLabel(w *world) string {
	if w.draftFocus == 0 {
		return ""
	}
	flow := runeTagLabel(w.draftFocus) + "流"
	if !w.hasDraftFocusCandidate() {
		return flow + "   ·   本流派灯印均已满级"
	}
	return flow + "   ·   本次选印至少有一枚契合灯印"
}

func drawDraftFocus(pt *ui.Painter, w *world) {
	if text := draftFocusLabel(w); text != "" {
		drawHairline(pt, 394, 208, 68, cGold.Alpha(0.36))
		drawDiamond(pt, 472, 208, 4, cGold)
		labelMid(pt, 640, 208, ui.Span{Text: text, Size: 15, Weight: 700, Color: cGoldSoft, Font: fontSans})
		drawDiamond(pt, 808, 208, 4, cGold)
		drawHairline(pt, 818, 208, 68, cGold.Alpha(0.36))
	}
}
