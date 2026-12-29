package core_test

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

// A wide glyph whose second cell a popup's fill covers is blanked: tcell would
// otherwise keep it and, on output, skip the covered cell, drawing the glyph
// over the popup's left border.
func TestFillRectBlanksAWideGlyphCutByItsLeftEdge(t *testing.T) {
	s := tuikittest.NewMockScreen(t, 10, 4)
	st := tcell.StyleDefault.Foreground(color.Red)
	s.Put(2, 0, "📁", st) // cut: its second cell is x=3
	s.Put(1, 1, "📁", st) // ends before the rect: untouched
	s.Put(2, 2, "📁", st) // cut on a lower row too
	core.FillRect(s, core.Rect{X: 3, Y: 0, W: 4, H: 3}, '│', tcell.StyleDefault)
	for _, y := range []int{0, 2} {
		if str, gotSt, w := s.Get(2, y); str != " " || w != 1 || gotSt != st {
			t.Fatalf("row %d: cut glyph left as %q width %d", y, str, w)
		}
	}
	if str, _, w := s.Get(1, 1); str != "📁" || w != 2 {
		t.Fatalf("glyph clear of the edge changed to %q width %d", str, w)
	}
}
