package propsheet

import (
	"errors"
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
)

func TestFilterGridSelectionFilteringAndReplacement(t *testing.T) {
	type item struct{ kind, name string }
	first, second := item{"table", "same"}, item{"view", "same"}
	var shown item
	var present bool
	var calls int
	f := NewFilterGrid(FilterGridSpec[item]{
		Headers: []string{"Name", "Kind"}, Height: 6, FilterLabel: "Filter", FilterWidth: 20,
		Match: func(it item, term string) bool { return core.MatchesAny(term, it.name, it.kind) },
		Cells: func(it item) []string { return []string{it.name, it.kind} },
		Show:  func(it item, ok bool) { shown, present = it, ok; calls++ },
	})
	f.SetItems([]item{first, second})
	if !present || shown != first {
		t.Fatal("initial selection not bound")
	}
	f.Grid.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	if shown != second {
		t.Fatal("navigation confused repeated labels with typed identity")
	}
	f.SetItems([]item{second, first})
	if selected, ok := f.Selected(); !ok || selected != second || f.Grid.SelectedRow() != 0 {
		t.Fatal("source replacement lost selected identity")
	}
	before := calls
	f.Refresh()
	if calls != before {
		t.Fatal("cell refresh rebound dependent content")
	}
	f.Filter.Edit("table")
	if !present || shown != first || f.Grid.Row(0)[1] != "table" {
		t.Fatal("filter did not bind first visible typed item")
	}
	if f.Select(second) || shown != first {
		t.Fatal("hidden selection redirected dependent content")
	}
	f.Filter.Edit("missing")
	if present || f.Grid.Row(0) != nil {
		t.Fatal("empty filter retained dependent content")
	}
	f.SetItems([]item{second})
	if present || f.Grid.Row(0) != nil || f.Filter.Value() != "missing" {
		t.Fatal("replacement cleared the filter or revived hidden details")
	}
	f.Filter.Edit("")
	if !present || shown != second || f.Filter.Dirty() {
		t.Fatal("filter recovery failed or marked the form dirty")
	}
	f.SetItems(nil)
	if present {
		t.Fatal("empty replacement retained details")
	}
}

func TestFilterGridToggleUsesFilteredSourceAndKeepsView(t *testing.T) {
	type edit struct {
		name string
		on   bool
	}
	items := make([]*edit, 40)
	for i := range items {
		items[i] = &edit{name: fmt.Sprintf("record-%02d", i)}
	}
	f := NewFilterGrid(FilterGridSpec[*edit]{
		Headers: []string{"Name", "State"}, Height: 8, FilterLabel: "Filter", FilterWidth: 20,
		Match: func(e *edit, term string) bool { return core.MatchesAny(term, e.name) },
		Cells: func(e *edit) []string { return []string{e.name, fmt.Sprint(e.on)} },
	})
	f.BindCellToggle(1, func(e *edit) { e.on = !e.on })
	f.SetItems(items)
	f.Filter.Edit("record-2")
	f.Grid.SetBounds(0, 0, 45, 7)
	f.Grid.SetColumnWidth(0, 25)
	f.Grid.SetColumnWidth(1, 12)
	f.Grid.SetSelectedCell(7, 1)
	scroll := f.Grid.ScrollRow()
	if scroll == 0 {
		t.Fatal("fixture did not scroll")
	}
	f.Grid.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if !items[27].on || f.Grid.Row(7)[1] != "true" || f.Grid.ScrollRow() != scroll {
		t.Fatal("filtered activation edited the wrong item or moved the view")
	}
	if row, col := f.Grid.SelectedCell(); row != 7 || col != 1 {
		t.Fatal("activation moved the cell cursor")
	}
	if f.Grid.ColumnWidth(0) != 25 || f.Grid.ColumnWidth(1) != 12 {
		t.Fatal("activation discarded user widths")
	}
	for _, cell := range [][2]int{{7, 0}, {-1, 1}, {10, 1}} {
		f.Grid.OnActivateCell(cell[0], cell[1])
	}
	if !items[27].on {
		t.Fatal("invalid activation changed a record")
	}
	f.Grid.SetError(errors.New("unavailable"))
	f.Grid.OnActivateCell(0, 1)
	for i, item := range items {
		if item.on != (i == 27) {
			t.Fatal("error placeholder activated a real item")
		}
	}
}

