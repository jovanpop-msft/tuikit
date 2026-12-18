package charts

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

func TestPanelReservesChromeBeforeRenderingAndReturnsActualHit(t *testing.T) {
	b := core.NewBuffer(34, 15)
	b.Fill('!', theme.StylePanel())
	var received core.Rect
	p := Panel{
		Title: "Chart", Warning: "advisory",
		Legend: []LegendItem{{Label: "metric", Color: tcell.NewRGBColor(180, 30, 30)}},
		Plot: func(s tcell.Screen, r core.Rect) PlotHit {
			received = r
			core.FillRect(s, r, '.', theme.StylePanel())
			return PlotHit{
				Plot:    core.Rect{X: r.X + 2, Y: r.Y + 1, W: r.W - 3, H: r.H - 2},
				TimeRow: core.Rect{X: r.X + 2, Y: r.Bottom() - 1, W: r.W - 3, H: 1},
				Series:  []Series{{Label: "actual", Values: []float64{2, 4}}},
			}
		},
	}
	hits := p.Draw(b, core.Rect{X: 2, Y: 3, W: 28, H: 10})
	if received != (core.Rect{X: 3, Y: 4, W: 26, H: 7}) {
		t.Fatalf("plot received %+v, want title, inset, legend and advisory reserved", received)
	}
	if len(hits) != 1 || hits[0].Title != "Chart" || hits[0].Plot.X != 5 ||
		hits[0].TimeRow.Y != 10 || hits[0].Value(hits[0].Series[0], 1) != 4 {
		t.Fatalf("panel invented plot geometry or lost series: %+v", hits)
	}
	if !strings.Contains(b.Row(11), "metric") || !strings.Contains(b.Row(12), "advisory") {
		t.Fatal("chart overwrote its legend or advisory")
	}
	if text, _, _ := b.Get(2, 4); text != "!" {
		t.Fatal("default panel repainted the parent-owned gutter")
	}
	for _, point := range [][2]int{{1, 4}, {30, 4}, {3, 2}, {3, 13}} {
		if text, _, _ := b.Get(point[0], point[1]); text != "!" {
			t.Fatal("panel wrote outside its rectangle")
		}
	}
	p.Plot = func(tcell.Screen, core.Rect) PlotHit { return PlotHit{Plot: received} }
	if len(p.Draw(b, core.Rect{W: 28, H: 10})) != 0 {
		t.Fatal("a decorative plot with no series became pinnable")
	}
}

func TestPanelUsesRealHistoryAndSnapshotGeometry(t *testing.T) {
	series := []Series{{Label: "value", Values: []float64{2, 4}, Color: tcell.NewRGBColor(180, 30, 30)}}
	for _, stacked := range []bool{false, true} {
		b := core.NewBuffer(40, 15)
		var draw func(tcell.Screen, core.Rect) PlotHit
		if stacked {
			draw = (StackedHistoryChart{Series: series}).DrawHit
		} else {
			draw = (HistoryChart{Series: series}).DrawHit
		}
		hits := (Panel{Title: "history", Plot: draw}).Draw(b, b.Rect())
		if len(hits) != 1 || hits[0].TimeRow.H != 1 || hits[0].Snapshot ||
			hits[0].Bucket(hits[0].Plot.Right()-1) != 1 {
			t.Fatalf("history geometry no longer maps the newest bucket: %+v", hits)
		}
		if text, _, _ := b.Get(hits[0].Plot.X-2, hits[0].Plot.Y); strings.TrimSpace(text) == "" {
			t.Fatal("reported plot does not begin after the actual numeric axis and gap")
		}
	}
	b := core.NewBuffer(40, 15)
	hits := (Panel{Title: "snapshot", Plot: (StackedBar{Series: series, Rows: 3}).DrawHit}).Draw(b, b.Rect())
	if len(hits) != 1 || !hits[0].Snapshot || hits[0].TimeRow != (core.Rect{}) ||
		hits[0].Plot.H != 3 || hits[0].Bucket(hits[0].Plot.X) != 0 ||
		hits[0].Bucket(hits[0].Plot.Right()-1) != 0 {
		t.Fatalf("stacked snapshot lost its actual segment geometry: %+v", hits)
	}
}

