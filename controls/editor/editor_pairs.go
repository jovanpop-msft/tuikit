package editor

import "slices"

// ---------------------------------------------------------------------------
// Paired tokens: marking the token at the caret and its partner
// ---------------------------------------------------------------------------

// PairSpan is a token on document line Row, Start and Len in rune indices.
type PairSpan struct {
	Row, Start, Len int
}

// PairFinder returns the tokens to mark for a caret at (row, col): typically a
// bracket or block keyword the caret touches and its partner, or nil for none.
// What pairs with what is the host's language; the Editor only draws the spans.
type PairFinder func(doc *Document, row, col int) []PairSpan

// pairCache is the PairFinder's last answer and what it was asked. Draw runs on
// every event, and a finder may read much of the document.
type pairCache struct {
	valid    bool
	doc      *Document
	version  uint64
	row, col int
	spans    []PairSpan
}

// SetPairFinder marks the spans f returns for the caret's position in
// theme.StyleEditorPair while the editor has focus. Selection and search
// matches draw over them. nil, the default, marks nothing. f is called from
// Draw, once per caret position and document version.
func (e *Editor) SetPairFinder(f PairFinder) {
	e.pairFinder, e.pairs = f, pairCache{}
}

// caretPairs is the spans to mark in this Draw. An unfocused editor shows no
// caret, so it marks nothing.
func (e *Editor) caretPairs() []PairSpan {
	if e.pairFinder == nil || !e.active {
		return nil
	}
	c := &e.pairs
	if !c.valid || c.doc != e.doc || c.version != e.doc.Version() || c.row != e.cursorRow || c.col != e.cursorCol {
		*c = pairCache{true, e.doc, e.doc.Version(), e.cursorRow, e.cursorCol,
			e.pairFinder(e.doc, e.cursorRow, e.cursorCol)}
	}
	return c.spans
}

// pairsOnLine returns the spans on line row, without allocating when there are
// none, as on nearly every line.
func pairsOnLine(spans []PairSpan, row int) []PairSpan {
	var on []PairSpan
	for _, p := range spans {
		if p.Row == row {
			on = append(on, p)
		}
	}
	return on
}

// inPair reports whether rune index i falls inside one of spans.
func inPair(spans []PairSpan, i int) bool {
	return slices.ContainsFunc(spans, func(p PairSpan) bool { return i >= p.Start && i < p.Start+p.Len })
}
