package controls

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func parentPalette(t *testing.T, p theme.Palette) {
	t.Helper()
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	theme.SetPalette(p)
}

func TestFocusParentPreservesCursorAndDoesNotActivate(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.SetData([]string{"Name", "Value"}, [][]string{{"one", "a"}, {"two", "b"}, {"three", "c"}})
	g.SetSelectedCell(2, 1)
	calls := 0
	g.OnParentClick = func() { calls++ }
	if !g.FocusParent() || !g.parentRowFocused() || calls != 0 {
		t.Fatal("semantic focus activated the parent or failed to focus its chrome")
	}
	if row, col := g.CursorCell(); row != 2 || col != 1 {
		t.Fatal("parent focus moved the remembered data cursor")
	}
	g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if calls != 1 {
		t.Fatal("Enter did not activate the focused parent")
	}
	g.SetBounds(0, 0, 40, 2)
	if g.FocusParent() {
		t.Fatal("invisible parent chrome accepted focus")
	}
}

func parentMouse(g *DataGrid, x, y int, buttons tcell.ButtonMask) bool {
	return g.HandleMouse(tcell.NewEventMouse(x, y, buttons, tcell.ModNone))
}

func parentDoubleClick(g *DataGrid, x, y int) {
	for range 2 {
		parentMouse(g, x, y, tcell.Button1)
		parentMouse(g, x, y, tcell.ButtonNone)
	}
}

func TestParentRowShapesAndPaletteIsolation(t *testing.T) {
	for name, p := range map[string]theme.Palette{
		"Dark": theme.Default, "Light": theme.Light, "MC": theme.MC, "Retro": theme.MCRetro,
		"Classic": theme.Classic, "Norton": theme.Norton,
	} {
		t.Run(name, func(t *testing.T) {
			parentPalette(t, p)
			for _, cols := range [][]string{nil, {"N"}, {"Property", "Value"}, {"N", "T", "Null", "Collation"}} {
				g := newTestDataGrid()
				calls := 0
				g.OnParentClick = func() { calls++ }
				g.SetData(cols, nil)
				s := tuikittest.NewScreen(40, 10)
				g.Draw(s)
				line := screenRow(s, 1, 0, 40)
				shown := p.GridShowParentRow && len(cols) > 0
				if shown {
					if !strings.HasPrefix(line, " /..") || (len(cols) > 1 && !strings.Contains(line, "UP--DIR")) {
						t.Fatalf("columns %v: parent row %q", cols, line)
					}
					if len(cols) == 1 && strings.Contains(line, "UP--DIR") {
						t.Fatalf("single-column parent row %q", line)
					}
				} else if strings.Contains(line, "..") || strings.Contains(line, "UP--DIR") {
					t.Fatalf("unexpected parent row: %q", line)
				}
				parentMouse(g, 1, 1, tcell.Button1)
				parentMouse(g, 1, 1, tcell.ButtonNone)
				if calls != 0 {
					t.Fatal("single click navigated")
				}
				parentMouse(g, 1, 1, tcell.Button1)
				parentMouse(g, 1, 1, tcell.ButtonNone)
				if calls != boolCount(shown) || g.rows.Len() != 0 {
					t.Fatalf("calls/rows = %d/%d, shown=%v", calls, g.rows.Len(), shown)
				}
			}
			g := newTestDataGrid()
			g.SetData([]string{"Name", "Type"}, nil)
			s := tuikittest.NewScreen(40, 10)
			g.Draw(s)
			if strings.Contains(screenRow(s, 1, 0, 40), "..") {
				t.Fatal("grid without callback displays parent row")
			}
		})
	}
}

func boolCount(v bool) int {
	if v {
		return 1
	}
	return 0
}

