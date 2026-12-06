package controls

import (
	"runtime"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestGridPrefixDoesNotCopyUndisplayedLargeCell(t *testing.T) {
	for _, tc := range []struct{ name, prefix, text string }{
		{"ASCII", "/", strings.Repeat("x", 256<<10)},
		{"wide", "//", strings.Repeat("界", 128<<10)},
		{"emoji", "//", strings.Repeat("😀", 64<<10)},
		{"line breaks", "/", strings.Repeat("\r\n", 128<<10)},
		{"hidden combining cluster", "/", strings.Repeat("x", 28) + strings.Repeat("\u0301", 128<<10)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTestDataGrid()
			g.SetMaxCellWidth(26)
			g.SetSource([]string{"Value"}, &prefixedGridRows{
				SliceRowSource: SliceRowSource{{tc.text}}, prefix: tc.prefix,
			})
			screen := tuikittest.NewScreen(40, 10)
			for name, run := range map[string]func(){
				"measure": g.computeColWidths,
				"draw":    func() { g.Draw(screen) },
			} {
				t.Run(name, func(t *testing.T) {
					var before, after runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&before)
					run()
					runtime.ReadMemStats(&after)
					if allocated := after.TotalAlloc - before.TotalAlloc; allocated > 64<<10 {
						t.Fatalf("a capped prefixed cell allocated %d bytes for its undisplayed tail", allocated)
					}
				})
			}
		})
	}
}

func TestGridPrefixClippingKeepsJoinedGraphemes(t *testing.T) {
	for _, tc := range []struct{ prefix, text string }{
		{"e", "\u0301" + strings.Repeat("x", 256)},
		{"👩", "\u200d💻" + strings.Repeat("x", 256)},
		{"🇷", "🇸" + strings.Repeat("x", 256)},
		{"\r", "\n" + strings.Repeat("x", 256)},
		{"\t", "\u0301" + strings.Repeat("x", 256)},
		{strings.Repeat("界", 256), "tail"},
		{"e", strings.Repeat("\u0301", 256) + "tail"},
		{"/", strings.Repeat("\r\n", 256)},
		{"/", strings.Repeat("\xff", 256)},
		{"\r\x01" + strings.Repeat("\xf6", 128) + "Z", strings.Repeat("x", 256)},
	} {
		for _, width := range []int{6, 9, 26, 70} {
			g := newTestDataGrid()
			g.SetBounds(0, 0, 80, 10)
			g.SetSource([]string{"Name"}, &prefixedGridRows{
				SliceRowSource: SliceRowSource{{tc.text}},
				prefix:         tc.prefix,
			})
			g.SetColumnWidth(0, width)
			actual, expected := tuikittest.NewScreen(80, 10), tuikittest.NewScreen(80, 10)
			g.Draw(actual)
			core.DrawTextLine(expected, 0, 0, width-2, theme.StyleDefault(), tc.prefix+tc.text)
			if got, want := screenRow(actual, 2, 1, width-1), screenRow(expected, 0, 0, width-2); got != want {
				t.Fatalf("width %d, prefix %q: joined rendering %q, want %q", width, tc.prefix, got, want)
			}
		}
	}
}

func FuzzGridPrefixClipping(f *testing.F) {
	for _, seed := range []struct{ prefix, text string }{
		{"e", "\u0301" + strings.Repeat("x", 256)},
		{"👩", "\u200d💻" + strings.Repeat("x", 256)},
		{"\r", "\n" + strings.Repeat("x", 256)},
		{"/", strings.Repeat("\xff", 256)},
	} {
		f.Add(seed.prefix, seed.text, uint8(24))
	}
	f.Fuzz(func(t *testing.T, prefix, text string, width uint8) {
		limit := 1 + int(width)%80
		g := NewDataGrid()
		g.rows = &prefixedGridRows{SliceRowSource: SliceRowSource{{text}}, prefix: prefix}
		got := core.TruncateLine(g.displayCell(0, 0, text, limit), limit)
		want := core.TruncateLine(prefix+text, limit)
		if got != want {
			t.Fatalf("limit %d: bounded join %q, want full join %q", limit, got, want)
		}
	})
}

// screenRow is row y of s, x0 through x1 exclusive.
func screenRow(s tcell.Screen, y, x0, x1 int) string {
	var b strings.Builder
	for x := x0; x < x1; x++ {
		str, _, _ := s.Get(x, y)
		if str == "" {
			str = " "
		}
		b.WriteString(str)
	}
	return b.String()
}

type prefixedGridRows struct {
	SliceRowSource
	prefix string
}

func (r *prefixedGridRows) CellPrefix(row, col int) string {
	if row == 0 && col == 0 {
		return r.prefix
	}
	return ""
}

