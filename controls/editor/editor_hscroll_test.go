package editor

import (
	"strings"
	"testing"

	"github.com/radix29/tuikit/tuikittest"
)

// ensureColumnVisible is the horizontal half of ensureCursorVisible. Nothing
// else pins the arithmetic, so a change to it used to go unnoticed.

// TestEditorScrollsSidewaysToFollowTheCaret drives the ensureCursorVisible
// route: a caret walked past the right edge of an unwrapped editor.
func TestEditorScrollsSidewaysToFollowTheCaret(t *testing.T) {
	e := widthEditor(strings.Repeat("x", 200), 20, 3)
	e.cursorCol = 60
	e.ensureCursorVisible()

	if e.scrollCol != 41 {
		t.Fatalf("scrollCol = %d with the caret at display column 60 and a 20-column content area, want 41 (caret on the last column)", e.scrollCol)
	}
	e.cursorCol = 5
	e.ensureCursorVisible()
	if e.scrollCol != 5 {
		t.Errorf("scrollCol = %d after the caret moved back to column 5, want 5", e.scrollCol)
	}
}

// TestEditorKeepsAWideCaretClusterInView: the rule once kept only the caret's
// first column in view, so a caret on a wide rune starting in the last content
// column sat on a clipped (blank) cell and Delete removed a character the user
// could not see.
func TestEditorKeepsAWideCaretClusterInView(t *testing.T) {
	e := widthEditor(strings.Repeat("x", 19)+"漢y", 20, 3)
	e.Focus(true)
	e.cursorCol = 19 // on 漢, display columns 19-20
	e.ensureCursorVisible()
	if e.scrollCol != 1 {
		t.Fatalf("scrollCol = %d with the caret on a wide rune at columns 19-20 of a 20-column area, want 1", e.scrollCol)
	}

	s := tuikittest.NewScreen(20, 3)
	e.Draw(s)
	if got := s.RuneAt(18, 0); got != '漢' {
		t.Errorf("column 18 holds %q, want 漢 under the caret", got)
	}
	if cx, _, shown := s.Cursor(); !shown || cx != 18 {
		t.Errorf("caret at column %d (shown %v), want 18, the cluster's start", cx, shown)
	}
}

// TestEditorScrollsSidewaysToAFarMatch drives the selectMatch route: a match
// inside the viewport vertically but far off it horizontally.
func TestEditorScrollsSidewaysToAFarMatch(t *testing.T) {
	e := widthEditor(strings.Repeat("x", 100)+"needle", 20, 3)
	if err := e.SetSearch(SearchOptions{Query: "needle"}); err != nil {
		t.Fatalf("SetSearch: %v", err)
	}
	if !e.FindNext(1) {
		t.Fatal("FindNext found nothing")
	}
	if e.scrollCol != 87 {
		t.Fatalf("scrollCol = %d after finding a match ending at display column 106, want 87 (its end on the last column)", e.scrollCol)
	}
}

// TestEditorDoesNotScrollSidewaysWhenWrapped: wrapping means there is no
// horizontal scroll to do, and a non-zero scrollCol would draw the wrapped
// text shifted off its left edge.
func TestEditorDoesNotScrollSidewaysWhenWrapped(t *testing.T) {
	e := widthEditor(strings.Repeat("x", 200), 20, 3)
	e.SetWrapMode(true)
	e.cursorCol = 150
	e.ensureCursorVisible()
	e.ensureColumnVisible() // and directly, since ensureCursorVisible skips it when wrapped
	if e.scrollCol != 0 {
		t.Errorf("scrollCol = %d in wrap mode, want 0", e.scrollCol)
	}
}
