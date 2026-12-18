package propsheet

import (
	"slices"
	"strconv"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/dialogs"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/widgets"
)

// FormDialog hosts one persistent Form and a modal button row. The caller
// supplies fields, button actions and validation; the dialog owns their layout,
// focus ring, clipboard routing and mouse capture.
type FormDialog struct {
	dialogs.ModalDialog
	Form    *Form
	Buttons []string

	// InitialButton is -1 for the first field, or a button index.
	InitialButton        int
	PaddingX, PaddingTop int
	StatusLine           bool
	Status               string
	StatusError          bool
	OnButton             func(int)
	OnCancel             func()
	buttonsFocused       bool
	gesture              core.Gesture[core.Focusable]
	mouseDepth           int
}

// NewFormDialog borrows form for the dialog's lifetime. It starts at the first
// eligible field and uses one cell of horizontal and top padding.
func NewFormDialog(title string, w, h int, form *Form, buttons []string) *FormDialog {
	d := &FormDialog{
		Form: form, Buttons: buttons, InitialButton: -1,
		PaddingX: 1, PaddingTop: 1,
	}
	d.InitModal(title, w, h)
	d.syncButtons()
	return d
}

func (d *FormDialog) syncButtons() {
	group := d.ButtonGroup()
	if group != nil && slices.Equal(group.Labels(), d.Buttons) {
		return
	}
	actions := make([]widgets.ButtonAction, len(d.Buttons))
	for i, label := range d.Buttons {
		actions[i] = widgets.ButtonAction{
			ID: widgets.ButtonID(strconv.Itoa(i)), Label: label,
			Run: func() { d.fireButton(i) },
		}
	}
	if group == nil {
		group = widgets.NewButtonGroup(actions)
		group.SetOptions(dialogs.ModalButtonOptions("0", d.cancel, d.focusForm))
		d.SetButtonGroup(group)
	} else {
		group.SetActions(actions)
	}
	group.Focus(d.buttonsFocused)
}

// Show resets interaction, retaining the actual rows, values and callbacks.
func (d *FormDialog) Show() {
	d.Form.Reset()
	if d.mouseDepth > 0 {
		d.gesture.Cancel()
	} else {
		d.gesture.Release()
	}
	d.syncButtons()
	d.ModalDialog.Show()
	d.ButtonGroup().SetFocusedID("0")
	d.buttonsFocused = d.InitialButton >= 0 && len(d.Buttons) > 0
	if d.buttonsFocused {
		d.ButtonGroup().SetFocusedID(widgets.ButtonID(strconv.Itoa(core.Clamp(d.InitialButton, 0, len(d.Buttons)-1))))
	} else {
		d.Form.Focus(true)
		if d.Form.FocusedRow() == nil && len(d.Buttons) > 0 {
			d.buttonsFocused = true
			d.Form.Focus(false)
		}
	}
	d.ButtonGroup().Focus(d.buttonsFocused)
	d.layout()
}

// Hide retires input before the retained form leaves the modal stack.
func (d *FormDialog) Hide() {
	d.CancelMouseDrag()
	d.Form.Focus(false)
	d.ModalDialog.Hide()
}

// CancelMouseDrag retires the dialog's and its form's held input until release.
func (d *FormDialog) CancelMouseDrag() {
	d.gesture.Cancel()
	d.Form.CancelMouseDrag()
	d.ButtonGroup().CancelMouseDrag()
}

// Relayout fits both the modal and its persistent body to a resized screen.
func (d *FormDialog) Relayout() {
	d.ModalDialog.Relayout()
	d.layout()
}

func (d *FormDialog) layout() {
	inner := d.InnerRect()
	x, y := inner.X+max(0, d.PaddingX), inner.Y+max(0, d.PaddingTop)
	bottom := d.ButtonRowY() - 1
	if d.StatusLine {
		bottom -= 2
	}
	r := core.Rect{X: x, Y: y, W: max(0, inner.W-2*max(0, d.PaddingX)), H: max(0, bottom-y)}
	if r != d.Form.Bounds() {
		d.CancelMouseDrag()
		d.Form.SetBounds(r.X, r.Y, r.W, r.H)
	}
}

// FocusedButton returns the button holding focus, or -1 while the form does.
func (d *FormDialog) FocusedButton() int {
	if d.Visible() && d.buttonsFocused {
		i, err := strconv.Atoi(string(d.ButtonGroup().FocusedID()))
		if err == nil && i < len(d.Buttons) {
			return i
		}
	}
	return -1
}

