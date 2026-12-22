package core

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
)

// TitleBarRightRect is the right-aligned cell of a visible one-row title bar,
// or zero when the bar is hidden or the cell does not fit.
func TitleBarRightRect(r Rect, right string) Rect {
	w := DisplayWidth(right)
	if r.H <= 0 || w == 0 || r.W < w+4 {
		return Rect{}
	}
	return Rect{X: r.X + r.W - w - 1, Y: r.Y, W: w, H: 1}
}

// DrawTitleBar draws a title and optional right cell using the current theme:
// theme.StylePanelTitle, a static info bar where the palette has one.
func DrawTitleBar(s tcell.Screen, r Rect, title string, active bool, right string) Rect {
	if r.W <= 0 || r.H <= 0 {
		return Rect{}
	}
	st := theme.StylePanelTitle(active)
	FillRect(s, Rect{X: r.X, Y: r.Y, W: r.W, H: 1}, ' ', st)
	titleW := r.W - 2
	rr := TitleBarRightRect(r, right)
	if rr.W > 0 {
		titleW = rr.X - r.X - 2
		DrawText(s, rr.X, rr.Y, st, right)
	}
	DrawTextClipped(s, r.X+1, r.Y, titleW, st, title)
	return rr
}
