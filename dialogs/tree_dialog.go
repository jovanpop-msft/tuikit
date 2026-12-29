package dialogs

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

// TreeDialogView is what a TreeDialog hosts: a framed, scrolling tree such as
// controls.TreeView (dialogs does not import controls; README.md § Dependency
// direction). PreferredWidth and RowCount size the dialog; CopyTarget is what
// Copy takes, nil for none.
type TreeDialogView interface {
	core.Focusable
	SetBounds(x, y, w, h int)
	Bounds() core.Rect
	Draw(s tcell.Screen)
	HandleKey(ev *tcell.EventKey) bool
	HandleMouse(ev *tcell.EventMouse) bool
	PreferredWidth(maxWidth int) int
	RowCount() int
	CopyTarget() core.ClipboardTarget
	NodeIDAt(mx, my int) (int, bool)
	SelectID(id int)
}

// TreeDialogSpec configures a TreeDialog.
type TreeDialogSpec struct {
	Title string
	// Buttons is the button row, in order; the last closes the dialog without
	// calling OnButton. At least one.
	Buttons []string
	// OnButton runs button b (any but the last) and reports whether the dialog
	// should close; it runs before the close.
	OnButton func(b int) (close bool)
}

// TreeDialog is a modal holding a TreeDialogView above a button row. It fits itself
// to the tree as rows expand, up to 90% of the screen (collapsing never shrinks
// it), and the user can resize it by its bottom-right grip.
//
// It has two focus stops, as ListDialog has one list: the tree takes every key
// it uses, and of the rest Tab moves to the buttons and Escape closes, so Enter
// on a leaf or Down on the last row stays in the tree. On the buttons,
// ButtonRowKey. Copy takes the tree's CopyTarget.
type TreeDialog struct {
	ModalDialog
	spec       TreeDialogSpec
	tree       TreeDialogView
	onButtons  bool
	btnFocus   int
	treePress  bool // a Button1 gesture that began in the tree is held
	fitW, fitH int  // the largest fitted size this showing: a collapse never shrinks
}

const (
	treeDialogMinW = 50
	treeDialogMinH = 12
)

// NewTreeDialog creates a TreeDialog from spec around tree, which the host fills
// before Show.
func NewTreeDialog(spec TreeDialogSpec, tree TreeDialogView) *TreeDialog {
	d := &TreeDialog{spec: spec, tree: tree}
	d.InitModal(spec.Title, treeDialogMinW, treeDialogMinH)
	d.EnableUserResize(treeDialogMinW, treeDialogMinH)
	return d
}

// Tree is the view NewTreeDialog was given.
func (d *TreeDialog) Tree() TreeDialogView { return d.tree }

// Show displays the dialog fitted to the tree, the tree focused.
func (d *TreeDialog) Show() {
	d.fitW, d.fitH = 0, 0
	d.btnFocus = 0
	d.treePress = false
	d.focusTree(true)
	d.ModalDialog.Show()
	d.fit(false)
}

// Relayout re-fits the dialog to a resized screen.
func (d *TreeDialog) Relayout() {
	d.ModalDialog.Relayout()
	d.fit(false)
}

func (d *TreeDialog) focusTree(on bool) {
	d.onButtons = !on
	d.tree.Focus(on)
}

// fit grows the dialog to show the whole tree, within 90% of the screen.
func (d *TreeDialog) fit(anchored bool) {
	s := d.Screen()
	if s == nil {
		return
	}
	sw, sh := s.Size()
	maxW, maxH := max(treeDialogMinW, sw*9/10), max(treeDialogMinH, sh*9/10)
	// The dialog's border around the tree's width; above and below the tree's
	// rows, the dialog's top border, the tree's two border rows, the gap, the
	// button row and the row below it, and the dialog's bottom border.
	w := max(d.tree.PreferredWidth(maxW-2)+2, d.ButtonRowWidth(d.spec.Buttons)+4)
	h := d.tree.RowCount() + 2 + 5
	// Grown by a click, it keeps its top-left and grows right and down only:
	// re-centred, the rows shifted under the pointer that had just clicked an
	// expander, so the next click hit another row. Keys re-centre it.
	at := d.Rect()
	if anchored {
		maxW, maxH = min(maxW, sw-at.X), min(maxH, sh-at.Y)
	}
	d.fitW = min(max(d.fitW, w, treeDialogMinW), maxW)
	d.fitH = min(max(d.fitH, h, treeDialogMinH), maxH)
	d.FitSize(d.fitW, d.fitH)
	if anchored && !d.userSized() {
		d.rect.X, d.rect.Y = at.X, at.Y
		d.layoutButtonGroup()
	}
	d.layout()
}

