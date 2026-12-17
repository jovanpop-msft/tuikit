package controls

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

// TestDataGridHorizontalScrollFollowsCellCursor confirms moving the cell
// cursor past the right edge of the grid scrolls just enough columns into
// view to keep the selected cell visible and fully drawable.
func TestDataGridHorizontalScrollFollowsCellCursor(t *testing.T) {
	g := newTestDataGrid() // 40 columns wide
	cols := []string{"C0", "C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8", "C9"}
	rows := [][]string{make([]string, len(cols))}
	for i := range rows[0] {
		rows[0][i] = "x"
	}
	g.SetData(cols, rows)
	g.SetCellCursor(true)

	for range cols[1:] {
		g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone))
	}
	if _, col := g.SelectedCell(); col != len(cols)-1 {
		t.Fatalf("selCol = %d, want %d (last column)", col, len(cols)-1)
	}
	if g.scrollCol == 0 {
		t.Fatal("scrollCol should have advanced once the selected column scrolled past the visible width")
	}
	w := 0
	for i := g.scrollCol; i <= g.selCol; i++ {
		w += g.colWidths[i]
	}
	if w > g.rect.W {
		t.Errorf("visible width for scrollCol..selCol = %d, exceeds grid width %d", w, g.rect.W)
	}

	// Left back to the first column must scroll back to 0.
	for range cols[1:] {
		g.HandleKey(tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModNone))
	}
	if g.scrollCol != 0 {
		t.Errorf("scrollCol = %d after returning to column 0, want 0", g.scrollCol)
	}
}

// TestDataGridRowSelectModeScrollsByColumn pins the non-cell-cursor
// (whole-row-select) Left/Right behavior: it shifts scrollCol by one column
// per key, clamped to [0, columns-1].
func TestDataGridRowSelectModeScrollsByColumn(t *testing.T) {
	g := newTestDataGrid()
	g.SetData([]string{"A", "B", "C"}, [][]string{{"1", "2", "3"}})

	g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone))
	if g.scrollCol != 1 {
		t.Fatalf("scrollCol after Right = %d, want 1", g.scrollCol)
	}
	g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone))
	g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)) // must clamp
	if g.scrollCol != 2 {
		t.Fatalf("scrollCol after repeated Right = %d, want 2 (clamped to last column)", g.scrollCol)
	}
	g.HandleKey(tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModNone))
	if g.scrollCol != 1 {
		t.Fatalf("scrollCol after Left = %d, want 1", g.scrollCol)
	}
}

// TestDataGridHorizontalWheelScroll confirms WheelLeft/WheelRight, and
// Shift+WheelUp/WheelDown as the common desktop-convention alias for them,
// all move scrollCol — the mouse-driven equivalent of the Left/Right key
// scrolling already covered by TestDataGridRowSelectModeScrollsByColumn.
func TestDataGridHorizontalWheelScroll(t *testing.T) {
	g := newTestDataGrid()
	g.SetData([]string{"A", "B", "C", "D", "E"}, [][]string{{"1", "2", "3", "4", "5"}})

	g.HandleMouse(tcell.NewEventMouse(5, 5, tcell.WheelRight, tcell.ModNone))
	if g.scrollCol != horizontalWheelCols {
		t.Fatalf("scrollCol after WheelRight = %d, want %d", g.scrollCol, horizontalWheelCols)
	}
	// Enough further ticks to overshoot the last column regardless of step size.
	for range len(g.columns) {
		g.HandleMouse(tcell.NewEventMouse(5, 5, tcell.WheelRight, tcell.ModNone))
	}
	if g.scrollCol != len(g.columns)-1 {
		t.Fatalf("scrollCol after repeated WheelRight = %d, want %d (clamped to last column)", g.scrollCol, len(g.columns)-1)
	}
	g.HandleMouse(tcell.NewEventMouse(5, 5, tcell.WheelLeft, tcell.ModNone))
	if g.scrollCol != len(g.columns)-1-horizontalWheelCols {
		t.Fatalf("scrollCol after WheelLeft = %d, want %d", g.scrollCol, len(g.columns)-1-horizontalWheelCols)
	}

	g.scrollCol = 0
	g.HandleMouse(tcell.NewEventMouse(5, 5, tcell.WheelDown, tcell.ModShift))
	if g.scrollCol != horizontalWheelCols {
		t.Fatalf("scrollCol after Shift+WheelDown = %d, want %d", g.scrollCol, horizontalWheelCols)
	}
	g.HandleMouse(tcell.NewEventMouse(5, 5, tcell.WheelUp, tcell.ModShift))
	if g.scrollCol != 0 {
		t.Fatalf("scrollCol after Shift+WheelUp = %d, want 0", g.scrollCol)
	}

	// Plain WheelUp/WheelDown (no Shift) still scroll rows, not columns.
	g.HandleMouse(tcell.NewEventMouse(5, 5, tcell.WheelDown, tcell.ModNone))
	if g.scrollCol != 0 {
		t.Fatalf("plain WheelDown must not touch scrollCol, got %d", g.scrollCol)
	}
}

// TestDataGridRowNumbersGutter confirms the row-number column reserves
// screen space that isn't part of any data column: clicks inside it never
// resolve to a cell, and clicks just past it resolve to column 0.
func TestDataGridRowNumbersGutter(t *testing.T) {
	g := newTestDataGrid()
	g.SetData([]string{"Grant", "Deny"}, [][]string{{"[ ]", "[ ]"}})
	g.SetCellCursor(true)

	if gw := g.gutterWidth(); gw != 0 {
		t.Fatalf("gutterWidth() before SetRowNumbers = %d, want 0", gw)
	}
	g.SetRowNumbers(true)
	gw := g.gutterWidth()
	if gw == 0 {
		t.Fatal("gutterWidth() should be nonzero once SetRowNumbers(true)")
	}
	if _, ok := g.colAt(g.rect.X); ok {
		t.Error("colAt within the row-number gutter should not resolve to a data column")
	}
	if col, ok := g.colAt(g.rect.X + gw); !ok || col != 0 {
		t.Errorf("colAt just past the gutter = (%d,%v), want (0,true)", col, ok)
	}
}

