package controls

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

func TestDataGridCellTooltipShowsFullClippedValueWithoutTakingInput(t *testing.T) {
	const value = "SELECT very_long_command FROM warehouse_table LAST_TOKEN"
	g := NewDataGrid()
	g.SetBounds(2, 2, 40, 8)
	g.SetMaxCellWidth(12)
	g.SetCellCursor(true)
	g.SetData([]string{"sql text"}, [][]string{{"first"}, {value}})
	s := tuikittest.NewScreen(100, 25)
	s.Fill('~', tcell.StyleDefault)
	blank := s.Snapshot()
	hover := tcell.NewEventMouse(4, 5, tcell.ButtonNone, 0)
	g.HandleMouse(hover)
	g.DrawOverlay(s)
	if s.Snapshot() != blank {
		t.Fatal("cell tooltips must be opt-in")
	}
	g.SetCellTooltips(true)
	if g.HandleMouse(hover) {
		t.Fatal("a cell hover claimed input")
	}
	g.DrawOverlay(s)
	if !strings.Contains(s.Snapshot(), "LAST_TOKEN") {
		t.Fatalf("tooltip lost the clipped value: %s", s.Snapshot())
	}
	if g.OverlayActive() || g.Focused() || g.SelectedRow() != 0 {
		t.Fatal("tooltip changed focus, selection or overlay input routing")
	}
	g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))
	s.Fill('~', tcell.StyleDefault)
	g.DrawOverlay(s)
	if s.Snapshot() != blank {
		t.Fatal("a value that fits showed a tooltip")
	}
}

func TestDataGridCellTooltipCanBeSuppressedForOneColumn(t *testing.T) {
	g := NewDataGrid()
	g.SetBounds(2, 2, 40, 8)
	g.SetMaxCellWidth(12)
	g.SetData([]string{"resource", "sql text"}, [][]string{{"OBJECT: 27:532353111:0", "SELECT long_command SQL_END"}})
	g.SetCellTooltips(true)
	g.CanShowCellTooltip = func(_, col int) bool { return col != 0 }
	for _, tc := range []struct {
		x    int
		want string
	}{{4, ""}, {4 + g.colWidths[0], "SQL_END"}} {
		g.HandleMouse(tcell.NewEventMouse(tc.x, 4, tcell.ButtonNone, 0))
		if got := g.cellTooltipText(); got != "" && tc.want == "" || !strings.Contains(got, tc.want) {
			t.Fatalf("tooltip at %d = %q, want %q", tc.x, got, tc.want)
		}
	}
	g.CanShowCellTooltip = nil
	g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))
	if g.cellTooltipText() == "" {
		t.Fatal("nil filter did not preserve the ordinary clipped-cell preview")
	}
}

func TestDataGridCellTooltipUsesVisibleGeometryAndDisplayWidth(t *testing.T) {
	for _, tc := range []struct {
		name, value, want string
		width, cap        int
	}{
		{"viewport clipped", "SELECT another_command LAST_TOKEN", "LAST_TOKEN", 12, 100},
		{"wide characters", "日本語日本語終端", "終端", 30, 12},
		{"multiline", "FIRST_LINE\nSECOND_LINE", "SECOND_LINE", 35, 40},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(60, 12, tc.width, 8)
			g.SetMaxCellWidth(tc.cap)
			g.SetData([]string{"text"}, [][]string{{tc.value}})
			g.SetCellTooltips(true)
			g.HandleMouse(tcell.NewEventMouse(62, 14, tcell.ButtonNone, 0))
			s := tuikittest.NewScreen(80, 20)
			g.DrawOverlay(s)
			if !strings.Contains(s.Snapshot(), tc.want) {
				t.Fatalf("tooltip not visible near screen edge: %s", s.Snapshot())
			}
		})
	}
}

