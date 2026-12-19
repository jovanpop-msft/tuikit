package widgets

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// FactList draws formatted label/value pairs down columns inside its parent's
// viewport, without focus, input or independent scrolling. Row is a pure
// presentation provider, called only for visible facts; it must not load data.
type FactList struct {
	Rows int
	Row  func(index int) (label, value string)
	// ColumnWidth includes a trailing blank cell. Nonpositive means one column.
	ColumnWidth int
	LabelWidth  int
	PaddingX    int
	Empty       string
}

func (p FactList) Draw(s tcell.Screen, r core.Rect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	style := theme.StylePanel()
	labelStyle := style.Foreground(theme.Active().TextDim)
	core.FillRect(s, r, ' ', style)
	padding := min(max(p.PaddingX, 0), r.W)
	inner := core.Rect{X: r.X + padding, Y: r.Y, W: max(r.W-padding-padding, 0), H: r.H}
	if inner.W <= 0 {
		return
	}
	if p.Rows <= 0 || p.Row == nil {
		core.DrawTextClipped(s, inner.X, inner.Y, inner.W, labelStyle, p.Empty)
		return
	}
	columnW := p.ColumnWidth
	if columnW <= 0 {
		columnW = inner.W
	}
	cols := max(inner.W/columnW, 1)
	rows := min((p.Rows-1)/cols+1, inner.H)
	w := min(columnW, inner.W) - 1
	if w <= 0 {
		return
	}
	labelW := min(max(p.LabelWidth, 0), w)
	for i := 0; i < p.Rows; i++ {
		col, row := i/rows, i%rows
		if col >= cols {
			break
		}
		label, value := p.Row(i)
		x, y := inner.X+col*columnW, inner.Y+row
		core.DrawTextClipped(s, x, y, labelW, labelStyle, label)
		core.DrawTextClipped(s, x+labelW, y, w-labelW, style, value)
	}
}
