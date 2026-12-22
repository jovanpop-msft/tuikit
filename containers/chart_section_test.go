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

func TestChartSectionsSidePanelAllocatesClippedChildrenAndActualHits(t *testing.T) {
	series := []charts.Series{{Label: "actual", Values: []float64{7}}}
	for _, tc := range []struct {
		width, preferred, minimum, sideWidth int
	}{
		{150, 23, 11, 23}, {150, 39, 11, 39}, {150, 263, 11, 75},
		{21, 23, 11, 0}, {22, 23, 11, 11}, {80, 0, 0, 0},
		{80, -1, 0, 0}, {80, 1, -1, 1}, {2, 1, 1, 0},
	} {
		t.Run(fmt.Sprintf("%d/%d/%d", tc.width, tc.preferred, tc.minimum), func(t *testing.T) {
			var drawn []core.Rect
			panel := charts.Panel{Plot: func(s tcell.Screen, r core.Rect) charts.PlotHit {
				drawn = append(drawn, r)
				return (charts.StackedBar{Series: series}).DrawHit(s, r)
			}}
			report := ChartSections{Sections: []ChartSection{{
				BodyRows: 10, SidePanel: &ChartSidePanel{
					Panel: panel, PreferredWidth: tc.preferred, MinWidth: tc.minimum,
				},
				Panels: []charts.Panel{panel},
			}}}
			b := core.NewBuffer(160, 15)
			r := core.Rect{X: 3, Y: 2, W: tc.width, H: 5}
			hits := report.Draw(b, r)
			want := []core.Rect{{X: 3, Y: 3, W: tc.width, H: 4}}
			if tc.sideWidth > 0 {
				want = []core.Rect{
					{X: 3, Y: 3, W: tc.sideWidth, H: 4},
					{X: 4 + tc.sideWidth, Y: 3, W: tc.width - tc.sideWidth - 1, H: 4},
				}
			}
			if len(drawn) != len(want) || len(hits) != len(want) {
				t.Fatalf("drawn %+v, hits %+v, want bounds %+v", drawn, hits, want)
			}
			for i, child := range want {
				if drawn[i] != child || hits[i].Plot.X != child.X || hits[i].Plot.W != child.W ||
					hits[i].Plot.H != 1 || &hits[i].Series[0] != &series[0] {
					t.Fatalf("child %d lost actual bounds/source: drawn %+v, hit %+v", i, drawn[i], hits[i])
				}
			}
			report.Draw(b, core.Rect{W: tc.width, H: 1})
			if len(drawn) != len(want) {
				t.Fatal("offscreen side or main child was invoked")
			}
		})
	}
}

func TestChartSectionsSidePanelMeasuresAndMainRetainsNarrowSelection(t *testing.T) {
	var drawn []string
	panel := func(name string) charts.Panel {
		return charts.Panel{Content: func(tcell.Screen, core.Rect) { drawn = append(drawn, name) }}
	}
	side := panel("side")
	side.ContentRows = 10
	report := ChartSections{Sections: []ChartSection{{
		SidePanel: &ChartSidePanel{Panel: side, PreferredWidth: 25, MinWidth: 11},
		Panels:    []charts.Panel{panel("first"), panel("primary")}, NarrowPanel: 1,
	}}}
	if report.Height() != 11 {
		t.Fatalf("side panel height not measured: %d", report.Height())
	}
	b := core.NewBuffer(100, 15)
	for _, width := range []int{100, 60, 20, 100} {
		drawn = nil
		report.Draw(b, core.Rect{W: width, H: 15})
		want := "side,first,primary"
		if width == 60 {
			want = "side,primary"
		} else if width == 20 {
			want = "primary"
		}
		if strings.Join(drawn, ",") != want {
			t.Fatalf("width %d drew %v, want %s", width, drawn, want)
		}
	}
}

