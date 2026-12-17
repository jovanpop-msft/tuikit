package controls

import (
	"slices"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

func newTestToolbar(action func()) *Toolbar {
	tb := NewToolbar()
	tb.SetButtons([]ToolbarButton{{Icon: "Toggle", Tooltip: "Toggle", Action: action}})
	tb.SetBounds(0, 0, 8) // exactly one button's width, so it starts at column 0
	return tb
}

func TestToolbarRelayoutRetiresOnlyMovedHints(t *testing.T) {
	for _, tc := range []struct {
		name        string
		x, y, width int
		wantHint    bool
	}{
		{"horizontal move", 0, 0, 50, false},
		{"vertical move", 0, 1, 40, false},
		{"hidden", 0, 0, 2, false},
		{"same actual button", 5, 0, 35, true},
		{"same bounds", 0, 0, 40, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tb := NewToolbar()
			calls := 0
			tb.SetButtons([]ToolbarButton{{
				Icon: "X", Tooltip: "RELAYOUT HINT", Action: func() { calls++ },
			}})
			tb.SetBounds(0, 0, 40)
			tb.HandleMouse(tcell.NewEventMouse(38, 0, tcell.ButtonNone, 0))
			s := tuikittest.NewScreen(80, 8)
			tb.Draw(s)
			tb.DrawOverlay(s)
			if _, _, found := s.Find("RELAYOUT HINT"); !found {
				t.Fatal("setup: the actual original button has no hover hint")
			}
			tb.SetBounds(tc.x, tc.y, tc.width)
			s.Clear()
			tb.Draw(s)
			tb.DrawOverlay(s)
			if _, _, found := s.Find("RELAYOUT HINT"); found != tc.wantHint {
				t.Fatalf("hint after relayout = %v, want %v", found, tc.wantHint)
			}
			if tc.width >= 3 {
				x := tc.x + tc.width - 2
				tb.HandleMouse(tcell.NewEventMouse(x, tc.y, tcell.ButtonNone, 0))
				s.Clear()
				tb.Draw(s)
				tb.DrawOverlay(s)
				if _, _, found := s.Find("RELAYOUT HINT"); !found {
					t.Fatal("new pointer position did not restore the actual button hint")
				}
				tb.HandleMouse(tcell.NewEventMouse(x, tc.y, tcell.Button1, 0))
				if calls != 1 {
					t.Fatal("first fresh click after relayout did not work")
				}
			}
		})
	}
}

// TestToolbarClickFiresAction confirms a plain click still works — the
// baseline TestToolbarHeldButtonDoesNotRefire guards against regressing.
func TestToolbarClickFiresAction(t *testing.T) {
	calls := 0
	tb := newTestToolbar(func() { calls++ })

	tb.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, tcell.ModNone))

	if calls != 1 {
		t.Fatalf("Action calls = %d, want 1", calls)
	}
}

// TestToolbarHeldButtonDoesNotRefire covers tcell's all-motion mouse
// tracking resending Buttons()==Button1 on every motion event while the
// button stays down: without the press latch, a toggle button (e.g.
// "Include Actual Execution Plan") flips back and forth whenever the mouse
// twitches during a click. TreeView's expander and MenuBar's header toggle
// carry the same latch.
func TestToolbarHeldButtonDoesNotRefire(t *testing.T) {
	calls := 0
	tb := newTestToolbar(func() { calls++ })

	// Press fires the action once.
	tb.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, tcell.ModNone))
	if calls != 1 {
		t.Fatalf("Action calls after press = %d, want 1", calls)
	}

	// The button is still down and the mouse merely shifted a column while
	// staying over the same button — must not refire.
	tb.HandleMouse(tcell.NewEventMouse(2, 0, tcell.Button1, tcell.ModNone))
	if calls != 1 {
		t.Fatalf("Action calls after held-button move = %d, want still 1", calls)
	}

	// Release, then a genuine new press, does fire again.
	tb.HandleMouse(tcell.NewEventMouse(2, 0, tcell.ButtonNone, tcell.ModNone))
	tb.HandleMouse(tcell.NewEventMouse(2, 0, tcell.Button1, tcell.ModNone))
	if calls != 2 {
		t.Fatalf("Action calls after release + fresh press = %d, want 2", calls)
	}
}

