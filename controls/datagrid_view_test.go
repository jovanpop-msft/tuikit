package controls

import (
	"errors"
	"slices"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

func TestDataGridSourceRowFollowsNativeOrderAndRetiresWithSource(t *testing.T) {
	grid := NewDataGrid()
	rows := SliceRowSource{{"Beta"}, {"Alpha"}, {"Gamma"}}
	grid.SetView(GridData{Columns: []string{"Name"}, Rows: rows, Sortable: true})
	check := func(want []int) {
		t.Helper()
		if grid.SourceRow(-1) != -1 || grid.SourceRow(len(want)) != -1 {
			t.Fatal("an invalid displayed row mapped to source data")
		}
		for row, source := range want {
			if got := grid.SourceRow(row); got != source || grid.Row(row)[0] != rows[source][0] {
				t.Fatalf("displayed row %d maps to %d, want %d", row, got, source)
			}
		}
	}
	check([]int{0, 1, 2})
	grid.SortByColumn(0)
	check([]int{1, 0, 2})
	grid.SortByColumn(0)
	check([]int{2, 0, 1})
	grid.SetSort(GridSort{})
	check([]int{0, 1, 2})
	grid.SortByColumn(0)
	grid.SetSource([]string{"Name"}, rows)
	check([]int{0, 1, 2})
	grid.SetError(errors.New("unavailable"))
	if grid.SourceRow(0) != -1 {
		t.Fatal("an error row mapped to application data")
	}
}

func TestDataGridCanSortGatesHeaderAndCapturedMenuActions(t *testing.T) {
	grid := NewDataGrid()
	grid.SetBounds(0, 0, 60, 12)
	grid.SetView(GridData{Columns: []string{"Name"},
		Rows: SliceRowSource{{"Beta"}, {"Alpha"}}, Sortable: true})
	enabled, changes := true, 0
	grid.CanSort = func() bool { return enabled }
	grid.OnSortChanged = func(GridSort) { changes++ }
	menu := grid.SortMenuItems()
	grid.OnMenuItems = func() []MenuItem { return []MenuItem{{Label: "Domain action"}} }
	items := grid.cellContextMenuItems()
	found := false
	for i, item := range items {
		if item.Label == "Domain action" {
			found = true
			if i == 0 || !items[i-1].Divider {
				t.Fatal("native sorting and application actions lost their menu separator")
			}
		}
	}
	if !found {
		t.Fatal("native sorting hid the application's menu actions")
	}
	enabled = false
	grid.HandleMouse(tuikittest.Press(2, 0))
	grid.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	menu[1].Action()
	if changes != 0 || grid.Row(0)[0] != "Beta" || len(grid.SortMenuItems()) != 0 || menu[1].Enabled() {
		t.Fatal("disabled sorting remained reachable through a header or captured menu")
	}
	grid.SetSort(GridSort{Column: "Name", Descending: true})
	if changes != 0 || grid.Sort() != (GridSort{Column: "Name", Descending: true}) {
		t.Fatal("user eligibility blocked programmatic sort restoration or notified its owner")
	}
	enabled = true
	grid.HandleMouse(tuikittest.Press(2, 0))
	grid.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if changes != 1 || grid.Row(0)[0] != "Alpha" {
		t.Fatal("re-enabled header did not resume the native order")
	}
}

func TestDataGridViewRefreshUsesStableKeyAndBorrowsRows(t *testing.T) {
	grid := NewDataGrid()
	grid.SetCellCursor(true)
	grid.SetBounds(0, 0, 60, 12)
	type key struct{ Scope, Name string }
	install := func(rows [][]string) {
		grid.SetView(GridData{
			Columns: []string{"Scope", "Name", "State"}, Rows: SliceRowSource(rows),
			RowKey: func(i int) any { return key{rows[i][0], rows[i][1]} }, Sortable: true,
		})
	}
	old := [][]string{{"TABLE", "Alpha", "GRANT"}, {"TABLE", "Beta", "DENY"}}
	install(old)
	if grid.perm != nil || &grid.Row(0)[0] != &old[0][0] {
		t.Fatal("unsorted presentation allocated an identity order or copied cells")
	}
	shown := grid.rows.(SliceRowSource)
	if &shown[0] != &old[0] {
		t.Fatal("unsorted presentation copied the outer row slice")
	}
	grid.SetSelectedCell(1, 2)
	grid.SetColumnWidth(1, 25)
	calls := 0
	grid.rowKey = func(i int) any { calls++; return key{old[i][0], old[i][1]} }
	updated := [][]string{{"TABLE", "Beta", "GRANT"}, {"TABLE", "Alpha", "DENY"}}
	install(updated)
	if calls != 1 {
		t.Fatalf("refresh captured %d old row keys, want only the cursor's", calls)
	}
	if row, col := grid.SelectedCell(); row != 0 || col != 2 || grid.ColumnWidthOverrides()[1] != 25 {
		t.Fatal("refresh lost logical cursor or dragged width")
	}
	if &grid.Row(0)[0] != &updated[0][0] {
		t.Fatal("replacement copied borrowed row cells")
	}
}

func TestDataGridViewSortKeepsMarksAndUsesSharedMenu(t *testing.T) {
	grid := NewDataGrid()
	grid.SetCellCursor(true)
	grid.SetBounds(0, 0, 60, 12)
	rows := [][]string{{"Beta"}, {"Alpha"}, {"Gamma"}}
	grid.SetView(GridData{Columns: []string{"Name"},
		Rows:   &prefixedGridRows{SliceRowSource: rows, prefix: "/"},
		RowKey: func(i int) any { return rows[i][0] }, Sortable: true})
	grid.SetSelectedCell(0, 0)
	grid.setMarkedRows([]int{0, 2})
	grid.ShowText("Old", "old snapshot")
	grid.SetStatus("Loading...")
	changes := 0
	grid.OnSortChanged = func(order GridSort) { changes++ }
	grid.SortByColumn(0)
	if changes != 1 || grid.OverlayActive() || grid.Row(grid.SelectedRow())[0] != "Beta" || grid.Status() != "Loading..." {
		t.Fatal("header sort lost cursor/status, retained an old popup or missed notification")
	}
	if grid.rows.(CellPrefixSource).CellPrefix(1, 0) != "/" || grid.Row(1)[0] != "Beta" {
		t.Fatal("sorting lost source decoration or changed raw cell data")
	}
	var selected []string
	for _, row := range grid.SelectedRows() {
		selected = append(selected, grid.Row(row)[0])
	}
	if !slices.Equal(selected, []string{"Beta", "Gamma"}) {
		t.Fatalf("marks followed indices rather than rows: %v", selected)
	}
	menu := grid.SortMenuItems()
	menu[1].Action()
	if changes != 2 || grid.Row(0)[0] != "Gamma" {
		t.Fatal("context sort did not use the same presentation model")
	}
	grid.SetView(GridData{Columns: []string{"Property", "Value"},
		Rows: SliceRowSource{{"Name", "Beta"}}, FillLastColumn: true})
	grid.SortByColumn(0)
	if len(grid.SortMenuItems()) != 0 || changes != 2 {
		t.Fatal("a nonsortable property view offered sort actions")
	}
}

func TestDataGridRawSettersRetireNativeView(t *testing.T) {
	columns, rows := []string{"Name"}, SliceRowSource{{"Replacement"}}
	for name, replace := range map[string]func(*DataGrid){
		"source":      func(g *DataGrid) { g.SetSource(columns, rows) },
		"data":        func(g *DataGrid) { g.SetData(columns, rows) },
		"preserving":  func(g *DataGrid) { g.SetSourcePreservingView(columns, rows) },
		"keyed":       func(g *DataGrid) { g.SetSourcePreservingViewKeyed(columns, columns, rows) },
		"selection":   func(g *DataGrid) { g.SetSourceKeepingSelection(columns, rows) },
		"keyed-marks": func(g *DataGrid) { g.SetSourceKeepingSelectionKeyed(columns, columns, rows) },
		"reordered":   func(g *DataGrid) { g.SetSourceReordered(columns, rows, nil, nil) },
		"error":       func(g *DataGrid) { g.SetError(errors.New("unavailable")) },
	} {
		t.Run(name, func(t *testing.T) {
			grid := NewDataGrid()
			grid.SetBounds(0, 0, 60, 12)
			grid.SetView(GridData{Columns: columns, Rows: SliceRowSource{{"Beta"}, {"Alpha"}}, Sortable: true})
			grid.SetSort(GridSort{Column: "Name"})
			grid.ShowText("Old", "stale snapshot")
			grid.ctxMenu.Show(1, 1, []MenuItem{{Label: "Old action"}})
			changes := 0
			grid.OnSourceChanging = func() {
				changes++
				if grid.Row(0)[0] != "Alpha" {
					t.Fatal("source-change hook ran after replacement")
				}
			}
			replace(grid)
			if changes != 1 || grid.OverlayActive() || grid.Data().Rows != nil || grid.perm != nil {
				t.Fatal("raw setter bypassed cleanup or retained a stale native source")
			}
			installed := grid.Row(0)[0]
			grid.SortByColumn(0)
			if grid.Row(0)[0] != installed || len(grid.SortMenuItems()) != 0 {
				t.Fatal("native sorting resurrected a retired source")
			}
			grid.OnSourceChanging = nil
			grid.SetView(GridData{Columns: columns, Rows: rows, Sortable: true})
			if grid.Sort() != (GridSort{Column: "Name"}) || grid.Row(0)[0] != "Replacement" {
				t.Fatal("native view could not resume with its remembered order")
			}
		})
	}
}

func TestDataGridNativeSortUsesHeaderAndContextMenu(t *testing.T) {
	grid := NewDataGrid()
	grid.SetCellCursor(true)
	grid.SetBounds(0, 0, 60, 12)
	grid.SetView(GridData{Columns: []string{"Name"}, Rows: SliceRowSource{{"Beta"}, {"Alpha"}}, Sortable: true})
	changes := 0
	grid.OnSortChanged = func(GridSort) { changes++ }
	for range 3 {
		grid.HandleMouse(tuikittest.Press(2, 0))
	}
	if changes != 1 || grid.Row(0)[0] != "Alpha" {
		t.Fatal("native header sort was not wired or repeated during a hold")
	}
	grid.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	grid.HandleMouse(tuikittest.Press(2, 3))
	grid.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if grid.SelectedRow() != 1 {
		t.Fatal("header sort stranded the next fresh row press")
	}
	for _, item := range grid.cellContextMenuItems() {
		if item.Label == Strings.SortDescending {
			item.Action()
			if changes != 2 || grid.Row(0)[0] != "Beta" {
				t.Fatal("native menu did not share the header's sort state")
			}
			return
		}
	}
	t.Fatal("native context menu omitted sort actions")
}

func TestDataGridNativeSortDistinguishesRepeatedHeaders(t *testing.T) {
	data := GridData{Columns: []string{"Name", "Name"},
		Rows: SliceRowSource{{"Alpha", "Zeta"}, {"Beta", "Alpha"}, {"Gamma", "Beta"}}, Sortable: true}
	for _, action := range []string{"column", "menu"} {
		t.Run(action, func(t *testing.T) {
			grid := NewDataGrid()
			grid.SetCellCursor(true)
			grid.SetBounds(0, 0, 60, 12)
			grid.SetView(data)
			grid.SetSort(GridSort{Column: "Name"})
			switch action {
			case "column":
				grid.SortByColumn(1)
			case "menu":
				grid.SetSelectedCell(0, 1)
				menu := grid.SortMenuItems()
				if !menu[0].Enabled() {
					t.Fatal("sorting the first column disabled the second column's ascending action")
				}
				menu[0].Action()
			}
			if grid.Row(0)[0] != "Beta" || grid.sortCol != 1 {
				t.Fatalf("second header sorted another column: first row %v, indicator %d",
					grid.Row(0), grid.sortCol)
			}
			restored := NewDataGrid()
			restored.SetSort(grid.Sort())
			restored.SetView(data)
			if restored.Row(0)[0] != "Beta" || restored.sortCol != 1 {
				t.Fatal("remembered order lost the repeated column's identity")
			}
			restored.SetView(GridData{Columns: []string{"Name"},
				Rows: SliceRowSource{{"Alpha"}, {"Beta"}}, Sortable: true})
			if restored.Row(0)[0] != "Alpha" || restored.sortCol != -1 {
				t.Fatal("a missing occurrence silently sorted the first matching header")
			}
			restored.SetView(data)
			if restored.Row(0)[0] != "Beta" || restored.sortCol != 1 {
				t.Fatal("restoring repeated headers did not restore their remembered order")
			}
			grid.SortByColumn(0)
			if grid.Row(0)[0] != "Alpha" || grid.sortCol != 0 {
				t.Fatal("switching repeated columns toggled the other column's direction")
			}
		})
	}
}
