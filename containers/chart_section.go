package containers

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/charts"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
)

// ChartSection is a KPI heading over a row of chart panels.
// Narrow sections show one panel at full width rather than unreadable slivers.
// The host chooses panel order, heights and metric interpretation.
type ChartSection struct {
	Title    string
	KPIs     []charts.KPI
	BodyRows int // minimum body height; panels may request more ContentRows
	Panels   []charts.Panel
	// NarrowPanel selects the panel retained when the complete row cannot fit.
	// Zero or an invalid index keeps the first panel.
	NarrowPanel int
	// SidePanel is an optional leading panel; the remaining width belongs to Panels.
	SidePanel *ChartSidePanel
}

// ChartSidePanel requests a leading allocation capped at half the section.
// It is omitted when PreferredWidth is nonpositive or the capped allocation
// cannot fit MinWidth. The remaining panels keep the ordinary narrow policy.
type ChartSidePanel struct {
	Panel          charts.Panel
	PreferredWidth int
	MinWidth       int
}

// ChartSections stacks sections below an optional actual HeaderBar. It owns
// layout and drawing only; providers must not acquire data.
type ChartSections struct {
	Header     *controls.HeaderBar
	HeaderRows int
	Sections   []ChartSection
}

func (c ChartSections) Height() int {
	h := 0
	if c.Header != nil {
		h = max(c.HeaderRows, 0)
	}
	for _, section := range c.Sections {
		h += charts.SectionBarHeight + section.bodyHeight()
	}
	return h
}

func (c ChartSection) bodyHeight() int {
	h := max(c.BodyRows, 0)
	for _, panel := range c.Panels {
		h = max(h, panel.Height())
	}
	if c.SidePanel != nil {
		h = max(h, c.SidePanel.Panel.Height())
	}
	return h
}

func (c ChartSections) Draw(s tcell.Screen, r core.Rect) []charts.PlotHit {
	var hits []charts.PlotHit
	c.walk(r, chartVisitor{
		header: func(h core.Rect) {
			c.Header.SetBounds(h.X, h.Y, h.W, h.H)
			c.Header.Draw(s)
		},
		bar: func(bar core.Rect, section ChartSection) {
			charts.DrawSectionBar(s, bar, section.Title, section.KPIs)
		},
		panel: func(place chartPlace, panel charts.Panel) {
			hits = append(hits, panel.Draw(s, place.rect)...)
		},
	})
	return hits
}

// PanelAt reports the panel whose whole allocation in Draw(s, r) contains
// (x, y), in r's coordinates: its title, plot and legend rows answer; the
// header, section bars and the gutters between panels do not. section indexes
// Sections; panel indexes that section's Panels as given, also after a narrow
// section kept only NarrowPanel, or is -1 for its SidePanel. It needs no prior
// Draw and calls no Plot, Content or header callback, so a host can resolve a
// press against the data it will draw next.
func (c ChartSections) PanelAt(r core.Rect, x, y int) (section, panel int, ok bool) {
	section, panel = -1, -1
	c.walk(r, chartVisitor{panel: func(place chartPlace, _ charts.Panel) {
		if !ok && place.rect.Contains(x, y) {
			section, panel, ok = place.section, place.source, true
		}
	}})
	return section, panel, ok
}

// chartPlace is one panel's allocation: source indexes its section's Panels,
// or is -1 for the SidePanel.
type chartPlace struct {
	section, source int
	rect            core.Rect
}

// chartVisitor receives a layout pass's pieces in drawing order; a nil func
// skips that piece.
type chartVisitor struct {
	header func(core.Rect)
	bar    func(core.Rect, ChartSection)
	panel  func(chartPlace, charts.Panel)
}

// walk is the one layout pass Draw and PanelAt share. It visits each piece as
// it places it, not after the whole layout, so Draw keeps measuring a section
// only once the pieces above it are drawn.
func (c ChartSections) walk(r core.Rect, v chartVisitor) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	y := r.Y
	if c.Header != nil {
		h := min(max(c.HeaderRows, 0), r.H)
		if v.header != nil {
			v.header(core.Rect{X: r.X, Y: y, W: r.W, H: h})
		}
		y += h
	}
	for i, section := range c.Sections {
		bar, body, next := chartSectionFrame(r, y, section.bodyHeight())
		if v.bar != nil && !bar.IsZero() {
			v.bar(bar, section)
		}
		y = next
		if body.W <= 0 || body.H <= 0 || len(section.Panels) == 0 {
			continue
		}
		if side := section.SidePanel; side != nil {
			width := min(side.PreferredWidth, body.W/2)
			if width >= max(side.MinWidth, 1) && width+1 < body.W {
				if v.panel != nil {
					v.panel(chartPlace{section: i, source: -1, rect: core.Rect{X: body.X, Y: body.Y, W: width, H: body.H}}, side.Panel)
				}
				body.X += width + 1
				body.W -= width + 1
			}
		}
		panels := SplitChartPanels(body, len(section.Panels))
		for j, panel := range panels {
			source := j
			if len(panels) < len(section.Panels) && section.NarrowPanel >= 0 && section.NarrowPanel < len(section.Panels) {
				source = section.NarrowPanel
			}
			if v.panel != nil {
				v.panel(chartPlace{section: i, source: source, rect: panel}, section.Panels[source])
			}
		}
	}
}

// DrawChartSectionBody is the shared heading/body allocation for a host with
// a specialized panel arrangement. Content below the canvas has zero height.
func DrawChartSectionBody(s tcell.Screen, r core.Rect, y, bodyRows int, title string, kpis []charts.KPI) (core.Rect, int) {
	bar, body, next := chartSectionFrame(r, y, bodyRows)
	if !bar.IsZero() {
		charts.DrawSectionBar(s, bar, title, kpis)
	}
	return body, next
}

// chartSectionFrame places a section's heading at row y of r and its body
// below it: the bar is zero when y is outside r, the body is clipped to r, and
// next is the row after the unclipped body.
func chartSectionFrame(r core.Rect, y, bodyRows int) (bar, body core.Rect, next int) {
	bodyRows = max(bodyRows, 0)
	if y >= r.Y && y < r.Bottom() && r.W > 0 {
		bar = core.Rect{X: r.X, Y: y, W: r.W, H: charts.SectionBarHeight}
	}
	body = core.Rect{X: r.X, Y: y + charts.SectionBarHeight, W: r.W, H: bodyRows}
	body.H = max(min(body.H, r.Bottom()-body.Y), 0)
	return bar, body, y + charts.SectionBarHeight + bodyRows
}

// ChartPanelMinWidth is the narrowest panel SplitChartPanels gives a section
// before it falls back to one full-width panel. A host deciding whether a
// strip is worth showing at all compares against it.
const ChartPanelMinWidth = 24

// SplitChartPanels keeps a single readable panel when the complete equal-width
// set cannot fit. Both section composition and specialized hosts use this policy.
func SplitChartPanels(r core.Rect, count int) []core.Rect {
	if count <= 0 {
		return nil
	}
	panels := core.SplitColumns(r, count, 1, ChartPanelMinWidth)
	if len(panels) < count {
		return []core.Rect{r}
	}
	return panels
}
