package controls

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

type captureEvent struct {
	button  tcell.ButtonMask
	x, y    int
	overlay bool
}

// capturePage is a page whose overlay state and press answers a test controls.
// next, when set, answers the next non-release event once.
type capturePage struct {
	rect    core.Rect
	open    bool
	log     []captureEvent
	cancels int
	next    func(ev *tcell.EventMouse) bool
}

func (p *capturePage) Bounds() core.Rect             { return p.rect }
func (p *capturePage) SetBounds(x, y, w, h int)      { p.rect = core.Rect{X: x, Y: y, W: w, H: h} }
func (p *capturePage) Draw(tcell.Screen)             {}
func (p *capturePage) DrawOverlay(tcell.Screen)      {}
func (p *capturePage) OverlayActive() bool           { return p.open }
func (p *capturePage) CancelMouseDrag()              { p.cancels++ }
func (p *capturePage) mark() int                     { return len(p.log) }
func (p *capturePage) since(mark int) []captureEvent { return p.log[mark:] }

func (p *capturePage) HandleMouse(ev *tcell.EventMouse) bool {
	x, y := ev.Position()
	p.log = append(p.log, captureEvent{ev.Buttons(), x, y, p.open})
	if ev.Buttons() == tcell.ButtonNone {
		return false
	}
	if next := p.next; next != nil {
		p.next = nil
		return next(ev)
	}
	return p.open || p.rect.Contains(x, y)
}

func presses(events []captureEvent) []captureEvent {
	var out []captureEvent
	for _, ev := range events {
		if ev.button != tcell.ButtonNone {
			out = append(out, ev)
		}
	}
	return out
}

func releases(events []captureEvent) []captureEvent {
	var out []captureEvent
	for _, ev := range events {
		if ev.button == tcell.ButtonNone {
			out = append(out, ev)
		}
	}
	return out
}

// assertNeutralRelease checks one physical release delivered at (-1,-1).
func assertNeutralRelease(t *testing.T, name string, events []captureEvent) {
	t.Helper()
	got := releases(events)
	if len(got) != 1 || got[0].x != -1 || got[0].y != -1 {
		t.Fatalf("%s: physical release = %+v, want exactly one at (-1,-1)", name, got)
	}
}

func capturePageGroup(pages ...*capturePage) (*TabGroup, core.Rect) {
	tabs := make([]TabPage, len(pages))
	for i, page := range pages {
		tabs[i] = TabPage{Label: string(rune('A' + i)), Content: page}
	}
	group := NewTabGroupWithPages(tabs, nil)
	group.SetBounds(0, 0, 60, 16)
	group.Focus(true)
	return group, group.Rects().Content
}

func releaseNowhere() *tcell.EventMouse { return tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0) }

func TestTabGroupOverlayDeclinedDismissalWithFreshDoesNotRoute(t *testing.T) {
	a := &capturePage{open: true}
	group, r := capturePageGroup(a)
	a.next = func(*tcell.EventMouse) bool { a.open = false; return false }
	if group.HandleMouseWithFresh(tuikittest.Press(r.X+2, r.Y+1), true) {
		t.Fatal("a declined dismissal was claimed")
	}
	if got := presses(a.log); len(got) != 1 || !got[0].overlay {
		t.Fatalf("offer deliveries = %+v, want one overlay offer and no ordinary press", got)
	}
	if group.MouseCaptured() {
		t.Fatal("a declined dismissal left a capture")
	}
	mark := a.mark()
	group.HandleMouseWithFresh(tuikittest.Press(r.X+4, r.Y+3), false)
	if len(a.since(mark)) != 0 {
		t.Fatal("a non-fresh press after the declined dismissal reached the child")
	}
}

func TestTabGroupNonFreshPressWithoutOverlayOrCaptureStartsNothing(t *testing.T) {
	a := &capturePage{}
	group, r := capturePageGroup(a)
	group.HandleMouseWithFresh(tuikittest.Press(r.X+2, r.Y+1), false)
	if len(a.log) != 0 || group.MouseCaptured() {
		t.Fatal("a non-fresh press started an ordinary press")
	}
}

func TestTabGroupOpenOverlayConsumesNonFreshPressWithoutOffer(t *testing.T) {
	a := &capturePage{open: true}
	group, r := capturePageGroup(a)
	if !group.HandleMouseWithFresh(tuikittest.Press(r.X+2, r.Y+1), false) {
		t.Fatal("a non-fresh press over an open overlay was not consumed")
	}
	if len(a.log) != 0 || group.MouseCaptured() {
		t.Fatalf("non-fresh press was offered (%+v) or captured", a.log)
	}
}

