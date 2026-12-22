package controls

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestTreeViewPaddingGapOwnsHeldPress(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(0, 0, 14, 6)
	tv.SetContentLeftPadding(1)
	tv.SetRootContentLeftPadding(0)
	tv.SetNodes([]TreeNode{
		{ID: 1, Label: strings.Repeat("root", 20), HasKids: true, Expanded: true},
		{ID: 2, Label: "child", Depth: 1, HasKids: true},
	})
	tv.HandleMouse(tcell.NewEventMouse(1, 5, tcell.Button1, 0))
	tv.HandleMouse(tcell.NewEventMouse(4, 2, tcell.Button1, 0))
	if tv.nodes[1].Expanded || tv.SelectedNode().ID != 1 || tv.scrollX != 0 {
		t.Fatal("held padding-gap press activated tree content")
	}
	tv.HandleMouse(tuikittest.Release(-1, -1))
	tv.HandleMouse(tcell.NewEventMouse(4, 2, tcell.Button1, 0))
	tv.HandleMouse(tuikittest.Release(4, 2))
	if !tv.nodes[1].Expanded || tv.SelectedNode().ID != 2 {
		t.Fatal("fresh expander press failed after gap release")
	}
}

func TestTreeViewContentLeftPaddingDraw(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	for name, palette := range map[string]theme.Palette{
		"Dark": theme.Default, "Light": theme.Light, "MC": theme.MC, "MCRetro": theme.MCRetro,
		"Classic": theme.Classic, "Norton": theme.Norton,
	} {
		for _, connected := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/lines=%v", name, connected), func(t *testing.T) {
				theme.SetPalette(palette)
				tv := NewTreeView()
				tv.SetBounds(3, 2, 26, 8)
				tv.SetConnectedBranches(connected)
				tv.SetTitle("Tree")
				tv.SetCloseButton(func() {})
				tv.SetNodes([]TreeNode{
					{ID: 1, Label: "Root", HasKids: true, Expanded: true},
					{ID: 2, Label: "Child", Depth: 1, Emphasis: true},
					{ID: 3, Label: "Dim", Depth: 1, Dim: true},
				})
				tv.SelectID(2)
				baseline := tuikittest.NewScreen(34, 13)
				tv.Draw(baseline)
				for _, padding := range []int{1, 2, 0} {
					tv.SetContentLeftPadding(padding)
					s := tuikittest.NewScreen(34, 13)
					tv.Draw(s)
					for y := 2; y < 10; y++ {
						for x := 3; x < 29; x++ {
							sourceX := x
							dataRow := y >= 3 && y <= 5 && x > 3 && x < 28
							if dataRow && x >= 4+padding {
								sourceX -= padding
							}
							want, wantStyle := baseline.RuneAt(sourceX, y), baseline.StyleAt(sourceX, y)
							if dataRow && x < 4+padding {
								// The gap takes the row's fill, which a trailing cell shows
								// (it differs from the first glyph's under TreeGlyphText).
								want, wantStyle = ' ', baseline.StyleAt(27, y)
							}
							if s.RuneAt(x, y) != want || s.StyleAt(x, y) != wantStyle {
								t.Fatalf("padding=%d cell=(%d,%d) differs from shifted row or unchanged chrome\n%s",
									padding, x, y, s.Snapshot())
							}
						}
					}
				}
			})
		}
	}
}

