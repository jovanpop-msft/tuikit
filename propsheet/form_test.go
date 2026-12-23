package propsheet

import (
	"fmt"
	"github.com/radix29/tuikit/widgets"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestFormSetRowsRetiresInputAndPreservesTheCurrentView(t *testing.T) {
	rows := make([]Row, 20)
	for i := range rows {
		rows[i] = Static(fmt.Sprintf("Property %d", i), fmt.Sprintf("old-%d", i))
	}
	f := NewForm(rows...)
	f.SetAutoLabelWidth(true)
	f.SetReadOnly(true)
	f.SetBounds(2, 1, 45, 5)
	f.Focus(true)
	f.FocusRow(10)
	screen := tuikittest.NewScreen(50, 12)
	f.Draw(screen)
	f.HandleMouse(tuikittest.Press(20, 1))
	focus, scroll := f.focus, f.scroll
	for i := range rows {
		rows[i] = Static(fmt.Sprintf("Property %d", i), fmt.Sprintf("new-%d", i))
	}
	f.SetRows(rows...)
	rows[focus] = Static("caller mutation", "must not replace installed rows")
	f.Draw(screen)
	copied, _ := f.CopyText()
	if !f.Focused() || !f.ReadOnly() || f.focus != focus || f.scroll != scroll ||
		copied != fmt.Sprintf("new-%d", focus) {
		t.Fatal("refresh lost focus, scroll, values or read-only configuration")
	}
	if _, _, visible := screen.Find(fmt.Sprintf("new-%d", focus)); !visible {
		t.Fatal("the refreshed focused property was not rendered")
	}
	f.HandleMouse(tuikittest.Press(20, 4))
	f.HandleMouse(tcell.NewEventMouse(20, 4, tcell.WheelDown, 0))
	if f.focus != focus || f.scroll != scroll {
		t.Fatal("held input reached replacement rows")
	}
	f.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	f.HandleMouse(tuikittest.Press(20, 4))
	f.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if f.focus == focus {
		t.Fatal("a fresh press could not select a replacement property")
	}
	f.SetRows()
	f.Draw(screen)
	if f.FocusedRow() != nil {
		t.Fatal("empty replacement retained a detached row")
	}
	if _, _, visible := screen.Find("new-"); visible {
		t.Fatal("empty replacement retained rendered values")
	}
}

func TestFormSetRowsUnfocusedShrinkRetainsAValidTraversalPosition(t *testing.T) {
	f := NewForm(Static("First", "one"), Static("Second", "two"), Static("Last", "three"))
	f.FocusLast()
	replacement := Static("Replacement", "value")
	f.SetRows(replacement)
	if f.Focused() {
		t.Fatal("replacing rows focused an inactive form")
	}
	if f.FocusPrev() || f.FocusNext() || f.FocusedRow() != replacement {
		t.Fatal("shrinking retained an invalid traversal position")
	}
	f.SetRows()
	if f.FocusPrev() || f.FocusNext() || f.FocusedRow() != nil {
		t.Fatal("empty replacement retained an invalid traversal position")
	}
	f.SetRows(replacement)
	if !f.FocusNext() || f.FocusedRow() != replacement {
		t.Fatal("an unfocused form could not traverse newly installed rows")
	}
}

func TestFormReverseTabEncodings(t *testing.T) {
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyBacktab, "", 0),
		tcell.NewEventKeyEx(tcell.KeyTab, "", tcell.ModShift, true, 0, 1),
	} {
		first, second := Static("First", "one"), Static("Second", "two")
		f := NewForm(first, second)
		f.SetBounds(0, 0, 40, 8)
		f.Focus(true)
		f.FocusLast()
		if !f.HandleKey(ev) || f.FocusedRow() != first {
			t.Fatalf("%v did not focus the previous real row", ev)
		}
	}
}

// columnCount returns how many cells in column x of s hold r.
func columnCount(s *tuikittest.Screen, x int, r rune) int {
	n := 0
	_, h := s.Size()
	for y := range h {
		if s.RuneAt(x, y) == r {
			n++
		}
	}
	return n
}

func TestFormChangedBoundsRevealFocusedRowWithoutUndoingWheel(t *testing.T) {
	last := Static("Last", "FOCUSED_VALUE")
	f := NewForm(Static("First", "one"), Static("Second", "two"),
		Static("Third", "three"), Static("Fourth", "four"), last)
	f.SetAutoLabelWidth(true)
	f.SetBounds(0, 0, 45, 10)
	f.Focus(true)
	f.FocusLast()
	f.SetBounds(0, 0, 45, 2)
	screen := tuikittest.NewScreen(50, 12)
	f.Draw(screen)
	if f.FocusedRow() != last {
		t.Fatal("resizing changed the focused property identity")
	}
	if _, _, visible := screen.Find("FOCUSED_VALUE"); !visible {
		t.Fatal("shrinking hid the focused property")
	}
	f.HandleMouse(tcell.NewEventMouse(1, 0, tcell.WheelUp, 0))
	scrolled := f.scroll
	f.SetBounds(0, 0, 45, 2)
	if f.scroll != scrolled {
		t.Fatal("unchanged bounds undid intentional wheel scrolling")
	}
	f.Focus(false)
	f.SetBounds(0, 0, 44, 2)
	if f.scroll != scrolled {
		t.Fatal("unfocused resize chased the remembered property")
	}
}

