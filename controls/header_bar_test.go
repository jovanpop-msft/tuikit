package controls

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

func TestHeaderBarStateChildCoexistsWithCaptionActionAndStatus(t *testing.T) {
	child := widgets.StateRegion{StateOptions: widgets.StateOptions{
		Frame: func() widgets.StateFrame { return widgets.StateFrame{Text: "PAUSED"} },
	}}
	called := 0
	header := HeaderBar{
		Left: "界DB", Right: "replaced", RightCaption: "Mode",
		SecondLine: strings.Repeat("summary ", 12), Status: "Warning",
		RightContent: &child, ActionLabel: "[ Go ]", OnAction: func() { called++ },
	}
	for _, width := range []int{60, 25} {
		s := tuikittest.NewScreen(65, 5)
		s.Fill('~', tcell.StyleDefault)
		header.SetBounds(2, 1, width, 2)
		header.Draw(s)
		bounds, action := child.Bounds(), header.ActionRect()
		if s.Text(bounds.X, bounds.Y, bounds.W) != "PAUSED" ||
			bounds.Right() >= action.X || s.Text(action.X, action.Y, action.W) != "[ Go ]" ||
			!strings.Contains(s.Row(1), "界DB") || strings.Contains(s.Row(1), "replaced") {
			t.Fatalf("width %d: child, identity or action overlapped:\n%s", width, s.Snapshot())
		}
		if strings.Contains(s.Row(1), "Mode: ") != (width == 60) ||
			!strings.Contains(s.Row(2), "summary") || !strings.Contains(s.Row(2), " Warning ") ||
			s.RuneAt(2+width, 1) != '~' || s.RuneAt(2, 3) != '~' {
			t.Fatalf("width %d: caption/status fitting escaped its rows:\n%s", width, s.Snapshot())
		}
		before := called
		if !header.HandleMouseWithFresh(tuikittest.Press(action.X, action.Y), true) || called != before+1 {
			t.Fatal("hosted child displaced the painted action target")
		}
		header.SetBounds(2, 1, width, 1)
		s.Clear()
		header.Draw(s)
		if child.Bounds().W != 0 || !strings.Contains(s.Row(1), "Warning") ||
			strings.Contains(s.Row(1), "PAUSED") || strings.Contains(s.Row(1), "Mode:") {
			t.Fatalf("one-row status failed to replace the child and caption:\n%s", s.Snapshot())
		}
	}
}

func TestHeaderBarHostsActualStateRegionWithoutOverlap(t *testing.T) {
	frame := widgets.StateFrame{Text: "PAUSED", Severity: widgets.StateDim}
	child := widgets.StateRegion{StateOptions: widgets.StateOptions{
		Frame: func() widgets.StateFrame { return frame },
		Style: widgets.PanelStateStyle,
	}}
	header := HeaderBar{
		Left: "a very long availability group", RightContent: &child,
		Style: theme.StylePanel(), LeftStyle: theme.StylePanel().Bold(true),
	}
	for _, width := range []int{40, 16, 8, 2, 1, 0} {
		s := tuikittest.NewScreen(45, 4)
		s.Fill('~', tcell.StyleDefault)
		header.SetBounds(2, 1, width, 1)
		header.Draw(s)
		bounds := child.Bounds()
		if width == 0 {
			if bounds.W != 0 || child.AnimationWanted() {
				t.Fatal("empty header retained a visible child")
			}
			continue
		}
		if s.RuneAt(1, 1) != '~' || s.RuneAt(2+width, 1) != '~' {
			t.Fatalf("child escaped width %d", width)
		}
		if width >= 8 {
			if got := strings.TrimSpace(s.Text(bounds.X, bounds.Y, bounds.W)); got != "PAUSED" {
				t.Fatalf("width %d: child was lost: %q", width, got)
			}
			if s.RuneAt(bounds.X-1, bounds.Y) != ' ' ||
				s.StyleAt(bounds.X, bounds.Y) != widgets.PanelStateStyle(frame) {
				t.Fatal("left caption overlapped the actual child or changed its style")
			}
		}
	}
	header.SetBounds(2, 1, 35, 1)
	header.Status = "Warning"
	child.Frame = func() widgets.StateFrame { return widgets.StateFrame{Text: "busy", Animate: true} }
	s := tuikittest.NewScreen(45, 4)
	header.Draw(s)
	if !strings.Contains(s.Row(1), "Warning") || child.Bounds().W != 0 || child.AnimationWanted() {
		t.Fatal("legacy one-row Status did not retire the replaced child")
	}
}

// Classic's panel title rows are a static info bar, focused or not, with the
// action drawn plain on it; Default follows focus with the title styles.
func TestHeaderBarTitleIsAStaticInfoBarInClassic(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	for _, p := range []theme.Palette{theme.Classic, theme.Default} {
		theme.SetPalette(p)
		for _, active := range []bool{true, false} {
			h := HeaderBar{Title: true, Active: active, Left: "Path", ActionLabel: "[R]", OnAction: func() {}}
			h.SetBounds(0, 0, 30, 1)
			s := tuikittest.NewScreen(30, 1)
			h.Draw(s)
			want := theme.StyleTitleInactive()
			if active {
				want = theme.StyleTitleActive()
			}
			if theme.PanelTitleIsStatic() {
				want = theme.StylePanelTitle(active)
			}
			if got := s.StyleAt(0, 0); got.GetBackground() != want.GetBackground() {
				t.Errorf("active=%v: title ground %v, want %v", active, got.GetBackground(), want.GetBackground())
			}
			a := h.ActionRect()
			if got := s.StyleAt(a.X, a.Y); theme.PanelTitleIsStatic() && got.GetBackground() != p.InfoBarBg {
				t.Errorf("Classic active=%v: action ground %v, want the info bar", active, got.GetBackground())
			}
		}
	}
}

func TestHeaderBarActionAfterLeftKeepsRightAfterIt(t *testing.T) {
	called := 0
	header := HeaderBar{Left: "srv | sa |", ActionLabel: "db ▾", Right: "2 open", ActionAfterLeft: true, OnAction: func() { called++ }}
	s := tuikittest.NewScreen(40, 1)
	header.SetBounds(0, 0, 40, 1)
	header.Draw(s)
	if got := strings.TrimRight(s.Row(0), " "); !strings.HasPrefix(got, " srv | sa | db ▾") || !strings.HasSuffix(got, "2 open") {
		t.Fatalf("row = %q, want the action after Left and Right at the edge", got)
	}
	action := header.ActionRect()
	if s.Text(action.X, action.Y, action.W) != "db ▾" || !header.HandleMouseWithFresh(tuikittest.Press(action.X, 0), true) || called != 1 {
		t.Fatal("the inline action is not the painted target")
	}

	header.Left = strings.Repeat("x", 60) // too long: the action keeps the right edge
	s.Clear()
	header.Draw(s)
	if action = header.ActionRect(); action.X != 40-1-core.DisplayWidth("db ▾") || s.Text(action.X, 0, action.W) != "db ▾" {
		t.Fatalf("long Left displaced the action:\n%s", s.Snapshot())
	}
}
