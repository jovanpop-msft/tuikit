package controls

import (
	"strconv"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

// numberedRows is n rows of a 1-based id and a fixed name, built on demand.
type numberedRows int

func (n numberedRows) Len() int         { return int(n) }
func (numberedRows) Row(i int) []string { return []string{strconv.Itoa(i + 1), "name"} }

func newNumberedGrid(t *testing.T, w int) (*DataGrid, tcell.Screen) {
	t.Helper()
	s := tuikittest.NewScreen(w, 10)
	g := NewDataGrid()
	g.SetBounds(0, 0, w, 10)
	g.SetSource([]string{"id", "name"}, numberedRows(1_000_000))
	g.Draw(s)
	return g, s
}

func pressEnd(g *DataGrid) {
	g.HandleKey(tcell.NewEventKey(tcell.KeyEnd, "", tcell.ModNone))
}

// The widths are sampled from the first rows, so the last ids of a large grid
// were cut to "999…".
func TestScrollingWidensAColumnToTheRowsInView(t *testing.T) {
	g, s := newNumberedGrid(t, 40)
	before := g.ColumnWidth(0)
	pressEnd(g)
	g.Draw(s)
	if row := screenRow(s, 8, 0, 40); !strings.Contains(row, "1000000") {
		t.Errorf("last row after End = %q, want the whole id", row)
	}
	wide := g.ColumnWidth(0)
	if wide <= before {
		t.Fatalf("id width = %d after End, want more than %d", wide, before)
	}
	// Only widen: neither scrolling back nor a relayout narrows it again.
	g.HandleKey(tcell.NewEventKey(tcell.KeyHome, "", tcell.ModNone))
	g.Draw(s)
	g.SetBounds(0, 0, 39, 10)
	g.Draw(s)
	if got := g.ColumnWidth(0); got != wide {
		t.Errorf("id width = %d back at the top, want %d kept", got, wide)
	}
	// A new row set starts over.
	g.SetSource([]string{"id", "name"}, numberedRows(1_000_000))
	if got := g.ColumnWidth(0); got != before {
		t.Errorf("id width = %d for a new source, want %d", got, before)
	}
}

func TestScrollingKeepsADraggedColumnWidth(t *testing.T) {
	g, s := newNumberedGrid(t, 40)
	g.SetColumnWidth(0, 5)
	pressEnd(g)
	g.Draw(s)
	if got := g.ColumnWidth(0); got != 5 {
		t.Errorf("dragged id width = %d after End, want 5", got)
	}
	g.SetColumnWidth(0, 0)
	if got := g.ColumnWidth(0); got != 9 {
		t.Errorf("id width = %d once reset, want 9", got)
	}
}

func TestScrollingWidensNothingWhileAButtonIsHeld(t *testing.T) {
	g, s := newNumberedGrid(t, 40)
	before := g.ColumnWidth(0)
	mouse := func(y int, b tcell.ButtonMask) {
		g.HandleMouse(tcell.NewEventMouse(39, y, b, tcell.ModNone))
		g.Draw(s)
	}
	mouse(2, tcell.Button1)
	mouse(8, tcell.Button1)
	if g.ScrollRow() == 0 {
		t.Fatal("the scrollbar drag did not scroll")
	}
	if got := g.ColumnWidth(0); got != before {
		t.Errorf("id width = %d during the drag, want %d", got, before)
	}
	mouse(8, tcell.ButtonNone)
	wide := g.ColumnWidth(0)
	if wide <= before {
		t.Fatalf("id width = %d after the release, want more than %d", wide, before)
	}
	// A refresh under a later drag must not narrow it either.
	mouse(8, tcell.Button1)
	g.RefreshColumnWidths()
	mouse(8, tcell.Button1)
	if got := g.ColumnWidth(0); got != wide {
		t.Errorf("id width = %d refreshed under a drag, want %d", got, wide)
	}
}

// The cursor was placed by the old widths; widening the id must not push its
// column off the right edge.
func TestScrollingWidenKeepsTheCursorColumnInView(t *testing.T) {
	g, s := newNumberedGrid(t, 13)
	g.SetCellCursor(true)
	g.SetSelectedCell(0, 1)
	g.Draw(s)
	if g.ScrollCol() != 0 {
		t.Fatal("both columns should fit at first")
	}
	pressEnd(g)
	g.Draw(s)
	if !g.cursorColShown() {
		t.Errorf("cursor column out of view: scrollCol %d, widths %v", g.ScrollCol(), g.colWidths)
	}
}

// A live view rebuilt while scrolled right: at the sample's widths both columns
// fit, which dropped the column scroll on every refresh.
func TestPreservingSourceKeepsColumnScrollAtScrolledWidths(t *testing.T) {
	g, s := newNumberedGrid(t, 14)
	g.SetCellCursor(true)
	pressEnd(g)
	g.Draw(s)
	g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone))
	if g.ScrollCol() != 1 {
		t.Fatalf("scrollCol = %d after Right, want 1", g.ScrollCol())
	}
	g.SetSourcePreservingView([]string{"id", "name"}, numberedRows(1_000_000))
	if g.ScrollCol() != 1 {
		t.Errorf("scrollCol = %d after a refresh, want 1", g.ScrollCol())
	}
}

// Redrawing the same view reads each visible row once, to draw it.
func TestRedrawDoesNotMeasureTheSameRowsAgain(t *testing.T) {
	g, s := newNumberedGrid(t, 40)
	src := &countingRowSource{RowSource: numberedRows(1_000_000)}
	g.SetSource([]string{"id", "name"}, src)
	pressEnd(g)
	g.Draw(s)
	src.calls = 0
	g.Draw(s)
	if src.calls != g.dataRows() {
		t.Errorf("redraw made %d Row calls, want %d", src.calls, g.dataRows())
	}
}
