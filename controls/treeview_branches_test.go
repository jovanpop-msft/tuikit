package controls

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

func TestTreeViewConnectedBranchesDraw(t *testing.T) {
	nodes := []TreeNode{
		{ID: 1, Label: "R", HasKids: true, Expanded: true},
		{ID: 2, Label: "A", Depth: 1, HasKids: true, Expanded: true},
		{ID: 3, Label: "A1", Depth: 2},
		{ID: 4, Label: "A2", Depth: 2},
		{ID: 5, Label: "B", Depth: 1, HasKids: true, Expanded: true},
		{ID: 6, Label: "S", HasKids: true, Expanded: true},
		{ID: 7, Label: "C", Depth: 1},
	}
	for _, connected := range []bool{false, true} {
		t.Run(fmt.Sprint(connected), func(t *testing.T) {
			tv := NewTreeView()
			tv.SetBounds(0, 0, 40, 12)
			tv.SetNodes(nodes)
			tv.SetConnectedBranches(connected)
			s := tuikittest.NewScreen(40, 12)
			tv.Draw(s)
			want := []string{"[-] R", "  [-] A", "        A1", "        A2", "  [-] B", "[-] S", "      C"}
			if connected {
				want = []string{"R", "├─ A", "│  ├─ A1", "│  └─ A2", "└─ B", "S", "└─ C"}
			}
			check := func(row int, text string) {
				t.Helper()
				for x, r := range []rune(text) {
					if got := s.RuneAt(x+1, row+1); got != r {
						t.Fatalf("row %d column %d = %q, want %q\n%s", row, x, got, r, s.Snapshot())
					}
				}
			}
			for row, text := range want {
				check(row, text)
			}
			tv.SetBounds(0, 0, 40, 5)
			tv.sel, tv.scroll = 2, 2
			tv.Draw(s)
			check(0, want[2]) // sibling/ancestor metadata survives a mid-subtree viewport
			tv.SetNodes(nodes[:1])
			tv.Draw(s)
			root := "[-] R"
			if connected {
				root = "R"
			}
			check(0, root)
		})
	}
}

func TestTreeViewConnectedBranchesDepthGap(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(0, 0, 40, 8)
	tv.SetConnectedBranches(true)
	tv.SetNodes([]TreeNode{
		{ID: 1, Label: "R", HasKids: true, Expanded: true},
		{ID: 2, Label: "A", Depth: 1, HasKids: true, Expanded: true},
		{ID: 3, Label: "gap", Depth: 3},
		{ID: 4, Label: "after", Depth: 2},
	})
	s := tuikittest.NewScreen(40, 8)
	tv.Draw(s)
	for row, want := range []string{"R", "└─ A", "      └─ gap", "   └─ after"} {
		for x, r := range []rune(want) {
			if got := s.RuneAt(x+1, row+1); got != r {
				t.Fatalf("row %d column %d = %q, want %q\n%s", row, x, got, r, s.Snapshot())
			}
		}
	}
}

func TestTreeViewConnectedBranchesNoMarkersAndClipping(t *testing.T) {
	tv := newTestTreeViewExpandable()
	tv.SetNodes([]TreeNode{{ID: 1, Label: "root", HasKids: true}, {ID: 2, Label: "child", Depth: 1}})
	tv.SetConnectedBranches(true)
	s := tuikittest.NewScreen(40, 10)
	for i := range 3 {
		tv.Draw(s)
		if s.RuneAt(1, 1) != 'r' || s.RuneAt(1, 2) != '└' {
			t.Fatalf("prefix changed with expansion or overwrote parent text\n%s", s.Snapshot())
		}
		if !tv.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone)) ||
			tv.SelectedNode().Expanded != (i%2 == 0) {
			t.Fatal("marker-free root changed Enter expansion behavior")
		}
	}
	tv.SetNodes([]TreeNode{{ID: 1, Label: "A long label", IconText: "🖥\uFE0F"}})
	tv.SetBounds(0, 0, 12, 6)
	tv.scrollX = 1
	tv.Draw(s)
	if s.RuneAt(1, 1) != ' ' || s.RuneAt(2, 1) != ' ' || s.RuneAt(3, 1) != 'A' {
		t.Fatalf("connected prefix changed emoji clipping\n%s", s.Snapshot())
	}
	tv.SetBounds(0, 0, 3, 3)
	tv.Draw(s)
	if s.RuneAt(0, 1) != '│' {
		t.Fatalf("narrow viewport overwrote the border\n%s", s.Snapshot())
	}
}

