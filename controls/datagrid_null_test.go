package controls

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

// nullRows is a source whose cells all read "NULL" but only some are one.
type nullRows struct {
	rows  [][]string
	nulls map[[2]int]bool
}

func (s nullRows) Len() int                 { return len(s.rows) }
func (s nullRows) Row(i int) []string       { return s.rows[i] }
func (s nullRows) IsNull(row, col int) bool { return s.nulls[[2]int{row, col}] }

// cellDimmed reports whether column col's text in data row row (no scroll, no
// gutter) is drawn in the dim colour.
func cellDimmed(s tcell.Screen, g *DataGrid, row, col int) bool {
	x := 1
	for i := range col {
		x += g.colWidths[i]
	}
	_, st, _ := s.Get(x, 2+row)
	return st.GetForeground() == theme.Active().TextDim
}

// TestGridDimsOnlyCellsTheSourceMarksNull. The grid used to dim any cell
// whose text was "NULL", so the string 'NULL' looked like a SQL NULL. Now
// only a NullSource's mark counts, in an ordinary row and under a cell
// selection alike, and a source without the capability has no NULLs.
func TestGridDimsOnlyCellsTheSourceMarksNull(t *testing.T) {
	src := nullRows{
		rows:  [][]string{{"NULL", "NULL"}, {"NULL", "NULL"}},
		nulls: map[[2]int]bool{{0, 0}: true, {1, 1}: true},
	}
	for _, cursor := range []bool{false, true} {
		s := tuikittest.NewMockScreen(t, 40, 10)
		g := newTestDataGrid()
		g.SetSource([]string{"a", "b"}, src)
		g.SetCellCursor(cursor)
		if cursor {
			g.SetSelectedCell(1, 0)
			g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModShift))
		}
		g.Draw(s)
		for r := range 2 {
			for c := range 2 {
				if got, want := cellDimmed(s, g, r, c), src.nulls[[2]int{r, c}]; got != want {
					t.Errorf("cellCursor %v, cell (%d,%d): dimmed = %v, want %v", cursor, r, c, got, want)
				}
			}
		}
	}

	s := tuikittest.NewMockScreen(t, 40, 10)
	g := newTestDataGrid()
	g.SetData([]string{"a"}, [][]string{{"NULL"}})
	g.Draw(s)
	if cellDimmed(s, g, 0, 0) {
		t.Error(`a plain source's "NULL" text is dimmed as a SQL NULL`)
	}
}

// Under GridSelectionKeepsText (Classic) a selected row's number and NULL
// cells keep the selection's text; other palettes dim them as before.
func TestGridSelectionKeepsTextFollowsThePalette(t *testing.T) {
	defer theme.SetPalette(theme.Default)
	for _, p := range []theme.Palette{theme.Default, theme.Classic} {
		theme.SetPalette(p)
		s := tuikittest.NewMockScreen(t, 40, 10)
		g := newTestDataGrid()
		g.SetData([]string{"a"}, [][]string{{"x"}, {"y"}})
		g.SetRowNumbers(true)
		g.SetSelectedRow(0)
		g.Draw(s)
		want := theme.StyleGridRowNumber(theme.StyleGridSelected()).GetForeground()
		if p.GridSelectionKeepsText {
			want = theme.StyleGridSelected().GetForeground()
		}
		if _, st, _ := s.Get(0, 2); st.GetForeground() != want {
			t.Errorf("keeps=%t: selected row number foreground = %v, want %v", p.GridSelectionKeepsText, st.GetForeground(), want)
		}
		src := nullRows{rows: [][]string{{"NULL"}}, nulls: map[[2]int]bool{{0, 0}: true}}
		g.SetSource([]string{"a"}, src)
		g.SetSelectedRow(0)
		g.Draw(s)
		if got := cellDimmed(s, g, 0, 0); got == p.GridSelectionKeepsText {
			t.Errorf("keeps=%t: selected NULL dimmed = %v", p.GridSelectionKeepsText, got)
		}
	}
}

