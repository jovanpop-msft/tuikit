package widgets

import (
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

func TestDropDownBindingUsesTypedValuesDuringNativeBrowsing(t *testing.T) {
	field := NewDropDown("Choice ", nil, 12)
	offered := []int{0, 7, 9}
	binding := BindDropDown(field, offered, func(int) string { return "same label" })
	var changed []int
	binding.OnChange = func(value int) { changed = append(changed, value) }
	offered[1] = 88
	field.Focus(true)
	screen := tuikittest.NewScreen(45, 12)
	field.SetBounds(2, 1)
	field.Draw(screen)
	if !strings.Contains(rowText(screen, 2, 1, 25), "same label") {
		t.Fatal("binding did not populate the real dropdown")
	}
	field.HandleKey(tuikittest.Key(tcell.KeyF4, 0))
	field.DrawOverlay(screen)
	field.HandleKey(tuikittest.Key(tcell.KeyDown, 0))
	value, present := binding.Selected()
	if !field.OverlayActive() || !present || value != 7 || !slices.Equal(changed, []int{7}) {
		t.Fatalf("browsing confused labels/indexes, aliased options or delayed notification: %d,%v %v", value, present, changed)
	}
	field.HandleKey(tuikittest.Key(tcell.KeyEscape, 0))
	if field.OverlayActive() || !slices.Equal(changed, []int{7}) {
		t.Fatal("Escape changed the existing immediate-browsing contract")
	}
	if !binding.Select(0) || binding.Select(123) {
		t.Fatal("typed selection did not distinguish an offered zero from a missing value")
	}
	value, present = binding.Selected()
	if !present || value != 0 || !slices.Equal(changed, []int{7}) {
		t.Fatal("programmatic selection fired an event or missing value replaced zero")
	}
	binding.SetValues(nil)
	if _, present := binding.Selected(); present || field.OverlayActive() || len(changed) != 1 {
		t.Fatal("empty replacement retained a selection or emitted an event")
	}
	binding.SetValues([]int{9, 0, 7})
	binding.Select(7)
	field.HandleKey(tuikittest.Key(tcell.KeyF4, 0))
	field.HandleKey(tuikittest.Key(tcell.KeyHome, 0))
	if value, present := binding.Selected(); !present || value != 9 || !slices.Equal(changed, []int{7, 9}) {
		t.Fatal("reordered/recovered options did not map native input to typed values")
	}
}

func TestDropDownBindingReplacementRetainsOriginalHeldPress(t *testing.T) {
	field := NewDropDown("", nil, 12)
	binding := BindDropDown(field, []int{1, 2}, nil)
	var changed []int
	binding.OnChange = func(value int) { changed = append(changed, value) }
	field.Focus(true)
	field.SetBounds(2, 2)
	screen := tuikittest.NewScreen(40, 15)
	field.Draw(screen)
	field.HandleMouse(tcell.NewEventMouse(3, 2, tcell.Button1, 0))
	if !field.OverlayActive() {
		t.Fatal("setup: real field press did not open its list")
	}

	binding.SetValues([]int{20, 10})
	field.Draw(screen)
	field.HandleMouse(tcell.NewEventMouse(3, 2, tcell.Button1, 0))
	if field.OverlayActive() || len(changed) != 0 {
		t.Fatal("held press reopened/reselected replacement options")
	}
	field.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	field.HandleMouse(tcell.NewEventMouse(3, 2, tcell.Button1, 0))
	field.HandleMouse(tcell.NewEventMouse(3, 2, tcell.ButtonNone, 0))
	field.DrawOverlay(screen)
	field.HandleMouse(tcell.NewEventMouse(3, 4, tcell.Button1, 0))
	field.HandleMouse(tcell.NewEventMouse(3, 4, tcell.ButtonNone, 0))
	if value, present := binding.Selected(); !present || value != 10 || !slices.Equal(changed, []int{10}) {
		t.Fatalf("fresh mouse selection did not recover after replacement: %v", changed)
	}
}

func TestDropDownBindingRefreshLabelsPreservesSelectionAndHeldPress(t *testing.T) {
	field := NewDropDown("", nil, 12)
	prefix := "old"
	binding := BindDropDown(field, []int{0, 7}, func(value int) string {
		return prefix + strings.Repeat("!", value)
	})
	binding.Select(7)
	changes := 0
	binding.OnChange = func(int) { changes++ }
	field.Focus(true)
	field.SetBounds(2, 2)
	screen := tuikittest.NewScreen(40, 15)
	field.Draw(screen)
	field.HandleMouse(tcell.NewEventMouse(3, 2, tcell.Button1, 0))
	if !field.OverlayActive() {
		t.Fatal("setup: popup did not open")
	}
	prefix = "new"
	binding.RefreshLabels()
	field.Draw(screen)
	if value, present := binding.Selected(); !present || value != 7 ||
		field.Value() != "new!!!!!!!" || changes != 0 || field.OverlayActive() {
		t.Fatalf("relabel changed identity, notified, retained popup or kept old label: %d,%v %q",
			value, present, field.Value())
	}
	field.HandleMouse(tcell.NewEventMouse(3, 2, tcell.Button1, 0))
	if field.OverlayActive() {
		t.Fatal("held press reopened relabelled popup")
	}
	field.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	field.HandleMouse(tcell.NewEventMouse(3, 2, tcell.Button1, 0))
	field.HandleMouse(tcell.NewEventMouse(3, 2, tcell.ButtonNone, 0))
	field.DrawOverlay(screen)
	field.HandleMouse(tcell.NewEventMouse(3, 3, tcell.Button1, 0))
	field.HandleMouse(tcell.NewEventMouse(3, 3, tcell.ButtonNone, 0))
	if value, present := binding.Selected(); !present || value != 0 || changes != 1 {
		t.Fatal("fresh selection did not recover after label refresh")
	}
	binding.SetValues(nil)
	binding.RefreshLabels()
	if _, present := binding.Selected(); present || changes != 1 {
		t.Fatal("empty refresh invented a value or notification")
	}
}

func TestTypedFieldBindingsKeepFirstMatchAndLiveCallbacks(t *testing.T) {
	type typedBinding interface {
		SetValues([]int)
		Selected() (int, bool)
		Select(int) bool
	}
	for _, name := range []string{"dropdown", "radio"} {
		t.Run(name, func(t *testing.T) {
			var binding typedBinding
			var selected func() int
			var notify func(int)
			var onChange *func(int)
			if name == "dropdown" {
				field := NewDropDown("", nil, 12)
				b := BindDropDown(field, []int{7, 0, 7}, nil)
				binding, selected, notify, onChange = b, field.Selected, field.OnChange, &b.OnChange
			} else {
				field := NewRadioBox("", nil)
				b := BindRadioBox(field, []int{7, 0, 7}, nil)
				binding, selected, notify, onChange = b, field.Selected, field.OnChange, &b.OnChange
			}
			notify(1)
			if !binding.Select(0) || selected() != 1 || !binding.Select(7) || selected() != 0 {
				t.Fatal("selection did not use the first matching offer in the actual field")
			}
			if binding.Select(404) || selected() != 0 {
				t.Fatal("a missing value changed the actual selection")
			}
			var changes []int
			*onChange = func(value int) {
				changes = append(changes, value)
				binding.SetValues(nil)
			}
			notify(-1)
			notify(3)
			if len(changes) != 0 {
				t.Fatal("an out-of-range event reached the callback")
			}
			notify(2)
			notify(0)
			if _, present := binding.Selected(); present || !slices.Equal(changes, []int{7}) {
				t.Fatal("reentrant replacement retained options or replayed an empty-field event")
			}
			binding.SetValues([]int{7, 0, 7})
			if !slices.Equal(changes, []int{7}) {
				t.Fatal("programmatic replacement emitted a change")
			}
			*onChange = nil
			notify(1)
			*onChange = func(value int) { changes = append(changes, value) }
			notify(1)
			if !slices.Equal(changes, []int{7, 0}) {
				t.Fatal("callback replacement or a zero-valued offer was lost")
			}
		})
	}
}
