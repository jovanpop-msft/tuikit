package propsheet

import (
	"testing"

	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/controls/editor"
	"github.com/radix29/tuikit/tuikittest"
)

// trackCells returns the distinct glyphs in column x over rows [y0, y1).
func trackCells(s *tuikittest.Screen, x, y0, y1 int) map[string]bool {
	got := map[string]bool{}
	for y := y0; y < y1; y++ {
		str, _, _ := s.Get(x, y)
		got[str] = true
	}
	return got
}

// A framed form that scrolls shades its scrollbar track: a │ track beside the
// dialog frame's │ read as a doubled border on every property page that
// scrolled (Server Properties > General, Database Properties > Files).
func TestFramedFormShadesItsScrollbarTrack(t *testing.T) {
	for _, framed := range []bool{false, true} {
		f := newGridForm() // taller than its rect: it scrolls
		f.SetFrameRight(framed)
		scr := tuikittest.NewScreen(100, 40)
		f.Draw(scr)
		cells := trackCells(scr, f.rect.Right()-1, f.rect.Y, f.rect.Bottom())
		if framed && cells["│"] {
			t.Error("framed form drew a │ track beside the border")
		}
		if framed && !cells["░"] {
			t.Error("framed form drew no ░ track")
		}
		if !framed && !cells["│"] {
			t.Error("unframed form lost its │ track")
		}
	}
}

// A framed form hands its right edge to a grid reaching it only while the form
// itself has no scrollbar: then the grid is flush against the border; otherwise
// it sits beside the form's bar and keeps its own │ track.
func TestFramedFormPassesItsEdgeToAGridOnlyWithoutItsOwnBar(t *testing.T) {
	g := controls.NewDataGrid()
	g.SetData([]string{"A"}, [][]string{{"1"}, {"2"}, {"3"}, {"4"}, {"5"}, {"6"}, {"7"}, {"8"}})
	g.SetFrameEdges(true, false) // a host's left edge must survive
	f := NewForm(Section("S1"), NewGridRow(g, 6))
	f.SetFrameRight(true)

	f.SetBounds(0, 0, 60, 20) // everything fits: no form bar
	f.Draw(tuikittest.NewScreen(100, 40))
	if left, right := g.FrameEdges(); !left || !right {
		t.Errorf("fitting form: grid edges = %v,%v, want left kept and right set", left, right)
	}

	f.SetBounds(0, 0, 60, 6) // form scrolls: its bar is beside the grid
	f.Draw(tuikittest.NewScreen(100, 40))
	if left, right := g.FrameEdges(); !left || right {
		t.Errorf("scrolling form: grid edges = %v,%v, want left kept and right clear", left, right)
	}
}

// An unframed form leaves a grid's edges as its host set them.
func TestUnframedFormLeavesGridEdgesAlone(t *testing.T) {
	g := controls.NewDataGrid()
	g.SetData([]string{"A"}, [][]string{{"1"}})
	g.SetFrameEdges(false, true)
	f := NewForm(NewGridRow(g, 4))
	f.SetBounds(0, 0, 60, 20)
	f.Draw(tuikittest.NewScreen(100, 40))
	if _, right := g.FrameEdges(); !right {
		t.Error("an unframed form cleared the host's right edge on its grid")
	}
}

// EditorRow forwards the right edge and keeps the bottom its host set.
func TestEditorRowSetFrameRightKeepsBottom(t *testing.T) {
	ed := editor.NewEditor(nil)
	ed.SetFrameEdges(false, true)
	r := NewEditorRow("Command", ed, 6)
	r.SetFrameRight(true)
	if right, bottom := ed.FrameEdges(); !right || !bottom {
		t.Errorf("editor edges = %v,%v, want right set and bottom kept", right, bottom)
	}
}

// A sheet's page form runs to the dialog's right side, so the sheet frames it;
// its page list's right side is the │ divider, so the list is framed too. Both
// draw ░ tracks when they scroll, never a second │ beside a line.
func TestPropertySheetFramesPageFormAndPageList(t *testing.T) {
	scr := tuikittest.NewScreen(100, 16) // short: the page list and the form both scroll
	p := withScreen(NewPropertySheet("Test Properties"), scr)
	names := []string{"P1", "P2", "P3", "P4", "P5", "P6", "P7", "P8", "P9", "P10", "P11", "P12"}
	p.SetPages(names)
	p.Show()
	rows := []Row{}
	for range 30 {
		rows = append(rows, Text("Name", "x", 10))
	}
	f := NewForm(rows...)
	p.SetPageForm(0, p.pages[0].seq, f)
	p.Draw(scr)

	if !f.frameRight {
		t.Error("the sheet did not frame its page form")
	}
	if cells := trackCells(scr, f.rect.Right()-1, f.rect.Y, f.rect.Bottom()); cells["│"] || !cells["░"] {
		t.Errorf("page form track = %v, want ░ and no │", cells)
	}
	lr := p.pageList.Bounds()
	if cells := trackCells(scr, lr.Right()-1, lr.Y, lr.Bottom()); cells["│"] || !cells["░"] {
		t.Errorf("page list track = %v, want ░ and no │", cells)
	}
}
