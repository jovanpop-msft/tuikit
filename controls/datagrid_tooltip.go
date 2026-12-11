package controls

import (
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

type gridCellTooltip struct {
	enabled, visible bool
	x, y             int
}

// CellTooltipSource supplies explanatory hints, including for values that fit.
// An empty hint uses the ordinary clipped-cell preview instead.
type CellTooltipSource interface {
	CellTooltip(row, col int) string
}

// SetCellTooltips opts into passive previews for clipped data cells.
// Hints draw through DrawOverlay without taking focus, selection or input.
func (g *DataGrid) SetCellTooltips(enabled bool) {
	g.cellTip.enabled = enabled
	g.ClearCellTooltip()
}

// ClearCellTooltip hides the current hint, for example when its host hides a tab.
func (g *DataGrid) ClearCellTooltip() {
	g.cellTip.visible = false
}

func (g *DataGrid) trackCellTooltip(ev *tcell.EventMouse) {
	g.ClearCellTooltip()
	if !g.cellTip.enabled || ev.Buttons() != tcell.ButtonNone || g.OverlayActive() {
		return
	}
	if _, held := g.gesture.Owner(); held {
		return
	}
	if _, held := g.parentPress.Owner(); held {
		return
	}
	x, y := ev.Position()
	if !g.rect.Contains(x, y) {
		return
	}
	g.cellTip.x, g.cellTip.y, g.cellTip.visible = x, y, true
}

func (g *DataGrid) cellTooltipText() string {
	if !g.cellTip.enabled || !g.cellTip.visible || g.OverlayActive() || g.errorMode {
		return ""
	}
	row := g.rowAtY(g.cellTip.y)
	col, ok := g.colAt(g.cellTip.x)
	if row < 0 || !ok || g.RowKindAt(row) == RowGroup || g.IsNull(row, col) {
		return ""
	}
	cells := g.Row(row)
	if col >= len(cells) {
		return ""
	}
	if g.CanShowCellTooltip != nil && !g.CanShowCellTooltip(row, col) {
		return ""
	}
	x := g.rect.X + g.gutterWidth()
	for i := g.scrollCol; i < col; i++ {
		x += g.colWidths[i]
	}
	width := min(g.colWidths[col], g.rect.Right()-x)
	if g.cellTip.x <= x || g.cellTip.x >= x+width-1 {
		return ""
	}
	if source, ok := g.rows.(CellTooltipSource); ok {
		if text := source.CellTooltip(row, col); text != "" {
			return text
		}
	}
	text := cells[col]
	available := max(0, width-2)
	display := g.displayCell(row, col, text, available+1)
	if !strings.ContainsAny(text, "\r\n\t") && core.DisplayWidthAtMost(display, available+1) <= available {
		return ""
	}
	return text
}

func (g *DataGrid) drawCellTooltip(s tcell.Screen) {
	text := g.cellTooltipText()
	if text == "" {
		return
	}
	sw, sh := s.Size()
	if sw < 6 || sh < 5 {
		return
	}
	innerWidth := min(76, sw-4)
	runes := 0
	for at := range text {
		if runes == 400 {
			text = text[:at] + "…"
			break
		}
		runes++
	}
	lines := core.WrapParagraphs(text, innerWidth)
	if limit := min(6, sh-4); len(lines) > limit {
		lines = lines[:limit]
		lines[limit-1] = core.Truncate(lines[limit-1]+" …", innerWidth)
	}
	if len(lines) == 0 {
		return
	}
	width := 0
	for _, line := range lines {
		width = max(width, core.DisplayWidthAtMost(line, innerWidth))
	}
	width += 2
	height := len(lines) + 2
	x := core.Clamp(g.cellTip.x, 1, max(1, sw-width-1))
	y := g.cellTip.y + 1
	if y+height > sh {
		y = g.cellTip.y - height
	}
	y = core.Clamp(y, 0, sh-height)
	rect := core.Rect{X: x, Y: y, W: width, H: height}
	style := theme.StyleTooltip()
	core.FillRect(s, rect, ' ', style)
	core.DrawBox(s, rect, style)
	for i, line := range lines {
		core.DrawTextClipped(s, x+1, y+1+i, width-2, style, line)
	}
}
