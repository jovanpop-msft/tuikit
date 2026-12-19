package controls

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestPermutedSourceKeepsPrefixesAndRawSelection(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	theme.SetPalette(theme.Default)
	for _, pointer := range []bool{false, true} {
		t.Run(fmt.Sprint(pointer), func(t *testing.T) {
			src := &prefixedGridRows{
				SliceRowSource: SliceRowSource{{"FolderLong", "42"}, {"file", "7"}},
				prefix:         "/",
			}
			g := newTestDataGrid()
			g.SetCellCursor(true)
			cols := []string{"Name", "Count"}
			g.SetSource(cols, src)
			width := g.ColumnWidth(0)
			perm := []int{1, 0}
			p := PermutedSource{Src: src, Perm: perm}
			var reordered RowSource = p
			if pointer {
				reordered = &p
			}
			g.SetSourceReordered(cols, reordered, nil, perm)
			s := tuikittest.NewScreen(40, 10)
			g.Draw(s)
			if g.ColumnWidth(0) != width ||
				screenRow(s, 3, 0, width) != " /FolderLong|" {
				t.Fatal("sorting lost the prefix or shrank its column")
			}
			if g.SelectedRow() != 1 || g.SelectedCellsText() != "FolderLong" {
				t.Fatal("sorting changed the raw selected object or copied its prefix")
			}
		})
	}
}

// headerText reads the grid's header row off the screen.
func headerText(s tcell.Screen, w int) string {
	var b strings.Builder
	for x := range w {
		str, _, _ := s.Get(x, 0)
		b.WriteString(str)
	}
	return b.String()
}

// A press on a header cell fires OnHeaderClick once for that column, however
// many Button1 resends tcell sends while it is held, and again only after a
// release.
func TestDataGridHeaderClickFiresOncePerPress(t *testing.T) {
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.SetData([]string{"Name", "Rows"}, [][]string{{"a", "1"}, {"b", "2"}})
	var clicks []int
	g.OnHeaderClick = func(col int) { clicks = append(clicks, col) }

	x := g.ColumnWidth(0) + 1 // inside column 1, clear of its separator
	for range 3 {
		g.HandleMouse(tcell.NewEventMouse(x, 0, tcell.Button1, tcell.ModNone))
	}

	if len(clicks) != 1 || clicks[0] != 1 {
		t.Fatalf("clicks = %v after one held press, want [1]", clicks)
	}
	// A drag off the header onto the rows stays the header's.
	g.HandleMouse(tcell.NewEventMouse(1, 3, tcell.Button1, tcell.ModNone))
	if r, _ := g.SelectedCell(); r != 0 {
		t.Errorf("a drag from the header moved the cursor to row %d", r)
	}
	g.HandleMouse(tcell.NewEventMouse(1, 3, tcell.ButtonNone, tcell.ModNone))
	g.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, tcell.ModNone))
	if len(clicks) != 2 || clicks[1] != 0 {
		t.Fatalf("clicks = %v after a second press on column 0, want [1 0]", clicks)
	}
}

func TestDataGridHeaderClicksRequirePaintedHeader(t *testing.T) {
	for _, height := range []int{1, 2, 3, 4} {
		for _, custom := range []bool{false, true} {
			t.Run(fmt.Sprintf("height=%d/custom=%v", height, custom), func(t *testing.T) {
				g := newTestDataGrid()
				g.SetView(GridData{Columns: []string{"Name"}, Rows: SliceRowSource{{"b"}, {"a"}}, Sortable: true})
				g.SetBounds(0, 0, 40, height)
				clicks := 0
				if custom {
					g.OnHeaderClick = func(int) { clicks++ }
				}
				screen := tuikittest.NewScreen(40, 10)
				g.Draw(screen)
				painted := strings.Contains(headerText(screen, 40), "Name")
				if painted != (height >= 3) {
					t.Fatal("fixture did not paint the expected header")
				}
				g.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, 0))
				if got := clicks > 0 || g.Sort().Column != ""; got != painted {
					t.Fatalf("header action=%v, painted=%v", got, painted)
				}
				if !painted {
					g.SetBounds(0, 0, 40, 10)
					g.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, 0))
					if clicks != 0 || g.Sort().Column != "" {
						t.Fatal("held invisible press acted after growing the grid")
					}
					g.HandleMouse(tcell.NewEventMouse(1, 0, tcell.ButtonNone, 0))
					g.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, 0))
					if clicks == 0 && g.Sort().Column == "" {
						t.Fatal("first fresh header click after growing was lost")
					}
				}
			})
		}
	}
}

