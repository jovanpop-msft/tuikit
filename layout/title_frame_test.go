package layout

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

type titleFrameChild struct {
	rect          core.Rect
	focus         []bool
	draws         int
	overlays      int
	focused       bool
	outsideCursor bool
}

func (c *titleFrameChild) SetBounds(x, y, w, h int) { c.rect = core.Rect{X: x, Y: y, W: w, H: h} }
func (c *titleFrameChild) Focus(v bool)             { c.focus = append(c.focus, v); c.focused = v }
func (c *titleFrameChild) Focused() bool            { return c.focused }

func (c *titleFrameChild) Draw(s tcell.Screen) {
	c.draws++
	x, y := c.rect.X, c.rect.Y
	s.PutStr(x, y-1, "spill")
	s.PutStr(x-1, y, "LB")
	s.SetContent(c.rect.Right(), y, 'R', nil, tcell.StyleDefault)
	s.PutStr(x, c.rect.Bottom(), "spill")
	if c.outsideCursor {
		y--
	}
	s.ShowCursor(x, y)
}

func (c *titleFrameChild) DrawOverlay(s tcell.Screen) {
	c.overlays++
	s.PutStr(0, 0, "popup")
}

func TestTitleFrameBodyBounds(t *testing.T) {
	child := new(titleFrameChild)
	frame := NewTitleFrame(child)
	for _, tc := range []struct {
		name string
		w, h int
		want core.Rect
	}{
		{"normal", 8, 5, core.Rect{X: 3, Y: 5, W: 8, H: 4}},
		{"one row", 8, 1, core.Rect{X: 3, Y: 5, W: 8}},
		{"zero height", 8, 0, core.Rect{X: 3, Y: 4, W: 8}},
		{"negative height", 8, -1, core.Rect{X: 3, Y: 4, W: 8}},
		{"negative width", -1, 5, core.Rect{X: 3, Y: 5, H: 4}},
		{"restored", 8, 5, core.Rect{X: 3, Y: 5, W: 8, H: 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame.SetBounds(3, 4, tc.w, tc.h)
			if child.rect != tc.want {
				t.Errorf("child bounds = %+v, want %+v", child.rect, tc.want)
			}
			if want := (core.Rect{X: 3, Y: 4, W: max(0, tc.w), H: max(0, tc.h)}); frame.Bounds() != want {
				t.Errorf("frame bounds = %+v, want %+v", frame.Bounds(), want)
			}
		})
	}
}

type passiveTitleFrameChild struct{ draws int }

func (*passiveTitleFrameChild) SetBounds(x, y, w, h int) {}
func (c *passiveTitleFrameChild) Draw(tcell.Screen)      { c.draws++ }
func (*passiveTitleFrameChild) DrawOverlay(tcell.Screen) {}

func TestTitleFrameActivatesChildWithoutFocus(t *testing.T) {
	child := new(passiveTitleFrameChild)
	frame := NewTitleFrame(child)
	frame.SetBounds(0, 0, 8, 3)
	frame.SetActive(true)
	s := tuikittest.NewScreen(8, 3)
	frame.DrawContent(s, "Title")
	if !frame.Active() || s.StyleAt(1, 0) != theme.StyleTitleActive() || child.draws != 1 {
		t.Fatal("a child without Focus did not get an active title and one content draw")
	}
}

func TestTitleFrameUsesActivationAndCurrentPalette(t *testing.T) {
	previous := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(previous) })
	child := new(titleFrameChild)
	frame := NewTitleFrame(child)
	frame.SetBounds(2, 2, 6, 3)
	for _, tc := range []struct {
		name    string
		palette theme.Palette
		active  bool
	}{
		{"default inactive", theme.Default, false},
		{"default active", theme.Default, true},
		{"light active", theme.Light, true},
		{"light inactive", theme.Light, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme.SetPalette(tc.palette)
			frame.SetActive(tc.active)
			child.focused = !tc.active
			s := tuikittest.NewScreen(12, 7)
			frame.DrawContent(s, "界界界")
			if row := strings.TrimSpace(s.Row(2)); row != "界界" {
				t.Errorf("wide title = %q, want two complete glyphs", row)
			}
			want := theme.StyleTitleInactive()
			if tc.active {
				want = theme.StyleTitleActive()
			}
			if got := s.StyleAt(3, 2); got != want {
				t.Errorf("title style = %v, want %v", got, want)
			}
		})
	}
	if want := []bool{false, true, true, false}; !slices.Equal(child.focus, want) {
		t.Errorf("child focus calls = %v, want %v", child.focus, want)
	}
}

