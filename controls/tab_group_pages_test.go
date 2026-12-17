package controls

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func pageGroupFixture() (*TabGroup, *DataGrid, *DataGrid) {
	first, second := NewDataGrid(), NewDataGrid()
	for i, grid := range []*DataGrid{first, second} {
		grid.SetCellCursor(true)
		rows := make([][]string, 40)
		for row := range rows {
			rows[row] = []string{fmt.Sprintf("page-%d-row-%02d", i, row), "other"}
		}
		grid.SetData([]string{"Name", "Value"}, rows)
	}
	group := NewTabGroupWithPages([]TabPage{
		{Label: "General", Text: "Identity\nRead only", Content: first},
		{Label: "Permissions", Text: "Explicit grants\nCatalog visibility", Content: second},
	}, nil)
	group.SetBounds(2, 1, 70, 18)
	group.Focus(true)
	return group, first, second
}

func TestTabGroupHiddenStripHasNoFocusStop(t *testing.T) {
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyBacktab, "", 0),
		tcell.NewEventKeyEx(tcell.KeyTab, "", tcell.ModShift, true, 0, 1),
	} {
		group, grid, _ := pageGroupFixture()
		group.Layout.Hidden = true
		group.SetBounds(0, 0, 50, 12)
		group.FocusEntry(false)
		if !grid.Focused() || group.FocusedClipboardTarget() != grid {
			t.Fatal("hidden strip retained focus instead of the visible grid")
		}
		if group.HandleKey(ev) || !grid.Focused() {
			t.Fatal("reverse Tab did not leave the group directly from its content")
		}
		group.Layout.Hidden = false
		group.SetBounds(0, 0, 50, 12)
		group.FocusEntry(false)
		if grid.Focused() {
			t.Fatal("visible strip lost its ordinary focus stop")
		}
	}
}

func TestTabGroupRetirementInterruptsParentClickPair(t *testing.T) {
	parentPalette(t, theme.MCRetro)
	for _, action := range []string{"page", "blur"} {
		for _, held := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/held=%t", action, held), func(t *testing.T) {
				group, grid, _ := pageGroupFixture()
				group.SetPages([]TabPage{{Label: "First"}, {Label: "Second"}})
				group.SetSharedContent(grid)
				calls := 0
				grid.OnParentClick = func() { calls++ }
				group.FocusContent(true)
				r := grid.Bounds()
				x, y := r.X+grid.gutterWidth()+1, r.Y+1
				group.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
				if !held {
					group.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
				}
				switch action {
				case "page":
					group.SetActiveIndex(1)
					group.SetActiveIndex(0)
				case "blur":
					group.Focus(false)
					group.Focus(true)
				}
				if held {
					group.HandleMouse(tcell.NewEventMouse(x, y+3, tcell.Button1, 0))
					group.HandleMouse(tcell.NewEventMouse(x, y+3, tcell.WheelDown, 0))
					if row, _ := grid.CursorCell(); row != 0 {
						t.Fatal("retired held input reached the reused child")
					}
				}
				group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
				group.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
				group.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
				if calls != 0 {
					t.Fatal("a fresh parent press paired with the retired page's press")
				}
				group.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
				group.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
				if calls != 1 {
					t.Fatal("fresh parent double-click did not resume after release")
				}
			})
		}
	}
}

func TestTabGroupResetReleasesTheFreshChildAfterRetirement(t *testing.T) {
	group, first, second := pageGroupFixture()
	group.FocusContent(true)
	r := first.Bounds()
	group.HandleMouse(tuikittest.Press(r.X+3, r.Y+2))
	group.SetActiveIndex(1)
	group.CancelMouseDrag()
	r = second.Bounds()
	for _, row := range []int{0, 2} {
		group.HandleMouse(tuikittest.Press(r.X+3, r.Y+2+row))
		group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	}
	text, ok := core.ClipboardCopyText(second)
	if !ok || text != "page-1-row-02" {
		t.Fatalf("the fresh child's release was swallowed; Copy = %q, %t", text, ok)
	}
}

