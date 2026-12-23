package propsheet

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/tuikittest"
)

func TestFormStaticTooltipOnlyForHiddenValueContent(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		width, high int
		auto, want  bool
	}{
		{"fits", "short", 45, 4, false, false},
		{"wrap fits", "ABCDEFGHIJKL", 39, 3, false, false},
		{"wrap clipped", "ABCDEFGHIJKL LAST_TOKEN", 39, 1, false, true},
		{"auto wrap fits", "ABCDEFGHIJKL", 9, 3, true, false},
		{"auto wrap clipped", "ABCDEFGHIJKL LAST_TOKEN", 9, 1, true, true},
		{"wide glyph clipped", "\u754c", 33, 3, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := Static("N", tc.value)
			f := NewForm(r)
			f.SetAutoLabelWidth(tc.auto)
			f.SetBounds(2, 2, tc.width, tc.high)
			s := tuikittest.NewScreen(80, 20)
			f.Draw(s)
			label, gap := r.columns(r.w)
			x, y := r.x+label+gap, r.y
			before := s.Snapshot()
			if f.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0)) {
				t.Fatal("passive tooltip claimed input")
			}
			f.Focus(false)
			f.DrawOverlay(s)
			if got := s.Snapshot() != before; got != tc.want {
				t.Fatalf("tooltip drawn = %v, want %v:\n%s", got, tc.want, s.Snapshot())
			}
			if f.Focused() || f.FocusedRow() != nil || f.OverlayActive() || r.CopyText() != tc.value {
				t.Fatal("tooltip changed focus, active overlay or raw copy text")
			}
			f.HandleMouse(tcell.NewEventMouse(r.x, y, tcell.ButtonNone, 0))
			if f.staticTooltipText() != "" {
				t.Fatal("label hover showed a value tooltip")
			}
		})
	}
}

func TestFormStaticTooltipLimitAndInvalidation(t *testing.T) {
	for _, tc := range []struct {
		name string
		act  func(*Form, *StaticRow, *tuikittest.Screen)
	}{
		{"external key", func(f *Form, _ *StaticRow, _ *tuikittest.Screen) {
			f.DismissPreview()
		}},
		{"key", func(f *Form, _ *StaticRow, _ *tuikittest.Screen) {
			f.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
		}},
		{"wheel", func(f *Form, _ *StaticRow, _ *tuikittest.Screen) {
			f.HandleMouse(tcell.NewEventMouse(35, 2, tcell.WheelDown, 0))
		}},
		{"press", func(f *Form, _ *StaticRow, _ *tuikittest.Screen) {
			f.HandleMouse(tcell.NewEventMouse(35, 2, tcell.Button1, 0))
		}},
		{"leave", func(f *Form, _ *StaticRow, _ *tuikittest.Screen) {
			f.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
		}},
		{"resize", func(f *Form, _ *StaticRow, _ *tuikittest.Screen) {
			f.SetBounds(2, 2, 50, 5)
		}},
		{"deactivate", func(f *Form, _ *StaticRow, _ *tuikittest.Screen) {
			f.Focus(true)
			f.Focus(false)
		}},
		{"value", func(_ *Form, r *StaticRow, _ *tuikittest.Screen) {
			r.SetValue(strings.Repeat("replacement ", 40))
		}},
		{"earlier row grows", func(f *Form, _ *StaticRow, s *tuikittest.Screen) {
			f.rows[0].(*StaticRow).SetValue("a much longer value")
			f.Draw(s)
		}},
		{"label width", func(f *Form, _ *StaticRow, _ *tuikittest.Screen) {
			f.SetAutoLabelWidth(true)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefix := "HEAD-" + strings.Repeat("\u754c", 295)
			r := Static("N", prefix+"-TAIL")
			f := NewForm(Static("First", "one"), r)
			f.SetBounds(2, 1, 40, 3)
			s := tuikittest.NewScreen(80, 20)
			f.Draw(s)
			f.HandleMouse(tcell.NewEventMouse(35, r.y, tcell.ButtonNone, 0))
			text := f.staticTooltipText()
			if text != prefix+"…" {
				t.Fatalf("expected the first 300 Unicode characters and ellipsis, got %q", text)
			}
			tc.act(f, r, s)
			s.Fill('~', tcell.StyleDefault)
			before := s.Snapshot()
			f.DrawOverlay(s)
			if s.Snapshot() != before {
				t.Fatalf("stale tooltip after %s", tc.name)
			}
		})
	}
}

func TestFormDismissPreviewPreservesFocusedRowAndScrolling(t *testing.T) {
	rows := []Row{Static("First", "one"), Static("Second", "two"),
		Static("Third", strings.Repeat("clipped value ", 20))}
	f := NewForm(rows...)
	f.SetBounds(2, 2, 40, 1)
	f.Focus(true)
	f.FocusLast()
	s := tuikittest.NewScreen(80, 20)
	f.Draw(s)
	r := rows[2].(*StaticRow)
	f.HandleMouse(tcell.NewEventMouse(35, r.y, tcell.ButtonNone, 0))
	if f.staticTooltipText() == "" {
		t.Fatal("fixture did not expose a preview")
	}
	scroll, row := f.scroll, f.FocusedRow()
	f.DismissPreview()
	before := s.Snapshot()
	f.DrawOverlay(s)
	if s.Snapshot() != before || f.scroll != scroll || f.FocusedRow() != row || !f.Focused() {
		t.Fatal("dismissing a preview changed retained form state")
	}
	f.HandleMouse(tcell.NewEventMouse(35, r.y, tcell.ButtonNone, 0))
	if f.staticTooltipText() == "" {
		t.Fatal("dismissal prevented a later ordinary hover")
	}
}

