package propsheet

import (
	"errors"
	"strings"
	"testing"

	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

const longMessage = `pgmo: set database "sales" parameter "session_preload_libraries": an empty name, which the server cannot open; reset the parameter to remove it`

// sheetText is the dialog's inside as drawn, its rows joined and white space
// collapsed, so wrapped text can be searched as one.
func sheetText(p *PropertySheet, s *tuikittest.Screen) string {
	inner := p.InnerRect()
	var b strings.Builder
	for _, row := range strings.Split(s.Snapshot(), "\n")[inner.Y:inner.Bottom()] {
		b.WriteString(strings.Trim(row, " │") + " ")
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// A message longer than a row is wrapped, the page giving up the rows; one that
// fits, and none, leave the page as it was. The current row stays in view with
// the focus on the buttons too, where a click on Apply leaves it.
func TestSheetLongMessageIsShownWhole(t *testing.T) {
	for _, size := range []struct {
		w, h int
		zone focusZone
	}{{80, 24, zoneForm}, {80, 24, zoneButtons}, {80, 24, zonePages}, {160, 50, zoneForm}, {160, 50, zoneButtons}} {
		s := tuikittest.NewScreen(size.w, size.h)
		p := withScreen(newTestSheet("General"), s)
		p.Show()
		var rows []Row
		for range 40 {
			rows = append(rows, Text("Field", "", 10))
		}
		f := NewForm(rows...)
		p.SetPageForm(0, 1, f)
		p.setZone(zoneForm)
		p.Draw(s)
		full := f.Bounds()

		p.SetMessage("boom", true)
		p.Draw(s)
		if f.Bounds() != full {
			t.Errorf("%dx%d zone %d: a one-row message moved the page from %v to %v", size.w, size.h, size.zone, full, f.Bounds())
		}

		// The focused row is the page's last one drawn, where the message grows.
		f.focus = full.H - 1
		f.ensureVisible(f.focus)
		p.setZone(size.zone)
		p.SetMessage(longMessage, true)
		p.Draw(s)
		if !strings.Contains(sheetText(p, s), longMessage) {
			t.Errorf("%dx%d zone %d: the message is cut:\n%s", size.w, size.h, size.zone, s.Snapshot())
		}
		if got := f.Bounds(); got.H >= full.H || got.H < minBodyRows-2 {
			t.Errorf("%dx%d zone %d: the page has %d rows with the message, %d without", size.w, size.h, size.zone, got.H, full.H)
		}
		if y := f.focus - f.scroll; y < 0 || y >= f.Bounds().H {
			t.Errorf("%dx%d zone %d: the focused row is drawn at %d of %d", size.w, size.h, size.zone, y, f.Bounds().H)
		}

		p.SetMessage("", false)
		p.Draw(s)
		if f.Bounds() != full {
			t.Errorf("%dx%d zone %d: the page did not get its rows back: %v, want %v", size.w, size.h, size.zone, f.Bounds(), full)
		}
	}
}

// Shrinking an unfocused form keeps its current row in view only if it was: a
// page the user scrolled away from it stays where it is.
func TestFormShrinkKeepsCurrentRowInView(t *testing.T) {
	var rows []Row
	for range 40 {
		rows = append(rows, Text("Field", "", 10))
	}
	f := NewForm(rows...)
	f.SetBounds(0, 0, 60, 10)
	f.Focus(true)
	f.focus = 9
	f.Focus(false)
	f.SetBounds(0, 0, 60, 7)
	if f.scroll != 3 {
		t.Errorf("scroll %d with row 9 last in view, want 3", f.scroll)
	}
	f.scroll = 20
	f.SetBounds(0, 0, 60, 5)
	if f.scroll != 20 {
		t.Errorf("scroll %d after shrinking a page scrolled away from its row, want 20", f.scroll)
	}
}

// A message past the cap ends in an ellipsis, and a short terminal keeps the
// page's rows before the message's.
func TestSheetMessageRows(t *testing.T) {
	p := newTestSheet("General")
	p.SetMessage(strings.Repeat("word ", 200), true)
	lines := p.messageLines(40, 30)
	if len(lines) != maxMessageLines || !strings.HasSuffix(lines[len(lines)-1], "…") {
		t.Errorf("lines %q, want %d ending in an ellipsis", lines, maxMessageLines)
	}
	for _, l := range lines {
		if core.DisplayWidth(l) > 40 {
			t.Errorf("%q is wider than 40", l)
		}
	}
	for body, want := range map[int]int{minBodyRows + 1: 2, minBodyRows: 1, 0: 1, -3: 1} {
		if got := len(p.messageLines(40, body)); got != want {
			t.Errorf("%d body rows: %d message rows, want %d", body, got, want)
		}
	}
}

// A failed load's error is wrapped too, with Retry below it.
func TestSheetLongPageErrorIsShownWhole(t *testing.T) {
	s := tuikittest.NewScreen(80, 24)
	p := withScreen(newTestSheet("General"), s)
	p.Show()
	p.SetPageError(0, 1, errors.New(longMessage))
	p.Draw(s)
	// The page list is beside it: read from the content's column.
	x, _, ok := s.Find("Error: pgmo")
	if !ok {
		t.Fatalf("no error:\n%s", s.Snapshot())
	}
	var b strings.Builder
	for _, row := range strings.Split(s.Snapshot(), "\n") {
		if r := []rune(row); len(r) > x {
			b.WriteString(strings.TrimRight(string(r[x:]), " │") + " ")
		}
	}
	got := strings.Join(strings.Fields(b.String()), " ")
	if !strings.Contains(got, longMessage+" "+Strings.Retry) {
		t.Errorf("error or retry cut:\n%s", s.Snapshot())
	}
}
