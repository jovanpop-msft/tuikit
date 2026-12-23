package widgets

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

// TestDropDownListIsPaintedWhereItTakesClicks: a dialog clamped to a small
// terminal clips its content to the box interior, but the open list is sized
// and hit-tested against the screen. Its last row fell on the dialog's border,
// unpainted, and a click there picked an item nobody could see.
func TestDropDownListIsPaintedWhereItTakesClicks(t *testing.T) {
	s := tuikittest.NewMockScreen(t, 40, 12)
	d := newTestDropDown(manyItems(9))
	d.SetBounds(2, 2) // the list fills rows 3..11, the last one on the border
	clip := core.NewClipScreen(s)
	interior := core.Rect{X: 1, Y: 1, W: 38, H: 10}
	clip.SetClip(interior)
	openOn(t, clip, d)

	y0, rows := d.listGeometry()
	if y0+rows-1 != 11 {
		t.Fatalf("setup: list ends on row %d, want 11 (outside the clip)", y0+rows-1)
	}
	for r := range rows {
		if got, want := rowText(s, 3, y0+r, 8), d.Items()[r]; got != want {
			t.Errorf("row %d takes a click for %q but shows %q", y0+r, want, got)
		}
	}
	if clip.Clip() != interior {
		t.Errorf("clip after DrawOverlay = %+v, want %+v", clip.Clip(), interior)
	}
	d.HandleMouse(tuikittest.Mouse(4, 11, tcell.Button1))
	if d.Selected() != 8 {
		t.Errorf("click on the last row selected %d, want 8", d.Selected())
	}
}
