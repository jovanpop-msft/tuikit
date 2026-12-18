package charts

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// Panel composes a title, optional warning/legend and either a plot or passive
// content. Renderers receive only the space remaining after its chrome.
type Panel struct {
	Title   string
	Plot    func(tcell.Screen, core.Rect) PlotHit
	Content func(tcell.Screen, core.Rect)
	Legend  []LegendItem
	Warning string
	// Message replaces plot/content with a single dimmed status line.
	Message string
	// Clear repaints the allocated surface, including padding. Leave false
	// when a parent canvas owns that background.
	Clear bool
	// ContentRows requests enough inner rows when composed in ChartSections.
	// Zero leaves height to the section's fixed allocation.
	ContentRows int
}

// Height is the requested content height plus this panel's own chrome.
func (p Panel) Height() int {
	if p.ContentRows <= 0 {
		return 0
	}
	h := p.ContentRows
	if p.Title != "" {
		h++
	}
	if p.Warning != "" {
		h++
	}
	if len(p.Legend) > 0 {
		h++
	}
	return h
}

func (p Panel) Draw(s tcell.Screen, r core.Rect) []PlotHit {
	if r.W <= 0 || r.H <= 0 {
		return nil
	}
	if p.Clear {
		core.FillRect(s, r, ' ', theme.StylePanel())
	}
	inner := r
	if p.Title != "" {
		inner = DrawPanelTitle(s, r, p.Title)
	}
	if inner.W <= 0 || inner.H <= 0 {
		return nil
	}
	if p.Warning != "" && inner.H > 1 {
		core.DrawTextClipped(s, inner.X, inner.Bottom()-1, inner.W,
			theme.StylePanel().Foreground(theme.Active().Warning), p.Warning)
		inner.H--
	}
	if len(p.Legend) > 0 && inner.H > 1 {
		DrawLegend(s, core.Rect{X: inner.X, Y: inner.Bottom() - 1, W: inner.W, H: 1}, p.Legend)
		inner.H--
	}
	if p.Message != "" {
		core.DrawTextClipped(s, inner.X, inner.Y, inner.W,
			theme.StylePanel().Foreground(theme.Active().TextDim), p.Message)
	} else if p.Plot != nil {
		hit := p.Plot(s, inner)
		hit.Title = p.Title
		if hit.Plot.W > 0 && hit.Plot.H > 0 && len(hit.Series) > 0 {
			return []PlotHit{hit}
		}
	} else if p.Content != nil {
		p.Content(s, inner)
	}
	return nil
}

// DrawHit returns the geometry from the same layout pass that drew the chart.
func (h HistoryChart) DrawHit(s tcell.Screen, r core.Rect) PlotHit {
	plot, timeRow := h.DrawFrame(s, r)
	return PlotHit{Plot: plot, TimeRow: timeRow, Series: h.Series}
}

func (h StackedHistoryChart) DrawHit(s tcell.Screen, r core.Rect) PlotHit {
	plot, timeRow := h.DrawFrame(s, r)
	return PlotHit{Plot: plot, TimeRow: timeRow, Series: h.Series}
}

func (b StackedBar) DrawHit(s tcell.Screen, r core.Rect) PlotHit {
	return PlotHit{Plot: b.Draw(s, r), Series: b.Series, Snapshot: true, SnapshotIndex: b.Index}
}
