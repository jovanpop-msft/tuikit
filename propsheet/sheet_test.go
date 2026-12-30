package propsheet

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/controls"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
	"github.com/radix29/tuikit/widgets"
)

// newTestSheet builds a sheet with a nil screen (ModalDialog/PropertySheet
// both guard against that — recentre/recomputeSize simply no-op) and a
// fixed size, so tests don't depend on an actual terminal.
func newTestSheet(pages ...string) *PropertySheet {
	p := NewPropertySheet("Test Properties")
	p.SetSize(90, 28)
	p.SetPages(pages)
	return p
}

func TestSheetFirstPressFocusesFormBeforeOpeningOverlay(t *testing.T) {
	for _, control := range []string{"dropdown", "grid"} {
		for _, zone := range []struct {
			name string
			zone focusZone
		}{{"pages", zonePages}, {"buttons", zoneButtons}} {
			t.Run(control+"/"+zone.name, func(t *testing.T) {
				s := tuikittest.NewScreen(100, 40)
				p := withScreen(newTestSheet("General"), s)
				drop := Select("Mode", []string{"One", "Two"}, 0)
				grid := controls.NewDataGrid()
				grid.SetData([]string{"Value"}, [][]string{{"one"}})
				grid.SetCellCursor(true)
				var row Row = drop
				if control == "grid" {
					row = NewGridRow(grid, 6)
				}
				p.Show()
				f := NewForm(row)
				p.SetPageForm(0, 1, f)
				p.setZone(zone.zone)
				p.Draw(s)
				x, y, button := drop.dd.Bounds().Right()-3, drop.dd.Bounds().Y, tcell.Button1
				if control == "grid" {
					x, y, button = grid.Bounds().X+1, grid.Bounds().Y+2, tcell.Button2
				}
				if f.Focused() {
					t.Fatal("fixture did not start outside the Form")
				}
				p.HandleMouse(tcell.NewEventMouse(x, y, button, 0))
				p.Draw(s)
				if !f.Focused() || !f.OverlayActive() {
					t.Fatal("the first press focused the Form but closed its new overlay")
				}
				p.setZone(zoneButtons)
				if f.OverlayActive() {
					t.Fatal("genuine focus departure did not close the native overlay")
				}
			})
		}
	}
}

func TestSheetLoadLifecycle(t *testing.T) {
	p := newTestSheet("General")
	var loadedPage, loadedSeq int
	loads := 0
	p.OnLoadPage = func(page, seq int) { loadedPage, loadedSeq = page, seq; loads++ }

	p.Show()
	if loads != 1 {
		t.Fatalf("OnLoadPage fired %d times on Show(), want 1", loads)
	}
	if p.PageState(0) != PageLoading {
		t.Fatalf("PageState(0) = %v, want PageLoading", p.PageState(0))
	}

	f := NewForm(Static("Name", "srv01"))
	p.SetPageForm(loadedPage, loadedSeq, f)
	if p.PageState(0) != PageReady {
		t.Fatalf("PageState(0) after SetPageForm = %v, want PageReady", p.PageState(0))
	}
	if p.PageForm(0) != f {
		t.Fatal("PageForm(0) did not return the form passed to SetPageForm")
	}
}

func TestSheetStalePageFormIgnored(t *testing.T) {
	p := newTestSheet("General")
	var seq1 int
	first := true
	p.OnLoadPage = func(page, s int) {
		if first {
			seq1 = s // capture only the *first* load's seq
			first = false
		}
	}
	p.Show() // triggers load #1, seq1 captured

	// Load #1 lands, and a refresh starts load #2, bumping the page's seq.
	// (Refresh is a no-op while the page is still PageLoading, so the page has
	// to reach PageReady first for a second load to start at all.)
	p.SetPageForm(0, seq1, NewForm(Static("First", "yes")))
	p.Refresh(0)

	// The stale result from load #1 arrives late.
	staleForm := NewForm(Static("Stale", "yes"))
	p.SetPageForm(0, seq1, staleForm)

	if p.PageForm(0) == staleForm {
		t.Fatal("SetPageForm with a stale seq was applied, want it ignored")
	}
	if p.PageState(0) != PageLoading {
		t.Fatalf("PageState(0) after a stale result = %v, want still PageLoading", p.PageState(0))
	}
}

func TestSheetStalePageFormIgnoredWhenHidden(t *testing.T) {
	p := newTestSheet("General")
	var seq int
	p.OnLoadPage = func(page, s int) { seq = s }
	p.Show()
	p.Hide()

	f := NewForm(Static("Name", "srv01"))
	p.SetPageForm(0, seq, f)
	if p.PageForm(0) == f {
		t.Fatal("SetPageForm applied a result after the sheet was hidden, want it ignored")
	}
}

func TestSheetPageErrorLifecycle(t *testing.T) {
	p := newTestSheet("General")
	var seq int
	p.OnLoadPage = func(page, s int) { seq = s }
	p.Show()

	p.SetPageError(0, seq, errors.New("boom"))
	if p.PageState(0) != PageError {
		t.Fatalf("PageState(0) = %v, want PageError", p.PageState(0))
	}
}

func TestSheetRefreshDiscardsSilentlyWithoutConfirmDiscard(t *testing.T) {
	p := newTestSheet("General")
	loads := 0
	p.OnLoadPage = func(page, seq int) { loads++ }
	p.Show()
	f := NewForm(Text("Name", "orig", 10))
	p.SetPageForm(0, 1, f)
	f.Focus(true)
	f.FocusedRow().(*TextRow).field.SetValue("changed")

	if !f.Dirty() {
		t.Fatal("test setup: form should be dirty")
	}
	p.Refresh(0) // no ConfirmDiscard installed -> discards immediately
	if loads != 2 {
		t.Fatalf("loads = %d after Refresh(), want 2 (initial + refresh)", loads)
	}
}

func TestSheetRefreshPromptsConfirmDiscardWhenDirty(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	f := NewForm(Text("Name", "orig", 10))
	p.SetPageForm(0, 1, f)
	f.Focus(true)
	f.FocusedRow().(*TextRow).field.SetValue("changed")

	var confirmedPage = -1
	var proceedFn func()
	p.ConfirmDiscard = func(page int, proceed func()) {
		confirmedPage = page
		proceedFn = proceed
	}
	p.Refresh(0)
	if confirmedPage != 0 {
		t.Fatalf("ConfirmDiscard called with page %d, want 0", confirmedPage)
	}
	if p.PageState(0) != PageReady {
		t.Fatal("Refresh() started loading before ConfirmDiscard's proceed was called")
	}
	proceedFn()
	if p.PageState(0) != PageLoading {
		t.Fatal("calling proceed() did not start the refresh")
	}
}

