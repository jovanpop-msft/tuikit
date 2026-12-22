package editor

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

// A margin with its own ground (Classic) runs on under the horizontal
// scrollbar instead of leaving the gutter's last row in the text's ground.
func TestEditorLineNumGutterContinuesUnderHorizontalScrollbar(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	theme.SetPalette(theme.Classic)
	e := newTestEditor(strings.Repeat("x", 80))
	e.SetBounds(0, 0, 40, 6)
	x, y, _, _, _, ok := e.hScrollbar()
	if !ok || x == 0 {
		t.Fatalf("want a scrollbar after a gutter, got x=%d ok=%v", x, ok)
	}
	s := tuikittest.NewScreen(40, 6)
	e.Draw(s)
	for cx := range x {
		if got := s.StyleAt(cx, y).GetBackground(); got != theme.Classic.EditorLineNumBg {
			t.Errorf("gutter cell %d on the scrollbar row = %v, want the margin ground", cx, got)
		}
	}
}

func TestEditorResizeRoundTripReturnsOnlyLayoutAddedScroll(t *testing.T) {
	for _, mode := range []string{"focused", "blurred", "manual-before", "manual-after"} {
		t.Run(mode, func(t *testing.T) {
			e := newTestEditor(strings.Repeat("x", 80) + "\nFROM dbo.Orders AS o\nWHERE o.Freight > 100\nGO")
			e.SetBounds(0, 0, 100, 10)
			e.Focus(true)
			e.cursorCol = 80
			e.ensureCursorVisible()
			want := 0
			if mode == "manual-before" {
				e.scrollCol = 4
				want = 4
			}
			e.SetBounds(0, 0, 70, 10)
			if e.scrollCol <= want {
				t.Fatal("control shrink did not retain the caret through added scrolling")
			}
			if mode == "blurred" {
				e.Focus(false)
			}
			if mode == "manual-after" {
				e.HandleMouse(tcell.NewEventMouse(6, 0, tcell.WheelRight, tcell.ModNone))
				want = e.scrollCol
			}
			e.SetBounds(0, 0, 85, 10)
			e.SetBounds(0, 0, 100, 10)
			if e.scrollCol != want {
				t.Fatalf("round trip offset=%d, want original/manual offset=%d", e.scrollCol, want)
			}
			if want == 0 {
				s := tuikittest.NewScreen(100, 10)
				e.Draw(s)
				if s.RuneAt(gutterW, 3) != 'G' {
					t.Fatal("short GO line stayed hidden after restoring the full viewport")
				}
			}
		})
	}
}

func TestEditorResizeRefundSurvivesGutterOnlyDetour(t *testing.T) {
	for _, blurred := range []bool{false, true} {
		t.Run(map[bool]string{false: "focused", true: "blurred"}[blurred], func(t *testing.T) {
			e := newTestEditor("SELECT 1234567890123\nGO")
			e.SetBounds(0, 0, gutterW+22, 10)
			e.Focus(true)
			e.cursorCol = len("SELECT 1234567890123")
			e.SetBounds(0, 0, gutterW+16, 10)
			want := e.scrollCol
			if want == 0 {
				t.Fatal("control shrink did not retain the caret")
			}
			e.SetBounds(0, 0, gutterW, 10)
			e.Focus(!blurred)
			e.SetBounds(0, 0, gutterW+8, 10)
			e.SetBounds(0, 0, gutterW+16, 10)
			if e.scrollCol != want {
				t.Fatalf("gutter-only detour refunded required scrolling: got %d, want %d", e.scrollCol, want)
			}
			e.SetBounds(0, 0, gutterW+22, 10)
			if e.scrollCol != 0 {
				t.Fatal("genuine widening did not refund layout-added scrolling")
			}
		})
	}
}

func TestEditorResizeRefundSurvivesHiddenCaretRow(t *testing.T) {
	for _, row := range []int{0, 1} {
		t.Run(string(rune('0'+row)), func(t *testing.T) {
			e := newTestEditor(strings.Repeat(strings.Repeat("x", 80)+"\n", 30))
			e.SetBounds(0, 0, 100, 30)
			e.Focus(true)
			e.cursorRow, e.cursorCol = row, 80
			e.SetBounds(0, 0, 70, 20)
			want := e.scrollCol
			e.SetBounds(0, 0, 70, row)
			e.SetBounds(0, 0, 70, 20)
			if e.scrollCol != want {
				t.Fatalf("height detour refunded required scrolling: got %d, want %d", e.scrollCol, want)
			}
			s := tuikittest.NewScreen(100, 30)
			e.Draw(s)
			if _, _, shown := s.Cursor(); !shown {
				t.Fatal("restoring the original height hid the focused caret")
			}
		})
	}
}