// The separator resizes, and a drag begun on a data cell is a selection: neither
// is a header click.
func TestDataGridHeaderClickSkipsSeparatorAndCellDrags(t *testing.T) {
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.SetData([]string{"Name", "Rows"}, [][]string{{"a", "1"}, {"b", "2"}})
	fired := false
	g.OnHeaderClick = func(int) { fired = true }

	sep := g.ColumnWidth(0) - 1
	g.HandleMouse(tcell.NewEventMouse(sep, 0, tcell.Button1, tcell.ModNone))
	g.HandleMouse(tcell.NewEventMouse(sep, 0, tcell.ButtonNone, tcell.ModNone))
	if fired {
		t.Error("a press on the column separator fired OnHeaderClick")
	}
	g.HandleMouse(tcell.NewEventMouse(1, 2, tcell.Button1, tcell.ModNone))
	g.HandleMouse(tcell.NewEventMouse(1, 0, tcell.Button1, tcell.ModNone))
	if fired {
		t.Error("a drag from a data cell onto the header fired OnHeaderClick")
	}
}

// The indicator is drawn after the sorted column's label, widens the column to
// fit, is cleared by SetData (a new column set) and kept by
// SetDataPreservingView.
func TestDataGridSortIndicator(t *testing.T) {
	s := tuikittest.NewMockScreen(t, 40, 10)
	g := newTestDataGrid()
	g.SetData([]string{"Name", "Row Count"}, [][]string{{"a", "1"}})
	before := g.ColumnWidth(1)

	g.SetSortIndicator(1, true)
	g.Draw(s)
	if h := headerText(s, 40); !strings.Contains(h, "Row Count"+sortDescGlyph) {
		t.Errorf("header = %q, want the descending arrow after Row Count", h)
	}
	if got, want := g.ColumnWidth(1), before+core.DisplayWidth(sortDescGlyph); got != want {
		t.Errorf("sorted column width = %d, want %d (label plus arrow)", got, want)
	}

	g.SetDataPreservingView([]string{"Name", "Row Count"}, [][]string{{"b", "2"}})
	if col, desc := g.SortIndicator(); col != 1 || !desc {
		t.Errorf("SetDataPreservingView left indicator (%d, %v), want (1, true)", col, desc)
	}
	g.SetData([]string{"Property", "Value"}, nil)
	if col, _ := g.SortIndicator(); col != -1 {
		t.Errorf("SetData left the indicator on column %d of a new column set", col)
	}
	g.Draw(s)
	if h := headerText(s, 40); strings.ContainsAny(h, "▲▼") {
		t.Errorf("header = %q after SetData, want no arrow", h)
	}
}

// permTestRows carries NULL, marked-row and cell-decoration metadata by source index.
type permTestRows struct {
	rows       [][]string
	null       map[[2]int]bool
	marked     map[int]bool
	emphasis   map[[2]int]bool
	foreground map[[2]int]tcell.Color
}

func (s permTestRows) Len() int                 { return len(s.rows) }
func (s permTestRows) Row(i int) []string       { return s.rows[i] }
func (s permTestRows) IsNull(row, col int) bool { return s.null[[2]int{row, col}] }
func (s permTestRows) RowKind(i int) RowKind {
	if s.marked[i] {
		return RowMarked
	}
	return RowNormal
}

func (s permTestRows) CellEmphasis(row, col int) bool { return s.emphasis[[2]int{row, col}] }

