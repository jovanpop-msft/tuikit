package controls

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

// gestureZone returns the zone owning the held press, nil when none is held.
func (g *DataGrid) gestureZone() *gridZone {
	if z, ok := g.gesture.Owner(); ok {
		return &z
	}
	return nil
}

// gestureIs reports whether a press is held and z owns it.
func (g *DataGrid) gestureIs(z gridZone) bool {
	got := g.gestureZone()
	return got != nil && *got == z
}

// newTallWideGrid is a read-only cell-cursor grid, 40x10 (7 data rows), with
// 50 rows and 8 columns of width 8, so both scrollbars show.
func newTallWideGrid() *DataGrid {
	g := newTestDataGrid()
	cols := make([]string, 8)
	for i := range cols {
		cols[i] = "col" + strconv.Itoa(i) + "xxx"
	}
	rows := make([][]string, 50)
	for r := range rows {
		rows[r] = make([]string, len(cols))
		for c := range cols {
			rows[r][c] = strconv.Itoa(r)
		}
	}
	g.SetData(cols, rows)
	g.SetCellCursor(true)
	g.SetStatus("")
	return g
}

func mouse(g *DataGrid, x, y int, b tcell.ButtonMask) bool {
	return g.HandleMouse(tcell.NewEventMouse(x, y, b, tcell.ModNone))
}

func cancelGridMouse(t *testing.T, g *DataGrid) {
	t.Helper()
	cancel, ok := any(g).(core.DragCanceller)
	if !ok {
		t.Fatal("DataGrid does not implement core.DragCanceller")
	}
	cancel.CancelMouseDrag()
}

func TestDataGridCancelMouseDragPreservesViewAndTakesFreshPress(t *testing.T) {
	for _, zone := range []string{"cells", "row-header", "marks", "resize", "vertical", "horizontal"} {
		t.Run(zone, func(t *testing.T) {
			g := newTallWideGrid()
			switch zone {
			case "cells":
				mouse(g, 2, 2, tcell.Button1)
				mouse(g, 12, 4, tcell.Button1)
			case "row-header":
				g.SetRowNumbers(true)
				mouse(g, 0, 2, tcell.Button1)
				mouse(g, 0, 4, tcell.Button1)
			case "marks":
				g.HandleMouse(tcell.NewEventMouse(2, 4, tcell.Button1, tcell.ModCtrl))
			case "resize":
				mouse(g, g.colWidths[0]-1, 0, tcell.Button1)
				mouse(g, 15, 0, tcell.Button1)
			case "vertical":
				mouse(g, 39, 5, tcell.Button1)
			case "horizontal":
				_, y, _, _, _, _, ok := g.hScrollbar()
				if !ok {
					t.Fatal("fixture has no horizontal scrollbar")
				}
				mouse(g, 30, y, tcell.Button1)
			}
			if g.gestureZone() == nil {
				t.Fatal("fixture did not capture a gesture")
			}
			state := func() string {
				r0, c0, r1, c1 := g.SelectionBounds()
				return fmt.Sprint(g.selRow, g.selCol, g.scrollRow, g.scrollCol,
					r0, c0, r1, c1, g.colWidths, g.SelectedCellsText())
			}
			before := state()
			cancelGridMouse(t, g)
			cancelGridMouse(t, g)
			if got := state(); got != before {
				t.Fatalf("cancellation changed view:\n%s\nwant:\n%s", got, before)
			}
			if g.gestureZone() != nil {
				t.Fatal("cancelled grid still owns a gesture")
			}
			x := g.rect.X + g.gutterWidth() + 1
			mouse(g, x, 3, tcell.Button1)
			row, col := g.SelectedCell()
			r0, c0, r1, c1 := g.SelectionBounds()
			if r0 != row || r1 != row || c0 != col || c1 != col || g.marking {
				t.Fatal("first press without the old release continued the cancelled selection")
			}
		})
	}
}

