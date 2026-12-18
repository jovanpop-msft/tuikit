package controls

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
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
