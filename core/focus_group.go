package core

import (
	"slices"

	"github.com/gdamore/tcell/v3"
)

// FocusStop binds a stable identity to an actual child. Available supplies
// visibility or host eligibility, not the child's enabled-field policy.
type FocusStop[T comparable] struct {
	ID        T
	Control   Focusable
	Available func() bool
}

// FocusGroup owns nonmodal child focus. Tab leaves at either boundary unless
// Wrap is set. Boundary traversal prepares the opposite entry for the next visit.
// The zero value is an unfocused empty group.
type FocusGroup[T comparable] struct {
	Wrap     bool
	stops    []FocusStop[T]
	selected T
	focused  bool
}

// SetStops rebinds borrowed children without blurring the retained target.
func (g *FocusGroup[T]) SetStops(stops ...FocusStop[T]) {
	for _, old := range g.stops {
		if old.Control != nil && !slices.ContainsFunc(stops, func(s FocusStop[T]) bool {
			return s.Control == old.Control
		}) {
			old.Control.Focus(false)
		}
	}
	g.stops = slices.Clone(stops)
	g.Sync()
}

func (g *FocusGroup[T]) Focused() bool { return g.focused }
func (g *FocusGroup[T]) Selected() T   { return g.selected }

func (g *FocusGroup[T]) Focus(on bool) {
	g.focused = on
	g.Sync()
}

func (g *FocusGroup[T]) available(i int) bool {
	s := g.stops[i]
	if b, ok := s.Control.(Bounded); ok {
		r := b.Bounds()
		if r.W <= 0 || r.H <= 0 {
			return false
		}
	}
	return s.Control != nil && (s.Available == nil || s.Available())
}

func (g *FocusGroup[T]) index() int {
	first := -1
	for i, s := range g.stops {
		if g.available(i) {
			if s.ID == g.selected {
				return i
			}
			if first < 0 {
				first = i
			}
		}
	}
	return first
}

// Sync normalizes eligibility and applies focus before input or drawing.
func (g *FocusGroup[T]) Sync() {
	index := g.index()
	if index >= 0 {
		g.selected = g.stops[index].ID
	} else {
		var zero T
		g.selected = zero
	}
	for i, s := range g.stops {
		if s.Control != nil && i != index {
			s.Control.Focus(false)
		}
	}
	if index >= 0 {
		g.stops[index].Control.Focus(g.focused)
	}
}

// Select accepts a visible stop without resetting the child's own selection.
func (g *FocusGroup[T]) Select(id T) {
	g.selected = id
	g.Sync()
}

// Child returns the selected eligible control, independently of outer focus.
func (g *FocusGroup[T]) Child() Focusable {
	if i := g.index(); i >= 0 {
		return g.stops[i].Control
	}
	return nil
}

func (g *FocusGroup[T]) enter(i int, reverse bool) {
	g.selected = g.stops[i].ID
	g.Sync()
	if child, ok := g.stops[i].Control.(interface{ FocusEntry(bool) }); ok {
		child.FocusEntry(reverse)
	}
}

func (g *FocusGroup[T]) FocusEntry(reverse bool) {
	start, dir := 0, 1
	if reverse {
		start, dir = len(g.stops)-1, -1
	}
	for i := start; i >= 0 && i < len(g.stops); i += dir {
		if g.available(i) {
			g.enter(i, reverse)
			return
		}
	}
	g.Sync()
}

// HandleNavigation traverses only plain Tab/Backtab. Hosts can offer a Form
// the key first while reserving Tab to leave an embedded editor.
func (g *FocusGroup[T]) HandleNavigation(ev *tcell.EventKey) bool {
	dir := TabDirection(ev)
	if dir == 0 {
		return false
	}
	g.Sync()
	cur := g.index()
	if cur < 0 {
		return false
	}
	for i := cur + dir; i >= 0 && i < len(g.stops); i += dir {
		if g.available(i) {
			g.enter(i, dir < 0)
			return true
		}
	}
	g.FocusEntry(dir < 0)
	return g.Wrap
}

// HandleKey offers the actual child first, then the group's traversal.
func (g *FocusGroup[T]) HandleKey(ev *tcell.EventKey) bool {
	g.Sync()
	if child, ok := g.Child().(KeyHandler); ok && child.HandleKey(ev) {
		return true
	}
	return g.HandleNavigation(ev)
}