func TestSheetFormReplacementRetiresHeldInput(t *testing.T) {
	for _, change := range []string{"refresh", "replace", "page-switch", "set-pages", "set-pages-show", "invalidate", "invalidate-all"} {
		t.Run(change, func(t *testing.T) {
			s := tuikittest.NewScreen(110, 40)
			p := withScreen(newTestSheet("General", "Other"), s)
			original := Text("Name", "original-field", 24)
			replacement := Check("Replacement checkbox", false)
			freshForm := NewForm(Text("Name", "replacement-field", 24), replacement)
			loads := 0
			p.OnLoadPage = func(page, seq int) {
				loads++
				form := freshForm
				if loads == 1 {
					form = NewForm(original, Check("Replacement checkbox", false))
				}
				p.SetPageForm(page, seq, form)
			}
			p.Show()
			p.Draw(s)
			oldForm := p.PageForm(0)
			x, y, found := s.Find("original-field")
			if !found {
				t.Fatal("original field was not rendered")
			}
			p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
			if oldForm.FocusedRow() != original || original.Dirty() {
				t.Fatal("press did not focus the original clean field")
			}
			switch change {
			case "refresh":
				p.HandleKey(tuikittest.Key(tcell.KeyF5))
			case "replace":
				p.SetPageForm(0, p.pages[0].seq, freshForm)
			case "page-switch":
				p.SelectPage(1)
			case "set-pages":
				p.SetPages([]string{"Replacement"})
				p.SelectPage(0)
			case "set-pages-show":
				p.SetPages([]string{"Replacement"})
				p.Show()
			case "invalidate":
				p.InvalidatePages([]int{0})
			case "invalidate-all":
				p.InvalidateAll()
			}
			p.Draw(s)
			x, y, found = s.Find("Replacement checkbox")
			if !found {
				t.Fatal("replacement checkbox was not rendered")
			}
			p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
			if replacement.Checked() {
				t.Error("old held press toggled the replacement checkbox")
			}
			if oldForm.Focused() {
				t.Error("retired form retained focus")
			}
			p.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
			beforeFresh := replacement.Checked()
			p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
			p.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
			if replacement.Checked() == beforeFresh {
				t.Error("first fresh click after release did not toggle the replacement")
			}
		})
	}
}

func TestSheetDiscardConfirmationRejectsObsoleteOwner(t *testing.T) {
	for _, change := range []string{"hide", "reopen", "set-pages", "removed-page", "refresh", "reused-form", "replace", "invalidate", "error", "applying"} {
		t.Run(change, func(t *testing.T) {
			p := newTestSheet("General", "Other")
			loads := 0
			p.OnLoadPage = func(page, seq int) {
				loads++
				p.SetPageForm(page, seq, NewForm(Text("Name", "original", 24)))
			}
			p.Show()
			target := 0
			if change == "removed-page" {
				target = 1
				p.SelectPage(target)
			}
			p.PageForm(target).Rows()[0].(*TextRow).Edit("pending edit")
			var proceed func()
			p.ConfirmDiscard = func(_ int, next func()) { proceed = next }
			p.Refresh(target)
			if proceed == nil {
				t.Fatal("dirty page did not request confirmation")
			}
			oldProceed := proceed
			oldForm := p.PageForm(target)
			switch change {
			case "hide":
				p.Hide()
			case "reopen":
				p.Hide()
				p.Show()
			case "set-pages", "removed-page":
				p.Hide()
				p.SetPages([]string{"Different object"})
				p.Show()
				p.PageForm(0).Rows()[0].(*TextRow).Edit("new object's pending edit")
			case "refresh":
				p.ConfirmDiscard = nil
				p.Refresh(target)
			case "reused-form":
				p.OnLoadPage = func(page, seq int) {
					loads++
					oldForm.Rows()[0].(*TextRow).SetValue("reloaded")
					p.SetPageForm(page, seq, oldForm)
				}
				p.ConfirmDiscard = nil
				p.Refresh(target)
			case "replace":
				p.SetPageForm(target, p.pages[target].seq, NewForm(Text("New", "replacement", 24)))
			case "invalidate":
				p.InvalidatePages([]int{target})
			case "error":
				p.SetPageError(target, p.pages[target].seq, errors.New("load failed"))
			case "applying":
				p.SetApplying(true)
			}
			form, before := p.PageForm(p.CurrentPage()), loads
			func() {
				defer func() {
					if problem := recover(); problem != nil {
						t.Errorf("obsolete discard callback panicked: %v", problem)
					}
				}()
				oldProceed()
			}()
			if loads != before || p.PageForm(p.CurrentPage()) != form {
				t.Error("obsolete discard callback reloaded a different form or showing")
			}
		})
	}
}

func TestSheetReentrantFormReplacementRetiresPress(t *testing.T) {
	s := tuikittest.NewScreen(110, 40)
	p := withScreen(newTestSheet("General"), s)
	replacement := Check("Replacement checkbox", false)
	p.OnLoadPage = func(page, seq int) {
		p.SetPageForm(page, seq, NewForm(Buttons(widgets.NewButton("Replace page", func() {
			p.SetPageForm(page, seq, NewForm(replacement))
		}))))
	}
	p.Show()
	p.Draw(s)
	x, y, found := s.Find("Replace page")
	if !found {
		t.Fatal("replacement action was not rendered")
	}
	p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
	p.Draw(s)
	x, y, found = s.Find("Replacement checkbox")
	if !found {
		t.Fatal("button callback did not install the replacement")
	}
	p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
	if replacement.Checked() {
		t.Error("button press crossed into the form installed by its callback")
	}
	p.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
	p.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	if !replacement.Checked() {
		t.Error("first fresh click after callback replacement was lost")
	}
}

func TestSheetReopenRetiresChildCapture(t *testing.T) {
	s := tuikittest.NewScreen(110, 40)
	p := withScreen(newTestSheet("General"), s)
	check := Check("Fresh checkbox", false)
	p.OnLoadPage = func(page, seq int) {
		p.SetPageForm(page, seq, NewForm(Text("Name", "original-field", 24), check))
	}
	p.Show()
	p.Draw(s)
	x, y, found := s.Find("original-field")
	if !found {
		t.Fatal("original field was not rendered")
	}
	p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
	p.Hide()
	p.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	p.Show()
	p.Draw(s)
	x, y, found = s.Find("Fresh checkbox")
	if !found {
		t.Fatal("checkbox was not rendered after reopening")
	}
	p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
	p.HandleMouse(tcell.NewEventMouse(0, 0, tcell.ButtonNone, 0))
	if !check.Checked() {
		t.Fatal("first fresh click after reopening stayed captured by the old field")
	}
}

