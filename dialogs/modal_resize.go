package dialogs

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

// modalResize is a ModalDialog's opt-in user resize (EnableUserResize).
type modalResize struct {
	minW, minH int
	dragging   bool // a grip drag is held
	// userSized is set by the first grip drag of a showing: from then on the
	// dialog keeps the user's size and top-left, and FitSize is ignored.
	userSized bool
}

// resizeGrip is drawn over the bottom-right border corner of a resizable dialog.
const resizeGrip = '◢'

// EnableUserResize lets the user resize the dialog by dragging the grip on its
// bottom-right corner, never below minW×minH. The dialog's HandleMouse must call
// ResizeDrag first.
func (d *ModalDialog) EnableUserResize(minW, minH int) {
	d.resize = &modalResize{minW: minW, minH: minH}
}

// ResizeDrag handles a grip drag: a fresh Button1 on the grip starts it, and
// every Button1 until the release moves the corner to the pointer, wherever the
// pointer is, so HandleMouse calls it before ConsumeOutsideClick, which would
// take a drag outside the box. It reports whether it took ev.
func (d *ModalDialog) ResizeDrag(ev *tcell.EventMouse) bool {
	r := d.resize
	if r == nil || !d.visible {
		return false
	}
	d.TrackPress(ev)
	switch ev.Buttons() {
	case tcell.ButtonNone:
		took := r.dragging
		r.dragging = false
		return took
	case tcell.Button1:
	default:
		return false
	}
	mx, my := ev.Position()
	if !r.dragging {
		if !d.fresh || mx != d.rect.Right()-1 || my != d.rect.Bottom()-1 {
			return false
		}
		r.dragging, d.fresh = true, false
	}
	r.userSized = true
	d.reqW = max(r.minW, mx-d.rect.X+1)
	d.reqH = max(r.minH, my-d.rect.Y+1)
	d.recentre()
	return true
}

// FitSize is SetSize for a size the dialog computes from its content: ignored
// once the user has resized the dialog in this showing.
func (d *ModalDialog) FitSize(w, h int) {
	if d.userSized() {
		return
	}
	d.SetSize(w, h)
}

func (d *ModalDialog) userSized() bool { return d.resize != nil && d.resize.userSized }

// placeUserSized is recentre for a user-sized dialog: the top-left stays where
// the user's drag left it, moved only as far as the screen needs, so the grip
// follows the pointer instead of the box re-centring under it.
func (d *ModalDialog) placeUserSized(sw, sh int) bool {
	if d.resize == nil || !d.resize.userSized {
		return false
	}
	d.rect.W = min(d.reqW, sw)
	d.rect.H = min(d.reqH, sh)
	d.rect.X = core.Clamp(d.rect.X, 0, sw-d.rect.W)
	d.rect.Y = core.Clamp(d.rect.Y, 0, sh-d.rect.H)
	return true
}

// resetResize clears the drag and the user size, for a new showing.
func (d *ModalDialog) resetResize() {
	if d.resize != nil {
		d.resize.dragging, d.resize.userSized = false, false
	}
}

func (d *ModalDialog) drawResizeGrip(s tcell.Screen, st tcell.Style) {
	if d.resize != nil && d.rect.W > 1 && d.rect.H > 1 {
		core.PutRune(s, d.rect.Right()-1, d.rect.Bottom()-1, resizeGrip, st)
	}
}
