package core

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestTreeNav(t *testing.T) {
	// root (expanded) > a (expanded) > a1 ; root > b (collapsed, has kids)
	rows := []TreeNavRow{
		{Depth: 0, HasKids: true, Expanded: true},
		{Depth: 1, HasKids: true, Expanded: true},
		{Depth: 2},
		{Depth: 1, HasKids: true},
	}
	row := func(i int) TreeNavRow { return rows[i] }
	key := func(k tcell.Key) *tcell.EventKey { return tcell.NewEventKey(k, "", tcell.ModNone) }
	for _, tc := range []struct {
		name      string
		k         tcell.Key
		n, sel    int
		wantOp    TreeNavOp
		wantIndex int
	}{
		{"down", tcell.KeyDown, 4, 1, TreeNavSelect, 2},
		{"down clamps", tcell.KeyDown, 4, 3, TreeNavSelect, 3},
		{"up clamps", tcell.KeyUp, 4, 0, TreeNavSelect, 0},
		{"pgdn pages", tcell.KeyPgDn, 4, 0, TreeNavSelect, 2},
		{"pgup clamps", tcell.KeyPgUp, 4, 1, TreeNavSelect, 0},
		{"end", tcell.KeyEnd, 4, 0, TreeNavSelect, 3},
		{"home", tcell.KeyHome, 4, 2, TreeNavSelect, 0},
		{"no selection starts at the top", tcell.KeyUp, 4, -1, TreeNavSelect, 0},
		{"right expands collapsed", tcell.KeyRight, 4, 3, TreeNavExpand, 3},
		{"right on expanded does nothing", tcell.KeyRight, 4, 0, TreeNavNone, 0},
		{"right on leaf does nothing", tcell.KeyRight, 4, 2, TreeNavNone, 2},
		{"left collapses expanded", tcell.KeyLeft, 4, 1, TreeNavCollapse, 1},
		{"left on leaf selects parent", tcell.KeyLeft, 4, 2, TreeNavSelect, 1},
		{"backspace on collapsed selects parent", tcell.KeyBackspace2, 4, 3, TreeNavSelect, 0},
		{"empty tree", tcell.KeyDown, 0, -1, TreeNavNone, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			op, i, nav := TreeNav(key(tc.k), tc.n, row, tc.sel, 2)
			if !nav || op != tc.wantOp || i != tc.wantIndex {
				t.Fatalf("TreeNav = (%v, %d, %v), want (%v, %d, true)", op, i, nav, tc.wantOp, tc.wantIndex)
			}
		})
	}
	collapsedRoot := []TreeNavRow{{Depth: 0, HasKids: true}}
	if op, _, nav := TreeNav(key(tcell.KeyLeft), 1, func(i int) TreeNavRow { return collapsedRoot[i] }, 0, 1); !nav || op != TreeNavNone {
		t.Fatal("Left on a collapsed root must do nothing")
	}
	if _, _, nav := TreeNav(key(tcell.KeyEnter), 4, row, 0, 2); nav {
		t.Fatal("Enter is not a navigation key")
	}
}