func TestEditorResizePreservesManualHorizontalRoundTrip(t *testing.T) {
	for _, mode := range []string{"wheel", "scrollbar", "keyboard"} {
		t.Run(mode, func(t *testing.T) {
			e := newTestEditor(strings.Repeat("x", 80) + "\n" + strings.Repeat("y", 123))
			e.SetBounds(0, 0, 100, 20)
			e.Focus(true)
			e.cursorCol = 80
			e.SetBounds(0, 0, 70, 20)
			want := e.scrollCol
			switch mode {
			case "wheel":
				for _, button := range []tcell.ButtonMask{tcell.WheelLeft, tcell.WheelRight} {
					e.HandleMouse(tcell.NewEventMouse(gutterW, 0, button, tcell.ModNone))
				}
			case "scrollbar":
				x, y, w, _, _, _ := e.hScrollbar()
				e.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone))
				for dx := range w {
					e.HandleMouse(tcell.NewEventMouse(x+dx, y, tcell.Button1, tcell.ModNone))
					if e.scrollCol == want {
						break
					}
				}
				e.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, tcell.ModNone))
			case "keyboard":
				e.HandleKey(tcell.NewEventKey(tcell.KeyHome, "", tcell.ModNone))
				e.HandleKey(tcell.NewEventKey(tcell.KeyEnd, "", tcell.ModNone))
			}
			if e.scrollCol != want {
				t.Fatalf("manual round trip did not restore control offset: got %d, want %d", e.scrollCol, want)
			}
			e.SetBounds(0, 0, 85, 20)
			if e.scrollCol != want {
				t.Fatalf("widening undid manual %s scrolling: got %d, want %d", mode, e.scrollCol, want)
			}
		})
	}
}

func TestEditorDeferredResizeRefundKeepsNewlyVisibleCaret(t *testing.T) {
	for _, mode := range []string{"typing", "click", "wide-click"} {
		t.Run(mode, func(t *testing.T) {
			text := strings.Repeat(strings.Repeat("x", 120)+"\n", 30)
			if mode == "wide-click" {
				text = strings.Repeat("x", 120) + "\n" + strings.Repeat(strings.Repeat("x", 135)+"界\n", 29)
			}
			e := newTestEditor(text)
			e.SetBounds(0, 0, 100, 20)
			e.Focus(true)
			e.HandleKey(tcell.NewEventKey(tcell.KeyEnd, "", tcell.ModNone))
			e.SetBounds(0, 0, 70, 20)
			e.HandleMouse(tcell.NewEventMouse(gutterW, 5, tcell.WheelDown, tcell.ModNone))
			e.SetBounds(0, 0, 90, 20)
			switch mode {
			case "typing":
				e.HandleKey(tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModNone))
			case "click", "wide-click":
				e.HandleMouse(tcell.NewEventMouse(83, 5, tcell.Button1, tcell.ModNone))
				e.HandleMouse(tcell.NewEventMouse(83, 5, tcell.ButtonNone, tcell.ModNone))
			}
			e.SetBounds(0, 0, 90, 19)
			s := tuikittest.NewScreen(100, 30)
			e.Draw(s)
			if _, _, shown := s.Cursor(); !shown {
				t.Fatal("deferred refund hid a previously visible focused caret")
			}
		})
	}
}

func TestEditorResizeRefundPreservesMatchedJoinedGrapheme(t *testing.T) {
	e := newTestEditor(strings.Repeat("x", 120) + "\n" + strings.Repeat("x", 130) + "❤️\n" + strings.Repeat("GO\n", 30))
	e.SetBounds(0, 0, 100, 20)
	e.Focus(true)
	e.HandleKey(tcell.NewEventKey(tcell.KeyEnd, "", tcell.ModNone))
	e.SetBounds(0, 0, 70, 20)
	e.HandleMouse(tcell.NewEventMouse(gutterW, 5, tcell.WheelDown, tcell.ModNone))
	e.SetBounds(0, 0, 90, 20)
	if err := e.SetSearch(SearchOptions{Query: "❤"}); err != nil {
		t.Fatal(err)
	}
	if !e.FindNext(1) || e.cursorRow != 1 || e.cursorCol != 131 {
		t.Fatal("Find did not put the caret inside the joined grapheme")
	}
	e.SetBounds(0, 0, 90, 19)
	s := tuikittest.NewScreen(100, 30)
	e.Draw(s)
	x, y, shown := s.Cursor()
	if !shown {
		t.Fatal("matched grapheme caret was hidden")
	}
	if str, _, width := s.Get(x, y); str != "❤️" || width != 2 {
		t.Fatalf("refund clipped matched joined grapheme: %q, width %d", str, width)
	}
}