func (s permTestRows) CellForeground(row, col int) tcell.Color {
	return s.foreground[[2]int{row, col}]
}

// PermutedSource reads each shown row, its NULLs and its kind from the
// underlying row Perm names, not from the shown index.
func TestPermutedSourcePassesCapabilitiesThrough(t *testing.T) {
	src := permTestRows{
		rows:       [][]string{{"a"}, {"NULL"}, {"c"}},
		null:       map[[2]int]bool{{1, 0}: true},
		marked:     map[int]bool{2: true},
		emphasis:   map[[2]int]bool{{0, 0}: true},
		foreground: map[[2]int]tcell.Color{{0, 0}: tcell.NewRGBColor(180, 190, 200)},
	}
	p := PermutedSource{Src: src, Perm: []int{2, 1, 0}}
	if p.Len() != 3 || p.Row(0)[0] != "c" || p.Row(2)[0] != "a" {
		t.Fatalf("rows = %v %v %v, want c NULL a", p.Row(0), p.Row(1), p.Row(2))
	}
	if !p.IsNull(1, 0) || p.IsNull(0, 0) {
		t.Errorf("IsNull(1,0)=%v IsNull(0,0)=%v, want true false", p.IsNull(1, 0), p.IsNull(0, 0))
	}
	if p.RowKind(0) != RowMarked || p.RowKind(2) != RowNormal {
		t.Errorf("RowKind(0)=%v RowKind(2)=%v, want marked normal", p.RowKind(0), p.RowKind(2))
	}
	if !p.CellEmphasis(2, 0) || p.CellEmphasis(0, 0) {
		t.Fatal("emphasis followed the shown index rather than the source row")
	}
	if p.CellForeground(2, 0) != src.foreground[[2]int{0, 0}] ||
		p.CellForeground(0, 0) != tcell.ColorDefault {
		t.Fatal("foreground followed the shown index rather than the source row")
	}
	// A plain source retains the legacy defaults.
	plain := PermutedSource{Src: SliceRowSource{{"x"}}, Perm: []int{0}}
	if plain.IsNull(0, 0) || plain.RowKind(0) != RowNormal || plain.CellEmphasis(0, 0) || plain.CellPrefix(0, 0) != "" ||
		plain.CellForeground(0, 0) != tcell.ColorDefault {
		t.Error("a plain source's permuted view added cell decoration")
	}
}

// SetSourceReordered keeps the cursor on the row it was on, through the old
// order and into the new, keeps its column, and keeps the indicator; a row
// missing from the new order leaves the cursor on its index.
func TestSetSourceReorderedFollowsTheRow(t *testing.T) {
	base := SliceRowSource{{"a", "1"}, {"b", "2"}, {"c", "3"}, {"d", "4"}}
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.SetSource([]string{"N", "V"}, base)
	g.SetSelectedCell(1, 1) // "b", unsorted

	desc := []int{3, 2, 1, 0}
	g.SetSourceReordered([]string{"N", "V"}, PermutedSource{Src: base, Perm: desc}, nil, desc)
	g.SetSortIndicator(0, true)
	if row, col := g.SelectedCell(); row != 2 || col != 1 {
		t.Fatalf("cursor = (%d,%d) after the first sort, want (2,1) on b", row, col)
	}

	asc := []int{0, 1, 2, 3}
	g.SetSourceReordered([]string{"N", "V"}, PermutedSource{Src: base, Perm: asc}, desc, asc)
	if row, _ := g.SelectedCell(); row != 1 {
		t.Fatalf("cursor row = %d after reversing, want 1 on b", row)
	}
	if col, d := g.SortIndicator(); col != 0 || !d {
		t.Errorf("indicator = (%d,%v), want the old one kept until the host sets it", col, d)
	}

	// The cursor's row gone from the new order: the cursor stays on its index.
	g.SetSelectedCell(3, 0)
	short := []int{0, 1, 2}
	g.SetSourceReordered([]string{"N", "V"}, PermutedSource{Src: base, Perm: short}, asc, short)
	if row, _ := g.SelectedCell(); row != 2 {
		t.Errorf("cursor row = %d after its row left, want 2 (index 3 clamped)", row)
	}
}

