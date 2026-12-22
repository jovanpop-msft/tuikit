package containers

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/layout"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

var _ interface {
	core.Focusable
	core.Bounded
	core.KeyHandler
	core.MouseHandler
	core.DragCanceller
	core.Overlay
	core.ClipboardHost
} = (*GridDetailView)(nil)

func testGridDetailView() *GridDetailView {
	grid := controls.NewDataGrid()
	grid.SetCellCursor(true)
	grid.SetData([]string{"Name"}, [][]string{{"first record"}, {"second record"}, {"third record"}})
	details := &InfoPane{
		Key:   func() any { return grid.SelectedRow() },
		Lines: func(int) []string { return []string{"line 1", "line 2", "line 3", "line 4"} },
	}
	view := NewGridDetailView(grid, details, layout.NewStackSplitter("Details"))
	view.Field = widgets.NewInputField("Filter:", 12, false)
	view.Tools.Cells = []controls.ToolCell{{Label: "Refresh"}}
	view.SetBounds(2, 2, 90, 20)
	view.Focus(true)
	return view
}

func TestGridDetailViewPreservesTheBorrowedSelectionCallback(t *testing.T) {
	grid := controls.NewDataGrid()
	grid.SetData([]string{"Name"}, [][]string{{"first record"}, {"second record"}})
	selected := "first record"
	grid.OnSelectRow = func(row int) { selected = grid.Row(row)[0] }
	details := &InfoPane{
		Key:   func() any { return selected },
		Lines: func(int) []string { return []string{"details for " + selected} },
	}
	v := NewGridDetailView(grid, details, layout.NewStackSplitter("Details"))
	v.SetBounds(2, 2, 70, 18)
	v.Focus(true)
	screen := tuikittest.NewScreen(80, 24)
	v.DrawContent(screen)
	if !strings.Contains(screen.Row(details.Bounds().Y), "details for first record") {
		t.Fatal("setup did not render the first domain record")
	}
	if !v.HandleKey(tuikittest.Key(tcell.KeyDown)) || grid.SelectedRow() != 1 {
		t.Fatal("actual borrowed grid did not select the next record")
	}
	v.DrawContent(screen)
	if !strings.Contains(screen.Row(details.Bounds().Y), "details for second record") {
		t.Fatal("borrowed selection callback did not update rendered domain details")
	}
}

func TestGridDetailViewOverflowWithoutAMenuRetainsToolbarActions(t *testing.T) {
	v := testGridDetailView()
	fired := 0
	v.Tools.Cells[0].Label = "Refresh current records"
	v.Tools.Cells[0].Action = func() { fired++ }
	v.SetBounds(2, 2, 18, 20)
	more := v.Tools.More.Rect
	if more.IsZero() || len(v.Tools.Hidden) != 1 {
		t.Fatal("setup did not place the real toolbar overflow")
	}
	if !v.HandleMouse(tuikittest.Press(more.X, more.Y)) || fired != 0 {
		t.Fatal("missing overflow menu activated a hidden toolbar action")
	}
	v.HandleMouse(tuikittest.Mouse(more.X, more.Y, tcell.ButtonNone))
	v.SetBounds(2, 2, 90, 20)
	cell := v.Tools.Cells[0].Rect
	if cell.IsZero() {
		t.Fatal("widening did not restore the toolbar action")
	}
	v.HandleMouse(tuikittest.Press(cell.X, cell.Y))
	if fired != 1 {
		t.Fatalf("first fresh restored toolbar action ran %d times", fired)
	}
}