func TestDataGridNarrowGutterStaysInsideBounds(t *testing.T) {
	for _, count := range []int{40, 10001} {
		rows := make([][]string, count)
		for i := range rows {
			rows[i] = []string{"value"}
		}
		g := newTestDataGrid()
		g.SetData([]string{"Value"}, rows)
		g.SetRowNumbers(true)
		for _, width := range []int{0, 1, 2, 3, 4, 6, 8} {
			g.SetBounds(10, 2, width, 8)
			s := tuikittest.NewScreen(30, 12)
			s.Fill('~', tcell.StyleDefault)
			g.Draw(s)
			for y := range 12 {
				for x := range 30 {
					if !g.rect.Contains(x, y) && s.RuneAt(x, y) != '~' {
						t.Fatalf("rows=%d width=%d painted outside grid at (%d,%d)", count, width, x, y)
					}
				}
			}
			if g.inGutter(g.rect.X-1) || g.inGutter(g.rect.Right()) {
				t.Fatal("gutter hit-testing extends outside the grid")
			}
		}
	}
}

// TestDataGridEnterAndClickNoLongerOpenViewer confirms Enter and a plain
// left-click only ever call OnActivateCell (or do nothing, for a read-only
// grid) — the content viewer is reached exclusively via right-click's
// "Show Value" (see TestDataGridRightClickShowsContextMenu below), not as
// a side effect of ordinary navigation/activation.
func TestDataGridEnterAndClickNoLongerOpenViewer(t *testing.T) {
	g := newCellCursorGrid() // 2x2 grid, Grant/Deny columns, no OnActivateCell
	g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if g.viewer.open {
		t.Fatal("Enter should no longer open the built-in content viewer")
	}
	x := g.colWidths[0] + 2 // inside column 1
	y := g.rect.Y + 2 + 1   // data row index 1
	g.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone))
	if g.viewer.open {
		t.Fatal("a left-click should no longer open the built-in content viewer")
	}
	if row, col := g.SelectedCell(); row != 1 || col != 1 {
		t.Fatalf("left-click should still select the cell = (%d,%d), want (1,1)", row, col)
	}
}

// TestDataGridOnActivateCellStillFiresOnEnterAndClick confirms editable
// grids (togglegrid, permission-state cycling, …) keep their existing
// Enter/click-activates-the-cell behavior unchanged.
func TestDataGridOnActivateCellStillFiresOnEnterAndClick(t *testing.T) {
	g := newCellCursorGrid()
	fired := 0
	g.OnActivateCell = func(row, col int) { fired++ }
	g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	x := g.colWidths[0] + 2
	y := g.rect.Y + 2
	g.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, tcell.ModNone))
	if fired != 2 {
		t.Errorf("OnActivateCell fired %d times, want 2 (Enter + click)", fired)
	}
}

func TestDataGridReopenedContextUsesRouterVerdict(t *testing.T) {
	for _, tc := range []struct {
		name    string
		buttons tcell.ButtonMask
	}{
		{"held button", tcell.Button1},
		{"held wheel", tcell.WheelDown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(0, 0, 80, 14)
			g.SetCellCursor(true)
			g.SetData([]string{"Text"}, [][]string{{"source"}})
			oldCalls, newCalls := 0, 0
			next := make([]MenuItem, 24)
			for i := range next {
				next[i] = MenuItem{Label: "Deferred filler"}
			}
			next[0].Label = "GRID DEFERRED FIRST"
			next[0].Action = func() { newCalls++ }
			g.OnMenuItems = func() []MenuItem {
				if oldCalls > 0 {
					return next
				}
				return []MenuItem{{Label: "OLD GRID ACTION", Action: func() { oldCalls++ }}}
			}
			s := tuikittest.NewScreen(80, 14)
			g.Draw(s)
			g.HandleKey(tcell.NewEventKey(tcell.KeyF10, "", tcell.ModShift))
			g.DrawOverlay(s)
			x, y, found := s.Find("OLD GRID ACTION")
			if !found {
				t.Fatal("setup: original domain action is not drawn")
			}
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
			if g.OverlayActive() || oldCalls != 1 {
				t.Fatal("setup: original action did not close its menu")
			}
			g.HandleKey(tcell.NewEventKey(tcell.KeyF10, "", tcell.ModShift))
			s.Clear()
			g.DrawOverlay(s)
			x, y, found = s.Find("GRID DEFERRED FIRST")
			if !found {
				t.Fatal("setup: reopened menu did not draw the replacement source")
			}
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tc.buttons, 0))
			s.Clear()
			g.DrawOverlay(s)
			if _, _, found := s.Find(Strings.ShowValue); !found {
				t.Fatal("old held input removed or scrolled the first replacement row")
			}
			if _, _, found := s.Find("GRID DEFERRED FIRST"); !found || !g.OverlayActive() || newCalls != 0 {
				t.Fatal("old held input activated or scrolled the reopened grid menu")
			}
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.ButtonNone, 0))
			if tc.buttons == tcell.WheelDown {
				g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.WheelDown, 0))
				s.Clear()
				g.DrawOverlay(s)
				if _, _, found := s.Find(Strings.ShowValue); found {
					t.Fatal("first independent menu wheel after release did not scroll")
				}
				g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.WheelUp, 0))
			}
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
			if newCalls != 1 || g.OverlayActive() {
				t.Fatal("first fresh reopened-menu click did not work")
			}
		})
	}
}

