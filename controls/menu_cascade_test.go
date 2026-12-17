package controls

import (
	"runtime"
	"testing"
	"weak"

	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
	"github.com/radix29/tuikit/theme"
	"github.com/radix29/tuikit/tuikittest"
)

func TestMenuBarCloseReleasesReplacedCascadeData(t *testing.T) {
	for _, replace := range []bool{false, true} {
		t.Run(map[bool]string{false: "reuse", true: "replace"}[replace], func(t *testing.T) {
			mb := NewMenuBar()
			calls := 0
			retained := func() weak.Pointer[[1024]byte] {
				payload := new([1024]byte{1})
				mb.SetMenus([]Menu{{Label: "Original", Items: []MenuItem{{
					Label: "Parent", Sub: []MenuItem{{
						Label: "Child", Action: func() { payload[0]++ },
					}},
				}}}})
				mb.Open()
				mb.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone))
				mb.Close()
				return weak.Make(payload)
			}()
			if replace {
				mb.SetMenus([]Menu{{Label: "Replacement", Items: []MenuItem{{
					Label: "Run", Action: func() { calls++ },
				}}}})
			}
			runtime.GC()
			if replace && retained.Value() != nil {
				t.Error("closed dropdown still retains its replaced action's data")
			}
			mb.Open()
			if !replace {
				mb.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone))
			}
			mb.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
			if replace {
				if calls != 1 {
					t.Error("the replacement menu's first action did not run")
				}
			} else if got := retained.Value(); got == nil || got[0] != 2 {
				t.Error("closing the menu discarded its reusable action")
			}
			runtime.KeepAlive(mb)
		})
	}
}

// scriptMenu is a two-level cascade in the shape Object Explorer's
// "Script … as ▸" uses: a submenu item, a leaf, and a disabled leaf.
func scriptMenu(ran *string) []MenuItem {
	return []MenuItem{
		{Label: "New Query"},
		{Label: "Script Table as", Sub: []MenuItem{
			{Label: "CREATE To", Sub: []MenuItem{
				{Label: "New Query Window", Action: func() { *ran = "create/query" }},
				{Label: "Clipboard", Action: func() { *ran = "create/clip" }},
			}},
			{Label: "DROP To", Action: func() { *ran = "drop" }},
			{Label: "ALTER To", Action: func() { *ran = "alter" }, Enabled: func() bool { return false }},
		}},
		{Label: "Refresh", Action: func() { *ran = "refresh" }},
	}
}

func TestMenuRowSuffixMarksSubmenus(t *testing.T) {
	if got := menuRowSuffix(MenuItem{Label: "Script", Sub: []MenuItem{{Label: "CREATE"}}}); got != "▸" {
		t.Fatalf("menuRowSuffix(submenu) = %q, want the ▸ marker", got)
	}
	if got := menuRowSuffix(MenuItem{Label: "Save", Shortcut: "Ctrl+S"}); got != "Ctrl+S" {
		t.Fatalf("menuRowSuffix(plain item) = %q, want its shortcut", got)
	}
	// The marker has to be paid for in the box width, or the widest
	// submenu item's label runs into it.
	plain := menuContentWidth([]MenuItem{{Label: "Script Table as"}}, 0)
	sub := menuContentWidth([]MenuItem{{Label: "Script Table as", Sub: []MenuItem{{Label: "x"}}}}, 0)
	if sub != plain+1 {
		t.Fatalf("menuContentWidth with a ▸ marker = %d, want %d (one column wider than %d without)", sub, plain+1, plain)
	}
}

func TestContextMenuKeyboardOpensSubmenuAndRunsLeaf(t *testing.T) {
	var ran string
	cm := &ContextMenu{}
	cm.Show(2, 2, scriptMenu(&ran))

	press := func(k tcell.Key) {
		if !cm.HandleKey(tcell.NewEventKey(k, "", tcell.ModNone)) {
			t.Fatalf("HandleKey(%v) = false, want true while the menu is open", k)
		}
	}
	press(tcell.KeyDown)  // "New Query"
	press(tcell.KeyDown)  // "Script Table as"
	press(tcell.KeyRight) // opens its submenu, on "CREATE To"
	if cm.menu.depth() != 1 {
		t.Fatalf("cascade depth = %d after Right on a submenu item, want 1", cm.menu.depth())
	}
	press(tcell.KeyDown) // "DROP To"
	press(tcell.KeyEnter)
	if ran != "drop" {
		t.Fatalf("action run = %q, want %q", ran, "drop")
	}
	if cm.OverlayActive() || cm.menu.depth() != 0 {
		t.Fatalf("menu visible=%v cascade depth=%d after activating a leaf; want closed and empty", cm.OverlayActive(), cm.menu.depth())
	}
}

