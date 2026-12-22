package widgets

import (
	"slices"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

// TestRadioBoxBoundaryArrowsNotConsumed pins down that Up at the first
// option (and Down at the last) falls through (return false) instead of
// being consumed as a no-op, so a caller like propsheet.Form can move focus
// to the next/previous row.
func TestRadioBoxBoundaryArrowsNotConsumed(t *testing.T) {
	r := NewRadioBox("", []string{"one", "two"})
	r.Focus(true)

	if r.HandleKey(tuikittest.Key(tcell.KeyUp, tcell.ModNone)) {
		t.Fatal("HandleKey(Up) at first option = true, want false")
	}

	if !r.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone)) {
		t.Fatal("HandleKey(Down) from first to second option = false, want true")
	}
	if r.Selected() != 0 {
		t.Fatalf("Down chose option %d; an arrow only moves the cursor", r.Selected())
	}

	if r.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone)) {
		t.Fatal("HandleKey(Down) at last option = true, want false")
	}
}

// See TestDisabledCheckBoxRefusesInput for the contract. SetSelected still
// works, which is what lets the Back Up Database dialog pin the group to Full
// on a Managed Instance rather than merely freezing whatever the user picked.
func TestDisabledRadioBoxRefusesInput(t *testing.T) {
	r := NewRadioBox("Backup Type:", []string{"Full", "Differential", "Transaction Log"})
	r.SetBounds(4, 2)
	r.Focus(true)
	r.SetSelected(1)
	r.SetEnabled(false)

	if r.Enabled() {
		t.Fatal("SetEnabled(false) did not take")
	}
	if r.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone)) {
		t.Error("a disabled radio group consumed Down")
	}
	// Row 2 is the label, so the options start at row 3.
	if r.HandleMouse(tuikittest.Mouse(5, 5, tcell.Button1)) {
		t.Error("a disabled radio group consumed a click")
	}
	if got := r.Selected(); got != 1 {
		t.Errorf("selection moved to %d on a disabled group", got)
	}

	r.SetSelected(0)
	if got := r.Selected(); got != 0 {
		t.Errorf("SetSelected was refused on a disabled group: got %d", got)
	}

	r.SetEnabled(true)
	if !r.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone)) || !r.HandleKey(tuikittest.Rune(' ')) || r.Selected() != 1 {
		t.Error("re-enabling did not restore input")
	}
}

// TestRadioBoxIgnoresAPressDraggedOntoIt — see the Button test of the same
// name.
func TestRadioBoxIgnoresAPressDraggedOntoIt(t *testing.T) {
	r := NewRadioBox("Backup Type:", []string{"Full", "Differential"})
	r.SetBounds(4, 2)
	// Row 2 is the label; "Differential" is row 4.
	if r.HandleMouse(tuikittest.Mouse(40, 4, tcell.Button1)) {
		t.Error("HandleMouse(press outside) = true, want false")
	}
	r.HandleMouse(tuikittest.Mouse(5, 4, tcell.Button1))
	if got := r.Selected(); got != 0 {
		t.Errorf("Selected() = %d after a press dragged onto an option, want 0", got)
	}

	r.HandleMouse(tuikittest.Mouse(5, 4, tcell.ButtonNone))
	r.SetEnabled(false)
	r.HandleMouse(tuikittest.Mouse(5, 4, tcell.Button1))
	r.SetEnabled(true)
	r.HandleMouse(tuikittest.Mouse(6, 4, tcell.Button1))
	if got := r.Selected(); got != 0 {
		t.Errorf("Selected() = %d after a press held across SetEnabled(true), want 0", got)
	}
}

// One greyed option leaves the rest live: arrows step over it, a boundary
// with only greyed options beyond it falls through like the real edge, a
// click on it is refused, and SetSelected still reaches it (the host pins).
func TestRadioBoxGreyedOptionIsSkipped(t *testing.T) {
	r := NewRadioBox("Backup Type:", []string{"Full", "Differential", "Transaction Log"})
	r.SetBounds(4, 2)
	r.Focus(true)
	r.SetOptionEnabled(1, false)

	if r.OptionEnabled(1) || !r.OptionEnabled(0) || !r.OptionEnabled(2) {
		t.Fatalf("OptionEnabled = %v %v %v, want true false true", r.OptionEnabled(0), r.OptionEnabled(1), r.OptionEnabled(2))
	}
	if !r.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone)) || !r.HandleKey(tuikittest.Rune(' ')) || r.Selected() != 2 {
		t.Errorf("Down from Full selected %d, want 2 — over the greyed option", r.Selected())
	}
	if !r.HandleKey(tuikittest.Key(tcell.KeyUp, tcell.ModNone)) || !r.HandleKey(tuikittest.Rune(' ')) || r.Selected() != 0 {
		t.Errorf("Up from 2 selected %d, want 0", r.Selected())
	}
	// Options start at row 3; Differential is row 4.
	if r.HandleMouse(tuikittest.Mouse(5, 4, tcell.Button1)) || r.Selected() != 0 {
		t.Errorf("a click on the greyed option was taken: selected %d", r.Selected())
	}

	r.SetOptionEnabled(2, false)
	if r.HandleKey(tuikittest.Key(tcell.KeyDown, tcell.ModNone)) {
		t.Error("Down with only greyed options below was consumed; it must fall through like the last option")
	}
	r.SetSelected(1)
	if r.Selected() != 1 {
		t.Error("SetSelected refused a greyed option")
	}
	r.SetOptionEnabled(1, true)
	if !r.OptionEnabled(1) {
		t.Error("SetOptionEnabled(1, true) did not restore it")
	}
}

