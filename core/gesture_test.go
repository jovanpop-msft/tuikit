package core

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

func TestGestureArmsOnlyOnButton1(t *testing.T) {
	var g Gesture[int]
	for _, b := range []tcell.ButtonMask{tcell.Button2, tcell.WheelDown, tcell.ButtonNone} {
		g.Arm(tcell.NewEventMouse(0, 0, b, tcell.ModNone), 3)
		if _, held := g.Owner(); held {
			t.Fatalf("Arm on buttons %v claimed the gesture", b)
		}
	}
	g.Arm(tcell.NewEventMouse(0, 0, tcell.Button1, tcell.ModNone), 3)
	if z, held := g.Owner(); !held || z != 3 {
		t.Fatalf("Owner() = %d, %v after a Button1 Arm, want 3, true", z, held)
	}
	g.Release()
	if _, held := g.Owner(); held {
		t.Fatal("Release left the gesture held")
	}
}

func TestGestureExplicitRightButtonKeepsOwnerUntilRelease(t *testing.T) {
	var g Gesture[string]
	press := tcell.NewEventMouse(2, 3, tcell.Button2, 0)
	g.ArmButton(press, "original", tcell.Button2)
	delivered := false
	if !g.Route(press, func(_ *tcell.EventMouse, owner string) {
		delivered = owner == "original"
	}) || !delivered {
		t.Fatal("explicit right-button capture did not route to its owner")
	}
	g.Cancel()
	g.ArmButton(press, "replacement", tcell.Button2)
	if owner, held := g.Owner(); !held || owner != "original" {
		t.Fatal("cancelled right-button capture transferred ownership")
	}
	if !g.Route(press, func(*tcell.EventMouse, string) {
		t.Fatal("cancelled right-button event reached a child")
	}) {
		t.Fatal("cancelled right-button event escaped capture")
	}
	g.Release()
	for _, button := range []tcell.ButtonMask{tcell.ButtonNone, tcell.WheelDown} {
		g.ArmButton(tcell.NewEventMouse(2, 3, button, 0), "invalid", button)
		if _, held := g.Owner(); held {
			t.Fatal("a release or wheel event claimed a physical-button capture")
		}
	}
}

// Route is the mid-gesture branch every host shares: a held Button1 reaches
// the owner, and a wheel tick is swallowed rather than handed back to
// positional routing.
func TestGestureRouteDeliversButton1AndSwallowsTheWheel(t *testing.T) {
	var g Gesture[string]
	var got []string
	route := func(_ *tcell.EventMouse, z string) { got = append(got, z) }

	motion := tcell.NewEventMouse(9, 9, tcell.Button1, tcell.ModNone)
	if g.Route(motion, route) {
		t.Fatal("Route consumed an event with no gesture held")
	}

	g.Arm(motion, "grid")
	if !g.Route(motion, route) {
		t.Fatal("Route did not consume a held Button1")
	}
	if !g.Route(tcell.NewEventMouse(9, 9, tcell.WheelUp, tcell.ModNone), route) {
		t.Fatal("Route did not swallow a mid-gesture wheel tick")
	}
	if len(got) != 1 || got[0] != "grid" {
		t.Fatalf("route calls = %v, want exactly [grid]", got)
	}
	g.Release()
	if g.Route(motion, route) {
		t.Fatal("Route consumed an event after Release")
	}
}

func TestGestureCancellationKeepsFirstOwnerUntilRelease(t *testing.T) {
	var g Gesture[string]
	if _, cancelled := g.Cancel(); cancelled || g.Cancelled() {
		t.Fatal("cancelling an idle gesture blocked fresh input")
	}
	press := tcell.NewEventMouse(2, 3, tcell.Button1, 0)
	g.Arm(press, "original")
	if owner, cancelled := g.Cancel(); !cancelled || owner != "original" {
		t.Fatal("first cancellation lost the captured owner")
	}
	g.Arm(press, "replacement")
	if owner, held := g.Owner(); !held || owner != "original" || !g.Cancelled() {
		t.Fatal("a cancelled gesture transferred to a replacement")
	}
	if _, cancelled := g.Cancel(); cancelled {
		t.Fatal("repeated cancellation requested a second child release")
	}
	for _, buttons := range []tcell.ButtonMask{tcell.Button1, tcell.Button2, tcell.WheelDown} {
		if !g.Route(tcell.NewEventMouse(4, 5, buttons, 0), func(*tcell.EventMouse, string) {
			t.Fatal("cancelled input reached its old owner")
		}) {
			t.Fatal("cancelled input fell through to another owner")
		}
	}
	g.Release()
	g.Arm(press, "replacement")
	if owner, held := g.Owner(); !held || owner != "replacement" || g.Cancelled() {
		t.Fatal("release did not restore fresh input")
	}
}
