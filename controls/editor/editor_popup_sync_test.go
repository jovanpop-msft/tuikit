package editor

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

// An action that moves the text or caret outside the key path closes the popup:
// its replace span names a column of the text before it.
func TestEditorActionsCloseCompletion(t *testing.T) {
	for name, act := range map[string]func(e *Editor){
		"Cut":            func(e *Editor) { e.Cut() },
		"Undo":           func(e *Editor) { e.Undo() },
		"Redo":           func(e *Editor) { e.Undo(); e.updateCompletion(); e.Redo() },
		"DuplicateLines": func(e *Editor) { e.DuplicateLines() },
		"SelectRange":    func(e *Editor) { e.SelectRange(0, 0, 0, 1) },
		"GoToLine":       func(e *Editor) { e.GoToLine(1) },
		"FindNext": func(e *Editor) {
			if err := e.SetSearch(SearchOptions{Query: "x"}); err != nil {
				t.Fatal(err)
			}
			e.FindNext(1)
		},
	} {
		e := newTestEditor("\nx")
		e.SetCompletionProvider(testCompletionProvider("Customers", "Custom"))
		typeString(e, "Cust")
		e.HandleKey(tuikittest.Key(tcell.KeyLeft, tcell.ModShift))
		if !e.OverlayActive() || e.SelectedText() != "t" {
			t.Fatalf("%s: setup: open = %v, selection %q", name, e.OverlayActive(), e.SelectedText())
		}
		act(e)
		if e.OverlayActive() {
			t.Errorf("%s left the completion popup open", name)
		}
	}
}

// Typing on after Up/Down selects the best match again, not whatever moved into
// the old row; a refresh at the same caret keeps the user's pick.
func TestEditorCompletionSelectionFollowsItems(t *testing.T) {
	e := newTestEditor("")
	e.SetCompletionProvider(testCompletionProvider("Ca", "Cb", "Cust1", "Cust2", "Cust3"))
	typeString(e, "C")
	e.HandleKey(tuikittest.Key(tcell.KeyDown))
	e.HandleKey(tuikittest.Key(tcell.KeyDown))

	e.completionProvider = testCompletionProvider("Aa", "C0", "Ca", "Cb", "Cust1", "Cust2")
	e.RefreshCompletion()
	if got := e.completionItems[e.completionSel].Text; got != "Cust1" || !e.completionPicked {
		t.Errorf("after refresh: selected %q (picked %v), want the picked Cust1", got, e.completionPicked)
	}

	e.HandleKey(tuikittest.Key(tcell.KeyDown))
	typeString(e, "u")
	if got := e.completionItems[e.completionSel].Text; got != "Cust1" || e.completionPicked {
		t.Errorf("after typing: selected %q (picked %v), want Cust1 preselected", got, e.completionPicked)
	}
}

// A click picks a Soft candidate as Down does, so Enter commits it.
func TestEditorCompletionClickPicksSoftItem(t *testing.T) {
	e := newTestEditor("")
	e.SetBounds(0, 0, 60, 20)
	e.SetCompletionProvider(func(CompletionRequest) ([]CompletionItem, int) {
		return []CompletionItem{{Text: "outer", Label: "outer", Soft: true}}, 0
	})
	typeString(e, "o")
	r := e.completionRect()
	e.HandleMouse(tuikittest.Press(r.X, r.Y))
	e.HandleMouse(tuikittest.Release(r.X, r.Y))
	e.HandleKey(tuikittest.Key(tcell.KeyEnter))
	if got := e.Text(); got != "outer" {
		t.Errorf("Text() = %q, want %q", got, "outer")
	}
}

// Replacing the last match ends as selectMatch does: goal column on the caret,
// caret in view.
func TestReplaceCurrentLastMatchSettlesCursor(t *testing.T) {
	e := newTestEditor("foo\nabcdefghij")
	if err := e.SetSearch(SearchOptions{Query: "foo", Replace: "longer"}); err != nil {
		t.Fatal(err)
	}
	e.FindNext(1)
	if !e.ReplaceCurrent() {
		t.Fatal("nothing replaced")
	}
	e.HandleKey(tuikittest.Key(tcell.KeyDown))
	if _, col := e.CursorPos(); col != len("longer") {
		t.Errorf("Down after Replace: col = %d, want %d", col, len("longer"))
	}
}

// A double-click on blanks selects no word but still starts a drag.
func TestDoubleClickOnBlankThenDragSelects(t *testing.T) {
	e := newTestEditor("    foo bar")
	e.SetGutterVisible(false)
	e.SetBounds(0, 0, 40, 5)
	e.HandleMouse(tuikittest.Press(1, 0))
	e.HandleMouse(tuikittest.Release(1, 0))
	e.HandleMouse(tuikittest.Press(1, 0))
	if e.HasSelection() {
		t.Fatalf("double-click on blanks selected %q", e.SelectedText())
	}
	e.HandleMouse(tuikittest.Press(6, 0))
	if got := e.SelectedText(); got != "   fo" {
		t.Errorf("drag selected %q, want %q", got, "   fo")
	}
}

// A space typed after a full-width row hangs in the caret's column; the caret
// stays there rather than vanishing.
func TestWrappedCaretAfterHangingSpaceIsShown(t *testing.T) {
	e := newWrappedTestEditor("abcdefghi", 10, 4)
	e.SetGutterVisible(false)
	e.SetBounds(0, 0, 10, 4)
	e.Focus(true)
	e.HandleKey(tuikittest.Key(tcell.KeyEnd))
	e.HandleKey(tuikittest.Rune(' '))
	s := &caretScreen{x: -1}
	e.Draw(s)
	if s.x != 9 || s.y != 0 {
		t.Errorf("caret at (%d,%d), want (9,0)", s.x, s.y)
	}
}

type caretScreen struct {
	discardScreen
	x, y int
}

func (s *caretScreen) ShowCursor(x, y int) { s.x, s.y = x, y }
