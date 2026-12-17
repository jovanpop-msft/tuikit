package controls

import (
	"iter"
	"slices"
	"testing"
)

type projectionRecord struct {
	id       int
	label    string
	children []*projectionRecord
}

func projectionFixture() (*HierarchyProjection[int, *projectionRecord], []*projectionRecord) {
	roots := []*projectionRecord{
		{id: 1, label: "same", children: []*projectionRecord{
			{id: 2, label: "same", children: []*projectionRecord{{id: 3, label: "same"}}},
		}},
		{id: 4, label: "same", children: []*projectionRecord{{id: 5, label: "same"}}},
	}
	p := &HierarchyProjection[int, *projectionRecord]{
		Key: func(n *projectionRecord) int { return n.id },
		Children: func(n *projectionRecord) iter.Seq[*projectionRecord] {
			if n.children == nil {
				return nil
			}
			return slices.Values(n.children)
		},
	}
	p.Rebuild(slices.Values(roots))
	return p, roots
}

func TestHierarchyProjectionResolvesStableKeysAndNearestVisibleAncestors(t *testing.T) {
	p, roots := projectionFixture()
	if len(p.Rows()) != 2 || p.Resolve(3) != 0 || p.Resolve(5) != 1 || p.Resolve(99) != -1 {
		t.Fatal("collapsed duplicate labels did not resolve by identity and ancestry")
	}
	for _, tc := range []struct {
		key  int
		want []*projectionRecord
	}{
		{1, []*projectionRecord{roots[0]}},
		{3, []*projectionRecord{roots[0], roots[0].children[0], roots[0].children[0].children[0]}},
		{99, nil},
	} {
		if !slices.Equal(p.Path(tc.key), tc.want) {
			t.Fatalf("path lost its target or outermost-first identity for key %d", tc.key)
		}
	}
	p.SetExpanded(1, true)
	p.Rebuild(slices.Values(roots))
	if p.Resolve(3) != 1 || p.Rows()[1].id != 2 {
		t.Fatal("hidden grandchild did not fall back to its nearest visible parent")
	}
	p.SetExpanded(2, true)
	p.Rebuild(slices.Values(roots))
	if p.Resolve(3) != 2 || p.Rows()[2].id != 3 {
		t.Fatal("expanded grandchild did not recover its own identity")
	}
	p.SetExpanded(1, false)
	p.Rebuild(slices.Values(roots))
	if p.Resolve(2) != 0 || p.Resolve(3) != 0 {
		t.Fatal("collapsing an ancestor did not resolve both hidden branch and leaf")
	}
	p.SetExpanded(1, true)
	p.Rebuild(slices.Values(roots))
	if p.Resolve(3) != 2 {
		t.Fatal("closing a parent lost the nested expansion preference")
	}
}

func TestHierarchyProjectionRebindsFreshRecordsWithoutKeepingRemovedIdentities(t *testing.T) {
	p, roots := projectionFixture()
	p.ExpandAll(true)
	p.Rebuild(slices.Values(roots))
	anchor := p.Key(p.Rows()[2])
	roots = []*projectionRecord{
		{id: 4, label: "renamed", children: []*projectionRecord{{id: 5}}},
		{id: 1, children: []*projectionRecord{{id: 2, children: []*projectionRecord{{id: 3}, {id: 6}}}}},
	}
	p.Rebuild(slices.Values(roots))
	if row := p.Resolve(anchor); row != 4 || p.Rows()[row] != roots[1].children[0].children[0] {
		t.Fatal("regroup/reorder lost the selected stable identity")
	}
	if p.Resolve(6) != 5 {
		t.Fatal("appending under an expanded parent did not expose the new record")
	}
	roots[1].children[0].children = roots[1].children[0].children[1:]
	p.Rebuild(slices.Values(roots))
	if p.Resolve(anchor) != -1 || p.Resolve(6) != 4 {
		t.Fatal("eviction retained an obsolete identity or moved a surviving identity incorrectly")
	}
	p.ExpandAll(false)
	p.Rebuild(slices.Values(roots))
	if len(p.Rows()) != 2 || p.Resolve(6) != 1 {
		t.Fatal("collapse-all did not preserve visible ancestor fallback")
	}
	p.Rebuild(nil)
	if len(p.Rows()) != 0 || p.Resolve(6) != -1 {
		t.Fatal("empty replacement retained the previous forest")
	}
}