func TestTreeViewContentLeftPaddingInput(t *testing.T) {
	for _, connected := range []bool{false, true} {
		for _, padding := range []int{1, 2} {
			for _, scrolled := range []bool{false, true} {
				t.Run(fmt.Sprintf("lines=%v/padding=%d/scrolled=%v", connected, padding, scrolled), func(t *testing.T) {
					tv := NewTreeView()
					tv.SetBounds(5, 3, 30, 8)
					tv.SetConnectedBranches(connected)
					tv.SetContentLeftPadding(padding)
					tv.SetNodes([]TreeNode{
						{ID: 1, Label: strings.Repeat("root", 20), HasKids: true, Expanded: true},
						{ID: 2, Label: "branch", Depth: 2, HasKids: true},
					})
					start, width := 4, 4
					if connected {
						start, width = 3, 3
					}
					if scrolled {
						tv.scrollX = start + 1
					}
					textX, y := 6+padding, 5
					activations := 0
					tv.OnActivate = func(id TreeNodeID) bool {
						if id != 2 {
							t.Fatalf("activated node %d, want 2", id)
						}
						activations++
						return true
					}
					stamp := time.Unix(1700000000, 0)
					press := func(x int, at time.Time) {
						ev := tcell.NewEventMouse(x, y, tcell.Button1, 0)
						ev.SetEventTime(at)
						if !tv.HandleMouse(ev) {
							t.Fatal("row press was not handled")
						}
					}
					for i := range 2 {
						press(textX-1, stamp.Add(time.Duration(i)*25*time.Millisecond))
						tv.HandleMouse(tuikittest.Release(textX-1, y))
					}
					if tv.SelectedNode().ID != 2 || tv.SelectedNode().Expanded || activations != 0 {
						t.Fatal("padding did not select only the row")
					}
					if id, ok := tv.NodeIDAt(textX-1, y); !ok || id != 2 {
						t.Fatal("padding selection and host drag hit-test disagree")
					}
					if _, ok := tv.NodeIDAt(5, y); ok {
						t.Fatal("border resolved to a draggable node")
					}
					expanderX := textX + max(0, start-tv.scrollX)
					press(textX-1, stamp.Add(time.Second))
					press(expanderX, stamp.Add(time.Second+time.Millisecond))
					tv.HandleMouse(tuikittest.Release(-1, -1))
					if tv.SelectedNode().Expanded {
						t.Fatal("held padding press became an expander click")
					}
					press(expanderX, stamp.Add(2*time.Second))
					press(expanderX, stamp.Add(2*time.Second+time.Millisecond))
					tv.HandleMouse(tuikittest.Release(-1, -1))
					if !tv.SelectedNode().Expanded || activations != 0 {
						t.Fatal("visible expander did not toggle exactly once")
					}
					labelX := textX + start + width - tv.scrollX
					for i := range 2 {
						press(labelX, stamp.Add(3*time.Second+time.Duration(i)*25*time.Millisecond))
						tv.HandleMouse(tuikittest.Release(labelX, y))
					}
					if activations != 1 {
						t.Fatal("visible text double-click did not activate")
					}
					menuX, menuY := -1, -1
					tv.OnRightClick = func(id TreeNodeID, x, y int) { menuX, menuY = x, y }
					tv.HandleMouse(tcell.NewEventMouse(textX-1, y, tcell.Button2, 0))
					if menuX != textX-1 || menuY != y {
						t.Fatal("padding context menu did not use the pointer")
					}
					tv.HandleKey(tcell.NewEventKey(tcell.KeyMenu, "", 0))
					if menuX != textX+max(0, start-tv.scrollX) || menuY != y {
						t.Fatal("keyboard menu did not follow the padded, scrolled prefix")
					}
					tv.scrollX = start + width + 1
					for i := range 2 {
						press(textX-1, stamp.Add(4*time.Second+time.Duration(i)*25*time.Millisecond))
						tv.HandleMouse(tuikittest.Release(textX-1, y))
					}
					if activations != 1 || !tv.SelectedNode().Expanded {
						t.Fatal("padding paired into text activation after scrolling past the prefix")
					}
				})
			}
		}
	}
}

