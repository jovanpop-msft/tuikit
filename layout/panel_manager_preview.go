package layout

import (
	"slices"
	"strings"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// ListPreviewer is an optional interface a Panel may implement to show a
// preview of its content (e.g. a query's first lines) beside its row while
// the mouse hovers it in the tab bar's drop-down list. "" shows none.
type ListPreviewer interface {
	ListPreview() string
}

// A preview shows at most this many lines of at most this many columns each,
// and it drops below the hovered row when fewer than previewMinWidth columns
// are free beside the list.
const (
	previewMaxLines = 10
	previewMaxWidth = 50
	previewMinWidth = 10
)

// hoverCombo tracks the drop-down row under a mouse moving with no button
// held; the scrollbar column is not a row.
func (pm *PanelManager) hoverCombo(mx, my int) {
	pm.comboHover = nil
	listX, listW, listH := pm.comboGeom()
	if pm.comboScrollbarVisible(listH) {
		listW--
	}
	row := my - pm.contentY()
	if mx < listX || mx >= listX+listW || row < 0 || row >= listH {
		return
	}
	if i := row + pm.comboScroll; i < len(pm.panels) {
		pm.comboHover = pm.panels[i]
	}
}

// previewLines is the hovered panel's preview cut to previewMaxLines lines of
// previewMaxWidth columns, trailing blank lines dropped; nil for none.
func previewLines(p Panel) []string {
	lp, ok := p.(ListPreviewer)
	if !ok {
		return nil
	}
	text := strings.ReplaceAll(lp.ListPreview(), "\t", "    ")
	lines := strings.Split(strings.TrimRight(text, " \r\n"), "\n")
	if len(lines) > previewMaxLines {
		lines = lines[:previewMaxLines]
	}
	for i, l := range lines {
		lines[i] = core.Truncate(strings.TrimRight(l, " \r"), previewMaxWidth)
	}
	if len(lines) == 1 && lines[0] == "" {
		return nil
	}
	return lines
}

// previewLabelLines caps the full list label a clipped row's preview repeats.
const previewLabelLines = 4

// drawComboPreview draws the hovered row's preview: the panel's ListPreview,
// headed by its full list label when the row clips that (labelW columns), so
// two long names that differ only near their end can still be told apart.
// It sits left of the list, its first line level with the hovered row. With
// too little room there it goes over the list: below the hovered row, above
// it, or, when neither fits, over the whole list. The label outranks the
// preview for the rows there are; it all stays inside the content area,
// never over the tab row or the frame.
func (pm *PanelManager) drawComboPreview(s tcell.Screen, listX, listW, listH, labelW int) {
	i := slices.Index(pm.panels, pm.comboHover)
	row := i - pm.comboScroll
	if i < 0 || row < 0 || row >= listH {
		return
	}
	area := pm.contentRect()
	_, sh := s.Size()
	bottom := min(sh, area.Bottom())
	rowY := pm.contentY() + row
	maxW, beside := listX-area.X-2, true
	if maxW < previewMinWidth {
		maxW, beside = area.W-2, false
	}
	maxW = min(maxW, previewMaxWidth)
	if maxW < 1 {
		return
	}
	var head []string
	if label := panelListTitle(pm.comboHover); core.DisplayWidth(label) > labelW {
		head = core.WrapParagraphsLimit(label, maxW, previewLabelLines)
	}
	body := previewLines(pm.comboHover)
	rule := 0
	if len(head) > 0 && len(body) > 0 {
		rule = 1
	}
	need := len(head) + len(body) + rule + 2
	top := area.Y
	if !beside {
		switch {
		case need <= bottom-rowY-1:
			top = rowY + 1
		case need <= rowY-area.Y:
			top = rowY - need
		}
	}
	rows := bottom - top - 2
	head = head[:min(len(head), max(0, rows))]
	if len(body) > 0 && rows-len(head)-rule < 1 {
		body, rule = nil, 0
	}
	body = body[:min(len(body), max(0, rows-len(head)-rule))]
	if len(head) == 0 && len(body) == 0 {
		return
	}
	width := 0
	for _, ls := range [][]string{head, body} {
		for k, l := range ls {
			ls[k] = core.Truncate(l, maxW)
			width = max(width, core.DisplayWidth(ls[k]))
		}
	}
	rect := core.Rect{X: listX - width - 2, Y: top, W: width + 2, H: len(head) + len(body) + rule + 2}
	if beside {
		rect.Y = core.Clamp(rowY-1, area.Y, bottom-rect.H)
	} else {
		rect.X = max(area.X, min(listX+listW, area.Right())-rect.W)
	}
	style, border := theme.StyleTooltip(), theme.StyleCellTooltipBorder()
	core.FillRect(s, rect, ' ', style)
	core.DrawBox(s, rect, border)
	y := rect.Y + 1
	for _, l := range head {
		core.DrawTextClipped(s, rect.X+1, y, width, style, l)
		y++
	}
	if rule > 0 {
		core.DrawHLine(s, rect.X+1, y, width, border)
		y++
	}
	for _, l := range body {
		core.DrawTextClipped(s, rect.X+1, y, width, style, l)
		y++
	}
}