func TestMenuAltKeysAreExplicitAndScopedToTheOpenBox(t *testing.T) {
	cm := &ContextMenu{}
	var ran string
	items := []MenuItem{
		{Label: "Displayed shortcut only", Shortcut: "Alt+7", Action: func() { ran = "unbound" }},
		{Label: "Parent", AltKey: '2', Sub: []MenuItem{
			{Label: "Child", AltKey: '8', Action: func() { ran = "child" }},
			{Label: "Disabled", AltKey: '6', Enabled: func() bool { return false }, Action: func() { ran = "disabled" }},
			{Divider: true, AltKey: '5', Action: func() { ran = "divider" }},
		}},
		{Label: "Root", AltKey: '8', Action: func() { ran = "root" }},
		{Label: "Toggle", AltKey: '4', KeepOpen: true, Action: func() { ran = "toggle" }},
	}
	cm.Show(0, 0, items)
	for _, text := range []string{"7", ""} {
		cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, text, tcell.ModAlt))
		if ran != "" || !cm.OverlayActive() {
			t.Fatal("a display-only shortcut or empty Alt rune acquired a binding")
		}
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, "4", tcell.ModAlt))
	if ran != "toggle" || !cm.OverlayActive() {
		t.Fatal("Alt activation did not preserve KeepOpen")
	}
	ran = ""
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, "2", tcell.ModAlt))
	if cm.menu.depth() != 1 || !cm.OverlayActive() {
		t.Fatal("parent Alt key did not open its submenu")
	}
	for _, text := range []string{"2", "4", "5", "6", "7"} {
		cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, text, tcell.ModAlt))
		if ran != "" || cm.menu.depth() != 1 || !cm.OverlayActive() {
			t.Fatal("child menu accepted a disabled, divider or parent binding")
		}
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, "8", tcell.ModAlt))
	if ran != "child" || cm.OverlayActive() {
		t.Fatal("Alt key did not target the deepest open box")
	}
	cm.Show(0, 0, items)
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRune, "8", tcell.ModAlt))
	if ran != "root" || cm.OverlayActive() {
		t.Fatal("root Alt key did not run after closing its submenu")
	}
}

func TestContextMenuLeftClosesOnlyTheDeepestLevel(t *testing.T) {
	var ran string
	cm := &ContextMenu{}
	cm.Show(2, 2, scriptMenu(&ran))

	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)) // level 1
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)) // level 2, on "CREATE To"
	if cm.menu.depth() != 2 {
		t.Fatalf("cascade depth = %d, want 2", cm.menu.depth())
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyLeft, "", tcell.ModNone))
	if cm.menu.depth() != 1 {
		t.Fatalf("cascade depth = %d after Left, want 1 — Left closes one level, not the menu", cm.menu.depth())
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", tcell.ModNone))
	if cm.menu.depth() != 0 || !cm.OverlayActive() {
		t.Fatalf("depth=%d visible=%v after Escape inside a submenu; want the submenu closed and the menu still open", cm.menu.depth(), cm.OverlayActive())
	}
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEscape, "", tcell.ModNone))
	if cm.OverlayActive() {
		t.Fatalf("menu stayed open after a second Escape; want it dismissed")
	}
}

func TestContextMenuSubmenuEnterOnItemWithSubOpensRatherThanCloses(t *testing.T) {
	var ran string
	cm := &ContextMenu{}
	cm.Show(2, 2, scriptMenu(&ran))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if !cm.OverlayActive() || cm.menu.depth() != 1 {
		t.Fatalf("visible=%v depth=%d after Enter on a submenu item; want the menu open with its submenu shown", cm.OverlayActive(), cm.menu.depth())
	}
	if ran != "" {
		t.Fatalf("action %q ran on Enter over a submenu item; want none", ran)
	}
}