// The arrows move the cursor alone, so stepping through a form past a group
// leaves it as it was; Space chooses, and a fresh focus starts on the choice.
func TestRadioBoxArrowsMoveTheCursorAndSpaceChooses(t *testing.T) {
	r := NewRadioBox("", []string{"Permissive", "Restrictive", "Other"})
	r.SetBounds(0, 0)
	var got []int
	r.OnChange = func(i int) { got = append(got, i) }
	key := func(k tcell.Key) bool { return r.HandleKey(tuikittest.Key(k, tcell.ModNone)) }
	space := func() bool { return r.HandleKey(tuikittest.Rune(' ')) }

	r.Focus(true)
	if space() || key(tcell.KeyEnter) {
		t.Error("a key on the chosen option was consumed; Enter there is the dialog's")
	}
	key(tcell.KeyDown)
	r.Focus(true) // a row's Draw repeats it every frame
	s := tuikittest.NewMockScreen(t, 20, 4)
	r.Draw(s)
	if mark, _, _ := s.Get(1, 0); mark != "o" {
		t.Errorf("mark on the chosen option = %q, want o", mark)
	}
	if mark, _, _ := s.Get(1, 1); mark != " " {
		t.Errorf("mark under the cursor = %q, want none", mark)
	}
	if _, st, _ := s.Get(4, 1); st != theme.StyleControlFocusLabel() {
		t.Error("the option under the cursor is not drawn focused")
	}
	if _, st, _ := s.Get(4, 0); st == theme.StyleControlFocusLabel() {
		t.Error("the chosen option is still drawn focused")
	}
	key(tcell.KeyDown)
	if key(tcell.KeyDown) || r.Selected() != 0 || len(got) != 0 {
		t.Fatalf("stepping past the group chose %d (OnChange %v)", r.Selected(), got)
	}

	r.Focus(false)
	r.Focus(true)
	if !key(tcell.KeyDown) || !space() || r.Selected() != 1 {
		t.Fatalf("Down, Space after a fresh focus chose %d, want 1", r.Selected())
	}
	if !key(tcell.KeyDown) || !key(tcell.KeyEnter) || r.Selected() != 2 {
		t.Fatalf("Enter off the choice left %d, want 2", r.Selected())
	}
	if !slices.Equal(got, []int{1, 2}) {
		t.Errorf("OnChange calls = %v, want [1 2]", got)
	}

	// A programmatic choice and a click take the cursor with them.
	r.SetSelected(0)
	key(tcell.KeyDown)
	space()
	r.HandleMouse(tuikittest.Press(1, 0))
	r.HandleMouse(tuikittest.Release(1, 0))
	if key(tcell.KeyUp) || r.Selected() != 0 {
		t.Error("the cursor did not follow the click to the first option")
	}

	// The host may pin a greyed option; Space does not choose one.
	r.SetOptionEnabled(1, false)
	r.SetSelected(1)
	r.SetSelected(0)
	key(tcell.KeyDown)
	r.SetOptionEnabled(2, false)
	if space() || r.Selected() != 0 {
		t.Error("Space chose an option greyed under the cursor")
	}
}

// Classic gives a radio's mark the check box's white cell, a focused mark the
// #3399FF focus colour and a focused option's label ordinary text; Default
// draws both in the accent as before.
func TestRadioBoxMarkCellAndFocusedLabelFollowThePalette(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	for _, p := range []theme.Palette{theme.Classic, theme.Default} {
		theme.SetPalette(p)
		r := NewRadioBox("", []string{"Full", "Differential"})
		r.SetBounds(0, 0)
		r.Focus(true)
		s := tuikittest.NewMockScreen(t, 20, 4)
		r.Draw(s)
		y := r.optionsY()
		_, mark, _ := s.Get(1, y)
		_, label, _ := s.Get(4, y)
		if mark != theme.StyleControlMark(theme.StyleControlFocusMark()) {
			t.Errorf("mark cell = %v, want the check box mark style", mark)
		}
		if label != theme.StyleControlFocusLabel() {
			t.Errorf("focused label = %v, want StyleControlFocusLabel", label)
		}
	}
	theme.SetPalette(theme.Classic)
	if theme.StyleControlFocusLabel().GetForeground() != theme.Classic.Text ||
		theme.StyleControlMark(theme.StyleDialog()).GetBackground() != theme.Classic.ControlMarkBg ||
		theme.StyleControlFocusMark().GetForeground() != theme.Classic.InputFocused {
		t.Error("Classic: focused label must be text-coloured and the mark cell ControlMarkBg")
	}
}