func TestDataGridSelectionReplacementRejectsHeldWheel(t *testing.T) {
	for _, callback := range []string{"select", "activate"} {
		t.Run(callback, func(t *testing.T) {
			g := newTestDataGrid()
			g.SetCellCursor(true)
			g.SetData([]string{"Text"}, [][]string{{"OLD_FIRST"}, {"OLD_SECOND"}})
			g.SetColumnWidth(0, 30)
			rows := make([][]string, 50)
			for i := range rows {
				rows[i] = []string{fmt.Sprintf("NEW_ROW_%02d", i)}
			}
			calls := 0
			replace := func() {
				calls++
				g.SetData([]string{"Text"}, rows)
				g.SetColumnWidth(0, 30)
			}
			if callback == "select" {
				g.OnSelectRow = func(int) { replace() }
			} else {
				g.OnActivateCell = func(int, int) { replace() }
			}
			s := tuikittest.NewScreen(40, 10)
			g.Draw(s)
			x, y, found := s.Find("OLD_SECOND")
			if !found {
				t.Fatal("setup: the actual second old row is not drawn")
			}
			mouse(g, x, y, tcell.Button1)
			if calls != 1 || g.Row(0)[0] != "NEW_ROW_00" {
				t.Fatal("the press did not replace the source through its callback")
			}
			mouse(g, x, y, tcell.WheelDown)
			s.Clear()
			g.Draw(s)
			if _, _, found := s.Find("NEW_ROW_00"); !found || g.ScrollRow() != 0 {
				t.Fatal("the old press's wheel scrolled replacement rows")
			}
			mouse(g, x, y, tcell.ButtonNone)
			mouse(g, x, y, tcell.WheelDown)
			s.Clear()
			g.Draw(s)
			if _, _, found := s.Find("NEW_ROW_00"); found || g.ScrollRow() == 0 {
				t.Fatal("the first independent wheel after release did not scroll")
			}
		})
	}
}

func TestDataGridCancelMouseDragInsideCallbacksDoesNotResumeInput(t *testing.T) {
	for _, callback := range []string{"select", "activate", "select-before-activate", "drag-select", "right-select", "header"} {
		t.Run(callback, func(t *testing.T) {
			g := newTallWideGrid()
			calls := 0
			cancel := func() {
				calls++
				cancelGridMouse(t, g)
			}
			x, y := 2, 3
			button := tcell.Button1
			switch callback {
			case "select":
				g.OnSelectRow = func(int) { cancel() }
			case "activate":
				g.OnActivateCell = func(int, int) { cancel() }
			case "select-before-activate":
				g.OnSelectRow = func(int) { cancel() }
				g.OnActivateCell = func(int, int) {
					t.Error("cancelled selection still activated a cell")
				}
			case "drag-select":
				g.OnActivateCell = func(int, int) {}
				mouse(g, 2, 2, tcell.Button1)
				g.OnSelectRow = func(int) { cancel() }
				g.OnActivateCell = func(int, int) {
					t.Error("cancelled drag still activated a cell")
				}
			case "right-select":
				button = tcell.Button2
				g.OnSelectRow = func(int) { cancel() }
			case "header":
				y = 0
				g.OnHeaderClick = func(int) { cancel() }
			}
			mouse(g, x, y, button)
			if calls != 1 || g.gestureZone() != nil || g.OverlayActive() {
				t.Fatalf("calls=%d, gesture=%v after cancellation in %s", calls, g.gestureZone(), callback)
			}
			g.OnSelectRow, g.OnActivateCell, g.OnHeaderClick = nil, nil, nil
			mouse(g, 2, 5, tcell.Button1)
			r0, c0, r1, c1 := g.SelectionBounds()
			if r0 != r1 || c0 != c1 || g.SelectedRow() != 3 {
				t.Fatal("a fresh press resumed the callback's old gesture")
			}
		})
	}
}

func TestDataGridCancelMouseDragResetsParentClickPair(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTallWideGrid()
	calls := 0
	g.OnParentClick = func() { calls++ }
	mouse(g, 1, 1, tcell.Button1)
	cancelGridMouse(t, g)
	mouse(g, 1, 1, tcell.Button1)
	if calls != 0 {
		t.Fatal("press after cancellation completed the old parent double-click")
	}
	mouse(g, 1, 1, tcell.ButtonNone)
	mouse(g, 1, 1, tcell.Button1)
	if calls != 1 {
		t.Fatal("new parent click pair did not activate")
	}
}

