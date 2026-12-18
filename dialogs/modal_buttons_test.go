package dialogs

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

func TestModalButtonGroupUsesWholeModalPressStream(t *testing.T) {
	var d ModalDialog
	d.InitModal("Test", 40, 12)
	d.SetScreen(tuikittest.NewScreen(80, 30))
	calls := 0
	g := widgets.NewButtonGroup([]widgets.ButtonAction{{ID: "run", Label: "Run", Run: func() { calls++ }}})
	g.SetOptions(ModalButtonOptions("run", d.Hide, nil))
	d.SetButtonGroup(g)
	d.Show()
	l := g.Layout()
	outside := tcell.NewEventMouse(0, 0, tcell.Button1, 0)
	d.TrackPress(outside)
	d.HandleButtonGroupMouse(tcell.NewEventMouse(l.RightX+1, l.RightY, tcell.Button1, 0))
	if calls != 0 {
		t.Fatal("press observed by another modal child became a button click")
	}
	d.TrackPress(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	d.HandleButtonGroupMouse(tcell.NewEventMouse(l.RightX+1, l.RightY, tcell.Button1, 0))
	if calls != 1 {
		t.Fatal("outside release did not restore the first fresh action")
	}
}

func TestModalButtonGroupReentryCannotReuseItsOpeningPress(t *testing.T) {
	for _, reopen := range []bool{false, true} {
		t.Run(map[bool]string{false: "replace", true: "reopen"}[reopen], func(t *testing.T) {
			var d ModalDialog
			d.InitModal("Test", 40, 12)
			d.SetScreen(tuikittest.NewScreen(80, 30))
			calls := 0
			var press *tcell.EventMouse
			newGroup := func(run func()) *widgets.ButtonGroup {
				g := widgets.NewButtonGroup([]widgets.ButtonAction{{ID: "run", Label: "Run", Run: run}})
				g.SetOptions(ModalButtonOptions("run", d.Hide, nil))
				return g
			}
			d.SetButtonGroup(newGroup(func() {
				d.SetButtonGroup(newGroup(func() { calls++ }))
				if reopen {
					d.Hide()
					d.Show()
				}
				d.HandleButtonGroupMouse(press)
			}))
			d.Show()
			l := d.ButtonGroup().Layout()
			press = tcell.NewEventMouse(l.RightX+1, l.RightY, tcell.Button1, 0)
			d.HandleButtonGroupMouse(press)
			if calls != 0 {
				t.Fatal("opening press activated the replacement footer")
			}
			d.TrackPress(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			d.HandleButtonGroupMouse(tcell.NewEventMouse(l.RightX+1, l.RightY, tcell.Button1, 0))
			if calls != 1 {
				t.Fatal("replacement footer did not accept its first fresh press")
			}
		})
	}
}

func TestModalButtonGroupRebindsRetainedChildAfterItsHiddenRelease(t *testing.T) {
	var d ModalDialog
	d.InitModal("Test", 40, 12)
	d.SetScreen(tuikittest.NewScreen(80, 30))
	calls := 0
	g := widgets.NewButtonGroup([]widgets.ButtonAction{{ID: "one", Label: "One", Run: func() { calls++ }}})
	g.SetOptions(ModalButtonOptions("one", d.Hide, nil))
	d.SetButtonGroup(g)
	d.Show()
	l := g.Layout()
	d.HandleButtonGroupMouse(tcell.NewEventMouse(l.RightX+1, l.RightY, tcell.Button1, 0))
	d.SetButtonGroup(widgets.NewButtonGroup(nil))
	d.TrackPress(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	d.SetButtonGroup(g)
	d.HandleButtonGroupMouse(tcell.NewEventMouse(l.RightX+1, l.RightY, tcell.Button1, 0))
	if calls != 2 {
		t.Fatal("inactive child's retired press blocked its first reactivated action")
	}
}