func TestContextMenuSubmenuKeyboardSkipsDisabledItem(t *testing.T) {
	var ran string
	cm := &ContextMenu{}
	cm.Show(2, 2, scriptMenu(&ran))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))
	cm.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone))
	// "ALTER To" is disabled, so Down from "DROP To" must wrap past it back
	// to "CREATE To" rather than land on something that can't act.
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone)) // DROP To
	cm.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone)) // wraps
	if got := cm.menu.boxes[1].hover; got != 0 {
		t.Fatalf("submenu hover = %d, want 0 (\"CREATE To\") — the disabled row must be skipped", got)
	}
}

func TestContextMenuMouseHoverOpensSubmenuAndClickRunsLeaf(t *testing.T) {
	var ran string
	cm := &ContextMenu{}
	cm.Show(2, 2, scriptMenu(&ran))
	s := tuikittest.NewScreen(80, 24)
	cm.DrawOverlay(s)

	// Root box is at (2,2); row 1 ("Script Table as") is at y=4. Hovering it
	// opens the submenu without any click.
	cm.HandleMouse(tcell.NewEventMouse(5, 4, tcell.ButtonNone, tcell.ModNone))
	if cm.menu.depth() != 1 {
		t.Fatalf("cascade depth = %d after hovering a submenu row, want 1", cm.menu.depth())
	}
	cm.DrawOverlay(s)

	sub := cm.menu.boxes[1].rect
	if sub.W == 0 {
		t.Fatalf("submenu rect not recorded by Draw: %+v", sub)
	}
	// Click "DROP To" — the submenu's second row.
	cm.HandleMouse(tcell.NewEventMouse(sub.X+2, sub.Y+2, tcell.Button1, tcell.ModNone))
	if ran != "drop" {
		t.Fatalf("action run = %q, want %q", ran, "drop")
	}
	if cm.OverlayActive() {
		t.Fatalf("menu stayed open after clicking a submenu leaf; want it closed")
	}
}

func TestContextMenuHeldButtonOverLeafRunsActionOnce(t *testing.T) {
	var calls int
	cm := &ContextMenu{}
	cm.Show(2, 2, []MenuItem{{Label: "Refresh", Action: func() { calls++ }}})
	cm.DrawOverlay(tuikittest.NewScreen(80, 24))
	// tcell resends Button1 on every motion while the button is held; the
	// latch is what stops the second event re-firing the action.
	cm.HandleMouse(tcell.NewEventMouse(5, 3, tcell.Button1, tcell.ModNone))
	cm.HandleMouse(tcell.NewEventMouse(6, 3, tcell.Button1, tcell.ModNone))
	if calls != 1 {
		t.Fatalf("Action called %d times, want 1", calls)
	}
}

func TestContextMenuHoveringSiblingClosesTheOpenSubmenu(t *testing.T) {
	var ran string
	cm := &ContextMenu{}
	cm.Show(2, 2, scriptMenu(&ran))
	cm.DrawOverlay(tuikittest.NewScreen(80, 24))
	cm.HandleMouse(tcell.NewEventMouse(5, 4, tcell.ButtonNone, tcell.ModNone)) // "Script Table as"
	if cm.menu.depth() != 1 {
		t.Fatalf("cascade depth = %d, want 1", cm.menu.depth())
	}
	cm.HandleMouse(tcell.NewEventMouse(5, 5, tcell.ButtonNone, tcell.ModNone)) // "Refresh"
	if cm.menu.depth() != 0 {
		t.Fatalf("cascade depth = %d after hovering a sibling row, want 0", cm.menu.depth())
	}
}