// Draw lays out and draws the form and footer, then the form's overlays.
func (d *FormDialog) Draw(s tcell.Screen) {
	if !d.Visible() {
		return
	}
	d.DrawBase(s)
	d.layout()
	d.Form.Draw(s)
	if d.StatusLine {
		inner := d.InnerRect()
		style := theme.StyleDialogDim()
		if d.StatusError {
			style = theme.StyleDialogWarning()
		}
		core.DrawTextClipped(s, inner.X+1, d.ButtonRowY()-3, max(0, inner.W-2), style, d.Status)
	}
	d.DrawSeparator(s)
	d.syncButtons()
	d.ButtonGroup().Focus(d.buttonsFocused)
	d.DrawButtonGroup(s)
	d.Form.DrawOverlay(s)
}

func (d *FormDialog) focusForm(dir int) {
	var found bool
	if dir > 0 {
		found = d.Form.FocusFirst()
	} else {
		found = d.Form.FocusLast()
	}
	if !found && len(d.Buttons) > 0 {
		return
	}
	d.buttonsFocused = false
	d.ButtonGroup().SetFocusedID("0")
	d.ButtonGroup().Focus(false)
	d.Form.Focus(true)
}

func (d *FormDialog) fireButton(i int) {
	if i >= 0 && i < len(d.Buttons) && d.OnButton != nil {
		d.OnButton(i)
	}
}

func (d *FormDialog) cancel() {
	if d.OnCancel != nil {
		d.OnCancel()
	} else {
		d.Hide()
	}
}

// HandleKey gives the focused row first refusal and wraps through the footer.
func (d *FormDialog) HandleKey(ev *tcell.EventKey) bool {
	if !d.Visible() {
		return false
	}
	d.CancelMouseDrag()
	d.syncButtons()
	if d.buttonsFocused {
		d.ButtonGroup().Focus(true)
		return d.ButtonGroup().HandleKey(ev)
	}
	return dialogs.FieldRingKey(ev, d.Form, func() { d.fireButton(0) }, d.cancel, func(dir int) {
		if len(d.Buttons) > 0 {
			d.Form.Focus(false)
			d.buttonsFocused = true
			d.ButtonGroup().Focus(true)
		} else {
			d.focusForm(dir)
		}
	})
}

// HandleMouse retains the press owner ahead of overlays and position tests.
func (d *FormDialog) HandleMouse(ev *tcell.EventMouse) bool {
	if !d.Visible() {
		return false
	}
	d.mouseDepth++
	defer func() { d.mouseDepth-- }()
	d.TrackPress(ev)
	if ev.Buttons() == tcell.ButtonNone {
		d.gesture.Release()
		d.Form.HandleMouse(ev)
		return true
	}
	if d.gesture.Route(ev, func(ev *tcell.EventMouse, owner core.Focusable) {
		if owner == d.Form {
			d.Form.HandleMouse(ev)
		}
	}) {
		return true
	}
	if d.Form.OverlayActive() {
		d.gesture.Arm(ev, d.Form)
		if d.Form.HandleMouse(ev) {
			return true
		}
		d.gesture.Release()
	}
	if d.ConsumeOutsideClick(ev) {
		d.gesture.Arm(ev, nil)
		return true
	}
	d.syncButtons()
	if ev.Buttons() == tcell.Button1 && d.FreshPress(ev) && d.ButtonGroup().HitTest(ev.Position()) {
		d.gesture.Arm(ev, nil)
		d.Form.Focus(false)
		d.buttonsFocused = true
		d.HandleButtonGroupMouse(ev)
		return true
	}
	x, y := ev.Position()
	if !d.Form.Bounds().Contains(x, y) {
		d.gesture.Arm(ev, nil)
		return true
	}
	d.gesture.Arm(ev, d.Form)
	if ev.Buttons() == tcell.Button1 {
		d.buttonsFocused = false
		d.Form.Focus(true)
	}
	d.Form.HandleMouse(ev)
	return true
}

// FocusClipboardTargetAt focuses the actual copyable row and its parent zone.
func (d *FormDialog) FocusClipboardTargetAt(x, y int) bool {
	if !d.Visible() || !d.Form.FocusCopyableAt(x, y) {
		return false
	}
	d.buttonsFocused = false
	d.Form.Focus(true)
	return true
}

// FocusedClipboardTarget returns the native focused child, never a hidden row.
func (d *FormDialog) FocusedClipboardTarget() core.ClipboardTarget {
	if !d.Visible() || d.buttonsFocused {
		return nil
	}
	return d.Form.FocusedClipboardTarget()
}