func TestSheetDiscardConfirmationIsSingleUse(t *testing.T) {
	p := newTestSheet("General")
	loads := 0
	p.OnLoadPage = func(page, seq int) {
		loads++
		p.SetPageForm(page, seq, NewForm(Text("Name", "original", 24)))
	}
	p.Show()
	p.PageForm(0).Rows()[0].(*TextRow).Edit("pending edit")
	var proceed func()
	p.ConfirmDiscard = func(_ int, next func()) { proceed = next }
	p.Refresh(0)
	if proceed == nil || loads != 1 {
		t.Fatal("refresh did not wait for confirmation")
	}
	proceed()
	fresh := p.PageForm(0)
	fresh.Rows()[0].(*TextRow).Edit("fresh pending edit")
	proceed()
	if loads != 2 || p.PageForm(0) != fresh || !fresh.Dirty() {
		t.Fatal("repeated confirmation discarded the fresh form")
	}
}

func TestSheetRefreshDetachesDiscardedForm(t *testing.T) {
	for _, state := range []string{"loading", "error"} {
		t.Run(state, func(t *testing.T) {
			s := tuikittest.NewScreen(110, 40)
			p := withScreen(newTestSheet("General", "Other"), s)
			discarded := Text("Name", "original", 24)
			kept := Text("Other", "original", 24)
			oldForm, keptForm := NewForm(discarded), NewForm(kept)
			oldCommits, keptCommits := 0, 0
			oldForm.SetCommit(func() { oldCommits++ })
			keptForm.SetCommit(func() { keptCommits++ })
			discarded.SetValidate(func(string) error { return errors.New("discarded validator") })
			oldForm.SetApplyConfirm(func() string { return "discarded warning" })
			keptForm.SetApplyConfirm(func() string { return "kept warning" })
			p.OnLoadPage = func(page, seq int) {
				p.SetPageForm(page, seq, []*Form{oldForm, keptForm}[page])
			}
			p.Show()
			p.SelectPage(1)
			p.SelectPage(0)
			p.setZone(zoneForm)
			p.Draw(s)
			discarded.Edit("discard-this-change")
			kept.Edit("keep-this-change")

			pendingSeq := 0
			p.OnLoadPage = func(page, seq int) {
				pendingSeq = seq
				if p.PageForm(page) != nil {
					t.Error("discarded form is still exposed when the replacement load starts")
				}
			}
			var proceed func()
			p.ConfirmDiscard = func(_ int, next func()) { proceed = next }
			p.Refresh(0)
			if proceed == nil || p.PageForm(0) != oldForm || !oldForm.Focused() {
				t.Fatal("refresh retired the form before discard was confirmed")
			}
			proceed()
			if pendingSeq == 0 || p.PageState(0) != PageLoading {
				t.Fatal("confirmed refresh did not start loading")
			}
			if oldForm.Focused() {
				t.Error("discarded form retained focus")
			}
			if state == "error" {
				p.SetPageError(0, pendingSeq, errors.New("refresh failed"))
			}
			p.Draw(s)
			message := Strings.Loading
			if state == "error" {
				message = "refresh failed"
			}
			if _, _, found := s.Find(message); !found {
				t.Errorf("replacement state %q was not rendered", message)
			}
			if _, _, found := s.Find("discard-this-change"); found {
				t.Fatal("discarded field is still visible")
			}
			if p.CanCopy() || p.CanCut() || p.CanPaste() || p.CanSelectAll() || p.ClipboardTargetToken() != nil {
				t.Error("discarded field is still a clipboard target")
			}
			p.HandleKey(tuikittest.Key(tcell.KeyEnd))
			p.HandleKey(tcell.NewEventKey(tcell.KeyRune, "!", 0))
			p.SelectAll()
			p.Cut()
			p.Paste("ghost-paste")
			if discarded.Value() != "discard-this-change" {
				t.Errorf("input changed the invisible discarded field: %q", discarded.Value())
			}
			p.Commit()
			if oldCommits != 0 || keptCommits != 1 {
				t.Errorf("commit counts = discarded %d, kept %d; want 0, 1", oldCommits, keptCommits)
			}
			if page, err := p.Validate(); err != nil {
				t.Errorf("discarded validator ran on page %d: %v", page, err)
			}
			if warnings := p.ApplyConfirmations(); len(warnings) != 1 || warnings[0] != "kept warning" {
				t.Errorf("apply warnings = %v, want only the unrelated page's warning", warnings)
			}
			if !p.Dirty() || p.PageForm(1) != keptForm || kept.Value() != "keep-this-change" {
				t.Error("refresh lost another page's pending edits")
			}
			var applied []int
			p.OnApply = func() { applied = p.DirtyPages() }
			x, y, found := s.Find("[ Apply ]")
			if !found {
				t.Fatal("Apply button was not rendered")
			}
			p.HandleMouse(tcell.NewEventMouse(x+2, y, tcell.Button1, 0))
			p.HandleMouse(tcell.NewEventMouse(x+2, y, tcell.ButtonNone, 0))
			if len(applied) != 1 || applied[0] != 1 {
				t.Errorf("Apply received pages %v, want only unrelated page [1]", applied)
			}
			if p.RevertPage(0) {
				t.Error("discarded form was still eligible for Revert")
			}
			if state == "error" {
				p.Refresh(0)
			}
			fresh := Text("Name", "freshly loaded", 24)
			if !p.SetPageForm(0, pendingSeq, NewForm(fresh)) {
				t.Fatal("replacement form was refused")
			}
			p.Draw(s)
			x, y, found = s.Find("freshly loaded")
			if !found {
				t.Fatal("replacement field was not rendered")
			}
			p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.Button1, 0))
			p.HandleMouse(tcell.NewEventMouse(x+1, y, tcell.ButtonNone, 0))
			p.HandleKey(tuikittest.Key(tcell.KeyEnd))
			p.HandleKey(tcell.NewEventKey(tcell.KeyRune, "!", 0))
			if fresh.Value() != "freshly loaded!" || !fresh.Dirty() {
				t.Fatalf("replacement field did not accept a fresh edit: %q", fresh.Value())
			}
		})
	}
}