// TestToolbarDragOffAndBackDoesNotRefire confirms dragging off the button
// (still holding Button1) and back onto it — without ever releasing — is
// still treated as one continuous press, not a new one.
func TestToolbarDragOffAndBackDoesNotRefire(t *testing.T) {
	calls := 0
	tb := newTestToolbar(func() { calls++ })

	tb.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, tcell.ModNone))
	tb.HandleMouse(tcell.NewEventMouse(20, 0, tcell.Button1, tcell.ModNone)) // off the button, still held
	tb.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, tcell.ModNone))  // back onto it, still held

	if calls != 1 {
		t.Errorf("Action calls after drag off and back without release = %d, want 1", calls)
	}
}

// newTestDividedToolbar lays out A 0-2, | 3-5, B 6-8, each button counting
// into its own counter.
func newTestDividedToolbar(a, b *int) *Toolbar {
	tb := NewToolbar()
	tb.SetButtons([]ToolbarButton{
		{Icon: "A", Action: func() { *a++ }},
		{Icon: "|", Divider: true},
		{Icon: "B", Action: func() { *b++ }},
	})
	tb.SetBounds(0, 0, 9)
	return tb
}

// TestToolbarPressOnDividerDraggedOntoButtonDoesNotFire: a press on a divider
// claims the latch, so the held Button1 resent over B is not a click on B.
func TestToolbarPressOnDividerDraggedOntoButtonDoesNotFire(t *testing.T) {
	var a, b int
	tb := newTestDividedToolbar(&a, &b)

	tb.HandleMouse(tuikittest.Press(4, 0)) // on the divider
	tb.HandleMouse(tuikittest.Press(7, 0)) // held, onto B
	if a != 0 || b != 0 {
		t.Fatalf("Action calls after divider press dragged onto B = A %d, B %d, want 0, 0", a, b)
	}

	// The release clears the latch: the next press on B fires it.
	tb.HandleMouse(tuikittest.Release(7, 0))
	tb.HandleMouse(tuikittest.Press(7, 0))
	if b != 1 {
		t.Fatalf("B calls after release + press on B = %d, want 1", b)
	}
}

// TestToolbarPressOutsideDraggedOntoButtonDoesNotFire: a press that began
// outside the rect and drifts in is not a click on the button it reaches,
// and its release outside the rect still clears the latch.
func TestToolbarPressOutsideDraggedOntoButtonDoesNotFire(t *testing.T) {
	var a, b int
	tb := newTestDividedToolbar(&a, &b)

	tb.HandleMouse(tuikittest.Press(1, 5)) // below the toolbar row
	tb.HandleMouse(tuikittest.Press(1, 0)) // held, onto A
	if a != 0 {
		t.Fatalf("A calls after outside press dragged onto A = %d, want 0", a)
	}

	tb.HandleMouse(tuikittest.Release(1, 5)) // released outside
	tb.HandleMouse(tuikittest.Press(1, 0))
	if a != 1 {
		t.Fatalf("A calls after outside release + press on A = %d, want 1", a)
	}
}

// TestToolbarButtonPressFiresOnceAcrossResends: an ordinary press on a button
// fires once, and its resends (including onto another button) do not.
func TestToolbarButtonPressFiresOnceAcrossResends(t *testing.T) {
	var a, b int
	tb := newTestDividedToolbar(&a, &b)

	tb.HandleMouse(tuikittest.Press(1, 0))
	tb.HandleMouse(tuikittest.Press(2, 0))
	tb.HandleMouse(tuikittest.Press(7, 0))
	if a != 1 || b != 0 {
		t.Fatalf("Action calls = A %d, B %d, want 1, 0", a, b)
	}
}

// newTestDisabledToolbar mirrors newTestToolbar but the button is always
// disabled — the shared fixture for the Enabled-gating tests below.
func newTestDisabledToolbar(action func()) *Toolbar {
	tb := NewToolbar()
	tb.SetButtons([]ToolbarButton{{Icon: "Toggle", Tooltip: "Toggle", Action: action, Enabled: func() bool { return false }}})
	tb.SetBounds(0, 0, 8)
	return tb
}

