package propsheet

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/controls/editor"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

type countedFocusField struct {
	*widgets.InputField
	focusCalls int
}

func (f *countedFocusField) Focus(v bool) {
	f.focusCalls++
	f.InputField.Focus(v)
}

func TestFormBorrowedFocusAvoidsDuplicateDispatch(t *testing.T) {
	for i, name := range []string{"initial", "disabled-current", "all-disabled"} {
		t.Run(name, func(t *testing.T) {
			fields := []*countedFocusField{
				{InputField: widgets.NewInputField("First", 20, false)},
				{InputField: widgets.NewInputField("Second", 20, false)},
			}
			form := NewForm(NewFieldRow(fields[0]), NewFieldRow(fields[1]))
			for previous := range i {
				form.Focus(true)
				fields[previous].SetEnabled(false)
			}
			for _, field := range fields {
				field.focusCalls = 0
			}
			form.Focus(true)
			for j, field := range fields {
				if field.focusCalls != 1 {
					t.Errorf("field %d received %d focus calls, want one", j, field.focusCalls)
				}
				if field.Focused() != (j == i) {
					t.Errorf("field %d focused = %v, want %v", j, field.Focused(), j == i)
				}
			}
		})
	}
}

func TestFormBorrowedRefocusSkipsDisabledField(t *testing.T) {
	first := widgets.NewInputField("First", 20, false)
	second := widgets.NewInputField("Second", 20, false)
	form := NewForm(NewFieldRow(first), NewFieldRow(second))
	form.Focus(true)
	form.FocusRow(1)
	form.Focus(false)
	second.SetEnabled(false)
	form.Focus(true)
	if !first.Focused() || second.Focused() {
		t.Fatal("refocusing the form retained a disabled native row")
	}
}

func TestFormBorrowedFocusBoundaryBlursDisabledField(t *testing.T) {
	for _, direction := range []string{"first", "last"} {
		t.Run(direction, func(t *testing.T) {
			input := widgets.NewInputField("Name", 20, false)
			form := NewForm(NewFieldRow(input))
			form.Focus(true)
			input.SetEnabled(false)
			if direction == "first" {
				form.FocusFirst()
			} else {
				form.FocusLast()
			}
			if input.Focused() {
				t.Fatal("an empty focus search left a disabled native field focused")
			}
		})
	}
}

func TestFormBorrowedReadOnlyClosesNativeOverlay(t *testing.T) {
	drop := widgets.NewDropDown("Mode", []string{"One", "Two"}, 20)
	form := NewForm(NewFieldRow(drop))
	form.SetBounds(0, 0, 40, 4)
	form.Focus(true)
	form.Draw(tuikittest.NewScreen(50, 8))
	form.HandleKey(tcell.NewEventKey(tcell.KeyF4, "", 0))
	if !drop.OverlayActive() {
		t.Fatal("fixture did not open the borrowed dropdown")
	}
	form.SetReadOnly(true)
	if drop.Focused() || drop.OverlayActive() {
		t.Fatal("locking the form left its native field or overlay active")
	}
}

func TestFormBorrowedDismissedOverlayDoesNotClaimOutsidePress(t *testing.T) {
	drop := widgets.NewDropDown("Mode", []string{"One", "Two"}, 20)
	input := widgets.NewInputField("Name", 20, false)
	form := NewForm(NewFieldRow(drop), NewFieldRow(input))
	form.SetBounds(2, 1, 40, 5)
	form.Focus(true)
	form.Draw(tuikittest.NewScreen(50, 10))
	form.HandleKey(tcell.NewEventKey(tcell.KeyF4, "", 0))
	if !drop.OverlayActive() {
		t.Fatal("fixture did not open the borrowed dropdown")
	}
	if form.HandleMouse(tcell.NewEventMouse(0, 0, tcell.Button1, 0)) || drop.OverlayActive() {
		t.Fatal("outside press should dismiss the dropdown and fall through")
	}
	// The declining form does not receive the other control's release.
	form.HandleMouse(tcell.NewEventMouse(input.InputX()+1, input.Bounds().Y, tcell.Button1, 0))
	if !input.Focused() {
		t.Fatal("dismissed dropdown captured the next fresh input click")
	}
}