func TestSubmenuRectFlipsLeftAtTheScreenEdge(t *testing.T) {
	items := []MenuItem{{Label: "New Query Window"}, {Label: "Clipboard"}}
	parent := core.Rect{X: 50, Y: 4, W: 24, H: 5}
	s := tuikittest.NewScreen(80, 24)
	sw, sh := s.Size()

	r := submenuRect(s, parent, 6, items)
	w := menuContentWidth(items, 20)
	if r.X != parent.X-w {
		t.Fatalf("submenu X = %d, want %d — it must flip to the parent's left rather than run off a %d-column screen", r.X, parent.X-w, sw)
	}
	if r.Y != 5 {
		t.Fatalf("submenu Y = %d, want 5 (first item aligned with the parent row at y=6)", r.Y)
	}

	// Room on the right: it opens there instead.
	if r := submenuRect(s, core.Rect{X: 2, Y: 4, W: 24, H: 5}, 6, items); r.X != 26 {
		t.Fatalf("submenu X = %d, want 26 (immediately right of the parent box)", r.X)
	}
	// Near the bottom it is pushed up to stay on screen.
	if r := submenuRect(s, core.Rect{X: 2, Y: 18, W: 24, H: 5}, 22, items); r.Y != sh-(len(items)+2) {
		t.Fatalf("submenu Y = %d, want %d (pushed up to fit)", r.Y, sh-(len(items)+2))
	}
}

func TestMenuBarSubmenuOpensWithRightAndRunsLeaf(t *testing.T) {
	var ran string
	mb := NewMenuBar()
	mb.SetBounds(0, 0, 80)
	mb.SetMenus([]Menu{{Label: "Query", Items: []MenuItem{
		{Label: "Execute", Action: func() { ran = "execute" }},
		{Label: "Results To", Sub: []MenuItem{
			{Label: "Grid", Action: func() { ran = "grid" }},
			{Label: "Text", Action: func() { ran = "text" }},
		}},
	}}})
	mb.Open()

	mb.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone))  // "Results To"
	mb.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone)) // opens it
	if mb.menu.depth() != 1 {
		t.Fatalf("cascade depth = %d after Right on a submenu item, want 1", mb.menu.depth())
	}
	if !mb.OverlayActive() {
		t.Fatalf("Right on a submenu item moved to the next menu header; want it to open the submenu")
	}
	mb.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", tcell.ModNone)) // "Text"
	mb.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", tcell.ModNone))
	if ran != "text" {
		t.Fatalf("action run = %q, want %q", ran, "text")
	}
	if mb.OverlayActive() || mb.menu.depth() != 0 {
		t.Fatalf("open=%v depth=%d after activating a submenu leaf; want everything closed", mb.OverlayActive(), mb.menu.depth())
	}
}

func TestMenuBarRightStillSwitchesMenusOnAPlainItem(t *testing.T) {
	mb := NewMenuBar()
	mb.SetBounds(0, 0, 80)
	mb.SetMenus([]Menu{
		{Label: "File", Items: []MenuItem{{Label: "Open", Action: func() {}}}},
		{Label: "Edit", Items: []MenuItem{{Label: "Copy", Action: func() {}}}},
	})
	mb.Open()
	mb.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", tcell.ModNone))
	if mb.openMenu != 1 {
		t.Fatalf("openMenu = %d after Right on an item with no submenu, want 1 (next header)", mb.openMenu)
	}
}

func TestMenuBarSubmenuMouseClickRunsLeaf(t *testing.T) {
	var ran string
	mb := NewMenuBar()
	mb.SetBounds(0, 0, 80)
	mb.SetMenus([]Menu{{Label: "Query", Items: []MenuItem{
		{Label: "Execute", Action: func() { ran = "execute" }},
		{Label: "Results To", Sub: []MenuItem{
			{Label: "Grid", Action: func() { ran = "grid" }},
			{Label: "Text", Action: func() { ran = "text" }},
		}},
	}}})
	mb.Open()
	s := tuikittest.NewScreen(80, 24)
	mb.DrawOverlay(s)

	// Dropdown rows start at y=2; "Results To" is the second one.
	mb.HandleMouse(tcell.NewEventMouse(4, 3, tcell.ButtonNone, tcell.ModNone))
	if mb.menu.depth() != 1 {
		t.Fatalf("cascade depth = %d after hovering a submenu row, want 1", mb.menu.depth())
	}
	mb.DrawOverlay(s)
	sub := mb.menu.boxes[1].rect
	mb.HandleMouse(tcell.NewEventMouse(sub.X+2, sub.Y+1, tcell.Button1, tcell.ModNone))
	if ran != "grid" {
		t.Fatalf("action run = %q, want %q", ran, "grid")
	}
	if mb.OverlayActive() {
		t.Fatalf("dropdown stayed open after clicking a submenu leaf; want it closed")
	}
}

