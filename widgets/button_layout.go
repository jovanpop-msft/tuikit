package widgets

import "github.com/radix29/tuikit/core"

// ButtonLayout describes a right-aligned row and an optional separated left
// group. The left group drops to the following row when both do not fit.
type ButtonLayout struct {
	LeftX, LeftY   int
	RightX, RightY int
	GapX, GapW     int
}

// ButtonGroupWidth includes the standard two-column gaps.
func ButtonGroupWidth(labels []string) int {
	w := 0
	for i, label := range labels {
		if i > 0 {
			w += 2
		}
		w += core.DisplayWidth(label) + 4
	}
	return w
}

// LayoutButtonRow uses bounds as the row's available area, margins excluded.
func LayoutButtonRow(bounds core.Rect, left, right []string) ButtonLayout {
	l := ButtonLayout{
		LeftX: bounds.X, LeftY: bounds.Y,
		RightX: bounds.Right() - ButtonGroupWidth(right), RightY: bounds.Y,
		GapX: bounds.X,
	}
	if len(left) > 0 {
		if lw := ButtonGroupWidth(left); bounds.X+lw+1 <= l.RightX {
			l.GapX = bounds.X + lw + 2
		} else {
			l.LeftY++
		}
	}
	l.GapW = max(0, l.RightX-2-l.GapX)
	return l
}

// StepButton shares clamped/wrapping navigation with index-based dialog APIs.
func StepButton(i, dir, n int, wrap bool, enabled func(int) bool) int {
	if dir == 0 {
		return i
	}
	for k := 1; k <= n; k++ {
		j := i + k*dir
		if wrap {
			j = ((j % n) + n) % n
			if j == i {
				break
			}
		} else if j < 0 || j >= n {
			break
		}
		if enabled == nil || enabled(j) {
			return j
		}
	}
	return i
}