func TestGridDetailViewReleasesEveryChildBeforeAnOverlayReturns(t *testing.T) {
	v := testGridDetailView()
	fired := 0
	v.Tools.Cells[0].Action = func() { fired++ }
	r := v.Grid.Bounds()
	v.HandleMouse(tuikittest.Press(r.X+3, r.Y+2))
	v.Grid.ShowValue()
	if !v.OverlayActive() {
		t.Fatal("setup did not open the real grid viewer")
	}
	v.HandleMouse(tuikittest.Mouse(100, 30, tcell.ButtonNone))
	v.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", 0))
	if v.OverlayActive() {
		t.Fatal("Escape did not dismiss the viewer")
	}
	cell := v.Tools.Cells[0].Rect
	v.HandleMouse(tuikittest.Press(cell.X, cell.Y))
	v.HandleMouse(tuikittest.Mouse(cell.X, cell.Y, tcell.Button1))
	v.HandleMouse(tuikittest.Mouse(cell.X, cell.Y, tcell.ButtonNone))
	if fired != 1 {
		t.Fatalf("first fresh toolbar click after the overlay ran %d times", fired)
	}
}

func TestGridDetailViewRetiresCapturedChildrenUntilRelease(t *testing.T) {
	for _, retire := range []string{"source", "resize", "deactivate", "hide"} {
		t.Run(retire, func(t *testing.T) {
			v := testGridDetailView()
			fired := 0
			v.Tools.Cells[0].Action = func() { fired++ }
			bar := v.Splitter.SplitPos()
			v.HandleMouse(tuikittest.Press(4, bar))
			if !v.Splitter.Dragging() {
				t.Fatal("setup did not capture the actual splitter")
			}
			switch retire {
			case "source":
				v.Grid.SetData([]string{"Name"}, [][]string{{"replacement"}})
			case "resize":
				v.SetBounds(2, 2, 89, 20)
			case "deactivate":
				v.Focus(false)
			case "hide":
				v.SetBounds(2, 2, 0, 0)
				v.SetBounds(2, 2, 90, 20)
			}
			if v.Splitter.Dragging() {
				t.Fatal("retired splitter kept its drag")
			}
			ratio := v.Splitter.Ratio()
			cell := v.Tools.Cells[0].Rect
			v.HandleMouse(tuikittest.Mouse(cell.X, cell.Y, tcell.Button1))
			v.HandleMouse(tuikittest.Mouse(4, bar+2, tcell.Button1))
			v.HandleMouse(tuikittest.Mouse(4, bar+2, tcell.WheelDown))
			if fired != 0 || v.Splitter.Ratio() != ratio {
				t.Fatal("held input transferred to another child or rearmed the retired splitter")
			}
			v.HandleMouse(tuikittest.Mouse(100, 30, tcell.ButtonNone))
			v.Focus(true)
			v.HandleMouse(tuikittest.Press(cell.X, cell.Y))
			if fired != 1 {
				t.Fatal("physical release did not restore fresh input")
			}
		})
	}
}

func TestGridDetailViewDoesNotActivateAnObsoleteGridPress(t *testing.T) {
	v := testGridDetailView()
	activated := 0
	v.OnGridPress = func(int, int) { activated++ }
	v.Grid.OnSelectRow = func(int) {
		v.Grid.SetData([]string{"Name"}, [][]string{{"replacement"}})
	}
	r := v.Grid.Bounds()
	v.HandleMouse(tuikittest.Press(r.X+3, r.Y+3))
	if activated != 0 || v.Grid.Row(0)[0] != "replacement" {
		t.Fatal("a synchronous source replacement activated a stale record")
	}
	v.HandleMouse(tuikittest.Mouse(r.X+3, r.Y+4, tcell.Button1))
	if v.Grid.SelectedRow() != 0 {
		t.Fatal("held input reached the replacement source")
	}
}

