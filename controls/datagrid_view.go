package controls

import "slices"

// GridSort identifies a column by name and occurrence across source replacement.
type GridSort struct {
	Column     string
	Descending bool
	Occurrence int // Zero selects the first matching header.
}

func (order GridSort) columnIndex(columns []string) int {
	if order.Column == "" || order.Occurrence < 0 {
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
}

// SortedGridSource borrows the original source when no valid order is selected.
// Otherwise it uses PermutedSource, preserving source decoration without copying cells.
func SortedGridSource(columns []string, source RowSource, order GridSort) (RowSource, []int) {
	col := order.columnIndex(columns)
	if col < 0 {
		return source, nil
	}
	perm := make([]int, source.Len())
	keys := make([]TextCellKey, len(perm))
	for i := range perm {
		perm[i] = i
		if row := source.Row(i); col < len(row) {
			keys[i] = NewTextCellKey(row[col])
		}
	}
	slices.SortStableFunc(perm, func(i, j int) int {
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
		Sortable: g.sortable, FillLastColumn: g.fillLastColumn}
}

// Sort returns the remembered native order, retained even while showing errors.
func (g *DataGrid) Sort() GridSort { return g.order }

func (g *DataGrid) ordered(data GridData) (RowSource, []int) {
	order := g.order
	if !data.Sortable {
		order = GridSort{}
	}
	return SortedGridSource(data.Columns, data.Rows, order)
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
	row, col := g.CursorCell()
	preserve := g.baseRows != nil && slices.Equal(g.columns, data.Columns)
	keyed := preserve && g.rowKey != nil && data.RowKey != nil && row >= 0 && row < g.rows.Len()
	var key any
	if keyed {
		key = g.rowKey(sourceIndex(g.perm, row))
	}
	shown, perm := g.ordered(data)
	g.fillLastColumn = data.FillLastColumn
	if preserve {
		g.SetSourcePreservingView(data.Columns, shown)
		if keyed {
			for i := range shown.Len() {
				if data.RowKey(sourceIndex(perm, i)) == key {
					g.SetCursorCell(i, col)
					break
				}
			}
		}
	} else {
		g.SetSource(data.Columns, shown)
	}
	g.setViewData(data, perm)
}

// SetSort applies an externally remembered order without notifying its owner.
func (g *DataGrid) SetSort(order GridSort) {
	g.order = order
	data := g.Data()
	if data.Rows == nil {
		return
	}
	shown, perm := g.ordered(data)
	status := g.Status()
	g.SetSourceReordered(data.Columns, shown, g.perm, perm)
	g.setViewData(data, perm)
	g.SetStatus(status)
}

func (g *DataGrid) setViewData(data GridData, perm []int) {
	g.baseRows, g.rowKey, g.sortable, g.perm = data.Rows, data.RowKey, data.Sortable, perm
	col := -1
	if data.Sortable && g.order.Column != "" {
		col = g.order.columnIndex(g.columns)
	}
	g.SetSortIndicator(col, g.order.Descending)
}

func (g *DataGrid) changeSort(order GridSort) {
	if !g.canSort() {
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
	order := GridSort{Column: g.columns[col]}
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
	order.Descending = order.Column == g.order.Column && order.Occurrence == g.order.Occurrence && !g.order.Descending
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
