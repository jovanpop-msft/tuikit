package layout

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// armsAt returns the arms of the rune drawn at (x, y), zero for anything else.
func armsAt(s tcell.Screen, x, y int) core.BoxArms {
	str, _, _ := s.Get(x, y)
	r := []rune(str)
	if len(r) != 1 {
		return 0
	}
	return core.BoxArmsOf(r[0])
}

// drawJoined redraws the bar of a SetJoinedFrames splitter over the edges the
// two panes' frames drew on it. Its ends join both frames' borders (┬ ┴, or
// ├ ┤ across a horizontal bar); along its length each cell gets an arm toward
// a neighbour whose line points at it, so a separator drawn inside either pane
// meets the bar as a tee, or a cross where both do. A cell holding no line
// along the bar is left alone: something drawn over the frames (a pane's
// popup) covers it.
func (sp *Splitter) drawJoined(s tcell.Screen) {
	style := theme.StyleBorder()
	if sp.active {
		style = theme.StyleActiveBorder()
	}
	if sp.dragging {
		p := theme.Active()
		style = theme.On(p.SplitterHover, p.TextDim)
	}
	pos := sp.SplitPos()
	// along/across are the arms along the bar and toward its two sides, and
	// cell maps a step along the bar and an offset across it to a screen cell.
	alongBack, alongFwd, sideBack, sideFwd := core.ArmUp, core.ArmDown, core.ArmLeft, core.ArmRight
	start, n := sp.rect.Y, sp.rect.H
	cell := func(i, d int) (int, int) { return pos + d, i }
	if sp.dir == SplitterHorizontal {
		alongBack, alongFwd, sideBack, sideFwd = core.ArmLeft, core.ArmRight, core.ArmUp, core.ArmDown
		start, n = sp.rect.X, sp.rect.W
		cell = func(i, d int) (int, int) { return i, pos + d }
	}
	origin, size := sp.axis()
	for i := start; i < start+n; i++ {
		x, y := cell(i, 0)
		if armsAt(s, x, y)&(alongBack|alongFwd) == 0 {
			continue
		}
		var arms core.BoxArms
		if i > start {
			arms |= alongBack
		}
		if i < start+n-1 {
			arms |= alongFwd
		}
		if i == start || i == start+n-1 {
			// The ends sit on both frames' outer borders, or on the active
			// side's alone (SetActiveSide).
			if sp.side != SideSecond {
				arms |= sideBack
			}
			if sp.side != SideFirst {
				arms |= sideFwd
			}
		} else {
			if pos > origin {
				if bx, by := cell(i, -1); armsAt(s, bx, by)&sideFwd != 0 {
					arms |= sideBack
				}
			}
			if pos < origin+size-1 {
				if fx, fy := cell(i, 1); armsAt(s, fx, fy)&sideBack != 0 {
					arms |= sideFwd
				}
			}
		}
		if r := core.BoxRune(arms); r != 0 {
			core.PutRune(s, x, y, r, style)
		}
	}
}

// teeFrameEdge turns the frame edge at column x, rows y+1 to y+h-2 (its
// corners excluded), into ├ or ┤ wherever a line drawn inside the frame meets
// it; inward is +1 for a left edge, whose inside is to its right, and -1 for a
// right edge. A cell no longer holding the edge's │ is left alone: something
// drawn over the frame covers it. The cell keeps its style.
func teeFrameEdge(s tcell.Screen, x, y, h, inward int) {
	toward, tee := core.ArmLeft, '├'
	if inward < 0 {
		toward, tee = core.ArmRight, '┤'
	}
	for row := y + 1; row < y+h-1; row++ {
		str, style, _ := s.Get(x, row)
		if str != "│" || armsAt(s, x+inward, row)&toward == 0 {
			continue
		}
		core.PutRune(s, x, row, tee, style)
	}
}
