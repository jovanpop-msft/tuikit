package widgets

import (
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// StateSeverity selects presentation, not an operation's outcome.
type StateSeverity uint8

const (
	StateNormal StateSeverity = iota
	StateDim
	StateWarning
	StateError
)

// StateFrame is an authoritative host snapshot. Timestamps and lifecycle flags
// never infer a message, success, failure, pause or cancellation.
type StateFrame struct {
	Text                               string
	Severity                           StateSeverity
	BusySince, LastSuccess, ReceivedAt time.Time
	Deferred, Paused, Stopped          bool
	Animate, AnimateAge                bool
}

type StateAlignment uint8

const (
	StateAlignLeft StateAlignment = iota
	StateAlignCenter
	StateAlignRight
)

// StateOptions supplies presentation and a pure UI-memory snapshot.
// Frame, when set, overrides State and is read once per presentation query.
// Clock defaults to now.
type StateOptions struct {
	// State is the value snapshot used when Frame is nil.
	State       StateFrame
	Frame       func() StateFrame
	Clock       func() time.Time
	Style       func(StateFrame) tcell.Style
	Spinner     Spinner
	Alignment   StateAlignment
	Wrap        bool
	Bottom      bool
	ShowElapsed bool
}

// StateRegion is passive presentation, like Spinner: it owns no input, worker
// or timer. A host can retain it or construct a value for each draw. The host
// paints the background and owns animation subscriptions and operation lifetime.
type StateRegion struct {
	StateOptions
	Rect   core.Rect
	Hidden bool
}

func (r *StateRegion) SetBounds(x, y, w, h int) {
	r.Rect = core.Rect{X: x, Y: y, W: w, H: h}
}

func (r StateRegion) Bounds() core.Rect { return r.Rect }

func (r *StateRegion) SetVisible(visible bool) { r.Hidden = !visible }

func (r StateRegion) visible() bool {
	return !r.Hidden && r.Rect.W > 0 && r.Rect.H > 0
}

func (r StateRegion) frame() StateFrame {
	if r.Frame != nil {
		return r.Frame()
	}
	return r.State
}

// AnimationWanted reports interest only; it never schedules a redraw.
func (r StateRegion) AnimationWanted() bool {
	if !r.visible() {
		return false
	}
	frame := r.frame()
	return frame.Animate || frame.AnimateAge
}

// PreferredWidth measures passive header/row content without changing bounds.
func (r StateRegion) PreferredWidth(maxWidth int) int {
	if r.Hidden || maxWidth <= 0 {
		return 0
	}
	text, prefix := r.text(r.frame(), maxWidth)
	return min(maxWidth, core.DisplayWidth(prefix+text))
}

func (r StateRegion) text(frame StateFrame, width int) (text, prefix string) {
	text = frame.Text
	if frame.Animate || r.ShowElapsed {
		var now time.Time
		if r.Clock != nil {
			now = r.Clock()
		} else {
			now = time.Now()
		}
		elapsed := time.Duration(0)
		validStart := !frame.BusySince.IsZero() && !frame.BusySince.After(now)
		if validStart {
			elapsed = now.Sub(frame.BusySince)
		}
		if r.ShowElapsed && validStart {
			text += " (" + elapsed.Truncate(time.Second).String() + ")"
		}
		if frame.Animate {
			spinner := r.Spinner
			if len(spinner.Frames) == 0 {
				spinner = SpinnerBraille
			}
			prefix = core.PadRight(spinner.Frame(elapsed), spinner.Width())
			if r.Wrap || width > spinner.Width() {
				prefix += " "
			}
		}
	}
	return
}

func (r StateRegion) Draw(s tcell.Screen) {
	if !r.visible() {
		return
	}
	frame := r.frame()
	style := DialogStateStyle(frame)
	if r.Style != nil {
		style = r.Style(frame)
	}
	text, prefix := r.text(frame, r.Rect.W)
	lines := []string{core.Truncate(prefix+core.Truncate(text, max(0, r.Rect.W-core.DisplayWidth(prefix))), r.Rect.W)}
	if r.Wrap {
		lines = core.WrapTextLimit(prefix+text, r.Rect.W, r.Rect.H)
	}
	y := r.Rect.Y
	if r.Bottom {
		y += r.Rect.H - len(lines)
	}
	clip := core.NewClipScreen(s)
	clip.SetClip(r.Rect)
	for i, line := range lines {
		x := r.Rect.X
		spare := max(0, r.Rect.W-core.DisplayWidth(line))
		switch r.Alignment {
		case StateAlignCenter:
			x += spare / 2
		case StateAlignRight:
			x += spare
		}
		core.DrawTextClipped(clip, x, y+i, r.Rect.W-(x-r.Rect.X), style, line)
	}
}

// DialogStateStyle resolves severity against the live dialog palette.
func DialogStateStyle(frame StateFrame) tcell.Style {
	switch frame.Severity {
	case StateDim:
		return theme.StyleDialogDim()
	case StateWarning:
		return theme.StyleDialogWarning()
	case StateError:
		return theme.StyleDialogError()
	default:
		return theme.StyleDialog()
	}
}

// PanelStateStyle resolves severity against the live panel palette.
func PanelStateStyle(frame StateFrame) tcell.Style {
	style, pal := theme.StylePanel(), theme.Active()
	switch frame.Severity {
	case StateDim:
		return style.Foreground(pal.TextDim)
	case StateWarning:
		return style.Foreground(pal.Warning)
	case StateError:
		return style.Foreground(pal.Error)
	default:
		return style
	}
}
