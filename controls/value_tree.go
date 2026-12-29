package controls

import "github.com/radix29/gokit/textutil"

// ValueNode is one node of a structured value (a document, an object, a list,
// a field) as ShowValueTree shows it: a row, the text Copy takes, and its
// children, produced on the node's first expand. A source decoder builds the
// tree; nothing here knows the format.
type ValueNode struct {
	Label    string             // the row; made one line (textutil.OneLine)
	Text     string             // what Copy on the row takes
	Children func() []ValueNode // nil for a leaf
}

type valueItem struct {
	TreeItem[*valueItem]
	v ValueNode
}

// ShowValueTree replaces view's rows with the tree under root, root expanded
// one level when it has children. It takes over view's OnExpand, OnCollapse,
// OnSelect and CopyText.
func ShowValueTree(view *TreeView, root ValueNode) {
	view.SetNodes(nil)
	m := NewTreeModel[*valueItem](view)
	m.Row = func(n *valueItem, _ int) TreeNode {
		return TreeNode{Label: textutil.OneLine(n.v.Label), HasKids: n.v.Children != nil}
	}
	m.Load = func(n *valueItem) {
		var kids []*valueItem
		for _, c := range n.v.Children() {
			kids = append(kids, &valueItem{v: c})
		}
		m.SetChildren(n, kids)
		m.Rebuild()
	}
	view.CopyText = func(n TreeNode) (string, bool) {
		it, ok := n.Tag.(*valueItem)
		if !ok {
			return "", false
		}
		return it.v.Text, true
	}
	r := &valueItem{v: root}
	m.AddRoot(r)
	if root.Children != nil {
		m.Expand(r)
	}
}
