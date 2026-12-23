package controls

import (
	"github.com/gdamore/tcell/v3"
	"github.com/radix29/tuikit/core"
)

// ---------------------------------------------------------------------------
// ContextMenu
// ---------------------------------------------------------------------------

// ContextMenu is a floating popup menu shown on right-click.
type ContextMenu struct {
	x, y    int // requested position, from Show() — unclamped
	visible bool

	// menu is the root box and any open submenu levels (menuCascade); its rects
	// are where DrawOverlay last placed each box, which HandleMouse hit-tests.
	// Show resets it, so a cascade never survives into the menu's next showing —
	// the same rule ModalDialog.Show follows for its drag latch.
	menu menuCascade

	// press distinguishes a fresh Button1 press from a continued hold,
	// needed once a click can leave the menu open: clicking a cascade item keeps the
	// popup up, and tcell's all-motion tracking resends Button1 on every motion
	// while held, so without the latch a press that twitches over a leaf item would
	// fire its Action repeatedly.
	press       core.PressLatch
	sourcePress core.OverlayGuard[int]
	rightPress  core.Gesture[struct{}]

	// A new showing or moved layout retires input and refresh callbacks, so an
	// action cannot overwrite the menu that replaced the one it came from.
	refresh    func() []MenuItem
	generation int

	// begin and end bracket a pass over the items (SetPass).
	begin, end func()

	// showing counts Show calls only: generation also moves with the layout.
	showing int

	// Showing from an input callback replaces its source, even after Hide.
	inputDepth int
}

// contextMenuMinW is a context menu's (and every submenu's) narrowest box.
const contextMenuMinW = 20

// Show displays the menu at (x,y) with the given items.
func (cm *ContextMenu) Show(x, y int, items []MenuItem) {
	if !cm.visible && cm.inputDepth == 0 {
		cm.press.Clear()
		cm.rightPress.Release()
	} else {
		cm.rightPress.Cancel()
	}
	cm.x, cm.y = x, y
	cm.menu.setRoot(items, -1)
	root := cm.menu.root()
	root.rect = core.Rect{X: x, Y: y, W: root.liveWidth(contextMenuMinW), H: len(items) + 2}
	cm.visible = true
	cm.refresh = nil
	cm.begin, cm.end = nil, nil
	cm.menu.context = false
	cm.generation++
	cm.showing++
}

// Showing identifies the menu now open, or is 0 while closed. Each Show has its
// own value; redraws, submenus and SetRefresh rebuilds keep it. An owner sharing
// the menu compares it before calling Hide, so it never closes another's.
func (cm *ContextMenu) Showing() int {
	if !cm.visible {
		return 0
	}
	return cm.showing
}

// MarkContext draws the menu just shown, and every submenu it opens, in the
// ContextMenu roles (theme.StyleContextMenu*) rather than the PopupMenu ones:
// it marks a right-click menu, as opposed to a drop-down or a choice list
// shown through the same ContextMenu. Show clears it; call it after Show.
func (cm *ContextMenu) MarkContext() { cm.menu.context = true }

// CancelMouseDrag forgets the held press without dismissing the menu.
func (cm *ContextMenu) CancelMouseDrag() {
	cm.press.Clear()
	cm.rightPress.Release()
}

// SetRefresh gives the menu just shown a way to rebuild its items: after a
// KeepOpen item's action runs, the menu replaces its items with build()'s and
// redraws in place, the highlight and scroll kept — so a checklist's ☑/☐
// follows each tick without the host re-showing it. Show clears it; call it
// after Show. A Show or Hide from either callback wins over the refresh.
func (cm *ContextMenu) SetRefresh(build func() []MenuItem) { cm.refresh = build }

// SetPass brackets each draw and each key of the menu just shown: begin runs
// before the menu evaluates its items' callbacks, end after, and before any
// Action. Items sharing one costly source read it in begin instead of once per
// item. Drop that reading in end, so nothing outside a pass sees it. Either may
// be nil. Show clears both; call it after Show.
func (cm *ContextMenu) SetPass(begin, end func()) { cm.begin, cm.end = begin, end }

// pass runs f between the begin and end set when it started.
func (cm *ContextMenu) pass(f func()) {
	begin, end := cm.begin, cm.end
	if end != nil {
		defer end()
	}
	if begin != nil {
		begin()
	}
	f()
}

// keep runs a KeepOpen item's action, then rebuilds the items from refresh
// unless either callback closed the menu or showed another.
func (cm *ContextMenu) keep(run func()) {
	generation := cm.generation
	if run != nil {
		run()
	}
	if !cm.visible || cm.generation != generation || cm.refresh == nil {
		return
	}
	items := cm.refresh()
	if !cm.visible || cm.generation != generation {
		return
	}
	root := cm.menu.root()
	root.items = items
	if root.hover >= len(items) || (root.hover >= 0 && menuItemSkippable(items[root.hover])) {
		root.hover = -1
	}
	// Seeded as Show does, for a menu driven without a draw; DrawOverlay
	// re-places it.
	root.rect.W = root.liveWidth(contextMenuMinW)
	root.rect.H = len(items) + 2
	cm.menu.sync(true)
}

