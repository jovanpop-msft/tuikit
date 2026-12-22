package controls

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestDataGridTextColorIsIndependentOfPanelText(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	for _, tc := range []struct {
		name string
		p    theme.Palette
	}{
		{"Dark", theme.Default}, {"Light", theme.Light},
		{"MC", theme.MC}, {"MCRetro", theme.MCRetro}, {"Classic", theme.Classic}, {"Norton", theme.Norton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			theme.SetPalette(tc.p)
			want := tc.p.Text
			if tc.name == "MCRetro" {
				want = tcell.NewRGBColor(255, 255, 255)
			}
			g := newTestDataGrid()
			g.SetCellCursor(true)
			g.Focus(true)
			g.SetData([]string{"Name", "Value"}, [][]string{
				{"one", "first"}, {"two", "second"},
			})
			g.SetSelectedCell(0, 0)
			s := tuikittest.NewScreen(40, 10)
			g.Draw(s)
			valueX := g.ColumnWidth(0) + 1
			for _, point := range [][2]int{{valueX, 2}, {1, 3}, {valueX, 3}} {
				if got := s.StyleAt(point[0], point[1]).GetForeground(); got != want {
					t.Errorf("grid text at %v = %v, want %v", point, got, want)
				}
			}
			if s.StyleAt(1, 2) != theme.StyleGridSelected() ||
				s.StyleAt(1, 0) != theme.StyleGridHeader() ||
				theme.StylePanel().GetForeground() != tc.p.Text {
				t.Fatal("grid text changed selection, headings or ordinary panel text")
			}
		})
	}
}

func TestDataGridInactiveSelectionHasIndependentBackground(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	g := NewDataGrid()
	g.SetBounds(0, 0, 40, 8)
	g.SetCellCursor(true)
	g.SetSource([]string{"name", "n"}, groupedSource())
	p := theme.Default
	p.GridRowAlt = p.PanelBg
	for _, bg := range []tcell.Color{tcell.NewRGBColor(10, 20, 30), tcell.NewRGBColor(40, 50, 60)} {
		p.GridInactiveSelectionBg = bg
		theme.SetPalette(p)
		for _, row := range []int{0, 1} {
			g.SetSelectedRow(row)
			g.Focus(false)
			s := tuikittest.NewScreen(40, 8)
			g.Draw(s)
			if got, want := s.StyleAt(2, row+2), theme.On(bg, p.TextHighlight); got != want {
				t.Errorf("row=%d: inactive selection=%v, want %v", row, got, want)
			}
			g.Focus(true)
			g.Draw(s)
			if got, want := s.StyleAt(2, row+2), theme.StyleGridSelected(); got != want {
				t.Errorf("row=%d: active selection=%v, want %v", row, got, want)
			}
		}
	}
}

