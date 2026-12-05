package controls

import (
	"slices"
	"testing"

	"github.com/radix29/tuikit/tuikittest"
)

// TestTreeModelOrdinaryRebuildRetainsPrefixMode checks that only the explicit
// mode rebuild changes the prefix mode: Rebuild, Collapse/Expand and a load
// delivery keep whichever mode was last published, drawing and hit-testing
// included, and none of them reports a selection.
func TestTreeModelOrdinaryRebuildRetainsPrefixMode(t *testing.T) {
	for _, connected := range []bool{true, false} {
		name := "legacy"
		if connected {
			name = "connected"
		}
		t.Run(name, func(t *testing.T) {
			tr := newTMTree()
			root, kids := tr.root()
			tr.m.RebuildWithConnectedBranches(connected)
			tr.selects = nil

			tr.m.Rebuild()
			tr.m.Collapse(root)
			tr.m.Expand(root)
			tr.m.Expand(kids[0])
			tr.deliver(kids[0], "x")
			if tr.view.connectedBranches != connected {
				t.Fatalf("ordinary rebuild changed connectedBranches to %v", tr.view.connectedBranches)
			}
			if want := []string{"srv", "a", "x", "b", "c"}; !slices.Equal(tr.labels(), want) {
				t.Fatalf("rows = %q, want %q", tr.labels(), want)
			}
			if len(tr.selects) != 0 {
				t.Fatalf("mode-retaining rebuilds reported selections %v", tr.selects)
			}
			s := tuikittest.NewScreen(40, 30)
			tr.view.Draw(s)
			gotConnector := s.RuneAt(1, 2) == '├'
			if gotConnector != connected {
				t.Fatalf("child row connector = %v, want %v\n%s", gotConnector, connected, s.Snapshot())
			}
			if !connected && s.RuneAt(1, 1) != '[' {
				t.Fatalf("legacy root lost its [-] expander\n%s", s.Snapshot())
			}
		})
	}
}

// TestTreeModelModeRoundTripHitGeometry drives real clicks through a model
// that is switched on and back off: each mode toggles only on its own prefix
// columns, so the legacy [+]/[-] field returns after a connected phase.
func TestTreeModelModeRoundTripHitGeometry(t *testing.T) {
	cases := []struct {
		name      string
		connected bool
		x         int // screen column; the panel's inner area starts at 1
		row       int // screen row; 1 is the root
		wantNode  int // index into kids that must toggle, -1 for none
	}{
		{"connected connector", true, 2, 2, 0},
		{"connected blank past label", true, 5, 3, -1},
		{"connected text only selects", true, 4, 2, -1},
		{"legacy expander field", false, 5, 3, 1},
		{"legacy connector column inert", false, 2, 2, -1},
		{"legacy text only selects", false, 7, 2, -1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tr := newTMTree()
			_, kids := tr.root()
			// Round trip: legacy default, connected, then the mode under test.
			tr.m.RebuildWithConnectedBranches(true)
			tr.m.RebuildWithConnectedBranches(c.connected)
			tr.loads = nil
			clickRow(tr.view, c.x, c.row)
			for i, k := range kids {
				if want := i == c.wantNode; k.Expanded != want {
					t.Fatalf("kid %d Expanded = %v, want %v (click %d,%d)", i, k.Expanded, want, c.x, c.row)
				}
			}
			if c.wantNode < 0 && len(tr.loads) != 0 {
				t.Fatalf("inert click started loads %v", tr.loads)
			}
		})
	}
}

// TestTreeModelModeRebuildFailureKeepsPublishedState checks that a Row callback
// that panics mid-projection leaves the previous mode, rows and guides intact:
// the mode is applied only together with the replacement rows.
func TestTreeModelModeRebuildFailureKeepsPublishedState(t *testing.T) {
	tr := newTMTree()
	tr.root()
	tr.m.RebuildWithConnectedBranches(false)
	before := slices.Clone(tr.labels())
	good := tr.m.Row
	tr.m.Row = func(n *tmNode, d int) TreeNode {
		if n.name == "b" {
			panic("row failed")
		}
		return good(n, d)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("Row panic was swallowed")
			}
		}()
		tr.m.RebuildWithConnectedBranches(true)
	}()
	if tr.view.connectedBranches || !slices.Equal(tr.labels(), before) {
		t.Fatalf("failed rebuild published partial state: connected=%v rows=%q",
			tr.view.connectedBranches, tr.labels())
	}
	tr.m.Row = good
	s := tuikittest.NewScreen(40, 30)
	tr.view.Draw(s)
	if s.RuneAt(1, 1) != '[' {
		t.Fatalf("legacy drawing changed after failed rebuild\n%s", s.Snapshot())
	}
}
