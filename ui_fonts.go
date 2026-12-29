package main

import (
	"io/fs"
	"runtime"
	"sync"

	"github.com/egoist/mygo/ui"
)

// fontSans and fontSerif name the UI font families. They resolve to the
// embedded subsetted Noto families when available and fall back to system
// CJK families on machines where registration fails, never panicking.
var (
	fontSans  = "NK Sans"
	fontSerif = "NK Serif"

	fontsOnce sync.Once
)

func registerEmbeddedFont(path, family string) bool {
	data, err := fs.ReadFile(assetsFS, path)
	if err != nil || len(data) == 0 {
		return false
	}
	return ui.RegisterFont(data, family) == nil
}

func init() {
	ensureUIFonts()
}

// ensureUIFonts registers the embedded fonts exactly once. It is safe to call
// from any goroutine; sync.Once's fast path makes repeated calls negligible.
func ensureUIFonts() {
	fontsOnce.Do(func() {
		sansFallback, serifFallback := "Noto Sans CJK SC", "Noto Serif CJK SC"
		switch runtime.GOOS {
		case "windows":
			sansFallback, serifFallback = "Microsoft YaHei", "SimSun"
		case "darwin":
			sansFallback, serifFallback = "PingFang SC", "Songti SC"
		}
		if !registerEmbeddedFont("assets/fonts/nk-sans.ttf", "NK Sans") {
			fontSans = sansFallback
		}
		if !registerEmbeddedFont("assets/fonts/nk-serif.ttf", "NK Serif") {
			fontSerif = serifFallback
		}
	})
}

// styleSpan assigns the UI font family by role unless the caller specified a
// Font explicitly: serif for display titles (size >= 24), clean sans for body,
// buttons, HUD labels and numerals.
func styleSpan(s ui.Span) ui.Span {
	ensureUIFonts()
	if s.Font != "" {
		return s
	}
	if s.Size >= 24 {
		s.Font = fontSerif
	} else {
		s.Font = fontSans
	}
	return s
}