func TestSheetDirtyPages(t *testing.T) {
	p := newTestSheet("General", "Memory")
	seqs := map[int]int{}
	p.OnLoadPage = func(page, seq int) { seqs[page] = seq }
	p.Show()
	p.SelectPage(1) // page 1 is only loaded on demand, unlike page 0 on Show()
	p.SetPageForm(0, seqs[0], NewForm(Text("Name", "orig", 10)))
	p.SetPageForm(1, seqs[1], NewForm(Text("Max", "orig", 10)))

	if p.Dirty() {
		t.Fatal("Dirty() = true before any edits")
	}
	p.PageForm(1).rows[0].(*TextRow).field.SetValue("changed")
	if !p.Dirty() {
		t.Fatal("Dirty() = false after editing page 1")
	}
	if got := p.DirtyPages(); len(got) != 1 || got[0] != 1 {
		t.Fatalf("DirtyPages() = %v, want [1]", got)
	}
}

// InvalidatePages drops only the listed pages: the current one reloads at once,
// another waits until selected, and an unlisted dirty page keeps its edits.
func TestSheetInvalidatePagesLeavesTheOthers(t *testing.T) {
	p := newTestSheet("General", "Files", "Options")
	seqs := map[int]int{}
	loads := map[int]int{}
	p.OnLoadPage = func(page, seq int) { seqs[page] = seq; loads[page]++ }
	p.Show()
	p.SelectPage(1)
	p.SelectPage(2)
	for i := range 3 {
		p.SetPageForm(i, seqs[i], NewForm(Text("Name", "orig", 10)))
		p.PageForm(i).rows[0].(*TextRow).field.SetValue("changed")
	}

	p.InvalidatePages([]int{0, 2, 7})

	if got := p.PageState(0); got != PageNotLoaded {
		t.Errorf("page 0 = %v, want PageNotLoaded", got)
	}
	if got := p.PageState(2); got != PageLoading || loads[2] != 2 {
		t.Errorf("current page 2 = %v after %d loads, want it reloading", got, loads[2])
	}
	if got := p.DirtyPages(); len(got) != 1 || got[0] != 1 {
		t.Errorf("DirtyPages() = %v, want [1]", got)
	}
}

// An apply warning is asked only of a dirty page, and only answered when the
// page's own function says the edit it cares about is pending — a clean form
// must not raise a question for an Apply that writes nothing on it.
func TestSheetApplyConfirmationsOnlyFromDirtyPages(t *testing.T) {
	p := newTestSheet("General", "Options")
	seqs := map[int]int{}
	p.OnLoadPage = func(page, seq int) { seqs[page] = seq }
	p.Show()
	p.SelectPage(1)
	general := NewForm(Text("Name", "orig", 10))
	general.SetApplyConfirm(func() string { return "general warns" })
	risky := Text("Risky", "orig", 10)
	options := NewForm(Text("Plain", "orig", 10), risky)
	options.SetApplyConfirm(func() string {
		if risky.Dirty() {
			return "risky warns"
		}
		return ""
	})
	p.SetPageForm(0, seqs[0], general)
	p.SetPageForm(1, seqs[1], options)

	if got := p.ApplyConfirmations(); len(got) != 0 {
		t.Fatalf("ApplyConfirmations() with nothing edited = %q, want none", got)
	}
	options.rows[0].(*TextRow).field.SetValue("changed")
	if got := p.ApplyConfirmations(); len(got) != 0 {
		t.Fatalf("ApplyConfirmations() with only a plain row edited = %q, want none", got)
	}
	risky.field.SetValue("changed")
	if got := p.ApplyConfirmations(); len(got) != 1 || got[0] != "risky warns" {
		t.Fatalf("ApplyConfirmations() = %q, want [risky warns]", got)
	}
	general.rows[0].(*TextRow).field.SetValue("changed")
	if got := p.ApplyConfirmations(); len(got) != 2 || got[0] != "general warns" {
		t.Fatalf("ApplyConfirmations() = %q, want both, in page order", got)
	}
}

func TestSheetZoneTabCycling(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	p.SetPageForm(0, 1, NewForm(Static("Name", "srv01")))

	if p.zone != zonePages {
		t.Fatalf("zone after Show() = %v, want zonePages", p.zone)
	}
	p.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))
	if p.zone != zoneForm {
		t.Fatalf("zone after Tab from pages = %v, want zoneForm", p.zone)
	}
	p.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))
	if p.zone != zoneButtons {
		t.Fatalf("zone after Tab from form (1-row form) = %v, want zoneButtons", p.zone)
	}
	p.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))
	if p.zone != zonePages {
		t.Fatalf("zone after Tab from buttons = %v, want zonePages (wrapped around)", p.zone)
	}
}

func TestSheetReverseTabAcrossZones(t *testing.T) {
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyBacktab, "", 0),
		tcell.NewEventKeyEx(tcell.KeyTab, "", tcell.ModShift, true, 0, 1),
	} {
		for _, applying := range []bool{false, true} {
			p := newTestSheet("General")
			p.OnLoadPage = func(page, seq int) {}
			p.Show()
			p.SetPageForm(0, 1, NewForm(Static("Name", "srv01")))
			p.applying = applying
			for _, want := range []focusZone{zoneButtons, zoneForm, zonePages} {
				if !p.HandleKey(ev) || !p.Visible() || p.zone != want {
					t.Fatalf("%v applying=%v: zone=%v visible=%v, want %v",
						ev, applying, p.zone, p.Visible(), want)
				}
			}
		}
	}
}

func TestSheetScriptButtonFiresOnScript(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	p.SetPageForm(0, 1, NewForm(Static("Name", "srv01")))

	scripted := false
	p.OnScript = func() { scripted = true }

	p.setZone(zoneButtons)
	p.btnFocus = 0
	for _, label := range p.buttonLabels() {
		if label == "Script Changes" {
			break
		}
		p.HandleKey(tuikittest.Key(tcell.KeyRight, tcell.ModNone))
	}
	p.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))

	if !scripted {
		t.Fatal("OnScript was not called after activating the Script Changes button")
	}
}

