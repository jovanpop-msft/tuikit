package controls

import (
	"testing"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestCheckItemsMarksEachValueAndToggles(t *testing.T) {
	on := map[string]bool{"b": true}
	items := CheckItems([]string{"a", "b"}, func(s string) bool { return on[s] },
		func(s string) string { return "x" + s },
		func(s string) { on[s] = !on[s] })
	want := []string{CheckOff + "xa", CheckOn + "xb"}
	for i, it := range items {
		if it.Label != want[i] || !it.KeepOpen || !it.enabled() {
			t.Errorf("item %d = %q keepOpen=%v, want %q, KeepOpen, enabled", i, it.Label, it.KeepOpen, want[i])
		}
	}
	items[0].Action()
	if !on["a"] {
		t.Error("toggling a did not turn it on")
	}
}

// newCheckMenu shows a two-row checklist with a trailing Clear row, rebuilt
// from the state on every refresh.
func newCheckMenu(on map[string]bool, toggles *int) *ContextMenu {
	cm := &ContextMenu{}
	build := func() []MenuItem {
		items := CheckItems([]string{"a", "b"}, func(s string) bool { return on[s] },
			func(s string) string { return s },
			func(s string) { on[s] = !on[s]; *toggles++ })
		return append(items, MenuItem{Divider: true}, MenuItem{Label: "Clear", Action: func() { clear(on) }})
	}
	cm.Show(0, 0, build())
	cm.SetRefresh(build)
	return cm
}

func TestKeepOpenItemTicksByKeyWithHoverKept(t *testing.T) {
	on, n := map[string]bool{}, 0
	cm := newCheckMenu(on, &n)
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if !cm.OverlayActive() || !on["b"] || n != 1 {
		t.Fatalf("after Enter on b: open=%v on=%v toggles=%d, want open, b on, 1", cm.OverlayActive(), on, n)
	}
	if got := cm.Items()[1].Label; got != CheckOn+"b" {
		t.Errorf("row b after the tick = %q, want it refreshed to %q", got, CheckOn+"b")
	}
	if h := cm.menu.root().hover; h != 1 {
		t.Errorf("hover = %d after the tick, want 1 (kept)", h)
	}
	// A plain item still closes the menu.
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if cm.OverlayActive() || on["b"] {
		t.Errorf("Clear: open=%v on=%v, want closed and cleared", cm.OverlayActive(), on)
	}
}

// A press ticks once: the motion resends of the held button and the release
// that ends the click must not tick the row again (ARCHITECTURE.md § Mouse
// gestures), and the next press ticks it back.
func TestKeepOpenItemTicksOncePerClick(t *testing.T) {
	on, n := map[string]bool{}, 0
	cm := newCheckMenu(on, &n)
	cm.DrawOverlay(tuikittest.NewScreen(40, 20))
	click := func() {
		cm.HandleMouse(tcell.NewEventMouse(3, 1, tcell.Button1, tcell.ModNone))
		cm.HandleMouse(tcell.NewEventMouse(4, 1, tcell.Button1, tcell.ModNone))
		cm.HandleMouse(tcell.NewEventMouse(4, 1, tcell.ButtonNone, tcell.ModNone))
	}
	click()
	if n != 1 || !on["a"] || !cm.OverlayActive() {
		t.Fatalf("one click: toggles=%d on=%v open=%v, want 1, a on, open", n, on, cm.OverlayActive())
	}
	s := tuikittest.NewScreen(40, 20)
	cm.DrawOverlay(s)
	if row := s.RowOf(CheckOn + "a"); row != 1 {
		t.Errorf("ticked a drawn on row %d, want 1\n%s", row, s.Snapshot())
	}
	click()
	if n != 2 || on["a"] {
		t.Errorf("second click: toggles=%d on=%v, want 2, a off", n, on)
	}
}

// An action that shows another menu wins over the refresh of the one it
// replaced; one that hides the menu leaves it hidden.
func TestKeepOpenActionThatReshowsOrHidesIsNotOverwritten(t *testing.T) {
	cm := &ContextMenu{}
	other := []MenuItem{{Label: "other"}}
	cm.Show(0, 0, []MenuItem{
		{Label: "reshow", KeepOpen: true, Action: func() { cm.Show(0, 0, other) }},
		{Label: "hide", KeepOpen: true, Action: cm.Hide},
	})
	cm.SetRefresh(func() []MenuItem { return []MenuItem{{Label: "stale"}} })
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if got := cm.Items(); len(got) != 1 || got[0].Label != "other" {
		t.Fatalf("items = %v, want the re-shown menu", got)
	}

	cm.Show(0, 0, []MenuItem{{Label: "hide", KeepOpen: true, Action: cm.Hide}})
	cm.SetRefresh(func() []MenuItem { return []MenuItem{{Label: "stale"}} })
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if cm.OverlayActive() {
		t.Error("menu open after a KeepOpen action hid it")
	}
}

func TestKeepOpenRefreshDoesNotOverwriteReplacementMenu(t *testing.T) {
	cm := new(ContextMenu)
	oldCalls, newCalls := 0, 0
	cm.Show(0, 0, []MenuItem{{
		Label: "Old action", KeepOpen: true, Action: func() { oldCalls++ },
	}})
	cm.SetRefresh(func() []MenuItem {
		cm.Show(30, 4, []MenuItem{{
			Label: "New action", Action: func() { newCalls++ },
		}})
		return []MenuItem{{Label: "Stale returned action", Action: func() { oldCalls++ }}}
	})
	cm.SetHover(0)
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	s := tuikittest.NewScreen(80, 12)
	cm.DrawOverlay(s)
	if _, _, found := s.Find("New action"); !found || !cm.OverlayActive() || oldCalls != 1 {
		t.Fatal("refresh return overwrote the newly shown menu")
	}
	if _, _, found := s.Find("Stale returned action"); found {
		t.Fatal("superseded refresh data was drawn in the replacement menu")
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if newCalls != 1 || oldCalls != 1 || cm.OverlayActive() {
		t.Fatal("the replacement's visible action did not own the next input")
	}
}

func TestKeepOpenRefreshThatHidesDoesNotEvaluateDetachedItems(t *testing.T) {
	cm := new(ContextMenu)
	cm.Show(0, 0, []MenuItem{{Label: "Old action", KeepOpen: true}})
	cm.SetRefresh(func() []MenuItem {
		cm.Hide()
		return []MenuItem{{
			Label: "Detached action", Enabled: func() bool {
				t.Fatal("dismissed refresh evaluated detached source eligibility")
				return false
			},
		}}
	})
	cm.SetHover(0)
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if cm.OverlayActive() {
		t.Fatal("a refresh that hid the menu left an active overlay")
	}
	calls := 0
	cm.Show(30, 4, []MenuItem{{Label: "New action", Action: func() { calls++ }}})
	cm.SetHover(0)
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if calls != 1 || cm.OverlayActive() {
		t.Fatal("the first newly shown menu after dismissal did not work")
	}
}

func TestContextMenuReplacementRetiresCapturedInput(t *testing.T) {
	for _, source := range []string{"keep action", "closing action", "refresh", "external", "key action"} {
		for _, input := range []string{"held button", "held wheel"} {
			t.Run(source+"/"+input, func(t *testing.T) {
				cm := new(ContextMenu)
				oldCalls, newCalls := 0, 0
				items := make([]MenuItem, 24)
				for i := range items {
					items[i] = MenuItem{Label: "New filler", Action: func() { newCalls++ }}
				}
				items[0].Label = "New first"
				show := func() { cm.Show(30, 2, items) }
				old := []MenuItem{{
					Label: "Old action", KeepOpen: source != "closing action",
					Action: func() {
						oldCalls++
						if source == "keep action" || source == "closing action" {
							show()
						}
					},
				}}
				if source == "key action" {
					old = append(old, MenuItem{Label: "Replace", Action: show})
				}
				cm.Show(0, 0, old)
				if source == "refresh" {
					cm.SetRefresh(func() []MenuItem {
						show()
						return []MenuItem{{Label: "Stale returned action"}}
					})
				}
				s := tuikittest.NewScreen(80, 16)
				cm.DrawOverlay(s)
				x, y, found := s.Find("Old action")
				if !found {
					t.Fatal("setup: original action is not drawn")
				}
				cm.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
				switch source {
				case "external":
					show()
				case "key action":
					cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
					cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
				}
				s.Clear()
				cm.DrawOverlay(s)
				x, y, found = s.Find("New first")
				if !found || !cm.OverlayActive() || oldCalls != 1 {
					t.Fatal("setup: original input did not show the actual replacement")
				}
				buttons := tcell.Button1
				if input == "held wheel" {
					buttons = tcell.WheelDown
				}
				cm.HandleMouse(tcell.NewEventMouse(x, y, buttons, 0))
				s.Clear()
				cm.DrawOverlay(s)
				if _, _, found := s.Find("New first"); !found || !cm.OverlayActive() || newCalls != 0 {
					t.Fatal("old captured input activated or scrolled the replacement menu")
				}
				cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
				if newCalls != 0 || !cm.OverlayActive() {
					t.Fatal("old captured input selected an action in the replacement menu")
				}
				cm.HandleMouse(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0))
				if input == "held wheel" {
					cm.HandleMouse(tcell.NewEventMouse(x, y, tcell.WheelDown, 0))
					s.Clear()
					cm.DrawOverlay(s)
					if _, _, found := s.Find("New first"); found {
						t.Fatal("first independent wheel after release did not scroll")
					}
					cm.HandleMouse(tcell.NewEventMouse(x, y, tcell.WheelUp, 0))
				}
				cm.HandleMouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
				if newCalls != 1 || oldCalls != 1 || cm.OverlayActive() {
					t.Fatal("first fresh replacement click after release did not work")
				}
			})
		}
	}
}

func TestContextMenuRouterVerdictsSurviveNewLifecycle(t *testing.T) {
	cm := new(ContextMenu)
	cm.Show(0, 0, []MenuItem{{Label: "Old action"}})
	cm.HandleMouseWithFresh(tcell.NewEventMouse(2, 1, tcell.Button1, 0), true, true)
	if cm.OverlayActive() {
		t.Fatal("setup: original closing action did not hide the menu")
	}
	calls := 0
	items := make([]MenuItem, 24)
	for i := range items {
		items[i] = MenuItem{Label: "Router filler", Action: func() { calls++ }}
	}
	items[0].Label = "Router first"
	cm.Show(30, 2, items)
	s := tuikittest.NewScreen(80, 16)
	cm.DrawOverlay(s)
	x, y, found := s.Find("Router first")
	if !found {
		t.Fatal("setup: replacement source is not drawn")
	}
	for _, buttons := range []tcell.ButtonMask{tcell.Button1, tcell.WheelDown} {
		cm.HandleMouseWithFresh(tcell.NewEventMouse(x, y, buttons, 0), false, true)
		s.Clear()
		cm.DrawOverlay(s)
		if _, _, found := s.Find("Router first"); !found || !cm.OverlayActive() || calls != 0 {
			t.Fatal("router-owned held input activated or scrolled the new lifecycle")
		}
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if calls != 0 || !cm.OverlayActive() {
		t.Fatal("router-owned held input selected a replacement action")
	}
	cm.HandleMouseWithFresh(tcell.NewEventMouse(x, y, tcell.ButtonNone, 0), false, false)
	cm.HandleMouseWithFresh(tcell.NewEventMouse(x, y, tcell.WheelDown, 0), false, false)
	s.Clear()
	cm.DrawOverlay(s)
	if _, _, found := s.Find("Router first"); found {
		t.Fatal("first independent router wheel did not scroll after release")
	}
	cm.HandleMouseWithFresh(tcell.NewEventMouse(x, y, tcell.WheelUp, 0), false, false)
	cm.HandleMouseWithFresh(tcell.NewEventMouse(x, y, tcell.Button1, 0), true, true)
	if calls != 1 || cm.OverlayActive() {
		t.Fatal("first fresh router click did not work after release")
	}
}

func TestContextMenuNewLifecycleAndExplicitCancelResetInput(t *testing.T) {
	for _, reset := range []string{"new lifecycle", "explicit cancel"} {
		t.Run(reset, func(t *testing.T) {
			cm := new(ContextMenu)
			cm.Show(0, 0, []MenuItem{{Label: "Old action", KeepOpen: reset == "explicit cancel"}})
			cm.HandleMouse(tcell.NewEventMouse(2, 1, tcell.Button1, 0))
			if cm.OverlayActive() != (reset == "explicit cancel") {
				t.Fatal("setup: original menu has the wrong lifecycle")
			}
			calls := 0
			cm.Show(30, 2, []MenuItem{{Label: "New action", Action: func() { calls++ }}})
			if reset == "explicit cancel" {
				cm.CancelMouseDrag()
			}
			cm.HandleMouse(tcell.NewEventMouse(32, 3, tcell.Button1, 0))
			if calls != 1 || cm.OverlayActive() {
				t.Fatal("new lifecycle or explicit reset lost its first fresh click")
			}
		})
	}
}

// A refresh with fewer rows than the hover drops the highlight rather than
// leaving it past the end.
func TestKeepOpenRefreshShorterClampsHover(t *testing.T) {
	cm := &ContextMenu{}
	cm.Show(0, 0, []MenuItem{{Label: "a"}, {Label: "b", KeepOpen: true}})
	cm.SetRefresh(func() []MenuItem { return []MenuItem{{Label: "a"}} })
	cm.HandleKey(tcell.NewEventKey(tcell.KeyUp, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if h := cm.menu.root().hover; h != -1 {
		t.Errorf("hover = %d, want -1", h)
	}
	cm.DrawOverlay(tuikittest.NewScreen(40, 20)) // must not index past the items
}

func TestKeepOpenRefreshRepairsSubmenuSelection(t *testing.T) {
	cm := new(ContextMenu)
	toggles, calls := 0, 0
	cm.Show(0, 0, []MenuItem{{Label: "Parent", Sub: []MenuItem{
		{Label: "First"},
		{Label: "Toggle", KeepOpen: true, Action: func() { toggles++ }},
	}}})
	cm.SetRefresh(func() []MenuItem {
		return []MenuItem{{Label: "Parent", Sub: []MenuItem{{
			Label: "Replacement", Action: func() { calls++ },
		}}}}
	})
	cm.SetHover(0)
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if toggles != 1 || !cm.OverlayActive() {
		t.Fatal("setup: kept-open action did not run")
	}
	s := tuikittest.NewScreen(80, 12)
	cm.DrawOverlay(s)
	x, y, found := s.Find("Replacement")
	if !found || s.StyleAt(x, y) != theme.StyleMenuSelected() {
		t.Fatal("refreshed submenu's selectable row was not visibly selected")
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
	if calls != 1 || toggles != 1 || cm.OverlayActive() {
		t.Fatal("Enter did not activate the refreshed source's selected row")
	}
}

func TestMenuBarKeepOpenItemRunsWithTheDropdownOpen(t *testing.T) {
	n := 0
	mb := NewMenuBar()
	mb.SetBounds(0, 0, 80)
	mb.SetMenus([]Menu{{Label: "View", Items: []MenuItem{
		{Label: "Wrap", KeepOpen: true, Action: func() { n++ }},
	}}})
	mb.Open()
	mb.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if n != 1 || !mb.OverlayActive() {
		t.Fatalf("Enter: runs=%d open=%v, want 1 and open", n, mb.OverlayActive())
	}
	mb.DrawOverlay(tuikittest.NewScreen(80, 10))
	mb.HandleMouse(tcell.NewEventMouse(3, itemRowY(0), tcell.Button1, tcell.ModNone))
	mb.HandleMouse(tcell.NewEventMouse(4, itemRowY(0), tcell.Button1, tcell.ModNone))
	mb.HandleMouse(tcell.NewEventMouse(4, itemRowY(0), tcell.ButtonNone, tcell.ModNone))
	if n != 2 || !mb.OverlayActive() {
		t.Errorf("click: runs=%d open=%v, want 2 and open", n, mb.OverlayActive())
	}
}