// markForReorder Ctrl+clicks rows of g the way a mouse does: the mark, then
// the cursor on the clicked row.
func markForReorder(g *DataGrid, rows ...int) {
	for _, r := range rows {
		g.markRow(r)
		g.selRow, g.selAnchorRow = r, r
	}
}

// SetSourceReordered carries Ctrl+click marks to their rows' new indexes,
// through an unsorted (nil) and a sorted old order, and drops a marked row the
// new order no longer holds. A re-sort used to clear them, so Copy took only
// the cursor row.
func TestSetSourceReorderedKeepsMarks(t *testing.T) {
	base := SliceRowSource{{"c"}, {"a"}, {"d"}, {"b"}}
	g := newTestDataGrid()
	g.SetSource([]string{"N"}, base)
	g.SetSelectedCell(0, 0) // c
	markForReorder(g, 1, 3) // a, b
	if got := g.SelectedRows(); !slices.Equal(got, []int{0, 1, 3}) {
		t.Fatalf("marked before = %v, want [0 1 3]", got)
	}

	asc := []int{1, 3, 0, 2} // a b c d
	g.SetSourceReordered([]string{"N"}, PermutedSource{Src: base, Perm: asc}, nil, asc)
	if got := g.SelectedRows(); !slices.Equal(got, []int{0, 1, 2}) {
		t.Fatalf("marked after the first sort = %v, want [0 1 2] (a b c)", got)
	}

	desc := []int{2, 0, 3, 1} // d c b a
	g.SetSourceReordered([]string{"N"}, PermutedSource{Src: base, Perm: desc}, asc, desc)
	if got := g.SelectedRows(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("marked after re-sorting = %v, want [1 2 3] (c b a)", got)
	}

	// b (underlying 3) leaves the new order: c and a stay marked.
	short := []int{2, 0, 1} // d c a
	g.SetSourceReordered([]string{"N"}, PermutedSource{Src: base, Perm: short}, desc, short)
	if got := g.SelectedRows(); !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("marked after b left = %v, want [1 2] (c a)", got)
	}

	// Every marked row gone: no marks, the cursor row is the selection again.
	g.SetSelectedCell(0, 0)
	markForReorder(g, 0) // unmark the cursor row d ...
	markForReorder(g, 2) // ... and mark a
	only := []int{2}     // d
	g.SetSourceReordered([]string{"N"}, PermutedSource{Src: base, Perm: only}, short, only)
	if g.marking || g.SelectedRowCount() != 1 {
		t.Errorf("marking=%v count=%d with every marked row gone, want no marks and the cursor row", g.marking, g.SelectedRowCount())
	}
}

// A nil newPerm is the identity over the new rows, as a nil oldPerm is over the
// old: clearing a sort by passing nil keeps the cursor's row and the marks
// (plain and all-rows run). It used to read as an empty order and drop both.
func TestSetSourceReorderedNilNewPermIsTheIdentity(t *testing.T) {
	base := SliceRowSource{{"c"}, {"a"}, {"d"}, {"b"}}
	asc := []int{1, 3, 0, 2} // a b c d
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.SetSource([]string{"N"}, PermutedSource{Src: base, Perm: asc})
	g.SetSelectedCell(2, 0) // c
	markForReorder(g, 0, 3) // a, d; the cursor ends on d
	g.SetSourceReordered([]string{"N"}, base, asc, nil)
	if row, _ := g.SelectedCell(); row != 2 {
		t.Errorf("cursor row = %d after clearing the sort, want 2 (d)", row)
	}
	if got := g.SelectedRows(); !slices.Equal(got, []int{0, 1, 2}) {
		t.Errorf("marked after clearing the sort = %v, want [0 1 2] (c a d)", got)
	}

	// An all-rows run with one row unpicked.
	g.SetSource([]string{"N"}, PermutedSource{Src: base, Perm: asc})
	g.selAnchorRow, g.selRow, g.blockSelecting = 0, 3, true
	markForReorder(g, 1) // unpick b
	g.SetSourceReordered([]string{"N"}, base, asc, nil)
	if got := g.SelectedRows(); !slices.Equal(got, []int{0, 1, 2}) {
		t.Errorf("run marked after clearing the sort = %v, want [0 1 2] (c a d)", got)
	}
}