func TestDataGridCellTooltipClearsWithInteractionAndSourceChanges(t *testing.T) {
	for _, tc := range []struct {
		name string
		act  func(*DataGrid)
	}{
		{"key", func(g *DataGrid) { g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0)) }},
		{"wheel", func(g *DataGrid) { g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.WheelDown, 0)) }},
		{"press", func(g *DataGrid) { g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.Button1, 0)) }},
		{"leave", func(g *DataGrid) { g.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0)) }},
		{"resize", func(g *DataGrid) { g.SetBounds(2, 2, 50, 9) }},
		{"source", func(g *DataGrid) { g.SetData([]string{"text"}, [][]string{{"replacement"}}) }},
		{"scroll", func(g *DataGrid) { g.SetScroll(1, 0) }},
		{"disabled", func(g *DataGrid) { g.SetCellTooltips(false) }},
		{"host hides", func(g *DataGrid) { g.ClearCellTooltip() }},
		{"separator", func(g *DataGrid) {
			g.HandleMouse(tcell.NewEventMouse(2+g.colWidths[0]-1, 4, tcell.ButtonNone, 0))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(2, 2, 40, 8)
			g.SetMaxCellWidth(12)
			g.SetData([]string{"text"}, [][]string{{strings.Repeat("long value ", 4)}})
			g.SetCellTooltips(true)
			g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))
			if g.cellTooltipText() == "" {
				t.Fatal("fixture did not expose a clipped value")
			}
			tc.act(g)
			s := tuikittest.NewScreen(80, 20)
			s.Fill('~', tcell.StyleDefault)
			blank := s.Snapshot()
			g.DrawOverlay(s)
			if s.Snapshot() != blank {
				t.Fatal("stale tooltip remained after interaction")
			}
		})
	}
}

func TestDataGridCellTooltipHonorsScrollNullsAndOpenViewer(t *testing.T) {
	g := NewDataGrid()
	g.SetBounds(2, 2, 35, 7)
	g.SetMaxCellWidth(12)
	g.SetRowNumbers(true)
	g.SetData([]string{"hidden", "text"}, [][]string{
		{"hidden", "first"}, {"hidden", "SELECT long_command LAST_TOKEN"},
	})
	g.SetCellTooltips(true)
	g.SetScroll(0, 1)
	g.HandleMouse(tcell.NewEventMouse(2+g.gutterWidth()+2, 5, tcell.ButtonNone, 0))
	if !strings.Contains(g.cellTooltipText(), "LAST_TOKEN") {
		t.Fatal("hover did not honor horizontal scroll and row-number gutter")
	}
	g.SetSelectedCell(1, 1)
	g.ShowValue()
	if !g.OverlayActive() || g.cellTooltipText() != "" {
		t.Fatal("hover drew over the full-value viewer")
	}
	g.viewer.Close()
	g.SetSource([]string{"text"}, nullTooltipRows{SliceRowSource{{strings.Repeat("null placeholder ", 4)}}})
	g.HandleMouse(tcell.NewEventMouse(2+g.gutterWidth()+2, 4, tcell.ButtonNone, 0))
	if g.cellTooltipText() != "" {
		t.Fatal("SQL NULL showed a text tooltip")
	}
	g.SetBounds(0, 0, 2, 2)
	g.DrawOverlay(tuikittest.NewScreen(2, 2))
}

func TestDataGridCellTooltipHandlesMinimumScreenHeight(t *testing.T) {
	for _, tc := range []struct {
		name   string
		height int
	}{
		{"four rows", 4},
		{"five rows", 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(0, 0, 40, tc.height)
			g.SetMaxCellWidth(12)
			g.SetData([]string{"sql text"}, [][]string{{strings.Repeat("long command ", 12)}})
			g.SetCellTooltips(true)
			g.HandleMouse(tcell.NewEventMouse(2, 2, tcell.ButtonNone, 0))
			if g.cellTooltipText() == "" {
				t.Fatal("fixture did not expose a clipped value")
			}
			s := tuikittest.NewScreen(80, tc.height)
			blank := s.Snapshot()
			g.DrawOverlay(s)
			if tc.height == 4 {
				if s.Snapshot() != blank {
					t.Fatal("tooltip drew without room for a preview line")
				}
				return
			}
			left, top, ok := s.Find("┌")
			right, bottom, end := s.Find("┘")
			if !ok || !end || right <= left || bottom-top != 2 || !strings.Contains(s.Snapshot(), "…") {
				t.Fatalf("one-line tooltip did not fit the screen: %s", s.Snapshot())
			}
		})
	}
}

