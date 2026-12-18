package charts

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
)

// pinFixture is plotHitFixture's chart (plot at x 5..14, 4 buckets) seen
// through an unscrolled viewport, with bucket i named "t<i>".
func pinFixture() ([]PlotHit, *core.Viewport) {
	vp := &core.Viewport{View: core.Rect{X: 0, Y: 0, W: 30, H: 10}, ContentW: 30, ContentH: 10}
	return []PlotHit{plotHitFixture()}, vp
}

func pinTimeAt(idx int) string { return fmt.Sprintf("t%d", idx) }

// pinIndexOf resolves "t<i>" against a chart of n buckets, -1 past it.
func pinIndexOf(n int) func(string) int {
	return func(at string) int {
		var i int
		if _, err := fmt.Sscanf(at, "t%d", &i); err != nil || i >= n {
			return -1
		}
		return i
	}
}

// grow appends one bucket to every series, pushing the old ones a column left.
func grow(hit *PlotHit, v float64) {
	for i := range hit.Series {
		hit.Series[i].Values = append(slices.Clone(hit.Series[i].Values), v)
	}
}

func TestPinAtPinsTheClickedBucket(t *testing.T) {
	hits, vp := pinFixture()
	p := PinAt(hits, vp, 14, 3, pinTimeAt)
	if p == nil {
		t.Fatal("a click on the newest column pinned nothing")
	}
	if p.Chart != "Batches" || p.Time != "t3" || p.Col != 14 || p.Row != 3 {
		t.Errorf("pin = %q %q at (%d,%d), want Batches t3 at (14,3)", p.Chart, p.Time, p.Col, p.Row)
	}
	if len(p.Rows) != 2 || p.Rows[1].Value != FormatValue(40) || p.Rows[1].Color != colB {
		t.Errorf("rows = %+v, want one per series, the short one reading 40", p.Rows)
	}
	if older := PinAt(hits, vp, 13, 3, pinTimeAt); older == nil || older.Time != "t2" {
		t.Errorf("one column left pinned %+v, want t2", older)
	}
}

func TestPinAtMisses(t *testing.T) {
	hits, vp := pinFixture()
	for _, c := range []struct {
		name string
		x, y int
	}{
		{"outside the plot", 2, 3},
		{"a column predating the data", 5, 3},
		{"outside the view", 40, 3},
	} {
		if p := PinAt(hits, vp, c.x, c.y, pinTimeAt); p != nil {
			t.Errorf("%s pinned %+v, want nil", c.name, p)
		}
	}
}

// The click translates through the viewport: hits are canvas cells.
func TestPinAtTranslatesThroughTheViewport(t *testing.T) {
	hits, vp := pinFixture()
	vp.ContentW, vp.View.W = 40, 10
	vp.X = 6 // canvas 6 at screen 0
	p := PinAt(hits, vp, 8, 3, pinTimeAt)
	if p == nil || p.Col != 14 || p.Time != "t3" {
		t.Errorf("screen 8 (canvas 14) pinned %+v, want t3 at canvas 14", p)
	}
}

// A new sample pushes the pinned bucket left: the pin follows it and keeps
// quoting its own values.
func TestPinRefreshFollowsItsBucket(t *testing.T) {
	hits, vp := pinFixture()
	p := PinAt(hits, vp, 14, 3, pinTimeAt)
	want := p.Rows[0].Value

	grow(&hits[0], 99)
	if !p.Refresh(hits, vp, pinIndexOf(5), pinTimeAt) {
		t.Fatal("the pin closed; its bucket is still drawn")
	}
	if p.Time != "t3" || p.Col != 13 {
		t.Errorf("pin = %q at column %d, want t3 one column left (13)", p.Time, p.Col)
	}
	if p.Rows[0].Value != want {
		t.Errorf("pin reads %q, want its own bucket's %q", p.Rows[0].Value, want)
	}
}

func TestPinRefreshCloses(t *testing.T) {
	t.Run("chart gone", func(t *testing.T) {
		hits, vp := pinFixture()
		p := PinAt(hits, vp, 14, 3, pinTimeAt)
		if p.Refresh(nil, vp, pinIndexOf(4), pinTimeAt) {
			t.Error("the pin survived its chart")
		}
	})
	t.Run("bucket pruned", func(t *testing.T) {
		hits, vp := pinFixture()
		p := PinAt(hits, vp, 14, 3, pinTimeAt)
		if p.Refresh(hits, vp, func(string) int { return -1 }, pinTimeAt) {
			t.Error("the pin survived its bucket's pruning")
		}
	})
	t.Run("aged off the plot", func(t *testing.T) {
		hits, vp := pinFixture()
		hits[0].Series = []Series{{Label: "full", Color: colA, Values: make([]float64, 10)}}
		p := PinAt(hits, vp, 5, 3, pinTimeAt) // oldest drawn bucket, t0
		if p == nil || p.Time != "t0" {
			t.Fatalf("pin = %+v, want t0", p)
		}
		grow(&hits[0], 1)
		if p.Refresh(hits, vp, pinIndexOf(11), pinTimeAt) {
			t.Errorf("the pin survived its bucket leaving the plot, at column %d", p.Col)
		}
	})
	t.Run("scrolled out of view", func(t *testing.T) {
		hits, vp := pinFixture()
		p := PinAt(hits, vp, 14, 3, pinTimeAt)
		vp.View.Y, vp.Y, vp.ContentH = 0, 5, 20
		if p.Refresh(hits, vp, pinIndexOf(4), pinTimeAt) {
			t.Error("the pin survived its point leaving the view")
		}
	})
}

