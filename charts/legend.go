package charts

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/gokit/slicex"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// legendGap is the blank width between two legend entries.
const legendGap = 2

// LegendItem is one entry: a coloured square followed by a label.
type LegendItem struct {
	Label string
	Short string
	Color tcell.Color
}

// LegendItems builds entries from the series a chart drew, in order, so square
// colours match plotted colours by construction.
func LegendItems(series []Series) []LegendItem {
	return slicex.Map(series, func(s Series) LegendItem {
		return LegendItem{Label: s.Label, Short: s.Short, Color: s.Color}
	})
}

// BarLegendItems builds entries from the bars a chart drew, in order — the
// legend a BarChart with LabelWidth -1 (no row labels) needs to identify its
// colours. A stacked bar's Parts are not named per bar, so a chart of them
// takes a host-built legend instead.
func BarLegendItems(bars []Bar) []LegendItem {
	return slicex.Map(bars, func(b Bar) LegendItem {
		return LegendItem{Label: b.Label, Short: b.Short, Color: b.Color}
	})
}

// DrawLegend renders items into r, wrapping across r's rows.
//
// Degradation is ordered: full labels, then short labels, then clipping. A
// legend loses text before entries, since a dropped entry leaves a plotted
// colour unexplained.
func DrawLegend(s tcell.Screen, r core.Rect, items []LegendItem) {
	if r.W <= 0 || r.H <= 0 || len(items) == 0 {
		return
	}
	style := theme.StyleChartAxis()
	core.FillRect(s, r, ' ', style)

	labels := legendLabels(items, r.W, r.H)
	for i, at := range legendLayout(labels, r.W) {
		if at.row >= r.H {
			// No row left: stop (a half-drawn entry reads worse than a short legend).
			return
		}
		x, y := r.X+at.col, r.Y+at.row
		core.PutRune(s, x, y, LegendSquare, style.Foreground(items[i].Color))
		core.DrawTextClipped(s, x+2, y, r.Right()-(x+2), style, labels[i])
	}
}

// legendCell is where an entry starts, from the legend's top left corner.
type legendCell struct{ col, row int }

// legendLayout places every entry on rows w wide, as many as it takes: an entry
// that does not fit what is left of its row starts the next one.
func legendLayout(labels []string, w int) []legendCell {
	cells := make([]legendCell, len(labels))
	var at legendCell
	for i, label := range labels {
		entryW := legendEntryWidth(label)
		if at.col > 0 && at.col+entryW > w {
			at = legendCell{row: at.row + 1}
		}
		cells[i] = at
		at.col += entryW + legendGap
	}
	return cells
}

// legendEntryWidth is an entry's width: square, space and label.
func legendEntryWidth(label string) int { return 2 + core.DisplayWidth(label) }

// legendLabels picks the label text for every entry: full labels when the
// whole legend fits its rows, short labels otherwise, each then
// truncated to what one row can hold.
func legendLabels(items []LegendItem, w, h int) []string {
	full := make([]string, len(items))
	short := make([]string, len(items))
	for i, it := range items {
		full[i] = it.Label
		short[i] = it.Short
		if short[i] == "" {
			short[i] = it.Label
		}
	}
	if legendFits(full, w, h) {
		return truncateAll(full, w-2)
	}
	return truncateAll(short, w-2)
}

// legendFits reports whether every entry is drawn whole in h rows w wide. Their
// total width does not tell: wrapping leaves the end of a row blank.
func legendFits(labels []string, w, h int) bool {
	for i, at := range legendLayout(labels, w) {
		if at.row >= h || legendEntryWidth(labels[i]) > w {
			return false
		}
	}
	return true
}

func truncateAll(labels []string, maxW int) []string {
	maxW = max(maxW, 1)
	return slicex.Map(labels, func(l string) string { return core.Truncate(l, maxW) })
}