func TestFilterGridAcceptsNativeSortedSelection(t *testing.T) {
	var shown string
	f := NewFilterGrid(FilterGridSpec[string]{
		Headers: []string{"Name"}, Height: 6,
		Match: func(item, term string) bool { return core.MatchesAny(term, item) },
		Cells: func(item string) []string { return []string{item} },
		Show:  func(item string, _ bool) { shown = item },
	})
	f.SetItems([]string{"Beta", "Alpha"})
	f.Grid.SetSort(controls.GridSort{Column: "Name"})
	f.Grid.SetView(controls.GridData{
		Columns: []string{"Name"}, Rows: controls.SliceRowSource{{"Beta"}, {"Alpha"}}, Sortable: true,
	})
	f.Grid.OnSelectRow(0)
	if shown != "Alpha" {
		t.Fatal("sorted selection used displayed index as source identity")
	}
	if !f.Select("Beta") || shown != "Beta" {
		t.Fatal("typed selection did not resolve native displayed order")
	}
}

func TestFilterGridInitialShowMayReplaceTheSameSource(t *testing.T) {
	var grid *FilterGrid[string]
	calls := 0
	grid = NewFilterGrid(FilterGridSpec[string]{
		Headers: []string{"Name"}, Height: 6,
		Match: func(item, term string) bool { return core.MatchesAny(term, item) },
		Cells: func(item string) []string { return []string{item} },
		Show: func(string, bool) {
			calls++
			if calls == 1 {
				grid.SetItems([]string{"Alpha", "Beta"})
			}
		},
	})
	grid.SetItems([]string{"Alpha", "Beta"})
	if item, ok := grid.Selected(); !ok || item != "Alpha" || calls != 1 {
		t.Fatal("initial callback reentry rebound unchanged dependent content")
	}
}

// A refresh and a replacement that keep the selected item leave the list
// scrolled where it was, sideways too: without a cell cursor both once went
// back to the first column.
func TestFilterGridKeepsColumnScroll(t *testing.T) {
	items := make([]string, 40)
	for i := range items {
		items[i] = fmt.Sprintf("record-%02d", i)
	}
	for _, cellCursor := range []bool{false, true} {
		t.Run(fmt.Sprintf("cellCursor=%v", cellCursor), func(t *testing.T) {
			f := NewFilterGrid(FilterGridSpec[string]{
				Headers: []string{"A", "B", "C", "D"}, Height: 8,
				Match: func(s, term string) bool { return core.MatchesAny(term, s) },
				Cells: func(s string) []string { return []string{s, s, s, s} },
			})
			f.SetItems(items)
			f.Grid.SetBounds(0, 0, 20, 7)
			f.Grid.SetCellCursor(cellCursor)
			f.Grid.SetSelectedCell(20, 0)
			if cellCursor {
				f.Grid.SetSelectedCell(20, 2)
			}
			f.Grid.SetScroll(18, 2)
			check := func(what string) {
				t.Helper()
				if f.Grid.ScrollRow() != 18 || f.Grid.ScrollCol() != 2 || f.Grid.SelectedRow() != 20 {
					t.Errorf("after %s: scroll %d,%d row %d, want 18,2 row 20",
						what, f.Grid.ScrollRow(), f.Grid.ScrollCol(), f.Grid.SelectedRow())
				}
			}
			f.Refresh()
			check("Refresh")
			f.SetItems(items)
			check("SetItems")
		})
	}
}
