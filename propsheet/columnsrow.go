package propsheet

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

// FormColumn declares actual rows in a column. A positive Width is fixed.
// Flexible columns share spare space after MinWidth. Columns stack below
// their combined minimum width.
type FormColumn struct {
	Width, MinWidth int
	Rows            []Row
}

// ColumnsRow composes retained Forms, including their input and clipboard.
// It is intended for ordinary forms, not PropertySheet dirty tracking.
type ColumnsRow struct {
	columns []FormColumn
	forms   []*Form
	focus   core.FocusGroup[int]
	gesture core.Gesture[int]
	rect    core.Rect
	height  int
	minimum int
}

// columnFocus deliberately retains keyboard membership while clipped. Each
// actual Form still owns its row eligibility and viewport.
type columnFocus struct{ form *Form }

func (c columnFocus) Focus(v bool)      { c.form.Focus(v) }
func (c columnFocus) Focused() bool     { return c.form.Focused() }
func (c columnFocus) FocusEntry(v bool) { c.form.FocusEntry(v) }

func Columns(columns ...FormColumn) *ColumnsRow {
	r := &ColumnsRow{columns: append([]FormColumn(nil), columns...), height: -1}
	stops := make([]core.FocusStop[int], len(columns))
	for i, column := range columns {
		form := NewForm(column.Rows...)
		r.forms = append(r.forms, form)
		stops[i] = core.FocusStop[int]{ID: i, Control: columnFocus{form}, Available: func() bool {
			return form.hasFocusableRows()
		}}
	}
	r.focus.SetStops(stops...)
	return r
}

func (f *Form) hasFocusableRows() bool {
	for i := range f.rows {
		if f.focusableAt(i) {
			return true
		}
	}
	return false
}

func (f *Form) minDrawHeight(w int) int {
	minimum := 0
	for _, row := range f.rows {
		h := row.Height(w)
		if sh, ok := row.(Shrinkable); ok {
			h = min(h, sh.MinDrawHeight())
		}
		minimum = max(minimum, h)
	}
	return minimum
}

func (r *ColumnsRow) widths(w int) ([]int, bool) {
	minimum, flexible := max(0, len(r.columns)-1), 0
	for _, column := range r.columns {
		if column.Width > 0 {
			minimum += column.Width
		} else {
			minimum += max(1, column.MinWidth)
			flexible++
		}
	}
	widths := make([]int, len(r.columns))
	stacked := w < minimum
	remaining := max(0, w-minimum)
	for i, column := range r.columns {
		widths[i] = column.Width
		if stacked {
			widths[i] = max(0, w)
		} else if column.Width <= 0 {
			extra := remaining / max(1, flexible)
			widths[i] = max(1, column.MinWidth) + extra
			remaining -= extra
			flexible--
		}
	}
	return widths, stacked
}

func (r *ColumnsRow) Height(w int) int {
	widths, stacked := r.widths(w)
	height := 0
	r.minimum = 0
	for i, form := range r.forms {
		h := form.totalHeight(widths[i])
		minimum := form.minDrawHeight(widths[i])
		if stacked {
			height += h
			r.minimum += minimum
		} else {
			height = max(height, h)
			r.minimum = max(r.minimum, minimum)
		}
	}
	return height
}

func (r *ColumnsRow) MinDrawHeight() int  { return max(1, r.minimum) }
func (r *ColumnsRow) SetDrawHeight(h int) { r.height = h }
func (r *ColumnsRow) Focusable() bool {
	for _, form := range r.forms {
		if form.hasFocusableRows() {
			return true
		}
	}
	return false
}
func (r *ColumnsRow) Focus(v bool)      { r.focus.Focus(v) }
func (r *ColumnsRow) Focused() bool     { return r.focus.Focused() }
func (r *ColumnsRow) FocusEntry(v bool) { r.focus.FocusEntry(v) }

