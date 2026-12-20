package widgets

import "slices"

// RadioBoxBinding connects typed options to an actual RadioBox. The field owns
// the sole selected index, focus and input; the binding owns options and OnChange.
type RadioBoxBinding[T comparable] struct {
	field   *RadioBox
	options valueBinding[T]

	// OnChange fires only when user input changes the actual field's selection.
	OnChange func(T)
}

// BindRadioBox installs a typed option snapshot. A nil label uses fmt.Sprint.
func BindRadioBox[T comparable](field *RadioBox, values []T, label func(T) string) *RadioBoxBinding[T] {
	b := &RadioBoxBinding[T]{field: field, options: valueBinding[T]{label: label}}
	b.SetValues(values)
	field.OnChange = b.options.onChange(&b.OnChange)
	return b
}

// SetValues silently replaces the options, selecting the first and clearing
// per-option gates. It retains the actual field's group state and held input.
func (b *RadioBoxBinding[T]) SetValues(values []T) {
	b.field.SetOptions(b.options.setValues(values))
}

// Selected distinguishes an actual zero-valued option from an empty group.
func (b *RadioBoxBinding[T]) Selected() (T, bool) {
	return b.options.selected(b.field.Selected())
}

// Select silently selects the first matching value, even when disabled.
// A missing value leaves the selection unchanged; fallback is host policy.
func (b *RadioBoxBinding[T]) Select(value T) bool {
	return b.options.selectValue(value, b.field.SetSelected)
}

// SetOptionEnabled silently changes the first matching option's eligibility
// without moving selection. It returns false for a missing value.
func (b *RadioBoxBinding[T]) SetOptionEnabled(value T, enabled bool) bool {
	index := slices.Index(b.options.values, value)
	if index < 0 {
		return false
	}
	b.field.SetOptionEnabled(index, enabled)
	return true
}

// OptionEnabled reports the first matching option's eligibility, independently
// of the actual field's group enablement. Missing values are not enabled.
func (b *RadioBoxBinding[T]) OptionEnabled(value T) bool {
	return b.field.OptionEnabled(slices.Index(b.options.values, value))
}