func TestGridDetailViewDoesNotTransferHeldInputAcrossOverlayChanges(t *testing.T) {
	v := testGridDetailView()
	r := v.Grid.Bounds()
	v.HandleMouse(tuikittest.Press(r.X+3, r.Y+2))
	v.Grid.ShowValue()
	v.HandleMouse(tuikittest.Mouse(10, 10, tcell.Button1))
	if !v.gesture.Cancelled() {
		t.Fatal("opening an overlay transferred the original held press to it")
	}
	v.HandleMouse(tuikittest.Mouse(10, 10, tcell.ButtonNone))
	v.HandleMouse(tuikittest.Press(10, 10))
	v.SetBounds(2, 2, 88, 20)
	v.HandleMouse(tuikittest.Mouse(11, 11, tcell.Button1))
	if !v.gesture.Cancelled() || !v.OverlayActive() {
		t.Fatal("resize did not retire the overlay gesture without closing it")
	}
	v.HandleMouse(tuikittest.Mouse(11, 11, tcell.ButtonNone))
	v.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", 0))
	if v.OverlayActive() {
		t.Fatal("fresh input did not recover after the physical release")
	}
}

func TestGridDetailViewDoesNotSendAHeldWheelToANewOverlay(t *testing.T) {
	for _, owner := range []string{"grid", "splitter"} {
		t.Run(owner, func(t *testing.T) {
			v := testGridDetailView()
			lines := make([]string, 80)
			for i := range lines {
				lines[i] = fmt.Sprintf("record line %02d", i)
			}
			v.Grid.SetData([]string{"Name"}, [][]string{{strings.Join(lines, "\n")}})
			r := v.Grid.Bounds()
			x, y := r.X+3, r.Y+2
			if owner == "splitter" {
				y = v.Splitter.SplitPos()
			}
			v.HandleMouse(tuikittest.Press(x, y))
			v.Grid.ShowValue()
			picture := func() string {
				screen := tuikittest.NewScreen(100, 30)
				v.Draw(screen)
				var text strings.Builder
				for y := range 30 {
					for x := range 100 {
						text.WriteRune(screen.RuneAt(x, y))
					}
					text.WriteByte('\n')
				}
				return text.String()
			}
			before := picture()
			if !v.OverlayActive() || !strings.Contains(before, "record line 01") {
				t.Fatal("setup did not open the populated, multiline value viewer")
			}
			v.HandleMouse(tuikittest.Mouse(50, 15, tcell.WheelDown))
			if picture() != before {
				t.Fatal("a wheel from the held gesture scrolled the new overlay")
			}
			v.HandleMouse(tuikittest.Mouse(50, 15, tcell.ButtonNone))
			v.HandleMouse(tuikittest.Mouse(50, 15, tcell.WheelDown))
			if picture() == before {
				t.Fatal("a fresh wheel did not scroll after physical release")
			}
		})
	}
}

func TestGridDetailViewFocusClipboardAndSelectionUseActualChildren(t *testing.T) {
	v := testGridDetailView()
	v.Details.Scroll = 2
	if !v.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0)) ||
		v.Grid.SelectedRow() != 1 || v.Details.Scroll != 0 {
		t.Fatal("grid navigation did not select the record and reset its readout")
	}
	tab := tcell.NewEventKey(tcell.KeyTab, "", 0)
	if !v.HandleKey(tab) || !v.Field.Focused() || v.Grid.Focused() ||
		v.FocusedClipboardTarget() != v.Field {
		t.Fatal("Tab did not focus the actual field and expose its clipboard target")
	}
	if v.HandleKey(tab) || !v.Grid.Focused() || v.FocusedClipboardTarget() != nil {
		t.Fatal("Tab did not leave the composition with the grid restored")
	}
	v.SetFieldFocused(true)
	v.Focus(false)
	if v.FocusedClipboardTarget() != nil || v.Field.Focused() {
		t.Fatal("inactive composition still exposes a clipboard field")
	}
	v.Focus(true)
	if v.FocusedClipboardTarget() != v.Field || !v.Field.Focused() {
		t.Fatal("returning focus did not restore the retained field preference")
	}
	v.SetBounds(2, 2, 12, 20)
	if v.FieldVisible() || v.FieldFocused() || !v.Grid.Focused() || v.HandleKey(tab) {
		t.Fatal("a hidden field retained focus or trapped Tab")
	}
}

