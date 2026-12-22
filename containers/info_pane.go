// Package containers composes persistent controls without owning application data.
package containers

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// InfoPane is a passive, scrollable readout backed by LinePane. Key returns a
// comparable record identity, or nil for no record. Lines receives the available
// text width; its result is cached by identity and width. Invalidate after
// changing a record in place. A present record with no lines stays blank.
type InfoPane struct {
	core.LinePane
	Key   func() any
	Lines func(width int) []string
	Style func(line string) tcell.Style
	Empty string

	rect       core.Rect
	cacheKey   any
	cacheWidth int
	cache      []string
	cached     bool
}

func (p *InfoPane) SetBounds(x, y, w, h int) {
	p.rect = core.Rect{X: x, Y: y, W: max(0, w), H: max(0, h)}
}

func (p *InfoPane) Bounds() core.Rect { return p.rect }

// Invalidate drops cached text, not the current scroll preference.
func (p *InfoPane) Invalidate() {
	p.cached, p.cacheKey, p.cache = false, nil, nil
}

func (p *InfoPane) lines() ([]string, bool) {
	if p.Key == nil || p.Lines == nil {
		return nil, false
	}
	key := p.Key()
	if key == nil {
		p.Invalidate()
		return nil, false
	}
	width := max(0, p.rect.W-2)
	if !p.cached || key != p.cacheKey || width != p.cacheWidth {
		p.cache = p.Lines(width)
		p.cacheKey, p.cacheWidth, p.cached = key, width, true
	}
	return p.cache, true
}

func (p *InfoPane) Draw(s tcell.Screen) {
	lines, present := p.lines()
	style := theme.StyleContent()
	if !present {
		p.LinePane.DrawEmpty(s, p.rect, style, p.Empty)
		return
	}
	var lineStyle func(int) tcell.Style
	if p.Style != nil {
		lineStyle = func(i int) tcell.Style { return p.Style(lines[i]) }
	}
	p.LinePane.Draw(s, p.rect, style, lines, lineStyle)
}

func (p *InfoPane) ScrollBy(delta int) bool {
	if p.rect.H <= 0 {
		return false
	}
	lines, present := p.lines()
	return present && p.LinePane.ScrollBy(delta, len(lines), p.rect.H)
}

func (p *InfoPane) HandleKey(ev *tcell.EventKey) bool {
	if ev.Modifiers()&tcell.ModAlt != 0 {
		switch ev.Key() {
		case tcell.KeyDown:
			p.ScrollBy(1)
			return true
		case tcell.KeyUp:
			p.ScrollBy(-1)
			return true
		}
	}
	return false
}

func (p *InfoPane) HandleMouse(ev *tcell.EventMouse) bool {
	if delta, ok := core.LineWheel(ev, p.rect); ok {
		p.ScrollBy(delta)
		return true
	}
	return false
}
