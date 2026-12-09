package charts

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// Test colours, distinct from every palette colour so a cell's origin is
// unambiguous.
var (
	colA = tcell.NewRGBColor(10, 10, 10)
	colB = tcell.NewRGBColor(20, 20, 20)
	colC = tcell.NewRGBColor(30, 30, 30)
)

func plotBg() tcell.Color { return theme.Active().ChartPlotBg }

// column reads canvas column x bottom-up, returning one rune per row.
func column(c *core.Buffer, x, bottomY, height int) []rune {
	out := make([]rune, 0, height)
	for i := range height {
		str, _, _ := c.Get(x, bottomY-i)
		runes := []rune(str)
		if len(runes) == 0 {
			out = append(out, ' ')
			continue
		}
		out = append(out, runes[0])
	}
	return out
}

// isBlock reports whether r is any part of a filled bar or stack.
func isBlock(r rune) bool {
	if slices.Contains(vBlocks[1:], r) {
		return true
	}
	return slices.Contains(hBlocks[1:], r)
}

// assertNoHoles fails when a run of block glyphs has a gap in it — the
// defect stacked composition exists to prevent.
func assertNoHoles(t *testing.T, cells []rune, what string) {
	t.Helper()
	seenGap := false
	for i, r := range cells {
		switch {
		case isBlock(r) && seenGap:
			t.Fatalf("%s: block at index %d after a gap — stack is not continuous: %q", what, i, string(cells))
		case !isBlock(r):
			seenGap = true
		}
	}
}

func TestComposeStackSingleSegment(t *testing.T) {
	bg := plotBg()
	cells := composeStack(4, []segment{{color: colA, cells: 2.5}}, bg)

	if cells[0].split != 8 || cells[0].lower != colA {
		t.Errorf("cell 0 = %+v, want a full cell of colA", cells[0])
	}
	if cells[1].split != 8 {
		t.Errorf("cell 1 = %+v, want a full cell", cells[1])
	}
	if cells[2].split != 4 || cells[2].lower != colA || cells[2].upper != bg {
		t.Errorf("cell 2 = %+v, want a half cell of colA over the background", cells[2])
	}
	if cells[3].filled() {
		t.Errorf("cell 3 = %+v, want empty", cells[3])
	}
}

func TestComposeStackBoundaryInsideOneCellKeepsBothColours(t *testing.T) {
	cells := composeStack(2, []segment{
		{color: colA, cells: 0.5},
		{color: colB, cells: 0.5},
	}, plotBg())

	if cells[0].split != 4 {
		t.Fatalf("cell 0 split = %d, want 4", cells[0].split)
	}
	if cells[0].lower != colA || cells[0].upper != colB {
		t.Errorf("cell 0 colours = %v/%v, want colA over colB", cells[0].lower, cells[0].upper)
	}
	ch, fg, bg := cells[0].vertical()
	if ch != '▄' || fg != colA || bg != colB {
		t.Errorf("vertical() = %q %v/%v, want '▄' colA/colB", ch, fg, bg)
	}
}

func TestComposeStackHasNoInternalHoles(t *testing.T) {
	// Deliberately awkward sizes: none of these land on a cell boundary.
	cells := composeStack(6, []segment{
		{color: colA, cells: 1.3},
		{color: colB, cells: 0.4},
		{color: colC, cells: 2.1},
	}, plotBg())

	runes := make([]rune, len(cells))
	for i, c := range cells {
		runes[i], _, _ = c.vertical()
	}
	assertNoHoles(t, runes, "composeStack")

	filled := 0
	for _, c := range cells {
		if c.filled() {
			filled++
		}
	}
	// 1.3 + 0.4 + 2.1 = 3.8 cells, so four cells carry data.
	if filled != 4 {
		t.Errorf("filled cells = %d, want 4 (3.8 cells of stack)", filled)
	}
}

// Three boundaries inside one cell can't all be drawn; the cell keeps the
// lowest two and stays filled rather than leaving a gap.
func TestComposeStackCrowdedCellStaysFilled(t *testing.T) {
	cells := composeStack(1, []segment{
		{color: colA, cells: 0.125},
		{color: colB, cells: 0.125},
		{color: colC, cells: 0.125},
	}, plotBg())

	if !cells[0].filled() {
		t.Fatal("crowded cell is empty; a hole is worse than a dropped segment")
	}
	if cells[0].lower != colA || cells[0].upper != colB {
		t.Errorf("crowded cell = %v/%v, want the lowest two segments", cells[0].lower, cells[0].upper)
	}
}

func TestComposeStackEmptyInputs(t *testing.T) {
	if got := composeStack(0, []segment{{color: colA, cells: 3}}, plotBg()); len(got) != 0 {
		t.Errorf("zero-length stack returned %d cells", len(got))
	}
	cells := composeStack(3, nil, plotBg())
	for i, c := range cells {
		if c.filled() {
			t.Errorf("cell %d of an empty stack is filled: %+v", i, c)
		}
	}
}

