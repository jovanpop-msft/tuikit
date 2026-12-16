package propsheet

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

type overflowingFormRow struct{ *StaticRow }

func (r overflowingFormRow) Draw(s tcell.Screen, _ bool) {
	core.FillRect(s, core.Rect{X: r.x - 1, Y: r.y - 1, W: r.w + 4, H: 6}, 'X', theme.StyleDialog())
}

func assertFormOutsideUnchanged(t *testing.T, s *tuikittest.Screen, r core.Rect) {
	t.Helper()
	w, h := s.Size()
	for y := range h {
		for x := range w {
			if !r.Contains(x, y) && s.RuneAt(x, y) != '.' {
				t.Fatalf("draw changed cell (%d,%d) outside %+v:\n%s", x, y, r, s.Snapshot())
			}
		}
	}
}

func TestFormClipsActualWritesToItsBounds(t *testing.T) {
	for _, size := range [][2]int{{0, 0}, {0, 2}, {1, 1}, {8, 2}, {40, 1}} {
		for _, overflow := range []bool{false, true} {
			t.Run(fmt.Sprint(size, overflow), func(t *testing.T) {
				s := tuikittest.NewScreen(64, 12)
				s.Fill('.', tcell.StyleDefault)
				r := core.Rect{X: 4, Y: 3, W: size[0], H: size[1]}
				var row Row = Static("A label longer than the viewport", "a wrapped value")
				if overflow {
					row = overflowingFormRow{Static("Label", "value")}
				}
				f := NewForm(row)
				f.SetBounds(r.X, r.Y, r.W, r.H)
				f.Draw(s)
				assertFormOutsideUnchanged(t, s, r)
				if r.W > 0 && r.H > 0 && s.RuneAt(r.X, r.Y) == '.' {
					t.Fatal("the form drew no content inside its bounds")
				}
			})
		}
	}
}

func TestFlatRowsClipLabelsWithoutAForm(t *testing.T) {
	for _, width := range []int{0, 1, 8} {
		for _, row := range []Row{
			Static("Long label", "value"),
			Static("\u754c\u754c\u754c", "value"),
			Text("Long label", "value", 8),
			Check("Long label", true),
			Select("Long label", []string{"value"}, 0),
			Radio("Long label", []string{"value"}, 0),
		} {
			t.Run(fmt.Sprintf("%T/%d", row, width), func(t *testing.T) {
				if flat, ok := row.(ReadOnlyDrawer); ok {
					flat.SetDrawReadOnly(true)
				}
				if sh, ok := row.(Shrinkable); ok {
					sh.SetDrawHeight(1)
				}
				s := tuikittest.NewScreen(64, 8)
				s.Fill('.', tcell.StyleDefault)
				row.Layout(4, 2, width)
				row.Draw(s, true)
				assertFormOutsideUnchanged(t, s, core.Rect{X: 4, Y: 2, W: width, H: 1})
			})
		}
	}
}

func TestFormClippingPreservesParentClipAndSeparateOverlay(t *testing.T) {
	s := tuikittest.NewScreen(80, 15)
	s.Fill('.', tcell.StyleDefault)
	parent := core.Rect{X: 3, Y: 2, W: 50, H: 10}
	clip := core.NewClipScreen(s)
	clip.SetClip(parent)
	r := Select("Mode", []string{"Alpha", "Beta", "Gamma"}, 0)
	f := NewForm(r)
	f.SetBounds(4, 3, 45, 1)
	f.Focus(true)
	f.Draw(clip)
	f.HandleKey(tuikittest.Key(tcell.KeyEnter))
	f.DrawOverlay(clip)
	if y := s.RowOf("Beta"); y < f.Bounds().Bottom() {
		t.Fatalf("the dropdown was clipped to Form content:\n%s", s.Snapshot())
	}
	clip.SetContent(parent.X, parent.Y, 'P', nil, tcell.StyleDefault)
	if s.RuneAt(parent.X, parent.Y) != 'P' {
		t.Fatal("Form changed its caller's clip")
	}
	assertFormOutsideUnchanged(t, s, parent)
}
