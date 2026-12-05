package controls

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

// Connected branches must survive degenerate viewports: mode toggles, deep rows,
// scroll state, drawing, clicks and the menu anchor never panic, and scroll
// offsets stay inside the content.
func TestTreeViewConnectedBranchesTinyViewports(t *testing.T) {
	nodes := []TreeNode{
		{ID: 1, Label: "root-with-a-long-label", HasKids: true, Expanded: true},
		{ID: 2, Label: "a", Depth: 1, HasKids: true, Expanded: true},
		{ID: 3, Label: "b", Depth: 2, HasKids: true},
		{ID: 4, Label: "c", Depth: 1},
	}
	for w := 0; w <= 3; w++ {
		for h := 0; h <= 3; h++ {
			t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
				tv := NewTreeView()
				tv.SetBounds(0, 0, w, h)
				tv.SetNodes(nodes)
				tv.scrollX = 50
				for _, on := range []bool{true, false, true} {
					tv.SetConnectedBranches(on)
					if max := max(0, tv.contentW-tv.rect.Inner(1).W); tv.scrollX < 0 || tv.scrollX > max {
						t.Fatalf("connected=%v scrollX=%d outside 0..%d", on, tv.scrollX, max)
					}
					tv.Draw(tuikittest.NewScreen(6, 6))
					tv.HandleMouse(tcell.NewEventMouse(0, 1, tcell.Button1, 0))
					if x, y, ok := tv.SelectionAnchor(); ok && (x < 0 || y < 0) {
						t.Fatalf("anchor (%d,%d)", x, y)
					}
				}
			})
		}
	}
}

// tinyBranchTree is  r / ├─ a / │  └─ b (collapsed, expandable) / └─ c, with
// one-column labels, so the drawn rows are "r", "├─ a", "│  └─ b", "└─ c"; the
// widest row (b) is 7 columns.
func tinyBranchTree(t *testing.T, w int) (tv *TreeView, expanded, selected *[]int) {
	t.Helper()
	tv = NewTreeView()
	tv.SetConnectedBranches(true)
	tv.SetBounds(0, 0, w+2, 6) // one-column border: inner is w x 4
	tv.SetNodes([]TreeNode{
		{ID: 1, Label: "r", HasKids: true, Expanded: true},
		{ID: 2, Label: "a", Depth: 1, HasKids: true, Expanded: true},
		{ID: 3, Label: "b", Depth: 2, HasKids: true},
		{ID: 4, Label: "c", Depth: 1},
	})
	expanded, selected = new([]int), new([]int)
	tv.OnExpand = func(id TreeNodeID) { *expanded = append(*expanded, id) }
	tv.OnSelect = func(id TreeNodeID) { *selected = append(*selected, id) }
	return tv, expanded, selected
}

// A three-column viewport scrolled to its end shows exactly the last three
// columns of each row, and the content width is the widest drawn row, so the
// scroll limit is what the user can see (not the classic 4-column expander).
func TestTreeViewConnectedBranchesTinyViewportDrawsScrolledColumns(t *testing.T) {
	tv, _, _ := tinyBranchTree(t, 3)
	for range 5 { // more than enough 4-column nudges to reach the end
		tv.HandleMouse(tuikittest.Mouse(1, 1, tcell.WheelRight))
	}
	if tv.scrollX != 4 { // 7-column widest row in a 3-column view
		t.Fatalf("scrollX=%d, want 4", tv.scrollX)
	}
	s := tuikittest.NewScreen(8, 6)
	tv.Draw(s)
	for _, c := range []struct {
		row  int
		want string // inner columns 1..3 of that screen row
	}{
		{1, "   "}, // "r": ends before column 4
		{2, "   "}, // "├─ a" ends at column 3, before the window
		{3, "─ b"}, // "│  └─ b": columns 4..6
		{4, "   "}, // "└─ c"
	} {
		for i, r := range []rune(c.want) {
			if got := s.RuneAt(1+i, c.row); got != r {
				t.Fatalf("row %d col %d = %q, want %q\n%s", c.row, 1+i, got, r, s.Snapshot())
			}
		}
	}
	// A wide enough view shows each connector where the prefix says.
	tv, _, _ = tinyBranchTree(t, 8)
	s = tuikittest.NewScreen(10, 6)
	tv.Draw(s)
	for _, c := range []struct {
		x, y int
		want rune
	}{{1, 2, '├'}, {2, 2, '─'}, {4, 2, 'a'}, {1, 3, '│'}, {4, 3, '└'}, {5, 3, '─'}, {7, 3, 'b'}, {1, 4, '└'}} {
		if got := s.RuneAt(c.x, c.y); got != c.want {
			t.Fatalf("(%d,%d)=%q want %q\n%s", c.x, c.y, got, c.want, s.Snapshot())
		}
	}
}