func TestDataGridCancelMouseDragRetainsOverlayAndReleasesItsChild(t *testing.T) {
	t.Run("viewer", func(t *testing.T) {
		g := newTallWideGrid()
		g.ShowText("Value", "one two three four five")
		g.DrawOverlay(tuikittest.NewScreen(80, 24))
		r := g.viewer.editor.Bounds()
		mouse(g, r.X+1, r.Y, tcell.Button1)
		mouse(g, r.X+8, r.Y, tcell.Button1)
		before := g.SelectedText()
		if before == "" {
			t.Fatal("fixture did not select viewer text")
		}
		cancelGridMouse(t, g)
		if !g.OverlayActive() || g.SelectedText() != before {
			t.Fatal("cancellation dismissed the viewer or changed selected text")
		}
		mouse(g, r.X+15, r.Y, tcell.Button1)
		if g.HasSelection() {
			t.Fatal("first viewer press extended the cancelled text selection")
		}
	})
	t.Run("menu", func(t *testing.T) {
		g := newTallWideGrid()
		calls := 0
		g.ctxMenu.Show(10, 10, []MenuItem{{Label: "Again", KeepOpen: true, Action: func() { calls++ }}})
		mouse(g, 12, 11, tcell.Button1)
		if calls != 1 || !g.OverlayActive() {
			t.Fatal("fixture did not keep its menu open")
		}
		cancelGridMouse(t, g)
		mouse(g, 12, 11, tcell.Button1)
		if calls != 2 || !g.OverlayActive() {
			t.Fatal("cancellation hid the menu or retained its old press")
		}
	})
}

func TestDataGridZeroWidthScrollbarRetainsOffsetAndGesture(t *testing.T) {
	for _, width := range []int{0, -1} {
		g := newTallWideGrid()
		mouse(g, 39, 8, tcell.Button1)
		if !g.gestureIs(gridVBar) || g.scrollRow == 0 {
			t.Fatal("control press did not acquire a visible scrollbar")
		}
		g.SetBounds(0, 0, width, 10)
		before := g.scrollRow
		if !mouse(g, 0, 2, tcell.Button1) || !g.gestureIs(gridVBar) || g.scrollRow != before {
			t.Fatalf("width=%d: hidden track reset %d to %d or lost gesture", width, before, g.scrollRow)
		}
		g.SetBounds(0, 0, 40, 10)
		mouse(g, -1, -1, tcell.ButtonNone)
		if g.scrollRow != before || g.gestureZone() != nil {
			t.Fatal("restoration and release lost viewport or kept stale gesture")
		}
	}
}

func TestDataGridSingleRowDoesNotOfferVerticalScrollbar(t *testing.T) {
	g := newTallWideGrid()
	g.SetBounds(0, 0, 40, 4)
	g.SetSelectedRow(49)
	s := tuikittest.NewScreen(45, 8)
	g.Draw(s)
	if got := s.RuneAt(39, 2); got == '█' {
		t.Fatal("one-cell vertical track must not cover the last visible row")
	}
	_, _, _, _, visible, _, ok := g.hScrollbar()
	if !ok || visible != 40 {
		t.Fatal("horizontal geometry still reserves the hidden vertical scrollbar")
	}
	mouse(g, 39, 2, tcell.Button1)
	if g.gestureIs(gridVBar) || g.scrollRow != 49 {
		t.Fatalf("single-row press jumped from last row to %d", g.scrollRow)
	}
	mouse(g, 39, 2, tcell.ButtonNone)
	mouse(g, 2, 2, tcell.WheelUp)
	if g.scrollRow >= 49 {
		t.Fatal("wheel must still reach other rows without an absolute scrollbar")
	}
}

func TestDataGridHiddenVerticalScrollbarRetainsHeldGesture(t *testing.T) {
	g := newTallWideGrid()
	g.SetBounds(0, 0, 40, 5)
	mouse(g, 39, 3, tcell.Button1)
	if !g.gestureIs(gridVBar) || g.scrollRow == 0 {
		t.Fatal("control press did not acquire a working two-row scrollbar")
	}
	g.SetBounds(0, 0, 40, 4)
	before := g.scrollRow
	if !mouse(g, 39, 2, tcell.Button1) || !g.gestureIs(gridVBar) || g.scrollRow != before {
		t.Fatalf("hidden held bar reset offset from %d to %d or lost gesture", before, g.scrollRow)
	}
	mouse(g, -1, -1, tcell.ButtonNone)
	if g.gestureZone() != nil {
		t.Fatal("release outside did not end the hidden scrollbar gesture")
	}
}

