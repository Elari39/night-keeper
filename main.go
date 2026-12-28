package main

import (
	"io/fs"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	art, err := loadArt()
	if err != nil {
		log.Fatal(err)
	}
	g := newNightGame(art, true, uint64(time.Now().UnixNano()))
	g.attachProfile(newProfileStore(defaultProfilePath()))
	mygo.App.WhenReady(func() {
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:          "夜行灯守 · Night Keeper",
			Width:          1280,
			Height:         720,
			MinWidth:       960,
			MinHeight:      540,
			UseContentSize: true,
			Content:        ui.View(g.view),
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
		log.Fatal(err)
	}
}