func TestTreeViewConnectedBranchesClampsChangedWidth(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(0, 0, 12, 6)
	tv.SetNodes([]TreeNode{{ID: 1, Label: "12345678901234567890", HasKids: true}})
	tv.scrollX = 14
	tv.OnSelect = func(TreeNodeID) { t.Fatal("mode change fired selection") }
	tv.SetConnectedBranches(true)
	if tv.contentW != 20 || tv.scrollX != 10 || tv.SelectedNode().ID != 1 {
		t.Fatalf("mode change left stale geometry: width=%d scroll=%d selected=%+v",
			tv.contentW, tv.scrollX, tv.SelectedNode())
	}
}

func TestTreeViewConnectedBranchesAnchorInsideNarrowTree(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(0, 0, 18, 5)
	tv.SetConnectedBranches(true)
	tv.SetNodes([]TreeNode{{ID: 1, Depth: 7, Label: "deep"}})
	if x, y, ok := tv.SelectionAnchor(); !ok || x != 16 || y != 1 {
		t.Fatalf("anchor outside visible tree: (%d,%d,%v)", x, y, ok)
	}
	tv.SetConnectedBranches(false)
	tv.SetNodes([]TreeNode{{ID: 1, Depth: 10, Label: "deep"}})
	if x, y, ok := tv.SelectionAnchor(); !ok || x != 21 || y != 1 {
		t.Fatalf("classic anchor changed without opting in: (%d,%d,%v)", x, y, ok)
	}
}

func TestTreeViewConnectedBranchGuideIncrementalGrowth(t *testing.T) {
	tv := NewTreeView()
	tv.SetConnectedBranches(true)
	nodes := make([]TreeNode, 128, 256)
	for i := range nodes {
		nodes[i] = TreeNode{ID: i, Depth: 1}
	}
	tv.SetNodes(nodes)
	table := &tv.branchGuides[0]
	reallocations := 0
	for i := 128; i < 256; i++ {
		nodes = append(nodes, TreeNode{ID: i, Depth: 1})
		tv.SetNodes(nodes)
		if next := &tv.branchGuides[0]; next != table {
			reallocations++
			table = next
		}
		if len(tv.branchGuides) != len(nodes) ||
			!tv.branchGuides[i-1].nextSibling || tv.branchGuides[i].nextSibling {
			t.Fatal("growing guides lost sibling state")
		}
	}
	if reallocations > 4 {
		t.Fatalf("small expansions repeatedly allocated the whole table: %d", reallocations)
	}
}

func TestTreeViewConnectedBranchesDepthEdit(t *testing.T) {
	for _, throughSelection := range []bool{false, true} {
		t.Run(fmt.Sprint(throughSelection), func(t *testing.T) {
			nodes := []TreeNode{
				{ID: 1, Label: "root", HasKids: true, Expanded: true},
				{ID: 2, Label: "parent", Depth: 1, HasKids: true, Expanded: true},
				{ID: 3, Label: "child", Depth: 2},
			}
			tv := NewTreeView()
			tv.SetBounds(0, 0, 40, 8)
			tv.SetConnectedBranches(true)
			tv.SetNodes(nodes)
			tv.SelectID(3)
			if throughSelection {
				tv.SelectedNode().Depth = 1
			} else {
				nodes[2].Depth = 1
			}
			s := tuikittest.NewScreen(40, 8)
			tv.Draw(s)
			if s.RuneAt(4, 3) != 'c' {
				t.Fatalf("live depth edit hid the node text\n%s", s.Snapshot())
			}
			tv.SetNodes(nodes)
			tv.Draw(s)
			if s.RuneAt(1, 2) != '├' || s.RuneAt(1, 3) != '└' {
				t.Fatalf("republishing depths did not rebuild sibling guides\n%s", s.Snapshot())
			}
		})
	}
}

func TestTreeViewConnectedBranchesGuideRefresh(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(0, 0, 40, 8)
	tv.SetConnectedBranches(true)
	nodes := []TreeNode{
		{ID: 1, Label: "root"},
		{ID: 2, Label: "parent", Depth: 1},
		{ID: 3, Label: "child", Depth: 2},
		{ID: 4, Label: "sibling", Depth: 1},
	}
	s := tuikittest.NewScreen(40, 8)
	tv.SetNodes(nodes)
	tv.Draw(s)
	if s.RuneAt(1, 3) != '│' {
		t.Fatalf("setup did not draw the following sibling's guide\n%s", s.Snapshot())
	}
	tv.SetNodes(nodes[:3])
	tv.Draw(s)
	if s.RuneAt(1, 3) != ' ' || s.RuneAt(4, 3) != '└' {
		t.Fatalf("refresh retained a removed sibling's guide\n%s", s.Snapshot())
	}
}

