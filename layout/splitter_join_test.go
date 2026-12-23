package layout

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

// A joined bar is the one border both framed panes draw on: each rect takes
// its cell, and Draw, after both, joins the frames there — ┬ ┴ at the ends, a
// tee toward each side whose line meets it, a cross where both do — and
// leaves alone a cell something drawn over the frames covers.
func TestJoinedSplitterPanesShareTheBarAndJoinTheirLines(t *testing.T) {
	sp := NewSplitter(SplitterVertical, 0.5)
	sp.SetJoinedFrames(true)
	sp.SetBounds(0, 0, 30, 8)
	pos := sp.SplitPos()
	first, second := sp.FirstRect(), sp.SecondRect()
	if first.Right() != pos+1 || second.X != pos || second.Right() != 30 {
		t.Fatalf("joined rects %v %v do not both take the bar at %d", first, second, pos)
	}
	s := tuikittest.NewScreen(30, 8)
	border := theme.StyleBorder()
	core.DrawBox(s, first, border)
	core.DrawBox(s, second, border)
	core.DrawHLine(s, pos+1, 3, 30-pos-2, border)    // a line in the second pane
	core.DrawHLine(s, 1, 5, pos-1, border)           // one in the first
	core.DrawHLine(s, 1, 6, pos-1, border)           // and a line in each,
	core.DrawHLine(s, pos+1, 6, 30-pos-2, border)    // meeting across it
	core.PutRune(s, pos, 4, 'x', theme.StylePanel()) // a popup over the bar
	sp.Draw(s)
	for _, c := range []struct {
		y    int
		want rune
	}{{0, '┬'}, {2, '│'}, {3, '├'}, {4, 'x'}, {5, '┤'}, {6, '┼'}, {7, '┴'}} {
		if got := s.RuneAt(pos, c.y); got != c.want {
			t.Errorf("bar row %d = %q, want %q", c.y, got, c.want)
		}
	}

	sp.SetCollapsed(CollapseFirst)
	if r := sp.SecondRect(); r != sp.Bounds() {
		t.Fatalf("collapsed joined splitter gave the second pane %v, want all of %v", r, sp.Bounds())
	}
}

// A focused-style ┬ would paint the other frame's border arm too, so with an
// active side the bar's ends are that pane's corners alone.
func TestJoinedSplitterEndsBelongToTheActiveSide(t *testing.T) {
	for _, c := range []struct {
		dir                SplitterDir
		side               SplitterSide
		startRune, endRune rune
	}{
		{SplitterVertical, SideFirst, '┐', '┘'},
		{SplitterVertical, SideSecond, '┌', '└'},
		{SplitterHorizontal, SideFirst, '└', '┘'},
		{SplitterHorizontal, SideSecond, '┌', '┐'},
	} {
		sp := NewSplitter(c.dir, 0.5)
		sp.SetJoinedFrames(true)
		sp.Focus(true)
		sp.SetActiveSide(c.side)
		sp.SetBounds(0, 0, 20, 10)
		pos := sp.SplitPos()
		s := tuikittest.NewScreen(20, 10)
		core.DrawBox(s, sp.FirstRect(), theme.StyleBorder())
		core.DrawBox(s, sp.SecondRect(), theme.StyleBorder())
		sp.Draw(s)
		sx, sy, ex, ey := pos, 0, pos, 9
		if c.dir == SplitterHorizontal {
			sx, sy, ex, ey = 0, pos, 19, pos
		}
		if s.RuneAt(sx, sy) != c.startRune || s.RuneAt(ex, ey) != c.endRune ||
			s.StyleAt(sx, sy) != theme.StyleActiveBorder() {
			t.Errorf("dir %d side %d: ends %q %q, want %q %q in the focused style",
				c.dir, c.side, s.RuneAt(sx, sy), s.RuneAt(ex, ey), c.startRune, c.endRune)
		}
	}
}

func TestJoinedHorizontalSplitterJoinsAtTheSides(t *testing.T) {
	sp := NewSplitter(SplitterHorizontal, 0.5)
	sp.SetJoinedFrames(true)
	sp.SetBounds(0, 0, 10, 9)
	pos := sp.SplitPos()
	s := tuikittest.NewScreen(10, 9)
	core.DrawBox(s, sp.FirstRect(), theme.StyleBorder())
	core.DrawBox(s, sp.SecondRect(), theme.StyleBorder())
	core.DrawVLine(s, 4, pos+1, 9-pos-2, theme.StyleBorder())
	sp.Draw(s)
	if s.RuneAt(0, pos) != '├' || s.RuneAt(9, pos) != '┤' || s.RuneAt(4, pos) != '┬' || s.RuneAt(2, pos) != '─' {
		t.Fatalf("horizontal joined bar = %q", s.Row(pos))
	}
}

// A framed PanelManager's own side edges meet a line its panel draws across
// the whole content width as tees.
func TestFramedPanelManagerTeesItsEdgesAtFullWidthLines(t *testing.T) {
	pm := NewPanelManager()
	pm.SetFramed(true)
	pm.AddPanel(&linePanel{y: 3})
	pm.SetBounds(0, 0, 20, 8)
	s := tuikittest.NewScreen(20, 8)
	pm.Draw(s)
	if s.RuneAt(0, 3) != '├' || s.RuneAt(19, 3) != '┤' || s.RuneAt(0, 4) != '│' {
		t.Fatalf("frame edges = %q / %q", s.Row(3), s.Row(4))
	}
}

type linePanel struct {
	fakePanel
	rect core.Rect
	y    int
}

func (p *linePanel) SetBounds(x, y, w, h int) { p.rect = core.Rect{X: x, Y: y, W: w, H: h} }
func (p *linePanel) Draw(s tcell.Screen) {
	core.DrawHLine(s, p.rect.X, p.y, p.rect.W, theme.StyleBorder())
}