func TestGridCellPrefixIsMeasuredButNotData(t *testing.T) {
	rows := &prefixedGridRows{
		SliceRowSource: SliceRowSource{{"FolderLong", "42"}, {"file", "7"}},
		prefix:         "/",
	}
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.SetSource([]string{"Name", "Count"}, rows)
	s := tuikittest.NewMockScreen(t, 40, 10)
	g.Draw(s)
	if got := screenRow(s, 2, 0, g.ColumnWidth(0)); got != " /FolderLong|" {
		t.Fatalf("prefixed cell = %q, want full /FolderLong", got)
	}
	if got := screenRow(s, 0, 0, g.ColumnWidth(0)); !strings.HasPrefix(got, " Name ") {
		t.Fatalf("header was decorated: %q", got)
	}
	if got := g.SelectedCellsText(); got != "FolderLong" {
		t.Errorf("copy = %q, want raw FolderLong", got)
	}
	var value string
	g.OnShowValue = func(_ int, _, text string) bool { value = text; return true }
	g.ShowValue()
	if value != "FolderLong" || strings.Contains(g.allRowsText(true), "/FolderLong") {
		t.Error("Show Value or Copy All included the display prefix")
	}
	rows.prefix = "界/"
	g.RefreshColumnWidths()
	g.Draw(s)
	if got := g.ColumnWidth(0); got != 15 {
		t.Errorf("wide prefix column width = %d, want 15", got)
	}
}

// TestGridRightAlignsOnlyMarkedColumns: an AlignRight column ends its cells at
// its right padding, its header stays left, an unmarked column stays left, a
// cell too wide for the column is cut at the right as a left-aligned one is,
// and SetSource forgets the alignments while SetSourcePreservingView keeps them.
func TestGridRightAlignsOnlyMarkedColumns(t *testing.T) {
	rows := [][]string{{"ab", "7"}, {"c", "12345"}, {"d", "1234567890123"}}
	g := newTestDataGrid()
	g.SetMaxCellWidth(9) // column b is 9 wide: 7 columns of text
	g.SetData([]string{"name", "b"}, rows)
	g.SetColumnAlignments([]ColumnAlign{AlignLeft, AlignRight})

	draw := func() tcell.Screen {
		s := tuikittest.NewMockScreen(t, 40, 10)
		g.Draw(s)
		return s
	}
	x0 := g.colWidths[0] // column b's first cell
	x1 := x0 + g.colWidths[1]
	s := draw()
	for y, want := range map[int]string{
		0: " b      |",
		2: "       7|",
		3: "   12345|",
		4: " 123456…|",
	} {
		if got := screenRow(s, y, x0, x1); got != want {
			t.Errorf("row %d of column b = %q, want %q", y, got, want)
		}
	}
	if got := screenRow(s, 2, 0, x0); !strings.HasPrefix(got, " ab ") {
		t.Errorf("left column = %q, want it left-aligned", got)
	}

	g.SetSourcePreservingView([]string{"name", "b"}, SliceRowSource(rows))
	if got := screenRow(draw(), 2, x0, x1); got != "       7|" {
		t.Errorf("after SetSourcePreservingView, row = %q, want the alignment kept", got)
	}
	g.SetData([]string{"name", "b"}, rows)
	if got := screenRow(draw(), 2, x0, x1); got != " 7      |" {
		t.Errorf("after SetData, row = %q, want the alignment cleared", got)
	}
}

// digitsOnly is a test classifier: digits are numbers, "…" and "" blank.
func digitsOnly(cell string) CellClass {
	switch {
	case cell == "" || cell == "…":
		return CellBlank
	case strings.Trim(cell, "0123456789") == "":
		return CellNumber
	}
	return CellText
}

// TestGridAutoAlignFollowsContent: SetAutoAlign right-aligns a column of
// numbers (placeholders aside), not one with any text or only placeholders;
// a cell written in place is picked up by RefreshColumnWidths; a nil
// classifier for a column set leaves it left; explicit alignments override it.
func TestGridAutoAlignFollowsContent(t *testing.T) {
	rows := [][]string{{"a", "7", "…", "1"}, {"b", "…", "…", "x"}}
	g := newTestDataGrid()
	g.SetAutoAlign(func(columns []string) func(string) CellClass {
		if columns[0] == "record" {
			return nil
		}
		return digitsOnly
	})
	g.SetData([]string{"name", "n", "later", "mixed"}, rows)
	want := []ColumnAlign{AlignLeft, AlignRight, AlignLeft, AlignLeft}
	for i, w := range want {
		if got := g.columnAlign(i); got != w {
			t.Errorf("column %d = %v, want %v", i, got, w)
		}
	}

	rows[0][2] = "12"
	g.RefreshColumnWidths()
	g.Draw(tuikittest.NewMockScreen(t, 40, 10))
	if g.columnAlign(2) != AlignRight {
		t.Error("a backfilled column should right-align after RefreshColumnWidths")
	}

	g.SetColumnAlignments([]ColumnAlign{AlignLeft})
	if g.columnAlign(1) != AlignLeft {
		t.Error("explicit alignments should override the auto ones")
	}

	g.SetData([]string{"record", "n"}, [][]string{{"x", "5"}})
	if g.columnAlign(1) != AlignLeft {
		t.Error("a column set the classifier exempts should stay left")
	}
}