func TestDataGridCellEmphasisPreservesSemanticAndSelectionStyles(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	p := theme.MCRetro
	theme.SetPalette(p)
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.Focus(true)
	src := permTestRows{
		rows:   [][]string{{"Name", "demo"}, {"State", "ONLINE"}, {"Size", "NULL"}, {"Bookmark", "entry"}},
		null:   map[[2]int]bool{{2, 1}: true},
		marked: map[int]bool{3: true},
		emphasis: map[[2]int]bool{
			{0, 0}: true, {0, 1}: true, {2, 0}: true, {2, 1}: true, {3, 0}: true,
		},
		foreground: map[[2]int]tcell.Color{
			{0, 0}: p.Text, {0, 1}: p.Text, {2, 1}: p.Text, {3, 0}: p.Text,
		},
	}
	g.SetSource([]string{"Property", "Value"}, src)
	g.SetSelectedCell(1, 0)
	s := tuikittest.NewScreen(40, 10)
	g.Draw(s)
	valueX := g.ColumnWidth(0) + 1
	for _, point := range [][2]int{{1, 2}, {valueX, 2}, {1, 4}} {
		if got := s.StyleAt(point[0], point[1]).GetForeground(); got != p.GridEmphasisText {
			t.Errorf("emphasis at %v = %v, want %v", point, got, p.GridEmphasisText)
		}
	}
	if s.StyleAt(valueX, 3).GetForeground() != p.GridText ||
		s.StyleAt(valueX, 4).GetForeground() != p.TextDim ||
		s.StyleAt(1, 5).GetForeground() != p.Warning ||
		s.StyleAt(1, 0).GetForeground() != p.GridHeaderText {
		t.Fatal("emphasis changed ordinary, NULL, marked-row or header styles")
	}
	for _, active := range []bool{true, false} {
		g.Focus(active)
		g.SetSelectedCell(0, 0)
		g.Draw(s)
		want := theme.StyleGridSelected()
		if !active {
			want = theme.StyleGridInactiveSelected()
		}
		if s.StyleAt(1, 2) != want || s.StyleAt(valueX, 2).GetForeground() != p.GridEmphasisText {
			t.Fatal("selection replaced the static emphasis flag or lost its own style")
		}
		if g.SelectedCellsText() != "Name" || g.Row(0)[1] != "demo" {
			t.Fatal("emphasis changed raw data or copy")
		}
		g.SetSelectedCell(2, 1)
		g.Draw(s)
		if got := s.StyleAt(valueX, 4); got != want.Foreground(p.TextDim) {
			t.Fatal("foreground or emphasis replaced the selected NULL style")
		}
	}
	g.Focus(true)
	g.SetCellCursor(false)
	g.SetSelectedRow(0)
	g.Draw(s)
	for _, x := range []int{1, valueX} {
		if got, want := s.StyleAt(x, 2), theme.StyleGridSelected(); got != want {
			t.Errorf("row-cursor selection at %d = %v, want %v", x, got, want)
		}
	}
	if s.StyleAt(1, 4).GetForeground() != p.GridEmphasisText {
		t.Fatal("row-cursor selection removed another row's emphasis")
	}
	g.OnParentClick = func() {}
	g.HandleKey(tcell.NewEventKey(tcell.KeyUp, "", tcell.ModNone))
	if !g.parentRowFocused() {
		t.Fatal("Up did not select parent chrome")
	}
	g.Draw(s)
	for _, x := range []int{1, valueX} {
		if s.StyleAt(x, 2).GetForeground() != p.GridEmphasisText {
			t.Fatal("parent focus suppressed the remembered row's emphasis")
		}
	}
}

// This source deliberately has no CellEmphasis capability.
type foregroundTestRows struct {
	kindSource
	foreground tcell.Color
	calls      map[[2]int]int
}

func (s foregroundTestRows) CellForeground(row, col int) tcell.Color {
	if row < 0 || s.RowKind(row) != RowNormal || col < 0 || col >= len(s.Row(row)) {
		panic("foreground requested for chrome, a special row or a missing cell")
	}
	s.calls[[2]int{row, col}]++
	return s.foreground
}