func TestDataGridHeldRightKeepsContextSource(t *testing.T) {
	for _, input := range []struct {
		name           string
		gutter, browse bool
	}{
		{"cell", false, false},
		{"gutter", true, false},
		{"browse change", false, true},
	} {
		t.Run(input.name, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(0, 0, 100, 30)
			g.SetCellCursor(true)
			g.SetRowNumbers(true)
			g.OnCopyRequest = func(string) {}
			g.SetData([]string{"Text"}, [][]string{{"RIGHT_SOURCE_A"}, {"RIGHT_SOURCE_B"}})
			g.SetColumnWidth(0, 80)
			s := tuikittest.NewScreen(100, 30)
			g.Draw(s)
			x, y, found := s.Find("RIGHT_SOURCE_A")
			if !found {
				t.Fatal("setup: actual first source row is not drawn")
			}
			_, by, found := s.Find("RIGHT_SOURCE_B")
			if !found {
				t.Fatal("setup: actual second source row is not drawn")
			}
			label := Strings.ShowValue
			if input.gutter {
				x, y, label = 1, 0, Strings.CopyAll
			}
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button2, 0))
			g.DrawOverlay(s)
			ax, ay, found := s.Find(label)
			if !found {
				t.Fatal("setup: actual right-click menu is not drawn")
			}
			if input.browse {
				g.SetBrowseOnly(true)
			}
			g.HandleMouse(tcell.NewEventMouse(60, by, tcell.Button2, 0))
			s.Clear()
			g.DrawOverlay(s)
			nx, ny, found := s.Find(label)
			row, _ := g.SelectedCell()
			if !found || nx != ax || ny != ay || row != 0 {
				t.Fatal("held right motion reanchored the menu or changed its source row")
			}
			g.HandleMouse(tcell.NewEventMouse(ax+1, ay, tcell.ButtonNone, 0))
			g.HandleMouse(tcell.NewEventMouse(60, by, tcell.Button2, 0))
			s.Clear()
			g.DrawOverlay(s)
			nx, ny, found = s.Find(Strings.ShowValue)
			row, _ = g.SelectedCell()
			if !found || row != 1 || (nx == ax && ny == ay) {
				t.Fatal("first independent right press after in-menu release did not select/open its own cell")
			}
		})
	}
}

func TestDataGridRightMenuViewerRejectsHeldWheel(t *testing.T) {
	for _, mode := range []string{"native", "host text", "host value"} {
		t.Run(mode, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(0, 0, 100, 30)
			g.SetCellCursor(true)
			value := "RIGHT_VIEWER_TOP" + strings.Repeat("\nRight viewer filler", 40)
			g.SetData([]string{"Text"}, [][]string{{value}})
			g.SetColumnWidth(0, 80)
			if mode == "host text" {
				g.OnShowValue = func(_ int, header, text string) bool {
					g.ShowText(header, text)
					return true
				}
			}
			if mode == "host value" {
				g.OnMenuItems = func() []MenuItem {
					return []MenuItem{{Label: "Host Viewer", Action: g.ShowValue}}
				}
			}
			g.HandleMouse(tcell.NewEventMouse(2, 2, tcell.Button2, 0))
			g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
			if mode == "host value" {
				items := g.ctxMenu.Items()
				if len(items) != 3 || items[0].Label != Strings.ShowValue || !items[1].Divider || items[2].Label != "Host Viewer" {
					t.Fatal("setup: verify the custom action's keyboard position before activating it")
				}
				g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
			}
			g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
			s := tuikittest.NewScreen(100, 30)
			g.DrawOverlay(s)
			x, y, found := s.Find("RIGHT_VIEWER_TOP")
			if !found {
				t.Fatal("setup: right-opened menu did not show the actual viewer")
			}
			cx, cy, found := s.Find("[ " + Strings.ViewerClose + " ]")
			if !found {
				t.Fatal("setup: actual viewer Close is not drawn")
			}
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.WheelDown, 0))
			s.Clear()
			g.DrawOverlay(s)
			if _, _, found := s.Find("RIGHT_VIEWER_TOP"); !found {
				t.Fatal("wheel from the original held right press scrolled the new viewer")
			}
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.ButtonNone, 0))
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.WheelDown, 0))
			s.Clear()
			g.DrawOverlay(s)
			if _, _, found := s.Find("RIGHT_VIEWER_TOP"); found {
				t.Fatal("first independent viewer wheel after right release did not scroll")
			}
			g.HandleMouse(tcell.NewEventMouse(cx+1, cy, tcell.Button1, 0))
			if g.OverlayActive() || g.Row(0)[0] != value {
				t.Fatal("first fresh Close failed or changed the source cell")
			}
		})
	}
}

func TestDataGridRightSelectionCallbackRetiresSource(t *testing.T) {
	for _, stage := range []string{"selection", "cell builder", "gutter builder", "keyboard builder", "viewer hook", "public viewer hook"} {
		t.Run(stage, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(0, 0, 100, 30)
			g.SetCellCursor(true)
			g.SetData([]string{"Text"}, [][]string{{"OLD_A"}, {"OLD_B"}})
			g.SetColumnWidth(0, 80)
			calls := 0
			replace := func() {
				calls++
				if calls == 1 {
					g.SetData([]string{"NewText"}, [][]string{{"NEW_A"}, {"NEW_B"}})
					g.SetColumnWidth(0, 80)
				}
			}
			menuItems := func() []MenuItem {
				replace()
				return []MenuItem{{Label: "Host Action"}}
			}
			button := tcell.Button2
			x, y := 2, 3
			switch stage {
			case "selection":
				g.OnSelectRow = func(int) { replace() }
			case "gutter builder":
				g.SetRowNumbers(true)
				g.OnCopyRequest = func(string) {}
				g.OnGridMenuItems = menuItems
				x, y = 1, 0
			case "cell builder":
				g.OnMenuItems = menuItems
			case "keyboard builder":
				g.OnMenuItems = menuItems
				button = tcell.Button1
			case "viewer hook", "public viewer hook":
				g.OnShowValue = func(int, string, string) bool {
					replace()
					return false
				}
				if stage == "public viewer hook" {
					button = tcell.Button1
				}
			}
			g.HandleMouse(tcell.NewEventMouse(x, y, button, 0))
			if stage == "keyboard builder" {
				g.HandleKey(tcell.NewEventKey(tcell.KeyF10, "", tcell.ModShift))
			} else if stage == "viewer hook" {
				g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
				g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
			} else if stage == "public viewer hook" {
				g.ShowValue()
			}
			if calls != 1 || g.OverlayActive() || g.Row(0)[0] != "NEW_A" {
				t.Fatal("input callback's replacement source received the old menu")
			}
			g.HandleMouse(tcell.NewEventMouse(60, 3, button, 0))
			row, _ := g.SelectedCell()
			if calls != 1 || row != 0 || g.OverlayActive() {
				t.Fatal("held input selected or opened a menu on replacement rows")
			}
			g.HandleMouse(tcell.NewEventMouse(60, 3, tcell.ButtonNone, 0))
			g.HandleMouse(tcell.NewEventMouse(60, 3, tcell.Button2, 0))
			row, _ = g.SelectedCell()
			wantCalls := 2
			if stage == "gutter builder" || strings.HasSuffix(stage, "viewer hook") {
				wantCalls = 1
			}
			if calls != wantCalls || row != 1 || !g.OverlayActive() || g.Row(1)[0] != "NEW_B" {
				t.Fatal("first independent right press did not open the actual replacement cell")
			}
		})
	}
}

