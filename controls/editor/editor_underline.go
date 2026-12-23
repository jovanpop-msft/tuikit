package editor

import "slices"

// ---------------------------------------------------------------------------
// Underlined text: what the host wants to question, such as an unknown name
// ---------------------------------------------------------------------------

// LineSpan is a stretch of one document line, Start and Len in rune indices.
type LineSpan struct {
	Start, Len int
}

// Underliner returns the spans of document line row to underline, or nil. It
// is asked for each visible line on every Draw, so it must look its answer up
// rather than work it out.
type Underliner func(doc *Document, row int) []LineSpan

// SetUnderliner underlines the spans f returns, keeping whatever colours the
// text has: highlighting, selection and search matches included. nil, the
// default, underlines nothing.
func (e *Editor) SetUnderliner(f Underliner) { e.underliner = f }

// underlinesOnLine is the spans to underline on line row.
func (e *Editor) underlinesOnLine(row int) []LineSpan {
	if e.underliner == nil {
		return nil
	}
	return e.underliner(e.doc, row)
}

// inLineSpan reports whether rune index i falls inside one of spans.
func inLineSpan(spans []LineSpan, i int) bool {
	return slices.ContainsFunc(spans, func(s LineSpan) bool { return i >= s.Start && i < s.Start+s.Len })
}
