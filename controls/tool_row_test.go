package controls

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/gdamore/tcell/v3/color"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func newTestToolRow(labels ...string) *ToolRow {
	tr := &ToolRow{}
	for _, l := range labels {
		tr.Cells = append(tr.Cells, ToolCell{Label: l})
	}
	return tr
}

func TestToolRowKeyboardCursorAndActivationFollowOverflow(t *testing.T) {
	tr := newTestToolRow("Properties", "Find", "Warning", "Open Source")
	var menu recordingMenu
	tr.Menu = &menu
	ran := -1
	for i := range tr.Cells {
		tr.Cells[i].Action = func() { ran = i }
	}
	r := core.Rect{X: 2, Y: 1, W: 100, H: 1}
	tr.Layout(r, "")
	tr.Focus(true)
	tr.HandleKey(tcell.NewEventKey(tcell.KeyEnd, "", 0))
	r.W = 24
	tr.Layout(r, "")
	s := tuikittest.NewScreen(110, 4)
	tr.Draw(s, r, nil, false)
	x, y, visible := s.Cursor()
	if !visible || tr.More.Rect.IsZero() || !tr.More.Rect.Contains(x, y) {
		t.Fatal("hidden keyboard cell did not move its cursor to More")
	}
	if !tr.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0)) ||
		ran != -1 || len(menu.items) != len(tr.Hidden) || len(menu.items) == 0 {
		t.Fatal("Enter did not open the overflow shown by the cursor")
	}
	hidden := tr.Hidden[0]
	menu.items[0].Action()
	if ran != hidden {
		t.Fatal("overflow did not run its hidden cell")
	}
	r.W = 0
	tr.Layout(r, "")
	if tr.HasVisibleCells() || tr.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0)) {
		t.Fatal("invisible toolbar accepted keyboard input")
	}
	r.W = 100
	tr.Layout(r, "")
	if !tr.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0)) || ran != 0 {
		t.Fatal("restored toolbar did not recover a visible keyboard cell")
	}
}

func TestToolRowKeyboardUsesSpatialOrderAndSharedGate(t *testing.T) {
	tr := newTestToolRow("First", "Second long", "Third long", "Kept")
	tr.KeepFirst, tr.Cells[3].KeepVisible = true, true
	r := core.Rect{X: 2, Y: 1, W: 28, H: 1}
	tr.Layout(r, "")
	if tr.Cells[0].Rect.IsZero() || tr.More.Rect.IsZero() ||
		tr.Cells[3].Rect.X <= tr.More.Rect.X {
		t.Fatal("fixture did not place First, More, Kept")
	}
	var menu recordingMenu
	tr.Menu = &menu
	tr.Focus(true)
	tr.FocusFirst()
	tr.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0))
	if i, ok := tr.FocusedCell(); !ok || i != -1 {
		t.Fatal("Right did not follow actual placement through More")
	}
	tr.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0))
	if i, ok := tr.FocusedCell(); !ok || i != 3 {
		t.Fatal("Right skipped the cell placed after More")
	}
	ran, said := false, ""
	tr.Cells[3].Action = func() { ran = true }
	tr.Disabled = func(i int) bool { return i == 3 }
	tr.Reason = func(int) string { return "not available" }
	tr.Status = func(text string) { said = text }
	if !tr.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0)) ||
		ran || said != "Kept: not available" {
		t.Fatal("keyboard activation bypassed the row's shared gate")
	}
	if tr.HandleKey(tcell.NewEventKey(tcell.KeyHome, "", tcell.ModCtrl)) ||
		tr.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) {
		t.Fatal("toolbar stole modified navigation or parent focus traversal")
	}
	tr.Focus(false)
	if tr.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0)) {
		t.Fatal("unfocused toolbar accepted a key")
	}
}

func TestToolRowCommitsFocusBeforeCallbacks(t *testing.T) {
	for _, mouse := range []bool{false, true} {
		tr := newTestToolRow("First", "Second")
		r := core.Rect{W: 40, H: 1}
		tr.Layout(r, "")
		tr.Focus(true)
		tr.Cells[1].Action = func() { tr.FocusFirst() }
		tr.FocusLast()
		if mouse {
			tr.Press(r, tr.Cells[1].Rect.X, 0, nil, r)
		} else {
			tr.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
		}
		if i, ok := tr.FocusedCell(); !ok || i != 0 {
			t.Fatal("old dispatch overwrote the callback's focus change")
		}
	}
}

func TestToolRowOverflowRetainsItsActionSnapshotAfterRebinding(t *testing.T) {
	for _, rebind := range []string{"new-slice", "reused-slice", "in-place"} {
		t.Run(rebind, func(t *testing.T) {
			tr := newTestToolRow("First action", "Original action")
			original, replacement := false, false
			tr.Cells[1].Action = func() { original = true }
			r := core.Rect{W: 12, H: 1}
			tr.Layout(r, "")
			var menu recordingMenu
			tr.OverflowMenu(&menu, r)
			if len(menu.items) != 2 {
				t.Fatal("fixture did not overflow both actions")
			}
			cell := ToolCell{Label: "Replacement", Action: func() { replacement = true }}
			switch rebind {
			case "new-slice":
				tr.Cells = []ToolCell{cell}
			case "reused-slice":
				tr.Cells = append(tr.Cells[:0], cell, cell)
			case "in-place":
				tr.Cells[1] = cell
			}
			if !menu.items[1].enabled() {
				t.Fatal("rebinding changed the captured action's gate")
			}
			menu.items[1].Action()
			if !original || replacement {
				t.Fatal("old popup activated a replacement action")
			}
		})
	}
}

func TestToolRowSharedTextFittingPreservesKeptAction(t *testing.T) {
	for _, width := range []int{19, 28, 65} {
		tr := newTestToolRow("Pause", "Rate", "Clear", "Save")
		tr.Cells[0].KeepVisible = true
		r := core.Rect{X: 2, Y: 1, W: width, H: 1}
		s := tuikittest.NewScreen(70, 4)
		tr.DrawWithText(s, r, "Interval:", "Collector failed: long status", true)
		if tr.Cells[0].Rect.IsZero() || !strings.Contains(s.Row(1), "Pause") {
			t.Fatalf("width %d: status displaced the kept action", width)
		}

		text := tr.FittedText(r, "Collector failed: long status", true)
		if core.DisplayWidth(text) > max(r.Right()-tr.TextEnd()-1, 0) {
			t.Fatal("status exceeded the remaining columns")
		}
		if text != "" && !strings.Contains(s.Row(1), text) {
			t.Fatalf("width %d: fitted status not drawn: %q", width, s.Row(1))
		}
		if tr.FittedText(r, strings.Repeat("x", 100), false) != "" {
			t.Fatal("non-truncating text painted over the controls")
		}
	}
}

func TestToolRowSharedTextDoesNotOverwriteUniformCells(t *testing.T) {
	for _, numbered := range []bool{false, true} {
		for _, reserve := range []bool{false, true} {
			t.Run("numbered="+strconv.FormatBool(numbered)+"/reserve="+strconv.FormatBool(reserve), func(t *testing.T) {
				tr := newTestToolRow("Alpha", "Beta")
				tr.Uniform, tr.Numbered = true, numbered
				r := core.Rect{X: 3, Y: 2, W: 40, H: 1}
				s := tuikittest.NewScreen(50, 5)
				tr.DrawWithText(s, r, "Rate:", "Ready", reserve)
				if !tr.Uniformed() {
					t.Fatal("fixture did not use the uniform layout")
				}
				row := s.Row(r.Y)
				if !strings.Contains(row, "Alpha") || !strings.Contains(row, "Beta") ||
					strings.Contains(row, "Rate:") || reserve && !strings.Contains(row, "Ready") {
					t.Fatalf("uniform cells were overwritten by shared text: %q", row)
				}
			})
		}
	}
	tr := newTestToolRow(strings.Repeat("A", 30), "Beta")
	tr.Uniform = true
	s := tuikittest.NewScreen(60, 5)
	tr.DrawWithText(s, core.Rect{X: 3, Y: 2, W: 50, H: 1}, "Rate:", "", false)
	if tr.Uniformed() || !strings.Contains(s.Row(2), "Rate:") ||
		!strings.Contains(s.Row(2), strings.Repeat("A", 30)) {
		t.Fatal("packed fallback lost its fitting prefix or cell")
	}
}

func TestToolRowTextReservationKeepsPrimaryNumberedAction(t *testing.T) {
	tr := newTestToolRow("Pause", "Resume", "Other", "Export", "Save", "Load", "Copy", "Paste", "Clear", "Reset")
	tr.Numbered = true
	tr.Cells[0].KeepVisible, tr.Cells[1].KeepVisible = true, true
	tr.LayoutWithText(core.Rect{W: 36, H: 1}, "", strings.Repeat("long status ", 12), true)
	if tr.Cells[0].Rect.IsZero() {
		t.Fatal("status reservation displaced the primary kept numbered action")
	}
	s := tuikittest.NewScreen(40, 4)
	s.Fill('!', theme.StylePanel())
	tr.DrawWithText(s, core.Rect{W: 36, H: 0}, "Prefix:", "Status", true)
	if s.Row(0) != strings.Repeat("!", 40) {
		t.Fatal("zero-height tools drew prefix or text")
	}
}

func TestToolRowMaxVisibleIncludesMoreAndPreservesOverflow(t *testing.T) {
	tr := newTestToolRow("Help", "New", "Execute", "Plan", "Actual", "Reconnect", "Save", "Close", "Details", "Quit")
	tr.Numbered, tr.KeepFirst, tr.MaxVisible = true, true, 9
	tr.Cells[0].KeepVisible = true
	s := tuikittest.NewScreen(240, 2)
	r := core.Rect{W: 240, H: 1}
	tr.Layout(r, "")
	tr.DrawStatus(s, r, nil)
	if !slices.Equal(tr.Hidden, []int{8, 9}) || tr.position(-1) != 9 ||
		tr.More.Rect.IsZero() || s.Row(0)[tr.Cells[0].Rect.X:tr.Cells[0].Rect.X+5] != "1Help" {
		t.Fatal("position limit did not retain eight actions and single-digit 9More")
	}
	items := tr.OverflowItems(nil, nil, tr.RunCell)
	if len(items) != 2 || items[0].Label != " 9 Details" || items[0].AltKey != '9' ||
		items[1].Label != "10 Quit" || items[1].AltKey != '0' || items[1].Shortcut != "Alt+0" {
		t.Fatalf("overflow numbering/shortcuts = %+v", items)
	}
	tr.MaxVisible = 1
	tr.Layout(r, "")
	if len(tr.Hidden) != 10 || tr.position(-1) != 1 || tr.More.Rect.IsZero() {
		t.Fatal("one visible position must reach every cell through More")
	}
	tr.MaxVisible, tr.NoOverflow = 2, true
	tr.Layout(r, "")
	if !tr.More.Rect.IsZero() || !slices.Equal(tr.Hidden, []int{2, 3, 4, 5, 6, 7, 8, 9}) {
		t.Fatal("NoOverflow did not retain two actual cells")
	}
	tr.MaxVisible, tr.NoOverflow = 0, false
	tr.Layout(r, "")
	if len(tr.Hidden) != 0 || tr.Cells[9].Rect.IsZero() {
		t.Fatal("zero limit narrowed the existing unlimited layout")
	}
}

func TestToolRowCappedNumbersKeepBlankAndUniformPositions(t *testing.T) {
	for _, uniform := range []bool{false, true} {
		for _, compact := range []bool{false, true} {
			t.Run("uniform="+strconv.FormatBool(uniform)+"/compact="+strconv.FormatBool(compact), func(t *testing.T) {
				tr := newTestToolRow("Help", "", "", "", "", "", "", "", "", "Quitting")
				tr.Numbered, tr.Uniform, tr.MaxVisible = true, uniform, 2
				tr.Cells[9].Shorts = []string{"Quit", "Q"}
				ran := 0
				tr.Cells[9].Action = func() { ran++ }
				r := core.Rect{X: 3, Y: 1, W: 100, H: 1}
				if compact {
					tr.LayoutCompact(r, "")
				} else {
					tr.Layout(r, "")
				}
				s := tuikittest.NewScreen(110, 3)
				tr.DrawStatus(s, r, nil)
				cell := tr.Cells[9]
				if cell.Rect.IsZero() {
					t.Fatal("capped two-action fixture hid the tenth slot")
				}
				if text := strings.TrimSpace(s.Text(cell.Rect.X, cell.Rect.Y, cell.Rect.W)); text != "10"+cell.text() {
					t.Fatalf("tenth number escaped its drawn/clickable cell: %q, rect %+v", text, cell.Rect)
				}
				if s.RuneAt(cell.Rect.X-1, cell.Rect.Y) != ' ' {
					t.Fatal("tenth number overwrote the preceding slot or gap")
				}
				if !tr.Press(r, cell.Rect.X, cell.Rect.Y, nil, r) || ran != 1 ||
					!tr.RunPosition(10, nil, r) || ran != 2 {
					t.Fatal("drawn tenth number and shortcut disagree on their action")
				}
			})
		}
	}
}

