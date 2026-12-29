package main

import "github.com/egoist/mygo/ui"

// Key mapping bridge between pure-logic integer key codes in profileSettings
// and Mygo's ui.Key enum (profile.go never imports Mygo).

var defaultBindKeys = [bindActionCount]ui.Key{
	ui.KeyJ,     // bindAttack
	ui.KeySpace, // bindDash
	ui.KeyK,     // bindBurst
	ui.KeyW,     // bindMoveUp
	ui.KeyS,     // bindMoveDown
	ui.KeyA,     // bindMoveLeft
	ui.KeyD,     // bindMoveRight
}

var bindActionNames = [bindActionCount]string{
	"主武", "闪步", "绝技", "上移", "下移", "左移", "右移",
}

type keyLabel struct {
	key   ui.Key
	label string
}

// rebindCandidates lists all keys allowed as custom gameplay bindings, with
// their UI labels. Letters/digits are layout-relative ui.Key values.
var rebindCandidates = buildRebindCandidates()

func buildRebindCandidates() []keyLabel {
	letters := []keyLabel{
		{ui.KeyA, "A"}, {ui.KeyB, "B"}, {ui.KeyC, "C"}, {ui.KeyD, "D"}, {ui.KeyE, "E"},
		{ui.KeyF, "F"}, {ui.KeyG, "G"}, {ui.KeyH, "H"}, {ui.KeyI, "I"}, {ui.KeyJ, "J"},
		{ui.KeyK, "K"}, {ui.KeyL, "L"}, {ui.KeyM, "M"}, {ui.KeyN, "N"}, {ui.KeyO, "O"},
		{ui.KeyP, "P"}, {ui.KeyQ, "Q"}, {ui.KeyR, "R"}, {ui.KeyS, "S"}, {ui.KeyT, "T"},
		{ui.KeyU, "U"}, {ui.KeyV, "V"}, {ui.KeyW, "W"}, {ui.KeyX, "X"}, {ui.KeyY, "Y"},
		{ui.KeyZ, "Z"},
	}
	digits := []keyLabel{
		{ui.Key0, "0"}, {ui.Key1, "1"}, {ui.Key2, "2"}, {ui.Key3, "3"}, {ui.Key4, "4"},
		{ui.Key5, "5"}, {ui.Key6, "6"}, {ui.Key7, "7"}, {ui.Key8, "8"}, {ui.Key9, "9"},
	}
	extra := []keyLabel{
		{ui.KeySpace, "Space"},
		{ui.KeyUp, "↑"}, {ui.KeyDown, "↓"}, {ui.KeyLeft, "←"}, {ui.KeyRight, "→"},
		{ui.KeyMinus, "-"}, {ui.KeyEqual, "="}, {ui.KeyComma, ","}, {ui.KeyPeriod, "."},
		{ui.KeySlash, "/"}, {ui.KeySemicolon, ";"},
	}
	out := make([]keyLabel, 0, len(letters)+len(digits)+len(extra))
	out = append(out, letters...)
	out = append(out, digits...)
	out = append(out, extra...)
	return out
}

// isReservedUIKey excludes keys bound to global/menu controls (pause Esc/P,
// confirm Enter, mute M, reduced-flash F, settings O, records L, fullscreen
// F11) so rebinding an attack can never simultaneously mute or pause the game.
func isReservedUIKey(k ui.Key) bool {
	switch k {
	case ui.KeyEscape, ui.KeyP, ui.KeyEnter, ui.KeyM, ui.KeyF, ui.KeyO, ui.KeyL, ui.KeyF11:
		return true
	}
	return false
}

func keyLabelOf(k ui.Key) string {
	for _, c := range rebindCandidates {
		if c.key == k {
			return c.label
		}
	}
	return "?"
}

func (g *nightGame) bindKey(action int) ui.Key {
	if action < 0 || action >= bindActionCount {
		return ui.KeyUnknown
	}
	if code := g.prefs.Binds[action]; code > 0 && code < 65536 {
		return ui.Key(code)
	}
	return defaultBindKeys[action]
}

func (g *nightGame) bindLabel(action int) string {
	return keyLabelOf(g.bindKey(action))
}

// List movement keys in the conventional WASD order. Separate multi-character
// labels so a rebound Space doesn't run into the neighbouring key names.
func (g *nightGame) movementKeys() string {
	up, left := g.bindLabel(bindMoveUp), g.bindLabel(bindMoveLeft)
	down, right := g.bindLabel(bindMoveDown), g.bindLabel(bindMoveRight)
	if len(up)+len(left)+len(down)+len(right) == 4 {
		return up + left + down + right
	}
	return up + " " + left + " " + down + " " + right
}

func (g *nightGame) attackHint() string { return g.bindLabel(bindAttack) + " / 左键" }
func (g *nightGame) burstHint() string  { return g.bindLabel(bindBurst) + " / 右键" }
