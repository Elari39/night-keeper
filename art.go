package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/png"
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
	tideWarden   *ui.Bitmap

	// White-silhouette caches (RGB = premultiplied white = alpha) used for crisp
	// additive-looking hit flashes and coloured dash afterimages without the
	// muddy multiply-tint darkening of the original sprite. Built once at load.
	enemyWhite [enemyKindCount]*ui.Bitmap
	heroWhite  [heroCount]*ui.Bitmap

	// Portrait and avatar tiers (Batch B interface, Batch C artwork):
	// uiHeroes holds 640px hero illustrations, avatars holds 192px chest busts,
	// weaponArt holds 256px held weapon sprites. Slots whose files have not been
	// produced yet stay nil and resolve through heroPortrait / heroAvatar fallback.
	uiHeroes  [heroCount]*ui.Bitmap
	avatars   [heroCount]*ui.Bitmap
	weaponArt [weaponCount]*ui.Bitmap

	uiTitleBg      *ui.Bitmap
	uiXingli       *ui.Bitmap
	uiCrest        *ui.Bitmap
	uiBannerDawn   *ui.Bitmap
	uiBannerRibbon *ui.Bitmap
}

func heroAssetSlug(h heroKind) string {
	switch h {
	case heroXingli:
		return "xingli"
	case heroFeiyue:
		return "feiyue"
	case heroBailu:
		return "bailu"
	case heroQingzhi:
		return "qingzhi"
	default:
		return "xingli"
	}
}

func weaponAssetSlug(w weaponKind) string {
	switch w {
	case weaponBlade:
		return "blade"
	case weaponGreatsword:
		return "greatsword"
	case weaponBow:
		return "bow"
	case weaponCrossbow:
		return "crossbow"
	case weaponStaff:
		return "staff"
	case weaponChakram:
		return "chakram"
	default:
		return "blade"
	}
}

func enemySpriteFile(k enemyKind) string {
	switch k {
	case kindMist:
		return "mistling.png"
	case kindMoth:
		return "barbmoth.png"
	case kindStone:
		return "stoneback.png"
	case kindCrow:
		return "nightcrow.png"
	case kindImp:
		return "lanternimp.png"
	case kindWarden:
		return "shieldwarden.png"
	case kindPaper, kindPaperlet:
		return "papereffigy.png"
	case kindBellPriest:
		return "bellpriest.png"
	case kindCandlePuppet:
		return "candlepuppet.png"
	case kindXuanming:
		return "xuanming.png"
	case kindTideWarden:
		return "tide_warden.png"
	default:
		return "gloommaw.png"
	}
}

// newWhiteSilhouette decodes a sprite PNG into a premultiplied-RGBA bitmap whose
// RGB channels all equal alpha (pure white silhouette with identical coverage).
func newWhiteSilhouette(data []byte) (*ui.Bitmap, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		row := dst.Pix[y*dst.Stride : y*dst.Stride+w*4]
		for x := 0; x < w; x++ {
			_, _, _, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			a8 := uint8(a >> 8)
			i := x * 4
			row[i], row[i+1], row[i+2], row[i+3] = a8, a8, a8, a8
		}
	}
	return ui.NewBitmap(dst), nil
}

// heroPortrait resolves the 640px portrait tier for full-portrait frames,
// falling back to the battle sprite only if a portrait asset is not loaded yet.
func (g *nightGame) heroPortrait(h heroKind) *ui.Bitmap {
	if h >= 0 && h < heroCount && g.art.uiHeroes[h] != nil {
		return g.art.uiHeroes[h]
	}
	if h >= 0 && h < heroCount {
		return g.art.heroes[h]
	}
	return g.art.heroes[0]
}

// heroAvatar resolves the chest-bust tier for 50–56px HUD and card slots,
// falling back to the battle sprite until avatar assets are installed.
func (g *nightGame) heroAvatar(h heroKind) *ui.Bitmap {
	if h >= 0 && h < heroCount && g.art.avatars[h] != nil {
		return g.art.avatars[h]
	}
	if h >= 0 && h < heroCount {
		return g.art.heroes[h]
	}
	return g.art.heroes[0]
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
		{"tide_warden.png", &a.tideWarden},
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

	// White-silhouette caches (built once from embedded source PNGs, shared by
	// all nightGame instances so no per-frame pixel work ever happens).
	whiteCache := map[string]*ui.Bitmap{}
	whiteFor := func(file string) *ui.Bitmap {
		if bm := whiteCache[file]; bm != nil {
			return bm
		}
		data, err := fs.ReadFile(assetsFS, "assets/px/"+file)
		if err != nil {
			return nil
		}
		bm, err := newWhiteSilhouette(data)
		if err != nil {
			return nil
		}
		whiteCache[file] = bm
		return bm
	}
	for k := enemyKind(0); k < enemyKindCount; k++ {
		a.enemyWhite[k] = whiteFor(enemySpriteFile(k))
	}
	for h := heroKind(0); h < heroCount; h++ {
		a.heroWhite[h] = whiteFor("hero_" + heroAssetSlug(h) + ".png")
	}

	// Optional higher-tier assets (Batch C populates these files). Missing files
	// intentionally leave nil slots and fall back through heroPortrait/heroAvatar.
	loadOptional := func(dir, file string) *ui.Bitmap {
		data, err := fs.ReadFile(assetsFS, dir+"/"+file)
		if err != nil {
			return nil
		}
		bm, err := ui.DecodeBitmap(data)
		if err != nil {
			return nil
		}
		return bm
	}
	a.uiHeroes[heroXingli] = a.uiXingli
	for h := heroKind(0); h < heroCount; h++ {
		slug := heroAssetSlug(h)
		if h != heroXingli {
			a.uiHeroes[h] = loadOptional("assets/ui", "ui_"+slug+".png")
		}
		a.avatars[h] = loadOptional("assets/ui", "avatar_"+slug+".png")
	}
	for w := weaponKind(0); w < weaponCount; w++ {
		a.weaponArt[w] = loadOptional("assets/px", "weapon_"+weaponAssetSlug(w)+".png")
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
