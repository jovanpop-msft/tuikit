package containers

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// ChoicePicker hosts one persistent ToolRow and its controlled selector.
// The parent supplies bounds and a shared menu. Press takes an already-fresh
// press, like ToolRow.Press; the parent retains gesture and overlay routing.
type ChoicePicker[T comparable] struct {
	Choice ChoiceSelector[T]
	Row    controls.ToolRow
	Menu   controls.MenuShower
	rect   core.Rect
}

func (p *ChoicePicker[T]) Bounds() core.Rect { return p.rect }

// SetBounds retires the choices when the picker loses its row, and closes its
// popup if that is still open: every item in it would be disabled.
func (p *ChoicePicker[T]) SetBounds(x, y, w, h int) {
	r := core.Rect{X: x, Y: y, W: w, H: h}
	if p.rect.W > 0 && p.rect.H == 1 && (w <= 0 || h != 1) {
		p.Choice.Invalidate()
		p.Choice.closePopup()
	}
	p.rect = r
	p.layout()
}

func (p *ChoicePicker[T]) layout() {
	p.Row.NoOverflow, p.Row.Menu = true, p.Menu
	if p.rect.H != 1 || p.rect.W <= 0 {
		p.Row.Cells = nil
		p.Row.Layout(p.rect, p.Choice.config.Prefix)
		return
	}
	_, current, present, ticket, err := p.Choice.read()
	if err != nil {
		p.Row.Cells = []controls.ToolCell{{
			Label: p.Choice.indicator(), Disabled: true, Reason: err.Error(),
		}}
	} else {
		prefixWidth := 0
		if prefix := p.Choice.config.Prefix; prefix != "" {
			prefixWidth = core.DisplayWidth(prefix) + 1
		}
		indicator := p.Choice.indicator()
		width := max(p.rect.W-3-prefixWidth-core.DisplayWidth(" "+indicator), 0)
		label := core.Truncate(p.Choice.text(current, present), width)
		if label != "" {
			label += " "
		}
		label += indicator
		p.Row.Cells = []controls.ToolCell{
			p.Choice.button(label, ticket, &p.Row, 0, p.Menu, p.Bounds),
		}
	}
	p.Row.Layout(p.rect, p.Choice.config.Prefix)
}

func (p *ChoicePicker[T]) Draw(s tcell.Screen) {
	p.layout()
	p.Row.DrawWithStyle(s, p.rect, theme.StylePanel(), nil, false)
	if p.rect.H == 1 && p.Row.PrefixShown(p.rect) {
		palette := theme.Active()
		style := theme.On(palette.PanelBg, palette.TextDim)
		core.DrawTextClipped(s, p.rect.X+1, p.rect.Y, max(p.rect.W-2, 0), style, p.Choice.config.Prefix)
	}
}

func (p *ChoicePicker[T]) Focus(focused bool) { p.Row.Focus(focused) }
func (p *ChoicePicker[T]) Focused() bool      { return p.Row.Focused() }

// MinWidth reserves the prefix, indicator and row padding before value text.
func (p *ChoicePicker[T]) MinWidth() int {
	return core.DisplayWidth(p.Choice.config.Prefix) + core.DisplayWidth(p.Choice.indicator()) + 4
}

func (p *ChoicePicker[T]) HandleKey(ev *tcell.EventKey) bool {
	return p.Row.HandleKey(ev)
}

func (p *ChoicePicker[T]) Press(x, y int) bool {
	return p.Row.Press(p.rect, x, y, p.Menu, p.rect)
}

// Show also supports the host's shortcut when the cell is too narrow to fit.
func (p *ChoicePicker[T]) Show() error {
	if p.rect.H != 1 || p.rect.W <= 0 {
		return nil
	}
	x, y := p.Row.MenuAnchor(0, p.rect)
	return p.Choice.Show(p.Menu, x, y)
}
