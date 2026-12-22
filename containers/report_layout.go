package containers

import (
	"math"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/charts"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/layout"
)

// ReportChild is borrowed UI, not a resource owned or closed by the report.
type ReportChild interface {
	SetBounds(x, y, w, h int)
	Draw(tcell.Screen)
}

// ReportNode is either a child/tool/paint slot or a pair of nested sections.
// A pair uses Splitter, measured first-section height, or fixed Rows, in that
// order. FromEnd reserves Rows for Second instead. Nodes belong to one tree.
type ReportNode struct {
	Child ReportChild
	Tools *controls.ToolRow
	Menu  controls.MenuShower
	// Disabled tints the whole ToolRow; action gates remain on ToolRow itself.
	Disabled func() bool
	// ToolsText is passive text beside Tools, fitted and drawn as TabGroup's
	// ToolsText is (ToolRow.LayoutWithText/DrawWithText), with the same
	// ReserveToolsText choice. It is read at every layout and draw. A row with
	// ToolsText cannot also set Disabled: DrawWithText does not dim More.
	ToolsText        func() string
	ReserveToolsText bool
	Paint            func(tcell.Screen, core.Rect)
	// Place binds geometry for callback-only slots, without fetching data.
	Place func(core.Rect)
	// Mouse handles fresh input for one action slot; the report owns its latch.
	Mouse func(*tcell.EventMouse, core.Rect) bool

	First, Second *ReportNode
	Splitter      *layout.Splitter
	Rows          int
	FromEnd       bool
	ShowAbove     int
	Measure       func(width int) int
	MinRows       int
	MaxShare      float64

	Title        func() string
	TitleMinRows int
	// Compact omits the title rather than hiding a section below TitleMinRows.
	Compact bool

	slot, rect core.Rect
	title      bool
}

// Bounds is the actual content rectangle, excluding an optional section bar.
func (n *ReportNode) Bounds() core.Rect { return n.rect }

func reportFit(r, parent core.Rect) core.Rect {
	r.X = core.Clamp(r.X, parent.X, parent.Right())
	r.Y = core.Clamp(r.Y, parent.Y, parent.Bottom())
	r.W = min(max(0, r.W), parent.Right()-r.X)
	r.H = min(max(0, r.H), parent.Bottom()-r.Y)
	return r
}

func (n *ReportNode) place(r core.Rect) {
	n.slot, n.rect, n.title = r, r, false
	if n.First != nil {
		var a, b core.Rect
		switch {
		case n.Splitter != nil:
			n.Splitter.SetBounds(r.X, r.Y, r.W, r.H)
			a, b = reportFit(n.Splitter.FirstRect(), r), reportFit(n.Splitter.SecondRect(), r)
		default:
			height := n.Rows
			if n.Measure != nil {
				share := n.MaxShare
				if !(share > 0 && share <= 1) {
					share = 1
				}
				height = max(n.MinRows, min(n.Measure(r.W), int(math.Floor(float64(r.H)*share))))
			}
			if r.H <= n.ShowAbove {
				height = 0
			}
			height = core.Clamp(height, 0, r.H)
			if n.FromEnd {
				height = r.H - height
			}
			a = core.Rect{X: r.X, Y: r.Y, W: r.W, H: height}
			b = core.Rect{X: r.X, Y: r.Y + height, W: r.W, H: r.H - height}
		}
		n.First.place(a)
		n.Second.place(b)
		return
	}
	if n.Title != nil {
		if r.H >= max(2, n.TitleMinRows) {
			n.title = true
			n.rect.Y++
			n.rect.H--
		} else if !n.Compact {
			n.rect.Y = r.Bottom()
			n.rect.H = 0
		}
	}
	if n.Child != nil {
		n.Child.SetBounds(n.rect.X, n.rect.Y, n.rect.W, n.rect.H)
	}
	if n.Place != nil {
		n.Place(n.rect)
	}
	if n.Tools != nil {
		n.layoutTools()
	}
}

// layoutTools places Tools, beside ToolsText when it is set, so drawing and
// Press hit-test the same cells.
func (n *ReportNode) layoutTools() {
	if n.ToolsText != nil {
		n.Tools.LayoutWithText(n.rect, "", n.ToolsText(), n.ReserveToolsText)
		return
	}
	n.Tools.Layout(n.rect, "")
}

func (n *ReportNode) draw(s tcell.Screen) {
	if n.First != nil {
		n.First.draw(s)
		n.Second.draw(s)
		if n.Splitter != nil {
			n.Splitter.Draw(s)
		}
		return
	}
	if n.title && n.slot.W > 0 {
		charts.DrawSectionBar(s, core.Rect{X: n.slot.X, Y: n.slot.Y, W: n.slot.W, H: 1}, n.Title(), nil)
	}
	if n.rect.W <= 0 || n.rect.H <= 0 {
		return
	}
	clip := core.NewClipScreen(s)
	clip.SetClip(n.rect)
	if layered, ok := n.Child.(interface{ DrawContent(tcell.Screen) }); ok {
		layered.DrawContent(clip)
	} else if n.Child != nil {
		n.Child.Draw(clip)
	}
	if n.Tools != nil {
		// Labels and text can change without a resize; native ToolRow keeps
		// its hit geometry.
		if n.ToolsText != nil {
			n.Tools.DrawWithText(clip, n.rect, "", n.ToolsText(), n.ReserveToolsText)
		} else {
			n.layoutTools()
			n.Tools.Draw(clip, n.rect, nil, n.Disabled != nil && n.Disabled())
		}
	}
	if n.Paint != nil {
		n.Paint(clip, n.rect)
	}
}
