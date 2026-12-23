package layout

import "github.com/gdamore/tcell/v3"

// ---------------------------------------------------------------------------
// Panel interface
// ---------------------------------------------------------------------------

// Panel is the contract that every right-hand side panel must satisfy.
// SetBounds is called by the layout manager whenever the available space
// changes.  Title is shown in the tab bar.
type Panel interface {
	SetBounds(x, y, w, h int)
	Draw(s tcell.Screen)
	HandleKey(ev *tcell.EventKey) bool
	HandleMouse(ev *tcell.EventMouse) bool
	Title() string
}

// Activatable is an optional interface a Panel may implement to be told when it
// becomes (true) or stops being (false) the active panel. PanelManager calls
// SetActive on every implementer whenever the active panel changes. A framed
// manager also synchronizes the visible child's state with its workspace focus.
type Activatable interface {
	SetActive(active bool)
}

// Dirty is an optional interface a Panel may implement to report unsaved
// changes; PanelManager marks such a panel's tab with a trailing "*".
type Dirty interface {
	Dirty() bool
}

// ListTitled is an optional interface a Panel may implement when its short
// tab title says too little to pick it from the tab bar's drop-down list
// (e.g. "Q4"): the list shows ListTitle instead, the tab keeps Title.
type ListTitled interface {
	ListTitle() string
}

// panelListTitle is p's drop-down list label: ListTitle when p implements
// ListTitled and returns one, Title otherwise.
func panelListTitle(p Panel) string {
	if lt, ok := p.(ListTitled); ok {
		if t := lt.ListTitle(); t != "" {
			return t
		}
	}
	return p.Title()
}

// Closable is an optional interface a Panel may implement to forbid the tab
// bar's [x] button (e.g. a panel the host keeps open for good). Absence means
// closable.
type Closable interface {
	Closable() bool
}

// Disposable is an optional interface a Panel may implement to release what it
// owns (an in-flight read, a collector goroutine, a connection) on close.
// PanelManager never calls it: the host does, just before RemovePanel, so every
// panel type is disposed through one check rather than a per-type list.
type Disposable interface {
	Close()
}

// OverlayPanel is an optional interface a Panel implements when it can show
// something floating outside a child's rect (a grid's cell menu or value
// popup, a completion list) — core.Overlay's OverlayActive, without
// DrawOverlay, since legacy panels draw their own overlays in Draw. While it reports
// true, PanelManager.OverlayActive does too and PanelManager.HandleMouse hands
// the panel every mouse event wherever it lands, so a press outside the panel
// still reaches the overlay and dismisses it (core.MouseHandler). The panel's
// HandleMouse must offer such an event to the overlay before any positional
// routing of its own.
type OverlayPanel interface {
	OverlayActive() bool
}

// LayeredPanel separates content from overlays so hosts can finish joining
// frames first. Draw must still render both phases for standalone callers.
// A host using PanelManager's phases calls DrawOverlay exactly once after
// joining its frames: an overlay may dim its backdrop on each draw.
// DrawOverlay must tolerate empty content bounds after resize.
// Implement OverlayPanel separately for overlays that take input.
type LayeredPanel interface {
	DrawContent(s tcell.Screen)
	DrawOverlay(s tcell.Screen)
}
