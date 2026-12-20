package layout

import (
	"testing"

	"github.com/radix29/tuikit/core"
)

func TestSplitterRectsStayInBoundsAtZeroSize(t *testing.T) {
	within := func(t *testing.T, name string, r, b core.Rect) {
		t.Helper()
		if r.W < 0 || r.H < 0 || r.X < b.X || r.Y < b.Y || r.X+r.W > b.X+max(0, b.W) || r.Y+r.H > b.Y+max(0, b.H) {
			t.Errorf("%s = %+v, outside bounds %+v", name, r, b)
		}
	}
	for _, tc := range []struct {
		name   string
		sp     func() *Splitter
		w, h   int
		joined bool
	}{
		{"vertical W=0", func() *Splitter { return NewSplitter(SplitterVertical, 0.5) }, 0, 10, false},
		{"vertical joined W=0", func() *Splitter { return NewSplitter(SplitterVertical, 0.5) }, 0, 10, true},
		{"vertical W=1", func() *Splitter { return NewSplitter(SplitterVertical, 0.5) }, 1, 10, false},
		{"vertical joined W=1", func() *Splitter { return NewSplitter(SplitterVertical, 0.5) }, 1, 10, true},
		{"stack H=0", func() *Splitter { return NewStackSplitter("x") }, 10, 0, false},
		{"stack joined H=0", func() *Splitter { return NewStackSplitter("x") }, 10, 0, true},
		{"stack H=1", func() *Splitter { return NewStackSplitter("x") }, 10, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sp := tc.sp()
			sp.SetJoinedFrames(tc.joined)
			sp.SetBounds(0, 0, tc.w, tc.h)
			b := sp.Bounds()
			within(t, "FirstRect", sp.FirstRect(), b)
			within(t, "SecondRect", sp.SecondRect(), b)
		})
	}
}

func TestSplitterSecondRectNonNegativeForNegativeBounds(t *testing.T) {
	v := NewSplitter(SplitterVertical, 0.5)
	v.SetBounds(0, 0, -3, 5)
	if r := v.SecondRect(); r.W < 0 {
		t.Errorf("vertical SecondRect = %+v, want W >= 0", r)
	}
	s := NewStackSplitter("x")
	s.SetBounds(0, 0, 5, -3)
	if r := s.SecondRect(); r.H < 0 {
		t.Errorf("stack SecondRect = %+v, want H >= 0", r)
	}
}
