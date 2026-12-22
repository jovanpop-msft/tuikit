package propsheet

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/dialogs"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

func TestColumnsRevealMultilineChoiceInShortForm(t *testing.T) {
	for _, width := range []int{60, 20} {
		radio := widgets.NewRadioBox("Recovery:", []string{"Online", "Standby"})
		form := NewForm(Note("one"), Note("two"), Note("three"), Note("four"),
			Columns(
				FormColumn{Width: 18, Rows: []Row{NewFieldRow(radio)}},
				FormColumn{MinWidth: 12, Rows: []Row{NewFieldRow(widgets.NewCheckBox("Verify"))}},
			))
		screen := tuikittest.NewScreen(65, 20)
		form.SetBounds(2, 2, width, 6)
		form.Focus(true)
		form.HandleKey(tuikittest.Key(tcell.KeyDown))
		form.HandleKey(tuikittest.Rune(' '))
		form.Draw(screen)
		if _, _, ok := screen.Find("(o) Standby"); !ok || radio.Selected() != 1 {
			t.Fatalf("width %d: the selected multiline option was not revealed", width)
		}
	}
}

func TestStackedColumnsReserveTheFollowingMultilineMinimum(t *testing.T) {
	radio := widgets.NewRadioBox("Recovery:", []string{"Online", "Standby"})
	form := NewForm(Columns(
		FormColumn{Width: 18, Rows: []Row{Note("one"), Note("two"), Note("three"), Note("four")}},
		FormColumn{MinWidth: 12, Rows: []Row{NewFieldRow(radio)}},
	))
	screen := tuikittest.NewScreen(65, 20)
	form.SetBounds(2, 2, 20, 4)
	form.Focus(true)
	form.HandleKey(tuikittest.Key(tcell.KeyDown))
	form.HandleKey(tuikittest.Rune(' '))
	form.Draw(screen)
	if _, _, ok := screen.Find("(o) Standby"); !ok || radio.Selected() != 1 {
		t.Fatal("an earlier stacked form consumed the following control's minimum height")
	}
}

func TestColumnsOwnActualFieldsAndReverseTraversal(t *testing.T) {
	path := widgets.NewInputField("", 35, false)
	path.SetValue("borrowed-path")
	browse := widgets.NewButton("Browse", nil)
	radio := widgets.NewRadioBox("Recovery:", []string{"Online", "Standby"})
	check := widgets.NewCheckBox("Verify")
	form := NewForm(
		Columns(FormColumn{MinWidth: 15, Rows: []Row{NewFieldRow(path)}},
			FormColumn{Width: browse.Width(), Rows: []Row{NewFieldRow(browse)}}),
		Columns(FormColumn{Width: 18, Rows: []Row{NewFieldRow(radio)}},
			FormColumn{MinWidth: 12, Rows: []Row{NewFieldRow(check)}}),
	)
	screen := tuikittest.NewScreen(65, 20)
	form.SetBounds(2, 2, 60, 14)
	form.Focus(true)
	form.Draw(screen)
	for _, text := range []string{"borrowed-path", "Browse", "Standby", "Verify"} {
		if _, _, ok := screen.Find(text); !ok {
			t.Fatalf("actual child %q was not rendered", text)
		}
	}
	for _, field := range []Field{path, browse, radio, check} {
		if form.FocusedField() != field || !field.Focused() {
			t.Fatalf("focus = %T, want actual %T", form.FocusedField(), field)
		}
		form.HandleKey(tuikittest.Key(tcell.KeyTab))
	}
	form.FocusLast()
	if form.FocusedField() != check {
		t.Fatal("reverse entry skipped the last actual child")
	}
	form.HandleKey(tuikittest.Key(tcell.KeyBacktab))
	if form.FocusedField() != radio {
		t.Fatal("reverse traversal did not leave the checkbox column")
	}
	if !form.FocusField(path) || form.FocusedClipboardTarget() != path {
		t.Fatal("actual field identity did not select the nested clipboard owner")
	}
	form.SetRows(form.Rows()[1], form.Rows()[0])
	if form.FocusedField() != path || !path.Focused() {
		t.Fatal("row replacement lost the retained actual widget")
	}
}

func TestColumnsStackAndClipboardClickSelectsTheActualField(t *testing.T) {
	first := widgets.NewInputField("", 15, false)
	second := widgets.NewInputField("", 15, false)
	first.SetValue("first")
	second.SetValue("second")
	row := Columns(
		FormColumn{MinWidth: 15, Rows: []Row{NewFieldRow(first)}},
		FormColumn{MinWidth: 15, Rows: []Row{NewFieldRow(second)}},
	)
	form := NewForm(row)
	screen := tuikittest.NewScreen(60, 15)
	form.SetBounds(2, 2, 40, 8)
	form.Focus(true)
	form.Draw(screen)
	if first.Bounds().Y != second.Bounds().Y {
		t.Fatal("wide columns did not share their row")
	}
	form.SetBounds(2, 2, 20, 8)
	form.Draw(screen)
	if first.Bounds().Y >= second.Bounds().Y {
		t.Fatal("narrow columns did not stack")
	}
	if !form.FocusCopyableAt(second.InputX()+1, second.Bounds().Y) ||
		form.FocusedClipboardTarget() != second || !second.Focused() || first.Focused() {
		t.Fatal("clipboard click did not focus the actual stacked field")
	}
	form.SetBounds(2, 2, 20, 1)
	form.Draw(screen)
	if form.FocusedClipboardTarget() != second || second.Bounds().Y != 2 {
		t.Fatal("the selected stacked child did not receive the one-line viewport")
	}
	form.SetBounds(2, 2, 40, 8)
	form.Draw(screen)
	if first.Bounds().Y != second.Bounds().Y || second.Width() != 15 {
		t.Fatal("grow did not restore the actual fields' requested widths")
	}
}

