package containers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/charts"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/widgets"
)

func TestChartSectionsMeasureEveryContentRowBeforeFollowingSections(t *testing.T) {
	bars := make([]charts.Bar, 9)
	for i := range bars {
		bars[i] = charts.Bar{Label: fmt.Sprintf("file-%d", i+1), Value: 1}
	}
	report := ChartSections{
		Header: &controls.HeaderBar{Left: "instance"}, HeaderRows: 1,
		Sections: []ChartSection{
			{Title: "files", BodyRows: 4, Panels: []charts.Panel{{
				Title: "file sizes", ContentRows: len(bars),
				Content: (charts.BarChart{Bars: bars}).Draw,
				Legend:  charts.BarLegendItems(bars), Warning: "advisory",
			}}},
			{Title: "sessions", BodyRows: 3, Panels: []charts.Panel{{
				Content: (widgets.PassiveTable{
					Columns: []widgets.PassiveColumn{{Title: "Session", Width: 12}},
					Rows:    1, Row: func(int) []string { return []string{"owned-row"} },
				}).Draw,
			}}},
		},
	}
	b := core.NewBuffer(80, report.Height())
	report.Draw(b, b.Rect())
	if !strings.Contains(b.Row(11), "file-9") || !strings.Contains(b.Row(13), "advisory") ||
		!strings.Contains(b.Row(14), "sessions") || !strings.Contains(b.Row(16), "owned-row") {
		t.Fatal("measured height lost a file, chrome, or the following passive child")
	}
	// A parent's shorter viewport clips providers without changing measurement.
	calls := 0
	report.Sections[1].Panels[0].Content = func(tcell.Screen, core.Rect) { calls++ }
	report.Draw(b, core.Rect{W: 80, H: 14})
	if calls != 0 || report.Height() != b.Rect().H {
		t.Fatal("clipping invoked an offscreen child or changed logical canvas height")
	}
}

func TestChartSectionsOwnClippingNarrowFallbackAndPassiveChild(t *testing.T) {
	for _, width := range []int{80, 40} {
		b := core.NewBuffer(90, 15)
		b.Fill('!', theme.StylePanel())
		var panels []core.Rect
		content := func(_ tcell.Screen, r core.Rect) { panels = append(panels, r) }
		rows := 0
		table := widgets.PassiveTable{
			Columns: []widgets.PassiveColumn{{Title: "Session", Width: 12}},
			Rows:    5, Row: func(int) []string { rows++; return []string{"owned-session"} },
		}
		header := &controls.HeaderBar{Left: "instance"}
		report := ChartSections{
			Header: header, HeaderRows: 1,
			Sections: []ChartSection{
				{Title: "metrics", BodyRows: 3, Panels: []charts.Panel{
					{Content: content}, {Content: content}, {Content: content},
				}},
				{Title: "sessions", BodyRows: 6, Panels: []charts.Panel{{Content: table.Draw}}},
				{Title: "offscreen", BodyRows: 3, Panels: []charts.Panel{{Content: content}}},
			},
		}
		report.Draw(b, core.Rect{X: 2, Y: 1, W: width, H: 9})
		want := 3
		if width == 40 {
			want = 1
		}
		if len(panels) != want || panels[0].Y != 3 || panels[0].H != 3 || rows != 2 {
			t.Fatalf("width %d: panels %+v, requested %d rows", width, panels, rows)
		}
		if header.Bounds() != (core.Rect{X: 2, Y: 1, W: width, H: 1}) ||
			!strings.Contains(b.Row(2), "metrics") || !strings.Contains(b.Row(6), "sessions") ||
			!strings.Contains(b.Row(7), "Session") || !strings.Contains(b.Row(8), "owned-sessi") {
			t.Fatal("header, section stacking or real passive-child placement drifted")
		}
		if text, _, _ := b.Get(2, 10); text != "!" {
			t.Fatal("clipped section painted below its parent's visible body")
		}
	}
}