func TestEditorHeightShrinkRetainsMatchedJoinedGrapheme(t *testing.T) {
	e := newTestEditor(strings.Repeat("x", 71) + "❤️\n" + strings.Repeat("GO\n", 18) + "GO")
	e.SetBounds(0, 0, gutterW+73, 20)
	e.Focus(true)
	if err := e.SetSearch(SearchOptions{Query: "❤"}); err != nil {
		t.Fatal(err)
	}
	if !e.FindNext(1) || e.cursorCol != 72 {
		t.Fatal("Find did not place the caret inside the joined grapheme")
	}
	e.SetBounds(0, 0, gutterW+73, 19)
	s := tuikittest.NewScreen(90, 25)
	e.Draw(s)
	x, y, shown := s.Cursor()
	str, _, width := s.Get(x, y)
	if !shown || str != "❤️" || width != 2 {
		t.Fatalf("height shrink clipped matched grapheme: %q, width %d, caret %v", str, width, shown)
	}
}

func BenchmarkEditorResizeHiddenLongCaret(b *testing.B) {
	for _, mode := range []string{"blurred", "offscreen"} {
		b.Run(mode, func(b *testing.B) {
			e := NewEditor(nil)
			e.SetText(strings.Repeat("界", 30000) + "\n" + strings.Repeat("GO\n", 50))
			e.SetBounds(0, 0, 100, 20)
			e.cursorCol = 30000
			e.Focus(mode == "offscreen")
			if mode == "offscreen" {
				e.scrollRow = 5
			}
			i := 0
			for b.Loop() {
				e.SetBounds(0, 0, 100+i%2, 20)
				i++
			}
		})
	}
}

func TestEditorHorizontalThumbRevealsEndBesideVerticalScrollbar(t *testing.T) {
	for _, line := range []string{"X界", "ABCD界"} {
		t.Run(line, func(t *testing.T) {
			e := newTestEditor(strings.Repeat(line+"\n", 39) + line)
			e.SetBounds(0, 0, gutterW+3, 6)
			x, y, w, _, _, ok := e.hScrollbar()
			if !ok {
				t.Fatal("horizontal overflow caused by the vertical track has no scrollbar")
			}
			e.HandleMouse(tcell.NewEventMouse(x+w-1, y, tcell.Button1, tcell.ModNone))
			s := tuikittest.NewScreen(15, 10)
			e.Draw(s)
			if got := s.RuneAt(gutterW, 0); got != '界' {
				t.Fatalf("horizontal endpoint did not reveal the final full grapheme: got %q", got)
			}
		})
	}
}

func TestEditorTwoRowsPreferTextWhenBothTracksCannotFit(t *testing.T) {
	e := newTestEditor(strings.Repeat("X界\n", 39) + "X界")
	e.SetBounds(0, 0, gutterW+3, 2)
	s := tuikittest.NewScreen(15, 5)
	e.Draw(s)
	for y := range 2 {
		if s.RuneAt(gutterW, y) != 'X' || s.RuneAt(gutterW+1, y) != '界' {
			t.Fatal("a track that requires another unusable track hid text in the two-row view")
		}
	}
	e.HandleMouse(tcell.NewEventMouse(gutterW, 0, tcell.WheelDown, tcell.ModNone))
	if e.scrollRow == 0 {
		t.Fatal("two-row viewport must retain wheel navigation")
	}
}

func TestEditorHeightResizeKeepsPreviouslyVisibleFocusedCaret(t *testing.T) {
	e := newTestEditor(strings.Repeat(strings.Repeat("x", 95)+"\n", 19) + strings.Repeat("x", 95))
	e.SetBounds(1, 3, 88, 21)
	e.Focus(true)
	e.cursorCol = 95
	e.ensureCursorVisible()
	s := tuikittest.NewScreen(95, 30)
	e.Draw(s)
	if x, _, shown := s.Cursor(); !shown || x != 88 {
		t.Fatal("control caret was not visible at the old text edge")
	}
	e.SetBounds(1, 3, 88, 20)
	s.HideCursor()
	e.Draw(s)
	if x, y, shown := s.Cursor(); !shown || x != 87 || y != 3 {
		t.Fatalf("focused caret lost on height-only resize: (%d,%d), shown=%v", x, y, shown)
	}
}

func TestEditorResizePreservesViewportAwayFromCaret(t *testing.T) {
	for _, mode := range []string{"unfocused", "horizontal-away", "row-away"} {
		t.Run(mode, func(t *testing.T) {
			e := newTestEditor(strings.Repeat(strings.Repeat("x", 95)+"\n", 19) + strings.Repeat("x", 95))
			e.SetBounds(1, 3, 88, 21)
			e.Focus(mode != "unfocused")
			e.cursorCol = 95
			e.ensureCursorVisible()
			if mode == "horizontal-away" {
				e.scrollCol = 0
			}
			if mode == "row-away" {
				e.scrollRow = 10
			}
			row, col := e.scrollRow, e.scrollCol
			e.SetBounds(1, 3, 88, 20)
			if e.scrollRow != row || e.scrollCol != col {
				t.Fatal("relayout recentered a deliberately displaced or unfocused viewport")
			}
		})
	}
}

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