func TestParentRowWidthLiveAndRawData(t *testing.T) {
	p := theme.Default
	p.GridShowParentRow = true
	parentPalette(t, p)
	g := newTestDataGrid()
	g.OnParentClick = func() {}
	src := &countingRowSource{RowSource: SliceRowSource{{"A", "7", ""}, {"B", "9", ""}}}
	g.SetSource([]string{"N", "T", "X"}, src)
	g.SetColumnAlignments([]ColumnAlign{AlignRight, AlignRight, AlignRight})
	g.SetSelectedCell(1, 0)
	s := tuikittest.NewScreen(40, 10)
	g.Draw(s)
	if g.ColumnWidth(1) != 9 || !strings.Contains(screenRow(s, 1, 0, 40), "UP--DIR") {
		t.Fatalf("parent minimum missing: width=%d", g.ColumnWidth(1))
	}
	if got := g.allRowsText(true); got != "N\tT\tX\nA\t7\t\nB\t9\t" {
		t.Fatalf("navigation leaked into data: %q", got)
	}
	g.SetColumnWidth(1, 4)
	g.Draw(s)
	if g.ColumnWidth(1) != 4 {
		t.Fatal("parent row ignored user width")
	}
	g.SetColumnWidth(1, 0)
	src.calls = 0
	p.GridShowParentRow = false
	theme.SetPalette(p)
	g.HandleKey(tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModNone))
	if g.ColumnWidth(1) != 6 || src.calls != 0 {
		t.Fatalf("live opt-out width/reads=%d/%d", g.ColumnWidth(1), src.calls)
	}
	p.GridShowParentRow = true
	theme.SetPalette(p)
	// Input before Draw must use the new column boundary.
	parentMouse(g, 7, 0, tcell.Button1)
	parentMouse(g, 7, 0, tcell.ButtonNone)
	if g.ColumnWidth(1) != 9 {
		t.Fatal("input kept stale parent widths")
	}
	g.SetMaxCellWidth(6)
	g.Draw(s)
	if g.ColumnWidth(1) != 6 {
		t.Fatal("parent minimum bypassed max width")
	}
}

func TestParentPressSurvivesSourceResetAndRootNoop(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.SetData([]string{"N", "T"}, [][]string{{"A", "B"}})
	calls := 0
	g.OnParentClick = func() {
		calls++
		g.SetData([]string{"Property", "Value"}, [][]string{{"Name", "parent"}})
	}
	parentMouse(g, 1, 1, tcell.Button1)
	parentMouse(g, 1, 1, tcell.Button1)
	if calls != 0 {
		t.Fatal("held first click navigated")
	}
	parentMouse(g, 1, 1, tcell.ButtonNone)
	parentMouse(g, 1, 1, tcell.Button1)
	g.SetError(errors.New("partial while held"))
	parentMouse(g, 1, 1, tcell.Button1)
	parentMouse(g, 1, 2, tcell.Button1)
	if calls != 1 {
		t.Fatalf("one double-click navigated %d times", calls)
	}
	parentMouse(g, -1, -1, tcell.ButtonNone)
	g.CanNavigateParent = func() bool { return false }
	parentMouse(g, 1, 1, tcell.Button1)
	// A viewer may take the release ahead of the ordinary grid gesture branch.
	g.ShowValue()
	parentMouse(g, -1, -1, tcell.ButtonNone)
	g.viewer.Close()
	g.CanNavigateParent = nil
	parentDoubleClick(g, 1, 1)
	if calls != 2 {
		t.Fatalf("next real click did not navigate once: %d", calls)
	}
}

func TestParentRowNeverActivatesADataPressAfterSourceReset(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	calls := 0
	g.OnParentClick = func() { calls++ }
	g.SetData([]string{"Name", "Type"}, [][]string{{"A", "table"}})
	parentMouse(g, 1, 2, tcell.Button1)
	g.SetData([]string{"Name", "Type"}, [][]string{{"B", "table"}})
	parentMouse(g, 1, 1, tcell.Button1)
	parentMouse(g, -1, -1, tcell.ButtonNone)
	if calls != 0 {
		t.Fatal("held data press became a parent navigation after source reset")
	}
	parentDoubleClick(g, 1, 1)
	if calls != 1 {
		t.Fatal("next real parent click did not activate")
	}
}

func TestParentTargetsScrollAndSmallBounds(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	for _, size := range [][2]int{{0, 5}, {1, 5}, {2, 5}, {40, 0}, {40, 1}, {40, 2}, {40, 3}} {
		g := NewDataGrid()
		g.SetBounds(3, 4, size[0], size[1])
		g.SetData([]string{"N", "T"}, nil)
		calls := 0
		g.OnParentClick = func() { calls++ }
		parentDoubleClick(g, 4, 5)
		want := 0
		if size[0] == 40 && size[1] == 3 {
			want = 1
		}
		if calls != want {
			t.Fatalf("size %v: %d calls, want %d", size, calls, want)
		}
	}
	g := newTestDataGrid()
	calls := 0
	g.OnParentClick = func() { calls++ }
	g.SetData([]string{"N", "T", "X"}, [][]string{{"a", "b", "c"}, {"d", "e", "f"}})
	for _, x := range []int{g.ColumnWidth(0) - 1, g.ColumnWidth(0) + 1} {
		parentDoubleClick(g, x, 1)
	}
	parentMouse(g, 1, 1, tcell.Button2)
	g.SetScroll(0, 1)
	parentDoubleClick(g, 1, 1)
	g.SetScroll(0, 0)
	parentMouse(g, 1, 2, tcell.Button1)
	parentMouse(g, 1, 1, tcell.Button1)
	parentMouse(g, 1, 1, tcell.ButtonNone)
	if calls != 0 || !slices.Equal(g.Row(0), []string{"a", "b", "c"}) {
		t.Fatalf("non-parent target navigated or changed data: %d", calls)
	}
}