// TestScriptOnlySheetOffersScriptAndCancel pins SetScriptOnly: the row is
// Script then Cancel on every page, Script reaches OnScript, and nothing can
// reach OnOK or OnApply — the dialog has nothing to run.
func TestScriptOnlySheetOffersScriptAndCancel(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.SetScriptOnly(true)
	p.Show()
	p.SetPageForm(0, 1, NewForm(Static("Name", "srv01")))

	var scripted, ran bool
	p.OnScript = func() { scripted = true }
	p.OnOK = func() { ran = true }
	p.OnApply = func() { ran = true }

	if got := p.buttonLabels(); len(got) != 2 || got[0] != "Script" || got[1] != "Cancel" {
		t.Fatalf("buttons = %q, want [Script Cancel]", got)
	}
	p.setZone(zoneButtons)
	p.btnFocus = 0
	p.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if !scripted {
		t.Fatal("Script did not call OnScript")
	}
	p.HandleKey(tuikittest.Key(tcell.KeyRight, tcell.ModNone))
	p.HandleKey(tuikittest.Key(tcell.KeyRight, tcell.ModNone))
	p.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if ran {
		t.Fatal("a script-only sheet ran OnOK or OnApply")
	}
	if p.Visible() {
		t.Error("Cancel left the sheet open")
	}
}

// TestSheetWithoutScriptChanges pins SetScriptChanges(false): the button is gone
// from the writable and the read-only row, the rest keep their actions, and
// focus on the dropped button moves to the last one left.
func TestSheetWithoutScriptChanges(t *testing.T) {
	p := newTestSheet("General", "Locked")
	p.OnLoadPage = func(page, seq int) {
		if page == 1 {
			p.SetPageReadOnly(page, seq, "no rights")
		}
		p.SetPageForm(page, seq, NewForm(Static("Name", "srv01")))
	}
	p.Show()
	p.setZone(zoneButtons)
	p.btnFocus = len(sheetButtons) - 1
	p.SetScriptChanges(false)

	applied := false
	p.OnApply = func() { applied = true }
	p.OnScript = func() { t.Error("OnScript ran on a sheet without Script Changes") }
	if got, want := p.buttonLabels(), []string{"OK", "Cancel", "Apply"}; !slices.Equal(got, want) {
		t.Fatalf("buttons = %q, want %q", got, want)
	}
	p.HandleKey(tuikittest.Key(tcell.KeyRight, tcell.ModNone))
	p.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone))
	if !applied {
		t.Error("Enter on the last button did not Apply")
	}
	p.SelectPage(1)
	if got, want := p.buttonLabels(), []string{"Close"}; !slices.Equal(got, want) {
		t.Errorf("read-only buttons = %q, want %q", got, want)
	}
	p.SetScriptChanges(true)
	if got, want := p.buttonLabels(), []string{"Close", "Script Changes"}; !slices.Equal(got, want) {
		t.Errorf("restored buttons = %q, want %q", got, want)
	}
}

// TestSheetWithoutApply pins SetApplyButton(false): Apply is gone, alone and
// with Script Changes, and the shared button rows of other sheets keep it.
func TestSheetWithoutApply(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	p.SetApplyButton(false)
	if got, want := p.buttonLabels(), []string{"OK", "Cancel", "Script Changes"}; !slices.Equal(got, want) {
		t.Errorf("buttons = %q, want %q", got, want)
	}
	p.btnFocus = 2
	p.SetScriptChanges(false)
	if got, want := p.buttonLabels(), []string{"OK", "Cancel"}; !slices.Equal(got, want) {
		t.Errorf("buttons = %q, want %q", got, want)
	}
	if p.btnFocus != 1 {
		t.Errorf("focus on button %d, want the last one left", p.btnFocus)
	}
	if got, want := newTestSheet("General").buttonLabels(), []string{"OK", "Cancel", "Apply", "Script Changes"}; !slices.Equal(got, want) {
		t.Errorf("another sheet's buttons = %q, want %q", got, want)
	}
}

// TestSheetStepButtons: Previous and Next end the row, on a read-only page too;
// a press keeps the focus on its button though the row changes length under it,
// and one with nowhere to go does nothing.
func TestSheetStepButtons(t *testing.T) {
	p := newTestSheet("General")
	at := 0
	p.OnLoadPage = func(page, seq int) {
		if at == 1 {
			p.SetPageReadOnly(page, seq, "read-only")
		}
		p.SetPageForm(page, seq, NewForm(Text("Name", "", 10)))
	}
	p.SetScriptChanges(false)
	p.SetApplyButton(false)
	p.SetStepButtons(true)
	p.CanStep = func(delta int) bool { return at+delta >= 0 && at+delta <= 2 }
	p.OnStep = func(delta int) {
		at += delta
		p.SetPages([]string{"General"})
		p.SelectPage(0)
	}
	p.Show()
	p.setZone(zoneButtons)
	p.btnFocus = 3
	enter := tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone)
	for i, want := range [][]string{{"Close", "Previous", "Next"}, {"OK", "Cancel", "Previous", "Next"}, {"OK", "Cancel", "Previous", "Next"}} {
		p.HandleKey(enter)
		if wantAt := min(i+1, 2); at != wantAt {
			t.Fatalf("press %d: at %d, want %d", i+1, at, wantAt)
		}
		if got := p.buttonLabels(); !slices.Equal(got, want) || got[p.btnFocus] != "Next" {
			t.Errorf("press %d: buttons %q focused on %d, want %q on Next", i+1, got, p.btnFocus, want)
		}
	}
	p.HandleKey(tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModNone))
	p.HandleKey(enter)
	if at != 1 {
		t.Errorf("Previous went to %d, want 1", at)
	}
}

// TestPageFormTakesTheZonesFocus: a form that arrives by F5, or is shown by the
// host's SelectPage, while focus is in the page takes keys at once; one that
// arrives after focus moved off the page does not steal it.
func TestPageFormTakesTheZonesFocus(t *testing.T) {
	p := newTestSheet("A", "B")
	var page, seq int
	p.OnLoadPage = func(pg, sq int) { page, seq = pg, sq }
	arrive := func() *TextRow {
		row := Text("Name", "", 10)
		p.SetPageForm(page, seq, NewForm(row))
		return row
	}
	typed := func(row *TextRow) bool {
		p.HandleKey(tcell.NewEventKey(tcell.KeyRune, "z", tcell.ModNone))
		return row.Value() == "z"
	}
	p.Show()
	if first := arrive(); p.PageForm(0).Focused() || typed(first) {
		t.Fatal("the first form took focus from the page list")
	}
	p.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))

	p.HandleKey(tuikittest.Key(tcell.KeyF5, tcell.ModNone))
	reloaded := arrive()
	if !typed(reloaded) {
		t.Error("after F5 the reloaded page ignored typing")
	}
	p.SelectPage(1)
	if !typed(arrive()) {
		t.Error("a page selected and loaded from the form ignored typing")
	}
	p.SelectPage(0)
	if !p.PageForm(0).Focused() {
		t.Error("a loaded page selected from the form is not focused")
	}

	p.HandleKey(tuikittest.Key(tcell.KeyF5, tcell.ModNone))
	p.setZone(zoneButtons)
	if arrive(); p.PageForm(0).Focused() {
		t.Error("a form arriving late took focus from the button row")
	}
}

