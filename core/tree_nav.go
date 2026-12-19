package core

import "github.com/gdamore/tcell/v3"

// TreeNavRow is one visible row of a flattened tree, as TreeNav reads it.
type TreeNavRow struct {
	Depth             int
	HasKids, Expanded bool
}

// TreeNavOp is what a navigation key asks a tree to do.
type TreeNavOp int

const (
	TreeNavNone     TreeNavOp = iota // a navigation key with nothing to do
	TreeNavSelect                    // select the row at the returned index
	TreeNavExpand                    // expand the selected row
	TreeNavCollapse                  // collapse the selected row
)

// TreeNav is the keyboard navigation of a flattened tree, shared by
// controls.TreeView and hosts that draw their own rows. It maps Up, Down, PgUp,
// PgDn, Home, End, Right, Left and Backspace to an operation on the selected
// row sel of n rows, with page rows in view. row returns one row's shape.
//
// Moves are clamped to the tree. A selection outside the tree moves to the
// first row. Right only expands a collapsed row with children. Left and
// Backspace act as in Windows Explorer: an expanded row collapses, otherwise
// the selection moves to the nearest row above with a smaller depth.
//
// isNav is false for any other key, so the caller can use it. A navigation key
// with nothing to do (an empty tree, Left on a collapsed root) returns
// TreeNavNone.
func TreeNav(ev *tcell.EventKey, n int, row func(int) TreeNavRow, sel, page int) (op TreeNavOp, index int, isNav bool) {
	page = max(1, page)
	move := func(i int) (TreeNavOp, int, bool) {
		if n == 0 {
			return TreeNavNone, -1, true
		}
		if sel < 0 || sel >= n {
			return TreeNavSelect, 0, true
		}
		return TreeNavSelect, Clamp(i, 0, n-1), true
	}
	switch ev.Key() {
	case tcell.KeyUp:
		return move(sel - 1)
	case tcell.KeyDown:
		return move(sel + 1)
	case tcell.KeyPgUp:
		return move(sel - page)
	case tcell.KeyPgDn:
		return move(sel + page)
	case tcell.KeyHome:
		return move(0)
	case tcell.KeyEnd:
		return move(n - 1)
	case tcell.KeyRight:
		if sel >= 0 && sel < n {
			if r := row(sel); r.HasKids && !r.Expanded {
				return TreeNavExpand, sel, true
			}
		}
		return TreeNavNone, sel, true
	case tcell.KeyLeft, tcell.KeyBackspace, tcell.KeyBackspace2:
		if sel < 0 || sel >= n {
			return TreeNavNone, sel, true
		}
		cur := row(sel)
		if cur.Expanded {
			return TreeNavCollapse, sel, true
		}
		for i := sel - 1; i >= 0; i-- {
			if row(i).Depth < cur.Depth {
				return TreeNavSelect, i, true
			}
		}
		return TreeNavNone, sel, true
	}
	return TreeNavNone, sel, false
}
