package controls

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/tuikittest"
)

func newGroupBindingFixture() (*GridGroupBinding, *[]int) {
	g := NewDataGrid()
	g.SetBounds(3, 2, 70, 10)
	g.SetCellCursor(true)
	source := kindSource{
		rows:  [][]string{{"", "", "SUM 3"}, {"", "", "SUM 9"}, {"ordinary", "", "2"}},
		kinds: []RowKind{RowGroup, RowGroup, RowNormal},
	}
	labels := []string{"Alpha", "Beta", "ordinary"}
	levels := []int{0, 2, 0}
	expanded := make([]bool, len(labels))
	var calls []int
	b := &GridGroupBinding{
		Grid: g,
		State: func(row int) (int, bool, bool) {
			return levels[row], expanded[row], source.kinds[row] == RowGroup
		},
	}
	b.Expand = func(row int, open bool) {
		calls = append(calls, row)
		expanded[row] = open
		source.rows[row][0] = b.Label(row, labels[row])
	}
	for row := range source.rows {
		source.rows[row][0] = b.Label(row, labels[row])
	}
	g.SetSource([]string{"Group", "Blank", "Total"}, source)
	g.SetColumnWidth(0, 25)
	g.SetColumnWidth(1, 10)
	g.SetColumnWidth(2, 15)
	return b, &calls
}

func TestGridGroupBindingPressUsesTheRenderedDisclosure(t *testing.T) {
	for _, name := range []string{"glyph", "glyph with gutter", "gutter", "clipped glyph", "scrolled aggregate", "label"} {
		t.Run(name, func(t *testing.T) {
			b, calls := newGroupBindingFixture()
			g := b.Grid
			switch name {
			case "glyph with gutter", "gutter":
				g.SetRowNumbers(true)
			case "clipped glyph":
				g.rows.(kindSource).rows[1][1] = "SUM 9"
				g.SetColumnWidth(0, 6)
			case "scrolled aggregate":
				g.SetScroll(0, 2)
			}
			s := tuikittest.NewScreen(80, 16)
			g.Draw(s)
			y := g.Bounds().Y + 3
			glyph := -1
			for x := range 80 {
				if s.RuneAt(x, y) == '▸' {
					glyph = x
					break
				}
			}
			x := g.Bounds().X + 1
			switch name {
			case "glyph", "glyph with gutter":
				if glyph < 0 {
					t.Fatal("setup did not render the nested disclosure")
				}
				x = glyph
			case "gutter":
				if glyph <= x+1 {
					t.Fatal("setup did not separate the glyph from the gutter")
				}
			case "label":
				if glyph < 0 {
					t.Fatal("setup did not render the label's disclosure")
				}
				x = glyph + 4
			case "clipped glyph":
				x += 4
				if glyph >= 0 || !strings.Contains(s.Row(y), "…") {
					t.Fatalf("setup did not replace the disclosure with an ellipsis: %q", s.Row(y))
				}
			case "scrolled aggregate":
				if glyph >= 0 || !strings.Contains(s.Row(y), "SUM 9") {
					t.Fatalf("setup did not expose the aggregate without a disclosure: %q", s.Row(y))
				}
			}
			press := func() {
				t.Helper()
				before := g.SelectedRow()
				if !g.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0)) {
					t.Fatal("the actual grid refused the target press")
				}
				b.Press(x, before)
				g.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
			}
			press()
			want := name == "glyph" || name == "glyph with gutter"
			if _, expanded, _ := b.State(1); expanded != want || g.SelectedRow() != 1 || len(*calls) != map[bool]int{false: 0, true: 1}[want] {
				t.Fatalf("first press: expanded=%v row=%d callbacks=%v", expanded, g.SelectedRow(), *calls)
			}
			if !want {
				press()
			}
			g.SetSelectedCell(1, 0)
			g.Draw(s)
			if g.Row(1)[0] != "    ▾ Beta" || !strings.HasPrefix(g.SelectedCellsText(), "    ▾ Beta") {
				t.Fatal("activation did not preserve the expanded native label in the source and copied selection")
			}
			if glyph >= 0 && s.RuneAt(glyph, y) != '▾' {
				t.Fatal("activation did not update the actual rendered disclosure")
			}
		})
	}
}