// TestRenamedButtonsKeepTheirActions pins C6 of the 2026-11-12 review: the
// sheet dispatches on the button, not its text, so a host that translates
// Strings changes what is drawn and nothing else.
func TestRenamedButtonsKeepTheirActions(t *testing.T) {
	saved := Strings
	t.Cleanup(func() { Strings = saved })
	Strings.OK, Strings.Cancel = "Bine", "Anulează"
	Strings.Apply, Strings.ScriptChanges = "Aplică", "Script modificări"

	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	p.SetPageForm(0, 1, NewForm(Static("Name", "srv01")))
	var got []string
	p.OnOK = func() { got = append(got, "ok") }
	p.OnApply = func() { got = append(got, "apply") }
	p.OnScript = func() { got = append(got, "script") }

	if l := strings.Join(p.buttonLabels(), ","); l != "Bine,Anulează,Aplică,Script modificări" {
		t.Fatalf("labels = %q", l)
	}
	for _, i := range []int{3, 2, 0} {
		p.activateButton(i)
	}
	if strings.Join(got, ",") != "script,apply,ok" {
		t.Fatalf("actions = %q, want script,apply,ok", got)
	}
	p.activateButton(1)
	if p.Visible() {
		t.Error("the renamed Cancel left the sheet open")
	}
}

// TestSheetEscapeClosesOpenDropdownInsteadOfCancelling pins down that, with
// a SelectRow's dropdown open, Escape closes the dropdown
// (DropDown.HandleKey consumes it) rather than the whole sheet vanishing
// out from under it.
func TestSheetEscapeClosesOpenDropdownInsteadOfCancelling(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	sel := Select("Pick", []string{"a", "b"}, 0)
	p.SetPageForm(0, 1, NewForm(sel))
	p.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone)) // pages -> form, focuses sel

	// Form focus is logical only; the row's own focused flag is normally
	// synced by Draw (SelectRow.Draw calls dd.Focus). No Draw happens in
	// this test, so set it directly — without it dd.HandleKey ignores the
	// Enter below (DropDown.HandleKey returns false when unfocused).
	sel.dd.Focus(true)
	sel.dd.HandleKey(tuikittest.Key(tcell.KeyEnter, tcell.ModNone)) // open the dropdown
	if !sel.dd.OverlayActive() {
		t.Fatal("setup: expected dropdown to be open")
	}

	closed := false
	p.OnClose = func() { closed = true }
	p.HandleKey(tuikittest.Key(tcell.KeyEscape, tcell.ModNone))

	if sel.dd.OverlayActive() {
		t.Fatal("Escape should have closed the open dropdown")
	}
	if !p.Visible() || closed {
		t.Fatal("Escape with an open dropdown should not have cancelled the sheet")
	}
}

func TestSheetEscapeCancelsAndFiresOnClose(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	closed := false
	p.OnClose = func() { closed = true }
	p.HandleKey(tuikittest.Key(tcell.KeyEscape, tcell.ModNone))
	if p.Visible() {
		t.Fatal("sheet still visible after Escape")
	}
	if !closed {
		t.Fatal("OnClose was not called after Escape")
	}
}

func TestSheetF5RefreshesCurrentPage(t *testing.T) {
	p := newTestSheet("General")
	loads := 0
	p.OnLoadPage = func(page, seq int) { loads++ }
	p.Show()
	p.SetPageForm(0, 1, NewForm(Static("Name", "srv01")))
	p.HandleKey(tuikittest.Key(tcell.KeyF5, tcell.ModNone))
	if loads != 2 {
		t.Fatalf("loads after F5 = %d, want 2", loads)
	}
}

func TestSheetClipboardStaticRow(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	p.SetPageForm(0, 1, NewForm(Static("Name", "srv01")))
	p.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone)) // pages -> form

	if !p.HasSelection() {
		t.Fatal("HasSelection() = false for a focused Static row with a value")
	}
	if got := p.SelectedText(); got != "srv01" {
		t.Fatalf("SelectedText() = %q, want %q", got, "srv01")
	}
}

func TestSheetGridClipboardKeepsRowFallbackAndViewerSelection(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(int, int) {}
	p.Show()
	grid := controls.NewDataGrid()
	grid.SetData([]string{"A", "B"}, [][]string{{"first", "second"}})
	row := NewGridRow(grid, 6)
	p.SetPageForm(0, 1, NewForm(row))
	p.HandleKey(tuikittest.Key(tcell.KeyTab, 0))
	check := func(want string) {
		t.Helper()
		if got, ok := core.ClipboardCopyText(p); !ok || got != want {
			t.Fatalf("sheet Copy = (%q, %v), want %q", got, ok, want)
		}
	}
	check("first\tsecond")
	grid.SetCellCursor(true)
	grid.SetSelectedCell(0, 1)
	check("second")
	grid.ShowText("Preview", "viewer")
	check("second")
	grid.SelectAll()
	check("viewer")
	grid.Paste("replacement")
	if p.Cut() != "" || p.CanCut() || p.CanPaste() || row.CopyText() != "second" {
		t.Fatal("native grid Copy changed the GridRow read-only/fallback contract")
	}
}

func TestSheetClipboardTextRowWholeValueWithoutSelection(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	p.SetPageForm(0, 1, NewForm(Text("Name", "sa", 10)))
	p.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))

	if !p.HasSelection() {
		t.Fatal("HasSelection() = false for a focused text row with no explicit selection but a value")
	}
	if got := p.SelectedText(); got != "sa" {
		t.Fatalf("SelectedText() = %q, want the whole field value %q", got, "sa")
	}
}

func TestSheetClipboardTextRowExplicitSelectionWins(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	p.SetPageForm(0, 1, NewForm(Text("Name", "hello world", 20)))
	p.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone))

	row := p.PageForm(0).FocusedRow().(*TextRow)
	row.field.SelectAll()
	if got := p.SelectedText(); got != "hello world" {
		t.Fatalf("SelectedText() with an explicit selection = %q, want %q", got, "hello world")
	}
}

