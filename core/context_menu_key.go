package core

import "github.com/gdamore/tcell/v3"

// IsContextMenuKey reports whether ev opens the context menu of what is
// selected: the Menu key, Shift+F10 or Ctrl+Space. Every control and host
// with a keyboard context menu accepts all three.
func IsContextMenuKey(ev *tcell.EventKey) bool {
	switch {
	case ev.Key() == tcell.KeyMenu:
		return true
	case ev.Key() == tcell.KeyF10:
		return ev.Modifiers()&tcell.ModShift != 0
	}
	return ev.Modifiers()&tcell.ModCtrl != 0 && EvRune(ev) == ' '
}