func TestFormAutoLabelWidthSharesMeasuredColumns(t *testing.T) {
	first := Static("e\u0301", "ABCDEFGHIJKL")
	second := Static("\u754c\u754c", "Z")
	f := NewForm(first, second)
	f.SetAutoLabelWidth(true)
	f.SetBounds(2, 1, 13, 5)
	screen := tuikittest.NewScreen(50, 12)
	f.Draw(screen)
	if screen.RuneAt(7, 1) != 'A' || screen.RuneAt(7, 2) != 'I' ||
		screen.RuneAt(7, 3) != 'Z' {
		t.Fatal("auto label display width, one-space gap and wrapped row heights disagree")
	}
	f.HandleMouse(tcell.NewEventMouse(7, 3, tcell.Button1, 0))
	f.HandleMouse(tcell.NewEventMouse(7, 3, tcell.ButtonNone, 0))
	if f.FocusedRow() != second || second.CopyText() != "Z" {
		t.Fatal("mouse bands do not match auto-width rendering")
	}
	f.Add(Static("Long label", "Q"))
	f.SetBounds(2, 1, 30, 8)
	f.Draw(screen)
	if screen.RuneAt(13, 1) != 'A' || screen.RuneAt(13, 3) != 'Q' {
		t.Fatal("auto width did not include a newly added label on resize")
	}
	f.SetAutoLabelWidth(false)
	f.SetBounds(2, 1, 45, 8)
	f.Draw(screen)
	if screen.RuneAt(34, 1) != 'A' {
		t.Fatal("disabling auto width did not restore default label width and gap")
	}
}

func TestFormAutoLabelWidthReservesAValueColumn(t *testing.T) {
	const label = "A twenty-cell label." // 20 cells
	for _, tc := range []struct{ width, column int }{
		{40, 21}, // room for both: the label is whole
		{31, 21}, // exactly the label, the gap and minAutoValueWidth
		{30, 20}, // the label gives way, not the value
		{20, 10},
		{14, 7}, // too narrow for the minimum: half each
		{10, 5},
	} {
		first, second := Static(label, "VALUE VALUE VALUE"), Static("Next", "Z")
		f := NewForm(first, second)
		f.SetAutoLabelWidth(true)
		f.SetBounds(0, 0, tc.width, 12)
		screen := tuikittest.NewScreen(50, 12)
		f.Draw(screen)
		if screen.RuneAt(tc.column, 0) != 'V' || screen.RuneAt(tc.column-1, 0) != ' ' {
			t.Errorf("width %d: value does not start at column %d after a gap:\n%s", tc.width, tc.column, screen.Snapshot())
		}
		// The next row sits directly under the wrapped value: Height, Draw and
		// the mouse bands use one column.
		y := first.Height(tc.width)
		if screen.RuneAt(tc.column, y) != 'Z' {
			t.Errorf("width %d: measured height %d disagrees with drawing:\n%s", tc.width, y, screen.Snapshot())
		}
		f.HandleMouse(tuikittest.Press(tc.column, y))
		if f.FocusedRow() != second {
			t.Errorf("width %d: a click on the second row missed it", tc.width)
		}
	}
	for _, w := range []int{0, 1, 2} {
		f := NewForm(Static(label, "value"))
		f.SetAutoLabelWidth(true)
		f.SetBounds(0, 0, w, 3)
		f.Draw(tuikittest.NewScreen(5, 3))
		if c, _ := f.rows[0].(*StaticRow).columns(w); c < 0 {
			t.Errorf("width %d: negative label column %d", w, c)
		}
	}
}

func TestFormFocusNextSkipsNonFocusableAndDisabled(t *testing.T) {
	disabled := Text("Disabled", "x", 10)
	disabled.SetEnabled(false)
	f := NewForm(
		Section("Heading"),
		Static("Name", "value"),
		disabled,
		Check("Enable", false),
	)
	f.SetBounds(0, 0, 60, 20)
	f.Focus(true) // focuses the first focusable row

	if _, ok := f.FocusedRow().(*StaticRow); !ok {
		t.Fatalf("first focus = %T, want *StaticRow (Section must be skipped)", f.FocusedRow())
	}
	if !f.FocusNext() {
		t.Fatal("FocusNext() from Static = false, want true (Check should be reachable, skipping disabled Text)")
	}
	if _, ok := f.FocusedRow().(*CheckRow); !ok {
		t.Fatalf("focus after skip = %T, want *CheckRow (disabled Text must be skipped)", f.FocusedRow())
	}
	if f.FocusNext() {
		t.Fatal("FocusNext() from the last row = true, want false")
	}
}

