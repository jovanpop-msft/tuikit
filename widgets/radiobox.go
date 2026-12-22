package widgets

import (
	"slices"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// RadioBox is a single-select group of mutually exclusive options, navigated
// as one focusable unit — Up/Down move a cursor over the options, Space chooses
// the one under it and a click on any option chooses it directly. The arrows
// choose nothing: a Form steps through its rows with the same keys, and passing
// a group must not change it.
type RadioBox struct {
	rect     core.Rect
	label    string
	options  []string
	selected int
	// cursor is the option Space would choose. It starts on the selection at each
	// focus and follows it whenever the selection is set.
	cursor   int
	focused  bool
	disabled bool

	// offOptions marks single options greyed out (SetOptionEnabled), indexed
	// like options; nil means none.
	offOptions []bool

	// press separates a fresh Button1 press from a resent hold: the selection is
	// a single pick at press time, not reassigned to whatever option the pointer
	// drifts over.
	press core.PressLatch

	// OnChange fires after Space, Enter or a click moves the selection, with the new
	// index. SetSelected never fires it, and neither does a click on the option
	// already selected.
	OnChange func(i int)
}

// NewRadioBox creates a RadioBox with the given options. Selection starts at
// index 0.
func NewRadioBox(label string, options []string) *RadioBox {
	return new(RadioBox{label: label, options: options})
}

// Label returns the caption the radio group was created with, unpadded —
// Radio labels are drawn on their own line, so nothing pads them.
func (r *RadioBox) Label() string { return r.label }

// SetOptions replaces the option snapshot, silently selecting the first option
// and clearing per-option gates. Group enablement, focus and held input remain.
func (r *RadioBox) SetOptions(options []string) {
	r.options = slices.Clone(options)
	r.selected, r.cursor = 0, 0
	r.offOptions = nil
}

func (r *RadioBox) SetBounds(x, y int) { r.rect.X, r.rect.Y = x, y }

// Bounds returns the drawn group: the label row (if any) and one row per
// option, as wide as the widest option.
func (r *RadioBox) Bounds() core.Rect {
	return core.Rect{X: r.rect.X, Y: r.rect.Y, W: r.Width(), H: r.Height()}
}

// Focus sets the keyboard focus. Gaining it puts the cursor on the selection;
// repeating it (a row's Draw does, every frame) leaves the cursor alone.
func (r *RadioBox) Focus(v bool) {
	if v && !r.focused {
		r.cursor = r.selected
	}
	r.focused = v
}
func (r *RadioBox) Focused() bool { return r.focused }

// SetEnabled toggles whether the selection can be moved. A disabled group draws
// greyed and refuses keys and clicks, keeping its focus-ring place (see
// CheckBox.SetEnabled). SetSelected still works, so a page can pin the group to
// the one option the server accepts, then switch it off.
func (r *RadioBox) SetEnabled(v bool) { r.disabled = !v }

// Enabled reports whether the selection can be moved.
func (r *RadioBox) Enabled() bool { return !r.disabled }

// SetOptionEnabled greys out (or restores) one option while the rest of the
// group stays live: Up/Down step over it and a click on it is refused. Like
// SetEnabled it never moves the selection — a host that greys the selected
// option decides where it goes, and says why.
func (r *RadioBox) SetOptionEnabled(i int, v bool) {
	if i < 0 || i >= len(r.options) {
		return
	}
	if r.offOptions == nil {
		if v {
			return
		}
		r.offOptions = make([]bool, len(r.options))
	}
	r.offOptions[i] = !v
}

// OptionEnabled reports whether option i can be picked, the group's own
// SetEnabled aside.
func (r *RadioBox) OptionEnabled(i int) bool {
	return i >= 0 && i < len(r.options) && (r.offOptions == nil || !r.offOptions[i])
}

// Selected returns the chosen option's index, wherever the cursor is.
func (r *RadioBox) Selected() int { return r.selected }

// SetSelected chooses option i silently, taking the cursor with it. An index out
// of range is ignored.
func (r *RadioBox) SetSelected(i int) {
	if i >= 0 && i < len(r.options) {
		r.selected, r.cursor = i, i
	}
}

// Height returns the number of rows this widget occupies: the label row
// (if any) plus one row per option.
func (r *RadioBox) Height() int {
	h := len(r.options)
	if r.label != "" {
		h++
	}
	return h
}

// Width returns the display width of the widest option row.
func (r *RadioBox) Width() int {
	w := 0
	for _, opt := range r.options {
		if ow := core.DisplayWidth(opt) + 4; ow > w { // "(o) " + label
			w = ow
		}
	}
	return w
}

func (r *RadioBox) optionsY() int {
	if r.label != "" {
		return r.rect.Y + 1
	}
	return r.rect.Y
}

// Draw renders the group label (if any) and each option row: the mark on the
// chosen option, the focus colours on the one under the cursor.
func (r *RadioBox) Draw(s tcell.Screen) {
	p := theme.Active()
	if r.label != "" {
		drawLabel(s, r.rect.X, r.rect.Y, r.label, p)
	}
	base := theme.StyleDialog()
	activeStyle, activeLabel := theme.StyleControlFocusMark(), theme.StyleControlFocusLabel()
	if r.disabled {
		base, activeStyle, activeLabel = theme.StyleControlDisabled(), theme.StyleControlDisabled(), theme.StyleControlDisabled()
	}
	for i, opt := range r.options {
		st, label := base, base
		if r.focused && i == r.cursor {
			st, label = activeStyle, activeLabel
		} else if !r.disabled {
			st = theme.StyleControlBracket(base)
		}
		live := !r.disabled && r.OptionEnabled(i)
		if !r.OptionEnabled(i) {
			st, label = theme.StyleControlDisabled(), theme.StyleControlDisabled()
		}
		mark := ' '
		if i == r.selected {
			mark = 'o'
		}
		y := r.optionsY() + i
		core.DrawText(s, r.rect.X, y, st, "( ) ")
		core.DrawText(s, r.rect.X+4, y, label, opt)
		markSt := st
		if live {
			markSt = theme.StyleControlMark(st)
		}
		core.PutRune(s, r.rect.X+1, y, mark, markSt)
	}
}

// HandleKey moves the cursor with Up/Down, over any greyed option, and chooses
// the option under it with Space. Up/Down return false at either boundary (or
// with only greyed options beyond it) instead of consuming the key as a no-op, so
// a caller like propsheet.Form can move focus to the next/previous row instead.
//
// Enter chooses too, so one pressed right after an arrow does not reach the
// dialog's default button and commit the option the user had just moved away from.
// On the selection neither key changes anything and both return false: Enter there
// is the host's.
func (r *RadioBox) HandleKey(ev *tcell.EventKey) bool {
	if !r.focused || r.disabled {
		return false
	}
	switch ev.Key() {
	case tcell.KeyUp:
		return r.step(-1)
	case tcell.KeyDown:
		return r.step(+1)
	}
	if ev.Key() == tcell.KeyEnter || core.EvRune(ev) == ' ' {
		return r.pick(r.cursor)
	}
	return false
}

// step moves the cursor to the next enabled option in direction dir,
// returning false — the key not consumed — when there is none.
func (r *RadioBox) step(dir int) bool {
	for i := r.cursor + dir; i >= 0 && i < len(r.options); i += dir {
		if r.OptionEnabled(i) {
			r.cursor = i
			return true
		}
	}
	return false
}

// pick is the one user edit of the selection, so OnChange fires from one place.
// It reports whether the selection moved.
func (r *RadioBox) pick(i int) bool {
	if !r.OptionEnabled(i) {
		return false
	}
	r.cursor = i
	if i == r.selected {
		return false
	}
	r.selected = i
	if r.OnChange != nil {
		r.OnChange(i)
	}
	return true
}

// HandleMouse selects the option clicked.
func (r *RadioBox) HandleMouse(ev *tcell.EventMouse) bool {
	if r.press.Release(ev) {
		return false
	}
	if ev.Buttons() != tcell.Button1 {
		return false
	}
	// Claim on every Button1, as Button does.
	fresh := r.press.Fresh(ev)
	if r.disabled {
		return false
	}
	mx, my := ev.Position()
	w := r.Width()
	for i := range r.options {
		y := r.optionsY() + i
		if my == y && mx >= r.rect.X && mx < r.rect.X+w {
			if !r.OptionEnabled(i) {
				return false
			}
			if fresh {
				r.pick(i)
			}
			return true
		}
	}
	return false
}