func TestParentDoubleClickTimingAndInterruption(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	for _, interruption := range []string{"timeout", "data", "other-cell", "disabled"} {
		t.Run(interruption, func(t *testing.T) {
			g := newTestDataGrid()
			g.SetData([]string{"Name", "Type"}, nil)
			calls := 0
			g.OnParentClick = func() { calls++ }
			at := time.Unix(1700000000, 0)
			click := func(x, y int) {
				ev := tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone)
				ev.SetEventTime(at)
				g.HandleMouse(ev)
				parentMouse(g, x, y, tcell.ButtonNone)
				at = at.Add(time.Millisecond)
			}
			click(1, 1)
			switch interruption {
			case "timeout":
				at = at.Add(2 * core.DoubleClickInterval)
			case "data":
				g.SetData([]string{"Name", "Type"}, nil)
			case "other-cell":
				click(g.ColumnWidth(0)+1, 1)
			case "disabled":
				g.CanNavigateParent = func() bool { return false }
				click(1, 1)
				g.CanNavigateParent = nil
			}
			click(1, 1)
			if calls != 0 {
				t.Fatalf("%s completed a stale double-click", interruption)
			}
			click(1, 1)
			if calls != 1 {
				t.Fatal("fresh double-click did not navigate")
			}
			click(1, 1)
			if calls != 1 {
				t.Fatal("third click reused the consumed pair")
			}
		})
	}
}
func TestParentPolicySwitchSuppressesOnlyExternalLayoutDrag(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.OnParentClick = func() { t.Fatal("held resize navigated") }
	g.SetData([]string{"N", "T", "X"}, nil)
	x := g.ColumnWidth(0) + g.ColumnWidth(1) - 1
	parentMouse(g, x, 0, tcell.Button1)
	parentMouse(g, x+3, 0, tcell.Button1)
	if !g.gestureIs(gridResize) {
		t.Fatal("own width update cancelled resize")
	}
	parentMouse(g, x+3, 0, tcell.ButtonNone)
	g.SetColumnWidth(1, 0)
	x = g.ColumnWidth(0) + g.ColumnWidth(1) - 1
	parentMouse(g, x, 0, tcell.Button1)
	p := theme.MCRetro
	p.GridShowParentRow = false
	theme.SetPalette(p)
	g.Draw(tuikittest.NewScreen(40, 10))
	widths := slices.Clone(g.colWidths)
	parentMouse(g, x+10, 0, tcell.Button1)
	if !slices.Equal(widths, g.colWidths) {
		t.Fatal("held resize continued across policy geometry change")
	}
	parentMouse(g, -1, -1, tcell.ButtonNone)
	if parentMouse(g, 1, 1, tcell.ButtonNone) {
		t.Fatal("ordinary hover was reported handled")
	}
}

func TestParentRowClipsErrorAndDrawsAllEmptyCells(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.OnParentClick = func() {}
	g.SetData([]string{"N", "T", "X", "Y"}, nil)
	s := tuikittest.NewScreen(40, 10)
	g.Draw(s)
	line := screenRow(s, 1, 0, 40)
	if strings.Count(line, "│") != 4 {
		t.Fatalf("blank parent cells lost their separators: %q", line)
	}
	for _, w := range []int{0, 1, 2, 3, 4} {
		g.SetBounds(3, 4, w, 3)
		g.SetError(errors.New("error"))
		s := tuikittest.NewScreen(15, 10)
		// Test the new chrome alone, without broadening legacy error clipping.
		g.drawParentRow(s)
		for x := 0; x < 15; x++ {
			if x < 3 || x >= 3+w {
				cell, _, _ := s.Get(x, 5)
				if cell != "" && cell != " " {
					t.Fatalf("width %d wrote outside parent bounds at %d: %q", w, x, cell)
				}
			}
		}
	}
}

func parentKey(g *DataGrid, key tcell.Key) bool {
	return g.HandleKey(tcell.NewEventKey(key, "", tcell.ModNone))
}

