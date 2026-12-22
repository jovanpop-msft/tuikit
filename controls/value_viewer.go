package controls

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls/editor"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// valueViewerW and valueViewerLines size the popup, which is centred on the
// screen rather than on its host's rect so it reads as a modal even over a
// small grid.
const valueViewerW = 60
const valueViewerLines = 8

// ValueViewer is a modal popup showing one value in full: a read-only,
// word-wrapped Editor (navigable, selectable, copyable) in a titled box over the
// dimmed screen, with a hint and a "[ Close ]" button on its last row. DataGrid
// holds one for its "Show Value"; a host can hold its own for any long text.
//
// Only Escape or Close dismiss it: a stray click must not lose a long value
// part-way through reading or selecting it. While showing it takes every key and
// mouse event (see OverlayActive). The zero value is ready to use.
type ValueViewer struct {
	title  string
	editor *editor.Editor
	open   bool

	// closeRect is the "[ Close ]" button's screen position, laid out by
	// DrawOverlay (the popup is screen-centred, so it isn't known before) and
	// hit-tested by HandleMouse.
	closeRect core.Rect

	// gesture records which zone took the held Button1 press, hit-tested on
	// the fresh press only. tcell resends Button1 on every motion while held,
	// so testing Close on each event read a selection drag that crossed it as
	// a click and closed the popup mid-selection. A press on Close closes the
	// popup and stays armed to its release, so the resends don't land on
	// whatever is underneath as fresh clicks.
	gesture core.Gesture[viewerZone]
}

// viewerZone is a ValueViewer press zone: the text (its Editor), the Close
// button, or the rest of the popup (border, hint), which takes no action.
type viewerZone int

const (
	viewerInert viewerZone = iota
	viewerText
	viewerClose
)

// Show opens the popup on text, titled title, with the caret at the start.
func (v *ValueViewer) Show(title, text string) {
	v.show(title, text, false)
}

func (v *ValueViewer) show(title, text string, preservePress bool) {
	if v.editor == nil {
		v.editor = editor.NewEditor(nil)
		v.editor.SetGutterVisible(false)
		v.editor.SetWrapMode(true)
		v.editor.SetReadOnly(true)
	}
	v.title = title
	v.editor.SetText(text)
	v.editor.Focus(true)
	// Retire a visible source's capture, but reset a later showing: a press
	// may have closed it without delivering its release while hidden.
	// A menu callback can prove its parent's original press is still held.
	if v.open || preservePress {
		v.gesture.Cancel()
	} else {
		v.gesture.Release()
	}
	v.open = true
}

// Close hides the popup. A host whose content the popup was showing calls it
// when that content is replaced: Escape and Close are the only ways out from
// the UI, so a popup left open strands itself over stale text while it still
// claims every key and mouse event.
func (v *ValueViewer) Close() {
	v.open = false
	v.closeRect = core.Rect{}
}

// Title returns the popup's title, as last passed to Show.
func (v *ValueViewer) Title() string { return v.title }

// Text returns the value shown, as last passed to Show ("" before the first).
func (v *ValueViewer) Text() string {
	if v.editor == nil {
		return ""
	}
	return v.editor.Text()
}

// OverlayActive reports whether the popup is showing. A host must give it every
// key and mouse event while true: it is positioned independently of the host's
// rect, so position- or focus-based routing would hand its input to whatever
// sits under those coordinates.
func (v *ValueViewer) OverlayActive() bool { return v.open }

// valueViewerCloseLabel is the popup's dismiss button, at the right end of the hint row.
func valueViewerCloseLabel() string { return "[ " + Strings.ViewerClose + " ]" }

// DrawOverlay draws the popup, if showing. Call after everything else in the
// frame has drawn.
func (v *ValueViewer) DrawOverlay(s tcell.Screen) {
	if !v.open {
		return
	}
	sw, sh := s.Size()
	w := min(sw, valueViewerW, max(20, sw-4))
	h := min(sh, valueViewerLines+4)
	v.closeRect = core.Rect{}
	if w < 4 || h < 3 {
		v.editor.SetBounds(0, 0, 0, 0)
		return
	}
	x := max(0, (sw-w)/2)
	y := max(0, (sh-h)/2)
	rect := core.Rect{X: x, Y: y, W: w, H: h}

	p := theme.Active()
	core.DimBehindPopup(s, p.DialogOverlay)
	core.FillRect(s, rect, ' ', theme.StyleDialog())
	borderSt := theme.On(p.DialogBg, p.DialogBorder)
	titleSt := theme.StyleDialogTitle(theme.StyleDialog()).Bold(true)
	core.DrawBoxTitle(s, rect, v.title, borderSt, titleSt)

	v.editor.SetBounds(x+2, y+1, w-4, max(0, h-4))
	v.editor.Draw(s)

	// Hint text and the Close button share the last row: the button is right-aligned
	// and the hint clipped to what is left, so they can't overlap.
	label := valueViewerCloseLabel()
	btnW := min(core.DisplayWidth(label), max(0, w-4))
	v.closeRect = core.Rect{X: x + w - 2 - btnW, Y: y + h - 2, W: btnW, H: 1}
	core.DrawTextClipped(s, x+2, y+h-2, w-6-btnW, theme.StyleDialogDim(), Strings.ViewerHint)
	btnSt := theme.StyleActiveBlock().Bold(true)
	core.DrawTextClipped(s, v.closeRect.X, v.closeRect.Y, btnW, btnSt, label)
}

