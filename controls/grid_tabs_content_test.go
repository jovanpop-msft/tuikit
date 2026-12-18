package controls_test

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/propsheet"
	"github.com/radix29/tuikit/tuikittest"
)

func TestGridTabsBorrowsRealFormAlongsideItsOwnedGrid(t *testing.T) {
	form := propsheet.NewForm(propsheet.Static("Identity", "original"))
	form.SetAutoLabelWidth(true)
	group := controls.NewGridTabs([]controls.GridTab{
		{Label: "General", Content: form}, {Label: "Members"},
	}, controls.GridTabsOptions{})
	group.SetBounds(2, 1, 70, 18)
	group.Focus(true)
	group.FocusContent(true)
	screen := tuikittest.NewScreen(80, 24)
	group.Draw(screen)
	if group.Grid(0) != nil || group.ActiveContent() != form ||
		form.Bounds() != group.Rects().Content || !form.Focused() {
		t.Fatal("the borrowed form was replaced by a hidden grid or lost native hosting")
	}
	if _, _, found := screen.Find("original"); !found {
		t.Fatal("the actual property form was not rendered")
	}
	grid := group.Grid(1)
	grid.SetView(controls.GridData{Columns: []string{"Name"},
		Rows: controls.SliceRowSource{{"member-one"}, {"member-two"}}})
	group.SetActiveIndex(1)
	if group.ActiveContent() != grid || form.Focused() {
		t.Fatal("switching pages did not transfer focus to the actual grid")
	}
	group.SetActiveIndex(0)
	group.FocusContent(true)
	group.Draw(screen)
	r := form.Bounds()
	group.HandleMouse(tuikittest.Press(r.X+1, r.Y))
	group.InvalidatePage(0, "stale")
	form.SetRows(propsheet.Static("Identity", "replacement"), propsheet.Static("Other", "next"))
	group.Draw(screen)
	group.HandleMouse(tuikittest.Press(r.X+1, r.Y+1))
	if text, _ := form.CopyText(); text != "replacement" {
		t.Fatal("held input selected a property from the replacement source")
	}
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	group.HandleMouse(tuikittest.Press(r.X+1, r.Y+1))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if text, _ := form.CopyText(); text != "next" {
		t.Fatal("fresh input could not select the new form row")
	}
	group.SetPages(nil)
	if form.Focused() || group.ActiveContent() != nil {
		t.Fatal("replacing pages left the borrowed form live")
	}
}