func TestTabGroupStandaloneDeclinedDismissalRoutesOnceInSameCall(t *testing.T) {
	a := &capturePage{open: true}
	group, r := capturePageGroup(a)
	a.next = func(*tcell.EventMouse) bool { a.open = false; return false }
	if !group.HandleMouse(tuikittest.Press(r.X+2, r.Y+1)) {
		t.Fatal("the ordinary content press was not handled")
	}
	got := presses(a.log)
	if len(got) != 2 || !got[0].overlay || got[1].overlay {
		t.Fatalf("deliveries = %+v, want one overlay offer then one ordinary press", got)
	}
	group.HandleMouse(releaseNowhere())
}

func TestTabGroupCallbackResetWinsOverOverlayOffer(t *testing.T) {
	for _, result := range []bool{true, false} {
		t.Run(map[bool]string{true: "handled", false: "declined"}[result], func(t *testing.T) {
			a := &capturePage{open: true}
			group, r := capturePageGroup(a)
			a.next = func(*tcell.EventMouse) bool {
				group.CancelMouseDrag()
				a.open = false
				return result
			}
			if !group.HandleMouse(tuikittest.Press(r.X+2, r.Y+1)) {
				t.Fatal("a reset offer was not consumed")
			}
			if got := presses(a.log); len(got) != 1 || group.MouseCaptured() {
				t.Fatalf("reset offer routed again (%+v) or restored the capture", got)
			}
			mark := a.mark()
			if !group.HandleMouse(tuikittest.Press(r.X+5, r.Y+4)) {
				t.Fatal("a fresh press after the reset was not handled")
			}
			got := presses(a.since(mark))
			if len(got) != 1 || got[0].overlay || got[0].y != r.Y+4 || !group.MouseCaptured() {
				t.Fatalf("fresh press after reset = %+v, captured=%t; want ordinary dispatch",
					got, group.MouseCaptured())
			}
		})
	}
}

func TestTabGroupCallbackRetirementOfClaimedOverlayOffer(t *testing.T) {
	for _, change := range []string{"set-pages", "cancel-page-input", "shared-same-child"} {
		t.Run(change, func(t *testing.T) {
			a := &capturePage{open: true}
			replacement := &capturePage{}
			var group *TabGroup
			var r core.Rect
			if change == "shared-same-child" {
				group = NewTabGroupWithPages([]TabPage{{Label: "Shared"}}, nil)
				group.SetSharedContent(a)
				group.SetBounds(0, 0, 60, 16)
				r = group.Rects().Content
			} else {
				group, r = capturePageGroup(a)
			}
			a.next = func(*tcell.EventMouse) bool {
				switch change {
				case "set-pages":
					group.SetPages([]TabPage{{Label: "New", Content: replacement}})
				case "cancel-page-input":
					group.CancelPageInput(0)
				case "shared-same-child":
					group.SetSharedContent(a)
				}
				return true
			}
			if !group.HandleMouse(tuikittest.Press(r.X+2, r.Y+1)) {
				t.Fatal("the claimed offer was not consumed")
			}
			markA, markR := a.mark(), replacement.mark()
			group.HandleMouse(tuikittest.Press(r.X+3, r.Y+2))
			group.HandleMouse(tcell.NewEventMouse(r.X+3, r.Y+2, tcell.WheelDown, 0))
			if len(a.since(markA)) != 0 || len(replacement.since(markR)) != 0 {
				t.Fatal("held input was delivered after retirement")
			}
			group.HandleMouse(tuikittest.Release(r.X+3, r.Y+2))
			assertNeutralRelease(t, "original", a.since(markA))
			if change == "set-pages" {
				assertNeutralRelease(t, "replacement", replacement.since(markR))
			}
			current := a
			if change == "set-pages" {
				current = replacement
			}
			mark := current.mark()
			if !group.HandleMouse(tuikittest.Press(r.X+2, r.Y+1)) || len(presses(current.since(mark))) != 1 {
				t.Fatal("fresh input did not resume after the physical release")
			}
		})
	}
}

