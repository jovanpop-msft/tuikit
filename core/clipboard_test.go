package core

import "testing"

type copyOnlyValue struct {
	CopyOnly
	text string
}

func (v *copyOnlyValue) HasSelection() bool   { return v.text != "" }
func (v *copyOnlyValue) SelectedText() string { return v.text }
func (v *copyOnlyValue) CanCopy() bool        { return v.HasSelection() }

func TestCopyOnlyRefusesEveryEdit(t *testing.T) {
	v := &copyOnlyValue{text: "value"}
	var target ClipboardTarget = v
	if got := target.Cut(); got != "" {
		t.Errorf("Cut = %q, want nothing cut", got)
	}
	target.Paste("other")
	target.SelectAll()
	if v.text != "value" {
		t.Errorf("text = %q after Cut, Paste and SelectAll, want it unchanged", v.text)
	}
	if target.CanCut() || target.CanPaste() || target.CanSelectAll() {
		t.Errorf("CanCut=%v CanPaste=%v CanSelectAll=%v, want all false",
			target.CanCut(), target.CanPaste(), target.CanSelectAll())
	}
	if !target.CanCopy() || target.SelectedText() != "value" {
		t.Errorf("CanCopy=%v SelectedText=%q, want the embedder's own", target.CanCopy(), target.SelectedText())
	}
}