func TestToolRowKeptActionsAfterMoreKeepDistinctBlankSlotNumbers(t *testing.T) {
	for _, tc := range []struct {
		name       string
		labels     []string
		kept       []int
		width, cap int
		numbers    map[int]int
	}{
		{"kept-prefix", []string{"Help", "", "First hidden action", "Second hidden action"},
			[]int{0}, 40, 2, map[int]int{-1: 2, 0: 3}},
		{"multiple-kept", []string{"Help", "Save", "", "First hidden action", "Second hidden action", "", "Quit"},
			[]int{0, 1, 6}, 60, 4, map[int]int{-1: 2, 0: 3, 1: 4, 6: 6}},
		{"separated-kept", []string{"Help", "", "Save", "", "First hidden action", "Second hidden action"},
			[]int{0, 2}, 60, 3, map[int]int{-1: 3, 0: 4, 2: 5}},
		{"width-only", []string{"Help", "", "First hidden action", "Second hidden action"},
			[]int{0}, 24, 0, map[int]int{-1: 2, 0: 3}},
	} {
		for _, uniform := range []bool{false, true} {
			for _, compact := range []bool{false, true} {
				t.Run(tc.name+"/uniform="+strconv.FormatBool(uniform)+"/compact="+strconv.FormatBool(compact), func(t *testing.T) {
					tr := newTestToolRow(tc.labels...)
					tr.Numbered, tr.Uniform, tr.MaxVisible = true, uniform, tc.cap
					for _, i := range tc.kept {
						tr.Cells[i].KeepVisible = true
					}
					ran := -1
					for i := range tr.Cells {
						tr.Cells[i].Action = func() { ran = i }
					}
					r := core.Rect{X: 3, Y: 1, W: tc.width, H: 1}
					if compact {
						tr.LayoutCompact(r, "")
					} else {
						tr.Layout(r, "")
					}
					if tr.Uniformed() || tr.More.Rect.IsZero() || len(tr.Hidden) == 0 {
						t.Fatal("fixture did not overflow into packed layout")
					}
					s := tuikittest.NewScreen(r.Right()+2, 3)
					tr.DrawStatus(s, r, nil)
					for i, number := range tc.numbers {
						cell := tr.cell(i)
						if cell.Rect.IsZero() {
							t.Fatalf("expected visible action %d", i)
						}
						if got := strings.TrimSpace(s.Text(cell.Rect.X, r.Y, tr.numberWidth())); got != strconv.Itoa(number) {
							t.Fatalf("action %d rendered number %q, want %d: %q", i, got, number, s.Row(r.Y))
						}
						for _, shortcut := range []bool{false, true} {
							ran = -1
							var menu recordingMenu
							var handled bool
							if shortcut {
								handled = tr.RunPosition(number, &menu, r)
							} else {
								handled = tr.Press(r, cell.Rect.X, r.Y, &menu, r)
							}
							if !handled || ran != i || (i < 0 && len(menu.items) != len(tr.Hidden)) ||
								(i >= 0 && len(menu.items) != 0) {
								t.Fatalf("action %d, shortcut=%v: handled=%v, ran=%d, menu=%v",
									i, shortcut, handled, ran, menu.items)
							}
						}
					}
				})
			}
		}
	}
}

func TestToolRowMaxVisibleCanHideKeptCells(t *testing.T) {
	for _, overflow := range []bool{false, true} {
		for _, prefix := range []string{"", "Mode:"} {
			t.Run("overflow="+strconv.FormatBool(overflow)+"/"+prefix, func(t *testing.T) {
				tr := newTestToolRow("First", "Second", "Third")
				tr.MaxVisible, tr.NoOverflow = 2, !overflow
				for i := range tr.Cells {
					tr.Cells[i].KeepVisible = true
				}
				r := core.Rect{W: 25, H: 1}
				tr.Layout(r, prefix)
				want := []int{2}
				if overflow {
					want = []int{1, 2}
				}
				if !slices.Equal(tr.Hidden, want) || tr.More.Rect.IsZero() == overflow ||
					tr.Cells[0].Rect.IsZero() || (prefix != "" && !tr.PrefixShown(r)) {
					t.Fatalf("kept-cell limit: hidden=%v, More=%v, prefix=%v", tr.Hidden, tr.More.Rect, tr.PrefixShown(r))
				}
			})
		}
	}
}

func TestNumberedStatusRowUsesPaletteAndConsecutiveVisibleNumbers(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	p := theme.MCRetro
	p.StatusBar = color.Black
	p.StatusBarText = color.White
	p.StatusBarButtonBg = color.Blue
	p.StatusBarButtonText = color.Yellow
	theme.SetPalette(p)
	tr := newTestToolRow("First", "Second", "Third", "Last")
	tr.Numbered = true
	tr.Cells[3].KeepVisible = true
	tr.Cells[3].Selected = true
	tr.Cells[0].Disabled = true
	r := core.Rect{W: 30, H: 1}
	tr.Layout(r, "")
	if tr.More.Rect.IsZero() || len(tr.Hidden) == 0 || tr.Cells[3].Rect.IsZero() {
		t.Fatal("expected numbered overflow with a kept last action")
	}
	s := tuikittest.NewScreen(30, 2)
	tr.DrawStatus(s, r, nil)
	for x := 0; x < r.W; x++ {
		_, style, _ := s.Get(x, 0)
		want := p.StatusBar
		ordinal := 1
		for _, c := range append(append([]ToolCell{}, tr.Cells...), tr.More) {
			if c.Rect.IsZero() {
				continue
			}
			if x > c.Rect.X && x < c.Rect.Right() {
				want = p.StatusBarButtonBg
			}
			if c.Rect.X < x {
				ordinal++
			}
		}
		if style.GetBackground() != want {
			t.Errorf("column %d background = %v, want %v", x, style.GetBackground(), want)
		}
		for _, c := range append(append([]ToolCell{}, tr.Cells...), tr.More) {
			if !c.Rect.IsZero() && x == c.Rect.X {
				text, _, _ := s.Get(x, 0)
				if text != string(rune('0'+ordinal)) {
					t.Errorf("column %d number = %q, want %d", x, text, ordinal)
				}
			}
		}
	}
}

func TestNumberedRowLabelsTouchTheirNumbers(t *testing.T) {
	tr := newTestToolRow("Help", "New Query", "Execute", "Est. Plan", "Act. Plan", "Reconnect", "Save", "Close", "OE Details")
	tr.Numbered = true
	r := core.Rect{W: 180, H: 1}
	tr.Layout(r, "")
	s := tuikittest.NewScreen(180, 1)
	tr.DrawStatus(s, r, nil)
	for _, c := range tr.Cells {
		if c.Rect.IsZero() || c.Rect.W != core.DisplayWidth(c.Label)+2 {
			t.Fatalf("nine-item row reserved unused number columns for %q", c.Label)
		}
		text, _, _ := s.Get(c.Rect.X+1, 0)
		if text != string([]rune(c.Label)[0]) {
			t.Fatalf("%q has padding between its number and label", c.Label)
		}
	}
}

func TestTwoDigitNumberedRowKeepsEveryLabelBesideItsNumber(t *testing.T) {
	tr := newTestToolRow("Help", "New", "Execute", "Plan", "Actual", "Reconnect", "Save", "Close", "Details", "Quit")
	tr.Numbered = true
	r := core.Rect{W: 240, H: 1}
	tr.Layout(r, "")
	s := tuikittest.NewScreen(240, 1)
	tr.DrawStatus(s, r, nil)
	if !tr.More.Rect.IsZero() {
		t.Fatal("wide row unnecessarily overflowed")
	}
	for i, cell := range tr.Cells {
		want := strconv.Itoa(i+1) + cell.Label
		if !strings.Contains(s.Row(0)[cell.Rect.X:cell.Rect.Right()], want) {
			t.Fatalf("number and label separated: want %q", want)
		}
	}
}

func TestStatusFieldsSeparateNumbersFromLabelsInEveryThemeAndState(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	for name, p := range map[string]theme.Palette{
		"Dark": theme.Default, "Light": theme.Light, "MC": theme.MC, "MCRetro": theme.MCRetro,
		"Classic": theme.Classic, "Norton": theme.Norton,
	} {
		t.Run(name, func(t *testing.T) {
			theme.SetPalette(p)
			tr := newTestToolRow("Help", "Up", "Act. Plan")
			tr.Numbered = true
			tr.Cells[1].Disabled, tr.Cells[2].Selected = true, true
			r := core.Rect{W: 80, H: 1}
			tr.Layout(r, "")
			s := tuikittest.NewScreen(80, 1)
			tr.DrawStatus(s, r, nil)
			button := theme.StyleStatusBarButton()
			for i, want := range []tcell.Style{button, button.Dim(true), button.Bold(true)} {
				c := tr.Cells[i]
				_, numberStyle, _ := s.Get(c.Rect.X, 0)
				text, labelStyle, _ := s.Get(c.Rect.X+1, 0)
				if numberStyle != theme.StyleStatusBar() || labelStyle != want ||
					labelStyle.GetBackground() == numberStyle.GetBackground() ||
					text != string([]rune(c.Label)[0]) {
					t.Fatalf("%s action %q loses its number/field separation or state", name, c.Label)
				}
			}
		})
	}
}

func TestToolRowKeepFirstRetainsLeadingHelpAheadOfOverflow(t *testing.T) {
	for _, width := range []int{20, 40, 80, 180} {
		tr := newTestToolRow("Help", "New Query", "Execute", "Estimated Plan", "Actual Plan", "Reconnect", "Save", "Close", "OE Details")
		tr.Numbered, tr.KeepFirst = true, true
		for _, i := range []int{0, 1, 2, 6, 7, 8} {
			tr.Cells[i].KeepVisible = true
		}
		r := core.Rect{W: width, H: 1}
		tr.Layout(r, "")
		if tr.Cells[0].Rect.IsZero() || tr.Cells[0].Rect.X != 1 {
			t.Fatalf("width %d: Help was hidden or moved behind More", width)
		}
		helped := false
		tr.Cells[0].Action = func() { helped = true }
		var m recordingMenu
		if !tr.RunPosition(1, &m, r) || !helped || len(m.items) != 0 {
			t.Fatalf("width %d: first position opened overflow instead of Help", width)
		}
		for _, c := range tr.Cells[1:] {
			if !c.Rect.IsZero() && (c.Rect.X <= tr.Cells[0].Rect.X || c.Rect.Right() > r.Right()) {
				t.Fatalf("width %d: another cell overlaps Help or leaves the row", width)
			}
		}
	}
}

func TestToolRowRunPositionFollowsVisibleOrderAndGates(t *testing.T) {
	tr := newTestToolRow("First", "Second", "Third", "Last")
	tr.Numbered, tr.OverflowAbove = true, true
	tr.Cells[3].KeepVisible = true
	r := core.Rect{Y: 10, W: 30, H: 1}
	tr.Layout(r, "")
	var m recordingMenu
	ran := -1
	for i := range tr.Cells {
		tr.Cells[i].Action = func() { ran = i }
	}
	if !tr.RunPosition(1, &m, r) || ran != 0 {
		t.Fatal("position 1 did not activate the first visible cell")
	}
	if !tr.RunPosition(2, &m, r) || len(m.items) != len(tr.Hidden) || m.y >= r.Y {
		t.Fatal("position 2 did not open More above the row")
	}
	tr.Cells[3].Disabled = true
	if !tr.RunPosition(3, &m, r) || ran != 0 {
		t.Fatal("numbered activation bypassed the kept cell's gate")
	}
	tr.Cells[3].Disabled = false
	tr.RunPosition(3, &m, r)
	if ran != 3 {
		t.Fatal("position 3 did not activate the kept cell after More")
	}
	for _, n := range []int{-1, 0, 4, 8} {
		if tr.RunPosition(n, &m, r) || ran != 3 {
			t.Fatalf("missing position %d activated a hidden cell", n)
		}
	}
	tr.Numbered = false
	if tr.RunPosition(1, &m, r) {
		t.Fatal("unnumbered row accepted a numbered shortcut")
	}
	tr.Numbered = true
	tr.Layout(core.Rect{}, "")
	if tr.RunPosition(1, &m, r) {
		t.Fatal("cleared layout retained a numbered shortcut")
	}
}