func TestTabGroupForwardsUncapturedOffContentReleases(t *testing.T) {
	for _, target := range []string{"outside", "strip", "footer"} {
		t.Run(target, func(t *testing.T) {
			active := &countedPage{DataGrid: NewDataGrid()}
			inactive := &countedPage{DataGrid: NewDataGrid()}
			group := NewTabGroupWithPages([]TabPage{
				{Label: "First", Content: active},
				{Label: "Second", Content: inactive},
			}, nil)
			group.Layout = TabGroupLayout{FooterRows: 1}
			group.SetBounds(2, 2, 60, 16)
			r := group.Rects()
			group.HandleMouse(tcell.NewEventMouse(r.Content.X+1, r.Content.Y+1, tcell.Button3, 0))
			if group.MouseCaptured() || group.OverlayActive() {
				t.Fatal("fixture unexpectedly captured Button1 or opened a child overlay")
			}
			x, y := -1, -1
			switch target {
			case "strip":
				x, y = r.Tabs.X, r.Tabs.Y
			case "footer":
				x, y = r.Footer.X, r.Footer.Y
			}
			group.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
			if active.releases != 1 || inactive.releases != 0 {
				t.Fatal("off-content release did not reach only the active child")
			}
		})
	}
}

func TestTabGroupReplacingSharedContentRetiresOriginalChild(t *testing.T) {
	first := &countedPage{DataGrid: NewDataGrid()}
	second := NewDataGrid()
	for _, grid := range []*DataGrid{first.DataGrid, second} {
		grid.SetCellCursor(true)
		grid.SetData([]string{"Name"}, [][]string{{"one"}, {"two"}, {"three"}})
	}
	group := NewTabGroupWithPages([]TabPage{{Label: "Results"}}, nil)
	group.SetSharedContent(first)
	group.SetBounds(1, 1, 60, 16)
	group.Focus(true)
	group.FocusContent(true)
	rect := first.Bounds()
	cancels := first.cancels
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+2))
	group.SetSharedContent(first)
	if first.cancels != cancels+1 || first.releases != 0 {
		t.Fatal("rebinding the same child did not cancel its held input")
	}
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+4))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if first.SelectedRow() != 0 || first.releases != 1 {
		t.Fatal("rebinding replayed held input into the same child")
	}
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+2))
	group.SetSharedContent(second)
	if first.Bounds() != (core.Rect{}) || first.Focused() || first.cancels != cancels+2 || first.releases != 1 ||
		group.ActiveContent() != second || second.Bounds() != group.Rects().Content || !second.Focused() {
		t.Fatal("shared-child replacement did not retire the original and host the replacement")
	}
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+4))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if second.SelectedRow() != 0 || first.releases != 2 {
		t.Fatal("retired held input reached the replacement child")
	}
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+4))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if second.SelectedRow() != 2 {
		t.Fatal("fresh input did not resume after the physical release")
	}
	group.SetSharedContent(nil)
	if second.Bounds() != (core.Rect{}) || second.Focused() || group.ActiveContent() != nil {
		t.Fatal("removing shared content left the old child live")
	}
}

func TestTabGroupPageFooterBelongsToContainerOrChild(t *testing.T) {
	group, first, second := pageGroupFixture()
	group.Layout = TabGroupLayout{FooterRows: 1, MinHeight: 2}
	group.FooterText = "elapsed | 3 rows"
	group.FooterStyle = tcell.StyleDefault.Foreground(tcell.NewRGBColor(255, 255, 0)).Background(tcell.NewRGBColor(0, 0, 255))
	group.SetPages([]TabPage{
		{Label: "Grid", Content: first, HideFooter: true},
		{Label: "Other", Content: second},
	})
	group.SetBounds(2, 1, 50, 12)
	group.FocusContent(true)
	if group.Rects().Footer.H != 0 || first.Bounds() != group.Rects().Body {
		t.Fatal("a child's own footer lost a content row to the container footer")
	}
	group.SetActiveIndex(1)
	rects := group.Rects()
	if rects.Footer.H != 1 || second.Bounds() != rects.Content || rects.Content.Bottom() != rects.Footer.Y {
		t.Fatal("selected-page footer did not partition the actual child's bounds")
	}
	screen := tuikittest.NewScreen(80, 24)
	group.Draw(screen)
	if !strings.Contains(screen.Row(rects.Footer.Y), group.FooterText) {
		t.Fatal("container did not draw the supplied footer")
	}
	if screen.StyleAt(rects.Footer.X, rects.Footer.Y) != group.FooterStyle {
		t.Fatal("container footer ignored its supplied status style")
	}
	saved := *theme.Active()
	t.Cleanup(func() { theme.SetPalette(saved) })
	group.FooterStyle = tcell.Style{}
	for _, palette := range []theme.Palette{theme.Default, theme.MCRetro} {
		theme.SetPalette(palette)
		group.Draw(screen)
		if screen.StyleAt(rects.Footer.X, rects.Footer.Y) != theme.StyleGridStatus() {
			t.Fatal("default footer style did not follow the current palette")
		}
	}
	group.SetBounds(2, 1, 50, 1)
	if group.Rects().Footer.H != 0 || second.Bounds().H != 1 || group.Rects().Tabs.H != 0 {
		t.Fatal("tiny layout reserved chrome or footer instead of the content row")
	}
}