func TestFormInertPressCannotTransferToAnotherRow(t *testing.T) {
	first := widgets.NewInputField("First", 20, false)
	input := widgets.NewInputField("Name", 20, false)
	form := NewForm(Note("Read me"), NewFieldRow(first), NewFieldRow(input))
	form.SetBounds(2, 1, 40, 5)
	form.Focus(true)
	form.Draw(tuikittest.NewScreen(50, 10))
	if !form.HandleMouse(tcell.NewEventMouse(3, 1, tcell.Button1, 0)) {
		t.Fatal("a passive note did not retain the inert press")
	}
	form.HandleMouse(tcell.NewEventMouse(input.InputX()+1, input.Bounds().Y, tcell.Button1, 0))
	if input.Focused() {
		t.Fatal("held motion from the note focused another row")
	}
	form.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	form.HandleMouse(tcell.NewEventMouse(input.InputX()+1, input.Bounds().Y, tcell.Button1, 0))
	form.HandleKey(tcell.NewEventKey(tcell.KeyRune, "x", 0))
	if input.Value() != "x" {
		t.Fatal("the input did not accept a fresh press after release")
	}
}

func TestFormOpenBorrowedOverlayDoesNotFocusThroughRightClick(t *testing.T) {
	drop := widgets.NewDropDown("Mode", []string{"One", "Two"}, 20)
	input := widgets.NewInputField("Name", 20, false)
	form := NewForm(NewFieldRow(drop), NewFieldRow(input))
	form.SetBounds(2, 1, 40, 5)
	form.Focus(true)
	form.Draw(tuikittest.NewScreen(50, 10))
	form.HandleKey(tcell.NewEventKey(tcell.KeyF4, "", 0))
	if !drop.OverlayActive() {
		t.Fatal("fixture did not open the borrowed dropdown")
	}
	form.HandleMouse(tcell.NewEventMouse(input.InputX()+1, input.Bounds().Y, tcell.Button2, 0))
	if !drop.OverlayActive() || form.FocusedRow() != form.Rows()[0] {
		t.Fatal("right-click focused a row covered by the dropdown")
	}
}

func TestFormResetReleasesUnfocusedBorrowedPressLatches(t *testing.T) {
	for _, control := range []string{"checkbox", "dropdown", "input"} {
		t.Run(control, func(t *testing.T) {
			box := widgets.NewCheckBox("Enabled")
			drop := widgets.NewDropDown("Mode", []string{"One", "Two"}, 20)
			input := widgets.NewInputField("Name", 20, false)
			input.SetValue("preserved")
			form := NewForm(NewFieldRow(box), NewFieldRow(drop), NewFieldRow(input))
			form.SetBounds(2, 1, 40, 5)
			form.Focus(true)
			s := tuikittest.NewScreen(50, 10)
			form.Draw(s)
			x, y := box.Bounds().X+1, box.Bounds().Y
			switch control {
			case "dropdown":
				x, y = drop.Bounds().Right()-3, drop.Bounds().Y
			case "input":
				x, y = input.InputX()+1, input.Bounds().Y
			}
			form.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
			// The latched field need not still own focus when its host closes.
			form.FocusRow((form.focus + 1) % len(form.rows))
			rows := form.Rows()
			form.Reset()
			if form.Focused() || form.FocusedRow() != nil || form.FocusedClipboardTarget() != nil {
				t.Fatal("reset retained form or native clipboard focus")
			}
			if form.Rows()[0] != rows[0] || input.Value() != "preserved" || drop.OverlayActive() {
				t.Fatal("reset replaced rows, changed values or left an overlay open")
			}
			if control == "input" && input.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.Button1, 0)) {
				t.Fatal("reset left an unfocused native input dragging")
			}
			form.Focus(true)
			form.Draw(s)
			before := box.Checked()
			form.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
			form.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
			if control == "checkbox" && box.Checked() == before {
				t.Fatal("reset left the first fresh checkbox press latched")
			}
			if control == "dropdown" && !drop.OverlayActive() {
				t.Fatal("reset left the first fresh dropdown press latched")
			}
		})
	}
}