func (r *ColumnsRow) Layout(x, y, w int) {
	h := r.Height(w)
	if r.height >= 0 {
		h = r.height
	}
	next := core.Rect{X: x, Y: y, W: max(0, w), H: max(0, h)}
	if next != r.rect {
		r.CancelMouseDrag()
		r.rect = next
	}
	widths, stacked := r.widths(w)
	remaining := h
	remainingMinimum := r.minimum
	for i, form := range r.forms {
		height := h
		if stacked {
			remainingMinimum -= form.minDrawHeight(widths[i])
			height = min(form.totalHeight(widths[i]), max(0, remaining-remainingMinimum))
			if h < r.minimum {
				height = 0
				if i == r.focus.Selected() {
					height = h
				}
			}
		}
		form.SetBounds(x, y, widths[i], height)
		if stacked {
			y += height
			remaining -= height
		} else {
			x += widths[i] + 1
		}
	}
}

func (r *ColumnsRow) Draw(s tcell.Screen, focused bool) {
	r.Focus(focused)
	for _, form := range r.forms {
		form.Draw(s)
	}
}

func (r *ColumnsRow) active() *Form {
	if i := r.focus.Selected(); i >= 0 && i < len(r.forms) {
		return r.forms[i]
	}
	return nil
}

func (r *ColumnsRow) HandleKey(ev *tcell.EventKey) bool {
	for _, form := range r.forms {
		if form.OverlayActive() {
			return form.HandleKey(ev)
		}
	}
	if form := r.active(); form != nil && form.HandleKey(ev) {
		return true
	}
	if core.TabDirection(ev) != 0 {
		return r.focus.HandleNavigation(ev)
	}
	switch ev.Key() {
	case tcell.KeyDown:
		return r.focus.HandleNavigation(tcell.NewEventKey(tcell.KeyTab, "", 0))
	case tcell.KeyUp:
		return r.focus.HandleNavigation(tcell.NewEventKey(tcell.KeyBacktab, "", 0))
	}
	return false
}

func (r *ColumnsRow) HandleMouse(ev *tcell.EventMouse) bool {
	if ev.Buttons() == tcell.ButtonNone {
		r.gesture.Release()
		for _, form := range r.forms {
			form.HandleMouse(ev)
		}
		return false
	}
	if r.gesture.Route(ev, func(ev *tcell.EventMouse, i int) { r.forms[i].HandleMouse(ev) }) {
		return true
	}
	for i, form := range r.forms {
		if form.OverlayActive() {
			r.gesture.Arm(ev, i)
			if form.HandleMouse(ev) || form.OverlayActive() || r.gesture.Cancelled() {
				return true
			}
			r.gesture.Release()
		}
	}
	for i, form := range r.forms {
		if form.Bounds().Contains(ev.Position()) {
			r.gesture.Arm(ev, i)
			r.focus.Select(i)
			if ev.Buttons() == tcell.Button1 {
				r.focus.Focus(true)
			}
			form.HandleMouse(ev)
			return true
		}
	}
	return false
}

func (r *ColumnsRow) CancelMouseDrag() {
	r.gesture.Cancel()
	for _, form := range r.forms {
		form.CancelMouseDrag()
	}
}

func (r *ColumnsRow) resetInteraction() { r.gesture.Release() }

func (r *ColumnsRow) OverlayActive() bool {
	for _, form := range r.forms {
		if form.OverlayActive() {
			return true
		}
	}
	return false
}
func (r *ColumnsRow) DrawOverlay(s tcell.Screen) {
	for _, form := range r.forms {
		form.DrawOverlay(s)
	}
}
func (r *ColumnsRow) FocusedClipboardTarget() core.ClipboardTarget {
	if form := r.active(); form != nil && form.Bounds().W > 0 && form.Bounds().H > 0 {
		return form.FocusedClipboardTarget()
	}
	return nil
}
func (r *ColumnsRow) FocusClipboardTargetAt(x, y int) bool {
	if r.OverlayActive() || !r.rect.Contains(x, y) {
		return false
	}
	for i, form := range r.forms {
		if form.FocusCopyableAt(x, y) {
			r.focus.Select(i)
			return true
		}
	}
	return false
}
func (r *ColumnsRow) FocusedField() Field {
	if form := r.active(); form != nil {
		return form.FocusedField()
	}
	return nil
}
func (r *ColumnsRow) FocusField(field Field) bool {
	for i, form := range r.forms {
		if form.FocusField(field) {
			r.focus.Select(i)
			return true
		}
	}
	return false
}