func TestDataGridSourceChangingViewerHookKeepsReplacement(t *testing.T) {
	g := NewDataGrid()
	g.SetBounds(0, 0, 100, 30)
	g.SetCellCursor(true)
	g.SetData([]string{"Text"}, [][]string{{"OLD_VALUE"}})
	g.OnShowValue = func(int, string, string) bool {
		g.SetData([]string{"NewText"}, [][]string{{"NEW_VALUE"}})
		g.ShowText("Replacement", "NEW_VIEWER_ONLY"+strings.Repeat("\nNew filler", 40))
		return false
	}
	g.HandleMouse(tcell.NewEventMouse(2, 2, tcell.Button1, 0))
	g.ShowValue()
	s := tuikittest.NewScreen(100, 30)
	g.DrawOverlay(s)
	if _, _, found := s.Find("NEW_VIEWER_ONLY"); !found || g.Row(0)[0] != "NEW_VALUE" {
		t.Fatal("obsolete Show Value overwrote the callback's new source/viewer")
	}
	x, y, found := s.Find("[ " + Strings.ViewerClose + " ]")
	if !found {
		t.Fatal("setup: actual replacement Close is not drawn")
	}
	g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
	s.Clear()
	g.DrawOverlay(s)
	if _, _, found := s.Find("NEW_VIEWER_ONLY"); !found {
		t.Fatal("old input closed the callback's replacement viewer")
	}
	g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.ButtonNone, 0))
	g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
	if g.OverlayActive() || g.Row(0)[0] != "NEW_VALUE" {
		t.Fatal("first fresh replacement Close failed or changed new rows")
	}
}

func TestDataGridKeyboardViewerRoundtripRetiresCapturedInput(t *testing.T) {
	for _, input := range []struct {
		name    string
		buttons tcell.ButtonMask
		hook    bool
	}{
		{"held close motion", tcell.Button1, false},
		{"held text wheel", tcell.WheelDown, false},
		{"hook held close motion", tcell.Button1, true},
		{"hook held text wheel", tcell.WheelDown, true},
	} {
		t.Run(input.name, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(0, 0, 80, 24)
			g.SetCellCursor(true)
			value := "ROUNDTRIP_TOP" + strings.Repeat("\nRoundtrip filler", 40)
			g.SetData([]string{"Text"}, [][]string{{value}})
			g.ShowValue()
			if input.hook {
				g.OnShowValue = func(_ int, header, text string) bool {
					g.ShowText(header, text)
					return true
				}
			}
			s := tuikittest.NewScreen(80, 24)
			g.DrawOverlay(s)
			x, y, found := s.Find("ROUNDTRIP_TOP")
			if !found {
				t.Fatal("setup: original viewer text is not drawn")
			}
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
			g.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", 0))
			if g.OverlayActive() {
				t.Fatal("setup: Escape did not close the original viewer")
			}
			g.HandleKey(tcell.NewEventKey(tcell.KeyF10, "", tcell.ModShift))
			s.Clear()
			g.DrawOverlay(s)
			if _, _, found := s.Find(Strings.ShowValue); !found {
				t.Fatal("setup: keyboard context menu is not drawn")
			}
			g.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
			s.Clear()
			g.DrawOverlay(s)
			tx, ty, hasText := s.Find("ROUNDTRIP_TOP")
			cx, cy, hasClose := s.Find("[ " + Strings.ViewerClose + " ]")
			if !hasText || !hasClose {
				t.Fatal("setup: keyboard menu action did not reopen the actual viewer")
			}
			x, y = cx+1, cy
			if input.buttons == tcell.WheelDown {
				x, y = tx+1, ty
			}
			g.HandleMouse(tcell.NewEventMouse(x, y, input.buttons, 0))
			s.Clear()
			g.DrawOverlay(s)
			if _, _, found := s.Find("ROUNDTRIP_TOP"); !found || !g.OverlayActive() {
				t.Fatal("old viewer input closed or scrolled the keyboard-reopened viewer")
			}
			g.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
			g.HandleMouse(tcell.NewEventMouse(tx+1, ty, tcell.WheelDown, 0))
			s.Clear()
			g.DrawOverlay(s)
			if _, _, found := s.Find("ROUNDTRIP_TOP"); found {
				t.Fatal("first independent viewer wheel after release did not scroll")
			}
			g.HandleMouse(tcell.NewEventMouse(tx+1, ty, tcell.WheelUp, 0))
			g.HandleMouse(tcell.NewEventMouse(cx+1, cy, tcell.Button1, 0))
			if g.OverlayActive() || g.Row(0)[0] != value {
				t.Fatal("first fresh Close failed or changed the source cell")
			}
		})
	}
}

