package propsheet

import (
	"errors"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
)

func TestStaticBlockBindGridFollowsSourceSelectionAndClears(t *testing.T) {
	grid := controls.NewDataGrid()
	grid.SetSort(controls.GridSort{Column: "Name"})
	grid.SetView(controls.GridData{
		Columns: []string{"Name"}, Rows: controls.SliceRowSource{{"Beta"}, {"Alpha"}}, Sortable: true,
	})
	first, second := Static("Name", ""), Static("Extra", "")
	block := NewStaticBlock(first, second)
	calls := 0
	refresh := block.BindGrid(grid, func(row int) []string {
		calls++
		if row == 0 {
			return []string{"Beta details", "Beta only"}
		}
		return []string{"Alpha details"}
	})
	if first.Value() != "Alpha details" || second.Value() != "" {
		t.Fatal("initial details did not use the sorted source identity")
	}
	grid.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	if first.Value() != "Beta details" || second.Value() != "Beta only" {
		t.Fatal("native navigation did not follow the source row")
	}
	grid.HandleKey(tcell.NewEventKey(tcell.KeyUp, "", tcell.ModNone))
	if first.Value() != "Alpha details" || second.Value() != "" {
		t.Fatal("short projection retained the previous record's extra fields")
	}
	before := calls
	grid.SetData([]string{"Name"}, nil)
	refresh()
	if first.Value() != "" || second.Value() != "" || calls != before {
		t.Fatal("empty replacement retained details or projected an invalid record")
	}
	grid.SetError(errors.New("unavailable"))
	refresh()
	if first.Value() != "" || second.Value() != "" || calls != before {
		t.Fatal("an error row projected a catalog record")
	}
	grid.SetData([]string{"Name"}, [][]string{{"restored"}})
	refresh()
	if first.Value() != "Beta details" {
		t.Fatal("binding did not recover after empty/error replacement")
	}
}

// TestStaticBlockSetFillsAndClears: Set fills rows in order, a short list
// clears the rest, and no values clears every row, so no row keeps describing
// the item the selection left.
func TestStaticBlockSetFillsAndClears(t *testing.T) {
	a, b, c := Static("A", ""), Static("B", ""), Static("C", "")
	block := NewStaticBlock(a, b, c)

	block.Set("1", "2", "3")
	if a.Value() != "1" || b.Value() != "2" || c.Value() != "3" {
		t.Fatalf("after Set(1,2,3): %q %q %q", a.Value(), b.Value(), c.Value())
	}
	block.Set("x")
	if a.Value() != "x" || b.Value() != "" || c.Value() != "" {
		t.Errorf("after Set(x): %q %q %q, want x and two blanks", a.Value(), b.Value(), c.Value())
	}
	block.Set("1", "2", "3")
	block.Set()
	for i, r := range []*StaticRow{a, b, c} {
		if r.Value() != "" {
			t.Errorf("row %d = %q after Set(), want blank", i, r.Value())
		}
	}
}
