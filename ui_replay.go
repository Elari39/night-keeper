package main

import (
	"fmt"

	"github.com/egoist/mygo/plugins/game"
	"github.com/egoist/mygo/ui"
)

func (g *nightGame) startReplay() bool {
	if g.replayActive || !g.replayAvailable() {
		return false
	}
	g.replayReturnWorld = g.w
	g.w = cloneWorldForReplay(g.replayCapture.start)
	g.replayActive = true
	g.replayPaused = false
	g.replayCursor = 0
	g.replayMismatch = -1
	g.frozen = true
	return true
}

func (g *nightGame) stopReplay() {
	if !g.replayActive {
		return
	}
	if g.replayReturnWorld != nil {
		g.w = g.replayReturnWorld
	}
	g.replayReturnWorld = nil
	g.replayActive = false
	g.replayPaused = false
	g.replayCursor = 0
	g.replayMismatch = -1
	g.frozen = true
}

func (g *nightGame) restartReplay() {
	if !g.replayActive || !g.replayAvailable() {
		return
	}
	g.w = cloneWorldForReplay(g.replayCapture.start)
	g.replayPaused = false
	g.replayCursor = 0
	g.replayMismatch = -1
	g.frozen = true
}

func (g *nightGame) stepReplay() {
	if !g.replayActive || g.replayPaused {
		return
	}
	if g.replayCursor >= len(g.replayCapture.inputs) || g.w.state != stateBattle {
		g.replayPaused = true
		g.frozen = true
		return
	}
	input := g.replayCapture.inputs[g.replayCursor]
	alive := g.w.Step(input)
	expected := uint64(0)
	if g.replayCursor < len(g.replayCapture.digests) {
		expected = g.replayCapture.digests[g.replayCursor]
	}
	g.replayCursor++
	if expected != 0 && replayDigest(g.w) != expected {
		g.replayMismatch = g.replayCursor - 1
		g.replayPaused = true
		g.frozen = true
		return
	}
	g.frozen = !alive
	if !alive || g.w.state != stateBattle {
		g.replayPaused = true
	}
}

// updateReplayInput consumes only playback controls. Battle input is taken
// from the immutable recording and never from the current keyboard state.
func (g *nightGame) updateReplayInput(in *game.Input, focused bool) {
	if !focused {
		g.replayPaused = true
		g.frozen = true
		return
	}
	if in.Pressed(ui.KeyEscape) {
		g.stopReplay()
		return
	}
	if in.Pressed(ui.KeyR) {
		g.restartReplay()
		return
	}
	if in.Pressed(ui.KeyP) || in.Pressed(ui.KeySpace) {
		g.replayPaused = !g.replayPaused
		g.frozen = true
		return
	}
	if g.replayPaused && in.Pressed(ui.KeyRight) {
		g.replayPaused = false
		g.stepReplay()
		g.replayPaused = true
		return
	}
	if g.replayPaused {
		g.frozen = true
		return
	}
	g.stepReplay()
}

func (g *nightGame) finishReplayPresentation() {
	g.ui.target = g.targetAtPointer()
	g.ui.motionReduced = g.prefs.ReducedMotion
	g.ui.advance(g.w, g.w.state == stateBattle && (g.w.paused || g.replayPaused), false)
	if g.snd != nil {
		g.snd.setEventPan(g.w.eventPanAverage())
		g.snd.setVolumeScale(g.prefs.SFXVolume * g.prefs.MasterVolume)
		g.snd.music.setVolumeScale(g.prefs.BGMVolume * g.prefs.MasterVolume)
		g.snd.play(g.w.events, g.muted)
		g.snd.music.apply(musicCueFor(g.w, true), g.muted)
	}
	g.w.events = g.w.events[:0]
}

func replayClock(seconds float64) string {
	seconds = max(0, seconds)
	total := int(seconds)
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

func (g *nightGame) drawReplayOverlay(pt *ui.Painter) {
	if !g.replayActive || g.replayCapture == nil {
		return
	}
	mode := "本关回放"
	if g.replayCapture.start.arcadeMode == arcadeTraining {
		mode = "训练回放"
	} else if g.replayCapture.start.arcadeMode == arcadeBossRush {
		mode = "连战回放"
	} else if g.replayCapture.start.arcadeMode == arcadeEndless {
		mode = "无尽回放"
	}
	progress := float64(g.replayCursor) * stepTime
	duration := g.replayCapture.duration()
	status := "播放中"
	if g.replayPaused {
		switch {
		case g.replayMismatch >= 0:
			status = "复现校验失败"
		case g.replayCursor >= len(g.replayCapture.inputs):
			status = "回放结束"
		default:
			status = "已暂停"
		}
	}

	bar := boxRect{x: 238, y: 651, w: 804, h: 58}
	drawPanel(pt, bar, 6, panelRaised, cGold, 0)
	drawInlays(pt, bar, uiLamp.Alpha(.68))
	pt.Fill(ur(bar.x+22, bar.y+49, bar.w-44, 3), uiInkLine.Alpha(.42), 1)
	if duration > 0 && progress > 0 {
		pt.Fill(ur(bar.x+22, bar.y+49, (bar.w-44)*clamp01(progress/duration), 3), uiLamp, 1)
	}
	textLeftMid(pt, bar.x+26, bar.y+15, ui.Span{
		Text: mode + " · " + status, Size: 14, Weight: 800, Color: cGold, Font: fontSans,
	}, false)
	textRightMid(pt, bar.x+bar.w-26, bar.y+15, ui.Span{
		Text: replayClock(progress) + " / " + replayClock(duration), Size: 13, Weight: 700, Color: uiPaperDim, Font: fontSans,
	})
	hint := "P / Space 播放或暂停 · R 重播 · → 单步 · Esc 退出"
	if g.replayCapture.truncated {
		hint += " · 已到时长上限"
	}
	labelMid(pt, bar.x+bar.w/2, bar.y+34, ui.Span{Text: hint, Size: 13, Weight: 500, Color: uiPaperFade, Font: fontSans})

	if !g.replayPaused {
		return
	}
	panel := boxRect{x: 410, y: 264, w: 460, h: 126}
	drawPanel(pt, panel, 18, panelGlass, uiSpirit, 0)
	title := "回放已暂停"
	color := uiSpirit
	if g.replayMismatch >= 0 {
		title = "回放复现失败"
		color = uiDanger
	} else if g.replayCursor >= len(g.replayCapture.inputs) {
		title = "回放结束"
		color = cGold
	}
	labelMid(pt, panel.x+panel.w/2, panel.y+35, ui.Span{Text: title, Size: 26, Weight: 800, Color: color, Font: fontSerif})
	detail := "P / Space 继续 · R 从头播放 · Esc 返回原画面"
	if g.replayMismatch >= 0 {
		detail = fmt.Sprintf("第 %d 步状态与录制不一致 · R 重新校验 · Esc 退出", g.replayMismatch+1)
	}
	labelMid(pt, panel.x+panel.w/2, panel.y+78, ui.Span{Text: detail, Size: 13, Weight: 600, Color: uiPaperDim, Font: fontSans})
}