func TestDataGridViewerReplacementRetiresCapturedInput(t *testing.T) {
	for _, source := range []struct {
		name    string
		top     string
		replace func(*DataGrid)
	}{
		{"host text", "REPLACED_TOP", func(g *DataGrid) {
			g.ShowText("Replacement", "REPLACED_TOP"+strings.Repeat("\nReplacement filler", 40))
		}},
		{"selected cell", "CELL_TOP", func(g *DataGrid) { g.ShowValue() }},
	} {
		for _, input := range []struct {
			name    string
			buttons tcell.ButtonMask
		}{
			{"held close motion", tcell.Button1},
			{"held text wheel", tcell.WheelDown},
		} {
			t.Run(source.name+"/"+input.name, func(t *testing.T) {
				g := NewDataGrid()
				g.SetBounds(0, 0, 80, 24)
				g.SetCellCursor(true)
				value := "CELL_TOP" + strings.Repeat("\nCell filler", 40)
				g.SetData([]string{"Text"}, [][]string{{value}})
				g.ShowText("Original", "ORIGINAL_TOP"+strings.Repeat("\nOriginal filler", 40))
				s := tuikittest.NewScreen(80, 24)
				g.DrawOverlay(s)
				x, y, found := s.Find("ORIGINAL_TOP")
				if !found {
					t.Fatal("setup: original viewer text is not drawn")
				}
				g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
				source.replace(g)
				s.Clear()
				g.DrawOverlay(s)
				tx, ty, hasText := s.Find(source.top)
				cx, cy, hasClose := s.Find("[ " + Strings.ViewerClose + " ]")
				if !hasText || !hasClose {
					t.Fatal("setup: replacement viewer is not drawn")
				}
				x, y = cx+1, cy
				if input.buttons == tcell.WheelDown {
					x, y = tx+1, ty
				}
				g.HandleMouse(tcell.NewEventMouse(x, y, input.buttons, 0))
				s.Clear()
				g.DrawOverlay(s)
				if _, _, found := s.Find(source.top); !found || !g.OverlayActive() {
					t.Fatal("old viewer input closed or scrolled replacement content")
				}
				g.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
				g.HandleMouse(tcell.NewEventMouse(tx+1, ty, tcell.WheelDown, 0))
				s.Clear()
				g.DrawOverlay(s)
				if _, _, found := s.Find(source.top); found {
					t.Fatal("first independent wheel after replacement did not scroll")
				}
				g.HandleMouse(tcell.NewEventMouse(tx+1, ty, tcell.WheelUp, 0))
				g.HandleMouse(tcell.NewEventMouse(cx+1, cy, tcell.Button1, 0))
				if g.OverlayActive() || g.Row(0)[0] != value {
					t.Fatal("first fresh Close failed or changed the source cell")
				}
				source.replace(g)
				g.DrawOverlay(s)
				g.HandleMouse(tcell.NewEventMouse(cx+1, cy, tcell.Button1, 0))
				if g.OverlayActive() {
					t.Fatal("press-closed replacement refused its first click after reopening")
				}
			})
		}
	}
}

func TestDataGridContextToViewerRetiresCapturedInput(t *testing.T) {
	for _, tc := range []struct {
		name    string
		buttons tcell.ButtonMask
	}{
		{"held close motion", tcell.Button1},
		{"held text wheel", tcell.WheelDown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(0, 0, 80, 24)
			g.SetCellCursor(true)
			value := "VIEWER_TOP" + strings.Repeat("\nViewer filler", 40)
			g.SetData([]string{"Text"}, [][]string{{value}})
			s := tuikittest.NewScreen(80, 24)
			g.Draw(s)
			g.HandleKey(tcell.NewEventKey(tcell.KeyF10, "", tcell.ModShift))
			g.DrawOverlay(s)
			x, y, found := s.Find(Strings.ShowValue)
			if !found {
				t.Fatal("setup: actual grid context action is not drawn")
			}
			g.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
			s.Clear()
			g.DrawOverlay(s)
			cx, cy, hasClose := s.Find("[ " + Strings.ViewerClose + " ]")
			tx, ty, hasText := s.Find("VIEWER_TOP")
			if !g.OverlayActive() || !hasClose || !hasText {
				t.Fatal("setup: actual menu press did not open the populated viewer")
			}
			x, y = cx+1, cy
			if tc.buttons == tcell.WheelDown {
				x, y = tx+1, ty
			}
			g.HandleMouse(tcell.NewEventMouse(x, y, tc.buttons, 0))
			s.Clear()
			g.DrawOverlay(s)
			_, _, hasText = s.Find("VIEWER_TOP")
			_, _, hasClose = s.Find("[ " + Strings.ViewerClose + " ]")
			if !g.OverlayActive() || !hasText || !hasClose {
				t.Fatal("old menu input closed or scrolled the new value viewer")
			}
			g.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
			g.HandleMouse(tcell.NewEventMouse(tx+1, ty, tcell.WheelDown, 0))
			s.Clear()
			g.DrawOverlay(s)
			if _, _, found := s.Find("VIEWER_TOP"); found {
				t.Fatal("first independent viewer wheel after release did not scroll")
			}
			g.HandleMouse(tcell.NewEventMouse(tx+1, ty, tcell.WheelUp, 0))
			g.HandleMouse(tcell.NewEventMouse(cx+1, cy, tcell.Button1, 0))
			if g.OverlayActive() || g.Row(0)[0] != value {
				t.Fatal("first fresh Close failed or changed the source cell")
			}
		})
	}
}

