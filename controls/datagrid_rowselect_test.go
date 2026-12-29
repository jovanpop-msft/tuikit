package controls

import (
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