func TestTabGroupContentFocusOnlyPreservesChildAndOuterTraversal(t *testing.T) {
	group, first, _ := pageGroupFixture()
	group.ContentFocusOnly = true
	group.Navigation = TabNavigation{Paging: true, ConsumeBoundary: true}
	group.FocusEntry(false)
	if !first.Focused() || !group.ContentFocused() {
		t.Fatal("content-only entry added an inner strip focus stop")
	}
	for _, key := range []tcell.Key{tcell.KeyTab, tcell.KeyBacktab} {
		if group.HandleKey(tcell.NewEventKey(key, "", 0)) || !first.Focused() {
			t.Fatal("content-only traversal was trapped at the strip")
		}
	}
	bar := group.BarView()
	group.HandleMouse(tuikittest.Press(bar.Segments()[0][0].X+1, bar.Bounds().Y))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if !first.Focused() || !group.ContentFocused() {
		t.Fatal("an active-strip click stole content focus")
	}
	first.SetSelectedRow(0)
	if group.HandleNavigation(tcell.NewEventKey(tcell.KeyDown, "", 0)) || first.SelectedRow() != 0 {
		t.Fatal("navigation-only dispatch sent an unrelated key to a child")
	}
	if !group.HandleNavigation(tcell.NewEventKey(tcell.KeyPgDn, "", tcell.ModCtrl)) || group.ActiveIndex() != 1 {
		t.Fatal("navigation-only dispatch did not select the next real page")
	}
	group.SetPages(nil)
	if first.Bounds() != (core.Rect{}) || first.Focused() {
		t.Fatal("replaced explicit pages retained geometry or focus")
	}
}

func TestTabGroupHostsOneSharedChildAcrossDataBoundPages(t *testing.T) {
	page := &countedPage{DataGrid: NewDataGrid()}
	page.SetCellCursor(true)
	page.SetData([]string{"Name"}, [][]string{{"first"}, {"second"}, {"third"}})
	other := NewDataGrid()
	other.SetData([]string{"Name"}, [][]string{{"independent"}})
	group := NewTabGroupWithPages([]TabPage{
		{Label: "First"}, {Label: "Second"}, {Label: "Other", Content: other},
	}, nil)
	group.SharedContent = page
	group.Layout = TabGroupLayout{MinContentRows: 4}
	group.SetBounds(1, 1, 60, 16)
	group.Focus(true)
	group.FocusContent(true)
	calls := 0
	group.OnSelect = func(index int) {
		calls++
		if index < 2 {
			page.SetData([]string{"Name"}, [][]string{{fmt.Sprintf("bound-%d", index)}})
		}
	}
	rect := page.Bounds()
	cancels := page.cancels
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+2))
	group.SetActiveIndex(1)
	if group.ActiveContent() != page || page.Bounds() != group.Rects().Content ||
		!page.Focused() || page.cancels != cancels+1 || page.releases != 0 || calls != 1 {
		t.Fatal("data-bound activation replaced, hid or failed to release the shared child")
	}
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+3))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	screen := tuikittest.NewScreen(80, 24)
	group.Draw(screen)
	if !strings.Contains(screen.Snapshot(), "bound-1") || page.SelectedRow() != 0 {
		t.Fatal("shared child did not render the new data or replayed the retired press")
	}
	page.ShowText("Value", "shared overlay")
	if !group.OverlayActive() || !group.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", 0)) ||
		group.OverlayActive() {
		t.Fatal("shared child overlay did not own input")
	}
	group.SetActiveIndex(2)
	group.Draw(screen)
	if group.ActiveContent() != other || !strings.Contains(screen.Snapshot(), "independent") ||
		page.Focused() || page.Bounds().W != 0 || !other.Focused() {
		t.Fatal("an explicit page failed to retire the shared child's geometry and focus")
	}
	group.SetActiveIndex(0)
	if group.ActiveContent() != page || !page.Focused() || calls != 3 {
		t.Fatal("returning to shared content lost its instance or activation")
	}
	group.SetPages(nil)
	if page.Focused() || page.Bounds().W != 0 || group.ActiveContent() != nil {
		t.Fatal("clearing pages retained a shared child as a live target")
	}
}

