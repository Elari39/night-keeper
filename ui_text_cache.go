package main

import (
	"math"
	"sync"
)

// textLayoutKey describes every input that can affect a wrapped or fitted
// string in the logical 1280x720 UI. The cache is intentionally independent of
// a painter because all production text is measured with the same registered
// UI font at logical resolution.
type textLayoutKey struct {
	text      string
	sizeBits  uint32
	weight    int
	widthBits uint64
}

type textLayoutCache struct {
	mu    sync.Mutex
	wraps map[textLayoutKey][]string
	fits  map[textLayoutKey]string
}

const maxTextLayoutEntries = 2048

var sharedTextLayoutCache = textLayoutCache{
	wraps: make(map[textLayoutKey][]string),
	fits:  make(map[textLayoutKey]string),
}

func makeTextLayoutKey(text string, size float32, weight int, maxWidth float64) textLayoutKey {
	return textLayoutKey{
		text:      text,
		sizeBits:  math.Float32bits(size),
		weight:    weight,
		widthBits: math.Float64bits(maxWidth),
	}
}

func cachedWrapCJK(key textLayoutKey) ([]string, bool) {
	sharedTextLayoutCache.mu.Lock()
	lines, ok := sharedTextLayoutCache.wraps[key]
	sharedTextLayoutCache.mu.Unlock()
	return lines, ok
}

func cacheWrapCJK(key textLayoutKey, lines []string) {
	sharedTextLayoutCache.mu.Lock()
	defer sharedTextLayoutCache.mu.Unlock()
	if len(sharedTextLayoutCache.wraps)+len(sharedTextLayoutCache.fits) >= maxTextLayoutEntries {
		clear(sharedTextLayoutCache.wraps)
		clear(sharedTextLayoutCache.fits)
	}
	sharedTextLayoutCache.wraps[key] = lines
}

func cachedFitText(key textLayoutKey) (string, bool) {
	sharedTextLayoutCache.mu.Lock()
	text, ok := sharedTextLayoutCache.fits[key]
	sharedTextLayoutCache.mu.Unlock()
	return text, ok
}

func cacheFitText(key textLayoutKey, text string) {
	sharedTextLayoutCache.mu.Lock()
	defer sharedTextLayoutCache.mu.Unlock()
	if len(sharedTextLayoutCache.wraps)+len(sharedTextLayoutCache.fits) >= maxTextLayoutEntries {
		clear(sharedTextLayoutCache.wraps)
		clear(sharedTextLayoutCache.fits)
	}
	sharedTextLayoutCache.fits[key] = text
}

func resetTextLayoutCacheForTest() {
	sharedTextLayoutCache.mu.Lock()
	clear(sharedTextLayoutCache.wraps)
	clear(sharedTextLayoutCache.fits)
	sharedTextLayoutCache.mu.Unlock()
}

func textLayoutCacheSizeForTest() (wraps, fits int) {
	sharedTextLayoutCache.mu.Lock()
	wraps = len(sharedTextLayoutCache.wraps)
	fits = len(sharedTextLayoutCache.fits)
	sharedTextLayoutCache.mu.Unlock()
	return wraps, fits
}