func TestFormBorrowedFieldClipsItsNativeLabel(t *testing.T) {
	input := widgets.NewInputField("Long field label", 20, false)
	form := NewForm(NewFieldRow(input))
	form.SetBounds(2, 1, 8, 2)
	screen := tuikittest.NewScreen(40, 6)
	form.Draw(screen)
	for x := form.Bounds().Right(); x < 40; x++ {
		if got := screen.RuneAt(x, 1); got != ' ' {
			t.Fatal("borrowed native field painted outside its Form")
		}
	}
}

func TestFormBorrowedFieldsRouteFocusEditsAndClipboard(t *testing.T) {
	input := widgets.NewInputField("Name", 20, false)
	input.SetValue("before")
	disabled := widgets.NewInputField("Disabled", 20, false)
	disabled.SetEnabled(false)
	box := widgets.NewCheckBox("Enabled")
	row := NewFieldRow(input)
	form := NewForm(row, NewFieldRow(disabled), NewFieldRow(box))
	form.SetBounds(2, 1, 40, 5)
	form.Focus(true)
	form.Draw(tuikittest.NewScreen(50, 10))
	if form.FocusRow(1) {
		t.Fatal("explicit row focus accepted a disabled field")
	}
	if form.FocusCopyableAt(input.Bounds().X, input.Bounds().Y) ||
		form.FocusCopyableAt(form.Bounds().Right()-1, input.Bounds().Y) {
		t.Fatal("native clipboard hit testing accepted the field label or empty row space")
	}
	changed := false
	box.OnChange = func(v bool) { changed = v }

	input.SelectAll()
	if target := form.FocusedClipboardTarget(); target != input {
		t.Fatalf("clipboard target = %T, want the original field", target)
	}
	form.HandleKey(tcell.NewEventKey(tcell.KeyRune, "x", 0))
	if input.Value() != "x" {
		t.Fatalf("key did not edit the borrowed field: %q", input.Value())
	}
	form.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0))
	if input.Focused() || !box.Focused() {
		t.Fatal("Tab did not skip the disabled field and transfer native focus")
	}
	form.HandleKey(tcell.NewEventKey(tcell.KeyRune, " ", 0))
	if !box.Checked() || !changed {
		t.Fatal("borrowed checkbox did not preserve its value and callback")
	}
	if form.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) {
		t.Fatal("the last row swallowed the parent's Tab boundary")
	}
	if !form.FocusCopyableAt(input.InputX()+1, input.Bounds().Y) || form.FocusedClipboardTarget() != input {
		t.Fatal("right-click focus did not resolve to the original input")
	}
	form.Focus(false)
	if input.Focused() || form.FocusedClipboardTarget() != nil {
		t.Fatal("blur left the native field or clipboard target focused")
	}
}

func TestFormBorrowedClipboardHitRejectsRetiredGeometry(t *testing.T) {
	for _, bounds := range []struct {
		name      string
		y, height int
	}{
		{"hidden", 1, 0},
		{"moved", 4, 5},
		{"clipped", 1, 1},
	} {
		t.Run(bounds.name, func(t *testing.T) {
			first := widgets.NewInputField("First", 20, false)
			second := widgets.NewInputField("Second", 20, false)
			form := NewForm(NewFieldRow(first), NewFieldRow(second))
			form.SetBounds(2, 1, 40, 5)
			form.Focus(true)
			screen := tuikittest.NewScreen(50, 12)
			form.Draw(screen)
			x, y := second.InputX()+1, second.Bounds().Y
			form.SetBounds(2, bounds.y, 40, bounds.height)
			if form.FocusCopyableAt(x, y) || form.FocusedClipboardTarget() != first {
				t.Fatal("retired field geometry intercepted clipboard focus")
			}
			form.SetBounds(2, 1, 40, 5)
			form.Draw(screen)
			if !form.FocusCopyableAt(second.InputX()+1, second.Bounds().Y) ||
				form.FocusedClipboardTarget() != second {
				t.Fatal("restored field did not accept clipboard focus")
			}
		})
	}
}