// TestFormScrollbarDragScrolls confirms dragging the form's own scrollbar
// scrolls it instead of being read as a click that shifts focus to whatever
// row sits under it.
func TestFormScrollbarDragScrolls(t *testing.T) {
	rows := make([]Row, 30)
	for i := range rows {
		rows[i] = Static("Label", "value")
	}
	f := NewForm(rows...)
	f.SetBounds(0, 0, 40, 10)

	w := f.contentWidth()
	if f.totalHeight(w) <= f.rect.H {
		t.Fatalf("test needs totalHeight > rect.H (%d) to exercise scrolling", f.rect.H)
	}

	sbX := f.rect.Right() - 1
	if !f.HandleMouse(tcell.NewEventMouse(sbX, f.rect.Y+f.rect.H-1, tcell.Button1, tcell.ModNone)) {
		t.Fatal("HandleMouse on the scrollbar column should be handled")
	}
	if z, held := f.gesture.Owner(); !held || z != formBar {
		t.Fatal("pressing on the scrollbar should start a thumb drag")
	}
	if f.scroll == 0 {
		t.Error("scroll should have jumped forward when clicking near the bottom of the track")
	}
	if f.focus != -1 {
		t.Errorf("focus = %d, clicking the scrollbar must not shift row focus", f.focus)
	}

	f.HandleMouse(tcell.NewEventMouse(sbX, f.rect.Y, tcell.ButtonNone, tcell.ModNone))
	if _, held := f.gesture.Owner(); held {
		t.Error("the thumb drag should end on release")
	}
}

// TestFormScrollbarWorksWithFewButTallRows pins down that the scrollbar
// measures the form in content lines, not row indices: the Permissions
// page shape — two Sections and two grids, 4 rows in a 20-line form that
// needs 24 lines — is taller than the form yet has fewer rows than the
// form has lines, so row-index math drew the bar with no thumb at all and
// refused every drag on it.
func TestFormScrollbarWorksWithFewButTallRows(t *testing.T) {
	f := NewForm(
		Section("Principals"),
		NewGridRow(controls.NewDataGrid(), 10),
		Section("Permissions"),
		NewGridRow(controls.NewDataGrid(), 10),
	)
	f.SetBounds(0, 0, 40, 20)

	w := f.contentWidth()
	if f.totalHeight(w) <= f.rect.H {
		t.Fatalf("test needs totalHeight (%d) > rect.H (%d)", f.totalHeight(w), f.rect.H)
	}
	if len(f.rows) >= f.rect.H {
		t.Fatalf("test needs fewer rows (%d) than the form has lines (%d)", len(f.rows), f.rect.H)
	}

	sbX := f.rect.Right() - 1
	if !f.HandleMouse(tcell.NewEventMouse(sbX, f.rect.Y+f.rect.H-1, tcell.Button1, tcell.ModNone)) {
		t.Fatal("press on the scrollbar column = false, want it handled as a drag")
	}
	if f.scroll == 0 {
		t.Error("scroll = 0 after dragging the thumb to the bottom of the track")
	}
	if f.scroll > f.maxScroll(w) {
		t.Errorf("scroll = %d, past maxScroll %d", f.scroll, f.maxScroll(w))
	}
	f.HandleMouse(tcell.NewEventMouse(sbX, f.rect.Y, tcell.ButtonNone, tcell.ModNone))

	// A thumb has to be drawn too, not just an empty trough — same
	// total/visible pair, same bug.
	f.scroll = 0
	screen := tuikittest.NewScreen(80, 40)
	f.Draw(screen)
	if columnCount(screen, sbX, '█') == 0 {
		t.Error("scrollbar column has no thumb cells, only an empty trough")
	}
}