func TestParentKeyboardNavigationAndDataIsolation(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.Focus(true)
	g.SetData([]string{"Name", "Type"}, [][]string{{"A", "table"}, {"B", "view"}})
	selected, activated, parents := 0, 0, 0
	g.OnSelectRow = func(int) { selected++ }
	g.OnActivateCell = func(int, int) { activated++ }
	g.OnParentClick = func() {
		parents++
		g.SetData([]string{"Name"}, [][]string{{"parent"}})
	}
	g.SetSelectedCell(1, 1)
	if !parentKey(g, tcell.KeyUp) || g.SelectedRow() != 0 {
		t.Fatal("first Up did not select the first data row")
	}
	if !parentKey(g, tcell.KeyUp) || g.SelectedRow() != -1 {
		t.Fatal("Up from the first row did not focus the parent")
	}
	if r, c := g.SelectedCell(); r != -1 || c != -1 {
		t.Fatalf("parent focus exposed a data cursor: %d/%d", r, c)
	}
	if g.SelectedRowCount() != 0 || len(g.SelectedRows()) != 0 || g.SelectedCellsText() != "" ||
		g.allRowsText(true) != "Name\tType\nA\ttable\nB\tview" {
		t.Fatal("parent focus leaked into data or copy")
	}
	s := tuikittest.NewScreen(40, 10)
	g.Draw(s)
	_, parentStyle, _ := s.Get(1, 1)
	_, dataStyle, _ := s.Get(1, 2)
	if parentStyle.GetBackground() != theme.StyleGridSelected().GetBackground() ||
		dataStyle.GetBackground() != theme.StyleGridRow().GetBackground() {
		t.Fatal("parent focus did not replace the data selection highlight")
	}
	g.ShowValue()
	if g.viewer.OverlayActive() {
		t.Fatal("parent focus opened the previous data cell")
	}
	if !parentKey(g, tcell.KeyDown) {
		t.Fatal("Down did not return to the first data row")
	}
	if r, c := g.SelectedCell(); r != 0 || c != 1 {
		t.Fatalf("Down lost the remembered data column: %d/%d", r, c)
	}
	if selected != 1 || activated != 0 {
		t.Fatal("parent focus or return fired a data callback")
	}
	parentKey(g, tcell.KeyUp)
	if !parentKey(g, tcell.KeyEnter) || parents != 1 || activated != 0 || g.SelectedRow() != 0 {
		t.Fatal("Enter did not navigate through the parent callback and reset focus")
	}
}

func TestParentOnlyKeyboardKeepsHiddenCursor(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	for _, navigable := range []bool{true, false} {
		t.Run(fmt.Sprint(navigable), func(t *testing.T) {
			g := newTestDataGrid()
			g.SetCellCursor(true)
			g.SetData([]string{"Name", "Value"}, [][]string{{"one", "a"}, {"two", "b"}})
			g.SetSelectedCell(1, 1)
			parents, selections, activations := 0, 0, 0
			g.OnParentClick = func() { parents++ }
			g.CanNavigateParent = func() bool { return navigable }
			g.OnSelectRow = func(int) { selections++ }
			g.OnActivateCell = func(int, int) { activations++ }
			g.SetBounds(0, 0, 40, 3)
			for _, key := range []tcell.Key{
				tcell.KeyDown, tcell.KeyHome, tcell.KeyEnd, tcell.KeyPgUp,
				tcell.KeyPgDn, tcell.KeyUp, tcell.KeyLeft, tcell.KeyRight,
			} {
				if parentKey(g, key) {
					t.Errorf("parent-only key %v reported a data action", key)
				}
				if row, col := g.CursorCell(); row != 1 || col != 1 {
					t.Fatalf("key %v changed the hidden cursor to %d/%d", key, row, col)
				}
				if g.SelectedRow() != -1 || g.SelectedCellsText() != "" {
					t.Fatalf("key %v exposed the hidden data selection", key)
				}
			}
			for _, mod := range []tcell.ModMask{tcell.ModShift, tcell.ModCtrl, tcell.ModAlt} {
				if g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", mod)) {
					t.Fatal("modified parent-only Enter reported an action")
				}
			}
			g.SetBounds(0, 0, 40, 10)
			if g.SelectedRow() != -1 {
				t.Fatal("growing the grid lost deliberate parent focus")
			}
			g.SetBounds(0, 0, 40, 3)
			if !parentKey(g, tcell.KeyEnter) || parents != boolCount(navigable) ||
				selections != 0 || activations != 0 {
				t.Fatalf("parent-only Enter: parents=%d selections=%d activations=%d",
					parents, selections, activations)
			}
		})
	}
}