// SetHover puts the keyboard cursor on item i, for a caller that rebuilds and
// re-shows its own menu in place. Show resets the hover to nothing, so without
// this every re-show would send the cursor back above the first row and the
// next Down key would start the list again. A checklist needs neither: its
// rows are KeepOpen (CheckItems) and SetRefresh redraws them in place. Out-of-range and unselectable indexes are
// ignored, leaving the hover where Show left it.
func (cm *ContextMenu) SetHover(i int) {
	items := cm.Items()
	if i >= 0 && i < len(items) && !menuItemSkippable(items[i]) {
		cm.menu.root().hover = i
	}
}

// Hide dismisses the menu and every submenu open under it.
func (cm *ContextMenu) Hide() {
	cm.rightPress.Cancel()
	cm.visible = false
	if len(cm.menu.boxes) > 0 {
		cm.menu.reset()
	}
}

// OverlayActive reports whether the menu is shown (core.Overlay).
func (cm *ContextMenu) OverlayActive() bool { return cm.visible }

// Items returns the entries last shown, for a caller that has to act on the
// menu without a screen to click on — the entry in force is bulleted by
// whoever built the list, so match on a substring rather than the whole label.
func (cm *ContextMenu) Items() []MenuItem {
	if len(cm.menu.boxes) == 0 {
		return nil
	}
	return cm.menu.root().items
}

// DrawOverlay renders the menu, if shown. The whole menu is an overlay, so the
// host calls it after everything it may cover has drawn. A menu that would run
// off the right or bottom edge shifts left/up from where it was asked for; one
// taller than the screen scrolls.
func (cm *ContextMenu) DrawOverlay(s tcell.Screen) {
	if !cm.visible {
		return
	}
	cm.pass(func() { cm.drawOverlay(s) })
}

func (cm *ContextMenu) drawOverlay(s tcell.Screen) {
	sw, _ := s.Size()
	root := cm.menu.root()
	w := root.measure(contextMenuMinW)
	x := cm.x
	if x+w > sw {
		x = sw - w
	}
	moved := root.place(s, x, cm.y, w, false)
	if cm.menu.draw(s) || moved {
		cm.generation++
		cm.rightPress.Cancel()
	}
}

// drawnRect returns the root box as DrawOverlay last placed it.
func (cm *ContextMenu) drawnRect() core.Rect { return cm.menu.root().rect }

// HandleKey processes keyboard events. Every key is consumed while the menu
// is shown.
func (cm *ContextMenu) HandleKey(ev *tcell.EventKey) bool {
	if !cm.visible {
		return false
	}
	cm.inputDepth++
	defer func() { cm.inputDepth-- }()
	var res menuKey
	var run func()
	cm.pass(func() { res, run = cm.menu.handleKey(ev) })
	switch res {
	case menuKeyDismiss:
		cm.Hide()
	case menuKeyRun:
		cm.Hide()
		if run != nil {
			run()
		}
	case menuKeyKeep:
		cm.keep(run)
	}
	return true
}

// HandleMouse processes mouse events.
func (cm *ContextMenu) HandleMouse(ev *tcell.EventMouse) bool {
	if !cm.visible {
		return false
	}
	cm.press.Release(ev)
	fresh := cm.press.Fresh(ev)
	return cm.HandleMouseWithFresh(ev, fresh, cm.press.Held())
}

// HandleMouseWithFresh uses fresh and held from the router's existing PressLatch.
// Standalone callers use HandleMouse instead.
func (cm *ContextMenu) HandleMouseWithFresh(ev *tcell.EventMouse, fresh, held bool) bool {
	if !cm.visible {
		return false
	}
	fresh = fresh && ev.Buttons() == tcell.Button1
	if ev.Buttons() == tcell.ButtonNone {
		cm.rightPress.Release()
	} else if cm.rightPress.Cancelled() {
		return true
	}
	cm.rightPress.ArmButton(ev, struct{}{}, tcell.Button2)
	if cm.sourcePress.DropWithHeld(ev, fresh, held, func() int { return cm.generation }) {
		return true
	}
	cm.inputDepth++
	defer func() { cm.inputDepth-- }()

	mx, my := ev.Position()
	level, item, inside := cm.menu.hit(mx, my)
	if !inside {
		// A fresh click outside dismisses the menu and stops there: it must not also reach
		// whatever it landed on (see ModalDialog.ConsumeOutsideClick, which likewise
		// consumes). A right-click dismisses and falls through, so the host can open
		// the next menu where it landed; a wheel tick is swallowed rather than
		// scrolling the pane the menu is anchored to. Motion with no button held
		// still falls through, so hover tracking elsewhere keeps working while the
		// menu is open.
		dismiss, consumed := outsideMenu(ev, fresh)
		if dismiss {
			cm.Hide()
		}
		return consumed
	}
	switch dismiss, run := cm.menu.handleMouse(ev, level, item, fresh); {
	case dismiss:
		cm.Hide()
		if run != nil {
			run()
		}
	case run != nil:
		cm.keep(run)
	}
	return true
}
