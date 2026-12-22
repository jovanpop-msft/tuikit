package controls

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

// A grid scrolled right drops the scroll once every column fits: no scrollbar
// is drawn then, so leading columns left hidden have nothing to say they are
// there. Bounding the scroll by the column count alone kept them hidden when
// the panel was widened, the columns narrowed or narrower rows arrived.
func TestDataGridDropsTheScrollOnceEveryColumnFits(t *testing.T) {
	cols := []string{"Name", "Owner", "Comment"}
	wide := [][]string{{"alpha", "someone_with_a_name", "a comment of some length"}}
	narrow := [][]string{{"alpha", "me", "x"}}
	scrolled := func(t *testing.T) *DataGrid {
		t.Helper()
		g := NewDataGrid()
		g.SetBounds(0, 0, 30, 10)
		g.SetData(cols, wide)
		g.SetCellCursor(true)
		g.SetSelectedCell(0, 2)
		g.SetScroll(0, 1)
		if g.scrollCol != 1 {
			t.Fatalf("scrollCol = %d, want 1", g.scrollCol)
		}
		return g
	}
	scr := tuikittest.NewScreen(100, 12)
	for name, change := range map[string]func(*DataGrid){
		"widened": func(g *DataGrid) { g.SetBounds(0, 0, 100, 10) },
		"widened, last column filling beside a scrollbar": func(g *DataGrid) {
			g.SetFillLastColumn(true)
			rows := make([][]string, 40)
			for i := range rows {
				rows[i] = wide[0]
			}
			g.SetDataPreservingView(cols, rows)
			g.SetBounds(0, 0, 100, 10)
		},
		"narrower rows": func(g *DataGrid) { g.SetDataPreservingView(cols, narrow) },
		"cells narrowed in place": func(g *DataGrid) {
			row := g.Row(0)
			old := [3]string(row)
			copy(row, narrow[0])
			g.RefreshColumnWidths()
			g.Draw(scr)
			copy(row, old[:])
		},
		"columns dragged narrower": func(g *DataGrid) {
			// Owner's right edge, then Comment's, off the right of the view until
			// Owner has shrunk.
			for i := 1; i < 3; i++ {
				x := -1
				for j := 1; j <= i; j++ {
					x += g.colWidths[j]
				}
				g.HandleMouse(tcell.NewEventMouse(x, 0, tcell.Button1, tcell.ModNone))
				g.HandleMouse(tcell.NewEventMouse(x-40, 0, tcell.Button1, tcell.ModNone))
				if g.scrollCol != 1 {
					t.Error("the scroll moved under a held separator")
				}
				g.HandleMouse(tcell.NewEventMouse(x-40, 0, tcell.ButtonNone, tcell.ModNone))
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := scrolled(t)
			change(g)
			if g.scrollCol != 0 {
				t.Errorf("scrollCol = %d (widths %v in %d), want 0", g.scrollCol, g.colWidths, g.rect.W)
			}
		})
	}

	// Still too narrow: the scroll stays.
	g := scrolled(t)
	g.SetBounds(0, 0, 34, 10)
	if g.scrollCol != 1 {
		t.Errorf("scrollCol = %d on a grid whose columns do not fit, want 1", g.scrollCol)
	}
	// Not laid out yet: nothing fits or fails to.
	g.SetBounds(0, 0, 0, 0)
	if g.scrollCol != 1 {
		t.Errorf("scrollCol = %d without a width, want 1", g.scrollCol)
	}
}
