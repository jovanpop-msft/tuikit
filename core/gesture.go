package core

import "github.com/gdamore/tcell/v3"

// Gesture records which zone of a host widget claimed the Button1 press being
// held (ArmButton opts into another button), so every event until the release goes back to that zone instead of
// being hit-tested again. tcell's all-motion tracking resends the held button
// on every motion, and positional routing hands a drag to whatever it drifts
// over: a text selection crossing a splitter resizes the panes, and a release
// over another child leaves the claiming one latched.
//
// The zero value holds no gesture. A host keeps one per router and calls, in
// HandleMouse:
//
//   - Release on ButtonNone, beside forwarding the release to every
//     latch-bearing child wherever the pointer is;
//   - Route ahead of any bounds check or hit-testing, so a drag that left the
//     host's rect still reaches its owner;
//   - Arm at every branch that consumed the press.
//
// Z is the host's own zone type; a zone that acted on the press (a toolbar
// cell, a tab) is still armed, and its route case does nothing, so no other
// zone sees the repeats.
type Gesture[Z comparable] struct {
	zone      Z
	button    tcell.ButtonMask
	held      bool
	cancelled bool
}

// Arm claims the gesture for z when ev is a Button1 press. Anything else (a
// right-click, a wheel tick) claims nothing, so the caller may arm on every
// branch that consumed an event without checking the button. A cancelled
// gesture cannot be rearmed before Release.
func (g *Gesture[Z]) Arm(ev *tcell.EventMouse, z Z) {
	g.ArmButton(ev, z, tcell.Button1)
}

// ArmButton is Arm for an explicitly chosen physical button mask.
// Wheel events and ButtonNone cannot claim a gesture.
func (g *Gesture[Z]) ArmButton(ev *tcell.EventMouse, z Z, button tcell.ButtonMask) {
	const wheels = tcell.WheelUp | tcell.WheelDown | tcell.WheelLeft | tcell.WheelRight
	if button != tcell.ButtonNone && button&wheels == 0 && ev.Buttons() == button && !g.cancelled {
		g.zone, g.button, g.held = z, button, true
	}
}

// Owner returns the original zone and whether a gesture is held, including
// a cancelled gesture still awaiting Release.
func (g *Gesture[Z]) Owner() (Z, bool) { return g.zone, g.held }

// Cancel retires a held gesture without transferring it before Release.
// Only the first cancellation returns its owner and true. The caller decides
// whether to release that child now or when the physical release arrives.
func (g *Gesture[Z]) Cancel() (Z, bool) {
	if g.held && !g.cancelled {
		g.cancelled = true
		return g.zone, true
	}
	var zero Z
	return zero, false
}

// Cancelled reports a retired gesture still awaiting Release.
func (g *Gesture[Z]) Cancelled() bool { return g.cancelled }

// Release ends the gesture.
func (g *Gesture[Z]) Release() { *g = Gesture[Z]{} }

// Route delivers a mid-gesture event: the captured button goes to route with the
// owning zone (a host passes its routeDrag method value), and anything else (a
// wheel tick) is swallowed, since it is not part of the gesture and routing it
// by position would scroll whatever the pointer drifted over. It reports
// whether a gesture is held, in which case the event is consumed; false means
// the caller routes it by position. The release must be handled (Release)
// before Route sees it.
// Cancelled gestures consume every event without calling route.
func (g *Gesture[Z]) Route(ev *tcell.EventMouse, route func(*tcell.EventMouse, Z)) bool {
	if !g.held {
		return false
	}
	if ev.Buttons() == g.button && !g.cancelled {
		route(ev, g.zone)
	}
	return true
}
