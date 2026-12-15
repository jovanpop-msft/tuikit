package layout

import (
	"github.com/gdamore/tcell/v3"

	"github.com/radix29/tuikit/core"
)

// TitleBarRightRect is where DrawTitleBar puts right on a title bar at r: the
// right end of r's first row, one column in from the edge. Zero when right is
// empty or r is too narrow to leave the title a few columns beside it. A
// host that hit-tests the cell (a refresh button) computes it here, in
// SetBounds, so its hit-test and the drawing share one layout.
func TitleBarRightRect(r core.Rect, right string) core.Rect {
	return core.TitleBarRightRect(r, right)
}

// DrawTitleBar paints a panel's one-row title bar on r's first row:
// theme.StyleTitleActive when active, theme.StyleTitleInactive otherwise,
// title clipped one column in from each edge and short of right, which is
// drawn right-aligned (TitleBarRightRect) in the same style. It returns the
// right cell's rect, zero when nothing was drawn there.
func DrawTitleBar(s tcell.Screen, r core.Rect, title string, active bool, right string) core.Rect {
	return core.DrawTitleBar(s, r, title, active, right)
}
