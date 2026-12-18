package propsheet

import (
	"fmt"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

func formDialogRig(t *testing.T, initialButton int) (*FormDialog, *tuikittest.Screen, *widgets.InputField, *widgets.CheckBox) {
	t.Helper()
	field := widgets.NewInputField("Name: ", 20, false)
	field.SetValue("abcdefghij")
	check := widgets.NewCheckBox("Enabled")
	form := NewForm(NewFieldRow(field), NewFieldRow(check))
	d := NewFormDialog("Fields", 50, 14, form, []string{"Accept", "Cancel"})
	d.InitialButton = initialButton
	s := tuikittest.NewScreen(80, 28)
	d.SetScreen(s)
	d.Show()
	d.Draw(s)
	return d, s, field, check
}

func TestFormDialogOwnsFieldAndFooterNavigation(t *testing.T) {
	for _, initial := range []int{-1, 0} {
		t.Run(fmt.Sprint(initial), func(t *testing.T) {
			d, _, field, check := formDialogRig(t, initial)
			if initial == 0 {
				if d.FocusedButton() != 0 || field.Focused() {
					t.Fatal("initial footer focus leaked to a native field")
				}
				d.HandleKey(tuikittest.Key(tcell.KeyTab))
			}
			if d.FocusedClipboardTarget() != field || !field.Focused() {
				t.Fatal("entering the form did not focus the native field")
			}
			d.HandleKey(tuikittest.Key(tcell.KeyTab))
			d.HandleKey(tuikittest.Key(tcell.KeyEnter))
			if !check.Checked() || !d.Visible() {
				t.Fatal("the focused checkbox did not get Enter before the default button")
			}
			d.HandleKey(tuikittest.Key(tcell.KeyTab))
			d.HandleKey(tuikittest.Key(tcell.KeyRight))
			if d.FocusedButton() != 1 || field.Focused() || check.Focused() {
				t.Fatal("the footer is not a single Tab stop with arrow navigation")
			}
			d.HandleKey(tuikittest.Key(tcell.KeyBacktab))
			if !check.Focused() || d.FocusedButton() != -1 {
				t.Fatal("reverse entry did not focus the last field")
			}
			d.HandleKey(tuikittest.Key(tcell.KeyTab))
			if d.FocusedButton() != 0 {
				t.Fatal("leaving the footer did not reset its default button")
			}
		})
	}
}

func TestFormDialogClipboardFocusAndHiddenTargets(t *testing.T) {
	d, _, field, _ := formDialogRig(t, 0)
	if !d.FocusClipboardTargetAt(field.InputX()+1, field.Bounds().Y) ||
		d.FocusedButton() != -1 || d.FocusedClipboardTarget() != field {
		t.Fatal("clipboard focus did not update both the row and its parent zone")
	}
	d.Hide()
	if d.FocusedClipboardTarget() != nil ||
		d.FocusClipboardTargetAt(field.InputX()+1, field.Bounds().Y) {
		t.Fatal("a hidden dialog exposed its retained clipboard target")
	}
}

func TestFormDialogRetiresDragAcrossResize(t *testing.T) {
	d, s, field, check := formDialogRig(t, -1)
	calls := 0
	d.OnButton = func(int) { calls++ }
	d.HandleMouse(tcell.NewEventMouse(field.InputX()+1, field.Bounds().Y, tcell.Button1, 0))
	d.HandleMouse(tcell.NewEventMouse(d.ButtonRowStartX(d.Buttons)+2, d.ButtonRowY(), tcell.Button1, 0))
	if calls != 0 || d.FocusedClipboardTarget() != field || field.SelectedText() == "" {
		t.Fatal("a field drag reached a button or stopped extending outside the field")
	}
	selected := field.SelectedText()
	s.SetSize(38, 12)
	d.Relayout()
	d.Draw(s)
	x, y := check.Bounds().X+1, check.Bounds().Y
	d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
	if check.Checked() || calls != 0 || field.SelectedText() != selected {
		t.Fatal("held input acted on the resized form or changed its selection")
	}
	d.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
	d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
	d.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
	if !check.Checked() {
		t.Fatal("a fresh press after resize and release did not reach the checkbox")
	}
}

func TestFormDialogCallbackReopenRetiresTheOldPress(t *testing.T) {
	for _, fromRow := range []bool{false, true} {
		t.Run(fmt.Sprint(fromRow), func(t *testing.T) {
			d, s, _, check := formDialogRig(t, 0)
			calls := 0
			reopen := func() {
				calls++
				d.Hide()
				d.Show()
				d.Draw(s)
			}
			d.OnButton = func(int) { reopen() }
			x, y := d.ButtonRowStartX(d.Buttons)+2, d.ButtonRowY()
			if fromRow {
				check.OnChange = func(bool) { reopen() }
				x, y = check.Bounds().X+1, check.Bounds().Y
			}
			d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
			d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
			if calls != 1 || d.FocusedButton() != 0 || !d.Visible() {
				t.Fatal("the old dispatch refired or stole the reopened dialog's focus")
			}
			d.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
			d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
			if calls != 2 {
				t.Fatal("a fresh press was refused after physical release")
			}
		})
	}
}

func TestFormDialogCallbackReopenResetsDefaultFooter(t *testing.T) {
	d, s, field, _ := formDialogRig(t, -1)
	var calls []int
	d.OnButton = func(i int) {
		calls = append(calls, i)
		if len(calls) == 1 {
			d.Hide()
			d.Show()
			d.Draw(s)
		}
	}
	x, y, ok := s.Find("[ Cancel ]")
	if !ok {
		t.Fatal("Cancel button was not rendered")
	}
	x += 2
	d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
	if len(calls) != 1 || calls[0] != 1 || !d.Visible() || !field.Focused() {
		t.Fatalf("reopen setup failed: calls=%v visible=%v fieldFocused=%v",
			calls, d.Visible(), field.Focused())
	}
	d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
	if len(calls) != 1 {
		t.Fatal("reopen reused the original held press")
	}
	d.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
	d.HandleKey(tuikittest.Key(tcell.KeyBacktab))
	if got := d.FocusedButton(); got != 0 {
		t.Fatalf("reopened footer selected %d, want default 0", got)
	}
	d.HandleKey(tuikittest.Key(tcell.KeyEnter))
	if len(calls) != 2 || calls[1] != 0 {
		t.Fatalf("reopened default dispatched %v, want [1 0]", calls)
	}
}

func TestFormDialogStatusAndOverlaysRemainSeparateFromContent(t *testing.T) {
	row := Select("Mode", []string{"Alpha", "Beta", "Gamma"}, 0)
	d := NewFormDialog("Choice", 60, 10, NewForm(row), []string{"Accept", "Cancel"})
	d.StatusLine, d.Status, d.StatusError = true, "Validation failed", true
	s := tuikittest.NewScreen(80, 20)
	d.SetScreen(s)
	d.Show()
	d.Draw(s)
	if s.RowOf("Validation failed") != d.Form.Bounds().Bottom() {
		t.Fatalf("the status and body overlap:\n%s", s.Snapshot())
	}
	d.HandleKey(tuikittest.Key(tcell.KeyEnter))
	d.Draw(s)
	if y := s.RowOf("Beta"); y < d.Form.Bounds().Bottom() {
		t.Fatalf("the dialog clipped its dropdown to normal content:\n%s", s.Snapshot())
	}
	if d.FocusClipboardTargetAt(d.Form.Bounds().X+1, d.Form.Bounds().Y) {
		t.Fatal("clipboard hit testing passed through an open dropdown")
	}
	d.HandleKey(tuikittest.Key(tcell.KeyEscape))
	if !d.Visible() || d.Form.OverlayActive() {
		t.Fatal("Escape closed the dialog instead of its open dropdown")
	}
	d.HandleKey(tuikittest.Key(tcell.KeyEscape))
	if d.Visible() {
		t.Fatal("Escape did not close the dialog after its dropdown")
	}
}

func TestFormDialogWithNoEligibleFieldsKeepsTheFooterReachable(t *testing.T) {
	field := widgets.NewInputField("Disabled", 12, false)
	field.SetEnabled(false)
	d := NewFormDialog("Empty", 50, 12, NewForm(NewFieldRow(field)), []string{"Close"})
	d.Show()
	for _, key := range []tcell.Key{tcell.KeyTab, tcell.KeyBacktab, tcell.KeyUp, tcell.KeyDown} {
		d.HandleKey(tuikittest.Key(key))
		if d.FocusedButton() != 0 || field.Focused() {
			t.Fatal("navigation entered a body with no eligible field")
		}
	}
}