func TestDataGridCellForegroundWithoutEmphasisPreservesStyles(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	p := theme.Default
	p.GridShowParentRow = true
	theme.SetPalette(p)
	fg := tcell.NewRGBColor(180, 190, 200)
	src := foregroundTestRows{
		kindSource: kindSource{
			rows:  [][]string{{"one", "first"}, {"two", "second"}, {"marked", "entry"}, {"group", "total"}, {"sparse"}},
			kinds: []RowKind{RowNormal, RowNormal, RowMarked, RowGroup, RowNormal},
		},
		foreground: fg,
		calls:      make(map[[2]int]int),
	}
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.SetSource([]string{"Name", "Value"}, src)
	g.SetSelectedCell(1, 0)
	s := tuikittest.NewScreen(40, 10)
	valueX := g.ColumnWidth(0) + 1
	for _, active := range []bool{true, false} {
		g.Focus(active)
		g.Draw(s)
		selected := theme.StyleGridSelected()
		if !active {
			selected = theme.StyleGridInactiveSelected()
		}
		if s.StyleAt(1, 3) != selected ||
			s.StyleAt(1, 2) != theme.StyleGridRow().Foreground(fg) ||
			s.StyleAt(valueX, 3) != theme.StyleGridRowAlt().Foreground(fg) {
			t.Fatal("foreground changed selection, zebra background or row attributes")
		}
		if s.StyleAt(1, 0) != theme.StyleGridHeader() ||
			s.StyleAt(1, 4).GetForeground() != p.Warning ||
			s.StyleAt(1, 5).GetForeground() != p.GridHeaderText {
			t.Fatal("foreground replaced header, marked-row or group styling")
		}
	}
	g.Focus(true)
	g.SetSelectedCell(0, 0)
	g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModShift))
	g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModShift))
	g.Draw(s)
	for _, point := range [][2]int{{1, 2}, {valueX, 2}, {1, 3}, {valueX, 3}} {
		if s.StyleAt(point[0], point[1]) != theme.StyleGridSelected() {
			t.Fatal("foreground replaced block selection")
		}
	}
	g.SetCellCursor(false)
	g.SetSelectedRow(0)
	g.Draw(s)
	if s.StyleAt(1, 2) != theme.StyleGridSelected() || s.StyleAt(valueX, 2) != theme.StyleGridSelected() {
		t.Fatal("foreground replaced whole-row selection")
	}
	g.OnParentClick = func() {}
	g.HandleKey(tcell.NewEventKey(tcell.KeyUp, "", tcell.ModNone))
	g.Draw(s)
	if !g.parentRowFocused() || s.StyleAt(1, 2).GetForeground() != fg {
		t.Fatal("parent focus suppressed the remembered row's foreground")
	}
	g.OnParentClick = nil
	g.SetSelectedRow(2)
	clear(src.calls)
	g.SetBounds(0, 0, g.ColumnWidth(0), 5)
	g.SetScroll(0, 0)
	g.Draw(s)
	if src.calls[[2]int{0, 0}] != 1 || src.calls[[2]int{1, 0}] != 1 || len(src.calls) != 2 {
		t.Fatalf("foreground callbacks included offscreen columns: %v", src.calls)
	}
	clear(src.calls)
	g.SetBounds(0, 0, 10, 4)
	g.SetScroll(4, 1)
	g.Draw(s)
	if len(src.calls) != 0 {
		t.Fatalf("foreground callbacks included a group or missing cells: %v", src.calls)
	}
	if g.Row(0)[0] != "one" {
		t.Fatal("foreground decoration changed raw data")
	}
}

// kindSource is a RowSource whose rows carry a kind: the Extended Events
// viewer's grouped view, reduced to its shape.
type kindSource struct {
	rows  [][]string
	kinds []RowKind
}

func (s kindSource) Len() int              { return len(s.rows) }
func (s kindSource) Row(i int) []string    { return s.rows[i] }
func (s kindSource) RowKind(i int) RowKind { return s.kinds[i] }

func groupedSource() kindSource {
	return kindSource{
		rows: [][]string{
			{"▾ name: sql_batch_completed (2 events) — SUM(duration) = 1500"},
			{"a", "1"},
			{"b", "2"},
		},
		kinds: []RowKind{RowGroup, RowNormal, RowMarked},
	}
}

func TestDataGridVerticalSeparatorsFollowLivePalette(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	g := NewDataGrid()
	g.SetBounds(0, 0, 40, 8)
	g.SetLeadingSeparator(true)
	g.SetSource([]string{"Name", "Count", "Total", "Max"}, kindSource{
		rows:  [][]string{{"group", "", "12", "34"}, {"a", "1", "2", "3"}},
		kinds: []RowKind{RowGroup, RowNormal},
	})
	custom := theme.Default
	custom.GridVerticalSeparatorRune = '!'
	custom.GridHeaderJunctionRune = '+'
	invalid := custom
	invalid.GridVerticalSeparatorRune = '界'
	invalid.GridHeaderJunctionRune = '界'
	plain := theme.Default
	plain.GridHeaderJunctionRune = 0
	for _, tc := range []struct {
		name     string
		p        theme.Palette
		want     rune
		junction rune
	}{
		{"Dark", theme.Default, '|', '┼'}, {"Light", theme.Light, '|', '┼'},
		{"MC", theme.MC, '|', '┼'}, {"Retro", theme.MCRetro, '│', '┼'},
		{"custom", custom, '!', '+'}, {"invalid", invalid, '|', 0},
		{"plain", plain, '|', 0}, {"back to Dark", theme.Default, '|', '┼'},
	} {
		theme.SetPalette(tc.p)
		for _, trailing := range []bool{true, false} {
			g.SetTrailingSeparator(trailing)
			for _, gutter := range []bool{false, true} {
				g.SetRowNumbers(gutter)
				s := tuikittest.NewScreen(40, 8)
				g.Draw(s)
				for x := range 40 {
					want := "─"
					if header, _, _ := s.Get(x, 0); header == string(tc.want) && tc.junction != 0 {
						want = string(tc.junction)
					}
					if got, _, _ := s.Get(x, 1); got != want {
						t.Errorf("%s trailing=%v gutter=%v header line at %d = %q, want %q", tc.name, trailing, gutter, x, got, want)
					}
				}
				gw := g.gutterWidth()
				for _, y := range []int{0, 2, 3} {
					x := max(0, gw-1)
					check := func(want string) {
						t.Helper()
						if got, _, _ := s.Get(x, y); got != want {
							t.Errorf("%s trailing=%v gutter=%v separator at (%d,%d) = %q, want %q", tc.name, trailing, gutter, x, y, got, want)
						}
					}
					check(string(tc.want))
					x = gw - 1
					for col, width := range g.colWidths {
						x += width
						if y == 2 && col == 0 {
							continue
						}
						want := string(tc.want)
						if !trailing && col == len(g.colWidths)-1 {
							want = " "
						}
						check(want)
					}
				}
			}
		}
	}
}

