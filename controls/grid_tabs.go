package controls

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
)

// GridTab declares one read-only grid page and its remembered order.
type GridTab struct {
	Label, Text string
	Sort        GridSort
}

type GridTabsOptions struct {
	Header        *HeaderBar
	AutoAlign     func([]string) func(string) CellClass
	OnCopyRequest func(string)
	OnShowValue   func(int, string, string) bool
	OnSelect      func(int)
	OnSortChanged func(int, GridSort)
}

// GridTabs constructs read-only DataGrids under the existing TabGroup.
// Loading, row identity, cache policy and resource lifetime belong to its host.
type GridTabs struct {
	*TabGroup
	grids   []*DataGrid
	options GridTabsOptions
}

func NewGridTabs(pages []GridTab, options GridTabsOptions) *GridTabs {
	g := &GridTabs{TabGroup: NewTabGroupWithPages(nil, options.OnSelect), options: options}
	if options.Header != nil {
		g.Header = options.Header
		g.Layout.SpacerRows, g.Layout.KeepHeader = 1, true
	}
	g.SetPages(pages)
	return g
}

// SetPages replaces the owned presentation controls, without invoking activation.
func (g *GridTabs) SetPages(pages []GridTab) {
	content := make([]TabPage, len(pages))
	grids := make([]*DataGrid, len(pages))
	for i, page := range pages {
		grid := NewDataGrid()
		grid.SetCellCursor(true)
		grid.SetFrameEdges(true, true)
		grid.SetAutoAlign(g.options.AutoAlign)
		grid.OnCopyRequest, grid.OnShowValue = g.options.OnCopyRequest, g.options.OnShowValue
		grid.OnRowDoubleClick = func(int) { grid.ShowValue() }
		grid.OnSourceChanging = func() { g.CancelPageInput(i) }
		grid.OnSortChanged = func(order GridSort) {
			if g.options.OnSortChanged != nil {
				g.options.OnSortChanged(i, order)
			}
		}
		grid.SetSort(page.Sort)
		content[i] = TabPage{Label: page.Label, Text: page.Text, Content: grid}
		grids[i] = grid
	}
	g.TabGroup.SetPages(content)
	for _, old := range g.grids {
		old.OnSourceChanging, old.OnSortChanged = nil, nil
		old.DismissOverlay()
	}
	g.grids = grids
}

// Grid exposes the actual page control for data, status and error updates.
func (g *GridTabs) Grid(index int) *DataGrid { return g.grids[index] }

// InvalidatePage leaves readable rows in place but ends input against their old identity.
func (g *GridTabs) InvalidatePage(index int, status string) {
	g.CancelPageInput(index)
	g.Grid(index).DismissOverlay()
	g.Grid(index).SetStatus(status)
}

func (g *GridTabs) DrawContent(s tcell.Screen) {
	for _, grid := range g.grids {
		grid.SetLeadingSeparator(theme.Active().ShowGridLeadingSeparator)
		grid.SetTrailingSeparator(theme.Active().ShowGridTrailingSeparator)
	}
	g.TabGroup.DrawContent(s)
}

func (g *GridTabs) Draw(s tcell.Screen) {
	g.DrawContent(s)
	g.DrawOverlay(s)
}