func TestNumberedToolRowHitTargetsAndResize(t *testing.T) {
	tr := newTestToolRow("Execute", "Plan")
	tr.Numbered = true
	tr.Layout(core.Rect{W: 80, H: 1}, "")
	cell := tr.Cells[0].Rect
	if cell.W != core.DisplayWidth("Execute")+2 || tr.CellAt(cell.X, cell.Y) != 0 {
		t.Fatal("number must be included in the fitting and clickable cell")
	}
	tr.Layout(core.Rect{}, "")
	for _, c := range tr.Cells {
		if !c.Rect.IsZero() {
			t.Fatal("too-small layout retained a clickable action")
		}
	}

	if !tr.More.Rect.IsZero() {
		t.Fatal("too-small layout retained More")
	}
}

func TestNumberedStatusOverflowOpensAboveAndKeepsLiveGates(t *testing.T) {
	tr := newTestToolRow("Execute", "Estimated Plan", "Actual Plan")
	tr.Numbered, tr.OverflowAbove = true, true
	r := core.Rect{Y: 24, W: 22, H: 1}
	tr.Layout(r, "")
	ran := false
	i := tr.Hidden[0]
	tr.Cells[i].Action = func() { ran = true }
	var m recordingMenu
	if !tr.Press(r, tr.More.Rect.X, r.Y, &m, r) || len(m.items) == 0 {
		t.Fatal("numbered More did not open its overflow")
	}
	if m.y < 0 || m.y+len(m.items)+2 > r.Y {
		t.Fatal("overflow did not fit above the bottom action row")
	}
	tr.Cells[i].Disabled = true
	if m.items[0].Enabled() {
		t.Fatal("overflow lost its live disabled gate")
	}
	m.items[0].Action()
	if ran {
		t.Fatal("disabled overflow action ran")
	}
	tr.Cells[i].Disabled = false
	m.items[0].Action()
	if !ran {
		t.Fatal("enabled overflow action did not run")
	}
}

func TestNumberedOverflowKeepsOriginalNumbersAndAltKeys(t *testing.T) {
	tr := newTestToolRow("Help", "New", "Refresh", "Save")
	tr.Numbered = true
	tr.Cells[2].Selected = true
	r := core.Rect{Y: 20, W: 18, H: 1}
	tr.Layout(r, "")
	items := tr.OverflowItems(nil, nil, tr.RunCell)
	if !slices.Equal(tr.Hidden, []int{1, 2, 3}) {
		t.Fatalf("unexpected hidden actions: %v", tr.Hidden)
	}
	for i, want := range []string{"2 New", "3 " + ChoiceMark + "Refresh", "4 Save"} {
		if items[i].Label != want || items[i].Shortcut != "Alt+"+strconv.Itoa(i+2) {
			t.Fatalf("overflow action %d lost its original number/shortcut: %+v", i, items[i])
		}
	}
	cm := &ContextMenu{}
	calls := 0
	tr.Cells[2].Action = func() {
		if cm.OverlayActive() {
			t.Fatal("overflow did not close before running Refresh")
		}
		calls++
	}
	cm.Show(0, 0, items)
	tr.Cells[2].Disabled = true
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, "3", tcell.ModAlt))
	if calls != 0 || !cm.OverlayActive() {
		t.Fatal("Alt+3 bypassed the live Refresh gate")
	}
	tr.Cells[2].Disabled = false
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRune, "3", tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, "3", tcell.ModAlt|tcell.ModShift),
		tcell.NewEventKey(tcell.KeyRune, "1", tcell.ModAlt),
		tcell.NewEventKey(tcell.KeyRune, "9", tcell.ModAlt),
	} {
		cm.HandleKey(ev)
		if calls != 0 || !cm.OverlayActive() {
			t.Fatal("unbound key activated overflow or dismissed it")
		}
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, "3", tcell.ModAlt))
	if calls != 1 || cm.OverlayActive() {
		t.Fatal("original Alt+3 did not run hidden Refresh exactly once")
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, "3", tcell.ModAlt))
	if calls != 1 {
		t.Fatal("closed overflow retained its shortcut")
	}
	tr.Numbered = false
	plain := tr.OverflowItems(nil, nil, tr.RunCell)
	if plain[1].Label != ChoiceMark+"Refresh" || plain[1].Shortcut != "" {
		t.Fatal("ordinary toolbar overflow acquired numbers or shortcuts")
	}
	cm.Show(0, 0, plain)
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, "3", tcell.ModAlt))
	if calls != 1 {
		t.Fatal("unnumbered toolbar acquired an Alt binding")
	}
}

func TestNumberedOverflowBindsTenthToAltZeroOnly(t *testing.T) {
	tr := newTestToolRow("One", "Two", "Three", "Four", "Five", "Six", "Seven", "Eight", "Nine", "Ten", "Eleven")
	tr.Numbered = true
	tr.Layout(core.Rect{W: 12, H: 1}, "")
	items := tr.OverflowItems(nil, nil, tr.RunCell)
	tenth, last := items[len(items)-2], items[len(items)-1]
	if tenth.Label != "10 Ten" || tenth.AltKey != '0' || tenth.Shortcut != "Alt+0" {
		t.Fatalf("tenth item must bind Alt+0, as F10 follows F9: %+v", tenth)
	}
	if last.Label != "11 Eleven" || last.AltKey != 0 || last.Shortcut != "" {
		t.Fatalf("eleventh item must retain its number without inventing Alt+11: %+v", last)
	}
}

// TestUniformToolRowDividesTheRowIntoEqualSlots: ten slots share the whole
// row, the leftover columns widening the last ones; a blank slot keeps its
// number and button; a Label too wide for its slot uses the longest of its
// Shorts that fits.
func TestUniformToolRowDividesTheRowIntoEqualSlots(t *testing.T) {
	tr := newTestToolRow("Help", "Connect", "", "", "", "", "", "", "Details", "Quit")
	tr.Numbered, tr.Uniform = true, true
	tr.Cells[8].Label, tr.Cells[8].Shorts = "Object Explorer Details", []string{"OE Details", "Details", "Dtls"}
	s := tuikittest.NewScreen(124, 1)
	r := core.Rect{W: 124, H: 1}
	if end := tr.Layout(r, ""); end != 124 || !tr.Uniformed() || len(tr.Hidden) != 0 || !tr.More.Rect.IsZero() {
		t.Fatalf("uniform layout: end %d, uniformed %v, hidden %v", end, tr.Uniformed(), tr.Hidden)
	}
	x := 0
	for i, c := range tr.Cells {
		w := 12
		if i >= 6 {
			w = 13
		}
		if c.Rect != (core.Rect{X: x, W: w, H: 1}) {
			t.Fatalf("slot %d = %+v, want X %d W %d", i, c.Rect, x, w)
		}
		x += w
	}
	tr.DrawStatus(s, r, nil)
	row := s.Row(0)
	for _, want := range []string{" 1Help ", " 2Connect ", " 3      ", " 9OE Details ", "10Quit "} {
		if !strings.Contains(row, want) {
			t.Fatalf("uniform row %q lacks %q", row, want)
		}
	}
	if strings.Contains(row, "Object") {
		t.Fatal("Label too wide for its slot was drawn instead of a Short")
	}
	_, blank, _ := s.Get(tr.Cells[2].Rect.X+4, 0)
	if blank != theme.StyleStatusBarButton() {
		t.Fatal("blank slot lost its button")
	}
	if i := tr.CellAt(tr.Cells[2].Rect.X+4, 0); i != 2 {
		t.Fatalf("blank slot hit = %d", i)
	}
	tr.RunCell(2) // no Action: nothing to run, nothing to panic on
}

// TestUniformToolRowFallsBackToMoreWithoutBlankSlots: a row whose labels do
// not fit equal slots takes the ordinary layout, where blank slots are
// neither placed nor listed behind More, and the cells keep their slot
// numbers in the menu.
func TestUniformToolRowFallsBackToMoreWithoutBlankSlots(t *testing.T) {
	tr := newTestToolRow("Help", "Connect", "", "", "", "", "", "", "", "Quit")
	tr.Numbered, tr.Uniform, tr.KeepFirst = true, true, true
	for _, w := range []int{60, 20} {
		r := core.Rect{W: w, H: 1}
		tr.Layout(r, "")
		if tr.Uniformed() {
			t.Fatalf("width %d: Connect cannot fit a %d-column slot", w, w/10)
		}
		for i := 2; i < 9; i++ {
			if !tr.Cells[i].Rect.IsZero() || slices.Contains(tr.Hidden, i) {
				t.Fatalf("width %d: blank slot %d was placed or hidden", w, i)
			}
		}
	}
	if !slices.Equal(tr.Hidden, []int{1, 9}) || tr.More.Rect.IsZero() {
		t.Fatalf("narrow fallback hid %v, More %+v", tr.Hidden, tr.More.Rect)
	}
	items := tr.OverflowItems(nil, nil, tr.RunCell)
	if len(items) != 2 || items[1].Label != "10 Quit" || items[1].Shortcut != "Alt+0" {
		t.Fatalf("fallback overflow = %+v", items)
	}
	tr.Layout(core.Rect{W: 200, H: 1}, "")
	if !tr.Uniformed() || tr.Cells[9].Rect.X != 180 {
		t.Fatal("widening did not restore the uniform slots")
	}
}

// TestUniformToolRowFitsLabelsToTheirOwnSlotWidth: a label that fits only a
// slot the leftover columns widened still keeps the row uniform.
func TestUniformToolRowFitsLabelsToTheirOwnSlotWidth(t *testing.T) {
	tr := newTestToolRow("Help", "New", "Exec", "EstP", "ActP", "Save", "", "", "", "Close")
	tr.Numbered, tr.Uniform = true, true
	// 79 columns: slot 0 is 7 wide, slots 1..9 are 8; Close needs 8.
	tr.Layout(core.Rect{W: 79, H: 1}, "")
	if !tr.Uniformed() || tr.Cells[9].Rect.W != 8 {
		t.Fatalf("Close fits its widened slot, yet uniformed %v, slot %+v", tr.Uniformed(), tr.Cells[9].Rect)
	}
	tr.Cells[0], tr.Cells[9] = tr.Cells[9], tr.Cells[0]
	tr.Layout(core.Rect{W: 79, H: 1}, "")
	if tr.Uniformed() {
		t.Fatal("Close does not fit the narrow first slot, yet the row stayed uniform")
	}
}

// TestPackedToolRowNumbersCountItsBlankSlots: a packed fallback keeps each
// cell's slot number, so a cell after blank slots is not renumbered, and
// More takes the number of the first cell it holds.
func TestPackedToolRowNumbersCountItsBlankSlots(t *testing.T) {
	tr := newTestToolRow("Help", "C", "", "", "", "", "", "", "", "Quitting")
	tr.Numbered, tr.Uniform, tr.KeepFirst = true, true, true
	tr.Cells[0].KeepVisible = true
	quit := 0
	tr.Cells[9].Action = func() { quit++ }
	s := tuikittest.NewScreen(60, 1)
	r := core.Rect{W: 60, H: 1}
	tr.Layout(r, "")
	if tr.Uniformed() || len(tr.Hidden) != 0 {
		t.Fatalf("want a packed row with nothing hidden: uniformed %v, hidden %v", tr.Uniformed(), tr.Hidden)
	}
	tr.DrawStatus(s, r, nil)
	if row := s.Row(0); !strings.Contains(row, " 2C ") || !strings.Contains(row, "10Quitting") {
		t.Fatalf("packed row %q renumbered its cells", row)
	}
	if tr.RunPosition(3, nil, r) || !tr.RunPosition(10, nil, r) || quit != 1 {
		t.Fatalf("RunPosition must follow the drawn numbers (quit ran %d times)", quit)
	}
	// 24 columns hold Help, C and More (23), not Help, C and Quitting (25).
	tr.Layout(core.Rect{W: 24, H: 1}, "")
	if !slices.Equal(tr.Hidden, []int{9}) || tr.position(-1) != 10 {
		t.Fatalf("More holding only Quit: hidden %v, More numbered %d", tr.Hidden, tr.position(-1))
	}
}