// A snapshot pin stays on its click column and re-captions with the newest
// sample.
func TestPinRefreshSnapshotFollowsTheNewestSample(t *testing.T) {
	hits, vp := pinFixture()
	hits[0].Snapshot = true
	hits[0].Series = []Series{{Label: "now", Color: colA, Values: []float64{7}}}
	p := PinAt(hits, vp, 8, 3, func(int) string { return "12:00:00" })
	if p == nil || !p.Snapshot || p.Col != 8 {
		t.Fatalf("pin = %+v, want a snapshot pin at column 8", p)
	}
	noIndex := func(string) int { t.Error("a snapshot pin looked its time up"); return -1 }
	if !p.Refresh(hits, vp, noIndex, func(int) string { return "12:00:02" }) {
		t.Fatal("the snapshot pin closed")
	}
	if p.Time != "12:00:02" || p.Col != 8 {
		t.Errorf("pin = %q at column %d, want 12:00:02 at 8", p.Time, p.Col)
	}
}

func TestPinRefreshSnapshotFollowsTheSelectedSample(t *testing.T) {
	b := core.NewBuffer(40, 8)
	vp := &core.Viewport{View: b.Rect(), ContentW: 40, ContentH: 8}
	series := []Series{
		{Label: "long", Values: []float64{2, 4}, Color: colA},
		{Label: "short", Values: []float64{3}, Color: colB},
	}
	noIndex := func(string) int { t.Error("a snapshot pin looked its time up"); return -1 }
	var p *Pin
	for _, index := range []int{1, 1, 0} {
		hits := (Panel{
			Title: "composition",
			Plot:  (StackedBar{Series: series, Index: index}).DrawHit,
		}).Draw(b, b.Rect())
		if len(hits) != 1 {
			t.Fatal("the rendered snapshot has no hit")
		}
		if p == nil {
			p = PinAt(hits, vp, hits[0].Plot.X, hits[0].Plot.Y, pinTimeAt)
			if p == nil {
				t.Fatal("the rendered snapshot could not be pinned")
			}
		} else if !p.Refresh(hits, vp, noIndex, pinTimeAt) {
			t.Fatal("the selected snapshot pin closed during refresh")
		}
		if p.Time != pinTimeAt(index) || len(p.Rows) != 2 ||
			p.Rows[0].Value != FormatValue(float64(2+2*index)) ||
			p.Rows[1].Value != FormatValue(float64(3-3*index)) {
			t.Fatalf("selected sample %d: pin time %q, rows %+v", index, p.Time, p.Rows)
		}
	}
}

// Draw calls the time out on the axis and puts the box beside the point.
func TestPinDrawCalloutAndBox(t *testing.T) {
	hits, vp := pinFixture()
	hits[0].TimeRow = core.Rect{X: 5, Y: 6, W: 10, H: 1}
	canvas := core.NewBuffer(30, 10)
	core.DrawText(canvas, 5, 6, theme.StyleChartAxis(), "-0:20    0")
	s := core.NewBuffer(30, 10)
	canvas.Blit(s, canvas.Rect(), vp.View)

	p := PinAt(hits, vp, 13, 3, pinTimeAt) // t2
	if p == nil {
		t.Fatal("no pin to draw")
	}
	p.Draw(s, canvas, vp)
	if !strings.Contains(s.Row(6), "t2") {
		t.Errorf("axis row = %q, want the pinned time called out", s.Row(6))
	}
	var box bool
	for y := range 10 {
		box = box || strings.Contains(s.Row(y), "long")
	}
	if !box {
		t.Error("the readout wasn't drawn")
	}
}

// A box that doesn't fit the view isn't drawn at all.
func TestPinDrawNoRoom(t *testing.T) {
	hits, vp := pinFixture()
	p := PinAt(hits, vp, 14, 3, pinTimeAt)
	vp.View = core.Rect{X: 0, Y: 0, W: 30, H: 3}
	s := core.NewBuffer(30, 10)
	p.Draw(s, nil, vp)
	for y := range 10 {
		if strings.Contains(s.Row(y), "long") {
			t.Errorf("row %d = %q, want no box in a view too short for it", y, s.Row(y))
		}
	}
}

