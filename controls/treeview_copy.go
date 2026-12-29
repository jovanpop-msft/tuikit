package controls

import "github.com/radix29/tuikit/core"

// CopyTarget is the tree as a copy-only core.ClipboardTarget over CopyText,
// or nil when CopyText is unset. It is a separate value, not TreeView's own
// method set, so a host that probes its focused widget for a ClipboardTarget
// finds none on a tree that offers no copy.
func (tv *TreeView) CopyTarget() core.ClipboardTarget {
	if tv.CopyText == nil {
		return nil
	}
	return treeCopyTarget{tv}
}

type treeCopyTarget struct{ tv *TreeView }

func (t treeCopyTarget) ClipboardCopyText() (string, bool) {
	n := t.tv.SelectedNode()
	if n == nil {
		return "", false
	}
	return t.tv.CopyText(*n)
}

func (t treeCopyTarget) CanClipboardCopy() bool { return t.tv.SelectedNode() != nil }
func (t treeCopyTarget) HasSelection() bool     { return false }
func (t treeCopyTarget) SelectedText() string   { return "" }
func (t treeCopyTarget) Cut() string            { return "" }
func (t treeCopyTarget) Paste(string)           {}
func (t treeCopyTarget) SelectAll()             {}
func (t treeCopyTarget) CanCopy() bool          { return t.CanClipboardCopy() }
func (t treeCopyTarget) CanCut() bool           { return false }
func (t treeCopyTarget) CanPaste() bool         { return false }
func (t treeCopyTarget) CanSelectAll() bool     { return false }