// layout puts the tree between the top border and the gap above the buttons.
func (d *TreeDialog) layout() {
	in := d.InnerRect()
	d.tree.SetBounds(in.X, in.Y, in.W, max(0, d.ButtonRowY()-1-in.Y))
}

func (d *TreeDialog) run(b int) {
	if b == len(d.spec.Buttons)-1 || d.spec.OnButton != nil && d.spec.OnButton(b) {
		d.Hide()
	}
}

// Draw renders the tree and the button row.
func (d *TreeDialog) Draw(s tcell.Screen) {
	if !d.visible {
		return
	}
	d.layout()
	d.DrawBase(s)
	d.tree.Draw(s)
	active := -1
	if d.onButtons {
		active = d.btnFocus
	}
	d.DrawButtons(s, d.spec.Buttons, active)
}

// HandleKey routes a key to the focused stop. Every key is consumed.
func (d *TreeDialog) HandleKey(ev *tcell.EventKey) bool {
	if !d.visible {
		return false
	}
	switch {
	case d.onButtons:
		ButtonRowKey(ev, &d.btnFocus, len(d.spec.Buttons), nil,
			func() { d.run(d.btnFocus) }, d.Hide, func(int) { d.focusTree(true) })
	case d.tree.HandleKey(ev):
		d.fit(false)
	case core.TabDirection(ev) != 0:
		d.focusTree(false)
	case ev.Key() == tcell.KeyEscape:
		d.Hide()
	}
	return true
}

// HandleMouse routes, in order: the resize grip, the button row, the tree, and
// last the outside-click guard. The grip and a gesture begun in the tree keep
// their events outside the box, so both go before ConsumeOutsideClick. Every
// event is consumed.
func (d *TreeDialog) HandleMouse(ev *tcell.EventMouse) bool {
	if !d.visible {
		return false
	}
	d.layout()
	fresh := d.FreshPress(ev)
	if d.ResizeDrag(ev) {
		d.layout()
		return true
	}
	if i := d.ButtonClicked(ev, d.spec.Buttons); i >= 0 {
		d.btnFocus = i
		d.run(i)
		return true
	}
	mx, my := ev.Position()
	switch ev.Buttons() {
	case tcell.ButtonNone:
		d.treePress = false
		d.tree.HandleMouse(ev)
		return true
	case tcell.Button1:
		if fresh && d.tree.Bounds().Contains(mx, my) {
			d.treePress = true
			d.focusTree(true)
		}
		if !d.treePress {
			d.ConsumeOutsideClick(ev)
			return true
		}
	}
	if d.tree.HandleMouse(ev) {
		d.fit(true)
		return true
	}
	d.ConsumeOutsideClick(ev)
	return true
}

// FocusedClipboardTarget implements core.ClipboardHost: the tree's CopyTarget
// while the tree has focus.
func (d *TreeDialog) FocusedClipboardTarget() core.ClipboardTarget {
	if d.onButtons {
		return nil
	}
	return d.tree.CopyTarget()
}

// FocusClipboardTargetAt implements core.ClipboardFocuser: a right-click on a
// tree that copies focuses it and selects the row under the pointer, so the
// menu's Copy takes the row clicked, not the one selected before.
func (d *TreeDialog) FocusClipboardTargetAt(x, y int) bool {
	if d.tree.CopyTarget() == nil || !d.tree.Bounds().Contains(x, y) {
		return false
	}
	d.focusTree(true)
	if id, ok := d.tree.NodeIDAt(x, y); ok {
		d.tree.SelectID(id)
	}
	return true
}
