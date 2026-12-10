package editor

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

// TestEditorScrollbarDragScrolls mirrors controls' DataGrid scrollbar-drag test for Editor in
// plain (non-wrap) mode.
func TestEditorScrollbarDragScrolls(t *testing.T) {
	lines := make([]string, 40)
	for i := range lines {
		lines[i] = "line"
	}
	e := newTestEditor(strings.Join(lines, "\n"))
	e.SetBounds(0, 0, 30, 10)
	sbX := e.rect.Right() - 1

	if !e.HandleMouse(tcell.NewEventMouse(sbX, e.rect.Y+e.rect.H-1, tcell.Button1, tcell.ModNone)) {
		t.Fatal("HandleMouse on scrollbar column should be handled")
	}
	if !e.gestureIs(editorVBar) {
		t.Fatal("pressing on the scrollbar should start a thumb drag")
	}
	if e.scrollRow == 0 {
		t.Error("scrollRow should have jumped forward when clicking near the bottom of the track")
	}
	if e.cursorRow != 0 {
		t.Errorf("cursorRow = %d, clicking the scrollbar must not move the text cursor", e.cursorRow)
	}

	e.HandleMouse(tcell.NewEventMouse(sbX, e.rect.Y, tcell.ButtonNone, tcell.ModNone))
	if e.gestureHeld() {
		t.Error("the thumb drag should end on release")
	}
}

// TestEditorCompletionPopupScrollbarDragScrolls confirms dragging the
// IntelliSense popup's own scrollbar scrolls its candidate list instead of
// being read as a click that commits whatever candidate sits under it.
func TestEditorCompletionPopupScrollbarDragScrolls(t *testing.T) {
	e := newTestEditor("")
	e.SetBounds(0, 0, 40, 20)
	candidates := make([]string, 15)
	for i := range candidates {
		candidates[i] = "c" + string(rune('a'+i))
	}
	e.SetCompletionProvider(testCompletionProvider(candidates...))
	e.HandleKey(tuikittest.Rune('c', tcell.ModNone))
	if !e.completionOpen {
		t.Fatal("completion popup should be open after typing a matching prefix")
	}
	if len(e.completionItems) <= maxCompletionRows {
		t.Fatalf("test needs more candidates than maxCompletionRows (%d) to exercise scrolling", maxCompletionRows)
	}

	rect := e.completionRect()
	sbX := rect.Right() - 1
	selBefore := e.completionSel

	if !e.HandleMouse(tcell.NewEventMouse(sbX, rect.Y+rect.H-1, tcell.Button1, tcell.ModNone)) {
		t.Fatal("HandleMouse on the popup's scrollbar column should be handled")
	}
	if !e.gestureIs(editorPopupBar) {
		t.Fatal("pressing on the popup's scrollbar should start a thumb drag")
	}
	if e.completionScroll == 0 {
		t.Error("completionScroll should have jumped forward when clicking near the bottom of the track")
	}
	if e.completionSel != selBefore {
		t.Errorf("completionSel changed to %d, clicking the scrollbar must not commit/select a candidate", e.completionSel)
	}
	if !e.completionOpen {
		t.Error("dragging the scrollbar must not close the popup")
	}

	e.HandleMouse(tcell.NewEventMouse(sbX, rect.Y, tcell.ButtonNone, tcell.ModNone))
	if e.gestureHeld() {
		t.Error("the popup's thumb drag should end on release")
	}
}

// TestEditorScrollbarDragScrollsWrapMode confirms the same works in
// word-wrap mode, where the scrollbar's total is visual rows, not logical
// lines.
func TestEditorScrollbarDragScrollsWrapMode(t *testing.T) {
	lines := make([]string, 40)
	for i := range lines {
		lines[i] = "line"
	}
	e := newTestEditor(strings.Join(lines, "\n"))
	e.SetWrapMode(true)
	e.SetBounds(0, 0, 30, 10)
	sbX := e.rect.Right() - 1

	if !e.HandleMouse(tcell.NewEventMouse(sbX, e.rect.Y+e.rect.H-1, tcell.Button1, tcell.ModNone)) {
		t.Fatal("HandleMouse on scrollbar column should be handled in wrap mode")
	}
	if !e.gestureIs(editorVBar) {
		t.Fatal("pressing on the scrollbar should start a thumb drag")
	}
	if e.scrollRow == 0 {
		t.Error("scrollRow should have jumped forward when clicking near the bottom of the track")
	}
	if e.cursorRow != 0 {
		t.Errorf("cursorRow = %d, clicking the scrollbar must not move the text cursor", e.cursorRow)
	}
}

