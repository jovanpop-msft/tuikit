package charts

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// maxAutoBarWidth caps how wide an auto-sized vertical bar gets.
const maxAutoBarWidth = 6

// VBarChart draws one vertical bar per value against a labelled Y axis, with
// eighth-block smoothing on each top edge. It plots categories, not time (the
// pages read/write and per-database I/O panels); HistoryChart is the
// time-series counterpart.
type VBarChart struct {
	Bars []Bar

	// Scale fixes the value range; the zero Scale derives it from the
	// largest bar.
	Scale Scale

	// YLevels is how many labelled values the axis carries; 0 means five.
	YLevels int

	// BarWidth is each bar's width in columns; 0 sizes them from the plot,
	// leaving a gap between neighbours.
	BarWidth int

	// ShowLabels writes each bar's label under it instead of relying on a
	// legend.
	ShowLabels bool

	// LegendRows is how many rows the legend may use; 0 means one row,
	// -1 suppresses it.
	LegendRows int

	// Legend names colours the bars do not, such as stacked Parts. When set,
	// it is drawn under the chart, under the bar labels too, in place of the
	// per-bar legend. A squeezed chart drops it before the label row.
	Legend []LegendItem
}

// PreferredPanelWidth suggests a compact panel with four columns per bar and
// seven for panel padding and a nominal numeric axis. It is not a measurement
// of the dynamic axis: callers may cap it when sharing space with another plot.
// The minimum fits one slot; an empty chart requests no panel.
func (v VBarChart) PreferredPanelWidth() (preferred, minimum int) {
	if len(v.Bars) == 0 {
		return 0, 0
	}
	return 7 + 4*len(v.Bars), 11
}

// Draw renders the chart into r.
func (v VBarChart) Draw(s tcell.Screen, r core.Rect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	sc := v.Scale
	if sc.IsZero() {
		sc = AutoScale(barsMax(v.Bars))
	}

	items := v.Legend
	if len(items) == 0 && !v.ShowLabels {
		items = BarLegendItems(v.Bars)
	}
	legendRows := 0
	if len(items) > 0 {
		legendRows = legendRowsFor(v.LegendRows, len(items))
	}
	plotH := layoutPlot(r, 0, legendRows).plot.H
	frame := layoutPlot(r, axisGutter(sc, levelsFor(v.YLevels, plotH)), legendRows)
	if frame.plot.W <= 0 || frame.plot.H <= 0 || len(v.Bars) == 0 {
		blankRect(s, r)
		return
	}

	drawPlotBackground(s, frame.plot, 0)
	v.drawBars(s, frame.plot, sc)

	drawYAxis(s, frame.axis, frame.plot, sc, levelsFor(v.YLevels, frame.plot.H))
	if v.ShowLabels {
		v.drawLabels(s, frame.plot, frame.timeRow)
	} else {
		blankRect(s, frame.timeRow)
	}
	DrawLegend(s, frame.legend, items)
}

// drawBars places each bar at its slot, drawing the leftover columns of a
// non-dividing width as spacing rather than widening some bars and not
// others.
func (v VBarChart) drawBars(s tcell.Screen, plot core.Rect, sc Scale) {
	bg := theme.Active().ChartPlotBg
	slot := max(plot.W/len(v.Bars), 1)
	barW := v.BarWidth
	if barW <= 0 {
		// Capped rather than filling the slot: two bars in a wide panel would become
		// two 20-column slabs, a colour field rather than a pair of measured values.
		barW = core.Clamp(slot-1, 1, maxAutoBarWidth)
	}
	barW = min(barW, slot)

	for i, bar := range v.Bars {
		// Centre the bar in its slot so the gaps are even and the label lines up with
		// the bar.
		x := plot.X + i*slot + (slot-barW)/2
		if x >= plot.Right() {
			return
		}
		if bar.total() <= 0 {
			continue
		}
		cells := composeStack(plot.H, bar.segments(sc, plot.H), bg)
		for c := 0; c < barW && x+c < plot.Right(); c++ {
			drawVRun(s, x+c, plot.Bottom()-1, cells)
		}
	}
}

// drawLabels writes one label per bar, centred on its slot and clipped to
// it so neighbouring labels can't run together.
func (v VBarChart) drawLabels(s tcell.Screen, plot, row core.Rect) {
	if row.W <= 0 || row.H <= 0 {
		return
	}
	blankRect(s, row)
	style := theme.StyleChartAxis()
	slot := plot.W / len(v.Bars)
	if slot < 1 {
		return
	}
	for i, bar := range v.Bars {
		label := bar.labelFor(slot - 1)
		x := max(plot.X+i*slot+(slot-core.DisplayWidth(label))/2, plot.X+i*slot)
		core.DrawTextClipped(s, x, row.Y, plot.Right()-x, style, label)
	}
}