func TestFormBorrowedFieldCallbackDetachesItsGesture(t *testing.T) {
	input := widgets.NewInputField("Name", 20, false)
	box := widgets.NewCheckBox("Switch page")
	form := NewForm(NewFieldRow(input), NewFieldRow(box))
	tabs := controls.NewTabGroupWithPages([]controls.TabPage{
		{Label: "Fields", Content: form},
		{Label: "Other", Content: editor.NewEditor(nil)},
	}, nil)
	tabs.ContentFocusOnly = true
	tabs.SetBounds(0, 0, 40, 8)
	tabs.Focus(true)
	screen := tuikittest.NewScreen(50, 12)
	tabs.Draw(screen)
	calls := 0
	box.OnChange = func(bool) {
		calls++
		tabs.SetActiveIndex(1)
	}
	for range 2 {
		tabs.HandleMouse(tcell.NewEventMouse(box.Bounds().X+1, box.Bounds().Y, tcell.Button1, 0))
		tabs.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
		tabs.SetActiveIndex(0)
		tabs.Draw(screen)
	}
	if calls != 2 || box.Checked() {
		t.Fatal("a callback that detached its page left the clicked checkbox latched")
	}
}

func TestFormBorrowedFieldsHostedPageLifetimeAndWidth(t *testing.T) {
	input := widgets.NewInputField("Name", 20, false)
	input.SetValue("abcdefgh")
	drop := widgets.NewDropDown("Mode", []string{"One", "Two"}, 20)
	inputRow, dropRow := NewFieldRow(input), NewFieldRow(drop)
	form := NewForm(inputRow, dropRow)
	ed := editor.NewEditor(nil)
	ed.SetText("other page")
	tabs := controls.NewTabGroupWithPages([]controls.TabPage{
		{Label: "Fields", Content: form},
		{Label: "Text", Content: ed},
	}, nil)
	tabs.Layout = controls.TabGroupLayout{}
	tabs.ContentFocusOnly = true
	tabs.SetBounds(0, 0, 40, 6)
	tabs.Focus(true)
	screen := tuikittest.NewScreen(50, 12)
	tabs.Draw(screen)
	mouse := func(x, y int, button tcell.ButtonMask) {
		tabs.HandleMouse(tcell.NewEventMouse(x, y, button, 0))
	}

	x, y := input.InputX()+1, input.Bounds().Y
	mouse(x, y, tcell.Button1)
	mouse(x+5, y+1, tcell.Button1)
	if input.SelectedText() != "abcde" || !input.Focused() || drop.Focused() {
		t.Fatal("a field drag crossing the next row lost its selection or focus")
	}
	input.SetEnabled(false)
	tabs.SetActiveIndex(1)
	mouse(x+6, y+1, tcell.Button1)
	if ed.HasSelection() || input.Focused() {
		t.Fatal("held input transferred into a replacement page")
	}
	mouse(-1, -1, tcell.ButtonNone)
	input.SetEnabled(true)
	if input.HandleMouse(tcell.NewEventMouse(49, 11, tcell.Button1, 0)) {
		t.Fatal("retiring a disabled field left its native drag latch armed")
	}
	tabs.SetActiveIndex(0)
	form.FocusRow(1)
	tabs.HandleKey(tcell.NewEventKey(tcell.KeyF4, "", 0))
	if !drop.OverlayActive() {
		t.Fatal("focused borrowed dropdown did not open")
	}
	tabs.SetActiveIndex(1)
	if drop.OverlayActive() || drop.Focused() {
		t.Fatal("detaching the form did not blur its dropdown")
	}
	tabs.SetActiveIndex(0)
	tabs.SetBounds(0, 0, 12, 6)
	tabs.Draw(screen)
	if input.Bounds().Right() > form.Bounds().Right() || input.Width() >= 20 {
		t.Fatal("the borrowed field did not fit the narrow form")
	}
	tabs.SetBounds(0, 0, 40, 6)
	tabs.Draw(screen)
	if input.Width() != 20 || input.Value() != "abcdefgh" {
		t.Fatal("restoring width changed the borrowed value or lost its requested width")
	}
}
