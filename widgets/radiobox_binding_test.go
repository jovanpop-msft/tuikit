package widgets

import (
	"slices"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestRadioBoxBindingUsesOfferedIdentityAndActualSelection(t *testing.T) {
	field := NewRadioBox("Choice", nil)
	field.Focus(true)
	values := []int{30, 7, 90}
	b := BindRadioBox(field, values, func(int) string { return "same label" })
	values[0] = 999
	var changed []int
	b.OnChange = func(value int) { changed = append(changed, value) }
	if value, ok := b.Selected(); !ok || value != 30 {
		t.Fatal("binding borrowed the caller's offers")
	}
	if !field.HandleKey(tuikittest.Key(tcell.KeyDown, 0)) || !field.HandleKey(tuikittest.Rune(' ')) {
		t.Fatal("actual field refused the next option")
	}
	if value, ok := b.Selected(); !ok || value != 7 || !slices.Equal(changed, []int{7}) {
		t.Fatal("duplicate labels replaced offered identity")
	}
	if !b.Select(90) || field.Selected() != 2 || b.Select(404) {
		t.Fatal("typed selection did not reach the actual field or accepted a missing value")
	}
	if len(changed) != 1 {
		t.Fatal("programmatic selection emitted a change")
	}
	field.SetSelected(0)
	if value, _ := b.Selected(); value != 30 {
		t.Fatal("binding kept a second selected state")
	}
	b.SetValues([]int{0, 7})
	if value, ok := b.Selected(); !ok || value != 0 {
		t.Fatal("a present zero value became absent")
	}
	b.SetValues(nil)
	if _, ok := b.Selected(); ok || b.Select(0) || len(changed) != 1 {
		t.Fatal("empty replacement retained an offer or emitted a change")
	}
}

func TestRadioBoxBindingEligibilityFollowsValuesWithoutChoosingFallback(t *testing.T) {
	field := NewRadioBox("", nil)
	field.Focus(true)
	b := BindRadioBox(field, []string{"log", "full", "diff"}, nil)
	changes := 0
	b.OnChange = func(string) { changes++ }
	if !b.SetOptionEnabled("full", false) || b.OptionEnabled("full") ||
		b.SetOptionEnabled("missing", false) || b.OptionEnabled("missing") {
		t.Fatal("eligibility did not follow offered identity")
	}
	if !field.HandleKey(tuikittest.Key(tcell.KeyDown, 0)) || !field.HandleKey(tuikittest.Rune(' ')) || field.Selected() != 2 {
		t.Fatal("actual keyboard did not skip the disabled middle value")
	}
	b.SetOptionEnabled("diff", false)
	if value, _ := b.Selected(); value != "diff" || changes != 1 {
		t.Fatal("disabling a value chose host fallback or emitted a change")
	}
	if !b.Select("full") || field.Selected() != 1 {
		t.Fatal("host could not pin a disabled value")
	}
	field.SetEnabled(false)
	b.SetValues([]string{"diff", "full", "log"})
	if field.Enabled() || !field.Focused() || !b.OptionEnabled("full") ||
		!b.OptionEnabled("diff") || field.HandleKey(tuikittest.Key(tcell.KeyDown, 0)) {
		t.Fatal("replacement retained positional gates or reset actual group state")
	}
	if changes != 1 {
		t.Fatal("silent field updates emitted a change")
	}
}

func TestRadioBoxBindingReplacementRetainsHeldPressAndRendering(t *testing.T) {
	field := NewRadioBox("Choice", nil)
	field.SetBounds(2, 1)
	field.Focus(true)
	b := BindRadioBox(field, []int{1, 2}, nil)
	var changed []int
	b.OnChange = func(value int) { changed = append(changed, value) }
	field.HandleMouse(tuikittest.Mouse(3, 3, tcell.Button1))
	if value, _ := b.Selected(); value != 2 {
		t.Fatal("setup: actual press did not choose the second value")
	}
	b.SetValues([]int{11, 22})
	field.HandleMouse(tuikittest.Mouse(4, 3, tcell.Button1))
	if value, _ := b.Selected(); value != 11 || !slices.Equal(changed, []int{2}) {
		t.Fatal("source replacement replayed the old held press")
	}
	s := tuikittest.NewScreen(40, 8)
	field.Draw(s)
	if _, _, ok := s.Find("(o) 11"); !ok {
		t.Fatal("actual renderer did not draw the replacement's selected value")
	}
	_, selectedStyle, _ := s.Get(2, 2)
	if selectedStyle != theme.StyleDialogAccent() || field.Bounds().X != 2 || !field.Focused() {
		t.Fatal("binding replaced actual geometry or focus styling")
	}
	field.HandleMouse(tuikittest.Mouse(39, 7, tcell.ButtonNone))
	field.HandleMouse(tuikittest.Mouse(3, 3, tcell.Button1))
	if value, _ := b.Selected(); value != 22 || !slices.Equal(changed, []int{2, 22}) {
		t.Fatal("the first fresh choice after an outside release did not work")
	}
}

func TestRadioBoxSetOptionsOwnsLabelsAndClearsOldGates(t *testing.T) {
	field := NewRadioBox("", []string{"old", "other"})
	field.SetOptionEnabled(1, false)
	field.SetSelected(1)
	labels := []string{"new", "next", "last"}
	field.SetOptions(labels)
	labels[0] = "borrowed label"
	s := tuikittest.NewScreen(40, 8)
	field.Draw(s)
	if _, _, ok := s.Find("(o) new"); !ok || field.Selected() != 0 || !field.OptionEnabled(1) {
		t.Fatal("replacement borrowed labels or retained selection/positional gates")
	}
}
