package propsheet

import (
	"strconv"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/widgets"
)

// ButtonsRow hosts actual push buttons through one native action group.
type ButtonsRow struct {
	buttons      []*widgets.Button
	group        *widgets.ButtonGroup
	drawReadOnly bool
}

// Buttons retains the supplied buttons, including their live gates and handlers.
func Buttons(btns ...*widgets.Button) *ButtonsRow {
	ids := make([]widgets.ButtonID, len(btns))
	for i := range ids {
		ids[i] = widgets.ButtonID(strconv.Itoa(i))
	}
	g := widgets.NewButtonGroupFromButtons(btns, ids)
	g.SetOptions(widgets.ButtonGroupOptions{Wrap: true, Overflow: true})
	return &ButtonsRow{buttons: btns, group: g}
}

func (r *ButtonsRow) Height(w int) int { return r.group.Height(w) }

func (r *ButtonsRow) Layout(x, y, w int) {
	r.group.SetBounds(x, y, w, r.Height(w))
}

func (r *ButtonsRow) Focusable() bool            { return len(r.buttons) > 0 }
func (r *ButtonsRow) Focus(v bool)               { r.group.Focus(v && !r.drawReadOnly) }
func (r *ButtonsRow) Focused() bool              { return r.group.Focused() }
func (r *ButtonsRow) Buttons() []*widgets.Button { return r.buttons }

func (r *ButtonsRow) SetDrawReadOnly(v bool) {
	if r.drawReadOnly == v {
		return
	}
	r.drawReadOnly = v
	preset := widgets.ButtonStyleDefault
	if v {
		preset = widgets.ButtonStyleReadOnly
	}
	r.group.SetOptions(widgets.ButtonGroupOptions{Wrap: true, Overflow: true, StylePreset: preset})
}

func (r *ButtonsRow) Draw(s tcell.Screen, focused bool) {
	r.Focus(focused)
	r.group.Draw(s)
}

func (r *ButtonsRow) HandleKey(ev *tcell.EventKey) bool {
	return !r.drawReadOnly && r.group.HandleKey(ev)
}

func (r *ButtonsRow) HandleMouse(ev *tcell.EventMouse) bool {
	if r.drawReadOnly && ev.Buttons() != tcell.ButtonNone {
		return false
	}
	return r.group.HandleMouse(ev)
}

func (r *ButtonsRow) CancelMouseDrag() { r.group.CancelMouseDrag() }

func (r *ButtonsRow) resetInteraction() {
	r.group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
}