// PanelAt answers every cell exactly as Draw allocates it: the panel drawn
// there, by its index in the section's Panels (-1 for the side panel), and a
// miss on the header, the section bars and the gutters. It calls no callback.
func TestChartSectionsPanelAtMatchesDrawnAllocations(t *testing.T) {
	type place struct {
		section, panel int
		rect           core.Rect
	}
	for _, tc := range []struct {
		name   string
		r      core.Rect
		narrow int
		side   bool
	}{
		{"wide", core.Rect{X: 2, Y: 1, W: 80, H: 14}, 0, false},
		{"narrow keeps NarrowPanel", core.Rect{X: 3, Y: 2, W: 40, H: 14}, 1, false},
		{"narrow invalid keeps first", core.Rect{W: 40, H: 14}, 7, false},
		{"side panel", core.Rect{X: 1, Y: 1, W: 100, H: 14}, 0, true},
		{"side panel, narrow main", core.Rect{X: 1, Y: 1, W: 60, H: 14}, 1, true},
		{"clipped second section", core.Rect{X: 2, Y: 1, W: 80, H: 8}, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var drawn []place
			calls := 0
			panel := func(section, i int) charts.Panel {
				return charts.Panel{Content: func(_ tcell.Screen, r core.Rect) {
					calls++
					drawn = append(drawn, place{section, i, r})
				}}
			}
			header := &controls.HeaderBar{Left: "instance"}
			report := ChartSections{Header: header, HeaderRows: 2, Sections: []ChartSection{
				{Title: "first", BodyRows: 4, NarrowPanel: tc.narrow,
					Panels: []charts.Panel{panel(0, 0), panel(0, 1), panel(0, 2)}},
				{Title: "second", BodyRows: 3, Panels: []charts.Panel{panel(1, 0), panel(1, 1)}},
			}}
			if tc.side {
				report.Sections[0].SidePanel = &ChartSidePanel{Panel: panel(0, -1), PreferredWidth: 20, MinWidth: 11}
			}
			b := core.NewBuffer(110, 20)
			report.Draw(b, tc.r)
			if len(drawn) == 0 {
				t.Fatal("setup: nothing drawn")
			}
			calls, headerBounds := 0, header.Bounds()
			for y := -1; y <= 20; y++ {
				for x := -1; x <= 110; x++ {
					want := place{-1, -1, core.Rect{}}
					for _, p := range drawn {
						if p.rect.Contains(x, y) {
							want = p
						}
					}
					section, panel, ok := report.PanelAt(tc.r, x, y)
					if ok != (want.section >= 0) || section != want.section || panel != want.panel {
						t.Fatalf("(%d,%d): PanelAt = %d,%d,%v; drawn there: %+v", x, y, section, panel, ok, want)
					}
				}
			}
			if calls != 0 || header.Bounds() != headerBounds {
				t.Fatalf("PanelAt called %d callbacks or moved the header", calls)
			}
		})
	}
}

// A press on a titled panel's title or legend row picks it, as on its plot;
// the section bar above and the gutter between panels miss. Needs no Draw.
func TestChartSectionsPanelAtTakesTheWholePanel(t *testing.T) {
	bar := charts.StackedBar{Series: []charts.Series{{Label: "a", Values: []float64{1}}}, Rows: 2, LegendRows: 2}
	report := ChartSections{Sections: []ChartSection{{Title: "DISK USAGE", BodyRows: 5, Panels: []charts.Panel{
		{Title: "DATA", Plot: bar.DrawHit}, {Title: "LOG", Plot: bar.DrawHit},
	}}}}
	r := core.Rect{X: 3, Y: 10, W: 50, H: 6}
	// Body y 11..15; panels x 3..26 and 28..52 (SplitColumns: 24 + gutter + 25).
	for _, tc := range []struct {
		x, y, panel int
		ok          bool
	}{
		{3, 11, 0, true}, {26, 15, 0, true}, {28, 11, 1, true}, {52, 15, 1, true},
		{27, 12, -1, false}, {10, 10, -1, false}, {10, 16, -1, false}, {53, 12, -1, false}, {2, 12, -1, false},
	} {
		section, panel, ok := report.PanelAt(r, tc.x, tc.y)
		if ok != tc.ok || panel != tc.panel || (ok && section != 0) {
			t.Errorf("(%d,%d): PanelAt = %d,%d,%v, want panel %d ok %v", tc.x, tc.y, section, panel, ok, tc.panel, tc.ok)
		}
	}
}