// TestUniformToolRowFitsEachSlotOnItsOwn: each slot draws the longest of its
// cell's labels that fits it, whatever the other slots need. One shortening
// level for the whole row drew Dtls in a slot that holds Details, because a
// narrower slot elsewhere could not.
func TestUniformToolRowFitsEachSlotOnItsOwn(t *testing.T) {
	tr := newTestToolRow("Help", "NewQuery", "Refresh", "ObjectExplorer")
	tr.Numbered, tr.Uniform = true, true
	tr.Cells[1].Shorts = []string{"New"}
	tr.Cells[3].Shorts = []string{"Explorer", "Expl"}
	// 38 columns: slots of 9, 9, 10, 10. NewQuery (8 + number + space) needs
	// 10, so its slot takes New; Explorer, as wide, still fits the last slot.
	s := tuikittest.NewScreen(38, 1)
	r := core.Rect{W: 38, H: 1}
	tr.Layout(r, "")
	tr.DrawStatus(s, r, nil)
	if row := s.Row(0); !tr.Uniformed() || !strings.Contains(row, "2New ") || !strings.Contains(row, "4Explorer") {
		t.Fatalf("uniform row %q: each slot should draw its own longest fitting label", row)
	}
}

// TestPackedToolRowFallsBackToShortAndRefusesByLabel: a packed row that would
// hide a cell draws Shorts instead, while Run's refusal and the More menu
// still name each cell by Label; Shorts that hide as many cells as the
// Labels are not drawn.
func TestPackedToolRowFallsBackToShortAndRefusesByLabel(t *testing.T) {
	tr := newTestToolRow("Help", "Properties", "Monitor")
	tr.Cells[1].Shorts, tr.Cells[2].Shorts = []string{"Props", "Prop"}, []string{"Mon"}
	tr.Cells[2].Disabled, tr.Cells[2].Reason = true, "Requires VIEW SERVER STATE"
	var status string
	tr.Status = func(s string) { status = s }
	s := tuikittest.NewScreen(30, 1)
	r := core.Rect{W: 30, H: 1}
	// Labels need 1+6+1+12+1+9 = 30 columns; give them 29.
	tr.Layout(core.Rect{W: 29, H: 1}, "")
	if len(tr.Hidden) != 0 {
		t.Fatalf("Shorts fit, yet hidden %v", tr.Hidden)
	}
	tr.Draw(s, r, nil, false)
	if row := s.Row(0); !strings.Contains(row, " Prop ") || !strings.Contains(row, " Mon ") || strings.Contains(row, "Properties") {
		t.Fatalf("packed row did not draw its Shorts: %q", row)
	}
	tr.RunCell(2)
	if status != "Monitor: Requires VIEW SERVER STATE" {
		t.Fatalf("refusal named the Short: %q", status)
	}
	tr.Layout(r, "")
	if tr.Cells[1].Rect.W != 12 {
		t.Fatalf("Labels fit 30 columns, yet Properties got %+v", tr.Cells[1].Rect)
	}
	// Too narrow even for the Shorts: both hide all but Help, so Labels stay.
	tr.Layout(core.Rect{W: 18, H: 1}, "")
	items := tr.OverflowItems(nil, nil, tr.RunCell)
	if !slices.Equal(tr.Hidden, []int{1, 2}) || len(items) != 2 || items[0].Label != "Properties" {
		t.Fatalf("narrow row: hidden %v, items %+v", tr.Hidden, items)
	}
}

func TestToolRowLayoutCompactKeepsLongestPackedFormsAndFocus(t *testing.T) {
	tr := newTestToolRow("Help", "Properties", "Monitor")
	tr.Cells[1].Shorts = []string{"Props", "Prop"}
	tr.Cells[2].Shorts = []string{"Mon"}
	ran := -1
	for i := range tr.Cells {
		tr.Cells[i].Action = func() { ran = i }
	}
	tr.Layout(core.Rect{W: 80, H: 1}, "")
	tr.Focus(true)
	tr.FocusLast()
	r := core.Rect{X: 3, Y: 1, W: 29, H: 1}
	end := tr.LayoutCompact(r, "")
	if end != 29 || len(tr.Hidden) != 0 ||
		tr.Cells[1].text() != "Props" || tr.Cells[2].text() != "Monitor" ||
		tr.Cells[1].Rect != (core.Rect{X: 11, Y: 1, W: 7, H: 1}) ||
		tr.Cells[2].Rect != (core.Rect{X: 19, Y: 1, W: 9, H: 1}) {
		t.Fatalf("compact placement: end %d, hidden %v, cells %+v", end, tr.Hidden, tr.Cells)
	}
	s := tuikittest.NewScreen(40, 4)
	tr.Draw(s, r, nil, false)
	if row := s.Row(1); !strings.Contains(row, " Props ") || !strings.Contains(row, " Monitor ") {
		t.Fatalf("winning labels were lost after restoring alternatives: %q", row)
	}
	x, y, visible := s.Cursor()
	if i, ok := tr.FocusedCell(); !ok || i != 2 || !visible || !tr.Cells[2].Rect.Contains(x, y) {
		t.Fatal("an intermediate candidate stole the final visible cell's cursor")
	}
	tr.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if ran != 2 {
		t.Fatalf("Enter ran %d instead of the retained cell", ran)
	}
	tr.Cells[1].Disabled, tr.Cells[1].Reason = true, "not available"
	said := ""
	tr.Status = func(text string) { said = text }
	tr.RunCell(1)
	if ran != 2 || said != "Properties: not available" {
		t.Fatalf("compact label replaced the action gate/full refusal: ran %d, said %q", ran, said)
	}
}

func TestToolRowLayoutCompactRestoresFormsAcrossBounds(t *testing.T) {
	tr := newTestToolRow("Help", "Properties", "Monitor")
	forms := [][]string{nil, {"Props", "Prop"}, {"Mon"}}
	for i := range tr.Cells {
		tr.Cells[i].Shorts = forms[i]
	}
	for _, r := range []core.Rect{
		{W: 29, H: 1}, {W: 16, H: 1}, {W: 30, H: 1},
		{W: 0, H: 1}, {W: 29, H: 1}, {W: 60, H: 0}, {W: 30, H: 1},
	} {
		end := tr.LayoutCompact(r, "")
		for i, c := range tr.Cells {
			if !slices.Equal(c.Shorts, forms[i]) || (c.Shorts == nil) != (forms[i] == nil) {
				t.Fatalf("bounds %+v destroyed cell %d alternatives: %v", r, i, c.Shorts)
			}
			if !c.Rect.IsZero() && (c.Rect.X < r.X || c.Rect.Right() > r.Right() || c.Rect.H != r.H) {
				t.Fatalf("bounds %+v: cell %d escaped: %+v", r, i, c.Rect)
			}
		}
		switch {
		case r.H == 0:
			if end != r.X || tr.HasVisibleCells() {
				t.Fatal("zero-height compact row remained interactive")
			}
		case r.W == 29:
			if tr.Cells[1].text() != "Props" || tr.Cells[2].text() != "Monitor" {
				t.Fatal("repeated packed layout lost its longest fitting forms")
			}
		case r.W == 30:
			if tr.Cells[1].text() != "Properties" || len(tr.Hidden) != 0 || end != 31 {
				t.Fatal("widening failed to recover full labels")
			}
		case r.W == 16:
			items := tr.OverflowItems(nil, nil, tr.RunCell)
			if !slices.Equal(tr.Hidden, []int{1, 2}) || len(items) != 2 ||
				items[0].Label != "Properties" || items[1].Label != "Monitor" || tr.More.Rect.IsZero() {
				t.Fatalf("compact overflow lost full labels: hidden %v, items %+v", tr.Hidden, items)
			}
		}
	}
}

func TestToolRowLayoutCompactUsesDisplayWidthsAndPrefix(t *testing.T) {
	for _, tc := range []struct {
		name, label, short string
	}{
		{"wide", "\u754c\u754c", "\u754c"},
		{"combining", "e\u0301e\u0301e\u0301e\u0301", "e\u0301e\u0301"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := newTestToolRow("Properties", tc.label)
			tr.Cells[0].Shorts = []string{"Props", "Prp"}
			tr.Cells[1].Shorts = []string{tc.short}
			r := core.Rect{X: 2, Y: 1, W: 19, H: 1}
			end := tr.LayoutCompact(r, "Rate:")
			if end != 22 || len(tr.Hidden) != 0 || !tr.PrefixShown(r) ||
				tr.Cells[0].text() != "Prp" || tr.Cells[1].text() != tc.label ||
				tr.Cells[1].Rect != (core.Rect{X: 15, Y: 1, W: 6, H: 1}) {
				t.Fatalf("display-width search: end %d, hidden %v, cells %+v", end, tr.Hidden, tr.Cells)
			}
			s := tuikittest.NewScreen(30, 3)
			tr.Draw(s, r, nil, false)
			if row := s.Row(1); !strings.Contains(row, " Prp ") || !strings.Contains(row, tc.label) {
				t.Fatalf("compact Unicode labels not drawn: %q", row)
			}
		})
	}
}

func TestToolRowLayoutCompactKeepsUniformSlotAlternatives(t *testing.T) {
	tr := newTestToolRow("Help", "NewQuery", "Refresh", "ObjectExplorer")
	tr.Numbered, tr.Uniform = true, true
	tr.Cells[1].Shorts = []string{"New"}
	tr.Cells[3].Shorts = []string{"Explorer", "Expl"}
	r := core.Rect{W: 38, H: 1}
	if end := tr.LayoutCompact(r, "ignored prefix"); end != r.Right() ||
		!tr.Uniformed() || tr.Cells[1].text() != "New" || tr.Cells[3].text() != "Explorer" {
		t.Fatalf("uniform slots lost individual fitting: %+v", tr.Cells)
	}
}

func TestToolRowLayoutCompactKeepsBlankSlotNumbersAndOverflowGates(t *testing.T) {
	tr := newTestToolRow("Help", "C", "", "", "", "", "", "", "", "Quitting")
	tr.Numbered, tr.Uniform, tr.KeepFirst = true, true, true
	tr.Cells[0].KeepVisible = true
	tr.Cells[9].Shorts = []string{"Quit", "Q"}
	ran, said := 0, ""
	tr.Cells[9].Action = func() { ran++ }
	tr.Status = func(text string) { said = text }
	r := core.Rect{W: 24, H: 1}
	if end := tr.LayoutCompact(r, ""); end != 22 || tr.Uniformed() || len(tr.Hidden) != 0 {
		t.Fatalf("packed blank-slot layout: end %d, hidden %v", end, tr.Hidden)
	}
	s := tuikittest.NewScreen(24, 1)
	tr.DrawStatus(s, r, nil)
	if row := s.Row(0); !strings.Contains(row, "10Quit ") || strings.Contains(row, "10Quitting") {
		t.Fatalf("packed row lost winning short or original number: %q", row)
	}
	if tr.RunPosition(3, nil, r) || !tr.RunPosition(10, nil, r) || ran != 1 {
		t.Fatal("compact fitting changed blank-slot/Alt+0 targets")
	}
	r.W = 12
	tr.LayoutCompact(r, "")
	tr.Cells[9].Disabled, tr.Cells[9].Reason = true, "not now"
	items := tr.OverflowItems(nil, nil, tr.RunCell)
	last := items[len(items)-1]
	if last.Label != "10 Quitting" || last.AltKey != '0' || last.Enabled() ||
		last.Note != "not now" || tr.More.Rect.IsZero() {
		t.Fatalf("compact overflow lost full name, number or gate: %+v", last)
	}
	last.Action()
	if ran != 1 || said != "Quitting: not now" {
		t.Fatal("compact overflow bypassed refusal")
	}
	tr.Cells[9].Disabled = false
	last.Action()
	if !last.Enabled() || ran != 2 {
		t.Fatal("compact overflow froze its live gate")
	}
}

// TestToolRowPlacesEveryCellThatFits: cells get one space of padding either
// side and one gap between, after a one-column margin; no More when nothing is
// hidden, and the returned end is past the last cell plus a gap.
func TestToolRowPlacesEveryCellThatFits(t *testing.T) {
	tr := newTestToolRow("Refresh", "Pause")
	end := tr.Layout(core.Rect{X: 10, Y: 3, W: 40, H: 1}, "")
	if want := (core.Rect{X: 11, Y: 3, W: 9, H: 1}); tr.Cells[0].Rect != want {
		t.Errorf("cell 0 = %+v, want %+v", tr.Cells[0].Rect, want)
	}
	if want := (core.Rect{X: 21, Y: 3, W: 7, H: 1}); tr.Cells[1].Rect != want {
		t.Errorf("cell 1 = %+v, want %+v", tr.Cells[1].Rect, want)
	}
	if end != 29 || len(tr.Hidden) != 0 || !tr.More.Rect.IsZero() {
		t.Errorf("end %d, hidden %v, More %+v; want 29, none, zero", end, tr.Hidden, tr.More.Rect)
	}
}