func TestTabGroupHostsDataGridsDirectly(t *testing.T) {
	group, first, second := pageGroupFixture()
	activated := 0
	group.OnSelect = func(int) { activated++ }
	screen := tuikittest.NewScreen(80, 24)
	group.Draw(screen)
	if !strings.Contains(screen.Snapshot(), "page-0-row-00") ||
		strings.Contains(screen.Snapshot(), "page-1-row-00") || first.Bounds() != group.Rects().Content {
		t.Fatal("group did not place and draw the actual active child")
	}
	group.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	first.SetSelectedCell(12, 0)
	group.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModShift))
	first.SetColumnWidth(0, 27)
	firstScroll := first.scrollRow
	if !first.Focused() || group.FocusedClipboardTarget() != first {
		t.Fatal("content focus or the concrete clipboard target was lost")
	}
	if group.HandleKey(tcell.NewEventKey(tcell.KeyTab, "", 0)) {
		t.Fatal("Tab past content must remain available to outer traversal")
	}
	group.HandleKey(tcell.NewEventKey(tcell.KeyPgDn, "", tcell.ModCtrl))
	if group.ActiveContent() != second || !second.Focused() || first.Focused() || activated != 1 {
		t.Fatal("paging did not transfer selection and focus")
	}
	group.SetActiveIndex(0)
	if row, col := first.SelectedCell(); row != 12 || col != 1 {
		t.Fatal("switching pages lost the retained cursor")
	}
	if first.scrollRow != firstScroll || first.ColumnWidthOverrides()[0] != 27 {
		t.Fatal("switching pages lost scroll or dragged width")
	}
	if r0, c0, r1, c1 := first.SelectionBounds(); r0 != 12 || c0 != 0 || r1 != 12 || c1 != 1 {
		t.Fatal("switching pages lost the selected cell block")
	}
	group.HandleKey(tcell.NewEventKey(tcell.KeyBacktab, "", 0))
	if first.Focused() || group.FocusedClipboardTarget() != nil {
		t.Fatal("strip focus still exposes a copy target")
	}
	strip := group.BarView()
	group.HandleMouse(tuikittest.Press(strip.Segments()[0][0].X+1, strip.Bounds().Y))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if activated != 2 || group.ContentFocused() {
		t.Fatal("an active-tab click repeated activation or failed to focus the strip")
	}
	group.SetBounds(2, 1, 19, 18)
	group.SetActiveIndex(1)
	group.Draw(screen)
	if !strings.Contains(screen.Row(group.Rects().Tabs.Y), "2/2 Permissions") {
		t.Fatal("narrow summary lost the selected page")
	}
}

func TestTabGroupStripPressTakesFocusFromContent(t *testing.T) {
	for _, target := range []string{"active", "other", "blank", "summary"} {
		t.Run(target, func(t *testing.T) {
			group, first, second := pageGroupFixture()
			if target == "summary" {
				group.SetBounds(2, 1, 19, 18)
			}
			group.FocusContent(true)
			called := 0
			group.OnSelect = func(int) { called++ }
			bar := group.BarView()
			x, want := bar.Segments()[0][0].X+1, 0
			switch target {
			case "other":
				x, want = bar.Segments()[1][0].X+1, 1
			case "blank":
				x = bar.Bounds().Right() - 1
			}
			group.HandleMouse(tuikittest.Press(x, bar.Bounds().Y))
			group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			if group.ActiveIndex() != want || called != want || group.ContentFocused() ||
				first.Focused() || second.Focused() || group.FocusedClipboardTarget() != nil {
				t.Fatal("strip press retained content focus or repeated activation")
			}
			key, next := tcell.KeyRight, 1
			if want == 1 {
				key, next = tcell.KeyLeft, 0
			}
			if !group.HandleKey(tcell.NewEventKey(key, "", 0)) || group.ActiveIndex() != next {
				t.Fatal("arrow after a strip press did not navigate tabs")
			}
		})
	}
}

