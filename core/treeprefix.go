package core

import "strings"

// TreeMarker is a branch's presentation state, independent of input policy.
type TreeMarker uint8

const (
	TreeLeaf TreeMarker = iota
	TreeCollapsed
	TreeExpanded
	TreeExpandedEmpty
)

// TreePrefixRow describes one visible row. Continuation omits the root and
// runs from depth 1 to Depth-1; missing levels are blank.
type TreePrefixRow struct {
	Depth        int
	LastSibling  bool
	Continuation []bool
	Marker       TreeMarker
}

// TreePrefixLayout keeps each consumer's text columns. Root widths include
// Indent; child widths follow the ancestor columns and include the connector.
// Undersized widths grow to fit the glyphs; a zero LevelWidth uses two columns.
type TreePrefixLayout struct {
	Indent      int
	LevelWidth  int // zero uses the original two-column ancestor spacing
	RootLeaf    int
	RootBranch  int
	ChildLeaf   int
	ChildBranch int
}

func (layout TreePrefixLayout) levelWidth() int {
	if layout.LevelWidth == 0 {
		return 2
	}
	return max(1, layout.LevelWidth)
}

// PrefixColumns returns the own prefix's virtual start and width, excluding
// ancestor columns. Hosts use the same geometry for drawing and hit-testing.
func (layout TreePrefixLayout) PrefixColumns(row TreePrefixRow) (start, width int) {
	if row.Depth == 0 {
		if row.Marker == TreeLeaf {
			return 0, max(0, layout.RootLeaf)
		}
		return 0, max(max(0, layout.Indent)+1, layout.RootBranch)
	}
	width = max(2, layout.ChildLeaf)
	if row.Marker != TreeLeaf {
		width = max(layout.levelWidth()+1, layout.ChildBranch)
	}
	return max(0, layout.Indent) + max(0, row.Depth-1)*layout.levelWidth(), width
}

// AppendTreePrefix appends connected branches without allocating a prefix
// string. Junctions align with the next depth's connector; roots have no bars.
func AppendTreePrefix(dst *strings.Builder, row TreePrefixRow, layout TreePrefixLayout) {
	_, width := layout.PrefixColumns(row)
	spaces := func(n int) {
		for range max(0, n) {
			dst.WriteByte(' ')
		}
	}
	marker := '─'
	if row.Marker == TreeExpanded {
		marker = '┬'
		if row.Depth == 0 {
			marker = '╷'
		}
	}
	if row.Depth == 0 {
		if row.Marker == TreeLeaf {
			spaces(width)
		} else {
			spaces(layout.Indent)
			dst.WriteRune(marker)
			spaces(width - max(0, layout.Indent) - 1)
		}
		return
	}
	spaces(layout.Indent)
	step := layout.levelWidth()
	for level := range row.Depth - 1 {
		if level < len(row.Continuation) && row.Continuation[level] {
			dst.WriteRune('│')
			spaces(step - 1)
		} else {
			spaces(step)
		}
	}
	if row.LastSibling {
		dst.WriteRune('└')
	} else {
		dst.WriteRune('├')
	}
	if row.Marker == TreeLeaf {
		dst.WriteRune('─')
		spaces(width - 2)
	} else {
		for range step - 1 {
			dst.WriteRune('─')
		}
		dst.WriteRune(marker)
		spaces(width - step - 1)
	}
}

// Prefixes renders leaf-row decoration from parent-before-child depths.
// Zero starts a root; negative depths are treated as zero. Depths are not changed.
func (layout TreePrefixLayout) Prefixes(depths []int) []string {
	last := make([]bool, len(depths))
	var stack []int
	maxDepth := 0
	for row := len(depths) - 1; row >= 0; row-- {
		depth := max(0, depths[row])
		maxDepth = max(maxDepth, depth)
		for len(stack) > 0 && max(0, depths[stack[len(stack)-1]]) > depth {
			stack = stack[:len(stack)-1]
		}
		last[row] = len(stack) == 0 || max(0, depths[stack[len(stack)-1]]) < depth
		stack = append(stack, row)
	}
	continuation := make([]bool, maxDepth)
	for i := range continuation {
		continuation[i] = true
	}
	prefixes := make([]string, len(depths))
	for row, value := range depths {
		depth := max(0, value)
		previousDepth := len(continuation)
		continuation = continuation[:depth]
		if depth > previousDepth {
			clear(continuation[previousDepth:])
		}
		var prefix strings.Builder
		AppendTreePrefix(&prefix, TreePrefixRow{
			Depth: depth, LastSibling: last[row], Continuation: continuation[:max(0, depth-1)],
		}, layout)
		prefixes[row] = prefix.String()
		if depth > 0 {
			continuation[depth-1] = !last[row]
		}
	}
	return prefixes
}