func TestEditorScrollbarCornerDoesNotPlaceHiddenCaret(t *testing.T) {
	e := wideTestEditor()
	e.cursorCol = 3
	e.selecting = true
	before := e.SelectedText()
	x, y := e.rect.Right()-1, e.rect.Bottom()-1
	if !e.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone)) {
		t.Fatal("scrollbar corner press was not consumed")
	}
	if !e.gestureIs(editorHBar) || e.cursorRow != 0 || e.cursorCol != 3 || e.SelectedText() != before {
		t.Fatal("corner press changed the text selection or placed a hidden caret")
	}
	e.HandleMouse(tcell.NewEventMouse(gutterW, 0, tcell.Button1, tcell.ModNone))
	if !e.gestureIs(editorHBar) || e.cursorCol != 3 {
		t.Fatal("corner-origin gesture fell through into text")
	}
	e.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, tcell.ModNone))
	if e.gestureHeld() {
		t.Fatal("corner-origin gesture survived release")
	}
}

func TestEditorWideTextIsNotAnInvisibleScrollbar(t *testing.T) {
	for _, wrap := range []bool{false, true} {
		e := newTestEditor(strings.Repeat("界\n", 39) + "界")
		e.SetWrapMode(wrap)
		e.SetBounds(10, 2, gutterW+2, 10)
		for half := range 2 {
			e.GoToLine(39)
			before := e.scrollRow
			s := tuikittest.NewScreen(25, 15)
			e.Draw(s)
			if got := s.RuneAt(10+gutterW, 2); got != '界' {
				t.Fatalf("wrap=%v: full wide glyph was hidden by a scrollbar", wrap)
			}
			mouseX := 10 + gutterW + half
			e.HandleMouse(tcell.NewEventMouse(mouseX, 2, tcell.Button1, tcell.ModNone))
			if !e.gestureIs(editorText) || e.scrollRow != before {
				t.Fatal("clicking a half of wide text was treated as an invisible scrollbar")
			}
			e.HandleMouse(tcell.NewEventMouse(mouseX, 2, tcell.ButtonNone, tcell.ModNone))
		}
	}
}

type scrollbarWriteScreen struct {
	tcell.Screen
	barX         int
	wideOverlaps bool
}

func (s *scrollbarWriteScreen) Put(x, y int, text string, style tcell.Style) (string, int) {
	if x < s.barX && x+core.DisplayWidth(text) > s.barX {
		s.wideOverlaps = true
	}
	return s.Screen.Put(x, y, text, style)
}

func TestEditorWideGlyphCannotOverlapVisibleScrollbar(t *testing.T) {
	e := newTestEditor(strings.Repeat("X界\n", 39) + "X界")
	e.SetBounds(0, 0, gutterW+3, 4)
	s := &scrollbarWriteScreen{Screen: tuikittest.NewScreen(15, 8), barX: e.rect.Right() - 1}
	e.Draw(s)
	if s.wideOverlaps {
		t.Fatal("a wide grapheme occupied the scrollbar cell before it was painted")
	}
	e.cursorCol = 1
	e.ensureCursorVisible()
	if e.scrollCol != 1 {
		t.Fatal("caret visibility did not account for the scrollbar's text column")
	}
}