func TestDataGridHeaderJunctionsFollowVisibleColumns(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	theme.SetPalette(theme.MCRetro)
	for _, tc := range []struct {
		name                  string
		width, scroll         int
		gutter, parent, empty bool
	}{
		{"scrolled", 30, 1, false, false, false},
		{"clipped column", 8, 1, false, false, false},
		{"scrolled gutter", 20, 2, true, false, false},
		{"clipped gutter", 2, 0, true, false, false},
		{"one cell", 1, 0, false, false, false},
		{"zero width", 0, 0, false, false, false},
		{"no columns", 20, 0, false, false, true},
		{"no columns with gutter", 20, 0, true, false, true},
		{"parent navigation", 30, 0, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(3, 2, tc.width, 8)
			g.SetLeadingSeparator(false)
			g.SetTrailingSeparator(false)
			g.SetRowNumbers(tc.gutter)
			if !tc.empty {
				g.SetData([]string{"Name", "Count", "Total"}, [][]string{{"one", "2", "3"}})
			}
			if tc.parent {
				g.OnParentClick = func() {}
			}
			g.SetScroll(0, tc.scroll)
			s := tuikittest.NewScreen(45, 12)
			g.Draw(s)
			if tc.parent {
				line := strings.Split(s.Snapshot(), "\n")[3]
				if !strings.Contains(line, "/..") || strings.Contains(line, "┼") {
					t.Fatalf("junctions changed parent navigation: %q", line)
				}
				return
			}
			r := g.Bounds()
			for x := range 45 {
				want := " "
				if x >= r.X && x < r.Right() {
					want = "─"
					if header, _, _ := s.Get(x, r.Y); header == "│" {
						want = "┼"
					}
				}
				if got, _, _ := s.Get(x, r.Y+1); got != want {
					t.Errorf("header line at (%d,%d) = %q, want %q", x, r.Y+1, got, want)
				}
			}
		})
	}
}

// A group label is not a cell: sampled for widths it would widen the first
// column to the cap.
func TestDataGridGroupRowIsNotSampledForWidths(t *testing.T) {
	g := newTestDataGrid()
	g.SetSource([]string{"name", "n"}, groupedSource())
	if w := g.ColumnWidth(0); w != len("name")+2 {
		t.Errorf("column 0 is %d wide, want %d (header only; the group label must not count)", w, len("name")+2)
	}
}

// The label is drawn across the row from the left edge even with the grid
// scrolled right, where a cell would be scrolled out of sight.
func TestDataGridGroupRowDrawsAcrossTheRowWhateverTheScroll(t *testing.T) {
	g := NewDataGrid()
	g.SetBounds(0, 0, 60, 8)
	g.SetSource([]string{"name", "n", "c", "d", "e"}, groupedSource())
	g.scrollCol = 2
	s := tuikittest.NewScreen(60, 8)
	g.Draw(s)
	line := strings.Split(s.Snapshot(), "\n")[2]
	if !strings.Contains(line, "name: sql_batch_completed (2 events)") {
		t.Errorf("group row drew %q, want the whole label", line)
	}
	if strings.Contains(line, "|") {
		t.Errorf("group row drew column separators: %q", line)
	}
}