func TestStackedBarDrawHitPreservesSelectedSample(t *testing.T) {
	series := []Series{
		{Label: "long", Values: []float64{2, 4}, Color: colA},
		{Label: "short", Values: []float64{3}, Color: colB},
	}
	for _, index := range []int{0, 1} {
		b := core.NewBuffer(40, 8)
		hits := (Panel{Plot: (StackedBar{Series: series, Index: index}).DrawHit}).Draw(b, b.Rect())
		if len(hits) != 1 {
			t.Fatalf("sample %d: want the actual rendered bar's hit, got %+v", index, hits)
		}
		hit := hits[0]
		for _, x := range []int{hit.Plot.X, hit.Plot.Right() - 1} {
			bucket := hit.Bucket(x)
			if bucket != index {
				t.Fatalf("sample %d: column %d reports sample %d", index, x, bucket)
			}
			if got, want := hit.Value(series[0], bucket), float64(2+2*index); got != want {
				t.Fatalf("sample %d: long series readout = %v, want %v", index, got, want)
			}
			if got, want := hit.Value(series[1], bucket), float64(3-3*index); got != want {
				t.Fatalf("sample %d: short series readout = %v, want %v", index, got, want)
			}
		}
		if hit.Bucket(hit.Plot.X-1) != -1 || hit.Bucket(hit.Plot.Right()) != -1 ||
			hit.Column(index) != -1 {
			t.Fatal("snapshot selection changed outside-hit or non-drifting behavior")
		}
	}
}

func TestPanelUntitledContentAndTinyBounds(t *testing.T) {
	b := core.NewBuffer(20, 8)
	var received []core.Rect
	p := Panel{Content: func(s tcell.Screen, r core.Rect) {
		received = append(received, r)
		core.FillRect(s, r, '.', theme.StylePanel())
	}}
	r := core.Rect{X: 2, Y: 3, W: 12, H: 4}
	p.Draw(b, r)
	if len(received) != 1 || received[0] != r {
		t.Fatal("untitled content acquired an extra title row or inset")
	}
	p.Title = "heading"
	for _, tiny := range []core.Rect{{W: 2, H: 6}, {W: 10, H: 1}, {W: 0, H: 5}, {W: 5, H: 0}} {
		p.Draw(b, tiny)
	}
	if len(received) != 1 {
		t.Fatal("hidden content was invoked without usable geometry")
	}
}

func TestPanelClearsOwnedSurfaceAndMessageReplacesItsRenderer(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	b := core.NewBuffer(40, 12)
	r := core.Rect{X: 3, Y: 2, W: 32, H: 7}
	b.Fill('!', theme.StylePanel())
	p := Panel{Title: "report", Clear: true, Content: (BarChart{
		Bars: []Bar{{Label: "retired", Value: 12, Color: colA}},
	}).Draw}
	p.Draw(b, r)
	if !strings.Contains(b.Row(r.Y+1), "retired") {
		t.Fatal("the real bar child was not drawn")
	}
	p.Plot = func(tcell.Screen, core.Rect) PlotHit {
		t.Fatal("a message invoked the covered plot provider")
		return PlotHit{}
	}
	p.Message = "Loading \u754c e\u0301"
	for _, palette := range []theme.Palette{theme.Light, theme.MCRetro} {
		theme.SetPalette(palette)
		if hits := p.Draw(b, r); len(hits) != 0 {
			t.Fatal("a message returned retired plot hits")
		}
		if !strings.Contains(b.Row(r.Y+1), p.Message) ||
			strings.Contains(strings.Join(b.Rows(), "\n"), "retired") {
			t.Fatal("the message lost text or retained its previous chart")
		}
		_, style, _ := b.Get(r.X+1, r.Y+1)
		if style.GetForeground() != theme.Active().TextDim {
			t.Fatal("message style did not resolve the current palette")
		}
	}
	for y := range b.Rect().H {
		for x := range b.Rect().W {
			cell, _, _ := b.Get(x, y)
			if !r.Contains(x, y) && cell != "!" {
				t.Fatalf("clearing escaped panel bounds at %d,%d", x, y)
			}
			if r.Contains(x, y) && cell == "!" {
				t.Fatalf("owned padding was not cleared at %d,%d", x, y)
			}
		}
	}
	for _, tiny := range []core.Rect{
		{X: 1, Y: 1, W: 0, H: 4}, {X: 1, Y: 1, W: 1, H: 1},
		{X: 1, Y: 1, W: 2, H: 2}, {X: 1, Y: 1, W: 8, H: 0},
	} {
		b.Fill('!', theme.StylePanel())
		p.Draw(b, tiny)
		for y := range b.Rect().H {
			for x := range b.Rect().W {
				cell, _, _ := b.Get(x, y)
				if tiny.Contains(x, y) == (cell == "!") {
					t.Fatalf("tiny panel %+v lost its clearing/clipping boundary at %d,%d", tiny, x, y)
				}
			}
		}
	}
}