// TestFormScrollbarDragOutranksFocusedRow pins down that once a drag on
// the form's scrollbar is armed, the focused row can't take the follow-up
// motion events off it: a focused GridRow consumes any Button1 inside its
// own rect, which stalled the thumb the moment the pointer drifted back
// over the grid mid-drag.
func TestFormScrollbarDragOutranksFocusedRow(t *testing.T) {
	grid := controls.NewDataGrid()
	grid.SetData([]string{"Name"}, [][]string{{"a"}, {"b"}, {"c"}})
	f := NewForm(Section("One"), NewGridRow(grid, 10), Section("Two"), NewGridRow(controls.NewDataGrid(), 10))
	f.SetBounds(0, 0, 40, 18)
	f.Focus(true) // focuses the first GridRow

	sbX := f.rect.Right() - 1
	f.HandleMouse(tcell.NewEventMouse(sbX, f.rect.Y+f.rect.H-1, tcell.Button1, tcell.ModNone))
	if f.scroll == 0 {
		t.Fatal("press near the bottom of the track did not scroll")
	}

	// Still held, pointer now over the focused grid rather than the bar.
	if !f.HandleMouse(tcell.NewEventMouse(f.rect.X+5, f.rect.Y+1, tcell.Button1, tcell.ModNone)) {
		t.Fatal("mid-drag motion over the grid = false, want the armed drag to claim it")
	}
	if f.scroll != 0 {
		t.Errorf("scroll = %d after dragging the thumb back to the top, want 0 — the focused grid ate the event", f.scroll)
	}
}

func TestFormFocusPrev(t *testing.T) {
	f := NewForm(Static("A", "1"), Static("B", "2"), Static("C", "3"))
	f.SetBounds(0, 0, 60, 20)
	f.FocusLast()
	if got := f.FocusedRow().(*StaticRow); got.Value() != "3" {
		t.Fatalf("FocusLast() landed on %q, want the C row", got.Value())
	}
	f.FocusPrev()
	if got := f.FocusedRow().(*StaticRow); got.Value() != "2" {
		t.Fatalf("FocusPrev() landed on %q, want the B row", got.Value())
	}
	f.FocusPrev()
	f.FocusPrev() // walking off the top
	if f.FocusPrev() {
		t.Fatal("FocusPrev() from the first row = true, want false")
	}
}

// TestFormHandleKeyMovesFocusWhenFocusedRowDoesNotWantTheKey pins down that
// a focused TextRow (wrapping widgets.InputField) doesn't swallow
// Up/Down/Tab as no-ops: Form.HandleKey needs InputField's false return to
// fall through to FocusNext/FocusPrev, or a focused text field becomes a
// keyboard trap only the mouse escapes.
func TestFormHandleKeyMovesFocusWhenFocusedRowDoesNotWantTheKey(t *testing.T) {
	f := NewForm(Text("A", "one", 10), Text("B", "two", 10))
	f.SetBounds(0, 0, 60, 20)
	f.Focus(true)
	if _, ok := f.FocusedRow().(*TextRow); !ok {
		t.Fatalf("initial focus = %T, want *TextRow", f.FocusedRow())
	}

	if !f.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone)) {
		t.Fatal("HandleKey(Down) = false, want true (should move focus)")
	}
	second := f.FocusedRow().(*TextRow)
	if second.Value() != "two" {
		t.Fatalf("focus after Down = %q, want the B row", second.Value())
	}

	if !f.HandleKey(tuikittest.Key(tcell.KeyUp, tcell.ModNone)) {
		t.Fatal("HandleKey(Up) = false, want true (should move focus back)")
	}
	first := f.FocusedRow().(*TextRow)
	if first.Value() != "one" {
		t.Fatalf("focus after Up = %q, want the A row", first.Value())
	}
}

// TestFormRowFitsAllowsAShrinkableRowTallerThanTheWholeForm pins down that
// a GridRow taller than the form's entire available height still counts as
// "fits": a require-the-whole-row check can never be satisfied for such a
// row, so Draw's identical check would skip it forever, rendering pages
// with a big grid (Permissions, Advanced, Files, ...) as a blank Section
// header on any realistically-sized terminal. It draws clamped instead.
func TestFormRowFitsAllowsAShrinkableRowTallerThanTheWholeForm(t *testing.T) {
	tallRow := NewGridRow(controls.NewDataGrid(), 100)
	f := NewForm(Static("A", "1"), tallRow)
	f.SetBounds(0, 0, 60, 10) // the form is only 10 lines tall

	f.FocusFirst() // focuses Static("A","1")
	if !f.rowFits(1, f.contentWidth()) {
		t.Fatal("rowFits(1, ...) = false for a 100-line grid row in a 10-line form, want true (it draws clamped)")
	}
	h, ok := f.drawHeight(1, f.contentWidth(), 9, false)
	if !ok || h != 9 {
		t.Fatalf("drawHeight for a 100-line grid row with 9 lines left = (%d, %v), want (9, true)", h, ok)
	}
}