func TestTreeViewContentLeftPaddingScrollAndResize(t *testing.T) {
	for _, connected := range []bool{false, true} {
		t.Run(fmt.Sprint(connected), func(t *testing.T) {
			tv := NewTreeView()
			tv.SetBounds(3, 2, 12, 6)
			tv.SetConnectedBranches(connected)
			tv.SetNodes([]TreeNode{{ID: 1, Label: "\u754c" + strings.Repeat("x", 20) + "Z"}})
			contentW := tv.contentW
			tv.SetContentLeftPadding(2)
			for range 20 {
				tv.HandleMouse(tuikittest.Mouse(5, 3, tcell.WheelRight))
			}
			if tv.contentW != contentW || tv.scrollX != contentW-8 {
				t.Fatalf("width=%d scroll=%d, want %d and %d", tv.contentW, tv.scrollX, contentW, contentW-8)
			}
			s := tuikittest.NewScreen(20, 12)
			tv.Draw(s)
			if s.RuneAt(4, 3) != ' ' || s.RuneAt(5, 3) != ' ' || s.RuneAt(13, 3) != 'Z' {
				t.Fatalf("padding moved with scroll or the Unicode tail is unreachable\n%s", s.Snapshot())
			}
			tv.HandleMouse(tuikittest.Press(4, 7))
			if owner, held := tv.gesture.Owner(); !held || owner != treeActed || tv.scrollX != contentW-8 {
				t.Fatal("bottom padding did not claim an inert press")
			}
			tv.HandleMouse(tuikittest.Release(4, 7))
			tv.HandleMouse(tuikittest.Press(6, 7))
			if owner, held := tv.gesture.Owner(); !held || owner != treeHBar || tv.scrollX != 0 {
				t.Fatal("padded scrollbar track did not start at the text origin")
			}
			tv.HandleMouse(tuikittest.Press(100, 7))
			if tv.scrollX != contentW-8 {
				t.Fatal("scrollbar drag outside the tree did not reach the tail")
			}
			tv.HandleMouse(tuikittest.Release(-1, -1))
			tv.SetContentLeftPadding(0)
			if tv.scrollX != contentW-10 {
				t.Fatal("setter did not reclamp without a bounds change")
			}
			tv.SetContentLeftPadding(2)
			tv.SetBounds(3, 2, 3, 6)
			tv.SetBounds(3, 2, 12, 6)
			s = tuikittest.NewScreen(20, 12)
			tv.HandleMouse(tuikittest.Mouse(5, 3, tcell.WheelLeft))
			tv.SetNodes([]TreeNode{{ID: 1, Label: "R"}})
			tv.Draw(s)
			x := 6
			if !connected {
				x += 4
			}
			if s.RuneAt(x, 3) != 'R' || tv.scrollX != 0 {
				t.Fatal("resize/rebuild lost the requested padding or retained stale scroll")
			}
			tv.SetContentLeftPadding(-1)
			tv.Draw(s)
			if s.RuneAt(x-2, 3) != 'R' {
				t.Fatal("negative padding did not restore the default")
			}
			tv.SetContentLeftPadding(2)
			tv.SetNodes([]TreeNode{{ID: 1, Label: "deep", Depth: 100}})
			if x, y, ok := tv.SelectionAnchor(); !ok || x != 13 || y != 3 {
				t.Fatalf("padded deep anchor escaped the text area: %d,%d,%v", x, y, ok)
			}
		})
	}
}

func TestTreeViewContentLeftPaddingTinyBounds(t *testing.T) {
	for w := -1; w <= 5; w++ {
		for h := -1; h <= 4; h++ {
			for _, padding := range []int{-1, 1, 2, 100} {
				tv := NewTreeView()
				tv.SetContentLeftPadding(padding)
				tv.SetBounds(3, 2, w, h)
				tv.SetNodes([]TreeNode{{ID: 1, Label: "root"}})
				s := tuikittest.NewScreen(12, 10)
				core.FillRect(s, core.Rect{W: 12, H: 10}, '#', theme.StylePanel())
				tv.Draw(s)
				for y := range 10 {
					for x := range 12 {
						if !tv.Bounds().Contains(x, y) && s.RuneAt(x, y) != '#' {
							t.Fatalf("%dx%d padding=%d wrote outside bounds at %d,%d", w, h, padding, x, y)
						}

					}
				}
				tv.HandleMouse(tuikittest.Mouse(4, 3, tcell.WheelRight))
				tv.HandleMouse(tuikittest.Press(4, 3))
				tv.HandleMouse(tuikittest.Release(-1, -1))
			}
		}
	}
}