func TestEditorScrollbarLeavesSoleTextColumnVisible(t *testing.T) {
	for _, wrap := range []bool{false, true} {
		for _, gutter := range []bool{false, true} {
			e := newTestEditor(strings.Repeat("X\n", 39) + "X")
			e.SetWrapMode(wrap)
			e.SetGutterVisible(gutter)
			width := 1
			if gutter {
				width += gutterW
			}
			e.SetBounds(10, 2, width, 4)
			s := tuikittest.NewScreen(25, 10)
			e.Draw(s)
			x := e.rect.Right() - 1
			for y := 2; y < 6; y++ {
				if got := s.RuneAt(x, y); got != 'X' {
					t.Fatalf("wrap=%v gutter=%v row=%d: sole text column = %q", wrap, gutter, y, got)
				}
			}
			e.HandleMouse(tcell.NewEventMouse(x, 2, tcell.Button1, tcell.ModNone))
			if !e.gestureIs(editorText) {
				t.Fatal("hidden vertical scrollbar stole the sole text column")
			}
			e.HandleMouse(tcell.NewEventMouse(x, 2, tcell.ButtonNone, tcell.ModNone))
			e.HandleMouse(tcell.NewEventMouse(x, 2, tcell.WheelDown, tcell.ModNone))
			if e.scrollRow == 0 {
				t.Fatal("wheel must still reach hidden rows without a scrollbar")
			}
		}
	}
}

func TestEditorSingleRowDoesNotOfferVerticalScrollbar(t *testing.T) {
	for _, wrap := range []bool{false, true} {
		e := newTestEditor(strings.Repeat("X\n", 19) + "X")
		e.SetWrapMode(wrap)
		e.SetBounds(10, 2, 20, 1)
		e.GoToLine(19)
		s := tuikittest.NewScreen(35, 5)
		e.Draw(s)
		x := e.rect.Right() - 1
		if got := s.RuneAt(x, 2); got != ' ' {
			t.Fatalf("wrap=%v: unusable single-row scrollbar drawn as %q", wrap, got)
		}
		e.HandleMouse(tcell.NewEventMouse(x, 2, tcell.Button1, tcell.ModNone))
		if !e.gestureIs(editorText) || e.scrollRow != 19 {
			t.Fatalf("single-row click reset the view: row=%d", e.scrollRow)
		}
	}
}

func TestEditorSingleColumnDoesNotOfferHorizontalScrollbar(t *testing.T) {
	e := newTestEditor("ABCDEFGHIJKL")
	e.SetBounds(10, 2, gutterW+1, 4)
	x := e.rect.Right() - 1
	e.HandleMouse(tcell.NewEventMouse(x, 2, tcell.WheelDown, tcell.ModShift))
	before := e.scrollCol
	s := tuikittest.NewScreen(25, 10)
	e.Draw(s)
	if s.RuneAt(x, 2) != 'E' || s.RuneAt(x, 5) != ' ' {
		t.Fatal("single-column viewport must show scrolled text, not an unusable horizontal track")
	}
	e.HandleMouse(tcell.NewEventMouse(x, 5, tcell.Button1, tcell.ModNone))
	if !e.gestureIs(editorText) || e.scrollCol != before {
		t.Fatalf("hidden horizontal scrollbar reset offset from %d to %d", before, e.scrollCol)
	}
}

func TestEditorHiddenScrollbarRetainsHeldGesture(t *testing.T) {
	for _, mode := range []string{"vertical-height", "vertical-width", "horizontal"} {
		t.Run(mode, func(t *testing.T) {
			e := wideTestEditor()
			x, y := e.rect.Right()-1, e.contentH()-1
			zone := editorVBar
			if mode == "horizontal" {
				barX, barY, barW, _, _, ok := e.hScrollbar()
				if !ok {
					t.Fatal("control editor has no horizontal scrollbar")
				}
				x, y = barX+barW-1, barY
				zone = editorHBar
			}
			e.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone))
			if !e.gestureIs(zone) {
				t.Fatal("control press did not acquire a visible scrollbar")
			}
			if mode == "vertical-height" {
				e.SetBounds(0, 0, 40, 1)
			} else {
				e.SetBounds(0, 0, gutterW+1, 6)
			}
			row, col := e.scrollRow, e.scrollCol
			if !e.HandleMouse(tcell.NewEventMouse(0, 0, tcell.Button1, tcell.ModNone)) {
				t.Fatal("a resize must not lose ownership of a held scrollbar")
			}
			if !e.gestureIs(zone) || e.scrollRow != row || e.scrollCol != col {
				t.Fatal("hidden scrollbar retargeted the gesture or changed the offset")
			}
			e.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, tcell.ModNone))
			if e.gestureHeld() {
				t.Fatal("release outside did not end the hidden scrollbar gesture")
			}
		})
	}
}
