package widgets

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// PassiveColumn has a fixed cell width including one trailing blank column.
type PassiveColumn struct {
	Title string
	Width int
	Right bool
}

// PassiveTable draws formatted rows inside its parent's viewport. It has no
// focus, selection, input or independent scrolling. Row is a pure presentation
// provider, called only for visible rows; it must not load data.
type PassiveTable struct {
	Columns    []PassiveColumn
	Rows       int
	Row        func(index int) []string
	Empty      string
	PaddingX   int
	HideHeader bool
}

func (p PassiveTable) Draw(s tcell.Screen, r core.Rect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	style := theme.StylePanel()
	core.FillRect(s, r, ' ', style)
	padding := min(max(p.PaddingX, 0), r.W)
	inner := core.Rect{X: r.X + padding, Y: r.Y, W: max(r.W-padding-padding, 0), H: r.H}
	if inner.W <= 0 {
		return
	}
	if !p.HideHeader {
		head := theme.StyleGridHeader()
		core.FillRect(s, core.Rect{X: inner.X, Y: inner.Y, W: inner.W, H: 1}, ' ', head)
		p.drawRow(s, inner, head, nil, true)
		inner.Y++
		inner.H--
	}
	if inner.H <= 0 {
		return
	}
	if p.Rows <= 0 || p.Row == nil {
		core.DrawTextClipped(s, inner.X, inner.Y, inner.W,
			style.Foreground(theme.Active().TextDim), p.Empty)
		return
	}
	for row := range min(p.Rows, inner.H) {
		line := inner
		line.Y += row
		p.drawRow(s, line, style, p.Row(row), false)
	}
}

func (p PassiveTable) drawRow(s tcell.Screen, r core.Rect, style tcell.Style, cells []string, header bool) {
	x := r.X
	for i, col := range p.Columns {
		if x >= r.Right() || !header && i >= len(cells) {
			return
		}
		w := min(max(col.Width, 0), r.Right()-x)
		if w == 0 {
			continue
		}
		text := col.Title
		if !header {
			text = cells[i]
		}
		if col.Right {
			core.DrawTextRight(s, x, r.Y, w-1, style, text)
		} else {
			core.DrawTextClipped(s, x, r.Y, w-1, style, text)
		}
		x += w
	}
}