func TestParentOnlyKeyboardDefersToOverlay(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.SetData([]string{"Name", "Value"}, [][]string{{"one", "a"}, {"two", "b"}})
	g.SetSelectedCell(1, 1)
	parents := 0
	g.OnParentClick = func() { parents++ }
	g.ShowValue()
	if !g.OverlayActive() {
		t.Fatal("fixture did not open the actual value viewer")
	}
	g.SetBounds(0, 0, 40, 3)
	if !parentKey(g, tcell.KeyEscape) || g.OverlayActive() {
		t.Fatal("parent-only handling blocked viewer dismissal")
	}
	if g.SelectedRow() != 1 || parents != 0 {
		t.Fatal("overlay dismissal normalized parent focus or navigated early")
	}
	if !parentKey(g, tcell.KeyEnter) || parents != 1 {
		t.Fatal("first key after dismissal did not activate the visible parent")
	}
}

func TestParentKeyboardUsesOnlyVisibleParentSetting(t *testing.T) {
	custom := theme.Default
	custom.GridShowParentRow = true
	for name, p := range map[string]theme.Palette{
		"Dark": theme.Default, "Light": theme.Light, "MC": theme.MC,
		"Retro": theme.MCRetro, "Custom": custom,
	} {
		t.Run(name, func(t *testing.T) {
			parentPalette(t, p)
			for _, wired := range []bool{false, true} {
				g := newTestDataGrid()
				g.SetCellCursor(true)
				g.SetData([]string{"Name"}, [][]string{{"A"}})
				parents, data := 0, 0
				g.OnActivateCell = func(int, int) { data++ }
				if wired {
					g.OnParentClick = func() { parents++ }
				}
				shown := p.GridShowParentRow && wired
				if parentKey(g, tcell.KeyUp) != shown {
					t.Fatalf("Up changed separator-mode behavior: wired=%v", wired)
				}
				parentKey(g, tcell.KeyEnter)
				if parents != boolCount(shown) || data != boolCount(!shown) {
					t.Fatalf("parent/data callbacks=%d/%d, shown=%v", parents, data, shown)
				}
			}
		})
	}
}

func TestParentKeyboardEmptyRootAndModifiers(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	parents := 0
	g.OnParentClick = func() { parents++ }
	g.SetData([]string{"Name"}, nil)
	if !parentKey(g, tcell.KeyEnter) || parents != 1 {
		t.Fatal("empty grid parent was unreachable by keyboard")
	}
	g.SetCellCursor(true)
	g.SetData([]string{"Name"}, [][]string{{"A"}})
	g.CanNavigateParent = func() bool { return false }
	if g.HandleKey(tcell.NewEventKey(tcell.KeyUp, "", tcell.ModShift)) ||
		g.HandleKey(tcell.NewEventKey(tcell.KeyUp, "", tcell.ModCtrl)) || g.SelectedRow() != 0 {
		t.Fatal("modified Up entered parent mode")
	}
	parentKey(g, tcell.KeyUp)
	if !parentKey(g, tcell.KeyEnter) || parents != 1 || g.SelectedRowCount() != 0 {
		t.Fatal("server-root Enter was not inert")
	}
	parentKey(g, tcell.KeyDown)
	if g.SelectedRow() != 0 {
		t.Fatal("Down did not leave inert parent focus")
	}
}

func TestEmptyParentRowDefaultsToChromeAndPopulatedRowsToData(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.Focus(true)
	parents := 0
	g.OnParentClick = func() { parents++ }
	cols := []string{"Name", "Type"}
	g.SetData(cols, nil)
	if r, c := g.SelectedCell(); r != -1 || c != -1 {
		t.Fatalf("empty parent grid exposed a data cursor: %d/%d", r, c)
	}
	s := tuikittest.NewScreen(40, 10)
	g.Draw(s)
	_, style, _ := s.Get(1, 1)
	if style.GetBackground() != theme.StyleGridSelected().GetBackground() {
		t.Fatal("empty grid did not highlight its parent on opening")
	}
	if g.SelectedRowCount() != 0 || len(g.SelectedRows()) != 0 || g.SelectedCellsText() != "" {
		t.Fatal("automatic parent focus entered the data selection")
	}
	if !parentKey(g, tcell.KeyEnter) || parents != 1 {
		t.Fatal("empty grid needed Up before parent Enter")
	}
	g.SetSourcePreservingView(cols, SliceRowSource(nil))
	g.SetCursorCell(0, 0)
	g.SetSourcePreservingView(cols, SliceRowSource{{"A", "table"}, {"B", "view"}})
	if r, c := g.SelectedCell(); r != 0 || c != 0 {
		t.Fatalf("populated grid retained automatic parent focus: %d/%d", r, c)
	}
	g.SetColumnWidth(0, 40)
	g.SetSelectedCell(1, 1)
	g.SetSourcePreservingView(cols, SliceRowSource(nil))
	g.Draw(s)
	if g.ScrollCol() != 0 {
		t.Fatal("empty grid left its selected parent cell off-screen")
	}
	g.CanNavigateParent = func() bool { return false }
	if !parentKey(g, tcell.KeyEnter) || parents != 1 || g.SelectedRowCount() != 0 {
		t.Fatal("empty root parent Enter was not inert")
	}
	g.SetData(cols, [][]string{{"A", "table"}, {"B", "view"}})
	if g.SelectedRow() != 0 {
		t.Fatal("new populated grid did not select its first data row")
	}
}