func TestTitleFrameClipsOnlyContent(t *testing.T) {
	child := new(titleFrameChild)
	frame := NewTitleFrame(child)
	frame.SetBounds(3, 2, 7, 3)
	s := tuikittest.NewScreen(14, 8)
	frame.DrawContent(s, "Title")
	if child.draws != 1 || child.overlays != 0 {
		t.Fatalf("content phase called child content %d times and overlay %d times", child.draws, child.overlays)
	}
	for _, p := range []struct {
		x, y int
		want rune
	}{{4, 2, 'T'}, {2, 3, ' '}, {3, 3, 'B'}, {10, 3, ' '}, {3, 5, ' '}} {
		if got := s.RuneAt(p.x, p.y); got != p.want {
			t.Errorf("cell (%d, %d) = %q, want %q", p.x, p.y, got, p.want)
		}
	}
	if x, y, shown := s.Cursor(); !shown || x != 3 || y != 3 {
		t.Fatalf("body cursor = (%d, %d, %v)", x, y, shown)
	}
	child.outsideCursor = true
	frame.DrawContent(s, "Title")
	if _, _, shown := s.Cursor(); shown {
		t.Fatal("content moved the cursor into the title")
	}
	child.outsideCursor = false
	for _, dim := range [][2]int{{7, 1}, {7, 0}, {0, 4}} {
		frame.SetBounds(3, 2, dim[0], dim[1])
		s = tuikittest.NewScreen(14, 8)
		s.ShowCursor(0, 0)
		draws := child.draws
		frame.DrawContent(s, "Title")
		if child.draws != draws+1 || child.overlays != 0 {
			t.Fatalf("empty body %v did not run exactly one content draw", dim)
		}
		if got := strings.TrimSpace(s.Snapshot()); (dim[1] == 1 && got != "Title") || (dim[1] != 1 && got != "") {
			t.Errorf("paint for %v = %q", dim, got)
		}
		if _, _, shown := s.Cursor(); shown {
			t.Fatalf("empty body %v left a visible cursor", dim)
		}
	}
	draws := child.draws
	frame.DrawOverlay(s)
	if child.draws != draws || child.overlays != 1 || !strings.HasPrefix(s.Row(0), "popup") {
		t.Fatal("overlay did not paint exactly once outside the empty body without redrawing it")
	}
}

type titleFrameHeader struct {
	rect  core.Rect
	draws int
}

func (h *titleFrameHeader) SetBounds(x, y, w, hh int) { h.rect = core.Rect{X: x, Y: y, W: w, H: hh} }
func (h *titleFrameHeader) Draw(s tcell.Screen)       { h.draws++; s.PutStr(h.rect.X, h.rect.Y, "Head") }

// actionHeader is a header that owns a hit target, as controls.HeaderBar does.
type actionHeader struct {
	titleFrameHeader
	fresh []bool
}

func (h *actionHeader) HandleMouseWithFresh(ev *tcell.EventMouse, fresh bool) bool {
	x, y := ev.Position()
	if !h.rect.Contains(x, y) {
		return false
	}
	h.fresh = append(h.fresh, fresh)
	return true
}

func TestTitleFrameRoutesHeaderMouseOnlyWhileTheRowShows(t *testing.T) {
	frame := NewTitleFrame(new(titleFrameChild))
	frame.SetBounds(3, 2, 10, 4)
	press := tcell.NewEventMouse(4, 2, tcell.Button1, 0)
	if frame.HandleHeaderMouse(press, true) {
		t.Fatal("the plain title bar took a press")
	}
	frame.SetHeader(new(titleFrameHeader))
	if frame.HandleHeaderMouse(press, true) {
		t.Fatal("a header without mouse handling took a press")
	}
	header := new(actionHeader)
	frame.SetHeader(header)
	if !frame.HandleHeaderMouse(press, true) || !frame.HandleHeaderMouse(press, false) ||
		!slices.Equal(header.fresh, []bool{true, false}) {
		t.Fatalf("the header did not get the router's verdicts: %v", header.fresh)
	}
	if frame.HandleHeaderMouse(tcell.NewEventMouse(4, 3, tcell.Button1, 0), true) {
		t.Fatal("a body press reached the header")
	}
	frame.SetTitleRow(false)
	if frame.HandleHeaderMouse(press, true) || len(header.fresh) != 2 {
		t.Fatal("a hidden title row kept its header's hit target")
	}
}

func TestTitleFrameHidesTitleRowAtOnce(t *testing.T) {
	child := new(titleFrameChild)
	frame := NewTitleFrame(child)
	frame.SetTitleRow(false)
	if child.rect != (core.Rect{}) {
		t.Fatal("an unplaced frame laid out its child")
	}
	frame.SetBounds(3, 4, 8, 5)
	if want := (core.Rect{X: 3, Y: 4, W: 8, H: 5}); child.rect != want || frame.Body() != want {
		t.Fatalf("hidden title row: body %+v, want %+v", child.rect, want)
	}
	frame.SetTitleRow(true)
	if want := (core.Rect{X: 3, Y: 5, W: 8, H: 4}); child.rect != want {
		t.Fatalf("shown title row did not relayout at once: body %+v, want %+v", child.rect, want)
	}
	s := tuikittest.NewScreen(14, 10)
	frame.SetTitleRow(false)
	frame.DrawContent(s, "Title")
	if strings.Contains(s.Snapshot(), "Title") {
		t.Fatal("a hidden title row was painted")
	}
}

func TestTitleFrameDrawsHostHeaderInTitleRow(t *testing.T) {
	child := new(titleFrameChild)
	frame := NewTitleFrame(child)
	frame.SetBounds(3, 2, 10, 4)
	header := new(titleFrameHeader)
	frame.SetHeader(header)
	if want := (core.Rect{X: 3, Y: 2, W: 10, H: 1}); header.rect != want {
		t.Fatalf("header placed at %+v, want %+v", header.rect, want)
	}
	s := tuikittest.NewScreen(16, 8)
	frame.DrawContent(s, "Ignored")
	if header.draws != 1 || !strings.HasPrefix(s.Row(2)[3:], "Head") || strings.Contains(s.Snapshot(), "Ignored") {
		t.Fatalf("header row:\n%s", s.Snapshot())
	}
	frame.SetBounds(3, 2, 10, 0)
	if header.rect.H != 0 {
		t.Fatal("a frame without height kept a header row")
	}
	frame.DrawContent(s, "")
	if header.draws != 1 {
		t.Fatal("an empty header row was drawn")
	}
}