// TestToolRowMenuAnchorDropsBelowTheCellOrTheFallback: a shown cell and More
// anchor one row under their left edge; a hidden cell uses More. An index past
// the row and More when nothing overflowed fall back to the host's rect, so a menu
// never opens at the screen origin.
func TestToolRowMenuAnchorDropsBelowTheCellOrTheFallback(t *testing.T) {
	tr := newTestToolRow("Refresh", "A much longer label", "B")
	tr.Layout(core.Rect{X: 5, Y: 2, W: 30, H: 1}, "")
	if !slices.Equal(tr.Hidden, []int{1, 2}) || tr.More.Rect.IsZero() {
		t.Fatalf("layout: hidden %v, More %+v; want [1 2] behind More", tr.Hidden, tr.More.Rect)
	}
	fb := core.Rect{X: 40, Y: 9, W: 20, H: 10}
	for _, c := range []struct {
		name   string
		i      int
		wx, wy int
	}{
		{"shown cell", 0, tr.Cells[0].Rect.X, 3},
		{"More", -1, tr.More.Rect.X, 3},
		{"hidden cell", 1, tr.More.Rect.X, 3},
		{"past the row", 7, 40, 10},
	} {
		if x, y := tr.MenuAnchor(c.i, fb); x != c.wx || y != c.wy {
			t.Errorf("%s: anchor (%d,%d), want (%d,%d)", c.name, x, y, c.wx, c.wy)
		}
	}

	tr = newTestToolRow("A")
	tr.Layout(core.Rect{X: 5, Y: 2, W: 30, H: 1}, "")
	if x, y := tr.MenuAnchor(-1, fb); x != 40 || y != 10 {
		t.Errorf("More with nothing hidden: anchor (%d,%d), want the fallback (40,10)", x, y)
	}
}

func TestToolRowKeepsDropdownVisibleAcrossActionWidths(t *testing.T) {
	for _, width := range []int{9, 20, 29, 32, 60, 80, 83, 110} {
		for _, action := range []string{"Pause", "Continue"} {
			tr := newTestToolRow("5 min", "15 min", "30 min", action, "Refresh now", "History: 24 h [v]")
			history := len(tr.Cells) - 1
			tr.Cells[history].KeepVisible = true
			called := false
			tr.Cells[history].Action = func() { called = true }
			r := core.Rect{X: 7, Y: 3, W: width, H: 1}
			tr.Layout(r, "Refresh rate:")
			cell := tr.Cells[history].Rect
			if width < 29 {
				if cell.IsZero() && (tr.More.Rect.IsZero() || !slices.Contains(tr.Hidden, history)) {
					t.Fatal("a hidden dropdown must remain reachable through More")
				}
				continue
			}
			if cell.IsZero() || !r.Contains(cell.X, cell.Y) || cell.Right() > r.Right() {
				t.Fatalf("width %d, %s: kept dropdown is hidden or outside row: %+v", width, action, cell)
			}
			if !tr.More.Rect.IsZero() && tr.More.Rect.Right() >= cell.X {
				t.Fatal("More must not replace or overlap the kept dropdown")
			}
			x, y := tr.MenuAnchor(history, r)
			if x != cell.X || y != cell.Bottom() {
				t.Fatal("dropdown menu did not anchor immediately below its cell")
			}
			var menu recordingMenu
			tr.Press(r, cell.X+1, cell.Y, &menu, r)
			if !called || len(menu.items) != 0 {
				t.Fatal("clicking the kept dropdown must run its action without opening overflow")
			}
			tr.Layout(core.Rect{X: r.X, Y: r.Y, W: 180, H: 1}, "Refresh rate:")
			if !tr.PrefixShown(core.Rect{X: r.X, Y: r.Y, W: 180, H: 1}) || len(tr.Hidden) != 0 {
				t.Fatal("widening the row must restore prefix and ordinary controls")
			}
		}
	}
}

func TestToolRowReservesMinimumWidthForKeptCell(t *testing.T) {
	tr := newTestToolRow("Refresh", "History")
	tr.Cells[1].KeepVisible = true
	tr.Cells[1].MinWidth = 25
	r := core.Rect{W: 35, H: 1}
	tr.Layout(r, "")
	cell := tr.Cells[1].Rect
	if cell.W != 25 || cell.Right() > r.Right() || tr.More.Rect.IsZero() ||
		tr.More.Rect.Right() >= cell.X || tr.CellAt(cell.Right()-1, cell.Y) != 1 {
		t.Fatal("minimum width must participate in fitting, placement, and hit testing")
	}
}

func TestToolRowKeepVisibleDoesNotHideFittingPrefix(t *testing.T) {
	tr := newTestToolRow("A", "B")
	tr.Cells[1].KeepVisible = true
	r := core.Rect{W: 15, H: 1}
	tr.Layout(r, "Label:")
	if !tr.PrefixShown(r) || len(tr.Hidden) != 0 || !tr.More.Rect.IsZero() {
		t.Fatal("keeping a cell visible must not hide a prefix when the whole row fits")
	}
}

// TestToolRowCollapsesTheTailIntoMore: what does not fit is the row's tail,
// and More is placed inside the row after the cells that stayed.
func TestToolRowCollapsesTheTailIntoMore(t *testing.T) {
	tr := newTestToolRow("Refresh", "A much longer label", "B", "C")
	r := core.Rect{X: 0, Y: 0, W: 30, H: 1}
	tr.Layout(r, "")
	if !slices.Equal(tr.Hidden, []int{1, 2, 3}) {
		t.Fatalf("hidden = %v, want the tail [1 2 3] — never a later, shorter cell squeezed in", tr.Hidden)
	}
	if tr.More.Label != Strings.More || tr.More.Rect.X != tr.Cells[0].Rect.Right()+ToolRowGap {
		t.Errorf("More = %+v, want it right after Refresh", tr.More)
	}
	if tr.More.Rect.Right() > r.Right() {
		t.Errorf("More runs past the row: %+v", tr.More.Rect)
	}
	for _, i := range tr.Hidden {
		if !tr.Cells[i].Rect.IsZero() {
			t.Errorf("hidden cell %d still has a rect", i)
		}
	}
}

// TestToolRowMoreTakesThePrefixsPlace on a row too narrow for both, and
// PrefixShown says so.
func TestToolRowMoreTakesThePrefixsPlace(t *testing.T) {
	tr := newTestToolRow("1 s", "5 s")
	r := core.Rect{X: 0, Y: 0, W: 12, H: 1}
	tr.Layout(r, "Refresh rate:")
	if tr.More.Rect.X != 1 || tr.PrefixShown(r) {
		t.Errorf("More at %d, prefix shown %v; want More at 1 in the prefix's place", tr.More.Rect.X, tr.PrefixShown(r))
	}
	tr.Layout(core.Rect{W: 60, H: 1}, "Refresh rate:")
	if !tr.PrefixShown(core.Rect{W: 60, H: 1}) {
		t.Error("a row with room for everything hid the prefix")
	}
}

// TestToolRowNoOverflowDropsWithoutMore: the drop-only row hides the same
// tail but puts no More cell up.
func TestToolRowNoOverflowDropsWithoutMore(t *testing.T) {
	tr := newTestToolRow("A: statement 1/2", "B: statement 1/2")
	tr.NoOverflow = true
	tr.Layout(core.Rect{W: 25, H: 1}, "")
	if !slices.Equal(tr.Hidden, []int{1}) || !tr.More.Rect.IsZero() {
		t.Errorf("hidden %v, More %+v; want [1] and no More", tr.Hidden, tr.More.Rect)
	}
}

// TestToolRowWithNoRowHidesEverything: a host with no room for the row passes
// a zero rect; nothing is placed and there is nothing to collapse into.
func TestToolRowWithNoRowHidesEverything(t *testing.T) {
	tr := newTestToolRow("Refresh")
	tr.Layout(core.Rect{W: 40, H: 1}, "")
	tr.Layout(core.Rect{}, "")
	if !tr.Cells[0].Rect.IsZero() || !tr.More.Rect.IsZero() || len(tr.Hidden) != 0 {
		t.Errorf("cell %+v, More %+v, hidden %v; want all empty", tr.Cells[0].Rect, tr.More.Rect, tr.Hidden)
	}
	if tr.CellAt(1, 0) != -1 {
		t.Error("a cell that is not on screen was hit")
	}
}

// TestToolRowOverflowItemsCarryTheCellsGate: with nil predicates the menu
// reads each cell's Disabled and Reason; the note is set only for a cell
// withheld now, and a selected cell keeps its bullet.
func TestToolRowOverflowItemsCarryTheCellsGate(t *testing.T) {
	ran := -1
	tr := &ToolRow{Cells: []ToolCell{
		{Label: "Refresh"},
		{Label: "5 s", Selected: true},
		{Label: "Install", Disabled: true, Reason: "Requires CONTROL SERVER"},
	}, Hidden: []int{1, 2}}
	items := tr.OverflowItems(nil, nil, func(i int) { ran = i })
	if len(items) != 2 || items[0].Label != "• 5 s" || items[1].Label != "Install" {
		t.Fatalf("items = %+v", items)
	}
	if !items[0].enabled() || items[0].Note != "" {
		t.Errorf("an enabled cell's item: enabled %v, note %q", items[0].enabled(), items[0].Note)
	}
	if items[1].enabled() || items[1].Note != "Requires CONTROL SERVER" {
		t.Errorf("a disabled cell's item: enabled %v, note %q", items[1].enabled(), items[1].Note)
	}
	items[0].Action()
	if ran != 1 {
		t.Errorf("run got %d, want the cell's index 1", ran)
	}
}

// TestToolRowRunGatesAndExplains: Run acts only on an allowed cell, reports a
// withheld one as "Label: reason" (the label without its "..."), stays silent without a reason, reads the
// cell's own fields when given nil, and ignores an index outside the row.
func TestToolRowRunGatesAndExplains(t *testing.T) {
	ran := -1
	tr := &ToolRow{Cells: []ToolCell{
		{Label: "Refresh", Action: func() { ran = 0 }},
		{Label: "Recycle...", Disabled: true, Reason: "Requires sysadmin", Action: func() { ran = 1 }},
		{Label: "Pause", Disabled: true, Action: func() { ran = 2 }},
		{Label: "Inert"},
	}}
	var said []string
	status := func(s string) { said = append(said, s) }

	tr.Run(0, nil, nil, status)
	if ran != 0 || len(said) != 0 {
		t.Fatalf("allowed cell: ran %d, said %q", ran, said)
	}
	ran = -1
	tr.Run(1, nil, nil, status)
	if ran != -1 || !slices.Equal(said, []string{"Recycle: Requires sysadmin"}) {
		t.Fatalf("withheld cell: ran %d, said %q", ran, said)
	}
	said = nil
	tr.Run(2, nil, nil, status)
	if ran != -1 || len(said) != 0 {
		t.Fatalf("withheld cell without a reason: ran %d, said %q", ran, said)
	}
	for _, i := range []int{-1, 3, 4} {
		tr.Run(i, nil, nil, status)
	}
	if ran != -1 || len(said) != 0 {
		t.Fatalf("out of range / no action: ran %d, said %q", ran, said)
	}

	// The host's predicates override the fields, both ways.
	tr.Run(0, func(int) bool { return true }, func(int) string { return "busy" }, status)
	tr.Run(1, func(int) bool { return false }, nil, status)
	if ran != 1 || !slices.Equal(said, []string{"Refresh: busy"}) {
		t.Fatalf("host predicates: ran %d, said %q", ran, said)
	}
}

// recordingMenu is a MenuShower that keeps what it was asked to show.
type recordingMenu struct {
	x, y  int
	items []MenuItem
}

func (m *recordingMenu) Show(x, y int, items []MenuItem) { m.x, m.y, m.items = x, y, items }

