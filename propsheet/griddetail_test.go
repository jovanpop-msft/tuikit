package propsheet

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

// BindGridDetail redraws from inside OnSelectRow, and SetData resets the
// selection to 0,0; without SetDataPreservingView the cursor snapped back every
// arrow key. These pin the restore, the commit/show order and reload.

// gridDetailHarness is three rows with a one-field detail editor.
type gridDetailHarness struct {
	grid    *controls.DataGrid
	values  []string // the edits behind the grid
	field   string   // the detail editor's single field
	sel     int
	commits int
	reload  func()
	move    func(int) bool
	refuse  bool
}

func newGridDetailHarness() *gridDetailHarness {
	h := &gridDetailHarness{
		grid:   controls.NewDataGrid(),
		values: []string{"a", "b", "c"},
		sel:    -1,
	}
	h.grid.SetCellCursor(true)
	headers := []string{"Name", "Value"}
	rows := func() [][]string {
		out := make([][]string, len(h.values))
		for i, v := range h.values {
			out[i] = []string{string(rune('A' + i)), v}
		}
		return out
	}
	h.grid.SetData(headers, rows())
	commit := func() {
		h.commits++
		if h.sel >= 0 && h.sel < len(h.values) {
			h.values[h.sel] = h.field
		}
	}
	show := func() {
		h.sel = h.grid.SelectedRow()
		h.field = ""
		if h.sel >= 0 && h.sel < len(h.values) {
			h.field = h.values[h.sel]
		}
	}
	h.reload = BindGridDetail(h.grid, headers, rows, commit, show)
	h.move = BindGridMove(h.grid, headers, rows, commit, show, func(from, to int) bool {
		if h.refuse {
			return false
		}
		h.values[from], h.values[to] = h.values[to], h.values[from]
		return true
	})
	return h
}

func (h *gridDetailHarness) down(t *testing.T) {
	t.Helper()
	if !h.grid.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone)) {
		t.Fatal("DataGrid refused Down")
	}
}

func TestBindGridDetailKeepsSelectionAcrossItsOwnRedraw(t *testing.T) {
	h := newGridDetailHarness()
	if h.sel != 0 || h.field != "a" {
		t.Fatalf("initial show: row %d field %q, want row 0 field %q", h.sel, h.field, "a")
	}
	for want := 1; want <= 2; want++ {
		h.down(t)
		if got := h.grid.SelectedRow(); got != want {
			t.Fatalf("after %d Down keypresses the grid selects row %d, want %d — the redraw reset it", want, got, want)
		}
		if h.sel != want {
			t.Fatalf("detail is showing row %d, want %d", h.sel, want)
		}
	}
}

func TestBindGridDetailCommitsBeforeShowingTheNewRow(t *testing.T) {
	h := newGridDetailHarness()
	h.field = "edited" // typed while row 0 was selected
	h.down(t)

	if h.values[0] != "edited" {
		t.Fatalf("row 0 kept %q, want the edit committed on the way out", h.values[0])
	}
	if h.field != "b" {
		t.Fatalf("detail shows %q after moving to row 1, want %q", h.field, "b")
	}
	if got := h.grid.Row(0)[1]; got != "edited" {
		t.Fatalf("grid cell (0,1) reads %q, want the committed edit redrawn", got)
	}
}

func TestBindGridDetailReloadShowsWithoutCommitting(t *testing.T) {
	h := newGridDetailHarness()
	h.down(t)
	commits := h.commits
	h.field = "typed, never committed"
	h.values[1] = "reverted" // what a RevertFn does behind the grid
	h.reload()

	if h.commits != commits {
		t.Fatalf("reload committed %d times, want none: it would write the pre-revert detail back", h.commits-commits)
	}
	if got := h.grid.SelectedRow(); got != 1 {
		t.Fatalf("reload left the grid on row %d, want 1", got)
	}
	if h.field != "reverted" || h.grid.Row(1)[1] != "reverted" {
		t.Fatalf("reload: detail %q, cell %q; want both %q", h.field, h.grid.Row(1)[1], "reverted")
	}
}

func TestBindGridMoveCommitsAndFollowsTheItemWithoutLosingView(t *testing.T) {
	h := newGridDetailHarness()
	h.values = []string{"a", "b", "c", "d", "e", "f"}
	h.reload()
	h.grid.SetBounds(0, 0, 50, 5)
	h.grid.SetSelectedCell(3, 1)
	h.reload()
	h.grid.SetScroll(2, 0)
	h.grid.SetColumnWidth(0, 24)
	h.grid.Focus(true)
	h.field = "edited"

	if !h.move(-1) {
		t.Fatal("move refused")
	}
	if h.commits != 1 || h.values[2] != "edited" || h.values[3] != "c" {
		t.Fatalf("commit/reorder: %d commits, values %v", h.commits, h.values)
	}
	row, col := h.grid.SelectedCell()
	if row != 2 || col != 0 || h.sel != 2 || h.field != "edited" || h.grid.Row(2)[1] != "edited" {
		t.Fatalf("moved item: cursor %d,%d, detail %d/%q, row %v",
			row, col, h.sel, h.field, h.grid.Row(2))
	}
	if h.grid.ScrollRow() != 2 || h.grid.ColumnWidth(0) != 24 || !h.grid.Focused() {
		t.Fatalf("lost view: scroll %d, width %d, focus %v",
			h.grid.ScrollRow(), h.grid.ColumnWidth(0), h.grid.Focused())
	}
	h.down(t)
	if h.commits != 2 || h.field != "c" {
		t.Fatal("move replaced the existing selection binding")
	}
}

