package controls

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// HeaderContent is a passive child measured and placed by HeaderBar.
type HeaderContent interface {
	PreferredWidth(maxWidth int) int
	SetBounds(x, y, w, h int)
	Draw(tcell.Screen)
}

// HeaderBar draws plain identification/status data, optionally as a panel
// title with a raised action. Data formatting and action gates remain host-owned.
// Title uses theme.StylePanelTitle (the active/inactive title styles, or a
// static info bar) instead of Style, LeftStyle and RightStyle; Active has no
// effect outside Title mode.
type HeaderBar struct {
	Left, Right, RightCaption, SecondLine, Status string
	Style, LeftStyle, RightStyle                  tcell.Style
	Title, Active                                 bool
	ActionLabel                                   string
	ActionDisabled                                bool
	// ActionAfterLeft places the action one cell after Left rather than at the
	// right edge; Right then fills the rest of the row after it.
	ActionAfterLeft bool
	OnAction        func()
	// RightContent replaces Right with an actual passive child. The header
	// owns its bounds and reserves the same caption/action space.
	RightContent HeaderContent

	rect core.Rect
}

// SetBounds places the header.
func (h *HeaderBar) SetBounds(x, y, w, height int) {
	h.rect = core.Rect{X: x, Y: y, W: max(w, 0), H: max(height, 0)}
}

// Bounds returns the header's rectangle.
func (h *HeaderBar) Bounds() core.Rect { return h.rect }

// ActionRect shares the title-bar geometry used by Draw.
func (h *HeaderBar) ActionRect() core.Rect {
	rect := core.TitleBarRightRect(h.rect, h.ActionLabel)
	if h.ActionAfterLeft && !rect.IsZero() {
		rect.X = min(rect.X, h.rect.X+2+core.DisplayWidth(h.Left))
	}
	return rect
}

func (h *HeaderBar) styles() (bar, left, right tcell.Style) {
	bar = h.Style
	if bar == (tcell.Style{}) {
		bar = theme.StyleMenuBar()
	}
	left, right = h.LeftStyle, h.RightStyle
	if left == (tcell.Style{}) {
		left = theme.StyleMenuBarEmphasis()
	}
	if right == (tcell.Style{}) {
		right = bar
	}
	if h.Title {
		bar = theme.StylePanelTitle(h.Active)
		left, right = bar, bar
	}
	return
}

// Draw fits the left and right text around an optional action without overlap.
func (h *HeaderBar) Draw(s tcell.Screen) {
	r := h.rect
	if h.RightContent != nil {
		h.RightContent.SetBounds(r.X, r.Y, 0, 0)
	}
	if r.W <= 0 || r.H <= 0 {
		return
	}
	style, leftStyle, rightStyle := h.styles()
	core.FillRect(s, r, ' ', style)
	action := h.ActionRect()
	left := h.Left
	if !action.IsZero() {
		if h.ActionAfterLeft {
			core.DrawTextClipped(s, r.X+1, r.Y, action.X-r.X-2, leftStyle, left)
			r, left = core.Rect{X: action.Right(), Y: r.Y, W: r.Right() - action.Right(), H: r.H}, ""
		} else {
			r.W = action.X - r.X
		}
	}
	right, rightCaption, content := h.Right, h.RightCaption, h.RightContent
	if r.H == 1 && h.Status != "" {
		right, rightCaption, rightStyle = h.Status, "", style.Foreground(theme.Active().Warning)
		content = nil
	}
	rightWidth := core.DisplayWidth(right)
	if content != nil {
		rightWidth = core.Clamp(content.PreferredWidth(max(0, r.W-1)), 0, max(0, r.W-1))
	}
	hasRight := content != nil && rightWidth > 0 || content == nil && right != ""
	leftWidth, caption := max(r.W-2, 0), ""
	if hasRight {
		leftWidth = max(r.W-3-rightWidth, 0)
		label := rightCaption + ": "
		if rightCaption != "" && core.DisplayWidth(left)+core.DisplayWidth(label) <= leftWidth {
			caption = label
			leftWidth -= core.DisplayWidth(caption)
		}
	}
	core.DrawTextClipped(s, r.X+1, r.Y, leftWidth, leftStyle, left)
	if hasRight {
		if caption != "" {
			width := max(r.W-1-rightWidth, 0)
			core.DrawTextRight(s, r.X, r.Y, width, style, caption)
		}
		if content != nil {
			content.SetBounds(r.Right()-1-rightWidth, r.Y, rightWidth, 1)
			content.Draw(s)
		} else {
			core.DrawTextRight(s, r.X, r.Y, r.W-1, rightStyle, right)
		}
	}
	if h.ActionAfterLeft {
		r = h.rect // the second line is not shifted past the action
	}
	if r.H > 1 && h.SecondLine != "" {
		width := max(r.W-2, 0)
		if h.Status != "" {
			width = max(r.W-3-core.DisplayWidth(h.Status), 0)
		}
		core.DrawTextClipped(s, r.X+1, r.Y+1, width, style.Foreground(theme.Active().TextDim), h.SecondLine)
	}
	if h.Status != "" && r.H > 1 {
		core.DrawTextRight(s, r.X, r.Y+1, r.W-1, style.Foreground(theme.Active().Warning), h.Status)
	}
	if !action.IsZero() {
		// On a static info bar the action is a plain button on the bar's ground.
		actionStyle := theme.RaisedStyle(style)
		if h.Title && theme.PanelTitleIsStatic() {
			actionStyle = style
		}
		core.DrawText(s, action.X, action.Y, actionStyle.Dim(h.ActionDisabled), h.ActionLabel)
	}
}

// HandleMouseWithFresh consumes an action press; only the router's fresh
// verdict may run an enabled action. Disabled actions are consumed silently;
// hosts needing refusal messages can keep the action enabled and gate OnAction.
func (h *HeaderBar) HandleMouseWithFresh(ev *tcell.EventMouse, fresh bool) bool {
	x, y := ev.Position()
	if ev.Buttons() != tcell.Button1 || !h.ActionRect().Contains(x, y) {
		return false
	}
	if fresh && !h.ActionDisabled && h.OnAction != nil {
		h.OnAction()
	}
	return true
}
