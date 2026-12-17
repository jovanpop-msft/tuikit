package dialogs

import (
	"testing"

	"github.com/gdamore/tcell/v3"
)

// latchedControl stands in for any control a dialog hands FieldGesture (IN7:
// it held only an InputField, so a ListBox or Editor in a dialog had no
// protection from a drag wandering onto another control).
type latchedControl struct {
	events    []tcell.ButtonMask
	cancelled bool
	cancels   int
	onMouse   func(*tcell.EventMouse)
}

func (c *latchedControl) HandleMouse(ev *tcell.EventMouse) bool {
	c.events = append(c.events, ev.Buttons())
	if c.onMouse != nil {
		c.onMouse(ev)
	}
	return true
}

func (c *latchedControl) CancelMouseDrag() {
	c.cancelled = true
	c.cancels++
}

func TestFieldGestureHoldsAnyMouseHandler(t *testing.T) {
	var g FieldGesture
	c := &latchedControl{}
	g.Claim(c, tcell.NewEventMouse(1, 1, tcell.Button1, tcell.ModNone))
	if !g.Replay(tcell.NewEventMouse(30, 9, tcell.Button1, tcell.ModNone)) {
		t.Fatal("a held drag's resend was not replayed to the control that claimed it")
	}
	g.Release(tcell.NewEventMouse(30, 9, tcell.ButtonNone, tcell.ModNone))
	if want := []tcell.ButtonMask{tcell.Button1, tcell.Button1, tcell.ButtonNone}; len(c.events) != 3 ||
		c.events[0] != want[0] || c.events[1] != want[1] || c.events[2] != want[2] {
		t.Fatalf("control saw %v, want %v", c.events, want)
	}
	if g.Field() != nil {
		t.Fatal("the gesture is still held after the release")
	}

	g.Claim(c, tcell.NewEventMouse(1, 1, tcell.Button1, tcell.ModNone))
	g.Clear()
	if !c.cancelled || g.Field() != nil {
		t.Fatalf("Clear: cancelled = %v, held = %v; want the control's latch dropped and nothing held", c.cancelled, g.Field() != nil)
	}
}

func TestFieldGestureCancellationKeepsOriginalRelease(t *testing.T) {
	for _, callback := range []bool{false, true} {
		name := "after press"
		if callback {
			name = "inside press callback"
		}
		t.Run(name, func(t *testing.T) {
			var g FieldGesture
			original, replacement := &latchedControl{}, &latchedControl{}
			if callback {
				original.onMouse = func(ev *tcell.EventMouse) {
					if ev.Buttons() == tcell.Button1 {
						g.Cancel()
					}
				}
			}
			press := tcell.NewEventMouse(1, 1, tcell.Button1, 0)
			g.Claim(original, press)
			g.Cancel()
			if original.cancels != 1 {
				t.Fatalf("original cancelled %d times, want once", original.cancels)
			}
			g.Claim(replacement, press)
			for _, b := range []tcell.ButtonMask{tcell.Button1, tcell.WheelDown, tcell.Button2} {
				if !g.Replay(tcell.NewEventMouse(30, 9, b, 0)) {
					t.Fatal("retired input was not consumed")
				}
			}
			if len(original.events) != 1 || len(replacement.events) != 0 || g.Field() != original {
				t.Fatal("retirement replayed input or transferred its original owner")
			}
			g.Release(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
			if len(original.events) != 2 || original.events[1] != tcell.ButtonNone || g.Field() != nil {
				t.Fatal("physical release did not reach the original field")
			}
			g.Claim(replacement, press)
			if len(replacement.events) != 1 {
				t.Fatal("the first fresh press after release was refused")
			}
			g.Clear()
			g.Claim(original, press)
			if len(original.events) != 3 {
				t.Fatal("Clear must admit a new showing without an old physical release")
			}
		})
	}
}