func TestTreeViewConnectedBranchesScrolledHitGeometry(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(5, 4, 20, 8)
	tv.SetConnectedBranches(true)
	tv.SetNodes([]TreeNode{
		{ID: 1, Label: "root-long-identifier-to-enable-scrolling", HasKids: true, Expanded: true},
		{ID: 2, Label: "parent", Depth: 1, HasKids: true, Expanded: true},
		{ID: 3, Label: "branch", Depth: 2, HasKids: true},
	})
	tv.SelectID(3)
	tv.scrollX = 2
	s := tuikittest.NewScreen(40, 16)
	tv.Draw(s)
	if s.RuneAt(7, 7) != '└' || s.RuneAt(9, 7) != ' ' || s.RuneAt(10, 7) != 'b' {
		t.Fatalf("scrolled branch does not occupy the expected screen cells\n%s", s.Snapshot())
	}
	expands := 0
	tv.OnExpand = func(TreeNodeID) { expands++ }
	press := func(x int, stamp time.Time) {
		t.Helper()
		ev := tcell.NewEventMouse(x, 7, tcell.Button1, tcell.ModNone)
		ev.SetEventTime(stamp)
		if !tv.HandleMouse(ev) {
			t.Fatal("branch press was not handled")
		}
		ev = tcell.NewEventMouse(x, 7, tcell.ButtonNone, tcell.ModNone)
		ev.SetEventTime(stamp.Add(time.Millisecond))
		tv.HandleMouse(ev)
	}
	stamp := time.Unix(1700000000, 0)
	press(9, stamp)
	if !tv.SelectedNode().Expanded || expands != 1 {
		t.Fatal("last prefix cell did not expand exactly once")
	}
	press(10, stamp.Add(2*time.Second))
	if !tv.SelectedNode().Expanded || expands != 1 {
		t.Fatal("adjacent text single-click toggled expansion")
	}
	activations := 0
	tv.OnActivate = func(id TreeNodeID) bool {
		if id != 3 {
			t.Fatalf("activated node %d, want 3", id)
		}
		activations++
		return true
	}
	press(10, stamp.Add(2*time.Second+25*time.Millisecond))
	if activations != 1 || !tv.SelectedNode().Expanded || expands != 1 {
		t.Fatal("scrolled text double-click did not activate without toggling")
	}
	menu := false
	tv.OnRightClick = func(id TreeNodeID, x, y int) {
		menu = true
		if id != 3 || x != 7 || y != 7 {
			t.Fatalf("menu anchor = %d at %d,%d, want node 3 at 7,7", id, x, y)
		}
	}
	if !tv.HandleKey(tcell.NewEventKey(tcell.KeyMenu, "", tcell.ModNone)) || !menu {
		t.Fatal("keyboard menu did not open at the visible connector")
	}
}

func TestTreeViewConnectedBranchesDepthGapDoesNotReuseBars(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(0, 0, 40, 10)
	tv.SetConnectedBranches(true)
	tv.SetNodes([]TreeNode{
		{ID: 1, Label: "R"},
		{ID: 2, Label: "A", Depth: 1},
		{ID: 3, Label: "child", Depth: 2},
		{ID: 4, Label: "B", Depth: 1},
		{ID: 5, Label: "S"},
		{ID: 6, Label: "gap", Depth: 2},
	})
	s := tuikittest.NewScreen(40, 10)
	tv.Draw(s)
	if s.RuneAt(1, 3) != '│' || s.RuneAt(1, 6) != ' ' || s.RuneAt(4, 6) != '└' {
		t.Fatalf("missing ancestor reused another subtree's continuation\n%s", s.Snapshot())
	}
}