func TestSheetClipboardPasteOnlyIntoEditableRow(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	p.SetPageForm(0, 1, NewForm(Static("Name", "srv01"), Text("Owner", "", 10)))
	p.HandleKey(tuikittest.Key(tcell.KeyTab, tcell.ModNone)) // focuses Static first

	p.Paste("nope")
	if p.PageForm(0).rows[0].(*StaticRow).Value() != "srv01" {
		t.Fatal("Paste() mutated a read-only Static row")
	}

	p.PageForm(0).FocusNext() // move to the Text row
	p.Paste("pasted")
	if got := p.PageForm(0).rows[1].(*TextRow).Value(); got != "pasted" {
		t.Fatalf("Paste() into the focused Text row = %q, want %q", got, "pasted")
	}
}

func TestSheetHasNoSelectionOutsideFormZone(t *testing.T) {
	p := newTestSheet("General")
	p.OnLoadPage = func(page, seq int) {}
	p.Show()
	p.SetPageForm(0, 1, NewForm(Static("Name", "srv01")))
	// zone is zonePages right after Show(); never Tab'd into the form.
	if p.HasSelection() {
		t.Fatal("HasSelection() = true while the page list (not the form) has focus")
	}
}

// TestSheetHandleMouseForwardsReleaseToPageList pins down that
// PropertySheet.HandleMouse's "forward a release to a latch-bearing child
// before any early return" branch (see the ButtonNone block at the top of
// HandleMouse) reaches pageList, not just the current page's Form: pageList
// (a controls.ListBox) has its own mouseDragging latch, and a release
// landing outside the whole dialog — consumed by ConsumeOutsideClick —
// would otherwise leave it stuck, swallowing pageList's next press. Uses
// pageList's own HandleMouse directly to arm/observe the latch, since
// giving the embedded dialogs.ModalDialog a real (non-zero) rect would
// require an actual tcell.Screen, unavailable in this package's tests.
func TestSheetHandleMouseForwardsReleaseToPageList(t *testing.T) {
	p := newTestSheet("General", "Memory")
	p.pageList.SetBounds(0, 0, 20, 10)
	p.Show()

	var selected []int
	p.pageList.OnSelect = func(i int) { selected = append(selected, i) }

	// Arm the page list's latch: a press on row 1 ("Memory").
	p.pageList.HandleMouse(tcell.NewEventMouse(0, 1, tcell.Button1, tcell.ModNone))
	if want := []int{1}; len(selected) != 1 || selected[0] != want[0] {
		t.Fatalf("selected = %v after first press, want %v", selected, want)
	}

	// A release landing far outside the dialog must still reach the page
	// list and clear its latch.
	p.HandleMouse(tcell.NewEventMouse(-100, -100, tcell.ButtonNone, tcell.ModNone))

	// A genuine second press on a different row must register. If the
	// release above hadn't reached pageList, ListBox.HandleMouse's
	// mouseDragging check swallows *every* Button1 press while armed —
	// regardless of row — so this would otherwise silently do nothing.
	p.pageList.HandleMouse(tcell.NewEventMouse(0, 0, tcell.Button1, tcell.ModNone))
	if want := []int{1, 0}; len(selected) != 2 || selected[1] != want[1] {
		t.Fatalf("selected = %v after second press, want %v (release must clear the page list's latch)", selected, want)
	}
}

// With no OnCancelApply, SetApplying(true) makes the sheet ignore every
// button, Cancel and Escape included, so a half-finished apply can't be
// double-submitted or abandoned mid-write. That is exactly why the flag must
// always be cleared again: an apply goroutine that dies without clearing it
// leaves the whole dialog inert with no way out but force-closing it, which is
// what the app layer's safegoRepair step exists to prevent.
func TestSheetApplyingBlocksButtonsUntilCleared(t *testing.T) {
	p := newTestSheet("General")
	p.Show()

	applies, closes := 0, 0
	p.OnApply = func() { applies++ }
	p.OnClose = func() { closes++ }

	p.setZone(zoneButtons)
	enter := tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone)

	p.SetApplying(true)
	p.btnFocus = 2 // Apply
	p.HandleKey(enter)
	p.btnFocus = 1 // Cancel — Dismiss, via OnClose
	p.HandleKey(enter)
	p.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", tcell.ModNone))
	if applies != 0 || closes != 0 || !p.Visible() {
		t.Fatalf("while applying: applies=%d closes=%d visible=%v, want 0/0/true", applies, closes, p.Visible())
	}

	p.SetApplying(false)
	p.btnFocus = 2
	p.HandleKey(enter)
	if applies != 1 {
		t.Errorf("after SetApplying(false): applies = %d, want 1", applies)
	}
}

// With OnCancelApply set, Cancel and Escape stop the run in flight instead of
// closing the sheet — once: a second press while it winds down asks nothing
// more — and every other button stays refused. Once the host clears the flag,
// Cancel closes the sheet again.
func TestSheetCancelWhileApplyingStopsTheRun(t *testing.T) {
	enter := tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone)
	escape := tcell.NewEventKey(tcell.KeyEscape, "", tcell.ModNone)
	for _, tc := range []struct {
		name  string
		press func(p *PropertySheet)
	}{
		{"Cancel button", func(p *PropertySheet) { p.setZone(zoneButtons); p.btnFocus = 1; p.HandleKey(enter) }},
		{"Escape from the page list", func(p *PropertySheet) { p.setZone(zonePages); p.HandleKey(escape) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := newTestSheet("General")
			p.Show()
			stops, closes, applies := 0, 0, 0
			p.OnCancelApply = func() { stops++ }
			p.OnClose = func() { closes++ }
			p.OnApply = func() { applies++ }

			p.SetApplying(true)
			tc.press(p)
			tc.press(p)
			p.setZone(zoneButtons)
			p.btnFocus = 2 // Apply
			p.HandleKey(enter)
			if stops != 1 || closes != 0 || applies != 0 || !p.Visible() {
				t.Fatalf("while applying: stops=%d closes=%d applies=%d visible=%v, want 1/0/0/true",
					stops, closes, applies, p.Visible())
			}
			if p.applyingLabel != "Cancelling..." {
				t.Errorf("label after cancel = %q, want Cancelling...", p.applyingLabel)
			}

			p.SetApplying(false)
			tc.press(p)
			if stops != 1 || closes != 1 || p.Visible() {
				t.Errorf("after SetApplying(false): stops=%d closes=%d visible=%v, want 1/1/false",
					stops, closes, p.Visible())
			}
		})
	}
}