func TestFormDialogBorrowsStableActionsAndDefaultPolicy(t *testing.T) {
	field := widgets.NewInputField("", 20, false)
	d := NewFormDialog("Borrowed", 50, 14, NewForm(NewFieldRow(field)), nil)
	calls := ""
	group := widgets.NewButtonGroup([]widgets.ButtonAction{
		{ID: "preview", Label: "Preview", Run: func() { calls += "preview " }},
		{ID: "execute", Label: "Execute", Run: func() { calls += "execute " }},
	})
	group.SetOptions(dialogs.ModalButtonOptions("execute", d.Hide, d.FocusForm))
	d.SetButtonGroup(group)
	screen := tuikittest.NewScreen(65, 20)
	d.SetScreen(screen)
	d.Show()
	d.Draw(screen)
	d.HandleKey(tuikittest.Key(tcell.KeyEnter))
	if d.ButtonGroup() != group || calls != "execute " || !field.Focused() {
		t.Fatalf("default action/group identity changed: calls=%q", calls)
	}
	d.HandleKey(tuikittest.Key(tcell.KeyBacktab))
	d.HandleKey(tuikittest.Key(tcell.KeyLeft))
	d.HandleKey(tuikittest.Key(tcell.KeyEnter))
	if !d.ButtonsFocused() || calls != "execute preview " || field.Focused() {
		t.Fatalf("native footer policy was not retained: calls=%q", calls)
	}
	d.HandleKey(tuikittest.Key(tcell.KeyTab))
	if d.ButtonsFocused() || !field.Focused() || group.FocusedID() != "execute" {
		t.Fatal("footer did not return to the actual field and reset its default")
	}
}

func TestColumnsRetireDetachedOwnerAndAcceptFreshReentry(t *testing.T) {
	field := widgets.NewInputField("", 20, false)
	field.SetValue("original")
	calls := 0
	button := widgets.NewButton("Browse", func() { calls++ })
	row := Columns(
		FormColumn{MinWidth: 12, Rows: []Row{NewFieldRow(field)}},
		FormColumn{Width: button.Width(), Rows: []Row{NewFieldRow(button)}},
	)
	d := NewFormDialog("Columns", 50, 14, NewForm(row), []string{"Cancel"})
	screen := tuikittest.NewScreen(65, 20)
	d.SetScreen(screen)
	d.Show()
	d.Draw(screen)
	d.HandleMouse(tcell.NewEventMouse(field.InputX()+1, field.Bounds().Y, tcell.Button1, 0))
	d.Form.SetRows(NewFieldRow(widgets.NewCheckBox("Replacement")))
	d.Draw(screen)
	d.HandleMouse(tcell.NewEventMouse(button.Bounds().X+1, button.Bounds().Y, tcell.Button1, 0))
	if calls != 0 {
		t.Fatal("held input reached a replacement child")
	}
	d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	d.Form.SetRows(row)
	d.Draw(screen)
	d.HandleMouse(tcell.NewEventMouse(button.Bounds().X+1, button.Bounds().Y, tcell.Button1, 0))
	d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	if calls != 1 {
		t.Fatal("the first fresh press after reentry did not reach the retained child")
	}
}

func TestColumnsCallbackDetachKeepsParentGuardAndAllowsFreshReentry(t *testing.T) {
	calls := 0
	replacement := widgets.NewCheckBox("Replacement")
	form := NewForm()
	button := widgets.NewButton("Replace rows", func() {
		calls++
		form.SetRows(NewFieldRow(replacement))
	})
	row := Columns(FormColumn{Rows: []Row{NewFieldRow(button)}})
	form.SetRows(row)
	d := NewFormDialog("Columns", 50, 14, form, []string{"Cancel"})
	screen := tuikittest.NewScreen(65, 20)
	d.SetScreen(screen)
	d.Show()
	d.Draw(screen)
	d.HandleMouse(tcell.NewEventMouse(button.Bounds().X+1, button.Bounds().Y, tcell.Button1, 0))
	d.Draw(screen)
	d.HandleMouse(tcell.NewEventMouse(replacement.Bounds().X+1, replacement.Bounds().Y, tcell.Button1, 0))
	if calls != 1 || replacement.Checked() {
		t.Fatal("the callback's held press reached its replacement")
	}
	d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	form.SetRows(row)
	d.Draw(screen)
	d.HandleMouse(tcell.NewEventMouse(button.Bounds().X+1, button.Bounds().Y, tcell.Button1, 0))
	d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	if calls != 2 {
		t.Fatal("callback-detached columns swallowed their first independent press after reentry")
	}
}