func TestPinCaptionDoesNotChangeTheAxisOrIdentity(t *testing.T) {
	for _, fitted := range []bool{false, true} {
		hits, vp := pinFixture()
		vp.View.W, vp.View.H = 60, 14
		hits[0].TimeRow = core.Rect{X: 5, Y: 11, W: 50, H: 1}
		canvas := core.NewBuffer(60, 14)
		screen := core.NewBuffer(60, 14)
		p := PinAt(hits, vp, 13, 3, func(int) string { return "17:26" })
		p.Caption = "03 Dec 17:23"
		original := *p
		original.Rows = slices.Clone(p.Rows)
		if fitted {
			p.DrawFitted(screen, canvas, vp, ReadoutRow{Label: "Details", Value: "D"})
		} else {
			p.Draw(screen, canvas, vp)
		}
		if !strings.Contains(strings.Join(screen.Rows(), "\n"), "03 Dec 17:23") {
			t.Fatal("the readout lost its custom heading")
		}
		if row := screen.Row(11); !strings.Contains(row, "17:26") || strings.Contains(row, "Dec") {
			t.Fatalf("the heading changed the axis callout: %q", row)
		}
		if p.Time != original.Time || p.Caption != original.Caption || !slices.Equal(p.Rows, original.Rows) {
			t.Fatal("drawing changed the pin's identity, caption or source values")
		}
	}
}

func TestPinDrawFittedPreservesValuesAndFooterWithoutChangingPin(t *testing.T) {
	p := Pin{
		Time: strings.Repeat("\u754c", 30),
		Rows: []ReadoutRow{
			{Label: strings.Repeat("\u754c", 20), Value: "123.45", Color: colA},
			{Label: "second", Value: "67.89", Color: colB},
			{Label: "hidden", Value: "999", Color: colA},
		},
		Col: 8, Row: 3,
	}
	original := p
	original.Rows = slices.Clone(p.Rows)
	vp := &core.Viewport{View: core.Rect{X: 3, Y: 2, W: 24, H: 6}}
	c := core.NewBuffer(32, 10)
	c.Fill('!', theme.StylePanel())
	p.DrawFitted(c, nil, vp, ReadoutRow{Label: "Details", Value: "D", Color: colA})
	text := strings.Join(c.Rows(), "\n")
	for _, want := range []string{"123.45", "67.89", "Details"} {
		if !strings.Contains(text, want) {
			t.Fatalf("fitted readout omitted %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "999") {
		t.Fatal("fitted readout did not reserve space for its footer")
	}
	if p.Time != original.Time || !slices.Equal(p.Rows, original.Rows) {
		t.Fatal("fitting changed the pin's identity or full details")
	}
	for y := range c.Rect().H {
		for x := range c.Rect().W {
			if !vp.View.Contains(x, y) {
				if str, _, _ := c.Get(x, y); str != "!" {
					t.Fatalf("fitted pin drew outside its viewport at %d,%d", x, y)
				}
			}
		}
	}
}

func TestPinDrawFittedDoesNotClipNumericValues(t *testing.T) {
	p := Pin{Time: "time", Rows: []ReadoutRow{{Label: "value", Value: "12345678901234567890"}}}
	vp := &core.Viewport{View: core.Rect{W: 12, H: 6}}
	c := core.NewBuffer(12, 6)
	c.Fill('!', theme.StylePanel())
	p.DrawFitted(c, nil, vp)
	for _, row := range c.Rows() {
		if row != strings.Repeat("!", 12) {
			t.Fatalf("a value too wide for the box was partially rendered: %q", row)
		}
	}
}

func TestPinDrawFittedPreservesTheFullAxisCallout(t *testing.T) {
	for _, size := range []core.Rect{{W: 12, H: 10}, {W: 24, H: 6}} {
		p := Pin{
			Time: "123456789",
			Rows: []ReadoutRow{{Label: "first", Value: "1"}, {Label: "second", Value: "2"}},
			Col:  size.W / 2, Row: 1,
			Plot:    core.Rect{W: size.W, H: size.H - 1},
			TimeRow: core.Rect{Y: size.H - 1, W: size.W, H: 1},
		}
		canvas, screen := core.NewBuffer(size.W, size.H), core.NewBuffer(size.W, size.H)
		p.DrawFitted(screen, canvas, &core.Viewport{View: size}, ReadoutRow{Label: "Details", Value: "D"})
		if !strings.Contains(screen.Row(size.H-1), p.Time) {
			t.Fatal("fitting shortened or overpainted the source-time callout")
		}
		text := strings.Join(screen.Rows()[:size.H-1], "\n")
		if !strings.Contains(text, "D") || size.H == 6 && strings.Contains(text, "second") {
			t.Fatal("fitting failed to reserve the footer above the callout")
		}
		if p.Caption != "" || p.Time != "123456789" || len(p.Rows) != 2 {
			t.Fatal("fitting changed the source pin")
		}
	}
}