func TestGridGroupBindingKeysPreserveModifiersBoundariesAndOverlayPriority(t *testing.T) {
	b, calls := newGroupBindingFixture()
	g := b.Grid
	for _, step := range []struct {
		key      tcell.Key
		text     string
		mod      tcell.ModMask
		handled  bool
		expanded bool
	}{
		{tcell.KeyRight, "", 0, true, true},
		{tcell.KeyRight, "", 0, false, true},
		{tcell.KeyLeft, "", tcell.ModCtrl, false, true},
		{tcell.KeyEnter, "", tcell.ModAlt, false, true},
		{tcell.KeyLeft, "", 0, true, false},
		{tcell.KeyLeft, "", 0, false, false},
		{tcell.KeyRune, " ", tcell.ModShift, true, true},
		{tcell.KeyEnter, "", 0, true, false},
	} {
		before := len(*calls)
		handled := b.HandleKey(tcell.NewEventKey(step.key, step.text, step.mod))
		_, expanded, _ := b.State(0)
		if handled != step.handled || expanded != step.expanded || len(*calls)-before != map[bool]int{false: 0, true: 1}[step.handled] {
			t.Fatalf("key %v/%v: handled=%v expanded=%v callbacks=%v", step.key, step.mod, handled, expanded, *calls)
		}
	}

	g.SetSelectedRow(2)
	before := len(*calls)
	if b.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0)) || len(*calls) != before {
		t.Fatal("an ordinary row acquired group activation")
	}
	g.SetSelectedRow(0)
	g.ShowText("Owned value", "actual popup text")
	if !g.OverlayActive() {
		t.Fatal("setup did not open the actual popup")
	}
	if b.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0)) {
		t.Fatal("group keys took input from the owned popup")
	}
	b.Press(g.Bounds().X+1, 0)
	if len(*calls) != before {
		t.Fatal("a group press changed state behind the popup")
	}
	g.DismissOverlay()
	if !b.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0)) || g.Row(0)[0] != "▾ Alpha" {
		t.Fatal("the first fresh group activation failed after popup dismissal")
	}
}

func TestGridGroupBindingSortingKeepsActionsOnTheirSourceGroup(t *testing.T) {
	for _, action := range []string{"keyboard", "mouse", "label"} {
		t.Run(action, func(t *testing.T) {
			g := NewDataGrid()
			g.SetBounds(3, 2, 70, 10)
			g.SetCellCursor(true)
			source := kindSource{
				rows:  [][]string{{"", "20"}, {"", "10"}},
				kinds: []RowKind{RowGroup, RowGroup},
			}
			names := []string{"Alpha", "Beta"}
			expanded := []bool{true, false}
			var calls []int
			b := &GridGroupBinding{
				Grid: g,
				State: func(row int) (int, bool, bool) {
					return 0, expanded[row], true
				},
			}
			b.Expand = func(row int, open bool) {
				calls = append(calls, row)
				expanded[row] = open
				source.rows[row][0] = b.Label(row, names[row])
			}
			for row := range source.rows {
				source.rows[row][0] = b.Label(row, names[row])
			}
			g.SetView(GridData{Columns: []string{"Group", "Count"}, Rows: source, Sortable: true})
			g.SortByColumn(1)
			g.SetColumnWidth(0, 25)
			if g.SourceRow(0) != 1 || g.Row(0)[0] != "▸ Beta" {
				t.Fatal("setup did not put the collapsed source group first through native sorting")
			}
			s := tuikittest.NewScreen(80, 16)
			g.Draw(s)
			x, y := g.Bounds().X+1, g.Bounds().Y+2
			if s.RuneAt(x, y) != '▸' || !strings.Contains(s.Row(y), "Beta") {
				t.Fatalf("setup did not render the sorted group's actual disclosure: %q", s.Row(y))
			}
			if action == "keyboard" {
				g.SetSelectedRow(0)
				if !b.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0)) {
					t.Fatal("Right did not expand the actually selected collapsed group")
				}
			} else {
				g.SetSelectedRow(1)
				press := func(px int) {
					t.Helper()
					before := g.SelectedRow()
					if !g.HandleMouse(tcell.NewEventMouse(px, y, tcell.Button1, 0)) {
						t.Fatal("the actual grid refused the sorted group press")
					}
					b.Press(px, before)
					g.HandleMouse(tcell.NewEventMouse(px, y, tcell.ButtonNone, 0))
				}
				if action == "label" {
					press(x + 4)
					g.Draw(s)
					if !expanded[0] || expanded[1] || len(calls) != 0 ||
						g.SelectedRow() != 0 || s.RuneAt(x, y) != '▸' {
						t.Fatalf("first sorted label press activated a group: expanded=%v calls=%v selected=%d",
							expanded, calls, g.SelectedRow())
					}
					press(x + 4)
				} else {
					press(x)
				}
			}
			g.SetSelectedCell(0, 0)
			g.Draw(s)
			if !expanded[0] || !expanded[1] || len(calls) != 1 || calls[0] != 1 ||
				s.RuneAt(x, y) != '▾' || g.Row(0)[0] != "▾ Beta" ||
				g.SelectedCellsText() != "▾ Beta" {
				t.Fatalf("sorted activation changed the wrong source group: expanded=%v calls=%v selected=%q rendered=%q",
					expanded, calls, g.SelectedCellsText(), s.Row(y))
			}
			if action == "keyboard" {
				for _, step := range []struct {
					key  tcell.Key
					text string
					open bool
				}{
					{tcell.KeyLeft, "", false},
					{tcell.KeyRune, " ", true},
					{tcell.KeyEnter, "", false},
				} {
					before := len(calls)
					if !b.HandleKey(tcell.NewEventKey(step.key, step.text, 0)) {
						t.Fatal("the selected sorted group refused a keyboard transition")
					}
					g.Draw(s)
					want := "▸ Beta"
					if step.open {
						want = "▾ Beta"
					}
					if !expanded[0] || expanded[1] != step.open || len(calls) != before+1 ||
						calls[len(calls)-1] != 1 || g.Row(0)[0] != want ||
						g.SelectedCellsText() != want || s.RuneAt(x, y) != []rune(want)[0] {
						t.Fatalf("sorted keyboard transition changed the wrong source group: expanded=%v calls=%v selected=%q rendered=%q",
							expanded, calls, g.SelectedCellsText(), s.Row(y))
					}
				}
			}
		})
	}
}