func TestChartSectionsRetainReturnedPlotAndRejectHiddenProviders(t *testing.T) {
	calls := 0
	plot := core.Rect{X: 7, Y: 5, W: 4, H: 2}
	report := ChartSections{Sections: []ChartSection{{
		Title: "group", BodyRows: 8,
		Panels: []charts.Panel{{Title: "metric", Plot: func(tcell.Screen, core.Rect) charts.PlotHit {
			calls++
			return charts.PlotHit{Plot: plot, Series: []charts.Series{{Values: []float64{3}}}}
		}}},
	}}}
	b := core.NewBuffer(30, 12)
	for _, r := range []core.Rect{{W: 0, H: 10}, {W: 20, H: 0}, {W: 20, H: 1}, {W: 20, H: 2}} {
		if len(report.Draw(b, r)) != 0 {
			t.Fatal("hidden plot produced a hit")
		}
	}
	if calls != 0 {
		t.Fatal("section called a provider without visible plot space")
	}
	hits := report.Draw(b, core.Rect{X: 2, Y: 2, W: 24, H: 9})
	if len(hits) != 1 || hits[0].Title != "metric" || hits[0].Plot != plot || calls != 1 {
		t.Fatalf("section invented a plot rectangle: %+v, calls %d", hits, calls)
	}
}

func TestChartSectionsNarrowPanelPreservesDrawnSourceThroughResize(t *testing.T) {
	first := []charts.Series{{Label: "first", Values: []float64{3}}}
	second := []charts.Series{{Label: "second", Values: []float64{7}}}
	var drawn []string
	panel := func(title string, series []charts.Series) charts.Panel {
		return charts.Panel{Title: title, Plot: func(s tcell.Screen, r core.Rect) charts.PlotHit {
			drawn = append(drawn, title)
			core.DrawTextClipped(s, r.X, r.Y, r.W, theme.StylePanel(), series[0].Label)
			return charts.PlotHit{Plot: r, Series: series}
		}}
	}
	report := ChartSections{Sections: []ChartSection{{
		Title: "metrics", BodyRows: 6, NarrowPanel: 1,
		Panels: []charts.Panel{panel("secondary", first), panel("primary", second)},
	}}}
	b := core.NewBuffer(90, 12)
	for _, width := range []int{80, 40, 1, 0, 80} {
		drawn = nil
		b.Clear()
		r := core.Rect{X: 2, Y: 1, W: width, H: 8}
		hits := report.Draw(b, r)
		switch {
		case width <= 2:
			if len(drawn) != 0 || len(hits) != 0 {
				t.Fatal("hidden section invoked a provider")
			}
		case width < 49:
			if len(hits) != 1 || len(drawn) != 1 || drawn[0] != "primary" ||
				hits[0].Title != "primary" || &hits[0].Series[0] != &second[0] ||
				hits[0].Plot.X != r.X+1 {
				t.Fatalf("narrow draw and hit disagree: drawn %v, hits %+v", drawn, hits)
			}
		default:
			if len(hits) != 2 || len(drawn) != 2 || drawn[0] != "secondary" || drawn[1] != "primary" ||
				&hits[0].Series[0] != &first[0] || &hits[1].Series[0] != &second[0] {
				t.Fatalf("wide layout lost panel order or borrowed source: %v, %+v", drawn, hits)
			}
		}
	}
}

func TestChartSectionsInvalidNarrowPanelKeepsFirst(t *testing.T) {
	for _, index := range []int{-1, 2, 99} {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			var drawn []int
			report := ChartSections{Sections: []ChartSection{{
				BodyRows: 3, NarrowPanel: index,
				Panels: []charts.Panel{
					{Content: func(tcell.Screen, core.Rect) { drawn = append(drawn, 0) }},
					{Content: func(tcell.Screen, core.Rect) { drawn = append(drawn, 1) }},
				},
			}}}
			b := core.NewBuffer(40, 5)
			report.Draw(b, b.Rect())
			if len(drawn) != 1 || drawn[0] != 0 {
				t.Fatalf("invalid narrow panel %d drew %v", index, drawn)
			}
			report.Sections[0].Panels = nil
			report.Draw(b, b.Rect())
			if len(drawn) != 1 {
				t.Fatal("empty section invoked an old provider")
			}
		})
	}
}