// TestDataGridRightClickShowsContextMenu confirms right-click on a
// read-only cell (OnActivateCell nil) selects it and opens a context menu
// offering "Show Value", whose action opens the content viewer loaded with
// that cell's full text — and that an editable grid (OnActivateCell set)
// gets no such menu.
func TestDataGridRightClickShowsContextMenu(t *testing.T) {
	g := newCellCursorGrid()
	x := g.colWidths[0] + 2 // inside column 1 ("Deny")
	y := g.rect.Y + 2 + 1   // data row index 1
	g.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button2, tcell.ModNone))
	if !g.ctxMenu.OverlayActive() {
		t.Fatal("right-click on a read-only cell should show a context menu")
	}
	if row, col := g.SelectedCell(); row != 1 || col != 1 {
		t.Fatalf("right-click should select the cell = (%d,%d), want (1,1)", row, col)
	}
	// The pointer, not the menu, chooses: nothing is highlighted yet.
	if h := g.ctxMenu.menu.root().hover; h != -1 {
		t.Errorf("hover = %d after a right-click, want none (-1)", h)
	}
	if len(g.ctxMenu.Items()) != 1 || g.ctxMenu.Items()[0].Label != Strings.ShowValue {
		t.Fatalf("context menu items = %+v, want a single %q item", g.ctxMenu.Items(), Strings.ShowValue)
	}

	g.ctxMenu.Items()[0].Action()
	if !g.viewer.open {
		t.Fatal("activating \"Show Value\" should open the content viewer")
	}
	if g.viewer.title != "Deny" {
		t.Errorf("viewer title = %q, want %q", g.viewer.title, "Deny")
	}
	if got := g.viewer.Text(); got != "[ ]" {
		t.Errorf("viewer text = %q, want the full cell value %q", got, "[ ]")
	}

	// An editable grid (OnActivateCell set) offers no "Show Value" menu —
	// its cells are toggles, not values to view.
	g2 := newCellCursorGrid()
	g2.OnActivateCell = func(row, col int) {}
	g2.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button2, tcell.ModNone))
	if g2.ctxMenu.OverlayActive() {
		t.Error("an editable grid should not show a \"Show Value\" context menu")
	}
}

// TestDataGridCtrlSpaceShowsContextMenu confirms Ctrl+Space, Shift+F10 and
// the Menu key are keyboard equivalents of
// TestDataGridRightClickShowsContextMenu's mouse right-click — same menu,
// positioned at the keyboard-selected cell instead, starting on its first
// item — and that, like the mouse path, an editable grid gets no menu from
// them either.
func TestDataGridCtrlSpaceShowsContextMenu(t *testing.T) {
	for _, key := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyF10, "", tcell.ModShift),
		tcell.NewEventKey(tcell.KeyMenu, "", tcell.ModNone),
	} {
		g := newCellCursorGrid()
		g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)) // col 1
		g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))  // row 1

		if !g.HandleKey(key) {
			t.Fatalf("%s should be consumed", key.Name())
		}
		if !g.ctxMenu.OverlayActive() {
			t.Fatalf("%s on a read-only cell should show a context menu", key.Name())
		}
		if len(g.ctxMenu.Items()) != 1 || g.ctxMenu.Items()[0].Label != Strings.ShowValue {
			t.Fatalf("%s: context menu items = %+v, want a single %q item", key.Name(), g.ctxMenu.Items(), Strings.ShowValue)
		}
		// Opened from the keyboard, it starts on its first item: Enter acts at once.
		if h := g.ctxMenu.menu.root().hover; h != 0 {
			t.Errorf("%s: hover = %d, want the first item (0)", key.Name(), h)
		}

		g2 := newCellCursorGrid()
		g2.OnActivateCell = func(row, col int) {}
		g2.HandleKey(key)
		if g2.ctxMenu.OverlayActive() {
			t.Errorf("an editable grid should not show a \"Show Value\" context menu from %s", key.Name())
		}
	}

	// Plain F10 is not one of them: it is the host's (a menu bar).
	g := newCellCursorGrid()
	g.HandleKey(tcell.NewEventKey(tcell.KeyF10, "", tcell.ModNone))
	if g.ctxMenu.OverlayActive() {
		t.Error("plain F10 opened the context menu")
	}
}

// TestDataGridViewerIsReadOnlyAndSupportsSelection confirms the content
// viewer's embedded Editor rejects typed input (read-only) but still
// supports Select All and reports a selection — satisfying "allows
// selection and copy to clipboard" without allowing edits.
func TestDataGridViewerIsReadOnlyAndSupportsSelection(t *testing.T) {
	g := newCellCursorGrid()
	g.selRow, g.selCol = 1, 0 // "[x]"
	g.openViewer()
	if !g.viewer.open {
		t.Fatal("openViewer should open the viewer")
	}
	before := g.viewer.Text()

	g.HandleKey(tcell.NewEventKey(tcell.KeyRune, "z", tcell.ModNone))
	if got := g.viewer.Text(); got != before {
		t.Errorf("typing into the viewer mutated its text: got %q, want unchanged %q", got, before)
	}

	if g.HasSelection() {
		t.Fatal("HasSelection should be false before any selection is made")
	}
	g.HandleKey(tcell.NewEventKey(tcell.KeyCtrlA, "", tcell.ModNone))
	if !g.HasSelection() {
		t.Fatal("Ctrl+A (Select All) should select the viewer's text")
	}
	if got := g.SelectedText(); got != before {
		t.Errorf("SelectedText() = %q, want the full cell value %q", got, before)
	}

	g.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", tcell.ModNone))
	if g.viewer.open {
		t.Error("Escape should close the content viewer")
	}
	if g.HasSelection() {
		t.Error("HasSelection should be false once the viewer is closed")
	}
}

// newBlockSelectGrid returns a 3-row, 2-column read-only cell-cursor grid
// (no OnActivateCell) — the fixture for the multi-cell block-selection and
// copy tests below.
func newBlockSelectGrid() *DataGrid {
	g := newTestDataGrid()
	g.SetData([]string{"A", "B"}, [][]string{
		{"a0", "b0"},
		{"a1", "b1"},
		{"a2", "b2"},
	})
	g.SetCellCursor(true)
	return g
}

// TestDataGridShiftArrowExtendsBlockSelection confirms Shift+Right then
// Shift+Down grows a block selection from the anchor cell, and that a
// plain (non-Shift) arrow afterward collapses it back to a single cell.
func TestDataGridShiftArrowExtendsBlockSelection(t *testing.T) {
	g := newBlockSelectGrid()
	g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModShift))
	g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModShift))
	if !g.blockSelecting {
		t.Fatal("Shift+Arrow should start a block selection")
	}
	if r0, c0, r1, c1 := g.SelectionBounds(); r0 != 0 || c0 != 0 || r1 != 1 || c1 != 1 {
		t.Fatalf("SelectionBounds() = (%d,%d,%d,%d), want (0,0,1,1)", r0, c0, r1, c1)
	}

	g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	if g.blockSelecting {
		t.Fatal("a plain arrow key should collapse the block selection")
	}
	if row, col := g.SelectedCell(); row != 2 || col != 1 {
		t.Fatalf("SelectedCell() after plain Down = (%d,%d), want (2,1)", row, col)
	}
}

