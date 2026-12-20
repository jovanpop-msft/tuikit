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
	// PaddingX adds horizontal inset after any title's own one-column inset.
	// Negative values are treated as zero.
	PaddingX int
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
	padding := min(max(p.PaddingX, 0), max(inner.W, 0))
	inner.X += padding
	inner.W -= 2 * padding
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

// Panel composes the snapshot's actual hit renderer with a title. A positive
// rowsDivisor allocates that fraction of the clipped panel height to the bar
// (at least one row), before the bar reserves its legend. Otherwise Rows applies.
func (b StackedBar) Panel(title string, rowsDivisor int) Panel {
	return Panel{Title: title, Plot: func(s tcell.Screen, r core.Rect) PlotHit {
		bar := b
		if rowsDivisor > 0 {
			height := r.H
			if title != "" {
				height += PanelTitleHeight
			}
			bar.Rows = max(height/rowsDivisor, 1)
		}
		return bar.DrawHit(s, r)
	}}
}
