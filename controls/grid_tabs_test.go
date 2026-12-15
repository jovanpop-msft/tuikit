package controls

import (
	"errors"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

func TestGridTabsOwnsSourceReplacementDuringHeldInput(t *testing.T) {
	for _, action := range []string{"replace", "invalidate", "error", "sort", "header", "raw-source", "raw-error"} {
		t.Run(action, func(t *testing.T) {
			group := NewGridTabs([]GridTab{{Label: "General"}, {Label: "Roles"}}, GridTabsOptions{})
			group.SetBounds(0, 0, 70, 18)
			group.Focus(true)
			rows := make([][]string, 40)
			for i := range rows {
				rows[i] = []string{"same scope", string(rune('A' + i))}
			}
			data := GridData{Columns: []string{"Scope", "Name"}, Rows: SliceRowSource(rows),
				RowKey: func(i int) any { return rows[i][1] }, Sortable: true}
			group.Grid(0).SetView(data)
			grid := group.Grid(0)
			rect := grid.Bounds()
			if action != "header" {
				group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+2))
				grid.ShowText("Old", "snapshot")
			}
			switch action {
			case "replace":
				group.Grid(0).SetView(data)
			case "invalidate":
				group.InvalidatePage(0, "Stale")
			case "error":
				group.Grid(0).SetError(errors.New("unavailable"))
			case "sort":
				grid.SortByColumn(1)
			case "header":
				group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y))
			case "raw-source":
				grid.SetSource(data.Columns, data.Rows)
			case "raw-error":
				grid.SetError(errors.New("unavailable"))
			}
			if grid.OverlayActive() {
				t.Fatal("a source mutation retained its old overlay")
			}
			row, scroll := grid.SelectedRow(), grid.ScrollRow()
			group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+5))
			group.HandleMouse(tcell.NewEventMouse(rect.X+3, rect.Y+5, tcell.WheelDown, 0))
			if grid.SelectedRow() != row || grid.ScrollRow() != scroll {
				t.Fatal("held input reached changed source")
			}
			group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			if action != "error" && action != "raw-error" {
				group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+5))
				group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
				if grid.SelectedRow() != 3 {
					t.Fatal("fresh input remained blocked")
				}
			}
		})
	}
}

func TestGridTabsRetainsDirectGridsAndDetachesOldPages(t *testing.T) {
	copies := ""
	sortPage := -1
	group := NewGridTabs([]GridTab{{Label: "General"}, {Label: "Roles"}}, GridTabsOptions{
		OnCopyRequest: func(text string) { copies = text },
		OnSortChanged: func(page int, order GridSort) { sortPage = page },
	})
	group.SetBounds(0, 0, 70, 18)
	group.Focus(true)
	for page := range 2 {
		group.Grid(page).SetView(GridData{Columns: []string{"Name"}, Rows: SliceRowSource{{"Beta"}, {"Alpha"}}, Sortable: true})
	}
	first := group.Grid(0)
	first.OnCopyRequest("copied")
	first.SetSelectedRow(1)
	group.SetActiveIndex(1)
	group.Grid(1).SortByColumn(0)
	if copies != "copied" || sortPage != 1 || group.Grid(1).Row(0)[0] != "Alpha" {
		t.Fatal("shared handlers were not bound to each actual grid")
	}

	group.SetActiveIndex(0)
	if group.ActiveContent() != first || first.SelectedRow() != 1 {
		t.Fatal("page activation rebuilt its grid")
	}
	first.ShowText("Value", "retained")
	group.SetActiveIndex(1)
	if !first.OverlayActive() || group.OverlayActive() {
		t.Fatal("ordinary page switching changed overlay lifetime")
	}
	group.InvalidatePage(0, "Stale")
	if first.OverlayActive() || first.Status() != "Stale" {
		t.Fatal("inactive invalidation left a stale overlay")
	}
	first.ShowText("Value", "old owner")
	group.SetPages(nil)
	if first.Focused() || first.OverlayActive() || group.ActiveContent() != nil {
		t.Fatal("replacing pages left old controls live")
	}
}

func TestGridTabsOptionalHeaderOwnsTinyChrome(t *testing.T) {
	group := NewGridTabs([]GridTab{{Label: "General"}}, GridTabsOptions{
		Header: &HeaderBar{Left: "Account", Title: true},
	})
	for _, tc := range []struct{ height, header, tabs int }{
		{1, 1, 0}, {2, 1, 1}, {3, 2, 1}, {18, 2, 1},
	} {
		group.SetBounds(0, 0, 60, tc.height)
		screen := tuikittest.NewScreen(60, tc.height)
		group.Draw(screen)
		rects := group.Rects()
		if rects.Header.H != tc.header || rects.Tabs.H != tc.tabs ||
			!strings.Contains(screen.Row(0), "Account") || group.Grid(0).Bounds() != rects.Content {
			t.Fatalf("height %d: optional header lost title/tab/grid layout: %+v", tc.height, rects)
		}
	}
}

func TestGridTabsDetachedGridCannotCancelReplacementInput(t *testing.T) {
	group := NewGridTabs([]GridTab{{Label: "Old"}}, GridTabsOptions{})
	group.SetBounds(0, 0, 70, 18)
	old := group.Grid(0)
	group.SetPages([]GridTab{{Label: "New"}})
	group.Grid(0).SetView(GridData{Columns: []string{"Name"}, Rows: SliceRowSource{{"one"}, {"two"}, {"three"}}})
	grid := group.Grid(0)
	rect := grid.Bounds()
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+2))
	old.SetSource([]string{"Name"}, SliceRowSource{{"detached"}})
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+4))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if grid.SelectedRow() != 2 {
		t.Fatal("a detached grid cancelled the new page's drag")
	}
}