// TestDataGridMouseDragSelectsBlock confirms a Button1 press followed by a
// continued-drag move (same Buttons() mask, no release in between) grows a
// block selection, that a release resets the drag tracker, and that a
// subsequent fresh single-cell click collapses the selection again.
func TestDataGridMouseDragSelectsBlock(t *testing.T) {
	g := newBlockSelectGrid()
	x0, y0 := g.colWidths[0]/2, g.rect.Y+2   // (row 0, col 0)
	x1, y1 := g.colWidths[0]+2, g.rect.Y+2+1 // (row 1, col 1)

	g.HandleMouse(tcell.NewEventMouse(x0, y0, tcell.Button1, tcell.ModNone))
	g.HandleMouse(tcell.NewEventMouse(x1, y1, tcell.Button1, tcell.ModNone))
	if !g.blockSelecting {
		t.Fatal("dragging to a different cell should start a block selection")
	}
	if r0, c0, r1, c1 := g.SelectionBounds(); r0 != 0 || c0 != 0 || r1 != 1 || c1 != 1 {
		t.Fatalf("SelectionBounds() = (%d,%d,%d,%d), want (0,0,1,1)", r0, c0, r1, c1)
	}

	g.HandleMouse(tcell.NewEventMouse(x1, y1, tcell.ButtonNone, tcell.ModNone))
	if g.gestureZone() != nil {
		t.Fatal("the gesture should end on release")
	}

	g.HandleMouse(tcell.NewEventMouse(x0, y0, tcell.Button1, tcell.ModNone))
	if g.blockSelecting {
		t.Fatal("a fresh single-cell click should collapse the block selection")
	}
}

// TestDataGridRightClickBlockSelectionCopy confirms right-clicking inside an
// existing block selection preserves it and offers only "Copy" (no "Show
// Value" — a block has no single cell's value to show), whose action hands
// the whole block's tab/newline-joined text to OnCopyRequest; right-
// clicking outside the block collapses it to the clicked cell and restores
// the usual "Copy"+"Show Value" pair.
func TestDataGridRightClickBlockSelectionCopy(t *testing.T) {
	g := newBlockSelectGrid()
	var copied string
	g.OnCopyRequest = func(text string) { copied = text }

	g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModShift))
	g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModShift))

	x, y := g.colWidths[0]/2, g.rect.Y+2 // inside the (0,0)-(1,1) block
	g.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button2, tcell.ModNone))
	if !g.blockSelecting {
		t.Fatal("right-clicking inside an existing block selection should preserve it")
	}
	items := g.ctxMenu.Items()
	if len(items) != 1 || items[0].Label != "Copy" {
		t.Fatalf("context menu items = %+v, want a single \"Copy\" item", items)
	}
	items[0].Action()
	if want := "a0\tb0\na1\tb1"; copied != want {
		t.Errorf("copied text = %q, want %q", copied, want)
	}

	// End the first physical press before the next independent right-click.
	g.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, tcell.ModNone))
	g.ctxMenu.Hide()
	x2, y2 := g.colWidths[0]+2, g.rect.Y+2+2 // row 2, col 1 — outside the block
	g.HandleMouse(tcell.NewEventMouse(x2, y2, tcell.Button2, tcell.ModNone))
	if g.blockSelecting {
		t.Fatal("right-clicking outside the block should collapse it")
	}
	if row, col := g.SelectedCell(); row != 2 || col != 1 {
		t.Fatalf("SelectedCell() after outside right-click = (%d,%d), want (2,1)", row, col)
	}
	items = g.ctxMenu.Items()
	if len(items) != 2 || items[0].Label != "Copy" || items[1].Label != Strings.ShowValue {
		t.Fatalf("context menu items = %+v, want [Copy, %s]", items, Strings.ShowValue)
	}
}

// TestDataGridGutterHeaderRightClickOffersCopyAll confirms right-clicking
// the row-number gutter's blank header cell offers "Copy All"/"Copy All
// with Headers" only once OnCopyRequest is wired — a grid that hasn't
// opted in shows no menu there at all.
func TestDataGridGutterHeaderRightClickOffersCopyAll(t *testing.T) {
	g := newBlockSelectGrid()
	g.SetRowNumbers(true)
	gw := g.gutterWidth()

	g.HandleMouse(tcell.NewEventMouse(g.rect.X+gw/2, g.rect.Y, tcell.Button2, tcell.ModNone))
	if g.ctxMenu.OverlayActive() {
		t.Fatal("gutter header right-click should show no menu without OnCopyRequest wired")
	}
	g.HandleMouse(tcell.NewEventMouse(g.rect.X+gw/2, g.rect.Y, tcell.ButtonNone, tcell.ModNone))

	var copied string
	g.OnCopyRequest = func(text string) { copied = text }
	g.HandleMouse(tcell.NewEventMouse(g.rect.X+gw/2, g.rect.Y, tcell.Button2, tcell.ModNone))
	if !g.ctxMenu.OverlayActive() {
		t.Fatal("gutter header right-click should show a menu once OnCopyRequest is wired")
	}
	items := g.ctxMenu.Items()
	if len(items) != 2 || items[0].Label != "Copy All" || items[1].Label != "Copy All with Headers" {
		t.Fatalf("context menu items = %+v, want [Copy All, Copy All with Headers]", items)
	}

	items[0].Action()
	if want := "a0\tb0\na1\tb1\na2\tb2"; copied != want {
		t.Errorf("Copy All text = %q, want %q", copied, want)
	}
	items[1].Action()
	if want := "A\tB\na0\tb0\na1\tb1\na2\tb2"; copied != want {
		t.Errorf("Copy All with Headers text = %q, want %q", copied, want)
	}
}

