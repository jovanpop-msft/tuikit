package controls

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

// TestTreeViewConnectedBranchesRowStylesCoverWholeRow checks that, in every
// palette, connector glyphs and trailing cells of a connected-branch row carry
// the same style as its label: selected, current, current+selected, dim, plain.
func TestTreeViewConnectedBranchesRowStylesCoverWholeRow(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	const w, h = 30, 8
	nodes := []TreeNode{
		{ID: 1, Label: "R", HasKids: true, Expanded: true},
		{ID: 2, Label: "plain", Depth: 1},
		{ID: 3, Label: "dim", Depth: 1, Dim: true},
		{ID: 4, Label: "cur", Depth: 1, Emphasis: true},
		{ID: 5, Label: "last", Depth: 1},
	}
	for name, p := range map[string]theme.Palette{
		"Default": theme.Default, "Light": theme.Light, "MC": theme.MC, "MCRetro": theme.MCRetro,
	} {
		t.Run(name, func(t *testing.T) {
			theme.SetPalette(p)
			tv := NewTreeView()
			tv.Focus(true)
			tv.SetBounds(0, 0, w, h)
			tv.SetConnectedBranches(true)
			tv.SetNodes(nodes)
			s := tuikittest.NewScreen(w, h)
			cases := []struct {
				sel  TreeNodeID
				row  int
				want tcell.Style
			}{
				{1, 2, theme.StylePanel()},
				{1, 3, theme.StylePanel().Foreground(theme.StyleDisabled().GetForeground())},
				{1, 4, theme.StyleTreeCurrent()},
				{2, 2, theme.StyleTreeSelected()},
				{3, 3, theme.StyleTreeSelected()}, // dim never wins over selection
				{4, 4, theme.StyleTreeCurrentSelected()},
			}
			for _, c := range cases {
				tv.SelectID(c.sel)
				tv.Draw(s)
				y := c.row // screen row: top border is y=0, root y=1
				// Connector column (x=1) through the last inner column.
				for x := 1; x < w-1; x++ {
					if got := s.StyleAt(x, y); got != c.want {
						t.Fatalf("sel=%d row=%d x=%d style %v, want %v\n%s", c.sel, c.row, x, got, c.want, s.Snapshot())
					}
				}
				if r := s.RuneAt(1, y); r != '├' && r != '└' {
					t.Fatalf("sel=%d row=%d connector = %q\n%s", c.sel, c.row, r, s.Snapshot())
				}
			}
		})
	}
}

// TestTreeViewConnectedBranchesModeToggleLeavesNoStaleCells repeatedly switches
// the prefix mode on one screen and checks that no glyph of the other mode
// survives past the new row text.
func TestTreeViewConnectedBranchesModeToggleLeavesNoStaleCells(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	const w, h = 24, 6
	tv := NewTreeView()
	tv.SetBounds(0, 0, w, h)
	tv.SetNodes([]TreeNode{
		{ID: 1, Label: "R", HasKids: true, Expanded: true},
		{ID: 2, Label: "child", Depth: 1},
	})
	s := tuikittest.NewScreen(w, h)
	for i, st := range []struct {
		name      string
		p         theme.Palette
		connected bool
	}{
		{"Default", theme.Default, false}, {"MC", theme.MC, true}, {"Light", theme.Light, false},
		{"MCRetro", theme.MCRetro, true}, {"Default", theme.Default, false}, {"MC", theme.MC, true},
	} {
		p, connected := st, st.connected
		theme.SetPalette(st.p)
		tv.SetConnectedBranches(connected)
		tv.Draw(s)
		wantRoot, wantChild := "[-] R", "      child"
		if connected {
			wantRoot, wantChild = "R", "└─ child"
		}
		for row, want := range []string{wantRoot, wantChild} {
			for x := 0; x < w-2; x++ {
				var r rune = ' '
				if x < len([]rune(want)) {
					r = []rune(want)[x]
				}
				if got := s.RuneAt(x+1, row+1); got != r {
					t.Fatalf("step %d (%s) row %d col %d = %q, want %q\n%s", i, p.name, row, x, got, r, s.Snapshot())
				}
			}
		}
	}
}
