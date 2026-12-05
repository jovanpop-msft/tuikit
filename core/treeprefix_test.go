package core

import (
	"strings"
	"testing"
)

func TestAppendTreePrefix(t *testing.T) {
	plan := TreePrefixLayout{RootBranch: 2, ChildLeaf: 3, ChildBranch: 5}
	mc := TreePrefixLayout{Indent: 2, RootLeaf: 4, RootBranch: 4, ChildLeaf: 4, ChildBranch: 4}
	plain := TreePrefixLayout{ChildLeaf: 3, LevelWidth: 3}
	for _, c := range []struct {
		name   string
		row    TreePrefixRow
		layout TreePrefixLayout
		want   string
	}{
		{"plan root leaf", TreePrefixRow{}, plan, ""},
		{"plan root collapsed", TreePrefixRow{Marker: TreeCollapsed}, plan, "─ "},
		{"plan root branch", TreePrefixRow{Marker: TreeExpanded}, plan, "╷ "},
		{"plan child", TreePrefixRow{Depth: 1, Marker: TreeCollapsed}, plan, "├──  "},
		{"plan last leaf", TreePrefixRow{Depth: 1, LastSibling: true}, plan, "└─ "},
		{"plan continuation", TreePrefixRow{Depth: 2, Continuation: []bool{true}, Marker: TreeExpanded}, plan, "│ ├─┬  "},
		{"mc root leaf", TreePrefixRow{}, mc, "    "},
		{"mc root collapsed", TreePrefixRow{Marker: TreeCollapsed}, mc, "  ─ "},
		{"mc root branch", TreePrefixRow{Marker: TreeExpanded}, mc, "  ╷ "},
		{"mc collapsed", TreePrefixRow{Depth: 1, Marker: TreeCollapsed}, mc, "  ├── "},
		{"mc empty", TreePrefixRow{Depth: 1, LastSibling: true, Marker: TreeExpandedEmpty}, mc, "  └── "},
		{"mc continuation", TreePrefixRow{Depth: 2, Continuation: []bool{true}, Marker: TreeExpanded}, mc, "  │ ├─┬ "},
		{"missing ancestor", TreePrefixRow{Depth: 3, LastSibling: true}, mc, "      └─  "},
		{"plain root", TreePrefixRow{}, plain, ""},
		{"plain child", TreePrefixRow{Depth: 1}, plain, "├─ "},
		{"plain grandchild", TreePrefixRow{Depth: 2, LastSibling: true, Continuation: []bool{true}}, plain, "│  └─ "},
	} {
		t.Run(c.name, func(t *testing.T) {
			var b strings.Builder
			b.WriteString("body:")
			AppendTreePrefix(&b, c.row, c.layout)
			if got := b.String(); got != "body:"+c.want {
				t.Fatalf("prefix = %q, want %q", got, "body:"+c.want)
			}
		})
	}
}

func TestTreePrefixParentContentAlignment(t *testing.T) {
	layout := TreePrefixLayout{ChildLeaf: 3, LevelWidth: 3}
	for depth := range 5 {
		start, width := layout.PrefixColumns(TreePrefixRow{Depth: depth})
		childStart, _ := layout.PrefixColumns(TreePrefixRow{Depth: depth + 1})
		if childStart != start+width {
			t.Fatalf("depth %d: child starts at %d, parent content at %d", depth, childStart, start+width)
		}
	}

}

func TestTreePrefixGeometryMatchesDrawing(t *testing.T) {
	for _, layout := range []TreePrefixLayout{
		{},
		{Indent: 2, RootBranch: 1, ChildLeaf: 1, ChildBranch: 1},
		{Indent: -2, LevelWidth: -1, RootLeaf: -1, RootBranch: -1, ChildLeaf: -1, ChildBranch: -1},
	} {
		for _, depth := range []int{0, 1, 3} {
			for marker := TreeLeaf; marker <= TreeExpandedEmpty; marker++ {
				row := TreePrefixRow{Depth: depth, Marker: marker, Continuation: []bool{true, false}}
				var line strings.Builder
				AppendTreePrefix(&line, row, layout)
				start, width := layout.PrefixColumns(row)
				if got := DisplayWidth(line.String()); got != start+width {
					t.Fatalf("layout %+v depth %d marker %d: drew %d columns, geometry %d+%d",
						layout, depth, marker, got, start, width)
				}
			}
		}
	}
}

func TestTreePrefixExpandedJunctionAlignment(t *testing.T) {
	for _, step := range []int{1, 3, 5} {
		layout := TreePrefixLayout{LevelWidth: step, ChildBranch: 1}
		var line strings.Builder
		AppendTreePrefix(&line, TreePrefixRow{Depth: 1, LastSibling: true, Marker: TreeExpanded}, layout)
		childStart, _ := layout.PrefixColumns(TreePrefixRow{Depth: 2})
		if childStart != step {
			t.Fatalf("step %d: child connector starts at %d", step, childStart)
		}
		runes := []rune(line.String())
		if childStart >= len(runes) || runes[childStart] != '┬' {
			t.Fatalf("step %d: junction in %q is not above child column %d", step, line.String(), childStart)
		}
		start, width := layout.PrefixColumns(TreePrefixRow{Depth: 1, Marker: TreeExpanded})
		if DisplayWidth(line.String()) != start+width {
			t.Fatalf("step %d: junction extension exceeds reported width", step)
		}
	}
}
