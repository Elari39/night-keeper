package main

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTextLayoutCacheReusesExactResults(t *testing.T) {
	resetTextLayoutCacheForTest()
	defer resetTextLayoutCacheForTest()
	measureOnPainter(t, func(pt *ui.Painter) {
		text := "这是用于重复布局缓存的中文与 Latin mixed copy，带标点。"
		firstWrap := wrapCJK(pt, text, 15, 500, 180)
		firstFit := fitText(pt, text, 13, 500, 180)
		secondWrap := wrapCJK(pt, text, 15, 500, 180)
		secondFit := fitText(pt, text, 13, 500, 180)
		if !slices.Equal(firstWrap, secondWrap) || firstFit != secondFit {
			t.Fatalf("cached text layout changed output: first=%q/%q second=%q/%q", firstWrap, firstFit, secondWrap, secondFit)
		}
		wraps, fits := textLayoutCacheSizeForTest()
		if wraps != 1 || fits != 1 {
			t.Fatalf("cache entries = %d wraps, %d fits, want one of each", wraps, fits)
		}
	})
}

func TestTextLayoutCacheRemainsBounded(t *testing.T) {
	resetTextLayoutCacheForTest()
	defer resetTextLayoutCacheForTest()
	for i := 0; i < maxTextLayoutEntries+32; i++ {
		key := makeTextLayoutKey(string(rune(0x4e00+i)), 13, 500, 180)
		cacheFitText(key, "缓存")
	}
	wraps, fits := textLayoutCacheSizeForTest()
	if wraps+fits > maxTextLayoutEntries {
		t.Fatalf("cache grew beyond bound: wraps=%d fits=%d limit=%d", wraps, fits, maxTextLayoutEntries)
	}
}