// TestDataGridGutterHeaderMenuAppendsHostItems: OnGridMenuItems' entries
// follow Copy All below a divider, open the menu on their own when copying
// is not wired, and are withheld from a browse-only grid.
func TestDataGridGutterHeaderMenuAppendsHostItems(t *testing.T) {
	g := newBlockSelectGrid()
	g.SetRowNumbers(true)
	gw := g.gutterWidth()
	rightClick := func() {
		g.HandleMouse(tcell.NewEventMouse(g.rect.X+gw/2, g.rect.Y, tcell.ButtonNone, tcell.ModNone))
		g.ctxMenu.Hide()
		g.HandleMouse(tcell.NewEventMouse(g.rect.X+gw/2, g.rect.Y, tcell.Button2, tcell.ModNone))
	}
	g.OnGridMenuItems = func() []MenuItem { return []MenuItem{{Label: "Export Results"}} }

	rightClick()
	if items := g.ctxMenu.Items(); !g.ctxMenu.OverlayActive() || len(items) != 1 || items[0].Label != "Export Results" {
		t.Fatalf("without OnCopyRequest: visible %v, items %+v, want [Export Results]", g.ctxMenu.OverlayActive(), items)
	}

	g.OnCopyRequest = func(string) {}
	rightClick()
	items := g.ctxMenu.Items()
	if len(items) != 4 || items[1].Label != "Copy All with Headers" || !items[2].Divider || items[3].Label != "Export Results" {
		t.Fatalf("items = %+v, want [Copy All, Copy All with Headers, ─, Export Results]", items)
	}

	g.SetBrowseOnly(true)
	rightClick()
	if items := g.ctxMenu.Items(); len(items) != 2 {
		t.Errorf("browse-only items = %+v, want the two Copy All entries only", items)
	}
}

// TestSetMaxCellWidthOverridesClamp confirms a grid that opts into a
// configurable max column width (the query-results grid, via the Options
// dialog's max-cell-length setting) actually gets clamped to it instead of
// the package default.
func TestSetMaxCellWidthOverridesClamp(t *testing.T) {
	g := newTestDataGrid()
	g.SetMaxCellWidth(10)
	g.SetData([]string{"Col"}, [][]string{{strings.Repeat("x", 100)}})
	if g.colWidths[0] != 10 {
		t.Errorf("colWidths[0] = %d, want 10 (SetMaxCellWidth clamp)", g.colWidths[0])
	}
}

// TestDataGridOnShowValueClaimsCell confirms a host that claims the cell via
// OnShowValue gets the column name and full value, and that the built-in
// popup then stays closed — the grid must not show both. A host that
// declines still gets the popup.
func TestDataGridOnShowValueClaimsCell(t *testing.T) {
	g := newCellCursorGrid()
	g.SetSelectedCell(1, 1)
	var gotCol, gotVal string
	gotIdx := -1
	claim := true
	g.OnShowValue = func(col int, column, value string) bool {
		gotIdx, gotCol, gotVal = col, column, value
		return claim
	}

	g.openViewer()
	if gotIdx != 1 || gotCol != "Deny" || gotVal != "[ ]" {
		t.Errorf("OnShowValue got (%d, %q, %q), want (%d, %q, %q)", gotIdx, gotCol, gotVal, 1, "Deny", "[ ]")
	}
	if g.viewer.open {
		t.Error("a claimed cell must not also open the built-in content viewer")
	}

	claim = false
	g.openViewer()
	if !g.viewer.open {
		t.Fatal("a declined cell should fall through to the built-in viewer")
	}
	if got := g.viewer.Text(); got != "[ ]" {
		t.Errorf("viewer text = %q, want %q", got, "[ ]")
	}
}

// TestHostMenuItemsJoinTheCellMenu. A host with actions of its own — the
// Object Explorer Details pane's Delete over the selected rows — contributes
// them through OnMenuItems, and they must arrive in the same menu the built-in
// entries are in, below a divider, on both the mouse and the keyboard route.
// A second menu of the host's own would be drawn outside the grid's overlay and
// would fight the grid's for every keystroke.
func TestHostMenuItemsJoinTheCellMenu(t *testing.T) {
	asked := 0
	g := newCellCursorGrid()
	g.OnMenuItems = func() []MenuItem {
		asked++
		return []MenuItem{{Label: "Delete..."}}
	}

	x := g.colWidths[0] + 2
	y := g.rect.Y + 2 + 1
	g.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button2, tcell.ModNone))

	if len(g.ctxMenu.Items()) != 3 {
		t.Fatalf("menu items = %+v, want Show Value, a divider and the host's entry", g.ctxMenu.Items())
	}
	if g.ctxMenu.Items()[0].Label != Strings.ShowValue {
		t.Errorf("first item = %q, want the built-in %q still first", g.ctxMenu.Items()[0].Label, Strings.ShowValue)
	}
	if !g.ctxMenu.Items()[1].Divider {
		t.Error("the host's entries are not separated from the built-in ones")
	}
	if g.ctxMenu.Items()[2].Label != "Delete..." {
		t.Errorf("last item = %q, want the host's entry", g.ctxMenu.Items()[2].Label)
	}

	// Asked again on the next opening, not cached: the entry describes the
	// selection, and the selection changes between openings.
	g.ctxMenu.Hide()
	g.HandleKey(tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModCtrl))
	if !g.ctxMenu.OverlayActive() {
		t.Fatal("Ctrl+Space did not open the menu")
	}
	if asked != 2 {
		t.Errorf("OnMenuItems was asked %d times over two openings, want 2", asked)
	}
}

// A host that contributes nothing must leave the menu exactly as it was — no
// trailing divider under the built-in entries.
func TestAHostContributingNothingLeavesTheMenuAlone(t *testing.T) {
	g := newCellCursorGrid()
	g.OnMenuItems = func() []MenuItem { return nil }
	g.HandleKey(tcell.NewEventKey(tcell.KeyRune, " ", tcell.ModCtrl))
	if len(g.ctxMenu.Items()) != 1 || g.ctxMenu.Items()[0].Label != Strings.ShowValue {
		t.Fatalf("menu items = %+v, want the built-in entry alone", g.ctxMenu.Items())
	}
}
