package controls

import (
	"strconv"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

func newRowSelectGrid() *DataGrid {
	g := NewDataGrid()
	g.SetBounds(0, 0, 40, 10)
	g.SetData([]string{"name", "ms"}, [][]string{{"CPU", "10"}, {"Lock", "20"}, {"Latch", "30"}})
	g.SetCellCursor(true)
	g.SetRowSelect(true)
	g.Focus(true)
	return g
}

func gridEvent(g *DataGrid, x, row int, b tcell.ButtonMask, mods tcell.ModMask) {
	g.HandleMouse(tcell.NewEventMouse(x, 2+row, b, mods))
}

func clickGrid(g *DataGrid, x, row int, mods tcell.ModMask) {
	gridEvent(g, x, row, tcell.Button1, mods)
	gridEvent(g, x, row, tcell.ButtonNone, 0)
}

func TestRowSelectHighlightsAndCopiesTheWholeRow(t *testing.T) {
	g := newRowSelectGrid()
	msX := g.colWidths[0] + 2
	clickGrid(g, msX, 1, 0)
	if got := g.SelectedCellsText(); got != "Lock\t20" {
		t.Errorf("Copy takes %q, want the row", got)
	}
	s := core.NewBuffer(40, 10)
	g.Draw(s)
	want := theme.StyleGridSelected().GetBackground()
	for _, x := range []int{1, msX} {
		if _, st, _ := s.Get(x, 3); st.GetBackground() != want {
			t.Errorf("column %d of the selected row is not highlighted", x)
		}
		if _, st, _ := s.Get(x, 4); st.GetBackground() == want {
			t.Errorf("column %d of the next row is highlighted", x)
		}
	}
	// The menu still acts on the cell under the pointer.
	var shown string
	g.OnShowValue = func(_ int, column, _ string) bool { shown = column; return true }
	gridEvent(g, 1, 1, tcell.Button2, 0)
	gridEvent(g, 1, 1, tcell.ButtonNone, 0)
	if !g.OverlayActive() {
		t.Fatal("right-click opened no menu")
	}
	g.DismissOverlay()
	g.ShowValue()
	if shown != "name" {
		t.Errorf("Show Value opens %q, want the right-clicked cell's column", shown)
	}
}

func TestRowSelectArrowsScrollColumns(t *testing.T) {
	g := newRowSelectGrid()
	if !g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0)) || g.ScrollCol() != 1 {
		t.Fatalf("Right scrolled to column %d, want 1", g.ScrollCol())
	}
	g.SetView(g.Data())
	if _, col := g.CursorCell(); col != 0 {
		t.Errorf("Right moved the cell cursor to %d", col)
	}
}

func TestSelectedRowClickReportsOnlyAnotherPlainClick(t *testing.T) {
	g := newRowSelectGrid()
	var got []int
	g.OnSelectedRowClick = func(row int) { got = append(got, row) }
	clickGrid(g, 2, 1, 0) // selects
	if len(got) != 0 {
		t.Fatalf("the selecting click fired %v", got)
	}
	gridEvent(g, 2, 1, tcell.Button1, 0)
	gridEvent(g, 3, 1, tcell.Button1, 0) // a resend while held
	gridEvent(g, 3, 1, tcell.ButtonNone, 0)
	if len(got) != 1 || got[0] != 1 {
		t.Fatalf("fired %v, want once for row 1", got)
	}
	clickGrid(g, 2, 1, tcell.ModCtrl)
	g.ClearMarkedRows()
	g.HandleMouse(tcell.NewEventMouse(2, 0, tcell.Button1, 0)) // the header
	g.HandleMouse(tcell.NewEventMouse(2, 0, tcell.ButtonNone, 0))
	clickGrid(g, 2, 7, 0) // below the rows
	gridEvent(g, 2, 1, tcell.Button2, 0)
	if len(got) != 1 {
		t.Fatalf("fired %v on something other than a plain click on the row", got)
	}
}

func TestCellTooltipShown(t *testing.T) {
	g := newRowSelectGrid()
	g.SetCellTooltips(true)
	g.SetMaxCellWidth(6)
	g.SetData([]string{"sql"}, [][]string{{"SELECT 1 FROM long_name"}, {"a"}})
	for row, want := range []bool{true, false} {
		gridEvent(g, 2, row, tcell.ButtonNone, 0)
		if g.CellTooltipShown() != want {
			t.Errorf("row %d: shown = %v, want %v", row, !want, want)
		}
	}
}