func TestGridGroupBindingChromePressDoesNotActivateTheSelectedGroup(t *testing.T) {
	for _, target := range []string{"header", "column resize", "divider", "blank row", "status", "horizontal scrollbar", "vertical scrollbar"} {
		t.Run(target, func(t *testing.T) {
			b, calls := newGroupBindingFixture()
			g := b.Grid
			if target == "horizontal scrollbar" {
				g.SetBounds(3, 2, 18, 8)
			} else if target == "vertical scrollbar" {
				g.SetBounds(3, 2, 70, 5)
			}
			s := tuikittest.NewScreen(80, 16)
			g.Draw(s)
			x, y := g.Bounds().X+5, g.Bounds().Y
			switch target {
			case "column resize":
				x = g.Bounds().X + g.ColumnWidth(0) - 1
			case "divider":
				y++
			case "blank row":
				y += 5
			case "status":
				y = g.Bounds().Bottom() - 1
			case "horizontal scrollbar":
				barX, barY, width, _, _, _, ok := g.hScrollbar()
				if !ok {
					t.Fatal("setup did not draw a horizontal scrollbar")
				}
				x, y = barX+width-1, barY
			case "vertical scrollbar":
				if !g.showsVScrollbar() {
					t.Fatal("setup did not draw a vertical scrollbar")
				}
				x, y = g.Bounds().Right()-1, g.Bounds().Y+3
			}
			if strings.Contains(target, "scrollbar") && s.RuneAt(x, y) == ' ' {
				t.Fatal("the actual scrollbar target is not drawn")
			}
			g.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
			b.Press(x, 0)
			g.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
			if len(*calls) != 0 || g.Row(0)[0] != "▸ Alpha" {
				t.Fatal("grid chrome activated the retained selected group")
			}
			if target == "horizontal scrollbar" && g.ScrollCol() == 0 ||
				target == "vertical scrollbar" && g.ScrollRow() == 0 {
				t.Fatal("the actual scrollbar press did not scroll its viewport")
			}
			x, y = g.Bounds().X+1, g.Bounds().Y+2
			for range g.ScrollCol() {
				g.HandleMouse(tcell.NewEventMouse(x, y, tcell.WheelLeft, 0))
			}
			if g.ScrollRow() > 0 {
				g.HandleMouse(tcell.NewEventMouse(x, y, tcell.WheelUp, 0))
			}
			g.Draw(s)
			if s.RuneAt(x, y) != '▸' {
				t.Fatal("setup did not retain the first group's visible disclosure")
			}
			g.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
			b.Press(x, 0)
			g.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
			if len(*calls) != 1 || g.Row(0)[0] != "▾ Alpha" {
				t.Fatal("the first fresh disclosure press failed after the chrome press")
			}
		})
	}
}