// A segment taller than the run is clipped to it rather than writing past
// the end of the slice.
func TestComposeStackClipsOverflow(t *testing.T) {
	cells := composeStack(2, []segment{{color: colA, cells: 99}}, plotBg())
	for i, c := range cells {
		if c.split != 8 || c.lower != colA {
			t.Errorf("cell %d = %+v, want a full cell of colA", i, c)
		}
	}
}

func TestLayoutPlotDropsChromeWhenCramped(t *testing.T) {
	full := layoutPlot(core.Rect{X: 0, Y: 0, W: 20, H: 10}, 5, 1)
	if full.legend.H != 1 || full.timeRow.H != 1 {
		t.Fatalf("roomy layout dropped chrome: %+v", full)
	}
	if full.plot.W != 15 || full.plot.X != 5 {
		t.Errorf("plot = %+v, want X=5 W=15 after a 5-column gutter", full.plot)
	}

	tight := layoutPlot(core.Rect{X: 0, Y: 0, W: 20, H: 1}, 5, 1)
	if tight.legend.H != 0 || tight.timeRow.H != 0 {
		t.Errorf("one-row layout kept chrome: %+v", tight)
	}
	if tight.plot.H != 1 {
		t.Errorf("one-row layout plot height = %d, want 1", tight.plot.H)
	}

	// A gutter wider than the whole rect is dropped, not applied — a chart
	// with no room for labels still shows its data.
	narrow := layoutPlot(core.Rect{X: 0, Y: 0, W: 4, H: 6}, 9, 1)
	if narrow.plot.W != 4 || narrow.plot.X != 0 {
		t.Errorf("narrow plot = %+v, want the full width", narrow.plot)
	}
}

func TestChartYAxisLabelsTrackPlotValues(t *testing.T) {
	for _, tc := range []struct {
		name   string
		scale  Scale
		levels int
		gutter int
		labels []string
	}{
		{"count", Scale{Max: 4}, 0, 4, []string{"4.0", "3.0", "", "2.0", "1.0", "0.0"}},
		{"seven rows", Scale{Max: 4}, 0, 4, []string{"4.0", "3.0", "", "2.0", "", "1.0", "0.0"}},
		{"percent", Scale{Max: 100}, 0, 4, []string{"100", "75", "", "50", "25", "0.0"}},
		{"nonzero minimum", Scale{Min: 10, Max: 14}, 0, 3, []string{"14", "13", "", "12", "11", "10"}},
		{"plot height gutter", Scale{Min: -4, Max: 4}, 7, 6, []string{"4.0", "2.4", "0.80", "-0.80", "-2.4", "-4.0"}},
		{"small six-level scale", Scale{Max: 0.004}, 6, 7, []string{"0.0040", "0.0032", "0.0024", "0.0016", "0.0008", "0.0000"}},
		{"mixed exponent scale", Scale{Max: 0.001}, 6, 7, []string{"0.0010", "0.0008", "0.0006", "0.0004", "0.0002", "0.0000"}},
		{"negative six-level scale", Scale{Min: -0.004}, 6, 8, []string{"0.0000", "-0.0008", "-0.0016", "-0.0024", "-0.0032", "-0.0040"}},
		{"fractional six-level scale", Scale{Max: 0.025}, 6, 6, []string{"0.025", "0.020", "0.015", "0.010", "0.005", "0.000"}},
		{"rounded six-level scale", Scale{Max: 0.04}, 6, 6, []string{"0.040", "0.032", "0.024", "0.016", "0.008", "0.000"}},
		{"compact units", Scale{Max: 4000}, 6, 5, []string{"4.0K", "3.2K", "2.4K", "1.6K", "800", "0.0"}},
		{"scientific precision", Scale{Min: 1e-9, Max: 1.00001e-9}, 6, 13, []string{"1.000010e-09", "1.000008e-09", "1.000006e-09", "1.000004e-09", "1.000002e-09", "1.000000e-09"}},
		{"one row", Scale{Max: 4}, 0, 4, []string{"4.0"}},
		{"two rows", Scale{Max: 4}, 40, 4, []string{"4.0", "0.0"}},
	} {
		for _, kind := range []string{"history", "stacked", "vbar"} {
			t.Run(tc.name+"/"+kind, func(t *testing.T) {
				r := core.Rect{X: 2, Y: 3, W: 48, H: len(tc.labels) + 1}
				c := core.NewBuffer(r.Right()+2, r.Bottom()+2)
				series := []Series{{Label: "Used", Color: colA, Values: []float64{tc.scale.Max}}}
				wantPlot := core.Rect{X: r.X + tc.gutter, Y: r.Y, W: r.W - tc.gutter, H: len(tc.labels)}
				switch kind {
				case "history":
					h := HistoryChart{Series: series, Scale: tc.scale, YLevels: tc.levels, LegendRows: -1}
					plot, timeRow := h.DrawFrame(c, r)
					if plot != wantPlot || h.Plot(r) != plot || h.TimeRow(r) != timeRow {
						t.Errorf("Plot/DrawFrame geometry = %v/%v, want plot %v", h.Plot(r), plot, wantPlot)
					}
				case "stacked":
					h := StackedHistoryChart{Series: series, Scale: tc.scale, YLevels: tc.levels, LegendRows: -1}
					plot, timeRow := h.DrawFrame(c, r)
					if plot != wantPlot || h.Plot(r) != plot || h.TimeRow(r) != timeRow {
						t.Errorf("Plot/DrawFrame geometry = %v/%v, want plot %v", h.Plot(r), plot, wantPlot)
					}
				case "vbar":
					VBarChart{
						Bars:  []Bar{{Label: "Used", Value: tc.scale.Max, Color: colA}},
						Scale: tc.scale, YLevels: tc.levels, ShowLabels: true,
					}.Draw(c, r)
				}
				for y, label := range tc.labels {
					got := string([]rune(c.Row(r.Y + y))[r.X:wantPlot.X])
					if want := fmt.Sprintf("%*s ", tc.gutter-1, label); got != want {
						t.Errorf("axis row %d = %q, want %q", y, got, want)
					}
					if label == "" {
						continue
					}
					if c.StyleAt(wantPlot.X-2, r.Y+y) != theme.StyleChartAxis() {
						t.Errorf("axis row %d lost its axis style", y)
					}
				}
			})
		}
	}
}