func TestParentKeyboardFocusResetsWithoutLosingDataCursor(t *testing.T) {
	for _, change := range []string{"data", "row", "cell", "palette", "callback", "resize", "mouse"} {
		t.Run(change, func(t *testing.T) {
			parentPalette(t, theme.MCRetro)
			g := newTestDataGrid()
			g.SetCellCursor(true)
			g.OnParentClick = func() {}
			base := SliceRowSource{{"A", "table"}, {"B", "view"}}
			g.SetSource([]string{"Name", "Type"}, base)
			g.SetSelectedCell(0, 1)
			if !parentKey(g, tcell.KeyUp) || g.SelectedRow() != -1 {
				t.Fatal("parent focus not established")
			}
			switch change {
			case "data":
				g.SetSource([]string{"Name", "Type"}, base)
			case "row":
				g.SetSelectedRow(1)
			case "cell":
				g.SetSelectedCell(1, 1)
			case "palette":
				p := theme.MCRetro
				p.GridShowParentRow = false
				theme.SetPalette(p)
			case "callback":
				g.OnParentClick = nil
			case "resize":
				g.SetBounds(0, 0, 40, 2)
			case "mouse":
				parentMouse(g, 1, 3, tcell.Button1)
				parentMouse(g, 1, 3, tcell.ButtonNone)
			}
			g.Draw(tuikittest.NewScreen(40, 10))
			if g.SelectedRow() < 0 {
				t.Fatal("stale parent focus survived changed data or visibility")
			}
		})
	}
}

func TestParentFocusModifiedDataClickStartsANewSelection(t *testing.T) {
	for _, gutter := range []bool{false, true} {
		for name, mods := range map[string]tcell.ModMask{
			"Ctrl": tcell.ModCtrl, "Shift": tcell.ModShift, "Alt": tcell.ModAlt,
		} {
			t.Run(fmt.Sprintf("%s/gutter=%v", name, gutter), func(t *testing.T) {
				parentPalette(t, theme.MCRetro)
				g := newTestDataGrid()
				g.SetCellCursor(true)
				g.SetRowNumbers(gutter)
				g.OnParentClick = func() {}
				g.SetData([]string{"Name", "Type"}, [][]string{{"A", "table"}, {"B", "table"}, {"C", "table"}})
				var selected []int
				g.OnSelectRow = func(row int) { selected = append(selected, row) }
				parentKey(g, tcell.KeyUp)
				x := 1
				g.HandleMouse(tcell.NewEventMouse(x, 4, tcell.Button1, mods))
				parentMouse(g, x, 4, tcell.ButtonNone)
				if got := g.SelectedRows(); !slices.Equal(got, []int{2}) {
					t.Fatalf("modified click included hidden cursor rows: %v", got)
				}
				want := "C"
				if gutter || mods == tcell.ModCtrl {
					want = "C\ttable"
				}
				if got := g.SelectedCellsText(); got != want {
					t.Fatalf("copy=%q, want %q", got, want)
				}
				if !slices.Equal(selected, []int{2}) {
					t.Fatalf("selection callback=%v, want [2]", selected)
				}
			})
		}
	}
}

func TestParentRootDecorativeClicksKeepChromeFocus(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.Focus(true)
	g.SetCellCursor(true)
	g.OnParentClick = func() { t.Fatal("root navigated") }
	g.CanNavigateParent = func() bool { return false }
	g.SetData([]string{"Name", "Type", "Extra"}, [][]string{{"root", "server", ""}})
	parentKey(g, tcell.KeyUp)
	for _, x := range []int{1, g.ColumnWidth(0) - 1, g.ColumnWidth(0) + 1,
		g.ColumnWidth(0) + g.ColumnWidth(1) + 1, 39} {
		parentDoubleClick(g, x, 1)
		if g.SelectedRow() != -1 || g.SelectedRowCount() != 0 {
			t.Fatalf("decorative parent click at %d restored data selection", x)
		}
		s := tuikittest.NewScreen(40, 10)
		g.Draw(s)
		_, st, _ := s.Get(1, 1)
		if st.GetBackground() != theme.StyleGridSelected().GetBackground() {
			t.Fatal("decorative click changed parent focus rendering")
		}
	}
}

