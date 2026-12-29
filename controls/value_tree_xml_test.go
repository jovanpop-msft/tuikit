package controls

import (
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

func TestXMLValueLabels(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{` <visit id="7" x:ok='1'><dx>I10</dx><note/><!-- c --><?pi a?>tail &amp; more<v n="1">2</v></visit> `,
			[]string{`visit <…>`, `@id: 7`, `@x:ok: 1`, `dx: I10`, `note <>`, `#comment: c`, `?pi: a`, `#text: tail & more`, `v <…>`}},
		// A FOR XML fragment: several top-level nodes under one root.
		{`<row><n>a</n></row><row><n>b</n></row>`, []string{`<…>`, `row <…>`, `row <…>`}},
		{`<?xml version="1.0" encoding="utf-16"?><a>x</a>`, []string{`a: x`}},
		{"<a>line1\nline2</a>", []string{`a: line1 line2`}},
		// Indentation is not a text node; text before an element keeps it reachable.
		{"<r>\n  <a>1</a>\n  <b>x<c/></b>\n</r>", []string{`r <…>`, `a: 1`, `b <…>`}},
	} {
		tv := NewTreeView()
		tv.SetBounds(0, 0, 80, 20)
		if err := showValue(tv, XMLValue, tc.in); err != nil {
			t.Fatalf("%s: %v", tc.in, err)
		}
		if got := treeLabels(tv); !slices.Equal(got, tc.want) {
			t.Errorf("%s:\n got %q\nwant %q", tc.in, got, tc.want)
		}
	}
}

func TestXMLValueCopiesMarkupAndValues(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string // from the root down, root expanded only
	}{
		{`<r a="&lt;1"><e><f/></e><t>x</t></r>`, []string{`<r a="&lt;1"><e><f/></e><t>x</t></r>`, `<1`, `<e><f/></e>`, `<t>x</t>`}},
		// A fragment's root copies the whole document; a comment its trimmed text.
		{`<!-- note --><b/>`, []string{`<!-- note --><b/>`, `note`, `<b/>`}},
	} {
		tv := NewTreeView()
		tv.SetBounds(0, 0, 60, 20)
		if err := showValue(tv, XMLValue, tc.in); err != nil {
			t.Fatal(err)
		}
		for i, want := range tc.want {
			if i > 0 {
				tv.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
			}
			if text, ok := core.ClipboardCopyText(tv.CopyTarget()); !ok || text != want {
				t.Errorf("%s row %d: copy = %q, %v; want %q", tc.in, i, text, ok, want)
			}
		}
	}
}

func TestXMLValueRejectsMalformed(t *testing.T) {
	for _, in := range []string{`<a><b></a>`, `<a><b></a></b>`, `<a>`, `<a/><b>`, `</a>`, `<a>&nbsp;</a>`, `  `, `<a b=1/>`} {
		if _, err := XMLValue([]byte(in)); err == nil {
			t.Errorf("%q accepted", in)
		}
	}
}

// A deep chain shares one copy of the document: copying each element's
// markup cost O(depth × size), ~760 MB for 100 KB.
func TestXMLValueDeepChainAllocatesLinearly(t *testing.T) {
	in := []byte(strings.Repeat("<a>", 14000) + strings.Repeat("</a>", 14000))
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	if _, err := XMLValue(in); err != nil {
		t.Fatal(err)
	}
	runtime.ReadMemStats(&after)
	if got := after.TotalAlloc - before.TotalAlloc; got > 50<<20 {
		t.Fatalf("allocated %d MB for a %d KB value", got>>20, len(in)>>10)
	}
}
