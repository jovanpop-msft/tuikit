package charts

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// defaultYLevels is how many labelled values a chart's Y axis carries when
// the caller doesn't say — the work order's "around five".
const defaultYLevels = 5

// levelsFor clamps a requested Y-level count to what the plot height can
// actually show: one label per row at most, and never fewer than two (the
// maximum and the baseline) as long as there are two rows to put them on.
func levelsFor(requested, plotH int) int {
	if requested <= 0 {
		requested = defaultYLevels
	}
	if plotH < 2 {
		return 1
	}
	return core.Clamp(requested, 2, plotH)
}

// drawYAxis writes the scale's tick labels into the gutter, right-aligned
// and each on the plot row its value falls on — top label on the plot's
// first row, baseline on its last.
func drawYAxis(s tcell.Screen, axis, plot core.Rect, sc Scale, levels int) {
	if axis.W <= 1 || plot.H <= 0 {
		return
	}
	style := theme.StyleChartAxis()
	core.FillRect(s, axis, ' ', style)

	ticks := sc.Ticks(levels)
	for i, v := range ticks {
		row := plot.Y
		if len(ticks) > 1 {
			row = plot.Y + i*(plot.H-1)/(len(ticks)-1)
		}
		if row >= plot.Bottom() {
			continue
		}
		// The gutter's last column is the gap between label and plot, so
		// labels right-align against that instead of touching the data.
		core.DrawTextRight(s, axis.X, row, axis.W-1, style, FormatValue(v))
	}
}

// drawTimeLabel centres text under a plot — the sample time a history chart
// ends at, or a category caption. Text wider than the row is clipped rather
// than shifted off its centre.
func drawTimeLabel(s tcell.Screen, row core.Rect, text string) {
	if row.W <= 0 || row.H <= 0 || text == "" {
		return
	}
	style := theme.StyleChartAxis()
	core.FillRect(s, row, ' ', style)
	x := max(row.X+(row.W-core.DisplayWidth(text))/2, row.X)
	core.DrawTextClipped(s, x, row.Y, row.Right()-x, style, text)
}

// drawTimeAxis writes the horizontal scale under a history plot: the newest
// sample's time under the rightmost column, the full visible span at the left
// edge, and an age ("-30s", "-1:00") at each time divider. interval is the time
// one column covers; zero falls back to the centred sample time alone.
//
// Labels are laid out right to left and dropped, not truncated, when they would
// touch their neighbour: a half-written age reads as a different number.
func drawTimeAxis(s tcell.Screen, row, plot core.Rect, now string, interval time.Duration, gridEvery int, unit time.Duration) {
	if row.W <= 0 || row.H <= 0 {
		return
	}
	if interval <= 0 || plot.W <= 0 {
		drawTimeLabel(s, row, now)
		return
	}
	style := theme.StyleChartAxis()
	core.FillRect(s, row, ' ', style)

	// leftmost tracks the left edge of the last label drawn, so the next one
	// to its left knows where it has to stop.
	leftmost := row.Right()
	if now != "" {
		x := max(row.Right()-core.DisplayWidth(now), row.X)
		core.DrawTextClipped(s, x, row.Y, row.Right()-x, style, now)
		leftmost = x
	}

	// The dividers labelled are those drawPlotBackground draws, at the same spacing
	// and right edge. Unless explicitly set, the age format comes from the
	// oldest column so every divider on one axis uses the same units.
	oldest := time.Duration(plot.W-1) * interval
	leftEdge := max(row.X, plot.X)
	origin := formatAxisAge(time.Duration(plot.W)*interval, oldest, unit)
	if end := leftEdge + core.DisplayWidth(origin); origin != "" && end < leftmost {
		core.DrawText(s, leftEdge, row.Y, style, origin)
		leftEdge = end + 1
	}
	if gridEvery <= 0 {
		return
	}
	for x := plot.Right() - 1 - gridEvery; x > plot.X; x -= gridEvery {
		text := formatAxisAge(time.Duration(plot.Right()-1-x)*interval, oldest, unit)
		if text == "" {
			continue
		}
		start := x - core.DisplayWidth(text) + 1
		if start < leftEdge || x >= leftmost-1 {
			continue
		}
		core.DrawText(s, start, row.Y, style, text)
		leftmost = start
	}
}

func formatAxisAge(d, span, unit time.Duration) string {
	if unit <= 0 {
		return formatAge(d, span)
	}
	value := math.Round(float64(d)/float64(unit)*10) / 10
	if value == 0 {
		return ""
	}
	suffix := ""
	switch unit {
	case time.Minute:
		suffix = "min"
	case time.Hour:
		suffix = "h"
	case 24 * time.Hour:
		suffix = "day"
	}
	return "-" + strconv.FormatFloat(value, 'f', -1, 64) + suffix
}

// formatAge renders how far back a plot column sits. span is the age of the
// oldest column on the same axis and picks the unit for all of them: whole
// seconds while the chart covers less than a minute, minutes and seconds
// beyond that.
func formatAge(d, span time.Duration) string {
	if span < time.Minute {
		if d%time.Second != 0 {
			// Sub-second ages: one decimal so neighbouring dividers differ.
			if t := math.Round(d.Seconds()*10) / 10; t != 0 {
				return fmt.Sprintf("-%.1fs", t)
			}
		}
		return fmt.Sprintf("-%ds", int(d.Round(time.Second).Seconds()))
	}
	secs := int(d.Round(time.Second).Seconds())
	return fmt.Sprintf("-%d:%02d", secs/60, secs%60)
}

// gridSpacing picks the column spacing for a plot's dotted time dividers
// when the caller hasn't chosen one: roughly a quarter of the plot's width,
// so a chart carries three interior rules regardless of how wide it is.
// Returns 0 for a plot too narrow for a divider to mean anything.
func gridSpacing(plotW int) int {
	if plotW < 12 {
		return 0
	}
	return plotW / 4
}

// blankRect clears r to the panel background — used where a chart has
// chrome space it isn't filling, so stale content underneath can't show
// through.
func blankRect(s tcell.Screen, r core.Rect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	core.FillRect(s, r, ' ', theme.StyleChartAxis())
}