// The press may be a drag: a host that moves the selection from the callback
// had the rest of the drag select from there to the pointer.
func TestSelectedRowClickWaitsForTheRelease(t *testing.T) {
	g := newRowSelectGrid()
	fired := 0
	g.OnSelectedRowClick = func(int) { fired++; g.SetSelectedRow(0) }
	clickGrid(g, 2, 2, 0)
	msX := g.colWidths[0] + 2
	gridEvent(g, 2, 2, tcell.Button1, 0)
	gridEvent(g, msX, 2, tcell.Button1, 0) // the pointer slips along the row
	if fired != 0 {
		t.Fatal("fired on the press")
	}
	gridEvent(g, msX, 2, tcell.ButtonNone, 0)
	if fired != 1 || g.SelectedRow() != 0 || g.SelectedRowCount() != 1 {
		t.Fatalf("fired %d times, %d rows from %d selected; want once and row 0", fired, g.SelectedRowCount(), g.SelectedRow())
	}
	clickGrid(g, 2, 2, 0)
	gridEvent(g, 2, 2, tcell.Button1, 0)
	gridEvent(g, 2, 1, tcell.Button1, 0)
	if g.SelectedRowCount() != 2 {
		t.Fatalf("a drag from the selected row selects %d rows, want 2", g.SelectedRowCount())
	}
	gridEvent(g, 2, 2, tcell.Button1, 0) // and back
	gridEvent(g, 2, 2, tcell.ButtonNone, 0)
	if fired != 1 {
		t.Fatal("a drag was reported as a click")
	}
}

func TestRowSelectShowsValueAfterASlipAlongTheRow(t *testing.T) {
	g := newRowSelectGrid()
	gridEvent(g, 2, 1, tcell.Button1, 0)
	gridEvent(g, g.colWidths[0]+2, 1, tcell.Button1, 0)
	gridEvent(g, g.colWidths[0]+2, 1, tcell.ButtonNone, 0)
	if items := g.cellContextMenuItems(); len(items) == 0 || items[0].Label != Strings.ShowValue {
		t.Fatalf("one selected row offers %+v, want Show Value", items)
	}
}

// A live grid refreshed under a user who scrolled away from the cursor stays
// put; one whose cursor is in view follows its row.
func TestSetViewKeepsAScrolledAwayView(t *testing.T) {
	for _, rowSelect := range []bool{true, false} {
		g := NewDataGrid()
		g.SetBounds(0, 0, 20, 8)
		g.SetCellCursor(true)
		g.SetRowSelect(rowSelect)
		view := func(first int) GridData {
			rows := make(SliceRowSource, 30)
			for i := range rows {
				rows[i] = []string{strconv.Itoa((first + i) % 30), "some wide value", "another wide value", "x"}
			}
			return GridData{Columns: []string{"id", "a", "b", "c"}, Rows: rows, RowKey: func(i int) any { return rows[i][0] }}
		}
		g.SetView(view(0))
		for range 3 {
			g.HandleMouse(tcell.NewEventMouse(2, 3, tcell.WheelDown, 0))
			g.HandleMouse(tcell.NewEventMouse(2, 3, tcell.WheelRight, 0))
		}
		row, col := g.ScrollRow(), g.ScrollCol()
		if row == 0 || col == 0 {
			t.Fatalf("the wheel scrolled to %d,%d", row, col)
		}
		g.SetView(view(29))
		if g.ScrollRow() != row || g.ScrollCol() != col || g.SelectedRow() != 1 {
			t.Errorf("rowSelect %v: a refresh moved the view from %d,%d to %d,%d, cursor on %d", rowSelect, row, col, g.ScrollRow(), g.ScrollCol(), g.SelectedRow())
		}
		g.SetSelectedCell(0, 0)
		g.SetView(view(15))
		if r := g.SelectedRow(); r != 14 || r < g.ScrollRow() || r >= g.ScrollRow()+g.dataRows() {
			t.Errorf("rowSelect %v: a cursor in view was not followed to row %d (view from %d)", rowSelect, r, g.ScrollRow())
		}
	}
}

// The cursor may be scrolled out of view, by more than the screen: the menu key
// still opens the menu on the grid.
func TestMenuKeyOpensOnTheGridWithTheCursorOutOfView(t *testing.T) {
	g := newRowSelectGrid()
	rows := make([][]string, 100)
	for i := range rows {
		rows[i] = []string{"name", strconv.Itoa(i), "a much wider value than that", "x"}
	}
	g.SetData([]string{"name", "ms", "wide", "last"}, rows)
	for _, at := range []struct{ row, col, scrollRow, scrollCol int }{{0, 0, 60, 2}, {90, 3, 0, 0}} {
		g.SetSelectedCell(at.row, at.col)
		g.SetScroll(at.scrollRow, at.scrollCol)
		if x, y := g.selectionScreenPos(); !g.Bounds().Contains(x, y) {
			t.Errorf("cursor on row %d, view from %d: the menu opens at %d,%d", at.row, at.scrollRow, x, y)
		}
	}
}