func TestToolbarClickOnDisabledButtonDoesNotFire(t *testing.T) {
	calls := 0
	tb := newTestDisabledToolbar(func() { calls++ })

	tb.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, tcell.ModNone))

	if calls != 0 {
		t.Fatalf("Action calls = %d, want 0 for a disabled button", calls)
	}
}

// TestToolbarHoverOnDisabledButtonStillSetsHoverForTooltip pins down that a
// disabled button still shows its tooltip: hovering sets tb.hover (which
// DrawOverlay keys its tooltip render off of) even though the button won't
// fire on click, so it's still possible to see what the greyed-out icon
// is for.
func TestToolbarHoverOnDisabledButtonStillSetsHoverForTooltip(t *testing.T) {
	tb := newTestDisabledToolbar(nil)

	tb.HandleMouse(tcell.NewEventMouse(1, 0, tcell.ButtonNone, tcell.ModNone))

	if tb.hover != 0 {
		t.Fatalf("hover = %d, want 0 (disabled button still tracked for hover/tooltip)", tb.hover)
	}
}

// mainToolbarShape mirrors the app's main toolbar: icon widths, dividers and
// DropRanks as buildToolbar sets them.
func mainToolbarShape() []ToolbarButton {
	return []ToolbarButton{
		{Icon: "✚", Tooltip: "New Query", DropRank: 2},
		{Divider: true, Icon: "|"},
		{Icon: "▶", Tooltip: "Execute"},
		{Icon: "▷", Tooltip: "Execute Selection", DropRank: 3},
		{Icon: "■", Tooltip: "Stop Execution", DropRank: 1},
		{Divider: true, Icon: "|"},
		{Icon: "Est.Plan", Tooltip: "Est", DropRank: 5},
		{Icon: "Act.Plan[-OFF]", Tooltip: "Act", DropRank: 6},
		{Icon: "Live[-OFF]", Tooltip: "Live", DropRank: 7},
		{Icon: "Meta[-OFF]", Tooltip: "Meta", DropRank: 8},
		{Divider: true, Icon: "|"},
		{Icon: "📈", Tooltip: "Activity Monitor", DropRank: 4},
	}
}

// TestToolbarNeverCrossesLeftLimit covers B19: SetBounds right-aligned with no
// left limit, so on a narrow terminal the buttons painted over the menu
// labels and Tools and Help vanished. No shown button may start left of x,
// and the shown buttons stay flush right.
func TestToolbarNeverCrossesLeftLimit(t *testing.T) {
	const limit = 52 // roughly where the main menu labels end
	for _, screenW := range []int{40, 60, 80, 100, 112, 140} {
		tb := NewToolbar()
		tb.SetButtons(mainToolbarShape())
		tb.SetBounds(limit, 0, screenW-limit)
		end := limit
		for i := range tb.buttons {
			if tb.widths[i] == 0 {
				continue
			}
			if tb.starts[i] < limit {
				t.Errorf("width %d: button %q starts at %d, left of limit %d", screenW, tb.buttons[i].Icon, tb.starts[i], limit)
			}
			end = tb.starts[i] + tb.widths[i]
		}
		if tb.rect.W > 0 && end != screenW {
			t.Errorf("width %d: last shown button ends at %d, want flush at %d", screenW, end, screenW)
		}
	}
}

// TestToolbarDropsByRank pins the drop order: highest DropRank first, unranked
// last, and a divider left leading, trailing or doubled is hidden too.
func TestToolbarDropsByRank(t *testing.T) {
	shownIcons := func(w int) []string {
		tb := NewToolbar()
		tb.SetButtons(mainToolbarShape())
		tb.SetBounds(0, 0, w)
		var icons []string
		for i, b := range tb.buttons {
			if tb.widths[i] > 0 {
				icons = append(icons, b.Icon)
			}
		}
		return icons
	}
	cases := []struct {
		w    int
		want []string
	}{
		{100, []string{"✚", "|", "▶", "▷", "■", "|", "Est.Plan", "Act.Plan[-OFF]", "Live[-OFF]", "Meta[-OFF]", "|", "📈"}},
		// Widths are icon + 2: 75 in all. Meta, Live, then Act.Plan drop first.
		{74, []string{"✚", "|", "▶", "▷", "■", "|", "Est.Plan", "Act.Plan[-OFF]", "Live[-OFF]", "|", "📈"}},
		{50, []string{"✚", "|", "▶", "▷", "■", "|", "Est.Plan", "|", "📈"}},
		// Est.Plan gone: the divider before it would double up with 📈's.
		{24, []string{"✚", "|", "▶", "▷", "■", "|", "📈"}},
		// Activity Monitor gone: its divider would trail.
		{21, []string{"✚", "|", "▶", "▷", "■"}},
		{14, []string{"✚", "|", "▶", "■"}},
		{9, []string{"▶", "■"}},
		{5, []string{"▶"}},
		{2, nil},
	}
	for _, c := range cases {
		if got := shownIcons(c.w); !slices.Equal(got, c.want) {
			t.Errorf("width %d: shown = %q, want %q", c.w, got, c.want)
		}
	}
}

