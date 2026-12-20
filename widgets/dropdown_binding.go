package widgets

// DropDownBinding connects typed options to an actual DropDown. The field's
// selected index remains the only selection state. The binding owns its items
// and OnChange; callers keep using the actual field for layout and input.
type DropDownBinding[T comparable] struct {
	field   *DropDown
	options valueBinding[T]

	// OnChange follows the field's browsing semantics: arrows in an open list
	// notify immediately, not only on Enter. Programmatic setters are silent.
	OnChange func(T)
}

// BindDropDown installs a typed option snapshot, resetting selection exactly as
// DropDown.SetItems does. A nil label formats values with fmt.Sprint.
func BindDropDown[T comparable](field *DropDown, values []T, label func(T) string) *DropDownBinding[T] {
	b := &DropDownBinding[T]{field: field, options: valueBinding[T]{label: label}}
	b.SetValues(values)
	field.OnChange = b.options.onChange(&b.OnChange)
	return b
}

// SetValues replaces options without firing OnChange. It closes the field's
// old popup and resets to the first option, or an absent selection when empty.
func (b *DropDownBinding[T]) SetValues(values []T) {
	b.field.SetItems(b.options.setValues(values))
}

// RefreshLabels silently rebuilds labels without changing the offered values or
// selected index. Like SetValues, it closes the old popup.
func (b *DropDownBinding[T]) RefreshLabels() {
	selected := b.field.Selected()
	b.field.SetItems(b.options.labels())
	b.field.SetSelected(selected)
}

// Selected distinguishes an actual zero-valued option from an empty field.
func (b *DropDownBinding[T]) Selected() (T, bool) {
	return b.options.selected(b.field.Selected())
}

// Select silently selects the first matching value. A missing value leaves the
// selection unchanged; fallback and unavailable-value policy belong to the host.
func (b *DropDownBinding[T]) Select(value T) bool {
	return b.options.selectValue(value, b.field.SetSelected)
}
