package core

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
)

// Continuation bars must sit exactly under the connector column of the
// ancestor they continue, for every supported spacing, and the row's own
// connector must start where its parent's content starts.
func TestTreePrefixGuideColumnsMatchAncestorConnectors(t *testing.T) {
	for _, layout := range []TreePrefixLayout{
		{ChildLeaf: 3, LevelWidth: 3},
		{Indent: 2, ChildLeaf: 4, ChildBranch: 4},
		{Indent: 1, LevelWidth: 5, ChildLeaf: 6, ChildBranch: 7},
	} {
		const depth = 4
		var sb strings.Builder
		AppendTreePrefix(&sb, TreePrefixRow{
			Depth: depth, Continuation: []bool{true, false, true}, LastSibling: false,
		}, layout)
		cells := []rune{}
		for _, r := range sb.String() {
			cells = append(cells, r) // box-drawing glyphs are single column
		}
		for level, want := range []bool{true, false, true} {
			col, _ := layout.PrefixColumns(TreePrefixRow{Depth: level + 1})
			if got := cells[col] == '│'; got != want {
				t.Errorf("%+v: level %d bar=%v at column %d in %q", layout, level, got, col, sb.String())
			}
		}
		own, _ := layout.PrefixColumns(TreePrefixRow{Depth: depth})
		if cells[own] != '├' {
			t.Errorf("%+v: own connector at column %d is %q in %q", layout, own, cells[own], sb.String())
		}
		for i, r := range cells[:own] {
			if r != '│' && r != ' ' {
				t.Errorf("%+v: unexpected %q at column %d before own connector", layout, r, i)
			}
		}
	}
}

// Nil, short and over-long continuation slices are all supported inputs.
func TestTreePrefixContinuationLengths(t *testing.T) {
	layout := TreePrefixLayout{ChildLeaf: 3, LevelWidth: 3}
	for _, c := range []struct {
		name string
		cont []bool
		want string
	}{
		{"nil", nil, "         └─ "},
		{"empty", []bool{}, "         └─ "},
		{"short", []bool{true}, "│        └─ "},
		{"exact", []bool{true, false, true, false}, "│     │  └─ "},
		{"extra ignored", []bool{true, true, true, true, true, true}, "│  │  │  └─ "},
	} {
		var sb strings.Builder
		AppendTreePrefix(&sb, TreePrefixRow{Depth: 4, LastSibling: true, Continuation: c.cont}, layout)
		if sb.String() != c.want {
			t.Errorf("%s: got %q want %q", c.name, sb.String(), c.want)
		}
		if got := DisplayWidth(sb.String()); got != 12 {
			t.Errorf("%s: width %d, want content start 12", c.name, got)
		}
	}
}

// A root row has no prefix: its text starts at the root columns whatever the
// sibling or continuation state says.
func TestTreePrefixRootIgnoresContinuationAndSibling(t *testing.T) {
	layout := TreePrefixLayout{Indent: 2, RootBranch: 4, RootLeaf: 4}
	var a, b strings.Builder
	AppendTreePrefix(&a, TreePrefixRow{Marker: TreeLeaf}, layout)
	AppendTreePrefix(&b, TreePrefixRow{Marker: TreeLeaf, LastSibling: true, Continuation: []bool{true}}, layout)
	if a.String() != "    " || b.String() != a.String() {
		t.Fatalf("root leaf = %q / %q, want four spaces regardless of sibling state", a.String(), b.String())
	}
}

// What ClippedTextWidth predicts must be what a draw actually puts on screen
// after the prefix, for narrow and wide glyphs, combining marks and flags.
func TestClippedTextWidthMatchesRenderedRowAfterPrefix(t *testing.T) {
	layout := TreePrefixLayout{ChildLeaf: 3, LevelWidth: 3}
	ops := []string{"Scan", "\u754cScan", "a\u754cb", "e\u0301x", "\U0001f1fa\U0001f1f8x", "\u0301x", "Index\u754cSeek"}
	for _, op := range ops {
		for depth := 0; depth <= 3; depth++ {
			start, width := layout.PrefixColumns(TreePrefixRow{Depth: depth})
			for total := start + width; total <= start+width+DisplayWidth(op)+2; total++ {
				var prefix strings.Builder
				AppendTreePrefix(&prefix, TreePrefixRow{Depth: depth, LastSibling: true}, layout)
				buf := NewBuffer(total, 1)
				buf.Fill('.', tcell.StyleDefault)
				DrawTextClipped(buf, 0, 0, total, tcell.StyleDefault, prefix.String()+op)
				row := strings.TrimRight(buf.Row(0), ".")
				rendered := DisplayWidth(row) - (start + width)
				if rendered < 0 {
					rendered = 0
				}
				predicted := ClippedTextWidth(op, total-start-width)
				if rendered != predicted {
					t.Errorf("op %q depth %d total %d: drew %d columns of op (row %q), predicted %d",
						op, depth, total, rendered, row, predicted)
				}
			}
		}
	}
}