// BG2: a cell-selection drag owns its gesture. Drifting onto a header
// separator, the vertical scrollbar column, the status row's horizontal bar or
// a sortable header must not start what a press there would.
func TestDataGridSelectionDragDoesNotGrabOtherZones(t *testing.T) {
	t.Run("separator", func(t *testing.T) {
		g := newTallWideGrid()
		sep := g.colWidths[0]
		mouse(g, 2, 3, tcell.Button1)
		mouse(g, sep-1, 0, tcell.Button1) // column 0's separator on the header row
		mouse(g, sep+4, 0, tcell.Button1)
		if g.colWidths[0] != sep {
			t.Errorf("colWidths[0] = %d after a selection drag crossed its separator, want %d", g.colWidths[0], sep)
		}
	})
	t.Run("vertical bar", func(t *testing.T) {
		g := newTallWideGrid()
		mouse(g, 2, 3, tcell.Button1)
		mouse(g, g.rect.Right()-1, 8, tcell.Button1) // the bar's last track cell
		if g.scrollRow > 1 {
			t.Errorf("scrollRow = %d after a selection drag reached the bar, want the selection to own the drag", g.scrollRow)
		}
		if !g.gestureIs(gridCells) {
			t.Errorf("gesture zone = %v, want gridCells", g.gestureZone())
		}
	})
	t.Run("horizontal bar", func(t *testing.T) {
		g := newTallWideGrid()
		_, y, _, _, _, _, ok := g.hScrollbar()
		if !ok {
			t.Fatal("fixture has no horizontal bar")
		}
		mouse(g, 2, 3, tcell.Button1)
		mouse(g, 30, y, tcell.Button1) // far along the track
		if g.scrollCol != 0 {
			t.Errorf("scrollCol = %d after a selection drag reached the status row, want 0", g.scrollCol)
		}
	})
	t.Run("sortable header", func(t *testing.T) {
		g := newTallWideGrid()
		g.SetCellCursor(false)
		clicks := 0
		g.OnHeaderClick = func(int) { clicks++ }
		mouse(g, 2, 4, tcell.Button1)
		mouse(g, 2, 0, tcell.Button1)
		mouse(g, 3, 0, tcell.Button1)
		if clicks != 0 {
			t.Errorf("OnHeaderClick fired %d times during a row drag, want 0", clicks)
		}
		mouse(g, 3, 0, tcell.ButtonNone)
		mouse(g, 3, 0, tcell.Button1)
		if clicks != 1 {
			t.Errorf("OnHeaderClick fired %d times for a fresh press on the header, want 1", clicks)
		}
	})
}

// BG2: the zones arm only on a fresh press; a drag begun on the header or the
// status row does not turn into a selection on reaching the cells.
func TestDataGridPressOnInertZoneSwallowsTheDrag(t *testing.T) {
	g := newTallWideGrid()
	g.SetSelectedCell(0, 0)
	mouse(g, 2, 1, tcell.Button1) // the separator line under the header
	mouse(g, 20, 5, tcell.Button1)
	if r, c := g.SelectedCell(); r != 0 || c != 0 || g.blockSelecting {
		t.Errorf("selection = (%d,%d) block=%v after a drag from the separator line, want (0,0) unchanged", r, c, g.blockSelecting)
	}
}

// BG3: a thumb dragged below the grid keeps control and reaches the end.
func TestDataGridThumbDragPastTheEdge(t *testing.T) {
	g := newTallWideGrid()
	mouse(g, g.rect.Right()-1, 2, tcell.Button1)
	if !mouse(g, g.rect.Right()-1, g.rect.Bottom()+5, tcell.Button1) {
		t.Fatal("a held thumb drag below the grid was not consumed")
	}
	if want := g.rows.Len() - g.dataRows(); g.scrollRow != want {
		t.Errorf("scrollRow = %d, want %d (the end)", g.scrollRow, want)
	}
	if !mouse(g, 0, 50, tcell.ButtonNone) || g.gestureZone() != nil {
		t.Error("a release far outside did not end the thumb drag")
	}
}

