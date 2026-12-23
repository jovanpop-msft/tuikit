package controls

import (
	"testing"

	"github.com/radix29/tuikit/tuikittest"
)

func TestContextMenuShowingIdentifiesOneShow(t *testing.T) {
	var cm ContextMenu
	if cm.Showing() != 0 {
		t.Fatal("a menu never shown has a showing")
	}
	items := []MenuItem{{Label: "A"}, {Label: "B"}}
	cm.Show(30, 9, items)
	first := cm.Showing()
	if first == 0 {
		t.Fatal("an open menu has no showing")
	}
	cm.DrawOverlay(tuikittest.NewScreen(32, 10)) // clamps, so the layout moves
	if cm.Showing() != first {
		t.Error("a redraw changed the showing")
	}
	cm.Show(1, 1, items)
	second := cm.Showing()
	if second == first {
		t.Error("a replacement kept the old showing")
	}
	cm.Hide()
	if cm.Showing() != 0 {
		t.Error("a closed menu has a showing")
	}
	cm.Show(1, 1, items)
	if got := cm.Showing(); got == first || got == second {
		t.Error("reopening reused an earlier showing")
	}
}