func TestTreeViewRootContentLeftPadding(t *testing.T) {
	for _, connected := range []bool{false, true} {
		for _, padding := range []int{1, 2} {
			t.Run(fmt.Sprintf("lines=%v/padding=%d", connected, padding), func(t *testing.T) {
				tv := NewTreeView()
				tv.SetBounds(3, 2, 24, 7)
				tv.SetConnectedBranches(connected)
				tv.SetNodes([]TreeNode{
					{ID: 1, Label: "Root", HasKids: true, Expanded: true},
					{ID: 2, Label: "Child", Depth: 1},
					{ID: 3, Label: "Other", HasKids: true},
				})
				baseline := tuikittest.NewScreen(32, 12)
				tv.Draw(baseline)
				tv.SetContentLeftPadding(padding)
				tv.SetRootContentLeftPadding(0)
				s := tuikittest.NewScreen(32, 12)
				tv.Draw(s)
				for row := range 3 {
					for x := 4; x < 26; x++ {
						sourceX := x
						if row == 1 {
							sourceX = max(4, x-padding)
						}
						want := baseline.RuneAt(sourceX, row+3)
						if row == 1 && x < 4+padding {
							want = ' '
						}
						if s.RuneAt(x, row+3) != want || s.StyleAt(x, row+3) != baseline.StyleAt(sourceX, row+3) {
							t.Fatalf("row=%d col=%d did not preserve root position and child padding\n%s",
								row, x, s.Snapshot())
						}
					}
				}
				if x, y, ok := tv.SelectionAnchor(); !ok || x != 4 || y != 3 {
					t.Fatalf("root menu anchor = %d,%d,%v, want 4,3,true", x, y, ok)
				}
				if connected {
					clickRow(tv, 4, 3)
					clickRow(tv, 4, 3)
				} else {
					clickRow(tv, 4, 3)
				}
				if tv.SelectedNode().Expanded {
					t.Fatal("clicking the root at its unpadded position did not collapse it")
				}
				tv.SelectID(2)
				wantX := 4 + padding
				if !connected {
					wantX += 2
				}
				if x, y, ok := tv.SelectionAnchor(); !ok || x != wantX || y != 4 {
					t.Fatalf("child anchor did not retain its padding: %d,%d,%v", x, y, ok)
				}
			})
		}
	}
}

func TestTreeViewRootContentLeftPaddingScroll(t *testing.T) {
	for _, connected := range []bool{false, true} {
		for _, longestRoot := range []bool{false, true} {
			t.Run(fmt.Sprintf("lines=%v/longestRoot=%v", connected, longestRoot), func(t *testing.T) {
				tv := NewTreeView()
				tv.SetBounds(3, 2, 14, 6)
				tv.SetConnectedBranches(connected)
				tv.SetContentLeftPadding(2)
				nodes := []TreeNode{{ID: 1, Label: "R"}, {ID: 2, Label: "C", Depth: 1}}
				longest := 1
				if longestRoot {
					longest = 0
				}
				nodes[longest].Label = "\u754c" + strings.Repeat("x", 30) + "Z"
				tv.SetNodes(nodes)
				tv.scrollRight()
				for range 20 {
					tv.scrollRight()
				}
				tv.SetRootContentLeftPadding(0)
				visible := 10
				if longestRoot {
					visible = 12
				}
				wantScroll := tv.lineWidth(nodes[longest]) - visible
				if tv.scrollX != wantScroll {
					t.Fatalf("scroll=%d, want %d: root and child viewports differ", tv.scrollX, wantScroll)
				}
				s := tuikittest.NewScreen(24, 12)
				tv.Draw(s)
				if s.RuneAt(15, longest+3) != 'Z' {
					t.Fatalf("right edge did not reach exactly the final glyph\n%s", s.Snapshot())
				}
				tv.HandleMouse(tuikittest.Press(6, 7))
				tv.HandleMouse(tuikittest.Press(100, 7))
				tv.HandleMouse(tuikittest.Release(-1, -1))
				if tv.scrollX != wantScroll {
					t.Fatalf("scrollbar max=%d, want %d", tv.scrollX, wantScroll)
				}
				tv.SetBounds(3, 2, 5, 6)
				tv.SetBounds(3, 2, 14, 6)
				for range 20 {
					tv.scrollLeft()
				}
				tv.Draw(s)
				rootX := 4
				if !connected {
					rootX += 4
				}
				wantRoot := 'R'
				if longestRoot {
					wantRoot = '\u754c'
				}
				if s.RuneAt(rootX, 3) != wantRoot {
					t.Fatal("resize lost the unpadded root position")
				}
			})
		}
	}
}
