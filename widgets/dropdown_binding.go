package widgets

import (
	"fmt"
	"slices"
)

// DropDownBinding connects typed options to an actual DropDown. The field's
// selected index remains the only selection state. The binding owns its items
// and OnChange; callers keep using the actual field for layout and input.
type DropDownBinding[T comparable] struct {
	field  *DropDown
	values []T
	label  func(T) string

	// OnChange follows the field's browsing semantics: arrows in an open list
	// notify immediately, not only on Enter. Programmatic setters are silent.
	OnChange func(T)
}

// BindDropDown installs a typed option snapshot, resetting selection exactly as
// DropDown.SetItems does. A nil label formats values with fmt.Sprint.
func BindDropDown[T comparable](field *DropDown, values []T, label func(T) string) *DropDownBinding[T] {
	b := &DropDownBinding[T]{field: field, label: label}
	b.SetValues(values)
	field.OnChange = func(index int) {
		if index >= 0 && index < len(b.values) && b.OnChange != nil {
			b.OnChange(b.values[index])
		}
	}
	return b
}

// SetValues replaces options without firing OnChange. It closes the field's
// old popup and resets to the first option, or an absent selection when empty.
func (b *DropDownBinding[T]) SetValues(values []T) {
	b.values = slices.Clone(values)
	b.setItems()
}

// RefreshLabels silently rebuilds labels without changing the offered values or
// selected index. Like SetValues, it closes the old popup.
func (b *DropDownBinding[T]) RefreshLabels() {
	selected := b.field.Selected()
	b.setItems()
	b.field.SetSelected(selected)
}

func (b *DropDownBinding[T]) setItems() {
	items := make([]string, len(b.values))
	for i, value := range b.values {
		if b.label == nil {
			items[i] = fmt.Sprint(value)
		} else {
			items[i] = b.label(value)
		}
	}
	b.field.SetItems(items)
}

// Selected distinguishes an actual zero-valued option from an empty field.
func (b *DropDownBinding[T]) Selected() (T, bool) {
	if index := b.field.Selected(); index >= 0 && index < len(b.values) {
		return b.values[index], true
	}
	var zero T
	return zero, false
}

// Select silently selects the first matching value. A missing value leaves the
// selection unchanged; fallback and unavailable-value policy belong to the host.
func (b *DropDownBinding[T]) Select(value T) bool {
	index := slices.Index(b.values, value)
	if index < 0 {
		return false
	}
	b.field.SetSelected(index)
	return true
}
