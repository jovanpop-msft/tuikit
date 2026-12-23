package editor

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

// pairMarks reads row y back: 'p' for a cell in the pair style, '.' otherwise.
func pairMarks(s *tuikittest.Screen, y, w int) string {
	out := make([]byte, w)
	for x := range w {
		out[x] = '.'
		if s.StyleAt(x, y) == theme.StyleEditorPair() {
			out[x] = 'p'
		}
	}
	return string(out)
}

func TestPairFinderMarksItsSpans(t *testing.T) {
	calls := 0
	find := func(_ *Document, row, col int) []PairSpan {
		calls++
		if row != 0 || col != 0 {
			return nil
		}
		return []PairSpan{{Row: 0, Start: 0, Len: 1}, {Row: 1, Start: 1, Len: 2}}
	}
	for _, wrap := range []bool{false, true} {
		calls = 0
		e := styleEditor("(a\nbcd", 6, 3)
		e.SetWrapMode(wrap)
		e.SetCurrentLineHighlight(true)
		e.SetPairFinder(find)
		s := tuikittest.NewScreen(6, 3)
		check := func(when, row0, row1 string) {
			t.Helper()
			e.Draw(s)
			if a, b := pairMarks(s, 0, 6), pairMarks(s, 1, 6); a != row0 || b != row1 {
				t.Errorf("wrap=%v, %s: marks %q, %q; want %q, %q", wrap, when, a, b, row0, row1)
			}
		}
		e.Focus(false)
		check("unfocused", "......", "......")
		e.Focus(true)
		check("focused", "p.....", ".pp...")
		check("redrawn", "p.....", ".pp...")
		if calls != 1 {
			t.Errorf("wrap=%v: finder called %d times for one caret position, want 1", wrap, calls)
		}
		e.cursorCol = 1
		check("caret moved", "......", "......")
		e.cursorCol = 0
		e.doc.setLine(1, []rune("bcde"))
		check("edited", "p.....", ".pp...")
		if calls != 3 {
			t.Errorf("wrap=%v: finder called %d times, want 3", wrap, calls)
		}
		e.SelectRange(1, 0, 1, 2)
		e.pairs = pairCache{true, e.doc, e.doc.Version(), e.cursorRow, e.cursorCol, []PairSpan{{Row: 1, Start: 1, Len: 2}}}
		check("under a selection", "......", "..p...")
		e.SetPairFinder(nil)
		check("removed", "......", "......")
	}
}

// The mark must show against everything it can sit beside, in every palette,
// and an unset role must still show.
func TestPairStyleStandsOut(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	unset := theme.Default
	unset.EditorPairBg, unset.EditorPairText = tcell.ColorDefault, tcell.ColorDefault
	for name, p := range map[string]theme.Palette{
		"Default": theme.Default, "Light": theme.Light, "Classic": theme.Classic,
		"MC": theme.MC, "MCRetro": theme.MCRetro, "Norton": theme.Norton, "unset": unset,
	} {
		theme.SetPalette(p)
		bg := theme.StyleEditorPair().GetBackground()
		for what, other := range map[string]tcell.Color{
			"the editor":       p.EditorBg,
			"the current line": theme.StyleEditorCurrentLine().GetBackground(),
			"a search match":   theme.StyleSearchMatch().GetBackground(),
			"the selection":    theme.StyleSelected().GetBackground(),
		} {
			r1, g1, b1 := bg.RGB()
			r2, g2, b2 := other.RGB()
			if d := max(r1-r2, r2-r1) + max(g1-g2, g2-g1) + max(b1-b2, b2-b1); d < 60 {
				t.Errorf("%s: pair ground %v is too close to %s's %v", name, bg, what, other)
			}
		}
	}
}