// SortMenuItems offers both directions, greys the one in force, and applies
// the one picked.
func TestSortMenuItems(t *testing.T) {
	curDesc := false
	var got []bool
	items := SortMenuItems(func(desc bool) bool { return desc == curDesc }, func(desc bool) { got = append(got, desc) })
	if len(items) != 2 || items[0].Label != Strings.SortAscending || items[1].Label != Strings.SortDescending {
		t.Fatalf("items = %+v, want Sort Ascending, Sort Descending", items)
	}
	if items[0].Enabled() || !items[1].Enabled() {
		t.Errorf("enabled = %v %v while ascending, want false true", items[0].Enabled(), items[1].Enabled())
	}
	items[1].Action()
	if len(got) != 1 || !got[0] {
		t.Errorf("sort calls = %v, want [true]", got)
	}
}

// A base run covering every row (Ctrl+A, then Ctrl+clicks unpicking some) is
// carried across a sort as a run: the unpicked rows stay unpicked at their new
// indexes, a row the new order adds is not marked, a row it drops is gone, and
// unpicking the last row leaves no marks.
func TestSetSourceReorderedKeepsAnAllRowsRun(t *testing.T) {
	base := SliceRowSource{{"c"}, {"a"}, {"d"}, {"b"}, {"e"}}
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.SetSource([]string{"N"}, PermutedSource{Src: base, Perm: []int{0, 1, 2, 3}}) // c a d b
	g.selAnchorRow, g.selRow, g.blockSelecting = 0, 3, true
	markForReorder(g, 1) // unpick a
	if got := g.SelectedRows(); !slices.Equal(got, []int{0, 2, 3}) {
		t.Fatalf("marked before = %v, want [0 2 3] (c d b)", got)
	}
	old := []int{0, 1, 2, 3}

	asc := []int{1, 3, 0, 2} // a b c d
	g.SetSourceReordered([]string{"N"}, PermutedSource{Src: base, Perm: asc}, old, asc)
	if got := g.SelectedRows(); !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("marked after sorting = %v, want [1 2 3] (b c d)", got)
	}

	// e (underlying 4) joins, d (2) leaves: e is not marked.
	grown := []int{4, 3, 1, 0} // e b a c
	g.SetSourceReordered([]string{"N"}, PermutedSource{Src: base, Perm: grown}, asc, grown)
	if got := g.SelectedRows(); !slices.Equal(got, []int{1, 3}) {
		t.Fatalf("marked after e joined and d left = %v, want [1 3] (b c)", got)
	}

	// An unsorted (nil) old order: rows past the ones shown are new.
	g.SetSource([]string{"N"}, base[:2]) // c a
	g.selAnchorRow, g.selRow, g.blockSelecting = 0, 1, true
	markForReorder(g, 0)   // unpick c
	wide := []int{4, 1, 0} // e a c
	g.SetSourceReordered([]string{"N"}, PermutedSource{Src: base, Perm: wide}, nil, wide)
	if got := g.SelectedRows(); !slices.Equal(got, []int{1}) {
		t.Fatalf("marked from an unsorted order = %v, want [1] (a)", got)
	}

	// Every row unpicked: no marks, the cursor row is the selection again.
	markForReorder(g, 1) // unpick a
	g.SetSourceReordered([]string{"N"}, PermutedSource{Src: base, Perm: wide}, wide, wide)
	if g.marking || g.SelectedRowCount() != 1 {
		t.Errorf("marking=%v count=%d with every row unpicked, want no marks and the cursor row", g.marking, g.SelectedRowCount())
	}
}