// BG3: a selection dragged past an edge scrolls one row or column per event
// toward the pointer and extends the selection onto what scrolls in.
func TestDataGridSelectionDragPastTheEdgeScrolls(t *testing.T) {
	g := newTallWideGrid()
	mouse(g, 2, 2, tcell.Button1) // row 0, col 0
	below := g.rect.Bottom() + 3
	for range 5 {
		mouse(g, 2, below, tcell.Button1)
	}
	dataH := g.dataRows()
	if g.scrollRow != 5 || g.selRow != dataH-1+5 {
		t.Errorf("after 5 events below: scrollRow=%d selRow=%d, want 5 and %d", g.scrollRow, g.selRow, dataH-1+5)
	}
	r0, _, r1, _ := g.SelectionBounds()
	if r0 != 0 || r1 != g.selRow {
		t.Errorf("selection rows %d..%d, want 0..%d", r0, r1, g.selRow)
	}
	// Back up through the header: one row per event toward the top.
	for range 3 {
		mouse(g, 2, 0, tcell.Button1)
	}
	if g.scrollRow != 2 || g.selRow != 2 {
		t.Errorf("after 3 events above: scrollRow=%d selRow=%d, want 2 and 2", g.scrollRow, g.selRow)
	}
	// Right, past the grid: one column per event.
	for range 2 {
		mouse(g, g.rect.Right()+4, 4, tcell.Button1)
	}
	if g.scrollCol == 0 || g.selCol <= 4 {
		t.Errorf("after 2 events to the right: scrollCol=%d selCol=%d, want scrolled and past column 4", g.scrollCol, g.selCol)
	}
	// Left, onto the gutter-less left edge and beyond.
	for range 10 {
		mouse(g, -3, 4, tcell.Button1)
	}
	if g.scrollCol != 0 || g.selCol != 0 {
		t.Errorf("after dragging left: scrollCol=%d selCol=%d, want 0 and 0", g.scrollCol, g.selCol)
	}
	mouse(g, -3, 4, tcell.ButtonNone)
	if g.gestureZone() != nil {
		t.Error("release outside did not end the selection drag")
	}
}

// A row-header drag past the bottom keeps selecting whole rows as it scrolls.
func TestDataGridRowHeaderDragPastTheEdge(t *testing.T) {
	g := newTallWideGrid()
	g.SetRowNumbers(true)
	mouse(g, 0, 2, tcell.Button1)
	for range 3 {
		mouse(g, 0, g.rect.Bottom()+1, tcell.Button1)
	}
	r0, c0, r1, c1 := g.SelectionBounds()
	if r0 != 0 || c0 != 0 || r1 != g.dataRows()-1+3 || c1 != len(g.columns)-1 {
		t.Errorf("selection = (%d,%d)-(%d,%d), want whole rows 0..%d", r0, c0, r1, c1, g.dataRows()-1+3)
	}
	if g.scrollCol != 0 {
		t.Errorf("scrollCol = %d, a row-header drag must not scroll sideways", g.scrollCol)
	}
}

// A toggle grid's drag paints only cells under the pointer: dragging below the
// grid neither scrolls nor toggles a cell the user cannot see.
func TestDataGridToggleDragDoesNotPaintPastTheEdge(t *testing.T) {
	g := newTallWideGrid()
	var got [][2]int
	g.OnActivateCell = func(r, c int) { got = append(got, [2]int{r, c}) }
	mouse(g, 2, 2, tcell.Button1)
	mouse(g, 2, 3, tcell.Button1)
	mouse(g, 2, g.rect.Bottom()+2, tcell.Button1)
	if len(got) != 2 || g.scrollRow != 0 {
		t.Errorf("activations %v scrollRow %d, want two cells and no scroll", got, g.scrollRow)
	}
}

// Every reset path that leaves the old rows behind ends a held gesture.
func TestDataGridResetsEndTheGesture(t *testing.T) {
	for name, reset := range map[string]func(*DataGrid){
		"SetData":       func(g *DataGrid) { g.SetData([]string{"A"}, [][]string{{"1"}}) },
		"SetError":      func(g *DataGrid) { g.SetError(errTest{"x"}) },
		"SetBrowseOnly": func(g *DataGrid) { g.SetBrowseOnly(true) },
		"ShowValue":     func(g *DataGrid) { g.ShowValue() },
	} {
		g := newTallWideGrid()
		mouse(g, 2, 3, tcell.Button1)
		reset(g)
		if g.gestureZone() != nil && !g.gesture.Cancelled() {
			t.Errorf("%s left the old gesture active", name)
		}
		mouse(g, 2, 3, tcell.ButtonNone)
		if g.gestureZone() != nil {
			t.Errorf("%s kept capture after the real release", name)
		}
	}
}
