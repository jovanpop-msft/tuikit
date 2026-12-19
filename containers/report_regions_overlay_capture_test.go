package containers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

// overlayPair stacks a over b in tree order; reversed registers b's stop first.
func overlayPair(reversed bool) (*ReportRegions[int], *reportFixture, *reportFixture) {
	a, b := &reportFixture{}, &reportFixture{}
	na, nb := &ReportNode{Child: a}, &ReportNode{Child: b}
	stops := []ReportStop[int]{{ID: 0, Node: na}, {ID: 1, Node: nb}}
	if reversed {
		stops[0], stops[1] = ReportStop[int]{ID: 1, Node: nb}, ReportStop[int]{ID: 0, Node: na}
	}
	r := NewReportRegions(&ReportNode{Rows: 8, First: na, Second: nb}, stops...)
	r.SetBounds(0, 0, 40, 20)
	return r, a, b
}

func mouseAt(x, y int, button tcell.ButtonMask) *tcell.EventMouse {
	return tcell.NewEventMouse(x, y, button, 0)
}

// reportReleases returns the releases c received since mark.
func reportReleases(c *reportFixture, mark int) []*tcell.EventMouse {
	var out []*tcell.EventMouse
	for _, ev := range c.mouse[mark:] {
		if ev.Buttons() == tcell.ButtonNone {
			out = append(out, ev)
		}
	}
	return out
}

func assertReportRelease(t *testing.T, name string, c *reportFixture, mark, x, y int) {
	t.Helper()
	got := reportReleases(c, mark)
	if len(got) != 1 {
		t.Fatalf("%s: %d releases, want exactly one", name, len(got))
	}
	if gx, gy := got[0].Position(); gx != x || gy != y {
		t.Fatalf("%s: release at (%d,%d), want (%d,%d)", name, gx, gy, x, y)
	}
}

func TestReportRegionsOverlayDeclinedDismissalFallsThrough(t *testing.T) {
	r, a, b := overlayPair(false)
	a.overlay = true
	a.next = func(*tcell.EventMouse) bool { a.overlay = false; return false }
	if r.HandleMouse(mouseAt(3, a.rect.Y+2, tcell.Button1)) {
		t.Fatal("a declined dismissal was claimed")
	}
	if len(a.mouse) != 1 || !a.opens[0] || len(b.mouse) != 0 {
		t.Fatalf("deliveries a=%d b=%d; want one overlay offer and no ordinary press", len(a.mouse), len(b.mouse))
	}
	if r.InteractionBusy() {
		t.Fatal("a declined dismissal left a capture")
	}
}

func TestReportRegionsOverlaySwapRetiresCapture(t *testing.T) {
	for _, held := range []bool{true, false} {
		t.Run(map[bool]string{true: "held-input", false: "release-after-swap"}[held], func(t *testing.T) {
			r, a, b := overlayPair(false)
			a.overlay = true
			a.next = func(*tcell.EventMouse) bool { a.overlay, b.overlay = false, true; return true }
			if !r.HandleMouse(mouseAt(3, a.rect.Y+2, tcell.Button1)) {
				t.Fatal("the handled overlay press was not consumed")
			}
			if r.OverlayChild() != core.Focusable(b) {
				t.Fatal("setup: the other child's overlay is not OverlayChild")
			}
			markA, markB := len(a.mouse), len(b.mouse)
			if held {
				r.HandleMouse(mouseAt(3, b.rect.Y+2, tcell.Button1))
				r.HandleMouse(mouseAt(3, b.rect.Y+2, tcell.WheelDown))
				if len(b.mouse) != markB || len(a.mouse) != markA {
					t.Fatal("held input reached a child after the overlay swap")
				}
			}
			r.HandleMouse(mouseAt(3, b.rect.Y+2, tcell.ButtonNone))
			assertReportRelease(t, "new overlay child", b, markB, -1, -1)
			assertReportRelease(t, "original child", a, markA, -1, -1)
			r.HandleMouse(mouseAt(3, b.rect.Y+2, tcell.WheelDown))
			if len(b.mouse) != markB+2 {
				t.Fatal("independent input did not reach the new overlay after release")
			}
		})
	}
}

func TestReportRegionsLiveRecipientClosingOnHeldWheelRetiresCapture(t *testing.T) {
	r, a, b := overlayPair(false)
	a.overlay = true
	r.HandleMouse(mouseAt(3, a.rect.Y+2, tcell.Button1))
	a.next = func(*tcell.EventMouse) bool { a.overlay = false; return false }
	if !r.HandleMouse(mouseAt(3, a.rect.Y+2, tcell.WheelDown)) {
		t.Fatal("the held wheel event was not consumed")
	}
	mark := len(a.mouse)
	r.HandleMouse(mouseAt(3, a.rect.Y+3, tcell.Button1))
	if len(a.mouse) != mark || len(b.mouse) != 0 {
		t.Fatal("the next resend was not swallowed")
	}
	r.HandleMouse(mouseAt(3, a.rect.Y+3, tcell.ButtonNone))
	assertReportRelease(t, "original", a, mark, -1, -1)
}