func TestMenuBarClickOnSubmenuParentKeepsMenuOpen(t *testing.T) {
	var ran string
	mb := NewMenuBar()
	mb.SetBounds(0, 0, 80)
	mb.SetMenus([]Menu{{Label: "Query", Items: []MenuItem{
		{Label: "Results To", Sub: []MenuItem{{Label: "Grid", Action: func() { ran = "grid" }}}},
	}}})
	mb.Open()
	mb.DrawOverlay(tuikittest.NewScreen(80, 24))
	mb.HandleMouse(tcell.NewEventMouse(4, 2, tcell.Button1, tcell.ModNone))
	if !mb.OverlayActive() || mb.menu.depth() != 1 {
		t.Fatalf("open=%v depth=%d after clicking a cascade row; want the dropdown open with its submenu shown", mb.OverlayActive(), mb.menu.depth())
	}
	if ran != "" {
		t.Fatalf("action %q ran from clicking a cascade row; want none", ran)
	}
}

// menuContentWidth returns the width a box of items is drawn at, floored at
// minW.
func menuContentWidth(items []MenuItem, minW int) int {
	b := menuBox{items: items}
	return b.measure(minW)
}

// submenuRect returns where a submenu of items opens from a parent box drawn
// at parent, off the parent row drawn at screen row rowY.
func submenuRect(s tcell.Screen, parent core.Rect, rowY int, items []MenuItem) core.Rect {
	row := rowY - parent.Y - 1
	parent.H = max(parent.H, row+3)
	root := make([]MenuItem, parent.H-2)
	for i := range root {
		root[i] = MenuItem{Label: "x"}
	}
	root[row].Sub = items
	var c menuCascade
	c.setRoot(root, row)
	c.root().measure(0)
	c.root().rect = parent
	c.openAt(0, row)
	c.draw(s)
	return c.boxes[1].rect
}

func TestMenuBarReplacedSubmenuRepairsSelection(t *testing.T) {
	for _, replacement := range []string{"shorter", "disabled"} {
		t.Run(replacement, func(t *testing.T) {
			mb := NewMenuBar()
			mb.SetBounds(0, 0, 80)
			menus := func(items []MenuItem) []Menu {
				return []Menu{{Label: "File", Items: []MenuItem{{Label: "Parent", Sub: items}}}}
			}
			mb.SetMenus(menus([]MenuItem{{Label: "First"}, {Label: "Last"}}))
			mb.Open()
			mb.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0))
			mb.HandleKey(tcell.NewEventKey(tcell.KeyDown, "", 0))
			if mb.menu.depth() != 1 || mb.menu.boxes[1].hover != 1 {
				t.Fatal("setup: last submenu item was not selected")
			}
			calls := 0
			items := []MenuItem{{Label: "Replacement", Action: func() { calls++ }}}
			if replacement == "disabled" {
				items = append(items, MenuItem{Label: "Unavailable", Enabled: func() bool { return false }})
			}
			mb.SetMenus(menus(items))
			s := tuikittest.NewScreen(80, 12)
			mb.DrawOverlay(s)
			x, y, found := s.Find("Replacement")
			if !found || s.StyleAt(x, y) != theme.StyleMenuSelected() {
				t.Fatal("replacement submenu's selectable row was not visibly selected")
			}
			mb.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
			if calls != 1 || mb.OverlayActive() {
				t.Fatal("Enter did not activate the replacement's selectable row")
			}
		})
	}
}