// TestToolRowGateSetOnceReachesEveryPath: with Disabled, Reason and Status set
// on the row, RunCell, Run with nil arguments and the More menu all ask the
// row's gate over the cells' fields, so the click and the menu cannot disagree;
// an argument passed to Run still wins over the row's.
func TestToolRowGateSetOnceReachesEveryPath(t *testing.T) {
	ran := -1
	var said []string
	tr := &ToolRow{
		Cells: []ToolCell{
			{Label: "Refresh", Disabled: true, Action: func() { ran = 0 }},
			{Label: "Export...", Action: func() { ran = 1 }},
			{Label: "Find", Action: func() { ran = 2 }},
		},
		Disabled: func(i int) bool { return i == 1 },
		Reason:   func(i int) string { return "no events" },
		Status:   func(s string) { said = append(said, s) },
	}

	tr.RunCell(0)
	if ran != 0 || len(said) != 0 {
		t.Fatalf("row-allowed cell (field says disabled): ran %d, said %q", ran, said)
	}
	ran = -1
	tr.RunCell(1)
	if ran != -1 || !slices.Equal(said, []string{"Export: no events"}) {
		t.Fatalf("row-withheld cell: ran %d, said %q", ran, said)
	}
	said = nil
	var other []string
	tr.Run(1, func(int) bool { return true }, func(int) string { return "busy" }, func(s string) { other = append(other, s) })
	if ran != -1 || len(said) != 0 || !slices.Equal(other, []string{"Export: busy"}) {
		t.Fatalf("arguments over the row: ran %d, row status %q, arg status %q", ran, said, other)
	}

	tr.Layout(core.Rect{X: 2, Y: 4, W: 22, H: 1}, "")
	if !slices.Equal(tr.Hidden, []int{1, 2}) || tr.More.Rect.IsZero() {
		t.Fatalf("layout: hidden %v, More %+v; want [1 2] behind More", tr.Hidden, tr.More.Rect)
	}
	var m recordingMenu
	tr.OverflowMenu(&m, core.Rect{X: 30, Y: 9})
	if m.x != tr.More.Rect.X || m.y != 5 || len(m.items) != 2 {
		t.Fatalf("menu at (%d,%d) with %d items; want under More with 2", m.x, m.y, len(m.items))
	}
	if m.items[0].enabled() || m.items[0].Note != "no events" || !m.items[1].enabled() || m.items[1].Note != "" {
		t.Errorf("items' gate: %v %q / %v %q", m.items[0].enabled(), m.items[0].Note, m.items[1].enabled(), m.items[1].Note)
	}
	m.items[0].Action()
	m.items[1].Action()
	if ran != 2 || !slices.Equal(said, []string{"Export: no events"}) {
		t.Errorf("menu actions go through RunCell: ran %d, said %q", ran, said)
	}

	said = nil
	tr.ReasonOnly = true
	tr.RunCell(1)
	if !slices.Equal(said, []string{"no events"}) {
		t.Errorf("ReasonOnly: said %q, want the reason without the label", said)
	}
}

// TestToolRowPressRunsTheCellOrOpensMore: a press on a cell runs it through
// the row's gate, on More pops the menu under More, on a gap or the prefix is
// claimed and does nothing, and off the row (or on a row Layout gave no
// height) is not claimed.
func TestToolRowPressRunsTheCellOrOpensMore(t *testing.T) {
	ran := -1
	var said []string
	tr := &ToolRow{
		Cells: []ToolCell{
			{Label: "Refresh", Action: func() { ran = 0 }},
			{Label: "Pause", Action: func() { ran = 1 }},
			{Label: "Export...", Action: func() { ran = 2 }},
			{Label: "Find", Action: func() { ran = 3 }},
		},
		Disabled: func(i int) bool { return i == 1 },
		Reason:   func(int) string { return "nothing to pause" },
		Status:   func(s string) { said = append(said, s) },
	}
	r := core.Rect{X: 2, Y: 4, W: 34, H: 1}
	tr.Layout(r, "Go:")
	if !slices.Equal(tr.Hidden, []int{2, 3}) || tr.More.Rect.IsZero() {
		t.Fatalf("layout: hidden %v, More %+v; want [2 3] behind More", tr.Hidden, tr.More.Rect)
	}
	fb := core.Rect{X: 30, Y: 9, W: 10, H: 5}
	var m recordingMenu

	if !tr.Press(r, tr.Cells[0].Rect.X, 4, &m, fb) || ran != 0 || m.items != nil {
		t.Fatalf("press on a cell: ran %d, menu %v", ran, m.items)
	}
	ran = -1
	if !tr.Press(r, tr.Cells[1].Rect.Right()-1, 4, &m, fb) || ran != -1 ||
		!slices.Equal(said, []string{"Pause: nothing to pause"}) {
		t.Fatalf("press on a withheld cell: ran %d, said %q", ran, said)
	}
	if !tr.Press(r, tr.More.Rect.X+1, 4, &m, fb) || ran != -1 || len(m.items) != 2 ||
		m.x != tr.More.Rect.X || m.y != 5 {
		t.Fatalf("press on More: ran %d, menu at (%d,%d) with %d items", ran, m.x, m.y, len(m.items))
	}
	m = recordingMenu{}
	for _, x := range []int{r.X + 1, tr.Cells[0].Rect.Right(), r.Right() - 1} {
		if !tr.Press(r, x, 4, &m, fb) || ran != -1 || m.items != nil {
			t.Errorf("press on the gap at %d: not claimed, or ran %d / menu %v", x, ran, m.items)
		}
	}
	for _, p := range [][2]int{{tr.Cells[0].Rect.X, 3}, {tr.Cells[0].Rect.X, 5}, {r.X - 1, 4}, {r.Right(), 4}} {
		if tr.Press(r, p[0], p[1], &m, fb) {
			t.Errorf("press off the row at %v was claimed", p)
		}
	}
	if tr.Press(core.Rect{X: 2, Y: 4, W: 34}, tr.Cells[0].Rect.X, 4, &m, fb) || ran != -1 {
		t.Errorf("a row with no height claimed the press (ran %d)", ran)
	}
	if len(said) != 1 {
		t.Errorf("status said %q, want only the withheld cell's refusal", said)
	}
}

func TestToolRowWithoutMenuConsumesOverflowAndKeepsActions(t *testing.T) {
	ran := 0
	tr := newTestToolRow("First action", "Second action", "Third action")
	tr.Numbered = true
	for i := range tr.Cells {
		tr.Cells[i].Action = func() { ran++ }
	}
	r := core.Rect{X: 2, Y: 4, W: 12, H: 1}
	tr.Layout(r, "")
	more := tr.More.Rect
	if more.IsZero() || len(tr.Hidden) != len(tr.Cells) {
		t.Fatal("fixture did not put all actions behind More")
	}
	tr.OverflowMenu(nil, r)
	if !tr.Press(r, more.X, more.Y, nil, r) || !tr.RunPosition(1, nil, r) ||
		ran != 0 || tr.More.Rect != more || len(tr.Hidden) != len(tr.Cells) {
		t.Fatal("missing menu leaked overflow input, ran an action or changed placement")
	}
	r.W = 120
	tr.Layout(r, "")
	if !tr.Press(r, tr.Cells[0].Rect.X, r.Y, nil, r) ||
		!tr.RunPosition(1, nil, r) || ran != 2 {
		t.Fatal("missing overflow menu disabled ordinary mouse or keyboard actions")
	}
}

