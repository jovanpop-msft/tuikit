package widgets

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

// boxText reads the inside of a label-less field drawn at (0,0): columns 1..w.
func boxText(s *tuikittest.Screen, w int) string {
	b := make([]rune, w)
	for i := range w {
		b[i] = s.RuneAt(1+i, 0)
	}
	return string(b)
}

// A right-aligned value that fits sits against the right bracket, focused or
// not; the end-of-value caret is drawn on the bracket.
func TestInputFieldRightAlignedDrawsFlushRight(t *testing.T) {
	f := NewInputField("", 6, false)
	f.SetRightAligned(true)
	f.SetBounds(0, 0)
	f.SetValue("24")

	s := tuikittest.NewScreen(10, 1)
	f.Draw(s)
	if got := boxText(s, 6); got != "    24" {
		t.Errorf("unfocused box = %q, want %q", got, "    24")
	}
	f.Focus(true)
	f.Draw(s)
	if got := boxText(s, 6); got != "    24" {
		t.Errorf("focused box = %q, want %q — focus must not shift the digits", got, "    24")
	}
	if r, st := s.RuneAt(7, 0), s.StyleAt(7, 0); r != ']' || st != theme.StyleActiveBlock() {
		t.Errorf("closing bracket = %q %v, want ']' in the caret style", r, st)
	}
	f.HandleKey(tcell.NewEventKey(tcell.KeyHome, "", tcell.ModNone))
	f.Draw(s)
	if st := s.StyleAt(7, 0); st == theme.StyleActiveBlock() {
		t.Error("the bracket keeps the caret style with the caret at the start")
	}
}

// A value wider than the box scrolls to its tail, which fills the box: the
// caret is on the bracket, not in a column of its own.
func TestInputFieldRightAlignedOverflowScrolls(t *testing.T) {
	f := NewInputField("", 4, false)
	f.SetRightAligned(true)
	f.SetBounds(0, 0)
	f.Focus(true)
	f.SetValue("123456")

	s := tuikittest.NewScreen(10, 1)
	f.Draw(s)
	if got := boxText(s, 4); got != "3456" {
		t.Errorf("box = %q, want %q", got, "3456")
	}
}

// A click lands on the character drawn under it, and one in the leading
// blanks puts the caret at the start.
func TestInputFieldRightAlignedClickMapsToTheDrawnCharacter(t *testing.T) {
	f := NewInputField("", 6, false)
	f.SetRightAligned(true)
	f.SetBounds(0, 0)
	f.SetValue("24")
	f.Focus(true) // drawn "    24": '2' at column 5, '4' at column 6

	click := func(x int) int {
		f.HandleMouse(tcell.NewEventMouse(x, 0, tcell.Button1, tcell.ModNone))
		f.HandleMouse(tcell.NewEventMouse(x, 0, tcell.ButtonNone, tcell.ModNone))
		return f.cursor
	}
	if got := click(6); got != 1 {
		t.Errorf("click on '4' put the caret at %d, want 1", got)
	}
	if got := click(2); got != 0 {
		t.Errorf("click in the blanks put the caret at %d, want 0", got)
	}
	if got := click(7); got != 2 {
		t.Errorf("click on the bracket put the caret at %d, want 2", got)
	}
}
