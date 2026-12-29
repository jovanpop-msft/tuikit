package controls

import "slices"

// GridSort identifies a column by name and occurrence across source replacement.
type GridSort struct {
	Column     string
	Descending bool
	Occurrence int  // Zero selects the first matching header.
	Unnamed    bool // Selects an empty header instead of the zero/no-sort order.
}

func (order GridSort) columnIndex(columns []string) int {
	if order.Column == "" && !order.Unnamed || order.Occurrence < 0 {
		return -1
	}
	occurrence := order.Occurrence
	for i, name := range columns {
		if name == order.Column {
			if occurrence == 0 {
				return i
			}
			occurrence--
		}
	}
	return -1
}

// GridData opts a DataGrid into source presentation and stable-row refresh.
// Rows are borrowed. RowKey indexes Rows, not the sorted presentation, and
// must return comparable keys. Nil RowKey preserves cursor position by index.
type GridData struct {
	Columns        []string
	Rows           RowSource
	RowKey         func(int) any
	Sortable       bool
	FillLastColumn bool
	// Compare returns column col's ascending cell comparison, or nil for the
	// default order (CompareTextCells), for a column whose text only looks
	// numeric: a version "1.13" is not the decimal. It gets the cells as Rows
	// holds them, never a blank one (NewTextCellKey's), which sorts last
	// either way. It orders only; SetAutoAlign still reads the text.
	Compare func(col int) func(a, b string) int
}

// SortedGridSource borrows the original source when no valid order is selected.
// Otherwise it uses PermutedSource, preserving source decoration without copying cells.
// It compares by CompareTextCells; GridData.Compare is SetView's.
func SortedGridSource(columns []string, source RowSource, order GridSort) (RowSource, []int) {
	return sortedGridSource(columns, source, order, nil)
}

func sortedGridSource(columns []string, source RowSource, order GridSort,
	compare func(col int) func(a, b string) int) (RowSource, []int) {
	col := order.columnIndex(columns)
	if col < 0 {
		return source, nil
	}
	var compareCells func(a, b string) int
	if compare != nil {
		compareCells = compare(col)
	}
	perm := make([]int, source.Len())
	var cells []string // the raw text, for compareCells only
	if compareCells != nil {
		cells = make([]string, len(perm))
	}
	keys := make([]TextCellKey, len(perm))
	for i := range perm {
		perm[i] = i
		if row := source.Row(i); col < len(row) {
			keys[i] = NewTextCellKey(row[col])
			if cells != nil {
				cells[i] = row[col]
			}
		}
	}
	slices.SortStableFunc(perm, func(i, j int) int {
		if compareCells != nil && keys[i].filled && keys[j].filled {
			if order.Descending {
				return compareCells(cells[j], cells[i])
			}
			return compareCells(cells[i], cells[j])
		}
		return CompareTextCells(keys[i], keys[j], order.Descending)
	})
	return PermutedSource{Src: source, Perm: perm}, perm
}

// Data returns the current native view's borrowed source and options.
// Plain source setters and SetError retire that view and return zero data.
func (g *DataGrid) Data() GridData {
	if g.baseRows == nil {
		return GridData{}
	}
	return GridData{Columns: g.columns, Rows: g.baseRows, RowKey: g.rowKey,
		Sortable: g.sortable, FillLastColumn: g.fillLastColumn, Compare: g.compare}
}

// Sort returns the remembered native order, retained even while showing errors.
func (g *DataGrid) Sort() GridSort { return g.order }

func (g *DataGrid) ordered(data GridData) (RowSource, []int) {
	order := g.order
	if !data.Sortable {
		order = GridSort{}
	}
	return sortedGridSource(data.Columns, data.Rows, order, data.Compare)
}

func sourceIndex(perm []int, row int) int {
	if perm != nil {
		return perm[row]
	}
	return row
}

