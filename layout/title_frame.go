package layout

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

// TitleFrameChild is the content borrowed by a TitleFrame. Draw paints only
// content; DrawOverlay paints on the host screen after frame composition. A
// child that also has Focus(bool) receives each SetActive value.
type TitleFrameChild interface {
	SetBounds(x, y, w, h int)
	Draw(tcell.Screen)
	DrawOverlay(tcell.Screen)
}

// TitleFrameHeader replaces the plain title bar with a host-built header row,
// such as a controls.HeaderBar with data and a raised action.
type TitleFrameHeader interface {
	SetBounds(x, y, w, h int)
	Draw(tcell.Screen)
}

// TitleFrame lays out and draws an optional title row above one child. The
// host keeps responsibility for the child's input routing and lifetime;
// HandleHeaderMouse routes the title row's own hit targets.
type TitleFrame struct {
	child    TitleFrameChild
	header   TitleFrameHeader
	rect     core.Rect
	titleRow core.Rect
	body     core.Rect
	active   bool
	noTitle  bool
	placed   bool
}

// NewTitleFrame binds an existing, non-nil child for the frame's lifetime.
func NewTitleFrame(child TitleFrameChild) *TitleFrame {
	return &TitleFrame{child: child}
}

// SetBounds reserves one title row when the frame shows one and there is any
// height, and gives the child the rest.
func (f *TitleFrame) SetBounds(x, y, w, h int) {
	w, h = max(0, w), max(0, h)
	f.rect = core.Rect{X: x, Y: y, W: w, H: h}
	f.placed = true
	rows := 0
	if !f.noTitle {
		rows = min(1, h)
	}
	f.titleRow = core.Rect{X: x, Y: y, W: w, H: rows}
	if f.header != nil {
		f.header.SetBounds(x, y, w, rows)
	}
	f.body = core.Rect{X: x, Y: y + rows, W: w, H: h - rows}
	f.child.SetBounds(f.body.X, f.body.Y, f.body.W, f.body.H)
}

// SetTitleRow shows or hides the title row. A placed frame lays out again at
// once, so the child never keeps a body that overlaps or misses the row.
func (f *TitleFrame) SetTitleRow(show bool) {
	if f.noTitle == !show {
		return
	}
	f.noTitle = !show
	if f.placed {
		f.SetBounds(f.rect.X, f.rect.Y, f.rect.W, f.rect.H)
	}
}

// SetHeader draws h in the title row instead of the plain title bar, placed
// at the row now; nil restores the plain title bar.
func (f *TitleFrame) SetHeader(h TitleFrameHeader) {
	f.header = h
	if h != nil {
		h.SetBounds(f.titleRow.X, f.titleRow.Y, f.titleRow.W, f.titleRow.H)
	}
}

// HandleHeaderMouse gives a press to a host header that owns its hit targets,
// such as controls.HeaderBar and its raised action. fresh is the host router's
// fresh-press verdict. It reports false while the title row is hidden or the
// header has no mouse handling, so the host routes the event on.
func (f *TitleFrame) HandleHeaderMouse(ev *tcell.EventMouse, fresh bool) bool {
	h, ok := f.header.(interface {
		HandleMouseWithFresh(*tcell.EventMouse, bool) bool
	})
	if !ok || f.titleRow.H == 0 {
		return false
	}
	return h.HandleMouseWithFresh(ev, fresh)
}

// Bounds returns the whole frame, title row included, for host hit-testing.
func (f *TitleFrame) Bounds() core.Rect { return f.rect }

// Body returns the child's rectangle.
func (f *TitleFrame) Body() core.Rect { return f.body }

// Active returns the activation value SetActive last applied.
func (f *TitleFrame) Active() bool { return f.active }

// SetActive applies the host's activation to the plain title and, when the
// child can take focus, to the child. A host header carries its own state.
func (f *TitleFrame) SetActive(active bool) {
	f.active = active
	if c, ok := f.child.(interface{ Focus(bool) }); ok {
		c.Focus(active)
	}
}

// DrawContent paints the title row and clips the child's content to the body.
// title is ignored while a header is set.
func (f *TitleFrame) DrawContent(s tcell.Screen, title string) {
	if f.titleRow.H > 0 {
		if f.header != nil {
			f.header.Draw(s)
		} else {
			DrawTitleBar(s, f.titleRow, title, f.active, "")
		}
	}
	clip := core.NewClipScreen(s)
	clip.SetClip(f.body)
	f.child.Draw(clip)
}

// DrawOverlay paints the child's overlay without the body clip.
func (f *TitleFrame) DrawOverlay(s tcell.Screen) {
	f.child.DrawOverlay(s)
}
