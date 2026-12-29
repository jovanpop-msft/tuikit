package core

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/gdamore/tcell/v3/vt"
)

// A popup whose left border falls on the second cell of an emoji lost the
// border to it: tcell keeps the lead at width 2 and its Show steps over the
// cell after it. Asserted on the terminal's cells, since a Buffer blanks the
// lead itself and tcell's own buffer holds the border either way.
func TestFillRectBlanksWideGlyphCutByItsLeftEdge(t *testing.T) {
	term := vt.NewMockTerm(vt.MockOptSize{X: 20, Y: 5})
	s, err := tcell.NewTerminfoScreenFromTty(term)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Fini)
	cell := func(x, y int) string { return term.GetCell(vt.Coord{X: vt.Col(x), Y: vt.Row(y)}).C }

	icon := tcell.StyleDefault.Background(color.Navy)
	tree := func() {
		FillRect(s, Rect{W: 20, H: 5}, ' ', tcell.StyleDefault)
		for y := range 5 {
			DrawText(s, 4, y, icon, "🌐 x")
		}
	}
	tree()
	s.Show()
	if got := cell(4, 2); got != "🌐" {
		t.Fatalf("icon cell = %q before the popup, want the emoji", got)
	}

	box := Rect{X: 5, Y: 1, W: 8, H: 3}
	tree()
	FillRect(s, box, ' ', tcell.StyleDefault)
	DrawBox(s, box, tcell.StyleDefault)
	s.Show()
	for i, want := range []string{"┌", "│", "└"} {
		y := box.Y + i
		if got := cell(5, y); got != want {
			t.Errorf("row %d: border cell = %q, want %q", y, got, want)
		}
		if got := cell(4, y); got != " " && got != "" {
			t.Errorf("row %d: cut icon still shows %q", y, got)
		}
		if _, st, _ := s.Get(4, y); st != icon {
			t.Errorf("row %d: the blanked half lost its own style", y)
		}
	}
	for _, y := range []int{0, 4} {
		if got := cell(4, y); got != "🌐" {
			t.Errorf("row %d: icon outside the popup = %q, want the emoji", y, got)
		}
	}

	// The popup closes: the icons come back.
	tree()
	s.Show()
	if got := cell(4, 2); got != "🌐" {
		t.Errorf("icon cell = %q after the popup closed, want the emoji", got)
	}
}
