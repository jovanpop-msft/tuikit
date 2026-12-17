package controls

import (
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

// GridGroupBinding supplies disclosure labels and input for a borrowed grid's
// RowGroup rows. State, Expand and Label use indices into the grid's supplied
// source; the host owns grouping, row identity, expansion and source replacement.
type GridGroupBinding struct {
	Grid   *DataGrid
	State  func(row int) (level int, expanded bool, ok bool)
	Expand func(row int, expanded bool)
}

// Label prefixes domain text with the current group's indent and disclosure.
// Non-group text is unchanged. The source retains this full label for copying.
func (b *GridGroupBinding) Label(row int, text string) string {
	if b.State == nil {
		return text
	}
	level, expanded, ok := b.State(row)
	if !ok {
		return text
	}
	glyph := "▸ "
	if expanded {
		glyph = "▾ "
	}
	return strings.Repeat("  ", max(0, level)) + glyph + text
}

// HandleKey consumes group activation and expansion keys. Otherwise the caller
// routes to the grid, including Left/Right at an expansion boundary.
func (b *GridGroupBinding) HandleKey(ev *tcell.EventKey) bool {
	row, _, expanded, ok := b.selected()
	if !ok || ev.Modifiers()&(tcell.ModCtrl|tcell.ModAlt) != 0 {
		return false
	}
	switch {
	case ev.Key() == tcell.KeyEnter || core.EvRune(ev) == ' ':
		b.Expand(b.Grid.SourceRow(row), !expanded)
	case ev.Key() == tcell.KeyRight && !expanded:
		b.Expand(b.Grid.SourceRow(row), true)
	case ev.Key() == tcell.KeyLeft && expanded:
		b.Expand(b.Grid.SourceRow(row), false)
	default:
		return false
	}
	return true
}

// Press handles an accepted fresh left press after the grid updates selection.
// The caller supplies the previously selected displayed row and owns freshness.
// A first press only selects unless it hits a visible disclosure; a second
// press on the selected group toggles it anywhere on the row.
func (b *GridGroupBinding) Press(x, beforeRow int) {
	row, level, expanded, ok := b.selected()
	if !ok {
		return
	}
	zone, held := b.Grid.gesture.Owner()
	if !held || (zone != gridCells && zone != gridRowHeader && zone != gridMark) {
		return
	}
	if row != beforeRow {
		label, _, _ := b.Grid.groupRowLayout(b.Grid.Row(row), b.Grid.gutterWidth())
		indent := 2 * max(0, level)
		glyph := label.X + indent
		if label.W < indent+2 || x < glyph || x >= glyph+2 {
			return
		}
	}
	b.Expand(b.Grid.SourceRow(row), !expanded)
}

func (b *GridGroupBinding) selected() (row, level int, expanded, ok bool) {
	if b.Grid == nil || b.State == nil || b.Expand == nil ||
		b.Grid.OverlayActive() || b.Grid.parentRowFocused() {
		return
	}
	row = b.Grid.SelectedRow()
	if b.Grid.RowKindAt(row) == RowGroup {
		level, expanded, ok = b.State(b.Grid.SourceRow(row))
	}
	return
}
