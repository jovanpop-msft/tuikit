package charts

import (
	"fmt"
	"slices"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

func TestChartCanvasCachesAcceptedPixelsAndHits(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	generation, draws := 1, 0
	c := ChartCanvas[int]{
		Size:      func(view core.Rect) (int, int) { return max(view.W, 20), 12 },
		RenderKey: func() int { return generation },
		DrawChart: func(s tcell.Screen, r core.Rect, key int) []PlotHit {
			draws++
			core.FillRect(s, r, rune('a'+key), theme.StylePanel())
			return []PlotHit{{Title: fmt.Sprint(key), Plot: r}}
		},
	}
	c.SetBounds(2, 3, 12, 8)
	first := c.Render()
	if c.Render() != first || draws != 1 || c.PlotHits()[0].Title != "1" {
		t.Fatal("unchanged inputs did not retain the accepted pixels and hit map")
	}
	generation++
	next := c.Render()
	if next == first || c.PlotHits()[0].Title != "2" {
		t.Fatal("source replacement retained the previous pixels or hits")
	}
	if text, _, _ := next.Get(0, 0); text != "c" {
		t.Fatal("render did not receive its accepted source key")
	}
	p := saved
	p.PanelBg = tcell.NewRGBColor(17, 23, 41)
	theme.SetPalette(p)
	themed := c.Render()
	if themed == next {
		t.Fatal("palette switch reused a stale rendered surface")
	}
	c.SetBounds(2, 3, 42, 8)
	if c.Render() == themed || c.Buffer().Rect().W != 41 {
		t.Fatal("canvas size change reused old pixels")
	}
	before := draws
	c.SetBounds(2, 3, 1, 1)
	c.Draw(core.NewBuffer(50, 20))
	c.Viewport().BarsInside = true
	c.SetBounds(2, 3, 1, 1)
	c.Draw(core.NewBuffer(50, 20))
	if draws != before {
		t.Fatal("hidden canvas invoked its renderer")
	}
	c.Invalidate()
	if _, valid := c.RenderedKey(); valid || c.Buffer() != nil || len(c.PlotHits()) != 0 {
		t.Fatal("invalidation retained the retired rendered source")
	}
}

func TestChartCanvasOrdersRenderClampAndReadout(t *testing.T) {
	var events []string
	generation := 1
	wantRebuilt := true
	c := ChartCanvas[int]{
		Size:      func(core.Rect) (int, int) { return 12, 10 },
		RenderKey: func() int { return generation },
		DrawChart: func(s tcell.Screen, r core.Rect, key int) []PlotHit {
			events = append(events, "render")
			core.FillRect(s, r, 'x', theme.StylePanel())
			return []PlotHit{{Title: fmt.Sprint(key), Plot: r}}
		},
		OnPan: func() { events = append(events, "pan") },
	}
	c.SetBounds(2, 3, 7, 5)
	c.Viewport().Y = 100
	screen := core.NewBuffer(20, 20)
	c.Readout = func(s tcell.Screen, b *core.Buffer, rebuilt bool) {
		events = append(events, "readout")
		if rebuilt != wantRebuilt {
			t.Fatal("readout received the wrong render replacement verdict")
		}
		if c.PlotHits()[0].Title != fmt.Sprint(generation) ||
			c.Viewport().Y != c.Viewport().MaxY() {
			t.Fatal("readout used old hits or an unclamped viewport")
		}
		if text, _, _ := screen.Get(2, 3); text != "x" {
			t.Fatal("readout ran before the accepted pixels were blitted")
		}
		core.FillRect(s, core.Rect{X: 2, Y: 3, W: 1, H: 1}, '!', theme.StylePanel())
	}
	c.Draw(screen)
	if !slices.Equal(events, []string{"render", "pan", "readout"}) {
		t.Fatalf("frame order = %v", events)
	}
	if text, _, _ := screen.Get(2, 3); text != "!" {
		t.Fatal("canvas painting covered the readout")
	}
	events = nil
	wantRebuilt = false
	c.Draw(screen)
	if !slices.Equal(events, []string{"readout"}) {
		t.Fatalf("cached frame performed extra work: %v", events)
	}
	generation++
	wantRebuilt = true
	events = nil
	c.Draw(screen)
	if !slices.Equal(events, []string{"render", "readout"}) {
		t.Fatalf("new source frame order = %v", events)
	}
}

func TestChartCanvasKeepsTheOriginalPhysicalPress(t *testing.T) {
	clicks, pans := 0, 0
	c := ChartCanvas[int]{
		Size:    func(core.Rect) (int, int) { return 30, 30 },
		OnClick: func(int, int) { clicks++ },
		OnPan:   func() { pans++ },
	}
	c.SetBounds(2, 3, 12, 8)
	mouse := func(x, y int, button tcell.ButtonMask) bool {
		return c.HandleMouse(tcell.NewEventMouse(x, y, button, 0))
	}
	mouse(3, 4, tcell.Button1)
	mouse(4, 4, tcell.Button1)
	if mouse(3, 4, tcell.WheelDown) || clicks != 1 || c.Viewport().Y != 0 {
		t.Fatal("held press retargeted or allowed a wheel to pan")
	}
	c.SetBounds(2, 3, 14, 9)
	mouse(4, 4, tcell.Button1)
	if clicks != 1 {
		t.Fatal("resize converted held input into a fresh click")
	}
	mouse(-1, -1, tcell.ButtonNone)
	mouse(3, 4, tcell.Button1)
	mouse(-1, -1, tcell.ButtonNone)
	if clicks != 2 || !mouse(3, 4, tcell.WheelDown) || pans != 1 {
		t.Fatal("release did not restore the first fresh action")
	}
	mouse(-1, -1, tcell.Button1)
	mouse(3, 4, tcell.Button1)
	mouse(-1, -1, tcell.ButtonNone)
	if clicks != 2 {
		t.Fatal("an outside press became a fresh inside click")
	}
	c.HandleMouseWithFresh(tcell.NewEventMouse(3, 4, tcell.Button1, 0), false, true)
	if clicks != 2 {
		t.Fatal("integrated routing ignored the owner's freshness verdict")
	}
}