func TestGridDetailViewValuePopupOwnsClipboardUntilItCloses(t *testing.T) {
	v := testGridDetailView()
	v.SetFieldFocused(true)
	v.Grid.ShowValue()
	screen := tuikittest.NewScreen(100, 30)
	v.Draw(screen)
	for range 5 {
		v.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModShift))
	}
	if !v.OverlayActive() || v.Grid.SelectedText() != "first" {
		t.Fatal("setup did not select text in the actual native value popup")
	}
	if text, ok := core.ClipboardCopyText(v.FocusedClipboardTarget()); !ok || text != "first" {
		t.Fatalf("popup clipboard = %q, %v, want selected popup text", text, ok)
	}
	v.HandleKey(tuikittest.Key(tcell.KeyEscape))
	if v.FocusedClipboardTarget() != v.Field {
		t.Fatal("closing the popup did not restore the retained field target")
	}
	v.SetFieldFocused(false)
	if v.FocusedClipboardTarget() != nil {
		t.Fatal("closing the popup exposed the host's raw grid clipboard policy")
	}
}

func TestGridDetailViewClipsAndRestoresTinyLayouts(t *testing.T) {
	v := testGridDetailView()
	for _, size := range [][2]int{{0, 0}, {1, 1}, {2, 2}, {4, 3}, {90, 20}} {
		v.SetBounds(2, 2, size[0], size[1])
		screen := tuikittest.NewScreen(100, 30)
		core.FillRect(screen, core.Rect{W: 100, H: 30}, '.', tcell.StyleDefault)
		v.DrawContent(screen)
		for _, r := range []core.Rect{v.Grid.Bounds(), v.Details.Bounds(), v.Splitter.Bounds()} {
			if r.W < 0 || r.H < 0 {
				t.Fatalf("negative child geometry at size %v: %+v", size, r)
			}
		}
		for y := range 30 {
			for x := range 100 {
				if !v.Bounds().Contains(x, y) && screen.RuneAt(x, y) != '.' {
					t.Fatalf("size %v drew outside the composition at %d,%d", size, x, y)
				}
			}
		}
	}
	if v.Grid.Row(0)[0] != "first record" || !v.FieldVisible() {
		t.Fatal("restoring the layout lost its data or actual field")
	}
}

// ReserveField folds cells behind More before it gives up the field; the
// default gives up the field first.
func TestGridDetailViewReserveFieldKeepsTheFieldBeforeTheCells(t *testing.T) {
	const w = 60
	build := func(reserve bool) *GridDetailView {
		v := testGridDetailView()
		v.ReserveField = reserve
		v.Tools.Cells = []controls.ToolCell{
			{Label: "File: a-rather-long-name.log"}, {Label: "Refresh"}, {Label: "Export..."},
		}
		v.SetBounds(2, 2, w, 20)
		return v
	}
	if v := build(false); v.FieldVisible() || len(v.Tools.Hidden) != 0 {
		t.Fatalf("default: field visible %v, hidden cells %v", v.FieldVisible(), v.Tools.Hidden)
	}
	v := build(true)
	field := v.Field.Bounds()
	if !v.FieldVisible() || len(v.Tools.Hidden) == 0 || v.Tools.More.Rect.IsZero() {
		t.Fatalf("reserved: field visible %v, hidden cells %v", v.FieldVisible(), v.Tools.Hidden)
	}
	if field.X < v.Tools.More.Rect.Right() || field.Right() > v.Bounds().Right() {
		t.Fatalf("field %+v overlaps More %+v or leaves the view", field, v.Tools.More.Rect)
	}
	for w := 1; w <= 120; w++ {
		v.SetBounds(2, 2, w, 20)
		if w >= 2*field.W && !v.FieldVisible() {
			t.Fatalf("width %d: the reserved field is gone", w)
		}
	}
}