func TestYAxisKeepsDistinctRowsForUnusableValueCoordinates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		scale Scale
	}{
		{"adjacent large values", Scale{Min: 1e16, Max: math.Nextafter(1e16, math.Inf(1))}},
		{"subnormal span", Scale{Max: math.SmallestNonzeroFloat64}},
		{"overflow span", Scale{Min: -math.MaxFloat64, Max: math.MaxFloat64}},
		{"collapsed", Scale{Min: 4, Max: 4}},
		{"reversed", Scale{Min: 4}},
		{"NaN minimum", Scale{Min: math.NaN(), Max: 4}},
		{"NaN maximum", Scale{Max: math.NaN()}},
		{"infinite minimum", Scale{Min: math.Inf(-1), Max: 4}},
		{"infinite maximum", Scale{Max: math.Inf(1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			axis := core.Rect{X: 2, Y: 3, W: 40, H: 6}
			plot := core.Rect{X: axis.Right(), Y: axis.Y, W: 20, H: axis.H}
			c := core.NewBuffer(plot.Right(), plot.Bottom())
			drawYAxis(c, axis, plot, tc.scale, 5)
			var rows []int
			var labels []string
			for y := plot.Y; y < plot.Bottom(); y++ {
				label := strings.TrimSpace(string([]rune(c.Row(y))[axis.X:axis.Right()]))
				if label != "" {
					rows = append(rows, y-plot.Y)
					labels = append(labels, label)
				}
			}
			if want := []int{0, 1, 2, 3, 5}; !slices.Equal(rows, want) {
				t.Fatalf("axis rows = %v, want whole-axis fallback %v", rows, want)
			}
			for i, value := range tc.scale.Ticks(5) {
				if want := FormatValue(value); labels[i] != want {
					t.Errorf("tick %d = %q, want unchanged %q", i, labels[i], want)
				}
			}
		})
	}
}

// assertSameCells fails unless got and want hold identical cells (glyph and
// style) — for "this input draws exactly what that one does".
func assertSameCells(t *testing.T, got, want *core.Buffer, what string) {
	t.Helper()
	w, h := want.Size()
	for y := range h {
		for x := range w {
			gs, gst, _ := got.Get(x, y)
			ws, wst, _ := want.Get(x, y)
			if gs != ws || gst != wst {
				t.Fatalf("%s: cell (%d,%d) = %q %v, want %q %v\ngot:  %q\nwant: %q",
					what, x, y, gs, gst.GetForeground(), ws, wst.GetForeground(), got.Row(y), want.Row(y))
			}
		}
	}
}

// countFg counts the block cells drawn in colour col.
func countFg(c *core.Buffer, col tcell.Color) int {
	n := 0
	w, h := c.Size()
	for y := range h {
		for x := range w {
			if isBlock(c.RuneAt(x, y)) && c.StyleAt(x, y).GetForeground() == col {
				n++
			}
		}
	}
	return n
}

func TestPlottedRejectsNonFiniteAndNonPositive(t *testing.T) {
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		if plotted(v) {
			t.Errorf("plotted(%v) = true, want false", v)
		}
	}
	if !plotted(0.001) {
		t.Error("plotted(0.001) = false, want true")
	}
}

func TestMaxValueSkipsNonFinite(t *testing.T) {
	got := maxValue([]Series{{Values: []float64{3, math.Inf(1), math.NaN(), 7}}})
	if got != 7 {
		t.Errorf("maxValue = %v, want 7: a non-finite value is no sample", got)
	}
}
