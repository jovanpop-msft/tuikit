package charts

import (
	"fmt"
	"math"
	"testing"

	"github.com/radix29/tuikit/core"
)

func bareStacked(series []Series, max float64) StackedHistoryChart {
	return StackedHistoryChart{
		Series:     series,
		Scale:      Scale{Min: 0, Max: max},
		YLevels:    2,
		LegendRows: -1,
		GridEvery:  -1,
	}
}

// The defect this chart type exists to avoid: a column with several series
// must be one continuous run of blocks, with the segment boundaries drawn
// inside cells rather than as gaps between them.
func TestStackedHistoryColumnsHaveNoInternalGaps(t *testing.T) {
	c := core.NewBuffer(14, 9)
	bareStacked([]Series{
		{Label: "a", Color: colA, Values: []float64{1.3}},
		{Label: "b", Color: colB, Values: []float64{0.4}},
		{Label: "c", Color: colC, Values: []float64{2.1}},
	}, 8).Draw(c, c.Rect())

	bottom := plotBottom(9)
	assertNoHoles(t, column(c, 13, bottom, bottom+1), "stacked column")
}

func TestStackedHistoryStackHeightMatchesTotal(t *testing.T) {
	c := core.NewBuffer(14, 9)
	// Total 4 over a scale of 8 on an 8-row plot: exactly four filled rows.
	bareStacked([]Series{
		{Label: "a", Color: colA, Values: []float64{2}},
		{Label: "b", Color: colB, Values: []float64{2}},
	}, 8).Draw(c, c.Rect())

	bottom := plotBottom(9)
	col := column(c, 13, bottom, bottom+1)
	filled := 0
	for _, r := range col {
		if isBlock(r) {
			filled++
		}
	}
	if filled != 4 {
		t.Errorf("stack height = %d rows, want 4 — %q", filled, string(col))
	}
}

func TestStackedHistorySegmentColoursStackInOrder(t *testing.T) {
	c := core.NewBuffer(14, 9)
	bareStacked([]Series{
		{Label: "a", Color: colA, Values: []float64{2}},
		{Label: "b", Color: colB, Values: []float64{2}},
	}, 8).Draw(c, c.Rect())

	bottom := plotBottom(9)
	_, baseStyle, _ := c.Get(13, bottom)
	if fg := baseStyle.GetForeground(); fg != colA {
		t.Errorf("baseline cell = %v, want the first series (%v)", fg, colA)
	}
	_, topStyle, _ := c.Get(13, bottom-3)
	if fg := topStyle.GetForeground(); fg != colB {
		t.Errorf("top cell = %v, want the second series (%v)", fg, colB)
	}
}

// A series whose values are all zero contributes nothing and must not
// displace the series above it in the stack.
func TestStackedHistorySkipsZeroSeries(t *testing.T) {
	c := core.NewBuffer(14, 9)
	bareStacked([]Series{
		{Label: "zero", Color: colA, Values: []float64{0}},
		{Label: "real", Color: colB, Values: []float64{2}},
	}, 8).Draw(c, c.Rect())

	bottom := plotBottom(9)
	_, style, _ := c.Get(13, bottom)
	if fg := style.GetForeground(); fg != colB {
		t.Errorf("baseline cell = %v, want the non-zero series (%v)", fg, colB)
	}
}

func TestStackedHistoryAutoScalesToLargestTotal(t *testing.T) {
	c := core.NewBuffer(16, 8)
	StackedHistoryChart{
		Series: []Series{
			{Label: "a", Color: colA, Values: []float64{3000, 1000}},
			{Label: "b", Color: colB, Values: []float64{2000, 1000}},
		},
		YLevels:    2,
		LegendRows: -1,
	}.Draw(c, c.Rect())

	// Largest bucket total is 5000, which rounds up to 5K.
	if got := c.Row(0); !contains(got, "5.0K") {
		t.Errorf("top axis row = %q, want the 5K auto scale", got)
	}
}

func TestStackedHistoryEmptyAndZeroInput(t *testing.T) {
	c := core.NewBuffer(12, 6)
	bareStacked(nil, 0).Draw(c, c.Rect())
	bareStacked([]Series{{Label: "a", Color: colA, Values: []float64{0, 0}}}, 0).Draw(c, c.Rect())

	for y, row := range c.Rows() {
		for _, r := range row {
			if isBlock(r) {
				t.Fatalf("row %d drew a stack with no data: %q", y, row)
			}
		}
	}
}

func TestStackedHistoryAlignsShorterSeriesAtNewestBucket(t *testing.T) {
	long := make([]float64, 10)
	for i := range long {
		long[i] = 1
	}
	series := []Series{
		{Label: "a", Color: colA, Values: long},
		{Label: "b", Color: colB, Values: []float64{1, 1, 1, 1, 1, 1, 1, 1, 3}},
	}
	c := core.NewBuffer(14, 9)
	bareStacked(series, 8).Draw(c, c.Rect())

	bottom := plotBottom(9)
	// Newest bucket: 1 + 3 = 4 of 8 rows, the short series on top.
	if _, st, _ := c.Get(13, bottom-3); st.GetForeground() != colB {
		t.Errorf("top of newest stack = %v, want the short series (%v)", st.GetForeground(), colB)
	}
	// Oldest bucket (9 columns left): only the long series' single row.
	if col := column(c, 4, bottom, bottom+1); isBlock(col[1]) {
		t.Errorf("oldest bucket = %q, want one row: the short series has no sample there", string(col))
	}

	// The auto-scale must sum the same aligned buckets the columns draw.
	long[9] = 5
	if got := maxStackTotal(series); got != 8 {
		t.Errorf("maxStackTotal = %v, want 8 (newest bucket 5 + 3)", got)
	}
}

// NaN and ±Inf are no sample. A stack once added them to its running total,
// which made every series above draw as 0 cells (NaN) or filled the column
// with the bad series (+Inf); an auto scale also went infinite on +Inf. The
// series above must draw exactly as if the bad value were 0.
func TestStackedHistoryNonFiniteValueIsAGap(t *testing.T) {
	draw := func(lower float64, max float64) *core.Buffer {
		c := core.NewBuffer(40, 12)
		chart := bareStacked([]Series{
			{Label: "a", Color: colA, Values: []float64{10, lower, 20}},
			{Label: "b", Color: colB, Values: []float64{30, 50, 40}},
		}, max)
		if max == 0 {
			chart.Scale = Scale{}
		}
		chart.Draw(c, c.Rect())
		return c
	}
	for _, scale := range []struct {
		name string
		max  float64
	}{{"fixed", 100}, {"auto", 0}} {
		want := draw(0, scale.max)
		if countFg(want, colB) == 0 {
			t.Fatalf("%s: baseline drew no upper series", scale.name)
		}
		for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			assertSameCells(t, draw(bad, scale.max), want, fmt.Sprintf("%s scale, lower = %v", scale.name, bad))
		}
	}
}