func TestTabGroupEffectiveLayoutRetiresCapturedInput(t *testing.T) {
	for _, apply := range []string{"bounds", "draw", "mouse", "key"} {
		t.Run(apply, func(t *testing.T) {
			page := &countedPage{DataGrid: NewDataGrid()}
			page.SetData([]string{"Name"}, [][]string{{"one"}, {"two"}, {"three"}, {"four"}})
			group := NewTabGroupWithPages([]TabPage{{Label: "General", Content: page}}, nil)
			group.SetBounds(0, 0, 70, 18)
			group.Focus(true)
			group.FocusContent(true)
			screen := tuikittest.NewScreen(80, 24)
			before := page.Bounds()
			cancels := page.cancels
			x, y := before.X+3, before.Y+2
			group.HandleMouse(tuikittest.Press(x, y))
			group.Layout.CaptionRows = 0
			switch apply {
			case "bounds":
				bounds := group.Bounds()
				group.SetBounds(bounds.X, bounds.Y, bounds.W, bounds.H)
			case "draw":
				group.DrawContent(screen)
			case "mouse":
				group.HandleMouse(tuikittest.Press(x, y))
			case "key":
				group.HandleKey(tcell.NewEventKey(tcell.KeyF1, "", 0))
			}
			if page.Bounds() != group.Rects().Content || page.Bounds().Y != before.Y-2 ||
				page.SelectedRow() != 0 || page.cancels != cancels+1 || page.releases != 0 {
				t.Fatal("effective layout did not place the child and retire its original gesture")
			}
			group.DrawContent(screen)
			if !strings.Contains(screen.Row(page.Bounds().Y+2), "one") {
				t.Fatal("the first data row was not drawn at its updated position")
			}
			group.HandleMouse(tuikittest.Press(x, y))
			group.HandleMouse(tcell.NewEventMouse(x, y, tcell.WheelDown, 0))
			group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			if page.SelectedRow() != 0 || page.releases != 1 {
				t.Fatal("repeated layout replayed held input or released the original owner twice")
			}
			group.HandleMouse(tuikittest.Press(x, y))
			group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			if page.SelectedRow() != 2 || page.releases != 2 {
				t.Fatal("physical release did not restore fresh input at the new geometry")
			}
		})
	}
}

func TestTabGroupUnchangedLayoutPreservesCapturedInput(t *testing.T) {
	page := &countedPage{DataGrid: NewDataGrid()}
	page.SetData([]string{"Name"}, [][]string{{"one"}, {"two"}, {"three"}})
	group := NewTabGroupWithPages([]TabPage{{Label: "General", Content: page}}, nil)
	group.SetBounds(0, 0, 70, 18)
	rect := page.Bounds()
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+2))
	group.SetBounds(0, 0, 70, 18)
	group.DrawContent(tuikittest.NewScreen(80, 24))
	group.HandleKey(tcell.NewEventKey(tcell.KeyF1, "", 0))
	if page.releases != 0 {
		t.Fatal("an unchanged layout cancelled the held gesture")
	}
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+3))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if page.SelectedRow() != 1 || page.releases != 1 {
		t.Fatal("ordinary drawing or rebinding interrupted grid dragging")
	}
}

func TestTabGroupUnavailableContentRetiresCapturedInput(t *testing.T) {
	page := &countedPage{DataGrid: NewDataGrid()}
	page.SetData([]string{"Name"}, [][]string{{"one"}, {"two"}, {"three"}})
	group := NewTabGroupWithPages([]TabPage{{Label: "General", Content: page}}, nil)
	group.Layout.CaptionRows = 0
	group.SetBounds(0, 0, 70, 18)
	group.Focus(true)
	group.FocusContent(true)
	rect := page.Bounds()
	cancels := page.cancels
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+2))
	group.Layout.MinContentRows = rect.H + 1
	group.DrawContent(tuikittest.NewScreen(80, 24))
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+3))
	if page.Bounds() != rect || page.Focused() || page.SelectedRow() != 0 || page.cancels != cancels+1 || page.releases != 0 {
		t.Fatal("unavailable content retained focus or its captured input")
	}
	group.Layout.MinContentRows = 1
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+3))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if page.SelectedRow() != 0 || page.releases != 1 {
		t.Fatal("making content available replayed the old gesture")
	}
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+3))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if page.SelectedRow() != 1 || page.releases != 2 {
		t.Fatal("available content did not resume input after physical release")
	}
}