// A marked row is drawn in the warning colour; a group row in the header
// style, and in the selection style whole when selected — even in cell-cursor
// mode, where an ordinary row highlights only the cursor's cell.
func TestDataGridRowKindStyles(t *testing.T) {
	g := NewDataGrid()
	g.SetBounds(0, 0, 40, 8)
	g.SetCellCursor(true)
	g.Focus(true)
	g.SetSource([]string{"name", "n"}, groupedSource())
	s := tuikittest.NewScreen(40, 8)
	g.Draw(s)
	if st := s.StyleAt(20, 2); st != theme.StyleGridSelected() {
		t.Errorf("selected group row, far column: style %v, want the selection style", st)
	}
	g.SetSelectedRow(1)
	s = tuikittest.NewScreen(40, 8)
	g.Draw(s)
	if st := s.StyleAt(20, 2); st != theme.StyleGridHeader() {
		t.Errorf("unselected group row: style %v, want the header style", st)
	}
	fg := s.StyleAt(2, 4).GetForeground()
	if fg != theme.Active().Warning {
		t.Errorf("marked row foreground %v, want the warning colour %v", fg, theme.Active().Warning)
	}
	fg = s.StyleAt(2, 3).GetForeground()
	if fg == theme.Active().Warning {
		t.Error("an ordinary row is drawn as marked")
	}
}

// aggSource is a grouped source whose group row carries a cell beside its
// label: an aggregate under its column, the viewer's SUM(duration).
func aggSource() kindSource {
	return kindSource{
		rows: [][]string{
			{"▾ name: sql_batch_completed (2 events)", "", "", "SUM 1500"},
			{"a", "1", "2", "3"},
		},
		kinds: []RowKind{RowGroup, RowNormal},
	}
}

// groupLine draws aggSource at scroll col and returns the group row's text.
func groupLine(t *testing.T, scroll int) string {
	t.Helper()
	g := NewDataGrid()
	g.SetBounds(0, 0, 60, 8)
	g.SetSource([]string{"name", "n", "c", "d"}, aggSource())
	g.scrollCol = scroll
	s := tuikittest.NewScreen(60, 8)
	g.Draw(s)
	return strings.Split(s.Snapshot(), "\n")[2]
}

// The label spills across the empty cells and stops at the first non-empty
// one, clipped with "…"; that cell draws in its column, after a separator.
// Columns are 6, 6, 6 and 10 wide, so column d starts at x 18.
func TestDataGridGroupLabelSpillsToTheFirstNonEmptyCell(t *testing.T) {
	line := groupLine(t, 0)
	if want := " ▾ name: sql_bat…| SUM 1500|"; !strings.HasPrefix(line, want) {
		t.Errorf("group row %q, want it to start %q", line, want)
	}
	if strings.Count(line, "|") != 2 {
		t.Errorf("group row %q: want separators only around the aggregate cell", line)
	}
}

// Scrolled, the label stays at the left edge and the aggregate moves with its
// column; scrolled so its column comes first, the label has no room left.
func TestDataGridGroupCellsScrollAndTheLabelDoesNot(t *testing.T) {
	line := groupLine(t, 1)
	if !strings.HasPrefix(line, " ▾ name: s…| SUM 1500|") {
		t.Errorf("scrolled one column: %q", line)
	}
	line = groupLine(t, 3)
	if !strings.HasPrefix(line, " SUM 1500|") {
		t.Errorf("scrolled to the aggregate's column: %q", line)
	}
}

// A group row's cells beside the label are sampled for widths like any
// cell; the label still is not.
func TestDataGridGroupCellsAreSampledButNotTheLabel(t *testing.T) {
	g := newTestDataGrid()
	g.SetSource([]string{"name", "n", "c", "d"}, aggSource())
	if w := g.ColumnWidth(0); w != 6 {
		t.Errorf("column 0 is %d wide, want 6 (the label must not count)", w)
	}
	if w := g.ColumnWidth(3); w != len("SUM 1500")+2 {
		t.Errorf("column 3 is %d wide, want %d (the aggregate cell counts)", w, len("SUM 1500")+2)
	}
}