func TestColumnsFirstClickOpensAnUnfocusedDropdown(t *testing.T) {
	first := widgets.NewInputField("", 20, false)
	choice := widgets.NewDropDown("", []string{"first-value", "second-value"}, 20)
	d := NewFormDialog("Columns", 50, 14, NewForm(
		NewFieldRow(first),
		Columns(FormColumn{Rows: []Row{NewFieldRow(choice)}}),
	), []string{"Cancel"})
	screen := tuikittest.NewScreen(65, 20)
	d.SetScreen(screen)
	d.Show()
	d.Draw(screen)
	d.HandleMouse(tcell.NewEventMouse(choice.Bounds().X+1, choice.Bounds().Y, tcell.Button1, 0))
	d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	d.Draw(screen)
	x, y, shown := screen.Find("second-value")
	if !choice.OverlayActive() || !shown || !choice.Focused() || first.Focused() {
		t.Fatal("the first press did not open and focus the actual nested dropdown")
	}
	d.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
	d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	if choice.Selected() != 1 || choice.OverlayActive() {
		t.Fatal("the freshly opened popup did not accept its next selection")
	}
}

func TestColumnsDropdownDismissalContinuesTheFreshClick(t *testing.T) {
	for _, footer := range []bool{false, true} {
		name := "other-column"
		if footer {
			name = "dialog-footer"
		}
		t.Run(name, func(t *testing.T) {
			choice := widgets.NewDropDown("", []string{"first-value", "second-value"}, 12)
			check := widgets.NewCheckBox("Destination")
			d := NewFormDialog("Columns", 60, 14, NewForm(Columns(
				FormColumn{Width: 18, Rows: []Row{NewFieldRow(choice)}},
				FormColumn{MinWidth: 18, Rows: []Row{NewFieldRow(check)}},
			)), []string{"Apply"})
			calls := 0
			d.OnButton = func(int) { calls++ }
			screen := tuikittest.NewScreen(75, 22)
			d.SetScreen(screen)
			d.Show()
			d.Draw(screen)
			d.HandleMouse(tcell.NewEventMouse(choice.Bounds().X+1, choice.Bounds().Y, tcell.Button1, 0))
			d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
			d.Draw(screen)
			if _, _, shown := screen.Find("second-value"); !shown || !choice.OverlayActive() {
				t.Fatal("the actual nested dropdown did not open")
			}
			bx, by, shown := screen.Find("[ Apply ]")
			if !shown {
				t.Fatal("the actual footer action was not rendered")
			}
			cx, cy := check.Bounds().X+1, check.Bounds().Y
			x, y, nextX, nextY := cx, cy, bx+2, by
			wantCalls := 0
			if footer {
				x, y, nextX, nextY = bx+2, by, cx, cy
				wantCalls = 1
			}
			d.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
			if choice.OverlayActive() || check.Checked() != !footer || calls != wantCalls {
				t.Fatal("the fresh outside click dismissed the popup without activating its destination")
			}
			d.HandleMouse(tcell.NewEventMouse(nextX, nextY, tcell.Button1, 0))
			if check.Checked() != !footer || calls != wantCalls {
				t.Fatal("popup dismissal handed the held press to another destination")
			}
			d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
			d.HandleMouse(tcell.NewEventMouse(nextX, nextY, tcell.Button1, 0))
			d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
			if !check.Checked() || calls != 1 {
				t.Fatal("the next fresh click was lost after popup dismissal")
			}
		})
	}
}

func TestColumnsOverlayOwnsThePressOverFollowingRows(t *testing.T) {
	choice := widgets.NewDropDown("", []string{"first-value", "second-value"}, 20)
	check := widgets.NewCheckBox("Following check")
	d := NewFormDialog("Overlay", 50, 14, NewForm(
		Columns(FormColumn{Rows: []Row{NewFieldRow(choice)}}),
		Note(""), NewFieldRow(check),
	), []string{"Cancel"})
	screen := tuikittest.NewScreen(65, 20)
	d.SetScreen(screen)
	d.Show()
	d.Draw(screen)
	d.HandleKey(tuikittest.Key(tcell.KeyF4))
	d.Draw(screen)
	x, y, ok := screen.Find("second-value")
	if !ok || y != check.Bounds().Y {
		t.Fatal("popup was not actually rendered over the following checkbox")
	}
	d.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
	d.HandleMouse(tcell.NewEventMouse(check.Bounds().X+1, check.Bounds().Y, tcell.Button1, 0))
	if choice.Selected() != 1 || check.Checked() {
		t.Fatal("popup selection or its held repeat reached the covered checkbox")
	}
	d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	d.HandleMouse(tcell.NewEventMouse(check.Bounds().X+1, check.Bounds().Y, tcell.Button1, 0))
	d.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	if !check.Checked() {
		t.Fatal("a fresh press did not reach the uncovered checkbox")
	}
}