// TestToolbarHiddenButtonIsNotClickable confirms a dropped button neither
// hovers nor fires — its column belongs to the menu labels now.
func TestToolbarHiddenButtonIsNotClickable(t *testing.T) {
	calls := 0
	tb := NewToolbar()
	tb.SetButtons([]ToolbarButton{
		{Icon: "Drop", Tooltip: "Drop", DropRank: 1, Action: func() { calls++ }},
		{Icon: "Keep", Tooltip: "Keep"},
	})
	tb.SetBounds(0, 0, 6)
	for x := range 6 {
		tb.HandleMouse(tcell.NewEventMouse(x, 0, tcell.ButtonNone, tcell.ModNone))
		tb.HandleMouse(tcell.NewEventMouse(x, 0, tcell.Button1, tcell.ModNone))
	}
	if calls != 0 {
		t.Errorf("hidden button fired %d times", calls)
	}
}

// TestToolbarSetButtonsWithMoreButtonsLaysOutAtOnce: SetButtons kept the old
// starts/widths, and Draw and HandleMouse indexed them by the new count.
func TestToolbarSetButtonsWithMoreButtonsLaysOutAtOnce(t *testing.T) {
	tb := newTestToolbar(nil)
	tb.SetButtons(mainToolbarShape())
	if len(tb.widths) != len(tb.buttons) || len(tb.starts) != len(tb.buttons) {
		t.Fatalf("layout has %d widths, %d starts for %d buttons", len(tb.widths), len(tb.starts), len(tb.buttons))
	}
	tb.Draw(tuikittest.NewScreen(80, 3))                                       // must not panic
	tb.HandleMouse(tcell.NewEventMouse(7, 0, tcell.ButtonNone, tcell.ModNone)) // nor this
}

// TestToolbarSetButtonsBeforeSetBoundsDrawsNothing: with no row yet, nothing is
// shown, and Draw does not index an empty layout.
func TestToolbarSetButtonsBeforeSetBoundsDrawsNothing(t *testing.T) {
	tb := NewToolbar()
	tb.SetButtons(mainToolbarShape())
	tb.Draw(tuikittest.NewScreen(80, 3))
	if tb.rect.W != 0 {
		t.Fatalf("toolbar width = %d before any SetBounds, want 0", tb.rect.W)
	}
}

// TestToolbarSetBoundsUnchangedSkipsTheLayout pins OP6: hosts call SetBounds
// every frame, and the layout allocates four slices. The same arguments do
// nothing; SetButtons at the same bounds still lays the new list out.
func TestToolbarSetBoundsUnchangedSkipsTheLayout(t *testing.T) {
	tb := newTestToolbar(nil)
	if allocs := testing.AllocsPerRun(100, func() { tb.SetBounds(0, 0, 8) }); allocs != 0 {
		t.Fatalf("SetBounds with unchanged bounds allocated %.0f times, want 0", allocs)
	}
	tb.SetButtons([]ToolbarButton{{Icon: "A"}, {Icon: "B"}})
	if len(tb.widths) != 2 || tb.widths[0] != 3 || tb.widths[1] != 3 {
		t.Fatalf("after SetButtons at the same bounds, widths = %v, want [3 3]", tb.widths)
	}
	tb.SetBounds(0, 0, 3) // room for one: B (rightmost of equal ranks) stays
	if tb.widths[0] != 0 || tb.widths[1] != 3 {
		t.Fatalf("after a narrower SetBounds, widths = %v, want [0 3]", tb.widths)
	}
}