// At a one-column-visible-prefix viewport, a click acts on what is drawn under
// it: connector cells toggle only an expandable row, ancestor bars, labels and
// a root never toggle, and scrolling moves the toggle area with the glyphs.
func TestTreeViewConnectedBranchesTinyViewportClickOutcomes(t *testing.T) {
	type click struct {
		name         string
		scrollX      int
		x, y         int
		wantSel      int // 0: unchanged from the previous click's node
		wantExpanded []int
		wantOpen     map[int]bool // Expanded state of ids afterwards
	}
	for _, c := range []click{
		{"root text selects only", 0, 1, 1, 1, nil, map[int]bool{1: true}},
		{"a connector dash toggles", 0, 2, 2, 2, []int{}, map[int]bool{2: false}}, // a was expanded: collapse
		{"a label selects only", 1, 3, 2, 2, nil, map[int]bool{2: true}},
		{"b ancestor bar selects only", 0, 1, 3, 3, nil, map[int]bool{3: false}},
		{"b ancestor blank selects only", 0, 3, 3, 3, nil, map[int]bool{3: false}},
		{"leaf c connector selects only", 0, 1, 4, 4, nil, map[int]bool{4: false}},
		{"scrolled: b junction toggles", 3, 1, 3, 3, []int{3}, map[int]bool{3: true}},
		{"scrolled: b dash toggles", 4, 1, 3, 3, []int{3}, map[int]bool{3: true}},
		{"scrolled: b label selects only", 4, 3, 3, 3, nil, map[int]bool{3: false}},
	} {
		t.Run(c.name, func(t *testing.T) {
			tv, expanded, selected := tinyBranchTree(t, 3)
			tv.scrollX = c.scrollX
			tv.HandleMouse(tuikittest.Press(c.x, c.y))
			tv.HandleMouse(tuikittest.Release(c.x, c.y))
			if got := tv.nodes[tv.sel].ID; got != c.wantSel {
				t.Fatalf("selected %d, want %d", got, c.wantSel)
			}
			if len(*selected) > 1 || (c.wantSel != 1 && (len(*selected) != 1 || (*selected)[0] != c.wantSel)) {
				t.Fatalf("OnSelect calls %v, want one for %d", *selected, c.wantSel)
			}
			if len(*expanded) != len(c.wantExpanded) {
				t.Fatalf("OnExpand calls %v, want %v", *expanded, c.wantExpanded)
			}
			for id, open := range c.wantOpen {
				if got := tv.nodes[tv.indexOf(id)].Expanded; got != open {
					t.Fatalf("node %d Expanded=%v, want %v", id, got, open)
				}
			}
		})
	}
}

// Scroll limits follow the rendered width of the active mode, and the menu
// anchor of a node scrolled off to the left, or whose prefix starts past a tiny
// viewport, lands on a visible cell of the node's own row.
func TestTreeViewConnectedBranchesTinyViewportScrollAndAnchor(t *testing.T) {
	tv, _, _ := tinyBranchTree(t, 3)
	wheelEnd := func() int {
		for range 5 {
			tv.HandleMouse(tuikittest.Mouse(1, 1, tcell.WheelRight))
		}
		return tv.scrollX
	}
	if got := wheelEnd(); got != 4 { // 7 columns drawn, 3 visible
		t.Fatalf("connected end scrollX=%d, want 4", got)
	}
	tv.SetConnectedBranches(false) // classic b row: 4 indent + 4 expander + "b" = 9
	if tv.scrollX != 4 {
		t.Fatalf("classic mode moved in-range scrollX to %d", tv.scrollX)
	}
	if got := wheelEnd(); got != 6 {
		t.Fatalf("classic end scrollX=%d, want 6", got)
	}
	tv.SetConnectedBranches(true) // shrink: must clamp, not stay past the content
	if tv.scrollX != 4 {
		t.Fatalf("back to connected scrollX=%d, want clamped 4", tv.scrollX)
	}

	tv.SelectID(3)
	// b's connector starts at column 3 and scrollX 4 hides it: pinned to the left edge.
	if x, y, ok := tv.SelectionAnchor(); !ok || x != 1 || y != 3 {
		t.Fatalf("scrolled anchor = (%d,%d,%v), want (1,3,true)", x, y, ok)
	}
	tv.scrollX = 0 // column 3 of a 3-column view is off the right edge: pinned to the last cell
	if x, y, ok := tv.SelectionAnchor(); !ok || x != 3 || y != 3 {
		t.Fatalf("unscrolled anchor = (%d,%d,%v), want (3,3,true)", x, y, ok)
	}
	tv.SelectID(1) // root text is at column 0
	if x, y, ok := tv.SelectionAnchor(); !ok || x != 1 || y != 1 {
		t.Fatalf("root anchor = (%d,%d,%v), want (1,1,true)", x, y, ok)
	}
}