func TestSheetExternalKeyDismissesUnfocusedFormPreview(t *testing.T) {
	p := newTestSheet("General")
	s := tuikittest.NewScreen(100, 35)
	p.SetScreen(s)
	p.Show()
	r := Static("N", strings.Repeat("long value ", 100))
	f := NewForm(r)
	p.SetPageForm(0, p.pages[0].seq, f)
	p.Draw(s)
	p.setZone(zonePages)
	p.HandleMouse(tcell.NewEventMouse(r.x+LabelWidth+2, r.y, tcell.ButtonNone, 0))
	if f.staticTooltipText() == "" || f.Focused() {
		t.Fatal("fixture did not show an unfocused Form preview")
	}
	p.HandleKey(tcell.NewEventKey(tcell.KeyBacktab, "", 0))
	if f.staticTooltipText() != "" || p.zone != zoneButtons {
		t.Fatal("page-list key left the passive Form preview visible")
	}
}

func TestFormStaticTooltipYieldsToRowPopup(t *testing.T) {
	sel := Select("Owner", []string{"one", "two"}, 0)
	r := Static("N", strings.Repeat("long value ", 20))
	f := NewForm(sel, r)
	f.SetBounds(2, 2, 40, 4)
	s := tuikittest.NewScreen(80, 20)
	f.Draw(s)
	f.HandleMouse(tcell.NewEventMouse(35, r.y, tcell.ButtonNone, 0))
	if f.staticTooltipText() == "" {
		t.Fatal("fixture did not expose a clipped value")
	}
	f.Focus(true)
	f.Draw(s)
	f.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if !f.OverlayActive() {
		t.Fatal("fixture did not open the Owner list")
	}
	f.HandleMouse(tcell.NewEventMouse(35, r.y, tcell.ButtonNone, 0))
	if f.staticTooltipText() != "" {
		t.Fatal("tooltip appeared under an active row popup")
	}
}

func TestSheetStaticTooltipDoesNotRequireFormFocus(t *testing.T) {
	p := newTestSheet("General")
	s := tuikittest.NewScreen(100, 35)
	p.SetScreen(s)
	p.Show()
	r := Static("N", strings.Repeat("long value ", 100))
	f := NewForm(r)
	p.SetPageForm(0, p.pages[0].seq, f)
	p.Draw(s)
	p.setZone(zonePages)
	p.HandleMouse(tcell.NewEventMouse(r.x+LabelWidth+2, r.y, tcell.ButtonNone, 0))
	if f.Focused() || p.zone != zonePages {
		t.Fatal("hover took form focus")
	}

	before := s.Snapshot()
	p.Draw(s)
	if s.Snapshot() == before {
		t.Fatal("unfocused property form did not draw the clipped-value preview")
	}
	p.SetApplying(true)
	p.Draw(s)
	if f.staticTooltipText() == "" || strings.Count(s.Snapshot(), "┌") <= strings.Count(before, "┌") {
		t.Fatal("read-only tooltip was disabled with editing during Apply")
	}
	p.SetApplying(false)
	p.Refresh(0)
	p.Draw(s)
	if f.staticTooltipText() != "" {
		t.Fatal("hidden loading-page content retained its old tooltip")
	}
}

func TestSheetStaticTooltipRetiresHiddenContent(t *testing.T) {
	for _, action := range []string{"page return", "reopen", "zero content"} {
		t.Run(action, func(t *testing.T) {
			p := newTestSheet("General", "Other")
			s := tuikittest.NewScreen(100, 35)
			p.SetScreen(s)
			p.Show()
			r := Static("N", strings.Repeat("long value ", 100))
			f := NewForm(r)
			p.SetPageForm(0, p.pages[0].seq, f)
			p.Draw(s)
			p.setZone(zonePages)
			p.HandleMouse(tcell.NewEventMouse(r.x+LabelWidth+2, r.y, tcell.ButtonNone, 0))
			if f.staticTooltipText() == "" {
				t.Fatal("fixture needs a clipped-value preview")
			}
			switch action {
			case "page return":
				p.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
				if p.CurrentPage() != 1 {
					t.Fatal("Down did not switch pages")
				}
				p.SetPageForm(1, p.pages[1].seq, NewForm(Static("N", "other")))
				p.Draw(s)
				inner := p.InnerRect()
				p.HandleMouse(tcell.NewEventMouse(inner.X, inner.Y+3, tcell.ButtonNone, 0))
				p.HandleKey(tcell.NewEventKey(tcell.KeyUp, "", 0))
				if p.CurrentPage() != 0 {
					t.Fatal("Up did not return to the cached page")
				}
			case "reopen":
				p.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", 0))
				p.Show()
			case "zero content":
				s.SetSize(100, 8)
				p.Relayout()
			}
			p.Draw(core.NewClipScreen(s))
			if f.staticTooltipText() != "" {
				t.Fatal("hidden content resurrected its previous hover preview")
			}
		})
	}
}