func TestTabGroupPageOverlayOwnsInputAndSurvivesSwitch(t *testing.T) {
	group, first, _ := pageGroupFixture()
	first.ShowText("Value", "retained original value")
	for _, ev := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyPgDn, "", tcell.ModCtrl),
		tcell.NewEventKey(tcell.KeyTab, "", 0),
	} {
		if !group.HandleKey(ev) || group.ActiveIndex() != 0 {
			t.Fatal("an overlay leaked navigation to tabs or the host")
		}
	}
	group.SetActiveIndex(1)
	if group.OverlayActive() {
		t.Fatal("inactive page overlay still owns input")
	}
	screen := tuikittest.NewScreen(80, 24)
	group.Draw(screen)
	if strings.Contains(screen.Snapshot(), "retained original value") {
		t.Fatal("inactive overlay was drawn")
	}
	group.SetActiveIndex(0)
	group.SetBounds(0, 0, 1, 1)
	if !group.OverlayActive() {
		t.Fatal("switch or tiny resize dismissed the retained overlay")
	}
	group.DrawOverlay(screen)
	if !strings.Contains(screen.Snapshot(), "retained original value") {
		t.Fatal("tiny content suppressed the overlay rendering phase")
	}
	first.DismissOverlay()
	first.DismissOverlay()
	if group.OverlayActive() {
		t.Fatal("data replacement could not dismiss the overlay idempotently")
	}
}

func TestTabGroupCancelMouseDragResetsHostedCapture(t *testing.T) {
	for _, state := range []string{"held", "cancelled"} {
		for _, target := range []string{"content", "tab"} {
			t.Run(state+"/"+target, func(t *testing.T) {
				group, first, _ := pageGroupFixture()
				rect := first.Bounds()
				group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+3))
				if first.SelectedRow() != 1 || !group.MouseCaptured() {
					t.Fatal("initial press did not select and capture the child")
				}
				if state == "cancelled" {
					group.CancelPageInput(0)
				}
				// The host hid the group, so the old physical release never arrives.
				group.CancelMouseDrag()
				group.CancelMouseDrag()
				if first.SelectedRow() != 1 {
					t.Fatal("reset changed the child's retained selection")
				}
				selected := 0
				group.OnSelect = func(int) { selected++ }
				if target == "content" {
					group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+4))
					group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
					if first.SelectedRow() != 2 || selected != 0 {
						t.Fatal("reset swallowed the first fresh child click")
					}
				} else {
					bar := group.BarView()
					group.HandleMouse(tuikittest.Press(bar.Segments()[1][0].X+1, bar.Bounds().Y))
					group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
					if group.ActiveIndex() != 1 || selected != 1 {
						t.Fatal("reset swallowed the first fresh tab click")
					}
				}
			})
		}
	}
}

func TestTabGroupDataResetDiscardsHeldPress(t *testing.T) {
	for _, change := range []string{"data", "page", "resize", "owner"} {
		t.Run(change, func(t *testing.T) {
			group, first, second := pageGroupFixture()
			rect := first.Bounds()
			group.HandleMouse(tuikittest.Press(rect.X+5, rect.Y+2))
			switch change {
			case "data":
				group.CancelPageInput(0)
				rows := make([][]string, 40)
				for i := range rows {
					rows[i] = []string{fmt.Sprintf("new-%d", i)}
				}
				first.SetData([]string{"Name"}, rows)
			case "page":
				group.SetActiveIndex(1)
			case "resize":
				group.SetBounds(2, 1, 69, 18)
			case "owner":
				group.SetPages([]TabPage{{Label: "New", Content: second}})
			}
			child := group.ActiveContent().(*DataGrid)
			before := child.SelectedRow()
			scroll := child.scrollRow
			target := child.Bounds()
			group.HandleMouse(tuikittest.Press(target.X+5, target.Y+4))
			group.HandleMouse(tcell.NewEventMouse(target.X+5, target.Y+4, tcell.WheelDown, 0))
			if child.SelectedRow() != before || child.scrollRow != scroll {
				t.Fatal("held press replayed on replacement content")
			}
			group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			if _, held := first.gesture.Owner(); held {
				t.Fatal("old child retained its gesture")
			}
			group.HandleMouse(tuikittest.Press(target.X+5, target.Y+4))
			group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			if child.SelectedRow() != 2 {
				t.Fatalf("fresh press after release selected %d, want 2", child.SelectedRow())
			}
		})
	}
}

