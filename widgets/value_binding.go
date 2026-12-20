package widgets

import (
	"fmt"
	"slices"
)

type valueBinding[T comparable] struct {
	values []T
	label  func(T) string
}

func (b *valueBinding[T]) setValues(values []T) []string {
	b.values = slices.Clone(values)
	return b.labels()
}

func (b *valueBinding[T]) labels() []string {
	labels := make([]string, len(b.values))
	for i, value := range b.values {
		if b.label == nil {
			labels[i] = fmt.Sprint(value)
		} else {
			labels[i] = b.label(value)
		}
	}
	return labels
}

func (b *valueBinding[T]) selected(index int) (T, bool) {
	if index >= 0 && index < len(b.values) {
		return b.values[index], true
	}
	var zero T
	return zero, false
}

func (b *valueBinding[T]) selectValue(value T, setSelected func(int)) bool {
	index := slices.Index(b.values, value)
	if index < 0 {
		return false
	}
	setSelected(index)
	return true
}

func (b *valueBinding[T]) onChange(handler *func(T)) func(int) {
	return func(index int) {
		if value, ok := b.selected(index); ok && *handler != nil {
			(*handler)(value)
		}
	}
}