func TestDataGridCellTooltipBoundsPreviewWithoutTruncatingCopy(t *testing.T) {
	value := strings.Repeat("long_command ", 5000) + "LAST_TOKEN"
	g := NewDataGrid()
	g.SetBounds(2, 2, 40, 8)
	g.SetMaxCellWidth(12)
	g.SetCellCursor(true)
	g.SetData([]string{"sql text"}, [][]string{{value}})
	g.SetCellTooltips(true)
	g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))
	s := tuikittest.NewScreen(80, 20)
	g.DrawOverlay(s)
	if !strings.Contains(s.Snapshot(), "…") || strings.Contains(s.Snapshot(), "LAST_TOKEN") {
		t.Fatal("oversized preview did not indicate that more text is available")
	}
	if g.SelectedCellsText() != value {
		t.Fatal("hover preview truncated the actual copied cell value")
	}
}

func TestDataGridCellTooltipStaysSmallOnTallScreens(t *testing.T) {
	for _, value := range []string{
		strings.Repeat("line\n", 12) + "LAST_TOKEN",
		strings.Repeat("x", 400) + "LAST_TOKEN",
		strings.Repeat("界", 401) + "LAST_TOKEN",
	} {
		g := NewDataGrid()
		g.SetBounds(2, 2, 40, 8)
		g.SetMaxCellWidth(12)
		g.SetCellCursor(true)
		g.SetData([]string{"sql text"}, [][]string{{value}})
		g.SetCellTooltips(true)
		g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))
		s := tuikittest.NewScreen(120, 80)
		g.DrawOverlay(s)
		frame := s.Snapshot()
		height := 0
		for _, line := range strings.Split(frame, "\n") {
			if strings.TrimSpace(line) != "" {
				height++
			}
		}
		if height > 8 || !strings.Contains(frame, "…") || strings.Contains(frame, "LAST_TOKEN") {
			t.Fatalf("tooltip exceeded its six-line preview: %s", frame)
		}
		if g.SelectedCellsText() != value {
			t.Fatal("small preview truncated Copy")
		}
		g.ShowValue()
		g.viewer.SelectAll()
		if g.viewer.SelectedText() != value {
			t.Fatal("small preview truncated the scrollable full-value viewer")
		}
	}
}

type nullTooltipRows struct{ SliceRowSource }

func (nullTooltipRows) IsNull(_, _ int) bool { return true }

var _ NullSource = nullTooltipRows{}

type explainedTooltipRows struct{ SliceRowSource }

func (explainedTooltipRows) CellTooltip(row, col int) string {
	if row == 0 && col == 0 {
		return "Waiting for another transaction to finish."
	}
	return ""
}

type altTextTooltipRows struct {
	explainedTooltipRows
	hints map[[2]int]CellAltText
}

func (s altTextTooltipRows) CellAltText(row, col int) (CellAltText, bool) {
	hint, ok := s.hints[[2]int{row, col}]
	return hint, ok
}

type prefixedAltTextTooltipRows struct{ altTextTooltipRows }

func (prefixedAltTextTooltipRows) CellPrefix(_, _ int) string { return "├─ " }

func TestDataGridCellTooltipCountsRightAlignmentPadding(t *testing.T) {
	for _, source := range []struct {
		name string
		rows RowSource
	}{
		{"raw", SliceRowSource{{"51"}}},
		{"declared", altTextTooltipRows{
			explainedTooltipRows: explainedTooltipRows{SliceRowSource{{"51"}}},
			hints:                map[[2]int]CellAltText{{0, 0}: {IfClipped: true}},
		}},
	} {
		for _, tc := range []struct {
			name  string
			width int
			align ColumnAlign
			want  string
		}{
			{"hidden right value", 30, AlignRight, "51"},
			{"partially hidden right value", 21, AlignRight, "51"},
			{"visible right value", 18, AlignRight, ""},
			{"visible left value in clipped column", 30, AlignLeft, ""},
		} {
			t.Run(source.name+"/"+tc.name, func(t *testing.T) {
				g := NewDataGrid()
				g.SetBounds(100, 19, 20, 6)
				g.SetCellCursor(true)
				g.SetCellTooltips(true)
				g.SetSource([]string{"number"}, source.rows)
				g.SetColumnWidth(0, tc.width)
				g.SetColumnAlignments([]ColumnAlign{tc.align})
				s := tuikittest.NewScreen(120, 26)
				g.Draw(s)
				line := strings.Split(s.Snapshot(), "\n")[21]
				if visible := strings.Contains(line, "51"); visible != (tc.want == "") {
					t.Fatalf("fixture rendered unexpected cell visibility: %q", line)
				}
				g.HandleMouse(tcell.NewEventMouse(102, 21, tcell.ButtonNone, 0))
				if got := g.cellTooltipText(); got != tc.want {
					t.Fatalf("tooltip = %q, want %q; rendered cell: %q", got, tc.want, line)
				}
				g.DrawOverlay(s)
				if shown := strings.Contains(s.Snapshot(), "│51│"); shown != (tc.want != "") {
					t.Fatalf("tooltip rendering disagrees with clipping: %s", s.Snapshot())
				}
				if copied, ok := g.ClipboardCopyText(); !ok || copied != "51" {
					t.Fatalf("clipping changed raw copy: %q, %v", copied, ok)
				}
			})
		}
	}
}