type countedPage struct {
	*DataGrid
	overlays, releases, cancels int
}

func (p *countedPage) CancelMouseDrag() { p.cancels++; p.DataGrid.CancelMouseDrag() }

func (p *countedPage) DrawContent(s tcell.Screen) { p.DataGrid.Draw(s) }
func (p *countedPage) DrawOverlay(s tcell.Screen) { p.overlays++; p.DataGrid.DrawOverlay(s) }
func (p *countedPage) HandleMouse(ev *tcell.EventMouse) bool {
	if ev.Buttons() == tcell.ButtonNone {
		p.releases++
	}
	return p.DataGrid.HandleMouse(ev)
}

func TestTabGroupRepeatedChangesReleaseOriginalChildOnce(t *testing.T) {
	first, second := &countedPage{DataGrid: NewDataGrid()}, &countedPage{DataGrid: NewDataGrid()}
	for _, page := range []*countedPage{first, second} {
		page.SetData([]string{"Name"}, [][]string{{"one"}, {"two"}})
	}
	group := NewTabGroupWithPages([]TabPage{{Label: "First", Content: first}, {Label: "Second", Content: second}}, nil)
	group.SetBounds(0, 0, 70, 18)
	rect := first.Bounds()
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+2))
	group.SetActiveIndex(1)
	group.SetBounds(1, 1, 60, 16)
	group.SetPages([]TabPage{{Label: "Replacement", Content: second}})
	group.CancelPageInput(0)
	rect = second.Bounds()
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+3))
	group.HandleMouse(tcell.NewEventMouse(rect.X+3, rect.Y+3, tcell.WheelDown, 0))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if first.releases != 1 || second.releases != 0 || second.SelectedRow() != 0 {
		t.Fatal("repeated cancellation released a replacement child or replayed held input")
	}
	group.HandleMouse(tuikittest.Press(rect.X+3, rect.Y+3))
	group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
	if second.SelectedRow() != 1 || second.releases != 1 {
		t.Fatal("physical release did not restore fresh page input")
	}
}

func TestTabGroupLayeredRenderingAndTinyInput(t *testing.T) {
	page := &countedPage{DataGrid: NewDataGrid()}
	page.SetData([]string{"Name"}, [][]string{{"visible"}})
	group := NewTabGroupWithPages([]TabPage{{Label: "General", Content: page}}, nil)
	screen := tuikittest.NewScreen(60, 20)
	group.SetBounds(0, 0, 60, 20)
	group.DrawContent(screen)
	if page.overlays != 0 {
		t.Fatal("content phase drew an overlay")
	}
	group.DrawOverlay(screen)
	if page.overlays != 1 {
		t.Fatal("overlay phase was not drawn exactly once")
	}
	clicked := 0
	page.OnHeaderClick = func(int) { clicked++ }
	for height := range 7 {
		group.SetBounds(0, 0, 10, height)
		group.FocusContent(true)
		r := group.Rects().Content
		if r.H < 4 {
			group.HandleMouse(tuikittest.Press(r.X+1, r.Y))
			group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
			group.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
			if page.Focused() || clicked != 0 {
				t.Fatal("tiny content retained invisible grid targets")
			}
		}
	}
}

var _ core.ClipboardHost = (*TabGroup)(nil)

