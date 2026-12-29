package main

import (
	"math"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

// Runtime settings state, binding capture and step/cycle actions. Stored
// defaults live in profileSettings (profile.go); this file bridges them to
// nightGame's live fields without duplicating Muted/ReducedFlash sources of truth.

const settingsRowCount = 10

func (g *nightGame) openSettings(fromPause bool) {
	g.runeGridOpen = false
	if g.recordsOpen {
		return
	}
	g.settingsOpen = true
	g.settingsReturnToPause = fromPause
	g.bindCapture = -1
	g.noticeText = ""
	g.snd.uiClick(g.muted)
}

func (g *nightGame) closeSettings() {
	g.settingsOpen = false
	g.settingsReturnToPause = false
	g.bindCapture = -1
	g.snd.uiClick(g.muted)
}

func (g *nightGame) liveSettings() profileSettings {
	s := g.prefs
	s.Muted = g.muted
	s.ReducedFlash = g.ui.reduced
	s.Fullscreen = g.fullscreen
	return s
}

func (g *nightGame) applyLiveSettings(s profileSettings) {
	if s.WindowW < 960 {
		s.WindowW = 1280
	}
	if s.WindowH < 540 {
		s.WindowH = 720
	}
	g.muted = s.Muted
	g.ui.reduced = s.ReducedFlash
	g.prefs = s
	g.ui.motionReduced = s.ReducedMotion
	g.fullscreen = s.Fullscreen
	g.bindCapture = -1
}

// requestToggleFullscreen asks the native window to toggle full screen when a
// window hook is attached (production), or flips the flag in headless tests.
func (g *nightGame) requestToggleFullscreen() {
	if g.onToggleFullscreen != nil {
		g.onToggleFullscreen()
		return
	}
	g.fullscreen = !g.fullscreen
	g.prefs.Fullscreen = g.fullscreen
}

func toggleBool(v bool) bool { return !v }

// stepSettingRow applies a row button/step press (dir -1, 0 or +1). Boolean rows
// toggle on any click direction; numeric rows clamp/wrap cleanly.
func (g *nightGame) stepSettingRow(row, dir int) {
	if dir == 0 {
		dir = 1
	}
	switch row {
	case 0: // Master volume
		g.prefs.MasterVolume = math.Round(min(1, max(0, g.prefs.MasterVolume+float64(dir)*0.1))*10) / 10
	case 1: // BGM volume
		g.prefs.BGMVolume = math.Round(min(1, max(0, g.prefs.BGMVolume+float64(dir)*0.1))*10) / 10
	case 2: // SFX volume
		g.prefs.SFXVolume = math.Round(min(1, max(0, g.prefs.SFXVolume+float64(dir)*0.1))*10) / 10
	case 3: // Shake scale cycles 0 -> 0.5 -> 1 -> 0
		cur := g.prefs.ShakeScale
		idx := 2
		switch {
		case cur <= 0.1:
			idx = 0
		case cur < 0.75:
			idx = 1
		}
		steps := []float64{0, 0.5, 1}
		n := len(steps)
		idx = ((idx+dir)%n + n) % n
		g.prefs.ShakeScale = steps[idx]
	case 4: // Reduced flash (live ui.reduced field)
		g.ui.reduced = toggleBool(g.ui.reduced)
	case 5: // Reduced motion (ui.enter + uiMotion flag)
		g.prefs.ReducedMotion = !g.prefs.ReducedMotion
		g.ui.motionReduced = g.prefs.ReducedMotion
	case 6: // Colorblind outlines
		g.prefs.Colorblind = !g.prefs.Colorblind
	case 7: // High contrast telegraphs
		g.prefs.HighContrast = !g.prefs.HighContrast
	case 8: // Large text HUD
		g.prefs.LargeText = !g.prefs.LargeText
	case 9: // Fullscreen
		g.requestToggleFullscreen()
	}
}

func (g *nightGame) resetSettingsDefaults() {
	wasFS := g.fullscreen
	s := defaultProfileSettings()
	// Keep nothing stale from defaults: reset resets audio/accessibility too.
	g.applyLiveSettings(s)
	if g.fullscreen != wasFS {
		if g.onToggleFullscreen != nil {
			g.onToggleFullscreen()
		}
	}
	g.noticeText = "已恢复默认设置与键位"
	g.noticeUntil = g.steps + 150
	g.snd.uiConfirm(g.muted)
}

// handleSettingsTarget handles clicks dispatched while the settings overlay is open.
func (g *nightGame) handleSettingsTarget(t uiTarget) {
	switch t.kind {
	case targetSettingsClose:
		if g.settingsOpen {
			if g.bindCapture >= 0 {
				g.bindCapture = -1
				g.snd.uiClick(g.muted)
			} else {
				g.closeSettings()
			}
		}
	case targetSettingsReset:
		if g.settingsOpen {
			g.resetSettingsDefaults()
		}
	case targetSettingsRow:
		if g.settingsOpen && t.index >= 0 && int(t.index) < settingsRowCount {
			g.stepSettingRow(int(t.index), 1)
			g.snd.uiClick(g.muted)
		}
	case targetSettingsMinus:
		if g.settingsOpen && t.index >= 0 && int(t.index) < settingsRowCount {
			g.stepSettingRow(int(t.index), -1)
			g.snd.uiClick(g.muted)
		}
	case targetSettingsPlus:
		if g.settingsOpen && t.index >= 0 && int(t.index) < settingsRowCount {
			g.stepSettingRow(int(t.index), 1)
			g.snd.uiClick(g.muted)
		}
	case targetSettingsBind:
		if g.settingsOpen && t.index >= 0 && int(t.index) < bindActionCount {
			g.bindCapture = int(t.index)
			g.noticeText = ""
			g.snd.uiClick(g.muted)
		}
	}
}

// updateSettingsInput runs while settingsOpen. Key-capture mode intercepts all
// keys BEFORE global M/F toggles so pressing M/F/O/L while binding binds that
// action (unless it is a reserved UI key, which is refused with a clear note).
func (g *nightGame) updateSettingsInput(in *game.Input, focused bool, leftClick bool, clickedTarget uiTarget) {
	if !focused {
		return
	}
	if g.bindCapture >= 0 && g.bindCapture < bindActionCount {
		// Clicking another keycap while capturing switches capture target.
		if leftClick && g.hasPointer && clickedTarget.kind == targetSettingsBind {
			g.bindCapture = int(clickedTarget.index)
			g.snd.uiClick(g.muted)
			return
		}
		if in.Pressed(ui.KeyEscape) {
			g.bindCapture = -1
			g.snd.uiClick(g.muted)
			return
		}
		for _, c := range rebindCandidates {
			if !in.Pressed(c.key) {
				continue
			}
			if isReservedUIKey(c.key) {
				g.noticeText = "「" + c.label + "」是界面保留键（Esc/P/Enter/M/F/O/L/F11），请选其他键"
				g.noticeUntil = g.steps + 180
				g.snd.uiClick(g.muted)
				return
			}
			target := g.bindCapture
			newCode := int(c.key)
			// Swap with an existing binding of the same key so all 7 actions stay bound.
			for j := 0; j < bindActionCount; j++ {
				if j != target && g.bindKey(j) == c.key {
					g.prefs.Binds[j] = int(g.bindKey(target))
					break
				}
			}
			g.prefs.Binds[target] = newCode
			g.bindCapture = -1
			g.noticeText = bindActionNames[target] + " 已绑定为 " + c.label
			g.noticeUntil = g.steps + 120
			g.snd.uiConfirm(g.muted)
			return
		}
		return
	}

	if in.Pressed(ui.KeyEscape) || in.Pressed(ui.KeyO) || in.Pressed(ui.KeyEnter) {
		g.closeSettings()
		return
	}
	if leftClick && g.hasPointer {
		g.dispatchTarget(clickedTarget)
	}
}