// TestFormDrawKeepsEveryRowInsideItsBounds is the bug this clamping exists
// for: a grid row drawn at its full declared height spilled past the form's
// bottom edge, over the sheet's hint line and button row (reproducible on
// Server Properties > Advanced).
func TestFormDrawKeepsEveryRowInsideItsBounds(t *testing.T) {
	grid := controls.NewDataGrid()
	grid.SetData([]string{"Name", "Value"}, [][]string{{"a", "1"}, {"b", "2"}})
	f := NewForm(Section("Heading"), NewGridRow(grid, 20))
	f.SetBounds(0, 0, 60, 10)

	f.Draw(tuikittest.NewScreen(80, 40))

	for _, b := range f.bands {
		if b.y+b.h > 10 {
			t.Fatalf("row %d occupies lines %d..%d, past the form's 10-line bottom edge", b.row, b.y, b.y+b.h-1)
		}
	}
	if len(f.bands) != 2 {
		t.Fatalf("drew %d rows, want 2 (heading + clamped grid)", len(f.bands))
	}
}

func TestFormEnsureVisibleScrollsToKeepFocusInView(t *testing.T) {
	rows := make([]Row, 30)
	for i := range rows {
		rows[i] = Static("Row", "v")
	}
	f := NewForm(rows...)
	f.SetBounds(0, 0, 60, 10) // only 10 lines visible, 30 one-line rows

	f.FocusLast()
	if f.scroll == 0 {
		t.Fatal("scroll is still 0 after focusing the last of 30 rows in a 10-line form")
	}
	if !f.rowFits(f.focus, f.contentWidth()) {
		t.Fatal("focused row is not fully visible after ensureVisible")
	}
}

func TestFormResizeRevealsFocusWithoutResettingOrdinaryScroll(t *testing.T) {
	for _, tc := range []struct {
		name string
		row  Row
	}{
		{"property", Static("Last", "focused value")},
		{"borrowed field", NewFieldRow(widgets.NewInputField("Last: ", 20, false))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := NewForm(Static("A", "1"), Static("B", "2"), Static("C", "3"), tc.row)
			f.SetBounds(0, 0, 60, 8)
			f.Focus(true)
			f.FocusLast()
			s := tuikittest.NewScreen(80, 20)
			f.Draw(s)

			f.SetBounds(0, 0, 40, 2)
			f.Draw(s)
			if f.FocusedRow() != tc.row || !f.rowFits(f.focus, f.contentWidth()) {
				t.Fatal("resizing hid the focused row")
			}
			if len(f.bands) == 0 || f.bands[len(f.bands)-1].row != 3 {
				t.Fatal("the focused row was not drawn after resizing")
			}

			beforeWheel := f.scroll
			f.HandleMouse(tcell.NewEventMouse(1, 0, tcell.WheelUp, tcell.ModNone))
			scrolled := f.scroll
			if scrolled >= beforeWheel {
				t.Fatal("wheel did not scroll away from the focused row")
			}
			f.SetBounds(0, 0, 40, 2)
			f.Draw(s)
			if f.scroll != scrolled || f.FocusedRow() != tc.row {
				t.Fatal("unchanged bounds reset wheel scrolling or row focus")
			}

			f.Focus(false)
			f.SetBounds(0, 0, 40, 1)
			f.Draw(s)
			if f.scroll != scrolled || f.FocusedRow() != tc.row {
				t.Fatal("resizing an unfocused form forced its retained row into view")
			}
		})
	}
}

func TestFormResetClosesAnOffscreenPropertyDropdown(t *testing.T) {
	drop := Select("Mode", []string{"One", "Two"}, 0)
	f := NewForm(Text("Name", "preserved", 20), Note("Intervening content"), drop)
	f.SetBounds(0, 0, 60, 2)
	f.Focus(true)
	f.FocusLast()
	s := tuikittest.NewScreen(80, 12)
	f.Draw(s)
	f.HandleKey(tcell.NewEventKey(tcell.KeyF4, "", 0))
	if !drop.OverlayActive() {
		t.Fatal("fixture did not open the ordinary property dropdown")
	}
	f.Reset()
	if drop.OverlayActive() || drop.dd.Focused() {
		t.Fatal("reset left the property dropdown or its native focus active")
	}
	f.Focus(true)
	f.Draw(s)
	if f.FocusedRow() != f.rows[0] || drop.OverlayActive() {
		t.Fatal("reopening retained an offscreen property overlay")
	}
}

func TestFormResetClosesAnOffscreenGridViewer(t *testing.T) {
	grid := controls.NewDataGrid()
	f := NewForm(Text("Name", "preserved", 20), NewGridRow(grid, 4))
	f.SetBounds(0, 0, 60, 2)
	f.Focus(true)
	f.FocusLast()
	f.Draw(tuikittest.NewScreen(80, 12))
	grid.ShowText("Old value", "stale contents")
	f.Reset()
	if grid.OverlayActive() {
		t.Fatal("reset retained an offscreen grid overlay")
	}
}