func TestBindGridMoveRefusalKeepsSelectionAndDetail(t *testing.T) {
	for _, tc := range []struct {
		name   string
		row    int
		delta  int
		empty  bool
		refuse bool
	}{
		{name: "empty", empty: true, delta: 1},
		{name: "first", delta: -1},
		{name: "last", row: 2, delta: 1},
		{name: "zero"},
		{name: "model refuses", row: 1, delta: 1, refuse: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newGridDetailHarness()
			h.grid.SetBounds(0, 0, 50, 5)
			if tc.empty {
				h.values = nil
			}
			h.reload()
			h.grid.SetSelectedCell(tc.row, 1)
			h.reload()
			h.grid.SetColumnWidth(0, 24)
			h.grid.Focus(true)
			if !tc.empty {
				if !h.grid.HandleKey(tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModShift)) {
					t.Fatal("setup did not extend the actual cell selection")
				}
				_, c0, _, c1 := h.grid.SelectionBounds()
				if c0 != 0 || c1 != 1 {
					t.Fatal("setup did not select both actual grid columns")
				}
			}
			row, col := h.grid.SelectedCell()
			h.refuse = tc.refuse
			h.field = "pending"
			if h.move(tc.delta) {
				t.Fatal("reported a move")
			}
			gotRow, gotCol := h.grid.SelectedCell()
			if h.commits != 1 || gotRow != row || gotCol != col || h.field != "pending" ||
				h.grid.ColumnWidth(0) != 24 || !h.grid.Focused() {
				t.Fatalf("refusal: commits %d, cursor %d,%d, field %q, width %d, focus %v",
					h.commits, gotRow, gotCol, h.field, h.grid.ColumnWidth(0), h.grid.Focused())
			}
			if !tc.empty && h.values[row] != "pending" {
				t.Fatal("boundary move lost the pending detail edit")
			}
			if !tc.empty && h.grid.Row(row)[1] != "pending" {
				t.Fatal("refused move left committed detail text stale in the actual grid")
			}
			if !tc.empty {
				r0, c0, r1, c1 := h.grid.SelectionBounds()
				if r0 != row || r1 != row || c0 != 0 || c1 != 1 {
					t.Fatal("refused move collapsed the selected cells")
				}
				if got, want := h.grid.SelectedCellsText(), string(rune('A'+row))+"\tpending"; got != want {
					t.Fatalf("refused move copies %q, want committed selected cells %q", got, want)
				}
			}
		})
	}
}

func TestBindGridMoveRefusalDoesNotTransferAHeldPressToAnotherButton(t *testing.T) {
	h := newGridDetailHarness()
	form := NewForm(NewGridRow(h.grid, 5), Buttons(
		widgets.NewButton("Move Up", func() { h.move(-1) }),
		widgets.NewButton("Move Down", func() { h.move(1) }),
	))
	form.SetBounds(1, 1, 65, 12)
	form.Focus(true)
	s := tuikittest.NewScreen(80, 16)
	form.Draw(s)
	upX, upY, upOK := s.Find("[ Move Up ]")
	downX, downY, downOK := s.Find("[ Move Down ]")
	if !upOK || !downOK {
		t.Fatal("setup did not draw both real ordered-move buttons")
	}
	h.field = "pending"
	form.HandleMouse(tuikittest.Press(upX+2, upY))
	form.Draw(s)
	if h.commits != 1 || h.grid.Row(0)[1] != "pending" {
		t.Fatal("setup did not commit and refresh the actual refused boundary move")
	}
	form.HandleMouse(tuikittest.Press(downX+2, downY))
	form.Draw(s)
	if h.commits != 1 || h.values[0] != "pending" || h.grid.SelectedRow() != 0 {
		t.Fatalf("held refused move activated a different button: commits=%d values=%v row=%d",
			h.commits, h.values, h.grid.SelectedRow())
	}
	form.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	form.HandleMouse(tuikittest.Press(downX+2, downY))
	form.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	form.Draw(s)
	if h.commits != 2 || h.values[0] != "b" || h.values[1] != "pending" ||
		h.grid.SelectedRow() != 1 || h.field != "pending" {
		t.Fatalf("first fresh move lost the committed item's identity: commits=%d values=%v row=%d field=%q",
			h.commits, h.values, h.grid.SelectedRow(), h.field)
	}
}
