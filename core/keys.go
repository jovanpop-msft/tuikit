package core

import (
	"unicode"

	"github.com/gdamore/tcell/v3"
)

// TabDirection recognizes plain traversal in legacy and advanced key reporting.
// Ctrl/Alt chords remain available to the enclosing host.
func TabDirection(ev *tcell.EventKey) int {
	if ev.Modifiers()&^tcell.ModShift != 0 {
		return 0
	}
	if ev.Key() == tcell.KeyBacktab || ev.Key() == tcell.KeyTab && ev.Modifiers()&tcell.ModShift != 0 {
		return -1
	}
	if ev.Key() == tcell.KeyTab {
		return 1
	}
	return 0
}

// NormalizeKey folds a Ctrl-modified letter back to KeyCtrlA..KeyCtrlZ,
// keeping other modifiers. Every tuikit widget that binds Ctrl+letter calls it
// at the top of its HandleKey; a host that matches Ctrl+letter keys itself
// should call it once on each key before dispatching.
//
// tcell folds only when Ctrl is the sole modifier, so Ctrl+Shift+<letter>
// arrives as KeyRune with ModCtrl|ModShift and matches no binding. Under
// tcell.OptAdvancedKeys(true) even a plain Ctrl+<letter> arrives that way.
// Kitty sends the base rune ('o'), xterm's modifyOtherKeys the shifted one
// ('O'), hence ToLower. Without this, Ctrl+Shift chords are dead on exactly
// the terminals that can encode them, and every Ctrl shortcut is dead under
// advanced key reporting, with no error to point at the cause.
//
// It is idempotent (a KeyCtrlA..KeyCtrlZ event comes back as is) and allocates
// only when it folds.
func NormalizeKey(ev *tcell.EventKey) *tcell.EventKey {
	// Ctrl+Shift only: Ctrl+Alt is AltGr on many layouts and must stay text.
	if ev.Key() != tcell.KeyRune || ev.Modifiers()&^tcell.ModShift != tcell.ModCtrl {
		return ev
	}
	str := []rune(ev.Str())
	if len(str) != 1 {
		return ev
	}
	r := unicode.ToLower(str[0])
	if r < 'a' || r > 'z' {
		return ev
	}
	return tcell.NewEventKey(tcell.KeyCtrlA+tcell.Key(r-'a'), "", ev.Modifiers())
}

// IsCtrlEnter reports whether ev is Ctrl+Enter in either encoding a terminal
// can deliver. A modern keyboard protocol (kitty, xterm's modifyOtherKeys)
// reports KeyEnter with ModCtrl; every other terminal (xfce4-terminal and the
// VTE family among them) sends a bare LF, 0x0A, which tcell decodes as
// KeyCtrlJ (plain Enter being CR, 0x0D). A host that matches only the first
// finds Ctrl+Enter dead on an ordinary terminal, with no error to point at
// the cause.
//
// The price is that Ctrl+J reads as Ctrl+Enter, so a host binding both must
// test Ctrl+J first. That is also why this is not folded into NormalizeKey:
// rewriting every KeyCtrlJ would break hosts that bind Ctrl+J.
func IsCtrlEnter(ev *tcell.EventKey) bool {
	if ev.Key() == tcell.KeyCtrlJ {
		return true
	}
	return ev.Key() == tcell.KeyEnter && ev.Modifiers()&tcell.ModCtrl != 0
}
