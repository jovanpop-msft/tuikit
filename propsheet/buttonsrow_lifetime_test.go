package propsheet

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

func TestButtonsRowFreshPressAfterIndependentDialogReopen(t *testing.T) {
	var d *FormDialog
	calls := 0
	row := Buttons(
		widgets.NewButton("Other", nil),
		widgets.NewButton("Hide", func() {
			calls++
			d.Hide()
		}),
	)
	d = NewFormDialog("Reopen", 50, 12, NewForm(row), []string{"Close"})
	s := tuikittest.NewScreen(80, 24)
	d.SetScreen(s)

	show := func() (int, int) {
		t.Helper()
		d.Show()
		s.Clear()
		d.Draw(s)
		x, y, ok := s.Find("[ Hide ]")
		if !ok {
			t.Fatal("Hide button was not rendered")
		}
		return x + 2, y
	}

	x, y := show()
	d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
	if calls != 1 || d.Visible() {
		t.Fatalf("initial press: calls=%d visible=%v", calls, d.Visible())
	}
	d.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	x, y = show()
	if row.group.FocusedID() != "1" {
		t.Fatal("reopening changed the retained row selection")
	}
	d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
	if calls != 2 {
		t.Fatalf("first fresh press after reopening: calls=%d, want 2", calls)
	}
}

func TestButtonsRowReadOnlyStillForwardsRelease(t *testing.T) {
	calls := 0
	row := Buttons(widgets.NewButton("Run", func() { calls++ }))
	f := NewForm(row)
	f.SetBounds(1, 1, 30, 3)
	f.Focus(true)
	s := tuikittest.NewScreen(40, 8)
	f.Draw(s)
	x, y, ok := s.Find("[ Run ]")
	if !ok {
		t.Fatal("Run button was not rendered")
	}
	x += 2
	f.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
	if calls != 1 {
		t.Fatalf("initial press: calls=%d, want 1", calls)
	}
	f.SetReadOnly(true)
	f.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	f.SetReadOnly(false)
	f.Focus(true)
	f.Draw(s)
	f.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
	if calls != 2 {
		t.Fatalf("first fresh press after read-only release: calls=%d, want 2", calls)
	}
}

func TestButtonsRowPlaceholderDoesNotInvokeDialogDefault(t *testing.T) {
	row := Buttons(widgets.NewButton("Placeholder", nil))
	d := NewFormDialog("Placeholder", 50, 12, NewForm(row), []string{"Apply"})
	d.SetScreen(tuikittest.NewScreen(80, 24))
	applied := false
	d.OnButton = func(int) { applied = true }
	d.Show()
	d.Draw(tuikittest.NewScreen(80, 24))
	d.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if applied || !d.Visible() {
		t.Fatal("enabled placeholder leaked Enter into the dialog default")
	}
}