// SetApplyingLabel retitles only a live run: a report landing after the run
// ended, or after Cancel, must not overwrite what the sheet says.
func TestSheetSetApplyingLabelOnlyWhileRunning(t *testing.T) {
	p := newTestSheet("General")
	p.Show()
	p.OnCancelApply = func() {}

	p.SetApplyingLabel("Blocked")
	p.StartApplying("Applying...")
	started := p.applyStarted
	p.SetApplyingLabel("Blocked")
	if p.applyingLabel != "Blocked" || p.applyStarted != started {
		t.Errorf("while running: label %q, clock moved %v; want Blocked, unmoved", p.applyingLabel, p.applyStarted != started)
	}
	p.cancel()
	p.SetApplyingLabel("Blocked again")
	if p.applyingLabel != "Cancelling..." {
		t.Errorf("after Cancel: label %q, want Cancelling...", p.applyingLabel)
	}
	p.SetApplying(false)
	p.SetApplyingLabel("Late")
	if p.applyingLabel == "Late" {
		t.Error("a label set after the run ended was taken")
	}
}

// Refresh on a page whose load is still out must not dispatch a second one.
// The host cannot cancel a load it was never told was superseded, so every
// extra dispatch is another fetch holding a connection the page's real load
// then queues behind.
func TestSheetRefreshWhileLoadingStartsNothing(t *testing.T) {
	p := newTestSheet("General")
	loads := 0
	p.OnLoadPage = func(page, seq int) { loads++ }
	p.Show()
	if loads != 1 || p.PageState(0) != PageLoading {
		t.Fatalf("test setup: loads = %d, state = %v", loads, p.PageState(0))
	}

	p.Refresh(0)
	p.Refresh(0)
	if loads != 1 {
		t.Fatalf("loads = %d after two Refresh() calls during a load, want 1", loads)
	}
	if p.PageState(0) != PageLoading {
		t.Fatalf("PageState(0) = %v, want still PageLoading", p.PageState(0))
	}

	// The page's own load lands; Refresh works again.
	p.SetPageForm(0, 1, NewForm(Static("Name", "x")))
	p.Refresh(0)
	if loads != 2 {
		t.Fatalf("loads = %d after a Refresh on a loaded page, want 2", loads)
	}
}

// Commit runs the commit hook of every page that has a form, and only those:
// a page never opened has no editor state to copy, and a form without a hook
// is skipped rather than crashing the run.
func TestSheetCommitRunsEveryLoadedFormsHook(t *testing.T) {
	p := newTestSheet("General", "Files", "Options")
	var seqs [3]int
	p.OnLoadPage = func(page, seq int) { seqs[page] = seq }
	p.Show()
	p.SelectPage(1)

	var committed []string
	general := NewForm(Static("Name", "srv01"))
	general.SetCommit(func() { committed = append(committed, "General") })
	p.SetPageForm(0, seqs[0], general)
	p.SetPageForm(1, seqs[1], NewForm(Static("Files", "2")))
	// Options never loads, so it has no form.

	p.Commit()
	if len(committed) != 1 || committed[0] != "General" {
		t.Errorf("committed %v, want just [General]", committed)
	}
}

// The hook is what makes an editor's pending value count: a row bound to it
// is dirty only once the hook has copied the value across.
func TestFormCommitRunsTheHook(t *testing.T) {
	text := Text("Name", "orig", 10)
	f := NewForm(text)
	f.Commit() // no hook yet: a no-op
	f.SetCommit(func() { text.Edit("committed") })
	f.Commit()
	if !f.Dirty() || text.Value() != "committed" {
		t.Errorf("after Commit: value %q, dirty %v — want the hook's value and a dirty form", text.Value(), f.Dirty())
	}
}

// Classic draws the page list as SSMS's Options dialog does: white rows, the
// unfocused selected page in #D0E6F6, the divider in the list frame's grey,
// and a text field on the white input ground.
func TestClassicPageListAndFieldsTakeTheDialogListRoles(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	theme.SetPalette(theme.Classic)
	s := tuikittest.NewScreen(100, 40)
	p := withScreen(newTestSheet("General", "Memory"), s)
	p.Show()
	p.SetPageForm(0, 1, NewForm(Text("Name", "value", 20)))
	p.setZone(zoneForm)
	p.Draw(s)

	bgAt := func(sub string) tcell.Color {
		x, y, ok := s.Find(sub)
		if !ok {
			t.Fatalf("%q not drawn", sub)
		}
		_, st, _ := s.Get(x, y)
		return st.GetBackground()
	}
	c := theme.Classic
	if got := bgAt("General"); got != c.DialogListInactiveSelectedBg {
		t.Errorf("unfocused selected page ground = %v, want %v", got, c.DialogListInactiveSelectedBg)
	}
	if got := bgAt("Memory"); got != c.DialogListBg {
		t.Errorf("page row ground = %v, want %v", got, c.DialogListBg)
	}
	if got := bgAt("value"); got != c.InputBg {
		t.Errorf("text field ground = %v, want %v", got, c.InputBg)
	}
	lb := p.pageList.Bounds()
	if _, st, _ := s.Get(lb.Right(), lb.Y); st.GetForeground() != c.DialogListBorder {
		t.Errorf("page list divider = %v, want %v", st.GetForeground(), c.DialogListBorder)
	}
}

// A focused read-only row takes PropertyRowFocusBg/Text (Classic: the light
// #D0E6F6 bar with black text), the full selection elsewhere.
func TestStaticRowFocusFollowsThePalette(t *testing.T) {
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	for _, palette := range []theme.Palette{theme.Default, theme.Classic} {
		theme.SetPalette(palette)
		row := Static("Name", "value")
		row.SetDrawHeight(-1)
		row.Layout(0, 0, 60)
		s := tuikittest.NewScreen(60, 1)
		row.Draw(s, true)
		want := theme.StyleSelected()
		if palette.PropertyRowFocusBg != tcell.ColorDefault {
			want = theme.On(palette.PropertyRowFocusBg, palette.PropertyRowFocusText)
		}
		for _, sub := range []string{"Name", "value"} {
			x, y, ok := s.Find(sub)
			if !ok {
				t.Fatalf("%q not drawn", sub)
			}
			if got := s.StyleAt(x, y); got != want {
				t.Errorf("%q focused style %v, want %v", sub, got, want)
			}
		}
	}
}