// SourceRow maps a displayed row to the Rows supplied to SetView, or -1 for
// an invalid/error row. Plain source setters use identity indices into their
// supplied source; this does not unwrap a host-provided PermutedSource.
func (g *DataGrid) SourceRow(row int) int {
	if row < 0 || row >= g.rows.Len() || g.errorMode {
		return -1
	}
	return sourceIndex(g.perm, row)
}

// SetView opts into native sorting and same-view refresh, retaining widths,
// scroll and the cursor's stable key when columns agree. Blocks and marks
// collapse as in SetSourcePreservingView. Existing plain setters still work;
// they retire this binding so native sorting cannot restore an obsolete source.
func (g *DataGrid) SetView(data GridData) {
	if data.Rows == nil {
		data.Rows = SliceRowSource(nil)
	}
	shown, perm := g.ordered(data)
	g.setView(data, shown, perm, true)
	g.setViewData(data, perm)
}

func (g *DataGrid) setView(data GridData, shown RowSource, perm []int, preserve bool) {
	row, col := g.CursorCell()
	// A live view's user may have scrolled away from the cursor: the refresh
	// leaves the view there. SetSourcePreservingView, whose host may have
	// rebuilt anything, still brings a cell cursor's column back.
	rowShown, colShown, scrollCol := g.cursorRowShown(), g.cursorColShown(), g.scrollCol
	preserve = preserve && g.baseRows != nil && slices.Equal(g.columns, data.Columns)
	keyed := preserve && g.rowKey != nil && data.RowKey != nil && row >= 0 && row < g.rows.Len()
	var key any
	if keyed {
		key = g.rowKey(sourceIndex(g.perm, row))
	}
	g.fillLastColumn = data.FillLastColumn
	if preserve {
		g.SetSourcePreservingView(data.Columns, shown)
		if keyed {
			for i := range shown.Len() {
				if data.RowKey(sourceIndex(perm, i)) == key {
					scrollRow := g.scrollRow
					g.SetCursorCell(i, col)
					if !rowShown {
						g.scrollRow = scrollRow
					}
					break
				}
			}
		}
		if g.cellCursor && !colShown {
			g.scrollCol = scrollCol
			g.dropNeedlessColScroll()
		}
	} else {
		g.SetSource(data.Columns, shown)
	}
}

// SetSortedView installs a fresh native view with a host-computed order, without
// comparing its cells as text. Like SetSource, it resets cursor, scroll and
// widths. column=-1 and a nil permutation show the original source order.
// The permutation is borrowed and must contain each data.Rows index exactly
// once; nil means source order.
func (g *DataGrid) SetSortedView(data GridData, column int, descending bool, permutation []int) {
	g.setSortedView(data, column, descending, permutation, false)
}

// SetSortedViewPreservingView installs a prepared order without comparing cells
// as text. Like SetView, matching headers preserve widths, scroll and the
// cursor's stable key (or clamped index when absent); other bindings reset.
// Blocks and marks collapse. Pending sorts and old overlays are retired, and
// OnSourceChanging runs once before replacement without sort notifications.
// The permutation is borrowed and complete, as with SetSortedView; nil means
// source order. column=-1 clears the remembered sort.
func (g *DataGrid) SetSortedViewPreservingView(data GridData, column int, descending bool, permutation []int) {
	g.setSortedView(data, column, descending, permutation, true)
}

func (g *DataGrid) setSortedView(data GridData, column int, descending bool, permutation []int, preserve bool) {
	if data.Rows == nil {
		data.Rows = SliceRowSource(nil)
	}
	g.setView(data, permutedRows(data.Rows, permutation), permutation, preserve)
	g.order = GridSort{}
	if column >= 0 && column < len(data.Columns) {
		g.order = g.sortForColumn(column)
		g.order.Descending = descending
	}
	g.setViewData(data, permutation)
}

func permutedRows(rows RowSource, permutation []int) RowSource {
	if permutation == nil {
		return rows
	}
	return PermutedSource{Src: rows, Perm: permutation}
}