func TestKeepOpenMenuIgnoresHeldOutsidePress(t *testing.T) {
	for _, host := range []string{"bar", "integrated bar", "context"} {
		for _, outside := range []struct {
			name string
			y    int
		}{{"toolbar row", 0}, {"content", 10}} {
			t.Run(host+"/"+outside.name, func(t *testing.T) {
				toggles, toolbarCalls := 0, 0
				items := []MenuItem{{
					Label: "Checklist toggle", KeepOpen: true, Action: func() { toggles++ },
				}}
				var mouse func(*tcell.EventMouse) bool
				var draw func(tcell.Screen)
				var active func() bool
				var open func()
				if host == "context" {
					cm := new(ContextMenu)
					mouse, draw, active = cm.HandleMouse, cm.DrawOverlay, cm.OverlayActive
					open = func() { cm.Show(0, 1, items) }
				} else {
					mb := NewMenuBar()
					tb := NewToolbar()
					tb.SetButtons([]ToolbarButton{{Icon: "X", Action: func() { toolbarCalls++ }}})
					mb.SetToolbar(tb)
					mb.SetBounds(0, 0, 80)
					mb.SetMenus([]Menu{{Label: "File", Items: items}})
					mouse, draw, active, open = mb.HandleMouse, mb.DrawOverlay, mb.OverlayActive, mb.Open
					if host == "integrated bar" {
						var press core.PressLatch
						mouse = func(ev *tcell.EventMouse) bool {
							press.Release(ev)
							return mb.HandleMouseWithFresh(ev, press.Fresh(ev))
						}
					}
				}
				open()
				s := tuikittest.NewScreen(80, 12)
				draw(s)
				x, y, found := s.Find("Checklist toggle")
				if !found {
					t.Fatal("setup: actual keep-open item is not drawn")
				}
				mouse(tcell.NewEventMouse(x, y, tcell.Button1, 0))
				if toggles != 1 || !active() {
					t.Fatal("setup: checklist press did not act and keep the menu open")
				}
				if !mouse(tcell.NewEventMouse(78, outside.y, tcell.Button1, 0)) ||
					!active() || toggles != 1 || toolbarCalls != 0 {
					t.Fatal("held outside motion dismissed the menu, repeated or transferred its action")
				}
				mouse(tcell.NewEventMouse(78, outside.y, tcell.ButtonNone, 0))
				if !active() {
					t.Fatal("outside release dismissed the keep-open menu")
				}
				if !mouse(tcell.NewEventMouse(78, outside.y, tcell.Button1, 0)) ||
					active() || toolbarCalls != 0 {
					t.Fatal("fresh outside click did not only dismiss the menu")
				}
				mouse(tcell.NewEventMouse(78, outside.y, tcell.ButtonNone, 0))
				if host != "context" && outside.y == 0 {
					mouse(tcell.NewEventMouse(78, 0, tcell.Button1, 0))
					mouse(tcell.NewEventMouse(78, 0, tcell.ButtonNone, 0))
					if toolbarCalls != 1 {
						t.Fatal("first fresh toolbar click after dismissal was lost")
					}
				}
				open()
				if mouse(tcell.NewEventMouse(78, outside.y, tcell.Button2, 0)) || active() {
					t.Fatal("right-click did not dismiss and fall through")
				}
			})
		}
	}
}

func TestMenuBarReplacementSelectsPreviouslyUnavailableRows(t *testing.T) {
	for _, tc := range []struct {
		name  string
		child bool
		items []MenuItem
	}{
		{name: "empty root"},
		{name: "disabled root", items: []MenuItem{{Label: "Unavailable", Enabled: func() bool { return false }}}},
		{name: "divider root", items: []MenuItem{{Divider: true}}},
		{name: "disabled child", child: true, items: []MenuItem{{Label: "Unavailable", Enabled: func() bool { return false }}}},
		{name: "divider child", child: true, items: []MenuItem{{Divider: true}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mb := NewMenuBar()
			mb.SetBounds(0, 0, 80)
			menus := func(items []MenuItem) []Menu {
				if tc.child {
					items = []MenuItem{{Label: "Parent", Sub: items}}
				}
				return []Menu{{Label: "File", Items: items}}
			}
			mb.SetMenus(menus(tc.items))
			mb.Open()
			level := 0
			if tc.child {
				mb.HandleKey(tcell.NewEventKey(tcell.KeyRight, "", 0))
				level = 1
			}
			if mb.menu.depth() != level || mb.menu.boxes[level].hover != -1 {
				t.Fatal("setup: requested menu does not have an unavailable selection")
			}
			calls := 0
			mb.SetMenus(menus([]MenuItem{{Label: "Replacement", Action: func() { calls++ }}}))
			s := tuikittest.NewScreen(80, 12)
			mb.DrawOverlay(s)
			x, y, found := s.Find("Replacement")
			if !found || s.StyleAt(x, y) != theme.StyleMenuSelected() {
				t.Fatal("replacement's first selectable row was not visibly selected")
			}
			mb.HandleKey(tcell.NewEventKey(tcell.KeyEnter, "", 0))
			if calls != 1 || mb.OverlayActive() {
				t.Fatal("Enter did not activate the visibly selected replacement")
			}
		})
	}
}