func TestReportRegionsOverlayCaptureDeliversWheelToUnchangedOverlay(t *testing.T) {
	for _, button := range []tcell.ButtonMask{tcell.Button1, tcell.Button2} {
		t.Run(core.MouseEventName(mouseAt(0, 0, button)), func(t *testing.T) {
			r, a, b := overlayPair(false)
			a.overlay = true
			if !r.HandleMouse(mouseAt(3, a.rect.Y+2, button)) || !r.InteractionBusy() {
				t.Fatal("the overlay press was not claimed")
			}
			mark := len(a.mouse)
			if !r.HandleMouse(mouseAt(3, b.rect.Y+2, tcell.WheelDown)) {
				t.Fatal("the wheel event was not consumed")
			}
			if len(a.mouse) != mark+1 || a.mouse[mark].Buttons() != tcell.WheelDown || !a.opens[mark] || len(b.mouse) != 0 {
				t.Fatal("the wheel did not reach the unchanged overlay exactly once")
			}
			r.HandleMouse(mouseAt(4, 5, tcell.ButtonNone))
			assertReportRelease(t, "live original", a, mark, 4, 5)
			assertReportRelease(t, "sibling", b, 0, -1, -1)
		})
	}
}

func TestReportRegionsOverlayReleaseUsesCapturedChildCoordinates(t *testing.T) {
	r, a, b := overlayPair(true)
	var trace []*reportFixture
	a.trace, b.trace = &trace, &trace
	a.overlay, b.overlay = true, true
	if r.OverlayChild() != core.Focusable(b) {
		t.Fatal("setup: stop order did not select the second tree child")
	}
	r.HandleMouse(mouseAt(3, b.rect.Y+2, tcell.Button1))
	if len(b.mouse) != 1 || len(a.mouse) != 0 {
		t.Fatal("the press did not reach the overlay selected by stop order")
	}
	trace = trace[:0]
	r.HandleMouse(mouseAt(6, 9, tcell.ButtonNone))
	if len(trace) != 2 || trace[0] != a || trace[1] != b {
		t.Fatal("release did not reach each child once in tree order")
	}
	assertReportRelease(t, "sibling", a, 0, -1, -1)
	assertReportRelease(t, "captured", b, 1, 6, 9)
}

func TestReportRegionsReopenedGridMenuDoesNotTakeOldPress(t *testing.T) {
	for _, closeBy := range []string{"escape", "dismiss-overlay"} {
		t.Run(closeBy, func(t *testing.T) {
			grid := controls.NewDataGrid()
			rows := make([][]string, 12)
			for i := range rows {
				rows[i] = []string{fmt.Sprintf("a%02d", i), fmt.Sprintf("b%02d", i)}
			}
			grid.SetData([]string{"A", "B"}, rows)
			grid.SetCellCursor(true)
			builds := 0
			grid.OnMenuItems = func() []controls.MenuItem {
				builds++
				return []controls.MenuItem{{Label: "Count", Action: func() {}}}
			}
			node := &ReportNode{Child: grid}
			r := NewReportRegions(node, ReportStop[int]{Node: node})
			r.SetBounds(0, 0, 60, 20)
			r.Focus(true)
			screen := tuikittest.NewScreen(60, 20)
			menuKey := tuikittest.Key(tcell.KeyMenu)
			r.HandleKey(menuKey)
			r.Draw(screen)
			x, y, ok := screen.Find("Count")
			if !grid.OverlayActive() || builds != 1 || !ok {
				t.Fatal("setup: the context-menu key did not open and paint the menu")
			}
			r.HandleMouse(mouseAt(x, y, tcell.Button2))
			if closeBy == "escape" {
				r.HandleKey(tuikittest.Key(tcell.KeyEscape))
			} else {
				grid.DismissOverlay()
			}
			if grid.OverlayActive() {
				t.Fatal("setup: the menu did not close")
			}
			r.HandleKey(menuKey)
			if !grid.OverlayActive() || builds != 2 {
				t.Fatal("the context-menu key did not reopen the menu")
			}
			screen = tuikittest.NewScreen(60, 20)
			r.Draw(screen)
			cx, cy, ok := screen.Find("b11")
			if !ok || strings.Contains(screen.Row(cy), "Count") {
				t.Fatal("setup: no painted data cell outside the menu")
			}
			r.HandleMouse(mouseAt(cx, cy, tcell.Button2))
			if !grid.OverlayActive() || builds != 2 {
				t.Fatalf("the old press resend reached the reopened menu: open=%t builds=%d",
					grid.OverlayActive(), builds)
			}
			r.HandleMouse(mouseAt(cx, cy, tcell.ButtonNone))
		})
	}
}