func TestParentKeyboardFocusSuppressesAHeldDataDrag(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.OnParentClick = func() {}
	g.SetData([]string{"Name"}, [][]string{{"A"}, {"B"}, {"C"}})
	var selected []int
	g.OnSelectRow = func(row int) { selected = append(selected, row) }
	parentMouse(g, 1, 2, tcell.Button1)
	parentKey(g, tcell.KeyUp)
	parentMouse(g, 1, 3, tcell.Button1)
	parentMouse(g, -1, -1, tcell.ButtonNone)
	if row, _ := g.CursorCell(); row != 0 || len(selected) != 0 {
		t.Fatalf("held drag changed hidden data cursor or callback: row=%d, selected=%v", row, selected)
	}
	parentMouse(g, 1, 3, tcell.Button1)
	parentMouse(g, 1, 3, tcell.ButtonNone)
	if g.SelectedRow() != 1 || !slices.Equal(selected, []int{1}) {
		t.Fatal("fresh data click remained suppressed after release")
	}
}

func TestParentPolicyResizeInvalidatesAPendingDoubleClick(t *testing.T) {
	for _, errorMode := range []bool{false, true} {
		t.Run(fmt.Sprintf("error=%v", errorMode), func(t *testing.T) {
			p := theme.MCRetro
			parentPalette(t, p)
			g := newTestDataGrid()
			calls := 0
			g.OnParentClick = func() { calls++ }
			g.SetData([]string{"Name", "Type"}, [][]string{{"A", "table"}})
			if errorMode {
				g.SetError(errors.New("failure"))
			}
			at := time.Unix(1700000000, 0)
			click := func() {
				ev := tcell.NewEventMouse(1, 1, tcell.Button1, tcell.ModNone)
				ev.SetEventTime(at)
				g.HandleMouse(ev)
				parentMouse(g, 1, 1, tcell.ButtonNone)
				at = at.Add(time.Millisecond)
			}
			click()
			p.GridShowParentRow = false
			theme.SetPalette(p)
			g.SetBounds(0, 0, 41, 10)
			g.Draw(tuikittest.NewScreen(42, 10))
			p.GridShowParentRow = true
			theme.SetPalette(p)
			g.SetBounds(0, 0, 42, 10)
			g.Draw(tuikittest.NewScreen(42, 10))
			click()
			if calls != 0 {
				t.Fatal("restored parent completed a click from the old layout")
			}
			click()
			if calls != 1 {
				t.Fatal("fresh restored-parent double-click did not navigate")
			}
		})
	}
}

func TestParentFocusAfterSourceResetSuppressesPhysicalPress(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.SetCellCursor(true)
	g.OnParentClick = func() {}
	rows := [][]string{{"A"}, {"B"}}
	g.SetData([]string{"Name"}, rows)
	parentMouse(g, 1, 2, tcell.Button1)
	g.SetData([]string{"Name"}, rows)
	var selected []int
	g.OnSelectRow = func(row int) { selected = append(selected, row) }
	parentKey(g, tcell.KeyUp)
	parentMouse(g, 1, 3, tcell.Button1)
	parentMouse(g, -1, -1, tcell.ButtonNone)
	if g.SelectedRow() != -1 || len(selected) != 0 {
		t.Fatal("a replaced source's held press undid parent focus")
	}
	parentMouse(g, 1, 3, tcell.Button1)
	parentMouse(g, 1, 3, tcell.ButtonNone)
	if g.SelectedRow() != 1 || !slices.Equal(selected, []int{1}) {
		t.Fatal("fresh press did not work after release")
	}
}

func TestParentBlankSecondaryClickKeepsChromeFocus(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	g.SetCellCursor(true)
	calls := 0
	g.OnParentClick = func() { calls++ }
	g.SetData([]string{"Name"}, [][]string{{"A"}, {"B"}})
	parentKey(g, tcell.KeyUp)
	parentMouse(g, 30, 3, tcell.Button2)
	parentMouse(g, 30, 3, tcell.ButtonNone)
	if g.SelectedRow() != -1 || g.OverlayActive() {
		t.Fatal("padding right-click exposed the remembered data row")
	}
	parentKey(g, tcell.KeyEnter)
	if calls != 1 {
		t.Fatal("padding right-click changed the Enter target")
	}
	parentKey(g, tcell.KeyUp)
	parentMouse(g, 1, 3, tcell.Button2)
	if g.SelectedRow() != 1 || !g.OverlayActive() {
		t.Fatal("valid secondary cell click did not select/open its menu")
	}
}

