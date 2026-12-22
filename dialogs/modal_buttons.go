package dialogs

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/widgets"
)

// SetButtonGroup binds the actual retained action group to the modal footer.
// The modal remains the authority for fresh presses and showing lifetime.
// While task progress is attached, the replacement takes effect on detach.
func (d *ModalDialog) SetButtonGroup(group *widgets.ButtonGroup) {
	if p := d.taskProgress; p != nil {
		if group != p.buttons {
			p.previous = group
		}
		return
	}
	if d.buttonGroup != nil {
		d.buttonGroup.CancelMouseDrag()
	}
	d.buttonGroup = group
	if group != nil {
		if !d.press.Held() && d.buttonDispatch == 0 {
			id := group.FocusedID()
			group.Reset()
			group.SetFocusedID(id)
		}
		group.Focus(true)
		d.layoutButtonGroup()
	}
}

func (d *ModalDialog) ButtonGroup() *widgets.ButtonGroup { return d.buttonGroup }

func (d *ModalDialog) layoutButtonGroup() {
	if d.buttonGroup == nil {
		return
	}
	y, inner := d.ButtonRowY(), d.InnerRect()
	h := max(0, min(2, inner.Bottom()-y))
	if y < inner.Y {
		h = 0
	}
	d.buttonGroup.SetBounds(d.rect.X+2, y, max(0, d.rect.W-4), h)
}

// DrawButtonGroup clears clamped content before drawing the registered footer.
// Status/spinners in its Layout().GapX/GapW are drawn afterward.
func (d *ModalDialog) DrawButtonGroup(s tcell.Screen) {
	if d.buttonGroup == nil {
		return
	}
	d.layoutButtonGroup()
	d.clearButtonRows(s)
	d.buttonGroup.Draw(s)
}

// HandleButtonGroupMouse consumes a hit before invoking its action, including
// actions that replace the footer or reopen the dialog synchronously.
func (d *ModalDialog) HandleButtonGroupMouse(ev *tcell.EventMouse) bool {
	d.TrackPress(ev)
	group := d.buttonGroup
	if !d.visible || group == nil {
		return false
	}
	fresh := d.fresh
	if ev.Buttons() == tcell.Button1 && group.HitTest(ev.Position()) {
		d.fresh = false
	}
	if !d.rect.Contains(ev.Position()) && ev.Buttons() != tcell.ButtonNone {
		return false
	}
	d.buttonDispatch++
	defer func() { d.buttonDispatch-- }()
	return group.HandleMouseWithFresh(ev, fresh)
}

// ModalButtonOptions preserves the ordinary field/footer traversal. A nil leave
// callback selects the wrapping, buttons-only modal keyboard instead.
func ModalButtonOptions(defaultID widgets.ButtonID, cancel func(), leave func(int)) widgets.ButtonGroupOptions {
	o := widgets.ButtonGroupOptions{
		Alignment: widgets.ButtonAlignRight, StylePreset: widgets.ButtonStyleModal,
		DefaultID: defaultID, OnCancel: cancel,
		DisabledPressPolicy: widgets.DisabledPressNotify,
		KeyboardPolicy: widgets.ButtonKeyboardPolicy{
			Wrap: leave == nil, SkipDisabled: true, ConsumeBoundary: true,
		},
	}
	if leave != nil {
		o.OnLeave = func(req widgets.LeaveRequest) bool {
			dir := 1
			if req.Reverse {
				dir = -1
			}
			leave(dir)
			return true
		}
	}
	return o
}

func modalButtonBounds(rect core.Rect, y int) core.Rect {
	return core.Rect{X: rect.X + 2, Y: y, W: rect.W - 4, H: 2}
}
