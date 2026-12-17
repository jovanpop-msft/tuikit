package controls

import (
	"iter"
	"slices"
)

// HierarchyProjection projects a borrowed, replayable forest into visible rows.
// Keys must be unique stable identities, not labels or row indexes. Children
// returns nil for a leaf. Sources must be acyclic and used on the UI goroutine.
//
// Unlike TreeModel it requires no TreeView, node registration or lazy-loading
// lifecycle. It owns only expansion and projection; the caller retains typed
// records, rendering, input policy and its actual grid.
type HierarchyProjection[K comparable, T any] struct {
	Key      func(T) K
	Children func(T) iter.Seq[T]

	roots    iter.Seq[T]
	rows     []T
	expanded map[K]bool
}

// Rebuild replaces the borrowed forest and projects its current expansion.
// Capture the selected key before mutating a source, then Resolve it afterwards.
// No all-row identity snapshot or hidden-node index is retained.
func (p *HierarchyProjection[K, T]) Rebuild(roots iter.Seq[T]) {
	p.roots = roots
	clear(p.rows)
	p.rows = p.rows[:0]
	var walk func(iter.Seq[T])
	walk = func(nodes iter.Seq[T]) {
		if nodes == nil {
			return
		}
		for node := range nodes {
			p.rows = append(p.rows, node)
			if p.Expanded(p.Key(node)) && p.Children != nil {
				walk(p.Children(node))
			}
		}
	}
	walk(roots)
}

// Rows is the read-only visible projection, valid until the next Rebuild.
func (p *HierarchyProjection[K, T]) Rows() []T { return p.rows }

func (p *HierarchyProjection[K, T]) Expanded(key K) bool { return p.expanded[key] }

// SetExpanded changes expansion for the next Rebuild. Missing keys are retained
// so temporarily filtered records recover their prior expansion.
func (p *HierarchyProjection[K, T]) SetExpanded(key K, open bool) {
	if !open {
		delete(p.expanded, key)
		return
	}
	if p.expanded == nil {
		p.expanded = make(map[K]bool)
	}
	p.expanded[key] = true
}

// ExpandAll replaces expansion for the current forest; call Rebuild afterwards.
func (p *HierarchyProjection[K, T]) ExpandAll(open bool) {
	p.expanded = nil
	if !open || p.Children == nil {
		return
	}
	var walk func(iter.Seq[T])
	walk = func(nodes iter.Seq[T]) {
		if nodes == nil {
			return
		}
		for node := range nodes {
			if children := p.Children(node); children != nil {
				p.SetExpanded(p.Key(node), true)
				walk(children)
			}
		}
	}
	walk(p.roots)
}

// Path finds a record's current ancestry, outermost first and including itself,
// even when it is hidden. Missing records return nil.
func (p *HierarchyProjection[K, T]) Path(key K) []T {
	var path []T
	var find func(iter.Seq[T]) bool
	find = func(nodes iter.Seq[T]) bool {
		if nodes == nil {
			return false
		}
		for node := range nodes {
			path = append(path, node)
			if p.Key(node) == key || (p.Children != nil && find(p.Children(node))) {
				return true
			}
			path = path[:len(path)-1]
		}
		return false
	}
	if find(p.roots) {
		return path
	}
	return nil
}

// Resolve returns the visible row of key, else its nearest visible ancestor.
// It returns -1 for a removed record; the caller then keeps its grid's clamped
// fallback rather than pretending a different record has the same identity.
func (p *HierarchyProjection[K, T]) Resolve(key K) int {
	index := func(key K) int {
		return slices.IndexFunc(p.rows, func(node T) bool { return p.Key(node) == key })
	}
	if row := index(key); row >= 0 {
		return row
	}
	for _, ancestor := range slices.Backward(p.Path(key)) {
		if row := index(p.Key(ancestor)); row >= 0 {
			return row
		}
	}
	return -1
}
