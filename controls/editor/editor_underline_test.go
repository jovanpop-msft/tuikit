package editor

import (
	"testing"

	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

// underlined reads row y back: '_' for an underlined cell, '.' otherwise.
func underlined(s *tuikittest.Screen, y, w int) string {
	out := make([]byte, w)
	for x := range w {
		out[x] = '.'
		if s.StyleAt(x, y).HasUnderline() {
			out[x] = '_'
		}
	}
	return string(out)
}

func TestUnderlinerUnderlinesItsSpans(t *testing.T) {
	for _, wrap := range []bool{false, true} {
		e := styleEditor("ab\nc世de", 8, 3)
		e.SetWrapMode(wrap)
		e.SetCurrentLineHighlight(true)
		s := tuikittest.NewScreen(8, 3)
		check := func(when, row0, row1 string) {
			t.Helper()
			e.Draw(s)
			if a, b := underlined(s, 0, 8), underlined(s, 1, 8); a != row0 || b != row1 {
				t.Errorf("wrap=%v, %s: underlines %q, %q; want %q, %q", wrap, when, a, b, row0, row1)
			}
		}
		check("unset", "........", "........")
		// The second span runs past its line's end, which the padding ignores.
		e.SetUnderliner(func(_ *Document, row int) []LineSpan {
			return [][]LineSpan{{{Start: 1, Len: 5}}, {{Start: 2, Len: 1}}}[row]
		})
		check("set", "._......", "..._....")
		e.SelectRange(1, 0, 1, 4)
		check("selected", "._......", "..._....")
		if got, want := s.StyleAt(3, 1).GetBackground(), theme.StyleSelected().GetBackground(); got != want {
			t.Errorf("wrap=%v: an underlined selection has ground %v, want %v", wrap, got, want)
		}
		e.SetUnderliner(nil)
		check("removed", "........", "........")
	}
}
