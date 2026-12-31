package main

import (
	"embed"
	"fmt"
	"io/fs"

	"github.com/egoist/mygo/ui"
)

// Only the processed, runtime-ready sprites and backdrops are embedded.
// design/art keeps the source artwork and pipeline scripts; nothing else
// under assets/ (icons, legacy art) is shipped inside the binary.
//
//go:embed assets/px assets/ui assets/fonts
var assetsFS embed.FS

type artSet struct {
	bg []*ui.Bitmap // parallel to stageDefs (loaded by stageDef.bg filename)

	heroes       [heroCount]*ui.Bitmap
	mist         *ui.Bitmap
	moth         *ui.Bitmap
	stone        *ui.Bitmap
	boss         *ui.Bitmap
	crow         *ui.Bitmap
	imp          *ui.Bitmap
	warden       *ui.Bitmap
	paper        *ui.Bitmap
	bellPriest   *ui.Bitmap
	candlePuppet *ui.Bitmap
	xuanming     *ui.Bitmap

	uiTitleBg      *ui.Bitmap
	uiXingli       *ui.Bitmap
	uiCrest        *ui.Bitmap
	uiBannerDawn   *ui.Bitmap
	uiBannerRibbon *ui.Bitmap
}

// loadArt decodes every embedded illustration once. A missing or unreadable
// file is reported by its exact embed path before the window is opened.
func loadArt() (*artSet, error) {
	ensureUIFonts()
	loadDir := func(dir, name string) (*ui.Bitmap, error) {
		path := dir + "/" + name
		data, err := fs.ReadFile(assetsFS, path)
		if err != nil {
			return nil, fmt.Errorf("读取美术 %s: %w", path, err)
		}
		bm, err := ui.DecodeBitmap(data)
		if err != nil {
			return nil, fmt.Errorf("解码美术 %s: %w", path, err)
		}
		return bm, nil
	}
	load := func(name string) (*ui.Bitmap, error) { return loadDir("assets/px", name) }
	a := &artSet{}
	a.bg = make([]*ui.Bitmap, len(stageDefs))
	for i, st := range stageDefs {
		bm, err := load(st.bg)
		if err != nil {
			return nil, err
		}
		a.bg[i] = bm
	}
	names := []struct {
		file string
		dst  **ui.Bitmap
	}{
		{"hero_xingli.png", &a.heroes[heroXingli]},
		{"hero_feiyue.png", &a.heroes[heroFeiyue]},
		{"hero_bailu.png", &a.heroes[heroBailu]},
		{"hero_qingzhi.png", &a.heroes[heroQingzhi]},
		{"mistling.png", &a.mist},
		{"barbmoth.png", &a.moth},
		{"stoneback.png", &a.stone},
		{"gloommaw.png", &a.boss},
		{"nightcrow.png", &a.crow},
		{"lanternimp.png", &a.imp},
		{"shieldwarden.png", &a.warden},
		{"papereffigy.png", &a.paper},
		{"bellpriest.png", &a.bellPriest},
		{"candlepuppet.png", &a.candlePuppet},
		{"xuanming.png", &a.xuanming},
	}
	for _, item := range names {
		bm, err := load(item.file)
		if err != nil {
			return nil, err
		}
		*item.dst = bm
	}
	uiNames := []struct {
		file string
		dst  **ui.Bitmap
	}{
		{"ui_bg_title.png", &a.uiTitleBg},
		{"ui_xingli.png", &a.uiXingli},
		{"ui_crest_lantern.png", &a.uiCrest},
		{"ui_banner_dawn.png", &a.uiBannerDawn},
		{"ui_banner_ribbon.png", &a.uiBannerRibbon},
	}
	for _, item := range uiNames {
		bm, err := loadDir("assets/ui", item.file)
		if err != nil {
			return nil, err
		}
		*item.dst = bm
	}
	return a, nil
}

// bgForStage returns the backdrop for stage with safe bounds fallback so an
// out-of-range stage index can never panic or drop bitmap slices.
func (a *artSet) bgForStage(stage int) *ui.Bitmap {
	if a == nil || len(a.bg) == 0 {
		return nil
	}
	if stage < 0 || stage >= len(a.bg) || a.bg[stage] == nil {
		return a.bg[0]
	}
	return a.bg[stage]
}
