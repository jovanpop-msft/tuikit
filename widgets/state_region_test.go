package widgets

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestStateRegionValueSnapshotAndLiveFrame(t *testing.T) {
	region := StateRegion{
		Rect: core.Rect{W: 12, H: 1},
		StateOptions: StateOptions{
			State: StateFrame{Text: "Permission denied", Severity: StateError},
			Style: PanelStateStyle,
		},
	}
	s := tuikittest.NewScreen(15, 2)
	region.Draw(s)
	if !strings.HasPrefix(s.Row(0), "Permission") || s.StyleAt(0, 0) != PanelStateStyle(region.State) ||
		s.RuneAt(12, 0) != ' ' {
		t.Fatalf("value snapshot lost text, severity or clipping:\n%s", s.Snapshot())
	}
	region.State = StateFrame{Text: "Recovered"}
	s.Clear()
	region.Draw(s)
	if strings.TrimSpace(s.Row(0)) != "Recovered" {
		t.Fatal("replacement value snapshot retained the old error")
	}
	region.Frame = func() StateFrame { return StateFrame{Text: "Live frame"} }
	s.Clear()
	region.Draw(s)
	if strings.TrimSpace(s.Row(0)) != "Live frame" {
		t.Fatal("value snapshot replaced an existing live Frame callback")
	}
}

func TestStateRegionWrapsUpwardAndMarksOverflow(t *testing.T) {
	frame := StateFrame{Text: "one two three"}
	region := StateRegion{
		Rect: core.Rect{X: 2, Y: 1, W: 7, H: 4},
		StateOptions: StateOptions{
			Frame: func() StateFrame { return frame },
			Wrap:  true, Bottom: true,
		},
	}
	s := tuikittest.NewScreen(14, 7)
	s.Fill('~', tcell.StyleDefault)
	region.Draw(s)
	if s.Text(2, 3, 7) != "one two" || s.Text(2, 4, 5) != "three" {
		t.Fatalf("message did not grow upward from its bottom edge:\n%s", s.Snapshot())
	}
	if s.Text(2, 1, 7) != "~~~~~~~" || s.RuneAt(1, 4) != '~' || s.RuneAt(9, 4) != '~' {
		t.Fatal("drawing escaped the content or erased the host background")
	}
	frame.Text = "one two three four five six seven eight"
	region.SetBounds(2, 1, 7, 2)
	s.Clear()
	region.Draw(s)
	if !strings.HasSuffix(strings.TrimSpace(s.Text(2, 2, 7)), "\u2026") {
		t.Fatalf("overflow lost its marker: %q", s.Text(2, 2, 7))
	}
}

func TestStateRegionClockSpinnerAndElapsed(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 2, 0, time.UTC)
	for _, tc := range []struct {
		name  string
		start time.Time
		want  string
	}{
		{"elapsed", now.Add(-2 * time.Second), "C Busy (2s)"},
		{"zero", time.Time{}, "A Busy"},
		{"future", now.Add(time.Second), "A Busy"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frames, clocks := 0, 0
			region := StateRegion{
				Rect: core.Rect{X: 1, Y: 1, W: 20, H: 1},
				StateOptions: StateOptions{
					Frame: func() StateFrame {
						frames++
						return StateFrame{Text: "Busy", BusySince: tc.start, Animate: true}
					},
					Clock:       func() time.Time { clocks++; return now },
					Spinner:     Spinner{Frames: []string{"A", "B", "C"}, Period: time.Second},
					ShowElapsed: true,
				},
			}
			s := tuikittest.NewScreen(24, 3)
			region.Draw(s)
			if got := strings.TrimSpace(s.Row(1)); got != tc.want {
				t.Fatalf("draw = %q, want %q", got, tc.want)
			}
			if frames != 1 || clocks != 1 {
				t.Fatalf("draw read frame/clock %d/%d times, want 1/1", frames, clocks)
			}
			region.SetBounds(1, 1, 1, 1)
			s.Clear()
			region.Draw(s)
			if s.Text(1, 1, 1) != tc.want[:1] || s.RuneAt(2, 1) != ' ' {
				t.Fatal("a one-column busy region lost its spinner or overwrote its neighbour")
			}
		})
	}
}