// A cell holding line breaks or a tab draws them as spaces, and is sized for
// them (T67): CR, LF and TAB measure nothing, so the words ran together.
func TestDataGridDrawsLineBreaksInACellAsSpaces(t *testing.T) {
	g := NewDataGrid()
	g.SetBounds(0, 0, 60, 6)
	g.SetData([]string{"v"}, [][]string{{"line1\r\nline2\tend"}})
	s := tuikittest.NewScreen(60, 6)
	g.Draw(s)
	if !strings.Contains(s.Snapshot(), "line1 line2 end") {
		t.Errorf("grid drew:\n%s\nwant the cell as %q", s.Snapshot(), "line1 line2 end")
	}
}

// SetFrameEdges drops the bars a frame's border replaces: the leading one on
// a framed left, and on a framed right the closing bar the last column's
// width puts on the grid's edge — in the header, its junction, data and group
// rows alike — and shades the scrollbar track. A bar short of the edge, and
// every one between columns, still draws.
func TestDataGridFrameEdgesDropOnlyTheBarsOnTheFrame(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	theme.SetPalette(theme.Default)
	rows := [][]string{{"group", "", ""}, {"a", "1", "2"}}
	for range 20 {
		rows = append(rows, []string{"r", "1", "2"})
	}
	g := NewDataGrid()
	g.SetBounds(0, 0, 30, 8)
	g.SetLeadingSeparator(true)
	g.SetFillLastColumn(true)
	g.SetSource([]string{"Name", "Count", "Total"}, kindSource{
		rows:  rows,
		kinds: append([]RowKind{RowGroup}, make([]RowKind, 21)...),
	})
	g.SetFrameEdges(true, true)
	s := tuikittest.NewScreen(30, 8)
	g.Draw(s)
	inner := g.ColumnWidth(0) - 1 // Name's closing bar
	for _, y := range []int{0, 2, 3} {
		if got, _, _ := s.Get(0, y); got != " " {
			t.Errorf("row %d: leading bar %q drawn against a framed left", y, got)
		}
		if got, _, _ := s.Get(inner, y); y != 2 && got != "|" { // row 2's label spills
			t.Errorf("row %d: bar between columns = %q, want |", y, got)
		}
	}
	if got, _, _ := s.Get(0, 1); got != "─" {
		t.Errorf("header line's left end = %q, want a plain ─ for the frame to join", got)
	}
	if got, _, _ := s.Get(29, 1); got != "─" {
		t.Errorf("header line's right end = %q, want a plain ─", got)
	}
	if got, _, _ := s.Get(29, 0); got != " " {
		t.Errorf("header's closing bar %q drawn against a framed right", got)
	}
	if got, _, _ := s.Get(29, 6); got != "░" && got != "█" {
		t.Errorf("scrollbar track against a framed right = %q, want shaded", got)
	}

	g.SetFrameEdges(true, false)
	g.Draw(s)
	if got, _, _ := s.Get(29, 0); got != "|" {
		t.Errorf("unframed right lost its closing bar: %q", got)
	}
}

// SetFrameBottom shades the horizontal scrollbar's track, drawn on the status
// row: a ─ there sat directly above the frame's bottom (or a splitter bar)
// and read as a second line.
func TestDataGridFrameBottomShadesTheHorizontalTrack(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	theme.SetPalette(theme.Default)
	cols := make([]string, 12)
	row := make([]string, 12)
	for i := range cols {
		cols[i], row[i] = fmt.Sprintf("Column%02d", i), "value"
	}
	g := NewDataGrid()
	g.SetBounds(0, 0, 40, 6)
	g.SetData(cols, [][]string{row})
	x, y, w, _, _, _, ok := g.hScrollbar()
	if !ok {
		t.Fatal("no horizontal scrollbar: test geometry drifted")
	}
	for _, tc := range []struct {
		bottom bool
		want   string
	}{{false, "─"}, {true, "░"}} {
		g.SetFrameBottom(tc.bottom)
		s := tuikittest.NewScreen(40, 6)
		g.Draw(s)
		// Scrolled to the left, so the track's right end is clear of the thumb.
		if got, _, _ := s.Get(x+w-1, y); got != tc.want {
			t.Errorf("bottom=%v: horizontal track = %q, want %q", tc.bottom, got, tc.want)
		}
	}
}