// HandleKey takes every key while the popup is showing: Escape closes it, the
// rest go to its Editor. It returns false only when the popup is not showing.
func (v *ValueViewer) HandleKey(ev *tcell.EventKey) bool {
	if !v.open {
		return false
	}
	if ev.Key() == tcell.KeyEscape {
		v.Close()
		return true
	}
	v.editor.HandleKey(ev)
	return true
}

// CancelMouseDrag releases the popup and editor gestures without closing it
// or changing the text selection and scroll.
func (v *ValueViewer) CancelMouseDrag() {
	v.gesture.Release()
	if v.editor != nil {
		v.editor.CancelMouseDrag()
	}
}

// HandleMouse takes every mouse event while the popup is showing, and the rest
// of the gesture whose press closed it (see gesture). A click outside the
// Editor and Close is swallowed and the popup stays open; only a fresh press
// on Close closes it, never a drag that started elsewhere and crosses it. It
// returns false otherwise.
func (v *ValueViewer) HandleMouse(ev *tcell.EventMouse) bool {
	if ev.Buttons() == tcell.ButtonNone {
		zone, held := v.gesture.Owner()
		v.gesture.Release()
		wasClose := held && zone == viewerClose
		// The Editor holds its own gesture for a selection drag, which must
		// end wherever the release lands.
		if v.editor != nil {
			v.editor.HandleMouse(ev)
		}
		return v.open || wasClose
	}
	if v.gesture.Route(ev, v.routeDrag) {
		return true
	}
	if !v.open {
		return false
	}
	if ev.Buttons() == tcell.Button1 {
		px, py := ev.Position()
		switch {
		case v.closeRect.Contains(px, py):
			v.Close()
			v.gesture.Arm(ev, viewerClose)
		case v.editor.Bounds().Contains(px, py):
			v.gesture.Arm(ev, viewerText)
			v.editor.HandleMouse(ev)
		default:
			// The border or hint: a press there that drifts onto Close must
			// not close the popup either.
			v.gesture.Arm(ev, viewerInert)
		}
		return true
	}
	v.editor.HandleMouse(ev)
	return true
}

// routeDrag delivers a held Button1 to the zone its press claimed: the Editor
// extends its selection (it routes off-rect motion itself and clamps), and
// Close and the inert zones swallow it.
func (v *ValueViewer) routeDrag(ev *tcell.EventMouse, z viewerZone) {
	if z == viewerText && v.open {
		v.editor.HandleMouse(ev)
	}
}

// HasSelection and the SelectedText, Cut, Paste and SelectAll beside it make
// *ValueViewer a core.ClipboardTarget over its read-only Editor. HasSelection
// is false while the popup is not showing, so a host falling back to its own
// copy keeps doing so.
func (v *ValueViewer) HasSelection() bool {
	return v.open && v.editor.HasSelection()
}

func (v *ValueViewer) SelectedText() string {
	if !v.open {
		return ""
	}
	return v.editor.SelectedText()
}

// Cut returns "" and removes nothing: the popup is read-only. "" tells the host
// nothing was cut, so it neither overwrites the clipboard nor reports a cut
// (Copy is the way to take the text).
func (v *ValueViewer) Cut() string { return "" }

// Paste is a no-op: the popup is read-only.
func (v *ValueViewer) Paste(text string) {}

// CanCopy, CanCut and CanPaste implement core.ClipboardTarget: the popup is
// read-only, copied from while it shows.
func (v *ValueViewer) CanCopy() bool      { return v.HasSelection() }
func (v *ValueViewer) CanCut() bool       { return false }
func (v *ValueViewer) CanPaste() bool     { return false }
func (v *ValueViewer) CanSelectAll() bool { return v.open }

func (v *ValueViewer) SelectAll() {
	if v.open {
		v.editor.SelectAll()
	}
}