// TestToolRowRunLabelDropsTheMenuAndDialogMarks: "Label: reason" reads the
// label without the marks that say a dialog or menu follows.
func TestToolRowRunLabelDropsTheMenuAndDialogMarks(t *testing.T) {
	for in, want := range map[string]string{
		"Recycle...":        "Recycle",
		"Export…":           "Export",
		"Log: SQL Server ▾": "Log: SQL Server",
		"Refresh":           "Refresh",
		"Install in master": "Install in master",
	} {
		if got := runLabel(in); got != want {
			t.Errorf("runLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

// toolRowDrawn lays out a row of A, B, C and a long tail in a row narrow
// enough for More, and draws it with disabled and moreDim.
func toolRowDrawn(t *testing.T, mutate func(*ToolRow), disabled func(int) bool, moreDim bool) (*ToolRow, *tuikittest.Screen) {
	t.Helper()
	tr := newTestToolRow("A", "B", "C", "A much longer tail label")
	if mutate != nil {
		mutate(tr)
	}
	r := core.Rect{X: 0, Y: 0, W: 24, H: 1}
	tr.Layout(r, "")
	if tr.More.Rect.IsZero() || len(tr.Hidden) == 0 {
		t.Fatalf("setup: want an overflowed row, got hidden %v More %+v", tr.Hidden, tr.More.Rect)
	}
	s := tuikittest.NewScreen(24, 1)
	tr.Draw(s, r, disabled, moreDim)
	return tr, s
}

func cellStyle(s *tuikittest.Screen, c ToolCell) tcell.Style { return s.StyleAt(c.Rect.X+1, c.Rect.Y) }

// TestToolRowAlignRightPinsTrailingLinkCell: an AlignRight cell sits against
// the right edge with the left margin's one column, the right text fits
// between the two groups, a Link label is underlined but its padding is not,
// and a row with More pins nothing.
func TestToolRowAlignRightPinsTrailingLinkCell(t *testing.T) {
	tr := newTestToolRow("A", "Open")
	tr.Cells[1].AlignRight, tr.Cells[1].Link = true, true
	r := core.Rect{W: 30, H: 1}
	s := tuikittest.NewScreen(30, 1)
	tr.DrawWithText(s, r, "", "note", false)
	open := tr.Cells[1].Rect
	if open.Right() != r.Right()-1 {
		t.Fatalf("pinned cell %+v, want right edge %d", open, r.Right()-1)
	}
	if tr.TextEnd() != tr.Cells[0].Rect.Right()+ToolRowGap {
		t.Errorf("TextEnd = %d, want the end of the unpinned group", tr.TextEnd())
	}
	if got := s.Row(0)[tr.TextEnd() : tr.TextEnd()+4]; got != "note" {
		t.Errorf("text after the left group = %q, want note left-aligned", got)
	}
	if !s.StyleAt(open.X+1, 0).HasUnderline() || s.StyleAt(open.X, 0).HasUnderline() {
		t.Error("Link must underline the label and not its padding")
	}
	tr.Layout(core.Rect{W: 6, H: 1}, "")
	if !tr.More.Rect.IsZero() && tr.pinStart != 0 {
		t.Error("an overflowed row pinned a cell after More")
	}

	// reserveText: the pinned cell still ends at the full row's edge and the
	// reserved columns hold the text between the groups.
	r = core.Rect{W: 20, H: 1}
	s = tuikittest.NewScreen(20, 1)
	tr.DrawWithText(s, r, "", "status", true)
	if got := tr.Cells[1].Rect.Right(); got != r.Right()-1 {
		t.Errorf("reserveText: pinned cell ends at %d, want %d", got, r.Right()-1)
	}
	if !strings.Contains(s.Row(0), "status") {
		t.Errorf("reserveText: text lost: %q", s.Row(0))
	}
}

// TestToolRowDrawOnGroundIsOneBar: on a host ground every column, gaps and
// cells alike, keeps that background, so the cells never read as chips.
func TestToolRowDrawOnGroundIsOneBar(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	for name, p := range map[string]theme.Palette{"Default": theme.Default, "MC": theme.MC} {
		theme.SetPalette(p)
		ground := theme.StyleToolCellSelected()
		tr := newTestToolRow("[<]", "[>]")
		r := core.Rect{W: 12, H: 1}
		tr.Layout(r, "")
		s := tuikittest.NewScreen(12, 1)
		tr.DrawOnGround(s, r, ground, func(i int) bool { return i == 1 }, false)
		for x := range r.W {
			if bg := s.StyleAt(x, 0).GetBackground(); bg != ground.GetBackground() {
				t.Fatalf("%s: column %d background %v, want the ground %v", name, x, bg, ground.GetBackground())
			}
		}
		if !cellStyle(s, tr.Cells[1]).HasDim() || cellStyle(s, tr.Cells[0]).HasDim() {
			t.Errorf("%s: only the disabled cell must be dimmed", name)
		}
	}
}

// TestToolRowCellsAsTabsMatchTabBar: in the mc palettes a plain cell is on the
// menu-bar ground like an inactive tab, even on a host row of another colour,
// and a selected one takes the active-tab style.
func TestToolRowCellsAsTabsMatchTabBar(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	for name, p := range map[string]theme.Palette{"MC": theme.MC, "MCRetro": theme.MCRetro} {
		theme.SetPalette(p)
		tr, s := toolRowDrawn(t, func(tr *ToolRow) { tr.Cells[2].Selected = true }, nil, false)
		if got := cellStyle(s, tr.Cells[0]); got != theme.StyleMenuBar() {
			t.Errorf("%s: plain cell style = %v, want the menu bar's", name, got)
		}
		if got := cellStyle(s, tr.Cells[2]); got != activeTabStyle() {
			t.Errorf("%s: selected cell style = %v, want the active tab's", name, got)
		}
		r := core.Rect{W: 60, H: 1}
		tr.Layout(r, "")
		s = tuikittest.NewScreen(60, 1)
		tr.DrawWithStyle(s, r, theme.StylePanel(), nil, false)
		if got := cellStyle(s, tr.Cells[0]); got != theme.StyleMenuBar() {
			t.Errorf("%s: plain cell on a panel row = %v, want the menu bar's", name, got)
		}
	}
}

// TestToolRowDrawPaintsEachCellsState: the bar, a plain cell in the tooltip
// scheme, a disabled one dimmed, a selected one in the selected look, and a
// cell both disabled and selected dimmed.
func TestToolRowDrawPaintsEachCellsState(t *testing.T) {
	tr, s := toolRowDrawn(t, func(tr *ToolRow) {
		tr.Cells[1].Disabled = true
		tr.Cells[2].Selected = true
	}, nil, false)
	dim := theme.StyleTooltip().Foreground(theme.Active().TextDim)
	if got := s.StyleAt(tr.Cells[0].Rect.X-1, 0); got != theme.StyleMenuBar() {
		t.Errorf("bar margin style = %v, want StyleMenuBar", got)
	}
	if got := cellStyle(s, tr.Cells[0]); got != theme.StyleTooltip() {
		t.Errorf("plain cell style = %v, want StyleTooltip", got)
	}
	if got := cellStyle(s, tr.Cells[1]); got != dim {
		t.Errorf("disabled cell style = %v, want dimmed", got)
	}
	if got := cellStyle(s, tr.Cells[2]); got != theme.StyleMenuSelected().Bold(true) {
		t.Errorf("selected cell style = %v, want StyleMenuSelected bold", got)
	}
	if got := cellStyle(s, tr.More); got != theme.StyleTooltip() {
		t.Errorf("More style = %v, want undimmed without moreDim", got)
	}
	if r := s.RuneAt(tr.Cells[0].Rect.X+1, 0); r != 'A' {
		t.Errorf("cell 0 label rune = %q, want 'A' after one space of padding", r)
	}

	tr, s = toolRowDrawn(t, func(tr *ToolRow) {
		tr.Cells[0].Disabled, tr.Cells[0].Selected = true, true
	}, nil, false)
	if got := cellStyle(s, tr.Cells[0]); got != dim {
		t.Errorf("disabled+selected cell style = %v, want dimmed: Disabled wins", got)
	}
}

// TestToolRowDrawAsksThePredicateOverTheField: a non-nil disabled replaces
// the Disabled field, as in Run.
func TestToolRowDrawAsksThePredicateOverTheField(t *testing.T) {
	dim := theme.StyleTooltip().Foreground(theme.Active().TextDim)
	tr, s := toolRowDrawn(t, func(tr *ToolRow) { tr.Cells[0].Disabled = true },
		func(i int) bool { return i == 1 }, false)
	if got := cellStyle(s, tr.Cells[0]); got != theme.StyleTooltip() {
		t.Errorf("field-disabled cell = %v, want undimmed: the predicate decides", got)
	}
	if got := cellStyle(s, tr.Cells[1]); got != dim {
		t.Errorf("predicate-disabled cell = %v, want dimmed", got)
	}
}

// TestToolRowDrawAsksTheRowsDisabled: with nil passed, the row's Disabled
// replaces the cell field, as in Run, so a cell that looks inert is.
func TestToolRowDrawAsksTheRowsDisabled(t *testing.T) {
	dim := theme.StyleTooltip().Foreground(theme.Active().TextDim)
	tr, s := toolRowDrawn(t, func(tr *ToolRow) {
		tr.Cells[0].Disabled = true
		tr.Disabled = func(i int) bool { return i == 1 }
	}, nil, false)
	if got := cellStyle(s, tr.Cells[0]); got != theme.StyleTooltip() {
		t.Errorf("field-disabled cell = %v, want undimmed: the row's predicate decides", got)
	}
	if got := cellStyle(s, tr.Cells[1]); got != dim {
		t.Errorf("row-disabled cell = %v, want dimmed", got)
	}
}

// TestToolRowDrawDimsMoreOnlyOnMoreDim, whatever the cells' state.
func TestToolRowDrawDimsMoreOnlyOnMoreDim(t *testing.T) {
	dim := theme.StyleTooltip().Foreground(theme.Active().TextDim)
	tr, s := toolRowDrawn(t, nil, func(int) bool { return true }, false)
	if got := cellStyle(s, tr.More); got != theme.StyleTooltip() {
		t.Errorf("More with every cell disabled = %v, want undimmed", got)
	}
	tr, s = toolRowDrawn(t, nil, nil, true)
	if got := cellStyle(s, tr.More); got != dim {
		t.Errorf("More with moreDim = %v, want dimmed", got)
	}
}

// TestToolRowDrawNeedsOneRow: a rect that is not one row high paints nothing.
func TestToolRowDrawNeedsOneRow(t *testing.T) {
	tr := newTestToolRow("A")
	s := tuikittest.NewScreen(10, 2)
	tr.Draw(s, core.Rect{X: 0, Y: 0, W: 10, H: 2}, nil, false)
	if got := s.StyleAt(0, 0); got != tcell.StyleDefault {
		t.Errorf("style at 0,0 = %v, want untouched", got)
	}
}

func TestToolRowDrawWithStyleChangesOnlyTheBar(t *testing.T) {
	tr := newTestToolRow("A", "B", "A long hidden cell")
	tr.Cells[1].Selected = true
	r := core.Rect{W: 22, H: 1}
	tr.Layout(r, "")
	if tr.More.Rect.IsZero() {
		t.Fatal("test needs an overflow cell")
	}
	s := tuikittest.NewScreen(r.W, r.H)
	bar := theme.StylePanel()
	tr.DrawWithStyle(s, r, bar, nil, false)
	if got := s.StyleAt(0, 0); got != bar {
		t.Fatalf("bar style = %v, want the supplied style", got)
	}
	if cellStyle(s, tr.Cells[0]) != theme.StyleTooltip() ||
		cellStyle(s, tr.Cells[1]) != theme.StyleMenuSelected().Bold(true) ||
		cellStyle(s, tr.More) != theme.StyleTooltip() {
		t.Fatal("custom bar style changed a button or overflow style")
	}
}

// TestOverflowMenuResolvesIdentifiedCellsLive (D1): a More item built from a
// cell with an ID acts on the row's live cell of that ID, at whatever index.
// While no cell has the ID the item is disabled and inert.
func TestOverflowMenuResolvesIdentifiedCellsLive(t *testing.T) {
	tr := newTestToolRow("First action", "Pause")
	paused, retried, resumed := false, false, false
	tr.Cells[1].ID = "pause"
	tr.Cells[1].Action = func() { paused = true }
	r := core.Rect{W: 12, H: 1}
	tr.Layout(r, "")
	var menu recordingMenu
	tr.OverflowMenu(&menu, r)
	if len(menu.items) != 2 || !menu.items[1].enabled() {
		t.Fatal("fixture did not overflow an enabled Pause")
	}
	first := tr.Cells[0]
	retry := ToolCell{ID: "retry", Label: "Retry", Action: func() { retried = true }}
	tr.Cells = append(tr.Cells[:0], first, retry)
	if menu.items[1].enabled() {
		t.Error("the open menu still offers Pause after Retry replaced it")
	}
	menu.items[1].Action()
	if paused || retried || menu.items[1].NoteText() != "" {
		t.Errorf("the stale Pause item ran (paused %v, retried %v) or has note %q", paused, retried, menu.items[1].NoteText())
	}

	tr.Cells = append(tr.Cells[:0], ToolCell{ID: "pause", Label: "Continue", Disabled: true, Reason: "busy", Action: func() { resumed = true }}, retry)
	if menu.items[1].enabled() {
		t.Error("the item ignores the live cell's Disabled")
	}
	tr.Cells[0].Reason = "stopped"
	if got := menu.items[1].NoteText(); got != "stopped" {
		t.Errorf("note %q, want the live cell's Reason %q", got, "stopped")
	}
	tr.Cells[0].Disabled = false
	menu.items[1].Action()
	if !resumed || paused {
		t.Errorf("the item ran resumed %v, paused %v; want the live cell's action", resumed, paused)
	}

	// The row shrinks below the item's index (C10 T27).
	resumed = false
	tr.Cells = []ToolCell{first}
	menu.items[1].Action()
	if menu.items[1].enabled() || menu.items[1].NoteText() != "" || resumed {
		t.Error("the item acts after the row lost its cell")
	}
}

// TestOverflowItemsNoteFollowsLiveReason (D2): a cell with an ID and no Gate
// stays withheld while the row's reason for it changes; the same open More
// menu, drawn again without a reopen, names the new reason.
func TestOverflowItemsNoteFollowsLiveReason(t *testing.T) {
	tr := newTestToolRow("Search", "Recycle")
	tr.Cells[1].ID = "recycle"
	why := ""
	tr.Disabled = func(i int) bool { return i == 1 }
	tr.Reason = func(i int) string {
		if i == 1 {
			return why
		}
		return ""
	}
	for w := 30; w > 0 && !(slices.Equal(tr.Hidden, []int{1}) && !tr.More.Rect.IsZero()); w-- {
		tr.Layout(core.Rect{W: w, H: 1}, "")
	}
	if !slices.Equal(tr.Hidden, []int{1}) || tr.More.Rect.IsZero() {
		t.Fatalf("hidden %v, More %+v; want Recycle behind More", tr.Hidden, tr.More.Rect)
	}
	cm := &ContextMenu{}
	tr.OverflowMenu(cm, core.Rect{})
	recycleRow := func() string {
		s := tuikittest.NewScreen(60, 10)
		cm.DrawOverlay(s)
		if y := s.RowOf("Recycle"); y >= 0 {
			return s.Row(y)
		}
		t.Fatal("the open menu draws no Recycle row")
		return ""
	}
	if row := recycleRow(); strings.Contains(row, "sysadmin") {
		t.Fatalf("Recycle row %q names a reason the row does not give yet", row)
	}
	why = "Requires sysadmin"
	if row := recycleRow(); !strings.Contains(row, why) {
		t.Errorf("the open menu still draws Recycle as %q, want the live reason %q", row, why)
	}
}

// TestOverflowMenuUnkeyedItemIsPositional (C8 F1): an open item for a cell
// without an ID behaves as before IDs. A gate-less item reads Disabled from
// the cell now at its index, so it is enabled again when the cell is (a busy
// state that ends), and an in-place replacement lends its Disabled state. The
// Action, the Note and the row's Disabled are those of when More opened. A
// keyed cell in the same menu does not change this (C10 T11).
func TestOverflowMenuUnkeyedItemIsPositional(t *testing.T) {
	tr := newTestToolRow("First action", "Original", "Keyed")
	ran, other := 0, false
	tr.Cells[1].Action = func() { ran++ }
	tr.Cells[1].Disabled, tr.Cells[1].Reason = true, "busy"
	tr.Cells[2].ID = "keyed"
	r := core.Rect{W: 12, H: 1}
	tr.Layout(r, "")
	menu := &recordingMenu{}
	tr.OverflowMenu(menu, r)
	if len(menu.items) != 3 || menu.items[1].enabled() {
		t.Fatal("fixture did not overflow a withheld Original")
	}
	item := menu.items[1]
	tr.Cells[1].Disabled = false
	if !item.enabled() {
		t.Fatal("the open item stays withheld after its cell was enabled")
	}
	item.Action()
	if ran != 1 {
		t.Fatalf("the re-enabled item ran %d times, want 1", ran)
	}
	tr.Cells[1] = ToolCell{Label: "Replacement", Disabled: true, Reason: "other", Action: func() { other = true }}
	if item.enabled() || item.NoteText != nil || item.Note != "busy" {
		t.Errorf("enabled %v, note %q; want withheld by the replacement with the open-time note", item.enabled(), item.Note)
	}
	tr.Cells[1].Disabled = false
	tr.Disabled = func(int) bool { return true }
	item.Action()
	if ran != 2 || other {
		t.Errorf("ran %d, replacement %v; want the open-time Action under the open-time row gate", ran, other)
	}
}

// TestOverflowMenuItemReadsRowGateLive (basic C1 fix 1): an open More item
// for a cell with an ID asks the row's Disabled and Reason as they are now.
func TestOverflowMenuItemReadsRowGateLive(t *testing.T) {
	tr := newTestToolRow("First action", "Original")
	ran := 0
	tr.Cells[1].ID = "original"
	tr.Cells[1].Action = func() { ran++ }
	tr.Disabled = func(i int) bool { return i == 1 }
	r := core.Rect{W: 12, H: 1}
	tr.Layout(r, "")
	var menu recordingMenu
	tr.OverflowMenu(&menu, r)
	if len(menu.items) != 2 || menu.items[1].enabled() {
		t.Fatal("fixture did not overflow a withheld Original")
	}
	item := menu.items[1]
	tr.Disabled = func(int) bool { return false }
	item.Action()
	if !item.enabled() || ran != 1 {
		t.Fatalf("enabled %v, ran %d; want the row's new gate to offer and run the item", item.enabled(), ran)
	}
	tr.Disabled = func(i int) bool { return i == 1 }
	tr.Reason = func(int) string { return "new reason" }
	item.Action()
	if item.enabled() || item.NoteText() != "new reason" || ran != 1 {
		t.Errorf("enabled %v, note %q, ran %d; want withheld for the row's new reason", item.enabled(), item.NoteText(), ran)
	}
}

// TestMenuRowClampedSuffixPolicy (basic C1-2, C3 fix 1, C8 F4): a box clamped
// narrower than label plus suffix keeps the label whole. A note is clipped
// after one gap; a shortcut or ▸ is drawn whole after one gap, else omitted,
// so it never shows a different chord or touches the label.
func TestMenuRowClampedSuffixPolicy(t *testing.T) {
	bookmark := MenuItem{Label: "Toggle Bookmark", Shortcut: "Ctrl+F2"}
	checked := bookmark
	checked.Checked = func() bool { return true }
	cases := []struct {
		item    MenuItem
		screenW int
		want    string
	}{
		{MenuItem{Label: "Recycle...", Enabled: func() bool { return false }, Note: "Requires sysadmin."}, 16, "Recycle... R"},
		{bookmark, 27, "Toggle Bookmark Ctrl+F2"},
		{bookmark, 26, "Toggle Bookmark"},
		{checked, 27, MenuTick + " Toggle Bookmark"},
		{MenuItem{Label: "Export", Sub: []MenuItem{{Label: "CSV"}}}, 11, "Export"},
	}
	for _, c := range cases {
		cm := &ContextMenu{}
		cm.Show(0, 0, []MenuItem{c.item})
		s := tuikittest.NewScreen(c.screenW, 6)
		cm.DrawOverlay(s)
		y := s.RowOf(c.item.Label)
		if y < 0 {
			t.Fatalf("%s: no row:\n%s", c.item.Label, s.Snapshot())
		}
		if got := strings.Trim(s.Row(y), "│ "); got != c.want {
			t.Errorf("%s in %d columns draws %q, want %q", c.item.Label, c.screenW, got, c.want)
		}
	}
}

// TestMenuRowClippedWideNoteStaysRightAligned (basic C3 fix 2): a note clipped before a
// wide glyph ends at the box's right inset, not one blank column short.
func TestMenuRowClippedWideNoteStaysRightAligned(t *testing.T) {
	s := tuikittest.NewScreen(8, 1)
	item := MenuItem{Label: "X"}
	drawMenuRow(s, 0, 0, 8, 0, item, menuRowState{suffix: "A界B", note: true}, false, popupMenuStyles(false))
	if got := s.RuneAt(5, 0); got != 'A' {
		t.Errorf("column 5 = %q, want the clipped note %q flush right: %q", got, 'A', s.Row(0))
	}
}

// TestOverflowItemsDuplicateIDStaysOnItsOwnCell (basic C1 fix 3, C5 fix C):
// with two cells sharing an ID the item acts on its own cell while that keeps
// the ID, so label, gate, note and action agree; else on the first with it.
func TestOverflowItemsDuplicateIDStaysOnItsOwnCell(t *testing.T) {
	tr := newTestToolRow("Go first", "Go second")
	ran := ""
	tr.Cells[0].ID, tr.Cells[1].ID = "go", "go"
	tr.Cells[0].Action = func() { ran = "first" }
	tr.Cells[1].Action = func() { ran = "second" }
	tr.Cells[1].Disabled, tr.Cells[1].Reason = true, "second only"
	tr.Hidden = []int{1}
	items := tr.OverflowItems(nil, nil, tr.RunCell)
	if it := items[0]; it.Label != "Go second" || it.enabled() || it.Note != "second only" {
		t.Errorf("item %q enabled %v, note %q; want Go second's state", it.Label, it.enabled(), it.Note)
	}
	items[0].Action()
	if ran != "" {
		t.Errorf("withheld Go second's item ran %q", ran)
	}
	tr.Cells[1].Disabled = false
	items[0].Action()
	if ran != "second" {
		t.Errorf("item ran %q, want its own cell", ran)
	}
	tr.Cells[1].ID = ""
	items[0].Action()
	if ran != "first" {
		t.Errorf("after its cell lost the ID the item ran %q, want the first with it", ran)
	}
}

// TestOverflowItemAbsentIDDrawsNoShortcut (C8 F2): a numbered More item whose
// cell ID no row cell has any more is grey without its Alt+N shortcut, and
// shows it again once a cell has the ID.
func TestOverflowItemAbsentIDDrawsNoShortcut(t *testing.T) {
	tr := newTestToolRow("First action", "Pause")
	tr.Numbered = true
	tr.Cells[1].ID = "pause"
	tr.Hidden = []int{1}
	cm := &ContextMenu{}
	cm.Show(0, 0, tr.OverflowItems(nil, nil, tr.RunCell))
	row := func() string {
		s := tuikittest.NewScreen(40, 6)
		cm.DrawOverlay(s)
		y := s.RowOf("Pause")
		if y < 0 {
			t.Fatalf("no Pause row:\n%s", s.Snapshot())
		}
		return s.Row(y)
	}
	if r := row(); !strings.Contains(r, "Alt+2") {
		t.Fatalf("fixture row %q lacks Alt+2", r)
	}
	tr.Cells[1].ID = "retry"
	if r := row(); strings.Contains(r, "Alt+2") {
		t.Errorf("absent item row %q still draws its shortcut", r)
	}
	tr.Cells[0].ID = "pause"
	if r := row(); !strings.Contains(r, "Alt+2") {
		t.Errorf("present again, row %q lacks Alt+2", r)
	}
}

// TestToolRowShowMenuOpensAtMenuAnchor: ShowMenu pops a cell's own menu under
// the cell, or under More while the cell is folded into it. A nil menu is
// ignored.
func TestToolRowShowMenuOpensAtMenuAnchor(t *testing.T) {
	tr := newTestToolRow("Go", "Second action")
	r := core.Rect{X: 3, Y: 2, H: 1}
	for r.W = 30; r.W > 0 && !slices.Equal(tr.Hidden, []int{1}); r.W-- {
		tr.Layout(r, "")
	}
	if tr.Cells[0].Rect.IsZero() || tr.More.Rect.IsZero() {
		t.Fatalf("hidden %v, More %+v; want Second action behind More", tr.Hidden, tr.More.Rect)
	}
	items := []MenuItem{{Label: "Item"}}
	tr.ShowMenu(nil, 0, r, items)
	for i, under := range []core.Rect{tr.Cells[0].Rect, tr.More.Rect} {
		var menu recordingMenu
		tr.ShowMenu(&menu, i, r, items)
		if menu.x != under.X || menu.y != under.Y+1 || len(menu.items) != 1 {
			t.Errorf("cell %d: menu at (%d,%d) with %d items, want (%d,%d)", i, menu.x, menu.y, len(menu.items), under.X, under.Y+1)
		}
	}
}

// TestToolRowRunID (C10 T13-T15): RunID runs the first cell with the ID
// through the row's gate, so a withheld cell reports its reason and does not
// run. An empty ID runs nothing, also not a cell without an ID.
func TestToolRowRunID(t *testing.T) {
	tr := newTestToolRow("Plain", "Go first", "Go second")
	ran, said := "", ""
	tr.Status = func(s string) { said = s }
	for i, c := range tr.Cells {
		tr.Cells[i].Action = func() { ran = c.Label }
	}
	tr.Cells[1].ID, tr.Cells[2].ID = "go", "go"
	tr.RunID("")
	if ran != "" {
		t.Errorf("RunID(\"\") ran %q", ran)
	}
	tr.RunID("go")
	if ran != "Go first" {
		t.Errorf("ran %q, want only the first cell with the ID", ran)
	}
	ran = ""
	tr.Cells[1].Disabled, tr.Cells[1].Reason = true, "why"
	tr.RunID("go")
	if ran != "" || said != "Go first: why" {
		t.Errorf("withheld cell: ran %q, status %q; want no run and its reason", ran, said)
	}
}

// TestToolRowPressRunsThePaintedCommand: a cell replaced or moved after the last
// frame is pressed as drawn. The command on screen runs where it now is, or
// nothing runs; the cell that took its place never does.
func TestToolRowPressRunsThePaintedCommand(t *testing.T) {
	r := core.Rect{W: 40, H: 1}
	var ran []string
	cell := func(id, label string) ToolCell {
		return ToolCell{ID: id, Label: label, Action: func() { ran = append(ran, label) }}
	}
	stop, start, plain := cell("stop", "Stop"), cell("start", "Start"), cell("", "Plain")
	for _, c := range []struct {
		name          string
		painted, live []ToolCell
		want          []string
	}{
		{"unchanged", []ToolCell{stop}, []ToolCell{stop}, []string{"Stop"}},
		{"replaced", []ToolCell{stop}, []ToolCell{start}, nil},
		{"moved", []ToolCell{stop, start}, []ToolCell{start, stop}, []string{"Stop"}},
		{"named over unnamed", []ToolCell{plain}, []ToolCell{start}, nil},
		{"unnamed", []ToolCell{plain}, []ToolCell{cell("", "Other")}, []string{"Other"}},
		{"never drawn", nil, []ToolCell{start}, []string{"Start"}},
	} {
		for _, key := range []bool{false, true} {
			ran = nil
			tr := &ToolRow{Cells: slices.Clone(c.painted)}
			if c.painted != nil {
				tr.Layout(r, "")
				tr.Draw(tuikittest.NewScreen(40, 1), r, nil, false)
			}
			tr.Cells = slices.Clone(c.live)
			tr.Layout(r, "")
			if key {
				tr.Focus(true)
				tr.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
			} else if !tr.Press(r, 2, 0, nil, r) {
				t.Errorf("%s: the press was not claimed", c.name)
			}
			if !slices.Equal(ran, c.want) {
				t.Errorf("%s (key %v): ran %v, want %v", c.name, key, ran, c.want)
			}
		}
	}
}

// TestToolRowLiveIDFollowsTheTarget: a cell acting on a selection stays in
// place while its target changes; the painted cell and an open More item for
// the old target are inert without the host touching the cell.
func TestToolRowLiveIDFollowsTheTarget(t *testing.T) {
	target, ran := "a", ""
	tr := newTestToolRow("First action", "Track")
	tr.Cells[1].LiveID = func() string { return "track:" + target }
	tr.Cells[1].Action = func() { ran = target }

	wide := core.Rect{W: 40, H: 1}
	tr.Layout(wide, "")
	tr.Draw(tuikittest.NewScreen(40, 1), wide, nil, false)
	x := tr.Cells[1].Rect.X
	target = "b"
	if tr.Press(wide, x, 0, nil, wide); ran != "" {
		t.Errorf("a press on the cell painted for a acted on %q", ran)
	}
	target = "a"
	if tr.Press(wide, x, 0, nil, wide); ran != "a" {
		t.Errorf("a press on the current target ran %q, want a", ran)
	}

	ran = ""
	narrow := core.Rect{W: 12, H: 1}
	tr.Layout(narrow, "")
	var menu recordingMenu
	tr.OverflowMenu(&menu, narrow)
	item := menu.items[len(menu.items)-1]
	target = "b"
	if item.Action(); item.enabled() || ran != "" {
		t.Errorf("the open item for a is enabled %v and acted on %q", item.enabled(), ran)
	}
	target = "a"
	if item.Action(); !item.enabled() || ran != "a" {
		t.Errorf("the item for the current target: enabled %v, ran %q", item.enabled(), ran)
	}
}

// A host may replace Cells with fewer before the next Layout; opening More then
// indexed the old Hidden into the new row and panicked.
func TestToolRowMoreAfterCellsShrink(t *testing.T) {
	r := core.Rect{W: 20, H: 1}
	for _, n := range []int{0, 1, 3} {
		for _, numbered := range []bool{false, true} {
			tr := newTestToolRow("Alpha", "Bravo", "Charlie", "Delta", "Echo")
			tr.Numbered = numbered
			tr.Layout(r, "")
			if len(tr.Hidden) < 2 || tr.More.Rect.IsZero() {
				t.Fatalf("setup: hidden %v, want an overflow", tr.Hidden)
			}
			first := tr.Hidden[0]
			tr.Cells = newTestToolRow("Alpha", "Bravo", "Charlie", "Delta", "Echo").Cells[:n]
			menu := &recordingMenu{}
			tr.Menu = menu
			tr.Focus(true)
			tr.HandleKey(tuikittest.Key(tcell.KeyEnter))
			tr.RunPosition(3, menu, r)
			tr.Press(r, tr.More.Rect.X, 0, menu, r)
			if want := max(0, n-first); len(menu.items) != want {
				t.Errorf("%d cells, numbered %v: More lists %d items, want %d", n, numbered, len(menu.items), want)
			}
		}
	}
}
