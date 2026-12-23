package propsheet

import (
	"slices"

	"github.com/radix29/tuikit/controls"
)

// FilterGridSpec describes a filtered grid and its optional dependent display.
// Items must have stable comparable identity; use pointers for mutable records.
type FilterGridSpec[T comparable] struct {
	Headers     []string
	Height      int
	FilterLabel string
	FilterWidth int
	Match       func(T, string) bool
	Cells       func(T) []string
	Show        func(item T, present bool)
}

// FilterGrid composes the actual filter and grid rows. It owns filtering,
// accepted selection and clearing dependent content, not loading or editing
// domain data. Add Filter and Row to the containing Form in layout order.
type FilterGrid[T comparable] struct {
	Grid   *controls.DataGrid
	Row    *GridRow
	Filter *TextRow

	index       *FilterIndex[T]
	spec        FilterGridSpec[T]
	initialized bool
}

func NewFilterGrid[T comparable](spec FilterGridSpec[T]) *FilterGrid[T] {
	f := &FilterGrid[T]{
		Grid: controls.NewDataGrid(), index: NewFilterIndex(spec.Match), spec: spec,
	}
	f.Grid.SetData(spec.Headers, nil)
	f.Row = NewGridRow(f.Grid, spec.Height)
	f.Grid.OnSelectRow = func(row int) { f.show(row) }
	f.Filter = f.index.FilterRow(spec.FilterLabel, spec.FilterWidth, func() {
		f.Grid.SetDataPreservingView(spec.Headers, f.rows())
		f.Grid.SetSelectedCell(0, 0)
		f.show(f.Grid.SelectedRow())
	})
	return f
}

func (f *FilterGrid[T]) rows() [][]string { return f.index.Rows(f.spec.Cells) }

func (f *FilterGrid[T]) at(row int) (T, bool) {
	return f.index.At(f.Grid.SourceRow(row))
}

func (f *FilterGrid[T]) show(row int) {
	if f.spec.Show != nil {
		item, ok := f.at(row)
		f.spec.Show(item, ok)
	}
}

// Selected returns the selected typed item, not its displayed row number.
func (f *FilterGrid[T]) Selected() (T, bool) { return f.at(f.Grid.SelectedRow()) }

// SetItems replaces the source while keeping the filter and selected identity
// if still visible. Otherwise the first visible item is shown, or absence.
func (f *FilterGrid[T]) SetItems(items []T) {
	previous, hadPrevious := f.Selected()
	f.index.SetItems(items)
	f.Grid.SetDataPreservingView(f.spec.Headers, f.rows())
	row := -1
	if hadPrevious {
		row = slices.Index(f.index.Visible(), previous)
	}
	if row < 0 {
		f.Grid.SetSelectedCell(0, 0)
	} else {
		f.Grid.SetSelectedRow(row) // the column and its scroll are already restored
	}
	current, hasCurrent := f.Selected()
	changed := !f.initialized || hadPrevious != hasCurrent || previous != current
	f.initialized = true
	if changed {
		f.show(f.Grid.SelectedRow())
	}
}

// Select accepts only visible items. A hidden or absent target leaves the
// current selection and dependent display unchanged.
func (f *FilterGrid[T]) Select(item T) bool {
	for row := range f.index.Len() {
		if candidate, ok := f.at(row); ok && candidate == item {
			previous, hadPrevious := f.Selected()
			f.Grid.SetSelectedCell(row, 0)
			if !hadPrevious || previous != item {
				f.show(row)
			}
			return true
		}
	}
	return false
}

// Refresh redraws changed cells without rebinding the dependent display.
func (f *FilterGrid[T]) Refresh() {
	item, present := f.Selected()
	f.Grid.SetDataPreservingView(f.spec.Headers, f.rows())
	if present {
		if row := slices.Index(f.index.Visible(), item); row >= 0 {
			// Not SetSelectedCell: without a cell cursor its column is 0, and
			// the list jumped back there on each edit.
			f.Grid.SetSelectedRow(row)
		}
	}
}

// BindCellToggle activates only the supplied column of an accepted typed item.
// It replaces OnActivateCell; the caller owns the change and dirty baseline.
func (f *FilterGrid[T]) BindCellToggle(column int, change func(T)) {
	f.Grid.SetCellCursor(true)
	f.Grid.OnActivateCell = func(row, col int) {
		if col != column {
			return
		}
		if item, ok := f.at(row); ok {
			change(item)
			f.Refresh()
		}
	}
}