func TestDataGridCellAltTextCountsDisplayPrefix(t *testing.T) {
	g := NewDataGrid()
	g.SetBounds(2, 2, 40, 8)
	g.SetCellTooltips(true)
	g.SetSource([]string{"id"}, prefixedAltTextTooltipRows{altTextTooltipRows{
		explainedTooltipRows: explainedTooltipRows{SliceRowSource{{"51"}}},
		hints:                map[[2]int]CellAltText{{0, 0}: {IfClipped: true}},
	}})
	for _, tc := range []struct {
		width int
		want  string
	}{{7, ""}, {6, "51"}} {
		g.SetColumnWidth(0, tc.width)
		g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))
		if got := g.cellTooltipText(); got != tc.want {
			t.Fatalf("width %d: tooltip = %q, want %q", tc.width, got, tc.want)
		}
	}
	if got, ok := core.ClipboardCopyText(g); !ok || got != "51" {
		t.Fatal("display-prefix clipping decorated the copied identity")
	}
}

func TestDataGridCellAltText(t *testing.T) {
	for _, tc := range []struct {
		name, value, want string
		hint              CellAltText
	}{
		{"explanation fits", "S", "Waiting for a shared lock.", CellAltText{Text: "Waiting for a shared lock."}},
		{"disabled overrides explanation", "S", "", CellAltText{}},
		{"preview fits", "S", "", CellAltText{IfClipped: true}},
		{"preview clipped", "a sufficiently long cell value", "a sufficiently long cell value", CellAltText{IfClipped: true}},
		{"alternative fits", "S", "", CellAltText{Text: "alternative", IfClipped: true}},
		{"alternative clipped", "a sufficiently long cell value", "alternative", CellAltText{Text: "alternative", IfClipped: true}},
		{"default Unicode limit", strings.Repeat("界", 340), strings.Repeat("界", 300) + "…", CellAltText{IfClipped: true}},
		{"custom limit", strings.Repeat("界", 30), strings.Repeat("界", 12) + "…", CellAltText{IfClipped: true, MaxChars: 12}},
		{"extended limit", "S", strings.Repeat("x", 410) + "AFTER_400_END", CellAltText{Text: strings.Repeat("x", 410) + "AFTER_400_END", MaxChars: 450}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(2, 2, 40, 8)
			g.SetMaxCellWidth(12)
			g.SetCellCursor(true)
			g.SetCellTooltips(true)
			g.SetSource([]string{"value"}, altTextTooltipRows{
				explainedTooltipRows: explainedTooltipRows{SliceRowSource{{tc.value}}},
				hints:                map[[2]int]CellAltText{{0, 0}: tc.hint},
			})
			g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))
			if got := g.cellTooltipText(); got != tc.want {
				t.Fatalf("tooltip = %q, want %q", got, tc.want)
			}
			s := tuikittest.NewScreen(100, 25)
			g.DrawOverlay(s)
			if tc.name == "extended limit" && !strings.Contains(s.Snapshot(), "AFTER_400_END") {
				t.Fatal("drawing silently reapplied the old preview limit")
			}
			if got, ok := core.ClipboardCopyText(g); !ok || got != tc.value || g.OverlayActive() || g.Focused() {
				t.Fatal("alternate text changed the copied value, focus or input ownership")
			}
			g.ShowValue()
			g.viewer.SelectAll()
			if g.viewer.SelectedText() != tc.value || g.cellTooltipText() != "" {
				t.Fatal("alternate text replaced the raw viewer value or leaked behind its overlay")
			}
			g.SetSource([]string{"value"}, SliceRowSource{{"replacement"}})
			if g.cellTooltipText() != "" {
				t.Fatal("source replacement retained alternate text under the old pointer")
			}
		})
	}
}

