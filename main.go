package main

import (
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// version is injected at release build time via -ldflags "-X main.version=...".
// Default "dev" marks local unversioned builds; shown in small print on the title.
var version = "dev"

// setupStartupLogging routes log output to both stderr and a file beside the
// profile. The release binary uses the Windows GUI subsystem (no console), so
// a plain log.Fatal on startup would otherwise close invisibly to the player.
func setupStartupLogging() {
	dir := "."
	if p := defaultProfilePath(); p != "" {
		dir = filepath.Dir(p)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return
	}
	f, err := os.OpenFile(filepath.Join(dir, "nightkeeper.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return
	}
	log.SetOutput(io.MultiWriter(os.Stderr, f))
}

func main() {
	setupStartupLogging()
	art, err := loadArt()
	if err != nil {
		log.Fatalf("载入美术资源失败: %v", err)
	}
	g := newNightGame(art, true, uint64(time.Now().UnixNano()))
	g.attachProfile(newProfileStore(defaultProfilePath()))
	// Match the native frame (including the one-pixel Windows 11 snap border)
	// to the artwork from the first frame, even on a light desktop.
	mygo.Theme.SetSource(mygo.ThemeDark)
	mygo.App.WhenReady(func() {
		ww := g.prefs.WindowW
		if ww < minWindowContentW {
			ww = 1280
		}
		wh := g.prefs.WindowH
		if wh < minWindowContentH {
			wh = 720
		}
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:           "夜行灯守 · Night Keeper",
			Width:           ww,
			Height:          wh,
			MinWidth:        minWindowContentW,
			MinHeight:       minWindowContentH,
			UseContentSize:  true,
			Hidden:          true,
			TitleBarStyle:   mygo.TitleBarHidden,
			BackgroundColor: windowInk,
			FullScreen:      g.prefs.Fullscreen,
			Content:         ui.View(g.view),
		})
		w.SetWindowButtonsTheme(mygo.ThemeDark)
		g.fullscreen = w.IsFullScreen()
		g.prefs.Fullscreen = g.fullscreen
		g.onToggleFullscreen = func() { w.ToggleFullScreen() }
		g.queryFullscreen = w.IsFullScreen
		g.queryMaximized = w.IsMaximized
		// Mygo sizes the initial content in DIPs but limits the native
		// tracking rectangle. Measure the frame so the limit includes it.
		lastMinW, lastMinH := 0, 0
		updateMinimum := func() {
			if w.IsFullScreen() || w.IsMaximized() || w.IsMinimized() {
				return
			}
			outerW, outerH := w.Size()
			contentW, contentH := w.ContentSize()
			if contentW <= 0 || contentH <= 0 {
				return
			}
			minW := minWindowContentW + max(0, outerW-contentW)
			minH := minWindowContentH + max(0, outerH-contentH)
			if minW != lastMinW || minH != lastMinH {
				w.SetMinimumSize(minW, minH)
				lastMinW, lastMinH = minW, minH
			}
		}
		w.OnResize(updateMinimum)
		w.OnReadyToShow(func() {
			updateMinimum()
			w.Show()
		})
		// Embedded lantern icon for the window title bar and taskbar button.
		if png, err := fs.ReadFile(assetsFS, "assets/ui/nightkeeper_icon.png"); err == nil {
			if err := w.SetIcon(png); err != nil {
				log.Printf("设置窗口图标失败: %v", err)
			}
		} else {
			log.Printf("读取窗口图标失败: %v", err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatalf("窗口运行失败: %v", err)
	}
}
