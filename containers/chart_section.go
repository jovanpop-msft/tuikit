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
	if r.W <= 0 || r.H <= 0 {
		return nil
	}
	y := r.Y
	if c.Header != nil {
		h := min(max(c.HeaderRows, 0), r.H)
		c.Header.SetBounds(r.X, y, r.W, h)
		c.Header.Draw(s)
		y += h
	}
	var hits []charts.PlotHit
	for _, section := range c.Sections {
		body, next := DrawChartSectionBody(s, r, y, section.bodyHeight(), section.Title, section.KPIs)
		y = next
		if body.W <= 0 || body.H <= 0 || len(section.Panels) == 0 {
			continue
		}
		if side := section.SidePanel; side != nil {
			width := min(side.PreferredWidth, body.W/2)
			if width >= max(side.MinWidth, 1) && width+1 < body.W {
				hits = append(hits, side.Panel.Draw(s, core.Rect{X: body.X, Y: body.Y, W: width, H: body.H})...)
				body.X += width + 1
				body.W -= width + 1
			}
		}
		panels := SplitChartPanels(body, len(section.Panels))
		for i, panel := range panels {
			source := i
			if len(panels) < len(section.Panels) && section.NarrowPanel >= 0 && section.NarrowPanel < len(section.Panels) {
				source = section.NarrowPanel
			}
			hits = append(hits, section.Panels[source].Draw(s, panel)...)
		}
	}
	return hits
}

// DrawChartSectionBody is the shared heading/body allocation for a host with
// a specialized panel arrangement. Content below the canvas has zero height.
func DrawChartSectionBody(s tcell.Screen, r core.Rect, y, bodyRows int, title string, kpis []charts.KPI) (core.Rect, int) {
	bodyRows = max(bodyRows, 0)
	if y >= r.Y && y < r.Bottom() && r.W > 0 {
		charts.DrawSectionBar(s, core.Rect{X: r.X, Y: y, W: r.W, H: charts.SectionBarHeight}, title, kpis)
	}
	body := core.Rect{X: r.X, Y: y + charts.SectionBarHeight, W: r.W, H: bodyRows}
	body.H = max(min(body.H, r.Bottom()-body.Y), 0)
	return body, y + charts.SectionBarHeight + bodyRows
}

// SplitChartPanels keeps a single readable panel when the complete equal-width
// set cannot fit. Both section composition and specialized hosts use this policy.
func SplitChartPanels(r core.Rect, count int) []core.Rect {
	if count <= 0 {
		return nil
	}
	panels := core.SplitColumns(r, count, 1, 24)
	if len(panels) < count {
		return []core.Rect{r}
	}
	return panels
}