func TestParentPageKeysRevealRememberedColumn(t *testing.T) {
	for _, key := range []tcell.Key{tcell.KeyHome, tcell.KeyEnd, tcell.KeyPgUp, tcell.KeyPgDn} {
		t.Run(fmt.Sprint(key), func(t *testing.T) {
			parentPalette(t, theme.MCRetro)
			g := newTestDataGrid()
			g.SetCellCursor(true)
			g.OnParentClick = func() {}
			rows := make([][]string, 20)
			for i := range rows {
				rows[i] = []string{"wide", fmt.Sprint(i)}
			}
			g.SetData([]string{"First", "Second"}, rows)
			g.SetColumnWidth(0, 40)
			g.SetSelectedCell(0, 1)
			parentKey(g, tcell.KeyUp)
			parentKey(g, key)
			if _, col := g.SelectedCell(); col != 1 || g.ScrollCol() != 1 {
				t.Fatal("page key restored an off-screen data cell")
			}
		})
	}
}

func TestParentHiddenBoundsInvalidateClickPair(t *testing.T) {
	for _, bounds := range []core.Rect{{W: 40, H: 2}, {W: 0, H: 10}} {
		t.Run(fmt.Sprint(bounds), func(t *testing.T) {
			parentPalette(t, theme.MCRetro)
			g := newTestDataGrid()
			calls := 0
			g.OnParentClick = func() { calls++ }
			g.SetData([]string{"Name"}, [][]string{{"A"}})
			at := time.Unix(1700000000, 0)
			click := func() {
				ev := tcell.NewEventMouse(1, 1, tcell.Button1, tcell.ModNone)
				ev.SetEventTime(at)
				g.HandleMouse(ev)
				parentMouse(g, 1, 1, tcell.ButtonNone)
				at = at.Add(time.Millisecond)
			}
			click()
			g.SetBounds(0, 0, bounds.W, bounds.H)
			g.SetBounds(0, 0, 40, 10)
			click()
			if calls != 0 {
				t.Fatal("restored target completed a pre-hide click pair")
			}
			click()
			if calls != 1 {
				t.Fatal("fresh pair after restoring bounds failed")
			}
		})
	}
}

func TestParentButtonChordCannotSeedClickPair(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	g := newTestDataGrid()
	calls := 0
	g.OnParentClick = func() { calls++ }
	g.SetData([]string{"Name"}, [][]string{{"A"}})
	parentMouse(g, 30, 1, tcell.Button2)
	parentMouse(g, 30, 1, tcell.Button1|tcell.Button2)
	parentMouse(g, 1, 1, tcell.Button1)
	parentMouse(g, 1, 1, tcell.ButtonNone)
	parentMouse(g, 1, 1, tcell.Button1)
	parentMouse(g, 1, 1, tcell.ButtonNone)
	if calls != 0 {
		t.Fatal("secondary-button release seeded a primary double-click")
	}
	parentMouse(g, 1, 1, tcell.Button1)
	parentMouse(g, 1, 1, tcell.ButtonNone)
	if calls != 1 {
		t.Fatal("two fresh unchorded clicks did not navigate")
	}
}

func TestParentFocusSurvivesPreservingAndReorderedSources(t *testing.T) {
	for _, change := range []string{"preserve", "identity", "reorder"} {
		t.Run(change, func(t *testing.T) {
			parentPalette(t, theme.MCRetro)
			g := newTestDataGrid()
			g.SetCellCursor(true)
			calls := 0
			g.OnParentClick = func() { calls++ }
			cols := []string{"Name", "Type"}
			base := SliceRowSource{{"A", "table"}, {"B", "view"}}
			g.SetSource(cols, base)
			g.SetSelectedCell(0, 1)
			parentKey(g, tcell.KeyUp)
			wantRow := 0
			switch change {
			case "preserve":
				g.SetSourcePreservingView(cols, base)
			case "identity":
				g.SetSourceReordered(cols, base, nil, nil)
			case "reorder":
				perm := []int{1, 0}
				g.SetSourceReordered(cols, PermutedSource{Src: base, Perm: perm}, nil, perm)
				wantRow = 1
			}
			if r, c := g.CursorCell(); r != wantRow || c != 1 || g.SelectedRow() != -1 {
				t.Fatalf("preserving update lost chrome focus or cursor: %d/%d", r, c)
			}
			parentKey(g, tcell.KeyEnter)
			if calls != 1 {
				t.Fatal("Enter after update did not activate the parent")
			}
			g.SetSelectedCell(0, 1)
			parentKey(g, tcell.KeyUp)
			parentMouse(g, 1, 3, tcell.Button1)
			parentMouse(g, 1, 3, tcell.ButtonNone)
			if g.SelectedRow() != 1 {
				t.Fatal("preserving update stranded a fresh data click")
			}
		})
	}
}