func TestStateRegionHiddenAndEmptyBoundsDoNotReadState(t *testing.T) {
	reads := 0
	region := StateRegion{StateOptions: StateOptions{
		Frame: func() StateFrame { reads++; return StateFrame{Text: "busy", Animate: true} },
	}}
	for _, bounds := range []core.Rect{{W: 0, H: 1}, {W: 5, H: 0}, {W: -1, H: 3}} {
		region.Rect = bounds
		s := tuikittest.NewScreen(8, 3)
		region.Draw(s)
		if region.AnimationWanted() || strings.TrimSpace(s.Snapshot()) != "" {
			t.Fatal("empty bounds drew content or requested animation")
		}
	}
	region.SetBounds(1, 1, 5, 1)
	region.SetVisible(false)
	region.Draw(tuikittest.NewScreen(8, 3))
	if region.AnimationWanted() || reads != 0 {
		t.Fatalf("hidden/empty region read state %d times", reads)
	}
	region.SetVisible(true)
	if !region.AnimationWanted() || reads != 1 {
		t.Fatal("visible busy region did not report animation interest once")
	}
	region.Frame = func() StateFrame { return StateFrame{AnimateAge: true} }
	if !region.AnimationWanted() {
		t.Fatal("host-requested age animation was lost")
	}
}

func TestStateRegionClipsWideTextInsideParent(t *testing.T) {
	region := StateRegion{
		Rect: core.Rect{X: 2, Y: 1, W: 7, H: 1},
		StateOptions: StateOptions{
			Frame:     func() StateFrame { return StateFrame{Text: "\u754c\u754c"} },
			Alignment: StateAlignRight,
		},
	}
	s := tuikittest.NewScreen(12, 4)
	s.Fill('~', tcell.StyleDefault)
	parent := core.NewClipScreen(s)
	parent.SetClip(core.Rect{X: 1, Y: 1, W: 7, H: 1})
	region.Draw(parent)
	if s.RuneAt(5, 1) != '\u754c' || s.RuneAt(6, 1) != 0 || s.RuneAt(8, 1) != '~' {
		t.Fatalf("wide alignment escaped the parent:\n%s", s.Snapshot())
	}
}

func TestStateRegionUsesOneSnapshotAndLiveSeverityStyles(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	at := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	frame := StateFrame{
		Text: "previous reading", Severity: StateError, LastSuccess: at,
		ReceivedAt: at.Add(time.Minute), Deferred: true, Paused: true, Stopped: true,
	}
	reads := 0
	region := StateRegion{Rect: core.Rect{W: 25, H: 1}, StateOptions: StateOptions{
		Frame: func() StateFrame { reads++; return frame },
	}}
	for _, panel := range []bool{false, true} {
		if panel {
			region.Style = PanelStateStyle
		}
		for _, palette := range []theme.Palette{theme.Default, theme.Light, theme.MCRetro} {
			theme.SetPalette(palette)
			s := tuikittest.NewScreen(25, 2)
			before := reads
			region.Draw(s)
			want := theme.StyleDialogError()
			if panel {
				want = theme.StylePanel().Foreground(theme.Active().Error)
			}
			if reads != before+1 || s.StyleAt(0, 0) != want || strings.TrimSpace(s.Row(0)) != frame.Text {
				t.Fatalf("snapshot/severity changed or lifecycle flags hid the message:\n%s", s.Snapshot())
			}
		}
	}
	region.Style = func(got StateFrame) tcell.Style {
		if got != frame {
			t.Fatal("renderer changed authoritative host metadata")
		}
		return tcell.StyleDefault.Bold(true)
	}
	s := tuikittest.NewScreen(25, 2)
	region.Draw(s)
	if s.StyleAt(0, 0) != tcell.StyleDefault.Bold(true) {
		t.Fatal("explicit style was ignored")
	}
}
