package dialogs

import (
	"strconv"
	"testing"

	"github.com/gdamore/tcell/v3"

	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestPropertiesDialogVerticalSeparatorFollowsLivePalette(t *testing.T) {
	saved := *theme.Active()
	defer theme.SetPalette(saved)
	d := newTestPropertiesDialog(2)
	for _, tc := range []struct {
		p    theme.Palette
		want string
	}{
		{theme.Default, "|"}, {theme.Light, "|"}, {theme.MC, "|"},
		{theme.MCRetro, "│"},
	} {
		theme.SetPalette(tc.p)
		s := tuikittest.NewScreen(80, 30)
		d.Draw(s)
		r := d.InnerRect()
		x := r.X + d.keyW + 2
		for _, y := range []int{r.Y + 1, r.Y + 2, r.Y + 3} {
			if got, _, _ := s.Get(x, y); got != tc.want {
				t.Errorf("separator at (%d,%d) = %q, want %q", x, y, got, tc.want)
			}
		}
	}
}

func newTestPropertiesDialog(n int) *PropertiesDialog {
	scr := tuikittest.NewScreen(80, 30)
	d := withScreen(NewPropertiesDialog(), scr)
	rows := make([]PropertyRow, n)
	for i := range rows {
		rows[i] = PropertyRow{Key: "Key" + strconv.Itoa(i), Value: "Value" + strconv.Itoa(i)}
	}
	d.ShowProperties("Test", rows)
	return d
}

// TestPropertiesDialogScrollbarDragScrolls confirms dragging the dialog's
// scrollbar scrolls its row list instead of being silently ignored, the
// same as every sibling scrollable dialog in this package.
func TestPropertiesDialogScrollbarDragScrolls(t *testing.T) {
	d := newTestPropertiesDialog(40)
	inner := d.InnerRect()
	dataH := propsDataH(inner)
	if len(d.rows) <= dataH {
		t.Fatalf("test needs more rows than dataH (%d) to exercise scrolling, got %d", dataH, len(d.rows))
	}

	sbX := d.Rect().Right() - 1
	if !d.HandleMouse(tcell.NewEventMouse(sbX, inner.Y+2+dataH-1, tcell.Button1, tcell.ModNone)) {
		t.Fatal("HandleMouse on the scrollbar column should be handled")
	}
	if d.scroll == 0 {
		t.Error("scroll should have jumped forward when clicking near the bottom of the track")
	}
	if !d.Visible() {
		t.Error("clicking the scrollbar must not close the dialog")
	}

	d.HandleMouse(tcell.NewEventMouse(sbX, inner.Y+2, tcell.ButtonNone, tcell.ModNone))
	if d.sbDragging {
		t.Error("sbDragging should reset on release")
	}
}

// TestPropertiesDialogRowsClearButtonRow pins the row capacity against the
// chrome below it: the last drawable row must sit above the separator, or
// DrawSeparator/DrawButtons paint over it and the scroll clamp never brings
// it into view.
func TestPropertiesDialogRowsClearButtonRow(t *testing.T) {
	d := newTestPropertiesDialog(40)
	inner := d.InnerRect()
	lastY := inner.Y + 2 + propsDataH(inner) - 1
	sepY := d.ButtonRowY() - 1
	if lastY >= sepY {
		t.Errorf("last row y = %d overlaps separator y = %d", lastY, sepY)
	}
}

// TestPropertiesDialogScrollReachesLastRow confirms the scroll clamp lets
// every row become visible, including the last.
func TestPropertiesDialogScrollReachesLastRow(t *testing.T) {
	d := newTestPropertiesDialog(40)
	dataH := propsDataH(d.InnerRect())
	for range len(d.rows) {
		d.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	}
	if d.scroll+dataH != len(d.rows) {
		t.Errorf("scroll = %d with dataH %d over %d rows; last row never reaches the viewport", d.scroll, dataH, len(d.rows))
	}
}

// TestPropertiesDialogSizedWidensKeyColumn confirms ShowPropertiesSized
// widens the Property column to fit the longest key, and that a plain
// ShowProperties afterwards returns the dialog to its default size.
func TestPropertiesDialogSizedWidensKeyColumn(t *testing.T) {
	scr := tuikittest.NewScreen(120, 50)
	d := withScreen(NewPropertiesDialog(), scr)
	medium := "A Key Of Twenty-Eight Chars." // 28 columns
	d.ShowPropertiesSized("Big", []PropertyRow{
		PropertySection("A Section Caption Longer Than Any Key Here"),
		{Key: medium, Value: "v"},
	}, 90, 20)
	if d.keyW != len(medium) {
		t.Errorf("keyW = %d, want %d (widened to the longest key, sections excluded)", d.keyW, len(medium))
	}
	if got := d.Rect().W; got != 90 {
		t.Errorf("dialog width = %d, want 90", got)
	}

	d.ShowProperties("Small", []PropertyRow{{Key: "K", Value: "V"}})
	if got := d.Rect().W; got != propsDefaultW {
		t.Errorf("dialog width = %d after ShowProperties, want the default %d", got, propsDefaultW)
	}
	if d.keyW != propsKeyW {
		t.Errorf("keyW = %d after ShowProperties, want the default %d", d.keyW, propsKeyW)
	}
}

// TestPropertiesDialogWheelScrolls confirms the mouse wheel scrolls the row
// list, matching every sibling dialog (HelpDialog, KeyDiagnosticsDialog,
// QueryListDialog, TasksDialog) — previously only Up/Down keys scrolled it.
func TestPropertiesDialogWheelScrolls(t *testing.T) {
	d := newTestPropertiesDialog(40)
	inner := d.InnerRect()
	dataH := propsDataH(inner)
	if len(d.rows) <= dataH {
		t.Fatalf("test needs more rows than dataH (%d) to exercise scrolling, got %d", dataH, len(d.rows))
	}

	if !d.HandleMouse(tcell.NewEventMouse(inner.X+1, inner.Y+3, tcell.WheelDown, tcell.ModNone)) {
		t.Fatal("HandleMouse with WheelDown should be handled")
	}
	if d.scroll != 1 {
		t.Errorf("scroll = %d after one WheelDown, want 1", d.scroll)
	}

	d.HandleMouse(tcell.NewEventMouse(inner.X+1, inner.Y+3, tcell.WheelUp, tcell.ModNone))
	if d.scroll != 0 {
		t.Errorf("scroll = %d after WheelUp, want 0", d.scroll)
	}

	// WheelUp at scroll 0 must not go negative.
	d.HandleMouse(tcell.NewEventMouse(inner.X+1, inner.Y+3, tcell.WheelUp, tcell.ModNone))
	if d.scroll != 0 {
		t.Errorf("scroll = %d after WheelUp at 0, want 0 (clamped)", d.scroll)
	}
}

// TestPropertiesDialogWheelDoesNotScrollPastEnd confirms WheelDown stops
// advancing once the last row is already visible.
func TestPropertiesDialogWheelDoesNotScrollPastEnd(t *testing.T) {
	d := newTestPropertiesDialog(5) // fewer rows than dataH: nothing to scroll
	inner := d.InnerRect()

	d.HandleMouse(tcell.NewEventMouse(inner.X+1, inner.Y+3, tcell.WheelDown, tcell.ModNone))
	if d.scroll != 0 {
		t.Errorf("scroll = %d, want 0 (all rows already fit, nothing to scroll)", d.scroll)
	}
}

// ShowPropertiesFitted widens the dialog until the longest value is drawn whole,
// and keeps the default width when everything already fits.
func TestPropertiesDialogFittedShowsTheLongestValueWhole(t *testing.T) {
	scr := tuikittest.NewScreen(200, 50)
	d := withScreen(NewPropertiesDialog(), scr)
	long := "dbo.a_rather_long_procedure_name (SQL_STORED_PROCEDURE, caller-dependent)"
	d.ShowPropertiesFitted("Deps", []PropertyRow{{Key: "Depends On", Value: "dbo.t (USER_TABLE)"}, {Key: "Depends On", Value: long}})
	inner := d.InnerRect()
	if got, want := inner.W-d.keyW-4, core.DisplayWidth(long); got < want {
		t.Errorf("value column = %d wide, want at least %d (dialog width %d)", got, want, d.Rect().W)
	}

	d.ShowPropertiesFitted("Short", []PropertyRow{{Key: "K", Value: "V"}})
	if got := d.Rect().W; got != propsDefaultW {
		t.Errorf("dialog width = %d for short rows, want the default %d", got, propsDefaultW)
	}
}

// The dialog is a read-only clipboard host: Copy takes the cursor row's Value
// alone, the cursor skips section headings, and a click or right-click on a
// row moves it there.
func TestPropertiesDialogCopiesTheCursorRowsValue(t *testing.T) {
	scr := tuikittest.NewScreen(80, 30)
	d := withScreen(NewPropertiesDialog(), scr)
	d.ShowProperties("About", []PropertyRow{
		PropertySection("Application"),
		{Key: "Name", Value: "app"},
		PropertySection("License"),
		{Key: "License", Value: "MIT"},
	})
	var _ core.ClipboardHost = d
	var _ core.ClipboardFocuser = d
	var _ core.ClipboardTargetTokener = d
	if got := d.FocusedClipboardTarget().SelectedText(); got != "app" {
		t.Fatalf("initial copy = %q, want the first value row's %q", got, "app")
	}
	d.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	if got := d.SelectedText(); got != "MIT" {
		t.Errorf("after Down copy = %q, want %q (the section heading is skipped)", got, "MIT")
	}
	if d.CanCut() || d.CanPaste() || !d.CanCopy() {
		t.Error("a read-only dialog offers Copy only")
	}

	inner := d.InnerRect()
	nameY := inner.Y + 2 + 1 // row 0 is the Application heading
	d.HandleMouse(tcell.NewEventMouse(inner.X+3, nameY, tcell.Button1, tcell.ModNone))
	if got := d.SelectedText(); got != "app" {
		t.Errorf("after clicking the Name row copy = %q, want %q", got, "app")
	}
	if d.FocusClipboardTargetAt(inner.X+3, inner.Y+2) {
		t.Error("a right-click on a section heading must not claim a target")
	}
	if !d.FocusClipboardTargetAt(inner.X+3, inner.Y+2+3) || d.SelectedText() != "MIT" {
		t.Errorf("right-click on the License row: copy = %q, want %q", d.SelectedText(), "MIT")
	}

	d.Hide()
	if d.HasSelection() {
		t.Error("a hidden dialog has nothing to copy")
	}
}

// TestPropertiesDialogReclampsScrollOnResize pins the read-time scroll clamp:
// scrolled to the end on a small terminal and then grown, the dialog used to
// draw only the tail rows over a blank band (scroll stayed where the small
// viewport left it), with the rows above unreachable by wheel-down. Checked
// both with Relayout and with a host that only redraws.
func TestPropertiesDialogReclampsScrollOnResize(t *testing.T) {
	for _, relayout := range []bool{true, false} {
		scr := tuikittest.NewScreen(80, 16)
		d := withScreen(NewPropertiesDialog(), scr)
		rows := make([]PropertyRow, 40)
		for i := range rows {
			rows[i] = PropertyRow{Key: "Key" + strconv.Itoa(i), Value: "Value" + strconv.Itoa(i)}
		}
		d.ShowPropertiesSized("Test", rows, 60, 40)
		d.HandleKey(tcell.NewEventKey(tcell.KeyEnd, "", tcell.ModNone))
		if d.scroll != 31 {
			t.Fatalf("scroll = %d after End on 80x16, want 31", d.scroll)
		}

		scr.SetSize(80, 50)
		if relayout {
			d.Relayout()
		} else {
			d.recentre() // the size a host that never calls Relayout gets on the next Show
		}
		d.Draw(scr)

		inner := d.InnerRect()
		dataH := propsDataH(inner)
		first := len(rows) - dataH
		if got := scr.RowOf("Key" + strconv.Itoa(first) + " "); got != inner.Y+2 {
			t.Errorf("relayout=%v: first data row Key%d at y=%d, want %d", relayout, first, got, inner.Y+2)
		}
		if got := scr.RowOf("Key39 "); got != inner.Y+2+dataH-1 {
			t.Errorf("relayout=%v: last row Key39 at y=%d, want the viewport's last line %d", relayout, got, inner.Y+2+dataH-1)
		}
		if relayout && d.scroll != first {
			t.Errorf("Relayout left scroll = %d, want %d written back", d.scroll, first)
		}

		// Wheel-up from the clamped position moves up from it, not from 31.
		d.HandleMouse(tcell.NewEventMouse(inner.X+1, inner.Y+3, tcell.WheelUp, tcell.ModNone))
		if want := max(0, first-core.WheelRows); d.scroll != want {
			t.Errorf("relayout=%v: scroll = %d after WheelUp, want %d", relayout, d.scroll, want)
		}
	}
}

// TestPropertiesDialogRelayoutKeepsCursorOnScreenOnShrink: a shrink that would
// leave the cursor row below the viewport scrolls it back into view.
func TestPropertiesDialogRelayoutKeepsCursorOnScreenOnShrink(t *testing.T) {
	scr := tuikittest.NewScreen(80, 50)
	d := withScreen(NewPropertiesDialog(), scr)
	rows := make([]PropertyRow, 40)
	for i := range rows {
		rows[i] = PropertyRow{Key: "Key" + strconv.Itoa(i), Value: "Value" + strconv.Itoa(i)}
	}
	d.ShowPropertiesSized("Test", rows, 60, 40)
	for range 30 {
		d.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	}
	if d.cursor != 30 || d.scroll != 0 {
		t.Fatalf("cursor/scroll = %d/%d, want 30/0", d.cursor, d.scroll)
	}

	scr.SetSize(80, 16)
	d.Relayout()
	dataH := propsDataH(d.InnerRect())
	if d.cursor < d.scroll || d.cursor >= d.scroll+dataH {
		t.Errorf("cursor %d off screen after shrink: scroll %d, dataH %d", d.cursor, d.scroll, dataH)
	}
}
