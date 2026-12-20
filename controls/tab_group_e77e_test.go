package controls

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestTabGroupPagedArrowsRequireGroupFocus(t *testing.T) {
	g := NewTabGroupWithPages([]TabPage{{Label: "One", Content: NewListBox()}, {Label: "Two", Content: NewListBox()}}, nil)
	g.SetBounds(0, 0, 40, 12)
	g.Focus(false)
	if g.HandleNavigation(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)) || g.Active != 0 {
		t.Fatalf("unfocused paged group consumed Right: active=%d", g.Active)
	}
	g.Focus(true)
	if g.ContentFocused() {
		t.Fatal("Focus(true) put focus in content; expected strip focus")
	}
	if !g.HandleNavigation(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)) || g.Active != 1 {
		t.Fatalf("focused paged group ignored Right: active=%d", g.Active)
	}
}

// HandleKey is the host routing the key to the group as its target, so the
// paged strip switches tabs even when the group's own Focus flag is off.
func TestTabGroupPagedHandleKeySwitchesTabsWithoutFocusFlag(t *testing.T) {
	g := NewTabGroupWithPages([]TabPage{{Label: "One", Content: NewListBox()}, {Label: "Two", Content: NewListBox()}}, nil)
	g.SetBounds(0, 0, 40, 12)
	g.Focus(false)
	g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone))
	if g.Active != 1 {
		t.Fatalf("HandleKey(Right) on unfocused paged group: active=%d, want 1", g.Active)
	}
}