func TestTreeViewConnectedBranchesEventParity(t *testing.T) {
	mouse := func(x, y int, button tcell.ButtonMask) *tcell.EventMouse {
		return tcell.NewEventMouse(x, y, button, tcell.ModNone)
	}
	events := []any{
		mouse(5, 1, tcell.Button1), "mode",
		mouse(9, 2, tcell.Button1), // held motion must not select another row
		mouse(5, 1, tcell.ButtonNone), "refresh",
		mouse(5, 1, tcell.Button1), mouse(5, 1, tcell.ButtonNone),
		mouse(1, 1, tcell.Button1), mouse(1, 1, tcell.ButtonNone),
		mouse(2, 2, tcell.Button1), mouse(2, 2, tcell.ButtonNone), // ancestor indent
		mouse(3, 2, tcell.Button1), mouse(3, 2, tcell.ButtonNone),
		mouse(6, 2, tcell.Button1), mouse(6, 2, tcell.ButtonNone), // last prefix column
		mouse(7, 3, tcell.Button1), mouse(7, 3, tcell.ButtonNone),
		mouse(7, 3, tcell.Button1), mouse(7, 3, tcell.ButtonNone),
		mouse(7, 4, tcell.Button2), mouse(7, 4, tcell.ButtonNone),
		tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone), // dim branch retains its policy
		tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, "-", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, "+", tcell.ModNone),
		"empty", tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone),
	}
	run := func(connected bool) []string {
		tv := NewTreeView()
		tv.SetBounds(0, 0, 40, 10)
		tv.SetNodes([]TreeNode{
			{ID: 1, Label: "root", HasKids: true},
			{ID: 2, Label: "folder", Depth: 2, Parent: 1, HasKids: true},
			{ID: 3, Label: "action", Depth: 2, Parent: 1},
			{ID: 4, Label: "inert", Depth: 2, Parent: 1, Dim: true},
			{ID: 5, Label: "dim folder", Depth: 2, Parent: 1, Dim: true, HasKids: true},
		})
		tv.SetConnectedBranches(connected)
		var callbacks, result []string
		tv.OnSelect = func(id TreeNodeID) { callbacks = append(callbacks, fmt.Sprint("select:", id)) }
		tv.OnExpand = func(id TreeNodeID) { callbacks = append(callbacks, fmt.Sprint("expand:", id)) }
		tv.OnCollapse = func(id TreeNodeID) { callbacks = append(callbacks, fmt.Sprint("collapse:", id)) }
		tv.OnActivate = func(id TreeNodeID) bool {
			callbacks = append(callbacks, fmt.Sprint("activate:", id))
			return id == 3
		}
		tv.OnRightClick = func(id TreeNodeID, _, _ int) { callbacks = append(callbacks, fmt.Sprint("menu:", id)) }
		for i, event := range events {
			handled := false
			switch ev := event.(type) {
			case *tcell.EventMouse:
				x, y := ev.Position()
				row, zone := -1, ""
				switch i {
				case 0, 3, 5, 6:
					row, zone = 0, "text"
				case 7, 8, 11, 12:
					row, zone = 1, "prefix"
				case 9, 10:
					row, zone = 1, "ancestor"
				case 13, 14:
					row, zone = 1, "prefix end"
				case 15, 16, 17, 18:
					row, zone = 2, "text"
				case 19, 20:
					row, zone = 3, "text"
				}
				if row >= 0 {
					n := tv.nodes[row]
					start, width := n.Depth*2, 4
					if tv.connectedBranches {
						start, width = max(0, n.Depth-1)*3, 3
						if n.Depth == 0 {
							width = 0
						}
					}
					x, y = 1+start, 1+row
					switch zone {
					case "text":
						x += width
					case "ancestor":
						x--
					case "prefix end":
						x += width - 1
					}
				}
				remapped := tcell.NewEventMouse(x, y, ev.Buttons(), ev.Modifiers())
				remapped.SetEventTime(time.Unix(1700000000, 0).Add(time.Duration(i) * 25 * time.Millisecond))
				handled = tv.HandleMouse(remapped)
			case *tcell.EventKey:
				handled = tv.HandleKey(ev)
			case string:
				switch ev {
				case "mode":
					tv.SetConnectedBranches(!connected)
				case "refresh":
					tv.SetNodes(tv.nodes)
				case "empty":
					tv.SetNodes(nil)
				}
			}
			id := 0
			if n := tv.SelectedNode(); n != nil {
				id = n.ID
			}
			var expanded []bool
			for _, n := range tv.nodes {
				expanded = append(expanded, n.Expanded)
			}
			result = append(result, fmt.Sprintf("%t/%d/%v/%v", handled, id, expanded, callbacks))
			if i <= 2 && (id != 1 || tv.nodes[0].Expanded || len(callbacks) != 0) {
				t.Fatal("single text click, mode switch or held motion changed selection/expansion")
			}
			if i == 5 && !tv.nodes[0].Expanded {
				t.Fatal("double-click did not survive appearance/row refresh")
			}
		}
		return result
	}
	if classic, connected := run(false), run(true); !reflect.DeepEqual(classic, connected) {
		t.Fatalf("connected events differ from classic:\nclassic %v\nconnected %v", classic, connected)
	}
}
