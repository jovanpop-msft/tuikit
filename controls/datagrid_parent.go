package controls

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

func (g *DataGrid) parentRowConfigured() bool {
	return theme.Active().GridShowParentRow && g.OnParentClick != nil && len(g.columns) > 0
}

func (g *DataGrid) parentRowVisible() bool {
	return g.parentRowConfigured() && g.rect.W > 0 && g.rect.H >= 3
}

// ParentRowAt reports a hit on visible parent chrome, including decorative cells.
func (g *DataGrid) ParentRowAt(x, y int) bool {
	return g.parentRowVisible() && g.rect.Contains(x, y) && y == g.rect.Y+1
}

// ResetParentClickPair interrupts pending clicks without releasing a held press.
// Hosts call it when they consume an intervening key or fresh mouse press.
func (g *DataGrid) ResetParentClickPair() { g.parentClicks.Reset() }

// FocusParent focuses visible parent chrome without changing the data cursor.
// It does not activate the parent or request keyboard focus from the host.
func (g *DataGrid) FocusParent() bool {
	if !g.parentRowVisible() {
		return false
	}
	g.focusParentRow()
	return true
}

func (g *DataGrid) parentRowFocused() bool {
	return g.parentRowVisible() && (g.parentFocused || g.rows.Len() == 0)
}

func (g *DataGrid) restoreParentFocus(focused bool) {
	g.parentFocused = focused && g.parentRowVisible()
	if g.parentFocused {
		g.scrollCol = 0
		g.revealPending = false
	}
}

func (g *DataGrid) focusParentRow() {
	if _, held := g.gesture.Owner(); held {
		g.parentPress = g.gesture
		g.gesture.Release()
	} else if g.parentMousePress.Held() {
		// Source replacement may discard the owner, but not the physical press.
		g.parentPress.Arm(tcell.NewEventMouse(-1, -1, tcell.Button1, tcell.ModNone), gridInert)
	}
	g.collapseSelection()
	g.restoreParentFocus(true)
}

func (g *DataGrid) handleParentKey(ev *tcell.EventKey) (bound, acted bool) {
	if !g.parentRowVisible() {
		return false, false
	}
	if g.dataRows() == 0 {
		g.focusParentRow()
		if ev.Key() != tcell.KeyEnter {
			return true, false
		}
	}
	if !g.parentRowFocused() {
		if ev.Key() == tcell.KeyUp && ev.Modifiers() == tcell.ModNone && g.selRow == 0 {
			g.focusParentRow()
			return true, true
		}
		return false, false
	}
	if ev.Modifiers() != tcell.ModNone {
		return true, false
	}
	switch ev.Key() {
	case tcell.KeyEnter:
		if g.CanNavigateParent == nil || g.CanNavigateParent() {
			g.parentFocused = false
			g.OnParentClick()
		}
		// Even an inert root Enter belongs to the chrome, not the remembered cell.
		return true, true
	case tcell.KeyDown:
		if g.rows.Len() == 0 {
			return true, false
		}
		prevRow := g.selRow
		if g.cellCursor {
			g.SetSelectedCell(0, g.selCol)
		} else {
			g.SetSelectedRow(0)
		}
		if g.selRow != prevRow && g.OnSelectRow != nil {
			g.OnSelectRow(g.selRow)
		}
		return true, true
	case tcell.KeyPgUp, tcell.KeyPgDn, tcell.KeyHome, tcell.KeyEnd:
		if g.rows.Len() == 0 {
			return true, false
		}
		g.parentFocused = false
		g.applyKey(ev)
		if g.cellCursor {
			g.ensureVisibleCol()
		}
		return true, true
	default:
		return true, false
	}
}

func (g *DataGrid) parentCell(col int) string {
	switch {
	case col == 0:
		return "/.."
	case col == 1:
		return "UP--DIR"
	default:
		return ""
	}
}

func (g *DataGrid) recordParentLayout(configured bool) {
	if configured != g.parentLayout {
		g.parentClicks.Reset()
	}
	g.parentLayout = configured
	if !g.parentRowVisible() {
		g.parentFocused = false
		g.parentClicks.Reset()
	}
}

func (g *DataGrid) syncParentLayout() {
	configured := g.parentRowConfigured()
	if !g.parentRowVisible() {
		g.parentFocused = false
		g.parentClicks.Reset()
	}
	if (configured || g.parentLayout) && (g.widthsDirty || configured != g.parentLayout) {
		g.reapplyColWidths()
	}
	if g.parentRowFocused() {
		g.scrollCol = 0
		g.revealPending = false
	}
}

func (g *DataGrid) drawParentRow(s tcell.Screen) bool {
	if !g.parentRowVisible() {
		return false
	}
	style := theme.StyleGridRow()
	if g.parentRowFocused() {
		style = theme.StyleGridSelected()
		if !g.active {
			style = theme.StyleGridInactiveSelected()
		}
	}
	y := g.rect.Y + 1
	core.FillRect(s, core.Rect{X: g.rect.X, Y: y, W: g.rect.W, H: 1}, ' ', style)
	gw := g.gutterWidth()
	if gw > 0 && gw <= g.rect.W {
		g.drawGutterCell(s, y, "", style, false)
	}
	if g.errorMode && (len(g.colWidths) == 0 || g.colWidths[0] <= 0) {
		return true
	}
	cells := make([]string, len(g.columns))
	for i := range cells {
		cells[i] = g.parentCell(i)
	}
	g.drawRow(s, y, -1, cells, nil, style, gw, 1, 0)
	return true
}

func (g *DataGrid) onParentCell(x, y int) bool {
	if !g.parentRowVisible() || y != g.rect.Y+1 || g.scrollCol != 0 || len(g.colWidths) == 0 {
		return false
	}
	left := g.rect.X + g.gutterWidth()
	width := g.colWidths[0]
	visible := min(width, g.rect.Right()-left)
	return visible > 2 && x >= left && x < left+visible && x != left+width-1
}
