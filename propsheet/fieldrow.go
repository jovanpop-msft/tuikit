package propsheet

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

// Field is a widget borrowed by an ordinary Form.
type Field interface {
	core.Focusable
	core.Bounded
	core.KeyHandler
	core.MouseHandler
	SetBounds(x, y int)
	Draw(tcell.Screen)
}

// FieldRow borrows a native field for an ordinary Form, preserving its value,
// callbacks and clipboard identity. It does not supply PropertySheet dirty
// tracking or read-only value presentation.
type FieldRow struct {
	Field
	width int
	rect  core.Rect
}

// NewFieldRow borrows a field, retaining its requested input width.
func NewFieldRow(field Field) *FieldRow {
	r := &FieldRow{Field: field}
	if sized, ok := field.(interface{ Width() int }); ok {
		r.width = sized.Width()
	}
	return r
}

func (r *FieldRow) Height(int) int {
	if sized, ok := r.Field.(interface{ Height() int }); ok {
		return max(1, sized.Height())
	}
	return 1
}

func (r *FieldRow) Layout(x, y, w int) {
	r.rect = core.Rect{X: x, Y: y, W: max(0, w), H: r.Height(w)}
	r.Field.SetBounds(x, y)
	if sized, ok := r.Field.(interface {
		Width() int
		SetWidth(int)
	}); ok {
		overhead := r.Field.Bounds().W - sized.Width()
		sized.SetWidth(max(1, min(r.width, w-overhead)))
	}
}

func (r *FieldRow) Focusable() bool {
	e, ok := r.Field.(core.Enabler)
	return !ok || e.Enabled()
}

// HitTest preserves the native field's editable region, excluding its label.
func (r *FieldRow) HitTest(x, y int) bool {
	if hit, ok := r.Field.(interface{ HitTest(int, int) bool }); ok {
		return hit.HitTest(x, y)
	}
	return r.Field.Bounds().Contains(x, y)
}

func (r *FieldRow) Draw(s tcell.Screen, focused bool) {
	r.Focus(focused && r.Focusable())
	clip := core.NewClipScreen(s)
	clip.SetClip(r.rect)
	r.Field.Draw(clip)
}

func (r *FieldRow) HandleMouse(ev *tcell.EventMouse) bool {
	handled := r.Field.HandleMouse(ev)
	if ev.Buttons() == tcell.ButtonNone {
		if c, ok := r.Field.(core.DragCanceller); ok {
			c.CancelMouseDrag()
		}
	}
	return handled
}

// CancelMouseDrag drops the borrowed field's capture without moving its caret.
func (r *FieldRow) CancelMouseDrag() {
	if c, ok := r.Field.(core.DragCanceller); ok {
		c.CancelMouseDrag()
	} else {
		r.Field.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	}
}

func (r *FieldRow) OverlayActive() bool {
	o, ok := r.Field.(core.Overlay)
	return ok && o.OverlayActive()
}

func (r *FieldRow) DrawOverlay(s tcell.Screen) {
	if o, ok := r.Field.(core.Overlay); ok {
		o.DrawOverlay(s)
	}
}

func (r *FieldRow) FocusedClipboardTarget() core.ClipboardTarget {
	if !r.Focusable() {
		return nil
	}
	target, _ := r.Field.(core.ClipboardTarget)
	return target
}
