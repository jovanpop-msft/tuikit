package core

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

type focusGroupChild struct {
	focused, consumes, reverse bool
}

func (c *focusGroupChild) Focus(on bool)                  { c.focused = on }
func (c *focusGroupChild) Focused() bool                  { return c.focused }
func (c *focusGroupChild) HandleKey(*tcell.EventKey) bool { return c.consumes }
func (c *focusGroupChild) FocusEntry(reverse bool)        { c.reverse = reverse }

func TestFocusGroupTraversalEligibilityAndChildPriority(t *testing.T) {
	first, hidden, last := new(focusGroupChild), new(focusGroupChild), new(focusGroupChild)
	visible := false
	var g FocusGroup[string]
	g.SetStops(
		FocusStop[string]{ID: "first", Control: first},
		FocusStop[string]{ID: "hidden", Control: hidden, Available: func() bool { return visible }},
		FocusStop[string]{ID: "last", Control: last},
	)
	g.Focus(true)
	next := tcell.NewEventKey(tcell.KeyTab, "", 0)
	back := tcell.NewEventKeyEx(tcell.KeyTab, "", tcell.ModShift, true, 0, 1)
	first.consumes = true
	if !g.HandleKey(next) || g.Selected() != "first" {
		t.Fatal("group stole traversal consumed by the actual child")
	}
	first.consumes = false
	if !g.HandleKey(next) || g.Selected() != "last" || first.Focused() || !last.Focused() {
		t.Fatal("forward traversal did not skip the unavailable child")
	}
	if g.HandleKey(next) || g.Selected() != "first" {
		t.Fatal("forward boundary did not leave and prepare the next entry")
	}
	if g.HandleKey(back) || g.Selected() != "last" || !last.reverse {
		t.Fatal("reverse boundary did not leave and enter the last child in reverse")
	}
	visible = true
	if !g.HandleKey(back) || !hidden.Focused() || last.Focused() {
		t.Fatal("newly available child was not part of traversal")
	}
	visible = false
	g.Sync()
	if !first.Focused() || hidden.Focused() {
		t.Fatal("hidden focused child retained keyboard focus")
	}
	g.Wrap = true
	g.FocusEntry(true)
	if !g.HandleKey(next) || !first.Focused() {
		t.Fatal("explicit wrapping left the group")
	}
	g.Focus(false)
	if first.Focused() || hidden.Focused() || last.Focused() {
		t.Fatal("blur waited for a draw to update child focus")
	}
}

func TestFocusGroupRebindingAndOuterChords(t *testing.T) {
	first, other := new(focusGroupChild), new(focusGroupChild)
	var g FocusGroup[int]
	g.SetStops(FocusStop[int]{ID: 1, Control: first})
	g.Focus(true)
	if g.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", tcell.ModCtrl)) || !first.Focused() {
		t.Fatal("group took the host's Ctrl+Tab chord")
	}

	g.SetStops(FocusStop[int]{ID: 1, Control: other})
	if first.Focused() || !other.Focused() {
		t.Fatal("rebinding left the retired child focused")
	}
	g.SetStops()
	if other.Focused() || g.Child() != nil || g.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) {
		t.Fatal("empty group retained a focus target or consumed traversal")
	}
}

type boundedFocusGroupChild struct {
	focusGroupChild
	rect Rect
}

func (c *boundedFocusGroupChild) Bounds() Rect { return c.rect }

func TestFocusGroupSkipsChildrenWithoutGeometry(t *testing.T) {
	first := &boundedFocusGroupChild{rect: Rect{W: 10, H: 4}}
	last := &boundedFocusGroupChild{rect: Rect{W: 10, H: 4}}
	var g FocusGroup[int]
	g.SetStops(FocusStop[int]{ID: 1, Control: first}, FocusStop[int]{ID: 2, Control: last})
	g.Focus(true)
	g.Select(2)
	last.rect.H = 0
	g.Sync()
	if g.Child() != first || !first.Focused() || last.Focused() {
		t.Fatal("a hidden child retained focus instead of the visible first stop")
	}
	first.rect.W = 0
	g.Sync()
	if g.Child() != nil || first.Focused() ||
		g.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) {
		t.Fatal("an empty layout retained an invisible focus target")
	}
	last.rect.H = 4
	g.Sync()
	if g.Child() != last || !last.Focused() {
		t.Fatal("restoring geometry did not restore actual child focus")
	}
}

type focusOverlayChild struct {
	focusGroupChild
	open bool
	keys int
}

func (c *focusOverlayChild) OverlayActive() bool { return c.open }
func (c *focusOverlayChild) HandleKey(*tcell.EventKey) bool {
	c.keys++
	c.open = false
	return true
}

func TestFocusGroupPopupPrecedesSelectedChildAndTraversal(t *testing.T) {
	first := new(focusGroupChild)
	popup := &focusOverlayChild{open: true}
	var g FocusGroup[int]
	g.SetStops(FocusStop[int]{ID: 1, Control: first},
		FocusStop[int]{ID: 2, Control: popup})
	g.Focus(true)
	if !g.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) ||
		popup.keys != 1 || g.Selected() != 1 {
		t.Fatal("Tab traversed beneath the bound child's open popup")
	}
	if !g.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) || g.Selected() != 2 {
		t.Fatal("normal traversal did not recover after the popup closed")
	}
}