func TestDataGridCellAltTextFollowsNativeSortAndFallsBack(t *testing.T) {
	g := NewDataGrid()
	g.SetBounds(2, 2, 40, 8)
	g.SetMaxCellWidth(12)
	g.SetCellTooltips(true)
	g.SetView(GridData{
		Columns: []string{"value"}, Sortable: true,
		Rows: altTextTooltipRows{
			explainedTooltipRows: explainedTooltipRows{SliceRowSource{{"z long cell value"}, {"a"}, {"m"}}},
			hints: map[[2]int]CellAltText{
				{0, 0}: {Text: "Z_HINT", IfClipped: true},
				{1, 0}: {Text: "A_HINT"},
				{2, 0}: {},
			},
		},
	})
	g.SortByColumn(0)
	for row, want := range []string{"A_HINT", "", "Z_HINT"} {
		g.HandleMouse(tcell.NewEventMouse(4, 4+row, tcell.ButtonNone, 0))
		if got := g.cellTooltipText(); got != want {
			t.Fatalf("sorted row %d hint = %q, want %q", row, got, want)
		}
	}
	g.SortByColumn(0)
	for row, want := range []string{"Z_HINT", "", "A_HINT"} {
		g.HandleMouse(tcell.NewEventMouse(4, 4+row, tcell.ButtonNone, 0))
		if got := g.cellTooltipText(); got != want {
			t.Fatalf("descending row %d hint = %q, want %q", row, got, want)
		}
	}
	g.SetSource([]string{"value"}, PermutedSource{
		Src: explainedTooltipRows{SliceRowSource{{"S"}}}, Perm: []int{0},
	})
	g.HandleMouse(tcell.NewEventMouse(4, 4, tcell.ButtonNone, 0))
	if got := g.cellTooltipText(); got != "Waiting for another transaction to finish." {
		t.Fatalf("missing rich metadata blocked the existing text provider: %q", got)
	}
}

func TestDataGridSemanticTooltipFitsAndFollowsPermutedRows(t *testing.T) {
	g := NewDataGrid()
	g.SetBounds(2, 2, 40, 8)
	g.SetMaxCellWidth(12)
	g.SetSource([]string{"type"}, PermutedSource{
		Src: explainedTooltipRows{SliceRowSource{
			{"S"}, {"SELECT long_command LAST_TOKEN"},
		}},
		Perm: []int{1, 0},
	})
	g.SetCellTooltips(true)
	for _, tc := range []struct {
		y    int
		want string
	}{{4, "LAST_TOKEN"}, {5, "Waiting for another transaction"}} {
		g.HandleMouse(tcell.NewEventMouse(4, tc.y, tcell.ButtonNone, 0))
		s := tuikittest.NewScreen(80, 20)
		g.DrawOverlay(s)
		if !strings.Contains(s.Snapshot(), tc.want) {
			t.Fatalf("semantic hint or clipped fallback lost row identity: %s", s.Snapshot())
		}
	}
	g.SetCellTooltips(false)
	g.HandleMouse(tcell.NewEventMouse(4, 5, tcell.ButtonNone, 0))
	if g.cellTooltipText() != "" {
		t.Fatal("semantic hints bypassed the grid's opt-in setting")
	}
}

func TestDataGridHostTextPreviewHasClipboardWithoutReplacingSource(t *testing.T) {
	g := NewDataGrid()
	g.SetData([]string{"session"}, [][]string{{"53"}})
	g.ShowText("KILL command", "KILL 53;")
	g.SelectAll()
	if !g.OverlayActive() || g.SelectedText() != "KILL 53;" || g.Row(0)[0] != "53" {
		t.Fatal("host preview lost clipboard support or replaced grid data")
	}
}