// GridNullBg/GridNullText (Classic: SSMS's black NULL on pale yellow) colour
// an unselected NULL cell; a selected one keeps the selection, and a palette
// pinning ColorDefault keeps TextDim on the row's ground.
func TestGridNullCellFollowsItsRoles(t *testing.T) {
	defer theme.SetPalette(theme.Default)
	src := nullRows{rows: [][]string{{"NULL"}, {"NULL"}}, nulls: map[[2]int]bool{{0, 0}: true, {1, 0}: true}}
	for _, p := range []theme.Palette{theme.Default, theme.Classic} {
		theme.SetPalette(p)
		s := tuikittest.NewScreen(40, 10)
		g := newTestDataGrid()
		g.SetSource([]string{"a"}, src)
		g.Focus(true)
		g.SetSelectedRow(1)
		g.Draw(s)
		want := theme.StyleGridRow().Foreground(p.TextDim)
		if p.GridNullBg != tcell.ColorDefault {
			want = theme.On(p.GridNullBg, p.GridNullText)
		}
		if got := s.StyleAt(2, 2); got.GetForeground() != want.GetForeground() || got.GetBackground() != want.GetBackground() {
			t.Errorf("%v: unselected NULL %v, want %v", p.GridNullBg, got, want)
		}
		if got := s.StyleAt(2, 3); got.GetBackground() != theme.StyleGridSelected().GetBackground() {
			t.Errorf("%v: selected NULL ground %v, want the selection's", p.GridNullBg, got.GetBackground())
		}
	}
}

// GridHeaderRule colours the rule under the header apart from the header's
// column bars, and GridSelectionKeepsGridlines (Classic) keeps a selected
// cell's bar in gridline style instead of the selection ground.
func TestGridClassicHeaderRuleAndSelectionGridlines(t *testing.T) {
	defer theme.SetPalette(theme.Default)
	for _, p := range []theme.Palette{theme.Default, theme.Classic} {
		theme.SetPalette(p)
		s := tuikittest.NewScreen(40, 10)
		g := newTestDataGrid()
		g.SetData([]string{"a", "b"}, [][]string{{"x", "y"}, {"x", "y"}})
		g.Focus(true)
		g.SetCellCursor(true)
		g.SetSelectedCell(0, 0)
		g.Draw(s)
		if st := s.StyleAt(1, 1); st != theme.StyleGridHeaderRule() {
			t.Errorf("keeps=%t: header rule style %v, want %v", p.GridSelectionKeepsGridlines, st, theme.StyleGridHeaderRule())
		}
		bar := g.colWidths[0] - 1
		selected := s.StyleAt(bar, 2)
		plain := s.StyleAt(bar, 3)
		if (selected == plain) != p.GridSelectionKeepsGridlines {
			t.Errorf("keeps=%t: selected cell bar %v, plain row bar %v\n%s", p.GridSelectionKeepsGridlines, selected, plain, s.Snapshot())
		}
	}
	if theme.Classic.GridHeaderRule == theme.StyleGridHeaderBorder().GetForeground() {
		t.Error("Classic's header rule should differ from its column bars")
	}
}

// TestShowValueOfANullSkipsTheHost. A NULL has no value for OnShowValue to
// open (an xml column's NULL went to a new XML tab before the host matched
// the text); the built-in popup shows it. A 'NULL' string still goes to the
// host.
func TestShowValueOfANullSkipsTheHost(t *testing.T) {
	g := newTestDataGrid()
	g.SetSource([]string{"x"}, nullRows{
		rows:  [][]string{{"NULL"}, {"NULL"}},
		nulls: map[[2]int]bool{{0, 0}: true},
	})
	g.SetCellCursor(true)
	called := false
	g.OnShowValue = func(int, string, string) bool { called = true; return true }

	g.openViewer()
	if called {
		t.Error("OnShowValue was offered a NULL")
	}
	if !g.viewer.open || g.viewer.Text() != "NULL" {
		t.Errorf("popup open %v, text %q; want the NULL in the built-in popup", g.viewer.open, g.viewer.Text())
	}

	g.viewer.Close()
	g.SetSelectedCell(1, 0)
	g.openViewer()
	if !called {
		t.Error("OnShowValue was not offered the string 'NULL'")
	}
}
