package core

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestMouseEventName(t *testing.T) {
	for _, tc := range []struct {
		b    tcell.ButtonMask
		m    tcell.ModMask
		want string
	}{
		{tcell.ButtonNone, tcell.ModNone, "Release"},
		{tcell.Button1, tcell.ModNone, "Button1"},
		{tcell.Button1, tcell.ModShift, "Shift+Button1"},
		{tcell.Button1, tcell.ModCtrl | tcell.ModShift, "Ctrl+Shift+Button1"},
		{tcell.Button2, tcell.ModAlt, "Alt+Button2"},
		{tcell.Button3, tcell.ModMeta, "Meta+Button3"},
		{tcell.Button4, tcell.ModNone, "Button"},
		{tcell.WheelUp, tcell.ModNone, "WheelUp"},
		{tcell.WheelDown, tcell.ModCtrl, "Ctrl+WheelDown"},
		{tcell.WheelLeft, tcell.ModNone, "WheelLeft"},
		{tcell.WheelRight, tcell.ModNone, "WheelRight"},
		{tcell.Button1 | tcell.WheelUp, tcell.ModNone, "WheelUp"},
		{tcell.Button1 | tcell.Button3, tcell.ModNone, "Button1"},
	} {
		if got := MouseEventName(tcell.NewEventMouse(0, 0, tc.b, tc.m)); got != tc.want {
			t.Errorf("MouseEventName(%v, %v) = %q, want %q", tc.b, tc.m, got, tc.want)
		}
	}
}

func TestReleaseNowhere(t *testing.T) {
	ev := tcell.NewEventMouse(7, 4, tcell.Button1, tcell.ModShift|tcell.ModCtrl)
	r := ReleaseNowhere(ev)
	if x, y := r.Position(); x != -1 || y != -1 {
		t.Errorf("position = (%d, %d), want (-1, -1)", x, y)
	}
	if r.Buttons() != tcell.ButtonNone {
		t.Errorf("buttons = %v, want ButtonNone", r.Buttons())
	}
	if r.Modifiers() != ev.Modifiers() {
		t.Errorf("modifiers = %v, want %v", r.Modifiers(), ev.Modifiers())
	}
}

type releaseChild struct {
	open    bool
	handled bool
	events  []*tcell.EventMouse
	onMouse func()
}

func (c *releaseChild) OverlayActive() bool { return c.open }
func (c *releaseChild) HandleMouse(ev *tcell.EventMouse) bool {
	c.events = append(c.events, ev)
	if c.onMouse != nil {
		c.onMouse()
	}
	return c.handled
}

func TestReleaseMouseKeepsPopupOwnershipThroughoutDelivery(t *testing.T) {
	first := &releaseChild{open: true, handled: true}
	second := &releaseChild{open: true}
	last := &releaseChild{}
	first.onMouse = func() { first.open = false }
	ev := tcell.NewEventMouse(17, 8, tcell.ButtonNone, tcell.ModCtrl|tcell.ModShift)
	if !ReleaseMouse(ev, nil, first, second, last) {
		t.Fatal("handled popup release was lost")
	}
	if len(first.events) != 1 || first.events[0] != ev {
		t.Fatal("the highest-priority popup did not receive the original event")
	}
	for _, sibling := range []*releaseChild{second, last} {
		if len(sibling.events) != 1 {
			t.Fatal("a handled event prevented a sibling's latch reset")
		}
		got := sibling.events[0]
		if x, y := got.Position(); x != -1 || y != -1 {
			t.Fatalf("sibling received popup position (%d, %d)", x, y)
		}
		if got.Buttons() != tcell.ButtonNone || got.Modifiers() != ev.Modifiers() {
			t.Fatal("sibling reset changed the release buttons or modifiers")
		}
	}
}

func TestReleaseMouseSnapshotsOverlayBeforeSiblingCallbacks(t *testing.T) {
	popup := &releaseChild{open: true}
	sibling := &releaseChild{onMouse: func() { popup.open = false }}
	ev := tcell.NewEventMouse(9, 3, tcell.ButtonNone, 0)
	if ReleaseMouse(ev, sibling, popup) {
		t.Fatal("unhandled releases were reported as handled")
	}
	if len(popup.events) != 1 || popup.events[0] != ev {
		t.Fatal("an earlier child changed the snapshotted release owner")
	}
	if x, _ := sibling.events[0].Position(); x != -1 {
		t.Fatal("a child beneath a later popup received the real position")
	}
}

func TestReleaseMouseWithoutPopupPreservesHoverAndPressOwnership(t *testing.T) {
	a, b := &releaseChild{}, &releaseChild{handled: true}
	for _, button := range []tcell.ButtonMask{tcell.Button1, tcell.Button2, tcell.WheelDown} {
		if ReleaseMouse(tcell.NewEventMouse(3, 5, button, 0), a, b) {
			t.Fatal("release routing claimed a press or wheel event")
		}
	}
	if len(a.events) != 0 || len(b.events) != 0 {
		t.Fatal("release routing delivered a press or wheel event")
	}
	ev := tcell.NewEventMouse(3, 5, tcell.ButtonNone, 0)
	if !ReleaseMouse(ev, a, b) {
		t.Fatal("a later child's handled result was lost")
	}
	for _, child := range []*releaseChild{a, b} {
		if len(child.events) != 1 || child.events[0] != ev {
			t.Fatal("ordinary hover was not delivered unchanged to every child")
		}
	}
}