func TestFormResetReleasesRowsAfterTheirGatesChange(t *testing.T) {
	t.Run("flat checkbox", func(t *testing.T) {
		box := Check("Enabled", false)
		f := NewForm(box)
		f.SetBounds(0, 0, 60, 2)
		f.Focus(true)
		s := tuikittest.NewScreen(80, 12)
		f.Draw(s)
		f.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, 0))
		box.SetReadOnly(true)
		f.Reset()
		box.SetReadOnly(false)
		f.Focus(true)
		f.Draw(s)
		f.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, 0))
		if box.box.Checked() {
			t.Fatal("reset left the flat checkbox's native press latch armed")
		}
	})
	t.Run("disabled input", func(t *testing.T) {
		input := Text("Name", "preserved", 20)
		f := NewForm(input)
		f.SetBounds(0, 0, 60, 2)
		f.Focus(true)
		f.Draw(tuikittest.NewScreen(80, 12))
		f.HandleMouse(tcell.NewEventMouse(input.field.InputX()+1, 0, tcell.Button1, 0))
		input.SetEnabled(false)
		f.Reset()
		input.SetEnabled(true)
		if input.field.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.Button1, 0)) {
			t.Fatal("reset left the disabled native input dragging")
		}
	})
}

func TestFormResetDuringRowCallbackRetiresOriginalPress(t *testing.T) {
	for _, reopen := range []bool{false, true} {
		t.Run(fmt.Sprint(reopen), func(t *testing.T) {
			first, box := Text("Name", "", 20), Check("Reset", false)
			f := NewForm(first, box)
			f.SetBounds(0, 0, 60, 4)
			f.Focus(true)
			s := tuikittest.NewScreen(80, 12)
			f.Draw(s)
			calls := 0
			box.SetOnChange(func(bool) {
				calls++
				f.Reset()
				if reopen {
					f.Focus(true)
				}
			})
			f.HandleMouse(tcell.NewEventMouse(1, 1, tcell.Button1, 0))
			want := Row(nil)
			if reopen {
				want = first
			}
			if f.FocusedRow() != want {
				t.Fatal("the old mouse dispatch restored focus after Reset")
			}
			f.Draw(s)
			f.HandleMouse(tcell.NewEventMouse(1, 1, tcell.Button1, 0))
			if calls != 1 {
				t.Fatal("held motion retriggered the callback after Reset")
			}
			f.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			f.Focus(true)
			f.Draw(s)
			f.HandleMouse(tcell.NewEventMouse(1, 1, tcell.Button1, 0))
			if calls != 2 {
				t.Fatal("the checkbox refused a fresh press after release")
			}
		})
	}
}

func TestFormResetDuringRightClickPreservesNewFocus(t *testing.T) {
	grid := controls.NewDataGrid()
	grid.SetData([]string{"Value"}, [][]string{{"one"}, {"two"}})
	grid.SetCellCursor(true)
	first, row := Text("Name", "", 20), NewGridRow(grid, 6)
	f := NewForm(first, row)
	f.SetBounds(0, 0, 60, 10)
	f.Focus(true)
	f.Draw(tuikittest.NewScreen(80, 14))
	grid.OnSelectRow = func(int) {
		f.Reset()
		f.Focus(true)
	}
	f.HandleMouse(tcell.NewEventMouse(grid.Bounds().X+1, grid.Bounds().Y+3, tcell.Button2, 0))
	if f.FocusedRow() != first || grid.OverlayActive() {
		t.Fatal("the old right-click dispatch restored grid focus or opened a stale menu")
	}
}

func TestFormDirtyRevert(t *testing.T) {
	text := Text("Name", "orig", 10)
	check := Check("Enable", false)
	f := NewForm(text, check)
	if f.Dirty() {
		t.Fatal("freshly built form reports Dirty() = true")
	}
	text.SetValue("orig") // baseline set via constructor already, this is a no-op sanity check
	text.field.SetValue("changed")
	if !f.Dirty() {
		t.Fatal("Dirty() = false after changing a TextRow's value")
	}
	f.Revert()
	if f.Dirty() {
		t.Fatal("Dirty() = true after Revert()")
	}
	if got := text.Value(); got != "orig" {
		t.Fatalf("Value() after Revert() = %q, want %q", got, "orig")
	}
}

func TestIntRowValidatesRange(t *testing.T) {
	row := Int("Max", 10, 0, 100, "MB")
	f := NewForm(row)
	if err := f.Validate(); err != nil {
		t.Fatalf("Validate() on an unchanged Int row = %v, want nil (not dirty)", err)
	}
	row.field.SetValue("500")
	if err := f.Validate(); err == nil {
		t.Fatal("Validate() with 500 (max 100) = nil, want a range error")
	}
	row.field.SetValue("50")
	if err := f.Validate(); err != nil {
		t.Fatalf("Validate() with 50 (in range) = %v, want nil", err)
	}
	row.field.SetValue("not-a-number")
	if err := f.Validate(); err == nil {
		t.Fatal("Validate() with a non-numeric value = nil, want an error")
	}
}