func TestMenuCascadeRejectsDisabledAncestor(t *testing.T) {
	for _, host := range []string{"bar", "context"} {
		for _, input := range []string{"open", "draw", "key", "mouse"} {
			t.Run(host+"/"+input, func(t *testing.T) {
				enabled, calls := true, 0
				items := []MenuItem{{
					Label: "Parent", Enabled: func() bool { return enabled },
					Sub: []MenuItem{{Label: "Child leaf", Action: func() { calls++ }}},
				}}
				var cascade *menuCascade
				var key func(*tcell.EventKey) bool
				var mouse func(*tcell.EventMouse) bool
				var draw func(tcell.Screen)
				if host == "bar" {
					mb := NewMenuBar()
					mb.SetBounds(0, 0, 80)
					mb.SetMenus([]Menu{{Label: "File", Items: items}})
					mb.Open()
					cascade, key, mouse, draw = &mb.menu, mb.HandleKey, mb.HandleMouse, mb.DrawOverlay
				} else {
					cm := new(ContextMenu)
					cm.Show(0, 1, items)
					cm.SetHover(0)
					cascade, key, mouse, draw = &cm.menu, cm.HandleKey, cm.HandleMouse, cm.DrawOverlay
				}
				s := tuikittest.NewScreen(80, 12)
				var child core.Rect
				if input != "open" {
					key(tcell.NewEventKey(tcell.KeyRight, "", 0))
					draw(s)
					if cascade.depth() != 1 {
						t.Fatal("setup: enabled parent did not open")
					}
					child = cascade.boxes[1].rect
				}
				enabled = false
				switch input {
				case "open":
					key(tcell.NewEventKey(tcell.KeyRight, "", 0))
				case "draw":
					s.Clear()
					draw(s)
					if _, _, found := s.Find("Child leaf"); found {
						t.Error("disabled parent's child was still drawn")
					}
				case "key":
					key(tcell.NewEventKey(tcell.KeyEnter, "", 0))
				case "mouse":
					mouse(tcell.NewEventMouse(child.X+2, child.Y+1, tcell.Button1, 0))
				}
				if calls != 0 || cascade.depth() != 0 {
					t.Fatal("disabled ancestor retained or activated its submenu")
				}
			})
		}
	}

}

func TestMenuCascadeDisabledSelectionDoesNotRunAnotherItem(t *testing.T) {
	for _, host := range []string{"bar", "context"} {
		t.Run(host, func(t *testing.T) {
			enabled, calls := true, 0
			items := []MenuItem{{Label: "Parent", Sub: []MenuItem{
				{Label: "Different action", Action: func() { calls++ }},
				{Label: "Chosen action", Enabled: func() bool { return enabled }, Action: func() { calls++ }},
			}}}
			var key func(*tcell.EventKey) bool
			var draw func(tcell.Screen)
			if host == "bar" {
				mb := NewMenuBar()
				mb.SetBounds(0, 0, 80)
				mb.SetMenus([]Menu{{Label: "File", Items: items}})
				mb.Open()
				key, draw = mb.HandleKey, mb.DrawOverlay
			} else {
				cm := new(ContextMenu)
				cm.Show(2, 2, items)
				cm.SetHover(0)
				key, draw = cm.HandleKey, cm.DrawOverlay
			}
			key(tcell.NewEventKey(tcell.KeyRight, "", 0))
			key(tcell.NewEventKey(tcell.KeyDown, "", 0))
			s := tuikittest.NewScreen(80, 12)
			draw(s)
			x, y, found := s.Find("Chosen action")
			if !found || s.StyleAt(x, y) != theme.StyleMenuSelected() {
				t.Fatal("setup: chosen action is not visibly selected")
			}
			enabled = false
			key(tcell.NewEventKey(tcell.KeyEnter, "", 0))
			if calls != 0 {
				t.Fatal("Enter on a newly disabled selection ran another action")
			}
		})
	}
}