func TestDataGridClipboardCopyResolvesNativeSelection(t *testing.T) {
	for _, tc := range []struct {
		name  string
		setup func(*DataGrid)
		want  string
		ok    bool
	}{
		{"cell", func(g *DataGrid) { g.SetSelectedCell(0, 1) }, "b0", true},
		{"rectangle", func(g *DataGrid) {
			g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModShift))
			g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModShift))
		}, "a0\tb0\na1\tb1", true},
		{"marked rows", func(g *DataGrid) {
			clickGridRow(g, 1, 0)
			clickGridRow(g, 3, tcell.ModCtrl)
		}, "a1\tb1\na3\tb3", true},
		{"sorted rows", func(g *DataGrid) {
			g.SetView(GridData{Columns: []string{"A", "B"},
				Rows: SliceRowSource{{"z", "last"}, {"a", "first"}, {"m", "middle"}}, Sortable: true})
			g.SortByColumn(0)
			g.SetSelectedCell(0, 0)
			g.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModShift))
			g.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModShift))
		}, "a\tfirst\nm\tmiddle", true},
		{"empty cell", func(g *DataGrid) { g.SetData([]string{"A"}, [][]string{{""}}) }, "", true},
		{"empty grid", func(g *DataGrid) { g.SetData([]string{"A"}, nil) }, "", false},
		{"NULL cell", func(g *DataGrid) {
			g.SetSource([]string{"A"}, nullRows{rows: [][]string{{"NULL"}}, nulls: map[[2]int]bool{{0, 0}: true}})
			if !g.IsNull(0, 0) {
				t.Fatal("fixture lost NULL metadata")
			}
		}, "NULL", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newMarkSelectGrid()
			tc.setup(g)
			if got, ok := core.ClipboardCopyText(g); got != tc.want || ok != tc.ok {
				t.Fatalf("Copy = (%q, %v), want (%q, %v)", got, ok, tc.want, tc.ok)
			}
			if core.ClipboardCanCopy(g) != tc.ok {
				t.Fatal("menu availability disagrees with Copy")
			}
			items := ClipboardMenuItems(g, ClipboardActions{Copy: func() {}})
			if len(items) != 1 || items[0].Enabled() != tc.ok {
				t.Fatal("shared clipboard menu lost native copy availability")
			}
			if g.HasSelection() || g.CanCopy() || g.SelectedText() != "" {
				t.Fatal("additive copy support changed the viewer-only clipboard contract")
			}
		})
	}
}

func TestDataGridClipboardCopyPreservesViewerPriorityAndReadOnlyState(t *testing.T) {
	g := newMarkSelectGrid()
	g.ShowText("Preview", "viewer text")
	if got, ok := core.ClipboardCopyText(g); !ok || got != "a0" {
		t.Fatalf("unselected viewer lost cell fallback: (%q, %v)", got, ok)
	}
	g.SelectAll()
	if got, ok := core.ClipboardCopyText(g); !ok || got != "viewer text" {
		t.Fatalf("viewer selection lost priority: (%q, %v)", got, ok)
	}
	g.Paste("replacement")
	if g.Cut() != "" || g.CanCut() || g.CanPaste() || g.SelectedText() != "viewer text" || g.Row(0)[0] != "a0" {
		t.Fatal("copy integration changed read-only viewer or grid contents")
	}
	g.DismissOverlay()
	if got, ok := core.ClipboardCopyText(g); !ok || got != "a0" {
		t.Fatal("closed viewer retained clipboard ownership")
	}
	g.SetData([]string{"A"}, nil)
	g.ShowText("Preview", "standalone preview")
	if _, ok := core.ClipboardCopyText(g); ok {
		t.Fatal("an unselected viewer over an empty grid copied nonexistent cells")
	}
	g.SelectAll()
	if got, ok := core.ClipboardCopyText(g); !ok || got != "standalone preview" {
		t.Fatal("an empty backing grid suppressed a real viewer selection")
	}
}

func TestDataGridClipboardMenuAvailabilityDoesNotSerializeRows(t *testing.T) {
	g := newTestDataGrid()
	source := &countingRowSource{RowSource: SliceRowSource{{"cell"}}}
	g.SetSource([]string{"A"}, source)
	source.calls = 0
	items := ClipboardMenuItems(g, ClipboardActions{Copy: func() {}})
	if !core.ClipboardCanCopy(g) || !items[0].Enabled() || source.calls != 0 {
		t.Fatal("checking Copy availability read grid cells or disabled a populated grid")
	}
}