func TestTabGroupTitleSpacerAndTabsShareTinyLayout(t *testing.T) {
	group, _, _ := pageGroupFixture()
	group.Layout.HeaderRows, group.Layout.SpacerRows, group.Layout.KeepHeader = 1, 1, true
	group.Header = &HeaderBar{Left: "Title", Title: true}
	for _, tc := range []struct {
		height, title, tab int
	}{{1, 1, 0}, {2, 1, 1}, {3, 2, 1}, {12, 2, 1}} {
		group.SetBounds(0, 0, 60, tc.height)
		rects := group.Rects()
		if rects.Header.H != tc.title || rects.Tabs.H != tc.tab {
			t.Fatalf("height %d: unexpected title/spacer/tab allocation: %+v", tc.height, rects)
		}
		screen := tuikittest.NewScreen(60, 12)
		group.Draw(screen)
		if !strings.Contains(screen.Row(0), "Title") {
			t.Fatal("tiny layout lost its panel title")
		}
	}
}

// hoverPage stands in for a page with hover state and a non-Button1 latch
// (goSSMS's plan view: a Details preview, a right-click menu latch).
type hoverPage struct {
	*DataGrid
	hovered, latched bool
	menus            int
}

func (p *hoverPage) HandleMouse(ev *tcell.EventMouse) bool {
	x, y := ev.Position()
	switch ev.Buttons() {
	case tcell.ButtonNone:
		p.latched = false
		p.hovered = p.Bounds().Contains(x, y)
	case tcell.Button2:
		if !p.latched {
			p.latched = true
			p.menus++
		}
	}
	return true
}

func TestTabGroupPageLearnsHoverLeaveAndNonButton1Release(t *testing.T) {
	page := &hoverPage{DataGrid: NewDataGrid()}
	group := NewTabGroupWithPages([]TabPage{{Label: "Plan", Content: page}, {Label: "Other"}}, nil)
	group.Layout = TabGroupLayout{FooterRows: 1, MinHeight: 2}
	group.FooterText = "footer"
	group.SetBounds(2, 1, 50, 12)
	rects := group.Rects()
	content := rects.Content
	if rects.Tabs.H == 0 || rects.Footer.H == 0 {
		t.Fatal("fixture lacks a strip or footer")
	}

	for _, leave := range []struct {
		name string
		x, y int
	}{
		{"strip", rects.Tabs.X + 1, rects.Tabs.Y},
		{"footer", rects.Footer.X + 1, rects.Footer.Y},
		{"outside", 0, 0},
	} {
		group.HandleMouse(tuikittest.Release(content.X+1, content.Y+1))
		if !page.hovered {
			t.Fatalf("%s: motion inside content did not hover", leave.name)
		}
		group.HandleMouse(tuikittest.Release(leave.x, leave.y))
		if page.hovered {
			t.Fatalf("%s: page kept its hover after the pointer left", leave.name)
		}
	}
	for i := 1; i <= 2; i++ {
		group.HandleMouse(tuikittest.Mouse(content.X+1, content.Y+1, tcell.Button2))
		group.HandleMouse(tcell.NewEventMouse(-1, -1, tcell.ButtonNone, 0))
		if page.latched || page.menus != i {
			t.Fatalf("right-click %d: latched=%v menus=%d", i, page.latched, page.menus)
		}
	}
}

func TestTabGroupRightPressRetiresUntilReleaseAcrossPageSwitch(t *testing.T) {
	first := &hoverPage{DataGrid: NewDataGrid()}
	second := &hoverPage{DataGrid: NewDataGrid()}
	group := NewTabGroupWithPages([]TabPage{
		{Label: "First", Content: first}, {Label: "Second", Content: second},
	}, nil)
	group.SetBounds(2, 1, 50, 12)
	r := group.Rects().Content
	press := tcell.NewEventMouse(r.X+1, r.Y+1, tcell.Button2, 0)
	group.HandleMouse(press)
	if first.menus != 1 || !group.MouseCaptured() {
		t.Fatal("fixture did not capture the first page's right press")
	}
	group.SetActiveIndex(1)
	group.HandleMouse(press)
	if second.menus != 0 {
		t.Fatal("retired right press transferred to a replacement page")
	}
	group.HandleMouse(tcell.NewEventMouse(r.X+1, r.Y+1, tcell.ButtonNone, 0))
	group.SetActiveIndex(0)
	group.HandleMouse(press)
	if first.menus != 2 {
		t.Fatal("fresh right press after release on another page was ignored")
	}
}