// An Int row takes digits only, and a '-' only when its range goes negative.
func TestIntRowInputKind(t *testing.T) {
	if k := Int("Max", 10, 0, 100, "MB").field.InputKind(); k != widgets.InputDigits {
		t.Errorf("non-negative Int kind = %d, want InputDigits", k)
	}
	if k := Int("Offset", 0, -10, 10, "").field.InputKind(); k != widgets.InputInteger {
		t.Errorf("signed Int kind = %d, want InputInteger", k)
	}
}

func TestFormCopyTextPerRowKind(t *testing.T) {
	static := Static("Name", "srv01")
	text := Text("Owner", "sa", 10)
	check := Check("Flag", true)
	radio := Radio("Mode", []string{"A", "B"}, 1)

	for _, tc := range []struct {
		name string
		row  Row
		want string
	}{
		{"static", static, "srv01"},
		{"text", text, "sa"},
		{"check", check, "true"},
		{"radio", radio, "B"},
	} {
		f := NewForm(tc.row)
		f.SetBounds(0, 0, 60, 10)
		f.Focus(true)
		got, ok := f.CopyText()
		if !ok {
			t.Errorf("%s: CopyText() ok = false, want true", tc.name)
		}
		if got != tc.want {
			t.Errorf("%s: CopyText() = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestFormTabMovesFocusAndReportsWalkOff(t *testing.T) {
	f := NewForm(Static("A", "1"), Static("B", "2"))
	f.SetBounds(0, 0, 60, 10)
	f.Focus(true)
	if !f.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone)) {
		t.Fatal("Tab from first row = false, want true (moved to second row)")
	}
	// Tab off the last row: Form itself can't move further, so HandleKey
	// must return false — the signal PropertySheet uses to shift zones.
	if f.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone)) {
		t.Fatal("Tab off the last row = true, want false")
	}
}

func TestGridRowDirtyDelegatesToHooks(t *testing.T) {
	dirty := false
	reverted := false
	gr := &GridRow{
		DirtyFn:  func() bool { return dirty },
		RevertFn: func() { reverted = true },
	}
	if gr.Dirty() {
		t.Fatal("Dirty() = true before DirtyFn returns true")
	}
	dirty = true
	if !gr.Dirty() {
		t.Fatal("Dirty() = false after DirtyFn returns true")
	}
	gr.Revert()
	if !reverted {
		t.Fatal("Revert() did not call RevertFn")
	}
}

// TestFormClickReachesRowWhereAScrolledOutGridWas: a focused grid scrolled out
// of view keeps the rect it was last drawn at, and must not claim a press on
// the row now drawn there (W14: the Database Mail Accounts grid swallowed
// every click on the Authentication radio below it).
func TestFormClickReachesRowWhereAScrolledOutGridWas(t *testing.T) {
	g := controls.NewDataGrid()
	g.SetData([]string{"Name"}, [][]string{{"a"}, {"b"}})
	g.SetCellCursor(true)
	rows := []Row{NewGridRow(g, 5), Static("Label", "value"), Static("Label", "value"), Static("Label", "value")}
	check := Check("Enabled", false)
	rows = append(rows, check)
	for range 12 {
		rows = append(rows, Static("Label", "value"))
	}
	f := NewForm(rows...)
	f.SetBounds(0, 0, 60, 10)
	scr := tuikittest.NewScreen(60, 30)
	f.Draw(scr)
	press := func(x, y int) {
		f.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone))
		f.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, tcell.ModNone))
		f.Draw(scr)
	}
	press(3, f.bands[0].y+2)
	if _, ok := f.FocusedRow().(*GridRow); !ok {
		t.Fatalf("focused %T after a click on the grid, want the grid", f.FocusedRow())
	}
	f.HandleMouse(tcell.NewEventMouse(5, 5, tcell.WheelDown, tcell.ModNone))
	f.Draw(scr)
	y := -1
	for _, b := range f.bands {
		switch b.row {
		case 0:
			t.Fatal("the grid is still on screen; the test needs it scrolled out")
		case 4:
			y = b.y
		}
	}
	if y < 0 || y >= 5 {
		t.Fatalf("checkbox at y=%d, want it inside the grid's old band 0..4", y)
	}
	press(2, y)
	if !check.Checked() {
		t.Errorf("the click went to the scrolled-out grid (focused %T), not the checkbox", f.FocusedRow())
	}
}