// SetSort applies an externally remembered order without notifying its owner.
func (g *DataGrid) SetSort(order GridSort) {
	g.order = order
	data := g.Data()
	if data.Rows == nil {
		return
	}
	shown, perm := g.ordered(data)
	g.applyOrderedRows(data, shown, perm)
}

// ApplySort applies a host-computed permutation to the current native source.
// It preserves the cursor, marks, scroll, widths and source decorations, without
// notifying callbacks. The host guards asynchronous source/request freshness.
// A retired native source ignores completion. The permutation is borrowed and
// must contain each source-row index exactly once; nil means source order.
func (g *DataGrid) ApplySort(column int, descending bool, permutation []int) {
	data := g.Data()
	if data.Rows == nil || !data.Sortable || column < 0 || column >= len(data.Columns) {
		return
	}
	g.order = g.sortForColumn(column)
	g.order.Descending = descending
	g.applyOrderedRows(data, permutedRows(data.Rows, permutation), permutation)
}

// SetPendingSort restores a host's in-flight request after reinstalling a view.
// It affects header toggling, not the applied order, indicator or source.
// A negative column abandons the request and resumes the applied direction.
func (g *DataGrid) SetPendingSort(column int, descending bool) {
	g.pendingSort = nil
	if g.baseRows != nil && g.sortable && column >= 0 && column < len(g.columns) {
		order := g.sortForColumn(column)
		order.Descending = descending
		g.pendingSort = &order
	}
}

func (g *DataGrid) applyOrderedRows(data GridData, shown RowSource, perm []int) {
	status := g.Status()
	g.SetSourceReordered(data.Columns, shown, g.perm, perm)
	g.setViewData(data, perm)
	g.SetStatus(status)
}

func (g *DataGrid) setViewData(data GridData, perm []int) {
	g.baseRows, g.rowKey, g.sortable, g.perm = data.Rows, data.RowKey, data.Sortable, perm
	g.compare = data.Compare
	g.pendingSort = nil
	col := -1
	if data.Sortable {
		col = g.order.columnIndex(g.columns)
	}
	g.SetSortIndicator(col, g.order.Descending)
}

func (g *DataGrid) changeSort(order GridSort) {
	if !g.canSort() {
		return
	}
	if g.OnSortRequest != nil {
		g.pendingSort = &order
		g.OnSortRequest(order.columnIndex(g.columns), order.Descending)
		return
	}
	g.SetSort(order)
	if g.OnSortChanged != nil {
		g.OnSortChanged(order)
	}
}

func (g *DataGrid) canSort() bool {
	return g.sortable && (g.CanSort == nil || g.CanSort())
}

func (g *DataGrid) sortForColumn(col int) GridSort {
	order := GridSort{Column: g.columns[col], Unnamed: g.columns[col] == ""}
	for _, name := range g.columns[:col] {
		if name == order.Column {
			order.Occurrence++
		}
	}
	return order
}

// SortByColumn toggles the native view's column order. Header clicks use it
// unless OnHeaderClick overrides that action.
func (g *DataGrid) SortByColumn(col int) {
	if !g.canSort() || col < 0 || col >= len(g.columns) {
		return
	}
	order := g.sortForColumn(col)
	current := g.order
	if g.pendingSort != nil {
		current = *g.pendingSort
	}
	order.Descending = current.columnIndex(g.columns) == col && !current.Descending
	g.changeSort(order)
}

// SortMenuItems returns the native view's standard cell-menu sort actions.
func (g *DataGrid) SortMenuItems() []MenuItem {
	_, col := g.SelectedCell()
	if !g.canSort() || col < 0 || col >= len(g.columns) {
		return nil
	}
	order := g.sortForColumn(col)
	return SortMenuItems(
		func(desc bool) bool {
			next := order
			next.Descending = desc
			return !g.canSort() || g.order == next
		},
		func(desc bool) {
			next := order
			next.Descending = desc
			g.changeSort(next)
		},
	)
}
