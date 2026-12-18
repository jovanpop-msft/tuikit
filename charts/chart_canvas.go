package charts

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// ChartCanvas owns a cached chart surface, its viewport and input. Size,
// RenderKey and DrawChart are pure presentation providers; they must not load
// data. Readout runs after the accepted render, hit replacement and pan clamp.
type ChartCanvas[K comparable] struct {
	Size       func(view core.Rect) (width, height int)
	RenderKey  func() K
	DrawChart  func(tcell.Screen, core.Rect, K) []PlotHit
	OnPan      func()
	OnClick    func(x, y int)
	Readout    func(tcell.Screen, *core.Buffer, bool)
	ScrollStep int

	rect     core.Rect
	viewport core.Viewport
	buffer   *core.Buffer
	hits     []PlotHit
	key      K
	palette  theme.Palette
	valid    bool
	press    core.PressLatch
	held     bool
	discard  bool
}

func (c *ChartCanvas[K]) Bounds() core.Rect { return c.rect }

func (c *ChartCanvas[K]) SetBounds(x, y, w, h int) {
	r := core.Rect{X: x, Y: y, W: max(w, 0), H: max(h, 0)}
	if c.rect != r {
		c.CancelMouseDrag()
	}
	c.rect = r
	c.Viewport()
}

// Viewport exposes the existing scroll model, refreshed without clamping.
// Outside bars always reserve both tracks; inside bars use Viewport's policy.
func (c *ChartCanvas[K]) Viewport() *core.Viewport {
	r := c.rect
	if !c.viewport.BarsInside {
		r.W, r.H = max(r.W-1, 0), max(r.H-1, 0)
	}
	c.viewport.View = r
	c.viewport.ContentW, c.viewport.ContentH = c.CanvasSize()
	return &c.viewport
}

func (c *ChartCanvas[K]) CanvasSize() (int, int) {
	if c.Size == nil {
		return 0, 0
	}
	w, h := c.Size(c.viewport.View)
	return max(w, 0), max(h, 0)
}

// Render replaces the buffer and hit map together only when their inputs change.
// A hidden Draw does not call it; an explicit Render may prepare an offscreen frame.
func (c *ChartCanvas[K]) Render() *core.Buffer {
	c.Viewport()
	w, h := c.CanvasSize()
	var key K
	if c.RenderKey != nil {
		key = c.RenderKey()
	}
	palette := *theme.Active()
	if c.valid && c.buffer != nil && c.key == key && c.palette == palette &&
		c.buffer.Rect().W == w && c.buffer.Rect().H == h {
		return c.buffer
	}
	b := core.NewBuffer(w, h)
	b.Fill(' ', theme.StylePanel())
	var hits []PlotHit
	if c.DrawChart != nil && w > 0 && h > 0 {
		hits = c.DrawChart(b, b.Rect(), key)
	}
	c.buffer, c.hits, c.key, c.palette, c.valid = b, hits, key, palette, true
	return b
}

func (c *ChartCanvas[K]) Buffer() *core.Buffer { return c.buffer }

func (c *ChartCanvas[K]) PlotHits() []PlotHit { return c.hits }

func (c *ChartCanvas[K]) RenderedKey() (K, bool) { return c.key, c.valid }

// Invalidate releases the rendered source, not the retained scroll position.
func (c *ChartCanvas[K]) Invalidate() {
	c.buffer, c.hits, c.valid = nil, nil, false
}

func (c *ChartCanvas[K]) Draw(s tcell.Screen) {
	core.FillRect(s, c.rect, ' ', theme.StylePanel())
	vp := c.Viewport()
	w, h := vp.Visible()
	if w <= 0 || h <= 0 {
		return
	}
	previous := c.buffer
	b := c.Render()
	c.panned(vp.Clamp())
	b.Blit(s, core.Rect{X: vp.X, Y: vp.Y, W: w, H: h}, vp.View)
	p := theme.Active()
	track := tcell.StyleDefault.Background(p.GridHeader).Foreground(p.Border)
	vp.DrawScrollbars(s, track, theme.StyleScrollThumb())
	if c.Readout != nil {
		c.Readout(s, b, b != previous)
	}
}

func (c *ChartCanvas[K]) step() int { return max(c.ScrollStep, 1) }

func (c *ChartCanvas[K]) panned(moved bool) bool {
	if moved && c.OnPan != nil {
		c.OnPan()
	}
	return moved
}

func (c *ChartCanvas[K]) HandleKey(ev *tcell.EventKey) bool {
	_, moved := c.Viewport().ScrollKey(ev, c.step())
	return c.panned(moved)
}

func (c *ChartCanvas[K]) HandleMouse(ev *tcell.EventMouse) bool {
	c.press.Release(ev)
	fresh := c.press.Fresh(ev)
	return c.HandleMouseWithFresh(ev, fresh, c.press.Held())
}

// HandleMouseWithFresh uses an enclosing router's freshness and physical-held
// verdicts instead of a second press latch. Both forms need outside releases.
func (c *ChartCanvas[K]) HandleMouseWithFresh(ev *tcell.EventMouse, fresh, held bool) bool {
	if ev.Buttons() == tcell.ButtonNone {
		c.viewport.Release()
		c.held, c.discard = false, false
		return false
	}
	c.held = held
	if c.discard {
		return true
	}
	vp := c.Viewport()
	mx, my := ev.Position()
	if _, _, wheel := core.WheelDelta(ev, c.step(), 1); wheel {
		if held || !vp.View.Contains(mx, my) {
			return false
		}
		_, moved := vp.Wheel(ev, c.step(), 1)
		return c.panned(moved)
	}
	x, y := vp.X, vp.Y
	if vp.HandleScrollbars(ev, fresh) {
		c.panned(vp.X != x || vp.Y != y)
		return true
	}
	if fresh && vp.View.Contains(mx, my) {
		if c.OnClick != nil {
			c.OnClick(mx, my)
		}
		return true
	}
	return false
}

func (c *ChartCanvas[K]) CancelMouseDrag() {
	c.discard = c.discard || c.held
	c.viewport.Release()
}
