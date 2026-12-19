package core

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestIsContextMenuKey(t *testing.T) {
	for _, tc := range []struct {
		name string
		ev   *tcell.EventKey
		want bool
	}{
		{"menu", tcell.NewEventKey(tcell.KeyMenu, "", tcell.ModNone), true},
		{"shift+f10", tcell.NewEventKey(tcell.KeyF10, "", tcell.ModShift), true},
		{"ctrl+space", tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModCtrl), true},
		{"f10", tcell.NewEventKey(tcell.KeyF10, "", tcell.ModNone), false},
		{"space", tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModNone), false},
	} {
		if got := IsContextMenuKey(tc.ev); got != tc.want {
			t.Errorf("%s: IsContextMenuKey = %v, want %v", tc.name, got, tc.want)
		}
	}
}
