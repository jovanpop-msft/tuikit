package propsheet

import "github.com/radix29/tuikit/controls"

// BindGridSelection connects read-only dependent content to the accepted
// selection. show receives a source-row index, or -1 to clear empty, error or
// parent selections. It runs initially and on navigation, without committing
// edits or redrawing the source. It replaces OnSelectRow; the returned refresh
// also follows silent programmatic source/selection changes.
func BindGridSelection(grid *controls.DataGrid, show func(sourceRow int)) func() {
	refresh := func() { show(grid.SourceRow(grid.SelectedRow())) }
	grid.OnSelectRow = func(row int) { show(grid.SourceRow(row)) }
	refresh()
	return refresh
}

// BindGridDetail connects detail rows to a DataGrid's selection: the
// grid-plus-detail shape of a page whose rows each carry settings edited below
// the grid. ListEditor is built on it; a page with no Add/Remove, or rows that
// are not items of one type, calls it directly.
//
// Moving the grid cursor runs commit (fold the detail rows into the row left),
// then show (load the row reached, read from grid.SelectedRow), then redraws the
// grid from rows so the committed edit shows. The redraw is
// DataGrid.SetDataPreservingView, never SetData: SetData would put the cursor
// back on row 0 from inside OnSelectRow, GridRow (which diffs the selection
// around the key) would report the arrow not handled, Form would move focus out
// of the grid, and only the first row would be reachable.
//
// show runs once before BindGridDetail returns, for the initial selection. The
// returned reload redraws the grid and runs show without committing first: what
// a RevertFn calls after putting the rows back, since a commit there would write
// the detail rows' pre-revert values straight back over what Revert undid.
//
// It replaces grid.OnSelectRow.
func BindGridDetail(grid *controls.DataGrid, headers []string, rows func() [][]string, commit, show func()) (reload func()) {
	redraw := func() { grid.SetDataPreservingView(headers, rows()) }
	grid.OnSelectRow = func(int) {
		commit()
		show()
		redraw()
	}
	show()
	return func() {
		redraw()
		show()
	}
}

// BindGridMove supplies an ordered list's move command alongside BindGridDetail.
// It commits detail edits even at a boundary, then asks move to reorder valid
// visible indices. A refused move refreshes committed cells while retaining
// the cursor, selection and detail display.
// On success it redraws with widths/scroll retained, selects the destination's
// first cell and shows its details. It neither replaces OnSelectRow nor shows
// initial details. The caller retains model ordering, hints and Add/Remove flows.
func BindGridMove(grid *controls.DataGrid, headers []string, rows func() [][]string,
	commit, show func(), move func(from, to int) bool) func(delta int) bool {
	return func(delta int) bool {
		commit()
		from := grid.SelectedRow()
		to := from + delta
		if delta == 0 || grid.SourceRow(from) < 0 || grid.SourceRow(to) < 0 || !move(from, to) {
			grid.SetSourceKeepingSelection(headers, controls.SliceRowSource(rows()))
			return false
		}
		grid.SetDataPreservingView(headers, rows())
		grid.SetSelectedCell(to, 0)
		show()
		return true
	}
}
