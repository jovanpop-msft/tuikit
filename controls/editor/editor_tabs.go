package editor

import (
	"slices"

	"github.com/radix29/tuikit/core"
)

// ---------------------------------------------------------------------------
// Tabs: kept as text, drawn as blanks, and expanded only where they are code
// ---------------------------------------------------------------------------

// DataSpans returns the spans of document line row whose tabs are data, such as
// a string literal's or a quoted name's; every other tab on the line is code.
// The spans are in order and don't overlap. See SetTabExpansion.
type DataSpans func(doc *Document, row int) []LineSpan

// SetTabExpansion makes text entering the editor (SetText, Paste, a
// replacement, a completion) have its tabs replaced by IndentWidth spaces, except
// inside the spans data reports for the line they land on: there a tab is part of
// a value, and spaces would change it. nil, the default, keeps every tab: with no
// language to tell code from data, all of it is data.
//
// A kept tab is drawn as IndentWidth blank columns wherever it falls, not to a
// tab stop, so kept and expanded tabs look the same.
//
// Call it before SetText, as SetIndentWidth: text already in the editor stays.
func (e *Editor) SetTabExpansion(data DataSpans) { e.dataSpans = data }

// expandTabsIn returns line row of doc with the code tabs among runes [lo, hi)
// replaced by the indent width's spaces, and where hi moved to. The line itself
// is returned, not a copy, when there is nothing to replace.
func (e *Editor) expandTabsIn(doc *Document, row, lo, hi int) ([]rune, int) {
	line := doc.Line(row)
	if e.dataSpans == nil || !slices.Contains(line[lo:hi], '\t') {
		return line, hi
	}
	spans := e.dataSpans(doc, row)
	nl := make([]rune, 0, len(line)+e.indentWidth)
	end := hi
	for i, r := range line {
		for len(spans) > 0 && i >= spans[0].Start+spans[0].Len {
			spans = spans[1:]
		}
		if r != '\t' || i < lo || i >= hi || (len(spans) > 0 && i >= spans[0].Start) {
			nl = append(nl, r)
			continue
		}
		for range e.indentWidth {
			nl = append(nl, ' ')
		}
		end += e.indentWidth - 1
	}
	return nl, end
}

// expandNewLines expands the code tabs of lines, which are about to replace the
// document's from row down, in place. The text above row decides what the first
// of them begins inside.
func (e *Editor) expandNewLines(row int, lines [][]rune) {
	if e.dataSpans == nil || !slices.ContainsFunc(lines, func(l []rune) bool { return slices.Contains(l, '\t') }) {
		return
	}
	// A scratch document, so replaceLines can still compare the result with what
	// is there before changing anything.
	doc := newDocument()
	doc.setLines(slices.Concat(e.doc.Lines()[:row], lines))
	for i := range lines {
		lines[i], _ = e.expandTabsIn(doc, row+i, 0, len(lines[i]))
	}
}

// expandInserted expands the code tabs of text just inserted from (row, col) to
// (endRow, endCol), and returns the column its end moved to. The caller's undo
// step must cover those rows.
func (e *Editor) expandInserted(row, col, endRow, endCol int) int {
	if e.dataSpans == nil {
		return endCol
	}
	// All worked out before the first is stored, so the lexer states dataSpans
	// reads are computed once.
	with := make([][]rune, endRow-row+1)
	changed := false
	for i := range with {
		line := e.doc.Line(row + i)
		lo, hi := 0, len(line)
		if i == 0 {
			lo = col
		}
		if row+i == endRow {
			hi = endCol
		}
		nl, end := e.expandTabsIn(e.doc, row+i, lo, hi)
		with[i] = nl
		changed = changed || end != hi || !slices.Equal(nl, line)
		if row+i == endRow {
			endCol = end
		}
	}
	switch {
	case !changed:
	case len(with) == 1:
		e.doc.setLine(row, with[0])
	default:
		e.doc.replaceRange(row, len(with), with)
	}
	return endCol
}

// tabCols is how many columns a tab in the text takes. Its methods are core's
// rune-index <-> column conversions for text that may hold tabs, which core
// measures as no columns at all. A tab never joins a grapheme cluster, so each
// works tab by tab, with core measuring what lies between. Everything in this
// package that measures document text goes through them.
type tabCols int

// graphemeAt is core.GraphemeAt.
func (t tabCols) graphemeAt(line []rune, i int) (end, width int) {
	if i >= 0 && i < len(line) && line[i] == '\t' {
		return i + 1, int(t)
	}
	return core.GraphemeAt(line, i)
}

// runesWidth is core.RunesWidth.
func (t tabCols) runesWidth(line []rune) int {
	w := 0
	for {
		i := slices.Index(line, '\t')
		if i < 0 {
			return w + core.RunesWidth(line)
		}
		w += core.RunesWidth(line[:i]) + int(t)
		line = line[i+1:]
	}
}

// columnOfRune is core.ColumnOfRune.
func (t tabCols) columnOfRune(line []rune, idx int) int {
	col := 0
	for {
		i := slices.Index(line[:min(max(idx, 0), len(line))], '\t')
		if i < 0 {
			return col + core.ColumnOfRune(line, idx)
		}
		col += core.RunesWidth(line[:i]) + int(t)
		line, idx = line[i+1:], idx-i-1
	}
}

// runeIndexAtColumn is core.RuneIndexAtColumn.
func (t tabCols) runeIndexAtColumn(line []rune, col int) int {
	i, _ := t.clusterAtColumn(line, col)
	return i
}

// clusterAtColumn is core.ClusterAtColumn.
func (t tabCols) clusterAtColumn(line []rune, col int) (idx, start int) {
	// core counts a tab as nothing, so it answers at or past the right place: with
	// no tab up to there it is the right place, found without reading the rest of
	// a long line on every row drawn.
	if j, c := core.ClusterAtColumn(line, col); !slices.Contains(line[:min(j+1, len(line))], '\t') {
		return j, c
	}
	for {
		i := slices.Index(line, '\t')
		if i < 0 {
			j, c := core.ClusterAtColumn(line, col-start)
			return idx + j, start + c
		}
		w := core.RunesWidth(line[:i])
		if col < start+w {
			j, c := core.ClusterAtColumn(line[:i], col-start)
			return idx + j, start + c
		}
		if col < start+w+int(t) {
			return idx + i, start + w
		}
		idx, start = idx+i+1, start+w+int(t)
		line = line[i+1:]
	}
}