func TestTabGroupCallbackReplacementAfterDeclineDoesNotRoute(t *testing.T) {
	for _, open := range []bool{true, false} {
		t.Run(map[bool]string{true: "replacement-overlay", false: "no-overlay"}[open], func(t *testing.T) {
			a := &capturePage{open: true}
			replacement := &capturePage{open: open}
			group, r := capturePageGroup(a)
			a.next = func(*tcell.EventMouse) bool {
				group.SetPages([]TabPage{{Label: "New", Content: replacement}})
				a.open = false
				return false
			}
			if !group.HandleMouse(tuikittest.Press(r.X+2, r.Y+1)) {
				t.Fatal("the cancelled offer was not consumed")
			}
			if len(presses(replacement.log)) != 0 || len(presses(a.log)) != 1 {
				t.Fatal("the cancelled offer was routed again")
			}
			markA, markR := a.mark(), replacement.mark()
			group.HandleMouse(tuikittest.Press(r.X+3, r.Y+2))
			group.HandleMouse(tcell.NewEventMouse(r.X+3, r.Y+2, tcell.WheelDown, 0))
			if len(replacement.since(markR)) != 0 || len(a.since(markA)) != 0 {
				t.Fatal("held input reached a child after retirement")
			}
			group.HandleMouse(tuikittest.Release(r.X+3, r.Y+2))
			assertNeutralRelease(t, "replacement", replacement.since(markR))
			assertNeutralRelease(t, "original", a.since(markA))
		})
	}
}

func TestTabGroupResetKeepsOlderRetiredPageAcrossOverlayRetirement(t *testing.T) {
	a, b, c := &capturePage{}, &capturePage{}, &capturePage{}
	group := NewTabGroupWithPages([]TabPage{{Label: "A", Content: a}, {Label: "B"}}, nil)
	group.SetSharedContent(b)
	group.SetBounds(0, 0, 60, 16)
	group.Focus(true)
	r := group.Rects().Content
	group.HandleMouse(tuikittest.Press(r.X+2, r.Y+1))
	if !group.MouseCaptured() {
		t.Fatal("fixture did not establish an ordinary capture on A")
	}
	group.CancelMouseDrag()
	group.SetActiveIndex(1)
	b.open = true
	if !group.HandleMouse(tuikittest.Press(r.X+2, r.Y+1)) || !group.MouseCaptured() {
		t.Fatal("fixture did not establish an overlay capture on B")
	}
	group.SetSharedContent(c)
	marks := []int{a.mark(), b.mark(), c.mark()}
	group.HandleMouse(tuikittest.Release(r.X+2, r.Y+1))
	for i, page := range []*capturePage{a, b, c} {
		assertNeutralRelease(t, string(rune('A'+i)), page.since(marks[i]))
	}
}

func TestTabGroupOverlayCaptureDeliversWheelToUnchangedOverlay(t *testing.T) {
	for _, button := range []tcell.ButtonMask{tcell.Button1, tcell.Button2} {
		t.Run(core.MouseEventName(tcell.NewEventMouse(0, 0, button, 0)), func(t *testing.T) {
			a := &capturePage{open: true}
			group, r := capturePageGroup(a)
			if !group.HandleMouse(tcell.NewEventMouse(r.X+2, r.Y+1, button, 0)) || !group.MouseCaptured() {
				t.Fatal("the overlay press was not captured")
			}
			mark := a.mark()
			if !group.HandleMouse(tcell.NewEventMouse(r.X+2, r.Y+1, tcell.WheelDown, 0)) {
				t.Fatal("the wheel event was not consumed")
			}
			got := a.since(mark)
			if len(got) != 1 || got[0].button != tcell.WheelDown || !got[0].overlay {
				t.Fatalf("wheel deliveries = %+v, want one to the open overlay", got)
			}
			group.HandleMouse(tuikittest.Release(r.X+2, r.Y+1))
			if group.MouseCaptured() {
				t.Fatal("release did not end the capture")
			}
		})
	}
}

func TestTabGroupValueViewerSelectsWithNonFreshResend(t *testing.T) {
	grid := NewDataGrid()
	grid.SetData([]string{"Name"}, [][]string{{"one"}})
	group := NewTabGroupWithPages([]TabPage{{Label: "Grid", Content: grid}}, nil)
	group.SetBounds(0, 0, 80, 24)
	group.Focus(true)
	grid.ShowText("Value", strings.Repeat("lorem ipsum dolor sit amet ", 10))
	screen := tuikittest.NewScreen(80, 24)
	group.Draw(screen)
	x, y, ok := screen.Find("lorem ipsum")
	if !ok {
		t.Fatal("setup: the value viewer text was not drawn")
	}
	group.HandleMouseWithFresh(tuikittest.Press(x, y), true)
	if grid.HasSelection() {
		t.Fatal("the press selected text before any drag")
	}
	group.HandleMouseWithFresh(tuikittest.Press(x+len("lorem ipsum"), y), false)
	if got := grid.SelectedText(); got != "lorem ipsum" {
		t.Fatalf("selection = %q, want %q", got, "lorem ipsum")
	}
	group.HandleMouseWithFresh(tuikittest.Release(x+len("lorem ipsum"), y), false)
}
