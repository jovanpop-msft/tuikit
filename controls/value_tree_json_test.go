package controls

import (
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

func treeLabels(tv *TreeView) []string {
	var out []string
	for _, n := range tv.nodes {
		out = append(out, n.Label)
	}
	return out
}

// showValue shows decode's tree of value in tv, leaving tv as it was on an error.
func showValue(tv *TreeView, decode func([]byte) (ValueNode, error), value string) error {
	root, err := decode([]byte(value))
	if err != nil {
		return err
	}
	ShowValueTree(tv, root)
	return nil
}

func TestJSONValueLabels(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{` {"id":42,"name":"Ana","tags":["vip",null],"e":{},"f":[],"o":{"a":1}} `,
			[]string{`{…}`, `id: 42`, `name: "Ana"`, `tags […]`, `e {}`, `f []`, `o {…}`}},
		{`[true, -1.5e3, {"x":1}]`, []string{`[…]`, `[0]: true`, `[1]: -1.5e3`, `[2] {…}`}},
		{`"s"`, []string{`"s"`}},
		{`{"a":1,"a":2,"b":0}`, []string{`{…}`, `a: 1`, `a: 2`, `b: 0`}},
		{`{"": {"a":1}, "e": 5}`, []string{`{…}`, `"" {…}`, `e: 5`}},
		// An escaped newline in a key and a raw U+2028 and NEL in a string
		// would otherwise break the row.
		{"{\"k\\ny\":\"a\u2028b\u0085c\"}", []string{`{…}`, `k y: "a b c"`}},
		// Whitespace around a nested value is not part of its raw text.
		{"{ \"o\" :\n\t{ \"p\" : 1 } , \"e\" : [ ] , \"s\" : \"x\" }", []string{`{…}`, `o {…}`, `e []`, `s: "x"`}},
	} {
		tv := NewTreeView()
		tv.SetBounds(0, 0, 60, 20)
		if err := showValue(tv, JSONValue, tc.in); err != nil {
			t.Fatalf("%s: %v", tc.in, err)
		}
		if got := treeLabels(tv); !slices.Equal(got, tc.want) {
			t.Errorf("%s:\n got %q\nwant %q", tc.in, got, tc.want)
		}
	}
}

func TestJSONValueExpandsOneLevelAndCopiesRaw(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(0, 0, 60, 20)
	if err := showValue(tv, JSONValue, `{"o":{"p":{"q":1}}}`); err != nil {
		t.Fatal(err)
	}
	tv.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
	tv.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0))
	if got, want := treeLabels(tv), []string{`{…}`, `o {…}`, `p {…}`}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if text, ok := core.ClipboardCopyText(tv.CopyTarget()); !ok || text != `{"p":{"q":1}}` {
		t.Fatalf("copy = %q, %v", text, ok)
	}
	// A leaf has no expand marker, and expanding it does nothing.
	if err := showValue(tv, JSONValue, `{"a":1}`); err != nil {
		t.Fatal(err)
	}
	tv.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
	tv.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0))
	tv.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if n := tv.SelectedNode(); n == nil || n.HasKids || len(tv.nodes) != 2 {
		t.Fatalf("leaf: %+v, %d rows", n, len(tv.nodes))
	}
}

func TestJSONValueInvalidLeavesViewAndReplacesOnReshow(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(0, 0, 60, 20)
	if err := showValue(tv, JSONValue, `[1,2]`); err != nil {
		t.Fatal(err)
	}
	if showValue(tv, JSONValue, `{"broken": [1,2`) == nil {
		t.Fatal("invalid JSON accepted")
	}
	if got := treeLabels(tv); len(got) != 3 {
		t.Fatalf("invalid JSON changed the view: %q", got)
	}
	if err := showValue(tv, JSONValue, `{"a":1}`); err != nil {
		t.Fatal(err)
	}
	if got, want := treeLabels(tv), []string{`{…}`, `a: 1`}; !slices.Equal(got, want) {
		t.Fatalf("reshow: got %q, want %q", got, want)
	}
}

func TestTreeViewCopyTargetAndSize(t *testing.T) {
	tv := NewTreeView()
	tv.SetBounds(0, 0, 60, 20)
	if tv.CopyTarget() != nil {
		t.Fatal("a tree without CopyText has a clipboard target")
	}
	tv.CopyText = func(n TreeNode) (string, bool) { return n.Label, true }
	// Nothing selected: Copy is off, and must not replace the clipboard.
	if c := tv.CopyTarget(); core.ClipboardCanCopy(c) || c.CanCopy() {
		t.Fatal("Copy enabled on an empty tree")
	}
	if _, ok := core.ClipboardCopyText(tv.CopyTarget()); ok {
		t.Fatal("an empty tree copied")
	}
	tv.SetNodes([]TreeNode{{ID: 1, Label: "abcdef", HasKids: true, Expanded: true}, {ID: 2, Label: "x", Depth: 1}})
	if text, ok := core.ClipboardCopyText(tv.CopyTarget()); !ok || text != "abcdef" {
		t.Fatalf("copy = %q, %v", text, ok)
	}
	if tv.RowCount() != 2 {
		t.Fatalf("RowCount = %d", tv.RowCount())
	}
	if got, want := tv.PreferredWidth(100), tv.lineWidth(tv.nodes[0])+2; got != want {
		t.Fatalf("PreferredWidth = %d, want %d", got, want)
	}
	tv.SetBounds(0, 0, tv.PreferredWidth(100), 20)
	if tv.maxScrollX() != 0 {
		t.Fatal("PreferredWidth still scrolls sideways")
	}
	if tv.PreferredWidth(5) != 5 {
		t.Fatal("PreferredWidth ignores its cap")
	}
}

// Every expanded level of a deep chain shares the one document string.
func TestJSONValueDeepChainRetainsLinearly(t *testing.T) {
	in := []byte(strings.Repeat("[", 5000) + strings.Repeat("]", 5000))
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	n, err := JSONValue(in)
	if err != nil {
		t.Fatal(err)
	}
	var chain []ValueNode
	for n.Children != nil {
		chain = append(chain, n)
		n = n.Children()[0]
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	if got := int64(after.HeapAlloc) - int64(before.HeapAlloc); got > 5<<20 {
		t.Fatalf("kept %d MB for a %d KB value", got>>20, len(in)>>10)
	}
	runtime.KeepAlive(chain)
}