// TestFormWheelOverAnOpenDropdownScrollsTheList: the open list lies over the
// grid row below it, and the wheel went to the row under the pointer, so the
// hidden grid scrolled while the list stayed put. The focused row's overlay
// gets the wheel first, and neither the grid nor the form moves.
func TestFormWheelOverAnOpenDropdownScrollsTheList(t *testing.T) {
	items := make([]string, 100)
	for i := range items {
		items[i] = fmt.Sprintf("login%03d", i)
	}
	sel := Select("Owner", items, 0)
	g := controls.NewDataGrid()
	gridRows := make([][]string, 50)
	for i := range gridRows {
		gridRows[i] = []string{fmt.Sprint(i)}
	}
	g.SetData([]string{"N"}, gridRows)
	rows := []Row{sel, NewGridRow(g, 8)}
	for range 20 {
		rows = append(rows, Static("Label", "value"))
	}
	f := NewForm(rows...)
	f.SetBounds(0, 0, 60, 12)
	scr := tuikittest.NewScreen(60, 12)
	f.Focus(true)
	f.Draw(scr)
	if !f.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone)) || !f.OverlayActive() {
		t.Fatal("setup: Enter did not open the Owner list")
	}
	f.Draw(scr)
	f.DrawOverlay(scr)
	listX := -1
	for x := range 60 {
		if scr.RuneAt(x, f.bands[0].y) == '[' {
			listX = x + 2
			break
		}
	}
	if listX < 0 {
		t.Fatal("setup: no dropdown box drawn on the Owner row")
	}
	listY := f.bands[1].y + 2 // over the grid's band
	formScroll := f.scroll
	if !f.HandleMouse(tcell.NewEventMouse(listX, listY, tcell.WheelDown, tcell.ModNone)) {
		t.Fatal("wheel over the open list = false, want true")
	}
	if g.ScrollRow() != 0 || f.scroll != formScroll {
		t.Fatalf("grid scrollRow=%d form scroll=%d after the wheel, want both unmoved", g.ScrollRow(), f.scroll)
	}
	f.Draw(scr)
	f.DrawOverlay(scr)
	f.HandleMouse(tcell.NewEventMouse(listX, f.bands[0].y+1, tcell.Button1, tcell.ModNone))
	if sel.Selected() != core.WheelRows {
		t.Fatalf("click on the list's first row picked %d, want %d (the wheel scrolled it by one tick)", sel.Selected(), core.WheelRows)
	}
}

// heightCounter is a Row counting its Height calls.
type heightCounter struct {
	Row
	calls int
}

func (r *heightCounter) Height(w int) int { r.calls++; return r.Row.Height(w) }

// TestFormMeasuresEachRowOncePerWidthPerDraw: Draw walks the rows for the
// scrollbar, the scroll clamp and the layout, and used to ask each row its
// Height on every walk — a Note's being a whole word-wrap. Once per width is
// the bound: twice for a form that needs its scrollbar, measured with and
// without that column.
func TestFormMeasuresEachRowOncePerWidthPerDraw(t *testing.T) {
	for _, tc := range []struct {
		name      string
		rows, h   int
		wantCalls int
	}{
		{"fits", 3, 20, 1},
		{"scrolls", 30, 10, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var counters []*heightCounter
			f := NewForm()
			for range tc.rows {
				c := &heightCounter{Row: Note("a note long enough to wrap at this width")}
				counters = append(counters, c)
				f.Add(c)
			}
			f.SetBounds(0, 0, 30, tc.h)
			f.Draw(tuikittest.NewScreen(30, tc.h))
			for i, c := range counters {
				if c.calls != tc.wantCalls {
					t.Errorf("row %d: Height called %d times in one Draw, want %d", i, c.calls, tc.wantCalls)
				}
			}
		})
	}
}

func TestFormPaneDrawsStaticRowsOnThePanelPropertyColours(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	theme.SetPalette(theme.Norton)
	for _, pane := range []bool{false, true} {
		f := NewForm(Static("Owner", "dbo"))
		f.SetAutoLabelWidth(true)
		f.SetReadOnly(true)
		f.SetPane(pane)
		f.SetBounds(0, 0, 30, 3)
		screen := tuikittest.NewScreen(30, 3)
		f.Draw(screen)
		label, value := theme.StyleDialogDim(), theme.StyleDialog()
		if pane {
			label, value = theme.StylePropertyPaneLabel(), theme.StylePropertyPane()
		}
		lx, ly, _ := screen.Find("Owner")
		vx, vy, _ := screen.Find("dbo")
		if _, st, _ := screen.Get(lx, ly); st != label {
			t.Errorf("pane=%v label style = %v, want %v", pane, st, label)
		}
		if _, st, _ := screen.Get(vx, vy); st != value {
			t.Errorf("pane=%v value style = %v, want %v", pane, st, value)
		}
		if _, st, _ := screen.Get(29, 2); st.GetBackground() != value.GetBackground() {
			t.Errorf("pane=%v ground = %v, want %v", pane, st.GetBackground(), value.GetBackground())
		}
	}
}
